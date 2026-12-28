package main

import (
	"slices"
	"testing"
)

func TestWagePaths(t *testing.T) {
	f := fresh(t)
	f.wageJobs().checkLocalPaths(t, f.wage.Enemy)
	if f.pendingWage("sol") != nil || !slices.Contains(f.economy.Artifice.Stations, f.wage.Station) || f.material(f.wage.Quests[0].Item).Value >= f.wage.Price {
		t.Fatal("invalid service or premature invitation")
	}
}

func TestWageHours(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "sol"))
	f.questItem("done:assay_tin", 1)
	row := f.pendingWatch("sol")
	if row == nil || row.ID != "wage_hours" || !row.Offer {
		t.Fatal("missing debt invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	say := localResponder(t, &f, "wage_")
	say("board", 0)
	old := say("veteran", 0)
	f.reply(old)
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row = f.pendingWatch("sol")
	if row == nil || row.Progress != "1 / 2 accounts" {
		t.Fatal("lost account", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	say("cook", 0)
	say("rota", 2)
	if f.wageState().Recorded {
		t.Fatal("double shift accepted")
	}
	say("rota", 1)
	n := f.count("mill_soup")
	old = say("board", 0)
	f.reply(old)
	if f.count("mill_soup") != n+2 {
		t.Fatal("missing or repeated meal")
	}
	say("board", 0)
	if _, ok := f.wageOption(f.place("wage_gate")); ok {
		t.Fatal("gate before guard")
	}
	say("guard", 0)
	say("gate", 0)
	if f.foe(f.wage.Enemy) != nil {
		t.Fatal("unsafe release")
	}
	say("gate", 1)
	f = reloadOrders(t, f)
	if f.foe(f.wage.Enemy) == nil {
		t.Fatal("missing thief on reload")
	}
	if _, ok := f.wageOption(f.place("wage_press")); ok {
		t.Fatal("press before thief")
	}
}

func TestWageCounter(t *testing.T) {
	for i, name := range []string{"table", "stall"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "sol"))
			for _, id := range []string{"assay_tin", "wage_hours", "wage_token"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:sol"})
			say := localResponder(t, &f, "wage_")
			say("board", 0)
			say("court", 1)
			say("court", 1-i)
			say("court", 1)
			if f.wageState().Service != 0 {
				t.Fatal("premature service")
			}
			say("court", i)
			say("court", 0)
			if i == 0 {
				say("cook", 0)
			} else {
				say("door", 1)
			}
			say("counter", 1-i)
			if _, ok := f.wageOption(f.place("wage_steward")); ok {
				t.Fatal("opened before turn-in")
			}
			say("board", 0)
			f = reloadOrders(t, f)
			if !f.wageState().Open || f.wageState().Service != i+1 {
				t.Fatal("lost service")
			}
			f.Gold = 0
			f.warp(f.place("wage_steward").point)
			f.visitWage(f.place("wage_steward"))
			card := f.wageCard()
			if card == nil || len(card.Replies) > 0 {
				t.Fatal("allowed unpaid order")
			}
			f.Gold = 30
			n := f.count("mill_soup")
			if i == 0 {
				old := say("counter", 0)
				f.reply(old)
				if f.Gold != 30-f.wage.Price || f.count("mill_soup") != n+1 {
					t.Fatal("missing or repeated bowl")
				}
				return
			}
			for j := range f.Equipment {
				f.Equipment[j].Equipped = false
			}
			item := &f.Equipment[0]
			item.Equipped = true
			item.OwnerID = f.Lineup[f.Leader]
			cost := f.economy.Artifice.Upgrades[0]
			for key, need := range cost.Needs {
				f.give(key, need)
			}
			old := say("steward", 0)
			f.reply(old)
			if f.Gold != 30-cost.Gold || f.Equipment[0].Upgrade != 1 || f.count("mill_soup") != n {
				t.Fatal("missing or repeated reinforcement", f.Progress.Message)
			}
		})
	}
}
