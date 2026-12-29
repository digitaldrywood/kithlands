package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type ridgeSignal struct {
	Site, Objective, Question string
	Answer                    int
}

type beaconLesson struct {
	Relay                                       emberRelay
	Class                                       string
	Quest                                       questDef
	Signals                                     []ridgeSignal
	Wind, Fires                                 []string
	Shield, Light, Hearth, Cooling              utilityStop
	Blown, Unsafe, Guide, Arrival, Warmed, Full string
	Percent, Seconds                            int
}

func loadBeacon(f *fieldSession, dir string) (classUtility, error) {
	var l beaconLesson
	if err := f.loadUtilityMap(dir, "beacon", &l); err != nil {
		return classUtility{}, err
	}
	if len(l.Signals) != 3 || len(l.Wind) != 3 || l.Quest.Goal != 3 || l.Quest.To != l.Signals[0].Site || len(l.Shield.Choices) != 3 || len(l.Light.Choices) != 3 || len(l.Hearth.Choices) != 1 || len(l.Cooling.Choices) != 1 || len(l.Fires) == 0 || l.Percent <= 0 || l.Percent > 100 || l.Seconds <= 0 {
		return classUtility{}, fmt.Errorf("invalid ridge lesson")
	}
	seen := map[string]bool{}
	for _, s := range l.Signals {
		if seen[s.Site] || f.place(s.Site).Kind != "utility" || s.Question == "" || s.Objective == "" || s.Answer < 0 || s.Answer >= len(l.Light.Choices) {
			return classUtility{}, fmt.Errorf("invalid signal %q", s.Site)
		}
		seen[s.Site] = true
	}
	for _, site := range l.Fires {
		if seen[site] || f.place(site).Kind != "utility" {
			return classUtility{}, fmt.Errorf("invalid hearth %q", site)
		}
		seen[site] = true
	}
	if err := l.checkRelay(f, seen); err != nil {
		return classUtility{}, err
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *beaconLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		if !slices.Contains(l.Fires, site) && !l.relayHearth(f, q, site) {
			return l.relayStop(f, q, site)
		}
		s := l.Hearth
		s.Value = 10
		left := l.Seconds
		if remaining := f.Refill[site] - f.Elapsed; remaining > 0 {
			s = l.Cooling
			s.Value = 11
			left = int(math.Ceil(remaining))
		}
		s.Site = site
		s.Revision = f.Marks[q.Event+":turn"]
		s.Clue = strings.NewReplacer("{percent}", strconv.Itoa(l.Percent), "{seconds}", strconv.Itoa(left)).Replace(s.Clue)
		if stage := f.Marks[q.Event+relayStage]; stage < staffed {
			hint := l.Relay.Lead
			if stage > 0 {
				hint = l.Relay.Letter.Clue
			}
			if route := f.Marks[q.Event+relayRoute]; route > 0 && route <= len(l.Relay.Routes) {
				r := l.Relay.Routes[route-1]
				hint += " " + r.Carry
				if stage == keeper {
					hint = l.Relay.Letter.Clue + " " + r.Onward
				}
			}
			s.Clue += " " + hint
		}
		return s
	}
	n := f.progress(q)
	if n < 0 || n >= len(l.Signals) {
		return utilityStop{}
	}
	signal := l.Signals[n]
	if site != "" && signal.Site != site {
		return utilityStop{}
	}
	s := l.Shield
	gust := (int(uint64(f.Seed)%3) + n) % 3
	s.Question = strings.ReplaceAll(s.Question, "{wind}", l.Wind[gust])
	s.Value = gust + 1
	if f.Marks[q.Event+":shield"] != 0 {
		s = l.Light
		s.Value = gust + 4
		s.Question = signal.Question
	}
	s.Site = signal.Site
	s.Revision = f.Marks[q.Event+":turn"]
	s.Objective = signal.Objective
	switch f.Marks[q.Event+":fault"] {
	case 1:
		s.Question = l.Blown + "\n" + s.Question
	case 2:
		s.Question = l.Unsafe + "\n" + s.Question
	}
	return s
}

func (l *beaconLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		f.detourHost = ""
		if !slices.Contains(l.Fires, s.Site) && !l.relayHearth(f, q, s.Site) {
			l.resolveRelay(f, q, s, choice)
			return
		}
		if s.Value == 11 {
			f.Progress.Message = s.Clue
			return
		}
		hp, mana := f.Progress.HP, f.Mana
		for i := range f.Progress.Size {
			if hp[i] <= 0 {
				continue
			}
			f.restoreHealth(f.Leader, i, (l.Percent*f.member(f.Progress, i).MaxHP+50)/100, true, "")
			f.Mana[i] = min(fieldMaxMana, f.Mana[i]+fieldMaxMana*float64(l.Percent)/100)
		}
		if f.Progress.HP == hp && f.Mana == mana {
			f.Progress.Message = l.Full
			return
		}
		f.questItem(q.Event+":turn", 1)
		f.Refill[s.Site] = f.Elapsed + float64(l.Seconds)
		f.Progress.Message = strings.ReplaceAll(l.Warmed, "{percent}", strconv.Itoa(l.Percent))
		return
	}
	f.questItem(q.Event+":turn", 1)
	fault, shield := q.Event+":fault", q.Event+":shield"
	delete(f.Marks, fault)
	if s.Value <= 3 {
		if choice+1 != s.Value {
			f.Marks[fault] = 1
			f.Progress.Message = l.Blown
			return
		}
		f.Marks[shield] = 1
		f.Progress.Message = l.Light.Clue
		return
	}
	delete(f.Marks, shield)
	if choice != l.Signals[f.progress(q)].Answer {
		f.Marks[fault] = 2
		f.Progress.Message = l.Unsafe
		return
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = l.Guide
	if f.progress(q) == q.Goal {
		f.Progress.Message = l.Arrival
	}
}
