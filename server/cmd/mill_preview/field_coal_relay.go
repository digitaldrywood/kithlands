package main

import (
	"fmt"
	"strings"
)

const (
	relayProgress = "sow:relay"
	relayGuard    = "sow:relayGuard"
	relayGround   = "sow:relayGround"
	relayError    = "sow:relayError"
)

const (
	relayCall = iota + 1
	relayBrace
	relayDrain
	relayVent
	relayEast
	relaySafe
)

type coilSignal struct {
	Intro, Warning, Danger, Thanks string
	Call, East                     riverStep
}

type coilRelay struct {
	Item, Short        string
	Brace, Drain, Vent riverStep
	Routes             []coilSignal
}

func relayEnemy(id string) int {
	switch id {
	case "relay_cut":
		return 1
	case "relay_ram":
		return 2
	case "relay_throw":
		return 3
	case "relay_brood":
		return 4
	}
	return 0
}

func (d *coilRelay) check(f *fieldSession) error {
	if len(d.Routes) != 2 || d.Item == "" || f.material(d.Item).ID == "" || d.Short == "" {
		return fmt.Errorf("incomplete relay crisis")
	}
	seen := 0
	for i, r := range d.Routes {
		if r.Intro == "" || r.Warning == "" || r.Danger == "" || r.Thanks == "" {
			return fmt.Errorf("missing relay outcome")
		}
		for _, s := range []riverStep{r.Call, d.Brace, d.Drain, d.Vent, r.East} {
			if !strings.HasPrefix(s.Site, sowPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) < 1 || len(s.Choices) > 2 || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) == 2 && s.Site != d.Brace.Site && s.Retry == "" {
				return fmt.Errorf("invalid relay station %s", s.Site)
			}
		}
		for _, p := range f.world.Patrols {
			n := relayEnemy(p.ID)
			if n != i+1 && n != i+3 {
				continue
			}
			s := r.Call
			if n > 2 {
				s = r.East
			}
			at := f.place(s.Site)
			if p.Opener == nil || p.Level != 17 || !p.OwnPace || p.PacePhase <= 0 || at.dist(p.point) > 4 || !f.mesh.clear(at.point, p.point) {
				return fmt.Errorf("invalid relay guard %s", p.ID)
			}
			seen |= 1 << (n - 1)
		}
	}
	if seen != 15 || len(d.Brace.Choices) != 2 {
		return fmt.Errorf("missing relay choices or guards")
	}
	return nil
}

func (f *fieldSession) relayRoute() *coilSignal {
	d := &f.secondToll.coal.Sounding.Relay
	if k := f.Marks[leatBell]; f.Marks[leatStep] == leatClear && k >= 1 && k <= len(d.Routes) {
		return &d.Routes[k-1]
	}
	return nil
}

func (f *fieldSession) coilRelayStop() (riverStep, bool) {
	r := f.relayRoute()
	if r == nil {
		return riverStep{}, false
	}
	d := &f.secondToll.coal.Sounding.Relay
	var s riverStep
	switch f.Marks[relayProgress] {
	case relayCall:
		s = r.Call
	case relayBrace:
		s = d.Brace
		if f.Marks[coilCopperMark] == copperSaved {
			s.Line = f.secondToll.coal.Sounding.Copper.Choice
		}
	case relayDrain:
		s = d.Drain
	case relayVent:
		s = d.Vent
	case relayEast:
		s = r.East
	default:
		return riverStep{}, false
	}
	if f.Marks[relayGuard] != 0 {
		s.Line = s.Task
		s.Task = r.Warning
		if f.Marks[relayProgress] == relayEast {
			s.Task = r.Danger
			if f.Marks[coilCopperMark] == copperScreen {
				s.Task = f.secondToll.coal.Sounding.Copper.Screen
			}
		}
	}
	return s, true
}

func (f *fieldSession) coilRelayCard(c *councilCard, s riverStep, add func(string, string)) {
	d := &f.secondToll.coal.Sounding.Relay
	current := f.Marks[relayProgress]
	if f.Marks[relayError] == current {
		c.Question = s.Retry
	}
	if f.Marks[relayGuard] == 0 {
		saved := current == relayBrace && f.Marks[coilCopperMark] == copperSaved
		for i, label := range s.Choices {
			if current == relayBrace && i == 0 {
				if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" {
					if !saved {
						c.Clue += " " + d.Short
					}
					continue
				}
			}
			add(fmt.Sprintf("relay:%d:%d", current, i), label)
		}
		if saved {
			add("relay:wire", f.secondToll.coal.Sounding.Copper.Ground)
		}
	}
	add("leave", f.secondToll.coal.Leave)
}

func (f *fieldSession) setCoilRelay(stage int) {
	f.Marks[relayProgress] = stage
	delete(f.Marks, relayError)
	f.dirty = true
	if stage == relayCall || stage == relayEast {
		key := f.Marks[leatBell]
		if stage == relayEast {
			key += 2
		}
		for _, p := range f.world.Patrols {
			if relayEnemy(p.ID) == key {
				f.Marks[relayGuard] = key
				f.revivePatrol(p.ID)
				return
			}
		}
	}
}

func (f *fieldSession) coilRelayReply(j *coalJob, s riverStep, site, verb string) {
	if site != s.Site || !f.near(f.place(site)) || f.inBattle() || f.Marks[relayGuard] != 0 {
		return
	}
	current := f.Marks[relayProgress]
	if current == relayBrace && verb == "relay:wire" && f.Marks[coilCopperMark] == copperSaved {
		f.Marks[coilCopperMark] = copperGround
		f.Marks[relayGround] = 3
		f.setCoilRelay(relayEast)
		f.Progress.Message = f.sowStep(j, 2).Task
		return
	}
	for i := range s.Choices {
		if verb != fmt.Sprintf("relay:%d:%d", current, i) {
			continue
		}
		next := current + 1
		if current == relayBrace {
			if i == 0 {
				d := &f.secondToll.coal.Sounding.Relay
				if _, risk := f.supplyRisk("", map[string]int{d.Item: 1}); risk != "" || !f.take(d.Item, 1) {
					f.Progress.Message = d.Short
					return
				}
				next = relayEast
			}
			if f.Marks[coilCopperMark] == copperSaved {
				f.Marks[coilCopperMark] = copperScreen
			}
			f.Marks[relayGround] = i + 1
		} else if i != s.Correct {
			f.Marks[relayError] = current
			f.Progress.Message = s.Retry
			f.detourHost = site
			f.dirty = true
			return
		}
		f.setCoilRelay(next)
		f.Progress.Message = f.sowStep(j, 2).Task
		return
	}
}
