package main

import (
	"fmt"
	"slices"
)

const (
	shoalBooth  = shoalPrefix + "booth"
	shoalForge  = shoalPrefix + "crank"
	amberTaken  = "shoal:amber"
	amberRetry  = "shoal:pin"
	clampsTaken = "shoal:clamps"
	liningTaken = "shoal:lining"
)

type forgeStock struct {
	Item, Ore, Alternative, Ask, Compare, Buy, Receipt string
	Price                                              int
}
type shoalAnvil struct {
	Clamps struct {
		Ask, Terms, Offer, Receipt string
		Count                      int
	}
	Lining   forgeStock
	Patterns [2]pressPattern

	Trade, Material, Lead, Learn, Task, Retry, Receipt, Source string
	Practice                                                   int
	Lines, Choices                                             []string
}

func (d shoalAnvil) check(f *fieldSession) error {
	forge := f.place(shoalForge)
	if forge.BenchAfter != "shoal_chain" || forge.BenchKind != "forge" || f.place(shoalBooth).Kind != "toll" || d.Practice <= 0 || !f.knownTrade(d.Trade) || f.material(d.Material).ID == "" || slices.Contains([]string{d.Lead, d.Learn, d.Task, d.Retry, d.Receipt, d.Source}, "") {
		return fmt.Errorf("incomplete Kite Island forge")
	}
	if c := d.Clamps; c.Count != 2 || slices.Contains([]string{c.Ask, c.Terms, c.Offer, c.Receipt}, "") {
		return fmt.Errorf("invalid Kite press salvage")
	}
	for i, p := range d.Patterns {
		if err := p.check(d.Lining, i); err != nil {
			return err
		}
	}
	if err := f.checkForgeStock(d.Lining); err != nil {
		return err
	}
	for _, row := range [][]string{d.Lines, d.Choices} {
		if len(row) != 2 || row[0] == row[1] || slices.Contains(row, "") {
			return fmt.Errorf("invalid bond booth instruction")
		}
	}
	return nil
}

func (f *fieldSession) checkForgeStock(l forgeStock) error {
	item := f.material(l.Item)
	if item.ID == "" || f.material(l.Ore).ID == "" || f.material(l.Alternative).ID == "" || l.Price <= item.Value || slices.Contains([]string{l.Ask, l.Compare, l.Buy, l.Receipt}, "") {
		return fmt.Errorf("invalid forging stock %q", l.Item)
	}
	for merchant := range f.economy.Exchange.Markets {
		if l.Price <= f.localBid(item, merchant) {
			return fmt.Errorf("forging stock resale at %s", merchant)
		}
	}
	return nil
}

func (f *fieldSession) forgeChoices(l forgeStock, trade, slot string) string {
	h := f.hero(f.Lineup[f.Leader])
	piece, cloak := f.classPiece(h, slot), f.classPiece(h, "cloak")
	rank := f.tradeLevel(trade)
	var first, second string
	for _, r := range f.economy.Recipes {
		if r.Profession != trade || r.Station != "forge" || r.Needs[l.Ore] != 2 || r.Level > rank || len(r.Needs) != 2 {
			continue
		}
		switch {
		case r.Output == piece.ID && r.Needs[l.Item] == 1:
			first = piece.Name
		case r.Output == cloak.ID && r.Needs[l.Alternative] == 1:
			second = cloak.Name
		}
	}
	if first == "" || second == "" {
		return ""
	}
	return fmt.Sprintf(l.Compare, first, second, f.count(l.Ore), f.count(l.Alternative), f.count(l.Item))
}

func (f *fieldSession) liningChoices() (string, string) {
	d := &f.secondToll.shoals.Anvil
	if f.Marks[amberTaken] == 0 || f.Marks[liningTaken] != 0 {
		return "", ""
	}
	if clue := f.forgeChoices(d.Lining, d.Trade, "head"); clue != "" {
		return "pin:lining:" + f.Lineup[f.Leader], clue
	}
	return "", ""
}

func (f *fieldSession) clampOffer() string {
	d := &f.secondToll.shoals.Anvil
	if len(f.rules.Levels) < 16 || !f.done("shoal_chain") || f.Marks[amberTaken] == 0 || f.Marks[clampsTaken] != 0 || !f.hasProfession(d.Trade) || f.inBattle() || f.disputeOutcome() != nil || f.Marks[patternStep] != 0 {
		return ""
	}
	iron, amber := f.count(d.Lining.Ore), f.count(d.Material)
	if iron >= d.Clamps.Count || amber < 1 {
		return ""
	}
	if _, risk := f.supplyRisk("", map[string]int{d.Material: 1}); risk != "" {
		return ""
	}
	return fmt.Sprintf("pin:clamps:%s:%d:%d", f.Lineup[f.Leader], iron, amber)
}

func (f *fieldSession) shoalSalvageCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.shoals.Anvil
	switch {
	case f.Marks[amberTaken] != 0:
		c.Clue = d.Source
		if p := f.pressPattern(); p != nil && f.hasProfession(d.Trade) {
			if p.card(f, c, add) {
				return c
			}
		}
		offer := f.clampOffer()
		if offer != "" {
			c.Question, c.Clue = d.Clamps.Ask, d.Clamps.Terms
			add(offer, d.Clamps.Offer)
		}
		if action, clue := f.liningChoices(); action != "" {
			l := d.Lining
			if offer == "" {
				c.Question, c.Clue = l.Ask, clue
			}
			add(action, fmt.Sprintf(l.Buy, f.material(l.Item).Name, l.Price))
		}
	case !f.hasProfession(d.Trade):
		c.Clue = d.Learn
	default:
		c.Question = d.Task
		c.Clue = d.Lines[f.shoalIndex(shoalEvidence)]
		if f.Marks[amberRetry] != 0 {
			c.Question = d.Retry
		}
		for k, label := range d.Choices {
			add(fmt.Sprintf("pin:%d", k), label)
		}
		return c
	}
	add("leave", f.secondToll.shoals.Leave)
	return c
}

func (f *fieldSession) liftAmber(verb string) {
	d := &f.secondToll.shoals.Anvil
	if !f.done("shoal_chain") || !f.hasProfession(d.Trade) || !f.near(f.place(shoalBooth)) {
		return
	}
	if f.Marks[amberTaken] != 0 {
		if p := f.pressPattern(); p != nil && p.play(f, verb) {
			return
		}
		if action := f.clampOffer(); action != "" && verb == action && f.take(d.Material, 1) {
			f.questItem(clampsTaken, 1)
			f.give(d.Lining.Ore, d.Clamps.Count)
			f.Progress.Message = d.Clamps.Receipt
			f.chestReceipt(f.place(shoalBooth), f.Progress.Message)
			if next, _ := f.liningChoices(); next != "" {
				f.detourHost = shoalBooth
			}
			return
		}
		if action, _ := f.liningChoices(); action == "" || verb != action {
			return
		}
		l := d.Lining
		if f.Gold < l.Price {
			f.Progress.Message = f.secondToll.pier.Empty
			return
		}
		f.Gold -= l.Price
		f.questItem(liningTaken, 1)
		f.give(l.Item, 1)
		f.Progress.Message = fmt.Sprintf(l.Receipt, f.material(l.Item).Name, l.Price)
		f.chestReceipt(f.place(shoalBooth), f.Progress.Message)
		return
	}
	if verb != "pin:0" && verb != "pin:1" {
		return
	}
	if verb != fmt.Sprintf("pin:%d", f.shoalIndex(shoalEvidence)) {
		f.Marks[amberRetry] = 1
		f.dirty = true
		f.Progress.Message = d.Retry
		return
	}
	delete(f.Marks, amberRetry)
	f.questItem(amberTaken, 1)
	f.give(d.Material, 1)
	xp := f.practice(d.Trade, d.Practice)
	f.Progress.Message = fmt.Sprintf(d.Receipt, xp)
	if action, _ := f.liningChoices(); action != "" || f.pressPattern() != nil || f.clampOffer() != "" {
		f.detourHost = shoalBooth
	}
	f.chestReceipt(f.place(shoalBooth), f.Progress.Message)
}
