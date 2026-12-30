package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	pressHound  = "sound_bailiff"
	pressScribe = "sound_scribe"
	pressRoute  = "sound:press_route"
	pressMeal   = "sound:press_meal"
)

type pressWatch struct {
	Bait   huntBait
	Charge storyStrike
	Slot   string
	Relief struct {
		Food, Take, Thanks string
		Portions           int
	}
	Quest         questDef
	Fork          riverStep
	Routes        []pressPassage
	Blocked, Read string
	Hound, Scribe []fieldPhase
}

type pressPassage struct {
	Steps                   []riverStep
	Ending, Posted, Benefit string
}

func (f *fieldSession) checkPress() error {
	d := &f.secondToll.sound.Press
	q := d.Quest
	if err := d.Bait.check(f, true); err != nil {
		return err
	}
	if q.ID != "salt_press" || q.Level != 14 || q.XP <= 0 || q.Gold < 0 || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.Benefit == "" || f.place(q.NPC).Kind != "npc" || len(d.Routes) != 2 || len(d.Fork.Choices) != 2 || d.Read == "" || d.Blocked == "" {
		return fmt.Errorf("missing press watch")
	}
	if r := d.Relief; r.Portions <= 0 || r.Take == "" || r.Thanks == "" || f.material(r.Food).Use != "Eat" {
		return fmt.Errorf("invalid relief kitchen")
	}
	slots := f.economy.Drops.QuestSlots
	if d.Slot == "" || slots[q.ID] != "" && slots[q.ID] != d.Slot || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || q.Keepsake == nil || q.Keepsake.Name == "" || q.Keepsake.Icon == "" || len(q.Keepsake.Affixes) != 2 || q.Keepsake.Affixes[0] == q.Keepsake.Affixes[1] {
		return fmt.Errorf("invalid press sash")
	}
	for _, name := range q.Keepsake.Affixes {
		if !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name }) {
			return fmt.Errorf("invalid press sash affix %q", name)
		}
	}
	slots[q.ID] = d.Slot
	for i, route := range d.Routes {
		if len(route.Steps) != 2 || route.Ending == "" || route.Posted == "" || route.Benefit == "" {
			return fmt.Errorf("missing press outcome %d", i)
		}
		for _, s := range append(slices.Clip(route.Steps), d.Fork) {
			if !strings.HasPrefix(s.Site, soundPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid press instruction %s", s.Site)
			}
		}
	}
	s := &d.Charge
	if s.Name == "" || s.Warning == "" || s.Reach < foeMeleeReach || s.Reach > pursuitRange || s.Travel <= 0 || s.Windup <= s.Travel || s.Radius <= 0 || s.Recovery <= 0 || s.CrowdPower <= 0 || s.CrowdPower > f.rules.Tempest.Overlap || s.Impact < 0 {
		return fmt.Errorf("invalid press charge")
	}
	group := ""
	for i, id := range []string{pressScribe, pressHound} {
		phases := d.Scribe
		if i == 1 {
			phases = d.Hound
		}
		if len(phases) != 1 || phases[0].Threshold != 100 || phases[0].Frequency <= 0 || phases[0].Windup <= 0 || phases[0].Interval <= 0 || phases[0].Radius <= 0 || phases[0].Levy.Warning == "" || phases[0].Name == "" || phases[0].Name == s.Name {
			return fmt.Errorf("missing press attack %s", id)
		}
		n := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if n < 0 {
			return fmt.Errorf("missing press patrol %s", id)
		}
		p := f.world.Patrols[n]
		if p.Level != 13+i || p.Group == "" || i > 0 && group != p.Group {
			return fmt.Errorf("unlinked press patrol %s", id)
		}
		group = p.Group
	}
	return nil
}

func (f *fieldSession) pressCharge(scribe *foeState) {
	hound := f.foe(pressHound)
	if hound == nil || !hound.Chasing || hound.Remaining > 0 || hound.Stun > 0 || hound.Bind > 0 || f.tauntLeft(hound) > 0 {
		return
	}
	target, threats := -1, 0
	for i := range f.Progress.Size {
		if f.Progress.HP[i] <= 0 || scribe.Threat[i] <= 0 {
			continue
		}
		threats++
		if target < 0 || scribe.Threat[i] > scribe.Threat[target] {
			target = i
		}
	}
	if threats < 2 {
		return
	}
	mark := f.Members[target]
	s := &f.secondToll.sound.Press.Charge
	if hound.dist(mark) <= s.Reach && f.mesh.clear(hound.point, mark) {
		f.markCast(hound, s.Name, s.Windup, s.Radius, mark)
	}
}

func (f *fieldSession) pressStep(n int) riverStep {
	d := &f.secondToll.sound.Press
	if n == 0 {
		return d.Fork
	}
	return d.Routes[f.pressIndex()].Steps[n-1]
}

func (f *fieldSession) pressIndex() int {
	if f.Marks[pressRoute] == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) pressBook(book []questDef) []questDef {
	d := &f.secondToll.sound.Press
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	if f.pressIndex() == 0 || f.done(q.ID) && f.PaidQuests[q.ID].GearID == "" {
		q.Keepsake, q.Quality = nil, 0
	}
	route := d.Routes[f.pressIndex()]
	if f.progress(q) > 0 {
		q.Benefit = route.Benefit
	}
	q.ReadyLine = route.Ending
	if !f.done(q.ID) {
		q.ReadyLine += " " + f.secondToll.sound.Port.Lead
	}
	if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		s := f.pressStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) pressCard(site fieldSite, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.sound.Press
	q := d.Quest
	if f.done(q.ID) && site.ID == d.Fork.Site {
		c.Quest, c.Question, c.Clue = q.Name, site.Name, d.Routes[f.pressIndex()].Posted
		if f.pressIndex() == 0 && f.Marks[pressMeal] == 0 {
			add("press:meal", d.Relief.Take)
		}
		add("press:read", d.Read)
		return true
	}
	n := f.progress(q)
	if f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || n >= q.Goal {
		return false
	}
	s := f.pressStep(n)
	if n == 1 && site.ID == d.Fork.Site {
		s = d.Fork
	}
	if site.ID != s.Site {
		return false
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if site.ID == d.Routes[1].Steps[0].Site && !f.pressClear() {
		c.Clue = d.Blocked
		add("press:read", d.Read)
		return true
	}
	if f.Marks["retry:"+s.Site] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("press:%d:%d", n, k), label)
	}
	if site.ID == d.Fork.Site {
		c.Hunt = true
		if f.coveBaitReady() {
			add("press:"+coveBait, f.secondToll.sound.Cove.Bait)
		}
		d.Bait.options(f, pressHound, func(id, name string) { add("press:"+id, name) })
	}
	return true
}

func (f *fieldSession) pressClear() bool {
	for i := range f.Foes {
		e := &f.Foes[i]
		if (e.ID == pressHound || e.ID == pressScribe) && e.HP > 0 {
			return false
		}
	}
	return true
}

func (f *fieldSession) pressReply(site, verb string) {
	if verb == "press:read" {
		return
	}
	d := &f.secondToll.sound.Press
	q := d.Quest
	if f.done(q.ID) {
		if verb == "press:meal" && site == d.Fork.Site && f.pressIndex() == 0 && f.Marks[pressMeal] == 0 {
			f.questItem(pressMeal, 1)
			f.give(d.Relief.Food, d.Relief.Portions)
			f.Progress.Message = d.Relief.Thanks
		}
		return
	}
	if verb == "press:meal" {
		return
	}
	n := f.progress(q)
	if mode := strings.TrimPrefix(verb, "press:"); mode == baitPack || mode == baitBuy || mode == coveBait {
		if d.Bait.arm(f, pressHound, mode) {
			f.Marks[pressRoute] = 2
			if n == 0 {
				f.questItem(q.Event, 1)
			}
		}
		return
	}
	choice := 0
	if strings.HasSuffix(verb, ":1") {
		choice = 1
	}
	if site == d.Fork.Site {
		f.Marks[pressRoute] = choice + 1
		f.dirty = true
		if n == 1 {
			f.Progress.Message = f.pressStep(n).Task
			return
		}
	} else if s := f.pressStep(n); s.Correct != choice {
		f.questItem("retry:"+site, 1)
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.pressStep(n + 1).Task
	}
}
