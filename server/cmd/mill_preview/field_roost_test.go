package main

import (
	"strings"
	"testing"
)

func TestRoostPaths(t *testing.T) {
	f := fresh(t)
	for _, site := range f.world.Sites {
		if site.Kind != "roost" {
			continue
		}
		if _, ok := f.roostOption(site); ok {
			t.Fatal("market open outside the High Pines", site.ID)
		}
		from := f.story("kest").Start
		for _, to := range f.mesh.route(from, site.point) {
			if !f.mesh.clear(from, to) {
				t.Errorf("blocked route to %s from %v to %v", site.ID, from, to)
			}
			from = to
		}
		if from.dist(site.point) > .01 {
			t.Errorf("unreachable %s at %v", site.ID, site.point)
		}
	}
	wheel, hook := f.place("roost_wheel").point, f.place("roost_hook").point
	if f.mesh.clear(wheel, hook) || len(f.mesh.route(wheel, hook)) < 3 {
		t.Fatal("switchback is missing")
	}
}

func TestRoostReturn(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "kest"))
	pulse(f, fieldCommand{Action: "story:visit:kest"})
	useSite := func(id string) {
		t.Helper()
		s := f.place("roost_" + id)
		f.warp(s.point)
		f.useSite(s.ID)
		f.interact()
	}
	answer := func(id string, i int) string {
		t.Helper()
		useSite(id)
		card := f.conversation()
		if card == nil || len(card.Replies) <= i || f.detourHost != "roost_"+id {
			t.Fatalf("missing reply %s: %+v", id, card)
		}
		action := "reply:" + card.Replies[i].ID
		f.reply(action)
		return action
	}
	answer("ledger", 0)
	labels := []string{"oats", "wool", "fish"}
	heavy := f.roostIndex()
	answer("oats", (heavy+1)%3)
	if f.roostState().Weighed != 0 {
		t.Fatal("accepted wrong tare")
	}
	replay := answer("oats", heavy)
	f.reply(replay)
	if f.roostState().Weighed != 1 {
		t.Fatal("counted same basket twice")
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("kest")
	if row == nil || row.Progress != "1 / 3 baskets" || !strings.Contains(row.Description, "Oats · manifest") {
		t.Fatal("lost scale reading", row)
	}
	if v := pulse(f, fieldCommand{Action: row.Action}); v.Guidance != "roost_stones" || v.QuestHosts["roost_ledger"] != "active" || len(v.Path) != 0 {
		t.Fatal("camp reminder missed the market", v.Message)
	}
	answer("fish", (heavy+2)%3)
	answer("wool", (heavy+1)%3)
	check := f.roostJobs().row(&f.roost.Quests[0])
	if check.Action != "use:roost_wool" || check.Objective != f.roost.Compare {
		t.Fatal("expected a neutral comparison point", check)
	}
	oldGuess := answer("oats", (heavy+1)%3)
	if card := f.conversation(); card == nil || card.Question != f.roost.Hint || !strings.Contains(card.Clue, f.roostReading(heavy)) || f.Marks["roost_identified"] != 0 {
		t.Fatal("a wrong accusation lost the readings or opened a seal", card)
	}
	answer("fish", heavy)
	f = reloadOrders(t, f)
	useSite(labels[heavy])
	f.reply(oldGuess)
	if f.roostState().Opened != "" || f.Marks["roost_identified"] != 1 {
		t.Fatal("lost the deduction or accepted an old answer")
	}
	useSite(labels[(heavy+1)%3])
	if card := f.conversation(); card == nil || len(card.Replies) != 0 || f.roostState().Opened != "" {
		t.Fatal("broke a light basket seal")
	}
	answer(labels[heavy], 0)
	food := f.count("ration")
	replay = answer("ledger", 0)
	f.reply(replay)
	if f.count("ration") != food+2 || !strings.Contains(f.PaidQuests["roost_stones"].Loot, "weight") {
		t.Fatal("missing or duplicate rations")
	}
	answer("ledger", 0)
	f.Leader = tank
	f.Studies = map[string]heroStudy{}
	if f.roostSight() {
		t.Fatal("untrained visitor skipped the spyglass")
	}
	f.Studies[f.Lineup[tank]] = heroStudy{Practice: map[string]int{"Fishing": 1}}
	if !f.roostSight() {
		t.Fatal("fishing did not reveal snag")
	}
	delete(f.Studies, f.Lineup[tank])
	answer("glass", 0)
	if f.roostState().Spotted {
		t.Fatal("wrong hook counted")
	}
	answer("glass", 1)
	answer("wheel", 1)
	answer("hook", 1)
	if f.roostState().Imprint {
		t.Fatal("smooth wax accepted")
	}
	answer("hook", 0)
	flax := f.count("flax")
	answer("ledger", 0)
	if f.count("flax") != flax+3 || !strings.Contains(f.PaidQuests["roost_hookprint"].Loot, "impression") {
		t.Fatal("missing flax or impression")
	}
	answer("ledger", 0)
	f.journalAction("tracking:off")
	answer("fish", 0)
	answer("decoy", 0)
	wrong := "east"
	if f.roostState().Side == "east" {
		wrong = "west"
	}
	useSite(wrong)
	if v := f.roostState(); v.Hung || v.Driven != 0 || v.Seconds != 0 {
		t.Fatal("wrong clapper drove a marten away", v)
	}
	answer("decoy", 0)
	useSite(f.roostState().Side)
	before := f.roostState()
	f = reloadOrders(t, f)
	if v := f.roostState(); v != before || v.Driven != 1 || v.Seconds <= 0 || !f.HideObjective {
		t.Fatal("lost active chase on reload", v)
	}
	waitFor(t, f, func() bool { return f.roostState().Seconds == 0 })
	if v := f.roostState(); v.Driven != 1 || v.Hung || v.Latched {
		t.Fatal("timeout discarded the first catch", v)
	}
	answer("decoy", 0)
	useSite(f.roostState().Side)
	answer("fish", 0)
	if f.roostState().Latched {
		t.Fatal("wrong pin fitted")
	}
	answer("fish", 1)
	if f.roostShop("roost_fish") {
		t.Fatal("market opened before reporting to Sen")
	}
	answer("ledger", 0)
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	if next := f.pendingWatch("kest"); next == nil || next.ID != "lift_fee" || !next.Offer || next.Level != 4 || f.frame(false).Roost != nil || f.roostShop("roost_fish") {
		t.Fatal("expected level four invitation after roost closed")
	}
	v := pulse(f, fieldCommand{Action: "story:visit:kest"})
	if v.Roost == nil || !v.Roost.Latched || !v.Roost.Reopened || v.QuestHosts["roost_ledger"] != "" || !v.HideObjective {
		t.Fatal("market closed on return", v.Message, v.Roost)
	}
	cost := f.economy.Vendor["trout"]
	f.Gold = cost - 1
	useSite("fish")
	if card := f.conversation(); card == nil || len(card.Replies) != 0 {
		t.Fatal("sold trout without enough gold")
	}
	f.Gold = cost * 2
	fish := f.count("trout")
	buy := answer("fish", 0)
	useSite("fish")
	f.reply(buy)
	if f.count("trout") != fish+1 || f.Gold != cost {
		t.Fatal("stale purchase changed bag or gold")
	}
}
