package main

import (
	"fmt"
	"strings"
)

const (
	leatStep = "leat:rescue"
	leatBell = "leat:bell"
	leatPack = "leat:pack"
	leatBurn = "coal_backburn"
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
	Intro, Item, Short, Cover string
	Stops                     []riverStep
	Guards                    []string
	Thanks, News              []string
}

func leatBit(id string) int {
	switch id {
	case "leat_stoker":
		return 1
	case "leat_scout":
		return 2
	case "leat_sentry":
		return 4
	case "leat_matron":
		return 8
	}
	return 0
}

func (d *leatRescue) check(f *fieldSession) error {
	if len(d.Stops) != leatNest || len(d.Guards) != 5 || len(d.Thanks) != 2 || len(d.News) != 2 || d.Intro == "" || d.Short == "" || d.Cover == "" || f.material(d.Item).Use != "Bandage" {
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
	seen := 0
	for _, p := range f.world.Patrols {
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
	if seen != 15 {
		return fmt.Errorf("missing Leat guard")
	}
	return nil
}

func (f *fieldSession) rescuingLeni() bool {
	return f.Marks[leatStep] >= leatFind && f.Marks[leatStep] < leatClear && len(f.rules.Levels) >= 16
}

func (f *fieldSession) leatStop() riverStep {
	d := &f.secondToll.coal.Spill.Rescue
	s := d.Stops[f.Marks[leatStep]-1]
	pack := f.Marks[leatPack]
	if pack != 0 {
		s.Line = s.Task
		switch pack {
		case 1:
			s.Task = d.Guards[0]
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
			f.leatAdvance(leatClear, 0)
		}
		f.Progress.Message = f.coalStep(job, 1).Task
		return
	}
}
