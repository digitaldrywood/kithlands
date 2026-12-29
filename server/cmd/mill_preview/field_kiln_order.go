package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type kilnOrder struct {
	Measure kilnMeasure
	tradeOrder
	Iron, Mining, Vendor, Purchase, Sample          string
	Inspect, Clue, Wrong, Right, Retry, Repair, Fit string
	Replace, Confirm, Result, Reclaim               string
}

func (f *fieldSession) initKilnOrder(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_kiln_order.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &f.kiln); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"kiln_order", data}); err != nil {
		return err
	}
	return f.initJourneymen(dir)
}

func (f *fieldSession) checkKilnOrder() error {
	l := &f.kiln
	q := l.Quest
	if q.ID == "" || q.Name == "" || q.Campaign || q.Goal != 3 || q.Level < 1 || q.Level > len(f.rules.Levels) || q.XP <= 0 || q.Gold < 0 || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" || f.place(q.NPC).Kind != "npc" || !strings.HasPrefix(l.Post, "order_post_") || f.place(l.Post).Kind != "work_order" {
		return fmt.Errorf("invalid kiln assignment %q", q.ID)
	}
	if l.Purchase == "" || strings.Count(l.Sample, "%d") != 2 || !strings.Contains(l.Sample, "%s") || l.Training == "" || l.Inspect == "" || l.Clue == "" || l.Wrong == "" || l.Right == "" || l.Right == l.Wrong || l.Retry == "" || l.Repair == "" || l.Fit == "" || l.Replace == "" || l.Confirm == "" || l.Result == "" || l.Reclaim == "" {
		return fmt.Errorf("missing kiln direction for %q", q.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if i < 0 {
		return fmt.Errorf("unknown kiln recipe %q", l.Recipe)
	}
	l.pattern = f.economy.Recipes[i]
	if err := f.checkMeasure(); err != nil {
		return err
	}
	r := l.pattern
	s := f.economy.Specialties[l.Mining]
	if r.Level != 2 || f.place(q.To).Kind != r.Station || len(r.Needs) != 2 || r.Needs[s.Rare] != 1 || r.Needs[l.Iron] != 2 || f.material(r.Output).ID == "" || !slices.Contains(f.school.Primary[r.Profession], l.Mining) {
		return fmt.Errorf("invalid kiln materials or access for %q", r.ID)
	}
	if _, ok := f.ask(f.economy.Exchange.Markets[l.Vendor], l.Iron); !ok || f.place(l.Vendor).Kind != "merchant" {
		return fmt.Errorf("unknown kiln supplier %q", l.Vendor)
	}
	for _, item := range s.Sources {
		if !slices.ContainsFunc(f.economy.valeSources[item], func(site fieldSite) bool { return f.economy.Nodes[site.ID].Profession == l.Mining }) {
			return fmt.Errorf("no mining source for %q", item)
		}
	}
	if err := f.checkAntitoxin(); err != nil {
		return err
	}
	if err := f.checkFerryWeave(); err != nil {
		return err
	}
	if err := f.checkStormCloak(); err != nil {
		return err
	}
	if err := f.checkLoanBrocade(); err != nil {
		return err
	}
	if err := f.checkGeode(); err != nil {
		return err
	}
	if err := f.checkDew(); err != nil {
		return err
	}
	if err := f.checkCrook(); err != nil {
		return err
	}
	if err := f.checkCurrent(); err != nil {
		return err
	}
	if err := f.checkRibbonAid(); err != nil {
		return err
	}
	if err := f.checkSupper(); err != nil {
		return err
	}
	if err := f.checkSow(); err != nil {
		return err
	}
	return f.checkRunners()
}

func (f *fieldSession) kilnQuest() (questDef, bool) {
	return f.tradeOrderQuest(&f.kiln.tradeOrder)
}

func (f *fieldSession) appendKilnOrder(book []questDef) []questDef {
	book = f.appendMeasure(book)
	book = f.appendAntitoxin(book)
	book = f.appendFerryWeave(book)
	book = f.appendStormCloak(book)
	book = f.appendLoanBrocade(book)
	book = f.appendRunners(book)
	book = f.appendRibbonAid(book)
	book = f.appendHayloft(book)
	book = f.appendSupper(book)
	book = f.appendSow(book)
	book = f.appendCurrent(book)
	book = f.appendCrook(book)
	book = f.appendDew(book)
	book = f.appendGeode(book)
	q, eligible := f.kilnQuest()
	if q.ID == "" {
		return book
	}
	l := &f.kiln
	r := l.pattern
	n := f.Marks[q.Event]
	switch {
	case f.done(q.ID):
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !eligible:
		if f.Marks["accepted:"+q.ID] == 0 || n >= q.Goal {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case n >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case n == 1:
		q.To, q.Objective = l.Post, l.Inspect
	case n == 2 && f.count(r.Output) > 0:
		q.To, q.Objective = l.Post, l.Repair
	default:
		if n == 2 {
			q.Description = l.Replace + " " + q.Description
		}
		switch {
		case f.count(f.economy.Specialties[l.Mining].Rare) == 0:
			f.tradeOrderLead(&q, l.Mining, l.Sample)
		case f.count(l.Iron) < r.Needs[l.Iron]:
			site := f.ingredientSite(l.Iron)
			if f.Refill[site.ID] > f.Elapsed {
				q.To, q.Objective, q.lessonIngredient = l.Vendor, l.Purchase, l.Iron
			} else {
				q.To, q.Objective = site.ID, f.harvestHint(site, l.Iron, r.Needs[l.Iron]-f.count(l.Iron))+" · "+site.Name
			}
		default:
			q.lessonRecipe = r.ID
		}
	}
	return append(book, q)
}

func (f *fieldSession) kilnClaims(add func(string, questDef, string, int)) {
	f.measureClaims(add)
	f.ribbonClaims(add)
	f.hayloftClaims(add)
	f.supperClaims(add)
	f.sowClaims(add)
	f.tradeOrderClaims(&f.studiesB.geode.tradeOrder, add)
	f.tradeOrderClaims(&f.studiesB.crook.tradeOrder, add)
	f.tradeOrderClaims(&f.studiesB.cloak.tradeOrder, add)
	f.tradeOrderClaims(&f.studiesB.braid.tradeOrder, add)
	f.tradeOrderClaims(&f.kiln.tradeOrder, add)
	f.tradeOrderClaims(&f.studiesB.medicine.tradeOrder, add)
	f.tradeOrderClaims(&f.studiesB.weave.tradeOrder, add)
}

func (f *fieldSession) kilnCraft(r fieldRecipe) {
	f.supperCraft(r)
	f.stormCraft(r)
	if r.ID == f.studiesB.boots.Recipe || r.ID == f.studiesB.geode.Recipe || r.ID == f.studiesB.dew.Recipe || r.ID == f.studiesB.crook.Recipe || r.ID == f.studiesB.current.Recipe || r.ID == f.studiesB.sow.Recipe {
		f.nameTradePiece(r)
	}
	f.finishTradePiece(&f.studiesB.geode.tradeOrder, r)
	f.finishTradePiece(&f.studiesB.crook.tradeOrder, r)
	f.tradeOrderCraft(&f.kiln.tradeOrder, r)
	f.tradeOrderCraft(&f.studiesB.medicine.tradeOrder, r)
	f.tradeOrderCraft(&f.studiesB.weave.tradeOrder, r)
}

func (f *fieldSession) kilnOption(site fieldSite) (option, bool) {
	if site.ID == f.kiln.Post && f.measureActive() {
		return option{ID: site.ID, Label: f.kiln.Measure.Quest.Name}, true
	}
	if f.studiesB.geode.owns(site.ID) {
		return f.geodeOption(site)
	}
	if f.studiesB.dew.owns(site.ID) {
		return f.dewOption(site)
	}
	if f.studiesB.crook.owns(site.ID) {
		return f.crookOption(site)
	}
	if f.studiesB.current.owns(site.ID) {
		return f.currentOption(site)
	}
	if f.studiesB.aid.owns(site.ID) {
		if site.ID == f.studiesB.aid.Extra[1] {
			order := f.studiesB.aid.rounds()
			if q, ok := f.tradeOrderAt(&order); ok {
				return option{ID: site.ID, Label: q.Name}, true
			}
		}
		q, ok := f.tradeOrderAt(&f.studiesB.aid.tradeOrder)
		if !ok && site.ID == f.studiesB.aid.Extra[1] && f.rueOpen() {
			return option{ID: site.ID, Label: f.studiesB.aid.Stores.Title}, true
		}
		return option{ID: site.ID, Label: q.Name}, ok
	}
	if site.ID == f.studiesB.supper.Post {
		q, ok := f.tradeOrderAt(&f.studiesB.supper.tradeOrder)
		return option{ID: site.ID, Label: q.Name}, ok
	}
	if f.studiesB.sow.owns(site.ID) {
		return f.sowOption(site)
	}
	if f.studiesB.boots.owns(site.ID) {
		return f.runnerOption(site)
	}
	if site.ID == f.studiesB.braid.Post {
		return f.brocadeOption(site)
	}
	if site.ID == f.studiesB.cloak.Post {
		return f.stormOption(site)
	}
	if site.ID == f.studiesB.weave.Post {
		return f.ferryWeaveOption(site)
	}
	if site.ID == f.studiesB.medicine.Post {
		return f.antitoxinOption(site)
	}
	q, ok := f.tradeOrderAt(&f.kiln.tradeOrder)
	if !ok || site.ID != f.kiln.Post {
		return option{}, false
	}
	switch f.Marks[q.Event] {
	case 1:
		return option{ID: site.ID, Label: f.kiln.Inspect}, true
	case 2:
		return option{ID: site.ID, Label: f.kiln.Repair}, f.count(f.kiln.pattern.Output) > 0
	}
	return option{}, false
}

func (f *fieldSession) kilnCard() *councilCard {
	if f.detourHost == f.kiln.Post && f.measureActive() {
		return f.measureCard()
	}
	if f.studiesB.geode.owns(f.detourHost) {
		return f.geodeCard()
	}
	if f.studiesB.dew.owns(f.detourHost) {
		return f.dewCard()
	}
	if f.studiesB.crook.owns(f.detourHost) {
		return f.crookCard()
	}
	if f.studiesB.current.owns(f.detourHost) {
		return f.currentCard()
	}
	if f.studiesB.aid.owns(f.detourHost) {
		return f.ribbonCard()
	}
	if f.detourHost == f.studiesB.supper.Post {
		return f.supperCard()
	}
	if f.studiesB.sow.owns(f.detourHost) {
		return f.sowCard()
	}
	if f.studiesB.boots.owns(f.detourHost) {
		return f.runnerCard()
	}
	if f.detourHost == f.studiesB.braid.Post {
		return f.brocadeCard()
	}
	if f.detourHost == f.studiesB.cloak.Post {
		return f.stormCard()
	}
	if f.detourHost == f.studiesB.weave.Post {
		return f.ferryWeaveCard()
	}
	if f.detourHost == f.studiesB.medicine.Post {
		return f.antitoxinReview()
	}
	l := &f.kiln
	site := f.place(l.Post)
	if _, ok := f.kilnOption(site); !ok || f.detourHost != l.Post || f.inBattle() || !f.near(site) {
		return nil
	}
	hero := f.Lineup[f.Leader]
	q := l.forHero(hero)
	c := &councilCard{Name: site.Name, HeroID: hero, Quest: q.Name}
	if f.Marks[q.Event] == 1 {
		c.Clue = l.Clue
		c.Replies = []answer{{ID: q.Event + ":upright", Label: l.Wrong}, {ID: q.Event + ":across", Label: l.Right}}
		if f.Marks["retry:"+q.ID] > 0 {
			c.Question = l.Retry
		}
	} else {
		token, warning := f.supplyRisk(q.ID, map[string]int{l.pattern.Output: 1})
		c.Clue, c.Question = l.Fit, warning
		c.Replies = []answer{{ID: fmt.Sprintf("%s:seal:%d%s", q.Event, f.count(l.pattern.Output), token), Label: l.Confirm}}
	}
	return c
}

func (f *fieldSession) kilnReply(action string) {
	if f.detourHost == f.kiln.Post && f.measureActive() {
		f.measureReply(action)
		return
	}
	if f.studiesB.aid.owns(f.detourHost) {
		f.ribbonReply(action)
		return
	}
	if f.detourHost == f.studiesB.supper.Post {
		f.supperReply(action)
		return
	}
	if f.studiesB.sow.owns(f.detourHost) {
		f.sowReply(action)
		return
	}
	if f.studiesB.current.owns(f.detourHost) {
		f.currentReply(action)
		return
	}
	if f.studiesB.crook.owns(f.detourHost) {
		f.crookReply(action)
		return
	}
	if f.studiesB.dew.owns(f.detourHost) {
		f.dewReply(action)
		return
	}
	if f.studiesB.geode.owns(f.detourHost) {
		f.geodeReply(action)
		return
	}
	if f.studiesB.boots.owns(f.detourHost) {
		f.runnerReply(action)
		return
	}
	if f.detourHost == f.studiesB.braid.Post {
		f.brocadeReply(action)
		return
	}
	if f.detourHost == f.studiesB.cloak.Post {
		f.stormReply(action)
		return
	}
	if f.detourHost == f.studiesB.weave.Post {
		f.ferryWeaveReply(action)
		return
	}
	if f.detourHost == f.studiesB.medicine.Post {
		f.antitoxinReply(action)
		return
	}
	card := f.kilnCard()
	if card == nil || !slices.ContainsFunc(card.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	q := f.kiln.forHero(card.HeroID)
	if f.Marks[q.Event] == 1 {
		if action == "reply:"+q.Event+":upright" {
			f.Marks["retry:"+q.ID] = 1
			f.Progress.Message = f.kiln.Retry
			f.dirty = true
			return
		}
		f.questItem(q.Event, 1)
		if f.count(f.kiln.pattern.Output) == 0 {
			f.detourHost = ""
			f.Progress.Message = f.kiln.Replace
		}
		return
	}
	if !f.take(f.kiln.pattern.Output, 1) {
		return
	}
	f.detourHost = ""
	f.questItem(q.Event, 1)
	f.practice(f.kiln.pattern.Profession, 1)
	f.events = append(f.events, fieldEvent{Kind: "inspect", Target: f.kiln.Post})
	f.Progress.Message = f.kiln.Result + " " + q.ReturnNote
}
