package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const trailCancelFlag = 1 << 4

type trailHunt struct {
	Hero, Site, Quarry string
	Opened             bool
}

type trailRules struct {
	Range                                                                    int
	Offer, Mark, Hint, Cancel, Closed, Opened, Retry, Crowded, Near, Success string
	Focus                                                                    []string
}

func (l *stagLesson) checkTrails(f *fieldSession) error {
	if l == nil {
		return fmt.Errorf("missing hunter trail lesson")
	}
	h := l.Hunt
	if h.Range < 1 || float64(h.Range) > basicReach(striker, false, false) || len(h.Focus) != 4 || slices.Contains(h.Focus, "") || slices.Contains([]string{h.Offer, h.Mark, h.Hint, h.Cancel, h.Closed, h.Opened, h.Retry, h.Crowded, h.Near, h.Success}, "") {
		return fmt.Errorf("incomplete hunter trail instructions")
	}
	seen := map[string]bool{}
	for _, p := range l.Posts {
		if len(p.Quarry) > 4 || seen[p.Site] {
			return fmt.Errorf("invalid hunter stake %s", p.Site)
		}
		seen[p.Site] = true
		for _, id := range p.Quarry {
			e := f.foe(id)
			if e == nil || seen[id] || f.economy.Drops.CookingCuts[e.Kind].Item == "" {
				return fmt.Errorf("invalid hunter quarry %s", id)
			}
			seen[id] = true
		}
	}
	return nil
}

func (l *stagLesson) trailText(line string) string {
	return strings.ReplaceAll(line, "{range}", strconv.Itoa(l.Hunt.Range))
}

func trailClaim(hero, site string) string { return "clean_hunt:" + hero + ":" + site }

func (l *stagLesson) trailOffer(f *fieldSession, q questDef, s utilityStop, quarry []string) utilityStop {
	hero := f.Lineup[f.Leader]
	s.Choices = slices.Clone(s.Choices)
	s.Revision = f.Marks[q.Event+":turn"] * (trailCancelFlag << 1)
	if f.Marks[trailClaim(hero, s.Site)] > 0 {
		s.Question = l.Hunt.Closed
	} else {
		from := f.place(s.Site)
		for i, id := range quarry {
			e := f.foe(id)
			if e == nil || e.Chasing || e.HP != e.MaxHP || f.Hunting[id] > 0 {
				continue
			}
			s.Revision += 1 << i
			cut := f.material(f.economy.Drops.CookingCuts[e.Kind].Item)
			label := strings.NewReplacer("{name}", e.Name, "{direction}", compassDirection(from.point, e.point), "{cut}", cut.Name).Replace(l.Hunt.Mark)
			s.Choices = append(s.Choices, label)
		}
		if len(s.Choices) > 1 {
			s.Question = l.trailText(l.Hunt.Offer)
		}
	}
	if f.TrailHunt != nil && f.TrailHunt.Hero == hero {
		s.Revision += trailCancelFlag
		s.Choices = append(s.Choices, l.Hunt.Cancel)
	}
	return s
}

func (l *stagLesson) chooseTrail(f *fieldSession, q questDef, s utilityStop, choice int) {
	hero := f.Lineup[f.Leader]
	f.questItem(q.Event+":turn", 1)
	f.detourHost = ""
	if f.TrailHunt != nil && f.TrailHunt.Hero == hero && choice == len(s.Choices)-1 {
		f.TrailHunt = nil
		f.Progress.Message = l.Hunt.Cancel
		return
	}
	for _, post := range l.Posts {
		if post.Site != s.Site {
			continue
		}
		for i, id := range post.Quarry {
			if s.Revision&(1<<i) == 0 {
				continue
			}
			choice--
			if choice != 0 {
				continue
			}
			e := f.foe(id)
			if e == nil {
				return
			}
			f.TrailHunt = &trailHunt{Hero: hero, Site: s.Site, Quarry: id}
			f.Progress.Message = strings.NewReplacer("{name}", e.Name, "{direction}", compassDirection(f.anchor(), e.point), "{distance}", strconv.Itoa(int(math.Round(f.anchor().dist(e.point))))).Replace(l.trailText(l.Hunt.Hint))
			return
		}
	}
}

func (f *fieldSession) trailHunter() (*stagLesson, int) {
	h := f.TrailHunt
	if h == nil {
		return nil, -1
	}
	u := f.classUtilities[f.rules.Tracking.Hunter]
	i := slices.Index(f.Lineup[:f.Progress.Size], h.Hero)
	if i < 0 || f.Progress.HP[i] <= 0 || f.hero(h.Hero).ClassID != u.Class || u.trail == nil || !f.done(u.Quest.ID+"_"+h.Hero) || f.Marks[trailClaim(h.Hero, h.Site)] > 0 || f.Hunting[h.Quarry] > 0 {
		return nil, -1
	}
	for _, p := range u.trail.Posts {
		if p.Site == h.Site && slices.Contains(p.Quarry, h.Quarry) {
			return u.trail, i
		}
	}
	return nil, -1
}

func (f *fieldSession) trailCredit(e *foeState, assists []string) *focusQuest {
	h := f.TrailHunt
	if h == nil || e.ID != h.Quarry {
		return nil
	}
	l, i := f.trailHunter()
	if l == nil {
		return nil
	}
	n, count := 0, 0
	switch {
	case len(assists) > 0 || !f.isolatedLessonFoe(e):
		n = 2
	case h.Opened:
		n, count = 3, 1
	case e.dist(f.Members[i]) < float64(l.Hunt.Range):
		n = 1
	}
	return &focusQuest{l.trailText(l.Hunt.Focus[n]), count, 2}
}

func (f *fieldSession) loseTrail(message string) string {
	f.TrailHunt = nil
	f.dirty = true
	if message != "" {
		f.Progress.Message = message
	}
	return message
}

func (f *fieldSession) checkTrail() {
	h := f.TrailHunt
	if h == nil {
		return
	}
	l, _ := f.trailHunter()
	if l == nil {
		f.loseTrail("")
		return
	}
	e := f.foe(h.Quarry)
	switch {
	case e == nil || h.Opened && (!e.Chasing || e.HP == e.MaxHP):
		f.loseTrail(l.Hunt.Retry)
	case e.Chasing && !f.isolatedLessonFoe(e):
		f.loseTrail(l.Hunt.Crowded)
	}
}

func (f *fieldSession) trailStrike(e *foeState, actor int, direct bool) string {
	h := f.TrailHunt
	if h == nil {
		return ""
	}
	if h.Quarry != e.ID {
		f.checkTrail()
		return ""
	}
	l, i := f.trailHunter()
	switch {
	case l == nil:
		return f.loseTrail("")
	case !f.isolatedLessonFoe(e):
		return f.loseTrail(l.Hunt.Crowded)
	case h.Opened:
		return ""
	case !direct || e.HP != e.MaxHP || actor != i && (i != f.Leader || f.Target != e.ID || e.dist(f.Members[i]) > f.attackReach(i) || !f.mesh.clear(f.Members[i], e.point)):
		return f.loseTrail(l.Hunt.Retry)
	case e.dist(f.Members[i]) < float64(l.Hunt.Range):
		return f.loseTrail(l.trailText(l.Hunt.Near))
	}
	h.Opened = true
	f.dirty = true
	f.Progress.Message = l.Hunt.Opened
	return ""
}

func (f *fieldSession) trailLoot(e *foeState, p *lootPile) string {
	h := f.TrailHunt
	if h == nil || h.Quarry != e.ID || !h.Opened {
		return ""
	}
	l, _ := f.trailHunter()
	if l == nil {
		return f.loseTrail("")
	}
	cut := f.lootMaterial(f.economy.Drops.CookingCuts[e.Kind].Item, 1)
	index := slices.IndexFunc(p.Items, func(m fieldItem) bool {
		return m.ID == cut.ID && m.Source == "" && m.Delivery == ""
	})
	if index >= 0 {
		p.Items[index].Quantity = max(1, p.Items[index].Quantity) + 1
	} else {
		p.Items = append(p.Items, cut)
	}
	f.questItem(trailClaim(h.Hero, h.Site), 1)
	f.TrailHunt = nil
	return strings.ReplaceAll(l.Hunt.Success, "{cut}", cut.Name)
}
