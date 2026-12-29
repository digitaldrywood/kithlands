package main

import (
	"slices"
	"testing"
)

func TestSupplyLessons(t *testing.T) {
	for _, tc := range []struct{ lesson, npc, skill, ingredient, station, item string }{
		{"apple_watch", "warden", "Cooking", "apple", "hearth", "ration"},
		{"weavers_wrap", "farmer", "First Aid", "flax", "bench", "bandage"},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			hero := f.Lineup[f.Leader]
			id := tc.lesson + "_" + hero
			findLesson := func() questDef {
				for _, q := range f.openBook() {
					if q.ID == id {
						return q
					}
				}
				return questDef{}
			}
			if findLesson().ID != "" {
				t.Fatal("offered before level two")
			}
			f.Progress.XP = f.rules.Levels[1]
			f.Gold = 100
			f.rest(&f.Progress)
			q := findLesson()
			if q.ID == "" || q.Campaign || f.hostStatus(q) != "offer" || slices.ContainsFunc(f.regionalBook(), func(r questDef) bool { return r.ID == q.ID }) {
				t.Fatal("expected optional manual offer", id)
			}
			f.warp(f.place(tc.npc).point)
			if !f.openQuestTopic(id) {
				t.Fatal("missing lesson at quest giver", tc.npc)
			}
			f.reply("reply:accept:" + id)
			if f.hostStatus(q) != "active" || findLesson().To != "market" {
				t.Fatal("missing training route", f.Progress.Message)
			}
			f.warp(f.place("market").point)
			train := "trade:train:" + tc.skill + ":75:" + hero
			f.commerce(train)
			gold := f.Gold
			f.commerce(train)
			if f.secondarySkill(tc.skill) != 1 || f.Gold != gold || len(f.Studies[hero].Primaries) != 0 {
				t.Fatal("training changed twice or used a primary slot", f.Progress.Message)
			}
			f.commerce("buy:" + tc.ingredient)
			if findLesson().To != tc.station {
				t.Fatal("missing station after purchase", f.Progress.Message)
			}
			f.give(tc.item, 1)
			f.Progress.HP[f.Leader] = 1
			f.startSupply(tc.item)
			f.advanceSupply(20)
			if f.progress(q) != 0 || f.Progress.HP[f.Leader] <= 1 {
				t.Fatal("using an existing supply skipped the craft", f.Progress.Message)
			}
			f.warp(f.place(tc.station).point)
			before := f.count(tc.ingredient)
			f.commerce("make:" + tc.item)
			if f.count(tc.ingredient) != before-1 || f.progress(q) != 1 || findLesson().To != tc.npc || f.secondarySkill(tc.skill) <= 1 {
				t.Fatal("missing craft credit", f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if f.progress(findLesson()) != 1 {
				t.Fatal("lost progress on reload")
			}
			f.Leader = striker
			f.supplyLessonUse(tc.item)
			if findLesson().ID != "" || f.progress(q) != 1 {
				t.Fatal("shared progress with another leader")
			}
			f.Leader = tank
			f.Cooldowns["bandage:"+hero] = 0
			f.Progress.HP[f.Leader] = 1
			f.startSupply(tc.item)
			f.advanceSupply(1)
			f.stopSupply()
			if f.progress(q) != 1 {
				t.Fatal("interrupted use counted")
			}
			f.give(tc.item, 1)
			f.Cooldowns["bandage:"+hero] = 0
			f.startSupply(tc.item)
			f.advanceSupply(1.25)
			beforeUse := f.supply
			remaining := f.count(tc.item)
			hp := f.Progress.HP[f.Leader]
			f = reloadOrders(t, f)
			if beforeUse.id != tc.item || f.supply != beforeUse || f.count(tc.item) != remaining || f.progress(q) != 1 {
				t.Fatal("lost recovery on reload", beforeUse, f.supply)
			}
			f.advanceSupply(.5)
			if f.Progress.HP[f.Leader] != hp {
				t.Fatal("repeated a completed recovery tick")
			}
			f.advanceSupply(20)
			if f.count(tc.item) != remaining || f.progress(q) != q.Goal {
				t.Fatal("repeated payment or credit after reload")
			}
			if f.hostStatus(q) != "ready" || f.questAction("quest:"+id) {
				t.Fatal("expected local hand-in", f.Progress.Message)
			}
			f.warp(f.place(tc.npc).point)
			gold = f.Gold
			if !f.openQuestTopic(id) {
				t.Fatal("missing turn-in at quest giver", tc.npc)
			}
			f.reply("reply:complete:" + id)
			if f.questAction("quest:"+id) || f.Gold != gold+q.Gold || !f.done(id) {
				t.Fatal("expected one reward", f.Progress.Message)
			}
		})
	}
}

func TestWatchMealDiscovery(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[10] - f.Progress.XP)
	f.rest(&f.Progress)
	hero := f.Lineup[0]
	skill := func(n int) {
		f.Studies[hero] = heroStudy{Training: map[string]tradeTraining{"Cooking": {Skill: n, Cap: 75}}}
	}
	skill(25)
	idx := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == "watch_pie" })
	if idx < 0 || f.economy.Recipes[idx].teacher == nil {
		t.Fatal("missing kitchen teacher")
	}
	r := f.economy.Recipes[idx]
	q := r.teacher.forHero(hero)
	offered := func() bool {
		return slices.ContainsFunc(f.appendSupplyLessons(nil), func(row questDef) bool { return row.ID == q.ID })
	}
	if offered() {
		t.Fatal("skipped the first watch")
	}
	f.questItem("done:apple_watch_"+hero, 1)
	f.Progress.XP = f.rules.Levels[9] - f.XPCredit
	if offered() {
		t.Fatal("early offer")
	}
	f.Progress.XP = f.rules.Levels[10] - f.XPCredit
	skill(24)
	if offered() {
		t.Fatal("training bypass")
	}
	skill(25)
	if !offered() || f.knowsPattern(r) {
		t.Fatal("missing offer or early unlock")
	}
	for id, n := range r.Needs {
		f.setCount(id, n)
	}
	f.warp(f.place(q.To).point)
	f.commerce("make:" + r.ID)
	if f.count(r.Output) != 0 || !f.stocked(r) {
		t.Fatal("unlearned craft")
	}
	f.questItem("done:"+q.ID, 1)
	if !f.canMake(r, r.Station) {
		t.Fatal("still locked")
	}
	f.Leader = 1
	if f.knowsPattern(r) {
		t.Fatal("shared knowledge")
	}
}

func TestWatchMealLimits(t *testing.T) {
	f := marchingTrio(t)
	const id = "watch_pie"
	key := f.rules.Supplies[id].Buff
	f.give(id, 4)
	f.Foes[0].Chasing = true
	f.startSupply(id)
	if f.supply.id != "" || f.count(id) != 4 {
		t.Fatal("combat eating")
	}
	f.Foes[0].Chasing = false
	f.startSupply(id)
	f.advanceSupply(7)
	f.Foes[0].Chasing = true
	f.advanceSupply(1)
	if f.MealPulses > 0 || f.Buffs[key] > 0 || f.supply.id != "" {
		t.Fatal("interrupted buff")
	}
	f.Foes[0].Chasing = false
	f.startSupply(id)
	f.advanceSupply(8)
	f.recoverBetweenFights()
	if f.MealPulses != 5 {
		t.Fatal("wasted at full HP")
	}
	for _, m := range f.frame(false).Party {
		if !slices.ContainsFunc(m.Effects, func(a memberEffect) bool { return a.Name == key && a.Seconds >= 100 && a.Icon == "food" }) {
			t.Fatal("party icon missing")
		}
	}
	f.Progress.HP[0], f.Progress.HP[1] = 1, 1
	f.recoverBetweenFights()
	if f.MealPulses != 4 || f.Progress.HP[0] < 4 || f.Progress.HP[1] < 4 {
		t.Fatal("shared pulse", f.MealPulses, f.Progress.HP)
	}
	f = reloadOrders(t, f)
	if f.MealPulses != 4 {
		t.Fatal("save granted fresh meal")
	}
	for range 4 {
		f.recoverBetweenFights()
	}
	hp := f.Progress.HP[0]
	f.recoverBetweenFights()
	if f.Buffs[key] != 0 || f.MealPulses != 0 || f.Progress.HP[0] != hp+2 {
		t.Fatal("uncapped sustain")
	}
	f.startSupply(id)
	f.advanceSupply(8)
	f.Elapsed = f.Buffs[key]
	f.Progress.HP[0] = 1
	f.recoverBetweenFights()
	if f.Progress.HP[0] != 3 || f.MealPulses != 0 {
		t.Fatal("expired meal")
	}
	f.startSupply(id)
	f.advanceSupply(8)
	f.give("midsummer_pike", 1)
	f.startSupply("midsummer_pike")
	f.advanceSupply(6)
	if f.Buffs[key] > 0 || f.MealPulses != 0 || f.Buffs["Festival"] <= f.Elapsed {
		t.Fatal("meal stacking")
	}
}

func TestQuickstrip(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[10] - f.Progress.XP)
	f.rest(&f.Progress)
	hero := f.Lineup[0]
	const id = "quickstrip"
	index := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == id })
	if index < 0 || f.economy.Recipes[index].teacher == nil {
		t.Fatal("missing teacher")
	}
	r := f.economy.Recipes[index]
	q := r.teacher.forHero(hero)
	lookup := func() questDef {
		for _, row := range f.appendSupplyLessons(nil) {
			if row.ID == q.ID {
				return row
			}
		}
		return questDef{}
	}
	skill := func(n int) {
		f.Studies[hero] = heroStudy{Training: map[string]tradeTraining{"First Aid": {Skill: n, Cap: 75}}}
	}
	skill(25)
	if lookup().ID != "" {
		t.Fatal("missing prerequisite")
	}
	f.questItem("done:weavers_wrap_"+hero, 1)
	skill(24)
	if lookup().ID != "" {
		t.Fatal("untrained offer")
	}
	skill(25)
	f.setCount("honey", 0)
	f.setCount("flax", 0)
	if lookup().To != "apiary" {
		t.Fatal("honey source", lookup().To)
	}
	f.give("honey", 1)
	if lookup().To != "market" || lookup().lessonIngredient != "flax" {
		t.Fatal("flax source")
	}
	f.give("flax", 1)
	f.give("sage", 1)
	if lookup().To != "bench" || f.knowsPattern(r) {
		t.Fatal("missing bench or skipped lesson")
	}
	f.questItem("accepted:"+q.ID, 1)
	f.warp(f.place("bench").point)
	f.commerce("make:honey_wrap")
	if f.progress(q) != 1 {
		t.Fatal("dressing credit")
	}
	f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP / 2
	f.startSupply("honey_wrap")
	f.applyHit(&f.Foes[0], 0, 4, false, "", 0)
	if f.supply.Cast != "" || f.progress(q) != 1 || lookup().To != "apiary" || f.knowsPattern(r) {
		t.Fatal("interrupted dressing")
	}
	f.questItem("done:"+q.ID, 1)
	f.give(id, 1)
	f.give("bandage", 1)
	f.startSupply(id)
	if f.count(id) != 1 || f.supply.Cast != "" {
		t.Fatal("cooldown bypass")
	}
	f.Cooldowns["bandage:"+hero] = 0
	f.startSupply(id)
	if f.supply.Duration != 3 {
		t.Fatal("duration", f.supply)
	}
	f.advanceSupply(1)
	f = reloadOrders(t, f)
	if f.supply.id != id || f.supply.Remaining != 2 {
		t.Fatal("lost cast")
	}
	f.applyHit(&f.Foes[0], 0, 4, false, "", 0)
	if f.supply.Cast != "" || f.count(id) != 0 || f.bandageSeconds(hero) <= 0 {
		t.Fatal("damaged through hit")
	}
	f.startSupply("bandage")
	if f.supply.Cast != "" {
		t.Fatal("flax bypass")
	}
	f.Leader = 1
	if f.knowsPattern(r) {
		t.Fatal("shared pattern")
	}
}

func TestWatchMealChoice(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[10] - f.Progress.XP)
	f.rest(&f.Progress)
	hero := f.Lineup[0]
	f.Studies[hero] = heroStudy{Training: map[string]tradeTraining{"Cooking": {Skill: 25, Cap: 75}}}
	f.questItem("done:apple_watch_"+hero, 1)
	f.warp(f.place("hearth").point)
	lookup := func(id string) fieldRecipe {
		for _, r := range f.economy.Recipes {
			if r.ID == id && r.teacher != nil {
				return r
			}
		}
		t.Fatal("missing recipe", id)
		return fieldRecipe{}
	}
	const id = "watch_pie"
	const alt = "river_watch_pie"
	original, other := lookup(id), lookup(alt)
	if original.teacher != other.teacher || original.Output != other.Output {
		t.Fatal("separate discoveries")
	}
	q := original.teacher.forHero(hero)
	count := 0
	for _, row := range f.appendSupplyLessons(nil) {
		if row.ID == q.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicate offer")
	}
	for _, material := range []string{"trout", "brook", "sage", "market_spice"} {
		f.setCount(material, 2)
	}
	f.commerce("make:" + alt)
	if f.count(id) != 0 || f.count("trout") != 2 || f.secondarySkill("Cooking") != 25 {
		t.Fatal("unearned alternative")
	}
	f.questItem("done:"+q.ID, 1)
	f = reloadOrders(t, f)
	for i, item := range []string{alt, id} {
		r := lookup(item)
		if !f.knowsPattern(r) {
			t.Fatal("missing on reload", item)
		}
		before := f.Progress.XP
		f.commerce("make:" + item)
		if f.count(id) != i+1 || f.count("trout") != 1 || f.count("brook") != 2-i || f.count("market_spice") != 1-i || f.count("sage") != 1-i || f.secondarySkill("Cooking") != 30+5*i || f.Progress.XP != before || f.Marks["done:"+q.ID] != 1 {
			t.Fatal("incorrect craft", item, f.Progress.Message)
		}
	}
	f.Buffs["Well fed"] = f.Elapsed + 150
	travel := f.economy.Provisions["road_loaf"].Output
	f.Buffs[travel] = f.Elapsed + 100
	f.startSupply(id)
	f.advanceSupply(8)
	if f.Buffs["Well fed"] > 0 || f.Buffs[travel] <= f.Elapsed || f.MealPulses != 5 {
		t.Fatal("meal replacement")
	}
	f.Leader = 1
	if f.knowsPattern(lookup(alt)) {
		t.Fatal("shared recipe")
	}
}

func TestSupplyService(t *testing.T) {
	for _, recipe := range []string{"ration", "bandage"} {
		t.Run(recipe, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			var l supplyLesson
			for _, lesson := range f.supplyLessons {
				if lesson.Recipe == recipe {
					l = lesson
				}
			}
			q := l.forHero(f.Lineup[f.Leader])
			f.warp(f.place(q.NPC).point)
			if !f.openQuestTopic(q.ID) {
				t.Fatal("no offer")
			}
			f.reply("reply:accept:" + q.ID)
			f.setCount(recipe, 1)
			f.supplyLessonCraft(*l.recipe)
			f = reloadOrders(t, f)
			if !f.openQuestTopic(q.ID) {
				t.Fatal("no active service")
			}
			use := "reply:serve:" + q.ID
			f.reply(use)
			if f.count(recipe) != 1 || f.progress(q) != 1 {
				t.Fatal("skipped practice")
			}
			c := f.conversation()
			if c == nil || len(c.Replies) != 2 {
				t.Fatal("missing practice choices")
			}
			f.reply("reply:" + c.Replies[1-l.Service.Correct].ID)
			if f.conversation().Question != l.Service.Hint || f.count(recipe) != 1 {
				t.Fatal("missing hint or lost stock")
			}
			f.reply("reply:" + c.Replies[l.Service.Correct].ID)
			reserve := l.forHero(f.Lineup[striker])
			f.questItem("accepted:"+reserve.ID, 1)
			f.questItem(reserve.Event, 1)
			f.reply(use)
			if f.count(recipe) != 1 || f.progress(q) != 1 || len(f.conversation().Replies) > 0 {
				t.Fatal("spent another hero’s supply")
			}
			f.setCount(recipe, 0)
			f.reply(use)
			if f.progress(q) != 1 {
				t.Fatal("spent absent stock")
			}
			f.give(recipe, 2)
			f = reloadOrders(t, f)
			if !f.openQuestTopic(q.ID) {
				t.Fatal("no service after reload")
			}
			f.reply(use)
			if f.count(recipe) != 2 {
				t.Fatal("stale confirmation")
			}
			f.reply("reply:" + c.Replies[l.Service.Correct].ID)
			f.reply(use)
			f.reply(use)
			if f.progress(q) != 2 || f.count(recipe) != 1 || f.progress(reserve) != 1 || f.bandageSeconds(f.Lineup[f.Leader]) != 0 {
				t.Fatal("incorrect service cost")
			}
			f = reloadOrders(t, f)
			if !f.openQuestTopic(q.ID) || f.conversation().Clue != l.Service.Thanks {
				t.Fatal("lost service outcome")
			}
			xp, gold := f.Progress.XP, f.Gold
			f.reply("reply:complete:" + q.ID)
			f.reply("reply:complete:" + q.ID)
			if !f.done(q.ID) || f.Progress.XP != xp+q.XP || f.Gold != gold+q.Gold || f.count(recipe) != 1 {
				t.Fatal("wrong payout")
			}
		})
	}
}
