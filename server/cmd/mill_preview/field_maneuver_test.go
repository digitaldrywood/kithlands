package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestClassManeuver(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	count := 0
	for _, h := range fresh(t).heroes {
		for _, class := range h.Paths {
			count++
			t.Run(h.ID+"/"+class, func(t *testing.T) {
				f, err := g.newField(fieldShared, filepath.Join(t.TempDir(), "actions.json"))
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + class})
				f.storyDefeat()
				e := positionParty(f, point{X: 2})
				if class == "chain" {
					e.X = 8
				}
				for _, level := range []int{7, 8, 11, 12} {
					f.Progress.XP = f.rules.Levels[level-1]
					a := f.Masteries[h.ID]
					a.Training = f.Progress.XP
					f.Masteries[h.ID] = a
					f.rest(&f.Progress)
					f.Progress.HP[0] = 9
					f.Shield, f.Haste = 0, 0
					f.Attack[0] = 2
					e.MaxHP, e.HP = 1000, 350
					e.Threat = [3]float64{10, 100, 0}
					e.Bind = 1
					f.markCast(e, "Sweep", 1.5, 3, f.anchor())
					if class == "cleave" {
						f.Shield = 2
					}
					f.Cooldowns = map[string]float64{"guard": 8, "mend": 6}
					f.Mana[0] = 100
					s := f.readyManeuver()
					if s.Learned != (level >= 8) || s.Upgraded != (level >= 12) || s.class != class {
						t.Fatal(level, s)
					}
					rows := 0
					for _, row := range f.abilityRoadmap(h.ID) {
						if row.ID != s.ID {
							continue
						}
						rows++
						if row.Level == maneuverMastery && level >= maneuverMastery && row.Detail != s.Description {
							t.Fatalf("mastery lost its trigger: %q, want %q", row.Detail, s.Description)
						}
						if row.Learned != (level >= row.Level) || row.Level != 8 && row.Level != 12 || row.Cost != s.Cost || row.Cooldown != s.Cooldown || row.Detail == "" {
							t.Fatal("bad roadmap", level, row)
						}
					}
					if rows != 2 {
						t.Fatal("missing rank")
					}
					v := f.frame(false)
					if len(v.Skills) != 10 || v.Skills[9].ID != s.ID || v.Skills[9].Learned != s.Learned {
						t.Fatal(level, len(v.Skills), s)
					}
					e.Chasing = false
					f.cast(s.ID)
					if f.Mana[0] != 100 || f.Cooldowns[s.ID] > 0 {
						t.Fatal("out of combat")
					}
					e.Chasing = true
					f.Mana[0] = float64(s.Cost - 1)
					f.cast(s.ID)
					if f.Mana[0] != float64(s.Cost-1) || f.Cooldowns[s.ID] > 0 {
						t.Fatal("free cast")
					}
					f.Mana[0] = 100
					f.cast(s.ID)
					if level < 8 {
						if f.Mana[0] != 100 || e.HP != 350 {
							t.Fatal("early", s)
						}
						continue
					}
					if f.Mana[0] >= 100 || f.Cooldowns[s.ID] != s.Cooldown {
						t.Fatalf("%d %s %+v", level, f.Progress.Message, s)
					}
					before := f.Mana[0]
					f.cast(s.ID)
					if f.Mana[0] != before {
						t.Fatal("double spend")
					}
					if s.Range > 0 && e.HP >= 350 {
						t.Fatal("no damage")
					}
					rank := level >= 12
					switch class {
					case "flame":
						if rank {
							delete(f.Cooldowns, s.ID)
							delete(f.Cooldowns, "recovery:"+h.ID)
							e.HP = 1
							f.cast(s.ID)
							if e.HP != 0 || f.Mana[0] < before {
								t.Fatal("missing kill refund")
							}
						}
					case "ward":
						if f.Shield != s.Seconds || (f.Cooldowns["guard"] == 4) != rank {
							t.Fatal("guard")
						}
					case "chain":
						if e.Bind != s.Seconds || (e.Threat[0] < 10+float64(350-e.HP)) != rank {
							t.Fatal("hold", e.Threat, 350-e.HP)
						}
					case "anchor":
						if e.Remaining != 0 || e.Bind != s.Seconds || (e.Threat[0] > 100) != rank {
							t.Fatal("hook", e.Threat)
						}
					case "frost":
						if (e.Bind > 1) != rank {
							t.Fatal("split")
						}
					case "cleave", "song":
						if (f.Attack[0] == 0) != rank {
							t.Fatal("attack")
						}
					case "spring":
						if f.Progress.HP[0] <= 9 || (f.Cooldowns["mend"] == 0) != rank {
							t.Fatal("breath")
						}
					case "oath":
						if f.Progress.HP[0] <= 9 || f.Cooldowns["intercede:"+h.ID] == 0 || (f.Attack[0] == 0) != rank {
							t.Fatal("oath")
						}
					case "bloom":
						if f.Progress.HP[0] <= 9 || f.Attack[0] != 0 || (f.Haste > 0) != rank {
							t.Fatal("growth")
						}
					case "barrier":
						if f.Progress.HP[0] <= 9 || (f.Mana[0] > 100-float64(s.Cost)) != rank {
							t.Fatal("charge")
						}
					case "leech":
						if f.Progress.HP[0] <= 9 || (f.Progress.HP[0]-9 == 350-e.HP) != rank {
							t.Fatal("drain")
						}
					}
				}
			})
		}
	}
	if count != 38 {
		t.Fatal(count)
	}
}

func TestManeuverSwitch(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[7])
	e := positionParty(f, point{X: 2})
	e.MaxHP, e.HP = 500, 400
	a := f.readyManeuver()
	f.Cooldowns["recovery:"+f.Lineup[0]] = .4
	f.cast(a.ID)
	if f.Cooldowns[a.ID] > 0 || !f.readyManeuver().Recovering {
		t.Fatal("cast during shared recovery")
	}
	delete(f.Cooldowns, "recovery:"+f.Lineup[0])
	pulse(f, fieldCommand{Action: a.ID})
	if f.Cooldowns[a.ID] <= 0 || f.Cooldowns["recovery:"+f.Lineup[0]] <= 0 {
		t.Fatal(a)
	}
	f.handoff(1)
	b := f.readyManeuver()
	if b.ID == a.ID || b.Remaining != 0 || b.Owner != 1 {
		t.Fatal(b)
	}
	old := f.Mana
	f.cast(a.ID)
	if old != f.Mana {
		t.Fatal("stale cast")
	}
	f.handoff(0)
	if f.readyManeuver().Remaining <= 0 {
		t.Fatal("lost cooldown")
	}
}
func TestLegacyManeuverKey(t *testing.T) {
	values := map[string]int{"action_0": 9, "action_1": 0}
	if !validActionKeys(values) || values["action_9"] != 1 || values["action_0"] != 9 {
		t.Fatal(values)
	}
	values["action_9"] = 9
	if validActionKeys(values) {
		t.Fatal("conflict")
	}
}

type maneuverLog struct {
	planned bool
	name    string
	counts  [2]int
}

func (c *campaign) planSoloHealer() {
	if c.f.Progress.Size == 1 && c.f.roleIndex(healer) == c.f.Leader {
		c.maneuvers = &maneuverLog{planned: true, name: c.f.Lineup[c.f.Leader]}
	}
}

func (l *maneuverLog) try(c *campaign) bool {
	if !c.v.Combat || len(c.v.Skills) < 10 {
		return false
	}
	s := c.v.Skills[9]
	if !s.Learned || s.Locked || s.Reason != "" {
		return false
	}
	rank := 0
	if s.Upgraded {
		rank = 1
	}
	if l.planned {
		if len(c.v.Party) != 1 || s.Owner != c.f.Leader || c.onlySkill != "" && c.onlySkill != s.ID {
			return false
		}
		if s.Range > 0 && c.v.Party[0].HP == c.v.Party[0].MaxHP && c.v.Party[0].Impact <= 0 {
			return false
		}
		c.turn(s.ID)
		if c.f.Cooldowns[s.ID] > 0 {
			l.counts[rank]++
		}
		return true
	}
	save := func(stage string) {
		if dir := os.Getenv("KITHLANDS_MANEUVER_PROOF"); dir != "" && l.counts[rank] == 0 {
			if err := c.f.writeSave(filepath.Join(dir, fmt.Sprintf("%s-%d-%s.json", l.name, rank+1, stage)), os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("ready")
	c.input(fieldCommand{Action: s.ID})
	if c.f.Cooldowns[s.ID] <= 0 {
		return true
	}
	save("used")
	if l.counts[rank] == 0 {
		c.t.Logf("First cast %s at %.1fs Lv%d target %s", s.Name, c.f.Elapsed, c.v.Level, c.v.Target)
	}
	l.counts[rank]++
	return true
}

func TestManeuverJourney(t *testing.T) {
	if os.Getenv("KITHLANDS_MANEUVER") != "1" {
		t.Skip("fresh journeys to the Mint")
	}
	for _, key := range []string{"REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+key, "1")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			c := pilotFounderRules(t, "cleave", &journeyBudget{}, trialGame20(t), dir)
			c.provisioned = mode == "solo"
			log := &maneuverLog{name: mode}
			c.maneuvers = log
			p := pilotWinterRules(c, mode, false, dir)
			if !p.continuous || !p.f.done("salt_wages") || p.v.Level < 15 || p.f != c.f || log.counts[0] == 0 || log.counts[1] == 0 {
				p.fail("incomplete class journey")
			}
			t.Logf("Mint %.1fs L%d XP %d downs %d wipes %d casts %v", p.f.Elapsed, p.v.Level, p.f.Progress.XP, p.downs, p.wipes, log.counts)
		})
	}
}

func TestEarnedManeuverTiming(t *testing.T) {
	root := os.Getenv("KITHLANDS_MANEUVER_REPLAY")
	if root == "" {
		t.Skip("replay TestManeuverJourney pre-cast saves")
	}
	dir := trialBandDir(t)
	for _, crew := range []string{"solo", "trio"} {
		for _, rank := range []string{"1", "2"} {
			name := crew + "-" + rank
			t.Run(name, func(t *testing.T) {
				g := trialGame20(t)
				var loss [3]int
				for arm, action := range []string{"primary", "uncovered", "guarded"} {
					p, _ := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-ready.json"), name)
					e := p.f.foe(p.v.Target)
					if e == nil || !p.v.Combat || len(p.v.Skills) != 10 {
						t.Fatal("lost battle on reload", p.v.Target)
					}
					hp := e.HP
					key := p.v.Skills[9].ID
					if arm == 0 {
						key = p.v.Skills[0].ID
					}
					guarded := p.f.Shield > 0
					ticks := 2
					if guarded {
						ticks = 6
					}
					for tick := 1; tick <= ticks; tick++ {
						cmd := fieldCommand{}
						switch {
						case arm == 2 && tick == 1 && !guarded:
							cmd.Action = "guard"
						case arm == 2 && tick == 2, arm != 2 && tick == ticks:
							cmd.Action = key
						}
						p.input(cmd)
					}
					if p.f.Cooldowns[key] <= 0 {
						t.Fatal(action, p.v.Message, p.v.Skills[9].Reason)
					}
					loss[arm] = hp - e.HP
					t.Logf("%s vs %s %.1fs damage %d mana %.1f basic due %.2fs", action, e.ID, p.f.Elapsed, loss[arm], p.f.Mana[0], p.f.Attack[0])
				}
				if loss[2] <= loss[1] {
					t.Fatal("guard failed to improve crosscut", loss)
				}
			})
		}
	}
}

func TestEarnedHealerPacing(t *testing.T) {
	root := os.Getenv("KITHLANDS_HEALER_MINT")
	if root == "" {
		t.Skip("set KITHLANDS_HEALER_MINT to fresh founder Mint saves")
	}
	dir := trialBandDir(t)
	for _, hero := range []string{"alden-spring", "alden-oath", "mira-bloom", "fenn-barrier"} {
		t.Run(hero, func(t *testing.T) {
			for _, cast := range []bool{false, true} {
				p := trialMintRoad(t, filepath.Join(root, hero+"-mint.json"), dir, 1)
				f := p.f
				if f.Founder+"-"+f.hero(f.Founder).ClassID != hero || f.activeLevel() != 15 || !f.done("salt_wages") || f.done(shoalPass) {
					t.Fatal("expected solo healer at the Mint")
				}
				p.continuous, p.skipBunks = true, true
				p.pressure = &partyPressure{}
				if cast {
					p.planSoloHealer()
				}
				pilotShoalRoute(p, dir, 0, nil, "", "shoal_snag")
				if !f.done(shoalPass) || p.wipes != 0 || p.encounters != 1 || p.pressure.id != "shoal_brute" {
					t.Fatal("expected the Bond hound alone", p.encounters, p.pressure.id, p.wipes)
				}
				casts := 0
				if cast {
					if p.maneuvers == nil || p.maneuvers.counts[1] == 0 {
						t.Fatal("mastered ability never used")
					}
					casts = p.maneuvers.counts[1]
				}
				t.Logf("%s Bond hound casts=%d combat=%.1fs minHP=%d%% minMana=%.1f hits=%d damage=%d", hero, casts, float64(p.combat)*fieldPulse.Seconds(), p.pressure.low, p.pressure.mana, p.pressure.hits, p.pressure.damage)
			}
		})
	}
}
