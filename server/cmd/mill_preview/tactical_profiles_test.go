package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func profileParty(t *testing.T) (*fieldSession, *foeState) {
	t.Helper()
	return startProfileFight(t, marchingTrio(t))
}

func startProfileFight(t *testing.T, f *fieldSession) (*fieldSession, *foeState) {
	t.Helper()
	f.awardXP(300)
	f.rest(&f.Progress)
	e := &f.Foes[0]
	f.warp(e.point)
	e.HP, e.MaxHP, e.Chasing, e.Timer = 900, 900, true, 20
	f.Target = e.ID
	for i := range f.Progress.Size {
		f.Mana[i] = 100
		f.Attack[i] = 20
	}
	return f, e
}
func setProfile(t *testing.T, f *fieldSession, i int, slot string, p tacticProfile) {
	t.Helper()
	f.command(fieldOrder{Mode: "profile", Hero: f.Lineup[i], Slot: slot, Switch: "auto", Profile: &p})
	pair := f.profilePair(i)
	saved := pair.Normal
	if slot == "boss" {
		saved = pair.Boss
	}
	if !reflect.DeepEqual(saved, p) || pair.Switch != "auto" {
		t.Fatal("profile not saved", pair)
	}
}
func TestProfileOrderAndRecovery(t *testing.T) {
	f, e := profileParty(t)
	id := f.Lineup[tank]
	normal := f.profilePair(tank).Normal
	normal.Moves = []string{"guard", "interrupt", "slash"}
	normal.Heal = 41
	setProfile(t, f, tank, "normal", normal)
	boss := f.profilePair(tank).Boss
	boss.Moves = []string{"interrupt", "guard"}
	boss.Mana = 47
	setProfile(t, f, tank, "boss", boss)
	f.handoff(healer)
	e.Remaining = 1
	f.assist(.1, e)
	if f.Shield <= 0 || f.Cooldowns["interrupt"] > 0 {
		t.Fatal("guard must take priority", f.Cooldowns)
	}
	other := &f.Foes[slices.IndexFunc(f.Foes, func(e foeState) bool { return f.rules.Foes[e.Kind].Boss })]
	other.Chasing = true
	if c := f.tacticCard(tank); c.Active != "boss" || !slices.Contains(c.Options, "guard") {
		t.Fatal("boss off focus not recognized", c)
	}
	f.assist(.1, e)
	if e.Remaining > 0 || f.Cooldowns["interrupt"] == 0 {
		t.Fatal("boss profile did not interrupt")
	}
	f.command(fieldOrder{Mode: "switch", Hero: id, Switch: "normal"})
	if c := f.tacticCard(tank); c.Active != "normal" || c.Switch != "normal" {
		t.Fatal("pin", c)
	}
	other.Chasing = false
	f.command(fieldOrder{Mode: "switch", Hero: id, Switch: "boss"})
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	restored, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.Profiles, restored.Profiles) || restored.tacticCard(tank).Active != "boss" {
		t.Fatal("lost profile", restored.Profiles)
	}
	for _, leader := range []int{tank, striker, healer, tank} {
		before := restored.Profiles[id]
		v := pulse(restored, fieldCommand{Leader: &leader})
		if v.Leader != leader || !reflect.DeepEqual(before, restored.Profiles[id]) {
			t.Fatal("handoff changed profile", v.Leader, restored.Profiles)
		}
	}
	if restored.tacticCard(striker).Switch != "auto" {
		t.Fatal("unconfigured outgoing leader not assisting")
	}
}
func TestMendRecovery(t *testing.T) {
	for _, mode := range []string{"manual", "companion", "pending", "single", "miss"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := profileParty(t)
			if mode == "single" || mode == "miss" {
				f.Progress.XP = f.rules.Levels[2]
				f.rest(&f.Progress)
			}
			f.Attack[healer] = 0
			delay := f.tacticSkill("mend").Recovery
			if mode == "pending" {
				delay = 1.4
				f.Attack[healer] = delay
			}
			if mode != "miss" {
				f.Progress.HP[tank] = 1
			} else {
				delay = 0
			}
			f.castMend(f.heroLevel(f.Lineup[healer]), mode == "companion")
			hp := f.Progress.HP[tank]
			if f.Attack[healer] != delay || hp <= 1 {
				t.Fatal("unexpected recovery after healing", f.Attack, hp, f.events)
			}
			if mode != "miss" {
				f.fight(combatStep)
				if f.Progress.HP[tank] != hp {
					t.Fatal("extra heal on the same tick", hp, f.Progress.HP, f.events)
				}
			}
		})
	}
}

func TestTankOpeningRecovery(t *testing.T) {
	for _, mode := range []string{"slash", "rush", "companion", "pending", "secondary", "miss"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			f.Attack[tank] = 0
			skill := "slash"
			if mode == "rush" {
				skill = "rush"
			}
			delay := f.tacticSkill(skill).Recovery
			if mode == "pending" {
				delay = 1.2
				f.Attack[tank] = delay
			}
			hp := e.HP
			switch mode {
			case "miss", "secondary":
				far := f.foe("mine")
				if mode == "miss" {
					e.point = far.point
				}
				f.castSlash(far)
				if mode == "miss" {
					if f.Attack[tank] != 0 || hp != e.HP {
						t.Fatal("miss consumed swing")
					}
					return
				}
			case "companion":
				f.Leader = healer
				p := f.profilePair(tank).Normal
				p.Moves, p.Cooldowns, p.Damage = []string{"slash"}, "ready", true
				setProfile(t, f, tank, "normal", p)
			default:
				f.cast(skill)
			}
			f.fight(combatStep)
			if e.HP >= hp || f.Attack[tank] != delay-combatStep {
				t.Fatal("expected one tank skill", hp, e.HP, f.Attack, f.Cooldowns, f.events)
			}
			hp = e.HP
			for left := delay - combatStep; left > combatStep; left -= combatStep {
				f.fight(combatStep)
				if e.HP != hp {
					t.Fatal("attack before recovery", hp, e.HP, f.events)
				}
			}
			f.fight(combatStep)
			if e.HP >= hp || f.Attack[tank] <= 1 {
				t.Fatal("missing basic attack after recovery", f.Attack, f.events)
			}
		})
	}
}

func TestStrikerOpeningRecovery(t *testing.T) {
	for _, mode := range []string{"companion", "manual", "pending"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			e := f.foe("ferry")
			f.warp(e.point)
			e.Chasing, e.Timer, e.Hits = true, 20, 1
			f.Target = e.ID
			f.Attack[tank], f.Attack[healer] = 20, 20
			p := f.profilePair(striker).Normal
			p.Moves, p.Cooldowns, p.Damage, p.Avoid = []string{"spark"}, "ready", true, false
			setProfile(t, f, striker, "normal", p)
			e.Threat[tank] = 500
			delay := f.tacticSkill("spark").Recovery
			if mode == "pending" {
				delay = 1.2
				f.Attack[striker] = delay
			}
			hp := e.HP
			damage, _ := f.projectAttack(striker, e, f.sparkPower(striker, f.heroLevel(f.Lineup[striker])), "spark")
			if mode == "manual" {
				f.cast("spark")
			}
			f.fight(combatStep)
			if hp-e.HP != damage || f.Cooldowns["spark"] <= 0 || f.Attack[striker] != delay-combatStep {
				t.Fatal("expected only the class strike", hp, e.HP, f.Attack, f.Cooldowns, f.events)
			}
			hp = e.HP
			for left := delay - combatStep; left > combatStep; left -= combatStep {
				f.fight(combatStep)
				if e.HP != hp {
					t.Fatal("basic attack before recovery", hp, e.HP, f.events)
				}
			}
			f.fight(combatStep)
			if e.HP >= hp || f.Attack[striker] <= 1 {
				t.Fatal("missing basic attack after recovery", f.Attack, f.events)
			}
		})
	}
}

func TestProfileFinishingShot(t *testing.T) {
	for _, action := range []string{"ready", "high threat", "waiting", "weak", "not lethal", "out of reach", "recovering", "mana", "manual", "support only", "healing", "weak high threat", "melee", "chain"} {
		t.Run(action, func(t *testing.T) {
			f := marchingTrio(t)
			if action == "melee" || action == "chain" {
				id := "vara"
				if action == "chain" {
					id = "kest"
				}
				f.unlock(id)
				f.swap(id)
			}
			f, e := startProfileFight(t, f)
			p := f.profilePair(striker).Normal
			p.Damage, p.Avoid, p.Threat, p.Mana = true, true, 80, 25
			p.Moves, p.Cooldowns = []string{"spark"}, "ready"
			f.Attack[striker] = 0
			e.Threat[tank] = 500
			sample := *e
			sample.HP = 100
			f.hit(&sample, striker, 7+2*f.heroLevel(f.Lineup[striker]), "spark")
			e.HP = 100 - sample.HP
			switch action {
			case "high threat":
				e.Threat[striker] = 450
			case "waiting":
				e.Threat[tank] = 0
			case "melee":
				e.HP = 1
			case "chain":
				other := &f.Foes[1]
				other.point, other.Chasing, other.Threat[tank] = e.point, true, 500
			case "weak", "weak high threat":
				if action == "weak high threat" {
					e.Threat[striker] = 450
				}
				f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: 30}
			case "not lethal":
				e.HP++
			case "out of reach":
				f.mesh = makeMesh([]fieldRect{{point: e.point, W: 40, D: 40}}, nil)
				f.Members[striker] = e.add(point{X: 8.5})
			case "recovering":
				f.Attack[striker] = 2
			case "mana":
				f.Mana[striker] = float64(p.Mana)
			case "support only":
				p.Damage = false
			case "healing":
				f.Attack[healer] = 0
				f.Attack[striker] = 20
				f.Cooldowns["mend"] = 5
				f.Progress.HP[tank] = 1
				e.HP = 1
				setProfile(t, f, healer, "normal", f.profilePair(healer).Normal)
				p.Damage = false
			}
			setProfile(t, f, striker, "normal", p)
			if action == "manual" {
				f.cast("spark")
			}
			hp := e.HP
			f.fight(.05)
			switch action {
			case "ready", "high threat":
				if e.HP != 0 || f.Mana[striker] != 96 || f.Cooldowns["spark"] > 0 || f.Support[striker].Remaining > 0 {
					t.Fatal("missed basic finisher", e.HP, f.Mana[striker], f.Support[striker], f.decisions)
				}
			case "melee":
				if e.HP != 0 || f.Mana[striker] != 100 || f.Attack[striker] != 1.18 || f.Cooldowns["spark"] > 0 {
					t.Fatal("melee finisher", e.HP, f.Mana[striker], f.Attack[striker])
				}
			case "waiting", "mana", "support only", "healing", "weak high threat":
				if e.HP != hp || f.Cooldowns["spark"] > 0 || action == "healing" && f.Progress.HP[tank] <= 1 {
					t.Fatal("ignored restrictions or urgent heal", e.HP, f.decisions)
				}
			case "manual":
				if f.CastID != "spark" || f.Casting.Remaining <= 0 {
					t.Fatal("lost manual cast")
				}
			default:
				if f.Support[striker].ID != "spark" || f.Cooldowns["spark"] == 0 {
					t.Fatal("withheld a needed spell", e.HP, f.decisions)
				}
			}
		})
	}
}

func TestProfileThreatReadings(t *testing.T) {
	f, first := profileParty(t)
	first.Threat[tank], first.Threat[striker] = 10, 28
	second := *first
	second.ID = "second"
	second.Threat[striker] = 10
	third := second
	third.ID = "third"
	third.Threat[striker] = 40
	f.Foes = append(f.Foes, second, third)
	check := func(want ...threatReading) {
		t.Helper()
		card := f.tacticCard(striker)
		if !slices.Equal(card.Threats, want) {
			t.Fatalf("got %+v, want %+v", card.Threats, want)
		}
	}
	primary := threatReading{first.ID, first.Name, 87}
	check(primary, threatReading{third.ID, third.Name, 100})
	f.Foes[len(f.Foes)-1].Returning = true
	check(primary, threatReading{second.ID, second.Name, 31})
	f.Foes[len(f.Foes)-2].Stun = 1
	check(primary)
	f.Progress.HP[striker] = 0
	check()
}

func TestProfileLiveThreat(t *testing.T) {
	f, e := profileParty(t)
	check := func(i int, want string) {
		t.Helper()
		body, err := json.Marshal(f.tacticCard(i))
		if err != nil {
			t.Fatal(err)
		}
		var card map[string]json.RawMessage
		if err := json.Unmarshal(body, &card); err != nil {
			t.Fatal(err)
		}
		if got := string(card["threat"]); got != want {
			t.Fatalf("slot %d threat = %q, want %q", i, got, want)
		}
	}

	e.Threat[tank], e.Threat[striker] = 10, 28
	if aim := f.focusReadout(); aim.Pursued != "0" || aim.Challenger != "1" || aim.ThreatPct != 87 {
		t.Fatal("unexpected focus threat", aim)
	}
	check(tank, "100")
	check(striker, "87")
	check(healer, "0")

	e.Threat[striker] = 40
	check(tank, "80")
	check(striker, "100")
	f.Shield = 1
	check(tank, "80")
	check(striker, "100")
	e.TauntUntil = f.Elapsed + f.Shield
	check(tank, "100")
	check(striker, "3")
	f.Shield = 0
	check(striker, "100")

	f.Members[striker] = e.add(point{X: pursuitRange + 1})
	check(striker, "")
	check(tank, "100")
	f.Progress.HP[healer] = 0
	check(healer, "")
	e.Remaining = 1
	check(tank, "")
	e.Remaining = 0
	e.Stun = 1
	check(tank, "")
	e.Stun = 0
	e.Returning = true
	check(tank, "")
	e.Returning = false
	e.Chasing = false
	check(tank, "")
	f.Target = ""
	check(tank, "")
}

func TestProfileHealerSafety(t *testing.T) {
	for _, tc := range []string{"safe", "reserve", "threat", "urgent", "minor", "wait", "support", "no tank", "opening", "forecast"} {
		t.Run(tc, func(t *testing.T) {
			f, e := profileParty(t)
			p := f.profilePair(healer).Normal
			p.Damage = tc != "support"
			setProfile(t, f, healer, "normal", p)
			f.Attack[healer] = 0
			e.Threat[tank] = 100
			switch tc {
			case "reserve":
				f.Mana[healer] = float64(p.Mana - 2)
			case "threat":
				e.Threat[healer] = 90
			case "urgent":
				f.Progress.HP[tank] = 1
				f.Mana[healer] = float64(p.Mana - 1)
			case "minor":
				f.Progress.HP[tank]--
			case "wait":
				f.Progress.HP[tank] = 1
				f.Cooldowns["mend"] = 5
			case "opening":
				e.Threat[tank] = 0
			case "no tank":
				f.Progress.HP[tank] = 0
				e.Threat[tank] = 0
				f.Leader = striker
			case "forecast":
				e.Remaining = 1
				e.Radius = 2
				e.AOEX = e.X
				e.AOEZ = e.Z
			}
			before := e.HP
			f.fight(.1)
			damage := before - e.HP
			if (damage > 0) != (tc == "safe" || tc == "minor") {
				t.Fatal("wrong damage decision", damage, f.tacticCard(healer))
			}
			if (tc == "urgent") != (f.Support[healer].Remaining > 0) {
				t.Fatal("emergency cast", f.Support[healer])
			}
			if tc == "wait" && f.Progress.HP[tank] <= 1 {
				t.Fatal("no fallback heal")
			}
		})
	}
}
func TestProfilePolicies(t *testing.T) {
	f, e := profileParty(t)
	p := f.profilePair(striker).Normal
	p.Cooldowns = "boss"
	p.Mana = 35
	setProfile(t, f, striker, "normal", p)
	e.Threat[tank] = 200
	f.assist(.1, e)
	if f.Support[striker].Remaining > 0 {
		t.Fatal("spent reserved cooldown")
	}
	boss := f.profilePair(striker).Boss
	boss.Cooldowns = "hold"
	setProfile(t, f, striker, "boss", boss)
	f.Hunting = map[string]int{e.ID: 1}
	f.assist(.1, e)
	if f.Support[striker].Remaining > 0 {
		t.Fatal("spent held cooldown")
	}
	f.command(fieldOrder{Mode: "switch", Hero: f.Lineup[striker], Switch: "normal"})
	f.Mana[striker] = 38
	f.assist(.1, e)
	if f.Support[striker].Remaining > 0 {
		t.Fatal("spent reserve")
	}
	f.Mana[striker] = 100
	e.Threat[tank] = 0
	f.assist(.1, e)
	if f.Support[striker].Remaining > 0 || e.Threat[striker] != 0 {
		t.Fatal("unsafe pull")
	}
	e.Threat[tank] = 200
	f.assist(.1, e)
	if f.Support[striker].Remaining <= 0 {
		t.Fatal("failed to release cooldown on boss")
	}
}
func TestProfileFallenLeaderReload(t *testing.T) {
	for _, spell := range []string{"mend", "spark"} {
		f, _ := profileParty(t)
		f.Progress.HP[striker] -= 10
		f.cast(spell)
		cast, mana := f.Casting, f.Mana
		f.Progress.HP[tank] = 0
		f = reloadOrders(t, f)
		if f.Leader != striker || f.Mana != mana || cast.Remaining <= 0 {
			t.Fatal("invalid takeover", spell, f.Leader, f.Mana)
		}
		if spell == "mend" {
			if f.Casting.Remaining > 0 || f.Support[healer].fieldCast != cast || !f.Support[healer].Manual {
				t.Fatal("lost companion cast", f.Casting, f.Support)
			}
		} else if f.Casting != cast || f.Support[striker].Remaining > 0 {
			t.Fatal("new leader did not keep the cast", f.Casting, f.Support)
		}
	}
}

func TestProfileFallenLeaderHandoff(t *testing.T) {
	for _, tc := range []struct {
		leader, next, caster int
		spell, follow        string
	}{
		{tank, striker, healer, "mend", "spark"},
		{healer, tank, striker, "spark", "slash"},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			f, e := profileParty(t)
			f.Leader = tc.leader
			f.Progress.HP[tc.leader] = 1
			f.Progress.HP[tc.next] -= 10
			e.Timer, e.Threat[tc.leader] = 0, 500
			f.cast(tc.spell)
			paid, duration, target := f.Mana[tc.caster], f.Casting.Remaining, f.CastTarget
			if duration <= combatStep || paid >= 100 {
				t.Fatal("missing opening cast", f.Progress.Message)
			}
			f.fight(combatStep)
			if f.Progress.HP[tc.leader] != 0 || f.Leader != tc.next {
				t.Fatal("expected takeover", f.Leader, f.Progress.HP)
			}
			f.cast(tc.follow)
			if f.Cooldowns[tc.follow] <= 0 {
				t.Fatal("survivor could not act", f.Progress.Message)
			}
			cast := f.Support[tc.caster]
			if !cast.Manual || cast.ID != tc.spell || cast.Target != target || cast.Remaining != duration-combatStep {
				t.Fatal("cast ownership or deadline changed", cast)
			}
			hp, foeHP, mana := f.Progress.HP[tc.next], e.HP, f.Mana[tc.caster]
			f.assist(cast.Remaining, e)
			if tc.spell == "mend" && f.Progress.HP[tc.next] <= hp || tc.spell == "spark" && e.HP >= foeHP {
				t.Fatal("original cast failed to land")
			}
			if f.Mana[tc.caster] != mana || f.channeling(tc.caster) {
				t.Fatal("caster charged twice or still occupied")
			}
		})
	}
}

func TestProfilePaidHandoff(t *testing.T) {
	f, e := profileParty(t)
	f.handoff(striker)
	f.cast("spark")
	paid := f.Mana[striker]
	if f.Casting.Remaining <= 0 {
		t.Fatal("cast failed")
	}
	f.Progress.HP[tank] = 1
	next := healer
	v := pulse(f, fieldCommand{Leader: &next, Action: "mend"})
	if v.Leader != healer || f.Support[striker].ID != "spark" || f.CastID != "mend" || f.Mana[striker] < paid {
		t.Fatal("blocked takeover or repaid", f.Support, f.CastID, f.Mana)
	}
	before := e.HP
	for range 13 {
		pulse(f, fieldCommand{})
	}
	if f.Progress.HP[tank] <= 1 || e.HP >= before || f.Support[striker].Remaining > 0 {
		t.Fatal("lost paid cast", f.Progress.HP, e.HP)
	}
}
func TestProfileInput(t *testing.T) {
	f, _ := profileParty(t)
	var c fieldCommand
	if err := json.Unmarshal([]byte(`{"order":{"hero":"mira","mode":"profile","slot":"normal","switch":"auto","profile":{"base":1,"mana":44,"heal":61,"threat":70,"cooldowns":"ready","evade":true,"avoid":true,"damage":false,"moves":[]}}}`), &c); err != nil {
		t.Fatal(err)
	}
	v := pulse(f, c)
	data, err := json.Marshal(v.Party[healer].Tactic)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if wire["active"] != "normal" || wire["switch"] != "auto" || wire["normal"].(map[string]any)["mana"] != float64(44) || wire["options"].([]any)[0] != "mend" {
		t.Fatal(string(data))
	}
	old := f.Profiles["mira"]
	for _, invalid := range []tacticProfile{
		{Moves: []string{"slash"}, Cooldowns: "ready"},
		{Moves: []string{"mend", "mend"}, Cooldowns: "boss"},
		{Moves: []string{"mend"}, Cooldowns: "always"},
		{Moves: []string{}, Cooldowns: "ready", Base: 999},
		{Moves: []string{}, Cooldowns: "hold", Mana: -1},
		{Moves: []string{}, Cooldowns: "hold", Heal: 101},
		{Moves: []string{}, Cooldowns: "hold", Threat: 101},
	} {
		f.command(fieldOrder{Mode: "profile", Slot: "normal", Profile: &invalid, Hero: "mira", Switch: "boss"})
		if !reflect.DeepEqual(old, f.Profiles["mira"]) {
			t.Fatal("partial invalid edit", invalid)
		}
	}
	manual := 0
	f.command(fieldOrder{Mode: "plan", Plan: &manual, Hero: "mira"})
	f.handoff(healer)
	f.handoff(tank)
	if card := f.tacticCard(healer); card.Switch != "preset" || card.Mode != 0 || card.Normal.Mana != 44 {
		t.Fatal("manual override or edits lost", card)
	}
}

// KITHLANDS_PILGRIMAGE=2048/profiles runs the complete campaign through
// the same switch command as the editor, including all nine contract swaps.
func (p *pilgrimage) enableProfiles() {
	for i, m := range p.v.Party {
		order := fieldOrder{Mode: "switch", Switch: "auto", Hero: m.HeroID}
		// Change only the Boss evasion flag in the same input tick. An
		// extra pulse would change patrol timing before the first fight.
		if p.holdBoss && p.f.profilePair(i).Boss.Evade {
			boss := p.f.profilePair(i).Boss
			boss.Evade = false
			order.Mode, order.Slot, order.Profile = "profile", "boss", &boss
		} else if m.Tactic.Switch == "auto" {
			continue
		}
		p.v = pulse(p.f, fieldCommand{Order: &order})
		p.ticks++
		p.actions++
		if p.v.Party[i].Tactic.Switch != "auto" || (p.holdBoss && p.f.profilePair(i).Boss.Evade) {
			p.fail("profile activation " + m.HeroID)
		}
	}
}

func TestHandoffNearestPursuer(t *testing.T) {
	f := marchingTrio(t)
	f.warp(point{})
	f.Members[healer] = point{X: 6}
	f.Foes = f.Foes[:3]
	for i, at := range []point{{X: 1}, {X: 5}, {Z: 3}} {
		e := &f.Foes[i]
		e.point, e.Chasing, e.Returning, e.HP = at, i < 2, false, 10
	}
	f.Target, f.Scouting = f.Foes[2].ID, f.Foes[2].ID
	f.handoff(healer)
	if f.Target != f.Foes[1].ID {
		t.Fatalf("healer inherited %q instead of nearby %q", f.Target, f.Foes[1].ID)
	}
	f.handoff(tank)
	if f.Target != f.Foes[1].ID {
		t.Fatal("lost active focus on return")
	}
	f.Target, f.engaging = f.Foes[2].ID, f.Foes[2].ID
	f.handoff(healer)
	if f.Target != f.engaging {
		t.Fatal("replaced an explicit approach")
	}
}

func TestProfileEmergencyHandoff(t *testing.T) {
	f, e := profileParty(t)
	f.Progress.HP[tank] = 4
	e.fieldCast = fieldCast{"pending", 1, 1}
	e.AOEX, e.AOEZ, e.Radius = e.X, e.Z, 2
	toHealer := healer
	second := pulse(f, fieldCommand{Leader: &toHealer, Action: "mend"})
	if second.Leader != healer || f.CastID != "mend" || e.Remaining > 0 || f.Cooldowns["interrupt"] <= 0 {
		t.Fatal("failed to take over or cover healer", f.CastID, f.Cooldowns, e.Remaining)
	}
	mana := f.Mana[healer]
	toTank := tank
	third := pulse(f, fieldCommand{Leader: &toTank})
	if third.Leader != tank || f.Support[healer].ID != "mend" || f.Mana[healer] < mana || f.Cooldowns["interrupt"] <= 0 {
		t.Fatal("unpaid or missing handoff", f.Support)
	}
	for range 13 {
		pulse(f, fieldCommand{})
	}
	if f.Progress.HP[tank] <= 4 || f.Support[healer].Remaining != 0 || f.Mana[healer] < mana || f.Cooldowns["mend"] <= 0 {
		t.Fatal("lost or repeated heal", f.Progress.HP, f.Mana, f.Cooldowns)
	}
}

func TestProfileFollowsHero(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	old := f.Lineup[healer]
	p := f.profilePair(healer).Boss
	p.Heal, p.Mana = 84, 64
	setProfile(t, f, healer, "boss", p)
	f.swap("fenn")
	if f.Lineup[healer] != "fenn" || f.tacticCard(healer).Switch != "preset" {
		t.Fatal("replacement inherited behavior", f.Lineup)
	}
	f.swap(old)
	if c := f.tacticCard(healer); c.Switch != "auto" || !reflect.DeepEqual(c.Boss, p) {
		t.Fatal("lost returning hero settings", c)
	}
}

func TestFirstCompanionOrders(t *testing.T) {
	for _, id := range []string{"mira", "rook"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			if !f.beginSolo(id) {
				t.Fatal("cannot start recruitment")
			}
			f.finishSolo(id)
			f = reloadOrders(t, f)
			if !f.allAutomatic() || f.Lineup[f.Leader] != "alden" || f.Lineup[1] != id {
				t.Fatal("first party lost automatic orders", f.Lineup, f.Profiles)
			}
			if id == "mira" {
				f, enemy := startProfileFight(t, f)
				f.Progress.HP[f.Leader] = 1
				f.assist(.1, enemy)
				f.assist(2, enemy)
				if f.Progress.HP[f.Leader] <= 1 || f.Cooldowns["mend"] <= 0 {
					t.Fatal("first companion did not use Mend", f.Progress.HP, f.Support, f.Cooldowns)
				}
				f.handoff(1)
				if f.Lineup[f.Leader] != id || !f.allAutomatic() {
					t.Fatal("lost orders after handoff")
				}
			} else {
				f.beginSolo("mira")
				f.finishSolo("mira")
				if f.Progress.Size != 3 || !f.allAutomatic() {
					t.Fatal("third hero did not inherit automatic orders")
				}
			}
		})
	}
	f := fresh(t)
	f.beginSolo("brin")
	f.finishSolo("brin")
	if len(f.Profiles) > 0 || f.Progress.Size != 1 {
		t.Fatal("reserve changed solo orders")
	}
	f.assignPlan(0, 0)
	f.beginSolo("rook")
	f.updateProfile(0, fieldOrder{Mode: "switch", Switch: "boss"})
	f.finishSolo("rook")
	f = reloadOrders(t, f)
	if f.profilePair(0).Switch != "preset" || f.profilePair(1).Switch != "boss" {
		t.Fatal("overwrote saved orders", f.Profiles)
	}
}

func TestAutoProfileRecruitment(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"})
	checkHealer := func(id string) {
		t.Helper()
		role := f.hero(id).Role
		want := f.rules.Profiles[role]
		want.Switch = "auto"
		if f.Lineup[healer] != id || !reflect.DeepEqual(f.profilePair(healer), want) {
			t.Fatalf("%s did not join with default Auto profiles: %+v", id, f.profilePair(healer))
		}
		if _, plan := f.plan(healer); !reflect.DeepEqual(plan, f.compileProfile(role, want.Normal)) {
			t.Fatalf("%s did not use the normal healer plan: %+v", id, plan)
		}
	}
	f.unlock("mira")
	checkHealer("mira")
	custom := f.profilePair(healer).Boss
	custom.Heal, custom.Mana = 84, 64
	setProfile(t, f, healer, "boss", custom)
	f.unlock("fenn")
	f.swap("fenn")
	checkHealer("fenn")
	f.command(fieldOrder{Mode: "switch", Hero: "fenn", Switch: "boss"})
	f.swap("mira")
	if got := f.profilePair(healer); got.Switch != "auto" || !reflect.DeepEqual(got.Boss, custom) {
		t.Fatal("rejoining replaced a saved profile", got)
	}
	f.swap("fenn")
	if got := f.profilePair(healer); got.Switch != "boss" {
		t.Fatal("Auto party replaced a pinned boss profile", got)
	}
}

func TestRegionalBossProfiles(t *testing.T) {
	f := marchingTrio(t)
	f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"})
	for _, id := range []string{mintWarden, soundTax, surveyGuardian} {
		f.revivePatrol(id)
		e := f.foe(id)
		if e == nil {
			t.Fatal("missing regional encounter", id)
		}
		e.Chasing = true
		for i := range f.Progress.Size {
			if plan := f.tacticCard(i); plan.Active != "boss" || plan.Switch != "auto" {
				t.Fatal("missed regional boss", id, f.Lineup[i], plan)
			}
		}
		e.Returning = true
		if f.tacticCard(healer).Active != "normal" {
			t.Fatal("boss orders persisted after disengaging", id)
		}
		e.Chasing = false
	}
}

func TestAutoRecruitBossHandoff(t *testing.T) {
	f := contractParty(t, "alden")
	f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"})
	f.unlock("brin")
	f.changeClass("alden:spring")
	if f.Lineup[tank] != "brin" || f.Lineup[healer] != "alden" || !f.allAutomatic() {
		t.Fatal("automatic orders lost during role change", f.Lineup, f.Profiles)
	}
	f = reloadOrders(t, f)
	if !f.travelHome("alden") {
		t.Fatal(f.Progress.Message)
	}
	h := f.economy.Hunts.Homelands["alden"]
	f.callQuarry(h.ID)
	e := f.foe(h.ID)
	if f.tacticCard(tank).Active != "normal" {
		t.Fatal("switched before engagement")
	}
	e.Chasing = true
	for _, lead := range []int{tank, healer} {
		f.handoff(lead)
		for i := range f.Progress.Size {
			if plan := f.tacticCard(i); plan.Active != "boss" || plan.Switch != "auto" {
				t.Fatal("did not retain boss orders across handoff", f.Lineup[i], plan)
			}
		}
	}
	e.disengage()
	if f.tacticCard(tank).Active != "normal" || f.Leader != healer {
		t.Fatal("did not resume normal orders under healer control")
	}
}

func TestAutoRecruitmentRespectsManualOrders(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.command(fieldOrder{Mode: "switch", Hero: "alden", Switch: "auto"})
	f.unlock("mira")
	if got := f.profilePair(healer); got.Switch != "preset" {
		t.Fatal("mixed party assigned Auto", got)
	}
	f.assignPlan(healer, 0)
	f.unlock("fenn")
	f.swap("fenn")
	f.command(fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"})
	f.swap("mira")
	if got := f.tacticCard(healer); f.Lineup[healer] != "mira" || got.Switch != "preset" || got.Mode != 0 {
		t.Fatal("Auto party replaced an explicit manual preset", got)
	}
}

func TestProfileAvoidSecondaryPull(t *testing.T) {
	f, e := profileParty(t)
	idle := &f.Foes[1]
	idle.point = e.point
	idle.HP = 200
	f.handoff(healer)
	f.assist(.1, e)
	if idle.Chasing || idle.HP != 200 || f.Cooldowns["slash"] > 0 || f.Mana[tank] != 100 {
		t.Fatal("automatic sweep provoked an idle encounter", idle)
	}
	f.cast("slash")
	if !idle.Chasing || idle.HP == 200 {
		t.Fatal("manual sweep was blocked")
	}
}

func TestPartyProfileShortcut(t *testing.T) {
	f, _ := profileParty(t)
	p := f.profilePair(healer).Normal
	p.Mana = 45
	setProfile(t, f, healer, "normal", p)
	lead := f.Leader
	id := f.Lineup[lead]
	order := fieldOrder{Mode: "party_profiles", Hero: id, Switch: "boss"}
	f.command(order)
	for i := range f.Progress.Size {
		if pair := f.profilePair(i); pair.Switch != "boss" {
			t.Fatal(i, pair)
		}
	}
	if f.Leader != lead {
		t.Fatal("lost manual control")
	}
	next := (lead + 1) % f.Progress.Size
	f.handoff(next)
	order.Switch = "normal"
	f.command(order)
	if f.profilePair(next).Switch != "boss" {
		t.Fatal("stale order applied")
	}
	order.Hero = f.Lineup[next]
	order.Switch = "preset"
	f.command(order)
	if f.profilePair(next).Switch != "boss" {
		t.Fatal("unsupported mode")
	}
	order.Switch = "auto"
	f.command(order)
	for i := range f.Progress.Size {
		if pair := f.profilePair(i); pair.Switch != "auto" {
			t.Fatal(i, pair)
		}
	}
	if !reflect.DeepEqual(f.profilePair(healer).Normal, p) {
		t.Fatal("changed individual settings")
	}
}

func TestProfileSaveBurst(t *testing.T) {
	f, e := profileParty(t)
	f.handoff(healer)
	p := f.profilePair(tank).Normal
	p.Cooldowns = "burst"
	p.Moves = []string{"slash", "interrupt", "guard"}
	setProfile(t, f, tank, "normal", p)
	f.command(fieldOrder{Mode: "switch", Hero: f.Lineup[tank], Switch: "normal"})
	e.Remaining = 1
	f.assist(.1, e)
	if f.Cooldowns["slash"] > 0 || f.Cooldowns["interrupt"] == 0 {
		t.Fatal("expected interrupt without slash", f.Cooldowns)
	}
	f.Progress.HP[tank] = 3
	f.assist(.1, e)
	if f.Shield <= 0 || f.Cooldowns["slash"] > 0 {
		t.Fatal("expected guard without slash", f.Cooldowns)
	}
	f.Hunting = map[string]int{e.ID: 1}
	f.assist(.1, e)
	if f.Cooldowns["slash"] == 0 {
		t.Fatal("missed boss burst", f.decisions, f.Cooldowns)
	}
}
func TestProfileSaveBurstSupport(t *testing.T) {
	for _, id := range []string{"oren", "fenn"} {
		t.Run(id, func(t *testing.T) {
			f, e := supportParty(t, id)
			p := f.profilePair(healer).Normal
			p.Cooldowns = "burst"
			setProfile(t, f, healer, "normal", p)
			if id == "oren" {
				add := &f.Foes[1]
				add.point, add.Chasing, add.Threat = e.point, true, e.Threat
				add.HP, add.MaxHP = e.HP, e.MaxHP
				f.assist(.1, e)
				if f.Support[healer].ID != "" || f.Cooldowns["mend"] > 0 {
					t.Fatal("spent heal for damage")
				}
				f.Progress.HP[tank] = 2
			} else {
				f.markCast(e, "blast", 2, 2, f.anchor())
			}
			f.assist(.1, e)
			if f.Support[healer].ID != "mend" {
				t.Fatal("skipped defensive cast", f.Support, f.decisions)
			}
		})
	}
}

func TestProfileHealerAttackWindow(t *testing.T) {
	f, j := veteranGuardian(t)
	e := &f.Foes[j]
	e.Chasing, e.Threat[tank] = true, 1000
	f.handoff(healer)
	p := f.profilePair(healer).Boss
	p.Moves, p.Damage, p.Heal, p.Threat, p.Mana = []string{}, true, 100, 90, 10
	setProfile(t, f, healer, "boss", p)
	f.handoff(tank)
	f.Attack = [3]float64{20, 20, 0}
	f.Mana[healer] = 100
	f.Cooldowns["spark"] = 20
	f.markCast(e, "blast", .8, 2, f.anchor())
	if f.allowBasic(healer, e, p) {
		t.Fatal("attacked too close to impact")
	}
	f.markCast(e, "blast", 1.1, 2, f.anchor())
	f.Haste = .1
	if f.allowBasic(healer, e, p) {
		t.Fatal("counted expired haste")
	}
	f.Haste = 2
	if !f.allowBasic(healer, e, p) {
		t.Fatal("missed safe hasted attack")
	}
	f.Haste = 0
	f.markCast(e, "blast", 2.2, 2, f.anchor())
	k := (j + 1) % len(f.Foes)
	add := &f.Foes[k]
	original := *add
	add.Chasing, add.HP = true, 50
	f.markCast(add, "blast", .8, 2, f.Members[striker])
	if f.allowBasic(healer, e, p) {
		t.Fatal("ignored earlier overlapping blast")
	}
	*add = original
	hp := e.HP
	f.fight(combatStep)
	if f.Attack[healer] <= 0 || e.HP >= hp {
		t.Fatal("missed safe attack after handoff", f.decisions, f.Attack)
	}
	for range 43 {
		f.fight(combatStep)
	}
	if !slices.ContainsFunc(f.events, func(event fieldEvent) bool {
		return event.Actor == "2" && event.Kind == "mend" && !event.Passive && event.Amount < 0
	}) {
		t.Fatal("healer was not ready on impact", f.decisions, f.Attack, e.Remaining, f.events)
	}
}

func TestProfileHealerDamageHandoff(t *testing.T) {
	f, j := veteranGuardian(t)
	e := &f.Foes[j]
	e.Chasing, e.Threat[tank] = true, 1000
	f.handoff(healer)
	p := f.profilePair(healer).Boss
	p.Moves, p.Cooldowns, p.Heal = []string{}, "hold", 0
	p.Damage, p.Avoid, p.Threat, p.Mana = true, true, 90, 35
	setProfile(t, f, healer, "boss", p)
	f.handoff(tank)
	f.Attack = [3]float64{20, 20, 0}
	f.Cooldowns["spark"] = 20
	f.markCast(e, "blast", .8, 2, f.anchor())
	f.Mana[healer] = 30
	if f.allowBasic(healer, e, p) || f.decisions[healer] != "Saving mana" {
		t.Fatal("ignored the damage reserve", f.decisions)
	}
	f.Mana[healer] = 100
	e.Threat[tank] = 0
	if f.allowBasic(healer, e, p) || f.decisions[healer] != "Waiting for tank" {
		t.Fatal("attacked before the tank", f.decisions)
	}
	e.Threat[tank] = 1000
	support := p
	support.Damage = false
	if f.allowBasic(healer, e, support) || f.decisions[healer] != "Support only" {
		t.Fatal("ignored support-only mode", f.decisions)
	}
	hp := e.HP
	f.fight(combatStep)
	if f.Attack[healer] <= 0 || e.HP >= hp || f.decisions[healer] != "Attacking" {
		t.Fatal("saved an attack for disabled healing", f.decisions, f.Attack, e.Remaining)
	}
}

func TestProfileWildfireThreatAtImpact(t *testing.T) {
	for _, mode := range []string{"avoid", "safe", "stunned", "manual", "risk"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			p := f.profilePair(striker).Normal
			p.Cooldowns, p.Avoid, p.Threat = "ready", mode != "risk", 99
			setProfile(t, f, striker, "normal", p)
			skill := f.readinessAt(f.ability(f.tacticSkill("spark")), e, true)
			if skill.Reason != "" || skill.Duration <= 0 {
				t.Fatal("expected a ready Wildfire cast", skill)
			}
			_, strike := f.projectAttack(striker, e, f.sparkPower(striker, f.heroLevel(f.Lineup[striker])), "spark")
			e.Threat[tank] = strike + 1 - tankThreat
			switch mode {
			case "safe":
				e.Threat[tank] += 8
			case "stunned":
				e.Stun = skill.Duration
			}
			instant := skill
			instant.Duration = 0
			if f.safeStrikeTarget(striker, p, instant, e, e) != e {
				t.Fatal("instant damage should still be safe", e.Threat, strike)
			}
			mana, hp := f.Mana[striker], e.HP
			if mode == "manual" {
				f.cast("spark")
			} else {
				f.assist(combatStep, e)
			}
			if mode == "avoid" && !f.channeling(striker) {
				if f.Mana[striker] != mana || f.Cooldowns["spark"] > 0 || f.decisions[striker] != "Holding for threat" {
					t.Fatal("holding spent resources or gave no reason", f.Mana, f.Cooldowns, f.decisions)
				}
				return
			}
			if !f.channeling(striker) || f.Mana[striker] != mana-float64(skill.Cost) {
				t.Fatal("expected one paid Wildfire", f.Mana, f.decisions)
			}
			for elapsed := 0.; elapsed+impactTolerance < skill.Duration; elapsed += combatStep {
				f.fight(combatStep)
			}
			if e.HP >= hp || f.channeling(striker) {
				t.Fatal("Wildfire did not land")
			}
			if mode == "avoid" {
				t.Fatalf("unsafe Wildfire spent mana, resulting threat %v, victim %d", e.Threat, f.leadingThreat(e, false))
			}
			if (f.leadingThreat(e, false) == tank) != (mode == "safe" || mode == "stunned") {
				t.Fatal("unexpected threat leader", e.Threat)
			}
		})
	}
}

func TestProfileControlAtImpact(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		bind, stun, cast, delay float64
	}{
		{"root expires", .1, 0, 0, 1.1},
		{"stun expires", 0, .1, 0, 1.1},
		{"cast finishes", 0, 0, .1, 1.1},
		{"stun pauses cast", .1, .1, .15, .2},
		{"root outlasts cast", 1.2, 0, 0, 1.1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := profileParty(t)
			e.Bind, e.Stun, e.Remaining = tc.bind, tc.stun, tc.cast
			e.Threat[tank] = 100
			preview := *e
			preview.forecastThreat(tc.delay)
			for remaining := tc.delay; remaining > impactTolerance; remaining -= combatStep {
				f.advanceFoe(0, combatStep)
			}
			if preview.Threat != e.Threat || (preview.Bind > 0) != (e.Bind > 0) || (preview.Stun > 0) != (e.Stun > 0) || (preview.Remaining > 0) != (e.Remaining > 0) {
				t.Fatalf("forecast root/stun/cast/threat %g %g %g %v, live %g %g %g %v", preview.Bind, preview.Stun, preview.Remaining, preview.Threat, e.Bind, e.Stun, e.Remaining, e.Threat)
			}
		})
	}
}

func TestProfileBlastWaveWindow(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(1190)
	for _, local := range []int{0, 3, 5} {
		for range 5 {
			trainNode(t, f, "rook", talentIndex(1, local))
		}
	}
	f, e := startProfileFight(t, f)
	p := f.profilePair(striker).Normal
	p.Avoid, p.Threat = true, 99
	skill := f.ability(f.tacticSkill("spark"))
	base := f.sparkPower(striker, f.heroLevel("rook"))
	_, damage := f.projectAttack(striker, e, base, "spark")
	e.Threat[tank] = damage + 1 - tankThreat
	for remaining := skill.Duration; remaining > impactTolerance; remaining -= combatStep {
		e.Threat[tank] /= 1 - combatStep*.16
	}
	e.Bind = skill.Duration + combatStep
	if f.safeStrikeTarget(striker, p, skill, e, e) == e {
		t.Fatal("Blast wave would pull aggro while the root holds")
	}
	e.Bind = .1
	before := *e
	if f.safeStrikeTarget(striker, p, skill, e, e) != e {
		t.Fatal("Wildfire should be safe after the root expires")
	}
	if e.Bind != before.Bind || e.Threat != before.Threat {
		t.Fatal("forecast changed the live target")
	}
}

func TestProfileWeaknessAtImpact(t *testing.T) {
	f, e := profileParty(t)
	p := f.profilePair(striker).Normal
	p.Cooldowns, p.Avoid, p.Threat = "ready", true, 99
	setProfile(t, f, striker, "normal", p)
	skill := f.ability(f.tacticSkill("spark"))
	e.Stun = skill.Duration + 1
	base := f.sparkPower(striker, f.heroLevel(f.Lineup[striker]))
	full, threat := f.projectAttack(striker, e, base, "spark")
	f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: .1}
	weak, lowered := f.projectAttack(striker, e, base, "spark")
	e.Threat[tank] = (threat+lowered)/2 - tankThreat
	if weak >= full || !f.threatSafe(striker, p, e, base, "spark") {
		t.Fatal("instant attack should be safe during weakness")
	}
	mana := f.Mana[striker]
	f.assist(combatStep, e)
	if f.channeling(striker) || f.Mana[striker] != mana || f.Cooldowns["spark"] > 0 || f.Afterlife.Remaining != .1 {
		t.Fatal("committed an unsafe spell or changed recovery in preview")
	}
	f.Afterlife.Remaining = skill.Duration + .2
	f.assist(combatStep, e)
	if !f.channeling(striker) {
		t.Fatal("unnecessarily held safe spell")
	}
	hp := e.HP
	for elapsed := 0.; elapsed+impactTolerance < skill.Duration; elapsed += combatStep {
		f.fight(combatStep)
	}
	if hp-e.HP != weak || f.leadingThreat(e, false) != tank {
		t.Fatal("weakened cast did not match projection", hp-e.HP, weak, e.Threat)
	}
}

func TestProfileWeaknessSecondaryTargets(t *testing.T) {
	for _, kind := range []string{"bloom", "spark"} {
		t.Run(kind, func(t *testing.T) {
			var f *fieldSession
			var primary *foeState
			i := healer
			if kind == "bloom" {
				f, primary = supportParty(t, "oren")
			} else {
				f = fresh(t)
				f.unlock("kest")
				f.unlock("mira")
				f, primary = startProfileFight(t, f)
				i = striker
			}
			primary.Threat[tank] = 500
			add := &f.Foes[1]
			add.point, add.Chasing, add.HP, add.MaxHP = primary.point, true, 900, 900
			add.Stun = 3
			level := f.heroLevel(f.Lineup[i])
			base := bloomPower(level)
			if kind == "spark" {
				base = 15 + level*2
			}
			_, full := f.projectAttack(i, add, base, kind)
			f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: .12}
			_, weak := f.projectAttack(i, add, base, kind)
			add.Threat[i] = 12
			add.Threat[tank] = add.Threat[i] + (full+weak)/2 - tankThreat
			p := f.profilePair(i).Normal
			p.Damage, p.Avoid, p.Threat = true, true, 99
			safe := func(delay float64) bool {
				if kind == "bloom" {
					return f.safeBloomAfter(i, p, delay)
				}
				target, blocked := f.chainTarget(primary, i, base, &p, f.talentBalance(i), delay)
				return !blocked && target == add
			}
			before := partyFractions(f)
			if !safe(.10) || safe(.11) || !safe(0) || before != partyFractions(f) || f.Afterlife.Remaining != .12 {
				t.Fatal("failed to distinguish hits on opposite sides of the recovery tick")
			}
		})
	}
}

func TestProfileGuardedAtImpact(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(5020)
	for _, local := range []int{0, 12, 13, 14, 15} {
		for range f.rules.Mastery.Trees.Ranks[local] {
			trainNode(t, f, "rook", talentIndex(2, local))
		}
	}
	f, e := startProfileFight(t, f)
	skill := f.ability(f.tacticSkill("spark"))
	p := f.profilePair(striker).Normal
	p.Avoid, p.Threat = true, 99
	e.Stun = skill.Duration + 1
	base := f.sparkPower(striker, f.heroLevel("rook"))
	f.Equipment = append(f.Equipment, fieldItem{OwnerID: "rook", Slot: "main_hand", Equipped: true, Power: 30})
	_, normal := f.projectAttack(striker, e, base, "spark")
	f.Shield = skill.Duration + combatStep
	_, guarded := f.projectAttack(striker, e, base, "spark")
	e.Threat[tank] = normal/.99 + .001 - tankThreat
	if guarded <= normal || f.safeStrikeTarget(striker, p, skill, e, e) != nil {
		t.Fatal("ignored Corona while guard lasts through impact", guarded, normal)
	}
	f.Shield = .2
	if f.safeStrikeTarget(striker, p, skill, e, e) != e || f.Shield != .2 {
		t.Fatal("reserved threat for a guard expiring before impact")
	}
}
