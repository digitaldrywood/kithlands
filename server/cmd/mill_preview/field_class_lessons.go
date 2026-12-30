package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type lessonActor struct {
	point
	Role    string  `json:"role"`
	Name    string  `json:"name"`
	HP      int     `json:"hp,omitempty"`
	MaxHP   int     `json:"max_hp,omitempty"`
	Hint    string  `json:"hint,omitempty"`
	Thorns  bool    `json:"thorns,omitempty"`
	Seconds float64 `json:"seconds,omitempty"`
	CanTend bool    `json:"can_tend,omitempty"`
}

type classLesson struct {
	Actor                     *lessonActor
	Sparks                    *patrolStrike
	Hazard                    *lessonHazard
	Prize                     string
	Guard                     *guardLessonNotes
	Alarm                     *patrolStrike
	Refuge                    point
	Speed                     float64
	Class, Mode, Target, Slot string
	Distance                  float64
	Quest                     questDef
	hero                      string
	recovery                  float64
}

func (f *fieldSession) initClassLessons(dir string) error {
	for _, u := range f.classUtilities {
		if u.ward != nil {
			if err := u.ward.checkStock(f); err != nil {
				return err
			}
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "field_class_lessons.json"))
	if err != nil {
		return err
	}
	var defs []classLesson
	if err := json.Unmarshal(data, &defs); err != nil {
		return err
	}
	for _, l := range defs {
		q := l.Quest
		goal := 1
		if l.Mode == "thorns" {
			goal = 2
		}
		if q.ID == "" || q.Name == "" || q.Goal != goal || q.Level < 1 || q.Level > len(f.rules.Levels) || q.Campaign || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || q.Description == "" || q.Objective == "" || f.place(q.NPC).Kind != "npc" || f.place(q.To).ID == "" || l.Distance <= 0 {
			return fmt.Errorf("invalid class lesson %q", q.ID)
		}
		switch l.Mode {
		case "face", "isolate", "moving", "guard", "runner", "pursuit", "beat", "duel":
			if l.Mode == "face" && (l.Actor == nil || l.Actor.Role == "" || l.Speed <= 0 || l.Actor.dist(l.Refuge) < 1 || !f.mesh.clear(l.Actor.point, l.Refuge)) {
				return fmt.Errorf("invalid courier path %s", q.ID)
			}
			index := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == l.Target })
			if index < 0 {
				return fmt.Errorf("invalid lesson patrol %q", l.Target)
			}
			p := f.world.Patrols[index]
			if l.Mode == "runner" || l.Mode == "pursuit" {
				a := l.Alarm
				end := point{p.ToX, p.ToZ}
				if a == nil || a.Name == "" || a.Warning == "" || a.Radius <= 0 || a.Windup <= 0 || l.Speed <= 0 || min(p.dist(l.Refuge), end.dist(l.Refuge)) <= l.Distance || !f.mesh.clear(p.point, l.Refuge) || !f.mesh.clear(end, l.Refuge) {
					return fmt.Errorf("invalid alarm run %s", q.ID)
				}
			}
			if l.Mode == "guard" || l.Mode == "beat" {
				n := l.Guard
				if n == nil || n.Cast == "" || n.Ready == "" || n.Hold == "" || n.Retry == "" || p.Opener == nil || p.Opener.Name != n.Cast || p.dist(f.place(q.To).point) > l.Distance || l.Mode == "beat" && p.Opener.Recovery <= 0 {
					return fmt.Errorf("invalid opener lesson %q", q.ID)
				}
				l.recovery = p.Opener.Recovery
			}
			if l.Mode == "moving" {
				hazard := l.Sparks
				if hazard == nil || hazard.Name == "" || hazard.Warning == "" || hazard.Windup <= 0 || l.Distance >= f.tacticSkill("spark").Range {
					return fmt.Errorf("invalid spark lesson %q", q.ID)
				}
			}
		case "triage", "thorns", "volley", "shelter":
			if l.Actor == nil || l.Actor.HP <= 0 || l.Actor.HP >= l.Actor.MaxHP || l.Actor.dist(f.place(q.To).point) > l.Distance {
				return fmt.Errorf("invalid patient %s", q.ID)
			}
			if l.Mode == "shelter" {
				if l.Hazard == nil || l.Hazard.Cover <= 0 || l.Hazard.Position == "" || l.Hazard.Cover >= l.Actor.dist(f.place(q.To).point) {
					return fmt.Errorf("invalid shelter %s", q.ID)
				}
				l.Hazard.Seal = f.rules.Apprentice[l.Class].Seconds
			}
			if l.Mode != "triage" && (!l.Hazard.valid(f.tacticSkill("mend").Duration, q.Goal) || l.Actor.MaxHP-l.Actor.HP < q.Goal || l.Actor.Name == "" || l.Actor.Role == "" || !f.mesh.clear(l.Actor.point, f.place(q.To).point)) {
				return fmt.Errorf("invalid treatment cycle %s", q.ID)
			}
		default:
			return fmt.Errorf("invalid lesson mode %q", l.Mode)
		}
		matched := false
		for _, h := range f.heroes {
			if !slices.Contains(h.Paths, l.Class) {
				continue
			}
			matched = true
			hero := f.specialize(h, l.Class)
			piece := f.lessonArmor(hero, &l)
			if piece.ID == "" || piece.ArmorType != hero.ArmorType || f.proficiency(hero, piece) != "" {
				return fmt.Errorf("unwearable lesson prize for %s/%s", h.ID, l.Class)
			}
			entry := l
			entry.hero = h.ID
			entry.Quest.ID += "_" + h.ID
			id := entry.Quest.ID
			if f.economy.Drops.QuestSlots[id] != "" {
				return fmt.Errorf("duplicate lesson reward %q", id)
			}
			entry.Quest.Event = "class_lesson:" + id
			f.economy.Drops.QuestSlots[id] = l.Slot
			f.classLessons = append(f.classLessons, entry)
		}
		if !matched {
			return fmt.Errorf("unknown lesson class %q", l.Class)
		}
	}
	return f.checkMillCrossing()
}

func (f *fieldSession) lessonArmor(h fieldHero, l *classLesson) fieldItem {
	if l.Prize != "" {
		for _, item := range f.economy.Equipment {
			if item.ID == l.Prize && item.Slot == l.Slot && item.Role == h.Role {
				return item
			}
		}
		return fieldItem{}
	}
	h.StarterArmor = h.ArmorType
	return f.classPiece(h, l.Slot)
}

func (f *fieldSession) classLessonPrize(id string, h fieldHero) fieldItem {
	for i := range f.classLessons {
		l := &f.classLessons[i]
		if l.Quest.ID == id && l.hero == h.ID && l.Class == h.ClassID {
			return f.lessonArmor(h, l)
		}
	}
	return fieldItem{}
}

func (f *fieldSession) currentClassLesson() *classLesson {
	if !f.ExplicitOffers || f.Studies == nil || f.homelandID() != "" || f.Initiate != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return nil
	}
	id := f.Lineup[f.Leader]
	career := f.hero(id).ClassID
	for i := range f.classLessons {
		l := &f.classLessons[i]
		if l.hero == id && l.Class == career && f.activeLevel() >= l.Quest.Level {
			return l
		}
	}
	return nil
}

func (f *fieldSession) classLessonBook(book []questDef) []questDef {
	if l := f.currentClassLesson(); l != nil {
		q := l.Quest
		if f.Marks[q.Event] >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		}
		if l.Mode == "runner" || l.Mode == "duel" {
			q.Objective = strings.ReplaceAll(q.Objective, "{spell}", f.ability(f.tacticSkill("slash")).Name)
		}
		if l.Hazard != nil {
			q.Objective = strings.ReplaceAll(q.Objective, "{spell}", f.ability(f.tacticSkill("mend")).Name)
		}
		if l.Mode == "moving" || l.Mode == "pursuit" || l.Mode == "beat" {
			q.Objective = strings.ReplaceAll(q.Objective, "{spell}", f.ability(f.tacticSkill("spark")).Name)
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) practicingLesson(actor int) *classLesson {
	if actor != f.Leader || f.Progress.HP[actor] <= 0 {
		return nil
	}
	l := f.currentClassLesson()
	if l == nil || f.Marks["accepted:"+l.Quest.ID] == 0 || f.done(l.Quest.ID) || f.Marks[l.Quest.Event] >= l.Quest.Goal {
		return nil
	}
	return l
}

func (f *fieldSession) lessonActor() *lessonActor {
	if f.Marks[watchRace] > 0 {
		if a := f.watchRunner(); a != nil {
			return a
		}
	}
	if a := f.springWorker(); a != nil {
		return a
	}
	if a := f.wardPatient(); a != nil {
		return a
	}
	if a, near := f.rescuePatientView(); a != nil && a.dist(f.anchor()) < 18 && (near || !f.initialPatientInReach(f.Leader)) {
		return a
	}
	l := f.currentClassLesson()
	if l == nil || l.Actor == nil || f.Marks["accepted:"+l.Quest.ID] == 0 || f.done(l.Quest.ID) {
		return nil
	}
	a := *l.Actor
	if f.Marks[l.Quest.Event] >= l.Quest.Goal {
		a.HP = a.MaxHP
		if l.Speed > 0 {
			elapsed := max(0, f.Elapsed-float64(f.Marks["crossing:"+l.Quest.ID]-1)/1000)
			a.point = a.toward(l.Refuge, elapsed*l.Speed)
		}
	} else if l.Hazard != nil {
		f.treatmentView(l, &a)
	}
	return &a
}

func (f *fieldSession) lessonHit(e *foeState, actor int, kind string, damage int) {
	l := f.practicingLesson(actor)
	if l == nil || e.ID != l.Target {
		return
	}
	at := f.Members[actor]
	switch l.Mode {
	case "face":
		pass := f.place(l.Quest.To)
		if at.dist(e.point) > l.Distance || at.X <= e.X || e.X <= pass.X || f.threatTarget(e, 0) != actor {
			return
		}
		f.questItem("crossing:"+l.Quest.ID, int(f.Elapsed*1000)+1)
	case "moving":
		if kind != "spark" || !e.Moved || at.dist(e.point) <= l.Distance {
			return
		}
		f.Progress.Message = l.Quest.ReturnNote
	case "pursuit":
		if e.LessonGuard != l.Quest.ID || e.Hits != 0 || e.dist(l.Refuge) <= l.Distance || damage < e.HP || at.dist(e.point) > f.attackReach(actor) || kind != "attack" && kind != "spark" {
			return
		}
		f.Progress.Message = l.Quest.ReturnNote
	case "duel":
		if e.LessonDuel != l.Quest.ID || damage < e.HP || at.dist(e.point) > l.Distance || kind != "attack" && kind != "slash" || !f.isolatedLessonFoe(e) {
			return
		}
		f.Progress.Message = l.Quest.ReturnNote
	case "isolate":
		if at.dist(e.point) < l.Distance || !f.isolatedLessonFoe(e) {
			return
		}
	default:
		return
	}
	f.questItem(l.Quest.Event, 1)
}

func (f *fieldSession) lessonSkillHit(e *foeState, actor int) {
	l := f.practicingLesson(actor)
	if l == nil || l.Target != e.ID {
		return
	}
	switch l.Mode {
	case "duel":
		if !f.recoveredInDuel(l, e) {
			return
		}
	case "beat":
		if !f.betweenVolleys(l, e) {
			f.Progress.Message = f.beatHint(l, e)
			return
		}
	case "runner", "pursuit":
		if e.Hits != 0 || e.Bind <= 0 && e.Stun <= 0 || e.dist(l.Refuge) <= l.Distance {
			return
		}
	default:
		return
	}
	if l.Mode == "pursuit" && e.HP > 0 {
		e.LessonGuard = l.Quest.ID
		f.Progress.Message = "Clasp in sight · Stay close and finish the thief!"
		return
	}
	f.questItem(l.Quest.Event, 1)
	f.Progress.Message = l.Quest.ReturnNote
}

func (f *fieldSession) lessonHeal(source, target int) {
	l := f.practicingLesson(source)
	if l == nil || l.Mode != "triage" {
		return
	}
	site := f.place(l.Quest.To)
	if f.Members[source].dist(site.point) > l.Distance || f.Members[target].dist(site.point) > l.Distance {
		return
	}
	hp := f.Progress.HP[target]
	limit := f.member(f.Progress, target).MaxHP
	if hp <= 0 || hp >= limit {
		return
	}
	for i := range f.Progress.Size {
		if other := f.Progress.HP[i]; other > 0 && other*limit < hp*f.member(f.Progress, i).MaxHP {
			return
		}
	}
	f.questItem(l.Quest.Event, 1)
}

func (f *fieldSession) movingLesson(e *foeState) *classLesson {
	l := f.practicingLesson(f.Leader)
	if l == nil || l.Mode != "moving" || l.Target != e.ID {
		return nil
	}
	return l
}

func (f *fieldSession) lessonSparks(e *foeState, victim point) bool {
	l := f.movingLesson(e)
	if l == nil || e.dist(victim) > l.Distance || !f.mesh.clear(e.point, victim) {
		return false
	}
	e.Hits = 2
	f.markCast(e, l.Sparks.Name, l.Sparks.Windup, l.Distance, e.point)
	f.Progress.Message = l.Sparks.Warning
	return true
}

func (f *fieldSession) lessonAim(e *foeState, v *focusReadout) string {
	l := f.practicingLesson(f.Leader)
	if l == nil || l.Target != e.ID || !v.Clear || v.Distance > scoutRange {
		return ""
	}
	if l.Mode == "runner" || l.Mode == "pursuit" {
		return f.runnerHint(l, e, v)
	}
	if l.Mode == "duel" {
		return f.duelHint(l, e)
	}
	if l.Mode == "beat" {
		return f.beatHint(l, e)
	}
	if l.Mode != "moving" {
		return ""
	}
	s := f.ability(f.tacticSkill("spark"))
	switch {
	case v.Distance <= l.Distance:
		return fmt.Sprintf("Back away · Beyond %g m", l.Distance)
	case v.Distance > s.Range:
		return fmt.Sprintf("Move within %g m · %.1f m", s.Range, v.Distance)
	case !e.Moved:
		return "Wait for flight"
	default:
		return fmt.Sprintf("In flight · %s · %.1f m", s.Name, v.Distance)
	}
}
