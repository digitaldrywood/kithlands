package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type gearSlot struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Armor bool   `json:"armor"`
}
type gearStats struct {
	Power, Armor, Mana int
}
type setTier struct {
	Pieces int
	gearStats
}
type treatment struct {
	Trigger  string
	Mend     int
	Recharge float64
	Name     string
	Gold     int
	Needs    map[string]int
	gearStats
}
type artificeRules struct {
	Stations        []string
	Salvage         string
	PowerKnee       int `json:"power_knee"`
	ArmorKnee       int `json:"armor_knee"`
	ManaKnee        int `json:"mana_knee"`
	Upgrades        []treatment
	Socket, Enchant map[string]treatment
}

// Transient fields live only on copies in a network frame. Do not persist prices
// or eligibility: station, combat and supply state must be checked on each order.
type GearDetails struct {
	UpgradeReview  string      `json:"upgrade_review,omitempty"`
	SocketReview   string      `json:"socket_review,omitempty"`
	EnchantReview  string      `json:"enchant_review,omitempty"`
	LootWearer     string      `json:"loot_wearer,omitempty"`
	LootReplaces   string      `json:"loot_replaces,omitempty"`
	Attributes     string      `json:"attributes,omitempty"`
	AttributeHint  string      `json:"attribute_hint,omitempty"`
	CombatEffect   string      `json:"combat_effect,omitempty"`
	Modifiers      string      `json:"modifiers,omitempty"`
	Change         *gearChange `json:"change,omitempty"`
	OwnerName      string      `json:"owner_name,omitempty"`
	SetSummary     string      `json:"set_summary,omitempty"`
	UpgradeHint    string      `json:"upgrade_hint,omitempty"`
	UpgradeBlocked string      `json:"upgrade_blocked,omitempty"`
	SocketHint     string      `json:"socket_hint,omitempty"`
	SocketBlocked  string      `json:"socket_blocked,omitempty"`
	EnchantHint    string      `json:"enchant_hint,omitempty"`
	EnchantBlocked string      `json:"enchant_blocked,omitempty"`
	SalvageHint    string      `json:"salvage_hint,omitempty"`
	SalvageBlocked string      `json:"salvage_blocked,omitempty"`
}

func (f *fieldSession) checkArtifice() error {
	e := &f.economy
	r := e.Artifice
	if r.PowerKnee < 1 || r.ArmorKnee < 1 || r.ManaKnee < 1 || len(r.Upgrades) == 0 || len(r.Stations) == 0 || f.material(r.Salvage).ID == "" {
		return fmt.Errorf("invalid equipment progression")
	}
	plans := slices.Clone(r.Upgrades)
	for _, station := range r.Stations {
		gem, enchant := r.Socket[station], r.Enchant[station]
		if (gem.Recharge > 0) == (gem.Mend > 0) || gem.Mend < 0 || gem.Recharge < 0 || (enchant.Trigger != "block" && enchant.Trigger != "dodge") {
			return fmt.Errorf("invalid trinket treatments at %s", station)
		}
		plans = append(plans, gem, enchant)
		if e.Stations[station] == "" {
			return fmt.Errorf("invalid workstation %s", station)
		}
	}
	for _, a := range plans {
		if a.Name == "" || a.Gold < 0 || len(a.Needs) == 0 || a.Power+a.Armor+a.Mana < 1 {
			return fmt.Errorf("invalid treatment %q", a.Name)
		}
		for key, n := range a.Needs {
			if n < 1 || f.material(key).ID == "" {
				return fmt.Errorf("invalid supply %s", key)
			}
		}
	}
	for name, tiers := range e.Sets {
		prev := 0
		for _, tier := range tiers {
			if tier.Pieces <= prev || tier.Power+tier.Armor+tier.Mana < 1 {
				return fmt.Errorf("invalid set tiers for %s", name)
			}
			prev = tier.Pieces
		}
	}
	return nil
}

func (s gearStats) label() string {
	parts := []string{}
	if s.Power > 0 {
		parts = append(parts, fmt.Sprintf("+%d power", s.Power))
	}
	if s.Armor > 0 {
		parts = append(parts, fmt.Sprintf("+%d armor", s.Armor))
	}
	if s.Mana > 0 {
		parts = append(parts, fmt.Sprintf("+%d mana/s", s.Mana))
	}
	return strings.Join(parts, ", ")
}

func knownTreatment(options map[string]treatment, name string) bool {
	if name == "" {
		return true
	}
	for _, opt := range options {
		if opt.Name == name {
			return true
		}
	}
	return false
}

func (f *fieldSession) gearPlan(g fieldItem, action, station string) (treatment, string) {
	rules := f.economy.Artifice
	switch action {
	case "upgrade":
		if g.Upgrade >= len(rules.Upgrades) {
			return treatment{}, "Fully upgraded."
		}
		t := rules.Upgrades[g.Upgrade]
		if g.Upgrade == 0 {
			t = f.panCost(t, action, station)
		}
		return t, ""
	case "socket":
		if g.Gem != "" {
			return treatment{}, "Socket filled."
		}
		t := rules.Socket[station]
		if bill := f.artisanCost(t); bill.Gold != t.Gold {
			return bill, ""
		}
		return f.panCost(t, action, station), ""
	case "enchant":
		if g.Enchant != "" {
			return treatment{}, "Already enchanted."
		}
		return f.artisanCost(rules.Enchant[station]), ""
	}
	return treatment{}, "Unknown improvement."
}

func (f *fieldSession) quote(g fieldItem, action, station string, combat bool) (string, string) {
	t, blocked := f.gearPlan(g, action, station)
	if blocked != "" {
		return blocked, blocked
	}
	// At a distance, compare both permanent choices. At a workstation, show
	// the exact bill and the alternative place before the player confirms.
	fallback := ""
	if action != "upgrade" {
		var alternatives []string
		for _, location := range f.economy.Artifice.Stations {
			if location == station {
				continue
			}
			other, _ := f.gearPlan(g, action, location)
			alternatives = append(alternatives, fmt.Sprintf("%s · %s (%s)", f.economy.Stations[location], other.Name, other.quoteLabel(g)))
		}
		fallback = "\nOr at " + strings.Join(alternatives, "\nOr at ")
		if t.Name == "" {
			return strings.Join(alternatives, "\n"), "Visit the workbench or forge."
		}
	}
	needs := make([]string, 0, len(t.Needs))
	for id, n := range t.Needs {
		needs = append(needs, fmt.Sprintf("%d %s", n, f.material(id).Name))
		if f.count(id) < n {
			blocked = "Gather more supplies."
		}
	}
	slices.Sort(needs)
	if f.Gold < t.Gold {
		blocked = "Not enough gold."
	}
	if !slices.Contains(f.economy.Artifice.Stations, station) {
		blocked = "Visit the workbench or forge."
	}
	if action != "upgrade" && !f.hasProfession(f.economy.Artificer) {
		blocked = "Learn " + f.economy.Artificer + " in Crafting › Trades."
	}
	if combat {
		blocked = "Leave combat first."
	}
	return fmt.Sprintf("%s · %s · %dg, %s", t.Name, t.quoteLabel(g), t.Gold, strings.Join(needs, ", ")) + fallback, blocked
}

func (f *fieldSession) salvage(g fieldItem, combat bool) (int, string) {
	if g.Locked {
		return 0, "Unlock this piece before salvaging."
	}
	if g.PackID != "" {
		return 0, "Return this piece to the company first."
	}
	if g.Equipped || g.OwnerID != "" {
		return 0, "Remove from the hero first."
	}
	if combat {
		return 0, "Leave combat first."
	}
	return 1 + max(0, slices.Index(f.economy.Rarities, g.Rarity))/2 + f.kitBonus("salvage"), ""
}

// Bills depend on treatment state and the current snapshot's station,
// wallet and profession. Never reuse them after a purchase or a move.
type treatmentState struct {
	upgrade                  int
	socket, enchant, trinket bool
}
type gearBills map[treatmentState]GearDetails

func (f *fieldSession) describeStats(info *GearDetails, g fieldItem, counts map[string]int) {
	info.Modifiers = f.modifiers(g)
	info.Attributes, info.AttributeHint = g.attributeInfo()
	if g.Slot == "charm" {
		info.CombatEffect = f.trinketDetail(g)
	} else if g.ID == mintWeaponID {
		info.CombatEffect = f.secondToll.mint.Order.Grip.effect(f.Marks[mintGrip])
	}
	if g.PackID != "" {
		info.OwnerName = f.hero(g.PackID).Name
	}
	if g.OwnerID != "" {
		info.OwnerName = f.hero(g.OwnerID).Name
	}
	if g.SetName != "" {
		active := counts[g.SetName]
		if g.OwnerID != "" && !g.Equipped {
			active = 0
		}
		parts := []string{fmt.Sprintf("%d worn", active)}
		for _, tier := range f.economy.Sets[g.SetName] {
			parts = append(parts, fmt.Sprintf("%dpc %s", tier.Pieces, tier.label()))
		}
		info.SetSummary = strings.Join(parts, " · ")
	}
}

func (f *fieldSession) describeGear(g fieldItem, v *fieldFrame, counts map[string]int, bills gearBills) *GearDetails {
	key := treatmentState{g.Upgrade, g.Gem != "", g.Enchant != "", g.Slot == "charm"}
	info, found := bills[key]
	if !found {
		info.UpgradeHint, info.UpgradeBlocked = f.quote(g, "upgrade", v.Station, v.Combat)
		info.SocketHint, info.SocketBlocked = f.quote(g, "socket", v.Station, v.Combat)
		info.EnchantHint, info.EnchantBlocked = f.quote(g, "enchant", v.Station, v.Combat)
		review := func(action, blocked string, hint *string) string {
			if blocked != "" {
				return ""
			}
			plan, _ := f.gearPlan(g, action, v.Station)
			token, warning := f.supplyRisk("", plan.Needs)
			if warning != "" {
				*hint += "\n\nQuest supplies\n" + warning
			}
			return token
		}
		info.UpgradeReview = review("upgrade", info.UpgradeBlocked, &info.UpgradeHint)
		info.SocketReview = review("socket", info.SocketBlocked, &info.SocketHint)
		info.EnchantReview = review("enchant", info.EnchantBlocked, &info.EnchantHint)
		bills[key] = info
	}
	f.describeStats(&info, g, counts)
	n, reason := f.salvage(g, v.Combat)
	info.SalvageBlocked = reason
	info.SalvageHint = fmt.Sprintf("Destroy for %d %s", n, f.material(f.economy.Artifice.Salvage).Name)
	if reason != "" {
		info.SalvageHint = reason
	} else if warning := f.oneTimeReward(g); warning != "" {
		info.SalvageHint += "\n" + warning
	}
	return &info
}

func (f *fieldSession) improve(action, id, station string) {
	id, receipt, reviewing := strings.Cut(id, ":review:")
	if reviewing {
		receipt = ":review:" + receipt
	}
	id, expected, quoted := strings.Cut(id, ":")
	for i, g := range f.Equipment {
		if g.ID != id {
			continue
		}
		token := station
		switch action {
		case "upgrade":
			token = strconv.Itoa(g.Upgrade)
		case "salvage":
			token = g.disposalKey()
		}
		if quoted && expected != token || reviewing && (!quoted || action == "salvage") {
			f.Progress.Message = "Gear changed. Review the current cost."
			return
		}
		if action == "salvage" {
			n, reason := f.salvage(g, false)
			if reason != "" {
				f.Progress.Message = reason
				return
			}
			mat := f.economy.Artifice.Salvage
			f.Equipment = slices.Delete(f.Equipment, i, i+1)
			f.dirty = true
			f.give(mat, n)
			f.Progress.Message = fmt.Sprintf("Salvaged %s · +%d %s", g.Name, n, f.material(mat).Name)
			return
		}
		if _, blocked := f.quote(g, action, station, false); blocked != "" {
			f.Progress.Message = blocked
			return
		}
		t, _ := f.gearPlan(g, action, station)
		review, _ := f.supplyRisk("", t.Needs)
		if receipt != review {
			f.Progress.Message = "Review quest supplies before improving gear."
			return
		}
		for key, n := range t.Needs {
			f.take(key, n)
		}
		f.Gold -= t.Gold
		switch action {
		case "upgrade":
			g.Upgrade++
		case "socket":
			g.Gem = t.Name
		case "enchant":
			g.Enchant = t.Name
		}
		if action != "upgrade" {
			f.practice(f.economy.Artificer, 2)
		}
		g.Power += t.Power
		g.Armor += t.Armor
		g.Mana += t.Mana
		f.Equipment[i] = g
		if action == "upgrade" {
			f.tradeEvent("craft")
		} else {
			f.craftEvent(f.economy.Artificer)
		}
		f.Progress.Message = fmt.Sprintf("%s · %s · %s", g.Name, t.Name, t.label())
		f.dirty = true
		return
	}
}

// Equipment scales across fifteen independent slots. Above each budget,
// require progressively more rating per point instead of trivializing patrols.
func gearRating(raw, knee int) int {
	if raw <= knee {
		return raw
	}
	result := knee
	for step := 2; raw-knee >= step; step++ {
		result++
		raw -= step
	}
	return result
}
func (f *fieldSession) gearBonus(hero string) gearStats {
	return f.loadoutBonus(f.gearLoadout(hero))
}
func (f *fieldSession) gearLoadout(hero string) gearLoadout {
	var kit gearLoadout
	for _, g := range f.Equipment {
		if g.Equipped && g.OwnerID == hero {
			kit.add(g)
		}
	}
	return kit
}
func (f *fieldSession) loadoutBonus(kit gearLoadout) gearStats {
	out := f.ratedGear(kit.raw)
	for name, count := range kit.counts {
		for _, tier := range f.economy.Sets[name] {
			if count >= tier.Pieces {
				out.Power += tier.Power
				out.Armor += tier.Armor
				out.Mana += tier.Mana
			}
		}
	}
	return out
}
