package main

import (
	"strings"
	"testing"
)

func TestWeirSidePaths(t *testing.T) {
	f := fresh(t)
	for _, s := range f.world.Sites {
		if s.Kind != "side" || !strings.HasPrefix(s.ID, "side_shirts_") && !strings.HasPrefix(s.ID, "side_sieve_") {
			continue
		}
		start := f.story("alden").Start
		for _, to := range f.mesh.route(start, s.point) {
			if !f.mesh.clear(start, to) {
				t.Errorf("blocked %s at %v", s.ID, to)
			}
			start = to
		}
		if start.dist(s.point) > .01 {
			t.Errorf("unreachable %s got %v", s.ID, start)
		}
	}
}

func TestWeirSideGates(t *testing.T) {
	for _, q := range []struct {
		id, previous string
		level        int
	}{{"side_shirts", "shift_green", 3}, {"side_sieve", "shift_signs", 5}} {
		f := contractParty(t, "alden")
		target := "story:visit:alden:" + q.id
		if f.storyAction(target) {
			t.Fatal("offered before prerequisite", q.id)
		}
		f.questItem("done:"+q.previous, 1)
		f.Progress.XP = f.rules.Levels[q.level-2]
		f.rest(&f.Progress)
		if f.storyAction(target) {
			t.Fatal("level gate bypassed", q.id)
		}
		f.Progress.XP = f.rules.Levels[q.level-1]
		f.rest(&f.Progress)
		if !f.storyAction(target) || f.Pinned != q.id || len(f.path) != 0 {
			t.Fatal("expected invitation without walking", q.id)
		}
	}
}

func TestWeirSideIndependence(t *testing.T) {
	c := watchReturnParty(t)
	if c.v.QuestHosts["side_sieve_pell"] != "" {
		c.fail("supper opened before signs")
	}
	pilotWarningSigns(c)
	c.turn("story:leave")
	if len(c.f.sideInvitations("alden")) != 2 || c.f.pendingWatch("alden").ID != "shift_key" {
		c.fail("missing independent invitations")
	}
	c.turn("story:visit:alden:side_sieve")
	mill := newHomelandPilot(c, "H01", "alden", "side_sieve_", "pell", false)
	shirts := newHomelandPilot(c, "H01", "alden", "side_shirts_", "nan", false)
	mill.offer("side_sieve", 5)
	mill.say("grate", 0)
	for range 220 {
		if c.v.Side["side_sieve"].(millView).Left <= 0 {
			break
		}
		c.tick("")
	}
	if mill.row("side_sieve").Action != "use:side_sieve_grate" {
		c.fail("lost sieve not replaceable")
	}
	shirts.offer("side_shirts", 3)
	shirts.say("east", 1)
	shirts.say("west", 0)
	if _, ok := c.f.siteAction(c.f.place("side_shirts_road")); ok {
		c.fail("road inspection too early")
	}
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	c.turn("story:visit:alden:side_sieve")
	if c.v.Pinned != "side_sieve" || shirts.row("side_shirts").Action != "use:side_shirts_middle" {
		c.fail("one job overwrote the other")
	}
	mill.say("grate", 0)
	mill.say("wheel", 0)
	mill.say("bench", 0)
	stale := watchReturnReply(c, "side_sieve_bench", 0)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Question, "Spoiled") {
		c.fail("missing spoilage hint")
	}
	watchReturnReply(c, "side_sieve_bench", 1)
	c.turn(stale)
	if c.v.Side["side_sieve"].(millView).Sorted != 2 {
		c.fail("stale answer counted")
	}
	mill.say("bench", 0)
	before := c.f.count("mill_soup")
	mill.finish("side_sieve")
	if c.f.count("mill_soup") != before+1 || c.f.done("side_shirts") {
		c.fail("incorrect mill reward")
	}
	shirts.say("middle", 0)
	shirts.say("road", 0)
	if !strings.Contains(shirts.row("side_shirts").Action, "west") {
		c.fail("wrong shirt flagged")
	}
	shirts.say("west", 2)
	shirts.say("road", 0)
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	rows := c.f.sideInvitations("alden")
	if len(rows) != 1 || !rows[0].Ready || rows[0].ID != "side_shirts" {
		c.fail("lost turn-in")
	}
	c.turn(rows[0].Action)
	before = c.f.count("bandage")
	shirts.finish("side_shirts")
	if c.f.count("bandage") != before+2 {
		c.fail("wrong dressing count")
	}
	c.turn("story:leave")
	if len(c.f.sideInvitations("alden")) != 0 || c.f.pendingWatch("alden").ID != "shift_key" || c.f.storyAction(rows[0].Action) {
		c.fail("side job blocked the watch or paid twice")
	}
}

func TestWeirSideHoldForBags(t *testing.T) {
	c := watchReturnParty(t)
	f := c.f
	f.questItem("done:shift_signs", 1)
	f.questItem("accepted:side_sieve", 1)
	f.questItem("side_sieve_wheel", 1)
	f.questItem("side_sieve", 3)
	f.gainTrade("Cooking", 20)
	if f.tradeLevel("Cooking") < 5 {
		t.Fatal("missing trained cook")
	}
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	xp, count := f.Progress.XP, f.count("mill_soup")
	watchReturnReply(c, "side_sieve_pell", 0)
	if f.done("side_sieve") || f.count("mill_soup") != count || f.Progress.XP != xp || c.v.QuestHosts["side_sieve_pell"] != "ready" {
		t.Fatal("full bag dropped a reward")
	}
	f.Equipment = f.Equipment[:len(f.Equipment)-1]
	stale := watchReturnReply(c, "side_sieve_pell", 0)
	c.turn(stale)
	if f.count("mill_soup") != count+2 || !strings.Contains(f.PaidQuests["side_sieve"].Loot, "second serving") {
		t.Fatal("trained cook reward", f.PaidQuests["side_sieve"])
	}
}
