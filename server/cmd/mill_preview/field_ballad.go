package main

import (
	"fmt"
	"slices"
	"strings"
)

type balladLesson struct {
	Fog                                       fogPilot
	Class                                     string
	Quest                                     questDef
	Steps                                     []utilityStop
	Notes, Ports                              []string
	Score, Rest, First, Second, Off, Returned string
	Hail, Reply                               utilityStop
	Same, Miss, Arrive                        string
}

func loadBallad(f *fieldSession, dir string) (classUtility, error) {
	var l balladLesson
	if err := f.loadUtilityMap(dir, "ballad", &l); err != nil {
		return classUtility{}, err
	}
	if len(l.Steps) != 4 || l.Quest.Goal != 4 || l.Quest.To != l.Steps[0].Site || !slices.Equal(l.Notes, []string{"low", "middle", "high"}) || len(l.Ports) != 3 || len(l.Hail.Choices) != 3 || len(l.Reply.Choices) != 3 {
		return classUtility{}, fmt.Errorf("invalid boat song")
	}
	for i, s := range l.Steps {
		if f.place(s.Site).Kind != "utility" || s.Question == "" || s.Action == "" || s.Objective == "" || len(s.Choices) != []int{2, 1, 1, 3}[i] {
			return classUtility{}, fmt.Errorf("invalid boat song station %q", s.Site)
		}
	}
	if err := l.Fog.prepare(f); err != nil {
		return classUtility{}, err
	}
	for i, site := range l.Ports {
		if f.place(site).Kind != "utility" || slices.Contains(l.Ports[:i], site) {
			return classUtility{}, fmt.Errorf("invalid landing %q", site)
		}
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *balladLesson) song(f *fieldSession) [4]int {
	seed := uint64(f.Seed)
	first := int(seed % 3)
	second := (first + 1 + int(seed/3%2)) % 3
	return [4]int{first, second, second, first}
}

func (l *balladLesson) port(f *fieldSession, q questDef, site string) utilityStop {
	origin := slices.Index(l.Ports, site)
	if origin < 0 {
		return utilityStop{}
	}
	s := l.Hail
	s.Value = 10
	if dest := f.Marks[q.Event+":boat"] - 1; dest >= 0 && dest < len(l.Ports) && f.Marks[q.Event+":pier"] == origin+1 {
		s = l.Reply
		note := (origin + dest + int(uint64(f.Seed)%3)) % 3
		s.Question = strings.NewReplacer("{note}", l.Notes[note], "{port}", f.place(l.Ports[dest]).Name).Replace(s.Question)
		s.Value = 11 + note
	} else if f.Marks[q.Event+":same"] == origin+1 {
		s.Question = l.Same + "\n" + s.Question
	}
	s.Revision = f.Marks[q.Event+":turn"]
	s.Site = site
	return s
}

func (l *balladLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		if i := slices.Index(l.Fog.Piers, site); i >= 0 {
			return l.fogStop(f, q, i)
		}
		return l.port(f, q, site)
	}
	n := f.progress(q)
	if n < 0 || n >= len(l.Steps) {
		return utilityStop{}
	}
	if (n == 1 || n == 2) && f.Marks[q.Event+":east"] != 0 {
		n = 3 - n
	}
	s := l.Steps[n]
	if site != "" && site != s.Site {
		return utilityStop{}
	}
	s.Value = n + 1
	s.Revision = f.Marks[q.Event+":turn"]
	song := l.song(f)
	if n == 3 {
		s.Clue = strings.NewReplacer("{keel}", l.Notes[song[0]], "{buoy}", l.Notes[song[1]]).Replace(l.Score)
		played := f.Marks[q.Event+":played"]
		slots := make([]string, len(song))
		for i, tone := range song {
			slots[i] = l.Rest
			if i < played {
				s.Value = 5 + tone
				slots[i] = l.Notes[tone]
			}
		}
		s.Question = strings.ReplaceAll(s.Question, "{played}", strings.Join(slots, " · "))
		if f.Marks[q.Event+":off"] > 0 {
			s.Question = l.Off + "\n" + s.Question
		}
	}
	return s
}

func (l *balladLesson) sound(f *fieldSession, s utilityStop, tone int) {
	site := f.place(s.Site)
	f.events = append(f.events, fieldEvent{Kind: "conch_note", Target: s.Site, Label: l.Notes[tone], X: site.X, Z: site.Z})
}

func (l *balladLesson) sail(f *fieldSession, q questDef, s utilityStop, choice int) {
	origin := slices.Index(l.Ports, s.Site)
	delete(f.Marks, q.Event+":same")
	if s.Value == 10 {
		if origin == choice {
			f.Marks[q.Event+":same"] = origin + 1
			f.Progress.Message = l.Same
			return
		}
		f.Marks[q.Event+":pier"] = origin + 1
		f.Marks[q.Event+":boat"] = choice + 1
		reply := l.port(f, q, s.Site)
		l.sound(f, s, reply.Value-11)
		f.Progress.Message = reply.Question
		return
	}
	dest := f.place(l.Ports[f.Marks[q.Event+":boat"]-1])
	delete(f.Marks, q.Event+":pier")
	delete(f.Marks, q.Event+":boat")
	l.sound(f, s, choice)
	f.detourHost = ""
	if choice != s.Value-11 {
		f.Progress.Message = l.Miss
		return
	}
	f.warpInFormation(dest.point)
	f.Progress.Message = strings.ReplaceAll(l.Arrive, "{port}", dest.Name)
}

func (l *balladLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	f.questItem(q.Event+":turn", 1)
	if f.done(q.ID) {
		if i := slices.Index(l.Fog.Piers, s.Site); i >= 0 {
			l.fogReply(f, q, s, i, choice)
			return
		}
		l.sail(f, q, s, choice)
		return
	}
	song := l.song(f)
	switch f.progress(q) {
	case 0:
		if choice == 1 {
			f.Marks[q.Event+":east"] = 1
		}
	case 1, 2:
		note := song[s.Value-2]
		l.sound(f, s, note)
		line := l.First
		if s.Value == 3 {
			line = l.Second
		}
		f.Progress.Message = strings.ReplaceAll(line, "{note}", l.Notes[note])
	case 3:
		l.sound(f, s, choice)
		delete(f.Marks, q.Event+":off")
		played := f.Marks[q.Event+":played"]
		if played < 0 || played >= len(song) || song[played] != choice {
			delete(f.Marks, q.Event+":played")
			f.Marks[q.Event+":off"] = 1
			f.Progress.Message = l.Off
			return
		}
		if played+1 < len(song) {
			f.questItem(q.Event+":played", 1)
			f.Progress.Message = l.Notes[choice]
			return
		}
		delete(f.Marks, q.Event+":played")
		f.Progress.Message = l.Returned
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	if f.progress(q) == 1 {
		f.Progress.Message = l.stop(f, q, "").Objective
	}
}
