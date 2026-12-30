package main

import (
	"maps"
	"slices"
	"strings"
)

type capSources struct {
	Main, Optional, Combat, Craft, Other int
}

type capAudit struct {
	jobs            map[string]questDef
	main            map[string]bool
	receipts        map[string]questPayout
	start, xp, wins int
	departure       float64
	crossed         string
	through, after  capSources
	late            []string
}

func auditCap(p *pilgrimage, finale string) {
	f := p.f
	a := &capAudit{jobs: make(map[string]questDef), main: make(map[string]bool), receipts: maps.Clone(f.PaidQuests), start: f.Progress.XP, xp: f.Progress.XP, wins: f.Progress.Wins, departure: f.Elapsed}
	d := &f.secondToll.coal
	for _, jobs := range [][]coalJob{d.Jobs, d.Meadow.Jobs, d.Sounding.Jobs, d.Choir.Jobs, f.secondToll.shoals.Jobs} {
		for _, j := range jobs {
			a.jobs[j.Quest.ID] = j.Quest
		}
	}
	for _, j := range d.Yard.Jobs {
		a.jobs[j.Quest.ID] = j.Quest
	}
	for id := finale; id != "" && !f.done(id); id = a.jobs[id].After {
		if a.main[id] || a.jobs[id].ID == "" {
			p.t.Fatal("broken cap route", id)
		}
		a.main[id] = true
	}
	p.budget.audit = a
	p.t.Cleanup(func() {
		if !p.t.Failed() {
			a.verify(p)
		}
	})
}

func (a *capAudit) observe(c *campaign, action string) {
	f := c.f
	delta := f.Progress.XP - a.xp
	if delta == 0 && len(f.PaidQuests) == len(a.receipts) && a.wins == f.Progress.Wins {
		return
	}
	segment := &a.through
	if a.crossed != "" {
		segment = &a.after
	}
	cause := action
	if len(f.PaidQuests) != len(a.receipts) {
		for id, r := range f.PaidQuests {
			if _, ok := a.receipts[id]; ok {
				continue
			}
			q, ok := a.jobs[id]
			if id == "shoal_snag" && f.Marks[suretyTrail] == suretyBook {
				q.Gold += f.secondToll.shoals.Surety.Bonus
			}
			if !ok || q.XP != r.XP+f.roadCredit(id) || q.Gold != r.Gold || f.questQuality(q) > 0 && r.GearID == "" {
				c.t.Fatal("unexpected cap receipt", id, r, q.XP, q.Gold)
			}
			a.receipts[id] = r
			cause = id
			if a.main[id] {
				segment.Main += r.XP
			} else {
				segment.Optional += r.XP
			}
			if a.crossed != "" {
				a.late = append(a.late, id)
			}
			delta -= r.XP
		}
	}
	if delta < 0 {
		c.t.Fatal("missing company XP", cause, delta)
	}
	switch {
	case f.Progress.Wins > a.wins:
		segment.Combat += delta
		cause = "combat"
	case strings.HasPrefix(action, "make:"):
		segment.Craft += delta
	default:
		segment.Other += delta
	}
	a.xp, a.wins = f.Progress.XP, f.Progress.Wins
	if a.crossed == "" && f.level() == 20 {
		a.crossed = cause
		var pending, slots []string
		for id := range a.main {
			if !f.done(id) {
				pending = append(pending, id)
			}
		}
		for _, g := range f.Equipment {
			if g.Equipped && slices.Contains(f.Lineup[:f.Progress.Size], g.OwnerID) {
				slots = append(slots, g.OwnerID+"/"+g.Slot)
			}
		}
		slices.Sort(pending)
		slices.Sort(slots)
		c.t.Logf("CAP %s at %.1fs XP=%d margin=%+d remaining=%v equipped=%v", cause, f.Elapsed-a.departure, a.xp, a.xp+f.XPCredit-f.rules.Levels[19], pending, slots)
	}
}

func (a *capAudit) verify(p *pilgrimage) {
	f := p.f
	if a.crossed == "" || !maps.Equal(a.receipts, f.PaidQuests) || a.xp != f.Progress.XP {
		p.t.Fatal("cap progress or receipts changed on reload")
	}
	for id := range a.main {
		if !f.done(id) {
			p.t.Fatal("missing route milestone", id)
		}
	}
	total := 0
	for _, b := range []capSources{a.through, a.after} {
		total += b.Main + b.Optional + b.Combat + b.Craft + b.Other
	}
	if total != a.xp-a.start {
		p.t.Fatal("cap breakdown", total, a.xp-a.start)
	}
	p.t.Logf("CAP earned=%d through=%+v after=%+v late=%v", total, a.through, a.after, a.late)
	for _, id := range a.late {
		r := a.receipts[id]
		if r.GearID == "" {
			continue
		}
		w := p.wear.items[r.GearID]
		if w == nil || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool { return g.ID == r.GearID }) {
			p.t.Fatal("missing post-cap equipment", id, r)
		}
		p.t.Logf("CAP reward %s %s %s worn=%.1fs carried=%.1fs", id, r.GearHeroID, w.name, w.worn, w.carried)
	}
}
