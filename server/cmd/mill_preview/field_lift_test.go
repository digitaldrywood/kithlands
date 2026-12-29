package main

import (
	"strings"
	"testing"
)

func TestLiftPaths(t *testing.T) {
	f := fresh(t)
	f.liftJobs().checkLocalPaths(t, "lift_kite_1", "lift_kite_2")
	if f.pendingLift("kest") != nil {
		t.Fatal("offer before the fish stall reopens")
	}
}
func TestLiftBallast(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "kest"))
	f.questItem("done:roost_martens", 1)
	row := f.pendingWatch("kest")
	if row == nil || row.ID != "lift_fee" || !row.Offer {
		t.Fatal("missing freight invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	answer := localResponder(t, &f, "lift_")
	answer("board", 0)
	answer("tally", 0)
	answer("bill", 0)
	answer("latch", 2)
	if f.Marks["lift_latch_fee"] != 0 {
		t.Fatal("accepted the wrong extra fee")
	}
	answer("latch", 0)
	answer("board", 1)
	answer("board", 0)
	if !f.liftState().Quill {
		t.Fatal("missing quill")
	}
	answer("board", 0)
	answer("winch", 0)
	answer("west", 0)
	if f.liftState().Readings[1] != 0 {
		t.Fatal("unread weight revealed")
	}
	answer("east", 0)
	w := f.liftState().Readings
	heavy, light := "west", "east"
	if w[1] > w[0] {
		heavy, light = light, heavy
	}
	answer(light, 0)
	if f.liftState().Released != 0 {
		t.Fatal("brake failed")
	}
	answer(heavy, 0)
	f = reloadOrders(t, f)
	if f.liftState().Readings != w || f.liftState().Released == 0 {
		t.Fatal("lost ballast progress")
	}
	answer(light, 0)
	answer("winch", 0)
	if f.liftState().Landed || f.foe("lift_kite_1") != nil {
		t.Fatal("platform fell")
	}
	for i, id := range f.lift.Kites {
		old := answer([]string{"winch", "pack"}[i], 1-i)
		f.reply(old)
		waitFor(t, f, func() bool { return f.foe(id) != nil })
		if f.foe(f.lift.Kites[1-i]) != nil {
			t.Fatal("both kites loose")
		}
		e := f.foe(id)
		f.hit(e, f.Leader, e.MaxHP*2, "strike")
		if f.liftState().Cleared != i+1 {
			t.Fatal("missing crew defense")
		}
	}
	n := len(f.Equipment)
	old := answer("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.PaidQuests["lift_ballast"].GearID != f.Equipment[n].ID {
		t.Fatal("lost or repeated boots")
	}
}
func TestLiftReturn(t *testing.T) {
	for i, name := range []string{"weight", "basket"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "kest"))
			for _, id := range []string{"roost_martens", "lift_fee", "lift_ballast"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:kest"})
			answer := localResponder(t, &f, "lift_")
			answer("board", 0)
			choices := f.liftTask(&f.lift.Quests[2], "lift_post")
			for j, lot := range f.lift.Deals {
				if !strings.Contains(choices.Choices[j], lot.label(f)) {
					t.Fatal("missing tariff preview", choices.Choices)
				}
			}
			answer("post", 1-i)
			answer("post", 1)
			if f.liftState().Tariff != 0 || f.Marks["lift_plan"] != 0 {
				t.Fatal("spent the tariff choice")
			}
			answer("post", i)
			confirm := f.liftTask(&f.lift.Quests[2], "lift_post")
			if !strings.Contains(confirm.Line, f.lift.Deals[i].label(f)) {
				t.Fatal("wrong deal at signature", confirm.Line)
			}
			answer("post", 0)
			if len(f.roostStock()) != 1 {
				t.Fatal("signature alone opened freight sales")
			}
			answer("pack", 2-i)
			if f.liftState().Carrying {
				t.Fatal("accepted alternative tariff")
			}
			answer("pack", 1+i)
			pulse(f, fieldCommand{Action: "story:leave"})
			f = reloadOrders(t, f)
			row := f.pendingWatch("kest")
			if row == nil || row.Progress != "Two baskets" {
				t.Fatal("missing cargo reminder", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			f.journalAction("tracking:off")
			if !f.liftState().Carrying || f.liftState().Tariff != 1+i {
				t.Fatal("lost cargo or tariff on return")
			}
			answer("lower", 1)
			if f.liftState().Sent {
				t.Fatal("overloaded hook")
			}
			answer("lower", 0)
			if _, ok := f.liftOption(f.place("lift_lower")); ok {
				t.Fatal("passenger service open before inspection")
			}
			answer("upper", 1)
			answer("post", 1)
			if f.Marks["lift_published"] != 0 {
				t.Fatal("charged passengers")
			}
			answer("post", 0)
			answer("board", 0)
			f = reloadOrders(t, f)
			if !f.HideObjective || !f.liftState().Open {
				t.Fatal("lost passenger service")
			}
			if lots := f.roostStock(); len(lots) != 2 || lots[1] != f.lift.Deals[i] {
				t.Fatal("lost market deal on return", lots)
			}
			old := answer("upper", 0)
			f.reply(old)
			if !f.near(f.place("lift_lower")) {
				t.Fatal("stale ride replay")
			}
			answer("lower", 0)
			if !f.near(f.place("lift_upper")) {
				t.Fatal("return trip failed")
			}
		})
	}
}

func TestLiftStall(t *testing.T) {
	for i, item := range []string{"flax", "trout"} {
		t.Run(item, func(t *testing.T) {
			f := contractParty(t, "kest")
			for _, id := range []string{"roost_martens", "lift_fee", "lift_ballast", "lift_tariff"} {
				f.questItem("done:"+id, 1)
			}
			f.Marks["lift_tariff"] = i + 1
			f = reloadOrders(t, f)
			pulse(f, fieldCommand{Action: "story:visit:kest"})
			lot := f.lift.Deals[i]
			m := f.material(item)
			if lot.Item != item || m.ID != item {
				t.Fatal("tariff offers the wrong goods", lot)
			}
			for id, market := range f.economy.Exchange.Markets {
				bid := f.localBid(m, id)
				ask, ok := f.ask(market, item)
				if lot.Count*bid >= lot.Price || ok && lot.Count*ask <= lot.Price {
					t.Fatalf("deal %+v vs %s bid %d ask %d", lot, id, bid, ask)
				}
			}
			for _, yard := range f.economy.Exchange.Works.Yards {
				if yard.Demand == item && yard.Bid*lot.Count >= lot.Price {
					t.Fatal("licensed yard repays entire bundle", yard.Merchant)
				}
			}
			discount := f.economy.Exchange.floors[item]*lot.Count - lot.Price
			for _, r := range f.economy.Recipes {
				units := r.Needs[item]
				if units == 0 || f.material(r.Output).ID != "" {
					continue
				}
				retail := f.recipeCost(r)
				if retail > 0 {
					piece := fieldItem{Value: retail}
					f.craftPrice(r, &piece)
					if piece.Value*lot.Count >= retail*lot.Count-discount*units {
						t.Fatal("repeatable craft and resale from discounted cargo", r.ID, lot)
					}
				}
			}
			f.RouteLoot = false
			for _, owner := range []string{f.Lineup[f.Leader], companyBag} {
				for range f.freeSpaces(owner) {
					f.rollGear("", 1)
					if owner != companyBag {
						f.Equipment[len(f.Equipment)-1].PackID = owner
					}
				}
			}
			f.setCount(item, 0)
			f.Gold = 3 * lot.Price
			shop := localResponder(t, &f, "roost_")
			stale := shop("fish", 1)
			f.visitRoost(f.place("roost_fish"))
			f.reply(stale)
			f.reply("reply:" + f.lift.Deals[1-i].quote(f))
			if f.Gold != 2*lot.Price || f.count(item) != lot.Count {
				t.Fatal("replayed purchase or wrong deal", f.Gold, f.count(item))
			}
			f = reloadOrders(t, f)
			shop("fish", 1)
			if f.Gold != lot.Price || f.count(item) != 2*lot.Count || !f.bagFull(companyBag) || !f.bagFull(f.Lineup[f.Leader]) {
				t.Fatal("material stack did not survive a full bag", f.Gold, f.count(item))
			}
			f.visitRoost(f.place("roost_fish"))
			f.Gold--
			f.reply("reply:" + lot.quote(f))
			if f.Gold != lot.Price-1 || f.count(item) != 2*lot.Count {
				t.Fatal("sold an unaffordable bundle")
			}
		})
	}
}

func TestLiftInvalidBundle(t *testing.T) {
	f := fresh(t)
	lot := &f.lift.Deals[0]
	lot.Price = 1
	if err := f.checkExchange(); err == nil || !strings.Contains(err.Error(), "tariff bundle repays") {
		t.Fatal("accepted a profitable tariff", err)
	}
	lot.Item = "unknown"
	if err := f.checkExchange(); err == nil || !strings.Contains(err.Error(), "invalid tariff bundle") {
		t.Fatal("accepted a missing tariff item", err)
	}
}

func TestLiftDive(t *testing.T) {
	f := contractParty(t, "kest")
	pulse(f, fieldCommand{Action: "story:visit:kest"})
	f.questItem("lift_unloading", 2)
	f.questItem("lift_cleared", 1)
	f.prepareKites()
	id := f.lift.Kites[1]
	f.Leader = striker
	f.warp(f.place(f.lift.Crew.Site).point)
	f.Formation = "spread"
	f.Cooldowns = map[string]float64{"guard": 5, "interrupt": 4}
	pulse(f, fieldCommand{Action: "engage:" + id})
	waitFor(t, f, func() bool { e := f.foe(id); return e != nil && liveBlast(e) })
	for _, dodge := range []bool{false, true} {
		s := reloadOrders(t, f)
		s.Attack = [3]float64{5, 5, 5}
		i, e := s.liveFoe(id)
		v := s.frame(false)
		if e == nil || v.Enemies[i].CastWarning == "" || e.Remaining < 2 || v.Party[s.Leader].ImpactDamage <= 0 {
			t.Fatal("dive warning lost on reload", i, s.Leader, s.Members, v.Party[s.Leader].ImpactDamage, e)
		}
		dive := e.Cast
		hp := s.Progress.HP
		for range 8 {
			v = pulse(s, fieldCommand{})
		}
		if dodge {
			exit := v.Party[s.Leader].DodgeExit
			if exit == nil {
				t.Fatal("no escape from dive")
			}
			pulse(s, fieldCommand{Formation: "spread", Go: true, point: *exit})
		}
		waitFor(t, s, func() bool { return !liveBlast(e) || e.Cast != dive })
		if dodge {
			if liveBlast(e) || s.Progress.HP != hp || e.Stun <= 0 {
				t.Fatal("clearing the dive should ground the kite", e.fieldCast, hp, s.Progress.HP, e.HP, e.Stun, s.Members, s.Leader)
			}
		} else if !liveBlast(e) || s.Progress.HP == hp || s.frame(false).Enemies[i].CastWarning == "" {
			t.Fatal("missing rigging sweep after a hit", e.fieldCast, hp, s.Progress.HP, e.HP, e.Stun, s.Members, s.Leader)
		}
	}
}
