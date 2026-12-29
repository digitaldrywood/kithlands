package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const wardIssued = "glass_ward:issued"

type glassWard struct {
	Starter, Terms, Buy, Short, Bought, Sources                       string
	Quest                                                             questDef
	Patients                                                          []lessonActor
	Cases                                                             []struct{ HP, Loss int }
	Radius                                                            float64
	Inspect, Question, Chart, Clue, Near, Far, Retry, Restart, Paused string
	First, Directions, Items                                          []string
	Price                                                             int
	Trade, Give, Cost, Stock, Take, Receive, Cancel, Missing, Receipt string
}

func (w *glassWard) check(f *fieldSession) error {
	q := w.Quest
	desk := f.place(q.To)
	if q.Level != 12 || q.Goal != 1 || desk.Kind != "utility" || f.place(q.NPC).Kind != "npc" || len(w.Patients) != 2 || len(w.Cases) != 2 || w.Radius <= 0 || len(w.First) != 2 || len(w.Directions) != 2 || len(w.Items) != 3 || w.Price <= 0 || slices.Contains([]string{q.ID, q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit, w.Inspect, w.Question, w.Chart, w.Clue, w.Near, w.Far, w.Retry, w.Restart, w.Paused, w.Trade, w.Give, w.Cost, w.Stock, w.Take, w.Receive, w.Cancel, w.Missing, w.Receipt, w.Starter, w.Terms, w.Buy, w.Short, w.Bought, w.Sources}, "") {
		return fmt.Errorf("incomplete glass ward")
	}
	for i, a := range w.Patients {
		r := w.Cases[i]
		if a.Name == "" || a.Role == "" || w.First[i] == "" || w.Directions[i] == "" || r.Loss <= 0 || r.HP <= r.Loss || desk.dist(a.point) <= w.Radius || !f.mesh.clear(desk.point, a.point) || !f.mesh.clear(a.point, w.Patients[1-i].point) {
			return fmt.Errorf("invalid glass ward patient %d", i)
		}
	}
	return nil
}

func (w *glassWard) checkStock(f *fieldSession) error {
	for i, id := range w.Items {
		m := f.material(id)
		if m.Dispel == "" || slices.Index(w.Items, id) != i || slices.ContainsFunc(w.Items, func(other string) bool { return f.material(other).Value >= m.Value+w.Price }) {
			return fmt.Errorf("invalid ward exchange %s", id)
		}
	}
	return nil
}

func (w *glassWard) quest(f *fieldSession, base questDef) questDef {
	q := w.Quest
	q.ID += "_" + f.Lineup[f.Leader]
	q.After = base.ID
	q.Event = "tended:" + q.ID
	return q
}

func (w *glassWard) appendQuest(f *fieldSession, base questDef, book []questDef) []questDef {
	if !f.done(base.ID) || f.heroLevel(f.Lineup[f.Leader]) < w.Quest.Level {
		return book
	}
	q := w.quest(f, base)
	if f.done(q.ID) || f.progress(q) >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if f.Marks[q.Event+":start"] != 0 {
		if i, _, ok := w.current(f, q); ok {
			q.Objective = w.spell(f, w.Directions[i])
			q.huntingGround = &fieldSite{ID: q.ID, Name: w.Patients[i].Name, Kind: "search", Prop: "quest", point: w.Patients[i].point}
		} else {
			q.Objective = w.Retry
		}
	}
	return append(book, q)
}

func (w *glassWard) spell(f *fieldSession, line string) string {
	return strings.ReplaceAll(line, "{spell}", f.ability(f.tacticSkill("mend")).Name)
}

func (w *glassWard) current(f *fieldSession, q questDef) (int, lessonActor, bool) {
	start := f.Marks[q.Event+":start"]
	next := f.Marks[q.Event+":first"] - 1
	if start == 0 || next < 0 || next > 1 || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.progress(q) > 0 {
		return 0, lessonActor{}, false
	}
	elapsed := max(0, f.Elapsed-float64(start-1)/1000)
	var actor lessonActor
	for i, a := range w.Patients {
		if f.Marks[q.Event+":saved"] == i+1 {
			continue
		}
		r := w.Cases[i^int(f.Seed&1)]
		left := float64(r.HP)/float64(r.Loss) - elapsed
		if left <= 0 {
			return 0, lessonActor{}, false
		}
		if i == next {
			a.MaxHP = r.HP
			a.HP = r.HP - int(elapsed*float64(r.Loss))
			a.Seconds = left
			a.CanTend = f.Progress.HP[f.Leader] > 0 && !f.inBattle() && !f.departed() && a.dist(f.anchor()) <= w.Radius && f.mesh.clear(f.anchor(), a.point)
			a.Hint = w.Far
			if a.CanTend {
				a.Hint = w.spell(f, w.Near)
			}
			actor = a
		}
	}
	return next, actor, actor.HP > 0
}

func (f *fieldSession) wardPatient() *lessonActor {
	u, base, ok := f.currentUtility()
	if !ok || u.ward == nil || !f.done(base.ID) {
		return nil
	}
	q := u.ward.quest(f, base)
	_, a, active := u.ward.current(f, q)
	if !active || a.dist(f.anchor()) > 18 {
		return nil
	}
	return &a
}

func (f *fieldSession) tendWard(actor int) bool {
	if actor != f.Leader {
		return false
	}
	u, base, ok := f.currentUtility()
	if !ok || u.ward == nil || !f.done(base.ID) {
		return false
	}
	w := u.ward
	q := w.quest(f, base)
	i, a, active := w.current(f, q)
	if !active || !a.CanTend {
		return false
	}
	if f.Marks[q.Event+":saved"] == 0 {
		f.Marks[q.Event+":saved"] = i + 1
		f.Marks[q.Event+":first"] = 2 - i
		f.Progress.Message = w.spell(f, w.Directions[1-i])
	} else {
		delete(f.Marks, q.Event+":start")
		delete(f.Marks, q.Event+":first")
		delete(f.Marks, q.Event+":saved")
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
	}
	f.dirty = true
	return true
}

func (w *glassWard) stop(f *fieldSession, base questDef) utilityStop {
	q := w.quest(f, base)
	if f.heroLevel(f.Lineup[f.Leader]) < q.Level {
		return utilityStop{}
	}
	s := utilityStop{Site: q.To, Revision: 2 * f.Marks[base.Event+":turn"], Action: w.Inspect}
	if f.done(q.ID) {
		s.Action = w.Trade
		if f.Marks[wardIssued] == 0 {
			s.Question = fmt.Sprintf(w.Starter, w.Price)
			s.Clue = fmt.Sprintf(w.Terms, w.Price)
			for _, id := range w.Items {
				m := f.material(id)
				s.Choices = append(s.Choices, fmt.Sprintf(w.Buy, m.Name, m.Dispel, w.Price))
			}
			return s
		}
		n := f.Marks[q.Event+":offer"]
		if n <= 0 || n > len(w.Items) {
			s.Question = w.Give
			s.Clue = fmt.Sprintf(w.Cost, w.Price)
			claims := f.ingredientClaims()
			for _, id := range w.Items {
				s.Choices = append(s.Choices, fmt.Sprintf(w.Stock, f.material(id).Name, max(0, f.count(id)-claims.needed(id))))
			}
			return s
		}
		s.Question = fmt.Sprintf(w.Take, f.material(w.Items[n-1]).Name, w.Price)
		for i, id := range w.Items {
			label := w.Cancel
			if i != n-1 {
				m := f.material(id)
				label = fmt.Sprintf(w.Receive, m.Name, m.Dispel)
			}
			s.Choices = append(s.Choices, label)
		}
		return s
	}
	if f.Marks["accepted:"+q.ID] == 0 || f.progress(q) > 0 {
		return utilityStop{}
	}
	if i, _, active := w.current(f, q); active {
		s.Question = w.spell(f, w.Directions[i])
		s.Choices = []string{w.Restart, w.Paused}
		s.Revision++
		return s
	}
	a, b := w.Cases[int(f.Seed&1)], w.Cases[1-int(f.Seed&1)]
	s.Question = w.Question
	if f.Marks[q.Event+":start"] != 0 {
		s.Question = w.Retry
	}
	s.Clue = fmt.Sprintf(w.Chart, w.Patients[0].Name, a.HP, a.Loss, w.Patients[1].Name, b.HP, b.Loss) + " " + w.spell(f, w.Clue)
	s.Choices = w.First
	return s
}

func (w *glassWard) resolve(f *fieldSession, base questDef, choice int) {
	q := w.quest(f, base)
	if f.done(q.ID) {
		if f.Marks[wardIssued] == 0 {
			f.detourHost = ""
			if f.Gold < w.Price {
				f.Progress.Message = fmt.Sprintf(w.Short, w.Price)
				return
			}
			id := w.Items[choice]
			f.Marks[wardIssued] = 1
			f.Gold -= w.Price
			f.give(id, 1)
			f.Progress.Message = fmt.Sprintf(w.Bought, f.material(id).Name, w.Price)
			f.chestReceipt(f.place(q.To), f.Progress.Message, w.Sources)
			return
		}
		n := f.Marks[q.Event+":offer"]
		if n <= 0 || n > len(w.Items) {
			f.Marks[q.Event+":offer"] = choice + 1
			return
		}
		delete(f.Marks, q.Event+":offer")
		if n == choice+1 {
			return
		}
		src, dst := w.Items[n-1], w.Items[choice]
		if f.Gold < w.Price || f.count(src) <= f.ingredientClaims().needed(src) || !f.take(src, 1) {
			f.Progress.Message = w.Missing
		} else {
			f.Gold -= w.Price
			f.give(dst, 1)
			f.Progress.Message = fmt.Sprintf(w.Receipt, f.material(src).Name, w.Price, f.material(dst).Name)
			f.chestReceipt(f.place(q.To), f.Progress.Message, w.Sources)
		}
		f.detourHost = ""
		return
	}
	if _, _, active := w.current(f, q); active {
		delete(f.Marks, q.Event+":start")
		delete(f.Marks, q.Event+":first")
		delete(f.Marks, q.Event+":saved")
		if choice == 1 {
			f.detourHost = ""
		}
		return
	}
	f.Marks[q.Event+":start"] = int(math.Round(f.Elapsed*1000)) + 1
	f.Marks[q.Event+":first"] = choice + 1
	delete(f.Marks, q.Event+":saved")
	f.Progress.Message = w.spell(f, w.Directions[choice])
	f.detourHost = ""
}
