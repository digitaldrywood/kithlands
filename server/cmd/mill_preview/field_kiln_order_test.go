package main

import (
	"slices"
	"strings"
	"testing"
)

func kilnSmith(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.openSchool()
	hero := f.Lineup[f.Leader]
	f.Progress.XP = f.rules.Levels[11]
	track := f.Masteries[hero]
	track.Training = f.Progress.XP
	f.Masteries[hero] = track
	f.rest(&f.Progress)
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	if !f.hasProfession("Mining") || f.heroLevel(hero) != 12 {
		t.Fatal("missing miner or personal level", f.Progress.Message)
	}
	return f
}

func TestKilnRights(t *testing.T) {
	f := kilnSmith(t)
	hero := f.Lineup[f.Leader]
	q := f.kiln.forHero(hero)
	offer := func() bool {
		return slices.ContainsFunc(f.openBook(), func(row questDef) bool { return row.ID == q.ID })
	}
	f.gainTrade("Blacksmithing", 5)
	if offer() {
		t.Fatal("offered before the fitted tool")
	}
	old := f.smithLesson.forHero(hero)
	f.warp(f.place(old.NPC).point)
	if !f.questAction("quest:accept:" + old.ID) {
		t.Fatal("missing smith lesson")
	}
	f.setCount("iron", 2)
	f.warp(f.place(old.To).point)
	pulse(f, fieldCommand{Action: "make:oreblade"})
	if offer() {
		t.Fatal("unpaid smith lesson opened kiln")
	}
	f.warp(f.place(old.NPC).point)
	if !f.questAction("quest:"+old.ID) || !offer() {
		t.Fatal("missing kiln offer after first award", f.Progress.Message)
	}
	track := f.Masteries[hero]
	track.Training = f.rules.Levels[10]
	f.Masteries[hero] = track
	if offer() {
		t.Fatal("company level substituted for personal training")
	}
	track.Training = f.rules.Levels[11]
	f.Masteries[hero] = track
	f.Progress.HP[f.Leader] = 0
	if offer() {
		t.Fatal("fallen leader offered repair")
	}
	f.rest(&f.Progress)
	f.warp(f.place("camp").point)
	pulse(f, fieldCommand{Action: "trade:forget:Blacksmithing:" + hero})
	if offer() {
		t.Fatal("forgotten profession offered repair")
	}
}

func TestKilnProspector(t *testing.T) {
	f := kilnSmith(t)
	hero := f.Lineup[f.Leader]
	f.questItem("done:"+f.smithLesson.forHero(hero).ID, 1)
	f.gainTrade("Blacksmithing", 5)
	f.gainTrade("Mining", 10)
	f.Foes = nil
	f.setCount("starslate", 0)
	f.Samples = map[string][]string{"Mining": {"iron"}}
	book := f.appendKilnOrder(nil)
	if len(book) != 1 || book[0].To != "crystal" || !strings.Contains(book[0].Objective, "1/2") {
		t.Fatal("expected specialist to need one new ore", book)
	}
	f.warp(f.place("crystal").point)
	use(t, f, "crystal")
	if f.count("starslate") != 1 {
		t.Fatal("specialist received no slate", f.Progress.Message)
	}
}

func TestKilnOrder(t *testing.T) {
	f := kilnSmith(t)
	hero := f.Lineup[f.Leader]
	q := f.kiln.forHero(hero)
	f.questItem("done:"+f.smithLesson.forHero(hero).ID, 1)
	if _, ok := f.kilnQuest(); ok {
		t.Fatal("rank one opened kiln")
	}
	f.gainTrade("Blacksmithing", 5)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing offer", f.Progress.Message)
	}
	read := func() journalEntry {
		t.Helper()
		for _, row := range f.frame(false).Quests {
			if row.ID == q.ID {
				return row
			}
		}
		t.Fatal("missing journal entry")
		return journalEntry{}
	}
	visit := func(id string) { t.Helper(); f.warp(f.place(id).point); use(t, f, id) }
	do := func(command string) { pulse(f, fieldCommand{Action: command}) }
	f.Foes = nil
	f.setCount("iron", 0)
	f.setCount("starslate", 0)
	f.setCount("blackglass", 1)
	f.Samples = map[string][]string{"Mining": {"iron"}}
	f.Refill["crystal"] = f.Elapsed + 60
	if r := read(); r.Action != "use:silver" || !strings.Contains(r.Objective, "1/3") {
		t.Fatal("wrong survey lead", r.Action, r.Objective)
	}
	if _, ok := f.kilnOption(f.place(f.kiln.Post)); ok {
		t.Fatal("old nightsteel counted")
	}
	visit("silver")
	if r := read(); r.Action != "use:barrow" || !strings.Contains(r.Objective, "2/3") {
		t.Fatal("failed to skip depleted or duplicate ore", r.Action, r.Objective)
	}
	visit("barrow")
	if f.count("starslate") != 1 {
		t.Fatal("no slate from three ores", f.Progress.Message)
	}
	for _, site := range f.economy.valeSources["iron"] {
		f.Refill[site.ID] = f.Elapsed + 60
	}
	if r := read(); r.Action != "use:market" || r.Supply != "iron" {
		t.Fatal("missing iron fallback", r.Action, r.Supply)
	}
	f.Gold = 50
	f.warp(f.place("market").point)
	do("buy:iron")
	do("buy:iron")
	if r := read(); r.Recipe != f.kiln.Recipe || r.Action != "use:smith" || f.ingredientClaims().needed("starslate") != 1 {
		t.Fatal("missing smelting directions", r.Action, r.Recipe)
	}
	f.warp(f.place(q.To).point)
	do("make:guild_blackglass")
	if f.count("blackglass") != 2 || f.count("iron") != 0 || f.progress(q) != 1 || f.ingredientClaims().needed("blackglass") != 1 {
		t.Fatal("missing personal smelt", f.Progress.Message)
	}
	visit(f.kiln.Post)
	c := f.conversation()
	if c == nil || len(c.Replies) != 2 {
		t.Fatal("no scrap test", f.Progress.Message)
	}
	do("reply:" + c.Replies[0].ID)
	if card := f.conversation(); card == nil || card.Question != f.kiln.Retry || f.count("blackglass") != 2 || f.progress(q) != 1 {
		t.Fatal("wrong fit must only cost scrap")
	}
	do("reply:" + c.Replies[1].ID)
	if f.progress(q) != 2 || f.count("blackglass") != 2 {
		t.Fatal("test should not install bar")
	}
	f = reloadOrders(t, f)
	f.setCount("blackglass", 0)
	if r := read(); !strings.Contains(r.Description, f.kiln.Replace) || f.ingredientClaims().needed("iron") != 2 {
		t.Fatal("missing replacement lead", r.Description)
	}
	f.setCount("blackglass", 1)
	visit(f.kiln.Post)
	card := f.conversation()
	if card == nil || len(card.Replies) != 1 {
		t.Fatal("missing confirmation")
	}
	old := "reply:" + card.Replies[0].ID
	f.give("blackglass", 1)
	do(old)
	if f.progress(q) != 2 || f.count("blackglass") != 2 {
		t.Fatal("stale confirmation spent bar")
	}
	visit(f.kiln.Post)
	card = f.conversation()
	if card == nil || len(card.Replies) != 1 {
		t.Fatal("missing updated confirmation")
	}
	command := "reply:" + card.Replies[0].ID
	do(command)
	do(command)
	if f.progress(q) != q.Goal || f.count("blackglass") != 1 || f.ingredientClaims().needed("blackglass") != 0 {
		t.Fatal("wrong repair cost")
	}
	f.warp(f.place(q.NPC).point)
	gold := f.Gold
	if !f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold || !strings.Contains(f.PaidQuests[q.ID].Loot, q.Benefit) {
		t.Fatal("missing fitted tongs", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place(q.To).point)
	f.setCount("starslate", 1)
	f.setCount("iron", 2)
	do("make:guild_blackglass")
	if f.count("iron") != 1 || f.count("blackglass") != 2 || f.count("starslate") != 0 || !strings.Contains(f.Progress.Message, f.kiln.Reclaim) {
		t.Fatal("no iron returned", f.Progress.Message)
	}
}
