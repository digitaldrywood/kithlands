package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type journeymanOrders struct {
	aid      ribbonOrder
	supper   supperOrder
	sow      sowOrder
	current  currentOrder
	crook    crookOrder
	dew      dewOrder
	geode    geodeOrder
	boots    runnerOrder
	braid    loanBrocadeOrder
	cloak    stormCloakOrder
	medicine antitoxinOrder
	weave    ferryWeaveOrder
}

type tradeOrder struct {
	Rank                          int
	Quest                         questDef
	Recipe, Post, Training, Prior string
	Extra                         []string
	pattern                       fieldRecipe
}

func (f *fieldSession) initJourneymen(dir string) error {
	aid := &f.studiesB.aid
	if err := f.loadTradeOrder(dir, "ribbon_aid", aid, &aid.tradeOrder); err != nil {
		return err
	}
	supper := &f.studiesB.supper
	if err := f.loadTradeOrder(dir, "supper", supper, &supper.tradeOrder); err != nil {
		return err
	}
	sow := &f.studiesB.sow
	if err := f.loadTradeOrder(dir, "sow", sow, &sow.tradeOrder); err != nil {
		return err
	}
	current := &f.studiesB.current
	if err := f.loadTradeOrder(dir, "current", current, &current.tradeOrder); err != nil {
		return err
	}
	crook := &f.studiesB.crook
	if err := f.loadTradeOrder(dir, "crook", crook, &crook.tradeOrder); err != nil {
		return err
	}
	dew := &f.studiesB.dew
	if err := f.loadTradeOrder(dir, "dew", dew, &dew.tradeOrder); err != nil {
		return err
	}
	geode := &f.studiesB.geode
	if err := f.loadTradeOrder(dir, "geode", geode, &geode.tradeOrder); err != nil {
		return err
	}
	u := &f.studiesB.boots
	if err := f.loadTradeOrder(dir, "flood_runners", u, &u.tradeOrder); err != nil {
		return err
	}
	b := &f.studiesB.braid
	if err := f.loadTradeOrder(dir, "loan_brocade", b, &b.tradeOrder); err != nil {
		return err
	}
	c := &f.studiesB.cloak
	if err := f.loadTradeOrder(dir, "storm_cloak", c, &c.tradeOrder); err != nil {
		return err
	}
	l := &f.studiesB.medicine
	if err := f.loadTradeOrder(dir, "antitoxin", l, &l.tradeOrder); err != nil {
		return err
	}
	w := &f.studiesB.weave
	return f.loadTradeOrder(dir, "ferry_weave", w, &w.tradeOrder)
}

func (f *fieldSession) loadTradeOrder(dir, key string, dst any, l *tradeOrder) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_"+key+".json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, dst); err != nil {
		return err
	}
	var sites struct{ Sites []fieldSite }
	if err = json.Unmarshal(raw, &sites); err != nil {
		return err
	}
	ids := append([]string{l.Post}, l.Extra...)
	if len(sites.Sites) != len(ids) {
		return fmt.Errorf("wrong number of %s posts", key)
	}
	for i, id := range ids {
		if sites.Sites[i].ID != id || !strings.HasPrefix(id, "order_post_") || sites.Sites[i].Kind != "work_order" || f.place(id).ID != "" || slices.Contains(ids[:i], id) {
			return fmt.Errorf("invalid %s trade post", key)
		}
	}
	if l.Quest.Level > len(f.rules.Levels) {
		return nil
	}
	return f.mergeRealms(realmLayer{key, raw})
}

func (f *fieldSession) checkTradeOrder(l *tradeOrder) error {
	q := l.Quest
	if q.ID == "" || q.Name == "" || q.Level < 1 || q.Level > 60 || q.Campaign || q.XP <= 0 || q.Gold < 0 || q.Goal != 2 || q.Description == "" || q.Objective == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || f.place(q.NPC).Kind != "npc" || l.Training == "" {
		return fmt.Errorf("invalid second trade order %q", q.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if i < 0 {
		return fmt.Errorf("unknown trade recipe %q", l.Recipe)
	}
	l.pattern = f.economy.Recipes[i]
	r := l.pattern
	rank, output := 2, f.material(r.Output).ID != ""
	if l == &f.studiesB.cloak.tradeOrder {
		rank, output = 3, r.fittedOutput != nil
	}
	prior := slices.ContainsFunc(f.workshopLessons.Orders, func(a workshopLesson) bool { return a.Quest.ID == l.Prior && a.pattern.Profession == r.Profession })
	if l == &f.studiesB.supper.tradeOrder || l == &f.studiesB.aid.tradeOrder {
		prior = l.Prior != "" && l.Rank == 3 && secondaryRequirement(l.Rank) == f.school.Ranks[1].Skill
	}
	if l == &f.miningLesson.Filings.tradeOrder {
		prior = l.Prior == f.miningLesson.Quest.ID && r.Profession == f.miningLesson.Trade
	}
	if l == &f.studiesB.geode.tradeOrder {
		prior = l.Prior == f.miningLesson.Quest.ID && r.Profession == f.miningLesson.Trade
		output = r.fittedOutput != nil
	}
	if l == &f.herbLesson.Salve.tradeOrder {
		prior = l.Prior == f.herbLesson.Quest.ID && r.Profession == f.herbLesson.Trade
	}
	if l == &f.studiesB.dew.tradeOrder {
		prior = l.Prior == f.herbLesson.Quest.ID && r.Profession == f.herbLesson.Trade
		output = r.fittedOutput != nil
	}
	if l == &f.studiesB.crook.tradeOrder || l == &f.studiesB.sow.tradeOrder {
		output = r.fittedOutput != nil
	}
	if l == &f.studiesB.current.tradeOrder {
		prior = l.Prior == f.fishingLesson.Quest.ID && r.Profession == f.fishingLesson.fly.Profession
		output = r.fittedOutput != nil
	}
	if l == &f.studiesB.boots.tradeOrder {
		prior = l.Prior == f.leatherLesson.Quest.ID && r.Profession == f.leatherLesson.cure.Profession
		output = r.fittedOutput != nil
	}
	if l == &f.studiesB.braid.tradeOrder {
		prior = l.Prior == f.inkLesson.Quest.ID && r.Profession == f.inkLesson.ink.Profession
		output = r.fittedOutput != nil
	}
	if r.Level != rank || f.place(q.To).Kind != r.Station || !output || !prior {
		return fmt.Errorf("invalid predecessor or recipe for %q", q.ID)
	}
	return nil
}

func (l *tradeOrder) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "work_order:" + q.ID
	return q
}

func (f *fieldSession) tradeOrderQuest(l *tradeOrder) (questDef, bool) {
	if l.Quest.Level > len(f.rules.Levels) || !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size || f.Progress.HP[f.Leader] <= 0 || f.departed() {
		return questDef{}, false
	}
	hero := f.Lineup[f.Leader]
	if !f.done(l.Prior+"_"+hero) || f.heroLevel(hero) < l.Quest.Level {
		return questDef{}, false
	}
	return l.forHero(hero), f.tradeLevel(l.pattern.Profession) >= max(l.Rank, l.pattern.Level)
}

func (f *fieldSession) tradeOrderLead(q *questDef, trade, sample string) {
	samples := f.Samples[trade]
	var best fieldSite
	for _, item := range f.economy.Specialties[trade].Sources {
		if slices.Contains(samples, item) {
			continue
		}
		site := f.ingredientSite(item)
		if site.ID == "" || f.economy.Nodes[site.ID].Profession != trade {
			continue
		}
		if best.ID == "" || f.Refill[best.ID] > f.Elapsed && f.Refill[site.ID] < f.Refill[best.ID] {
			best = site
		}
	}
	if best.ID == "" {
		return
	}
	q.To = best.ID
	lead := f.harvestHint(best, f.economy.Nodes[best.ID].Item, 1) + " · " + best.Name
	q.Objective = fmt.Sprintf(sample, len(samples), f.discoveryGoal(trade), lead)
}

func (f *fieldSession) tradeOrderClaims(l *tradeOrder, add func(string, questDef, string, int)) {
	if l.Quest.Level > len(f.rules.Levels) {
		return
	}
	current, eligible := f.tradeOrderQuest(l)
	r := l.pattern
	for _, hero := range f.heroes {
		q := l.forHero(hero.ID)
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= q.Goal || f.Marks["base:"+q.ID] > 0 {
			continue
		}
		if f.Marks[q.Event] > 0 && l == &f.studiesB.cloak.tradeOrder {
			continue
		}
		if f.Marks[q.Event] > 0 && f.count(r.Output) > 0 {
			add(r.Output, q, "", 1)
			continue
		}
		recipe := ""
		if l != &f.studiesB.braid.tradeOrder && eligible && current.ID == q.ID && f.near(f.place(q.To)) {
			recipe = r.ID
			if len(f.craftOrders("craft:"+r.ID)) > 0 {
				recipe = "keep:" + recipe
			}
		}
		for item, n := range r.Needs {
			add(item, q, recipe, n)
		}
	}
}

func (f *fieldSession) tradeOrderCraft(l *tradeOrder, r fieldRecipe) {
	if r.ID != l.Recipe {
		return
	}
	q, ok := f.tradeOrderQuest(l)
	if !ok || f.inBattle() || !f.near(f.place(q.To)) {
		return
	}
	if f.done(q.ID) {
		if l == &f.kiln.tradeOrder {
			f.setCount(f.kiln.Iron, f.count(f.kiln.Iron)+1)
			f.Progress.Message += " · " + f.kiln.Reclaim
		}
	} else if f.Marks["accepted:"+q.ID] > 0 && f.Marks[q.Event] == 0 {
		f.questItem(q.Event, 1)
	}
}

func (f *fieldSession) journeymanPost(id string) bool {
	return id != "" && (f.studiesB.aid.owns(id) || id == f.studiesB.supper.Post || f.studiesB.geode.owns(id) || f.studiesB.dew.owns(id) || f.studiesB.crook.owns(id) || f.studiesB.current.owns(id) || f.studiesB.sow.owns(id) || f.studiesB.boots.owns(id) || id == f.kiln.Post || id == f.studiesB.braid.Post || id == f.studiesB.cloak.Post || id == f.studiesB.medicine.Post || id == f.studiesB.weave.Post)
}

func (f *fieldSession) tradeOrderAt(l *tradeOrder) (questDef, bool) {
	q, ok := f.tradeOrderQuest(l)
	return q, ok && !f.inBattle() && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] < q.Goal
}

func (f *fieldSession) tradeOrderReview(l *tradeOrder, q questDef) (string, string) {
	id := l.pattern.Output
	token, warning := f.supplyRisk(q.ID, map[string]int{id: 1})
	return fmt.Sprintf("%s:%d%s", q.Event, f.count(id), token), warning
}

func (f *fieldSession) nameTradePiece(r fieldRecipe) {
	if len(f.Equipment) == 0 {
		return
	}
	g := &f.Equipment[len(f.Equipment)-1]
	if g.TemplateID == r.Output {
		g.Name = r.Name + " of the " + g.Affix
		if r.Description != "" {
			g.Description = r.Description
		}
		f.Progress.Message = g.Name
	}
}

func (f *fieldSession) finishTradePiece(l *tradeOrder, r fieldRecipe) {
	if r.ID != l.Recipe {
		return
	}
	if q, ok := f.tradeOrderAt(l); ok && f.Marks[q.Event] == 1 && f.near(f.place(q.To)) {
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + q.ReturnNote
	}
}
