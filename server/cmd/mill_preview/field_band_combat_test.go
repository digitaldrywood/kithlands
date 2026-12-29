package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"
)

type bandArena struct {
	base *fieldSession
	save []byte
}

func newBandArena(t *testing.T, class string) bandArena {
	t.Helper()
	f := fresh(t)
	if class == "trio" {
		f.unlock("rook")
		f.unlock("mira")
	} else {
		f.changeClass("alden:" + class)
		if f.hero("alden").ClassID != class || f.Progress.Size != 1 {
			t.Fatal("wrong class", class)
		}
	}
	f.Seed = 2048
	f.awardXP(f.rules.Levels[14])
	save, err := json.Marshal(f.expedition)
	if err != nil {
		t.Fatal(err)
	}
	return bandArena{base: f, save: save}
}

type bandFight struct {
	focusSkill string
	leaderOnly bool
	level      int
	gear       int
	pack       bool
	live       bool
	miss       bool
	pursuit    bool
	surge      bool
}

func (a bandArena) fight(t *testing.T, trial bandFight) int {
	t.Helper()
	f := *a.base
	f.expedition = expedition{}
	if err := json.Unmarshal(a.save, &f.expedition); err != nil {
		t.Fatal(err)
	}
	f.rescue.Return.Tiers = slices.Clone(f.rescue.Return.Tiers)
	tier := &f.rescue.Return.Tiers[2]
	if !trial.live {
		proposeTwenty(t, &f)
		f.economy.WearTiers[len(f.economy.WearTiers)-2].Enhanced = []string{"main_hand", "body", "feet"}
		f.economy.WearTiers[len(f.economy.WearTiers)-1].Enhanced = []string{"main_hand", "body", "feet", "head", "off_hand", "hands"}
		f.awardXP(f.rules.Levels[trial.level-1] - f.Progress.XP)
		tier.Level = trial.level
		tier.Health = []float64{1.55, 1.635, 1.72, 1.805, 1.89, 1.975}[trial.level-15]
		tier.Power = []int{2, 2, 2, 3, 3, 3}[trial.level-15]
	}
	if tier.Level != trial.level || f.level() != trial.level {
		t.Fatal("not a matched fight")
	}
	for _, id := range f.Lineup[:f.Progress.Size] {
		for _, slot := range f.economy.GearSlots {
			level := trial.gear
			if level == 0 {
				if slot.ID != "body" && slot.ID != "main_hand" {
					continue
				}
				level = 15
			}
			base := f.classPiece(f.hero(id), slot.ID)
			item := f.rollLimitedItem(base.ID, 0, 0, level)
			f.storeGear(item)
			f.commerce("equip:" + item.ID)
			if f.Equipment[len(f.Equipment)-1].OwnerID != id {
				t.Fatal("could not equip", slot.ID, id, f.Progress.Message)
			}
		}
	}
	for _, id := range f.Lineup[:f.Progress.Size] {
		points := f.talentFrame(id).Available
		for n := range points {
			takeJourneyPoint(t, &f, id, 0, n)
		}
	}
	return runBandEncounter(t, f, trial)
}

func runBandEncounter(t *testing.T, f fieldSession, trial bandFight) int {
	t.Helper()
	f.rest(&f.Progress)
	f.Rescue = rescueState{Active: true, Reckoning: true, Clears: 2, Index: f.rescue.Boundary + 1, Secured: map[string]bool{}}
	if trial.pursuit {
		f.Rescue.Index = f.rescue.Boundary + 12
		if trial.surge {
			f.rules.Foes = maps.Clone(f.rules.Foes)
			glass := f.rules.Foes["wake_glass"]
			glass.Projectile, glass.Reach = f.rules.Foes["archivist"].Projectile, 7
			glass.Phases = []fieldPhase{{Name: glass.Cast, Threshold: 100, Windup: 2.2, Radius: 3.4, Interval: 1.85, Frequency: 2, Power: 3, WoundOnHit: true}}
			f.rules.Foes["wake_glass"] = glass
			collector := f.rules.Foes["wake_warden"]
			collector.Phases = []fieldPhase{{Name: collector.Cast, Threshold: 100, Windup: 1.95, Radius: 2.6, Interval: 1.85, Frequency: 2, Power: 4, WoundOnHit: true}}
			f.rules.Foes["wake_warden"] = collector
		}
	}
	stage := f.frontierStage()
	if !trial.pursuit && (stage.ID != "cf15" || len(stage.Wardens) != 1) || trial.pursuit && (stage.ID != "cf04" || len(stage.Wardens) != 2) {
		t.Fatal("wrong encounter")
	}
	wing := stage.Wardens[0]
	if !trial.pack {
		f.Rescue.Secured[wing] = true
	}
	f.deployFrontier()
	primary := f.foe(stage.Patrol)
	enemies := 1
	if trial.pack {
		enemies += len(stage.Wardens)
	}
	f.Facing = point{Z: -1}
	f.warpInFormation(primary.add(point{Z: 4}))
	c := &campaign{t: t, f: &f, v: f.frame(false), low: 100, pressure: &partyPressure{}, techniqueHits: map[string]int{}, dodgeWarnings: !trial.miss, ignoreCounters: trial.miss}
	ordered := 0
	for range 650 {
		if c.wipes > 0 || c.kills == enemies {
			break
		}
		target := f.frontierOpponent(stage)
		if target == "" {
			break
		}
		if !c.v.Combat || c.v.Target != target && (c.v.Target == "" || c.v.Target == stage.Patrol) {
			c.tick("engage:" + target)
		} else if trial.focusSkill == "spark" && f.meleeDPS(f.Leader) && c.v.Focus != nil && !c.v.Focus.Closing && c.v.Party[f.Leader].DodgeExit == nil && c.v.Focus.Distance > f.attackReach(f.Leader) && c.v.Remaining <= 0 {
			c.turn("engage:" + target)
		} else if trial.focusSkill != "" && c.orderFounderSkill(trial.focusSkill) {
			ordered++
		} else {
			if trial.leaderOnly {
				for i, skill := range c.v.Skills {
					if skill.Owner != f.Leader {
						c.v.Skills[i].Locked = true
					}
				}
			}
			c.fight()
		}
	}
	if c.wipes == 0 && c.kills != enemies || c.combat == 0 {
		t.Fatal("missing encounter", c.kills, c.combat)
	}

	if !trial.miss && trial.gear > 0 && (f.Progress.Size == 3 || !trial.pack) && (c.wipes > 0 || c.low >= 100) {
		t.Error("matched pull did not provide a playable challenge")
	}
	if trial.focusSkill != "" {
		if ordered == 0 {
			t.Error("founder never cast the signature")
		}
		t.Logf("TRIAL actor=%d mana=%.1f skill=%s manual=%d lastPullDamage=%d lastPullHealing=%d lastPullPassive=%d", f.Leader, f.Mana[f.Leader], trial.focusSkill, ordered, c.pressure.damage, c.pressure.heal, c.pressure.passive)
	}
	t.Logf("BATTLE %s surge=%t level=%d size=%d pack=%t live=%t gear=%d miss=%t combat=%.1f minHP=%d leaderDamage=%d leaderHealing=%d mana=%.1f downs=%d kills=%d wipes=%d counters=%d techniques=%v", stage.ID, trial.surge, trial.level, f.Progress.Size, trial.pack, trial.live, trial.gear, trial.miss, float64(c.combat)/10, c.low, c.tankHits, c.tankHeals, f.Mana[0], c.downs, c.kills, c.wipes, c.counters, c.techniqueHits)
	return c.low
}

func TestBandContested(t *testing.T) {
	for _, class := range []string{"cleave", "chain", "spring", "trio"} {
		t.Run(class, func(t *testing.T) {
			arena := newBandArena(t, class)
			for _, level := range []int{15, 16, 17, 18, 19, 20} {
				pack := class == "trio"
				trials := []bandFight{{level: level, gear: level, pack: pack}}
				if pack {
					if level > 15 {
						trials = append(trials, bandFight{level: level, gear: level, pack: true, pursuit: true, surge: true}, bandFight{level: level, gear: level, pack: true, pursuit: true, surge: true, miss: true})
					}
					trials = append(trials, bandFight{level: level, gear: level, pack: true, pursuit: true})
					if level == 15 || level == 20 {
						trials = append(trials, bandFight{level: level, gear: level, pack: true, pursuit: true, miss: true})
					}
				}
				if level == 15 || level == 20 {
					trials = append(trials, bandFight{level: level, pack: pack}, bandFight{level: level, gear: level, pack: pack, miss: true})
					if !pack {
						trials = append(trials, bandFight{level: level, gear: level, pack: true})
					}
				}
				if level == 20 {
					trials = append(trials, bandFight{level: 20, gear: 15, pack: pack})
					if pack {
						trials = append(trials, bandFight{level: 20, gear: 15, pack: true, pursuit: true, surge: true}, bandFight{level: 20, pack: true, pursuit: true, surge: true})
					}
				}
				if level == 15 {
					trials = append(trials, bandFight{level: 15, gear: 15, pack: pack, live: true})
				}
				responded, missed := -1, -1
				for _, trial := range trials {
					label := fmt.Sprintf("%d/gear%d_pack%t_pursuit%t_surge%t_miss%t_live%t", level, trial.gear, trial.pack, trial.pursuit, trial.surge, trial.miss, trial.live)
					t.Run(label, func(t *testing.T) {
						low := arena.fight(t, trial)
						if trial.surge && trial.gear == level {
							if trial.miss {
								missed = low
							} else {
								responded = low
							}
						}
					})
				}
				if responded >= 0 && responded <= missed {
					t.Errorf("level %d warning responses offered no protection: %d%% vs %d%%", level, responded, missed)
				}
			}
		})
	}
}
