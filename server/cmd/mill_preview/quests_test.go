package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func overlappingOrders(t *testing.T, village, companion string) (*fieldSession, questDef, questDef) {
	t.Helper()
	f := fresh(t)
	var local, personal questDef
	for _, q := range f.questBook {
		if q.ID == village {
			local = q
		}
	}
	for _, q := range f.memories {
		if q.ID == companion {
			personal = q
		}
	}
	if local.Event == "" || personal.Event != local.Event {
		t.Fatal("expected two orders for the same recipe")
	}
	id := personal.Companion
	f.unlock(id)
	f.Chapters = map[string]int{id: len(f.story(id).Steps)}
	f.questItem("done:"+memoryID(id, 0), 1)
	if personal.After != "opening" {
		f.questItem("done:"+personal.After, 1)
	}
	for _, q := range []questDef{local, personal} {
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("could not accept", q.ID)
		}
	}
	return f, local, personal
}

func TestOverlappingOrders(t *testing.T) {
	for _, tc := range []struct{ village, companion string }{
		{"soup", "bond_alden_3"}, {"brew", "bond_fenn_2"},
	} {
		t.Run(tc.village, func(t *testing.T) {
			f, local, personal := overlappingOrders(t, tc.village, tc.companion)
			r, ok := f.questRecipe(local)
			if !ok {
				t.Fatal("missing recipe")
			}
			for item, n := range r.Needs {
				f.setCount(item, n*3)
			}
			makeOne := func(village, memory int) {
				t.Helper()
				f.warp(f.place(local.To).point)
				pulse(f, fieldCommand{Action: "make:" + r.ID})
				if f.progress(local) != village || f.progress(personal) != memory || f.Marks[local.Event] != village+memory {
					t.Fatalf("wanted %d/%d batches, got %d/%d after %s", village, memory, f.progress(local), f.progress(personal), f.Progress.Message)
				}
				for item, n := range r.Needs {
					if f.count(item) != n*(3-village-memory) {
						t.Fatal("incorrect material cost", item)
					}
				}
			}
			makeOne(0, 1)
			f = reloadOrders(t, f)
			if f.Pinned != personal.ID || f.progress(local) != 0 || f.progress(personal) != 1 {
				t.Fatal("reload reassigned a batch")
			}
			pulse(f, fieldCommand{Action: "pin:" + local.ID})
			makeOne(1, 1)
			view := pulse(f, fieldCommand{})
			if !slices.ContainsFunc(view.Recipes, func(recipe fieldRecipe) bool {
				return recipe.ID == r.ID && strings.HasPrefix(recipe.Description, "Next batch for "+personal.Name)
			}) {
				t.Fatal("missing next recipient after village order filled")
			}
			makeOne(1, 2)
			if f.done(local.ID) || f.done(personal.ID) {
				t.Fatal("crafting must leave both rewards with their hosts")
			}
		})
	}
}

func TestCraftOrderPriority(t *testing.T) {
	f, local, personal := overlappingOrders(t, "soup", "bond_alden_3")
	r, _ := f.questRecipe(local)
	for id, n := range r.Needs {
		f.setCount(id, n*3)
	}
	f.warp(f.place(local.To).point)
	check := func(first, second questDef) {
		t.Helper()
		view := pulse(f, fieldCommand{Action: "pin:" + first.ID})
		hint := "Next batch for " + first.Name
		if !slices.ContainsFunc(view.Recipes, func(recipe fieldRecipe) bool {
			return recipe.ID == r.ID && strings.HasPrefix(recipe.Description, hint)
		}) {
			t.Fatal("missing workshop priority", hint)
		}
		if !slices.ContainsFunc(view.Quests, func(q journalEntry) bool {
			return q.ID == second.ID && strings.Contains(q.Description, hint) && strings.Contains(q.Description, "Pin this quest")
		}) {
			t.Fatal("missing journal priority", hint)
		}
	}
	check(local, personal)
	check(personal, local)
	f.Home = &homeTeam{}
	f.questItem(local.Event, 1)
	if f.progress(personal) != 0 || f.progress(local) != 1 {
		t.Fatal("paused companion received the batch")
	}
}

func TestCraftOrderCommission(t *testing.T) {
	f, local, personal := overlappingOrders(t, "brew", "bond_fenn_2")
	f.openSchool()
	r, ok := f.commissionRecipe(local)
	if !ok || f.Pinned != personal.ID {
		t.Fatal("expected untrained village order and pinned companion")
	}
	f.Gold = local.Commission
	for id, n := range r.Needs {
		f.setCount(id, n)
	}
	f.warp(f.place(local.NPC).point)
	if !f.openQuestHost(local.NPC) {
		t.Fatal("missing village host")
	}
	f.reply("reply:topic:" + local.ID)
	card := f.conversation()
	if card == nil || !strings.Contains(card.Question, personal.Name) || len(card.Replies) == 0 {
		t.Fatal("missing competing commission warning")
	}
	f.reply("reply:commission:" + local.ID + ":0")
	if f.progress(local) != 0 || f.Gold != local.Commission {
		t.Fatal("commission bypassed supply review")
	}
	f.reply("reply:" + card.Replies[0].ID)
	if f.progress(local) != 1 || f.progress(personal) != 0 || f.Gold != 0 || f.Marks[local.Event] != 0 {
		t.Fatal("commission must pay only the chosen order")
	}
}

func TestCraftOrderOverflow(t *testing.T) {
	f, local, personal := overlappingOrders(t, "soup", "bond_alden_3")
	f.journalAction("pin:auto")
	f.questItem(local.Event, 2)
	if f.progress(local) != 1 || f.progress(personal) != 1 {
		t.Fatal("expected one batch per order")
	}
	f.questItem(local.Event, 3)
	if f.progress(personal) != 2 || f.Marks[local.Event] != 5 {
		t.Fatal("craft history must include extra batches")
	}
}

func TestCraftBudgetReservesIngredients(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Gold = 0
	f.setCount("mint", 0)
	r, ok := f.questRecipe(questDef{Event: "craft:broth"})
	if !ok {
		t.Fatal("missing broth recipe")
	}
	hint := f.craftBudget(r, 0).text
	if !strings.Contains(hint, "5 short") || !strings.Contains(hint, "Brown trout ×2 near Pine Trail") || strings.Contains(hint, "Brook trout") {
		t.Fatal("expected to keep the fish needed for cooking", hint)
	}
	f.schoolAction("learn:Herbalism")
	if hint := f.craftBudget(r, 0).text; hint != "" {
		t.Fatal("herbalists can gather both ingredients", hint)
	}
}

func TestCommissionPartialCatch(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Gold = 4
	for _, id := range []string{"mint", "sage", "pike"} {
		f.setCount(id, 0)
	}
	f.setCount("brook", 1)
	f.setCount("trout", 1)
	r, ok := f.questRecipe(questDef{Event: "craft:brew"})
	if !ok {
		t.Fatal("missing brew recipe")
	}
	b := f.craftBudget(r, 2)
	if b.sale != "" || b.destination != "camp" || !strings.Contains(b.text, "Catch Brook trout ×1") || !strings.Contains(b.text, "Sell Brown trout ×1") || !strings.Contains(b.text, "Sell Brook trout ×2") {
		t.Fatal("expected to fish only for the uncovered two gold", b)
	}
	f.give("brook", 1)
	ready := f.craftBudget(r, 2)
	if ready.destination != "market" || ready.sale != "brook" || !strings.HasSuffix(b.text, strings.SplitN(ready.text, "\n", 2)[1]) {
		t.Fatal("market directions diverged from the plan", b, ready)
	}
}

func TestCommissionSpareCatch(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Gold = 7
	for _, id := range []string{"mint", "sage", "brook", "trout", "pike"} {
		f.setCount(id, 0)
	}
	r, ok := f.questRecipe(questDef{Event: "craft:brew"})
	if !ok {
		t.Fatal("missing brew recipe")
	}
	f.setCount("brook", 1)
	f.setCount("trout", 1)
	if b := f.craftBudget(r, 2); b.sale != "brook" || !strings.Contains(b.text, "Brown trout") {
		t.Fatal("both fish together cover the six gold", b)
	}
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:soup") {
		t.Fatal("could not accept the kitchen order")
	}
	if b := f.craftBudget(r, 2); b.sale != "" || !strings.Contains(b.text, "Catch Brown trout ×1") {
		t.Fatal("keep the brook trout for soup", b)
	}
	f.setCount("pike", 1)
	if b := f.craftBudget(r, 2); b.sale != "pike" || b.destination != "market" || strings.Contains(b.text, "Catch ") {
		t.Fatal("the pike covers the entire shortfall", b)
	}
	f.setCount("pike", 0)
	f.setCount("brook", 2)
	if b := f.craftBudget(r, 2); b.sale != "brook" || !strings.Contains(b.text, "Brook trout ×1") {
		t.Fatal("sell only the extra brook trout", b)
	}
	f.warp(f.place("market").point)
	pulse(f, fieldCommand{Action: "sell:brook"})
	if b := f.craftBudget(r, 2); b.sale != "trout" || f.count("brook") != 1 {
		t.Fatal("switch to brown trout after selling the extra brook trout", b)
	}
	pulse(f, fieldCommand{Action: "sell:trout"})
	if b := f.craftBudget(r, 2); b.sale != "" || b.destination != "" || f.Gold != 14 || f.count("brook") != 1 {
		t.Fatal("stop after covering the cost", b)
	}
}

func TestCraftBudgetGardenYield(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Gold = 30
	f.setCount("sage", 1)
	r := fieldRecipe{Needs: map[string]int{"sage": 4}}
	f.Beds["farm"] = farmBed{ID: "sage", Due: f.Elapsed + 30}
	f.Beds["plot"] = farmBed{ID: "apple", Due: f.Elapsed}
	if b := f.craftBudget(r, 2); !strings.Contains(b.text, "8 gold (6 supplies + 2 fee)") {
		t.Fatal("expected to buy only the shortfall", b)
	}
	f.Beds["orchard"] = farmBed{ID: "sage", Due: f.Elapsed}
	if b := f.craftBudget(r, 2); !strings.Contains(b.text, "Commission fee · 2 gold") || f.stocked(r) {
		t.Fatal("incorrect forecast or unharvested stock", b)
	}
}

func competingTopics(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.openSchool()
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") || !f.questAction("quest:accept:brew") {
		t.Fatal("missing Tess quests")
	}
	f.setCount("flax", 2)
	weavePatch(t, f)
	f.setCount("mint", 1)
	f.setCount("sage", 1)
	f.Gold = 2
	f.Pinned = "brew"
	return f
}

func alchemistOrder(t *testing.T) *fieldSession {
	t.Helper()
	f := competingTopics(t)
	f.unlock("mira")
	f.Studies["mira"] = heroStudy{Primaries: []string{"Alchemy"}}
	f.warp(f.place("farmer").point)
	return f
}

func TestCommissionCrafter(t *testing.T) {
	const action = "reply:crafter:brew:mira"
	f := alchemistOrder(t)
	f.Pinned = "cloth"
	if !f.openQuestTopic("brew") {
		t.Fatal("could not discuss the order")
	}
	card := f.hostCard()
	if len(card.Replies) != 2 || card.Replies[0].ID != "commission:brew:0" || "reply:"+card.Replies[1].ID != action || !strings.Contains(card.Replies[1].Preview, "Juniper Apothecary") {
		t.Fatal("missing choice", card.Replies)
	}
	if !strings.Contains(card.Errand.Work, "Supplies in your bags") || strings.Contains(card.Question, "gold") {
		t.Fatal("commission presented as mandatory", card.Question, card.Errand.Work)
	}
	f.setCount("sage", 0)
	f.hostReply(card, action)
	f.setCount("sage", 1)
	f.Progress.HP[1] = 0
	f.hostReply(card, action)
	if f.Leader != 0 || f.Pinned != "cloth" {
		t.Fatal("invalid handoff")
	}
	f.Progress.HP[1] = 10
	f.Gold = 0
	f.HideObjective = true
	if rows := f.hostCard().Replies; len(rows) != 1 || "reply:"+rows[0].ID != action {
		t.Fatal("crafting was gated by commission fee", rows)
	}
	f.reply(action)
	if f.Lineup[f.Leader] != "mira" || f.Pinned != "brew" || f.HideObjective || f.meeting.host != "" || len(f.path) != 0 || f.Gold != 0 || f.count("sage") != 1 || f.count("mint") != 1 || f.Marks["order:brew"] != 0 {
		t.Fatal("unexpected switch outcome", f.Leader, f.Pinned, f.Progress.Message)
	}
	f = reloadOrders(t, f)
	if f.Pinned != "brew" || f.Lineup[f.Leader] != "mira" {
		t.Fatal("lost the crafter on reload")
	}
	f.warp(f.place("distillery").point)
	pulse(f, fieldCommand{Action: "make:brew"})
	if f.Marks["order:brew"] != 1 || f.Gold != 0 || f.count("sage") != 0 || f.count("mint") != 0 {
		t.Fatal("manual batch did not fill the order", f.Progress.Message)
	}
}

func TestCommissionCompetingOrders(t *testing.T) {
	for _, companion := range []bool{true, false} {
		f, local, personal := overlappingOrders(t, "brew", "bond_fenn_2")
		selected, other := local, personal
		if companion {
			selected, other = personal, local
		}
		f.openSchool()
		f.Studies["fenn"] = heroStudy{Primaries: []string{"Alchemy"}}
		f.Gold = 5
		f.setCount("mint", 1)
		f.setCount("sage", 1)
		f.Pinned = other.ID
		f.warp(f.place(selected.NPC).point)
		if !f.openQuestTopic(selected.ID) {
			t.Fatal("missing order", selected.ID)
		}
		card := f.hostCard()
		if len(card.Replies) != 2 || !strings.Contains(card.Question, other.Name) {
			t.Fatal("missing competing supplies warning", card.Question, card.Replies)
		}
		if companion && (!strings.Contains(card.Errand.Work, "4g fees") || !strings.Contains(card.Replies[0].Preview, "one batch")) {
			t.Fatal("lost remaining batch budget", card.Errand.Work, card.Replies)
		}
		f.reply("reply:crafter:" + selected.ID + ":fenn")
		if f.Pinned != selected.ID || f.Lineup[f.Leader] != "fenn" || f.Gold != 5 {
			t.Fatal("lost order selection", selected.ID, f.Pinned)
		}
		f.warp(f.place(selected.To).point)
		pulse(f, fieldCommand{Action: "make:brew"})
		if f.progress(selected) != 1 || f.progress(other) != 0 {
			t.Fatal("wrong order filled", selected.ID, f.Progress.Message)
		}
	}
}

func TestCommissionInsteadOfHandoff(t *testing.T) {
	f := alchemistOrder(t)
	if !f.openQuestTopic("brew") {
		t.Fatal("missing order")
	}
	card := f.hostCard()
	f.reply("reply:commission:brew:0")
	f.hostReply(card, "reply:crafter:brew:mira")
	f.reply("reply:commission:brew:0")
	if f.Leader != 0 || f.Gold != 0 || f.Marks["order:brew"] != 1 || f.count("sage") != 0 || f.count("mint") != 0 {
		t.Fatal("paid order must keep the leader and consume one batch")
	}
}

func TestCommissionTopic(t *testing.T) {
	f := competingTopics(t)
	if !f.openQuestHost("farmer") || f.hostCard().Selected != "cloth" {
		t.Fatal("normal conversation should lead with the finished patch")
	}
	f.meeting = questMeeting{}
	if !slices.ContainsFunc(f.frame(false).Quests, func(q journalEntry) bool { return q.ID == "brew" && q.Speaker == "farmer" }) {
		t.Fatal("missing local discussion")
	}
	v := pulse(f, fieldCommand{Action: "talk:brew"})
	if v.Council == nil || v.Council.Selected != "brew" || !slices.ContainsFunc(v.Council.Replies, func(a answer) bool { return a.ID == "commission:brew:0" }) {
		t.Fatal("journal did not select the commission", v.Council)
	}
	if f.Gold != 2 || f.count("sage") != 1 || f.done("cloth") || f.Marks["order:brew"] != 0 {
		t.Fatal("discussion spent materials or claimed a reward")
	}
	f.meeting = questMeeting{}
	f.warp(f.place("camp").point)
	if f.openQuestTopic("brew") {
		t.Fatal("remote commission")
	}
}

func TestCommissionGarden(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Gold = 7
	f.setCount("mint", 0)
	f.setCount("sage", 0)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:brew") {
		t.Fatal("missing order")
	}
	remaining := "7g left to pay · 20g reward · Net +13g"
	bed := "Cider Row · Water Wild sage · Yield ×2"
	check := func(site, objective, cost string) {
		t.Helper()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == "brew" {
				if row.Action != "use:"+site || !strings.Contains(row.Objective, objective) || !strings.Contains(row.Description, cost) ||
					!strings.HasPrefix(row.Description, bed) || !strings.Contains(row.Description, remaining) || strings.Contains(row.Description, "short") || row.Sale != "" {
					t.Fatal("wrong supply directions", row)
				}
				if strings.HasPrefix(bed, "Cider Row") && !strings.Contains(row.Description, f.economy.PlotGuides["orchard"].Hint) {
					t.Fatal("missing directions to the planted bed", row)
				}
				if strings.Contains(row.Description, "Remaining fees") || strings.Contains(row.Description, "Missing supplies in the Vale") {
					t.Fatal("duplicate cost breakdown", row)
				}
				return
			}
		}
		t.Fatal("missing order")
	}
	f.warp(f.place("orchard").point)
	f.commerce("seed:sage")
	check("market", "Buy River mint ×1", "7 gold (5 supplies + 2 fee)")
	f.warp(f.place("market").point)
	f.commerce("buy:mint")
	remaining = "2g left to pay · 20g reward · Net +18g"
	check("orchard", "Water Wild sage", "Commission fee · 2 gold")
	f.warp(f.place("orchard").point)
	f.commerce("water:orchard:sage")
	bed = "Cider Row · Wild sage •"
	check("orchard", "Wild sage •", "Commission fee · 2 gold")
	f.Elapsed = f.Beds["orchard"].Due
	f.warp(f.place("farmer").point)
	bed = "Cider Row · Harvest Wild sage · Yield ×2"
	check("orchard", "Harvest Wild sage", "Commission fee · 2 gold")
	f.openQuestHost("farmer")
	f.reply("reply:topic:brew")
	f.reply("reply:commission:brew:0")
	if f.count("sage") != 0 || f.Gold != 2 || f.Marks["order:brew"] != 0 {
		t.Fatal("a crop was spent before harvest")
	}
	f.warp(f.place("orchard").point)
	f.commerce("harvest:orchard:sage")
	bed = "Commission fee · 2 gold"
	check("farmer", "Bring", "Commission fee · 2 gold")
	f.warp(f.place("farmer").point)
	f.openQuestHost("farmer")
	f.reply("reply:topic:brew")
	f.reply("reply:commission:brew:0")
	if f.Gold != 0 || f.Marks["order:brew"] != 1 || f.count("sage") != 1 {
		t.Fatal("wrong ingredients or fee after harvest")
	}
}

func TestCommissionHarvestBudget(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.setCount("mint", 0)
	f.setCount("sage", 0)
	q := questDef{ID: "brew", Event: "craft:brew", Goal: 3, Commission: 2, Gold: 20}
	r, ok := f.commissionRecipe(q)
	if !ok {
		t.Fatal("missing untrained commission")
	}
	f.warp(f.place("orchard").point)
	f.commerce("seed:sage")
	if text := f.commissionBudget(q, r, true); !strings.Contains(text, "27g left to pay · 20g reward · Net -7g") {
		t.Fatal("expected three mint and one sage after one harvest", text)
	}
	f.warp(f.place("camp").point)
	f.schoolAction("learn:Herbalism")
	if text := f.commissionBudget(q, r, true); !strings.Contains(text, "6g left to pay · 20g reward · Net +14g") {
		t.Fatal("expected only fees for a herbalist", text)
	}
}

func TestCommissionBudget(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Gold = 7
	f.setCount("mint", 0)
	f.setCount("sage", 0)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:brew") {
		t.Fatal("missing order")
	}
	check := func(want string, fishing bool) {
		t.Helper()
		var view fieldFrame
		f.questRows(&view)
		for _, row := range view.Quests {
			if row.ID == "brew" {
				if !strings.Contains(row.Description, want) || strings.Contains(row.Description, "Catch Brook trout") != fishing {
					t.Fatalf("wanted %q, fishing=%t, got %s", want, fishing, row.Description)
				}
				return
			}
		}
		t.Fatal("lost order")
	}
	check("13g left to pay · 20g reward · Net +7g", true)
	check("Next batch · 13 gold (11 supplies + 2 fee) · 6 short", true)
	check("Sell Brook trout ×2 for 6 gold", true)
	spot := f.place("millrace")
	for _, distance := range []float64{12.1, 12, 5, 13} {
		f.warp(spot.add(point{-distance, 0}))
		var journal fieldFrame
		f.questRows(&journal)
		index := slices.IndexFunc(journal.Quests, func(row journalEntry) bool { return row.ID == "brew" })
		if index < 0 || journal.Quests[index].SearchNearby != (distance <= 12) || journal.Quests[index].NextSite != "camp" {
			t.Fatalf("wrong search area guidance at %.1fm", distance)
		}
	}
	if !f.remoteQuestAction("use:"+spot.ID) || f.remoteQuestAction("use:crossing") {
		t.Fatal("only the recommended fishing spot should require a manual approach")
	}
	f.warp(spot.point)
	for range 2 {
		f.Elapsed = max(f.Elapsed, f.Refill[spot.ID])
		if !f.useFacility(spot, spot.ID) {
			t.Fatal("could not fish at camp")
		}
	}
	f.warp(f.place("market").point)
	pulse(f, fieldCommand{Action: "sell:brook"})
	check("3 short", false)
	if f.remoteQuestAction("use:" + spot.ID) {
		t.Fatal("kept the fishing instruction after catching enough")
	}
	pulse(f, fieldCommand{Action: "sell:brook"})
	check("13 gold (11 supplies + 2 fee)", false)
	pulse(f, fieldCommand{Action: "buy:mint"})
	check("8 gold (6 supplies + 2 fee)", false)
	check("8g left to pay · 20g reward · Net +12g", false)
	pulse(f, fieldCommand{Action: "buy:sage"})
	check("Commission fee · 2 gold", false)
	f.warp(f.place("farmer").point)
	f.openQuestHost("farmer")
	f.reply("reply:topic:brew")
	f.reply("reply:commission:brew:0")
	if f.Gold != 0 || f.Marks["order:brew"] != 1 {
		t.Fatal("wrong commission expense", f.Gold, f.Progress.Message)
	}
}

func TestVillageCommission(t *testing.T) {
	for _, id := range []string{"brew", "smith"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			var q questDef
			for _, entry := range f.questBook {
				if entry.ID == id {
					q = entry
				}
			}
			r, ok := f.commissionRecipe(q)
			if !ok {
				t.Fatal("missing commission")
			}
			f.Gold = 100
			f.warp(f.place("market").point)
			for item, n := range r.Needs {
				for range n {
					pulse(f, fieldCommand{Action: "buy:" + item})
				}
			}
			if !f.stocked(r) {
				t.Fatal("cannot buy supplies")
			}
			f.warp(f.place(q.NPC).point)
			f.openQuestHost(q.NPC)
			f.reply("reply:topic:" + id)
			cmd := "reply:commission:" + id + ":0"
			gold := f.Gold
			f.reply(cmd)
			if f.Gold != gold {
				t.Fatal("charge before acceptance")
			}
			f.reply("reply:accept:" + id)
			c := f.conversation()
			if c == nil || !strings.Contains(c.Question, r.Ingredients) {
				t.Fatal("missing directions", c)
			}
			before := f.count(r.Output)
			f.reply(cmd)
			f.reply(cmd)
			if f.Gold != gold-q.Commission || f.progress(q) != 1 || f.done(q.ID) || f.stocked(r) || f.count(r.Output) != before || f.Marks[q.Event] != 0 {
				t.Fatal("wrong cost or credit", f.Progress.Message)
			}
			if id == "smith" {
				if q.WorkSite != "quarry_road" || f.questAction("quest:smith") || f.hostStatus(q) != "active" {
					t.Fatal("commission skipped repair")
				}
				f.give("iron", 2)
				f.reply("reply:commission:smith:1")
				if f.Gold != gold-q.Commission || len(f.craftOrders(q.Event)) != 0 {
					t.Fatal("reserved a second blade")
				}
				f = reloadOrders(t, f)
				f.warp(f.place(q.WorkSite).point)
				view := f.frame(false)
				if len(view.Nearby) == 0 || view.Nearby[0].Inspection != id || view.Nearby[0].Label != q.Investigate {
					t.Fatal("missing repair prompt", view.Nearby)
				}
				use(t, f, q.WorkSite)
				f = reloadOrders(t, f)
				if f.investigationAt(q.WorkSite) != nil || f.hostStatus(q) != "ready" {
					t.Fatal("repair did not survive reload")
				}
				f.warp(f.place(q.NPC).point)
				f.openQuestHost(q.NPC)
				f.reply("reply:topic:" + id)
			}
			f.reply("reply:complete:" + id)
			if !f.done(id) || f.questAction("quest:"+id) || f.Gold != gold-q.Commission+q.Gold {
				t.Fatal("turn-in failed")
			}
		})
	}
}

func wickParty(t *testing.T) *fieldSession {
	t.Helper()
	f := partyAtLift(t)
	f.Lock = &lockRun{Phase: "done", Leg: 3, Captains: f.Lineup}
	f.questItem("done:"+lockQuest, 1)
	f.questItem("done:manifest", 1)
	f.warp(f.place("hermit").point)
	return f
}

func TestWickHarvest(t *testing.T) {
	f := wickParty(t)
	f.Studies = map[string]heroStudy{}
	f.schoolAction("learn:Herbalism")
	f.give("moss", 4)
	if !f.questAction("quest:accept:wick") || f.questAction("quest:wick") {
		t.Fatal("stockpiled nettle must not complete a new order")
	}
	q := f.court.Dock.Homecoming[1]
	if q.ID != "wick" || q.Goal != 3 || len(q.Sources) != 3 || !f.hasProfession("Herbalism") {
		t.Fatal("expected three Sunwash sources and an herbalist")
	}
	harvest := func(id string, want int) {
		t.Helper()
		site := f.place(id)
		f.warp(site.point)
		delete(f.Refill, id)
		if !f.useFacility(site, id) || f.Refill[id] <= f.Elapsed || f.progress(q) != want {
			t.Fatalf("%s gave %d/%d, wanted %d", id, f.progress(q), q.Goal, want)
		}
	}
	harvest("sun_sage", 0)
	harvest("sun_moss_basin", 1)
	harvest("sun_moss_basin", 1)
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if f.progress(q) != 1 || f.questDirections(q).To != "sun_moss" {
		t.Fatal("lost the basin pickup or routed to a finished patch")
	}
	harvest("sun_moss_basin", 1)
	e := f.foe("sun_patrol11")
	f.warp(e.point)
	pile := lootPile{point: e.point}
	f.salvageQuest(e, &pile)
	if len(pile.Items) != 1 || pile.Items[0].Source != "sun_moss_bend" || pile.Items[0].Delivery != q.ID || f.progress(q) != 1 {
		t.Fatal("expected unclaimed bend sprig", pile)
	}
	f.collect(&pile, "moss")
	if f.progress(q) != 2 {
		t.Fatal("missing bend sprig after looting")
	}
	harvest("sun_moss_bend", 2)
	harvest("sun_moss", 3)
	stash := f.count("moss")
	f.warp(f.place(q.NPC).point)
	if stash < 4 || !f.questAction("quest:wick") || f.count("moss") != stash || f.questAction("quest:wick") {
		t.Fatal("turn-in must consume only quest sprigs, once")
	}
}

func TestWickEarlyHunt(t *testing.T) {
	f := wickParty(t)
	f.Studies = map[string]heroStudy{}
	f.AutoLoot = false
	q := f.court.Dock.Homecoming[1]
	s := q.Sources[0]
	e := f.foe(s.Foe)
	f.warp(e.point)
	f.hit(e, 0, e.HP+100, "attack")
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missed Tor's offer")
	}
	f.warp(e.point)
	if got := f.questDirections(q); got.To != s.Site || !strings.Contains(got.Objective, "returns in") || f.progress(q) != 0 {
		t.Fatal("missing countdown after early exploration", got)
	}
	e.HP, e.Respawn = e.MaxHP, 0
	f.hit(e, 0, e.HP+100, "attack")
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	pile := g.sourcePile(q, s)
	if pile == nil || g.progress(q) != 0 {
		t.Fatal("missing unclaimed tip after reload")
	}
	g.takeLoot(pile.ID + ":" + q.Item)
	if g.progress(q) != 1 || strings.Count(g.Progress.Message, s.Name) != 1 {
		t.Fatal("expected one named pickup", g.Progress.Message)
	}
}

func TestWickLegacyOrder(t *testing.T) {
	checkLegacyNettle(t, wickParty(t), "wick")
}

func TestNettleLegacyOrder(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hermit").point)
	checkLegacyNettle(t, f, "nettle")
}

func checkLegacyNettle(t *testing.T, f *fieldSession, id string) {
	t.Helper()
	f.questItem("accepted:"+id, 1)
	f.give("moss", 2)
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range g.openBook() {
		if q.ID == id {
			if q.Goal != 1 || len(q.Sources) != 0 || g.hostStatus(q) != "ready" || !g.questAction("quest:"+id) || g.count("moss") != 1 || g.questAction("quest:"+id) {
				t.Fatal("existing one-nettle order changed", q)
			}
			return
		}
	}
	t.Fatal("lost existing order")
}

func TestNettleManualApproach(t *testing.T) {
	for _, order := range [][]string{{"moss", "moss_east"}, {"moss_east", "moss"}} {
		t.Run(order[0], func(t *testing.T) {
			f := fresh(t)
			f.Studies = map[string]heroStudy{}
			f.schoolAction("learn:Herbalism")
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:accept:nettle") {
				t.Fatal("could not accept Tor’s order")
			}
			for i, id := range order {
				site := f.place(id)
				away := site.point
				away.X += 5
				f.warp(away)
				if !f.remoteQuestAction("use:" + id) {
					t.Fatalf("remote %s click can queue travel", id)
				}
				f.warp(site.point)
				if f.remoteQuestAction("use:"+id) || !f.useFacility(site, id) || f.Marks["delivery:nettle"] != i+1 {
					t.Fatalf("local %s harvest failed", id)
				}
				f.warp(away)
				if f.remoteQuestAction("use:" + id) {
					t.Fatalf("%s still marked as required", id)
				}
			}
		})
	}
}

func TestNettleHarvest(t *testing.T) {
	f := fresh(t)
	f.Studies = map[string]heroStudy{}
	f.schoolAction("learn:Herbalism")
	f.give("moss", 4)
	f.warp(f.place("hermit").point)
	if !f.hasProfession("Herbalism") || !f.questAction("quest:accept:nettle") || f.questAction("quest:nettle") {
		t.Fatal("stockpiled nettle must not fill Tor’s new order")
	}
	order := func() questDef {
		t.Helper()
		for _, q := range f.openBook() {
			if q.ID == "nettle" {
				if q.Level != 3 || q.Goal != 2 || len(q.Sources) != 2 || f.Marks["fresh:nettle"] == 0 {
					t.Fatal("expected two fresh level 3 sources", q)
				}
				return q
			}
		}
		t.Fatal("missing nettle order")
		return questDef{}
	}
	harvest := func(id string, want int) {
		t.Helper()
		site := f.place(id)
		f.warp(site.point)
		delete(f.Refill, id)
		if !f.useFacility(site, id) || f.Refill[id] <= f.Elapsed || f.progress(order()) != want {
			t.Fatalf("%s gave %d/2, wanted %d", id, f.progress(order()), want)
		}
	}
	harvest("moss_east", 1)
	file := filepath.Join(t.TempDir(), "nettle.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	q := order()
	if f.progress(q) != 1 || f.questDirections(q).To != "moss" {
		t.Fatal("lost east patch progress after reload")
	}
	harvest("moss_east", 1)
	var pile lootPile
	f.salvageQuest(f.foe("shadeleaf"), &pile)
	if len(pile.Items) != 0 {
		t.Fatal("wolf duplicated credit from east patch")
	}
	harvest("moss", 2)
	stash := f.count("moss")
	f.warp(f.place("hermit").point)
	if stash < 4 || !f.questAction("quest:nettle") || f.count("moss") != stash || f.questAction("quest:nettle") {
		t.Fatal("turn-in should use only the two quest sprigs, once")
	}
}

func TestHarvestAfterQuestDrop(t *testing.T) {
	for _, leaveGold := range []bool{true, false} {
		f := fresh(t)
		f.AutoLoot = false
		f.Studies = map[string]heroStudy{}
		f.schoolAction("learn:Herbalism")
		f.warp(f.place("hermit").point)
		if !f.questAction("quest:accept:nettle") {
			t.Fatal("missing nettle order")
		}
		e := f.foe("ruin")
		guaranteeCoins(f, e.Kind)
		f.warp(e.point)
		f.hit(e, 0, e.HP+100, "attack")
		if len(f.Drops) != 1 || f.Drops[0].Gold == 0 || f.frame(false).Loot[0].QuestItems["moss"] == "" {
			t.Fatal("expected quest sprig and gold")
		}
		drop := f.Drops[0]
		if !leaveGold {
			f.takeLoot(drop.ID + ":gold")
			for _, item := range drop.Items {
				if item.Delivery == "" {
					f.takeLoot(drop.ID + ":" + item.ID)
				}
			}
		}
		gold := f.Gold
		site := f.place("moss")
		f.warp(site.point)
		if !f.useFacility(site, site.ID) || f.Marks["delivery:nettle"] != 1 || f.Gold != gold {
			t.Fatal("expected one harvested sprig without looting")
		}
		if !leaveGold {
			if len(f.Drops) != 0 || e.LootID != "" {
				t.Fatal("empty quest pile still linked", f.Drops)
			}
			continue
		}
		if len(f.Drops) != 1 || e.LootID != drop.ID || f.Drops[0].Gold != drop.Gold || len(f.Drops[0].Items) != len(drop.Items)-1 || len(f.frame(false).Loot[0].QuestItems) != 0 {
			t.Fatal("expected only ordinary loot after harvest", f.Drops)
		}
		f.warp(drop.point)
		f.takeLoot(drop.ID + ":all")
		if f.Gold != gold+drop.Gold || f.Marks["delivery:nettle"] != 1 || e.LootID != "" {
			t.Fatal("ordinary pickup changed quest credit or left stale loot")
		}
	}
}

func TestLegacySprigDrops(t *testing.T) {
	for _, seed := range []int64{1, 2} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { checkLegacySprigDrops(t, seed) })
	}
}

func checkLegacySprigDrops(t *testing.T, seed int64) {
	t.Helper()
	f := fresh(t)
	f.Seed = seed
	if seed == 2 {
		guaranteeCoins(f, f.foe("ruin").Kind)
	}
	f.economy.Drops.Ordinary = corpseOdds{}
	f.economy.Drops.Starter = f.economy.Drops.Ordinary
	f.AutoLoot = false
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:accept:nettle") {
		t.Fatal("missing order")
	}
	for _, id := range []string{"ruin", "shadeleaf"} {
		e := f.foe(id)
		f.warp(e.point)
		f.hit(e, 0, e.HP+100, "attack")
	}
	if len(f.Drops) != 2 {
		t.Fatal("expected a drop at each source")
	}
	first, second := f.Drops[0], f.Drops[1]
	linked := func(id, drop string) bool {
		return slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == id && e.LootID == drop })
	}
	f.Marks["picked:nettle:moss"] = 1
	f.Marks["delivery:nettle"] = 1
	gold, xp := f.Gold, f.Progress.XP
	path := filepath.Join(t.TempDir(), "sprigs.json")
	for range 2 {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if seed == 1 {
			if first.Gold != 0 || len(f.Drops) != 1 || !linked("ruin", "") {
				t.Fatal("harvested sprig left an empty pile", f.Drops)
			}
		} else if first.Gold == 0 || len(f.Drops) != 2 || f.Drops[0].Gold != first.Gold || len(f.Drops[0].Items) != 0 || !linked("ruin", first.ID) {
			t.Fatal("expected only ordinary loot at the harvested source")
		}
		remaining := f.Drops[len(f.Drops)-1]
		if remaining.ID != second.ID || remaining.Gold != second.Gold || len(remaining.Items) != len(second.Items) || !linked("shadeleaf", second.ID) || f.Marks["delivery:nettle"] != 1 || f.Gold != gold || f.Progress.XP != xp {
			t.Fatal("loading changed rewards or the other source")
		}
	}
	f.warp(second.point)
	f.takeLoot(second.ID + ":moss")
	f.warp(f.place("hermit").point)
	if !f.questAction("quest:nettle") || f.questAction("quest:nettle") {
		t.Fatal("expected one turn-in after looting the second source")
	}
}

func TestValeSalvage(t *testing.T) {
	for _, id := range []string{"nettle", "wick"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			target, site, hint := "ruin", "moss", "moss jelly"
			if id == "wick" {
				target, site, hint = "sun_patrol6", "sun_moss", "wolf"
				f = wickParty(t)
			}
			f.openSchool()
			f.AutoLoot = false
			f.warp(f.place("hermit").point)
			e := f.foe(target)
			var pile lootPile
			f.salvageQuest(e, &pile)
			if len(pile.Items) != 0 || !f.questAction("quest:accept:"+id) {
				t.Fatal("acceptance required")
			}
			entry := func() journalEntry {
				t.Helper()
				for _, q := range f.frame(false).Quests {
					if q.ID == id {
						return q
					}
				}
				t.Fatal("missing quest", id)
				return journalEntry{}
			}
			check := func(action, text string) {
				t.Helper()
				q := entry()
				if q.Action != action || !strings.Contains(q.Objective, text) || q.TrophySite != nil || q.NextSite != "" {
					t.Fatalf("expected %s and %q without a loot pin, got %+v", action, text, q)
				}
			}
			checkPile := func(drop lootPile) {
				t.Helper()
				q := entry()
				if q.Action != "" || q.NextSite != drop.ID || q.TrophySite == nil || q.TrophySite.ID != drop.ID || q.TrophySite.point != drop.point || !strings.HasPrefix(q.Objective, "Loot") {
					t.Fatalf("expected a local lead to %s at %v, got %+v", drop.ID, drop.point, q)
				}
			}
			travel := func(stop string) {
				t.Helper()
				f.warp(f.place(stop).point)
				if !f.wildSite(f.place(stop)) {
					t.Fatal("missing route", stop)
				}
			}
			toSunwash := []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road"}
			if id == "wick" {
				if e.Level != 8 || f.economy.Nodes[site].Item != "moss" {
					t.Fatal("wrong Sunwash wolf or nettle patch")
				}
				for _, stop := range toSunwash {
					check("use:"+stop, hint)
					if entry().Beacon != nil {
						t.Fatal("remote hunt bypassed the crossing")
					}
					travel(stop)
				}
				f.salvageQuest(f.foe("ruin"), &pile)
				if len(pile.Items) > 0 {
					t.Fatal("abbey patrol supplied Sunwash nettle")
				}
			}
			f.warp(e.point)
			check("use:"+site, hint)
			ground := entry().Beacon
			if ground == nil || ground.point != e.point || ground.Name == "" || entry().Label != "Search "+ground.Name {
				t.Fatalf("missing hunting ground: %+v", ground)
			}
			e.X += 2
			if moved := entry().Beacon; moved == nil || moved.point != ground.point {
				t.Fatal("hunt marker followed live enemy")
			}
			e.X -= 2
			f.salvageQuest(f.foe("bank"), &pile)
			if len(pile.Items) > 0 {
				t.Fatal("unrelated patrol supplied nettle")
			}
			f.Target = target
			credit := f.focusReadout().Quest
			if credit == nil || credit.Name != "Loot · "+f.material("moss").Name || credit.Count != 0 {
				t.Fatal("missing quest drop preview", credit)
			}
			f.hit(e, 0, e.HP+100, "attack")
			if len(f.Drops) != 1 || f.Drops[0].ID != e.LootID {
				t.Fatal("missing first quest drop")
			}
			drop := f.Drops[0]
			checkPile(drop)
			if f.focusCredit(e) != nil {
				t.Fatal("preview offered a duplicate")
			}
			if piles := f.frame(false).Loot; len(piles) != 1 || piles[0].QuestItems["moss"] == "" {
				t.Fatal("missing quest item on body", piles)
			}
			f.HideObjective = true
			if f.frame(false).Loot[0].QuestItems != nil {
				t.Fatal("hidden objective on body")
			}
			f.HideObjective = false
			f.salvageQuest(e, &pile)
			if len(pile.Items) > 0 {
				t.Fatal("duplicate drop")
			}
			path := filepath.Join(t.TempDir(), "unclaimed.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			checkPile(drop)
			if id == "wick" {
				travel("sun_back")
				for _, stop := range toSunwash {
					check("use:"+stop, "")
					travel(stop)
				}
			} else {
				travel("roads")
				check("use:brine_back", "")
				travel("brine_back")
			}
			checkPile(drop)
			f.warp(drop.point)
			f.takeLoot(drop.ID + ":moss")
			if len(f.neededLoot([]fieldItem{f.material("moss")}, f.openBook())) != 0 {
				t.Fatal("ordinary moss claimed site credit")
			}
			remaining := [][2]string{{"moss_east", "shadeleaf"}}
			level := 3
			if id == "wick" {
				remaining = [][2]string{{"sun_moss_bend", "sun_patrol11"}, {"sun_moss_basin", "sun_patrol13"}}
				level = 8
			}
			for _, pair := range remaining {
				check("use:"+pair[0], "wolf")
				wolf := f.foe(pair[1])
				if wolf == nil || wolf.Level != level || f.economy.Nodes[pair[0]].Item != "moss" {
					t.Fatal("wrong wolf or patch", pair)
				}
				f.warp(wolf.point)
				f.hit(wolf, 0, wolf.HP+100, "attack")
				if len(f.Drops) == 0 || f.Drops[len(f.Drops)-1].ID != wolf.LootID {
					t.Fatal("missing wolf drop", pair)
				}
				checkPile(f.Drops[len(f.Drops)-1])
				f.takeLoot(wolf.LootID + ":moss")
			}
			if id == "wick" {
				check("use:sun_back", "nettle")
				travel("sun_back")
			}
			check("use:hermit", "nettle")
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:"+id) || f.count("moss") != 0 || !f.done(id) || f.hasProfession("Herbalism") {
				t.Fatal("failed to hand in")
			}
		})
	}
}

func TestVillageJournal(t *testing.T) {
	f := fresh(t)
	w := f.place("warden")
	f.questSite(w)
	if f.questAction("quest:letter") {
		t.Fatal("remote claim")
	}
	f.warp(w.point)
	if f.questAction("quest:letter") || !f.questAction("quest:accept:letter") {
		t.Fatal("letter requires acceptance")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	if !f.questAction("quest:letter") || f.questAction("quest:letter") || f.questAction("quest:watch") {
		t.Fatal("invalid quest chain")
	}
	if !f.questAction("quest:accept:watch") {
		t.Fatal("watch offer")
	}
	f.questKill(f.foe("mill_bat"))
	f.questKill(f.foe("stalker"))
	if !f.questAction("quest:watch") {
		t.Fatal("missing watch reward")
	}
	f.warp(f.place("farmer").point)
	f.give("flax", 1)
	if !f.questAction("quest:accept:cloth") || f.questAction("quest:cloth") {
		t.Fatal("short delivery")
	}
	f.give("flax", 1)
	weavePatch(t, f)
	if !f.questAction("quest:cloth") || f.count("flax") != 0 || f.questAction("quest:cloth") {
		t.Fatal("duplicate delivery")
	}
}
func TestVaultAssembly(t *testing.T) {
	shapes := map[point]bool{}
	for range 16 {
		f := fresh(t)
		shapes[f.place("dawn").point] = true
		for _, id := range []string{"dawn", "dusk"} {
			bell := f.place(id)
			turn := map[float64]string{230: "Hall of Ropes", 252: "The Undertow", 274: "The Silent Door"}[bell.X]
			direction := "north"
			if bell.Z > 0 {
				direction = "south"
			}
			if turn == "" || !strings.Contains(f.vaultPaths[id], turn+", head "+direction) {
				t.Fatal("route does not match generated bell", bell, f.vaultPaths[id])
			}
		}
		f.questSite(f.place("gateway"))
		for _, id := range []string{"dawn", "dusk", "reliquary", "strongbox", "vault_seal", "vault_exit"} {
			if len(f.mesh.route(f.anchor(), f.place(id).point)) == 0 {
				t.Fatalf("seed %d cannot reach %s", f.Seed, id)
			}
		}
		if len(f.mesh.route(f.anchor(), f.place("vault_return").point)) > 0 {
			t.Fatal("walked through seal")
		}
		f.questSite(f.place("dawn"))
		f.questSite(f.place("dawn"))
		f.questSite(f.place("vault_seal"))
		if f.anchor().X > 285 || f.Marks["bells"] != 1 {
			t.Fatal("single bell opened vault")
		}
		path := filepath.Join(t.TempDir(), "copy.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if bells := g.frame(true).RungBells; len(bells) != 1 || bells[0] != "dawn" {
			t.Fatal("wrong restored door lamps", bells)
		}
		if !bytes.Equal(f.raw, g.raw) || g.Marks["bells"] != 1 {
			t.Fatal("changed layout on restore")
		}
		g.questSite(g.place("dusk"))
		if bells := g.frame(false).RungBells; len(bells) != 2 || bells[0] == bells[1] {
			t.Fatal("missing door lamp", bells)
		}
		g.questSite(g.place("vault_seal"))
		if g.anchor().X < 285 {
			t.Fatal("failed to open vault")
		}
		g.questSite(g.place("vault_return"))
		if g.anchor() != g.quarryLanding.point {
			t.Fatal("failed exit")
		}
	}
	if len(shapes) < 2 {
		t.Fatal("no layout variation")
	}
}

func TestDungeonExitPrompts(t *testing.T) {
	f := fresh(t)
	for _, id := range []string{"vault_exit", "vault_return", "amber_exit", "amber_return", "vault_seal", "amber_arch"} {
		site := f.place(id)
		f.warp(site.point)
		options := f.frame(false).Nearby
		index := slices.IndexFunc(options, func(o fieldOption) bool { return o.ID == id })
		exit := strings.HasSuffix(id, "_exit") || strings.HasSuffix(id, "_return")
		if index < 0 || options[index].Travel != exit {
			t.Fatal(id, options)
		}
		if !exit {
			continue
		}
		f.drop(lootPile{point: site.point, Gold: 2})
		if action, ok := f.siteAction(site); !ok || action.Label != "Exit · Loot remains" {
			t.Fatal(id, action)
		}
		destination := f.quarryLanding.point
		if strings.HasPrefix(id, "amber_") {
			destination = f.court.Gate.point
		}
		pulse(f, fieldCommand{Action: "use:" + id})
		if f.anchor() != destination {
			t.Fatal(id, f.anchor(), destination)
		}
	}
}

func TestVaultBellGuidance(t *testing.T) {
	f := fresh(t)
	f.questItem("done:mine", 1)
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:bells") {
		t.Fatal("missing bell quest")
	}
	f.questSite(f.place("gateway"))
	if f.place("dawn").Tone == f.place("dusk").Tone || !strings.Contains(f.Progress.Message, f.vaultPaths["dawn"]) {
		t.Fatal("missing distinct bells or entry directions", f.Progress.Message)
	}
	f.questSite(f.place("dusk"))
	f.questSite(f.place("dusk"))
	if f.Marks["bells"] != 1 || !strings.Contains(f.Progress.Message, f.vaultPaths["dawn"]) {
		t.Fatal("replay changed progress", f.Progress.Message)
	}
	if last := f.events[len(f.events)-1]; last.Kind != "inspect" || last.Target != "dusk" {
		t.Fatal("missing ring feedback", last)
	}
	f = reloadOrders(t, f)
	if opt, _ := f.siteAction(f.place("vault_seal")); !strings.Contains(opt.Label, "1/2") {
		t.Fatal("missing lock progress", opt)
	}
	for _, row := range f.frame(false).Quests {
		if row.ID == "bells" && (row.Objective != "Ring Dawn bell" || !strings.Contains(row.Description, f.vaultPaths["dawn"])) {
			t.Fatal("wrong remaining bell", row)
		}
	}
	f.questSite(f.place("dawn"))
	if !strings.Contains(f.Progress.Message, f.place("shaft").Name) {
		t.Fatal("missing return guidance", f.Progress.Message)
	}
	if opt, _ := f.siteAction(f.place("vault_seal")); opt.Label != "Enter belfry · Lv 7 boss" {
		t.Fatal("door still locked", opt)
	}
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:bells") {
		t.Fatal("could not finish")
	}
	f.questSite(f.place("gateway"))
	if !strings.Contains(f.Progress.Message, "Enter the belfry") {
		t.Fatal("entry forgot completed bells", f.Progress.Message)
	}
}

func TestVaultBellLessons(t *testing.T) {
	f := fresh(t)
	f.questItem("done:bells", 1)
	f.questItem("accepted:queen", 1)
	f.questSite(f.place("gateway"))
	for _, step := range []string{"", "dusk", "dawn"} {
		if step != "" {
			f.questSite(f.place(step))
		}
		f = reloadOrders(t, f)
		rows := f.frame(false).Quests
		i := slices.IndexFunc(rows, func(row journalEntry) bool { return row.ID == "queen" })
		if i < 0 {
			t.Fatal("missing queen")
		}
		row := rows[i]
		for _, route := range f.reprise.Routes {
			if strings.Contains(row.Description, route.Warning) != (f.Marks["visit:"+route.Bell] > 0) {
				t.Fatal("wrong bell lesson", step, row.Description)
			}
		}
		if step == "dawn" && (row.Objective != "Enter belfry · Lv 7 boss" || !strings.Contains(row.Description, "Dusk · Shattered chime") || !strings.Contains(row.Description, "Dawn · Final toll")) {
			t.Fatal("missing boss guidance", row.Objective, row.Description)
		}
	}
	f.questKill(f.foe(f.reprise.Boss))
	for _, row := range f.frame(false).Quests {
		if row.ID == "queen" && (!row.Ready || strings.Contains(row.Description, "Final toll")) {
			t.Fatal("stale boss directions", row)
		}
	}
}

func TestVaultRewardDirections(t *testing.T) {
	for _, order := range []string{"bells first", "queen first"} {
		t.Run(order, func(t *testing.T) {
			f := fresh(t)
			check := func(id, action string, ready bool) {
				t.Helper()
				for _, q := range f.frame(false).Quests {
					if q.ID == id {
						if q.Action != action || q.Ready != ready {
							t.Fatalf("%s at %v got %s ready=%v, want %s ready=%v", id, f.anchor(), q.Action, q.Ready, action, ready)
						}
						return
					}
				}
				t.Fatalf("missing %s", id)
			}
			claim := func(id, npc string) {
				t.Helper()
				f.warp(f.place(npc).point)
				check(id, "quest:"+id, true)
				if !f.questAction("quest:"+id) || f.questAction("quest:"+id) {
					t.Fatalf("expected one reward for %s", id)
				}
			}
			accept := func(id, host string) {
				t.Helper()
				f.warp(f.place(host).point)
				check(id, "quest:accept:"+id, false)
				if f.questAction("quest:"+id) || !f.questAction("quest:accept:"+id) {
					t.Fatal("missing offer", id)
				}
			}
			f.questItem("done:mine", 1)
			accept("bells", "shaft")
			f.questSite(f.place("gateway"))
			check("bells", "use:dawn", false)
			f.questSite(f.place("dusk"))
			f.questSite(f.place("dusk"))
			check("bells", "use:dawn", false)
			f.questSite(f.place("dawn"))
			check("bells", "use:vault_exit", true)
			if order == "bells first" {
				f.questSite(f.place("vault_exit"))
				claim("bells", "shaft")
				accept("queen", "warden")
				f.questSite(f.place("gateway"))
				check("queen", "use:vault_seal", false)
			}
			f.questSite(f.place("vault_seal"))
			if order == "bells first" {
				check("queen", "", false)
			}
			queen := f.foe("vault_belfry")
			f.hit(queen, 0, queen.HP+100, "attack")
			if order == "queen first" {
				check("bells", "use:vault_return", true)
				f.questSite(f.place("vault_return"))
				claim("bells", "shaft")
				accept("queen", "warden")
				f.questSite(f.place("gateway"))
				check("queen", "use:vault_seal", false)
				f.questSite(f.place("vault_seal"))
				check("queen", "", false)
				f.hit(queen, 0, queen.HP+100, "attack")
			}
			check("queen", "use:vault_return", true)
			f.questSite(f.place("vault_return"))
			f.questSite(f.place("gateway"))
			check("queen", "use:vault_exit", true)
			f.questSite(f.place("vault_exit"))
			check("queen", "use:warden", true)
			claim("queen", "warden")
		})
	}
}

func TestBossRoleConflict(t *testing.T) {
	f := fresh(t)
	f.Chapters = map[string]int{}
	for _, id := range []string{"rook", "vara"} {
		f.unlock(id)
		f.Chapters[id] = len(f.story(id).Steps)
		f.questItem("done:"+memoryID(id, 0), 1)
		f.questItem("done:"+memoryID(id, 2), 1)
		f.questItem("accepted:"+memoryID(id, 3), 1)
	}
	f.questItem("done:orchard", 1)
	f.questItem("accepted:vesper", 1)
	frame := f.frame(false)
	if !slices.ContainsFunc(frame.AwayBonds, func(row journalEntry) bool {
		return row.ID == "bond_vara_3" && strings.Contains(row.RoleConflict, "Dusk Knight")
	}) {
		t.Fatal("missing alternate class")
	}
	for _, id := range []string{"vesper", "bond_rook_3"} {
		if !slices.ContainsFunc(frame.Quests, func(row journalEntry) bool {
			return row.ID == id && slices.ContainsFunc(row.SharedHunts, func(link fieldOption) bool {
				return link.ID == "bond_vara_3" && strings.Contains(link.Label, "Dusk Knight")
			})
		}) {
			t.Fatal("missing role warning", id)
		}
	}
	f.changeClass("vara:leech")
	f.swap("vara")
	f.questItem("kill:warden_hound", 1)
	for _, id := range []string{"vesper", "bond_rook_3", "bond_vara_3"} {
		if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
			return row.ID == id && row.Ready && len(row.SharedHunts) == 0
		}) {
			t.Fatal("missing shared credit", id)
		}
	}
	f.warp(f.place("hermit").point)
	f.journalAction("pin:bond_vara_3")
	if !f.openQuestHost("hermit") {
		t.Fatal("missing shared turn-in")
	}
	card := f.conversation()
	if card.Selected != "bond_vara_3" || card.Topics[0].ID != card.Selected || !strings.Contains(card.Topics[0].Name, "Vara") {
		t.Fatal("tracked companion was not first", card.Topics)
	}
	f.reply("reply:topic:bond_rook_3")
	if f.conversation().Selected != "bond_rook_3" {
		t.Fatal("could not switch from the tracked reward")
	}
	f.reply("reply:complete:bond_vara_3:Heron")
	if f.done("bond_vara_3") || f.done("bond_rook_3") {
		t.Fatal("stale choice paid a different companion")
	}
	f.reply("reply:complete:bond_rook_3:Fox")
	card = f.conversation()
	if !f.done("bond_rook_3") || f.done("bond_vara_3") || !strings.Contains(card.Topics[0].Name, "Rook") || card.Topics[1].ID != "bond_vara_3" {
		t.Fatal("missing receipt or remaining turn-in", card.Topics)
	}
	f.reply("reply:topic:bond_vara_3")
	f.reply("reply:complete:bond_vara_3:Heron")
	if !f.done("bond_vara_3") {
		t.Fatal("could not claim the second reward")
	}
}

func TestSharedBossHunts(t *testing.T) {
	for _, tc := range []struct{ main, hero string }{{"queen", "brin"}, {"vesper", "rook"}, {"vesper", "vara"}} {
		t.Run(tc.hero, func(t *testing.T) {
			f := fresh(t)
			f.unlock(tc.hero)
			f.swap(tc.hero)
			f.Chapters = map[string]int{tc.hero: len(f.story(tc.hero).Steps)}
			q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == tc.main })]
			bond := memoryID(tc.hero, 3)
			f.questItem("done:"+q.After, 1)
			f.questItem(q.Event, 1)
			entry := func(id string) journalEntry {
				t.Helper()
				var frame fieldFrame
				f.questRows(&frame)
				for _, e := range frame.Quests {
					if e.ID == id {
						return e
					}
				}
				t.Fatal("missing", id)
				return journalEntry{}
			}
			accept := func(id string) {
				t.Helper()
				for _, task := range f.openBook() {
					if task.ID == id {
						f.warp(f.place(task.NPC).point)
						if f.questAction("quest:accept:" + id) {
							return
						}
					}
				}
				t.Fatal("cannot accept", id)
			}
			accept(q.ID)
			if len(entry(q.ID).SharedHunts) != 0 {
				t.Fatal("revealed locked finale")
			}
			f.questItem("done:"+memoryID(tc.hero, 0), 1)
			f.questItem("done:"+memoryID(tc.hero, 2), 1)
			if links := entry(q.ID).SharedHunts; len(links) != 1 || links[0].ID != bond || !entry(bond).Offer {
				t.Fatal("missing offer", links)
			}
			accept(bond)
			if tc.hero == "brin" {
				f.warp(f.rules.Spawn)
				f.swap("alden")
				if links := entry(q.ID).SharedHunts; len(links) != 1 || links[0].ID != bond || !strings.Contains(links[0].Label, "Bring Brin") {
					t.Fatal("missing reserve warning", links)
				}
				f.questItem("memory:"+bond, 1)
				if len(entry(q.ID).SharedHunts) != 0 {
					t.Fatal("ready reserve quest still asks for a kill")
				}
				delete(f.Marks, "memory:"+bond)
				f.swap(tc.hero)
			}
			for _, id := range []string{q.ID, bond} {
				if links := entry(id).SharedHunts; len(links) != 1 || !strings.Contains(links[0].Label, "Also counts") {
					t.Fatal("missing active hunt", links)
				}
			}
			boss := slices.IndexFunc(f.Foes, func(e foeState) bool { return "kill:"+e.Kind == q.Event })
			if boss < 0 {
				t.Fatal("missing boss", q.Event)
			}
			f.questKill(&f.Foes[boss])
			for _, id := range []string{q.ID, bond} {
				if e := entry(id); !e.Ready || e.Done || len(e.SharedHunts) != 0 {
					t.Fatal("expected separate turn-in", id, e.Progress)
				}
			}
		})
	}
}

func TestBossRematchStory(t *testing.T) {
	for _, id := range []string{"queen", "vesper"} {
		for _, early := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/early=%t", id, early), func(t *testing.T) {
				f := fresh(t)
				q := f.questBook[slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })]
				f.questItem("done:"+q.After, 1)
				want := huntRematch{q.Description, q.Objective, q.ReadyLine, q.Coda, q.ReturnNote}
				if early {
					f.questItem(q.Event, 1)
					want = *q.Rematch
				}
				check := func(status string) {
					t.Helper()
					f.warp(f.place(q.NPC).point)
					if !f.openQuestHost(q.NPC) {
						t.Fatal("missing conversation")
					}
					f.hostReply(f.hostCard(), "reply:topic:"+id)
					card := f.hostCard()
					_, clue, _ := strings.Cut(want.Description, " • ")
					if status == "ready" {
						clue = want.ReadyLine
					}
					if card.Errand.Status != status || card.Clue != clue || card.Question != want.Objective {
						t.Fatal(status, card.Clue, card.Question)
					}
					var v fieldFrame
					f.questRows(&v)
					if !slices.ContainsFunc(v.Quests, func(r journalEntry) bool {
						if status == "ready" {
							return r.ID == id && r.Ready && r.Description == want.ReturnNote && v.Dialogue == want.ReadyLine
						}
						return r.ID == id && strings.Contains(r.Description, want.Description)
					}) {
						t.Fatal("journal lost the story", status)
					}
				}
				check("offer")
				f.hostReply(f.hostCard(), "reply:accept:"+id)
				f = reloadOrders(t, f)
				check("active")
				f.questItem(q.Event, 1)
				f = reloadOrders(t, f)
				check("ready")
				gold := f.Gold
				f.hostReply(f.hostCard(), "reply:complete:"+id)
				if !f.done(id) || f.hostCard().Clue != want.Coda || !strings.Contains(f.Progress.Message, want.Coda) || f.Gold != gold+q.Gold {
					t.Fatal("wrong ending or payment", f.Progress.Message)
				}
				f = reloadOrders(t, f)
				if !slices.ContainsFunc(f.frame(false).Quests, func(r journalEntry) bool {
					return r.ID == id && r.Done && r.Description == want.Coda
				}) {
					t.Fatal("lost ending")
				}
			})
		}
	}
}

func TestBossDoorCreditPreview(t *testing.T) {
	for _, tc := range []struct{ door, boss, hunt, prior, giver, host, mark string }{
		{"vault_seal", "vault_belfry", "queen", "bells", "Miner Linn", "Warden Elin", "bells"},
		{"amber_arch", "vault_hound", "vesper", "orchard", "Old Tor", "Old Tor", "amber:opened"},
	} {
		t.Run(tc.hunt, func(t *testing.T) {
			f := fresh(t)
			site := f.place(tc.door)
			f.warp(site.point)
			check := func(name string) {
				t.Helper()
				for _, option := range f.frame(false).Nearby {
					if option.ID != tc.door {
						continue
					}
					if name == "" {
						if option.Preview != "" {
							t.Fatal("unexpected credit warning", option)
						}
					} else if !strings.Contains(option.Label, "Lv 7 boss") || !strings.Contains(option.Preview, "Early wins won’t count") || !strings.Contains(option.Preview, name) {
						t.Fatal("missing credit warning", option)
					}
					return
				}
				t.Fatal("missing door")
			}
			check("")
			f.questItem("done:watch", 1)
			f.questItem("done:mine", 1)
			f.questItem(tc.mark, 1)
			if tc.mark == "bells" {
				f.questItem(tc.mark, 1)
			}
			f.Marks["accepted:"+tc.prior] = 1
			check(tc.giver)
			f = reloadOrders(t, f)
			check(tc.giver)
			f.Marks["done:"+tc.prior] = 1
			check(tc.host)
			early := reloadOrders(t, f)
			if !early.questSite(site) || early.anchor() == f.anchor() || early.Marks["accepted:"+tc.hunt] != 0 {
				t.Fatal("early entry changed")
			}
			e := f.foe(tc.boss)
			f.hit(e, 0, e.HP+100, "attack")
			check("")
			f.revivePatrol(tc.boss)
			check(tc.host)
			f.Marks["accepted:"+tc.hunt] = 1
			check("")
			delete(f.Marks, "accepted:"+tc.hunt)
			f.Marks["done:"+tc.hunt] = 1
			check("")
		})
	}
}

func TestBossHuntCredit(t *testing.T) {
	for _, tc := range []struct{ id, target string }{{"queen", "vault_belfry"}, {"vesper", "vault_hound"}} {
		t.Run(tc.id, func(t *testing.T) {
			f := fresh(t)
			var q questDef
			for _, entry := range f.questBook {
				if entry.ID == tc.id {
					q = entry
				}
			}
			f.questItem("done:"+q.After, 1)
			e := f.foe(tc.target)
			f.hit(e, 0, e.HP+100, "attack")
			drops := len(f.Drops)
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:"+q.ID) || f.questAction("quest:"+q.ID) || f.foe(tc.target) == nil || f.Marks[q.Event] != 1 || len(f.Drops) != drops {
				t.Fatal("prior win must remain in world history and leave a fresh hunt available")
			}
			reload := func() {
				t.Helper()
				path := filepath.Join(t.TempDir(), "save.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = g
				f.warp(f.place(q.NPC).point)
			}
			reload()
			if f.progress(q) != 0 || f.questAction("quest:accept:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("reload credited an earlier kill")
			}
			e = f.foe(tc.target)
			f.hit(e, 0, e.HP+100, "attack")
			reload()
			if f.progress(q) != 1 || f.Marks[q.Event] != 2 {
				t.Fatal("missing new kill")
			}
			delete(f.Marks, "start:"+q.ID)
			reload()
			if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("existing saves must retain exactly one reward")
			}
		})
	}
}

func TestHuntingGrounds(t *testing.T) {
	f := fresh(t)
	f.questItem("done:letter", 1)
	f.questItem("accepted:watch", 1)
	for i, want := range []string{"use:mill_span", "use:east_cut", "use:warden"} {
		got := ""
		for _, q := range f.frame(false).Quests {
			if q.ID == "watch" {
				got = q.Action
			}
		}
		if got != want {
			t.Fatalf("after %d kills routed to %q, want %q", i, got, want)
		}
		switch i {
		case 0:
			f.questKill(f.foe("mill_bat"))
			f.questKill(f.foe("mill_bat"))
		case 1:
			f.questKill(f.foe("stalker"))
		}
	}
	for _, q := range append(f.questBook[:len(f.questBook):len(f.questBook)], f.memories...) {
		if q.Alternate == "" {
			continue
		}
		for i, id := range []string{q.To, q.Alternate} {
			site := f.place(id)
			if _, shown := f.siteAction(site); shown {
				t.Fatal("spurious nearby action", id)
			}
			close := false
			for _, p := range f.world.Patrols {
				if p.ID == q.Patrols[i] && p.dist(site.point) < 8 && f.mesh.clear(p.point, site.point) {
					close = true
				}
			}
			if !close {
				t.Error("no patrol near search", id)
			}
		}
	}
}

func TestValePatrolChain(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("farmer").point)
	f.give("flax", 2)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("cloth offer")
	}
	weavePatch(t, f)
	if !f.questAction("quest:cloth") {
		t.Fatal("cloth prerequisite")
	}
	completed := 0
	for _, q := range f.questBook {
		if len(q.Patrols) == 0 {
			continue
		}
		accept := "quest:accept:" + q.ID
		f.warp(f.place("camp").point)
		if f.questAction(accept) {
			t.Fatal("remote acceptance", q.ID)
		}
		f.questKill(f.foe(q.Patrols[0]))
		f.warp(f.place(q.NPC).point)
		if !f.questAction(accept) || f.questAction(accept) || f.progress(q) != 0 {
			t.Fatal("acceptance", q.ID)
		}
		other := "shade"
		if slices.Contains(q.Patrols, other) {
			other = "mill_bat"
		}
		f.questKill(f.foe(other))
		if f.progress(q) != 0 {
			t.Fatal("unrelated credit", q.ID)
		}
		for i := range q.Goal {
			if f.questAction("quest:" + q.ID) {
				t.Fatal("premature claim", q.ID)
			}
			e := f.foe(q.Patrols[i%len(q.Patrols)])
			f.Progress.Message = "Victory"
			f.questKill(e)
			count, goal := f.patrolQuota(q, e.ID)
			at, next := q.To, q.Alternate
			if e.ID == q.Patrols[1] {
				at, next = next, at
			}
			want := fmt.Sprintf("Victory • %s %d/%d", f.place(at).Name, count, goal)
			if i+1 == q.Goal {
				want += " • Return to " + f.place(q.NPC).Name
			} else if count == goal {
				want += " • Next up at " + f.place(next).Name
			}
			if f.Progress.Message != want {
				t.Fatalf("%s got %q, expected %q", q.ID, f.Progress.Message, want)
			}
			if count == goal {
				f.Progress.Message = "Victory"
				f.questKill(e)
				if f.Progress.Message != "Victory" {
					t.Fatal("extra kill suggested more progress", q.ID)
				}
			}
		}
		var frame fieldFrame
		f.questRows(&frame)
		if !slices.ContainsFunc(frame.Quests, func(row journalEntry) bool {
			return row.ID == q.ID && row.Ready && q.ReturnNote != "" && strings.Contains(row.Description, q.ReturnNote) &&
				!strings.Contains(row.Description, q.Description) && (q.Evidence == nil || strings.Contains(row.Description, q.Evidence.Name))
		}) {
			t.Fatal("missing patrol outcome or optional evidence", q.ID)
		}
		before := f.Progress.XP
		xp := f.questXP(q.Level, q.XP)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) || f.Progress.XP != before+xp {
			t.Fatal("reward", q.ID)
		}
		completed++
	}
	if completed != 8 {
		t.Fatal(completed)
	}
}

func TestLegacyQuestActionsOpenDialogue(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("warden").point)
	open := func(action, status string) {
		t.Helper()
		xp, gold, pin := f.Progress.XP, f.Gold, f.Pinned
		card := pulse(f, fieldCommand{Action: action}).Council
		if card == nil || card.Selected != "letter" || card.Errand == nil || card.Errand.Status != status {
			t.Fatalf("%s did not open %s", action, status)
		}
		if f.Progress.XP != xp || f.Gold != gold || f.Pinned != pin || f.done("letter") {
			t.Fatal("legacy action committed quest", action)
		}
	}
	open("quest:accept:letter", "offer")
	f.reply("reply:accept:letter")
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	open("quest:letter", "ready")
	open("quest:letter", "ready")
	f.reply("reply:complete:letter")
	if !f.done("letter") {
		t.Fatal("explicit reply did not complete quest")
	}
}

func TestQuestTopic(t *testing.T) {
	f := fresh(t)
	talk := func(id, status string) {
		t.Helper()
		at, pin, xp, gold := f.anchor(), f.Pinned, f.Progress.XP, f.Gold
		v := pulse(f, fieldCommand{Action: "talk:" + id})
		if f.anchor() != at || len(f.path) != 0 || f.pending != "" || f.Pinned != pin || f.Progress.XP != xp || f.Gold != gold {
			t.Fatal("conversation changed movement, tracking or rewards", id)
		}
		if status == "" {
			if f.meeting.host != "" {
				t.Fatal("invalid conversation", id)
			}
			return
		}
		if v.Council == nil || v.Council.Selected != id || v.Council.Errand == nil || v.Council.Errand.Status != status {
			t.Fatal("wrong topic", id, v.Council)
		}
	}
	f.warp(f.place("camp").point)
	talk("soup", "")
	at := f.place("warden").point
	f.warp(at)
	talk("missing", "")
	talk("watch", "")
	f.Foes[0].Chasing = true
	talk("letter", "")
	f.Foes[0].Chasing = false
	f.Pinned = "letter"
	f.path = []point{f.place("camp").point}
	talk("soup", "offer")
	if f.Marks["accepted:soup"] != 0 {
		t.Fatal("preview accepted soup")
	}
	f.reply("reply:accept:soup")
	f.warp(at)
	talk("soup", "")
	f.questItem("craft:broth", 1)
	f.Pinned = "letter"
	talk("letter", "offer")
	talk("soup", "ready")
	if f.done("soup") {
		t.Fatal("preview paid soup")
	}
	f.reply("reply:complete:soup")
	if !f.done("soup") {
		t.Fatal("missing reward")
	}
	f.warp(at)
	talk("soup", "")
}

func TestValeBatchReplies(t *testing.T) {
	f := fresh(t)
	at := f.place("warden").point
	f.warp(at)
	step := func(action string) *councilCard {
		t.Helper()
		card := pulse(f, fieldCommand{Action: action}).Council
		if card == nil || len(f.path) > 0 || f.anchor() != at || f.pending != "" {
			t.Fatal("unexpected departure", action)
		}
		return card
	}
	batch := func(card *councilCard, label string) string {
		t.Helper()
		if len(card.Batch) != 1 || card.Batch[0].Label != label {
			t.Fatalf("expected %s, got %+v", label, card.Batch)
		}
		return "reply:" + card.Batch[0].ID
	}
	accept := batch(step("use:warden"), "Accept all (2)")
	step(accept + ",watch")
	if f.Marks["accepted:letter"] != 0 || f.Marks["accepted:soup"] != 0 {
		t.Fatal("forged list accepted")
	}
	if len(step(accept).Batch) != 0 || f.Marks["accepted:letter"] != 1 || f.Marks["accepted:soup"] != 1 {
		t.Fatal("expected both quests")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	if len(step("use:warden").Batch) != 0 {
		t.Fatal("one ready quest should use the single turn-in")
	}
	f.questItem("craft:broth", 1)
	turn := batch(step("use:warden"), "Turn in all (2)")
	f.warp(f.place("camp").point)
	f.reply(turn)
	if f.done("letter") || f.done("soup") {
		t.Fatal("remote payment")
	}
	f.warp(at)
	turn = batch(step("use:warden"), "Turn in all (2)")
	gold := f.Gold
	paid := step(turn)
	if !f.done("letter") || !f.done("soup") || paid.Quest != "2 quests turned in" || paid.Errand.Gold != f.Gold-gold || paid.Errand.XP != f.Recent[0].XP+f.Recent[1].XP {
		t.Fatalf("wrong payout %+v", paid)
	}
	gold = f.Gold
	step(turn)
	step(accept)
	if gold != f.Gold || f.Marks["accepted:watch"] > 0 {
		t.Fatal("stale reply paid twice or accepted a new offer")
	}
}

func TestValeConversation(t *testing.T) {
	f := fresh(t)
	at := f.place("warden").point
	f.warp(at)
	step := func(action string) fieldFrame {
		t.Helper()
		frame := pulse(f, fieldCommand{Action: action})
		if f.anchor() != at || len(f.path) > 0 || f.pending != "" {
			t.Fatal("conversation moved company", action)
		}
		for _, event := range frame.Events {
			if event.Kind == "open" {
				t.Fatal("opened journal behind dialogue")
			}
		}
		return frame
	}
	check := func(v fieldFrame, id, status string) {
		t.Helper()
		if v.Council == nil || v.Council.Selected != id || v.Council.Errand == nil || v.Council.Errand.Status != status {
			t.Fatalf("expected %s %s, got %+v", id, status, v.Council)
		}
	}
	if f.frame(false).QuestHosts["warden"] != "offer" {
		t.Fatal("missing offer badge")
	}
	v := step("use:warden")
	check(v, "letter", "offer")
	if v.QuestHosts["warden"] != "offer" || len(v.Council.Topics) != 2 {
		t.Fatal("offer priority", v.QuestHosts, v.Council.Topics)
	}
	check(step("reply:topic:soup"), "soup", "offer")
	step("reply:complete:letter")
	step("reply:topic:cloth")
	if f.done("letter") || f.Pinned != "" || f.Marks["accepted:soup"] > 0 {
		t.Fatal("preview committed an action")
	}
	check(step("reply:topic:letter"), "letter", "offer")
	check(step("reply:accept:letter"), "letter", "active")
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	check(step("use:warden"), "letter", "ready")
	v = step("reply:complete:letter")
	check(v, "letter", "done")
	if len(v.Council.Topics) != 4 || v.Council.Errand.XP != 12 {
		t.Fatal("missing receipt or follow-up")
	}
	before := f.Gold
	step("reply:complete:letter")
	if f.Gold != before {
		t.Fatal("duplicate reward")
	}
	if step("reply:track:watch").Council != nil || f.Pinned != "watch" || f.Marks["accepted:watch"] != 0 {
		t.Fatal("tracking a follow-up should only pin it and dismiss the conversation")
	}
	step("use:warden")
	check(step("reply:topic:watch"), "watch", "offer")
	f.questKill(f.foe("mill_bat"))
	if f.Marks["patrol:watch"] != 0 {
		t.Fatal("credit before accepting")
	}
	check(step("reply:accept:watch"), "watch", "active")
	if f.Pinned != "watch" {
		t.Fatal("accepted quest was not pinned")
	}
	f.questKill(f.foe("shade"))
	if f.Marks["patrol:watch"] != 0 {
		t.Fatal("wrong district")
	}
	f.questKill(f.foe("mill_bat"))
	f.questKill(f.foe("stalker"))
	check(step("use:warden"), "watch", "ready")
	f.warp(f.place("camp").point)
	f.reply("reply:complete:watch")
	if f.done("watch") || f.conversation() != nil {
		t.Fatal("remote turn-in")
	}
	f.warp(at)
	v = step("use:warden")
	check(v, "watch", "ready")
	shown := f.questPiece("watch", "")
	preview := v.Council.Errand.Item
	if v.Council.Errand.Icon != shown.Icon || !strings.HasPrefix(preview, "uncommon "+shown.Name+" of the ") {
		t.Fatal("wrong gloves preview", v.Council.Errand)
	}
	v = step("reply:complete:watch")
	check(v, "watch", "done")
	if len(f.Equipment) == 0 || v.Council.Errand.Item != f.Recent[0].Loot || v.Council.Errand.Item == "" {
		t.Fatal("actual reward missing")
	}
	gloves := f.Equipment[len(f.Equipment)-1]
	if preview != gloves.Rarity+" "+gloves.Name || gloves.Slot != "hands" || gloves.Rarity != "uncommon" || gloves.TemplateID != shown.ID || !strings.HasPrefix(v.Council.Errand.Item, shown.Name) {
		t.Fatal("received different gloves", gloves)
	}
}

func TestCinderRoadPairedVictory(t *testing.T) {
	for _, tc := range []struct {
		name, first, second  string
		rise, road, wantRoad int
		paired               bool
	}{
		{"wolf first", "scoria", "saddle_thief", 0, 0, 2, true},
		{"thief first", "saddle_thief", "scoria", 1, 0, 2, true},
		{"legacy split", "saddle_thief", "scoria", 1, 0, 2, true},
		{"finish after Wolf rise", "scoria", "saddle_thief", 3, 0, 2, true},
		{"separate pulls", "scoria", "saddle_thief", 2, 0, 1, false},
		{"disengage", "saddle_thief", "scoria", 1, 0, 1, false},
		{"unrelated wolf", "wood_wolf", "saddle_thief", 0, 0, 0, false},
		{"road already clear", "saddle_thief", "scoria", 1, 2, 2, false},
		{"solo", "saddle_thief", "scoria", 2, 1, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			if tc.name != "solo" {
				f.unlock("rook")
				f.unlock("mira")
			}
			f.awardXP(f.rules.Levels[3])
			for _, id := range []string{"letter", "watch", "waterline"} {
				f.questItem("done:"+id, 1)
			}
			f.warp(f.place("farmer").point)
			if !f.questAction("quest:accept:drovers") {
				t.Fatal("missing drovers offer")
			}
			q := f.questLead("drovers")
			f.Marks["first:drovers"] = tc.rise
			f.Marks["patrol:drovers"] = tc.rise + tc.road
			if tc.name == "legacy split" {
				delete(f.Marks, "first:drovers")
			}
			f = reloadOrders(t, f)
			f.warp(point{36, -14})
			a, b := f.foe(tc.first), f.foe(tc.second)
			a.Chasing = true
			b.Chasing = tc.name != "separate pulls" && tc.name != "solo"
			f.hit(a, tank, a.HP+100, "attack")
			if a.ID == "saddle_thief" && f.progress(q) != tc.rise+tc.road {
				t.Fatal("thief alone advanced a wolf quota")
			}
			if tc.name == "disengage" {
				b.disengage()
				b.Returning = false
			}
			if tc.paired {
				if !strings.Contains(f.Progress.Message, q.PairedVictory.Finish) {
					t.Fatal("missing prompt to finish the road ambush", f.Progress.Message)
				}
				f = reloadOrders(t, f)
				b = f.foe(tc.second)
				if focus := f.focusCredit(b); focus == nil || focus.Count != 1 || focus.Goal != 2 {
					t.Fatal("missing surviving ambusher on reload", focus)
				}
			}
			b.Chasing = true
			f.hit(b, tank, b.HP+100, "attack")
			f = reloadOrders(t, f)
			wantRise := tc.rise
			if tc.first == "wood_wolf" {
				wantRise++
			}
			rise, road := f.patrolCounts(q)
			if rise != wantRise || road != tc.wantRoad || (f.Marks["paired:drovers"] > 0) != tc.paired {
				t.Fatalf("rise=%d road=%d paired=%d", rise, road, f.Marks["paired:drovers"])
			}
			if (f.hostStatus(q) == "ready") != (rise+road == q.Goal) {
				t.Fatal("turn-in bypassed a quota")
			}
			if road == 2 && f.questAdvice(q) != "" {
				t.Fatal("still advising a cleared Cinder road")
			}
			if tc.paired && rise < 3 {
				if f.patrolDestination(q).ID != q.To || !strings.Contains(f.patrolObjective(q), "Wolf rise") ||
					!slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
						return row.ID == q.ID && row.Progress == fmt.Sprintf("%d / 5", rise+road) && !row.Ready && !strings.Contains(row.Description, q.PartyAdvice)
					}) {
					t.Fatal("missing unfinished Wolf rise objective")
				}
			}
			if tc.paired {
				f.warp(f.place(q.NPC).point)
				gold := f.Gold
				if rise < 3 {
					if f.questAction("quest:"+q.ID) || f.Gold != gold {
						t.Fatal("premature road reward")
					}
					return
				}
				if !f.openQuestTopic(q.ID) {
					t.Fatal("missing drovers conversation")
				}
				card := f.hostCard()
				if card == nil || card.Errand == nil || card.Errand.Count != rise+road || card.Errand.Goal != 5 {
					t.Fatal("road ambush replaced the full quest count")
				}
				if !f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
					t.Fatal("expected one normal reward for both quotas")
				}
			}
		})
	}
}

func TestQuarryPairedVictory(t *testing.T) {
	for _, tc := range []struct {
		name, first, second string
		slate, mine         int
	}{
		{"lookout first", "slate", "mine", 2, 2},
		{"hoist first", "mine", "slate", 2, 2},
		{"reload during fight", "slate", "mine", 2, 2},
		{"separate pulls", "slate", "mine", 1, 1},
		{"before acceptance", "slate", "mine", 0, 1},
		{"survivor disengages", "mine", "slate", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			var q questDef
			for _, entry := range f.questBook {
				if entry.ID == "mine" {
					q = entry
					break
				}
			}
			if q.Goal != 4 {
				t.Fatal("expected two guards at each quarry post", q.Goal)
			}
			f.questItem("done:"+q.After, 1)
			accept := func() {
				t.Helper()
				f.warp(f.place(q.NPC).point)
				if !f.questAction("quest:accept:"+q.ID) || f.progress(q) != 0 {
					t.Fatal("expected fresh quarry order")
				}
			}
			if tc.name != "before acceptance" {
				accept()
			}
			bend := point{24, -36}
			f.warp(bend)
			f.foe("slate").point = point{22, -36}
			f.foe("mine").point = point{28, -35}
			first, second := f.foe(tc.first), f.foe(tc.second)
			first.Chasing = true
			second.Chasing = tc.name != "separate pulls" && tc.name != "before acceptance"
			f.hit(first, tank, first.HP+100, "attack")
			if tc.name == "before acceptance" {
				accept()
				f.warp(bend)
			} else if f.progress(q) != 1 {
				t.Fatal("expected one credit after first kill", f.progress(q))
			}
			switch tc.name {
			case "reload during fight":
				f = reloadOrders(t, f)
				second = f.foe(tc.second)
				if second == nil || !second.Chasing || f.progress(q) != 1 {
					t.Fatal("lost active quarry fight on reload")
				}
			case "survivor disengages":
				second.disengage()
				second.Returning = false
			}
			second.Chasing = true
			if hint := f.patrolHint(q, f.patrolDestination(q)); (hint == q.PairedVictory.Finish) != (tc.slate+tc.mine == q.Goal) {
				t.Fatal("wrong surviving thief hint", hint)
			}
			if tc.slate+tc.mine == q.Goal {
				if focus := f.focusCredit(second); focus == nil || focus.Count != 1 || focus.Goal != 2 {
					t.Fatal("wrong focused rescue count", focus)
				}
				if !slices.ContainsFunc(f.frame(false).Quests, func(row journalEntry) bool {
					return row.ID == q.ID && row.Progress == "1 / 2" && row.Objective == q.PairedVictory.Finish
				}) {
					t.Fatal("journal failed to show surviving thief")
				}
				for _, enemy := range f.Foes {
					if enemy.ID == tc.first && enemy.Respawn <= f.rules.PatrolRelief {
						t.Fatal("first thief put on the short respawn during a paired fight")
					}
				}
			}
			f.hit(second, tank, second.HP+100, "attack")
			check := func() {
				t.Helper()
				slate, mine := f.patrolCounts(q)
				if f.Progress.Wins != 2 || slate != tc.slate || mine != tc.mine || f.progress(q) != tc.slate+tc.mine {
					t.Fatalf("wins %d, slate %d, mine %d, progress %d", f.Progress.Wins, slate, mine, f.progress(q))
				}
				if tc.slate+tc.mine == q.Goal && f.hostStatus(q) != "ready" {
					t.Fatal("paired victory did not unlock turn-in")
				}
			}
			check()
			f = reloadOrders(t, f)
			check()
			if tc.slate+tc.mine == q.Goal {
				if f.patrolObjective(q) != q.PairedVictory.Success {
					t.Fatal("paired victory should replace the two quotas")
				}
				f.warp(f.place(q.NPC).point)
				gold := f.Gold
				if !f.questAction("quest:"+q.ID) || f.Gold != gold+q.Gold || f.questAction("quest:"+q.ID) {
					t.Fatal("paired victory must pay the normal reward exactly once", f.Progress.Message)
				}
			}
		})
	}
}

func TestPatrolRelief(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		f := fresh(t)
		var q questDef
		for _, entry := range f.questBook {
			if entry.ID == "levy" {
				q = entry
			}
		}
		f.questItem("done:"+q.After, 1)
		a, b, id := f.place(q.To), f.place(q.Alternate), q.Patrols[0]
		if reverse {
			a, b, id = b, a, q.Patrols[1]
		}
		e := f.foe(id)
		normal := f.rules.Foes[e.Kind].Respawn
		f.hit(e, 0, e.HP+100, "attack")
		if e.Respawn != normal {
			t.Fatal("ordinary encounter shortened")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:"+q.ID) || f.progress(q) != 0 || e.Respawn != f.rules.PatrolRelief {
			t.Fatal("missing first patrol after acceptance")
		}
		f.warp(a.point)
		for i := range 3 {
			if f.patrolDestination(q).ID != a.ID || !strings.Contains(f.patrolHint(q, a), "returns in") {
				t.Fatal("left an unfinished patrol", a.ID, i)
			}
			for j := range f.Foes {
				if &f.Foes[j] == e {
					f.advanceFoe(j, f.rules.PatrolRelief)
					f.advanceFoe(j, 0.1)
				}
			}
			if f.foe(id) == nil {
				t.Fatal("missing patrol")
			}
			f.hit(e, 0, e.HP+100, "attack")
			if i < 2 && e.Respawn != f.rules.PatrolRelief {
				t.Fatal("slow reinforcement")
			}
		}
		if f.progress(q) != 3 || f.patrolDestination(q).ID != b.ID || e.Respawn != normal {
			t.Fatal("patrol failed to return to normal", a.ID)
		}
	}
}

func TestSharedPatrolNotice(t *testing.T) {
	for _, pin := range []string{"waterline", memoryID("mira", 2)} {
		f := fresh(t)
		f.Lineup[0] = "mira"
		f.Unlocked["mira"] = true
		f.Chapters = map[string]int{"mira": len(f.story("mira").Steps)}
		f.questItem("done:"+memoryID("mira", 0), 1)
		f.questItem("done:watch", 1)
		f.questItem("accepted:waterline", 1)
		f.questItem("accepted:"+memoryID("mira", 2), 1)
		f.Pinned = pin
		f.Progress.Message = "Victory"
		f.questKill(f.foe("reedling"))
		goal := 2
		if pin != "waterline" {
			goal = 3
		}
		if f.Marks["patrol:waterline"] != 1 || f.Marks["memory:"+memoryID("mira", 2)] != 1 || f.Progress.Message != fmt.Sprintf("Victory • Reed bend 1/%d", goal) {
			t.Fatal("expected both credits and only the pinned quota", pin, f.Progress.Message)
		}
	}
}

func TestHiddenPatrolNotice(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing patrol")
	}
	f.HideObjective = true
	e := f.foe("barley")
	f.hit(e, tank, e.HP, "attack")
	if f.Marks["patrol:letter"] != 1 || !strings.Contains(f.Progress.Message, "XP") || strings.Contains(f.Progress.Message, "1/1") {
		t.Fatal("hidden objective changed credit or exposed directions", f.Progress.Message)
	}
}

func TestPatrolSplitSave(t *testing.T) {
	f := fresh(t)
	f.questItem("done:letter", 1)
	f.questItem("accepted:watch", 1)
	f.questKill(f.foe("stalker"))
	file := filepath.Join(t.TempDir(), "split.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	f, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	f.questKill(f.foe("stalker"))
	for _, q := range f.frame(false).Quests {
		if q.ID == "watch" {
			if q.Ready || q.Action != "use:mill_span" || q.Objective != "Mill Bat · Mill bridge" || q.PatrolProgress != "Lv 1 · Mill bridge 0/1\nLv 2 · East road bend 1/1" {
				t.Fatal(q)
			}
			f.questKill(f.foe("mill_bat"))
			if f.Marks["patrol:watch"] != 2 {
				t.Fatal("missing bridge credit")
			}
			return
		}
	}
	t.Fatal("missing patrol")
}

func TestRegionalGuardianReturn(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			i := slices.IndexFunc(r.Steps, func(s wildStep) bool { return s.Guardian != "" })
			stage := r.Steps[i]
			f.questItem("route:"+r.ID, i)
			e := f.foe(stage.Guardian)
			e.HP = 1
			f.warp(e.point)
			pulse(f, fieldCommand{Action: "engage:" + e.ID})
			waitFor(t, f, func() bool { return e.HP == 0 })
			if f.Marks["guardian:"+e.ID] != 1 {
				t.Fatal("missing kill credit")
			}
			f.warp(f.place("camp").point)
			for ticks := int(e.Respawn*10) + 5; ticks > 0; ticks-- {
				f.fight(.1)
			}
			if e.HP != 0 || e.Chasing {
				t.Fatal("credited guardian returned before interaction")
			}
			path := filepath.Join(t.TempDir(), "guardian.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if f.foe(stage.Guardian) != nil || f.Marks["guardian:"+stage.Guardian] != 1 {
				t.Fatal("lost guardian credit on reload")
			}
			approach := f.place(stage.Site).point
			approach.X -= 10
			f.warp(approach)
			use(t, f, stage.Site)
			if f.wildStep(r) != i+1 {
				t.Fatalf("return blocked by %s, battle=%t, message=%q", e.Name, f.inBattle(), f.Progress.Message)
			}
			f.warp(f.place("camp").point)
			for ticks := int(f.rules.Foes[e.Kind].Respawn*10) + 5; ticks > 0; ticks-- {
				f.fight(.1)
			}
			if f.foe(stage.Guardian) == nil {
				t.Fatal("guardian did not resume patrol after interaction")
			}
		})
	}
}

func TestRegionalGuardianLegacyRespawn(t *testing.T) {
	f := fresh(t)
	r := f.wild.Regions[0]
	i := slices.IndexFunc(r.Steps, func(s wildStep) bool { return s.Guardian != "" })
	id := r.Steps[i].Guardian
	f.questItem("route:"+r.ID, i)
	f.questItem("guardian:"+id, 1)
	e := f.foe(id)
	f.warp(e.point)
	pulse(f, fieldCommand{Action: "engage:" + id})
	if !e.Chasing {
		t.Fatal("expected old save during repeated guardian fight")
	}
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if next.inBattle() || next.foe(id) != nil || next.Target == id || next.Progress.XP != f.Progress.XP || len(next.Drops) != len(f.Drops) {
		t.Fatal("restoring a credited guardian left combat active or paid another kill")
	}
	use(t, next, r.Steps[i].Site)
	if next.wildStep(r) != i+1 {
		t.Fatal(next.Progress.Message)
	}
}

func TestRegionalGuardianCredit(t *testing.T) {
	f := fresh(t)
	check := func(e *foeState, key string, stage int) {
		t.Helper()
		id := e.ID
		f.questKill(e)
		if f.Marks["guardian:"+id] != 0 {
			t.Fatal("early credit", id)
		}
		f.questItem(key, stage)
		f.questKill(e)
		f.questKill(e)
		if f.Marks["guardian:"+id] != 1 {
			t.Fatal("expected one credit", id)
		}
	}
	for _, r := range f.wild.Regions {
		for i, step := range r.Steps {
			if step.Guardian != "" {
				check(f.foe(step.Guardian), "route:"+r.ID, i)
			}
		}
	}
	check(f.foe(f.wild.Delta.Tale.Guardian), deltaFlow, 1)
	check(f.tollKeeper(), bells, 3)
}

func TestLocalPatrolMigration(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		f := fresh(t)
		f.questItem("done:letter", 1)
		f.questItem("kill:bat", 1)
		if legacy {
			f.LocalPatrols = false
		}
		file := filepath.Join(t.TempDir(), "watch.json")
		for i := range 2 {
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			if legacy {
				want = 1
			}
			if !f.LocalPatrols || f.Marks["patrol:watch"] != want || f.Marks["accepted:watch"] != want {
				t.Fatal("wrong migrated patrol credit", legacy, i, f.Marks)
			}
			f.questItem("kill:bat", 1)
		}
	}
}

func TestOfferMigration(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		for _, id := range []string{"letter", "mine", "brew", "smith", "soup"} {
			f := fresh(t)
			f.ExplicitOffers = !legacy
			for _, q := range f.questBook {
				if q.ID != id {
					continue
				}
				if q.After != "" {
					f.questItem("done:"+q.After, 1)
				}
				event := q.Event
				if len(q.Patrols) > 0 {
					event = "visit:" + q.NPC
				}
				f.questItem(event, 1)
				path := filepath.Join(t.TempDir(), "offers.json")
				for range 2 {
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					var err error
					f, err = testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					if !f.ExplicitOffers || (f.progress(q) == q.Goal) != legacy {
						t.Fatal(id, legacy, f.Marks)
					}
				}
				f.warp(f.place(q.NPC).point)
				if !legacy {
					if f.questAction("quest:"+id) || !f.questAction("quest:accept:"+id) || f.progress(q) != 0 {
						t.Fatal(id, f.Marks)
					}
					f.questItem(event, 1)
					if q.WorkSite != "" {
						if !f.needsInvestigation(q) || f.questAction("quest:"+id) {
							t.Fatal("new order skipped work site", id)
						}
						f.warp(f.place(q.WorkSite).point)
						use(t, f, q.WorkSite)
						f.warp(f.place(q.NPC).point)
					}
					if len(q.Patrols) > 0 {
						if f.progress(q) != 0 {
							t.Fatal(id, "visit earned patrol credit")
						}
						continue
					}
				}
				if !f.questAction("quest:"+id) || f.questAction("quest:"+id) {
					t.Fatal(id, legacy, f.Marks)
				}
			}
		}
	}
}

func weavePatch(t *testing.T, f *fieldSession) {
	t.Helper()
	f.warp(f.place("bench").point)
	v := pulse(f, fieldCommand{Action: "use:bench"})
	if len(v.Recipes) < 2 || v.Recipes[0].ID != "quest_cloth" || !v.Recipes[0].CanMake {
		t.Fatal("missing workbench recipe", v.Station, v.Message)
	}
	v = pulse(f, fieldCommand{Action: "make:quest_cloth"})
	if f.Marks["delivery:cloth"] != 2 || v.Recipes[0].ID == "quest_cloth" {
		t.Fatal("patch not woven", v.Message)
	}
	f.warp(f.place("farmer").point)
}

func TestValePatchFromGarden(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing offer")
	}
	check := func(site, action, progress string) {
		t.Helper()
		start := f.anchor()
		var frame fieldFrame
		f.questRows(&frame)
		for _, row := range frame.Quests {
			if row.ID == "cloth" {
				if row.Action != "use:"+site || !strings.Contains(row.Objective, action) || row.Progress != progress || start != f.anchor() {
					t.Fatalf("wanted %s %s %s, got %s %s %s", site, action, progress, row.Action, row.Objective, row.Progress)
				}
				return
			}
		}
		t.Fatal("missing cloth")
	}
	check("farm", "Plant Flax", "0 / 2")
	f.warp(f.place("farm").point)
	f.give("pumpkin_seed", 1)
	f.commerce("seed:pumpkin")
	if f.Beds["farm"].ID != "pumpkin" {
		t.Fatal("missing squash")
	}
	check("plot", "Plant Flax", "0 / 2")
	f.warp(f.place("plot").point)
	f.commerce("seed:flax")
	check("plot", "Water Flax", "0 / 2")
	f.commerce("water:plot:flax")
	if f.Progress.Message != "Flax watered." {
		t.Fatal(f.Progress.Message)
	}
	check("plot", "Flax •", "0 / 2")
	f.Elapsed = f.Beds["plot"].Due
	f.grow()
	f.warp(f.place("farm").point)
	check("plot", "Harvest Flax", "0 / 2")
	f.warp(f.place("plot").point)
	f.commerce("harvest:plot:flax")
	check("plot", "Need 1 more", "1 / 2")
	path := filepath.Join(t.TempDir(), "flax.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Progress.Message == "" || f.frame(true).Message != "" || f.frame(false).Message != "" {
		t.Fatal("lost saved feedback or replayed previous harvest after reload", f.Progress.Message)
	}
	check("plot", "Plant Flax", "1 / 2")
	f.commerce("seed:flax")
	if !strings.Contains(f.frame(false).Message, "Flax planted") {
		t.Fatal("new planting notice suppressed")
	}
	f.Elapsed = f.Beds["plot"].Due
	f.grow()
	f.commerce("harvest:plot:flax")
	check("bench", "Weave", "0 / 1")
	weavePatch(t, f)
	f.warp(f.place("bench").point)
	check("farmer", "awning patch", "1 / 1")
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:cloth") || f.questAction("quest:cloth") || f.Beds["farm"].ID != "pumpkin" {
		t.Fatal("bad handoff or unrelated crop lost")
	}
}

func TestValePatch(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing offer")
	}
	f.give("flax", 1)
	f.warp(f.place("bench").point)
	f.commerce("make:quest_cloth")
	if f.count("flax") != 1 {
		t.Fatal("short recipe consumed flax")
	}
	f.warp(f.place("market").point)
	f.Gold += 30
	f.commerce("buy:flax")
	f.warp(f.place("farmer").point)
	f.commerce("make:quest_cloth")
	if f.count("flax") != 2 || f.questAction("quest:cloth") {
		t.Fatal("prepared goods skipped weaving")
	}
	row := func() journalEntry {
		for _, q := range f.frame(false).Quests {
			if q.ID == "cloth" {
				return q
			}
		}
		t.Fatal("missing cloth")
		return journalEntry{}
	}
	if q := row(); q.Ready || q.Action != "use:bench" || q.Progress != "0 / 1" {
		t.Fatal("missing bench directions", q)
	}
	weavePatch(t, f)
	if f.count("flax") != 0 {
		t.Fatal("unspent flax")
	}
	f.give("flax", 2)
	f.warp(f.place("bench").point)
	f.commerce("make:quest_cloth")
	if f.count("flax") != 2 || f.questAction("quest:cloth") {
		t.Fatal("duplicate weaving or remote reward")
	}
	path := filepath.Join(t.TempDir(), "patch.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if q := row(); !q.Ready || q.Action != "use:farmer" || !strings.Contains(q.Objective, "awning patch") || strings.Contains(q.Description, "Grow two flax") {
		t.Fatal("lost patch", q)
	}
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:cloth") || f.count("flax") != 2 || f.questAction("quest:cloth") {
		t.Fatal("bad handoff")
	}
}

func TestValePreparedDelivery(t *testing.T) {
	f := fresh(t)
	f.give("flax", 2)
	f.warp(f.place("farmer").point)
	if f.questAction("quest:cloth") || f.count("flax") != 2 || !f.questAction("quest:accept:cloth") {
		t.Fatal("prepared goods bypassed acceptance")
	}
	delete(f.Marks, "prepare:cloth")
	f.warp(f.place("warden").point)
	if f.questAction("quest:cloth") || f.count("flax") != 2 {
		t.Fatal("remote delivery")
	}
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:cloth") || f.count("flax") != 0 {
		t.Fatal("prepared goods refused")
	}
}

func TestValeChests(t *testing.T) {
	f := fresh(t)
	f.questItem("chest", 3)
	f.Refill["abbey"] = 1
	f.questItem("accepted:cache", 1)
	for _, q := range f.questBook {
		if q.ID == "cache" && f.progress(q) != 1 {
			t.Fatal("unrelated treasures counted")
		}
	}
	var frame fieldFrame
	f.questFrame(&frame)
	for _, q := range frame.Quests {
		if q.ID == "cache" && q.Action == "use:cache" {
			return
		}
	}
	t.Fatal("no trackable unopened chest")
}

func TestDungeonReturnSafety(t *testing.T) {
	for _, exit := range []string{"vault_exit", "vault_return", "amber_exit", "amber_return", surface} {
		for _, party := range []string{"solo", "trio"} {
			if exit == surface && party == "solo" {
				continue
			}
			t.Run(exit+"/"+party, func(t *testing.T) {
				f := fresh(t)
				if party == "trio" {
					f.unlock("rook")
					f.unlock("mira")
					f.awardXP(f.rules.Levels[5])
				}
				if exit == surface {
					f.awardXP(f.rules.Levels[f.court.Dock.Level-1] - f.Progress.XP)
					f.Lock = &lockRun{Phase: "assign", PreviousPin: "letter"}
					f.Pinned = lockQuest
				}
				f.warp(f.place(exit).point)
				frame := pulse(f, fieldCommand{Action: "use:" + exit})
				at := f.anchor()
				if at.X > 150 || len(f.mesh.route(at, f.place("camp").point)) == 0 {
					t.Fatal("unreachable return", at)
				}
				if exit == surface && (f.Pinned != "letter" || f.inLock()) {
					t.Fatal("surface lost prior quest")
				}
				for tick := range 300 {
					if frame.Combat || f.inBattle() || f.Target != "" || f.ReturningGrace != 0 || f.anchor() != at {
						t.Fatalf("level %d at %v after %d ticks target %q: %s", f.level(), at, tick, f.Target, frame.Message)
					}
					frame = pulse(f, fieldCommand{})
				}
				t.Logf("level %d idle at %v", f.level(), at)
				if !strings.HasPrefix(exit, "amber_") {
					if at != f.quarryLanding.point || !f.mesh.clear(at, f.place("gateway").point) {
						t.Fatal("lost path to gate", at)
					}
					f.warp(f.place("gateway").point)
					for range 120 {
						f.fight(.1)
						if f.inBattle() {
							break
						}
					}
					if !f.foe("drowned").Chasing {
						t.Fatal("gate patrol no longer challenges returning heroes")
					}
				}
			})
		}
	}
}

func TestMillRestoration(t *testing.T) {
	f := fresh(t)
	f.questSite(f.place("dawn"))
	f.questSite(f.place("dusk"))
	if f.frame(true).MillRunning {
		t.Fatal("bells alone freed the wheel")
	}
	e := f.foe(f.reprise.Boss)
	f.hit(e, 0, e.HP+100, "attack")
	if !f.frame(false).MillRunning || !reloadOrders(t, f).frame(true).MillRunning {
		t.Fatal("the first victory should restore the wheel before turn-in and across reload")
	}
	f = fresh(t)
	f.questItem("done:queen", 1)
	if !f.frame(true).MillRunning {
		t.Fatal("older completion without kill history lost the wheel")
	}
}

func TestVaultGateDifficulty(t *testing.T) {
	f := fresh(t)
	e := f.foe("drowned")
	if e == nil || e.dist(f.place("gateway").point) > e.Aggro || e.Level != 5 || f.rules.Foes[e.Kind].Boss {
		t.Fatal("the vault gate needs a level-five ordinary guard", e)
	}
	if boss := f.foe("vault_belfry"); boss == nil || boss.Level != 7 {
		t.Fatal("unexpected belfry difficulty", boss)
	}
}

func TestReturningBondGates(t *testing.T) {
	for _, hero := range []string{"brin", "rook", "vara"} {
		t.Run(hero, func(t *testing.T) {
			f := fresh(t)
			f.unlock(hero)
			f.swap(hero)
			f.Chapters = map[string]int{hero: len(f.story(hero).Steps)}
			prev, id := memoryID(hero, 2), memoryID(hero, 3)
			f.questItem("done:"+prev, 1)
			f.questItem("picked:"+prev+":evidence", 1)
			book := f.openBook()
			q := book[slices.IndexFunc(book, func(q questDef) bool { return q.ID == id })]
			lead := f.questDirections(q).Description
			target := "vault_hound"
			if hero == "brin" {
				target = "vault_belfry"
				if !strings.Contains(lead, "Dawn bell") || !strings.Contains(lead, "Dusk bell") || !strings.Contains(lead, q.AfterEvidence) {
					t.Fatal("missing clapper or first descent", lead)
				}
				f.questSite(f.place("dawn"))
				if text := f.questDirections(q).Description; strings.Contains(text, "Dawn bell") || !strings.Contains(text, "Dusk bell") {
					t.Fatal("wrong remaining bell", text)
				}
				f.questSite(f.place("dusk"))
			} else {
				if !strings.Contains(lead, "three trees") {
					t.Fatal("missing puzzle", lead)
				}
				for range len(f.court.Wings) {
					if f.Marks["amber:opened"] > 0 {
						break
					}
					tree := f.court.Wings[f.court.nextTree[f.lights()]]
					f.questSite(f.place(tree.Site.ID))
				}
			}
			f.questKill(f.foe(target))
			f.warp(f.place(q.NPC).point)
			if !f.openQuestTopic(id) || !strings.Contains(f.conversation().Clue, "is open") {
				t.Fatal("offered a solved puzzle", f.questDirections(q).Description)
			}
			f.reply("reply:accept:" + id)
			if f.hostStatus(q) != "active" {
				t.Fatal("prior boss kill counted")
			}
			checkReserveStory(t, f, id, "is open")
			f.questSite(f.place(q.To))
			if !strings.Contains(f.Progress.Message, "open") || strings.Contains(f.questDirections(q).Description, "is open") {
				t.Fatal("stale entry directions", f.Progress.Message)
			}
			f.questKill(f.foe(target))
			f.warp(f.place(q.NPC).point)
			if hero == "brin" {
				f = ringRollCall(t, f)
			}
			if q.ReturnNote == "" || q.ReadyLine == "" || f.questDirections(q).Description != q.ReturnNote || !f.openQuestTopic(id) || f.conversation().Clue != q.ReadyLine {
				t.Fatal("missing personal return", f.questDirections(q).Description)
			}
			checkReserveStory(t, f, id, q.ReturnNote)
		})
	}
}

func TestBondBossDirections(t *testing.T) {
	for _, companion := range []string{"rook", "vara", "brin"} {
		t.Run(companion, func(t *testing.T) {
			f := fresh(t)
			f.unlock(companion)
			f.swap(companion)
			f.Chapters = map[string]int{companion: len(f.story(companion).Steps)}
			f.questItem("done:"+memoryID(companion, 2), 1)
			id := memoryID(companion, 3)
			quest := func() journalEntry {
				t.Helper()
				for _, q := range f.frame(false).Quests {
					if q.ID == id {
						return q
					}
				}
				t.Fatal("missing bond", id)
				return journalEntry{}
			}
			offer := quest()
			if !strings.Contains(offer.Description, "Three heroes recommended") {
				t.Fatal("missing boss warning", offer)
			}
			host := f.place(strings.TrimPrefix(offer.Action, "use:"))
			f.warp(host.point)
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("missing bond offer", id)
			}
			gate := strings.TrimPrefix(quest().Action, "use:")
			f.questSite(f.place(gate))
			target, exit := "vault_hound", "amber_return"
			if gate == "gateway" {
				target, exit = "vault_belfry", "vault_return"
				for _, step := range []string{"dawn", "dusk", "vault_seal"} {
					if got := quest().Action; got != "use:"+step {
						t.Fatal("wrong bell or seal", got)
					}
					f.questSite(f.place(step))
				}
			} else {
				for range len(f.court.Wings) {
					if f.Marks["amber:opened"] > 0 {
						break
					}
					q := quest()
					tree := f.place(strings.TrimPrefix(q.Action, "use:"))
					if tree.Kind != "dial" || q.Objective != f.court.Inscription {
						t.Fatal("expected tree before arch", q)
					}
					f.questSite(tree)
				}
				if got := quest().Action; got != "use:amber_arch" || f.Marks["amber:opened"] == 0 {
					t.Fatal("missing open arch", got)
				}
				f.questSite(f.place("amber_arch"))
			}
			if q := quest(); q.Action != "" || q.Ready || !strings.Contains(q.Objective, "Defeat") {
				t.Fatal("premature exit", q)
			}
			f.questKill(f.foe(target))
			if q := quest(); q.Action != "use:"+exit || !q.Ready || strings.Contains(q.Description, "Three heroes recommended") {
				t.Fatal("missing return after boss", q)
			}
		})
	}
}

func TestSmithOrderDeposits(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	leader := f.Lineup[f.Leader]
	study := f.Studies[leader]
	study.Primaries = []string{"Blacksmithing"}
	f.Studies[leader] = study
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:smith") {
		t.Fatal("missing order")
	}
	f.warp(f.place("smith").point)
	f.setCount("iron", 4)
	f.RecipePin = "oreblade"
	f.Pinned = "smith"

	f.setCount("iron", 0)
	check := func(want string) {
		t.Helper()
		var frame fieldFrame
		f.questRows(&frame)
		for _, q := range frame.Quests {
			if q.ID == "smith" && q.Action == "use:"+want {
				return
			}
		}
		t.Fatal("expected smith order to point to", want)
	}
	check("ridge_iron")
	use(t, f, "ridge_iron")
	check("mill_iron")
	f.Refill["mill_iron"] = f.Elapsed + 60
	check("iron")
	f.Refill["ridge_iron"] = f.Elapsed + 1
	check("ridge_iron")
	f.warp(f.place("shaft").point)
	check("iron")
	f.setCount("iron", 2)
	check("smith")
}

func TestPersonalBladeDuringOrder(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	leader := f.Lineup[f.Leader]
	study := f.Studies[leader]
	study.Primaries = []string{"Blacksmithing"}
	f.Studies[leader] = study
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:smith") {
		t.Fatal("missing order")
	}
	f.warp(f.place("smith").point)
	f.setCount("iron", 4)
	f.RecipePin = "oreblade"
	f.Pinned = "smith"

	orders := f.craftOrders("craft:oreblade")
	if len(orders) != 1 {
		t.Fatal("missing smith reservation")
	}
	q := *orders[0]
	gear := len(f.Equipment)
	frame := pulse(f, fieldCommand{Action: "make:keep:oreblade"})
	if len(f.Equipment) != gear+1 || f.count("iron") != 2 || f.progress(q) != 0 || f.Marks[q.Event] != 1 || f.Pinned != "smith" {
		t.Fatal("personal blade consumed order or wrong materials", f.Progress.Message)
	}
	if !slices.ContainsFunc(frame.Events, func(e fieldEvent) bool { return e.Kind == "craft" && e.GearID == f.Equipment[gear].ID }) {
		t.Fatal("missing personal blade receipt")
	}
	for _, recipe := range frame.Recipes {
		if recipe.ID == "oreblade" && (recipe.KeepReview == nil || recipe.BatchReview != nil) {
			t.Fatal("review only the personal batch", recipe)
		}
	}
	pulse(f, fieldCommand{Action: "make:keep:oreblade"})
	if f.count("iron") != 2 || f.progress(q) != 0 {
		t.Fatal("personal batch spent reserved iron")
	}
	pulse(f, fieldCommand{Action: "make:oreblade"})
	if len(f.Equipment) != gear+1 || f.count("iron") != 0 || f.progress(q) != 1 || f.Marks[q.Event] != 2 {
		t.Fatal("wrong allocation on delivery")
	}
	f.setCount("iron", 2)
	pulse(f, fieldCommand{Action: "make:keep:oreblade"})
	if len(f.Equipment) != gear+1 || f.count("iron") != 2 {
		t.Fatal("stale personal command spent supplies")
	}
}

func TestCraftQuestDirections(t *testing.T) {
	nodes := map[string]string{
		"iron": "iron", "sage": "well", "mint": "mint", "brook": "millrace",
		"honey": "apiary", "apple": "apple", "trout": "crossing",
	}
	for _, id := range []string{"smith", "brew", "soup", "bond_alden_3", "bond_mira_3", "bond_kest_3", "bond_fenn_2", "bond_sol_3"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			var q questDef
			for _, entry := range slices.Concat(f.questBook, f.memories) {
				if entry.ID == id {
					q = entry
					break
				}
			}
			index := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return q.Event == "craft:"+r.ID })
			if index < 0 {
				t.Fatal("missing craft order", id)
			}
			r := f.economy.Recipes[index]
			if q.Companion != "" {
				f.unlock(q.Companion)
				f.swap(q.Companion)
				f.Chapters = map[string]int{q.Companion: len(f.story(q.Companion).Steps)}
				f.questItem("done:"+memoryID(q.Companion, 0), 1)
			}
			if q.After != "" && q.After != "opening" {
				f.questItem("done:"+q.After, 1)
			}
			f.openSchool()
			f.Gold = 100
			row := func() journalEntry {
				t.Helper()
				var view fieldFrame
				f.questRows(&view)
				for _, item := range view.Quests {
					if item.ID == id {
						return item
					}
				}
				t.Fatal("missing journal entry", id)
				return journalEntry{}
			}
			f.warp(f.place(q.NPC).point)
			if got := row(); !got.Offer || got.Action != "quest:accept:"+id || got.Supply != "" || got.Recipe != "" {
				t.Fatal("supplies displaced the local offer", got)
			}
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("could not accept", id)
			}
			_, secondary := f.school.Secondary[r.Profession]
			if secondary {
				if got := row(); got.Action != "use:"+q.To || !strings.Contains(got.Objective, "Learn "+r.Profession) || !strings.Contains(got.Objective, "Crafting") || got.Recipe != "" {
					t.Fatal("missing station training lead", got)
				}
				f.warp(f.place(q.To).point)
				pulse(f, fieldCommand{Action: fmt.Sprintf("trade:train:%s:%d:%s", r.Profession, f.school.Ranks[0].Cap, f.Lineup[f.Leader])})
				if f.secondarySkill(r.Profession) != 1 {
					t.Fatal("failed to learn", r.Profession)
				}
				f.warp(f.place(q.NPC).point)
			}
			for item, n := range r.Needs {
				f.setCount(item, n)
			}
			if r.Level > 1 {
				got := row()
				if got.Recipe == r.ID || !strings.Contains(got.Objective+" "+got.Description, r.Profession) {
					t.Fatal("missing practice guidance", got)
				}
				lesson, found := f.practiceRecipe(r)
				if !found {
					t.Fatal("no practice recipe")
				}
				for item, n := range lesson.Needs {
					f.setCount(item, max(f.count(item), f.ingredientClaims().needed(item))+n)
				}
				if got := row(); got.Recipe != lesson.ID || got.Action != "use:"+q.To || got.Ready {
					t.Fatal("practice materials did not lead to a lesson", got)
				}
				f.warp(f.place(q.To).point)
				pulse(f, fieldCommand{Action: "make:" + lesson.ID})
				if f.progress(q) != 0 || f.tradeXP(r.Profession) == 0 {
					t.Fatal("practice must train the trade without filling the order", lesson.ID, f.Progress.Message)
				}
				if secondary {
					target := secondaryRequirement(r.Level)
					for f.secondarySkill(r.Profession) < target {
						before := f.secondarySkill(r.Profession)
						for item, n := range lesson.Needs {
							f.give(item, n)
						}
						got := row()
						if got.Recipe != lesson.ID || !strings.Contains(got.Objective, fmt.Sprintf("Skill %d/%d", before, target)) {
							t.Fatal("missing skill progress", got)
						}
						pulse(f, fieldCommand{Action: "make:" + lesson.ID})
						if f.secondarySkill(r.Profession) <= before || f.progress(q) != 0 {
							t.Fatal("practice did not advance", f.Progress.Message)
						}
					}
				} else {
					f.gainTrade(r.Profession, 5*(r.Level-1))
				}
			}
			if q.Commission > 0 {
				if got := row(); got.Action != "use:"+q.NPC || got.Recipe != "" || got.Supply != "" {
					t.Fatal("expected a commission at the host", got)
				}
			}
			leader := f.Lineup[f.Leader]
			novice := f.Studies[leader]
			trained := novice
			trained.Primaries = []string{"Alchemy", "Blacksmithing"}
			if r.Profession == "Enchanting" {
				trained.Primaries[1] = r.Profession
			}
			for item, n := range r.Needs {
				f.setCount(item, n-1)
				f.Studies[leader] = novice
				node := nodes[item]
				if item == "iron" && id == "bond_mira_3" {
					node = "mill_iron"
				}
				if !f.hasProfession(f.economy.Nodes[node].Profession) {
					if got := row(); got.Action != "use:market" || got.Supply != item || got.Ready {
						t.Fatalf("expected market for %s, got %+v", item, got)
					}
				}
				if item == "apple" || item == "sage" {
					f.Beds["plot"] = farmBed{ID: item, Due: f.Elapsed}
					for _, study := range []heroStudy{novice, trained} {
						f.Studies[leader] = study
						got := row()
						if got.Action != "use:plot" || got.Supply != "" || got.Ready || got.Recipe != "" || !strings.Contains(got.Objective, "Harvest "+f.seed(item).Name) || !strings.Contains(got.Description, f.place("camp").Name) {
							t.Fatalf("ripe %s ignored: %+v", item, got)
						}
					}
					delete(f.Beds, "plot")
				}
				f.Studies[leader] = trained
				if got := row(); node == "" || got.Action != "use:"+node || got.Supply != "" || got.Ready {
					t.Fatalf("expected local source for %s, got %+v", item, got)
				}
				f.setCount(item, n)
			}
			for batch := range q.Goal {
				if batch > 0 {
					if got := row(); got.Ready || got.Action == "use:"+q.To {
						t.Fatal("expected another supply run", got)
					}
					for item, n := range r.Needs {
						f.give(item, n)
					}
				}
				if got := row(); got.Action != "use:"+q.To || got.Recipe != r.ID || got.Supply != "" || got.Ready {
					t.Fatal("expected the quest recipe at its station", got)
				}
				f.warp(f.place(q.To).point)
				f.Progress.HP[0], f.Mana[0] = 1, 1
				gear, stock, meal := len(f.Equipment), f.count(r.Output), f.PackedMeal
				training := f.tradeXP(r.Profession)
				var preview fieldFrame
				f.economyFrame(&preview)
				if !slices.ContainsFunc(preview.Recipes, func(card fieldRecipe) bool {
					return card.ID == r.ID && card.CanMake && card.Reserved &&
						strings.HasPrefix(card.Description, "Next batch for "+q.Name) &&
						!strings.Contains(card.Name, " · ") && !strings.Contains(card.Description, "Party gains")
				}) {
					t.Fatal("missing delivery preview", r.ID)
				}
				f.step(fieldCommand{Action: "make:" + r.ID}, f.last)
				if f.progress(q) != batch+1 || f.tradeXP(r.Profession) <= training || !strings.Contains(f.Progress.Message, q.Name) {
					t.Fatal("missing order credit or practice", f.Progress.Message)
				}
				if len(f.Equipment) != gear || f.count(r.Output) != stock || f.PackedMeal != meal || f.Buffs[r.Output] > f.Elapsed || f.Progress.HP[0] != 1 || f.Mana[0] != 1 {
					t.Fatal("order also paid personal output", r.ID)
				}
			}
			if q.WorkSite != "" {
				if got := row(); got.Ready || got.Action != "use:"+q.WorkSite || got.Recipe != "" || got.Supply != "" {
					t.Fatal("expected work site after crafting", got)
				}
				f.warp(f.place(q.WorkSite).point)
				f.step(fieldCommand{Action: "use:" + q.WorkSite}, f.last)
				if f.needsInvestigation(q) {
					t.Fatal("repair failed", f.Progress.Message, f.hostStatus(q), f.Marks, f.Progress.HP)
				}
			}
			f.warp(f.place(q.NPC).point)
			if got := row(); !got.Ready || got.Action != "quest:"+id || got.Recipe != "" || got.Supply != "" {
				t.Fatal("expected local hand-in", got)
			}
		})
	}
}

func TestInkOrderLot(t *testing.T) {
	f := fresh(t)
	index := slices.IndexFunc(f.memories, func(q questDef) bool { return q.ID == "bond_mira_3" })
	if index < 0 {
		t.Fatal("missing ink order")
	}
	q := f.memories[index]
	f.unlock(q.Companion)
	f.swap(q.Companion)
	f.Chapters = map[string]int{q.Companion: len(f.story(q.Companion).Steps)}
	f.questItem("done:"+memoryID(q.Companion, 0), 1)
	f.questItem("done:"+q.After, 1)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("could not accept ink order")
	}
	r, ok := f.questRecipe(q)
	if !ok {
		t.Fatal("missing ink recipe")
	}
	project := f.economy.Projects[r.Profession]
	f.questItem("craft:"+project.Recipe.ID, 1)
	for id, n := range r.Needs {
		f.setCount(id, n*3)
	}
	f.warp(f.place(q.To).point)
	stock, bonus := f.count(r.Output), f.count(project.Grant)
	lot := f.recipeLot(r, q.To)
	if lot == nil || !strings.Contains(lot.Detail, "2 for "+q.Name+"\n1 for your bags") {
		t.Fatal("missing ink order split", lot)
	}
	f.commerce(lot.Command)
	if f.progress(q) != 2 || f.count(r.Output) != stock+1 || f.count(project.Grant) != bonus+3 {
		t.Fatal("ink split or project bonus changed", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place(q.NPC).point)
	claimMemory(t, f, q, 0)
	if !f.done(q.ID) || f.count(r.Output) != stock+1 {
		t.Fatal("ink turn-in consumed personal supplies")
	}
}

func TestPotionOrderReservation(t *testing.T) {
	f, local, personal := overlappingOrders(t, "brew", "bond_fenn_2")
	r, _ := f.questRecipe(local)
	for id, n := range r.Needs {
		f.setCount(id, 4*n)
	}
	f.warp(f.place(local.To).point)
	f.setCount(r.Output, 5)
	view := pulse(f, fieldCommand{Action: "pin:" + local.ID})
	if !slices.ContainsFunc(view.Recipes, func(recipe fieldRecipe) bool {
		return recipe.ID == r.ID && strings.Contains(recipe.Description, "Next batch for "+local.Name+". Fill order sends all 3 potions.")
	}) {
		t.Fatal("missing reservation preview")
	}
	f.commerce("make:" + r.ID)
	if f.count(r.Output) != 5 || f.progress(local) != 1 || f.progress(personal) != 0 || !strings.Contains(f.Progress.Message, "3 potions set aside for "+local.Name) {
		t.Fatal("expected only the new batch to be set aside for the village", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place(local.NPC).point)
	if !f.questAction("quest:"+local.ID) || f.count(r.Output) != 5 || f.questAction("quest:"+local.ID) {
		t.Fatal("turn-in must honor saved credit once without charging personal supplies")
	}
	f.warp(f.place(local.To).point)
	for range 2 {
		f.commerce("make:" + r.ID)
	}
	if f.count(r.Output) != 5 || f.progress(personal) != 2 {
		t.Fatal("both companion batches must be set aside")
	}
	f.commerce("make:" + r.ID)
	if f.count(r.Output) != 8 || f.Marks[local.Event] != 4 {
		t.Fatal("surplus batch did not go into bags")
	}
}

func TestPotionOrderLot(t *testing.T) {
	f, local, personal := overlappingOrders(t, "brew", "bond_fenn_2")
	r, _ := f.questRecipe(local)
	for id, n := range r.Needs {
		f.setCount(id, n*4)
	}
	f.warp(f.place(local.To).point)
	before := f.count(r.Output)
	lot := f.recipeLot(r, local.To)
	if lot == nil || !strings.Contains(lot.Detail, "6 for "+personal.Name+"\n3 for "+local.Name+"\n3 for your bags") {
		t.Fatal("missing split lot preview", lot)
	}
	pulse(f, fieldCommand{Action: "pin:" + local.ID})
	f.commerce(lot.Command)
	if f.count(r.Output) != before || f.progress(local) != 0 || f.progress(personal) != 0 || !strings.Contains(f.Progress.Message, "Offer changed") {
		t.Fatal("stale lot consumed supplies", f.Progress.Message)
	}
	lot = f.recipeLot(r, local.To)
	if lot == nil || !strings.Contains(lot.Detail, "3 for "+local.Name+"\n6 for "+personal.Name) {
		t.Fatal("pin did not change the order", lot)
	}
	f.commerce(lot.Command)
	if f.count(r.Output) != before+3 || f.progress(local) != 1 || f.progress(personal) != 2 || !strings.Contains(f.Progress.Message, "9 set aside · 3 for your bags") {
		t.Fatal("lot did not match the review", f.Progress.Message)
	}
	f.commerce(lot.Command)
	if f.count(r.Output) != before+3 || f.Marks[local.Event] != 4 {
		t.Fatal("replayed lot")
	}
}
