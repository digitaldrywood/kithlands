package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type supplyService struct {
	Route, Line, Hint, Confirm, Action, Thanks, Coda string
	Choices                                          []string
	Correct                                          int
}

type supplyLesson struct {
	Service                                *supplyService
	Gather, Harvest                        string
	Prior, Unlock, Alternate               string
	Quest                                  questDef
	Recipe, Vendor, Training, Missing, Use string
	recipe                                 *fieldRecipe
}

func (f *fieldSession) initSupplyLessons(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_supply_lessons.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &f.supplyLessons); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		q := l.Quest
		if q.ID == "" || seen[q.ID] || q.Name == "" || q.Goal != 2 || q.Level < 1 || q.Level > len(f.rules.Levels) || q.Campaign || q.XP < 0 || q.XP == 0 && l.Unlock == "" || q.Gold < 0 || q.ReturnNote == "" || q.Description == "" || q.Objective == "" || f.place(q.NPC).Kind != "npc" || f.place(l.Vendor).Kind != "merchant" || l.Training == "" || l.Missing == "" || l.Use == "" {
			return fmt.Errorf("invalid supply lesson %q", q.ID)
		}
		if s := l.Service; s != nil && (s.Route == "" || s.Line == "" || s.Hint == "" || s.Confirm == "" || s.Action == "" || s.Thanks == "" || s.Coda == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= len(s.Choices)) {
			return fmt.Errorf("invalid service for %q", q.ID)
		}
		seen[q.ID] = true
		index := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
		if index < 0 {
			return fmt.Errorf("unknown supply lesson recipe %q", l.Recipe)
		}
		r := &f.economy.Recipes[index]
		if _, ok := f.school.Secondary[r.Profession]; !ok || f.place(q.To).Kind != r.Station || f.rules.Supplies[r.Output].Seconds <= 0 {
			return fmt.Errorf("invalid supply lesson recipe %q", l.Recipe)
		}
		source := f.economy.Nodes[l.Gather].Item
		if l.Gather != "" && (l.Harvest == "" || f.place(l.Gather).Kind != "gather" || r.Needs[source] <= 0) {
			return fmt.Errorf("invalid supply lesson source for %q", q.ID)
		}
		for key := range r.Needs {
			if key == source {
				continue
			}
			if _, sold := f.ask(f.economy.Exchange.Markets[l.Vendor], key); !sold {
				return fmt.Errorf("missing %q at supply lesson vendor %q", key, l.Vendor)
			}
		}
		l.recipe = r
		if l.Unlock != "" || l.Prior != "" || l.Alternate != "" {
			steps := l.discoverySteps(f)
			j := slices.IndexFunc(f.economy.Recipes, func(recipe fieldRecipe) bool { return recipe.ID == l.Unlock })
			if j < 0 || len(steps) == 0 || q.Benefit == "" {
				return fmt.Errorf("missing supply discovery %q", q.ID)
			}
			u := &f.economy.Recipes[j]
			supply := f.material(u.Output)
			prior := f.rules.Supplies[r.Output]
			rule := f.rules.Supplies[u.Output]
			effect := f.economy.Effects[rule.Buff]
			aid := supply.Use == "Bandage" && f.material(r.Output).Use == supply.Use && rule.Cooldown == prior.Cooldown && rule.Seconds < prior.Seconds && rule.Percent > 0 && rule.Percent < prior.Percent
			meal := supply.Use == "Eat" && effect.Duration > 0 && effect.Pulses > 0 && effect.RecoveryPercent > 0 && effect.Pulses*effect.RecoveryPercent <= 10
			if u.teacher != nil || u.pattern != nil || u.Profession != r.Profession || u.Station != r.Station || u.Level != r.Level || rule.Seconds <= 0 || !meal && !aid {
				return fmt.Errorf("invalid recovery supply %q", u.ID)
			}
			u.teacher = l
			u.Icon = supply.Icon
			u.Source = strings.Join(steps, " · ")
			if l.Alternate != "" {
				k := slices.IndexFunc(f.economy.Recipes, func(recipe fieldRecipe) bool { return recipe.ID == l.Alternate })
				if k < 0 {
					return fmt.Errorf("missing alternate recipe %q", l.Alternate)
				}
				alt := &f.economy.Recipes[k]
				if alt.teacher != nil || alt.pattern != nil || alt.Profession != u.Profession || alt.Station != u.Station || alt.Level != u.Level || alt.Output != u.Output || maps.Equal(alt.Needs, u.Needs) || len(alt.Needs) == 0 {
					return fmt.Errorf("invalid alternate recipe %q", l.Alternate)
				}
				alt.teacher, alt.Icon, alt.Source = l, u.Icon, u.Source
			}
		}
	}
	for _, order := range []*tradeOrder{&f.studiesB.supper.tradeOrder, &f.studiesB.aid.tradeOrder} {
		if !slices.ContainsFunc(f.supplyLessons, func(l supplyLesson) bool {
			return l.Quest.ID == order.Prior && l.recipe.Profession == order.pattern.Profession
		}) {
			return fmt.Errorf("invalid supply predecessor for %s", order.Quest.ID)
		}
	}
	return nil
}

func (l *supplyLesson) discoverySteps(f *fieldSession) []string {
	q := l.Quest
	for _, prior := range f.supplyLessons {
		if prior.Quest.ID == l.Prior && prior.Quest.Level < q.Level && prior.recipe != nil && prior.recipe.Profession == l.recipe.Profession {
			return []string{f.place(q.NPC).Name + " · " + q.PartyGuide, "First, " + prior.Quest.Name, fmt.Sprintf("Level %d · %s", q.Level, q.Name)}
		}
	}
	return nil
}

func (l *supplyLesson) id(hero string) string {
	return l.Quest.ID + "_" + hero
}

func (l *supplyLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID = l.id(hero)
	q.Event = "supply_lesson:" + q.ID
	return q
}

func (f *fieldSession) appendSupplyLessons(book []questDef) []questDef {
	if !f.ExplicitOffers || f.Studies == nil || f.homelandID() != "" || f.Initiate != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return book
	}
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		hero := f.Lineup[f.Leader]
		q := l.forHero(hero)
		r := l.recipe
		if f.Marks["accepted:"+q.ID] == 0 {
			if f.activeLevel() < q.Level {
				continue
			}
			if l.Prior != "" && (!f.done(l.Prior+"_"+hero) || f.heroLevel(hero) < q.Level || f.tradeLevel(r.Profession) < r.Level) {
				continue
			}
		}
		source := f.economy.Nodes[l.Gather].Item
		switch {
		case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
			q.To, q.Objective = q.NPC, q.ReturnNote
			if l.Service != nil && f.Marks["served:"+q.ID] > 0 {
				q.ReadyLine, q.Coda = l.Service.Thanks, l.Service.Coda
				q.Objective = "Talk to " + f.place(q.NPC).Name
			}
		case f.Marks[q.Event] == 1 && (f.count(r.Output) > 0 || f.supply.id == r.Output && f.supply.hero == hero):
			q.To, q.Objective = "", l.Use
			if l.Service != nil && f.supply.Cast == "" {
				q.To, q.Objective = q.NPC, l.Service.Route+" "+l.Use
			}
		case f.secondarySkill(r.Profession) < secondaryRequirement(r.Level):
			q.To, q.Objective = l.Vendor, l.Training
		case l.Gather != "" && f.count(source) < r.Needs[source]:
			q.To, q.Objective = l.Gather, l.Harvest
		case !f.stocked(*r):
			q.To, q.Objective = l.Vendor, l.Missing
		default:
			q.lessonRecipe = r.ID
		}
		if q.To == l.Vendor {
			for item, n := range r.Needs {
				if f.count(item) < n && (q.lessonIngredient == "" || item < q.lessonIngredient) {
					q.lessonIngredient = item
				}
			}
		}
		if f.Marks[q.Event] == 1 && q.To != "" && q.To != q.NPC {
			q.Objective = "Make another " + r.Name + ". " + q.Objective
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) supplyLessonCraft(r fieldRecipe) {
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		if r.ID == l.Recipe {
			f.advanceSupplyLesson(l, 0)
		}
	}
}

func (f *fieldSession) supplyLessonUse(id string) {
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		if id == l.recipe.Output {
			f.advanceSupplyLesson(l, 1)
		}
	}
}

func (f *fieldSession) advanceSupplyLesson(l *supplyLesson, stage int) {
	q := l.forHero(f.Lineup[f.Leader])
	if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == stage {
		f.questItem(q.Event, 1)
	}
}

func (f *fieldSession) serviceLesson(q questDef) *supplyLesson {
	if q.To != q.NPC || !strings.HasPrefix(q.Event, "supply_lesson:") || f.Marks[q.Event] != 1 || f.Marks["accepted:"+q.ID] == 0 || f.supply.Cast != "" || f.done(q.ID) {
		return nil
	}
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		if l.Service != nil && l.id(f.Lineup[f.Leader]) == q.ID && f.count(l.recipe.Output) > 0 {
			return l
		}
	}
	return nil
}

func (f *fieldSession) serviceCard(c *councilCard, m questMeeting, l *supplyLesson) {
	s := l.Service
	c.Clue, c.Question = s.Line, s.Hint
	c.Errand.Work = ""
	if m.serviceReady == c.Selected {
		c.Clue, c.Question = s.Confirm, s.Hint
		if _, warning := f.supplyRisk(c.Selected, map[string]int{l.recipe.Output: 1}); warning != "" {
			c.Question = warning
			return
		}
		c.Replies = append(c.Replies, answer{ID: "serve:" + c.Selected, Label: s.Action})
		return
	}
	if m.serviceMiss != c.Selected {
		c.Question = "Keep your supply or help here."
	}
	for i, label := range s.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("practice:%s:%d", c.Selected, i), Label: label})
	}
}

func (f *fieldSession) serviceReply(c *councilCard, verb, id string) {
	key, pick, _ := strings.Cut(id, ":")
	m := &f.meeting
	if key != c.Selected || !f.near(f.place(m.host)) || f.inBattle() {
		return
	}
	for _, q := range f.openBook() {
		if q.ID != key || q.NPC != m.host {
			continue
		}
		l := f.serviceLesson(q)
		if l == nil {
			return
		}
		if verb == "practice" {
			if pick == fmt.Sprint(l.Service.Correct) {
				m.serviceReady = key
			} else {
				m.serviceMiss = key
			}
			return
		}
		item := l.recipe.Output
		if _, warning := f.supplyRisk(key, map[string]int{item: 1}); warning != "" || m.serviceReady != key || !f.take(item, 1) {
			return
		}
		f.questItem("served:"+key, 1)
		f.advanceSupplyLesson(l, 1)
		m.serviceReady, m.serviceMiss = "", ""
		return
	}
}
