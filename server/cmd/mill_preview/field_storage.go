package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Only loose gear takes up bag space. Worn pieces, supplies and quest items
// stay separate. Each company save owns its own vault and bag improvements.
const companyBag = "company"

type vaultSite struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type storageRules struct {
	VaultIDs          []string `json:"vault_sites"`
	vaultSites        []vaultSite
	Company, Personal int
	Tiers             []bagTier
	Filters           []packFilter
}

type packFilterChoice struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type packFilter struct {
	packFilterChoice
	Slots []string `json:"slots"`
}

type bagTier struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Extra      int            `json:"extra"`
	Price      int            `json:"price"`
	Profession string         `json:"profession"`
	Level      int            `json:"level"`
	Station    string         `json:"station"`
	Needs      map[string]int `json:"needs"`
}
type bagOffer struct {
	bagTier
	Capacity    int    `json:"capacity"`
	StationName string `json:"station_name"`
	Ingredients string `json:"ingredients"`
	CanBuy      bool   `json:"can_buy"`
	CanMake     bool   `json:"can_make"`
	BuyHint     string `json:"buy_hint"`
	CraftHint   string `json:"craft_hint"`
	Review      string `json:"review,omitempty"`
	Warning     string `json:"warning,omitempty"`
}
type bagStatus struct {
	Filter   string    `json:"filter,omitempty"`
	Used     int       `json:"used"`
	Capacity int       `json:"capacity"`
	Tier     int       `json:"tier"`
	Next     *bagOffer `json:"next,omitempty"`
}
type storageView struct {
	VaultSites []vaultSite          `json:"vault_sites"`
	Mailbox    bool                 `json:"mailbox"`
	Mail       map[string][]string  `json:"mail,omitempty"`
	Shelves    map[string]string    `json:"shelves,omitempty"`
	Filters    []packFilterChoice   `json:"filters,omitempty"`
	BagOrder   string               `json:"bag_order"`
	RouteLoot  bool                 `json:"route_loot"`
	Fitting    string               `json:"fitting,omitempty"`
	Accessible bool                 `json:"accessible"`
	Count      int                  `json:"count"`
	Vault      []fieldItem          `json:"vault,omitempty"`
	Packs      map[string]bagStatus `json:"packs"`
}

func (f *fieldSession) readStorage(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_storage.json"))
	if err != nil {
		return err
	}
	rules := &f.economy.Storage
	if err = json.Unmarshal(data, rules); err != nil {
		return err
	}
	if rules.Company < 1 || rules.Personal < 1 || len(rules.Tiers) == 0 || f.hero(companyBag).ID != "" {
		return fmt.Errorf("invalid bag capacities")
	}
	seen := map[string]bool{}
	if len(rules.VaultIDs) == 0 {
		return fmt.Errorf("no kingdom vault sites")
	}
	for _, id := range rules.VaultIDs {
		site := f.place(id)
		if site.Kind != "rest" || seen[id] {
			return fmt.Errorf("invalid kingdom vault site %q", id)
		}
		rules.vaultSites = append(rules.vaultSites, vaultSite{id, site.Name})
		seen[id] = true
	}
	clear(seen)
	previous := 0
	for _, t := range rules.Tiers {
		if t.ID == "" || strings.Contains(t.ID, ":") || seen[t.ID] || t.Name == "" || t.Extra <= previous || t.Price < 1 || t.Level < 1 || !slices.Contains(f.economy.Professions, t.Profession) || f.economy.Stations[t.Station] == "" || len(t.Needs) == 0 {
			return fmt.Errorf("invalid bag upgrade %q", t.ID)
		}
		for id, n := range t.Needs {
			if n < 1 || f.material(id).ID == "" {
				return fmt.Errorf("invalid ingredient %q for %s", id, t.ID)
			}
		}
		previous = t.Extra
		seen[t.ID] = true
	}
	return rules.validateFilters(f.economy.GearSlots)
}

func (r *storageRules) validateFilters(slots []gearSlot) error {
	seen := map[string]bool{}
	assigned := map[string]bool{}
	for _, rule := range r.Filters {
		if rule.ID == "" || strings.Contains(rule.ID, ":") || seen[rule.ID] || rule.Name == "" || rule.Description == "" {
			return fmt.Errorf("invalid pack filter %q", rule.ID)
		}
		seen[rule.ID] = true
		// Only the two catch-all modes may omit a slot list.
		if (rule.ID == "any" || rule.ID == "manual") != (len(rule.Slots) == 0) {
			return fmt.Errorf("invalid slot list for pack filter %q", rule.ID)
		}
		for _, slot := range rule.Slots {
			if assigned[slot] || !slices.ContainsFunc(slots, func(s gearSlot) bool { return s.ID == slot }) {
				return fmt.Errorf("duplicate or unknown pack filter slot %q", slot)
			}
			assigned[slot] = true
		}
	}
	if !seen["any"] || !seen["manual"] || len(assigned) != len(slots) {
		return fmt.Errorf("incomplete pack filters")
	}
	return nil
}

func (r *storageRules) filter(id string) (packFilter, bool) {
	for _, rule := range r.Filters {
		if rule.ID == id {
			return rule, true
		}
	}
	return packFilter{}, false
}

// A shelf groups the whole stack in the satchel without reserving units.
// It follows the material across harvests, even if a recipe uses the last one.
func (f *fieldSession) validShelf(id, trade string) bool {
	return trade != "" && f.material(id).ID != "" && slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
		return r.Profession == trade && r.Needs[id] > 0
	})
}

func (f *fieldSession) setShelf(args string) {
	id, trade, ok := strings.Cut(args, ":")
	if !ok || trade == f.Shelves[id] {
		return
	}
	if trade == "auto" {
		if f.Shelves[id] == "" {
			return
		}
		delete(f.Shelves, id)
	} else {
		if f.count(id) <= 0 || !f.validShelf(id, trade) {
			return
		}
		if f.Shelves == nil {
			f.Shelves = make(map[string]string)
		}
		f.Shelves[id] = trade
	}
	f.dirty = true
}

func (f *fieldSession) checkStorage() error {
	// Dropping an obsolete display preference keeps older adventures playable.
	for id, trade := range f.Shelves {
		if !f.validShelf(id, trade) {
			delete(f.Shelves, id)
			f.dirty = true
		}
	}
	for id, filter := range f.PackFilters {
		if _, ok := f.economy.Storage.filter(filter); !ok || id == "" || f.hero(id).ID == "" {
			return fmt.Errorf("invalid pack filter %q for %q", filter, id)
		}
	}
	for id, tier := range f.BagTiers {
		if (id != companyBag && (id == "" || f.hero(id).ID == "")) || tier < 0 || tier > len(f.economy.Storage.Tiers) {
			return fmt.Errorf("invalid bag for %q", id)
		}
	}
	for _, g := range f.Vault {
		if g.OwnerID != "" || g.Equipped || g.PackID != "" {
			return fmt.Errorf("vault piece %q already worn or packed", g.ID)
		}
	}
	// Never trim old saves or force overflow into a different owner on load.
	return nil
}

func (f *fieldSession) bagLimit(id string, tier int) int {
	r := f.economy.Storage
	base := r.Personal
	if id == companyBag {
		base = r.Company
		if d := f.secondToll.shoals.breach; d != nil && f.Marks[breachFate] == 1 && f.done(breachQuest) {
			base += d.Spaces
		}
	}
	if tier > 0 {
		base += r.Tiers[tier-1].Extra
	}
	return base + f.weaverSpace(id) + f.saddleSpace(id)
}

func bagOwner(g fieldItem) string {
	if g.Equipped || g.OwnerID != "" {
		return ""
	}
	if g.PackID != "" {
		return g.PackID
	}
	return companyBag
}

func (f *fieldSession) bagFull(id string) bool { return f.freeSpaces(id) <= 0 }

func (f *fieldSession) freeSpaces(id string) int {
	available := f.bagLimit(id, f.BagTiers[id])
	for _, g := range f.Equipment {
		if bagOwner(g) == id {
			available--
		}
	}
	return available
}

func (f *fieldSession) roomFor(id string) bool {
	if !f.bagFull(id) {
		return true
	}
	f.Progress.Message = "Bag full. Store a spare at a kingdom vault or expand this bag."
	return false
}

func (f *fieldSession) nearVault() bool {
	for _, id := range f.economy.Storage.VaultIDs {
		if f.near(f.place(id)) {
			return true
		}
	}
	return false
}

func (f *fieldSession) mailboxOpen(vendor bool) bool {
	return (vendor || f.postMailbox()) && f.Casting.Remaining <= 0 && f.Contract == nil
}

func (f *fieldSession) storageFrame(v *fieldFrame, camp bool) {
	packs := make(map[string]bagStatus, len(f.heroes)+1)
	add := func(id string) {
		tier := f.BagTiers[id]
		bag := bagStatus{Capacity: f.bagLimit(id, tier), Tier: tier}
		if id != companyBag {
			bag.Filter = f.packFilter(id)
		}
		packs[id] = bag
	}
	add(companyBag)
	for _, h := range f.heroes {
		if f.canManageBag(h.ID) {
			add(h.ID)
		}
	}
	for _, g := range f.Equipment {
		key := bagOwner(g)
		if p, ok := packs[key]; ok {
			p.Used++
			packs[key] = p
		}
	}
	v.Storage = &storageView{
		Shelves: maps.Clone(f.Shelves), BagOrder: f.BagOrder, RouteLoot: f.RouteLoot,
		VaultSites: f.economy.Storage.vaultSites,
		Mailbox:    !v.Combat && f.mailboxOpen(v.Vendor),
		Accessible: camp && !v.Combat && f.nearVault(), Count: len(f.Vault), Packs: packs,
	}
}

func (f *fieldSession) canManageBag(id string) bool {
	return id == companyBag || id != "" && (slices.Contains(f.Lineup[:f.Progress.Size], id) || f.unlocked(id)) && f.hero(id).ID != ""
}

// Ship the potentially large vault and quotes only while inspecting equipment.
func (f *fieldSession) storageFitting(v *fieldFrame, id string) {
	if v.Storage == nil || id == "" || !f.canManageBag(id) {
		return
	}
	v.Storage.Fitting = id
	for _, rule := range f.economy.Storage.Filters {
		v.Storage.Filters = append(v.Storage.Filters, rule.packFilterChoice)
	}
	for _, dest := range []string{companyBag, id} {
		b := v.Storage.Packs[dest]
		b.Next = f.nextBag(dest, v.Station, v.Vendor, v.Combat)
		v.Storage.Packs[dest] = b
	}
	if v.Storage.Mailbox {
		v.Storage.Mail = map[string][]string{}
		for _, piece := range f.Equipment {
			if bagOwner(piece) != companyBag {
				continue
			}
			for _, h := range f.heroes {
				bag, ok := v.Storage.Packs[h.ID]
				if ok && bag.Used < bag.Capacity && f.canReceive(h.ID, piece) {
					v.Storage.Mail[piece.ID] = append(v.Storage.Mail[piece.ID], h.ID)
				}
			}
		}
	}
	if !v.Storage.Accessible {
		return
	}
	h := f.hero(id)
	for _, g := range f.Vault {
		g.Requirement = f.proficiency(h, g)
		if g.Role == h.Role {
			g = f.fittedFor(g, h)
		}
		v.Storage.Vault = append(v.Storage.Vault, g.ratedView())
	}
}

func (f *fieldSession) nextBag(id, station string, vendor, combat bool) *bagOffer {
	tier := f.BagTiers[id]
	if tier >= len(f.economy.Storage.Tiers) {
		return nil
	}
	t := f.economy.Storage.Tiers[tier]
	offer := &bagOffer{bagTier: t, Capacity: f.bagLimit(id, tier+1), StationName: f.economy.Stations[t.Station]}
	if bench := f.serviceRoutes()[t.Station]; bench.Name != "" {
		offer.StationName = bench.Name
	}
	var ingredients []string
	for key, n := range t.Needs {
		ingredients = append(ingredients, fmt.Sprintf("%s %d/%d", f.material(key).Name, f.count(key), n))
	}
	slices.Sort(ingredients)
	offer.Ingredients = strings.Join(ingredients, " · ")
	switch {
	case combat || f.Casting.Remaining > 0:
		offer.BuyHint = "Finish the action first."
	case !vendor && !f.atSailOutfitter():
		offer.BuyHint = "Visit a merchant."
	case f.Gold < t.Price:
		offer.BuyHint = fmt.Sprintf("Need %d more gold.", t.Price-f.Gold)
	default:
		offer.CanBuy = true
	}
	switch {
	case combat || f.Casting.Remaining > 0:
		offer.CraftHint = "Finish the action first."
	case !f.hasProfession(t.Profession):
		offer.CraftHint = "Learn " + t.Profession + " first."
	case f.tradeLevel(t.Profession) < t.Level:
		offer.CraftHint = fmt.Sprintf("Reach %s level %d.", t.Profession, t.Level)
	case station != t.Station:
		offer.CraftHint = "Visit " + offer.StationName + "."
	case !f.stocked(fieldRecipe{Needs: t.Needs}):
		offer.CraftHint = "Gather the missing materials."
	default:
		offer.CanMake = true
		offer.Review, offer.Warning = f.supplyRisk("", t.Needs)
	}
	return offer
}

func (f *fieldSession) extendBag(args, station string, vendor bool) {
	verb, rest, _ := strings.Cut(args, ":")
	id, expected, ok := strings.Cut(rest, ":")
	if !ok || !f.canManageBag(id) {
		return
	}
	// A stale or replayed quote cannot silently purchase the following tier.
	offer := f.nextBag(id, station, vendor, false)
	if offer == nil {
		return
	}
	if verb == "craft" && expected != offer.ID+offer.Review {
		f.Progress.Message = "Supplies changed. Review the bag upgrade again."
		if expected == offer.ID && offer.Warning != "" {
			f.Progress.Message = offer.Warning
		}
		return
	}
	if verb == "buy" && expected != offer.ID {
		return
	}
	switch verb {
	case "buy":
		if !offer.CanBuy {
			f.Progress.Message = offer.BuyHint
			return
		}
		f.Gold -= offer.Price
		f.tradeEvent("trade")
	case "craft":
		if !offer.CanMake {
			f.Progress.Message = offer.CraftHint
			return
		}
		for key, n := range offer.Needs {
			f.take(key, n)
		}
		f.practice(offer.Profession, 1)
		f.craftEvent(offer.Profession)
	default:
		return
	}
	if f.BagTiers == nil {
		f.BagTiers = map[string]int{}
	}
	f.BagTiers[id]++
	f.Progress.Message = fmt.Sprintf("%s fitted. Bag now holds %d pieces.", offer.Name, offer.Capacity)
	f.dirty = true
}

func (f *fieldSession) moveVault(args string) {
	if !f.canSwap() || !f.nearVault() {
		f.Progress.Message = "Visit a kingdom vault. Check Bags for locations."
		return
	}
	verb, rest, ok := strings.Cut(args, ":")
	if !ok {
		return
	}
	item, dest, hasDest := strings.Cut(rest, ":")
	switch verb {
	case "deposit":
		for i, g := range f.Equipment {
			if g.ID != item {
				continue
			}
			owner := bagOwner(g)
			if owner == "" || !f.canManageBag(owner) || hasDest && owner != dest {
				return
			}
			f.Vault = append(f.Vault, g)
			f.Vault[len(f.Vault)-1].PackID = ""
			f.Equipment = slices.Delete(f.Equipment, i, i+1)
			f.Progress.Message = "Stored " + f.fitted(g).Name + " in the company vault."
			f.dirty = true
			return
		}
	case "withdraw":
		if !hasDest {
			dest = companyBag
		}
		if !f.canManageBag(dest) {
			return
		}
		for i, g := range f.Vault {
			if g.ID != item {
				continue
			}
			if !f.roomFor(dest) {
				return
			}
			if dest != companyBag {
				if why := f.proficiency(f.hero(dest), g); why != "" {
					f.Progress.Message = why
					return
				}
				g.PackID = dest
			}
			f.Equipment = append(f.Equipment, g)
			f.Vault = slices.Delete(f.Vault, i, i+1)
			f.Progress.Message = "Withdrew " + f.fitted(g).Name + " from the vault."
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) packFilter(id string) string {
	if filter := f.PackFilters[id]; filter != "" {
		return filter
	}
	return "any"
}

func (f *fieldSession) setPackFilter(args string) {
	id, filter, ok := strings.Cut(args, ":")
	if !ok || id == companyBag || !f.canManageBag(id) {
		return
	}
	rule, ok := f.economy.Storage.filter(filter)
	if !ok {
		return
	}
	if f.packFilter(id) != filter {
		if filter == "any" {
			delete(f.PackFilters, id)
		} else {
			if f.PackFilters == nil {
				f.PackFilters = make(map[string]string)
			}
			f.PackFilters[id] = filter
		}
		f.dirty = true
	}
	f.Progress.Message = f.hero(id).Name + "’s pack · " + rule.Name
}

// Keep packed kit swaps usable. Automatic placement never duplicates a
// slot, takes worn gear off a hero or silently rearranges an existing pack.
func (f *fieldSession) spareFits(id string, g fieldItem) bool {
	if filter := f.packFilter(id); filter != "any" {
		rule, ok := f.economy.Storage.filter(filter)
		if !ok || !slices.Contains(rule.Slots, g.Slot) {
			return false
		}
	}
	return f.hasSpareSlot(id, g)
}

func (f *fieldSession) hasSpareSlot(id string, g fieldItem) bool {
	return f.proficiency(f.hero(id), g) == "" && !f.bagFull(id) && !slices.ContainsFunc(f.Equipment, func(other fieldItem) bool {
		return other.PackID == id && other.Slot == g.Slot
	})
}

func (f *fieldSession) commissionDestination(owner string, piece fieldItem) (pack, label string) {
	// Quotes use templates. Apply the same minimum as the eventual roll.
	piece.Minimum = f.wearTier(f.activeLevel()).Minimum
	if f.spareFits(owner, piece) {
		return owner, f.hero(owner).Name + "’s pack"
	}
	return "", "the company bag (locked)"
}

func (f *fieldSession) deliverCommission(owner string, piece fieldItem) string {
	pack, destination := f.commissionDestination(owner, piece)
	name := f.awardHeroPrize(owner, piece.ID, f.commissionQuality())
	g := &f.Equipment[len(f.Equipment)-1]
	g.PackID = pack
	g.Locked = pack == ""
	return name + " stored in " + destination + "."
}

func (f *fieldSession) sparePack(g fieldItem) string {
	if bagOwner(g) != companyBag || g.Locked {
		return ""
	}
	return f.firstSpare(f.Lineup[:f.Progress.Size], g)
}

func (f *fieldSession) firstSpare(order []string, g fieldItem) string {
	for _, id := range order {
		if f.spareFits(id, g) {
			return id
		}
	}
	return ""
}

// Only an explicit Auto-pack at camp may send a spare to the bench.
// Try dedicated packs first, breaking ties by party then roster order.
// A reserve's default pack stays private until given a category.
func (f *fieldSession) packingOrder() []string {
	active := f.Lineup[:f.Progress.Size]
	if !f.canSwap() || len(f.PackFilters) == 0 {
		return active
	}
	var order, general []string
	for _, id := range active {
		if f.packFilter(id) == "any" {
			general = append(general, id)
		} else {
			order = append(order, id)
		}
	}
	for _, h := range f.heroes {
		if f.packFilter(h.ID) != "any" && f.unlocked(h.ID) && !slices.Contains(active, h.ID) {
			order = append(order, h.ID)
		}
	}
	return append(order, general...)
}

func (f *fieldSession) smartPack() {
	// Rank indexes, not the canonical slice. Existing kit and sale quotes keep
	// their ordering. A newly unlocked spot always goes to the best fit first.
	var indexes []int
	for i, g := range f.Equipment {
		if bagOwner(g) == companyBag && !g.Locked {
			indexes = append(indexes, i)
		}
	}
	slices.SortStableFunc(indexes, func(a, b int) int {
		x, y := f.Equipment[a], f.Equipment[b]
		if x.Level != y.Level {
			return y.Level - x.Level
		}
		return y.Value - x.Value
	})
	plan := f.planPacks(indexes)
	moved := len(plan)
	var recipient string
	for i, id := range plan {
		f.Equipment[i].PackID = id
		recipient = id
	}
	if moved == 0 {
		// Only blame a filter if there was an otherwise usable slot.
		for _, id := range f.Lineup[:f.Progress.Size] {
			if f.packFilter(id) == "any" {
				continue
			}
			for _, i := range indexes {
				if f.hasSpareSlot(id, f.Equipment[i]) {
					f.Progress.Message = f.hero(id).Name + "’s pack filter kept gear in the company bag."
					return
				}
			}
		}
		f.Progress.Message = "No open matching slots in party packs."
		return
	}
	f.dirty = true
	if moved == 1 {
		f.Progress.Message = "Packed one spare for " + f.hero(recipient).Name + ". Worn gear unchanged."
		return
	}
	f.Progress.Message = fmt.Sprintf("Packed %d spares for the party. Worn gear unchanged.", moved)
}

// Match loose pieces to free slots before changing the inventory. Prefer
// direct fits. If a piece would be left behind, try moving an earlier pick
// to another eligible pack. No path may evict a previous pick or touch gear
// that was already packed before this click.
func (f *fieldSession) planPacks(indexes []int) map[int]string {
	order := f.packingOrder()
	space := make(map[string]int)

	for _, id := range order {
		space[id] = f.freeSpaces(id)
	}
	fits := make(map[int][]string)
	for _, i := range indexes {
		for _, id := range order {
			if f.spareFits(id, f.Equipment[i]) {
				fits[i] = append(fits[i], id)
			}
		}
	}

	return matchSpares(f.Equipment, indexes, fits, space)
}

func matchSpares(gear []fieldItem, indexes []int, fits map[int][]string, space map[string]int) map[int]string {
	picks := make(map[string][]int)
	type replacement struct {
		id  string
		pos int
	}
	seen := make(map[int]bool)
	expanded := make(map[string]bool)
	var place func(int, string) bool
	place = func(i int, from string) bool {
		if seen[i] {
			return false
		}
		seen[i] = true
		var alternatives []replacement
		for _, id := range fits[i] {
			if id == from {
				continue
			}
			bag := picks[id]
			same := slices.IndexFunc(bag, func(j int) bool {
				return gear[j].Slot == gear[i].Slot
			})
			if same >= 0 {
				// Only replacing that slot can clear this conflict.
				alternatives = append(alternatives, replacement{id, same})
			} else if len(bag) < space[id] {
				picks[id] = append(bag, i)
				return true
			} else if !expanded[id] {
				// A full pack exposes all displacement choices at once.
				// Revisiting it could promise the same new slot twice.
				expanded[id] = true
				for pos := range bag {
					alternatives = append(alternatives, replacement{id, pos})
				}
			}
		}
		for _, alt := range alternatives {
			if place(picks[alt.id][alt.pos], alt.id) {
				picks[alt.id][alt.pos] = i
				return true
			}
		}
		return false
	}
	for _, i := range indexes {
		clear(seen)
		clear(expanded)
		place(i, "")
	}
	plan := make(map[int]string)
	for id, bag := range picks {
		for _, i := range bag {
			plan[i] = id
		}
	}
	return plan
}
