package main

import (
	"fmt"
	"strings"
)

const (
	leatStep   = "leat:rescue"
	leatBell   = "leat:bell"
	leatPack   = "leat:pack"
	leatBurn   = "coal_backburn"
	leatMatron = "leat_matron"
	leatStoker = "leat_stoker"
	pearBorer  = "leat_mite"
	leatSmoke  = "leat:smoke"
	leatBrood  = "leat:brood"
	paneKite   = "yard_pane_kite"
	chainKite  = "yard_chain_kite"
)

const (
	leatFind = iota + 1
	leatLinen
	leatRefuge
	leatDecoy
	leatNest
	leatClear
)

type leatRescue struct {
	Trail                     struct{ Line, Dry, Wet, Short, Glass, Hook, Washed, Marked, Warning, Hit, Clean string }
	Intro, Item, Short, Cover string
	Stops                     []riverStep
	Guards                    []string
	Rake, Alarm, Clear        string
	Thanks, News              []string
}

func leatBit(id string) int {
	switch id {
	case leatStoker:
		return 1
	case "leat_scout":
		return 2
	case "leat_sentry":
		return 4
	case leatMatron:
		return 8
	}
	return 0
}

func pitchWingBit(id string) int {
	switch id {
	case paneKite:
		return 1
	case chainKite:
		return 2
	}
	return 0
}

func (d *leatRescue) check(f *fieldSession) error {
	if t := d.Trail; t.Warning == "" || t.Clean == "" || strings.Count(t.Hit, "%") != 1 || !strings.Contains(t.Hit, "%s") || t.Line == "" || t.Dry == "" || t.Wet == "" || t.Short == "" || t.Glass == "" || t.Hook == "" || t.Washed == "" || t.Marked == "" {
		return fmt.Errorf("incomplete pitch trail")
	}
	if len(d.Stops) != leatNest || len(d.Guards) != 5 || len(d.Thanks) != 2 || len(d.News) != 2 || d.Intro == "" || d.Short == "" || d.Cover == "" || d.Rake == "" || d.Alarm == "" || d.Clear == "" || f.material(d.Item).Use != "Bandage" {
		return fmt.Errorf("incomplete Leat rescue")
	}
	for i, s := range d.Stops {
		if f.place(s.Site).Kind != "toll" || !strings.HasPrefix(s.Site, coalPrefix) || s.Line == "" || s.Task == "" || len(s.Choices) != []int{2, 1, 2, 1, 1}[i] {
			return fmt.Errorf("invalid Leat stop %d", i)
		}
	}
	if len(f.rules.Levels) < 16 {
		return nil
	}
	seen, wings := 0, 0
	for _, p := range f.world.Patrols {
		if wing := pitchWingBit(p.ID); wing != 0 {
			if p.Level != 16 || p.Opener == nil || p.FollowUp == nil || !p.OwnPace || p.Group == "" || p.AssistRange == 0 {
				return fmt.Errorf("invalid pitch wing %s", p.ID)
			}
			wings |= wing
		}
		bit := leatBit(p.ID)
		if bit == 0 {
			continue
		}
		stop := leatNest
		if bit == 1 {
			stop = leatFind
		} else if bit == 2 {
			stop = leatDecoy
		}
		where := f.place(d.Stops[stop-1].Site)
		if p.Level != 16 || p.Opener == nil || !p.OwnPace || p.PacePhase <= 0 || !f.mesh.clear(where.point, p.point) || where.dist(p.point) > 5 {
			return fmt.Errorf("unreachable Leat guard %s", p.ID)
		}
		seen |= bit
	}
	if seen != 15 || wings != 3 {
		return fmt.Errorf("missing Leat guard")
	}
	return nil
}

func (f *fieldSession) rescuingLeni() bool {
	return f.Marks[leatStep] >= leatFind && f.Marks[leatStep] < leatClear && len(f.rules.Levels) >= 16
}

func (f *fieldSession) pitchAtRisk() bool {
	return f.Marks[leatStep] == leatNest && f.Marks[leatBell] == 2 && f.Marks[leatSmoke] == 0
}

func (f *fieldSession) looseBorer() *foeState {
	b := f.foe(pearBorer)
	if b == nil || b.Chasing || b.Muster != "" || f.wardedPatrol(b) || f.Contract.owns(b.ID) {
		return nil
	}
	return b
}

func (f *fieldSession) rakeAlarm(cast string) {
	if f.Marks[leatStep] != leatFind || f.Marks[leatPack] != 1 {
		return
	}
	d := &f.secondToll.coal.Spill.Rescue
	site := d.Stops[leatFind-1].Site
	i, e := f.liveFoe(leatStoker)
	if e == nil || f.world.Patrols[i].Opener == nil || cast != f.world.Patrols[i].Opener.Name || f.anchor().dist(f.place(site).point) > musterRadius {
		return
	}
	if b := f.looseBorer(); b != nil {
		b.Chasing, b.Muster, b.Timer = true, site, 1.25
		f.Progress.Message = d.Alarm
	}
}

func (f *fieldSession) leatStop() riverStep {
	d := &f.secondToll.coal.Spill.Rescue
	s := d.Stops[f.Marks[leatStep]-1]
	pack := f.Marks[leatPack]
	if f.Marks[leatStep] == leatFind && pack == 0 {
		if b := f.foe(pearBorer); b != nil && b.Chasing && b.Muster == s.Site {
			s.Task = d.Alarm
		}
	}
	if f.Marks[leatStep] == leatLinen && f.foe(pearBorer) == nil {
		s.Task = d.Clear
	}
	if f.Marks[leatStep] == leatNest && pack == 0 {
		if f.Marks[leatSmoke] != 0 {
			s.Line = d.Trail.Line
			s.Choices = []string{d.Trail.Dry, d.Trail.Wet}
		} else if f.pitchAtRisk() {
			s.Line = d.Trail.Clean
		}
	}
	if pack != 0 {
		s.Line = s.Task
		switch pack {
		case 1:
			s.Task = d.Guards[0]
			if f.Progress.Size > 1 && f.looseBorer() != nil {
				s.Task = d.Rake
			}
		case 2:
			s.Task = d.Guards[1]
		case 8:
			s.Task = d.Guards[2]
		case 4:
			s.Task = d.Guards[4]
		default:
			s.Task = d.Guards[3]
		}
	}
	return s
}

func (f *fieldSession) leatCard(c *councilCard, s riverStep, add func(string, string)) {
	d := &f.secondToll.coal.Spill.Rescue
	if f.Marks[leatPack] == 0 {
		for i, label := range s.Choices {
			if f.Marks[leatStep] == leatNest && i == 1 && !f.canWashPitch() {
				c.Clue += " " + d.Trail.Short
				continue
			}
			if f.Marks[leatStep] == leatFind && i == 0 {
				if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" {
					c.Clue += " " + d.Short
					continue
				}
			}
			add(fmt.Sprintf("rescue:%d:%d", f.Marks[leatStep], i), label)
		}
	}
	add("leave", f.secondToll.coal.Leave)
}

func (f *fieldSession) canWashPitch() bool {
	water := f.secondToll.coal.Yard.Cage.Water
	return f.count(water) > f.ingredientClaims().needed(water)
}

func (f *fieldSession) leatAdvance(stage, pack int) {
	f.Marks[leatStep], f.Marks[leatPack] = stage, pack
	f.dirty = true
	if pack != 0 {
		for _, p := range f.world.Patrols {
			if pack&leatBit(p.ID) != 0 {
				f.revivePatrol(p.ID)
			}
		}
	}
}

func (f *fieldSession) leatReply(job int, site, verb string) {
	if f.Marks[leatPack] != 0 || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	s := f.leatStop()
	stage := f.Marks[leatStep]
	if s.Site != site {
		return
	}
	d := &f.secondToll.coal.Spill.Rescue
	for i := range s.Choices {
		if verb != fmt.Sprintf("rescue:%d:%d", stage, i) {
			continue
		}
		result := ""
		switch stage {
		case leatFind:
			if i == 0 {
				if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" || !f.take(d.Item, 1) {
					f.Progress.Message = d.Short
					return
				}
				f.leatAdvance(leatRefuge, 0)
			} else {
				f.leatAdvance(leatLinen, 0)
			}
		case leatLinen:
			f.leatAdvance(leatRefuge, 0)
		case leatRefuge:
			f.Marks[leatBell] = 1 + i
			if i == 0 {
				f.leatAdvance(leatDecoy, 2)
			} else {
				f.leatAdvance(leatNest, 4|8)
			}
		case leatDecoy:
			f.leatAdvance(leatNest, 8)
		case leatNest:
			if f.Marks[leatSmoke] != 0 {
				if i == 1 {
					if !f.canWashPitch() || !f.take(f.secondToll.coal.Yard.Cage.Water, 1) {
						f.Progress.Message = d.Trail.Short
						return
					}
					result = d.Trail.Washed
				} else {
					result = d.Trail.Marked
					f.Marks[leatBrood] = 3
					f.revivePatrol(paneKite)
					f.revivePatrol(chainKite)
				}
				delete(f.Marks, leatSmoke)
			}
			f.leatAdvance(leatClear, 0)
		}
		f.Progress.Message = f.coalStep(job, 1).Task
		if result != "" {
			f.Progress.Message = result + " " + f.Progress.Message
		}
		return
	}
}
