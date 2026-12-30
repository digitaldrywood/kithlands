package main

import (
	"fmt"
	"slices"
	"strings"
)

type ribbonOrder struct {
	Stores hayloftStores
	Clinic hayloftRounds
	Sites  []fieldSite
	Vendor string
	reliefOrder
	Cloth, Honey, Source, Cast, Missing, Offer, Start, Cover, Fetch, Pack, Quick, Safe, Wait, Walk, Left, Shelter, Finish string
}

func (f *fieldSession) checkRibbonAid() error {
	l := &f.studiesB.aid
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	if len(l.Extra) != 2 || len(l.Sites) != 3 || f.place(l.Vendor).Kind != "merchant" || r.Needs[l.Cloth] != 1 || r.Needs[l.Honey] != 1 || f.economy.Nodes[l.Source].Item != l.Honey || f.seed(l.Fruit).Yield < 2 || f.material(r.Output).Use != "Bandage" || f.rules.Supplies[r.Output].Seconds != 6 {
		return fmt.Errorf("invalid field dressing")
	}
	if slices.Contains([]string{l.Job, l.Cast, l.Missing, l.Offer, l.Start, l.Cover, l.Fetch, l.Pack, l.Quick, l.Safe, l.Wait, l.Walk, l.Left, l.Shelter, l.Finish}, "") {
		return fmt.Errorf("missing field dressing instructions")
	}
	return f.checkHayloft()
}
func (f *fieldSession) ribbonClaims(add func(string, questDef, string, int)) {
	l := &f.studiesB.aid
	if l.Quest.Level > len(f.rules.Levels) {
		return
	}
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 0 {
			add(l.pattern.Output, q, "", 1)
		}
	}
}
func (f *fieldSession) appendRibbonAid(book []questDef) []questDef {
	l := &f.studiesB.aid
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case f.Marks[q.Event] == 1:
		patient := f.place(l.Post)
		q.To, q.Objective = l.Extra[1], l.Walk
		if patient.dist(f.anchor()) > f.patientGap(q) {
			q.To, q.Objective = l.Post, l.Left
		}
	case f.needsRank(&l.reliefOrder):
		f.reliefLead(&l.reliefOrder, &q)
	case f.Marks["sling:"+q.ID] == 1:
		q.To, q.Objective = l.Extra[0], l.Fetch
	case f.count(l.pattern.Output) > 0:
		q.To, q.Objective = l.Post, l.Start
	case f.count(l.Honey) == 0:
		q.To, q.Objective = l.Source, l.Missing
	case f.count(l.Cloth) == 0:
		q.To, q.Objective = l.Vendor, l.Missing
	default:
		q.lessonRecipe = l.Recipe
	}
	return append(book, q)
}
func (f *fieldSession) ribbonCard() *councilCard {
	l := &f.studiesB.aid
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	s := f.place(f.detourHost)
	if s.ID == l.Extra[1] {
		if rounds, patient, active := f.hayloftPatient(); active {
			return f.hayloftCard(rounds, patient)
		}
		if !ok && f.near(s) && f.rueOpen() {
			return f.rueCard()
		}
	}
	if !ok || !l.owns(s.ID) || !f.near(s) {
		return nil
	}
	c := &councilCard{Name: s.Name, Quest: q.Name, HeroID: f.Lineup[f.Leader]}
	add := func(id, label string) { c.Replies = append(c.Replies, answer{ID: q.Event + ":" + id, Label: label}) }
	sling := f.Marks["sling:"+q.ID]
	switch {
	case f.Marks[q.Event] == 1:
		c.Clue = l.Walk
		at := f.place(l.Post)
		if at.dist(f.anchor()) > f.patientGap(q) {
			c.Clue = l.Left
		}
		if s.ID == l.Extra[1] && at.dist(s.point) < 1.5 {
			c.Clue = l.Shelter
			add("bed", l.Finish)
		}
	case f.needsRank(&l.reliefOrder):
		if s.ID == l.Post {
			f.reliefCard(&l.reliefOrder, q, c)
		} else {
			c.Clue = l.Training
		}
	case s.ID == l.Extra[0] && sling < 2:
		c.Clue = l.Fetch
		add("canvas", l.Pack)
	case s.ID != l.Post:
		c.Clue = l.Start
	case f.count(l.pattern.Output) == 0:
		c.Clue = q.Objective + " " + l.Missing
	default:
		c.Clue = l.Offer + " " + l.Wait
		token, w := f.supplyRisk(q.ID, map[string]int{l.pattern.Output: 1})
		c.Question = w
		apply := fmt.Sprintf("wrap:%d:%d%s", sling, f.count(l.pattern.Output), token)
		if sling == 2 {
			add(apply, l.Safe)
		} else {
			add(apply, l.Quick)
			if sling == 0 {
				add("cover", l.Cover)
			} else {
				c.Clue = l.Fetch
			}
		}
	}
	return c
}
func (f *fieldSession) ribbonReply(action string) {
	c := f.ribbonCard()
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	l := &f.studiesB.aid
	if f.detourHost == l.Extra[1] {
		if rounds, patient, active := f.hayloftPatient(); active {
			if action != "reply:"+c.Replies[patient.Right].ID {
				f.Marks["retry:"+rounds.ID] = f.Marks[rounds.Event] + 1
				f.Progress.Message = patient.Retry
				f.dirty = true
				return
			}
			f.startDressing(patient.Item, c.HeroID, patient.Cast, l.Clinic.Wait)
			return
		}
		if strings.HasPrefix(action, "reply:work_order:rue:") && f.rueOpen() {
			if f.take(l.Fruit, l.Stores.Apples) {
				f.give(l.Honey, l.Stores.Jars)
				f.questItem(rueBaskets, 1)
				f.Progress.Message = l.Stores.Thanks
				f.detourHost = ""
				f.dirty = true
			}
			return
		}
	}
	q := l.forHero(c.HeroID)
	if f.needsRank(&l.reliefOrder) {
		f.reliefShift(&l.reliefOrder, q)
		return
	}
	switch action {
	case "reply:" + q.Event + ":bed":
		f.give(l.pattern.Output, 1)
		if f.Marks["sling:"+q.ID] == 2 {
			f.give(l.Cloth, 1)
		}
		f.questItem(q.Event, 1)
		f.Marks["ribbon:active"] = max(0, f.Marks["ribbon:active"]-1)
		f.Progress.Message = q.ReturnNote
	case "reply:" + q.Event + ":cover":
		f.questItem("sling:"+q.ID, 1)
		f.Progress.Message = l.Fetch
	case "reply:" + q.Event + ":canvas":
		f.Marks["sling:"+q.ID] = 2
		f.Progress.Message = l.Start
	default:
		f.startDressing(l.pattern.Output, c.HeroID, l.Cast, l.Wait)
		return
	}
	f.detourHost = ""
	f.dirty = true
}

func (f *fieldSession) startDressing(id, hero, cast, wait string) {
	if f.rider != "" || f.channeling(f.Leader) || f.direction != (point{}) || len(f.path) > 0 || f.gathering != "" || f.helping != "" {
		f.Progress.Message = "Stand still and dismount first."
		return
	}
	duration := float64(f.rules.Supplies[id].Seconds)
	f.supply = supplyUse{patient: true, id: id, hero: hero, use: "Bandage", origin: f.anchor(), fieldCast: fieldCast{Cast: cast, Duration: duration, Remaining: duration}}
	f.Progress.Message = wait
	f.detourHost = ""
	f.dirty = true
}
func (f *fieldSession) finishDressing() {
	id := f.supply.id
	f.supply = supplyUse{}
	if id == linenRecipe {
		f.finishLinen()
		return
	}
	if f.stitchPatient(id) {
		f.finishStitch()
		return
	}
	if f.reefPatient(id) {
		f.finishReefDressing(id)
		return
	}
	if rounds, patient, active := f.hayloftPatient(); active && id == patient.Item {
		f.finishHayloft(rounds, patient)
		return
	}
	l := &f.studiesB.aid
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	if !ok || f.needsRank(&l.reliefOrder) || f.Marks[q.Event] != 0 || !f.near(f.place(l.Post)) || !f.take(l.pattern.Output, 1) {
		f.Progress.Message = l.Start
		return
	}
	f.questItem(q.Event, 1)
	f.questItem("ribbon:active", 1)
	f.Progress.Message = l.Walk
}
func (f *fieldSession) patientEscort() (questDef, bool) {
	q, ok := f.tradeOrderQuest(&f.studiesB.aid.tradeOrder)
	return q, ok && f.Marks["accepted:"+q.ID] > 0 && f.Marks[q.Event] == 1 && !f.done(q.ID)
}
func (f *fieldSession) patientGap(q questDef) float64 {
	if f.Marks["sling:"+q.ID] == 2 {
		return 7
	}
	return 4
}
func (f *fieldSession) patientAt(q questDef) point {
	s := f.studiesB.aid.Sites
	return s[0].point.toward(s[2].point, float64(f.Marks["steps:"+q.ID])/1000)
}
func (f *fieldSession) patientPosition() *point {
	q, ok := f.patientEscort()
	if !ok {
		return nil
	}
	at := f.patientAt(q)
	return &at
}
func (f *fieldSession) walkPatient(dt float64) {
	q, ok := f.patientEscort()
	if !ok || f.inBattle() {
		return
	}
	l := &f.studiesB.aid
	at, to := f.patientAt(q), l.Sites[2].point
	if at.dist(to) < 1.4 || at.dist(f.anchor()) > f.patientGap(q) || f.anchor().dist(to) > max(3.5, at.dist(to)+.5) {
		return
	}
	speed := 2400.
	if f.Marks["sling:"+q.ID] == 2 {
		speed = 4000
	}
	f.Marks["steps:"+q.ID] += int(speed*dt + .5)
	f.dirty = true
}
