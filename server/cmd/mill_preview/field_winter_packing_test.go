package main

import (
	"strings"
	"testing"
)

func TestWinterPacking(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	f.Gold = 20
	f.setCount("ration", 1)
	f.setCount("water", 1)
	f.setCount("red_pear", 1)
	f.setCount("bandage", 3)
	for _, stop := range []struct{ host, task, town string }{
		{"rowan_watch", "rowan_watch", "rowan"},
		{"clinker_watch", "clinker_watch", "clinker"},
		{"load_carter", "load_coke", "clinker"},
		{"rime_watch", "rime_watch", "rime"},
		{"load_steward", "load_wick", "rime"},
		{"pass_packer", passKit, "rime"},
	} {
		if stop.host == "load_steward" {
			f.questItem("done:load_coke", 1)
			f.questItem("done:load_valve", 1)
		}
		host, shop := f.place(stop.host), f.place(stop.town+"_trade")
		f.warp(host.point)
		page := f.questPage(questMeeting{host: host.ID, selected: stop.task})
		if page == nil || page.Selected != stop.task || page.Errand == nil || page.Errand.Status != "offer" {
			t.Fatalf("missing %s offer", stop.task)
		}
		tip := page.Errand.Work
		if !strings.Contains(tip, "5 meals (2 on hand)") || !strings.Contains(tip, shop.Name) || !strings.Contains(tip, compassDirection(host.point, shop.point)) || !strings.Contains(tip, "Trail ration 1g") {
			t.Fatalf("%s advice %q", host.ID, tip)
		}
		if len(f.mesh.route(host.point, shop.point)) == 0 {
			t.Fatalf("unreachable %s", shop.ID)
		}
	}
	steward := f.place("load_steward")
	f.warp(steward.point)
	f.economy.Exchange.Markets["rime_trade"].Ask["ration"] = 3
	f.questItem("accepted:load_wick", 1)
	page := f.questPage(questMeeting{host: steward.ID, selected: "load_wick"})
	if page == nil || page.Errand == nil || page.Errand.Status != "active" || !strings.Contains(page.Errand.Work, "Trail ration 3g") {
		t.Fatal("active errand lost current market price")
	}
	f.questItem("cargo:load_wick", 2)
	page = f.questPage(questMeeting{host: steward.ID, selected: "load_wick"})
	if page == nil || page.Errand == nil || page.Errand.Status != "ready" || page.Errand.Work != "" {
		t.Fatal("packing advice on delivery")
	}
	f.setCount("brook_skewer", 3)
	if tip := f.winterPackingAdvice(steward); tip != "" {
		t.Fatal("already stocked", tip)
	}
	f.setCount("water", 0)
	if tip := f.winterPackingAdvice(steward); !strings.Contains(tip, "Spring water 1g") {
		t.Fatal("missing drink", tip)
	}
	f.setCount("honey_tea", 1)
	if tip := f.winterPackingAdvice(steward); tip != "" {
		t.Fatal("tea ignored", tip)
	}
	f.setCount("ration", 0)
	f.Gold = 0
	if tip := f.winterPackingAdvice(steward); !strings.Contains(tip, f.place("rime_camp").Name) {
		t.Fatal("missing free rest", tip)
	}
	if tip := f.winterPackingAdvice(f.place("market")); tip != "" {
		t.Fatal("unrelated place", tip)
	}
	party := marchingTrio(t)
	if tip := party.winterPackingAdvice(steward); tip != "" {
		t.Fatal("party advice", tip)
	}
}

func TestPassMealStop(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	f.Gold = 20
	stock := f.secondToll.cargo.Provisions
	f.setCount(stock.Food, 0)
	host := f.secondToll.freight.Jobs[0].Quest.NPC
	f.warpInFormation(f.place(host).point)
	c := &campaign{t: t, f: f, v: f.frame(false), walkQuests: true, dodgeWarnings: true, provisioned: true, low: 100}
	p := &pilgrimage{campaign: c, continuous: true}
	c.acceptQuest(passKit)
	page := f.questPage(questMeeting{host: host, selected: passKit})
	if page == nil || page.Errand == nil || page.Errand.Status != "active" || !strings.Contains(page.Errand.Work, f.place("rime_trade").Name) {
		t.Fatal("no resupply directions at the pass")
	}
	before := f.Gold
	p.packWinterMeals(host)
	price, ok := f.ask(f.economy.Exchange.Markets["rime_trade"], stock.Food)
	if !ok || f.count(stock.Food) != stock.Meals || before-f.Gold != price*stock.Meals || f.Pinned != passKit {
		t.Fatal("lost shopping cost or objective")
	}
	p.packWinterMeals(host)
	if f.count(stock.Food) != stock.Meals || before-f.Gold != price*stock.Meals {
		t.Fatal("bought duplicate supplies")
	}
	full := f.member(f.Progress, f.Leader).MaxHP
	f.Progress.HP[f.Leader] = full * 3 / 4
	c.tick("")
	c.catchBreath()
	if f.Progress.HP[f.Leader] != full || f.count(stock.Food) != stock.Meals-1 || c.v.Combat {
		t.Fatal("walked into the next fight without eating")
	}
}
