package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecallHandoffResume(t *testing.T) {
	for _, companion := range []string{"mira", "rook"} {
		t.Run(companion, func(t *testing.T) {
			f := fresh(t)
			f.addCompanion(companion)
			f, _ = startProfileFight(t, f)
			caster, captain := 1, 0
			pulse(f, fieldCommand{Leader: &caster, Action: "retreat"})
			pulse(f, fieldCommand{Leader: &captain})
			cast := f.Support[1]
			if cast.ID != "retreat" || !cast.Manual || cast.Owner != companion || cast.Remaining <= 0 {
				t.Fatal("recall did not transfer", f.Progress.Message, cast)
			}
			for _, invalid := range []supportCast{
				{Owner: companion, ID: "retreat", fieldCast: cast.fieldCast},
				{Owner: f.Lineup[0], ID: "retreat", Manual: true, fieldCast: cast.fieldCast},
				{Owner: companion, ID: "slash", Manual: true, fieldCast: cast.fieldCast},
			} {
				bad := f.expedition
				bad.Support[1] = invalid
				if err := f.checkExpedition(&bad); err == nil || err.Error() != "invalid companion cast" {
					t.Fatal("expected invalid companion cast", invalid, err)
				}
			}
			path := filepath.Join(t.TempDir(), "duo.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			resumed, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if resumed.Support != f.Support || resumed.Leader != f.Leader || resumed.Cooldowns["retreat"] != f.Cooldowns["retreat"] {
				t.Fatal("recall changed on reload")
			}
			for range 16 {
				pulse(resumed, fieldCommand{})
			}
			if resumed.Support[1].Remaining > 0 || resumed.anchor() != resumed.rules.Spawn || resumed.inBattle() {
				t.Fatal("recall did not return the party to camp")
			}
		})
	}
}

func TestRosterDuringPaidCast(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("oren")
	f.awardXP(300)
	f.Progress.HP[0] = 1
	caster, captain := healer, tank
	pulse(f, fieldCommand{Leader: &caster, Action: "mend"})
	pulse(f, fieldCommand{Leader: &captain})
	paid := f.Support[healer]
	if paid.ID != "mend" || paid.Remaining <= 0 {
		t.Fatal("mend did not transfer", f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "swap:oren"})
	if f.Lineup[healer] != paid.Owner || f.canSwap() {
		t.Fatal("caster was replaced during a paid heal")
	}
	for range 14 {
		pulse(f, fieldCommand{})
	}
	if f.Progress.HP[0] <= 1 || !f.canSwap() {
		t.Fatal("heal did not finish at camp")
	}
	pulse(f, fieldCommand{Action: "swap:oren"})
	if f.Lineup[healer] != "oren" {
		t.Fatal("swap stayed locked after the paid heal")
	}
}

func TestDefeatClearsPendingActions(t *testing.T) {
	f, first := profileParty(t)
	// The first foe remains engaged until the second foe downs the last
	// survivor. No pre-wipe ally cast or hostile target should reach camp.
	second := &f.Foes[1]
	second.point, second.Chasing, second.Returning = first.point, true, false
	f.Progress.HP = [3]int{0, 0, 1}
	f.Leader = 2
	f.Support[2] = supportCast{Owner: f.Lineup[2], ID: "mend", fieldCast: fieldCast{Cast: "Mend", Remaining: .7, Duration: 1}}
	f.posts = map[string]point{f.Lineup[1]: first.point}
	f.Attack[2] = 1
	f.markCast(second, "Last ring", .1, 2, f.anchor())
	f.fight(.1)
	if f.anchor() != f.rules.Spawn || f.inBattle() {
		t.Fatal("not at camp", second)
	}
	if f.Target != "" || f.Support != ([3]supportCast{}) || len(f.posts) != 0 || f.Attack != ([3]float64{}) {
		t.Fatal("combat state at camp", f.Target, f.Support, f.posts, f.Attack)
	}
	file := filepath.Join(t.TempDir(), "camp.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	r, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if r.Target != "" || r.Leader != f.Leader || r.Lineup != f.Lineup || r.Support != f.Support || r.Progress.HP != f.Progress.HP {
		t.Fatal("changed on reload")
	}
}

func downedCompanion(t *testing.T) (*fieldSession, fieldCommand) {
	t.Helper()
	f := marchingTrio(t)
	f.graveyards = true
	f.Progress.HP[healer] = 0
	f.Members[healer] = f.anchor().add(point{X: 2.5})
	return f, fieldCommand{Action: "help-up:" + f.Lineup[healer]}
}

func TestRallyAndWatchCord(t *testing.T) {
	f := stewardParty(t)
	f.Progress.HP[striker] = 0
	cord := f.ancestralAbility()
	f.cast(cord.ID)
	if f.Haste == 0 || f.Cooldowns[cord.ID] != cord.Cooldown {
		t.Fatal("Watch Cord unavailable", f.Progress.Message)
	}
	f.handoff(healer)
	f.startHelp(f.Lineup[striker])
	if !f.rallying {
		t.Fatal("Watch Cord blocked rescue", f.Progress.Message)
	}
	f.advanceHelp(f.rules.Rally.Seconds)
	if f.Cooldowns[cord.ID] != cord.Cooldown || f.Cooldowns[rescueCooldown] != f.rules.Rally.Cooldown {
		t.Fatal("cooldowns collided")
	}
	f.handoff(tank)
	f.Cooldowns[cord.ID] = 0
	if s := f.ancestralAbility(); s.Reason != "" {
		t.Fatal("Rally blocked Watch Cord", s.Reason)
	}
	for _, left := range []float64{12, 100} {
		delete(f.Cooldowns, rescueCooldown)
		f.Cooldowns[cord.ID] = left
		file := filepath.Join(t.TempDir(), "before.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		if left > cord.Cooldown {
			if g.Cooldowns[rescueCooldown] != left || g.Cooldowns[cord.ID] != 0 {
				t.Fatal("lost existing rescue")
			}
		} else if g.Cooldowns[cord.ID] != left || g.Cooldowns[rescueCooldown] != 0 {
			t.Fatal("lost existing cord")
		}
	}
}

func TestStewardRescue(t *testing.T) {
	f := stewardParty(t)
	f.Progress.HP[striker] = 0
	boss := f.foe("lock_captain")
	boss.HP, boss.Timer = 800, 3.5
	f.Target = boss.ID
	f.Members[striker].Z += 2
	f.Members[healer].X += 2
	check := func(frame fieldFrame, slot int, want string) *fieldAid {
		t.Helper()
		a := frame.Party[slot].Aid
		if !frame.Combat || a == nil || a.State != want || frame.Party[slot].HelpUp == "" {
			t.Fatal("expected", want, "got", a, frame.Message)
		}
		return a
	}
	a := check(f.frame(false), striker, "switch")
	next := a.Healer - 1
	if next != healer || a.Detail != f.Company[healer].Name {
		t.Fatal("wrong rescuer", a)
	}
	check(pulse(f, fieldCommand{Leader: &next}), striker, "rally")
	cmd := fieldCommand{Action: "help-up:" + f.Lineup[striker]}
	a = check(pulse(f, cmd), striker, "casting")
	for range 44 {
		frame := pulse(f, fieldCommand{})
		if frame.Party[striker].HP > 0 {
			if frame.Party[striker].Aid != nil || !frame.Combat || boss.HP <= 0 || f.Leader != healer {
				t.Fatal("lost active fight or failed to clear prompt")
			}
			f.hurt(boss, tank, 5000, false)
			wait := check(f.frame(false), tank, "cooldown")
			if wait.Remaining < 119 || wait.Duration != 120 {
				t.Fatal("inconsistent party cooldown", wait)
			}
			return
		}
		current := check(frame, striker, "casting")
		if current.Remaining >= a.Remaining {
			t.Fatal("stalled cast")
		}
		a = current
	}
	t.Fatal("Rook never returned")
}

func checkRecoveryPreview(t *testing.T, m fieldMember) {
	t.Helper()
	want := fmt.Sprintf("Revives with %d / %d HP", (m.MaxHP+3)/4, m.MaxHP)
	if !strings.Contains(m.HelpUp, want) {
		t.Fatal("missing recovery preview", m.HelpUp, want)
	}
}

func TestRallyPositionBeforeSwitch(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.XP = 65
	f.Progress.HP[tank] = 0
	f.Leader = striker
	f.Mana[healer] = 100
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 20}}, []fieldRect{{W: 1, D: 4}})
	f.Members = [3]point{{X: 3}, {X: 3, Z: 1}, {X: -3}}
	f.Foes = f.Foes[:1]
	e := &f.Foes[0]
	e.point, e.Chasing, e.Returning, e.HP = f.anchor(), true, false, 100
	check := func(label string) {
		t.Helper()
		a := f.aidOptions(tank)
		if a.State != "switch" || a.Healer != healer+1 || a.Detail != f.Company[healer].Name+label {
			t.Fatal("incorrect approach cue", a)
		}
	}
	check(" · blocked")
	f.Members[healer] = point{X: 12}
	check(" · too far")
	f.Members[healer] = point{X: 4}
	check("")
}

func TestBattleRally(t *testing.T) {
	for _, mode := range []string{"success", "battle ends", "heavy", "move", "switch", "blocked", "mana", "level", "range", "role", "ally mana", "reload"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.Progress.XP = 65
			f.Progress.HP[tank] = 0
			f.Leader = healer
			f.Mana[healer] = 100
			f.mesh = makeMesh([]fieldRect{{W: 32, D: 20}}, nil)
			f.Members = [3]point{{X: 6}, {Z: 1}, {}}
			f.Foes = f.Foes[:1]
			e := &f.Foes[0]
			e.point, e.Chasing, e.Returning, e.Timer = f.anchor(), true, false, 20
			e.HP, e.MaxHP = 1000, 1000
			cmd := fieldCommand{Action: "help-up:" + f.Lineup[tank]}
			switch mode {
			case "level":
				f.Progress.XP = 64
			case "mana":
				f.Mana[healer] = 59
			case "range":
				f.Members[tank].X = 9
			case "role":
				f.Leader = striker
			case "ally mana":
				f.Leader = striker
				f.Mana[healer] = 4
				a := f.frame(false).Party[tank].Aid
				if a == nil || a.Healer != 0 || a.Detail != "4 / 60 mana" {
					t.Fatal("unexpected healer switch", a)
				}
			}
			switch mode {
			case "level", "mana", "range", "role", "ally mana":
				want := map[string]string{"level": "locked", "mana": "mana", "range": "range", "role": "switch", "ally mana": "mana"}[mode]
				a := f.frame(false).Party[tank].Aid
				if a == nil || a.State != want || a.Detail == "" {
					t.Fatal("incorrect recovery prompt", a)
				}
			}
			if mode == "success" {
				checkRecoveryPreview(t, f.frame(false).Party[tank])
			}
			f.startHelp(f.Lineup[tank])
			switch mode {
			case "level", "mana", "range", "role", "ally mana":
				if f.helping != "" || f.rallying || len(f.path) > 0 {
					t.Fatal("invalid rally started")
				}
				return
			}
			if !f.rallying || f.helpCast.Duration != 4 {
				t.Fatal(f.Progress.Message)
			}
			switch mode {
			case "battle ends":
				e.Chasing = false
			case "heavy":
				f.hurt(e, healer, 4, true)
			case "move":
				pulse(f, fieldCommand{DX: 1})
			case "switch":
				f.transferLeadership(striker)
			case "blocked":
				f.mesh = makeMesh([]fieldRect{{W: 32, D: 20}}, []fieldRect{{point: point{X: 3}, W: 1, D: 12}})
				if a := f.frame(false).Party[tank].Aid; a == nil || a.State != "sight" {
					t.Fatal("blocked line not visible", a)
				}
			case "reload":
				file := filepath.Join(t.TempDir(), "rally.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if g.rallying || g.helping != "" || g.Progress.HP[tank] > 0 {
					t.Fatal("cast persisted")
				}
				return
			case "success":
				pulse(f, cmd)
				if f.Attack[healer] > 0 || f.Mana[healer] != 100 || f.helpCast.Remaining >= 4 {
					t.Fatal("healer acted while channeling")
				}
			}
			if f.helping != "" {
				f.advanceHelp(4)
			}
			if f.rallying || f.helping != "" {
				t.Fatal("still channeling")
			}
			if mode == "success" || mode == "battle ends" {
				if f.Progress.HP[tank] != (f.member(f.Progress, tank).MaxHP+3)/4 || f.Mana[healer] != 40 || f.Cooldowns[rescueCooldown] != 120 {
					t.Fatal(f.Progress.HP, f.Mana, f.Cooldowns)
				}
				file := filepath.Join(t.TempDir(), "raised.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if g.Cooldowns[rescueCooldown] != 120 || g.Progress.HP[tank] != f.Progress.HP[tank] || g.Mana[healer] != 40 {
					t.Fatal("reloading changed the result")
				}
				e.Chasing = true
				f.Progress.HP[tank] = 0
				f.Mana[healer] = 100
				f.startHelp(f.Lineup[tank])
				if f.rallying {
					t.Fatal("bypassed cooldown")
				}
			} else if f.Progress.HP[tank] != 0 || f.Cooldowns[rescueCooldown] > 0 || f.Mana[healer] < 60 {
				t.Fatal("interrupted rally completed")
			}
		})
	}
}

func TestPartyHelpUp(t *testing.T) {
	f, help := downedCompanion(t)
	start := f.anchor()
	leader := f.Leader
	checkRecoveryPreview(t, f.frame(false).Party[healer])
	v := pulse(f, help)
	checkRecoveryPreview(t, v.Party[healer])
	if v.Cast == "" || v.Duration != 4 || v.Remaining < 3.89 || v.Remaining > 4 {
		t.Fatal("missing four-second recovery", v.Cast, v.Duration, v.Remaining, v.Message)
	}
	for i := 1; i < 39; i++ {
		request := fieldCommand{}
		if i == 20 {
			request = help
		}
		next := pulse(f, request)
		if next.Cast != v.Cast || next.Remaining >= v.Remaining || next.Remaining <= 0 || f.Progress.HP[healer] != 0 || f.Leader != leader || f.anchor() != start {
			t.Fatalf("channel interrupted or completed early at pulse %d: %+v %s", i, next.fieldCast, next.Message)
		}
		v = next
	}
	f.Recovery = 0
	for range 2 {
		v = pulse(f, fieldCommand{})
		if f.Progress.HP[healer] > 0 {
			break
		}
	}
	want := (f.member(f.Progress, healer).MaxHP + 3) / 4
	if got := f.Progress.HP[healer]; got != want || f.Leader != leader || f.anchor() != start || v.Cast != "" || v.Remaining > 0 {
		t.Fatalf("expected %d HP and unchanged leader, got %d HP, leader %d, cast %q", want, got, f.Leader, v.Cast)
	}
}

func TestPartyHelpApproach(t *testing.T) {
	for _, mode := range []string{"walk", "wall", "blocked", "switch", "move", "combat", "redirect", "reload"} {
		t.Run(mode, func(t *testing.T) {
			f, help := downedCompanion(t)
			var obstacles []fieldRect
			if mode == "wall" || mode == "blocked" {
				height := 4.
				if mode == "blocked" {
					height = 30
				}
				obstacles = []fieldRect{{W: 1, D: height}}
			}
			f.mesh = makeMesh([]fieldRect{{W: 16, D: 20}}, obstacles)
			f.storyHosts = nil
			f.Members[f.Leader] = point{X: -3}
			body := point{X: 3}
			f.Members[healer] = body
			v := pulse(f, help)
			if mode == "blocked" {
				if len(v.Path) != 0 || f.helping != "" || v.Cast != "" {
					t.Fatal("crossed blocked passage")
				}
				return
			}
			if len(v.Path) == 0 || v.Cast != "" || v.Caster != "" {
				t.Fatal("expected walking without channel", v.Message)
			}
			switch mode {
			case "switch":
				next := striker
				pulse(f, fieldCommand{Leader: &next})
			case "move":
				pulse(f, fieldCommand{DZ: 1})
			case "combat":
				e := &f.Foes[0]
				e.point, e.Chasing, e.Timer = f.anchor(), true, 5
				pulse(f, fieldCommand{})
			case "redirect":
				dest := point{X: -3, Z: 5}
				v = pulse(f, fieldCommand{Go: true, point: dest})
				if len(v.Path) == 0 || v.Path[len(v.Path)-1] != dest || f.helping != "" {
					t.Fatal("new path lost", v.Path)
				}
				return
			case "reload":
				f = reloadOrders(t, f)
			default:
				for range 80 {
					v = pulse(f, help)
					if f.Members[healer] != body || f.Progress.HP[healer] > 0 {
						t.Fatal("moved or revived before help")
					}
					if v.Cast != "" {
						break
					}
				}
				if v.Cast == "" || !f.canHelpFrom(f.anchor(), healer) || len(v.Path) > 0 || v.Remaining < 3.89 {
					t.Fatal("expected full channel beside ally", v.Message, v.Remaining)
				}
				for range 41 {
					pulse(f, fieldCommand{})
				}
				if f.Progress.HP[healer] <= 0 || f.Leader != tank {
					t.Fatal("recovery failed or changed leader")
				}
				return
			}
			if f.helping != "" || len(f.path) != 0 || f.Progress.HP[healer] > 0 {
				t.Fatal("approach survived interruption", f.helping, f.path)
			}
		})
	}
}

func TestPartyHelpUpReach(t *testing.T) {
	for _, obstacle := range []string{"distance", "wall"} {
		t.Run(obstacle, func(t *testing.T) {
			f, help := downedCompanion(t)
			if obstacle == "distance" {
				f.Members[healer] = f.anchor().add(point{X: 2.51})
			} else {
				f.mesh = makeMesh([]fieldRect{{W: 16, D: 20}}, []fieldRect{{W: 1, D: 4}})
				f.Members[f.Leader], f.Members[healer] = point{X: -1.2}, point{X: 1.2}
				if f.aidVisible(f.Leader, healer) {
					t.Fatal("expected wall to block aid")
				}
			}
			if v := pulse(f, help); v.Cast != "" || v.Remaining > 0 || f.Progress.HP[healer] != 0 {
				t.Fatal("helped an unreachable companion", v.Cast, v.Message)
			}
		})
	}
}

func TestPartyHelpUpInterrupted(t *testing.T) {
	for _, reason := range []string{"move", "switch", "combat"} {
		t.Run(reason, func(t *testing.T) {
			f, help := downedCompanion(t)
			v := pulse(f, help)
			if v.Cast == "" || v.Remaining <= 0 {
				t.Fatal("recovery did not start", v.Message)
			}
			command := fieldCommand{}
			leader := f.Leader
			switch reason {
			case "move":
				command.DX = 1
			case "switch":
				leader = striker
				command.Leader = &leader
			case "combat":
				e := &f.Foes[0]
				e.point, e.Chasing, e.Returning, e.Timer = f.anchor(), true, false, 20
			}
			next := pulse(f, command)
			if next.Cast == v.Cast || f.Leader != leader || reason == "combat" && !next.Combat {
				t.Fatal("expected interruption", next.Cast, next.Message)
			}
			for range 42 {
				pulse(f, fieldCommand{})
			}
			if f.Progress.HP[healer] != 0 {
				t.Fatal("interrupted recovery still restored health")
			}
		})
	}
}

func TestPartyHelpUpWipe(t *testing.T) {
	f, help := downedCompanion(t)
	if v := pulse(f, help); v.Remaining <= 0 {
		t.Fatal("recovery did not start", v.Message)
	}
	f.hurt(&f.Foes[0], striker, 5000, false)
	f.hurt(&f.Foes[0], tank, 5000, false)
	pulse(f, help)
	if !f.departed() || f.Afterlife.Stage != "fallen" {
		t.Fatal("party wipe did not enter graveyard recovery")
	}
	pulse(f, fieldCommand{Action: "recovery:release"})
	if !f.departed() || f.Afterlife.Stage != "spirit" || f.Progress.HP[healer] != 0 {
		t.Fatal("help-up bypassed the spirit run")
	}
}
