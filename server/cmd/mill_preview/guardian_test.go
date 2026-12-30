package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReinforcementFormation(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Waves > 1 })
			f.warp(f.contractGoal().point)
			f.spawnWave()
			for _, e := range f.contractEnemies() {
				if e.HP > 0 {
					f.hit(e, tank, e.HP, "link")
				}
			}
			entries := f.frame(false).Reinforcements.Entries
			for leader := range f.Progress.Size {
				f.Leader = leader
				f.Facing = point{X: -1}
				f.warp(f.contractGoal().point)
				anchor := f.anchor()
				for range 40 {
					f.move(.05)
				}
				settled := f.Members
				f.move(.05)
				if f.Members != settled {
					t.Fatal("formation still moving", leader, settled, f.Members)
				}
				if f.anchor() != anchor {
					t.Fatal("moved controlled hero")
				}
				for i := range f.Progress.Size {
					if i == leader {
						continue
					}
					at := f.Members[i]
					if at.dist(entries[0]) > f.attackReach(i) || !f.mesh.clear(at, entries[0]) {
						t.Fatal("out of position", leader, i, at, entries)
					}
					if f.attackReach(i) > 3 {
						for _, entry := range entries {
							if at.dist(entry) < meleeBuffer {
								t.Fatal("back line on incoming wave", leader, i, at, entries)
							}
						}
					}
				}
			}
			f.Leader = tank
			f.warp(f.contractGoal().point)
			f.posts = map[string]point{f.Lineup[healer]: f.Members[healer]}
			f.move(.05)
			if f.Members[healer] != f.anchor() {
				t.Fatal("ignored hold order")
			}
			f.posts = nil
			f.direction = point{X: -1}
			start := f.anchor()
			f.move(.05)
			if f.anchor() == start || f.Members[healer].X <= start.X {
				t.Fatal("ignored travel formation", start, f.Members)
			}
		})
	}
}

func TestGuardianArrival(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			goal, stage := f.contractGoal(), f.contractStage()
			f.warp(goal.point)
			if !f.contractSite(goal) || f.Contract.Wave != 0 || f.Contract.Delay != reinforcementDelay {
				t.Fatal("guardian skipped the countdown", f.Contract)
			}
			const step = .0625
			for range 8 {
				f.move(step)
				f.contractTick(step)
			}
			f.contractSite(goal)
			f = reloadOrders(t, f)
			notice := f.frame(false).Reinforcements
			if notice == nil || notice.Cast != stage.Elite || notice.Duration != reinforcementDelay || notice.Remaining != reinforcementDelay-.5 || len(notice.Entries) != 1 {
				t.Fatal("repeat click or reload changed the guardian warning", notice)
			}
			entry := notice.Entries[0]
			for range int((reinforcementDelay-.5)/step) - 1 {
				f.move(step)
				f.contractTick(step)
			}
			if f.Contract.Wave != 0 || f.inBattle() || f.anchor() != goal.point {
				t.Fatal("premature pull or controlled hero moved", f.Contract.Wave, f.Members)
			}
			for i := range f.Progress.Size {
				if i != f.Leader && f.attackReach(i) > 3 {
					at := f.Members[i]
					if at == goal.point || at.dist(entry) <= meleeBuffer || at.dist(entry) > f.attackReach(i) || !f.mesh.clear(at, entry) {
						t.Fatal("back line not ready for guardian", i, at, entry)
					}
				}
			}
			f.move(step)
			f.contractTick(step)
			pair := f.contractEnemies()
			if f.Contract.Wave != 1 || pair[0].Name != stage.Elite || !pair[0].Chasing || pair[0].point != entry || pair[1].HP > 0 || f.frame(false).Reinforcements != nil {
				t.Fatal("expected exactly one guardian on its mark", f.Contract.Wave, pair)
			}
		})
	}
}

func TestContractReinforcementClock(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			for _, aid := range []bool{false, true} {
				f := contractParty(t, d.ID)
				if aid {
					f.questItem("settled:"+d.ID, offerAid)
				}
				f.contractAction(d.ID)
				f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Waves > 1 })
				f.warp(f.contractGoal().point)
				stage := f.contractStage()
				f.spawnWave()
				for wave := 1; wave <= stage.Waves; wave++ {
					if f.Contract.Wave != wave || f.frame(false).Reinforcements != nil {
						t.Fatal("unexpected timer in combat", wave)
					}
					for _, e := range f.contractEnemies() {
						if e.HP > 0 {
							f.hit(e, tank, e.HP, "link")
						}
					}
					if wave == stage.Waves {
						if f.frame(false).Reinforcements != nil {
							t.Fatal("extra wave after clearing stage")
						}
						break
					}
					f.contractTick(.5)
					f = reloadOrders(t, f)
					notice := f.frame(false).Reinforcements
					if notice == nil || notice.Duration != reinforcementDelay || notice.Remaining != reinforcementDelay-.5 || notice.Cast != fmt.Sprintf("Wave %d of %d", wave+1, stage.Waves) {
						t.Fatal("lost reinforcement warning on resume", notice)
					}
					count := 1
					if stage.Partner != "" {
						count++
					}
					if len(notice.Entries) != count {
						t.Fatal("wrong number of marked arrivals", notice)
					}
					f.contractTick(notice.Remaining)
					for i, at := range notice.Entries {
						foe := f.contractEnemies()[i]
						if foe.HP == 0 || foe.point != at {
							t.Fatal("wave missed its marker", at, foe.point)
						}
					}
				}
			}
		})
	}
}

func TestReturnWaveRoutes(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		for index, visit := range d.Followups {
			t.Run(fmt.Sprintf("%s/%d", d.ID, index+2), func(t *testing.T) {
				for _, aid := range []bool{false, true} {
					f := contractParty(t, d.ID)
					tier := index + 2
					f.Progress.XP = max(f.Progress.XP, f.rules.Levels[contractLevel(tier)-1])
					f.questItem("contract:"+d.ID, index+1)
					if aid {
						f.questItem("settled:"+d.ID, offerAid)
					}
					f.contractAction(d.ID)
					if f.Contract == nil || f.Contract.Tier != tier {
						t.Fatalf("expected visit %d, got %+v", tier, f.Contract)
					}
					f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Waves > 1 })
					origin := f.contractGoal().point
					f.warp(origin)
					f.spawnWave()
					waves := f.contractStage().Waves
					for wave := 1; wave < waves; wave++ {
						for _, e := range f.contractEnemies() {
							if e.HP > 0 {
								f.hit(e, tank, e.HP, "link")
							}
						}
						f = reloadOrders(t, f)
						entries := f.waveEntries()
						route := visit.Reinforcements[wave-1]
						if len(entries) != len(route) {
							t.Fatal("missing entries", wave, aid)
						}
						for i, offset := range route {
							if entries[i] != origin.add(offset) || !f.mesh.clear(origin, entries[i]) {
								t.Fatal("blocked arrival", wave, aid, origin, offset, entries[i])
							}
						}
						for range 40 {
							f.move(.05)
						}
						for i := range f.Progress.Size {
							if i == f.Leader || f.attackReach(i) <= 3 {
								continue
							}
							for _, entry := range entries {
								if f.Members[i].dist(entry) < meleeBuffer {
									t.Fatal("companion in melee range", wave, aid, i)
								}
							}
						}
						f.contractTick(reinforcementDelay)
						for i, pos := range entries {
							e := f.contractEnemies()[i]
							if e.point != pos || e.HP <= 0 {
								t.Fatal("missed warning", wave, i)
							}
							e.point = origin
						}
						if wave == waves-1 {
							f.graveyards = true
							if !f.fall() {
								t.Fatal("missing recovery")
							}
							for i, pos := range entries {
								if f.contractEnemies()[i].point != pos {
									t.Fatal("reset to wrong approach", wave, i)
								}
							}
						}
					}
				}
			})
		}
	}
}

func TestContractGuardianPhases(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			for tier := 1; tier <= 3; tier++ {
				warning := f.guardianWarning(d, tier)
				if strings.Contains(warning, f.rules.Resonance.Name) != (contractLevel(tier) >= f.rules.Resonance.Level) || strings.Contains(warning, "farthest hero") != d.Guardian.Effect.Farthest {
					t.Fatal("guardian briefing disagrees with encounter", tier, warning)
				}
			}
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			f.warp(f.contractGoal().point)
			f.spawnWave()
			v := f.frame(false)
			goal := f.contractGoal().ID
			if !slices.ContainsFunc(v.Enemies, func(e fieldEnemy) bool {
				return e.ID == v.Target && e.Variant == "guardian" && e.Name == f.contractStage().Elite
			}) {
				t.Fatal("guardian missing from encounter", v.Target)
			}
			if !slices.Contains(v.Available, goal) || slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == goal }) {
				t.Fatal("contract marker missing or duplicated")
			}
			idx := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
			e := &f.Foes[idx]
			f.Members[0] = e.point
			f.Members[1] = e.point
			f.Members[2] = f.contractGoal().point
			for i, p := range d.Guardian.Phases {
				e.HP = int(float64(e.MaxHP) * p.Threshold / 100)
				e.endWindup()
				e.Hits = 1
				e.Timer = 0
				f.advanceFoe(idx, .01)
				if e.Cast != p.Name || e.Phase != i+1 || e.Radius != p.Radius {
					t.Fatalf("phase %d: %s / %s", i+1, p.Name, e.Cast)
				}
				effect := d.Guardian.Effect
				if (point{e.AOEX, e.AOEZ} != e.point) != effect.Farthest {
					t.Fatal("wrong mark", p.Name)
				}
				e.HP -= 20
				health := e.HP
				f.Mana[0] = 100
				f.Attack[0] = 0
				f.Shield = 1
				f.tideImpact(e, p.Name, 0, 5)
				if f.Mana[0] != 100 || f.Attack[0] != 0 || e.HP != health {
					t.Fatal("pierced guard")
				}
				f.Shield = 0
				f.tideImpact(e, p.Name, 0, 5)
				if f.Mana[0] != 100-effect.Mana || f.Attack[0] != effect.Delay || e.HP != health+effect.Leech*5 {
					t.Fatal("incorrect effect")
				}
			}
			if f.impactEffect(e, "Final toll") != (tideEffect{}) {
				t.Fatal("retroactive penalty")
			}
		})
	}
}

type guardianTrial struct {
	approach, entry, lowest, damage, ticks int
}

func (g *guardianTrial) observe(f *fieldSession, previous, current fieldFrame, wiped bool) {
	lowest := 100
	for _, m := range current.Party {
		lowest = min(lowest, 100*m.HP/m.MaxHP)
	}
	if wiped {
		lowest = 0
	}
	if g.ticks == 0 {
		if !current.Combat || f.Contract == nil || f.contractStage().Elite == "" {
			g.approach = min(g.approach, lowest)
			return
		}
		g.entry = lowest
	} else if !previous.Combat {
		return
	}
	g.ticks++
	g.lowest = min(g.lowest, lowest)
	for _, event := range current.Events {
		if event.Kind == "hit" {
			g.damage += event.Amount
		}
	}
}

func TestGuardianDecisions(t *testing.T) {
	if os.Getenv("KITHLANDS_GUARDIAN_DECISIONS") == "" {
		t.Skip("set KITHLANDS_GUARDIAN_DECISIONS to compare level-six parties")
	}
	for _, d := range fresh(t).contractBook {
		for _, style := range []string{"active", "delayed", "basic"} {
			t.Run(d.ID+"/"+style, func(t *testing.T) {
				party := os.Getenv("KITHLANDS_GUARDIAN_PARTY")
				if party == "" {
					party = d.ID
				}
				f := contractParty(t, party)
				if !slices.Contains(f.Lineup[:], party) {
					t.Fatal("unknown party", party)
				}
				f.unlock(d.ID)
				f.Chapters[d.ID] = len(f.story(d.ID).Steps)
				if levels := f.heroLevels(f.Lineup, f.Masteries); levels != [3]int{6, 6, 6} {
					t.Fatal(levels)
				}
				c := campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100, walkQuests: true, relaxedParty: style == "delayed", companionsOnly: style == "basic"}
				g := guardianTrial{approach: 100, lowest: 100}
				c.guardian = &g
				won := c.attemptMission("contract", d.ID)
				t.Logf("GUARDIAN %s %s %s approach=%d entry=%d lowest=%d damage=%d ticks=%d", party, d.ID, style, g.approach, g.entry, g.lowest, g.damage, g.ticks)
				t.Logf("DECISIONS %s %s won=%t low=%d downs=%d aftershocks=%d echoes=%d", d.ID, style, won, c.low, c.downs, c.aftershocks, c.echoHits)
			})
		}
	}
}

func TestGuardianPursuit(t *testing.T) {
	book := fresh(t).contractBook
	if len(book) != 9 {
		t.Fatal("expected nine homeland contracts", len(book))
	}
	for _, d := range book {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			origin := f.contractGoal().point
			f.warp(origin)
			f.spawnWave()
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
			e := &f.Foes[i]
			phase := d.Guardian.Phases[1]
			if e.Level != 6 || phase.Pursuit <= max(foeMeleeReach, f.combatSpec(e.fieldEnemy).Reach) || phase.Pursuit > pursuitRange {
				t.Fatal("invalid guardian level or pursuit range", e.Level, phase.Pursuit)
			}
			e.HP = e.MaxHP / 2
			offset := point{X: (phase.Pursuit + .1) / 2}
			if !f.mesh.clear(origin.sub(offset), origin.add(offset)) {
				offset = point{Z: offset.X}
			}
			start, outside := origin.sub(offset), origin.add(offset)
			if !f.mesh.clear(start, outside) {
				t.Fatal("no clear pursuit lane", start, outside)
			}
			e.point, e.Timer = start, 0
			f.warp(outside)
			f.advanceFoe(i, .01)
			if e.Phase != 2 || liveBlast(e) || e.dist(outside) >= start.dist(outside) {
				t.Fatal("guardian should close beyond pursuit range", e.Status, e.Cast)
			}
			inside := start.toward(outside, phase.Pursuit-.1)
			f.warp(inside)
			e.Bind = 1
			held := e.point
			f.advanceFoe(i, .01)
			if liveBlast(e) || e.point != held || e.Status != "Rooted" {
				t.Fatal("bound guardian pursued the party", e.Status, e.Cast)
			}
			e.Bind = 0
			f.advanceFoe(i, .01)
			if e.Cast != phase.Name || e.Remaining != phase.Windup || (point{e.AOEX, e.AOEZ}) != inside || e.point != held {
				t.Fatal("missing ranged warning", e.Status, e.Cast, e.Remaining)
			}
		})
	}
}

func TestGuardianRebound(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			f.warp(f.contractGoal().point)
			f.spawnWave()
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
			e := &f.Foes[i]
			phase := d.Guardian.Phases[1]
			e.HP = e.MaxHP / 2
			origin := f.contractGoal().point
			f.Members[tank] = origin
			f.Members[striker] = origin.add(point{X: -phase.Radius - 0.2})
			f.Members[healer] = origin.add(point{Z: phase.Radius + 0.6})
			for _, mode := range []string{"interrupt", "dodge", "guard", "hit"} {
				f.Shield = 0
				e.Stun = 0
				f.Members[tank] = origin
				f.markCast(e, phase.Name, phase.Windup, phase.Radius, origin)
				notice := f.frame(false).Enemies[i]
				if notice.CastWarning != phase.Rebound || notice.WindupCue != phase.Release || notice.ExposedSlots != 1 {
					t.Fatal("guardian warning", mode, notice.CastWarning, notice.WindupCue, notice.ExposedSlots)
				}
				if notice.ReboundTarget != f.Company[healer].Name {
					t.Fatal("wrong rebound forecast", mode, notice.ReboundTarget)
				}
				f.Members[striker], f.Members[healer] = f.Members[healer], f.Members[striker]
				if got := f.frame(false).Enemies[i].ReboundTarget; got != f.Company[striker].Name {
					t.Fatal("rebound forecast ignored movement", mode, got)
				}
				f.Members[striker], f.Members[healer] = f.Members[healer], f.Members[striker]
				f.events = nil
				switch mode {
				case "interrupt":
					f.resolveCast("interrupt", e)
				case "guard":
					f.Shield = phase.Windup + .5
				case "dodge":
					f.Members[tank] = f.Members[striker]
				}
				if mode != "hit" {
					if got := f.frame(false).Enemies[i].ReboundTarget; got != "" {
						t.Fatal("prevented rebound still forecast", mode, got)
					}
				}
				f.advanceFoe(i, phase.Windup)
				cue := slices.ContainsFunc(f.events, func(event fieldEvent) bool { return event.Kind == "rupture" && event.Label == phase.Release })
				if cue != (mode != "interrupt") || e.Aftershock != (mode == "hit") {
					t.Fatal("guardian release", mode, cue, e.Aftershock)
				}
			}
			mark := point{e.AOEX, e.AOEZ}
			if mark != f.Members[healer] || e.Remaining != f.rules.Resonance.Windup {
				t.Fatal("second mark", mark, f.Members)
			}
			if got := f.frame(false).Enemies[i].ReboundTarget; got != "" {
				t.Fatal("aftershock forecast another rebound", got)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			f.Members[healer] = origin
			if !e.Aftershock || (point{e.AOEX, e.AOEZ}) != mark {
				t.Fatal("mark moved after reload")
			}
			f.events = nil
			f.advanceFoe(i, e.Remaining)
			if liveBlast(e) || !slices.ContainsFunc(f.events, func(event fieldEvent) bool { return event.Kind == "rupture" && event.Label == phase.Release }) {
				t.Fatal("missing or repeating follow-up")
			}
		})
	}
}

func TestContractGuardianFixtures(t *testing.T) {
	dir := os.Getenv("KITHLANDS_GUARDIAN_FIXTURES")
	if dir == "" {
		t.Skip("set KITHLANDS_GUARDIAN_FIXTURES to an empty directory")
	}
	work, err := os.MkdirTemp(dir, ".guardians-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	game := testGame(t)
	game.chooseFounder = true
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			f.warp(f.contractGoal().point)
			f.spawnWave()
			i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
			e := &f.Foes[i]
			e.point = e.toward(f.anchor(), 1.)
			phase := d.Guardian.Phases[1]
			e.HP = int(float64(e.MaxHP) * phase.Threshold / 100)
			e.Timer = 0
			f.advanceFoe(i, .01)
			name := d.ID + ".json"
			path := filepath.Join(work, name)
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := game.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			v := pulse(g, fieldCommand{Init: true})
			foe := v.Enemies[i]
			if v.Creating || !v.Combat || v.Level != 6 || len(v.Party) != 3 || v.Leader != tank || v.Target != e.ID || foe.Cast != phase.Name || foe.Remaining != phase.Windup || foe.ExposedSlots != 7 || len(g.Cooldowns) != 0 {
				t.Fatal(v.Creating, v.Combat, v.Level, v.Leader, v.Target, foe.Cast, foe.Remaining, foe.ExposedSlots, g.Cooldowns)
			}
			if err := os.Link(path, filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		})
	}
}
