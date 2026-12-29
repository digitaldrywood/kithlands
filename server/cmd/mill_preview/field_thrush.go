package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	thrushPrefix = "toll_pier_thrush_"
	thrushNote   = "thrush:beat"
	thrushQuiet  = "thrush:quiet"
	thrushMiss   = "thrush:miss"
)

type thrushPerch struct {
	Site, Task, Success string
	Calls               []string
}
type thrushFlight struct {
	Quest                                                                                                          questDef
	Stations                                                                                                       []thrushPerch
	Lead, Heard, Answer, Start, Replay, Leave, Retry, Choice, Accept, Refuse, Rest, Quiet, Roost, Wing, Hint, Safe string
	Rules, Notes, News                                                                                             []string
	Level                                                                                                          int
	serial                                                                                                         int
	sound                                                                                                          string
}

func (f *fieldSession) initThrush(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_thrush.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.works.thrush
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 2, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"thrush", b})
}

func (f *fieldSession) checkThrush() error {
	d := &f.secondToll.works.thrush
	q := d.Quest
	if q.ID != "winter_thrush" || q.Level != 9 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Stations) != 3 || len(d.Notes) != 3 || len(d.Rules) != 2 || len(d.News) != 2 || d.Level != 12 || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, q.Coda, d.Lead, d.Heard, d.Answer, d.Start, d.Replay, d.Leave, d.Retry, d.Choice, d.Accept, d.Refuse, d.Rest, d.Quiet, d.Roost, d.Wing, d.Hint, d.Safe}, "") {
		return fmt.Errorf("incomplete migration song")
	}
	seen := map[string]bool{}
	for i, s := range d.Stations {
		if seen[s.Site] || !strings.HasPrefix(s.Site, thrushPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Success == "" || len(s.Calls) != 2 {
			return fmt.Errorf("invalid thrush stop %d", i)
		}
		seen[s.Site] = true
		for _, song := range s.Calls {
			if len(song) != i+3 || strings.Trim(song, "LH-") != "" || !strings.Contains(song, "-") {
				return fmt.Errorf("invalid call at %s", s.Site)
			}
		}
	}
	for _, p := range f.world.Patrols {
		if p.ID == d.Wing && p.Level == d.Level && p.dist(f.place(d.Stations[2].Site).point) > 12 {
			return nil
		}
	}
	return fmt.Errorf("missing Saltwing or unsafe approach")
}

func (f *fieldSession) thrushNest() int { return min(1, max(0, f.Marks["side_winter:nest"]-1)) }
func (f *fieldSession) appendThrush(book []questDef) []questDef {
	d := &f.secondToll.works.thrush
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("side_winter") || !f.completedOrigin("oren") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		q.To, q.Objective = d.Stations[n].Site, d.Stations[n].Task
	}
	return append(book, q)
}

func thrushReplySong(call string, nest int) string {
	notes := []byte(call)
	if nest == 1 {
		slices.Reverse(notes)
	} else {
		for i, n := range notes {
			switch n {
			case 'L':
				notes[i] = 'H'
			case 'H':
				notes[i] = 'L'
			}
		}
	}
	return string(notes)
}

const thrushKeys = "LH-"

func (d *thrushFlight) notation(song string) string {
	if song == "" {
		return d.Start
	}
	var parts []string
	for i := range len(song) {
		parts = append(parts, d.Notes[strings.IndexByte(thrushKeys, song[i])])
	}
	return strings.Join(parts, " · ")
}
func (f *fieldSession) thrushPost(site string) (*thrushPerch, int) {
	d := &f.secondToll.works.thrush
	for i := range d.Stations {
		if d.Stations[i].Site == site {
			return &d.Stations[i], i
		}
	}
	return nil, -1
}

func (f *fieldSession) thrushCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.works.thrush
	q := d.Quest
	s, i := f.thrushPost(site)
	if s == nil {
		return nil
	}
	c.Quest = q.Name
	if i == 2 {
		if !f.done(q.ID) {
			return nil
		}
		if f.Marks[thrushQuiet] > 0 {
			c.Question, c.Clue = d.Roost, d.Quiet
			add("rest", d.Rest)
			return c
		}
		if f.activeLevel() < d.Level {
			c.Question = s.Task
			add("leave", d.Leave)
			return c
		}
	} else {
		if f.Marks["accepted:"+q.ID] == 0 || f.progress(q) < i || f.done(q.ID) {
			return nil
		}
		if f.progress(q) > i {
			c.Question = s.Success
			c.Clue = q.ReturnNote
			if i == 0 {
				c.Clue = d.Stations[1].Task
			}
			add("leave", d.Leave)
			return c
		}
	}
	nest := f.thrushNest()
	call := s.Calls[nest]
	n := min(len(call), max(0, f.Marks[thrushNote]))
	if n == len(call) && i == 2 {
		c.Question, c.Clue = d.Choice, s.Success
		add("protect", d.Accept)
		add("decline", d.Refuse)
		return c
	}
	c.Clue = d.Rules[nest] + "\n" + fmt.Sprintf(d.Heard, d.notation(call))
	c.Question = fmt.Sprintf(d.Answer, d.notation(thrushReplySong(call, nest)[:n]))
	if missed := f.Marks[thrushMiss]; missed > 0 && missed <= len(call) {
		expected := thrushReplySong(call, nest)
		c.Question = fmt.Sprintf(d.Retry, missed, d.notation(expected[missed-1:missed]))
	}
	for j, label := range d.Notes {
		add(fmt.Sprintf("note:%d:%d", n, j), label)
	}
	add("replay", d.Replay)
	return c
}

func (f *fieldSession) thrushReply(site, verb string) {
	d := &f.secondToll.works.thrush
	s, i := f.thrushPost(site)
	switch verb {
	case "rest":
		f.restAtBench()
		f.detourHost = ""
		return
	case "leave", "decline":
		f.detourHost = ""
		return
	case "protect":
		f.Marks[thrushQuiet] = 1
		delete(f.Marks, thrushNote)
		f.prepareSaltCeasefire()
		f.Progress.Message = d.Quiet
		f.dirty = true
		return
	}
	call := s.Calls[f.thrushNest()]
	d.serial++
	d.sound = call
	if verb == "replay" {
		return
	}
	f.dirty = true
	reply := thrushReplySong(call, f.thrushNest())
	n := f.Marks[thrushNote]
	if n < 0 || n >= len(reply) || verb != fmt.Sprintf("note:%d:%d", n, strings.IndexByte(thrushKeys, reply[n])) {
		f.Marks[thrushMiss] = n + 1
		delete(f.Marks, thrushNote)
		return
	}
	delete(f.Marks, thrushMiss)
	f.Marks[thrushNote] = n + 1
	d.sound = reply[n : n+1]
	if n+1 < len(reply) {
		return
	}
	d.sound = reply
	f.Progress.Message = s.Success
	if i < 2 {
		delete(f.Marks, thrushNote)
		f.questItem(d.Quest.Event, 1)
	}
}

func (f *fieldSession) thrushFrame(frame *fieldFrame) {
	d := &f.secondToll.works.thrush
	if frame.Council == nil || !strings.HasPrefix(f.detourHost, thrushPrefix) || frame.Council.Quest != d.Quest.Name {
		return
	}
	frame.ThrushCall, frame.ThrushSerial = d.sound, d.serial
}
func (f *fieldSession) thrushRest() string {
	if f.Marks[thrushQuiet] == 0 {
		return ""
	}
	d := &f.secondToll.works.thrush
	s := f.place(d.Stations[2].Site)
	if s.dist(f.anchor()) <= f.rules.Rested.Radius && f.mesh.clear(s.point, f.anchor()) {
		return d.Roost
	}
	return ""
}
