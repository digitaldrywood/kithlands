package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func belfryTrial(t *testing.T, level int) (*fieldSession, *foeState) {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 7
	f.Progress.Battles = 7
	f.Progress.XP = f.rules.Levels[level-1]
	f.Seed = 100
	f.Progress.Weave = 2
	f.rest(&f.Progress)
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.rules.Foes[e.Kind].Boss {
			f.warp(e.add(point{-1.4, 0}))
			return f, e
		}
	}
	t.Fatal("No boss")
	return nil, nil
}

func TestFieldTelegraphDodge(t *testing.T) {
	for _, dodge := range []bool{true, false} {
		f, e := belfryTrial(t, 8)
		e.Hits = 1
		e.Chasing = true
		pulse(f, fieldCommand{})
		if e.Radius <= 0 || e.Remaining <= 0 {
			t.Fatal("missing telegraph")
		}
		before := f.Progress.HP
		center := point{e.AOEX, e.AOEZ}
		for e.Remaining > 0 {
			if (point{e.AOEX, e.AOEZ}) != center {
				t.Fatal("telegraph moved")
			}
			cmd := fieldCommand{}
			if dodge && f.anchor().dist(center) < 5 {
				cmd.DX = -1
			}
			pulse(f, cmd)
		}
		if dodge != (before == f.Progress.HP) {
			t.Fatalf("dodge=%t, before=%v, after=%v", dodge, before, f.Progress.HP)
		}
	}
}

func equipTrialGear(t *testing.T, f *fieldSession, quality int, bases ...string) {
	t.Helper()
	for _, base := range bases {
		item := f.rollLimitedItem(base, quality, quality, f.level())
		f.storeGear(item)
		f.commerce("equip:" + item.ID)
		worn := f.Equipment[len(f.Equipment)-1]
		if worn.TemplateID != base || !worn.Equipped || worn.OwnerID == "" || worn.OwnerID != f.wearer(item) {
			t.Fatalf("could not equip %s on %v: %s", base, f.Lineup, f.Progress.Message)
		}
	}
}

func equipTrialNecklaces(t *testing.T, f *fieldSession) {
	t.Helper()
	equipTrialGear(t, f, 1, "weirguard_neck", "ashwing_neck", "moondrop_neck")
}

func TestFieldBelfryBalance(t *testing.T) {
	for _, level := range []int{6, 8, 10} {
		for _, active := range []bool{false, true} {
			f, e := belfryTrial(t, level)
			var v fieldFrame
			steps := 0
			phase := 0
			elapsed := 0
			for ; elapsed < 1200 && e.HP > 0 && !e.Returning && f.anchor() != f.rules.Spawn; elapsed++ {
				cmd := fieldCommand{}
				if active && elapsed%8 == 0 && e.Chasing && f.Leader < len(v.Party) && f.Casting.Remaining <= 0 {
					exit := v.Party[f.Leader].DodgeExit
					switch {
					case exit != nil:
						if len(f.path) == 0 {
							cmd = fieldCommand{Go: true, point: *exit}
							steps++
						}
					case e.Remaining > .1 && f.Cooldowns["interrupt"] == 0 && f.Mana[tank] >= 8:
						cmd.Action = "interrupt"
					case e.Remaining > .1 && f.Cooldowns["guard"] == 0 && f.Mana[tank] >= 12:
						cmd.Action = "guard"
					case f.Progress.HP[tank] < 40 && f.Cooldowns["mend"] == 0 && f.Mana[healer] >= 23:
						cmd.Action = "mend"
					case f.Cooldowns["slash"] == 0 && f.Mana[tank] > 20:
						cmd.Action = "slash"
					case e.Remaining <= 0 && f.Cooldowns["spark"] == 0 && f.Mana[striker] >= 18:
						cmd.Action = "spark"
					}
				}
				v = pulse(f, cmd)
				phase = max(phase, e.Phase)
			}
			t.Logf("Lv%d active=%t %.1fs phase=%d steps=%d boss=%d party=%v", level, active, float64(elapsed)*.1, phase, steps, e.HP, f.Progress.HP)
			if active && level >= 8 && (phase < 3 || e.HP > 0) {
				t.Error("active level 8+ party should defeat the boss")
			}
			if !active && level <= 8 && e.HP == 0 {
				t.Error("idle low-level party should struggle")
			}
		}
	}
}

// Deliberately isolate the boss here. The full campaign test covers walking
// into this room through actual story, vault and navigation commands.
func TestFieldBelfryTeams(t *testing.T) {
	if testing.Short() {
		t.Skip("party matrix")
	}
	base, boss := belfryTrial(t, 6)
	heroes := base.heroes
	var roles [3][]string
	for i, h := range heroes {
		for j, role := range heroes[:3] {
			if h.Role == role.Role {
				roles[j] = append(roles[j], heroes[i].ID)
			}
		}
	}
	unansweredDowns := 0
	for _, policy := range []string{"no-guard-or-interrupt", "uncountered", "attentive", "relaxed"} {
		skipCounters := policy == "no-guard-or-interrupt" || policy == "uncountered"
		won, downs, tries := 0, 0, 0
		low := 100
		elapsed := 0.0
		for _, a := range roles[0] {
			for _, b := range roles[1] {
				for _, d := range roles[2] {
					f := copyCareer(t, base)
					f.events = nil
					e := f.foe(boss.ID)
					if e == nil {
						t.Fatal("missing Belfry boss", boss.ID)
					}
					f.warp(f.rules.Spawn)
					for _, id := range []string{a, b, d} {
						f.unlock(id)
						f.swap(id)
					}
					for i, member := range base.Company {
						if member.Class != base.hero(base.Lineup[i]).Class {
							t.Fatalf("trial changed starting class in slot %d", i)
						}
					}
					if f.Lineup != [3]string{a, b, d} || f.Progress.Size != 3 {
						t.Fatalf("expected %s %s %s, got %v: %s", a, b, d, f.Lineup, f.Progress.Message)
					}
					f.Trades["Alchemy"] = 5
					f.warp(f.place("distillery").point)
					f.give("blossom", 1)
					f.give("sage", 1)
					f.commerce("make:dew")
					if f.Buffs["Moonlight"] <= f.Elapsed {
						t.Fatalf("could not brew Lunar dew: %s", f.Progress.Message)
					}
					levels := f.heroLevels(f.Lineup, f.Masteries)
					if levels != [3]int{6, 6, 6} || e.ID != f.reprise.Boss {
						t.Fatalf("unexpected levels %v or boss %s", levels, e.ID)
					}
					f.warp(e.add(point{-1.4, 0}))
					c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100, relaxed: policy == "relaxed", skipCounters: skipCounters, skipAncestry: policy == "uncountered"}
					for f.Elapsed < 100 && c.v.Combat {
						c.fight()
					}
					t.Logf("trial,%s,%s,%s,%s,%d,%d,%d,%d,%d,%d,%d,%.1f", policy, a, b, d, levels[0], levels[1], levels[2], c.counters, c.downs, c.low, e.HP, f.Elapsed)
					if skipCounters != (c.counters == 0) || c.combat == 0 {
						t.Fatalf("%s %v had %d combat ticks and %d counters", policy, f.Lineup, c.combat, c.counters)
					}
					tries++
					downs += c.downs
					low = min(low, c.low)
					if e.HP == 0 {
						won++
						elapsed += f.Elapsed
					} else {
						t.Logf("%s failed: %v after %.1fs", policy, f.Lineup, f.Elapsed)
					}
				}
			}
		}
		t.Logf("%s wins=%d/%d downs=%d min HP %d%% mean winning time %.1fs", policy, won, tries, downs, low, elapsed/float64(max(1, won)))
		switch policy {
		case "uncountered":
			unansweredDowns = downs
			if won == 0 || won == tries {
				t.Errorf("expected some lineups to survive unanswered blasts and others to fall, got %d/%d wins", won, tries)
			}
		case "attentive", "relaxed":
			if won < tries {
				t.Errorf("every party should have a winning response at %s speed, got %d/%d wins", policy, won, tries)
			}
			if downs >= unansweredDowns {
				t.Errorf("countering should reduce knockdowns, got %d against %d without counters", downs, unansweredDowns)
			}
		}
	}
}

func TestFieldVaultPacks(t *testing.T) {
	f := fresh(t)
	count := 0
	for i, p := range f.world.Patrols {
		if p.Group == "" || p.Group != p.ID {
			continue
		}
		count++
		f.warp(p.add(point{2.8, 0}))
		pulse(f, fieldCommand{})
		if !f.Foes[i].Chasing || !f.Foes[i+1].Chasing {
			t.Fatalf("%s pack failed to engage", p.ID)
		}
		for _, member := range f.world.Patrols[i : i+2] {
			if !f.mesh.clear(member.point, point{member.ToX, member.ToZ}) {
				t.Fatal("blocked patrol", member.ID)
			}
		}
		f.recall()
	}
	if count != 3 {
		t.Fatal("expected three vault packs", count)
	}
}

func TestUndertowWarnings(t *testing.T) {
	checkPatrolDive(t, "vault_flood_sentry", "Sluice dive", .85)
	checkAcidSpread(t, "vault_flood", "Sluice burst", "Backwash")
}

func TestUndertowParty(t *testing.T) {
	for _, mode := range []string{"basic", "active", "relaxed"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			f.unlock("mira")
			f.Progress.XP = f.rules.Levels[4]
			f.rest(&f.Progress)
			jelly, bat := f.foe("vault_flood"), f.foe("vault_flood_sentry")
			f.warp(bat.add(point{X: -3}))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:" + bat.ID}), low: 100, companionsOnly: mode == "basic", relaxed: mode == "relaxed"}
			for c.ticks < 500 && c.v.Combat {
				c.fight()
			}
			t.Logf("low=%d downs=%d counters=%d ticks=%d foes=%d,%d", c.low, c.downs, c.counters, c.ticks, jelly.HP, bat.HP)
			if mode == "basic" {
				if c.low > 35 || c.counters > 0 {
					t.Fatal("the party ignored both warnings without danger")
				}
				return
			}
			if c.counters == 0 || c.low <= 35 || c.downs > 0 || jelly.HP > 0 || bat.HP > 0 {
				t.Fatal("party failed to clear the channel")
			}
		})
	}
}

func TestSilverReedParty(t *testing.T) {
	passiveLow := 0
	for _, mode := range []string{"idle", "basic", "active", "relaxed"} {
		f := fresh(t)
		f.unlock("rook")
		f.unlock("mira")
		f.Progress.XP = f.rules.Levels[5]
		f.rest(&f.Progress)
		jelly, thief := f.foe("bog"), f.foe("shrine_thief")
		if jelly == nil || thief == nil || jelly.Level != 6 || thief.Level != 6 {
			t.Fatal("missing level six shrine patrol")
		}
		f.warp(point{42, 57})
		for range 5 {
			f.fight(combatStep)
		}
		if !liveBlast(thief) || !liveBlast(jelly) || thief.Cast != "Reed volley" || jelly.Cast != "Mire bloom" || thief.Remaining >= jelly.Remaining {
			t.Fatal("missing staggered volley and bloom", thief.fieldCast, jelly.fieldCast)
		}
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:" + thief.ID}), low: 100, companionsOnly: mode == "basic", relaxed: mode == "relaxed"}
		for c.ticks < 500 && c.v.Combat {
			if mode == "idle" {
				c.tick("")
			} else {
				c.fight()
			}
		}
		t.Logf("%s low=%d downs=%d counters=%d ticks=%d foes=%d,%d", mode, c.low, c.downs, c.counters, c.ticks, jelly.HP, thief.HP)
		if mode == "idle" || mode == "basic" {
			passiveLow = max(passiveLow, c.low)
			if c.low > 35 || c.counters != 0 {
				t.Error("ignoring both warnings left the party too safe")
			}
		} else if c.low <= passiveLow || c.counters == 0 || c.downs > 0 || jelly.HP > 0 || thief.HP > 0 {
			t.Error("countering failed to improve the outcome", mode)
		}
	}
}

func TestSilverReedSplit(t *testing.T) {
	f := fresh(t)
	jelly, thief := f.foe("bog"), f.foe("shrine_thief")
	f.warp(jelly.add(point{X: 3}))
	for range 5 {
		f.fight(combatStep)
	}
	if !liveBlast(jelly) || thief.Chasing {
		t.Fatal("could not pull the jelly alone from the east", jelly.point, thief.point)
	}
}

func TestUndertowLegacyPatrol(t *testing.T) {
	checkLegacyPatrol(t, "vault_flood_sentry", "vault_flood", "vault_dawn")
}

func TestSilverReedLegacyPatrol(t *testing.T) {
	checkLegacyPatrol(t, "shrine_thief", "bog", "ferry")
}

func checkLegacyPatrol(t *testing.T, added, first, second string) {
	t.Helper()
	f := fresh(t)
	for i, e := range f.Foes {
		if e.ID == added {
			f.Foes = append(f.Foes[:i], f.Foes[i+1:]...)
			break
		}
	}
	if f.foe(added) != nil {
		t.Fatal("expected an older patrol roster")
	}
	f.foe(first).HP = 19
	f.foe(second).HP = 23
	g := reloadOrders(t, f)
	if len(g.Foes) != len(f.Foes)+1 || g.foe(added) == nil || g.foe(first).HP != 19 || g.foe(second).HP != 23 {
		t.Fatal("new patrol displaced an existing patrol", added)
	}
}

func TestUndertowPractice(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[4])
	f.rest(&f.Progress)
	f.journalAction("guide:seen")
	f.warp(point{243, 0})
	f.selectTarget("vault_flood_sentry")
	path := filepath.Join(t.TempDir(), "undertow.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	g, err := game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	for range 150 {
		g.fight(combatStep)
	}
	v := g.frame(true)
	if v.Creating || v.Combat || v.Level != 5 || len(v.Party) != 3 || v.Target != "vault_flood_sentry" {
		t.Fatal("lost staging position", v.Creating, v.Combat, v.Level, len(v.Party), v.Target)
	}
	if target := os.Getenv("FIELD_UNDERTOW_PRACTICE"); target != "" {
		if err := os.Link(path, target); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBankRushFormation(t *testing.T) {
	for _, layout := range []struct {
		formation string
		caught    int
	}{{"wedge", 3}, {"column", 2}, {"spread", 1}} {
		t.Run(layout.formation, func(t *testing.T) {
			f, i := patrolWindup(t, "ravens")
			f.unlock("rook")
			f.unlock("mira")
			f.rest(&f.Progress)
			f.Facing = point{Z: 1}
			f.Formation = layout.formation
			e := &f.Foes[i]
			center := point{e.AOEX, e.AOEZ}
			f.warpInFormation(center)
			if caught := f.impactCount(center, e.Radius); caught != layout.caught {
				t.Fatalf("expected %d in the rush, found %d at %v", layout.caught, caught, f.Members)
			}
			if extra := f.announcedPower(e) - f.blastPower(e, 1); extra != 3*(layout.caught-1) {
				t.Fatal("unexpected overlap power", extra)
			}
			before := f.Progress.HP
			preview := f.frame(false).Party
			f.advanceFoe(i, e.Remaining+.01)
			for slot := range f.Progress.Size {
				if loss := before[slot] - f.Progress.HP[slot]; loss != min(before[slot], preview[slot].ImpactDamage) {
					t.Fatalf("hero %d lost %d, forecast %d", slot, loss, preview[slot].ImpactDamage)
				}
			}
			t.Logf("caught %d, tank lost %d HP", layout.caught, before[tank]-f.Progress.HP[tank])
		})
	}
}

func TestRiggingDiveSpread(t *testing.T) {
	for _, id := range []string{"ferry", "ravens"} {
		for _, tempest := range []bool{false, true} {
			f, i := patrolWindup(t, id)
			f.unlock("rook")
			f.unlock("mira")
			f.Tempest = tempest
			f.rest(&f.Progress)
			e := &f.Foes[i]
			center := point{e.AOEX, e.AOEZ}
			f.warp(center)
			for slot := range f.Progress.Size {
				f.Members[slot] = center
			}
			rate := 3
			if tempest {
				rate = f.rules.Tempest.Overlap
			}
			all := f.announcedPower(e)
			before := f.frame(false).Party[tank].ImpactDamage
			f.Members[healer].X += e.Radius + 1
			if got := all - f.announcedPower(e); got != rate {
				t.Fatalf("%s tempest=%t leaving the mark removed %d power, want %d", id, tempest, got, rate)
			}
			f.Progress.HP[striker] = 0
			if got := all - f.announcedPower(e); got != 2*rate {
				t.Fatal("fallen companion counted in warning", id, got)
			}
			f.Progress.HP[striker] = 1
			preview := f.frame(false)
			if preview.Party[healer].ImpactDamage != 0 || rate > 0 && preview.Party[tank].ImpactDamage >= before {
				t.Fatal("warning did not respond to spreading", id)
			}
			hp := f.Progress.HP
			f.advanceFoe(i, e.Remaining+.01)
			for slot := range f.Progress.Size {
				if lost, want := hp[slot]-f.Progress.HP[slot], min(hp[slot], preview.Party[slot].ImpactDamage); lost != want {
					t.Fatalf("%s slot %d lost %d, preview %d", id, slot, lost, want)
				}
			}
			t.Logf("%s tempest=%t tank damage stacked %d, spread %d", id, tempest, before, preview.Party[tank].ImpactDamage)
		}
	}
}

func TestPatrolHealthAfterUpdate(t *testing.T) {
	for _, mode := range []string{"untouched", "engaged", "injured", "defeated"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			e := f.foe("vault_hound")
			current := e.MaxHP
			e.MaxHP -= 355
			e.HP = e.MaxHP
			want := current
			switch mode {
			case "engaged":
				e.Chasing = true
				want = e.HP
			case "injured":
				e.HP /= 2
				want = e.HP
			case "defeated":
				e.HP, e.Respawn, want = 0, 20, 0
			}
			f = reloadOrders(t, f)
			for _, saved := range f.Foes {
				if saved.ID == e.ID {
					if saved.MaxHP != current || saved.HP != want {
						t.Fatalf("got %d/%d after reload, want %d/%d", saved.HP, saved.MaxHP, want, current)
					}
					return
				}
			}
			t.Fatal("missing patrol after reload")
		})
	}
}

func TestNightWatchDive(t *testing.T) {
	checkPatrolDive(t, "stalker", "Roadside dive", 1.45)
}

func TestDiveForecast(t *testing.T) {
	f, i := patrolWindup(t, "ferry")
	e := &f.Foes[i]
	s := f.currentPatrol(i).Opener
	base := f.combatSpec(e.fieldEnemy).Power + e.Level
	if s.Impact <= 0 || f.announcedPower(e) != base+s.Impact || f.blastPower(e, 3) != base+s.Impact+2*s.CrowdPower {
		t.Fatal("incorrect dive or overlap forecast")
	}
	before := f.Progress.HP[tank]
	want := f.incomingDamage(e, tank, base+s.Impact, true, false)
	f.advanceFoe(i, e.Remaining+.01)
	if got := before - f.Progress.HP[tank]; got != want {
		t.Fatalf("dive took %d HP, expected %d", got, want)
	}
}

func TestFerryBankAttacks(t *testing.T) {
	t.Run("wolf", func(t *testing.T) { checkPatrolDive(t, "ravens", "Bank rush", 1.45) })
	t.Run("bat", func(t *testing.T) { checkPatrolDive(t, "ferry", "Rigging dive", 1.45) })
}

func TestFerryDodgeRecovery(t *testing.T) {
	for _, id := range []string{"ravens", "ferry"} {
		t.Run(id, func(t *testing.T) {
			f, i := patrolWindup(t, id)
			e := &f.Foes[i]
			start, hp := f.anchor(), f.Progress.HP[tank]
			f.Members[tank].X += e.Radius + 1
			f.advanceFoe(i, e.Remaining+.01)
			s := f.currentPatrol(i).Opener
			if e.Stun != s.Recovery || e.Stun <= s.NextAttack || f.Progress.HP[tank] != hp {
				t.Fatal("dodge did not earn the full recovery window")
			}
			f.Members[tank] = start
			f.advanceFoe(i, s.Recovery/2)
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			f.advanceFoe(i, s.Recovery/2)
			if f.Progress.HP[tank] != hp || e.Hits != 2 {
				t.Fatal("patrol attacked during the counter window")
			}
			f.advanceFoe(i, .05)
			if f.Progress.HP[tank] >= hp || e.Hits != 3 || e.Timer != f.rules.Foes[e.Kind].Interval {
				t.Fatal("patrol delayed its next swing after recovering", e.Timer, e.Stun, e.Hits)
			}
		})
	}
}

func TestFerryDazeRecovery(t *testing.T) {
	for _, tc := range []struct {
		id, cast string
	}{
		{"ravens", "Bank rush"},
		{"ferry", "Rigging dive"},
		{"ferry", "Rigging echo"},
	} {
		t.Run(tc.cast, func(t *testing.T) {
			f, i := patrolWindup(t, tc.id)
			e := &f.Foes[i]
			if tc.cast == "Rigging echo" {
				f.advanceFoe(i, e.Remaining+.01)
			}
			if e.Cast != tc.cast || !liveBlast(e) {
				t.Fatal("missing patrol cast", e.fieldCast)
			}
			e.point = f.anchor().add(point{Z: 1})
			f.resolveCast("interrupt", e)
			if e.Stun != 2 || e.Remaining > 0 {
				t.Fatal("Daze should stop the cast and stun for two seconds", e.Stun, e.fieldCast)
			}
			hp := f.Progress.HP[tank]
			f.advanceFoe(i, 1)
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if e.Stun != 1 || e.Remaining > 0 {
				t.Fatal("lost interrupt during reload", e.Stun, e.fieldCast)
			}
			f.advanceFoe(i, 1)
			if f.Progress.HP[tank] != hp || e.Hits != 2 {
				t.Fatal("patrol attacked during Daze")
			}
			f.advanceFoe(i, .05)
			if f.Progress.HP[tank] >= hp || e.Hits != 3 || e.Timer != f.rules.Foes[e.Kind].Interval {
				t.Fatal("expected a normal swing after Daze", e.Timer, e.Stun, e.Hits)
			}
		})
	}
}

func TestFerryDazeOrdinaryCast(t *testing.T) {
	f, i := patrolWindup(t, "ravens")
	e := &f.Foes[i]
	f.markCast(e, f.rules.Foes[e.Kind].Cast, 1.6, 2.35, f.anchor())
	f.resolveCast("interrupt", e)
	if e.Timer != 1.5 || e.Stun != 2 || e.Remaining > 0 {
		t.Fatal("ordinary cast lost its recovery", e.Timer, e.Stun, e.fieldCast)
	}
}

func TestRiggingEchoSpread(t *testing.T) {
	f, i := patrolWindup(t, "ferry")
	wolf := f.foe("ravens")
	wolf.HP, wolf.Respawn = 0, 30
	e := &f.Foes[i]
	f.Shield = 3
	f.advanceFoe(i, e.Remaining+.01)
	f.unlock("rook")
	f.unlock("mira")
	f.rest(&f.Progress)
	center := point{e.AOEX, e.AOEZ}
	f.warpInFormation(center)
	f.Shield = e.Remaining + 1
	stacked := f.frame(false)
	if v := stacked.Enemies[i]; v.Cast != "Rigging echo" || v.ImpactSlots != 7 || v.ExposedSlots != 0 || v.CastWarning != "Spread · 3 inside · +6 power" {
		t.Fatal(v.Cast, v.CastWarning, v.ImpactSlots, v.ExposedSlots)
	}
	f.Shield = 0
	if out := os.Getenv("KITHLANDS_STACKED_ECHO_SAVE"); out != "" {
		path := filepath.Join(t.TempDir(), "stacked.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(path, out); err != nil {
			t.Fatal(err)
		}
	}
	power := f.announcedPower(e)
	f.Members[healer].X = center.X + e.Radius + 1
	preview := f.frame(false)
	if v := preview.Enemies[i]; v.CastWarning != "Spread · 2 inside · +3 power" || power-f.announcedPower(e) != 3 {
		t.Fatal(v.CastWarning, power, f.announcedPower(e))
	}
	f.Members[striker].X = center.X + e.Radius + 1
	if v := f.frame(false).Enemies[i]; v.CastWarning != f.currentPatrol(i).FollowUp.Warning || power-f.announcedPower(e) != 6 {
		t.Fatal(v.CastWarning, power, f.announcedPower(e))
	}
	f.Members[striker] = center
	hp := f.Progress.HP
	f.advanceFoe(i, e.Remaining+.01)
	for slot := range f.Progress.Size {
		if loss, want := hp[slot]-f.Progress.HP[slot], preview.Party[slot].ImpactDamage; loss != min(want, hp[slot]) {
			t.Fatalf("slot %d lost %d, forecast %d", slot, loss, want)
		}
	}
}

func TestRiggingEchoGuard(t *testing.T) {
	f, i := patrolWindup(t, "ferry")
	e := &f.Foes[i]
	f.Shield = 3
	f.advanceFoe(i, e.Remaining+.01)
	if e.Cast != "Rigging echo" {
		t.Fatal("expected a second warning after the blocked dive")
	}
	f.Shield = e.Remaining + 1
	hp := f.Progress.HP[tank]
	f.advanceFoe(i, e.Remaining+.01)
	if f.Progress.HP[tank] >= hp || f.frame(false).Party[tank].Wound != 0 {
		t.Fatal("a guarded echo must deal reduced damage without wounding")
	}
}

func TestRiggingEcho(t *testing.T) {
	for _, move := range []bool{false, true} {
		f, i := patrolWindup(t, "ferry")
		e := &f.Foes[i]
		center := f.anchor()
		wolf := f.foe("ravens")
		wolf.HP, wolf.Respawn = 0, 30
		f.Shield = 3
		if cue := f.frame(false).Enemies[i].WindupCue; cue != "dive" {
			t.Fatal("unexpected opening cue", cue)
		}
		waitFor(t, f, func() bool { return e.Cast == "Rigging echo" })
		if cue := f.frame(false).Enemies[i].WindupCue; cue != "rigging_echo" {
			t.Fatal("missing echo cue after a block", cue)
		}
		f = reloadOrders(t, f)
		e = &f.Foes[i]
		v := f.frame(false)
		if e.Cast != "Rigging echo" || e.Remaining <= f.Shield || e.Radius <= f.currentPatrol(i).Opener.Radius || (point{e.AOEX, e.AOEZ}) != center || v.Enemies[i].CastWarning == "" || v.Enemies[i].WindupCue != "rigging_echo" {
			t.Fatal("missing widening echo after reload", e.fieldCast, v.Enemies[i].CastWarning, v.Enemies[i].WindupCue)
		}
		m := v.Party[tank]
		if m.ImpactGuarded || m.ImpactDamage <= 0 || m.DodgeExit == nil {
			t.Fatal("missing escape or unguarded damage forecast", m.ImpactGuarded, m.ImpactDamage, m.DodgeExit)
		}
		if out := os.Getenv("KITHLANDS_ECHO_SAVE"); out != "" && !move {
			path := filepath.Join(t.TempDir(), "echo.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(path, out); err != nil {
				t.Fatal(err)
			}
		}
		if m.Wound != 0 {
			t.Fatal("the blocked opening dive must not wound", m.Wound)
		}
		want := m.ImpactDamage
		hp := f.Progress.HP[tank]
		cmd := fieldCommand{}
		if move {
			cmd = fieldCommand{Go: true, point: *m.DodgeExit}
			want = 0
		}
		pulse(f, cmd)
		waitFor(t, f, func() bool { return !liveBlast(e) })
		if lost := hp - f.Progress.HP[tank]; lost != want || liveBlast(e) {
			t.Fatal("unexpected echo result", move, lost, want, e.fieldCast)
		}
		after := f.frame(false).Party[tank]
		if move {
			if after.Wound != 0 || f.afterWound(tank, 10) != 10 {
				t.Fatal("leaving the echo should prevent the wound")
			}
		} else {
			r := f.rules.Resonance
			if after.Wound <= 0 || after.Wound > r.WoundSeconds || after.HealLoss != r.WoundPercent || f.afterWound(tank, 10) >= 10 {
				t.Fatal("standing in the echo should reduce healing", after.Wound, after.HealLoss)
			}
		}
		if !slices.ContainsFunc(f.events, func(event fieldEvent) bool {
			return event.Kind == "rupture" && event.Actor == e.ID && event.Label == v.Enemies[i].WindupCue && event.Radius == v.Enemies[i].Radius && (point{event.X, event.Z}) == center
		}) {
			t.Fatal("echo release did not match warning", move, f.events)
		}
	}
}

func TestFerryAttackDelay(t *testing.T) {
	for id, delay := range map[string]float64{"ferry": 1.35, "ravens": 1.15} {
		t.Run(id, func(t *testing.T) {
			f, i := patrolWindup(t, id)
			e := &f.Foes[i]
			f.advanceFoe(i, e.Remaining+.01)
			if e.Timer != delay || e.Stun > 0 || e.Hits != 2 {
				t.Fatal("unexpected landing", e.Timer, e.Stun, e.Hits)
			}
			if id == "ferry" {
				if e.Cast != "Rigging echo" {
					t.Fatal("expected echo before returning to basic attacks")
				}
				f.Members[tank].X += e.Radius + 1
				f.advanceFoe(i, e.Remaining+.01)
				f.Members[tank] = point{X: e.X, Z: e.Z + 1}
				if e.Timer != delay || liveBlast(e) {
					t.Fatal("echo did not end with the attack delay", e.Timer)
				}
			}
			hp := f.Progress.HP[tank]
			f.advanceFoe(i, delay-.05)
			if f.Progress.HP[tank] != hp {
				t.Fatal("attack landed too early")
			}
			f.advanceFoe(i, .06)
			if f.Progress.HP[tank] >= hp || e.Hits != 3 || e.Timer != f.rules.Foes[e.Kind].Interval {
				t.Fatal("expected one quick attack then normal cadence", hp, f.Progress.HP, e.Hits, e.Timer)
			}
		})
	}
}

func TestNightFerry(t *testing.T) {
	for _, mode := range []string{"active", "relaxed", "basic"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			f.unlock("mira")
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			f.warp(f.place("warden").point)
			if f.questAction("quest:accept:night_ferry") {
				t.Fatal("offered before the first crossing")
			}
			f.questItem("done:letter", 1)
			if !f.questAction("quest:accept:night_ferry") {
				t.Fatal("missing ferry offer")
			}
			f.warp(point{12, 37})
			for range 5 {
				f.fight(combatStep)
			}
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:ferry"}), low: 100, companionsOnly: mode == "basic", relaxed: mode == "relaxed"}
			for c.ticks < 500 && c.v.Combat {
				c.fight()
			}
			t.Logf("low=%d downs=%d counters=%d ticks=%d paired=%d", c.low, c.downs, c.counters, c.ticks, f.Marks["paired:night_ferry"])
			if mode == "basic" {
				if c.low > 35 && c.downs == 0 {
					t.Fatal("ignoring both attacks was too safe")
				}
				return
			}
			if c.downs > 0 || c.v.Combat || c.counters == 0 || f.Marks["paired:night_ferry"] != 1 {
				t.Fatal("failed to clear the landing in one fight")
			}
			f = reloadOrders(t, f)
			f.warp(f.place("warden").point)
			gold, equipment := f.Gold, len(f.Equipment)
			if !f.questAction("quest:night_ferry") || f.Gold != gold+13 || len(f.Equipment) != equipment || f.questAction("quest:night_ferry") {
				t.Fatal("incorrect ferry reward")
			}
		})
	}
}

func TestFerryBank(t *testing.T) {
	for _, mode := range []string{"solo", "basic", "active", "relaxed"} {
		f := fresh(t)
		if mode != "solo" {
			f.unlock("rook")
			f.unlock("mira")
		}
		f.Progress.XP = f.rules.Levels[3]
		f.rest(&f.Progress)
		wolf, bat := f.foe("ravens"), f.foe("ferry")
		if mode == "solo" {
			i, _ := f.liveFoe(bat.ID)
			route := f.currentPatrol(i)
			bat.point = point{route.ToX, route.ToZ}
			f.warp(f.place("ferry_roost").point)
		} else {
			f.warp(point{12, 37})
		}
		for range 5 {
			f.fight(combatStep)
		}
		if bat.Level != 4 || wolf.Level != 3 || !liveBlast(bat) || bat.Cast != "Rigging dive" {
			t.Fatal("missing ferry dive", bat.fieldCast)
		}
		if mode == "solo" {
			if wolf.Chasing {
				t.Fatal("the far end of the landing should isolate the bat")
			}
		} else if !liveBlast(wolf) || wolf.Cast != "Bank rush" || wolf.Remaining >= bat.Remaining {
			t.Fatal("the wolf should strike before the bat", wolf.fieldCast, bat.fieldCast)
		}
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:" + bat.ID}), low: 100, companionsOnly: mode == "basic", relaxed: mode == "relaxed"}
		for c.ticks < 500 && c.v.Combat {
			c.fight()
		}
		t.Logf("%s low=%d downs=%d counters=%d ticks=%d wolf=%d bat=%d", mode, c.low, c.downs, c.counters, c.ticks, wolf.HP, bat.HP)
		if mode == "basic" {
			if c.low > 35 || c.counters != 0 {
				t.Error("the party ignored both attacks without danger")
			}
			continue
		}
		if c.low <= 35 || c.downs > 0 || c.counters == 0 || bat.HP > 0 || c.v.Combat {
			t.Error("failed to clear the landing", mode)
		}
		if mode == "solo" && wolf.HP != wolf.MaxHP || mode != "solo" && wolf.HP > 0 {
			t.Error("unexpected wolf involvement", mode, wolf.HP)
		}
	}
}

func TestCinderRoadParty(t *testing.T) {
	basicLow := 100
	for _, mode := range []string{"basic", "active", "relaxed"} {
		f := fresh(t)
		f.unlock("rook")
		f.unlock("mira")
		f.Progress.XP = f.rules.Levels[3]
		f.rest(&f.Progress)
		wolf, thief := f.foe("scoria"), f.foe("saddle_thief")
		if wolf == nil || thief == nil || wolf.Level != 4 || thief.Level != 4 {
			t.Fatal("missing level four Cinder road patrol")
		}
		wolf.Z = -17
		f.warp(point{36, -14})
		for range 5 {
			f.fight(combatStep)
		}
		if !liveBlast(wolf) || !liveBlast(thief) || wolf.Cast != "Cinder pounce" || thief.Cast != "Whistler’s volley" || wolf.Remaining >= thief.Remaining {
			t.Fatal("missing staggered attacks", wolf.fieldCast, thief.fieldCast)
		}
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:" + wolf.ID}), low: 100, companionsOnly: mode == "basic", relaxed: mode == "relaxed"}
		for c.ticks < 500 && c.v.Combat {
			c.fight()
		}
		t.Logf("%s low=%d downs=%d counters=%d ticks=%d wolf=%d thief=%d", mode, c.low, c.downs, c.counters, c.ticks, wolf.HP, thief.HP)
		if mode == "basic" {
			basicLow = c.low
			if basicLow > 35 || c.counters != 0 {
				t.Error("ignoring the ambush left the party too safe")
			}
		} else if c.low <= basicLow || c.downs != 0 || c.counters == 0 || wolf.HP > 0 || thief.HP > 0 {
			t.Error("responding to the ambush failed to protect the party", mode)
		}
	}
}

func TestCinderRoadSolo(t *testing.T) {
	f := fresh(t)
	wolf, thief := f.foe("scoria"), f.foe("saddle_thief")
	f.warp(point{36, -12})
	for range 5 {
		f.fight(combatStep)
	}
	if !liveBlast(wolf) || thief.Chasing {
		t.Fatal("southern approach failed to isolate the wolf", wolf.point, thief.point)
	}
}

func TestCinderRoadLeap(t *testing.T) {
	checkPatrolDive(t, "scoria", "Cinder pounce", 1.45)
}

func TestCinderRoadHowl(t *testing.T) {
	for _, response := range []string{"guard", "escape", "stay"} {
		t.Run(response, func(t *testing.T) {
			f, i := patrolWindup(t, "scoria")
			e := &f.Foes[i]
			mark := f.anchor()
			if response == "guard" {
				pulse(f, fieldCommand{Action: "guard"})
				if f.Shield <= 0 {
					t.Fatal("guard unavailable")
				}
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response == "guard" {
				if liveBlast(e) {
					t.Fatal("guard failed to stop the howl")
				}
				return
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			view := f.frame(false).Enemies[i]
			if e.Cast != "Cinder howl" || view.CastWarning == "" || view.OpenerTravel != 0 || view.WindupCue != "howl" || (point{e.AOEX, e.AOEZ}) != mark || e.Radius <= 1.7 {
				t.Fatal("lost howl after landing", e.Cast, view.WindupCue, view.CastWarning)
			}
			if response == "escape" {
				exit := f.frame(false).Party[tank].DodgeExit
				if exit == nil {
					t.Fatal("no escape from howl")
				}
				f.Members[tank] = *exit
			}
			at, hp := e.point, f.Progress.HP[tank]
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || e.point != at || (f.Progress.HP[tank] < hp) != (response == "stay") {
				t.Fatal("howl moved, repeated or hit the wrong area", at, e.point, hp, f.Progress.HP[tank])
			}
		})
	}
}

func TestCinderRoadIsolated(t *testing.T) {
	for _, basic := range []bool{true, false} {
		f := fresh(t)
		f.unlock("rook")
		f.unlock("mira")
		f.Progress.XP = f.rules.Levels[3]
		f.rest(&f.Progress)
		f.warp(point{36, -12})
		wolf := f.foe("scoria")
		for range 5 {
			f.fight(combatStep)
		}
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "engage:scoria"}), low: 100, companionsOnly: basic, patrolImpacts: map[string]int{}}
		for c.ticks < 500 && c.v.Combat {
			c.fight()
		}
		t.Logf("basic=%v low=%d downs=%d counters=%d ticks=%d hits=%v", basic, c.low, c.downs, c.counters, c.ticks, c.patrolImpacts)
		if wolf.HP > 0 || f.foe("saddle_thief").Chasing || c.downs != 0 || (c.patrolImpacts["Cinder howl"] > 0) != basic || basic && c.low > 35 || !basic && c.low < 60 {
			t.Error("unexpected isolated wolf outcome")
		}
	}
}

func TestCinderRoadLegacyPatrol(t *testing.T) {
	checkLegacyPatrol(t, "saddle_thief", "scoria", "briar")
}

func TestCinderRoadCrossing(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	wolf, thief := f.foe("scoria"), f.foe("saddle_thief")
	for i := range f.Foes {
		if &f.Foes[i] == thief {
			for elapsed := 0.0; elapsed < 12 && !thief.Reverse; elapsed += combatStep {
				f.Elapsed += combatStep
				f.patrol(i, combatStep)
			}
		}
	}
	if !thief.Reverse {
		t.Fatal("thief never reached the eastern turn")
	}
	wolf.Z = -17
	f.warp(point{36, -14})
	for elapsed := 0.0; elapsed < 4; elapsed += combatStep {
		f.fight(combatStep)
		if thief.Chasing {
			t.Fatalf("only %.2f seconds to pull the wolf at the bend", elapsed)
		}
	}
	if !wolf.Chasing || f.Progress.HP[tank] <= 0 {
		t.Fatal("lost the isolated pull", wolf.Chasing, f.Progress.HP)
	}
}
