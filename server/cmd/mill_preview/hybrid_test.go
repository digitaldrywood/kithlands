package main

import (
	"os"
	"path/filepath"
	"testing"
)

func mixedParty(t *testing.T) *fieldSession {
	t.Helper()
	f := marchingTrio(t)
	equipMixedParty(t, f)
	f.awardXP(350)
	f.rest(&f.Progress)
	if !f.signatures() {
		t.Fatal("missing signatures")
	}
	return f
}

func equipMixedParty(t *testing.T, f *fieldSession) {
	t.Helper()
	f.ClassChoices = map[string]string{"kest": "anchor", "brin": "song", "alden": "oath"}
	f.Lineup = [3]string{"kest", "brin", "alden"}
	for _, id := range f.Lineup {
		f.Unlocked[id] = true
	}
	if err := f.loadRoster(&f.fieldRoster, 3); err != nil {
		t.Fatal(err)
	}
	f.stowArmor()
}
func TestHybridIntercede(t *testing.T) {
	f := mixedParty(t)
	f.Progress.HP[striker] = 1
	forecast := f.mendAmounts(healer, f.level(), true, false)
	f.castMend(f.level(), false)
	key := "intercede:brin"
	if f.Progress.HP[striker] != 1+forecast[striker] || forecast[striker] != 7+f.level() || f.Shield != 0 || f.Cooldowns[key] != 5 {
		t.Fatal(f.Progress.HP, forecast, f.Shield, f.Cooldowns)
	}
	file := filepath.Join(t.TempDir(), "intercede.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if g.absorbIntercede(tank, 13) != 13 || g.absorbIntercede(striker, 13) != 5 || g.absorbIntercede(striker, 13) != 13 {
		t.Fatal("expected one protected hit on the injured ally after reload", g.Cooldowns)
	}
	f.resetActions()
	if f.Cooldowns[key] != 0 {
		t.Fatal("lingering protection")
	}
}

func TestOathkeeperDeadlines(t *testing.T) {
	f, late := startProfileFight(t, mixedParty(t))
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	f.warp(point{})
	f.Members[striker] = point{X: 4}
	f.Members[healer] = point{Z: 3}
	early := &f.Foes[1]
	early.Chasing = true
	f.markCast(late, "late", 3, 1, f.Members[tank])
	f.markCast(early, "early", 2, 1, f.Members[striker])
	if got := f.exposedAlly(healer, 1); got != striker {
		t.Fatal("did not prioritize the earlier impact", got)
	}
	if got := f.exposedAlly(healer, 2); got != tank {
		t.Fatal("protection cannot land before the early impact", got)
	}
	key := "intercede:" + f.Lineup[striker]
	for _, margin := range []float64{0, combatStep / 2, combatStep} {
		f.Cooldowns[key] = early.Remaining + margin
		want := striker
		if margin >= combatStep {
			want = tank
		}
		if got := f.exposedAlly(healer, 1); got != want {
			t.Errorf("Intercede margin %g targeted %d, want %d", margin, got, want)
		}
	}
	delete(f.Cooldowns, key)
	f.Shield = 2.5
	if got := f.exposedAlly(healer, 1); got != tank {
		t.Fatal("ignored current shield", got)
	}
	f.Shield = 4
	if got := f.exposedAlly(healer, 1); got != -1 {
		t.Fatal("both impacts are already covered", got)
	}
	f.Shield = 0
	late.Remaining = 9
	early.Remaining = 1 + f.veilDuration(healer) - combatStep/2
	if got := f.exposedAlly(healer, 1); got != -1 {
		t.Errorf("premature Intercede for %d", got)
	}
	early.Remaining -= combatStep
	if got := f.exposedAlly(healer, 1); got != striker {
		t.Fatal("missed safe Intercede", got)
	}
	early.Remaining, late.Remaining = 8, 9
	if got := f.exposedAlly(healer, 1); got != -1 {
		t.Fatal("protection would expire before impact", got)
	}
}

func TestOathkeeperRescue(t *testing.T) {
	for _, automatic := range []bool{true, false} {
		f, e := startProfileFight(t, mixedParty(t))
		f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
		f.warp(point{})
		e.point = point{X: 1}
		f.world.Patrols[0].point = e.point
		f.Members[striker] = point{X: 4}
		f.Progress.HP[tank], f.Progress.HP[striker] = 1, 6
		level := f.heroLevel(f.Lineup[healer])
		amount := f.mendAmounts(healer, level, true, automatic)[striker]
		hp := f.healthAfterMend(healer, striker, amount)
		f.markCast(e, "Strike", 1, 1, f.Members[striker])
		e.Level = 3
		for f.incomingDamage(e, striker, f.announcedPower(e), true, false) < hp {
			e.Level++
			if e.Level > 50 {
				t.Fatal("could not create a lethal impact")
			}
		}
		f.castMend(level, automatic)
		if f.Progress.HP[striker] != hp || (f.Cooldowns["intercede:brin"] > 0) != automatic {
			t.Fatal("incorrect protection after group heal", automatic, hp, f.Progress.HP, f.Cooldowns)
		}
		f.advanceFoe(0, e.Remaining)
		if (f.Progress.HP[striker] > 0) != automatic || f.Cooldowns["intercede:brin"] > 0 {
			t.Fatal("expected Intercede to save the striker", automatic, f.Progress.HP, f.Cooldowns)
		}
	}
}

func TestOathkeeperAnticipation(t *testing.T) {
	for _, counter := range []bool{false, true} {
		f, e := startProfileFight(t, mixedParty(t))
		if !counter {
			f.Cooldowns["interrupt"], f.Cooldowns["guard"] = 7, 7
		}
		f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
		f.warp(point{})
		e.point, e.Chasing, f.Target = point{X: 1}, true, e.ID
		f.Members[striker] = point{X: 4}
		f.Members[healer] = point{Z: 3}
		p := f.profilePair(healer).Normal
		p.Heal = 60
		p.Moves = []string{"mend"}
		setProfile(t, f, healer, "normal", p)
		f.Progress.HP[tank]--
		f.markCast(e, "incoming", 2.4, 1, f.Members[striker])
		f.assist(.1, e)
		if f.Support[healer].ID != "mend" {
			t.Fatal("minor injury masked the exposed ally", f.Support, f.decisions)
		}
		f.handoff(healer)
		for left := f.Support[healer].Remaining; left > impactTolerance; left -= combatStep {
			step := min(left, combatStep)
			f.advanceFoe(0, step)
			f.assist(step, e)
		}
		if counter {
			if e.Remaining > 0 || f.Cooldowns["intercede:kest"] <= 0 || f.Cooldowns["intercede:brin"] > 0 {
				t.Fatal("did not retarget after interrupt", e.Remaining, f.Cooldowns)
			}
			continue
		}
		if f.Cooldowns["intercede:brin"] <= 0 || f.Cooldowns["intercede:kest"] != 0 {
			t.Fatal("lost protection after handoff", f.Cooldowns)
		}
		if f.exposedAlly(healer, 0) != -1 {
			t.Fatal("spent protection twice")
		}
		f.clearIntercede()
		f.Progress.HP[tank] = 1
		f.castMend(f.level(), true)
		if f.Cooldowns["intercede:kest"] <= 0 {
			t.Fatal("ignored a critical patient")
		}
		f.clearIntercede()
		f.Progress.HP[tank] = f.member(f.Progress, tank).MaxHP - 1
		f.castMend(f.level(), false)
		if f.Cooldowns["intercede:kest"] <= 0 {
			t.Fatal("changed direct control")
		}
	}
}

func TestHybridControlAndTempo(t *testing.T) {
	f := mixedParty(t)
	f.Leader = striker
	if f.frame(true).CanTrackEnemies {
		t.Fatal("skald inherited hunter tracking")
	}
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	f.Foes = f.Foes[:5]
	for j := range f.Foes {
		e := &f.Foes[j]
		e.point = point{X: 1 + float64(j)*.25}
		e.HP, e.MaxHP = 900, 900
		e.Chasing, e.Returning = j != 2, j == 3
	}
	f.Foes[4].X = 6
	f.castSpark(&f.Foes[0], f.level(), false)
	if f.Haste != 3 || f.Foes[0].HP >= 900 || f.Foes[1].HP != 900 {
		t.Fatal("expected haste instead of a second hit", f.Haste)
	}
	f.castSlash(&f.Foes[0])
	frame := f.frame(false)
	if cues := signatureCues(frame); len(cues) != 2 {
		t.Fatalf("wanted one cue each for Quickstep and multi-target Lockdown, got %+v", cues)
	}
	for j, e := range f.Foes {
		if frame.Enemies[j].Lockdown != e.Bind {
			t.Fatalf("incorrect Lockdown marker on %d", j)
		}
		if (e.Bind == 2.5) != (j < 2) || j >= 2 && e.Bind != 0 {
			t.Fatalf("unexpected bind on %d: %v", j, e.Bind)
		}
	}
	if f.Shield != 0 || f.Foes[2].Chasing {
		t.Fatal("lockdown granted a ward or pulled a bystander")
	}
}

// Replay a late encounter with all three signatures available. Export only
// to a new file when requested by a local playtester.
func TestHybridDrill(t *testing.T) {
	f := stewardParty(t)
	f.Profiles = nil
	equipMixedParty(t, f)
	if os.Getenv("KITHLANDS_REGALIA") == "1" {
		for _, owner := range f.Lineup {
			f.rollGear(f.classPiece(f.hero(owner), "main_hand").ID, 3)
			weapon := &f.Equipment[len(f.Equipment)-1]
			weapon.PackID, weapon.OwnerID, weapon.Equipped = "", owner, true
			if f.fitted(*weapon).Name == "" || f.fitted(*weapon).Form != f.hero(owner).StarterProp {
				t.Fatalf("missing weapon for %s", owner)
			}
		}
	}
	if os.Getenv("KITHLANDS_BULWARK") == "1" {
		owner := f.Lineup[tank]
		f.rollGear(f.classPiece(f.hero(owner), "off_hand").ID, 3)
		shield := &f.Equipment[len(f.Equipment)-1]
		shield.PackID, shield.OwnerID, shield.Equipped = "", owner, true
		if f.fitted(*shield).Form != "Craghammer" {
			t.Fatal("missing Ironbound bulwark")
		}
	}
	f.Lock.Captains = f.Lineup
	for i := range f.Progress.Size {
		pair := f.profilePair(i)
		setProfile(t, f, i, "boss", pair.Boss)
	}
	f.rest(&f.Progress)
	f.Progress.HP[tank] -= 35
	f.Target = "lock_captain"
	f.foe(f.Target).HP = f.foe(f.Target).MaxHP
	// Start in the formation players will use, without advancing enemy
	// attacks, spending mana or ticking the practice cooldowns.
	settleParty(t, f)
	file := filepath.Join(t.TempDir(), "hybrids.json")
	dest := os.Getenv("KITHLANDS_HYBRID_FIXTURE")
	if dest != "" {
		dir, err := os.MkdirTemp(filepath.Dir(dest), ".hybrids-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		file = filepath.Join(dir, "party.json")
	}
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(g, fieldCommand{Init: true})
	if v.Creating || !v.Combat || !g.signatures() || g.Lineup != f.Lineup {
		t.Fatal("unable to resume practice encounter")
	}
	for _, i := range []int{striker, healer} {
		d := g.foe(g.Target).dist(g.Members[i])
		if d < 4.5 || d >= g.attackReach(i) || !g.mesh.clear(g.foe(g.Target).point, g.Members[i]) {
			t.Fatal("practice should start on a clear firing lane", i, d)
		}
	}
	for j := range 100 {
		cmd := fieldCommand{}
		if j%24 == 0 {
			who := (j / 24) % 3
			cmd.Leader = &who
		}
		pulse(g, cmd)
	}
	if dest != "" {
		if err := os.Link(file, dest); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHybridApprentices(t *testing.T) {
	for _, pair := range []struct{ hero, id, skill string }{{"kest", "anchor", "slash"}, {"brin", "song", "spark"}, {"alden", "oath", "mend"}} {
		t.Run(pair.id, func(t *testing.T) {
			f := fresh(t)
			f.creating = true
			v := f.creationStep(fieldCommand{Action: "create:" + pair.hero + ":" + pair.id})
			if v.Creating || v.Level != 1 {
				t.Fatal(v.Message)
			}
			f.awardXP(f.rules.Levels[f.rules.ApprenticeLevel-1])
			rank := f.rules.Apprentice[pair.id]
			found := false
			for _, skill := range f.frame(false).Skills {
				if skill.ID == pair.skill && skill.Basic && skill.Learned && skill.Name == rank.Name && !skill.AOE {
					found = true
				}
			}
			if !found {
				t.Fatal("missing single-target rank", rank)
			}
			target := &f.Foes[0]
			target.HP, target.MaxHP = 100, 100
			target.point = f.Members[0]
			f.Attack[0] = 2
			f.Progress.HP[0] = 1
			f.resolveCast(pair.skill, target)
			switch pair.id {
			case "anchor":
				if target.Bind != rank.Seconds || f.Shield > 0 {
					t.Fatal(target.Bind, f.Shield)
				}
			case "song":
				if f.Attack[0] != 2-rank.Seconds || f.Haste > 0 {
					t.Fatal(f.Attack, f.Haste)
				}
			case "oath":
				if f.Progress.HP[0] <= 1 || f.absorbIntercede(0, 8) != 5 {
					t.Fatal(f.Progress.HP, f.Cooldowns)
				}
			}
		})
	}
}

// A solo bow user and a stone thrower start on the same open patrol lane.
// Neither should cross the gap to deliver a basic attack.
func TestRangedExchange(t *testing.T) {
	f := fresh(t)
	f.ClassChoices = map[string]string{"alden": "chain"}
	if err := f.loadRoster(&f.fieldRoster, 1); err != nil {
		t.Fatal(err)
	}
	f.stowArmor()
	f.rest(&f.Progress)
	e := f.foe("watch")
	f.warp(e.add(point{X: 5.4}))
	e.Chasing = true
	e.Hits = 2
	e.Timer = 1.1
	f.Target = e.ID
	f.Attack[0] = 2
	initial := f.anchor()
	file := filepath.Join(t.TempDir(), "lane.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	shots := map[string]bool{}
	for n := range 32 {
		v := pulse(g, fieldCommand{Init: n == 0})
		if v.Focus == nil || v.Focus.ShotReach != g.rules.Foes["goblin"].Reach || !v.Focus.Clear || v.Focus.Distance < 5 || g.anchor() != initial {
			t.Fatalf("lost ranged shot at %d: %+v", n, v.Focus)
		}
		for _, ev := range v.Events {
			shots[ev.Projectile] = true
		}
	}
	if !shots["arrow"] || !shots["stone"] {
		t.Fatal("missing ranged exchange", shots)
	}
	if dest := os.Getenv("KITHLANDS_LANE_FIXTURE"); dest != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer out.Close()
		if _, err = out.Write(data); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRicochetDrill(t *testing.T) {
	ricochetDrill(t, false)
}

func TestRicochetRelay(t *testing.T) {
	ricochetDrill(t, true)
}

func ricochetDrill(t *testing.T, relay bool) {
	t.Helper()
	f := marchingTrio(t)
	f.unlock("kest")
	f.swap("kest")
	f.awardXP(510)
	trainCore(t, f, "kest")
	pulse(f, fieldCommand{Action: f.talentFrame("kest").Techniques[1].Action})
	f.rest(&f.Progress)
	first := f.foe("watch")
	f.Leader, f.Target = striker, first.ID
	second := f.foe("archer")
	second.point = first.add(point{Z: 3})
	last := first
	foes := []*foeState{first, second}
	if relay {
		last = f.foe("briar")
		first.point = point{X: 50, Z: 4}
		second.point = point{X: 47, Z: 5}
		last.point = point{X: 45, Z: 7}
		foes = append(foes, last)
	}
	runProjectileDrill(t, f, foes, func(events []fieldEvent) {
		var hits []string
		for _, ev := range events {
			if ev.Actor == "1" && ev.Projectile == "arrow" {
				hits = append(hits, ev.Target)
			}
		}
		if len(hits) != 3 || hits[0] != first.ID || hits[1] != second.ID || hits[2] != last.ID {
			t.Fatalf("expected Third flight to end on %s, got %v", last.ID, hits)
		}
	})
}

func TestCinderDrill(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(510)
	trainCore(t, f, "rook")
	pulse(f, fieldCommand{Action: f.talentFrame("rook").Techniques[0].Action})
	f.rest(&f.Progress)
	foes := []*foeState{f.foe("watch"), f.foe("archer"), f.foe("briar")}
	foes[0].point = point{X: 48, Z: 5}
	foes[1].point = point{X: 47, Z: 2}
	foes[2].point = point{X: 45, Z: 7}
	f.Leader, f.Target = striker, foes[0].ID
	runProjectileDrill(t, f, foes, func(events []fieldEvent) {
		if len(events) < 4 || events[0].Target != foes[0].ID || events[0].Projectile != "ember" || events[0].BounceFrom != "" {
			t.Fatalf("missing Wildfire or follow-ups: %+v", events)
		}
		for j, link := range events[1:3] {
			if link.Kind != "link" || link.Actor != events[0].Actor || link.Target != foes[j+1].ID || link.Projectile != "ember" || link.BounceFrom != events[0].Target || link.Amount <= 0 {
				t.Fatalf("bad Cinder rain branch: %+v", events)
			}
		}
		if events[3].Kind != "technique" {
			t.Fatalf("missing Cinder rain confirmation: %+v", events)
		}
	})
}

func runProjectileDrill(t *testing.T, f *fieldSession, foes []*foeState, verify func([]fieldEvent)) {
	t.Helper()
	first := foes[0]
	f.warp(first.add(point{X: 5.4}))
	for _, e := range foes {
		if len(foes) == 3 {
			e.Bind = 12
		}
		e.Chasing, e.Timer, e.Hits = true, 12, 2
		e.Threat[tank] = 400
	}
	f.Attack = [3]float64{12, 12, 12}
	dir := t.TempDir()
	dest := os.Getenv("KITHLANDS_RICOCHET_FIXTURE")
	if dest != "" {
		work, err := os.MkdirTemp(filepath.Dir(dest), ".ricochet-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(work)
		dir = work
	}
	file := filepath.Join(dir, "ricochet.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	pulse(g, fieldCommand{Init: true})
	for range 30 {
		pulse(g, fieldCommand{})
	}
	if g.Leader != striker || g.Target != first.ID {
		t.Fatal("lost starting target or shooter")
	}
	if g.Progress.HP != f.Progress.HP {
		t.Fatal("party damaged before projectile drill", f.Progress.HP, g.Progress.HP)
	}
	v := pulse(g, fieldCommand{Action: "spark"})
	if !v.Combat {
		t.Fatal("drill must start in combat")
	}
	var events []fieldEvent
	for range 18 {
		for i, ev := range v.Events {
			if ev.Actor == "1" && ev.Kind == "spark" {
				events = v.Events[i:]
				break
			}
		}
		if len(events) > 0 {
			break
		}
		v = pulse(g, fieldCommand{})
	}
	if g.Progress.HP != f.Progress.HP {
		t.Fatal("enemy attacks interfered with projectile drill", f.Progress.HP, g.Progress.HP)
	}
	verify(events)
	if dest != "" {
		if err := os.Link(file, dest); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHybridBloomThreatCarry(t *testing.T) {
	f, first := supportParty(t, "oren")
	add := &f.Foes[1]
	add.point, add.Chasing, add.Threat = first.point, true, first.Threat
	add.HP, add.MaxHP = first.HP, first.MaxHP
	track := f.Masteries["oren"]
	track.Lessons[f.rules.Mastery.Trees.Classes["bloom"].Slot] = 1
	f.Masteries["oren"] = track
	f.Equipment = append(f.Equipment, fieldItem{OwnerID: "oren", Slot: "main_hand", Equipped: true, Power: 9})
	level := f.heroLevel("oren")
	power, _, _ := f.bonus(healer)
	if base := bloomPower(level) + power; base != 33 || f.talent(healer, "bloom") != .07 {
		t.Fatal("expected Root surge on a 33 damage bloom", base)
	}
	p := f.profilePair(healer).Normal
	p.Avoid, p.Damage, p.Threat = true, true, 70
	add.Threat[tank] = 50 - tankThreat
	before := partyFractions(f)
	if f.safeBloom(healer, p) || f.decisions[healer] != "Holding for threat" {
		t.Error("ignored the second target's rounded bonus")
	}
	add.Threat[tank] += 2
	if !f.safeBloom(healer, p) || partyFractions(f) != before {
		t.Fatal("rechecking a safe bloom changed its damage")
	}
	f.castMend(level, false)
	if first.MaxHP-first.HP != 35 || add.MaxHP-add.HP != 36 {
		t.Fatal("unexpected bloom sequence", first.MaxHP-first.HP, add.MaxHP-add.HP)
	}
}

func TestHybridIntercedeScaling(t *testing.T) {
	f := marchingTrio(t)
	equipMixedParty(t, f)
	trainToVeteranLevel(f, 50)
	if f.heroLevel(f.Lineup[healer]) != 50 || !f.signatures() {
		t.Fatal("expected level 50 Oathkeeper with Intercede")
	}
	f.rest(&f.Progress)
	f.Progress.HP[tank] = 2
	f.castMend(50, false)
	cards := f.boonCards()
	const detail = "Blocks 50% of the next hit or 8 damage, whichever is greater. At least 1 damage gets through."
	if len(cards) != 1 || cards[0].Name != "Intercede" || cards[0].Description != detail || f.hero(f.Lineup[healer]).Description != "Heal the party and shield the most injured ally. Block 50% of one hit (min 8)." {
		t.Fatalf("unexpected Intercede description %+v", cards)
	}
	for _, tc := range []struct{ hit, want int }{{1, 1}, {8, 1}, {13, 5}, {16, 8}, {17, 8}, {100, 50}, {500, 250}} {
		hits := impactDamage{total: tc.hit + 20, first: tc.hit, firstAt: 1}
		if got := f.predictedDamage(tank, hits.firstAt, hits); got != tc.want+20 {
			t.Fatalf("Intercede forecast for %d then 20 was %d", tc.hit, got)
		}
		if got := f.intercedeDamage(tc.hit); got != tc.want {
			t.Fatalf("Intercede reduced %d to %d, want %d", tc.hit, got, tc.want)
		}
	}
	if f.absorbIntercede(tank, 100) != 50 || f.absorbIntercede(tank, 100) != 100 {
		t.Fatal("Intercede should protect exactly one hit")
	}
}

func TestHybridShieldEvents(t *testing.T) {
	for _, tc := range []struct {
		name           string
		percent, power int
		heavy, lethal  bool
	}{
		{"Pledge", 35, 12, false, false},
		{"Intercede", 50, 50, true, false},
		{"IntercedeOverkill", 50, 50, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			equipMixedParty(t, f)
			level := f.rules.ApprenticeLevel
			if tc.heavy {
				level = 50
				trainToVeteranLevel(f, level)
				if f.heroLevel(f.Lineup[healer]) != level || !f.signatures() {
					t.Fatal("expected level 50 Intercede")
				}
			}
			f.rest(&f.Progress)
			f.Progress.HP[tank] = 2
			f.castMend(level, false)
			f.Progress.HP[tank] = f.member(f.Progress, tank).MaxHP
			if tc.lethal {
				f.Progress.HP[tank] = 2
			}
			foe := &f.Foes[0]
			for i := range 2 {
				incoming := f.incomingDamage(foe, tank, tc.power, tc.heavy, false)
				absorbed := 0
				if i == 0 {
					absorbed = (incoming*tc.percent + 50) / 100
					if absorbed == 0 || tc.heavy && absorbed <= 8 {
						t.Fatalf("insufficient incoming damage %d", incoming)
					}
				}
				hp := f.Progress.HP[tank]
				lost := min(hp, incoming-absorbed)
				f.events = nil
				f.applyHit(foe, tank, tc.power, tc.heavy, "", -1)
				if len(f.events) != 1 || f.events[0].Kind != "hit" || f.events[0].Absorbed != absorbed || f.events[0].Amount != lost || f.Progress.HP[tank] != hp-lost {
					t.Fatalf("hit %d expected %d absorbed and %d lost from %d HP, got %+v and %d HP", i, absorbed, lost, hp, f.events, f.Progress.HP[tank])
				}
				if (incoming-absorbed > hp) != tc.lethal {
					t.Fatalf("unexpected overkill for %d damage against %d HP", incoming-absorbed, hp)
				}
				if tc.lethal {
					break
				}
			}
		})
	}
}

func TestHybridPledgeScaling(t *testing.T) {
	f := marchingTrio(t)
	equipMixedParty(t, f)
	f.Progress.HP[tank] = 2
	f.castMend(f.rules.ApprenticeLevel, false)
	cards := f.boonCards()
	if len(cards) != 1 || cards[0].Name != "Pledge" || cards[0].Description != "Reduces the next hit by 35%." {
		t.Fatalf("unexpected Pledge card %+v", cards)
	}
	for _, tc := range []struct{ hit, want int }{{1, 1}, {8, 5}, {10, 6}, {20, 13}, {100, 65}, {500, 325}} {
		hits := impactDamage{total: tc.hit + 20, first: tc.hit, firstAt: 1}
		if got := f.predictedDamage(tank, hits.firstAt, hits); got != tc.want+20 {
			t.Fatalf("Pledge forecast for %d then 20 was %d", tc.hit, got)
		}
		if got := f.intercedeDamage(tc.hit); got != tc.want {
			t.Fatalf("Pledge reduced %d to %d, want %d", tc.hit, got, tc.want)
		}
	}
	if f.absorbIntercede(tank, 100) != 65 || f.absorbIntercede(tank, 100) != 100 {
		t.Fatal("Pledge should protect exactly one hit")
	}
}

func TestOathkeeperTalentRescue(t *testing.T) {
	f := mixedParty(t)
	trainNode(t, f, "alden", 0)
	f.talentDelta(healer, spellHealing, 49, .01, true)
	e := positionParty(f, point{X: 1})
	f.Members[striker] = point{X: 4}
	f.markCast(e, "Strike", .5, 1, f.Members[striker])
	level := f.heroLevel(f.Lineup[healer])
	base := f.baseHealing(healer, f.mendAmounts(healer, level, true, true)[striker])
	e.Level = 3
	for e.Level < 50 && f.incomingDamage(e, striker, f.announcedPower(e), true, false) < base+6 {
		e.Level++
	}
	damage := f.incomingDamage(e, striker, f.announcedPower(e), true, false)
	f.Progress.HP[tank], f.Progress.HP[striker] = 1, damage-base
	gain := f.projectMend(healer, true, "")
	if gain[striker] != base || gain[tank] != base+1 {
		t.Fatalf("expected tank to receive the rounded point, base %d, gain %v", base, gain)
	}
	f.castMend(level, true)
	if f.Progress.HP[striker] != damage || f.Cooldowns["intercede:brin"] <= 0 {
		t.Fatalf("expected protection for a lethal %d damage after group healing, got HP %v, cooldowns %v", damage, f.Progress.HP, f.Cooldowns)
	}
	f.applyHit(e, striker, f.announcedPower(e), true, e.Cast, 0)
	if f.Progress.HP[striker] <= 0 {
		t.Fatal("Intercede did not save the striker")
	}
}
