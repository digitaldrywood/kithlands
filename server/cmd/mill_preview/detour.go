package main

import (
	"fmt"
	"math/bits"
	"strings"
)

type detourView struct {
	Cargo       string `json:"cargo,omitempty"`
	Speaker     string `json:"speaker"`
	Host        string `json:"host"`
	Status      string `json:"status"`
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
	if p.Mode == "survey" {
		t.goal = 2
	} else if p.Mode == "order" {
		t.goal = len(p.Sequence)
	}
	if !t.active {
		return t
	}
	t.count = bits.OnesCount(uint(t.mask))
	switch p.Mode {
	case "order":
		t.count = f.Marks["order:"+key]
		if t.count >= 0 && t.count < t.goal {
			t.next = p.Sequence[t.count]
		}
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
	if site.ID == stopID(id, 0) {
		o.Label = "Talk to " + d.Detour.Host
		return o, true
	}
	if t.done || !t.active || t.ready || d.Detour.Mode == "ferry" && !t.load {
		return o, false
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
	if n == 0 {
		f.detourHost = d.ID
		f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
		return
	}
	f.dirty = true
	line := p.Stops[n].Line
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
	f.Progress.Message = line
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: site.ID})
}

func (f *fieldSession) detourFrame(d storyDef, frame *fieldFrame) {
	t := f.trail(d)
	p := d.Detour
	aim := p.Stops[t.next]
	dest := stopID(d.ID, t.next)
	frame.Detour = &detourView{Speaker: p.Host, Host: stopID(d.ID, 0), Status: t.status(), Destination: dest, Lit: t.mask, Complete: t.done}
	if p.Mode == "ferry" && t.active && t.load && !t.done && !t.ready {
		frame.Detour.Cargo = d.ID
	}
	row := journalEntry{ID: detourID(d.ID), Name: p.Name, Description: p.Hook, Objective: aim.Name, Progress: fmt.Sprintf("%d / %d", t.count, t.goal), Reward: f.detourReward(p), Done: t.done}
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

func (t trailState) status() string {
	switch {
	case t.done:
		return "done"
	case t.ready:
		return "ready"
	case t.active:
		return "active"
	default:
		return "offer"
	}
}

func (f *fieldSession) detourReward(p *detourPlan) string {
	return fmt.Sprintf("%d gold • %s ×2", p.Gold, f.material(p.Item).Name)
}

func (f *fieldSession) detourCard() *councilCard {
	id := f.detourHost
	if id == "" || id != f.errandID() || f.inBattle() || !f.near(f.place(stopID(id, 0))) {
		return nil
	}
	d := f.story(id)
	p := d.Detour
	t := f.trail(d)
	c := &councilCard{Quest: p.Name, Name: p.Host, HeroID: id, Clue: p.Hook, Question: p.Help, Response: fmt.Sprintf("%d / %d", t.count, t.goal), Reward: f.detourReward(p), Solved: t.done, Replies: []answer{}}
	reply := func(action, label string) {
		c.Replies = append(c.Replies, answer{ID: "detour:" + id + ":" + action, Label: label})
	}
	switch t.status() {
	case "done":
		c.Clue = p.Finish
		c.Question = ""
		c.Response = "Quest complete • Reward collected"
	case "offer":
		reply("accept", "Accept quest")
	case "ready":
		c.Clue = p.Ready
		c.Question = ""
		c.Response += " • Ready to turn in"
		reply("complete", "Complete quest")
	case "active":
		c.Clue = p.Active
		if t.next == 0 {
			c.Response += " • Pick up another load"
			reply("refill", "Pick up another load")
		} else {
			if t.load {
				c.Response += " • " + p.Carry
			}
			reply("follow", "Go to "+p.Stops[t.next].Name)
		}
	}
	return c
}

func (f *fieldSession) detourReply(c *councilCard, action string) {
	if len(c.Replies) != 1 || action != "reply:"+c.Replies[0].ID {
		return
	}
	d := f.story(c.HeroID)
	key := detourID(d.ID)
	p := d.Detour
	switch action {
	case "reply:detour:" + d.ID + ":follow":
		f.detourHost = ""
		f.interrupted = ""
		f.engaging = ""
		f.useSite(stopID(d.ID, f.trail(d).next))
		return
	case "reply:detour:" + d.ID + ":complete":
		f.questItem("done:"+key, 1)
		f.Gold += p.Gold
		f.give(p.Item, 2)
		delete(f.Marks, "track:"+key)
		f.receipt(p.Name, 0, p.Gold, f.material(p.Item).Name+" ×2")
		f.Progress.Message = p.Finish + " • +" + c.Reward
	case "reply:detour:" + d.ID + ":accept", "reply:detour:" + d.ID + ":refill":
		if !f.trail(d).active {
			f.questItem(key, 1)
			if p.Mode == "links" {
				f.Marks["lit:"+key] = 2
			}
			f.Marks["track:"+key] = 1
		}
		if p.Mode == "ferry" {
			f.Marks["load:"+key] = 1
		}
		f.Progress.Message = p.Stops[0].Line + " " + p.Help
		f.dirty = true
	}
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: stopID(d.ID, 0)})
}
