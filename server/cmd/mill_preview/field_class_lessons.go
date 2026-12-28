package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type classLesson struct {
	Class, Mode, Target, Slot string
	Distance                  float64
	Quest                     questDef
	hero                      string
}

func (f *fieldSession) initClassLessons(dir string) error {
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
		if q.ID == "" || q.Name == "" || q.Goal != 1 || q.Level < 1 || q.Level > len(f.rules.Levels) || q.Campaign || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || q.Description == "" || q.Objective == "" || f.place(q.NPC).Kind != "npc" || f.place(q.To).ID == "" || l.Distance <= 0 {
			return fmt.Errorf("invalid class lesson %q", q.ID)
		}
		switch l.Mode {
		case "face", "isolate":
			if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == l.Target }) {
				return fmt.Errorf("invalid lesson patrol %q", l.Target)
			}
		case "triage":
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
			piece := f.lessonArmor(hero, l.Slot)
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
	return nil
}

func (f *fieldSession) lessonArmor(h fieldHero, slot string) fieldItem {
	h.StarterArmor = h.ArmorType
	return f.classPiece(h, slot)
}

func (f *fieldSession) classLessonPrize(id string, h fieldHero) fieldItem {
	for i := range f.classLessons {
		l := &f.classLessons[i]
		if l.Quest.ID == id && l.hero == h.ID && l.Class == h.ClassID {
			return f.lessonArmor(h, l.Slot)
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
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) practicingLesson(actor int) *classLesson {
	if actor != f.Leader || f.Progress.HP[actor] <= 0 {
		return nil
	}
	l := f.currentClassLesson()
	if l == nil || f.Marks["accepted:"+l.Quest.ID] == 0 || f.done(l.Quest.ID) || f.Marks[l.Quest.Event] != 0 {
		return nil
	}
	return l
}

func (f *fieldSession) lessonHit(e *foeState, actor int) {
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
	case "isolate":
		if at.dist(e.point) < l.Distance {
			return
		}
		for i := range f.Foes {
			other := &f.Foes[i]
			if other.ID != e.ID && other.HP > 0 && other.Chasing && !other.Returning {
				return
			}
		}
	default:
		return
	}
	f.questItem(l.Quest.Event, 1)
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
