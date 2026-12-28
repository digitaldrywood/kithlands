package main

import (
	"fmt"
	"slices"
	"strings"
)

type charterQuote struct {
	Gear           guildLot `json:"gear"`
	Freight        guildLot `json:"freight"`
	Gold, GearGold int      `json:"-"`
}

func (f *fieldSession) checkCharters() error {
	x := &f.economy.Exchange
	if x.FreightPremium < 1 || x.FreightPremium > 10 {
		return fmt.Errorf("invalid charter freight premium")
	}
	seen := map[string]bool{}
	for _, q := range x.Orders {
		if q.Level < x.MasterLevel {
			if q.Slot != "" {
				return fmt.Errorf("unexpected slot on order %s", q.ID)
			}
			continue
		}
		if q.Gold <= gearPrice(len(f.economy.Rarities)-3, 60) || seen[q.Profession] || !slices.ContainsFunc(f.economy.GearSlots, func(g gearSlot) bool { return g.ID == q.Slot }) || q.Cost != 0 || len(q.Needs) != 2 {
			return fmt.Errorf("invalid master charter %s", q.ID)
		}
		main := false
		for k := range q.Needs {
			export := x.exports[k]
			if export.Needs[k] != 2 {
				return fmt.Errorf("unpriced charter freight %s", k)
			}
			main = main || export.Profession == q.Profession
		}
		if !main {
			return fmt.Errorf("missing primary cargo %s", q.ID)
		}
		seen[q.Profession] = true
	}
	if len(seen) != len(f.economy.Professions) {
		return fmt.Errorf("missing professional charter")
	}
	return nil
}

func (f *fieldSession) commissionQuality() int {
	return min(f.economy.craftTierAt(f.activeLevel()).peak, len(f.economy.Rarities)-3)
}

func (f *fieldSession) offerCharter(q commission, card *orderCard) {
	x := &f.economy.Exchange
	twice := 0
	var supplies []string
	for key, count := range q.Needs {
		value, _ := f.delivery(x.exports[key])
		twice += value * count
		supplies = append(supplies, fmt.Sprintf("%d %s", count, f.material(key).Name))
	}
	owner := f.Lineup[f.Leader]
	h := f.hero(owner)
	piece := f.fittedFor(f.classPiece(h, q.Slot), h)
	base, seals := f.delivery(q)
	cash := max(base, (twice*(100+x.FreightPremium)+199)/200)
	quality := f.commissionQuality()
	gold := cash - gearPrice(quality, f.activeLevel()) - 1
	token := fmt.Sprintf("order:charter:%s:%s:%s:%d:%d:%d:%d:%d", q.ID, owner, piece.ID, gold, cash, seals, f.activeLevel(), f.Serial)
	gear := fmt.Sprintf("%dg + %s · %s for %s", gold, f.economy.Rarities[quality], piece.Name, h.Name)
	freight := fmt.Sprintf("%dg · no equipment", cash)
	card.Reward = fmt.Sprintf("%s\n%s\nEither pays %d seals.", gear, freight, seals)
	slices.Sort(supplies)
	detail := fmt.Sprintf("\n\nUse %s.\nBoth choices return in %ds.", strings.Join(supplies, " and "), q.Interval)
	pack, destination := f.commissionDestination(owner, piece)
	card.Charter = &charterQuote{
		Gold:     cash,
		GearGold: gold,
		Gear:     guildLot{Command: token + ":" + pack + ":gear", Label: "Gear", Detail: fmt.Sprintf("%s\n%d seals · Lv %d · Random affix\nStored in %s.", gear, seals, f.activeLevel(), destination) + detail},
		Freight:  guildLot{Command: token + ":cash", Label: "Freight", Detail: fmt.Sprintf("%s\n%d seals · %dg more than the equipment offer.", freight, seals, cash-gold) + detail},
	}
}
