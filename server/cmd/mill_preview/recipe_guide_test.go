package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPartyRecipeRecovery(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	f.gainTrade("Blacksmithing", 10)
	f.give("iron", 2)
	check := func(want string) {
		t.Helper()
		for _, p := range f.frame(false).Professions {
			if p.Name == "Blacksmithing" {
				if p.Suggested != want {
					t.Fatalf("suggested %q, want %q", p.Suggested, want)
				}
				return
			}
		}
		t.Fatal("missing Blacksmithing")
	}
	check("oreblade")
	f.give("silver", 1)
	f.give("blossom", 1)
	check("bind_moondrop_neck")
	equipTrialGear(t, f, 0, "moondrop_neck")
	check("bind_weirguard_neck")
	equipTrialGear(t, f, 0, "weirguard_neck", "ashwing_neck")
	check("oreblade")
}

func TestRecipePin(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Pinned = "letter"
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	check := func(want string) {
		t.Helper()
		v := f.frame(false)
		if v.RecipePlan == nil || v.RecipePlan.ID != "oreblade" || !strings.Contains(v.RecipePlan.Lines[0], want) || f.Pinned != "letter" {
			t.Fatal("recipe displaced quest or has stale counts", v.RecipePlan, f.Pinned)
		}
	}
	v := pulse(f, fieldCommand{Action: "recipe-pin:oreblade"})
	for _, p := range v.Professions {
		if p.Name == "Blacksmithing" && p.Suggested != "oreblade" {
			t.Fatal("starter recommendation", p)
		}
	}
	check("0/2")
	pulse(f, fieldCommand{Action: "recipe-pin:unknown"})
	pulse(f, fieldCommand{Action: "make:oreblade"})
	check("0/2")
	use(t, f, "mill_iron")
	check("1/2")
	path := filepath.Join(t.TempDir(), "recipe.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	check("1/2")
	f.give("iron", 1)
	check("Supplies ready")
	use(t, f, "smith")
	check("Ready to craft")
	pulse(f, fieldCommand{Action: "make:oreblade"})
	if f.RecipePin != "" || f.frame(false).RecipePlan != nil || f.Pinned != "letter" || f.count("iron") != 0 {
		t.Fatal("craft did not finish just the plan")
	}
}

func TestRecipeGuide(t *testing.T) {
	f := fresh(t)
	var w struct {
		Specimens map[string]string       `json:"specimens"`
		Notes     map[string]materialNote `json:"material_notes"`
	}
	if err := json.Unmarshal(f.raw, &w); err != nil {
		t.Fatal(err)
	}
	surface := f.economy.Husbandry.Prospecting.Surface
	expected := len(f.wild.Resources) + 2*len(f.storyDefs) + len(surface)
	for _, d := range f.storyDefs {
		for n, stop := range d.Detour.Stops {
			if stop.Herb != "" {
				expected++
				if w.Specimens[springNode(d.ID, n)] != stop.Herb {
					t.Errorf("missing %s spring specimen", stop.Name)
				}
			}
		}
	}
	if len(w.Specimens) == 0 || len(w.Specimens) != expected {
		t.Fatal("missing wilderness harvest art")
	}
	farmSeeds := make(map[string]string)
	for _, d := range f.storyDefs {
		site, _, seed := d.croft()
		farmSeeds[site] = seed
		if w.Specimens[branchNode(d.ID)] != d.Detour.Hollow.Branch.Source {
			t.Errorf("missing %s branch specimen", d.ID)
		}
		id, source := hollowNode(d.ID), d.Detour.Hollow.Source
		note := w.Notes[f.economy.Nodes[id].Item]
		if w.Specimens[id] != source || note.Plate != source {
			t.Errorf("%s must share the %s field illustration, got %+v", id, source, note)
		}
		if _, leaked := f.wild.Resources[id]; leaked {
			t.Errorf("guide added %s to wilderness spawns", id)
		}
	}
	for id, src := range w.Specimens {
		// Remote sites share the source harvest. Only the regional farm adds a packet.
		want := f.economy.Nodes[src]
		want.Seed = farmSeeds[id]
		if surface[id] == src {
			want.Delay = f.economy.Nodes[id].Delay
		}
		if want.Item == "" || f.economy.Nodes[id] != want {
			t.Errorf("wrong specimen %s for %s", src, id)
		}
	}
	for site, node := range f.economy.Nodes {
		note := w.Notes[node.Item]
		if _, remote := w.Specimens[site]; !remote && (note.Plate != site || note.Trade != node.Profession) {
			t.Errorf("missing %s field plate for %s", node.Profession, node.Item)
		}
	}
	for _, r := range f.economy.Recipes {
		for id := range r.Needs {
			note := w.Notes[id]
			if note.Name != f.material(id).Name || (note.Hint == "" && note.Recipe == "") {
				t.Errorf("%s missing source for %s", r.Name, id)
			}
		}
	}
	if w.Notes["flaxlinen"].Recipe != "guild_flaxlinen" || w.Notes["mooncord"].Recipe != "guild_mooncord" || w.Notes["opalscale"].Hint == "" {
		t.Fatal(w.Notes)
	}
}

func TestRecipeStockTracksConsumption(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("bench").point)
	f.Trades["Tailoring"] = 5
	f.give("flax", 2)
	f.give("mint", 2)
	f.give("reed", 2)
	check := func(id string, want bool) {
		t.Helper()
		for _, r := range f.frame(true).Recipes {
			if r.ID == id {
				if r.Stocked != want || r.CanMake != want {
					t.Fatalf("%s stocked=%v canMake=%v want=%v", id, r.Stocked, r.CanMake, want)
				}
				return
			}
		}
		t.Fatalf("missing %s", id)
	}
	check("guild_night", false)
	check("guild_flaxlinen", true)
	f.commerce("make:guild_flaxlinen")
	check("guild_night", false)
	f.commerce("make:guild_flaxlinen")
	check("guild_flaxlinen", false)
	check("guild_night", true)
	f.commerce("make:guild_night")
	check("guild_night", false)
}

func TestHigherRecipe(t *testing.T) {
	f := fresh(t)
	v := f.frame(false)
	byID := map[string]fieldRecipe{}
	for _, r := range v.Recipes {
		byID[r.ID] = r
	}
	for _, r := range v.Recipes {
		if r.HigherRecipe == "" {
			continue
		}
		alt := byID[r.HigherRecipe]
		if alt.fittedOutput == nil || r.fittedOutput == nil || alt.Profession != r.Profession || alt.fittedOutput.craftFitKey() != r.fittedOutput.craftFitKey() {
			t.Fatalf("%s suggested incompatible gear %s", r.ID, r.HigherRecipe)
		}
		_, high := f.craftRange(r)
		if _, ceiling := f.craftRange(alt); ceiling <= high {
			t.Fatalf("%s cannot improve quality over %s", alt.ID, r.ID)
		}
	}
	if got := byID["oreblade"].HigherRecipe; got != "guild_stonecut" {
		t.Fatal("expected the same weapon", got)
	}
	first, next := byID["makeriverwrap"], byID["bind_moondrop_shoulders"]
	if first.HigherRecipe != next.ID || next.ID == "" || next.HigherRecipe != "" || next.QualityRange != "uncommon or rare" {
		t.Fatal(first.HigherRecipe, next.HigherRecipe, next.QualityRange)
	}
	first.HigherRecipe = ""
	next.Reserved = true
	rows := []fieldRecipe{first, next}
	f.suggestHigherRecipes(rows)
	if rows[0].HigherRecipe != "" {
		t.Fatal("suggested a reserved order")
	}
}

func TestRecipeGearPreview(t *testing.T) {
	f := fresh(t)
	var catalog struct {
		Gear map[string]recipeGear `json:"recipe_gear"`
	}
	if err := json.Unmarshal(f.raw, &catalog); err != nil {
		t.Fatal(err)
	}
	for _, r := range f.economy.Recipes {
		g, ok := catalog.Gear[r.Output]
		if ok != (r.fittedOutput != nil) {
			t.Fatal("wrong recipe type", r.ID)
		}
		if ok && (g.Slot != r.fittedOutput.Slot || g.Role != r.fittedOutput.Role || g.Fit != r.fittedOutput.craftFitKey()) {
			t.Fatal("wrong gear preview", r.ID, g)
		}
	}
	wrist := catalog.Gear["riverwrap"]
	if wrist.Slot != "wrists" || wrist.ArmorType != "Cloth" || wrist.Base != "+1 power, +1 armor" {
		t.Fatal(wrist)
	}
	if f.frame(false).CraftWearers[wrist.Fit] != "" {
		t.Fatal("absent wearer")
	}
	f.unlock("mira")
	v := f.frame(false)
	for _, recipe := range v.Recipes {
		_, gear := catalog.Gear[recipe.Output]
		if gear && !recipe.Reserved {
			if recipe.QualityRange != f.projectQuality(recipe) || strings.Contains(recipe.Description, "or better") {
				t.Fatal("missing or conflicting craft range", recipe.ID, recipe.QualityRange, recipe.Description)
			}
		} else if recipe.QualityRange != "" {
			t.Fatal("unexpected craft range", recipe.ID)
		}
	}
	if v.CraftWearers[wrist.Fit] != f.hero("mira").Name || len(v.World) != 0 {
		t.Fatal("missing active wearer or repeated catalogue", v.CraftWearers)
	}
}

func TestRecipeSampleProgress(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for name, s := range f.economy.Specialties {
		if s.Rare == "" {
			continue
		}
		r := fieldRecipe{Needs: map[string]int{s.Rare: 1, s.Sources[1]: 1}, Profession: name, Level: 1}
		next := f.material(s.Sources[1]).Name
		plan := strings.Join(f.planRecipe(r, skyReport{}).Lines, " ")
		if !strings.Contains(plan, "0/3 types") || !strings.Contains(plan, "Try "+next) {
			t.Fatal("missing shared ingredient", name, plan)
		}
		f.discover(name, s.Sources[1])
		f.discover(name, s.Sources[1])
		blocked := f.craftBlockReason(r, r.Station)
		if !strings.Contains(blocked, "1/3 types") || !strings.Contains(blocked, "Try "+f.material(s.Sources[0]).Name) {
			t.Fatal("duplicate sample or bad lead", name, blocked)
		}
		f.gainTrade(name, 10)
		progress, _ := f.harvestProgress(r, s.Rare)
		if progress != "1/2 types" {
			t.Fatal("wrong specialist threshold", name, progress)
		}
		f.discover(name, s.Sources[0])
		if f.count(s.Rare) == 0 || strings.Contains(strings.Join(f.planRecipe(r, skyReport{}).Lines, " "), "types") {
			t.Fatal("stale sample requirement", name)
		}
	}
}

func TestRecipeSampleAccess(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	r := f.economy.Projects["Alchemy"].Recipe
	if progress, _ := f.harvestProgress(r, "dewheart"); progress != "" {
		t.Fatal("suggested locked herb")
	}
	f.commerce("trade:learn:Alchemy")
	f.discover("Herbalism", "mint")
	f.discover("Herbalism", "sage")
	f.gainTrade("Herbalism", 10)
	if progress, next := f.harvestProgress(r, "dewheart"); progress != "1 new type" || !strings.Contains(next, f.material("moss").Name) {
		t.Fatal("unearned discovery after rank change", progress, next)
	}
}

func TestRecipeCraftHandoff(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("camp").point)
	f.Leader = striker
	f.commerce("trade:learn:Blacksmithing")
	f.Leader = tank
	f.give("iron", 2)
	v := pulse(f, fieldCommand{Action: "recipe-pin:oreblade"})
	lead := "Lead with " + f.Company[striker].Name
	if v.RecipePlan == nil || len(v.RecipePlan.Lines) != 2 || v.RecipePlan.Lines[0] != lead || v.RecipePlan.Lines[1] == "" || f.Leader != tank {
		t.Fatal("missing party crafter", v.RecipePlan)
	}
	found := false
	for _, r := range v.Recipes {
		if r.ID == "oreblade" {
			found = !r.CanMake && strings.HasPrefix(r.Description, lead)
		}
	}
	if !found {
		t.Fatal("missing party crafter on recipe")
	}
	v = pulse(f, fieldCommand{Action: "make:oreblade"})
	if !strings.Contains(v.Message, lead) || f.count("iron") != 2 || f.Leader != tank {
		t.Fatal("missing blocked recipe handoff", v.Message)
	}
	f.Progress.HP[striker] = 0
	if plan := f.frame(false).RecipePlan; plan == nil || plan.Lines[0] != "Learn Blacksmithing" {
		t.Fatal("suggested a fallen companion", plan)
	}
}

func TestRecipeSampleHandoff(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("camp").point)
	f.Leader = healer
	f.commerce("trade:learn:Alchemy")
	f.gainTrade("Herbalism", 10)
	f.discover("Herbalism", "mint")
	f.Leader = tank
	r := f.economy.Projects["Tailoring"].Recipe
	progress, hint := f.harvestProgress(r, "dewheart")
	if progress != "1/2 types" || !strings.HasPrefix(hint, "Lead with "+f.Company[healer].Name) || !strings.Contains(hint, f.material("blossom").Name) || f.Leader != tank || f.hasProfession("Herbalism") {
		t.Fatal("party specialty guidance", progress, hint)
	}
	f.Progress.HP[healer] = 0
	if _, hint := f.harvestProgress(r, "dewheart"); hint != "" {
		t.Fatal("suggested a fallen companion", hint)
	}
}

func TestReadyProjectSuggestion(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	equipTrialGear(t, f, 1, "moondrop_neck")
	old := f.Equipment[len(f.Equipment)-1]
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.openSchool()
	f.warp(f.place("camp").point)
	f.commerce("trade:learn:Alchemy")
	f.gainTrade("Herbalism", 5)
	r := f.economy.Projects["Herbalism"].Recipe
	workProject(t, f, r, 1)
	check := func(want bool) {
		t.Helper()
		v := f.frame(false)
		ready, compared := false, false
		for _, p := range v.Professions {
			if p.Name == r.Profession {
				ready = p.Suggested == r.ID
			}
		}
		for _, recipe := range v.Recipes {
			if recipe.ID == r.ID {
				compared = strings.Contains(recipe.Description, "Equipped Lv 1 → Crafted Lv 14") && !strings.Contains(recipe.Description, old.Name)
			}
		}
		if ready != want || compared != want {
			t.Fatal(want, ready, compared)
		}
	}
	check(true)
	f.take("fern", 1)
	check(false)
	f.give("fern", 1)
	f.Equipment[len(f.Equipment)-1].Upgrade = 1
	check(false)
	f.Equipment[len(f.Equipment)-1] = old
	f.commerce("make:" + r.ID)
	if !f.completedProject(f.economy.Projects["Herbalism"]) {
		t.Fatal("project refused", f.Progress.Message)
	}
	workProject(t, f, r, 1)
	check(false)
}

func TestProjectSuggestionKeepsReadyGear(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("camp").point)
	f.commerce("trade:learn:Blacksmithing")
	f.gainTrade("Blacksmithing", 10)
	r := f.economy.Projects["Blacksmithing"].Recipe
	workProject(t, f, r, 1)
	check := func(want string) {
		t.Helper()
		for _, p := range f.frame(false).Professions {
			if p.Name == r.Profession && p.Suggested == want {
				return
			}
		}
		t.Fatal("expected", want)
	}
	check(r.ID)
	f.give("iron", 2)
	check("oreblade")
}

func TestRecipeBandageGarden(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("plot").point)
	f.setCount("flax", 0)
	check := func(action, want string) {
		t.Helper()
		v := pulse(f, fieldCommand{Action: action})
		if v.RecipePlan == nil || len(v.RecipePlan.Lines) != 3 || !strings.Contains(v.RecipePlan.Lines[1], f.place("market").Name) || !strings.Contains(v.RecipePlan.Lines[2], want) {
			t.Fatal("missing garden route", v.RecipePlan)
		}
	}
	check("recipe-pin:bandage", "Grow Flax")
	check("seed:flax", f.place("plot").Name)
	bed := f.Beds["plot"]
	bed.Due = f.Elapsed
	f.Beds["plot"] = bed
	check("", "Harvest · "+f.place("plot").Name)
}

func TestRecipeFirstAidSkill(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("bench").point)
	f.Gold = 30
	f.give("flax", 2)
	f.give("honey", 1)
	pulse(f, fieldCommand{Action: "trade:train:First Aid:75:" + f.Lineup[f.Leader]})
	check := func(action, want string) {
		t.Helper()
		v := pulse(f, fieldCommand{Action: action})
		if v.RecipePlan == nil || len(v.RecipePlan.Lines) != 1 || v.RecipePlan.Lines[0] != want {
			t.Fatal("missing First Aid skill progress", v.RecipePlan, v.Message)
		}
	}
	check("recipe-pin:honey_wrap", "First Aid skill 1/25")
	check("make:bandage", "First Aid skill 6/25")
}

func TestReplacementPreview(t *testing.T) {
	for _, tc := range []struct {
		recipe, hero string
		stronger     bool
	}{
		{"oreblade", "alden", false},
		{"oreblade", "alden", true},
		{"bind_moondrop_neck", "mira", false},
		{"bind_moondrop_neck", "mira", true},
	} {
		t.Run(tc.hero, func(t *testing.T) {
			f := marchingTrio(t)
			f.Foes = nil
			f.openSchool()
			f.schoolAction("learn:Blacksmithing")
			f.gainTrade("Blacksmithing", 10)
			r := hollowRecipe(t, f, tc.recipe)
			workProject(t, f, r, 1)
			if v := hollowRecipe(t, f, r.ID); !v.CanMake || strings.Contains(v.Replacement, "Cost ·") {
				t.Fatal("compared against an empty slot", v.Replacement)
			}
			floor, ceiling := f.craftRange(r)
			want := f.gearAtSerial(r.Output, floor, ceiling, f.craftedLevel(r), f.Serial+1)
			worn := want
			worn.ID = "old"
			if tc.stronger {
				worn.Power += 8
			}
			f.storeGear(worn)
			f.commerce("equip:" + worn.ID)
			serial, rolls, seed, message := f.Serial, f.OpeningRolls, f.Seed, f.Progress.Message
			if f.Equipment[0].OwnerID != tc.hero {
				t.Fatal("wrong wearer", f.Equipment[0].OwnerID)
			}
			f.warp(f.place("camp").point)
			if v := hollowRecipe(t, f, r.ID); v.CanMake || strings.Contains(v.Replacement, "Cost ·") {
				t.Fatal("preview away from workshop", v.Replacement)
			}
			f.warp(f.place("smith").point)
			for range 3 {
				v := hollowRecipe(t, f, r.ID)
				if !v.NoUpgrade || !strings.Contains(v.Replacement, "for "+f.hero(tc.hero).Name) || !strings.Contains(v.Replacement, "Cost · "+r.Ingredients) || strings.Contains(v.Replacement, "Downgrade") != tc.stronger || strings.Contains(v.Replacement, "No stat change") == tc.stronger {
					t.Fatal("wrong preview", v.Replacement)
				}
			}
			if f.Serial != serial || f.Seed != seed || f.OpeningRolls != rolls || f.Progress.Message != message || len(f.Equipment) != 1 {
				t.Fatal("preview changed session state")
			}
			f.commerce("make:" + r.ID)
			if len(f.Equipment) != 2 {
				t.Fatal(f.Progress.Message)
			}
			got := f.Equipment[1]
			if got.ID != want.ID || got.TemplateID != want.TemplateID || got.Rarity != want.Rarity || got.Affix != want.Affix || got.itemAttributes != want.itemAttributes || got.Power != want.Power || got.Armor != want.Armor || got.Mana != want.Mana || f.Serial != serial+1 {
				t.Fatal("preview changed craft outcome", got, want)
			}
		})
	}
}

func TestRecipePracticeSources(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.openSchool()
	f.warp(f.place("market").point)
	f.setCount("flax", 0)
	f.setCount("honey", 0)
	f.setCount("apple", 0)
	f.setCount("mint", 0)
	f.setCount("brook", 0)
	f.saveTraining("Cooking", tradeTraining{Skill: 26, Cap: 75})
	f.saveTraining("First Aid", tradeTraining{Skill: 26, Cap: 75})
	check := func(action string, want ...string) string {
		t.Helper()
		v := pulse(f, fieldCommand{Action: action})
		if v.RecipePlan == nil || len(v.RecipePlan.Lines) > 3 {
			t.Fatal("invalid plan", v.RecipePlan)
		}
		line := strings.Join(v.RecipePlan.Lines, " / ")
		for _, s := range want {
			if !strings.Contains(line, s) {
				t.Fatal("missing", s, line)
			}
		}
		return line
	}
	check("recipe-pin:ration", "5g", "Grow Russet apple")
	check("recipe-pin:honey_wrap", "Flax", "Suncomb honey", "Honeyhill")
	f.warp(f.place("apiary").point)
	f.Refill["apiary"] = f.Elapsed + 35
	check("", "Honeycomb in ")
	f.Elapsed += 36
	check("", "Honeyhill")
	f.give("honey", 1)
	check("", "7g", "Grow Flax")
	f.warp(f.place("camp").point)
	check("recipe-pin:brook_skewer", "8g", "Fish by Kingfisher Camp")
	use(t, f, "millrace")
	waitFor(t, f, func() bool { return f.count("brook") > 0 })
	check("", "Supplies ready", "Second bite")
	f = reloadOrders(t, f)
	f.Foes = nil
	check("", "Second bite")
	f.warp(f.place("camp").point)
	if hint := check("recipe-pin:broth", "River mint"); strings.Contains(hint, "Gather near") {
		t.Fatal("untrained Herbalism", hint)
	}
	check("trade:learn:Alchemy", "Gather near Kingfisher Camp")
	f.warp(f.place("brine_trade").point)
	if hint := check("", "River mint"); strings.Contains(hint, "Kingfisher Camp") {
		t.Fatal("out-of-region lead", hint)
	}
}

func TestEarnedRecraft(t *testing.T) {
	source := os.Getenv("KITHLANDS_RECRAFT_BENCH")
	if source == "" {
		t.Skip("requires earned TestEarnedLoftWeaver bench save")
	}
	dir := trialBandDir(t)
	path := restSaveCopy(t, source)
	g := trialGame20(t)
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	p := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
	r := hollowRecipe(t, f, "makeweircuff")
	h := f.hero(f.Lineup[f.Leader])
	before := f.rewardLoadout(h)
	worn := before.worn[r.fittedOutput.Slot]
	if worn.TemplateID != r.Output || !r.CanMake || !r.directUpgrade {
		t.Fatalf("wrong bench %s %+v", worn.Name, r.Replacement)
	}
	suggestion := ""
	for _, trade := range p.v.Professions {
		if trade.Name == r.Profession {
			suggestion = trade.Suggested
		}
	}
	if suggestion != r.ID {
		t.Fatalf("suggested %q instead of %q for %s", suggestion, r.ID, r.Replacement)
	}
	yardProof(t, f, "recraft-before.json")
	cmd := "make:" + r.ID
	if r.BatchReview != nil {
		cmd = r.BatchReview.Command
	}
	n := len(f.Equipment)
	p.tick(cmd)
	if len(f.Equipment) != n+1 {
		t.Fatal(f.Progress.Message)
	}
	item := f.Equipment[n]
	change := f.comparison(item, &before)
	if !bandImprovement(change) || !strings.Contains(r.Replacement, rewardComparison(change)) {
		t.Fatal(r.Replacement, rewardComparison(change))
	}
	p.tick("equip:" + item.ID)
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	reloaded, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.rewardLoadout(h).worn[item.Slot].ID != item.ID {
		t.Fatal("lost recraft")
	}
	yardProof(t, reloaded, "recraft-after.json")
	t.Logf("%s %s L%d → L%d %s", h.Name, r.ID, worn.Level, item.Level, rewardComparison(change))
}

func TestRecraftSuggestion(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	equipTrialGear(t, f, 3, "weirguard_neck", "ashwing_neck")
	f.schoolAction("learn:Blacksmithing")
	f.gainTrade("Blacksmithing", 10)
	r := hollowRecipe(t, f, "bind_moondrop_neck")
	workProject(t, f, r, 1)
	lo, hi := f.craftRange(r)
	next := f.gearAtSerial(r.Output, lo, hi, f.craftedLevel(r), f.Serial+1)
	next.ID = "old"
	f.storeGear(next)
	f.commerce("equip:old")
	if f.Equipment[2].OwnerID != "mira" {
		t.Fatal("missing Mira")
	}
	check := func(want bool) {
		t.Helper()
		v := f.frame(false)
		for _, trade := range v.Professions {
			if trade.Name == r.Profession {
				if (trade.Suggested == r.ID) != want {
					t.Fatalf("suggested %q, wanted recraft %t: %s", trade.Suggested, want, hollowRecipe(t, f, r.ID).Replacement)
				}
				return
			}
		}
		t.Fatal("missing smith")
	}
	check(false)
	f.Equipment[2].Armor++
	check(false)
	f.Equipment[2].Mana--
	check(false)
	f.Equipment[2].Armor--
	check(true)
	f.warp(f.place("camp").point)
	check(false)
}
