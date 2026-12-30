package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	springShift = "coal_spring"
	springNext  = "choir:spring:worker"
)

type springWatch struct {
	Quest                                             questDef
	Class, Stock, Group, Single, Terms, Take, Missing string
	Again, Move, Wide, Safe, Last, School             string
	Radius, Solo, Window                              float64
	Quantity                                          int
	Pair, One                                         []string
	Patients                                          []lessonActor
}

func (d *springWatch) check(f *fieldSession) error {
	q := d.Quest
	if q.ID != springShift || q.Level != 20 || q.Goal != 1 || q.After != "coal_roof" || q.NPC != "choir_pell" || q.XP != 0 || q.Gold != 0 || d.Class != "spring" || d.Quantity < 1 || f.material(d.Stock).Use != "Eat" || len(d.Pair) != 2 || len(d.One) != 4 || len(d.Patients) != 4 || d.Solo <= 0 || d.Radius <= d.Solo || d.Window <= f.tacticSkill("mend").Cooldown || slices.Contains([]string{q.Name, q.Event, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Group, d.Single, d.Terms, d.Take, d.Missing, d.Again, d.Move, d.Wide, d.Safe, d.Last, d.School}, "") {
		return fmt.Errorf("invalid Springkeeper watch")
	}
	for i, a := range d.Patients {
		b := d.Patients[i^1]
		if a.Role == "" || a.Role == b.Role || a.Name == "" || d.One[i] == "" || d.Pair[i/2] == "" || !f.inChoir(a.point) || !f.mesh.clear(a.point, b.point) || a.dist(b.point) >= 2*d.Radius || a.dist(b.point) <= d.Radius {
			return fmt.Errorf("invalid Choir worker %d", i)
		}
	}
	return nil
}

func (f *fieldSession) springHealer() int {
	d := &f.secondToll.coal.Choir.Spring
	i := f.roleIndex(healer)
	if i < 0 || f.hero(f.Lineup[i]).ClassID != d.Class || f.heroLevel(f.Lineup[i]) < d.Quest.Level {
		return -1
	}
	return i
}

func (f *fieldSession) springIndex() int {
	i := f.Marks[springNext]
	if f.Cooldowns[springNext] <= 0 || i < 1 || i >= 4 {
		return 0
	}
	return i
}

func (f *fieldSession) springLine(s string) string {
	return strings.ReplaceAll(s, "{spell}", f.ability(f.tacticSkill("mend")).Name)
}

func (f *fieldSession) springWatchBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Choir.Spring
	q := d.Quest
	if q.ID == "" || len(f.rules.Levels) < q.Level || !f.done(q.After) {
		return book
	}
	healer := f.springHealer()
	if healer < 0 && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	q.To = q.NPC
	switch {
	case f.done(q.ID) || f.progress(q) > 0:
		q.Objective = q.ReturnNote
		if healer >= 0 && f.masterLesson(f.Lineup[healer]) != nil {
			q.Coda = d.School
		}
	case healer < 0:
		q.Objective = d.Missing
	default:
		n := f.springIndex()
		q.To = choirPrefix + "lamp"
		if n > 1 {
			q.To = choirPrefix + "flame"
		}
		line := d.Single
		q.Objective = d.One[n]
		if f.signatures() && n%2 == 0 {
			line = d.Group
			q.Objective = f.springLine(d.Pair[n/2])
		}
		q.Description += " " + f.springLine(line) + " " + d.Terms
		if f.Marks[springNext] != 0 && n == 0 {
			q.Objective = d.Again
		}
		if f.Leader != healer {
			q.Objective = fmt.Sprintf(d.Take, f.hero(f.Lineup[healer]).Name)
		}
	}
	return append(book, q)
}

func (f *fieldSession) springSpot() *fieldSite {
	d := &f.secondToll.coal.Choir.Spring
	n := f.springIndex()
	a := d.Patients[n]
	if f.signatures() && n%2 == 0 {
		b := d.Patients[n+1]
		a.point = a.toward(b.point, a.dist(b.point)/2)
		a.Name += " · " + b.Name
	}
	return &fieldSite{ID: springShift, Name: a.Name, Kind: "search", Prop: "quest", point: a.point}
}

func (f *fieldSession) springWorker() *lessonActor {
	if f.Marks["accepted:"+springShift] == 0 || f.done(springShift) {
		return nil
	}
	d := &f.secondToll.coal.Choir.Spring
	if len(d.Patients) != 4 || f.Marks[d.Quest.Event] > 0 || f.Leader != f.springHealer() || f.Progress.HP[f.Leader] <= 0 || !f.inChoir(f.anchor()) || f.inBattle() {
		return nil
	}
	n := f.springIndex()
	a := d.Patients[n]
	gap := a.dist(f.anchor())
	if gap > 18 {
		return nil
	}
	a.Seconds = f.Cooldowns[springNext]
	a.CanTend = gap <= d.Solo
	a.Hint = fmt.Sprintf(d.Move, gap)
	if f.signatures() && n%2 == 0 {
		other := d.Patients[n+1]
		far := other.dist(f.anchor())
		a.CanTend = max(gap, far) <= d.Radius && f.mesh.clear(f.anchor(), other.point)
		a.Hint = fmt.Sprintf(d.Wide, gap, far)
	}
	a.CanTend = a.CanTend && f.mesh.clear(f.anchor(), a.point)
	if a.CanTend {
		a.Hint = f.springLine(d.Safe)
	}
	return &a
}

func (f *fieldSession) springPartner(a *lessonActor) *lessonActor {
	if a == nil || f.Marks["accepted:"+springShift] == 0 || !f.signatures() {
		return nil
	}
	n := f.springIndex()
	workers := f.secondToll.coal.Choir.Spring.Patients
	if n%2 != 0 || len(workers) != 4 || a.point != workers[n].point || a.Role != workers[n].Role {
		return nil
	}
	b := workers[n+1]
	b.Seconds, b.CanTend = a.Seconds, a.CanTend
	return &b
}

func (f *fieldSession) tendSpring(i int) bool {
	if i != f.Leader {
		return false
	}
	if f.Marks[springNext] != 0 && f.springIndex() == 0 && f.inChoir(f.anchor()) && f.Marks["accepted:"+springShift] > 0 && !f.done(springShift) && i == f.springHealer() {
		d := &f.secondToll.coal.Choir.Spring
		if len(d.Patients) == 4 && f.anchor().dist(d.Patients[2].point) < d.Radius*2 {
			f.Progress.Message = d.Last
			return true
		}
	}
	a := f.springWorker()
	if a == nil {
		return false
	}
	if !a.CanTend {
		f.Progress.Message = a.Hint
		return true
	}
	d := &f.secondToll.coal.Choir.Spring
	n := f.springIndex() + 1
	if f.signatures() && n%2 == 1 {
		n++
	}
	if n == len(d.Patients) {
		delete(f.Marks, springNext)
		delete(f.Cooldowns, springNext)
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Quest.ReturnNote
		return true
	}
	f.Marks[springNext] = n
	f.Cooldowns[springNext] = d.Window
	if book := f.springWatchBook(nil); len(book) > 0 {
		f.Progress.Message = book[0].Objective
	}
	f.dirty = true
	return true
}
