package main

import (
	"fmt"
	"strings"
)

const (
	relayStage = ":relay"
	relayRoute = ":crew"
)
const (
	coalBox = iota + 1
	windGuard
	fireCode
	coldBox
	keeper
	staffed
)

type fireCrew struct {
	Guard, End, Foe, Carry, Smoke, Onward, Result string
	Signal                                        int
	Finish                                        utilityStop
}
type emberRelay struct {
	Yard, Lead, Dry, Lost, Wait, Arrival string
	Letter, Start, Blocked, Cold, Ride   utilityStop
	Cost, Clear                          float64
	Routes                               []fireCrew
}

func (l *beaconLesson) checkRelay(f *fieldSession, seen map[string]bool) error {
	d := l.Relay
	if len(d.Routes) != 2 || d.Cost <= 0 || d.Cost > fieldMaxMana || d.Clear <= 0 || d.Arrival == "" || d.Lost == "" || d.Wait == "" || d.Dry == "" || d.Lead == "" {
		return fmt.Errorf("invalid ember relay")
	}
	check := func(s utilityStop, n int) bool {
		return s.Action != "" && s.Question != "" && s.Clue != "" && len(s.Choices) == n
	}
	if !check(d.Start, 2) || !check(d.Letter, 1) || !check(d.Ride, 1) || !check(d.Cold, 2) || !check(d.Blocked, 1) {
		return fmt.Errorf("incomplete relay briefing")
	}
	sites := []string{d.Yard}
	for _, r := range d.Routes {
		if !check(r.Finish, 1) || r.Signal < 0 || r.Signal >= len(l.Light.Choices) || r.Foe == "" || r.Carry == "" || r.Result == "" || r.Smoke == "" || r.Onward == "" {
			return fmt.Errorf("invalid fire crew at %q", r.Guard)
		}
		sites = append(sites, r.Guard, r.End)
	}
	for _, id := range sites {
		if seen[id] || f.place(id).Kind != "utility" {
			return fmt.Errorf("invalid relay basket %q", id)
		}
		seen[id] = true
	}
	return nil
}

func (l *beaconLesson) relayHearth(f *fieldSession, q questDef, id string) bool {
	return id == l.Relay.Routes[0].End && f.Marks[q.Event+relayStage] == staffed && f.Marks[q.Event+relayRoute] == 1
}

func (f *fieldSession) crewBlocked(id string) bool {
	for i := range f.Foes {
		if e := &f.Foes[i]; e.ID == id && e.HP > 0 {
			return true
		}
	}
	return false
}

func (l *beaconLesson) relayStop(f *fieldSession, q questDef, id string) utilityStop {
	d := &l.Relay
	stage, route := f.Marks[q.Event+relayStage], f.Marks[q.Event+relayRoute]
	var s utilityStop
	switch {
	case stage == 0 && id == l.Signals[2].Site:
		s = d.Letter
	case stage >= coalBox && stage < staffed && id == d.Yard:
		s = d.Start
		if route > 0 && route <= len(d.Routes) {
			s.Clue = d.Routes[route-1].Carry
			if stage == keeper {
				s.Clue = d.Routes[route-1].Onward
			}
		}
	case route > 0 && route <= len(d.Routes):
		r := d.Routes[route-1]
		switch {
		case id == r.Guard && stage >= windGuard && stage <= coldBox:
			gust := (int(uint64(f.Seed)%3) + route) % 3
			switch {
			case f.crewBlocked(r.Foe):
				s = d.Blocked
			case stage == windGuard:
				s = l.Shield
				s.Question = strings.ReplaceAll(s.Question, "{wind}", l.Wind[gust])
				s.Value = gust + 1
			case stage == fireCode:
				s = l.Light
				s.Question = r.Smoke
				s.Value = gust + 4
			case stage == coldBox:
				s = d.Cold
				s.Clue = fmt.Sprintf(s.Clue, int(d.Cost))
				s.Choices = []string{fmt.Sprintf(s.Choices[0], int(d.Cost)), s.Choices[1]}
			}
		case id == r.End && stage == keeper:
			s = r.Finish
		case id == r.End && stage == staffed && route == 2:
			s = d.Ride
			s.Value = 11
		default:
			return utilityStop{}
		}
	default:
		return utilityStop{}
	}
	s.Site = id
	s.Revision = f.Marks[q.Event+":turn"]
	if s.Value == 0 {
		s.Value = 10
	}
	return s
}

func (d *emberRelay) clearTrack(f *fieldSession, site string) bool {
	if f.inBattle() || f.Casting.Remaining > 0 || f.companionCasting() || f.Progress.HP[f.Leader] <= 0 {
		return false
	}
	start, end := f.place(site), f.place(d.Yard)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP > 0 && (e.point.dist(start.point) < d.Clear || e.point.dist(end.point) < d.Clear) {
			return false
		}
	}
	return true
}

func (l *beaconLesson) resolveRelay(f *fieldSession, q questDef, s utilityStop, choice int) {
	d := &l.Relay
	stage, route := q.Event+relayStage, q.Event+relayRoute
	f.questItem(q.Event+":turn", 1)
	f.detourHost = ""
	switch s.Site {
	case l.Signals[2].Site:
		f.Marks[stage] = coalBox
		f.Progress.Message = d.Letter.Clue
		return
	case d.Yard:
		f.Marks[route], f.Marks[stage] = choice+1, windGuard
		f.Progress.Message = d.Routes[choice].Carry
		return
	}
	r := d.Routes[f.Marks[route]-1]
	if s.Site == r.Guard && f.crewBlocked(r.Foe) {
		f.Progress.Message = d.Blocked.Clue
		return
	}
	switch f.Marks[stage] {
	case windGuard, fireCode:
		if f.Marks[stage] == windGuard && choice+1 == s.Value {
			f.Marks[stage] = fireCode
			f.detourHost = s.Site
			f.Progress.Message = l.Light.Clue
		} else if f.Marks[stage] == fireCode && choice == r.Signal {
			f.Marks[stage] = keeper
			f.Progress.Message = r.Onward
		} else {
			f.Marks[stage] = coldBox
			f.detourHost = s.Site
			f.Progress.Message = d.Lost
		}
	case coldBox:
		if choice != 0 {
			return
		}
		if f.Mana[f.Leader] < d.Cost {
			f.Progress.Message = d.Dry
			return
		}
		f.spendMana(f.Leader, d.Cost)
		f.Marks[stage] = windGuard
		f.detourHost = s.Site
		f.Progress.Message = l.Shield.Clue
	case keeper:
		f.Marks[stage] = staffed
		f.Progress.Message = r.Result
	case staffed:
		if !d.clearTrack(f, s.Site) {
			f.Progress.Message = d.Wait
			return
		}
		f.warpInFormation(f.place(d.Yard).point)
		f.Progress.Message = d.Arrival
	}
}
