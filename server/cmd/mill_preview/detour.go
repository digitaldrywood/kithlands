package main

import (
	"fmt"
	"math/bits"
	"strings"
)

type detourView struct {
	Destination string `json:"destination"`
	Lit         int    `json:"lit"`
	Complete    bool   `json:"complete"`
}
type trailState struct {
	active, ready, done, load bool
	count, mask, next, goal   int
}

func (f *fieldSession) trail(d storyDef) trailState {
	p := d.Detour
	key := detourID(d.ID)
	t := trailState{active: f.Marks[key] > 0, done: f.done(key), mask: f.Marks["lit:"+key] & 7, load: f.Marks["load:"+key] > 0, goal: 3}
	if !t.active {
		return t
	}
	t.count = bits.OnesCount(uint(t.mask))
	switch p.Mode {
	case "order":
		t.goal = len(p.Sequence)
		t.count = f.Marks["order:"+key]
		if t.count >= 0 && t.count < t.goal {
			t.next = p.Sequence[t.count]
		}
	case "survey":
		t.goal = 2
	case "links":
		// Give an attainable hint even after arbitrarily many turns. Each
		// move reverses a set of lights. The three masks are independent.
		for keys := 1; keys < 8; keys++ {
			v := t.mask
			for i, m := range []int{3, 7, 6} {
				if keys&(1<<i) != 0 {
					v ^= m
				}
			}
			if v == 7 {
				t.next = bits.TrailingZeros(uint(keys)) + 1
				break
			}
		}
	}
	t.ready = t.count >= t.goal
	if t.ready || t.done {
		t.next = 0
		return t
	}
	if p.Mode == "ferry" && !t.load {
		return t
	}
	if t.next == 0 {
		t.next = bits.TrailingZeros(uint((^t.mask)&7)) + 1
	}
	return t
}
func (f *fieldSession) canPinDetour(id string) bool {
	name := f.errandID()
	return name != "" && id == detourID(name) && !f.done(id)
}
func (f *fieldSession) detourOption(site fieldSite) (option, bool) {
	o := option{ID: site.ID, Label: site.Name}
	id := f.errandID()
	if id == "" || !strings.HasPrefix(site.ID, detourID(id)+"_") {
		return o, false
	}
	d := f.story(id)
	t := f.trail(d)
	if t.done {
		return o, false
	}
	if !t.active || t.ready || d.Detour.Mode == "ferry" && !t.load {
		return o, site.ID == stopID(id, 0)
	}
	for n := 1; n <= 3; n++ {
		if site.ID == stopID(id, n) {
			return o, d.Detour.Mode == "links" || d.Detour.Mode == "order" || t.mask&(1<<(n-1)) == 0
		}
	}
	return o, false
}

func (f *fieldSession) visitDetour(site fieldSite) {
	if _, ok := f.detourOption(site); !ok || !f.near(site) || f.inBattle() {
		return
	}
	d := f.story(f.errandID())
	p := d.Detour
	t := f.trail(d)
	key := detourID(d.ID)
	n := 0
	for i := range p.Stops {
		if site.ID == stopID(d.ID, i) {
			n = i
			break
		}
	}
	f.dirty = true
	line := p.Stops[n].Line
	switch {
	case t.ready:
		f.questItem("done:"+key, 1)
		f.Gold += p.Gold
		f.give(p.Item, 2)
		delete(f.Marks, "track:"+key)
		f.receipt(p.Name, 0, p.Gold, f.material(p.Item).Name+" ×2")
		line = fmt.Sprintf("%s • +%d gold • %s ×2", p.Finish, p.Gold, f.material(p.Item).Name)
	case n == 0:
		if !t.active {
			f.questItem(key, 1)
			if p.Mode == "links" {
				f.Marks["lit:"+key] = 2
			}
			f.Marks["track:"+key] = 1
		}
		if p.Mode == "ferry" {
			f.Marks["load:"+key] = 1
		}
		line += " " + p.Help
	default:
		bit := 1 << (n - 1)
		switch p.Mode {
		case "links":
			f.Marks["lit:"+key] ^= [3]int{3, 7, 6}[n-1]
		case "order":
			if n != t.next {
				f.Marks["order:"+key] = 0
				f.Marks["lit:"+key] = 0
				line = "The sequence resets. " + p.Help
			} else {
				f.Marks["order:"+key]++
				f.Marks["lit:"+key] |= bit
			}
		default:
			f.Marks["lit:"+key] |= bit
			if p.Mode == "ferry" {
				delete(f.Marks, "load:"+key)
			}
		}
	}
	f.Progress.Message = line
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: site.ID})
}

func (f *fieldSession) detourFrame(d storyDef, frame *fieldFrame) {
	t := f.trail(d)
	p := d.Detour
	aim := p.Stops[t.next]
	dest := stopID(d.ID, t.next)
	frame.Detour = &detourView{Destination: dest, Lit: t.mask, Complete: t.done}
	row := journalEntry{ID: detourID(d.ID), Name: p.Name, Description: p.Hook, Objective: aim.Name, Progress: fmt.Sprintf("%d / %d", t.count, t.goal), Reward: fmt.Sprintf("%d gold • %s ×2", p.Gold, f.material(p.Item).Name), Done: t.done}
	if t.active {
		row.Description = p.Help
	}
	if t.load {
		row.Description = p.Carry + ". " + row.Description
	}
	if t.done {
		frame.Detour.Destination = ""
		row.Description = p.Finish
		row.Progress = "Complete"
		row.Objective = ""
	} else {
		row.Label = "Go to " + aim.Name
		row.Action = "use:" + dest
		row.Ready = t.ready
	}
	if t.active && (p.Mode == "links" || p.Mode == "survey" || p.Mode == "gather" || p.Mode == "ferry") {
		var names []string
		for i, stop := range p.Stops[1:] {
			if t.mask&(1<<i) != 0 {
				names = append(names, stop.Name)
			}
		}
		if len(names) > 0 {
			row.Description += "  •  " + strings.Join(names, ", ")
		}
	}
	frame.Quests = append([]journalEntry{row}, frame.Quests...)
}
