package main

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

const sluiceWest = "utility_sluice_west"
const sluiceEast = "utility_sluice_east"

func TestSluiceBuilds(t *testing.T) {
	for tree, home := range []string{"alden", "mira", "brin", "oren"} {
		t.Run(home, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, founderCamp(t, g, home))
			if err != nil {
				t.Fatal(err)
			}
			f.changeClass(home + ":cleave")
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			if _, _, ok := f.currentUtility(); ok {
				t.Fatal("level nine offer")
			}
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			_, q, ok := f.currentUtility()
			if !ok || q.ID != "high_water_"+home || f.done("courier_gap_"+home) {
				t.Fatal("expected independent chapter", f.level(), f.hero(home).ClassID)
			}
			if tree > 0 {
				v := f.talentFrame(home)
				i := slices.IndexFunc(v.Choices, func(c talentChoice) bool { return c.Tree == tree-1 && c.Action != "" })
				if i < 0 {
					t.Fatal("no tree root", v.Trees, v.Available)
				}
				trainNode(t, f, home, i)
				t.Log(v.Trees[tree-1], v.Choices[i].Name)
			}
			c := &campaign{f: f, t: t, v: f.frame(false), walkQuests: true, dodgeWarnings: true, low: 100}
			pilotSluice(c)
			if tree > 0 && c.f.talentFrame(home).TreeSpent[tree-1] != 1 {
				t.Fatal("lost chosen path")
			}
		})
	}
}

func pilotSluice(c *campaign) {
	c.t.Helper()
	id := "high_water_" + c.f.Lineup[c.f.Leader]
	start := c.f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	visit := func(site string) {
		c.visit(site)
		if c.v.Council == nil || c.f.detourHost != site {
			c.fail("missing controls at " + site)
		}
	}
	choose := func(n int) {
		card := c.v.Council
		if card == nil || len(card.Replies) <= n {
			c.fail("missing sluice answer")
		}
		c.tick("reply:" + card.Replies[n].ID)
	}
	visit("utility_sluice_sill")
	words := strings.Fields(c.v.Council.Question)
	i := slices.Index(words, "notch")
	if i < 0 || i+1 >= len(words) {
		c.fail("missing flour line")
	}
	mark := strings.TrimSuffix(words[i+1], ".")
	choose(0)
	visit("utility_sluice_reed")
	choose(0)
	visit(sluiceWest)
	moves := map[string][]int{"3": {0, 0, 0, 1}, "5": {0, 0, 0, 1, 1}, "6": {0, 0, 1}}
	if moves[mark] == nil || c.v.Utility[sluiceWest] != 10 {
		c.fail("unknown mark " + mark)
	}
	for _, n := range moves[mark] {
		choose(n)
	}
	if !strings.Contains(c.v.Council.Question, "reads "+mark+".") || strconv.Itoa(c.v.Utility[sluiceWest]) != mark {
		c.fail("float at wrong height")
	}
	choose(2)
	visit(sluiceEast)
	choose(1)
	if _, ok := c.f.siteAction(c.f.place(sluiceEast)); ok {
		c.fail("crossing before hand-in")
	}
	c.visit("warden")
	c.claim(id)
	visit(sluiceWest)
	choose(0)
	if !c.f.near(c.f.place(sluiceEast)) || c.v.Utility[sluiceWest] != 11 || c.v.Utility[sluiceEast] != 11 {
		c.fail("eastbound gate failed")
	}
	visit(sluiceEast)
	choose(0)
	if !c.f.near(c.f.place(sluiceWest)) || c.downs != 0 {
		c.fail("westbound gate failed")
	}
	c.t.Logf("CL01.2 %s mark=%s %.1fs minHP=%d%%", id, mark, c.f.Elapsed-start, c.low)
}

func TestSluiceRetry(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	_, q, ok := f.currentUtility()
	if !ok {
		t.Fatal("no utility")
	}
	f.warp(f.place(q.NPC).point)
	accept := func() {
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("cannot accept", f.Progress.Message)
		}
	}
	accept()
	choose := localResponder(t, &f, "utility_sluice_")
	choose("sill", 1)
	if f.hostStatus(q) != "offer" || f.Pinned == q.ID {
		t.Fatal("abandon")
	}
	f.warp(f.place(q.NPC).point)
	accept()
	choose("sill", 0)
	choose("reed", 1)
	if f.progress(q) != 1 {
		t.Fatal("unsafe rope")
	}
	choose("reed", 0)
	choose("west", 2)
	if f.progress(q) != 2 {
		t.Fatal("early pin")
	}
	stale := choose("west", 0)
	f = reloadOrders(t, f)
	f.useSite(sluiceWest)
	f.interact()
	f.reply(stale)
	if f.Marks[q.Event+":drop"] != 3 {
		t.Fatal("stale control or lost wheel")
	}
	for i := 0; i < 10 && f.progress(q) == 2; i++ {
		s := f.utilityCard()
		if s == nil {
			t.Fatal("missing lever")
		}
		var mark int
		for _, n := range []int{3, 5, 6} {
			if strings.Contains(s.Clue, "notch "+strconv.Itoa(n)) {
				mark = n
			}
		}
		n := 10 - f.Marks[q.Event+":drop"]
		switch {
		case n == mark:
			choose("west", 2)
		case n >= mark+3:
			choose("west", 0)
		default:
			choose("west", 1)
		}
	}
	choose("east", 0)
	if f.progress(q) != 3 {
		t.Fatal("unsafe shutter")
	}
	choose("east", 1)
	f = reloadOrders(t, f)
	f.warp(f.rules.Spawn)
	f.changeClass("alden:chain")
	f.warp(f.place(q.NPC).point)
	if f.questAction("quest:" + q.ID) {
		t.Fatal("wrong class claimed reward")
	}
	f.warp(f.rules.Spawn)
	f.changeClass("alden:cleave")
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("delayed hand-in")
	}
	gold := f.Gold
	f = reloadOrders(t, f)
	if f.questAction("quest:"+q.ID) || f.Gold != gold {
		t.Fatal("duplicate payout")
	}
	f.warp(f.rules.Spawn)
	f.changeClass("alden:chain")
	if _, ok := f.siteAction(f.place(sluiceWest)); ok {
		t.Fatal("hunter got sluice")
	}
	f.changeClass("alden:cleave")
	if _, ok := f.siteAction(f.place(sluiceWest)); !ok {
		t.Fatal("lost sluice")
	}
}

func TestSluicePartyRights(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	_, q, ok := f.currentUtility()
	if !ok {
		t.Fatal("missing party offer")
	}
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	if !f.bagFull(companyBag) {
		t.Fatal("bag not full")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("offer")
	}
	f.questItem(q.Event, q.Goal)
	f.handoff(healer)
	if f.questAction("quest:" + q.ID) {
		t.Fatal("inactive leader got key")
	}
	f.handoff(tank)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("full bag blocked key")
	}
	f = reloadOrders(t, f)
	f.warp(f.place(sluiceWest).point)
	f.useSite(sluiceWest)
	f.interact()
	card := f.utilityCard()
	if card == nil {
		t.Fatal("missing crossing")
	}
	old := "reply:" + card.Replies[0].ID
	f.handoff(healer)
	f.reply(old)
	if _, ok := f.siteAction(f.place(sluiceWest)); ok || !f.near(f.place(sluiceWest)) {
		t.Fatal("crossing leaked after handoff")
	}
	f.handoff(tank)
	choose := localResponder(t, &f, "utility_sluice_")
	choose("west", 0)
	for _, p := range f.Members {
		if p.dist(f.place(sluiceEast).point) > .01 {
			t.Fatal("split party", f.Members)
		}
	}
}
