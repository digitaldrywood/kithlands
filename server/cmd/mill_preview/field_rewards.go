package main

import (
	"fmt"
	"slices"
	"strings"
)

// Preserve a reward's slot and prefer the class's own armor material. Some
// sets omit one slot, so allow a wearable lighter piece as a fallback.
func (f *fieldSession) classPiece(h fieldHero, slot string) fieldItem {
	var fallback fieldItem
	for i := range f.economy.Equipment {
		g := &f.economy.Equipment[i]
		if g.Slot != slot || g.Role != h.Role {
			continue
		}
		if g.ArmorType == "" || g.ArmorType == h.StarterArmor {
			return *g
		}
		if fallback.ID == "" && f.proficiency(h, *g) == "" {
			fallback = *g
		}
	}
	return fallback
}

// Authored rewards keep their original identity for the default career.
// A change of career can require an equivalent relic for the same slot.
func (f *fieldSession) heroPrize(id, base string) fieldItem {
	h := f.hero(id)
	for i := range f.economy.Equipment {
		g := &f.economy.Equipment[i]
		if g.ID != base {
			continue
		}
		chosen := *g
		if f.proficiency(h, chosen) != "" {
			chosen = f.classPiece(h, g.Slot)
		}
		chosen.OwnerID = id
		return f.fitted(chosen)
	}
	return fieldItem{}
}

func (f *fieldSession) awardHeroPrize(id, base string, quality int) string {
	return f.heroRewardAt(id, base, quality, f.activeLevel()).Name
}
func (f *fieldSession) heroRewardAt(id, base string, quality, level int) fieldItem {
	prize := f.heroPrize(id, base)
	quality = min(quality, len(f.economy.Rarities)-1)
	piece := f.rollLimitedItem(prize.ID, quality, quality, level)
	f.storeGear(piece)
	piece.OwnerID = id
	return f.fitted(piece)
}

func (f *fieldSession) checkQuestRewards() error {
	for kind, cut := range f.economy.Drops.CookingCuts {
		if f.rules.Foes[kind].Name == "" || f.material(cut.Item).ID == "" || cut.Percent <= 0 || cut.Percent >= 100 {
			return fmt.Errorf("invalid cooking drop for %q", kind)
		}
	}
	for _, p := range f.world.Patrols {
		cut := p.Cut
		if cut == nil {
			continue
		}
		usable := slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
			return r.Profession == "Cooking" && r.Needs[cut.Item] > 0
		})
		if !usable || p.Name == "" || p.Name == f.rules.Foes[p.Kind].Name || cut.Percent <= 0 || cut.Percent >= 100 || f.material(cut.Item).ID == "" {
			return fmt.Errorf("invalid patrol cooking drop for %q", p.ID)
		}
	}
	slots := f.economy.Drops.QuestSlots
	expected := make(map[string]bool)
	h := &f.secondToll.hearing
	final := h.Jobs[len(h.Jobs)-1].Quest
	if slots[final.ID] != "" && slots[final.ID] != h.Slot {
		return fmt.Errorf("conflicting court reward %q", final.ID)
	}
	slots[final.ID] = h.Slot
	expected[final.ID] = true
	expected[f.secondToll.reeds.Jobs[3].Quest.ID] = true
	expected[f.secondToll.tern.Bell.Quest.ID] = true
	expected[f.secondToll.collar.Quest.ID] = true
	expected[ivaSting] = true
	expected[f.secondToll.cargo.Glint.Quest.ID] = true
	expected[saltBell] = true
	expected[appealQuest] = true
	expected[houseRoute] = true
	expected[bountyQuest] = true
	expected[f.secondToll.sound.Jobs[3].Quest.ID] = true
	expected[f.secondToll.sound.Press.Quest.ID] = true
	expected[portQuest] = true
	expected[driverEnd] = true
	expected[f.secondToll.mint.Jobs[3].Quest.ID] = true
	if len(f.rules.Levels) >= 16 {
		expected[f.secondToll.coal.Yard.Tread.Quest.ID] = true
		expected["shoal_chain"] = true
		expected["shoal_call"] = true
	}
	if len(f.rules.Levels) >= 17 {
		expected["shoal_reef"] = true
	}
	if len(f.rules.Levels) >= 18 {
		expected["coal_draft"] = true
		expected[graftQuest] = true
	}
	if len(f.rules.Levels) >= 19 {
		expected["shoal_tiller"] = true
		expected[holdRescue] = true
	}
	if len(f.rules.Levels) >= 20 {
		expected[woolQuest] = true
		expected[flagQuest] = true
		expected[breachQuest] = true
		expected[shelterQuest] = true
	}
	for _, job := range f.secondToll.coal.Yard.Jobs {
		if job.Quest.Level <= len(f.rules.Levels) && job.Quest.Quality > 0 {
			expected[job.Quest.ID] = true
		}
	}
	if len(f.rules.Levels) >= 20 {
		expected[f.secondToll.coal.Choir.Jobs[3].Quest.ID] = true
		expected[nightQuest] = true
		expected[f.kiln.Measure.Quest.ID] = true
		expected["shoal_master"] = true
		expected["wood_peal"] = true
		expected["wood_lamp"] = true
		expected["wood_drawroot"] = true
		expected["shelf_bell"] = true
		expected["shelf_kite"] = true
		expected["basin_jaw"] = true
		expected[oarBalance] = true
	}
	expected[f.secondToll.survey.Jobs[2].Quest.ID] = true
	expected[f.secondToll.survey.Rescue.Quest.ID] = true
	for _, l := range f.classLessons {
		expected[l.Quest.ID] = true
	}
	for _, book := range [][]questDef{f.questBook, f.memories, f.court.Dock.Homecoming} {
		for _, q := range book {
			if q.Quality < 0 || q.Quality >= len(f.economy.Rarities) || q.LegacyQuality < 0 || q.LegacyQuality >= len(f.economy.Rarities) {
				return fmt.Errorf("invalid quest rarity for %q", q.ID)
			}
			if r := q.Refit; r != nil {
				if q.Keepsake != nil || q.Quality < 1 || slots[q.ID] != "off_hand" || f.economy.Drops.StarterRewardAlternatives[r.Prior] != slots[q.ID] || len(r.Affixes) < 2 {
					return fmt.Errorf("invalid off-hand refit for %q", q.ID)
				}
				for i, name := range r.Affixes {
					if slices.Contains(r.Affixes[:i], name) || !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name }) {
						return fmt.Errorf("invalid refit affix %q for %q", name, q.ID)
					}
				}
			}
			if q.Quality > 0 || q.LegacyQuality > 0 {
				expected[q.ID] = true
			}
		}
	}
	for _, r := range f.wild.Regions {
		expected[r.ID] = true
		if r.Hunt.Quality > 0 {
			expected[r.Hunt.Host] = true
		}
	}
	expected[f.wild.Crossing.ID] = true
	expected[f.wild.Delta.Tale.ID] = true
	expected[lockQuest] = true
	valid := make(map[string]bool)
	for _, slot := range f.economy.GearSlots {
		valid[slot.ID] = true
	}
	for id, alternate := range f.economy.Drops.StarterRewardAlternatives {
		if !expected[id] || !valid[alternate] || alternate == slots[id] {
			return fmt.Errorf("invalid starter reward alternative for %s", id)
		}
	}
	for _, d := range f.storyDefs {
		if f.material(d.Council.Supply).ID == "" || f.residentCookingTip(d.Council) == "" {
			return fmt.Errorf("invalid resident cooking reward for %s", d.ID)
		}
		refuges := map[string]bool{}
		gifts := map[string]bool{}
		for i, stop := range d.Detour.Stops {
			gift := stop.FirstBasket
			if (i > 0 && d.Detour.Bakery != nil) != (gift != nil) {
				return fmt.Errorf("unexpected first basket configuration at %s", stop.Name)
			}
			if gift != nil {
				if gift.Line == "" || gift.Tip == "" || gift.Request == "" || gifts[gift.Item] || gift.Item == d.Detour.Item || f.material(gift.Item).ID == "" {
					return fmt.Errorf("invalid first basket gift at %s", stop.Name)
				}
				gifts[gift.Item] = true
			}
			if i > 0 && d.Detour.Mode == "survey" {
				if stop.Refuge == d.Detour.Item || refuges[stop.Refuge] || f.refugeSeed(stop.Refuge).ID == "" {
					return fmt.Errorf("invalid refuge reward for %s at %s", d.ID, stop.Name)
				}
				refuges[stop.Refuge] = true
			} else if stop.Refuge != "" {
				return fmt.Errorf("unexpected refuge reward at %s", stop.Name)
			}
		}
		rewards := d.Detour.Rewards
		if len(rewards) != 2 || rewards[0].Slot == rewards[1].Slot {
			return fmt.Errorf("expected two distinct rewards for %s", d.ID)
		}
		for _, prize := range rewards {
			if !valid[prize.Slot] || f.errandGear(d, f.hero(d.ID), prize).Affix == "" {
				return fmt.Errorf("invalid %s reward for %s", prize.Slot, d.ID)
			}
		}
	}
	for id := range expected {
		if !valid[slots[id]] {
			return fmt.Errorf("invalid equipment slot for quest %q", id)
		}
	}
	for id := range slots {
		if !expected[id] {
			return fmt.Errorf("unknown equipment quest %q", id)
		}
	}
	return nil
}

type rewardArt struct {
	Slot      string `json:"slot,omitempty"`
	ArmorType string `json:"armor_type,omitempty"`
	Form      string `json:"form,omitempty"`
	Regalia   string `json:"regalia,omitempty"`
	Role      string `json:"role,omitempty"`
}

func (g fieldItem) rewardArt() rewardArt {
	return rewardArt{Slot: g.Slot, ArmorType: g.ArmorType, Form: g.Form, Regalia: g.Regalia, Role: g.Role}
}

type errandChoice struct {
	rewardArt
	Cash       int    `json:"cash,omitempty"`
	ID         string `json:"id"`
	Name       string `json:"name"`
	Icon       string `json:"icon"`
	Summary    string `json:"summary"`
	Comparison string `json:"comparison"`
	NextHunt   string `json:"next_hunt,omitempty"`
}

func (f *fieldSession) showGearReceipt(details *errandDetails, g fieldItem) {
	details.GearID = g.ID
	details.Quantity = 1
	switch {
	case g.OwnerID != "":
		details.GearBag = "Worn by " + f.hero(g.OwnerID).Name
	case g.PackID != "":
		details.GearBag = f.hero(g.PackID).Name + "’s pack"
	case f.freeSpaces(companyBag) < 0:
		details.GearBag = "Company bag (over capacity)"
	default:
		details.GearBag = "Company bag"
	}
}

func errandGearID(id string) string { return "gear-" + detourID(id) }

func (f *fieldSession) errandGear(d storyDef, hero fieldHero, prize errandPrize) fieldItem {
	base := f.classPiece(hero, prize.Slot)
	for _, affix := range f.economy.Affixes {
		if affix.Name == prize.Affix && base.ID != "" {
			return f.buildGear(base, errandGearID(d.ID), 1, d.Detour.Level, affix, false)
		}
	}
	return fieldItem{}
}

func (f *fieldSession) slotLabel(id string) string {
	for _, slot := range f.economy.GearSlots {
		if slot.ID == id {
			return slot.Name
		}
	}
	return ""
}

func (f *fieldSession) rewardLoadout(hero fieldHero) gearLoadout {
	kit := gearLoadout{worn: map[string]fieldItem{}}
	for _, g := range f.Equipment {
		if g.OwnerID != "" && g.OwnerID == hero.ID {
			kit.add(g)
			kit.worn[g.Slot] = g
		}
	}
	return kit
}

func rewardComparison(change *gearChange) string {
	var stats []string
	for _, stat := range []struct {
		name  string
		value int
	}{
		{"power", change.Power}, {"armor", change.Armor}, {"mana/s", change.Mana}, {"haste", change.Haste}, {"ward", change.Ward},
	} {
		if stat.value != 0 {
			stats = append(stats, fmt.Sprintf("%+d %s", stat.value, stat.name))
		}
	}
	if len(stats) == 0 {
		stats = append(stats, "No stat change")
	}
	if change.Gain != "" {
		stats = append(stats, "+"+change.Gain)
	}
	if change.Loss != "" {
		stats = append(stats, "−"+change.Loss)
	}
	return strings.Join(stats, "  ")
}

func (f *fieldSession) errandChoices(d storyDef) []errandChoice {
	hero := f.hero(f.Lineup[f.Leader])
	kit := f.rewardLoadout(hero)
	var choices []errandChoice
	for _, prize := range d.Detour.Rewards {
		g := f.errandGear(d, hero, prize)
		change := f.comparison(g, &kit)
		choices = append(choices, errandChoice{
			ID: g.Slot, Name: g.Name, Icon: g.Icon, rewardArt: g.rewardArt(),
			Summary:    strings.Join([]string{g.Rarity, g.ArmorType, f.slotLabel(g.Slot)}, " · "),
			Comparison: rewardComparison(change),
		})
	}
	return choices
}

type journalPrize struct {
	Comparisons map[string]string `json:"comparisons,omitempty"`
	Affixes     []string          `json:"affixes,omitempty"`
	Name        string            `json:"name"`
	Wearer      string            `json:"wearer"`
	Minimum     int               `json:"minimum"`
	Rarity      string            `json:"rarity"`
	Icon        string            `json:"icon"`
	Slot        string            `json:"slot"`
	ArmorType   string            `json:"armor_type,omitempty"`
	Form        string            `json:"form,omitempty"`
	Regalia     string            `json:"regalia,omitempty"`
	Role        string            `json:"role"`
}

func (f *fieldSession) questGearFit(piece fieldItem, id string, level int) string {
	if id == "" {
		id = f.Lineup[f.Leader]
	}
	parts := []string{f.hero(id).Name, f.slotLabel(piece.Slot)}
	if piece.ArmorType != "" {
		parts = append(parts, piece.ArmorType)
	}
	if minimum := f.wearTier(level).Minimum; minimum > 1 {
		parts = append(parts, fmt.Sprintf("Requires Lv %d", minimum))
	}
	return strings.Join(parts, " · ")
}

func (f *fieldSession) previewTurnIn(details *errandDetails, base fieldItem, id string, quality int) {
	if id == "" {
		id = f.Lineup[f.Leader]
	}
	hero := f.hero(id)
	quality = min(quality, len(f.economy.Rarities)-1)
	f.previewItemTurnIn(details, f.gearAtSerial(base.ID, quality, quality, details.Level, f.Serial+1), hero)
}

func (f *fieldSession) previewItemTurnIn(details *errandDetails, item fieldItem, hero fieldHero) {
	piece := f.fittedFor(item, hero)
	kit := f.rewardLoadout(hero)
	details.Item = piece.Rarity + " " + piece.Name
	details.Quantity = 1
	details.Icon = piece.Icon
	details.rewardArt = piece.rewardArt()
	details.Bonus = fmt.Sprintf("%s · %s · %s", hero.Name, f.slotLabel(piece.Slot), rewardComparison(f.comparison(piece, &kit)))
	if piece.Minimum > 1 {
		details.Bonus += fmt.Sprintf(" · Requires Lv %d", piece.Minimum)
	}
}

func (f *fieldSession) previewQuestGear(row *journalEntry, quality int) {
	if row.Done || quality <= 0 {
		return
	}
	id := row.Companion
	if id == "" {
		id = f.Lineup[f.Leader]
	}
	piece := f.questPiece(row.ID, id)
	if piece.ID == "" {
		return
	}
	row.Prize = &journalPrize{
		Name: piece.Name, Wearer: f.hero(id).Name, Minimum: f.wearTier(row.Level).Minimum,
		Rarity: f.economy.Rarities[quality], Icon: piece.Icon, Slot: piece.Slot,
		ArmorType: piece.ArmorType, Form: piece.Form, Regalia: piece.Regalia, Role: piece.Role,
	}
}

func (f *fieldSession) offerRefit(q *questDef) bool {
	if q.Refit == nil {
		return false
	}
	if f.Marks["accepted:"+q.ID] > 0 {
		if f.Marks["refit:"+q.ID] == 0 {
			return false
		}
	} else {
		id := f.PaidQuests[q.Refit.Prior].GearID
		if id == "" {
			return false
		}
		i := slices.IndexFunc(f.Equipment, func(g fieldItem) bool { return g.ID == id })
		if i < 0 || !f.wearablePiece(f.hero(f.Lineup[f.Leader]), f.economy.Drops.QuestSlots[q.ID], f.Equipment[i:i+1]) {
			return false
		}
	}
	q.Keepsake = &memoryKeepsake{Affixes: q.Refit.Affixes}
	return true
}

func (f *fieldSession) keepsakeGear(q questDef, choice string) fieldItem {
	if q.Keepsake == nil || !slices.Contains(q.Keepsake.Affixes, choice) {
		return fieldItem{}
	}
	for _, affix := range f.economy.Affixes {
		if affix.Name == choice {
			base := f.questPiece(q.ID, q.Companion)
			if q.ID == f.kiln.Measure.Quest.ID {
				base.Source = q.ID
				base.Name = f.kiln.Measure.Mark + " " + base.Name
			} else if base.Slot != "main_hand" && q.Refit == nil {
				base.Name, base.Icon = q.Keepsake.Name, q.Keepsake.Icon
			}
			return f.buildGear(base, fmt.Sprintf("gear-%d", f.Serial+1), q.Quality, q.Level, affix, choice == q.Keepsake.Haste)
		}
	}
	return fieldItem{}
}

func (f *fieldSession) alternateFitting(q questDef, hero fieldHero, kit *gearLoadout) fieldItem {
	alt := q.Keepsake.Alternate
	if alt == nil {
		return fieldItem{}
	}
	worn := kit.worn[f.rewardSlot(q.ID, hero)].ID
	if worn == "" || f.wearablePiece(hero, alt.Slot, f.Equipment) {
		return fieldItem{}
	}
	q.Companion = hero.ID
	preserve := alt.Keep != "" && f.PaidQuests[alt.Keep].GearID == worn
	for _, finish := range q.Keepsake.Affixes {
		if q.ID == "shoal_chain" && f.Marks[takeClear] == takeWon && finish == f.secondToll.shoals.Takeup.Finish {
			continue
		}
		g := f.keepsakeGear(q, finish)
		change := f.comparison(g, kit)
		if g.ID == "" || !preserve && !change.noGain() && !change.hasLoss() {
			return fieldItem{}
		}
	}
	base := f.classPiece(hero, alt.Slot)
	if base.ID == "" {
		return fieldItem{}
	}
	base.Name = alt.Name
	for _, affix := range f.economy.Affixes {
		if affix.Name == alt.Affix {
			g := f.buildGear(base, fmt.Sprintf("gear-%d", f.Serial+1), q.Quality, q.Level, affix, false)
			if f.wearer(g) == hero.ID && f.requirement(g) == "" && !f.comparison(g, kit).noGain() {
				return g
			}
		}
	}
	return fieldItem{}
}

func (q questDef) rewardOffer() string {
	if q.Keepsake != nil && q.Keepsake.Alternate != nil && q.Keepsake.Alternate.Offer != "" {
		return q.Keepsake.Alternate.Offer
	}
	return q.Benefit
}

func (f *fieldSession) keepsakeChoices(q questDef) []errandChoice {
	return f.keepsakeOptions(q, true)
}

func (f *fieldSession) keepsakeOptions(q questDef, showImpact bool) []errandChoice {
	if q.Companion == "" {
		q.Companion = f.Lineup[f.Leader]
	}
	hero := f.hero(q.Companion)
	kit := f.rewardLoadout(hero)
	var choices []errandChoice
	for _, affix := range q.Keepsake.Affixes {
		g := f.keepsakeGear(q, affix)
		change := f.comparison(g, &kit)
		choice := f.choiceForChange(affix, g, hero, change)
		if previous := kit.worn[g.Slot]; previous.ID == mintWeaponID && f.proficiency(hero, g) == "" {
			choice.Summary = fmt.Sprintf("%s · %s · %s Lv %d → %d", hero.Name, g.Rarity, f.slotLabel(g.Slot), previous.Level, g.Level)
		}
		if showImpact && q.Level >= 15 && q.Level <= 20 && f.requirement(g) == "" {
			choice.Summary += f.fittingImpact(hero, kit, change)
		}
		choices = append(choices, choice)
	}
	if showImpact && q.Keepsake.Alternate != nil {
		if g := f.alternateFitting(q, hero, &kit); g.ID != "" {
			change := f.comparison(g, &kit)
			choice := f.choiceForChange("alternate", g, hero, change)
			choice.Summary += f.fittingImpact(hero, kit, change)
			choices = append(choices, choice)
		}
	}
	return choices
}

func (f *fieldSession) gearChoice(id string, g fieldItem, hero fieldHero, kit *gearLoadout) errandChoice {
	return f.choiceForChange(id, g, hero, f.comparison(g, kit))
}

func (f *fieldSession) choiceForChange(id string, g fieldItem, hero fieldHero, change *gearChange) errandChoice {
	summary := fmt.Sprintf("%s · %s · %s", hero.Name, g.Rarity, f.slotLabel(g.Slot))
	if g.Minimum > 1 {
		summary += fmt.Sprintf(" · Requires Lv %d", g.Minimum)
	}
	return errandChoice{ID: id, Name: g.Name, Icon: g.Icon, rewardArt: g.rewardArt(), Summary: summary, Comparison: rewardComparison(change)}
}

func (f *fieldSession) questQuality(q questDef) int {
	if q.LegacyQuality > 0 && f.Marks["accepted:"+q.ID] > 0 && f.Marks["terms:"+q.ID] == 0 {
		return q.LegacyQuality
	}
	return q.Quality
}

func (f *fieldSession) heirloomAlternative(id string, h fieldHero) bool {
	alt := f.economy.Drops.StarterRewardAlternatives[id]
	if alt == "" || f.Marks["accepted:"+id] != 0 {
		return false
	}
	base := f.economy.Drops.QuestSlots[id]
	for i, g := range f.Equipment {
		if g.Heirloom == h.ID && f.wearablePiece(h, base, f.Equipment[i:i+1]) {
			return !f.wearablePiece(h, alt, f.Equipment)
		}
	}
	return false
}

func (f *fieldSession) rewardSlot(id string, h fieldHero) string {
	if id == oarBalance && f.Marks[oarFate] != 2 {
		return ""
	}
	if id == breachQuest && f.Marks[breachFate] != 2 {
		return ""
	}
	if id == driverEnd && f.Marks[driverFate] == driverHome {
		return ""
	}
	base := f.economy.Drops.QuestSlots[id]
	alt := f.economy.Drops.StarterRewardAlternatives[id]
	if alt == "" {
		return base
	}
	if f.Marks["heirloom_fit:"+id] != 0 || f.heirloomAlternative(id, h) {
		return alt
	}
	for i, g := range f.Equipment {
		if g.ID == errandGearID(h.ID) && f.wearablePiece(h, base, f.Equipment[i:i+1]) && !f.wearablePiece(h, alt, f.Equipment) {
			return alt
		}
	}
	return base
}

func (f *fieldSession) questGearLabel(id string, quality int) string {
	target := f.economy.Drops.QuestSlots[id]
	if f.economy.Drops.StarterRewardAlternatives[id] != "" {
		target = f.rewardSlot(id, f.hero(f.Lineup[f.Leader]))
	}
	for _, slot := range f.economy.GearSlots {
		if slot.ID == target {
			return slot.Name + " (" + f.economy.Rarities[quality] + ")"
		}
	}
	return ""
}

func (f *fieldSession) questPiece(id, companion string) fieldItem {
	if companion == "" {
		companion = f.Lineup[f.Leader]
	}
	h := f.hero(companion)
	if piece := f.classLessonPrize(id, h); piece.ID != "" {
		return piece
	}
	return f.fittedFor(f.classPiece(h, f.rewardSlot(id, h)), h)
}

func (f *fieldSession) questGear(id, companion string, quality, level int) fieldItem {
	base := f.questPiece(id, companion)
	item := f.rollLimitedItem(base.ID, quality, quality, level)
	f.storeGear(item)
	return f.fitted(item)
}

type corpseOdds struct {
	Gear, Uncommon, Rare, Potion int
}

func (o corpseOdds) valid() bool {
	return o.Rare >= 0 && o.Rare <= o.Uncommon && o.Uncommon <= o.Gear && o.Gear > 0 && o.Gear <= 10000 && o.Potion >= 0 && o.Potion <= 10000
}

type repeatBossDrops struct {
	corpseOdds
	GoldPercent int `json:"gold_percent"`
}

type watchSupply struct {
	Site, Item   string
	Amount, Gold int
}

type cookingCut struct {
	Item    string
	Percent int
}

type dropRules struct {
	CookingCuts               map[string]cookingCut `json:"cooking_cuts"`
	WatchSupplies             []watchSupply         `json:"watch_supplies"`
	RepeatBoss                repeatBossDrops       `json:"repeat_boss"`
	CacheRarePercent          int                   `json:"cache_rare_percent"`
	LessonGearPercent         int                   `json:"lesson_gear_percent"`
	VaultEpicPercent          int                   `json:"vault_epic_percent"`
	Starter, Ordinary, Elite  corpseOdds
	QuestSlots                map[string]string `json:"quest_slots"`
	StarterRewardAlternatives map[string]string `json:"starter_reward_alternatives"`
	Opening                   []string
	OpeningAlternatives       map[string]string `json:"opening_alternatives"`
	PartyChance               int               `json:"party_chance"`
}

func (f *fieldSession) openingPiece(slot string) fieldItem {
	party := f.Lineup[:f.Progress.Size]
	for _, candidate := range []string{slot, f.economy.Drops.OpeningAlternatives[slot]} {
		for offset := range party {
			h := f.hero(party[(f.Leader+offset)%len(party)])
			if !f.hasPiece(h, candidate) {
				return f.classPiece(h, candidate)
			}
		}
	}
	return f.classPiece(f.hero(party[f.Leader]), slot)
}

// Keep named rewards and a minority of group drops outside this path.
// For a random party drop, prefer the original slot and a member who
// lacks a wearable piece there. A reserve's loadout stays with its owner.
func (f *fieldSession) partyDrop(draw fieldItem, pick int) fieldItem {
	if f.Progress.Size > 1 && pick%100 >= f.economy.Drops.PartyChance {
		return draw
	}
	return f.matchedPartyDrop(draw, pick)
}

func (f *fieldSession) matchedPartyDrop(draw fieldItem, pick int) fieldItem {
	party := f.Lineup[:f.Progress.Size]
	if len(party) == 0 {
		return draw
	}
	first := pick / 100 % len(party)
	for i, id := range party {
		if f.hero(id).Role == draw.Role {
			first = i
			break
		}
	}
	for offset := range len(party) {
		id := party[(first+offset)%len(party)]
		hero := f.hero(id)
		if !f.hasPiece(hero, draw.Slot) {
			if f.proficiency(hero, draw) == "" {
				return draw
			}
			return f.classPiece(hero, draw.Slot)
		}
	}
	h := f.hero(party[first])
	if f.proficiency(h, draw) == "" {
		return draw
	}
	return f.classPiece(h, draw.Slot)
}

func (f *fieldSession) hasPiece(h fieldHero, slot string) bool {
	if f.wearablePiece(h, slot, f.Equipment) {
		return true
	}
	for i := range f.Drops {
		pile := &f.Drops[i]
		if len(pile.Items) > 0 && f.inReach(pile.point) && f.wearablePiece(h, slot, pile.Items) {
			return true
		}
	}
	return false
}

func (f *fieldSession) wearablePiece(h fieldHero, slot string, items []fieldItem) bool {
	for i := range items {
		g := &items[i]
		if g.Slot != slot || g.Role != h.Role || g.OwnerID != "" && g.OwnerID != h.ID || g.PackID != "" && g.PackID != h.ID {
			continue
		}
		if f.proficiency(h, *g) == "" {
			return true
		}
	}
	return false
}
