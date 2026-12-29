package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPrimarySchoolNewHero(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	if v.PrimaryLimit != 2 || len(v.Party[0].Primaries) != 0 || len(v.Professions) != 13 {
		t.Fatal("profession setup", v.PrimaryLimit, v.Party[0].Primaries)
	}
	for _, p := range v.Professions {
		common := slices.Contains([]string{"Fishing", "Cooking", "Farming", "First Aid"}, p.Name)
		if p.Learned != (common && p.Name != "Cooking" && p.Name != "First Aid") || p.Common != common || p.Primary == common || p.Editable == common {
			t.Fatal(p)
		}
	}
	for _, action := range []string{"learn:Cooking", "learn:unknown", "learn:Alchemy", "learn:Alchemy", "forget:Herbalism", "learn:Herbalism", "learn:Weaving", "learn:Mining"} {
		v = pulse(f, fieldCommand{Action: "trade:" + action})
	}
	if !slices.Equal(v.Party[0].Primaries, []string{"Alchemy", "Weaving"}) || !f.hasProfession("Herbalism") || f.hasProfession("Mining") {
		t.Fatal(v.Party[0].Primaries)
	}
	for _, p := range v.Professions {
		if p.Name == "Herbalism" && (!p.Learned || p.Editable || !strings.Contains(p.Reason, "Alchemy")) {
			t.Fatal(p)
		}
	}
	// An obsolete release order issued away from a rest area must fail.
	pulse(f, fieldCommand{Action: "trade:forget:Alchemy"})
	if !f.hasProfession("Alchemy") {
		t.Fatal("forgot outside rest area")
	}
	use(t, f, "cot_alden")
	f.practice("Alchemy", 7)
	v = pulse(f, fieldCommand{Action: "trade:forget:Alchemy"})
	if f.hasProfession("Alchemy") || !f.hasProfession("Herbalism") || !slices.Equal(v.Party[0].Primaries, []string{"Weaving"}) {
		t.Fatal(v.RestArea, v.Message, v.Party[0].Primaries)
	}
	pulse(f, fieldCommand{Action: "trade:learn:Alchemy"})
	if f.tradeXP("Alchemy") < 7 || f.tradeLevel("Alchemy") < 2 {
		t.Fatal("lost practiced ranks")
	}
	path := filepath.Join(t.TempDir(), "founder.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	again, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !again.hasProfession("Alchemy") || again.tradeXP("Alchemy") != f.tradeXP("Alchemy") || !slices.Equal(again.primaries("alden"), f.primaries("alden")) {
		t.Fatal("enrollment lost after reload")
	}
}

func TestFieldRecoverySupplies(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.schoolAction("learn:Alchemy")
	f.schoolAction("learn:Weaving")
	f.warp(f.place("market").point)
	f.Gold = 4
	f.commerce("buy:bandage")
	if f.count("bandage") != 0 || f.Gold != 4 {
		t.Fatal("merchant sold crafted bandage")
	}
	for _, name := range []string{"Cooking", "First Aid"} {
		f.commerce("trade:train:" + name + ":75:" + f.Lineup[f.Leader])
		if f.secondarySkill(name) != 1 {
			t.Fatal(name, f.Progress.Message)
		}
	}
	for id, action := range map[string]string{"ration": "Eat", "water": "Drink"} {
		before := f.count(id)
		for range 2 {
			f.commerce("buy:" + id)
		}
		if f.count(id) != before+2 || f.material(id).Use != action {
			t.Fatal("missing supplies", id, f.Progress.Message)
		}
	}
	if f.Gold != 0 {
		t.Fatal("incorrect bill", f.Gold)
	}
	for _, r := range []struct{ item, station, input, skill string }{
		{"ration", "hearth", "apple", "Cooking"},
		{"bandage", "bench", "flax", "First Aid"},
	} {
		f.warp(f.place(r.station).point)
		f.give(r.input, 10)
		before, held, xp := f.count(r.item), f.count(r.input), f.tradeXP(r.skill)
		f.commerce("make:" + r.item)
		if f.count(r.item) != before+1 || f.count(r.input) != held-1 || f.tradeXP(r.skill) <= xp {
			t.Fatal("craft", r.item, f.Progress.Message)
		}
	}
	path := filepath.Join(t.TempDir(), "supplies.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	again, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if again.tradeXP("First Aid") != f.tradeXP("First Aid") || again.count("bandage") != f.count("bandage") || len(again.primaries(again.Lineup[again.Leader])) != 2 {
		t.Fatal("lost skills or supplies on reload")
	}
}

func TestReleasePreview(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.warp(f.place("camp").point)
	f.schoolAction("learn:Leatherworking")
	f.schoolAction("learn:Alchemy")
	f.gainTrade("Logging", 8)
	card := f.enrollment("Leatherworking", false, true)
	if !slices.Equal(card.Loses, []string{"Leatherworking", "Logging"}) || !slices.Equal(card.Keeps, []string{"Herbalism"}) {
		t.Fatal("wrong overlap", card)
	}
	f.schoolAction("forget:Leatherworking:rook")
	if !f.hasProfession("Logging") {
		t.Fatal("stale leader release")
	}
	f.schoolAction("forget:Leatherworking:alden")
	for _, name := range card.Loses {
		if f.hasProfession(name) {
			t.Fatal("still active", name)
		}
	}
	if !f.hasProfession("Herbalism") || f.tradeXP("Logging") != 8 {
		t.Fatal("lost shared skill or practice")
	}
	f.schoolAction("learn:Mining")
	if len(f.enrollment("Mining", true, true).Loses) != 0 || len(f.enrollment("Mining", false, false).Loses) != 0 {
		t.Fatal("release outside rest")
	}
	f.schoolAction("forget:Alchemy")
	f.schoolAction("learn:Blacksmithing")
	card = f.enrollment("Mining", false, true)
	if !slices.Equal(card.Keeps, []string{"Mining"}) || len(card.Loses) != 0 {
		t.Fatal("included skill mistaken for lost primary", card)
	}
}

func TestGatherReviewOnApproach(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Foes = nil
	node := f.place("mint")
	if f.near(node) {
		t.Fatal("expected mint outside camp reach")
	}
	v := pulse(f, fieldCommand{Action: "use:mint"})
	for i := 0; i < 60 && !f.near(node); i++ {
		v = pulse(f, fieldCommand{})
	}
	var reviews int
	for _, event := range v.Events {
		if event.Kind == "review_trade" && event.Target == node.ID && event.Label == "Herbalism" {
			reviews++
		}
	}
	if reviews != 1 || !f.near(node) || f.count("mint") != 0 || f.hasProfession("Herbalism") {
		t.Fatal("expected only a trade review on arrival", v.Events)
	}
	for _, event := range pulse(f, fieldCommand{}).Events {
		if event.Kind == "review_trade" {
			t.Fatal("reopened the trade review")
		}
	}
	pulse(f, fieldCommand{Action: "trade:learn:Herbalism"})
	use(t, f, "mint")
	if f.count("mint") != 1 || f.tradeXP("Herbalism") == 0 {
		t.Fatal("no mint or practice after learning")
	}
}

func TestGatherApproachWithSpecialist(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.openSchool()
	f.Foes = nil
	f.Gold = 100
	f.Leader = 1
	f.schoolAction("learn:Alchemy")
	f.Leader = 0
	node := f.place("mint")
	v := pulse(f, fieldCommand{Action: "use:mint"})
	for i := 0; i < 60 && !f.near(node); i++ {
		v = pulse(f, fieldCommand{})
	}
	if !f.near(node) || f.Leader != 0 || f.count("mint") != 0 || f.gathering != "" || !strings.Contains(v.Message, "Switch to Rook") || !strings.Contains(v.Message, "Herbalism") {
		t.Fatal("missing specialist prompt", v.Message, v.Nearby)
	}
	for _, e := range v.Events {
		if e.Kind == "review_trade" {
			t.Fatal("enrollment interrupted handoff")
		}
	}
	if !slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == node.ID && o.Helper != nil && o.Helper.Hero == "rook" }) {
		t.Fatal("no handoff", v.Nearby)
	}
}

func TestQuestTradeHandoff(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.openSchool()
	f.Foes = nil
	f.Gold = 100
	switchTo := func(n int) { pulse(f, fieldCommand{Leader: &n}) }
	row := func() journalEntry {
		t.Helper()
		for _, entry := range f.frame(false).Quests {
			if entry.ID == "smith" {
				return entry
			}
		}
		t.Fatal("missing smith order")
		return journalEntry{}
	}
	switchTo(1)
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	switchTo(0)
	f.warp(f.place("shaft").point)
	if row().Helper != nil || !f.questAction("quest:accept:smith") {
		t.Fatal("expected Linn's offer")
	}
	if q := row(); q.Action != "use:market" || q.Supply != "iron" || q.Helper == nil || q.Helper.Hero != "rook" || q.Helper.Trade != "Mining" {
		t.Fatal("expected both market and miner", q)
	}
	hp := f.Progress.HP[1]
	f.Progress.HP[1] = 0
	if row().Helper != nil {
		t.Fatal("suggested a fallen miner")
	}
	f.Progress.HP[1] = hp
	f.warp(f.place("iron").point)
	if !slices.ContainsFunc(f.frame(false).Nearby, func(o fieldOption) bool {
		return o.ID == "iron" && o.Helper != nil && o.Helper.Hero == "rook"
	}) {
		t.Fatal("missing vein handoff")
	}
	switchTo(1)
	if q := row(); q.Helper != nil || q.Action != "use:iron" || f.count("iron") != 0 || f.gathering != "" || f.Pinned != "smith" {
		t.Fatal("expected manual mining", q)
	}
	use(t, f, "iron")
	if f.count("iron") == 0 {
		t.Fatal("no ore gathered")
	}
	f.setCount("iron", 2)
	switchTo(0)
	if q := row(); q.Helper == nil || q.Helper.Trade != "Blacksmithing" || q.Action != "use:shaft" {
		t.Fatal("expected both commission and smith", q)
	}
	switchTo(1)
	if q := row(); q.Recipe != "oreblade" || q.Helper != nil {
		t.Fatal("missing forge directions", q)
	}
	f.warp(f.place("smith").point)
	pulse(f, fieldCommand{Action: "make:oreblade"})
	if q := row(); q.Ready || q.Action != "use:quarry_road" || q.Helper != nil || q.Recipe != "" || q.Progress != "0 / 1" {
		t.Fatal("missing repair directions", q)
	}
	f.warp(f.place("quarry_road").point)
	use(t, f, "quarry_road")
	f.warp(f.place("shaft").point)
	if q := row(); !q.Ready || q.Helper != nil || !f.questAction("quest:smith") || !f.done("smith") {
		t.Fatal("could not finish Linn's order", q)
	}
}

func TestPrimarySchoolHandoffAndGathering(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.openSchool()
	f.Foes = nil
	act := func(a string) fieldFrame { return pulse(f, fieldCommand{Action: a}) }
	switchTo := func(n int) { pulse(f, fieldCommand{Leader: &n}) }
	checkPrompt := func(id, missing string) {
		t.Helper()
		for _, o := range f.frame(false).Nearby {
			if o.ID == id {
				if o.MissingTrade != missing {
					t.Fatalf("prompt for %s needs %q, want %q", id, o.MissingTrade, missing)
				}
				return
			}
		}
		t.Fatalf("missing nearby prompt for %s", id)
	}
	f.warp(f.place("iron").point)
	checkPrompt("iron", "Mining")
	use(t, f, "iron")
	if f.count("iron") != 0 || f.Refill["iron"] > 0 || !strings.Contains(f.Progress.Message, "Mining") {
		t.Fatal("unlicensed mining", f.Progress.Message)
	}
	act("trade:learn:Blacksmithing")
	checkPrompt("iron", "")
	act("use:iron")
	if f.gathering != "iron" {
		t.Fatal("no channel")
	}
	switchTo(1)
	waitFor(t, f, func() bool { return f.gathering == "" })
	if f.count("iron") != 0 || f.Refill["iron"] > 0 || f.hasProfession("Mining") {
		t.Fatal("mined with previous leader")
	}
	checkPrompt("iron", "Mining")
	switchTo(0)
	use(t, f, "iron")
	if f.count("iron") == 0 || f.tradeXP("Mining") == 0 {
		t.Fatal("missing ore or practice")
	}
	f.practice("Fishing", 6)
	switchTo(1)
	act("trade:learn:Logging")
	act("trade:learn:Mining")
	if !f.hasProfession("Mining") || f.hasProfession("Blacksmithing") || f.tradeXP("Mining") != 0 || f.tradeXP("Fishing") != 0 {
		t.Fatal("practice leaked through handoff")
	}
	f.warp(f.place("redcap").point)
	checkPrompt("redcap", "")
	use(t, f, "redcap")
	if f.count("redcap") != 0 || f.count("deadfall") == 0 || f.tradeXP("Herbalism") > 0 || f.tradeXP("Logging") == 0 {
		t.Fatal("mixed-site gate", f.Goods)
	}
	f.warp(f.place("jetty").point)
	checkPrompt("jetty", "")
	use(t, f, "jetty")
	if f.count("pike") == 0 || f.tradeXP("Fishing") == 0 || len(f.primaries("rook")) != 2 {
		t.Fatal("common skill blocked at two primaries")
	}
	switchTo(0)
	if !f.hasProfession("Blacksmithing") || f.tradeXP("Mining") == 0 || f.tradeLevel("Fishing") < 2 || f.tradeXP("Logging") != 0 {
		t.Fatal("lost leader training")
	}
}

func TestPrimarySchoolCraftAndLegacy(t *testing.T) {
	f := fresh(t)
	f.Trades["Alchemy"] = 13
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	old, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	old.warp(old.place("distillery").point)
	old.Foes = nil
	old.give("mint", 10)
	old.give("sage", 10)
	var recipe fieldRecipe
	for _, r := range old.economy.Recipes {
		if r.ID == "brew" {
			recipe = r
		}
	}
	for key, n := range recipe.Needs {
		old.give(key, n*3)
	}
	q := old.recipeLot(recipe, "distillery")
	if q == nil {
		t.Fatal("missing stale lot fixture")
	}
	before := old.count(recipe.Output)
	for _, cmd := range []string{"make:brew", q.Command} {
		pulse(old, fieldCommand{Action: cmd})
	}
	if old.count(recipe.Output) != before || old.tradeXP("Alchemy") != 13 || old.tradeLevel("Alchemy") != 0 {
		t.Fatal("bypass or lost legacy records")
	}
	pulse(old, fieldCommand{Action: "trade:learn:Alchemy"})
	pulse(old, fieldCommand{Action: "make:brew"})
	if old.count(recipe.Output) <= before || old.tradeXP("Alchemy") <= 13 || old.tradeLevel("Alchemy") < 4 {
		t.Fatal("licensed craft", old.Progress.Message, old.tradeXP("Alchemy"))
	}
	record := old.Studies["alden"]
	record.Primaries = []string{"Logging", "Mining", "Herbalism"}
	old.Studies["alden"] = record
	if err := old.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err = g.newField(fieldShared, path); err == nil {
		t.Fatal("accepted over-enrollment")
	}
}

func TestPrimarySchoolPersonalPath(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.unlock("rook")
	f.openSchool()
	learn := func(slot int) {
		pulse(f, fieldCommand{Leader: &slot, Action: "trade:learn:Enchanting"})
		f.practice("Enchanting", 25)
	}
	learn(0)
	pulse(f, fieldCommand{Action: "school:Enchanting:maker"})
	if f.artisanPath("Enchanting") != 1 {
		t.Fatal("no maker training")
	}
	one := 1
	pulse(f, fieldCommand{Leader: &one})
	if _, blocked := f.quote(fieldItem{}, "enchant", "craft", false); !strings.Contains(blocked, "Enchanting") {
		t.Fatal("unlicensed enchant", blocked)
	}
	learn(1)
	if f.artisanPath("Enchanting") != 0 {
		t.Fatal("inherited another hero's choice")
	}
	pulse(f, fieldCommand{Action: "school:Enchanting:broker"})
	if f.artisanPath("Enchanting") != 2 {
		t.Fatal("no broker training")
	}
	path := filepath.Join(t.TempDir(), "party.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.artisanPath("Enchanting") != 2 {
		t.Fatal("lost second hero's choice")
	}
	zero := 0
	pulse(loaded, fieldCommand{Leader: &zero})
	if loaded.artisanPath("Enchanting") != 1 {
		t.Fatal("overwrote first hero's choice")
	}
}

func TestSecondaryProgression(t *testing.T) {
	for _, name := range []string{"Cooking", "First Aid"} {
		t.Run(name, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Gold = 30
			spec := f.school.Secondary[name]
			station := "bench"
			if name == "Cooking" {
				station = "hearth"
			}
			hero := f.Lineup[f.Leader]
			f.warp(f.place("market").point)
			read := func() profession {
				v := f.frame(false)
				for _, p := range v.Professions {
					if p.Name == name {
						return p
					}
				}
				t.Fatal("missing trade", name)
				return profession{}
			}
			if f.secondarySkill(name) != 0 {
				t.Fatal("unearned skill")
			}
			for _, rank := range f.school.Ranks {
				f.warp(f.place("market").point)
				if rank.Books > 0 {
					if read().Train != "" {
						t.Fatal("manual not required")
					}
					f.commerce("buy:" + spec.Manual)
				}
				if rank.Samples > 0 && f.count(spec.Exam) < rank.Samples {
					t.Fatal("exam not produced", spec.Exam)
				}
				p := read()
				if p.Train == "" {
					t.Fatal("no lesson", p)
				}
				f.commerce(p.Train)
				gold := f.Gold
				f.commerce(p.Train)
				if f.Gold != gold || read().Cap != rank.Cap {
					t.Fatal("invalid enrollment", read())
				}
				f.warp(f.place(station).point)
				for attempts := 0; f.secondarySkill(name) < rank.Cap; attempts++ {
					if attempts > 40 {
						t.Fatal("stalled", read())
					}
					skill := f.secondarySkill(name)
					var best fieldRecipe
					for _, r := range f.economy.Recipes {
						if r.Profession != name || f.material(r.Output).Use == "" || r.Level <= best.Level || secondaryRequirement(r.Level) > skill || !f.knowsPattern(r) {
							continue
						}
						best = r
					}
					if best.ID == "" {
						t.Fatal("gap", skill)
					}
					for id, n := range best.Needs {
						f.give(id, n)
					}
					f.commerce("make:" + best.ID)
					if f.secondarySkill(name) <= skill || f.secondarySkill(name) > rank.Cap {
						t.Fatal("practice", best.ID, skill, f.Progress.Message)
					}
				}
				var basic fieldRecipe
				for _, r := range f.economy.Recipes {
					if r.Profession == name && r.Level == 1 && f.material(r.Output).Use != "" {
						basic = r
						break
					}
				}
				f.describeDifficulty(&basic)
				if basic.Difficulty != "Gray" {
					t.Fatal("obsolete recipe", basic)
				}
			}
			if f.secondarySkill(name) != 300 || len(f.primaries(hero)) != 0 || read().Train != "" {
				t.Fatal("mastery", read())
			}
			again := reloadOrders(t, f)
			if again.secondarySkill(name) != 300 {
				t.Fatal("lost training")
			}
		})
	}
}
