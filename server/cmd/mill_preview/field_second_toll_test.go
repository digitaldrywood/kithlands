package main

import (
	"strings"
	"testing"
)

func TestSecondTollSites(t *testing.T) {
	f := fresh(t)
	for _, s := range f.world.Sites {
		if s.Kind != "toll" {
			continue
		}
		at := f.place("camp").point
		if f.inCoal(s.point) {
		at = f.place(coalHome).point
		} else if f.inMint(s.point) {
			at = f.place(mintReturn).point
		} else if f.wild.Reach.inside(s.point) {
			at = f.place("salt_back").point
		} else if s.point.X > 150 && s.point.X < 285 {
			at = f.place("vault_exit").point
		} else if f.wild.Wilderness.inside(s.point) {
			at = f.charterRegion().Arrival
		}
		for _, p := range f.mesh.route(at, s.point) {
			if !f.mesh.clear(at, p) {
				t.Errorf("blocked path to %s: %v to %v", s.ID, at, p)
			}
			at = p
		}
		if at.dist(s.point) > .01 {
			t.Errorf("unreachable site %s at %v, got %v", s.ID, s.point, at)
		}
	}
}

func TestSecondToll(t *testing.T) {
	for _, tc := range []struct {
		name         string
		watch, claim int
		interrupt    bool
	}{
		{"newcomer", 0, tollCrew, false}, {"families", 1, tollClerk, true}, {"boatmen", 2, tollClerk, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.questItem("shift_crew", tc.watch)
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			talk := func(id string) *councilCard {
				t.Helper()
				site := f.place(id)
				if _, ok := f.siteAction(site); !ok {
					t.Fatal("no action", id, f.Progress.Message)
				}
				f.warp(site.point)
				f.useSite(id)
				f.interact()
				c := f.conversation()
				if c == nil || f.detourHost != id {
					t.Fatal("no conversation", id, f.Progress.Message)
				}
				return c
			}
			choose := func(id string, n int) string {
				t.Helper()
				c := talk(id)
				if n >= len(c.Replies) {
					t.Fatalf("missing %s option %d: %+v", id, n, c)
				}
				action := "reply:" + c.Replies[n].ID
				f.reply(action)
				return action
			}
			for _, id := range []string{"toll_skiff", "toll_clerk"} {
				if c := talk(id); len(c.Replies) != 0 || c.Clue != f.secondToll.Greetings[id] || c.Reward != "" {
					t.Fatal("missing introduction or premature reward", id, c)
				}
			}
			if c := talk("toll_crew"); len(c.Replies) > 0 || !strings.Contains(c.Clue, f.secondToll.Accounts[tc.watch]) {
				t.Fatal("ignored level or watch history", c)
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			choose("toll_crew", 0)
			if _, ok := f.siteAction(f.place("toll_gate")); ok {
				t.Fatal("premature gate")
			}
			wrong := choose("toll_papers", 1)
			if f.Marks["work:toll_receipts"] != 0 || !strings.Contains(f.conversation().Question, f.secondToll.Hint) {
				t.Fatal("incorrect pair accepted or no hint")
			}
			choose("toll_papers", 0)
			f.reply(wrong)
			receipt := choose("toll_crew", 0)
			f.reply(receipt)
			if !f.done("toll_receipts") || f.Marks["accepted:toll_dock"] != 0 {
				t.Fatal("receipt hand-in failed or auto accepted next quest")
			}
			choose("toll_crew", 0)
			choose("toll_prints", 0)
			f = reloadOrders(t, f)
			guard := f.foe("toll_lookout")
			if guard == nil || !f.tollGuardActive() {
				t.Fatal("lookout missing after reload")
			}
			choose("toll_crates", 0)
			if tc.interrupt {
				f.warp(guard.point.add(point{X: 1}))
				waitFor(t, f, func() bool { return guard.Remaining > 0 })
				if f.Marks["work:toll_dock"] != 1 {
					t.Fatal("spotted hero kept cover")
				}
				pulse(f, fieldCommand{Target: guard.ID, Action: "interrupt"})
				pulse(f, fieldCommand{})
				if f.Marks["toll:interrupted"] != 1 || f.tollGuardActive() {
					t.Fatal("failed whistle interrupt", guard.Cast, f.Progress.Message)
				}
			} else {
				gate := f.place("toll_gate")
				pulse(f, fieldCommand{Go: true, point: gate.point})
				waitFor(t, f, func() bool { return f.near(gate) || f.inBattle() })
				if f.inBattle() || f.Marks["work:toll_dock"] != 2 {
					t.Fatal("cover path exposed", f.anchor(), f.Progress.Message)
				}
			}
			choose("toll_gate", 0)
			if f.Marks["toll:gate"] != 1 || f.foe("toll_lookout") != nil || (f.Marks["toll:snuck"] > 0) == tc.interrupt {
				t.Fatal("wrong gate outcome")
			}
			food := f.count("ration")
			payout := choose("toll_crew", 0)
			f.reply(payout)
			if f.count("ration") != food+2 || !f.done("toll_dock") {
				t.Fatal("missing or duplicate ration")
			}
			if f.activeLevel() < 4 && len(talk("toll_crew").Replies) > 0 {
				t.Fatal("early claimant choice")
			}
			f.Progress.XP = f.rules.Levels[3]
			f.rest(&f.Progress)
			if c := talk("toll_clerk"); len(c.Replies) != 0 || c.Clue != f.secondToll.Greetings["toll_clerk"] {
				t.Fatal("unaccepted claim exposed delivery", c)
			}
			choose("toll_crew", tc.claim-1)
			f = reloadOrders(t, f)
			frame := f.frame(false)
			if frame.QuestHosts["toll_crew"] != "ready" || frame.QuestHosts["toll_clerk"] != "ready" || f.Marks["toll:claimant"] != 0 {
				t.Fatal("both delivery options must remain open")
			}
			chosen, other := "toll_crew", "toll_clerk"
			if tc.claim == tollClerk {
				chosen, other = other, chosen
			}
			payout = choose(chosen, 0)
			xp := f.Progress.XP
			f = reloadOrders(t, f)
			f.reply(payout)
			if !f.done("toll_claim") || f.Marks["toll:claimant"] != tc.claim || f.Progress.XP != xp || f.done("levy") {
				t.Fatal("claim did not survive independently of levy")
			}
			if c := talk(other); len(c.Replies) != 0 || c.Clue != f.secondToll.After[other] {
				t.Fatal("second delivery available or missing reaction", c)
			}
			gold := f.Gold
			if tc.claim == tollCrew {
				choose("toll_crew", 0)
				if !f.near(f.place("toll_skiff")) || f.Gold != gold {
					t.Fatal("missing boat passage")
				}
				choose("toll_skiff", 0)
				if !f.near(f.place("toll_crew")) || f.Gold != gold {
					t.Fatal("missing return passage")
				}
				if _, ok := f.siteAction(f.place("toll_records")); ok {
					t.Fatal("records unlocked without key")
				}
			} else {
				refund := choose("toll_records", 0)
				f = reloadOrders(t, f)
				talk("toll_records")
				f.reply(refund)
				if f.Gold != gold+f.secondToll.Refund {
					t.Fatal("missing or duplicate refund")
				}
				if c := talk("toll_skiff"); len(c.Replies) != 0 || c.Clue != f.secondToll.After["toll_skiff"] {
					t.Fatal("boat unlocked without crew or missing reaction", c)
				}
			}
		})
	}
}

func TestSecondTollBoarding(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	ferry := f.place("roads")
	if host := f.hostAt(ferry.point); host.ID != "" {
		t.Fatal("ferry click intercepted by", host.ID)
	}
	pulse(f, fieldCommand{Go: true, point: ferry.point})
	waitFor(t, f, func() bool { return f.near(ferry) })
}

func TestFerryAccessFromCamp(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.questItem(passage, 1)
	f.questItem(deltaDone, 1)
	for _, q := range f.secondToll.Quests {
		f.questItem("done:"+q.ID, 1)
	}
	f.questItem("toll:claimant", tollCrew)
	for _, id := range []string{"roads", "camp", "millrace", "frog_mooring", "mint"} {
		if host := f.hostAt(f.place(id).point); host.ID == "toll_crew" {
			t.Fatal("Nessa intercepts", id)
		}
	}
	for _, shape := range []string{"wedge", "spread", "column"} {
		f.Formation = shape
		for leader := range 3 {
			f.Leader = leader
			f.warpInFormation(f.place("camp").point)
			if !f.near(f.place("camp")) {
				t.Fatal("camp blocked")
			}
			approach := func(id string) {
				t.Helper()
				pulse(f, fieldCommand{Go: true, point: f.place(id).point})
				waitFor(t, f, func() bool { return len(f.path) == 0 })
				v := pulse(f, fieldCommand{})
				if len(v.Nearby) == 0 || v.Nearby[0].ID != id {
					t.Fatalf("%s leader %d at %v wanted %s, got %v", shape, leader, f.anchor(), id, v.Nearby)
				}
				pulse(f, fieldCommand{Action: "use:" + v.Nearby[0].ID})
			}
			approach("toll_crew")
			f.reply("reply:toll:toll_crew:sail")
			checkLanding(t, f, f.place("toll_skiff").point)
			f.visitToll(f.place("toll_skiff"))
			f.reply("reply:toll:toll_skiff:sail")
			checkLanding(t, f, f.place("toll_crew").point)
			approach("roads")
			checkLanding(t, f, f.wild.Regions[0].Arrival)
			approach("brine_back")
			checkLanding(t, f, f.place("roads").point)
			approach("camp")
			if !f.near(f.place("camp")) {
				t.Fatal("could not return to camp")
			}
		}
	}
}
