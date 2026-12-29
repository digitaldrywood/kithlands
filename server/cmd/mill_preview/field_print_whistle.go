package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const watchRace = "whistle:running"

type watchWhistle struct {
	Quest                                                 questDef
	Steps                                                 []utilityStop
	Runner                                                lessonActor
	Start, End                                            []point
	Speed, Radius                                         float64
	Shell, Trail, Chase                                   []string
	Wrong, Retry, Innocent, Caught, Hint                  string
	Read, Seek, Search, Report, Gear, Goods, Coins, Empty string
}

func (w *watchWhistle) check(f *fieldSession) error {
	q := w.Quest
	if q.Level != 13 || q.Goal != 3 || len(w.Steps) != 3 || w.Steps[0].Site != q.To || f.place(q.NPC).Kind != "npc" || w.Speed <= 0 || w.Radius <= 0 || len(w.Start) != 2 || len(w.End) != 2 || len(w.Shell) != 2 || len(w.Trail) != 2 || len(w.Chase) != 2 || slices.Contains([]string{q.ID, q.Name, q.Description, q.Objective, q.ReturnNote, q.ReadyLine, q.Benefit, w.Runner.Role, w.Runner.Name, w.Wrong, w.Retry, w.Innocent, w.Caught, w.Hint, w.Read, w.Seek, w.Search, w.Report, w.Gear, w.Goods, w.Coins, w.Empty}, "") {
		return fmt.Errorf("incomplete whistle pursuit")
	}
	for i, s := range w.Steps {
		if f.place(s.Site).Kind != "utility" || len(s.Choices) != []int{2, 1, 2}[i] || s.Question == "" || s.Clue == "" || s.Action == "" || i > 0 && s.Objective == "" {
			return fmt.Errorf("invalid whistle station %d", i)
		}
	}
	fork := f.place(w.Steps[2].Site)
	for i, at := range w.Start {
		if w.Chase[i] == "" || w.Trail[i] == "" || w.Shell[i] == "" || fork.dist(at) <= w.Radius+3 || !f.mesh.clear(fork.point, at) || !f.mesh.clear(at, w.End[i]) || at.dist(w.End[i]) <= w.Speed {
			return fmt.Errorf("unreachable watch runner %d", i)
		}
	}
	return nil
}

func (w *watchWhistle) quest(f *fieldSession, base questDef) questDef {
	q := w.Quest
	q.ID += "_" + f.Lineup[f.Leader]
	q.After = base.ID
	q.Event = "whistle:" + q.ID
	return q
}

func (w *watchWhistle) appendQuest(f *fieldSession, base questDef, book []questDef) []questDef {
	if !f.done(base.ID) || f.heroLevel(f.Lineup[f.Leader]) < w.Quest.Level {
		return book
	}
	q := w.quest(f, base)
	n := f.progress(q)
	if f.done(q.ID) || n >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if n > 0 {
		s := w.Steps[n]
		q.To, q.Objective = s.Site, s.Objective
		if n == 2 {
			q.Description += "\n" + w.Shell[int(f.Seed&1)]
			if a := w.actor(f, q); a != nil {
				q.Objective = w.Chase[f.Marks[q.Event+":side"]-1]
				q.huntingGround = &fieldSite{ID: q.ID, Name: a.Name, Kind: "search", Prop: "quest", point: a.point}
			} else if f.Marks[q.Event+":miss"] != 0 {
				q.Objective = w.Innocent
			} else if f.Marks[q.Event+":end"] != 0 {
				q.Objective = w.Retry
			}
		}
	}
	return append(book, q)
}

func (w *watchWhistle) actor(f *fieldSession, q questDef) *lessonActor {
	until, k := f.Marks[watchRace], f.Marks[q.Event+":side"]-1
	if until == 0 || until != f.Marks[q.Event+":end"] || k < 0 || k > 1 || f.Marks["accepted:"+q.ID] == 0 || f.progress(q) != 2 {
		return nil
	}
	left := float64(until)/1000 - f.Elapsed
	if left <= 0 {
		return nil
	}
	a := w.Runner
	a.point = w.End[k].toward(w.Start[k], w.Speed*left)
	a.Seconds, a.Hint = left, w.Hint
	return &a
}

func (f *fieldSession) watchRunner() *lessonActor {
	u, base, ok := f.currentUtility()
	if !ok || u.whistle == nil {
		return nil
	}
	return u.whistle.actor(f, u.whistle.quest(f, base))
}

func (f *fieldSession) catchWatchRunner() {
	if f.Elapsed*1000 >= float64(f.Marks[watchRace]) {
		if u, base, ok := f.currentUtility(); ok && u.whistle != nil {
			q := u.whistle.quest(f, base)
			if f.Marks[q.Event+":end"] == f.Marks[watchRace] {
				f.Progress.Message = u.whistle.Retry
			}
		}
		delete(f.Marks, watchRace)
		f.dirty = true
		return
	}
	u, base, ok := f.currentUtility()
	w := u.whistle
	if !ok || w == nil || f.Progress.HP[f.Leader] <= 0 || f.departed() || f.inBattle() {
		return
	}
	q := w.quest(f, base)
	a := w.actor(f, q)
	if a == nil || a.dist(f.anchor()) > w.Radius || !f.mesh.clear(f.anchor(), a.point) {
		return
	}
	delete(f.Marks, watchRace)
	delete(f.Marks, q.Event+":end")
	f.dirty = true
	if f.Marks[q.Event+":side"]-1 != f.Marks[base.Event+":east"] {
		f.Marks[q.Event+":miss"] = 1
		f.Progress.Message = w.Innocent
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = w.Caught
}

func (w *watchWhistle) stop(f *fieldSession, base questDef, site string, trail utilityStop) utilityStop {
	if site == "" || f.heroLevel(f.Lineup[f.Leader]) < w.Quest.Level {
		return trail
	}
	q := w.quest(f, base)
	if f.done(q.ID) {
		if trail.Site != "" {
			trail.Choices = append(slices.Clip(trail.Choices), w.Seek)
		} else if site == q.To || site == w.Steps[1].Site {
			trail = utilityStop{Site: site, Action: w.Read, Question: w.Read, Clue: w.Search, Choices: []string{w.Seek}}
		}
		return trail
	}
	n := f.progress(q)
	if f.Marks["accepted:"+q.ID] == 0 || n >= q.Goal || site != w.Steps[n].Site || f.Marks[watchRace] > 0 {
		return trail
	}
	s := w.Steps[n]
	s.Revision = f.Marks[q.Event+":tries"]
	shell := int(f.Seed & 1)
	s.Clue = strings.NewReplacer("{shell}", w.Shell[shell], "{trail}", w.Trail[shell^(f.Marks[base.Event+":east"]&1)]).Replace(s.Clue)
	if f.Marks[q.Event+":miss"] != 0 {
		if n == 0 {
			s.Question = w.Wrong
		} else {
			s.Question = w.Innocent
		}
	} else if n == 2 && f.Marks[q.Event+":end"] > 0 {
		s.Question = w.Retry
	}
	return s
}

func (w *watchWhistle) resolve(f *fieldSession, base questDef, s utilityStop, choice int) {
	q := w.quest(f, base)
	f.detourHost = ""
	if f.done(q.ID) {
		f.Progress.Message = w.report(f, f.place(s.Site).point)
		return
	}
	f.questItem(q.Event+":tries", 1)
	delete(f.Marks, q.Event+":miss")
	n := f.progress(q)
	if n == 0 && choice == 1 {
		f.Marks[q.Event+":miss"] = 1
		f.Progress.Message = w.Wrong
		return
	}
	if n == 2 {
		until := int(math.Ceil(1000 * (f.Elapsed + w.Start[choice].dist(w.End[choice])/w.Speed)))
		f.Marks[watchRace] = until
		f.Marks[q.Event+":end"] = until
		f.Marks[q.Event+":side"] = choice + 1
		f.Progress.Message = w.Chase[choice]
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = w.Steps[n+1].Objective
}

func (w *watchWhistle) report(f *fieldSession, from point) string {
	best := math.Inf(1)
	gear := false
	report := w.Empty
	for _, p := range f.Drops {
		if p.ContractDrop || p.Gold == 0 && len(p.Items) == 0 {
			continue
		}
		hasGear := slices.ContainsFunc(p.Items, func(item fieldItem) bool { return item.Slot != "" })
		dist := from.dist(p.point)
		if !hasGear && gear || hasGear == gear && dist >= best || len(f.mesh.route(from, p.point)) == 0 {
			continue
		}
		best, gear = dist, hasGear
		kind := w.Coins
		if hasGear {
			kind = w.Gear
		} else if len(p.Items) > 0 {
			kind = w.Goods
		}
		report = fmt.Sprintf(w.Report, p.Name, kind, compassDirection(from, p.point), int(math.Round(dist)))
	}
	return report
}
