package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type districtWell struct {
	Well, Miss, Full                  string
	Pipes, Marks, Next, Done          []string
	Sample, Inspect, Sort, Open, Wait utilityStop
	Percent, Radius                   int
}

func (d *districtWell) prepare(f *fieldSession, refill int) error {
	if len(d.Pipes) != 2 || d.Pipes[0] == d.Pipes[1] || len(d.Marks) != 2 || len(d.Next) != 3 || len(d.Done) != 2 || d.Miss == "" || d.Full == "" || d.Percent <= 0 || d.Percent > 50 || d.Radius < 1 || d.Radius > 10 || refill < 60 {
		return fmt.Errorf("invalid district well")
	}
	for _, site := range []string{d.Pipes[0], d.Pipes[1], d.Well} {
		if f.place(site).Kind != "utility" {
			return fmt.Errorf("missing district site %q", site)
		}
	}
	if len(d.Sample.Choices) != 1 || len(d.Inspect.Choices) != 1 || len(d.Sort.Choices) != 2 || len(d.Open.Choices) != 3 || len(d.Wait.Choices) != 1 {
		return fmt.Errorf("invalid well options")
	}
	d.Open.Clue = strings.NewReplacer("{percent}", strconv.Itoa(d.Percent), "{radius}", strconv.Itoa(d.Radius), "{seconds}", strconv.Itoa(refill)).Replace(d.Open.Clue)
	return nil
}

func (d *districtWell) stop(f *fieldSession, q questDef, site string) utilityStop {
	samples := f.Marks[q.Event+":samples"] & 3
	var s utilityStop
	switch {
	case site == d.Well:
		switch {
		case f.Marks[q.Event+":clear"] == 0:
			s = d.Inspect
			if samples == 3 {
				s = d.Sort
				sludge := int(uint64(f.Seed) % 2)
				s.Question = strings.ReplaceAll(s.Question, "{west}", d.Marks[sludge])
				s.Question = strings.ReplaceAll(s.Question, "{east}", d.Marks[1-sludge])
			}
			s.Value = 11
		case f.Refill[site] > f.Elapsed:
			s = d.Wait
			s.Value = 12
			s.Clue = strings.ReplaceAll(s.Clue, "{seconds}", strconv.Itoa(int(math.Ceil(f.Refill[site]-f.Elapsed))))
		default:
			s = d.Open
			s.Value = 10
		}
	default:
		i := slices.Index(d.Pipes, site)
		if i < 0 || f.Marks[q.Event+":clear"] != 0 {
			return utilityStop{}
		}
		s = d.Sample
		s.Value = 1 + i
		if samples&(1<<i) != 0 {
			s.Question = d.Marks[(int(uint64(f.Seed)%2)+i)%2]
			s.Clue = d.Next[samples-1]
		}
	}
	s.Site = site
	s.Revision = f.Marks[q.Event+":turn"]*16 + s.Value
	return s
}

func (d *districtWell) resolve(f *fieldSession, q questDef, s utilityStop, choice, refill int) {
	key := q.Event + ":samples"
	switch s.Value {
	case 1, 2:
		f.Marks[key] |= 1 << (s.Value - 1)
		next := d.stop(f, q, s.Site)
		f.Progress.Message = next.Question + " " + next.Clue
	case 11:
		if f.Marks[key] != 3 {
			f.Progress.Message = s.Clue
		} else if choice != int(uint64(f.Seed)%2) {
			f.Progress.Message = d.Miss
		} else {
			f.Marks[q.Event+":clear"] = 1
			f.Progress.Message = d.Open.Question
			return
		}
	case 10:
		if choice != 2 {
			d.share(f, choice, refill)
		}
	case 12:
		f.Progress.Message = s.Clue
	}
	f.detourHost = ""
}

func (d *districtWell) share(f *fieldSession, choice, refill int) {
	if f.inBattle() || f.rallying || f.departed() || f.ReturningGrace > 0 || f.Progress.HP[f.Leader] <= 0 || f.Refill[d.Well] > f.Elapsed || !f.near(f.place(d.Well)) || f.channeling(f.Leader) || f.rider != "" {
		return
	}
	origin := f.place(d.Well).point
	if f.nearBlast(origin, float64(d.Radius)) != nil {
		return
	}
	gain := 0.0
	for i := range f.Progress.Size {
		if f.Progress.HP[i] <= 0 || f.Members[i].dist(origin) > float64(d.Radius) || !f.mesh.clear(origin, f.Members[i]) {
			continue
		}
		if choice == 0 {
			before := f.Progress.HP[i]
			capHP := f.member(f.Progress, i).MaxHP
			if before < capHP {
				f.restoreHealth(f.Leader, i, (capHP*d.Percent+50)/100, true, "")
			}
			gain += float64(f.Progress.HP[i] - before)
		} else if f.Mana[i] < fieldMaxMana {
			old := f.Mana[i]
			f.Mana[i] = min(fieldMaxMana, old+fieldMaxMana*float64(d.Percent)/100)
			gain += f.Mana[i] - old
		}
	}
	if gain <= 0 {
		f.Progress.Message = d.Full
		return
	}
	f.Refill[d.Well] = f.Elapsed + float64(refill)
	f.Progress.Message = strings.ReplaceAll(d.Done[choice], "{gain}", strings.TrimSuffix(strconv.FormatFloat(gain, 'f', 1, 64), ".0"))
}
