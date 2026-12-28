package main

import (
	"fmt"
	"slices"
)

// Licenses and mastery are permanent. Existing shifts retain their original
// deadline. A completed pair shortens the next shift and raises export value.
type yardTerms struct{ TimePercent, BonusPercent int }
type patronRules struct {
	Gold, Seals int
	Slots       []string
}

func (f *fieldSession) yardTerms(y guildYard) yardTerms {
	w := &f.economy.Exchange.Works
	switch n := f.yardPairs(y); {
	case n >= w.MasterPairs:
		return w.Master
	case n >= w.LicensePairs:
		return w.Licensed
	default:
		return yardTerms{TimePercent: 100}
	}
}
func (f *fieldSession) shiftTime(y guildYard) int {
	return (y.Interval*f.yardTerms(y).TimePercent + 99) / 100
}
func (f *fieldSession) checkPatron() error {
	w := &f.economy.Exchange.Works
	if w.Master.TimePercent < 1 || w.Licensed.TimePercent > 100 || w.Master.TimePercent > w.Licensed.TimePercent || w.Licensed.BonusPercent < 0 || w.Master.BonusPercent < w.Licensed.BonusPercent || w.Master.BonusPercent > 100 {
		return fmt.Errorf("invalid cooperative terms")
	}
	slots := map[string]bool{}
	for _, y := range w.Yards {
		if y.Patron.Gold <= gearPrice(len(f.economy.Rarities)-3, 60) || y.Patron.Seals < 1 || len(y.Patron.Slots) == 0 {
			return fmt.Errorf("invalid patron costs at %s", y.Merchant)
		}
		for _, slot := range y.Patron.Slots {
			if slots[slot] || !slices.ContainsFunc(f.economy.GearSlots, func(g gearSlot) bool { return g.ID == slot }) {
				return fmt.Errorf("invalid patron slot %s", slot)
			}
			slots[slot] = true
		}
	}
	if len(slots) != len(f.economy.GearSlots) {
		return fmt.Errorf("missing patron slot")
	}
	return nil
}
func (f *fieldSession) patronCard(y guildYard, slot string, combat bool) orderCard {
	owner := f.Lineup[f.Leader]
	hero := f.hero(owner)
	item := f.fittedFor(f.classPiece(hero, slot), hero)
	label := ""
	for _, s := range f.economy.GearSlots {
		if s.ID == slot {
			label = s.Name
		}
	}
	a, b := y.Process.Output, y.Process.Extra
	price := y.Patron
	// Bind the reviewed purchase to the career, not just the slot. Any intervening
	// equipment roll invalidates it, including receipt of this same commission.
	card := orderCard{
		ID: "patron:" + y.Merchant + ":" + slot, PatronSlot: slot,
		Icon: item.Icon, Name: label + " · " + item.Name,
		Description: fmt.Sprintf("%s · %s\nFor %s. Switch leader to refit.\n%d/%d gold · %d/%d guild seals\n%d/1 %s · %d/1 %s", y.Name, hero.Title, hero.Name, f.Gold, price.Gold, f.Marks["seals"], price.Seals, f.count(a), f.material(a).Name, f.count(b), f.material(b).Name),
		Reward:      fmt.Sprintf("%s · Lv %d · Random affix", f.economy.Rarities[f.commissionQuality()], f.activeLevel()),
	}
	switch {
	case combat:
		card.Progress = "Leave combat"
	case f.yardPairs(y) < f.economy.Exchange.Works.MasterPairs:
		card.Progress = "Master this cooperative"
	case f.Gold < price.Gold || f.Marks["seals"] < price.Seals:
		card.Progress = "Need gold or seals"
	case f.count(a) < 1 || f.count(b) < 1:
		card.Progress = "Produce materials"
	default:
		card.Progress = "Review commission"
		card.Ready = true
		cmd := fmt.Sprintf("order:%s:%s:%s:%d:%d:%d:%d:%d", card.ID, owner, item.ID, f.Serial, f.Gold, f.Marks["seals"], f.count(a), f.count(b))
		pack, destination := f.commissionDestination(owner, item)
		detail := fmt.Sprintf("Spend %d gold and %d guild seals.\nUse 1 × %s and 1 × %s.\n\n%s\nDelivered to %s.", price.Gold, price.Seals, f.material(a).Name, f.material(b).Name, card.Reward, destination)
		card.Lot = &guildLot{Command: fmt.Sprintf("%s:%d:%s", cmd, f.activeLevel(), pack), Label: "Commission", Detail: detail}
	}
	return card
}
func (f *fieldSession) patronPurchase(id, merchant string) {
	for _, y := range f.economy.Exchange.Works.Yards {
		if y.Merchant != merchant || f.yardPairs(y) < f.economy.Exchange.Works.MasterPairs {
			continue
		}
		for _, slot := range y.Patron.Slots {
			card := f.patronCard(y, slot, false)
			if !card.Ready || card.Lot.Command != "order:"+id {
				continue
			}
			owner := f.Lineup[f.Leader]
			piece := f.classPiece(f.hero(owner), slot)
			f.take(y.Process.Output, 1)
			f.take(y.Process.Extra, 1)
			f.Gold -= y.Patron.Gold
			f.questItem("seals", -y.Patron.Seals)
			receipt := f.deliverCommission(owner, piece)
			f.tradeEvent("trade")
			f.Progress.Message = receipt
			return
		}
	}
	f.Progress.Message = "Review the commission again at its workshop."
}
