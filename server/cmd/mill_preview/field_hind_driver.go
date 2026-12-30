package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	driverEnd  = "hind_wain"
	driverCase = hindPrefix + "satchel"
	driverWain = hindPrefix + "wain"
	driverFate = "driver:fate"
	driverHome = 1
	driverStay = 2
)

type lostDriver struct {
	Jobs                                                                                      []driverJob
	Slot, Letter, Opener, Reset, Leave, Blocked, Send, Home, Stay, Service, Swap, Paid, Short string
	Letters                                                                                   map[string]string
	Fee                                                                                       int
}
type driverJob struct {
	Quest questDef
	Steps []driverStep
}
type driverStep struct {
	riverStep
	Enemy, Danger string
}

func (d *lostDriver) init() error {
	if len(d.Jobs) != 2 || d.Fee < 1 || slices.Contains([]string{d.Letter, d.Opener, d.Reset, d.Leave, d.Blocked, d.Send, d.Home, d.Stay, d.Service, d.Swap, d.Paid, d.Short}, "") {
		return fmt.Errorf("invalid driver terms")
	}
	prev := "winter_oar"
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != [2]string{"hind_seal", driverEnd}[i] || q.Level != 4+i || len(j.Steps) != 2+2*i || q.XP <= 0 || q.Gold <= 0 || slices.Contains([]string{q.Description, q.ReturnNote, q.Benefit, q.ReadyLine, q.Name}, "") {
			return fmt.Errorf("invalid driver's bill %d", i)
		}
		q.After, q.Event, q.Goal, q.NPC = prev, "driver:"+q.ID, len(j.Steps), "hind_counter"
		prev = q.ID
	}
	return nil
}

func (f *fieldSession) checkDriver() error {
	d := &f.secondToll.hind.Driver
	for _, h := range f.heroes {
		if d.Letters[h.ID] == "" {
			return fmt.Errorf("missing letter for %s", h.ID)
		}
	}
	for i, j := range d.Jobs {
		for n, s := range j.Steps {
			site := f.place(s.Site)
			if site.Kind != "toll" || !strings.HasPrefix(s.Site, hindPrefix) || s.Line == "" || s.Task == "" || len(s.Choices) != [][]int{{1, 0}, {2, 2, 2, 2}}[i][n] || s.Correct < 0 || s.Correct >= max(1, len(s.Choices)) || (s.Site == driverCase) != (i == 0 && n == 1) || (s.Site == driverWain) != (i == 1 && n >= 2) {
				return fmt.Errorf("invalid recovery stop %s", s.Site)
			}
			if s.Enemy != "" && (s.Danger == "" || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == s.Enemy && p.dist(site.point) < 8 })) {
				return fmt.Errorf("missing driver guard %s", s.Enemy)
			}
		}
	}
	return f.registerSaltFitting(d.Jobs[1].Quest, d.Slot, "shoulders")
}

func (f *fieldSession) driverOrigin() storyDef {
	if f.Founder != "" {
		return f.story(f.Founder)
	}
	return f.story(f.heroes[0].ID)
}

func (f *fieldSession) driverBook(book []questDef) []questDef {
	d := &f.secondToll.hind.Driver
	for i, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		home := f.driverOrigin()
		if i == 0 {
			q.Description = fmt.Sprintf(q.Description, home.Workshop.Merchant)
		} else {
			if f.Marks[driverFate] != driverStay {
				q.Keepsake, q.Quality = nil, 0
			}
			switch f.Marks[driverFate] {
			case driverHome:
				q.ReadyLine = fmt.Sprintf(d.Home, home.Workshop.Merchant, f.material(home.Heritage.Reward).Name, f.material(home.Detour.Item).Name)
			case driverStay:
				q.ReadyLine = d.Stay
			}
			q.Coda = q.ReadyLine
		}
		if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			s := j.Steps[n]
			q.To, q.Objective = s.Site, s.Task
			if s.Enemy != "" && f.saltGuardAlive(s.Enemy) {
				q.Objective = s.Danger
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) driverStation(site string) (questDef, int, driverStep) {
	for _, j := range f.secondToll.hind.Driver.Jobs {
		q := j.Quest
		if f.done(q.ID) || !f.done(q.After) || f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		n := f.progress(q)
		if n < q.Goal && j.Steps[n].Site == site {
			if active, _, _ := f.hindActivity(site); active.ID != "" && f.Pinned != q.ID {
				return questDef{}, 0, driverStep{}
			}
			return q, n, j.Steps[n]
		}
	}
	return questDef{}, 0, driverStep{}
}

func (f *fieldSession) caseValues(h heritageHouse) (v [3]int) {
	for i := range v {
		v[i] = f.Marks[fmt.Sprintf("driver:clasp:%d", i)]
		if h.Mode == "links" {
			v[i] ^= h.Pattern[i]
		}
	}
	return v
}

func (f *fieldSession) driverCard(site fieldSite, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.hind.Driver
	if site.ID == driverWain && f.done(driverEnd) && f.Marks[driverFate] == driverHome {
		home := f.driverOrigin()
		c.Quest, c.Question = home.Workshop.Name, home.Workshop.Merchant
		c.Clue = fmt.Sprintf(d.Service, home.Workshop.Merchant)
		for i := range 2 {
			src, dst, fee := f.driverTrade(home, i)
			label := fmt.Sprintf(d.Swap, f.material(src).Name, f.material(dst).Name)
			add(fmt.Sprintf("driver:swap:%d:%d:%d", i, f.Gold, f.count(src)), fmt.Sprintf("%s · %dg", label, fee))
		}
		return true
	}
	q, n, s := f.driverStation(site.ID)
	if q.ID == "" {
		return false
	}
	home := f.driverOrigin()
	h := home.Heritage
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	switch {
	case s.Enemy != "" && f.saltGuardAlive(s.Enemy):
		c.Clue = s.Danger
		add("driver:leave", d.Blocked)
		return true
	case site.ID == driverCase:
		v := f.caseValues(h)
		c.Question = h.Name
		c.Clue = fmt.Sprintf(d.Opener, home.Workshop.Merchant, h.Hint)
		for i, label := range h.Controls {
			add(fmt.Sprintf("driver:key:%d:%d%d%d", i, v[0], v[1], v[2]), fmt.Sprintf("%s · %d", label, v[i]))
		}
		add("driver:leave", d.Leave)
		return true
	case n == 0 && q.ID != driverEnd:
		c.Clue = fmt.Sprintf(d.Letter, home.Workshop.Merchant, d.Letters[home.ID])
	case n == 3:
		c.Clue = fmt.Sprintf(d.Send, home.Workshop.Merchant, f.material(h.Reward).Name, f.material(home.Detour.Item).Name)
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("driver:%s:%d:%d", q.ID, n, i), label)
	}
	return true
}

func (f *fieldSession) driverTrade(home storyDef, i int) (string, string, int) {
	a, b := home.Heritage.Reward, home.Detour.Item
	if i == 1 {
		a, b = b, a
	}
	return a, b, f.secondToll.hind.Driver.Fee + max(0, f.material(b).Value-f.material(a).Value)
}

func (f *fieldSession) driverReply(site, verb string) {
	f.detourHost = ""
	if !f.near(f.place(site)) || f.departed() || f.inBattle() || verb == "driver:leave" {
		return
	}
	d := &f.secondToll.hind.Driver
	home := f.driverOrigin()
	if site == driverWain && f.done(driverEnd) && f.Marks[driverFate] == driverHome {
		for i := range 2 {
			src, dst, fee := f.driverTrade(home, i)
			if verb != fmt.Sprintf("driver:swap:%d:%d:%d", i, f.Gold, f.count(src)) {
				continue
			}
			if f.Gold < fee {
				f.Progress.Message = f.secondToll.pier.Empty
				return
			}
			if f.count(src) <= f.ingredientClaims().needed(src) || !f.take(src, 1) {
				f.Progress.Message = f.material(src).Name + " · " + f.secondToll.hind.Driver.Short
				return
			}
			f.Gold -= fee
			f.give(dst, 1)
			f.Progress.Message = fmt.Sprintf(d.Paid, f.material(dst).Name, f.material(src).Name, fee)
		}
		return
	}
	q, n, s := f.driverStation(site)
	if q.ID == "" || s.Enemy != "" && f.saltGuardAlive(s.Enemy) {
		return
	}
	if site == driverCase {
		h := home.Heritage
		v := f.caseValues(h)
		index := -1
		for i := range 3 {
			if verb == fmt.Sprintf("driver:key:%d:%d%d%d", i, v[0], v[1], v[2]) {
				index = i
			}
		}
		if index < 0 {
			return
		}
		next, done, reset := h.turnControl(v, index)
		for i, k := range next {
			if h.Mode == "links" {
				k ^= h.Pattern[i]
			}
			f.Marks[fmt.Sprintf("driver:clasp:%d", i)] = k
		}
		f.dirty = true
		if !done {
			f.detourHost = site
			if reset {
				f.Progress.Message = d.Reset
			}
			return
		}
	} else {
		i := -1
		for j := range s.Choices {
			if verb == fmt.Sprintf("driver:%s:%d:%d", q.ID, n, j) {
				i = j
			}
		}
		if i < 0 {
			return
		}
		if n == 3 {
			f.Marks[driverFate] = i + 1
		} else if i != s.Correct {
			f.Progress.Message = s.Retry
			return
		}
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	for _, j := range d.Jobs {
		if j.Quest.ID == q.ID && n+1 < q.Goal {
			f.Progress.Message = j.Steps[n+1].Task
		}
	}
}
