package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func reedWatch(t *testing.T, size int) (*fieldSession, *foeState, *foeState) {
	t.Helper()
	f := fresh(t)
	if size >= 2 {
		f.unlock("rook")
	}
	if size >= 3 {
		f.unlock("mira")
	}
	f.Progress.XP = f.rules.Levels[4]
	f.rest(&f.Progress)
	f.warp(point{50, 42})
	bat, thief := f.foe("shade"), f.foe("wild")
	for range 1200 {
		if f.inBattle() {
			t.Fatal("ambushed at lookout")
		}
		if bat.dist(f.anchor()) < 6.5 && thief.dist(f.anchor()) < 10.6 && f.mesh.clear(bat.point, f.anchor()) && f.mesh.clear(thief.point, f.anchor()) {
			return f, bat, thief
		}
		f.fight(combatStep)
	}
	t.Fatal("no chance to spot both patrols from the marsh")
	return nil, nil, nil
}

func pullReeds(t *testing.T, size int) (*fieldSession, *foeState, *foeState) {
	t.Helper()
	f, bat, thief := reedWatch(t, size)
	for range 12 {
		pulse(f, fieldCommand{DZ: -1})
		if bat.Chasing && thief.Chasing {
			if thief.dist(f.anchor()) <= f.rules.Foes[thief.Kind].Aggro {
				t.Fatal("not a linked pull")
			}
			return f, bat, thief
		}
	}
	t.Fatal("failed to draw both", bat.point, thief.point, f.anchor())
	return nil, nil, nil
}

func lanternLookout(t *testing.T, size int) (*fieldSession, *foeState, *foeState) {
	t.Helper()
	f := fresh(t)
	if size >= 2 {
		f.unlock("rook")
	}
	if size >= 3 {
		f.unlock("mira")
	}
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.warp(point{-40, 32})
	jelly, wolf := f.foe("ruin"), f.foe("shadeleaf")
	f.selectTarget(wolf.ID)
	for range 1200 {
		if f.inBattle() {
			t.Fatal("ambushed at lantern lookout")
		}
		if wolf.dist(f.anchor()) < 6.3 && jelly.dist(f.anchor()) < 7.8 {
			for _, enemy := range f.frame(false).Enemies {
				if enemy.ID == wolf.ID && enemy.AssistCount == 1 {
					return f, jelly, wolf
				}
			}
		}
		f.fight(combatStep)
	}
	t.Fatal("no linked warning at lantern lookout", jelly.point, wolf.point)
	return nil, nil, nil
}

func pullLanternRuins(t *testing.T, size int) (*fieldSession, *foeState, *foeState) {
	t.Helper()
	f, jelly, wolf := lanternLookout(t, size)
	for range 16 {
		pulse(f, fieldCommand{DX: 1, DZ: 1})
		if jelly.Chasing && wolf.Chasing {
			if jelly.dist(f.anchor()) <= jelly.Aggro {
				t.Fatal("jelly joined within its own detection range")
			}
			return f, jelly, wolf
		}
	}
	t.Fatal("missing linked pursuit", jelly.point, wolf.point, f.anchor())
	return nil, nil, nil
}

func patrolWindup(t *testing.T, id string) (*fieldSession, int) {
	t.Helper()
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
	if i < 0 {
		t.Fatal("missing patrol", id)
	}
	e := &f.Foes[i]
	f.warp(e.add(point{Z: -3}))
	f.Target = id
	f.advanceFoe(i, .05)
	f.advanceFoe(i, .2)
	cast := e.fieldCast
	mark := f.anchor()
	f = reloadOrders(t, f)
	e = &f.Foes[i]
	if e.ID != id || !liveBlast(e) || e.fieldCast != cast || (point{e.AOEX, e.AOEZ}) != mark || e.Remaining >= e.Duration {
		t.Fatal("reload lost the committed attack", id, cast, e.fieldCast)
	}
	return f, i
}

func TestLanternRuinsAmbush(t *testing.T) {
	checkPatrolDive(t, "shadeleaf", "Briar ambush", 1.45)
}

func TestCopperLoomDive(t *testing.T) {
	checkPatrolDive(t, "vault_loom_lookout", "Rafter dive", .85)
}

func TestWestStairDive(t *testing.T) {
	const id = "rime_pack2"
	checkPatrolDive(t, id, "Cornice dive", 1.45)
	t.Run("guard", func(t *testing.T) {
		f, i := patrolWindup(t, id)
		e := &f.Foes[i]
		f.resolveCast("guard", e)
		f.advanceFoe(i, e.Remaining+.01)
		if liveBlast(e) || e.Stun > 0 {
			t.Fatal("guard should prevent falling ice without stunning the bat", e.fieldCast, e.Stun)
		}
	})
	t.Run("trophy", func(t *testing.T) {
		f := fresh(t)
		i, e := f.liveFoe(id)
		f.callQuarry(id)
		f.warp(e.add(point{Z: -3}))
		f.advanceFoe(i, .1)
		hunt := f.economy.Hunts.bySite[id]
		if f.currentPatrol(i).Opener != nil || e.MaxHP != hunt.Health || e.Cast == "Cornice dive" {
			t.Fatal("patrol attack replaced the called quarry", e.Name, e.MaxHP, e.Cast)
		}
	})
}

func checkPatrolDive(t *testing.T, id, name string, expected float64) {
	t.Helper()
	for _, response := range []string{"dodge", "stay"} {
		t.Run(response, func(t *testing.T) {
			f, i := patrolWindup(t, id)
			e, s := &f.Foes[i], f.world.Patrols[i].Opener
			view := f.frame(false).Enemies[i]
			if s == nil || s.Name != name || s.Recovery <= 0 || s.Travel <= 0 || e.Cast != s.Name || view.CastWarning != s.Warning || view.WindupCue != f.rules.Foes[e.Kind].Release || view.ExposedSlots != 1 {
				t.Fatal("missing dive warning", view.Cast, view.CastWarning, view.WindupCue)
			}
			start, mark, hp := e.point, f.anchor(), f.Progress.HP[tank]
			if response == "dodge" {
				f.Members[tank].X += e.Radius + 1
			}
			f.advanceFoe(i, e.Remaining-s.Travel/2)
			if e.dist(mark) >= start.dist(mark) || e.dist(mark) <= expected || e.X != mark.X || (point{e.AOEX, e.AOEZ}) != mark || hp != f.Progress.HP[tank] {
				t.Fatal("attacker missed its approach to the original mark", start, mark, e.point)
			}
			f.advanceFoe(i, e.Remaining+.01)
			follow := f.world.Patrols[i].FollowUp
			expectFollow := response == "stay" && follow != nil
			if liveBlast(e) != expectFollow || e.dist(mark) > expected+.001 || e.dist(mark) < expected-.001 {
				t.Fatal("attacker did not land beside the mark", e.point, mark)
			}
			if response == "dodge" {
				delay := f.rules.Foes[e.Kind].Interval
				if s.NextAttack > 0 {
					delay = max(0, s.NextAttack-s.Recovery)
				}
				if e.Timer != delay {
					t.Fatal("unexpected delay after a dodge", e.Timer, delay)
				}
				if e.Stun != s.Recovery || hp != f.Progress.HP[tank] || e.Status != "Stunned" {
					t.Fatal("dodging did not open a counterattack", e.Stun, f.Progress.HP)
				}
			} else if e.Stun > 0 || f.Progress.HP[tank] >= hp {
				t.Fatal("attacker failed to hit a stationary target", e.Stun, f.Progress.HP)
			}
		})
	}
}

func TestQuarryPatrols(t *testing.T) {
	t.Run("bat", func(t *testing.T) { checkPatrolDive(t, "quarry", "Scree dive", 1.45) })
	t.Run("jelly", func(t *testing.T) { checkAcidSpread(t, "saddle", "Silver seep", "Vitriol spill") })
}

func TestSilverReedBloom(t *testing.T) {
	checkAcidSpread(t, "bog", "Mire bloom", "Mire flood")
}

func TestLanternRuinsBloom(t *testing.T) {
	checkAcidSpread(t, "ruin", "Caustic bloom", "Acid spill")
}

func TestFloodedCloisterSplash(t *testing.T) {
	checkAcidSpread(t, "vault_pool_mirror", "Cloister splash", "Rising acid")
}

func checkAcidSpread(t *testing.T, id, opener, spill string) {
	t.Helper()
	for _, response := range []string{"dodge", "guard", "escape spill", "stay"} {
		t.Run(response, func(t *testing.T) {
			f, i := patrolWindup(t, id)
			e, trap := &f.Foes[i], f.world.Patrols[i].Trap
			view := f.frame(false).Enemies[i]
			if trap == nil || trap.Opener.Name != opener || e.Cast != trap.Opener.Name || view.CastWarning != trap.Opener.Warning || view.WindupCue != "acid" || view.SpillOrigin != 0 || view.ExposedSlots != 1 {
				t.Fatal("missing jelly warning", view.Cast, view.CastWarning, view.WindupCue)
			}
			hp, mark, radius := f.Progress.HP[tank], f.anchor(), e.Radius
			switch response {
			case "dodge":
				f.Members[tank].X += radius + 1
			case "guard":
				pulse(f, fieldCommand{Action: "guard"})
				if f.Shield <= 0 {
					t.Fatal("guard unavailable")
				}
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response == "dodge" || response == "guard" {
				if liveBlast(e) || response == "dodge" && hp != f.Progress.HP[tank] {
					t.Fatal("a defended bloom spread acid", e.Cast, f.Progress.HP)
				}
				return
			}
			view = f.frame(false).Enemies[i]
			if hp <= f.Progress.HP[tank] || !liveBlast(e) || e.Cast != spill || view.CastWarning != trap.FollowUp.Warning || view.WindupCue != "acid" || view.SpillOrigin != radius || view.FollowUp || e.Radius <= radius || (point{e.AOEX, e.AOEZ}) != mark {
				t.Fatal("missing wider spill after exposure", e.Cast, view.CastWarning, e.Radius)
			}
			hp = f.Progress.HP[tank]
			if response == "escape spill" {
				f.Members[tank].X += e.Radius + 1
			} else {
				f.Members[tank].X += (radius + e.Radius) / 2
			}
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || f.frame(false).Enemies[i].SpillOrigin != 0 || (hp > f.Progress.HP[tank]) != (response == "stay") {
				t.Fatal("spill repeated or missed its footprint", hp, f.Progress.HP)
			}
		})
	}
}

func TestLanternRuinsRetreat(t *testing.T) {
	f, jelly, wolf := pullLanternRuins(t, 1)
	for range 70 {
		v := pulse(f, fieldCommand{DX: 1, DZ: -1})
		if f.anchor() == f.rules.Spawn || f.Progress.HP[0] == 0 || v.Afterlife != nil {
			t.Fatal("solo explorer fell during retreat")
		}
		if !v.Combat && !jelly.Chasing && !wolf.Chasing && jelly.HP > 0 && wolf.HP > 0 {
			return
		}
	}
	t.Fatal("could not escape lantern patrol", f.anchor(), jelly.point, wolf.point)
}

func TestLanternRuinsSplit(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.warp(f.place("moss").point)
	jelly, wolf := f.foe("ruin"), f.foe("shadeleaf")
	c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:ruin"}), low: 100}
	for c.ticks < 500 && jelly.HP > 0 && c.wipes == 0 {
		if wolf.Chasing {
			t.Fatal("wolf joined western pull")
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.tick("")
		}
	}
	if jelly.HP > 0 || c.wipes != 0 || wolf.Chasing || wolf.HP != wolf.MaxHP {
		t.Fatal("could not isolate jelly", jelly.HP, wolf.HP, c.wipes)
	}
}

func TestLanternRuins(t *testing.T) {
	for size := 1; size <= 3; size++ {
		passiveLow := 100
		for _, active := range []bool{false, true} {
			f, jelly, wolf := pullLanternRuins(t, size)
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:ruin"}), low: 100}
			for c.ticks < 500 && c.v.Combat {
				if active {
					c.fight()
				} else {
					c.tick("")
				}
			}
			if c.v.Combat || (c.wipes == 0 && (jelly.HP > 0 || wolf.HP > 0)) {
				t.Fatalf("unresolved lantern pull at size %d active=%t", size, active)
			}
			if active {
				if c.downs != 0 || c.wipes != 0 || c.counters == 0 || c.low <= passiveLow {
					t.Errorf("active play failed to protect the party at size %d", size)
				}
			} else {
				passiveLow = c.low
				if size == 1 && c.wipes != 1 {
					t.Error("idle solo survived the pair")
				}
			}
			t.Logf("size=%d active=%t wipes=%d downs=%d low=%d ticks=%d counters=%d remaining=%d/%d", size, active, c.wipes, c.downs, c.low, c.ticks, c.counters, jelly.HP, wolf.HP)
		}
	}
}

func TestReedWatchRetreat(t *testing.T) {
	f, bat, thief := pullReeds(t, 1)
	for range 70 {
		pulse(f, fieldCommand{DX: -1})
		if f.anchor() == f.rules.Spawn {
			t.Fatal("party wiped while retreating")
		}
		if !bat.Chasing && !thief.Chasing && bat.HP > 0 && thief.HP > 0 {
			return
		}
	}
	t.Fatal("could not escape", f.anchor(), bat.point, thief.point)
}

func TestReedWatchSplit(t *testing.T) {
	f := fresh(t)
	f.warp(point{34, 37})
	bat, thief := f.foe("shade"), f.foe("wild")
	for range 15 {
		pulse(f, fieldCommand{DX: 1})
		if bat.Chasing && !thief.Chasing {
			return
		}
	}
	t.Fatal("cannot split pull")
}

func TestReedWatchCombat(t *testing.T) {
	for size := 1; size <= 3; size++ {
		passiveLow := 100
		for _, active := range []bool{false, true} {
			f, bat, thief := pullReeds(t, size)
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:wild"}), low: 100}
			for c.ticks < 500 && c.v.Combat {
				if active {
					c.fight()
				} else {
					c.tick("")
				}
			}
			if active {
				if bat.HP > 0 || thief.HP > 0 || c.downs != 0 || c.wipes != 0 || c.counters == 0 || c.low <= passiveLow {
					t.Errorf("active play failed to improve the outcome at size %d", size)
				}
				if size == 3 && c.low <= 35 {
					t.Error("a full party using counters should stay out of danger")
				}
			} else {
				passiveLow = c.low
				if c.v.Combat || c.counters != 0 || c.low > 35 {
					t.Errorf("idle linked pull should put a hero in danger at size %d", size)
				}
				if size == 1 && c.wipes != 1 {
					t.Error("idle solo survived the pair")
				}
			}
			t.Logf("size=%d active=%t bat=%d thief=%d party=%v low=%d downs=%d counters=%d ticks=%d", size, active, bat.HP, thief.HP, f.Progress.HP, c.low, c.downs, c.counters, c.ticks)
		}
	}
}

func TestReedWatchInterrupt(t *testing.T) {
	f, _, thief := pullReeds(t, 1)
	pulse(f, fieldCommand{Action: "engage:wild"})
	waitFor(t, f, func() bool { return thief.Remaining > 0 })
	if thief.Remaining < 1 {
		t.Fatal("no time to react", thief.Remaining)
	}
	for range 6 {
		pulse(f, fieldCommand{})
	}
	pulse(f, fieldCommand{Target: "wild", Action: "interrupt"})
	if thief.Stun <= 0 || thief.Remaining != 0 {
		t.Fatal("could not interrupt", f.Progress.Message)
	}
}

func TestReedWatchLookout(t *testing.T) {
	f, _, _ := reedWatch(t, 1)
	dir := t.TempDir()
	if parent := os.Getenv("KITHLANDS_REED_DIR"); parent != "" {
		out, err := os.MkdirTemp(parent, "reed-watch-")
		if err != nil {
			t.Fatal(err)
		}
		dir = out
		t.Log(dir)
	}
	path := filepath.Join(dir, "lookout.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if next.inBattle() || next.anchor() != f.anchor() || next.foe("shade").point != f.foe("shade").point || next.foe("wild").point != f.foe("wild").point {
		t.Fatal("lookout changed on reload")
	}
}

func TestReedWatchApproach(t *testing.T) {
	f, bat, thief := reedWatch(t, 3)
	f.warp(point{54, 42})
	bat.point = point{51, 36}
	thief.point = point{56, 34}
	f.selectTarget(bat.ID)
	at := f.anchor()
	view := f.frame(false)
	if view.Focus == nil || !view.Focus.ApproachRisk || len(view.Focus.AssistIDs) != 1 || view.Focus.AssistIDs[0] != thief.ID || thief.dist(at) <= patrolAssistRange {
		t.Fatalf("no warning before closing on bat at %v with thief at %v from %v: %+v", bat.point, thief.point, at, view.Focus)
	}
	f.Leader = healer
	f.Members[healer] = at
	view = f.frame(false)
	if view.Focus == nil || view.Focus.ApproachRisk || len(view.Focus.AssistIDs) != 0 {
		t.Fatalf("ranged attack incorrectly warns of a melee approach: %+v", view.Focus)
	}
	f.Leader = tank
	if f.anchor() != at || f.inBattle() || len(f.path) != 0 {
		t.Fatal("preview initiated combat or movement")
	}
	f.engage(bat.ID)
	for range 25 {
		pulse(f, fieldCommand{})
		if thief.Chasing && bat.Chasing {
			return
		}
	}
	t.Fatal("pursuit did not draw the linked patrol")
}

func TestReedWatchAssistWarning(t *testing.T) {
	f := fresh(t)
	f.warp(point{52.8, 40.4})
	bat, thief := f.foe("shade"), f.foe("wild")
	for range 1200 {
		if bat.dist(f.anchor()) < 5 && thief.dist(f.anchor()) < 7.8 {
			break
		}
		f.fight(combatStep)
	}
	if f.inBattle() || bat.dist(f.anchor()) >= 5 || thief.dist(f.anchor()) >= 7.8 {
		t.Fatal("no safe overlook", bat.point, thief.point)
	}
	f.selectTarget(bat.ID)
	check := func(want int) {
		t.Helper()
		found := false
		view := f.frame(false)
		if f.Target != "" {
			reach := f.combatSpec(bat.fieldEnemy).Aggro
			if thief.Chasing {
				reach = max(reach, patrolAssistRange)
			}
			if view.Focus == nil || view.Focus.Detection != reach || len(view.Focus.AssistIDs) != want || want == 1 && view.Focus.AssistIDs[0] != thief.ID {
				t.Fatalf("unexpected warning %+v", view.Focus)
			}
		} else if view.Focus != nil {
			t.Fatal("warning after clearing target")
		}
		for _, e := range view.Enemies {
			if e.ID == bat.ID {
				found = true
				if e.AssistCount != want {
					t.Fatalf("assist count %d, want %d", e.AssistCount, want)
				}
			} else if e.AssistCount != 0 {
				t.Fatal("unselected enemy revealed patrol")
			}
		}
		if !found || bat.AssistCount != 0 {
			t.Fatal("warning leaked into patrol state")
		}
	}
	check(1)
	saved := *thief
	thief.Returning = true
	check(0)
	*thief = saved
	thief.HP = 0
	check(0)
	*thief = saved
	thief.Chasing = true
	check(0)
	*thief = saved
	thief.point = point{63, 34}
	check(0)
	*thief = saved
	thief.point = point{59, 37}
	if thief.dist(f.anchor()) > 8 || f.mesh.clear(f.anchor(), thief.point) {
		t.Fatal("expected an obstructed line")
	}
	check(0)
	*thief = saved
	f.Target = ""
	check(0)
}

func TestReedWatchCrossing(t *testing.T) {
	f, bat, thief := reedWatch(t, 3)
	f.warp(point{65, 34})
	bat.point = point{40, 37}
	thief.point = point{56, 34}
	bat.Pause, thief.Pause = .7, .7
	f.selectTarget(bat.ID)
	start := f.anchor()
	end := bat.toward(start, f.approachReach())
	if thief.dist(start) <= patrolAssistRange || thief.dist(end) <= patrolAssistRange {
		t.Fatal("expected both endpoints outside linked range")
	}
	aim := f.frame(false).Focus
	if aim == nil || !aim.ApproachRisk || !slices.Equal(aim.AssistIDs, []string{thief.ID}) {
		t.Errorf("no warning for crossing the thief's detection radius: %+v", aim)
	}
	if f.inBattle() || f.anchor() != start || len(f.path) != 0 {
		t.Fatal("inspection moved the party or triggered combat")
	}
	f.engage(bat.ID)
	for range 60 {
		pulse(f, fieldCommand{})
		if thief.Chasing && !bat.Chasing {
			t.Logf("intercepted at %.2f m from thief and %.2f m from bat", thief.dist(f.anchor()), bat.dist(f.anchor()))
			return
		}
	}
	t.Fatal("thief did not intercept on approach")
}

func TestReedWatchPassingOutsideDetection(t *testing.T) {
	f, bat, thief := reedWatch(t, 3)
	f.mesh = makeMesh([]fieldRect{{point: point{50, 38}, W: 30, D: 30}}, nil)
	f.warp(point{50, 48})
	bat.point = point{50, 27}
	thief.point = point{56, 38}
	f.selectTarget(bat.ID)
	if aim := f.frame(false).Focus; aim == nil || aim.ApproachRisk || len(aim.AssistIDs) != 0 {
		t.Fatalf("idle patrol used linked range before the pull: %+v", aim)
	}
	thief.X = 54
	if aim := f.frame(false).Focus; aim == nil || !aim.ApproachRisk || !slices.Equal(aim.AssistIDs, []string{thief.ID}) {
		t.Fatalf("missing warning inside ordinary detection: %+v", aim)
	}
	f.mesh = makeMesh([]fieldRect{{point: point{50, 38}, W: 30, D: 30}}, []fieldRect{{point: point{52, 38}, W: 1, D: 7}})
	if !f.mesh.clear(f.anchor(), thief.point) || !f.mesh.clear(f.anchor(), bat.point) {
		t.Fatal("expected both enemies visible before approach")
	}
	if aim := f.frame(false).Focus; aim == nil || aim.ApproachRisk || len(aim.AssistIDs) != 0 {
		t.Fatalf("patrol could not see through the wall: %+v", aim)
	}
}

func pullBrokenwatch(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[4]
	f.rest(&f.Progress)
	return approachBrokenwatch(t, f)
}

func approachBrokenwatch(t *testing.T, f *fieldSession) *fieldSession {
	t.Helper()
	f.warp(point{52, 5})
	a, b := f.foe("archer"), f.foe("watch")
	for range 1600 {
		if f.inBattle() {
			t.Fatal("lookout not safe", a.point, b.point)
		}
		pull := a.toward(f.anchor(), 4.95)
		if a.dist(f.anchor()) < 7.8 && b.dist(f.anchor()) < 7.8 && f.mesh.clear(a.point, f.anchor()) && f.mesh.clear(b.point, f.anchor()) &&
			b.dist(pull) > 5 && b.dist(pull) < 7.95 && f.mesh.clear(b.point, pull) {
			break
		}
		f.fight(combatStep)
	}
	f.selectTarget(a.ID)
	v := f.frame(false)
	if v.Focus == nil || len(v.Focus.AssistIDs) != 1 || v.Focus.AssistIDs[0] != b.ID {
		t.Fatal("missing warning", v.Focus, a.point, b.point)
	}
	f.warp(a.toward(f.anchor(), 4.95))
	for range 5 {
		f.fight(combatStep)
	}
	if !liveBlast(a) || !liveBlast(b) || a.Cast == b.Cast || b.Remaining <= a.Remaining {
		t.Fatal("no staggered opening", a.Cast, b.Cast, a.point, b.point, f.anchor())
	}
	return f
}

func TestBrokenwatchIdentity(t *testing.T) {
	f := pullBrokenwatch(t)
	for _, id := range []string{"archer", "watch"} {
		f.foe(id).Name = "Copper Thief"
	}
	f = reloadOrders(t, f)
	for _, target := range []string{"archer", "watch"} {
		f.selectTarget(target)
		v := f.frame(false)
		if v.Target != target {
			t.Fatal("lost target", target, v.Target)
		}
		for id, name := range map[string]string{"archer": "Toll Archer", "watch": "Gate Guard"} {
			if !slices.ContainsFunc(v.Enemies, func(e fieldEnemy) bool {
				return e.ID == id && e.Name == name && e.Variant == "quarry" && e.Livery != "" && e.Remaining > 0
			}) {
				t.Fatal("missing guard or active warning", id)
			}
			if id != target {
				cast := v.Incoming
				if cast == nil {
					cast = v.SecondaryCast
				}
				if cast == nil || cast.ID != id || cast.Source != name {
					t.Fatal("wrong off-target warning", target, cast)
				}
			}
		}
	}
}

func TestBrokenwatchAssistBoundary(t *testing.T) {
	for _, distance := range []float64{pursuitRange - .2, pursuitRange + .2} {
		f := fresh(t)
		first, archer := f.liveFoe("archer")
		second, guard := f.liveFoe("watch")
		archer.point = point{45, 4}
		f.warp(guard.add(point{X: -distance}))
		f.selectTarget(archer.ID)
		focus := f.frame(false).Focus
		want := distance < pursuitRange
		if focus == nil || slices.Contains(focus.AssistIDs, guard.ID) != want {
			t.Fatal("incorrect assist warning", distance, focus)
		}
		f.advanceFoe(first, combatStep)
		f.advanceFoe(second, combatStep)
		if !archer.Chasing || guard.Chasing != want || guard.Returning {
			t.Fatal("guard response differed from warning", distance, guard.Chasing, guard.Returning)
		}
	}
}

func TestBrokenwatchPartyRoute(t *testing.T) {
	checkPartyRoute(t, "levy", "toll_gap", "0 / 6", "letter", "night_ferry", "mine")
}

func TestQuarryPartyRoute(t *testing.T) {
	checkPartyRoute(t, "mine", "quarry_bend", "0 / 4", "night_ferry")
}

func checkPartyRoute(t *testing.T, quest, approach, split string, completed ...string) {
	t.Helper()
	for size := 1; size <= 3; size++ {
		f := fresh(t)
		if size > 1 {
			f.unlock("rook")
		}
		if size == 3 {
			f.unlock("mira")
		}
		f.Progress.XP = f.rules.Levels[4]
		f.rest(&f.Progress)
		for _, id := range completed {
			f.questItem("done:"+id, 1)
		}
		f.warp(f.place("shaft").point)
		if !f.questAction("quest:accept:" + quest) {
			t.Fatal("missing patrol offer", quest, size)
		}
		q := f.questLead(quest)
		lead := f.ferryLead(q.ID)
		if size < 3 {
			if lead.ID != q.To && lead.ID != q.Alternate {
				t.Fatal("lost split route", size, lead)
			}
			continue
		}
		if lead.ID != approach || lead.Preview != q.PairedVictory.Preview || f.patrolHint(q, f.place(lead.ID)) != q.PairedVictory.ApproachHint {
			t.Fatal("missing joint approach", lead)
		}
		checkTracker := func(progress, guide string) {
			t.Helper()
			if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
				return row.ID == q.ID && row.Progress == progress && row.PartyGuide == guide
			}) {
				t.Fatal("incorrect route tracker", progress, guide)
			}
		}
		checkTracker("0 / 2", q.PairedVictory.Preview)
		for _, id := range q.Patrols {
			enemy := f.foe(id)
			hp := enemy.HP
			enemy.HP, enemy.Respawn = 0, 8
			checkTracker("0 / 2", q.PairedVictory.Preview)
			if f.patrolDestination(q).ID != approach {
				t.Fatal("respawn changed the joint approach", id)
			}
			enemy.HP, enemy.Respawn = hp, 0
		}
		at := f.anchor()
		f.trackPatrol("patrol:track:" + q.ID + ":" + q.Patrols[0])
		checkTracker(split, q.PartyGuide)
		f = reloadOrders(t, f)
		if f.ferryLead(q.ID).ID != q.To || f.anchor() != at || len(f.path) != 0 {
			t.Fatal("lost manual route")
		}
		f.trackPatrol("patrol:track:" + q.ID + ":auto")
		if f.ferryLead(q.ID).ID != lead.ID || f.anchor() != at || len(f.path) != 0 {
			t.Fatal("lost suggested route")
		}
		f.questKill(f.foe(q.Patrols[0]))
		if f.ferryLead(q.ID).ID == lead.ID {
			t.Fatal("sent split party back to empty crossing")
		}
	}
}

func TestBrokenwatchToll(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.XP = f.rules.Levels[4]
	f.rest(&f.Progress)
	f.questItem("done:letter", 1)
	f.questItem("done:night_ferry", 1)
	f.warp(f.place("shaft").point)
	if f.questAction("quest:accept:levy") {
		t.Fatal("bypassed the quarry")
	}
	f.questItem("done:mine", 1)
	if !f.questAction("quest:accept:levy") {
		t.Fatal("missing toll offer")
	}
	f = reloadOrders(t, f)
	approachBrokenwatch(t, f)
	c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:archer"}), low: 100}
	for c.ticks < 500 && c.v.Combat {
		c.fight()
	}
	t.Logf("minimum=%d downs=%d counters=%d ticks=%d", c.low, c.downs, c.counters, c.ticks)
	if c.downs > 0 || c.counters == 0 || f.Marks["paired:levy"] != 1 || f.Marks["patrol:levy"] != 6 {
		t.Fatal("missing joint victory", f.Marks)
	}
	f = reloadOrders(t, f)
	pile := f.sourcePile(questDef{ID: "levy"}, questSource{Site: evidenceSource})
	if pile == nil || f.Marks["picked:levy:evidence"] != 0 {
		t.Fatal("winning should leave the seal on a body")
	}
	f.warp(pile.point)
	f.takeLoot(pile.ID + ":all")
	f.warp(f.place("shaft").point)
	gold := f.Gold
	if f.Marks["picked:levy:evidence"] != 1 || !f.questAction("quest:levy") || f.Gold != gold+44 || f.questAction("quest:levy") {
		t.Fatal("missing or repeated seal reward", f.Marks, f.Gold-gold)
	}
	if f.done("drovers") || f.done("watch") || f.done("bells") {
		t.Fatal("other routes were credited")
	}
}

func TestBrokenwatchCrossfire(t *testing.T) {
	idleLow := 100
	for _, active := range []bool{false, true} {
		f := pullBrokenwatch(t)
		archer, watch := f.foe("archer"), f.foe("watch")
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:archer"}), low: 100}
		for c.ticks < 500 && c.v.Combat {
			if active {
				c.fight()
			} else {
				c.tick("")
			}
		}
		t.Logf("active=%t minimum=%d downs=%d counters=%d ticks=%d", active, c.low, c.downs, c.counters, c.ticks)
		if !active {
			idleLow = c.low
			if c.downs == 0 {
				t.Error("ignoring both guards should cost at least one party member")
			}
			continue
		}
		if c.low <= idleLow || c.downs > 0 || archer.HP > 0 || watch.HP > 0 || c.counters == 0 {
			t.Error("controlling the tank did not improve the outcome")
		}
	}
}

func TestBrokenwatchSplit(t *testing.T) {
	f := fresh(t)
	a, b := f.foe("archer"), f.foe("watch")
	f.warp(a.add(point{X: -3}))
	for range 5 {
		f.fight(combatStep)
	}
	if !liveBlast(a) || b.Chasing {
		t.Fatal("could not pull the outer guard alone", a.point, b.point)
	}
}

func TestBrokenwatchApproach(t *testing.T) {
	for _, evade := range []bool{false, true} {
		f := fresh(t)
		f.Progress.XP = f.rules.Levels[4]
		f.rest(&f.Progress)
		e := f.foe("archer")
		f.warp(e.add(point{X: -4.95}))
		hp := f.Progress.HP[tank]
		v := pulse(f, fieldCommand{Action: "engage:archer"})
		if !liveBlast(e) || e.Cast != "Toll shot" || v.Party[tank].DodgeExit == nil {
			t.Fatal("missing warning and escape route", e.Cast)
		}
		mark := point{e.AOEX, e.AOEZ}
		if mark.dist(e.point) >= f.anchor().dist(e.point) || mark.dist(f.anchor()) > e.Radius {
			t.Fatal("shot should cover the approach", f.anchor(), mark)
		}
		if evade {
			pulse(f, fieldCommand{Go: true, point: *v.Party[tank].DodgeExit})
		}
		for range 25 {
			if e.Cast != "Toll shot" {
				break
			}
			pulse(f, fieldCommand{})
		}
		if evade {
			if liveBlast(e) || e.Stun <= 0 || hp != f.Progress.HP[tank] {
				t.Fatal("marked exit did not avoid the volley", f.anchor(), e.Cast)
			}
		} else if e.Cast != "Scattershot" || hp <= f.Progress.HP[tank] || (point{e.AOEX, e.AOEZ}) != mark {
			t.Fatal("automatic pursuit bypassed both shots", f.anchor(), e.Cast, hp, f.Progress.HP[tank])
		}
	}
}

func TestStoppedCastEvent(t *testing.T) {
	for _, kind := range []string{"interrupt", "spark", "attack"} {
		f, i := patrolWindup(t, "watch")
		e := &f.Foes[i]
		e.HP = 500
		f.events = nil
		f.resolveHit(e, tank, 4, kind, "", kind != "attack")
		expected := "Gate barrage"
		if kind == "attack" {
			expected = ""
		}
		if len(f.events) != 1 || f.events[0].StoppedCast != expected || f.events[0].Target != e.ID {
			t.Fatal(kind, f.events)
		}
		e.endWindup()
		f.resolveCast("interrupt", e)
		if last := f.events[len(f.events)-1]; last.StoppedCast != "" || e.Stun <= 0 {
			t.Fatal("stun without a cast", last)
		}
	}
}

func TestBrokenwatchVolley(t *testing.T) {
	t.Run("archer", func(t *testing.T) { checkPatrolVolley(t, "archer", "Scattershot", "bolt", "scatter") })
	t.Run("watch", func(t *testing.T) { checkPatrolVolley(t, "watch", "Shrapnel", "rockfall", "rockfall") })
}

func TestVaultRinger(t *testing.T) {
	checkPatrolVolley(t, "drowned", "Brass splinters", "toll", "toll_shards")
}

func checkPatrolVolley(t *testing.T, id, second, firstCue, secondCue string) {
	t.Helper()
	for _, reply := range []string{"guard", "dodge", "interrupt", "moveLate", "guardLate", "ignore"} {
		t.Run(reply, func(t *testing.T) {
			f, i := patrolWindup(t, id)
			e := &f.Foes[i]
			center, radius := point{e.AOEX, e.AOEZ}, e.Radius
			firstPower := f.announcedPower(e)
			if cue := f.frame(false).Enemies[i].WindupCue; cue != firstCue {
				t.Fatal("opening cue", cue, firstCue)
			}
			switch reply {
			case "guard":
				pulse(f, fieldCommand{Action: "guard"})
				if f.Shield <= 0 {
					t.Fatal("guard unavailable")
				}
			case "interrupt":
				f.Members[tank] = e.add(point{Z: -1})
				pulse(f, fieldCommand{Action: "interrupt"})
				if e.Stun <= 0 || liveBlast(e) {
					t.Fatal("interrupted shot remained active", f.Progress.Message)
				}
				return
			case "dodge":
				f.Members[tank].X += radius + 1
			}
			f.advanceFoe(i, e.Remaining+.01)
			if reply == "guard" || reply == "dodge" {
				if liveBlast(e) {
					t.Fatal("prevented shot started another volley")
				}
				return
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			view := f.frame(false).Enemies[i]
			if !liveBlast(e) || e.Cast != second || e.Radius <= radius || (point{e.AOEX, e.AOEZ}) != center || view.CastWarning == "" || view.WindupCue != secondCue || view.ExposedSlots != 1 {
				t.Fatal("lost the second warning", view.Cast, view.CastWarning, view.WindupCue)
			}
			if reply == "moveLate" {
				f.Members[tank].X += e.Radius + 1
				if !f.frame(false).Enemies[i].OpeningClear {
					t.Fatal("leaving the second ring did not clear the warning")
				}
			}
			f.graveyards = true
			if reply == "guardLate" {
				pulse(f, fieldCommand{Action: "guard"})
				if f.Shield <= e.Remaining {
					t.Fatal("late guard missed second blast")
				}
			}
			hp := f.Progress.HP[tank]
			preview := f.frame(false).Party[tank]
			predicted := preview.ImpactDamage
			if power := f.announcedPower(e); power <= firstPower {
				t.Fatal("second blast lost its impact", firstPower, power)
			}
			f.advanceFoe(i, e.Remaining+.01)
			loss := hp - f.Progress.HP[tank]
			if f.Afterlife != nil {
				hits := f.Afterlife.Hits
				if f.Afterlife.Stage != "fallen" || len(hits) != 1 || hits[0].Cast != second {
					t.Fatal("missing lethal volley in recovery", hits)
				}
				loss = hits[0].Damage
			}
			if loss != min(hp, predicted) {
				t.Fatal("second blast disagrees with preview", hp, predicted, loss)
			}
			if preview.ImpactLethal != (f.Afterlife != nil) || preview.ImpactLethal != (reply == "ignore") {
				t.Fatal("lethal forecast disagrees with recovery", reply, hp, predicted, f.Afterlife)
			}
			if liveBlast(e) || (hp > f.Progress.HP[tank]) != (reply != "moveLate") {
				t.Fatal("unexpected final volley result", hp, f.Progress.HP[tank], e.Cast)
			}
			if !slices.ContainsFunc(f.events, func(event fieldEvent) bool {
				return event.Kind == "rupture" && event.Actor == e.ID && event.Label == view.WindupCue && event.Radius == view.Radius
			}) {
				t.Fatal("missing second release")
			}
		})
	}
}

func TestBrokenwatchSidestep(t *testing.T) {
	for _, id := range []string{"archer", "watch"} {
		for _, dodge := range []bool{false, true} {
			f, i := patrolWindup(t, id)
			e := &f.Foes[i]
			hp := f.Progress.HP[tank]
			if dodge {
				f.Members[tank].X += e.Radius + 1
			}
			f.advanceFoe(i, e.Remaining+.01)
			damage := hp - f.Progress.HP[tank]
			if dodge && (e.Stun <= 0 || damage != 0) || !dodge && (e.Stun > 0 || damage <= 0) {
				t.Fatal(id, dodge, damage, e.Stun)
			}
			t.Logf("%s dodge=%t damage=%d hp=%d", id, dodge, damage, hp)
		}
	}
}

func TestQuarryLookout(t *testing.T) {
	for _, mode := range []string{"split", "basic", "active"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			if mode != "split" {
				f.unlock("rook")
				f.unlock("mira")
			}
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			lookout, hoist := f.foe("slate"), f.foe("mine")
			lookout.point = point{18, -36}
			hoist.point = point{28, -35}
			f.warp(point{22, -36})
			if mode == "split" {
				f.warp(point{14, -36})
			}
			f.selectTarget(lookout.ID)
			aim := f.frame(false).Focus
			if aim == nil || slices.Contains(aim.AssistIDs, hoist.ID) != (mode != "split") {
				t.Fatal("incorrect warning for the hoist", aim)
			}
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:slate"}), low: 100, companionsOnly: mode == "basic"}
			if !lookout.Chasing || hoist.Chasing != (mode != "split") {
				t.Fatal("unexpected pull", lookout.Chasing, hoist.Chasing, f.anchor())
			}
			if mode == "active" {
				if aim.CampCue != f.campLead.Party || !strings.Contains(aim.CampCue, hoist.Name) {
					t.Fatal("no priority target in linked preview", aim.CampCue)
				}
				c.tick("engage:" + hoist.ID)
			}
			for c.ticks < 500 && c.v.Combat {
				c.fight()
			}
			t.Logf("low=%d downs=%d counters=%d ticks=%d foes=%d,%d", c.low, c.downs, c.counters, c.ticks, lookout.HP, hoist.HP)
			if mode == "basic" {
				if c.downs == 0 || c.counters != 0 {
					t.Fatal("ignoring the hoist should put the party at risk")
				}
				return
			}
			if c.downs > 0 || lookout.HP > 0 || (hoist.HP == 0) != (mode == "active") {
				t.Fatal("failed to clear the intended guards")
			}
		})
	}
}

func TestQuarryCrossing(t *testing.T) {
	f := fresh(t)
	a := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "slate" })
	b := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "mine" })
	if a < 0 || b < 0 {
		t.Fatal("missing quarry patrols")
	}
	lookout, hoist := &f.Foes[a], &f.Foes[b]
	bend := point{24, -36}
	west := f.place("slate_pass").point
	var split, paired, longest, current float64
	for elapsed := 0.; elapsed < 180; elapsed += combatStep {
		f.Elapsed += combatStep
		f.patrol(a, combatStep)
		f.patrol(b, combatStep)
		if lookout.dist(west) <= lookout.Aggro && hoist.dist(west) > patrolAssistRange && f.mesh.clear(lookout.point, west) {
			split += combatStep
		}
		if lookout.dist(bend) <= lookout.Aggro && hoist.dist(bend) <= patrolAssistRange && f.mesh.clear(lookout.point, bend) && f.mesh.clear(hoist.point, bend) {
			paired += combatStep
			current += combatStep
			longest = max(longest, current)
		} else {
			current = 0
		}
	}
	t.Logf("in 180s, split %.1fs, paired %.1fs, longest crossing %.1fs", split, paired, longest)
	if longest < 2 || split < 45 {
		t.Fatal("missing paired or solo approach")
	}
}

func TestQuarryBend(t *testing.T) {
	basicLow := 100
	for _, passive := range []bool{true, false} {
		f := fresh(t)
		f.unlock("rook")
		f.unlock("mira")
		f.Progress.XP = f.rules.Levels[4]
		f.rest(&f.Progress)
		a := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "slate" })
		b := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "mine" })
		if a < 0 || b < 0 {
			t.Fatal("missing quarry patrols")
		}
		lookout, hoist := &f.Foes[a], &f.Foes[b]
		bend := point{24, -36}
		for f.Elapsed < 180 {
			f.Elapsed += combatStep
			f.patrol(a, combatStep)
			f.patrol(b, combatStep)
			if lookout.dist(bend) < 3 && hoist.dist(bend) < 7 {
				break
			}
		}
		t.Logf("time %.2f lookout %v hoist %v", f.Elapsed, lookout.point, hoist.point)
		f.warp(bend)
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:slate"}), low: 100, companionsOnly: passive}
		if !liveBlast(lookout) || !liveBlast(hoist) || lookout.Cast != "Slate sling" || hoist.Cast != "Drop ore cart" || lookout.Remaining >= hoist.Remaining {
			t.Fatal("no paired pull")
		}
		for c.ticks < 500 && c.v.Combat {
			c.fight()
		}
		t.Logf("basic=%t low=%d downs=%d counters=%d ticks=%d foes=%d,%d", passive, c.low, c.downs, c.counters, c.ticks, lookout.HP, hoist.HP)
		if passive {
			basicLow = c.low
			if basicLow > 30 || c.counters != 0 {
				t.Error("missed both warnings without danger")
			}
		} else if c.low <= basicLow || c.downs != 0 || c.counters == 0 || lookout.HP > 0 || hoist.HP > 0 {
			t.Error("countering the paired attacks should keep the party standing")
		}
	}
}
