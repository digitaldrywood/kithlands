package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// The review token describes a specific offer, including its location,
// price, current stock and quantity. A duplicate confirmation cannot repeat
// a purchase, consume another batch or sell protected equipment.
type guildLot struct {
	Command  string `json:"command"`
	Label    string `json:"label"`
	Detail   string `json:"detail"`
	Confirm  string `json:"confirm,omitempty"`
	quantity int
	result   string
}

func (f *fieldSession) questSale(g fieldItem, vendor string, claims ingredientClaims) *guildLot {
	count := f.count(g.ID)
	need := claims.needed(g.ID)
	if count == 0 || count > need || vendor == "" {
		return nil
	}
	price := f.localBid(f.material(g.ID), vendor)
	command := fmt.Sprintf("lot:reserved:%s:%s:%d:%d:%d", g.ID, vendor, count, f.Gold, price)
	var uses []string
	for _, claim := range claims[g.ID] {
		command += fmt.Sprintf(":%s:%d", claim.id, claim.quantity)
		uses = append(uses, fmt.Sprintf("%s ×%d", claim.quest, claim.quantity))
	}
	return &guildLot{
		Command: command, Label: "Sell one " + g.Name,
		Detail: fmt.Sprintf("Needed for %s\n\nAfter sale    %d of %d needed\nGold    %d to %d", strings.Join(uses, ", "), count-1, need, f.Gold, f.Gold+price),
	}
}

func (f *fieldSession) goodsLot(g fieldItem, vendor, verb string, keep int) *guildLot {
	if vendor == "" || g.Slot != "" || g.Value <= 0 {
		return nil
	}
	count := f.count(g.ID)
	n := f.economy.Exchange.Works.LotSize
	label := "Buy"
	delta := -g.Value
	if verb == "buy" {
		n = min(n, f.Gold/g.Value)
	} else {
		n = min(n, count-keep)
		if left, _ := f.cropDemand(g.ID); left > 0 {
			n = min(n, left)
		}
		label = "Sell"
		delta = g.Value
	}
	if n < 2 {
		return nil
	}
	return &guildLot{
		quantity: n, Label: fmt.Sprintf("%s ×%d", label, n),
		Command: fmt.Sprintf("lot:%s:%s:%s:%d:%d:%d:%d", verb, g.ID, vendor, count, f.Gold, g.Value, n),
		Detail:  fmt.Sprintf("%s %d × %s at %d gold each.\n\nGold    %d to %d\nChange    %+d gold", label, n, g.Name, g.Value, f.Gold, f.Gold+delta*n, delta*n),
	}
}
func (f *fieldSession) approveBatch(r fieldRecipe, bench, command string, personal bool) bool {
	review := f.batchReview(r, bench, f.ingredientClaims(), personal)
	if review != nil && command != review.Command || review == nil && strings.Contains(command, ":review:") {
		f.Progress.Message = "Review quest supplies before crafting."
		return false
	}
	return true
}

func (f *fieldSession) batchReview(r fieldRecipe, bench string, claims ingredientClaims, personal bool) *guildLot {
	fulfilled := r.ID
	if personal {
		fulfilled = "keep:" + r.ID
	}
	atRisk := false
	for id, cost := range r.Needs {
		left := f.count(id) - cost
		for _, claim := range claims[id] {
			if claim.recipe != fulfilled {
				left -= claim.quantity
			}
		}
		if left < 0 {
			atRisk = true
			break
		}
	}
	if !atRisk {
		return nil
	}
	prefix, label := "make:", "Craft one batch"
	if personal {
		prefix, label = "make:keep:", "Craft for self"
	}
	command := fmt.Sprintf("%s%s:review:%s:%d", prefix, r.ID, bench, f.Marks["craft:"+r.ID])
	if !personal {
		if orders := f.craftOrders("craft:" + r.ID); len(orders) > 0 {
			command += ":" + orders[0].ID
			label = "Fill " + orders[0].Name
		}
	}
	var lines []string
	for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
		held := f.count(id)
		command += fmt.Sprintf(":%s:%d", id, held)
		var uses []string
		need := 0
		for _, claim := range claims[id] {
			if claim.recipe == fulfilled {
				continue
			}
			command += fmt.Sprintf(":%s:%d", claim.id, claim.quantity)
			need += claim.quantity
			uses = append(uses, claim.quest)
		}
		left := held - r.Needs[id]
		line := fmt.Sprintf("%s    %d to %d", f.material(id).Name, held, left)
		if left < need {
			line += fmt.Sprintf("\nNeed %d for %s", need, strings.Join(uses, ", "))
		}
		lines = append(lines, line)
	}
	return &guildLot{Command: command, Label: label, Detail: r.Name + " will use quest supplies.\n\n" + strings.Join(lines, "\n\n")}
}

func (f *fieldSession) recipeLot(r fieldRecipe, bench string) *guildLot {
	lot, _ := f.planRecipeLot(r, bench, f.ingredientClaims())
	return lot
}

func (f *fieldSession) planRecipeLot(r fieldRecipe, bench string, claims ingredientClaims) (*guildLot, string) {
	n := f.economy.Exchange.Works.LotSize
	var notes []string
	for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
		held := f.count(id)
		for _, claim := range claims[id] {
			if claim.recipe == r.ID {
				continue
			}
			held -= claim.quantity
			notes = append(notes, fmt.Sprintf("Keep %d %s for %s.", claim.quantity, f.material(id).Name, claim.quest))
		}
		n = min(n, held/r.Needs[id])
	}
	if len(notes) > 0 && n < 1 {
		notes = append(notes, "Crafting one batch will leave you short.")
	}
	hint := strings.Join(notes, "\n")
	m := f.material(r.Output)
	if m.ID == "" || bench == "" || n < 2 {
		return nil, hint
	}
	yield := f.cargoYield(r)
	var reservations, summary, result string
	if r.Output == "potion" {
		yield = potionsPerBatch
	}
	reserved := 0
	for _, a := range f.craftAllocations("craft:"+r.ID, n) {
		amount := a.batches * yield
		reserved += amount
		reservations += fmt.Sprintf(":%s:%d", a.order.ID, amount)
		summary += fmt.Sprintf("\n%d for %s", amount, a.order.Name)
	}
	if reserved > 0 {
		summary += fmt.Sprintf("\n%d for your bags", n*yield-reserved)
		result = fmt.Sprintf(" · %d set aside · %d for your bags", reserved, n*yield-reserved)
	}
	var parts []string
	var held []string
	for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
		need := r.Needs[id]
		held = append(held, strconv.Itoa(f.count(id)))
		parts = append(parts, fmt.Sprintf("%d × %s  (%d left)", n*need, f.material(id).Name, f.count(id)-n*need))
	}

	bonus := ""
	if _, ok := f.school.Secondary[r.Profession]; f.Studies != nil && ok {
		training := f.training(r.Profession)
		before := training.Skill
		for range n {
			_, gain := training.grade(r.Level)
			training.Skill = min(training.Cap, training.Skill+gain)
		}
		bonus = fmt.Sprintf("\n%s %d → %d", r.Profession, before, training.Skill)
		reservations += fmt.Sprintf(":%s:%d:%d", f.Lineup[f.Leader], before, training.Cap)
	}
	if p := f.economy.Projects[r.Profession]; p.Trigger == r.ID && f.completedProject(p) {
		bonus += fmt.Sprintf("\nProject bonus · %d %s", n, f.material(p.Grant).Name)
	}
	return &guildLot{
		quantity: n, Label: fmt.Sprintf("Craft ×%d", n),
		Command: fmt.Sprintf("lot:make:%s:%s:%d:%d:%d:%s", r.ID, bench, f.Marks["craft:"+r.ID], n, yield, strings.Join(held, ",")) + reservations,
		result:  result,
		Detail:  fmt.Sprintf("Make %d × %s in %d batches.%s\n\nUse from company bags\n%s", yield*n, m.Name, n, summary, strings.Join(parts, "\n")) + bonus,
	}, hint
}
func (f *fieldSession) tradeLot(id string, bench fieldSite, vendor string) {
	fields := strings.SplitN(id, ":", 3)
	if len(fields) != 3 {
		return
	}
	verb, item := fields[0], fields[1]
	f.Progress.Message = "Offer changed. Review the new total."
	if verb == "make" {
		for _, r := range f.economy.Recipes {
			if r.ID != item || !f.canMake(r, bench.Kind) {
				continue
			}
			q := f.recipeLot(r, bench.ID)
			if q == nil || q.Command != "lot:"+id {
				return
			}
			for range q.quantity {
				f.makeBatch(r, false)
			}
			f.craftEvent(r.Profession)
			f.Progress.Message = fmt.Sprintf("%s · %d batches", r.Name, q.quantity) + q.result
			return
		}
		return
	}
	if vendor == "" {
		return
	}
	g := f.material(item)
	if g.ID == "" {
		return
	}
	keep := 0
	switch verb {
	case "reserved":
		offer := f.questSale(g, vendor, f.ingredientClaims())
		if offer != nil && offer.Command == "lot:"+id && f.take(item, 1) {
			f.sold(g, vendor)
		}
		return
	case "buy":
		g.Value, _ = f.ask(f.economy.Exchange.Markets[vendor], item)
	case "sell":
		g.Value = f.localBid(g, vendor)
		keep = f.questIngredients()[item]
	default:
		return
	}
	q := f.goodsLot(g, vendor, verb, keep)
	if q == nil || q.Command != "lot:"+id {
		return
	}
	delta := q.quantity * g.Value
	if verb == "buy" {
		delta = -delta
		f.give(item, q.quantity)
	} else {
		if !f.take(item, q.quantity) {
			return
		}
		f.recordSale(item, q.quantity)
	}
	f.Gold += delta
	f.questItem(verb, q.quantity)
	f.tradeEvent("trade")
	f.Progress.Message = fmt.Sprintf("%s · %s · %+d gold", g.Name, q.Label, delta)
	if verb == "buy" {
		f.deliverFerry(vendor, item)
	}
}
