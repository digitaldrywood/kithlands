package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	fogListen = 7 + iota
	fogBearing
	fogAnswer
	fogRecall
	fogRescue = 11
	fogChoose = 12
	fogSail   = 13
)

type fogPilot struct {
	Piers, Cargo                                          []string
	Listen, Bearing, Recall, Answer, Rescue, Choose, Sail utilityStop
	Silence, Wrong, Home, Heard, Arrive                   string
	trips                                                 [2][2]utilityStop
}

func (d *fogPilot) prepare(f *fieldSession) error {
	if len(d.Piers) != 3 || len(d.Cargo) != 2 || d.Wrong == "" || d.Home == "" || d.Heard == "" || d.Arrive == "" || len(d.Listen.Choices) != 1 || len(d.Bearing.Choices) != 1 || len(d.Answer.Choices) != 3 || len(d.Rescue.Choices) != 2 || len(d.Choose.Choices) != 3 || len(d.Sail.Choices) != 2 {
		return fmt.Errorf("invalid pilot signals")
	}
	if d.Recall.Question == "" || d.Recall.Action == "" || d.Recall.Clue == "" || len(d.Recall.Choices) != 3 || d.Silence == "" {
		return fmt.Errorf("invalid pilot recall")
	}
	for i, site := range d.Piers {
		if f.place(site).Kind != "utility" || slices.Contains(d.Piers[:i], site) {
			return fmt.Errorf("invalid pilot landing %q", site)
		}
	}
	for route, cargo := range d.Cargo {
		for dir, dest := range []int{route + 1, 0} {
			s := d.Sail
			far := f.place(d.Piers[dest]).Name
			s.Question = strings.ReplaceAll(s.Question, "{cargo}", cargo)
			s.Clue = strings.ReplaceAll(s.Clue, "{far}", far)
			s.Choices = slices.Clone(s.Choices)
			s.Choices[0] = strings.ReplaceAll(s.Choices[0], "{far}", far)
			s.Value = fogSail
			d.trips[route][dir] = s
		}
	}
	return nil
}

func fogTune(seed int64) [3]int {
	first := int(uint64(seed)%2) * 2
	second := (first + 1 + int(uint64(seed)/2%2)) % 3
	return [3]int{3 - first - second, second, first}
}

func (l *balladLesson) fogStop(f *fieldSession, q questDef, pier int) utilityStop {
	d := &l.Fog
	tune := fogTune(f.Seed)
	route := f.Marks[q.Event+":run"]
	var s utilityStop
	switch {
	case route == 1 || route == 2:
		if pier == 0 {
			s = d.trips[route-1][0]
		} else if pier == route {
			s = d.trips[route-1][1]
		}
	case f.Marks[q.Event+":home"] != 0:
		if pier == 0 {
			s = d.Choose
			s.Value = fogChoose
		}
	case f.Marks[q.Event+":listen"] == 0:
		if pier == 0 {
			s = d.Listen
			s.Value = fogListen
		}
	case pier == 0:
		s = d.Bearing
		s.Value = fogBearing
		s.Question = strings.ReplaceAll(s.Question, "{first}", l.Notes[tune[2]])
	case pier == 1+tune[2]/2:
		n := f.Marks[q.Event+":echo"]
		if n == 0 && f.Marks[q.Event+":listen"] == 1 && f.Marks[q.Event+":miss"] == 0 {
			s = d.Recall
			s.Value = fogRecall
			if f.Marks[q.Event+":callMiss"] != 0 {
				s.Question = d.Silence + "\n" + s.Question
			}
			break
		}
		if n == 3 {
			s = d.Rescue
			s.Value = fogRescue
			break
		}
		s = d.Answer
		s.Value = fogAnswer
		played := []string{l.Rest, l.Rest, l.Rest}
		for i := 0; i < min(n, len(played)); i++ {
			played[i] = l.Notes[tune[i]]
		}
		s.Question = strings.ReplaceAll(s.Question, "{first}", l.Notes[tune[2]])
		s.Question = strings.ReplaceAll(s.Question, "{second}", l.Notes[tune[1]])
		s.Question = strings.ReplaceAll(s.Question, "{played}", strings.Join(played, " · "))
		if f.Marks[q.Event+":miss"] > 0 {
			s.Question = d.Wrong + "\n" + s.Question
		}
	}
	if s.Value != 0 {
		s.Site = d.Piers[pier]
		s.Revision = f.Marks[q.Event+":turn"]
	}
	return s
}

func (l *balladLesson) fogReply(f *fieldSession, q questDef, s utilityStop, pier, choice int) {
	d := &l.Fog
	tune := fogTune(f.Seed)
	switch s.Value {
	case fogListen:
		f.Marks[q.Event+":listen"] = 1
		l.sound(f, s, tune[2])
		f.Progress.Message = l.fogStop(f, q, 0).Question
		return
	case fogBearing, fogRecall:
		if s.Value == fogRecall && choice != tune[2] {
			l.sound(f, s, choice)
			f.Marks[q.Event+":callMiss"] = 1
			f.Progress.Message = d.Silence
			return
		}
		f.Marks[q.Event+":listen"] = 2
		delete(f.Marks, q.Event+":callMiss")
		l.sound(f, s, tune[1])
		bank := f.place(d.Piers[1+tune[2]/2])
		f.Progress.Message = strings.NewReplacer("{first}", l.Notes[tune[2]], "{second}", l.Notes[tune[1]], "{bank}", bank.Name).Replace(d.Heard)
		if s.Value == fogBearing {
			f.detourHost = ""
		}
		return
	case fogAnswer:
		n := f.Marks[q.Event+":echo"]
		l.sound(f, s, choice)
		if n < 0 || n >= len(tune) || choice != tune[n] {
			delete(f.Marks, q.Event+":echo")
			f.Marks[q.Event+":miss"] = 1
			f.Progress.Message = d.Wrong
			return
		}
		delete(f.Marks, q.Event+":miss")
		f.questItem(q.Event+":echo", 1)
		f.Progress.Message = l.Notes[choice]
		return
	case fogChoose:
		if choice < 2 {
			f.Marks[q.Event+":run"] = choice + 1
			f.Progress.Message = d.Cargo[choice]
			return
		}
	case fogRescue, fogSail:
		if choice == 0 {
			dest := 0
			if pier == 0 {
				dest = f.Marks[q.Event+":run"]
			}
			site := f.place(d.Piers[dest])
			f.warpInFormation(site.point)
			f.Progress.Message = strings.ReplaceAll(d.Arrive, "{port}", site.Name)
			if s.Value == fogRescue {
				f.Marks[q.Event+":home"] = 1
				f.Progress.Message = d.Home
			}
		}
	}
	f.detourHost = ""
}
