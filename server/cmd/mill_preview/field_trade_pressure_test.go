package main

import (
	"slices"
	"testing"
)

func TestTradePressure(t *testing.T) {
	for _, tc := range []struct{ trade, lesson, station, recipe, missing string }{
		{"Alchemy", "mill_dose", "distillery", "brew", "sage"},
		{"Blacksmithing", "iron_balance", "smith", "oreblade", "iron"},
		{"Weaving", "mill_lifeline", "bench", "pattern_towrope", "flax"},
		{"Tailoring", "watch_lining", "bench", "guild_flaxlinen", "mint"},
		{"Enchanting", "faded_ferry", "bench", "guild_ironink", "sage"},
		{"Leatherworking", "ferry_soles", "bench", "guild_riverhide", "trout"},
		{"Mining", "hinge_iron", "", "", ""},
		{"Herbalism", "white_ribbon", "", "", ""},
		{"Logging", "loose_board", "bench", "split_plank", "deadfall"},
		{"Fishing", "second_bite", "bench", "field_fly", "flax"},
		{"Farming", "first_dressing", "bench", "field_compost", "apple"},
		{"Cooking", "apple_watch", "hearth", "ration", "apple"},
		{"First Aid", "weavers_wrap", "bench", "bandage", "flax"},
	} {
		t.Run(tc.trade, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[6]
			f.rest(&f.Progress)
			f.Gold = 60
			hero := f.Lineup[f.Leader]
			equipTrialGear(t, f, 1, "weirguard_neck")
			for range f.freeSpaces(companyBag) {
				f.rollGear("", 1)
			}
			if !f.bagFull(companyBag) {
				t.Fatal("expected a full company bag")
			}
			gear := slices.Clone(f.Equipment)
			do := func(action string) { pulse(f, fieldCommand{Action: action}) }
			if tc.trade == "Cooking" || tc.trade == "First Aid" {
				f.warp(f.place("market").point)
				do("trade:train:" + tc.trade + ":75:" + hero)
			} else if !f.hasProfession(tc.trade) {
				do("trade:learn:" + tc.trade)
			}
			id := tc.lesson + "_" + hero
			book := f.openBook()
			index := slices.IndexFunc(book, func(q questDef) bool { return q.ID == id })
			if index < 0 {
				t.Fatal("missing lesson", id, f.Progress.Message)
			}
			q := book[index]
			f.warp(f.place(q.NPC).point)
			do("talk:" + id)
			do("reply:accept:" + id)
			if f.Marks["accepted:"+id] != 1 {
				t.Fatal("could not accept lesson", f.Progress.Message)
			}

			switch tc.trade {
			case "Mining", "Herbalism":
				checkTradeSamples(t, f, q, tc.trade)
			default:
				checkTradeBatch(t, f, q, tc.station, tc.recipe, tc.missing)
			}
			restored := reloadOrders(t, f)
			if len(restored.Equipment) < len(gear) || restored.progress(q) != f.progress(q) || !slices.Equal(restored.Equipment, f.Equipment) || !slices.Equal(restored.Equipment[:len(gear)], gear) {
				t.Fatal("lost credit or changed existing equipment")
			}
		})
	}
}

func checkTradeBatch(t *testing.T, f *fieldSession, q questDef, station, recipe, missing string) {
	t.Helper()
	do := func(action string) { pulse(f, fieldCommand{Action: action}) }
	if recipe == "pattern_towrope" {
		site := workshopAssignment(t, f, recipe).Recovery.Site
		f.warp(f.place(site).point)
		use(t, f, site)
		card := f.conversation()
		if card == nil || len(card.Replies) == 0 {
			t.Fatal("missing pattern")
		}
		do("reply:" + card.Replies[0].ID)
	}
	f.warp(f.place(station).point)
	r := hollowRecipe(t, f, recipe)
	for id, n := range r.Needs {
		f.setCount(id, n)
	}
	if r.Needs[missing] < 1 {
		t.Fatal("missing ingredient no longer in recipe")
	}
	f.setCount(missing, r.Needs[missing]-1)
	before, credit, skill := f.count(r.Output), f.progress(q), f.tradeXP(r.Profession)
	gear := len(f.Equipment)
	do("make:" + recipe)
	if f.count(r.Output) != before || len(f.Equipment) != gear || f.progress(q) != credit || f.tradeXP(r.Profession) != skill {
		t.Fatal("incomplete batch credited")
	}
	for id, n := range r.Needs {
		if id == missing {
			n--
		}
		if f.count(id) != n {
			t.Fatal("failed craft took", id)
		}
	}
	if missing == "deadfall" {
		f.warp(f.place("apple").point)
		use(t, f, "apple")
	} else {
		f.warp(f.place("market").point)
		do("buy:" + missing)
	}
	if f.count(missing) != r.Needs[missing] {
		t.Fatal("failed to replace", missing, f.Progress.Message)
	}
	f.warp(f.place(station).point)
	do("make:" + recipe)
	if f.progress(q) != credit+1 {
		t.Fatal("no retry credit", f.Progress.Message)
	}
	do("make:" + recipe)
	for id := range r.Needs {
		if f.count(id) != 0 {
			t.Fatal("unexpected ingredient balance", id, f.count(id))
		}
	}
	if recipe == "oreblade" || recipe == "pattern_towrope" {
		if len(f.Equipment) != gear+1 || bagOwner(f.Equipment[gear]) == companyBag || f.Equipment[gear].Equipped {
			t.Fatal("gear did not reach a spare bag")
		}
		return
	}
	yield := 1
	if r.Output == "potion" {
		yield = potionsPerBatch
	}
	if f.count(r.Output) != before+yield || len(f.Equipment) != gear {
		t.Fatal("wrong yield after repeated command", r.Output, f.count(r.Output)-before)
	}
}

func checkTradeSamples(t *testing.T, f *fieldSession, q questDef, trade string) {
	t.Helper()
	visit := func(site string) {
		f.warp(f.place(site).point)
		use(t, f, site)
	}
	iron, mint, reed := f.count("iron"), f.count("mint"), f.count("reed")
	if trade == "Mining" {
		visit("sample_cut_mill")
		visit("sample_cut_quarry")
		card := f.conversation()
		if card == nil || len(card.Replies) != 2 {
			t.Fatal("missing comparison")
		}
		pulse(f, fieldCommand{Action: "reply:" + card.Replies[1].ID})
	} else {
		visit("herb_sample_mint")
		visit("herb_sample_reed")
		book := f.openBook()
		row := slices.IndexFunc(book, func(fresh questDef) bool { return fresh.ID == q.ID })
		if row < 0 || book[row].lessonRecipe != "quest_"+q.ID {
			t.Fatal("missing press instructions")
		}
		f.warp(f.place(book[row].To).point)
		pulse(f, fieldCommand{Action: "make:quest_" + q.ID})
		visit("herb_sample_reed")
	}
	if f.progress(q) != q.Goal || f.count("iron") != iron || f.count("mint") != mint || f.count("reed") != reed {
		t.Fatal("samples consumed or duplicated market goods", f.Progress.Message)
	}
}
