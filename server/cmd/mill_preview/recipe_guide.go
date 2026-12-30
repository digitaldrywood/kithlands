package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// A catalogue rides on the initial world response. It tells the player how to
// find an ingredient without exposing resource locations or bypassing tracking.
type materialNote struct {
	Name   string `json:"name"`
	Plate  string `json:"plate,omitempty"`
	Trade  string `json:"trade,omitempty"`
	Also   string `json:"also,omitempty"`
	Hint   string `json:"hint"`
	Recipe string `json:"recipe,omitempty"`
}

type recipeGear struct {
	Slot      string `json:"slot"`
	ArmorType string `json:"armor_type,omitempty"`
	Role      string `json:"role"`
	Base      string `json:"base"`
	Fit       string `json:"fit"`
}

func (g fieldItem) craftFitKey() string { return g.Role + "/" + g.ArmorType }

func (f *fieldSession) suggestHigherRecipes(recipes []fieldRecipe) {
	type fit struct{ profession, role, armor string }
	best := make(map[fit]*fieldRecipe)
	exact := make(map[[2]string]*fieldRecipe)
	limit := slices.Index(f.economy.Rarities, f.economy.MerchantCraftLimit)
	for i := range recipes {
		r := &recipes[i]
		g := r.fittedOutput
		if g == nil || r.Reserved || r.Project != nil || r.Pattern && !r.Learned {
			continue
		}
		key := fit{r.Profession, g.Role, g.ArmorType}
		if _, high := f.craftRange(*r); high <= limit {
			continue
		}
		if prev := best[key]; prev == nil || prev.Level > r.Level {
			best[key] = r
		}
		item := [2]string{r.Profession, r.Output}
		if prev := exact[item]; prev == nil || prev.Level > r.Level {
			exact[item] = r
		}
	}
	for i := range recipes {
		r := &recipes[i]
		g := r.fittedOutput
		if g == nil || r.Reserved || f.recipeCost(*r) == 0 {
			continue
		}
		if same := exact[[2]string{r.Profession, r.Output}]; same != nil {
			r.HigherRecipe = same.ID
		} else if alt := best[fit{r.Profession, g.Role, g.ArmorType}]; alt != nil {
			r.HigherRecipe = alt.ID
		}
	}
}

func (f *fieldSession) projectAlternative(v *fieldFrame, r *fieldRecipe) {
	var best *fieldRecipe
	for i := range v.Recipes {
		alt := &v.Recipes[i]
		piece := alt.fittedOutput
		if piece == nil || piece.Slot != r.fittedOutput.Slot || piece.Role != r.fittedOutput.Role || alt.Project != nil || alt.Reserved || alt.Pattern && !alt.Learned {
			continue
		}
		if v.CraftWearers[piece.craftFitKey()] == "" || !f.hasProfession(alt.Profession) || alt.Level > f.tradeLevel(alt.Profession) {
			continue
		}
		if best == nil || alt.Stocked && !best.Stocked || alt.Stocked == best.Stocked && alt.Level < best.Level {
			best = alt
		}
	}
	if best != nil {
		wearer := v.CraftWearers[best.fittedOutput.craftFitKey()]
		name, _, _ := strings.Cut(best.Name, " · ")
		r.Project.Alternative = best.ID
		r.Project.AlternativeLabel = fmt.Sprintf("%s · %s %d · Fits %s", name, best.Profession, best.Level, wearer)
	}
}

func (f *fieldSession) previewReplacement(r *fieldRecipe, kit *gearLoadout) {
	if kit == nil || kit.worn[r.fittedOutput.Slot].ID == "" {
		return
	}
	lo, hi := f.craftRange(*r)
	next := f.gearAtSerial(r.Output, lo, hi, f.craftedLevel(*r), f.Serial+1)
	if r.pattern != nil {
		r.pattern.applyBonus(&next)
	} else if r.bridle != 0 {
		if v := f.bridleFit(); v != nil {
			(&gearPattern{Bonus: v.Bonus}).applyBonus(&next)
		}
	}
	change := f.comparison(next, kit)
	wearer := f.hero(f.wearer(next)).Name
	r.NoUpgrade = change.Gain == "" && max(change.Power, change.Armor, change.Mana, change.Haste, change.Ward) <= 0
	loss := change.Loss != "" || min(change.Power, change.Armor, change.Mana, change.Haste, change.Ward) < 0
	r.directUpgrade = !r.NoUpgrade && !loss
	label := "Next craft"
	if r.NoUpgrade && loss {
		label = "Downgrade"
	}
	line := fmt.Sprintf("%s for %s · %s Lv %d\n%s\nCost · %s", label, wearer, next.Rarity, next.Level, rewardComparison(change), r.Ingredients)
	r.Replacement = line
	if r.BatchReview != nil {
		r.BatchReview.Detail = line + "\n\n" + r.BatchReview.Detail
	}
}

func (f *fieldSession) suggestEquipment(v *fieldFrame, kits map[string]*gearLoadout) {
	for i := range v.Professions {
		trade := &v.Professions[i]
		if !trade.Learned {
			continue
		}
		best, empty, recovery := -1, false, 0
		var project string
		for j := range v.Recipes {
			r := &v.Recipes[j]
			if r.Profession != trade.Name || r.Level > trade.Level || r.Reserved || r.Pattern && !r.Learned {
				continue
			}
			piece := r.fittedOutput
			if piece == nil {
				continue
			}
			if v.CraftWearers[piece.craftFitKey()] == "" {
				if r.Project != nil {
					f.projectAlternative(v, r)
				}
				continue
			}
			kit := kits[piece.Role]
			open := kit == nil || kit.worn[piece.Slot].ID == ""
			if r.Project != nil {
				if !r.Stocked || r.Project.Complete || r.BatchReview != nil {
					continue
				}
				if !open {
					old := kit.worn[piece.Slot]
					if old.TemplateID != piece.ID || old.Upgrade != 0 || old.Gem != "" || old.Enchant != "" {
						continue
					}
					floor, _ := f.craftRange(*r)
					level := f.craftedLevel(*r)
					if floor <= slices.Index(f.economy.Rarities, old.Rarity) || f.wearTier(level).Primary <= f.wearTier(old.Level).Primary {
						continue
					}
					r.Description += fmt.Sprintf("\nEquipped Lv %d → Crafted Lv %d. Affixes vary.", old.Level, level)
				}
				project = r.ID
				continue
			}
			if !open && !r.directUpgrade && (r.Replacement != "" || kit.worn[piece.Slot].TemplateID == piece.ID) {
				continue
			}
			missing := 0
			for id, count := range r.Needs {
				missing += max(0, count-f.count(id))
			}
			priority := 0
			if open && piece.Mana > 0 && f.Progress.Size == len(f.Lineup) && kit != nil && f.loadoutBonus(*kit).Mana == 0 {
				priority = 1
				if piece.Role == f.hero(f.Lineup[healer]).Role {
					priority++
				}
			}
			if best < 0 || missing < best || missing == best && open && (!empty || priority > recovery) {
				best, empty, recovery, trade.Suggested = missing, open, priority, r.ID
			}
		}
		if best != 0 && project != "" {
			trade.Suggested = project
		}
	}
}

type recipePlan struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Lines []string `json:"lines"`
}

func (f *fieldSession) patternDirections(p *gearPattern, sky skyReport) []string {
	d := f.story(p.Home)
	region := f.almanac.Places[p.Home].Name
	if p.Lesson == f.kiln.Quest.ID {
		q := f.kiln.Quest
		return []string{f.place(q.NPC).Name + " · " + p.Location, "First, " + f.smithLesson.Quest.Name, fmt.Sprintf("Level %d · %s", q.Level, q.Name)}
	}
	if p.Lesson == "cache" {
		return []string{region, d.Detour.Hollow.Name, d.Detour.Hollow.Cache}
	}
	guide := f.almanac.rounds.Towns[p.Home].Guide
	watch := f.almanac.Watches[p.watch]
	lesson := fmt.Sprintf("%s · %s %02d:00", guide, watch.Name, watch.Hour)
	if sky.Place != p.Home || sky.Instructor == nil {
		return []string{region, lesson, "Almanac · Guild rounds"}
	}
	v := sky.Instructor
	switch {
	case v.Active && v.Watch != p.watch:
		return []string{"Finish the current round", v.Stop, lesson}
	case v.Active:
		step := "Meet " + guide
		if v.Can {
			step = "Choose a guild reward"
		}
		return []string{step, v.Stop, "Almanac · Guild rounds"}
	case v.Watch == p.watch && v.Can:
		return []string{"Join " + guide, "Almanac · Guild rounds"}
	case v.Watch == p.watch:
		return []string{"Find " + guide, region, "Almanac · Guild rounds"}
	case sky.Shelter:
		return []string{lesson, "Almanac · Rest until " + watch.Name}
	default:
		return []string{lesson, region, "Rest at a shelter"}
	}
}

func (f *fieldSession) recipeQuote(r fieldRecipe) string {
	shop := f.serviceRoutes()["merchant"]
	if shop.ID == "" {
		return ""
	}
	cost := 0
	for id, n := range r.Needs {
		short := n - f.count(id)
		if short <= 0 {
			continue
		}
		price, sold := f.ask(f.economy.Exchange.Markets[shop.ID], id)
		if !sold {
			return ""
		}
		cost += price * short
	}
	if cost == 0 {
		return ""
	}
	return fmt.Sprintf("%s · %dg", shop.Name, cost)
}

func (f *fieldSession) harvestProgress(r fieldRecipe, id string) (string, string) {
	for trade, spec := range f.economy.Specialties {
		if spec.Rare != id {
			continue
		}
		label, rank := trade, f.tradeLevel(trade)
		if rank == 0 {
			helper := f.tradeHelper(trade, nil)
			if helper == nil {
				continue
			}
			label = "Lead with " + helper.Name
			rank = practiceRank(f.Studies[helper.Hero].Practice[trade])
		}
		collected := f.Samples[trade]
		next := ""
		for _, item := range spec.Sources {
			if slices.Contains(collected, item) {
				continue
			}
			if next == "" {
				next = item
			}
			if r.Needs[item] > f.count(item) {
				next = item
				break
			}
		}
		if next != "" {
			goal := spec.sampleTarget(rank)
			progress := fmt.Sprintf("%d/%d types", len(collected), goal)
			if len(collected) >= goal {
				progress = "1 new type"
			}
			return progress, label + " · Try " + f.material(next).Name
		}
	}
	return "", ""
}

func (f *fieldSession) recipeSkillGoal(r fieldRecipe) string {
	if _, ok := f.school.Secondary[r.Profession]; ok && f.Studies != nil {
		return fmt.Sprintf("%s skill %d/%d", r.Profession, f.secondarySkill(r.Profession), secondaryRequirement(r.Level))
	}
	return fmt.Sprintf("Requires %s rank %d", r.Profession, r.Level)
}

func (f *fieldSession) craftHandoff(r fieldRecipe) string {
	if helper := f.tradeHelper(r.Profession, &r); helper != nil {
		return "Lead with " + helper.Name + " at " + r.StationName + "."
	}
	return ""
}

func (f *fieldSession) craftBlockReason(r fieldRecipe, station string) string {
	var hints []string
	spec, secondary := f.school.Secondary[r.Profession]
	switch {
	case !f.hasProfession(r.Profession):
		if hint := f.craftHandoff(r); hint != "" {
			return hint
		}
		where := ""
		if secondary {
			where = " at a merchant or inn"
			if station == spec.Station {
				where = " here"
			}
		}
		hints = append(hints, "Learn "+r.Profession+where+" in Crafting › Trades.")
	case f.tradeLevel(r.Profession) < r.Level:
		hints = append(hints, f.recipeSkillGoal(r)+".")
	case station != r.Station:
		hints = append(hints, "Visit "+r.StationName+".")
	case r.Quarry != "" && f.Hunting[r.Quarry] != 0:
		return f.quarryHint(r.Quarry)
	case r.Provision && f.PackedMeal != "":
		return "Serve your packed meal from Bags first."
	}
	var missing []string
	var sample string
	for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
		if short := r.Needs[id] - f.count(id); short > 0 {
			missing = append(missing, fmt.Sprintf("%s ×%d", f.material(id).Name, short))
			if sample == "" {
				if progress, next := f.harvestProgress(r, id); progress != "" {
					sample = f.material(id).Name + " · " + progress + ". " + next + "."
				}
			}
		}
	}
	if len(missing) > 0 {
		hints = append(hints, "Need "+strings.Join(missing, ", ")+".")
		if quote := f.recipeQuote(r); quote != "" {
			hints = append(hints, quote)
		} else if sample != "" {
			hints = append(hints, sample)
		}
	}
	return strings.Join(hints, " ")
}

func (f *fieldSession) recipeCrop(id string) string {
	crop := f.seed(id)
	if crop.ID == "" || crop.Stock != "" || f.tradeLevel("Farming") < crop.Level {
		return ""
	}
	soonest := ""
	for plot, bed := range f.Beds {
		if bed.ID == id && (soonest == "" || bed.Due < f.Beds[soonest].Due || bed.Due == f.Beds[soonest].Due && plot < soonest) {
			soonest = plot
		}
	}
	if soonest == "" {
		return "Grow " + crop.Name + " in a bed"
	}
	name := f.place(soonest).Name
	if remaining := f.Beds[soonest].Due - f.Elapsed; remaining > 0 {
		return fmt.Sprintf("%s · %.0fs", name, math.Ceil(remaining))
	}
	return "Harvest · " + name
}

func (f *fieldSession) recipeHarvest(id string, missing bool) (string, string) {
	site := f.ingredientSite(id)
	node, ok := f.economy.Nodes[site.ID]
	if !ok || !f.hasProfession(node.Profession) {
		return "", ""
	}
	if f.fishingLineReady(site.ID) && site.dist(f.anchor()) <= bedReach && f.mesh.clear(f.anchor(), site.point) {
		return "", "Second bite · Garden / Fish"
	}
	if !missing {
		return "", ""
	}
	if f.Refill[site.ID] > f.Elapsed && site.dist(f.anchor()) <= 12 {
		return f.harvestHint(site, id, 1), ""
	}
	if node.Landmark != "" {
		return "Gather near " + f.place(node.Landmark).Name, ""
	}
	for _, spot := range f.economy.FishingIncome {
		if spot.Site == site.ID {
			return "Fish by " + f.place(spot.Landmark).Name, ""
		}
	}
	return "", ""
}

func (f *fieldSession) planRecipe(r fieldRecipe, sky skyReport) *recipePlan {
	p := &recipePlan{ID: r.ID, Name: r.Name}
	if r.teacher != nil && !r.Learned {
		p.Lines = r.teacher.discoverySteps(f)
		return p
	}
	if r.pattern != nil && !r.Learned {
		p.Lines = f.patternDirections(r.pattern, sky)
		return p
	}
	if len(r.benchLessons) > 0 && !r.Learned {
		p.Lines = []string{r.Source}
		return p
	}
	var local, sample, crop, harvest, bite string
	d := f.heritageStory()
	_, secondary := f.school.Secondary[r.Profession]
	inVale := d.ID == "" && slices.ContainsFunc(f.vale, func(area fieldRect) bool { return area.inside(f.anchor()) })
	_, starter := f.economy.firstWork.recipes[r.ID]
	first := starter && inVale && f.Studies != nil && f.hasProfession(r.Profession)
	for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
		have := f.count(id)
		if inVale && secondary {
			gather, fish := f.recipeHarvest(id, have < r.Needs[id])
			if fish != "" {
				bite = fish
			}
			if harvest == "" {
				harvest = gather
			}
			if crop == "" && have < r.Needs[id] {
				crop = f.recipeCrop(id)
			}
		}
		if have < r.Needs[id] {
			if d.ID != "" {
				node := f.economy.Nodes[hollowNode(d.ID)]
				if node.Item == id && f.hasProfession(node.Profession) && f.Refill[hollowNode(d.ID)] <= f.Elapsed {
					local = f.material(id).Name + " · " + d.Detour.Hollow.Name
				}
			}
			line := fmt.Sprintf("%s   %d/%d", f.material(id).Name, have, r.Needs[id])
			if progress, next := f.harvestProgress(r, id); progress != "" {
				line = fmt.Sprintf("%s %d/%d · %s", f.material(id).Name, have, r.Needs[id], progress)
				if sample == "" {
					sample = next
				}
			}
			if first {
				if where := f.firstHarvest(id); where != "" {
					line = fmt.Sprintf("%s %d/%d · %s", f.material(id).Name, have, r.Needs[id], where)
				}
			}
			p.Lines = append(p.Lines, line)
		}
	}
	if len(p.Lines) > 0 {
		if len(p.Lines) < 3 {
			if local != "" {
				p.Lines = append(p.Lines, local)
			} else if quote := f.recipeQuote(r); quote != "" {
				p.Lines = append(p.Lines, quote)
			} else if sample != "" {
				p.Lines = append(p.Lines, sample)
			}
			for _, hint := range []string{bite, harvest, crop} {
				if hint != "" && len(p.Lines) < 3 {
					p.Lines = append(p.Lines, hint)
				}
			}
		}
		return p
	}
	switch {
	case !f.hasProfession(r.Profession):
		if helper := f.tradeHelper(r.Profession, &r); helper != nil {
			p.Lines = []string{"Lead with " + helper.Name, r.StationName}
		} else {
			p.Lines = []string{"Learn " + r.Profession}
		}
	case f.tradeLevel(r.Profession) < r.Level:
		p.Lines = []string{f.recipeSkillGoal(r)}
	case r.CanMake && r.Reserved:
		p.Lines = []string{"Ready to fill order"}
	case r.CanMake:
		p.Lines = []string{"Ready to craft"}
	case d.ID != "" && d.Workshop.Station == r.Station:
		p.Lines = []string{"Supplies ready", d.Workshop.Name, d.Workshop.Bench}
	case d.ID != "":
		p.Lines = []string{"Supplies ready", "Return to camp", r.StationName}
	default:
		p.Lines = []string{"Supplies ready", r.StationName}
		if bite != "" {
			p.Lines = append(p.Lines, bite)
		}
	}
	return p
}

func (f *fieldSession) recipeGuide() error {
	var world map[string]json.RawMessage
	if err := json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	notes := map[string]materialNote{}
	e := &f.economy
	gear := map[string]recipeGear{}
	requirements := make([]map[string]int, 0, len(e.Recipes))
	for _, r := range e.Recipes {
		requirements = append(requirements, r.Needs)
		if piece := r.fittedOutput; piece != nil {
			stats := gearStats{Power: piece.Power, Armor: piece.Armor, Mana: piece.Mana}
			gear[r.Output] = recipeGear{Slot: piece.Slot, ArmorType: piece.ArmorType, Role: piece.Role, Base: stats.label(), Fit: piece.craftFitKey()}
		}
	}
	for _, d := range f.storyDefs {
		requirements = append(requirements, d.localBill())
	}
	for _, g := range e.Workshops {
		for _, p := range slices.Concat(g.Parts, g.Finishes) {
			requirements = append(requirements, p.Needs)
		}
	}
	for _, needs := range requirements {
		for id := range needs {
			if _, ok := notes[id]; ok {
				continue
			}
			m := f.material(id)
			note := materialNote{Name: m.Name}
			var sources []string
			for site, n := range e.Nodes {
				if n.Item == id {
					sources = append(sources, n.Profession)
					if note.Plate == "" || site < note.Plate {
						note.Plate, note.Trade = site, n.Profession
					}
				}
			}
			if id == e.Woodlot.Yield {
				note.Trade = e.Woodlot.Trade
				sources = append(sources, note.Trade+" · "+m.Description)
			}
			if note.Plate != "" && f.woodSource(id) {
				note.Also = e.Woodlot.Trade
			}
			for _, seed := range e.Seeds {
				if seed.ID == id {
					sources = append(sources, "Garden")
				}
			}
			for name, s := range e.Specialties {
				if s.Rare == id {
					sources = append(sources, "Vary your "+name+" harvests")
				}
				if s.Find == id {
					sources = append(sources, name+" with "+f.material(s.Preparation).Name)
				}
			}
			if e.Vendor[id] > 0 {
				sources = append(sources, "Merchant")
			}
			for _, recipe := range e.Recipes {
				if recipe.Output == id {
					note.Recipe = recipe.ID
					break
				}
			}
			slices.Sort(sources)
			note.Hint = strings.Join(slices.Compact(sources), " or ")
			for site := range e.Husbandry.Prospecting.Surface {
				if e.Nodes[site].Item == id {
					note.Hint += " · " + m.Description
					break
				}
			}
			if note.Also != "" {
				note.Hint += " · " + note.Also + " yields " + f.material(e.Woodlot.Yield).Name + " here."
			}
			if note.Hint == "" && note.Recipe == "" {
				note.Hint = m.Description
			}
			notes[id] = note
		}
	}
	for _, t := range e.Hunts.Targets {
		note := notes[t.Trophy.ID]
		note.Recipe = "call_" + t.ID
		notes[t.Trophy.ID] = note
	}
	b, err := json.Marshal(notes)
	if err != nil {
		return err
	}
	world["material_notes"] = b
	if world["recipe_gear"], err = json.Marshal(gear); err != nil {
		return err
	}
	// The same wild material keeps its silhouette across regions. Aliases
	// describe art only. Availability still comes from each field snapshot.
	plates := make(map[string]string, len(f.wild.Resources)+len(f.storyDefs))
	maps.Copy(plates, f.wild.Resources)
	maps.Copy(plates, e.Husbandry.Prospecting.Surface)
	for _, d := range f.storyDefs {
		for n, stop := range d.Detour.Stops {
			if stop.Herb != "" {
				plates[springNode(d.ID, n)] = stop.Herb
			}
		}
		plates[hollowNode(d.ID)] = d.Detour.Hollow.Source
		plates[branchNode(d.ID)] = d.Detour.Hollow.Branch.Source
	}
	aliases, err := json.Marshal(plates)
	if err != nil {
		return err
	}
	world["specimens"] = aliases
	f.raw, err = json.Marshal(world)
	return err
}
