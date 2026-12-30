package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type utilityStop struct {
	Site, Action, Objective, Question, Clue string
	Choices                                 []string
	Revision, Value                         int
}

type classUtility struct {
	whistle *watchWhistle
	ward    *glassWard
	trail   *stagLesson
	Class   string
	Quest   questDef
	stop    func(*fieldSession, questDef, string) utilityStop
	resolve func(*fieldSession, questDef, utilityStop, int)
}

func (f *fieldSession) initClassUtilities(dir string) error {
	f.classUtilities = map[string]classUtility{}
	for _, load := range []func(*fieldSession, string) (classUtility, error){loadSluice, loadSeam, loadPrints, loadCapstan, loadBeacon, loadStag, loadFloe, loadBallad, loadSpringhead, loadGlasscase, loadSeedbed, loadShelter} {
		u, err := load(f, dir)
		if err != nil {
			return err
		}
		q := u.Quest
		if _, exists := f.classUtilities[u.Class]; exists || !slices.ContainsFunc(f.heroes, func(h fieldHero) bool { return slices.Contains(h.Paths, u.Class) }) || q.ID == "" || q.Level != 10 || q.Level > len(f.rules.Levels) || q.Campaign || q.After != "" || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.Benefit == "" || q.Goal < 1 || q.XP <= 0 || f.place(q.NPC).Kind != "npc" || u.stop == nil || u.resolve == nil {
			return fmt.Errorf("invalid field utility for %q", u.Class)
		}
		for _, other := range f.classUtilities {
			if other.Quest.ID == q.ID {
				return fmt.Errorf("duplicate field utility %q", q.ID)
			}
		}
		f.classUtilities[u.Class] = u
	}
	return nil
}

func (f *fieldSession) currentUtility() (classUtility, questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.homelandID() != "" || f.Initiate != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return classUtility{}, questDef{}, false
	}
	id := f.Lineup[f.Leader]
	u, ok := f.classUtilities[f.hero(id).ClassID]
	if !ok || f.heroLevel(id) < u.Quest.Level {
		return classUtility{}, questDef{}, false
	}
	q := u.Quest
	q.ID += "_" + id
	q.Event = "utility:" + q.ID
	return u, q, true
}

func (f *fieldSession) utilityOffer(prefix string, lessons map[string]string, directions, handoff string) (answer, string) {
	if u, q, ok := f.currentUtility(); ok && lessons[u.Quest.ID] != "" && f.done(q.ID) {
		return answer{ID: prefix + q.ID, Label: lessons[u.Quest.ID]}, directions
	}
	for i, id := range f.Lineup[:f.Progress.Size] {
		if i == f.Leader {
			continue
		}
		h := f.hero(id)
		q := f.classUtilities[h.ClassID].Quest
		if lessons[q.ID] != "" && f.heroLevel(id) >= q.Level && f.done(q.ID+"_"+id) {
			return answer{}, fmt.Sprintf(handoff, h.Name)
		}
	}
	return answer{}, ""
}

func (f *fieldSession) appendClassUtility(book []questDef) []questDef {
	u, q, ok := f.currentUtility()
	if !ok {
		return book
	}
	if f.done(q.ID) || f.progress(q) >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
		if !f.done(q.ID) {
			q.ReadyLine += " " + f.secondToll.dive.Escort.Lesson
		}
	} else if f.Marks["accepted:"+q.ID] > 0 {
		step := u.stop(f, q, "")
		q.To, q.Objective = step.Site, step.Objective
		if step.Clue != "" {
			q.Description += "\n" + step.Clue
		}
	}
	book = append(book, q)
	if u.ward != nil {
		book = u.ward.appendQuest(f, q, book)
	}
	if u.whistle != nil {
		book = u.whistle.appendQuest(f, q, book)
	}
	return book
}

func (f *fieldSession) utilityAt(site fieldSite) (classUtility, questDef, utilityStop, bool) {
	u, q, ok := f.currentUtility()
	if !ok || site.Kind != "utility" || !f.done(q.ID) && (f.Marks["accepted:"+q.ID] == 0 || f.progress(q) >= q.Goal) {
		return classUtility{}, questDef{}, utilityStop{}, false
	}
	s := u.stop(f, q, site.ID)
	return u, q, s, s.Site == site.ID
}

func (f *fieldSession) utilityOption(site fieldSite) (option, bool) {
	_, _, s, ok := f.utilityAt(site)
	if !ok {
		return option{}, false
	}
	return option{ID: s.Site, Label: s.Action}, true
}

func (f *fieldSession) visitUtility(site fieldSite) {
	if _, ok := f.utilityOption(site); !ok || f.inBattle() || !f.near(site) {
		return
	}
	f.detourHost = site.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) utilityCard() *councilCard {
	site := f.place(f.detourHost)
	_, q, s, ok := f.utilityAt(site)
	if !ok || f.inBattle() || !f.near(site) {
		return nil
	}
	c := &councilCard{Name: site.Name, Quest: q.Name, HeroID: f.Lineup[f.Leader], Question: s.Question, Clue: s.Clue}
	if f.done(q.ID) && s.Action != "" {
		c.Quest = s.Action
	}
	for i, label := range s.Choices {
		id := fmt.Sprintf("%s:%s:%d:%d:%d", q.Event, site.ID, f.progress(q), s.Revision, i)
		c.Replies = append(c.Replies, answer{ID: id, Label: label})
	}
	return c
}

func (f *fieldSession) utilityReply(action string) {
	c := f.utilityCard()
	if c == nil {
		return
	}
	choice := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if choice < 0 {
		return
	}
	u, q, s, ok := f.utilityAt(f.place(f.detourHost))
	if ok {
		u.resolve(f, q, s, choice)
	}
}

func (f *fieldSession) loadUtilityMap(dir, key string, def any) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_"+key+".json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, def); err != nil {
		return err
	}
	var layer struct{ Sites []fieldSite }
	if err = json.Unmarshal(raw, &layer); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, s := range layer.Sites {
		p, _ := f.mesh.project(s.point)
		if !strings.HasPrefix(s.ID, "utility_"+key+"_") || s.Kind != "utility" || s.Name == "" || seen[s.ID] || f.place(s.ID).ID != "" || p.dist(s.point) > .01 {
			return fmt.Errorf("invalid field utility site %q", s.ID)
		}
		seen[s.ID] = true
	}
	return f.mergeRealms(realmLayer{key, raw})
}
