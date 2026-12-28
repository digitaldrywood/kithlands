package main

import (
	"slices"
	"strings"
	"testing"
)

func utilityPilot(t *testing.T, home, career string, tree int) *campaign {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, founderCamp(t, g, home))
	if err != nil {
		t.Fatal(err)
	}
	f.changeClass(home + ":" + career)
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	if _, _, ok := f.currentUtility(); ok {
		t.Fatal("utility offered early")
	}
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	u, _, ok := f.currentUtility()
	if !ok || u.Class != career {
		t.Fatal("wrong utility offer", home, career)
	}
	if tree >= 0 {
		v := f.talentFrame(home)
		i := slices.IndexFunc(v.Choices, func(c talentChoice) bool { return c.Tree == tree && c.Action != "" })
		if i < 0 {
			t.Fatal("missing root", v.Trees, tree)
		}
		trainNode(t, f, home, i)
		t.Log(v.Trees[tree], v.Choices[i].Name)
	}
	return &campaign{f: f, t: t, v: f.frame(false), walkQuests: true, dodgeWarnings: true, low: 100}
}

func (c *campaign) utilityUse(site string, n int) {
	c.t.Helper()
	c.visit(site)
	v := c.v.Council
	if v == nil || c.f.detourHost != site || n >= len(v.Replies) {
		c.fail("missing controls at " + site)
	}
	c.tick("reply:" + v.Replies[n].ID)
}

func (c *campaign) utilityRow(id string) journalEntry {
	c.t.Helper()
	for _, row := range c.v.Quests {
		if row.ID == id {
			return row
		}
	}
	c.fail("missing lesson " + id)
	return journalEntry{}
}

func TestSeamBuilds(t *testing.T) {
	for i, home := range []string{"rook", "brin", "oren", "sol"} {
		t.Run(home, func(t *testing.T) {
			c := utilityPilot(t, home, "ward", i-1)
			before := c.f.tradeXP("Mining")
			if c.f.hasProfession("Mining") {
				t.Fatal("must start without Mining")
			}
			pilotSeam(c)
			if c.f.hasProfession("Mining") || c.f.tradeXP("Mining") != before {
				t.Fatal("leaked mining rights")
			}
		})
	}
}

func pilotSeam(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	id := "bell_tunnel_" + c.f.Lineup[c.f.Leader]
	c.acceptQuest(id)
	c.utilityUse("utility_seam_frame", 1)
	var answer string
	for _, site := range []string{"utility_seam_upper", "utility_seam_rib", "utility_seam_lower"} {
		if _, ok := c.v.Utility[site]; !ok {
			c.fail("hidden test face " + site)
		}
		c.utilityUse(site, 0)
		if strings.Contains(c.v.Message, "Three knocks answer") {
			answer = site
		}
	}
	if answer == "" || !strings.Contains(c.utilityRow(id).Description, "Three knocks answer") {
		c.fail("missing knocking clue")
	}
	c.utilityUse(answer, 0)
	if !c.utilityRow(id).Ready {
		c.fail("pipe not open")
	}
	c.visit("shaft")
	c.claim(id)
	count := c.f.count("moon_bandage")
	c.utilityUse("utility_seam_vault", 0)
	if c.f.count("moon_bandage") != count+2 || len(c.v.LootReceipt) == 0 || c.downs != 0 {
		c.fail("cache not recovered")
	}
	c.t.Logf("CL02.2 %s %.1fs minHP=%d%% kills=%d tube=%s", id, c.f.Elapsed-start, c.low, c.kills, answer)
}

func TestSeamRetry(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.unlock("brin")
	f.swap("brin")
	f.changeClass("brin:ward")
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	_, q, ok := f.currentUtility()
	if !ok || q.ID != "bell_tunnel_brin" {
		t.Fatal("missing stonebreaker", f.Lineup, f.hero("brin").ClassID)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not accepted")
	}
	choose := localResponder(t, &f, "utility_seam_")
	choose("frame", 0)
	if f.progress(q) != 0 {
		t.Fatal("unsafe brace")
	}
	choose("frame", 1)
	stale := choose("rib", 0)
	f = reloadOrders(t, f)
	f.reply(stale)
	if f.progress(q) != 2 {
		t.Fatal("duplicate face")
	}
	choose("lower", 0)
	choose("upper", 0)
	var pipe, other string
	for _, id := range []string{"rib", "lower", "upper"} {
		_, _, s, ok := f.utilityAt(f.place("utility_seam_" + id))
		if !ok {
			t.Fatal("missing face", id)
		}
		if s.Value == 2 {
			pipe = id
		} else {
			other = id
		}
	}
	choose(other, 0)
	choose(pipe, 1)
	choose(pipe, 2)
	if f.progress(q) != 4 {
		t.Fatal("wrong face or unsafe wedge")
	}
	choose(pipe, 0)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("not claimed")
	}
	for _, site := range []string{"orchard", "watch", "vault"} {
		stale = choose(site, 0)
		f = reloadOrders(t, f)
		f.reply(stale)
		if _, ok := f.siteAction(f.place("utility_seam_" + site)); ok {
			t.Fatal("reopened cache")
		}
	}
}
