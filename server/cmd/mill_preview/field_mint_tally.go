package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	mintAssay      = mintPrefix + "assay"
	mintInkBench   = mintPrefix + "ink"
	mintTallyMade  = "mint:tally"
	mintTallyReset = "mint:turned"
	mintTallyMaker = "mint:maker:"
)

type mintTallyPlan struct {
	Name, Recipe, Slot, Story, Learn, Stock, Return, Reset, Done string
	Maker, Wearer, Full, Terms, Budget, Equip, Spent             string
	Level, Blank                                                 int
	Choices                                                      []struct{ Station, Stone, Label string }
	Triggers                                                     []string
	ink                                                          string
}

func (f *fieldSession) checkMintTally() error {
	d := &f.secondToll.mint.Tally
	b, die := f.place(mintInkBench), f.place(mintAssay)
	r, ok := f.questRecipe(questDef{Event: "craft:" + d.Recipe})
	if !ok || r.Profession != f.economy.Artificer || b.BenchAfter != "salt_wages" || b.workshopKind() != r.Station || die.Kind != "toll" || !f.inMint(b.point) || !f.inMint(die.point) || d.Level != f.secondToll.mint.Order.Level || d.Blank <= gearPrice(0, d.Level) || d.Slot != "charm" || len(d.Choices) != 2 || len(d.Triggers) != 2 || strings.Count(d.Budget, "%d") != 1 || slices.Contains([]string{d.Name, d.Story, d.Learn, d.Stock, d.Return, d.Reset, d.Done, d.Maker, d.Wearer, d.Full, d.Terms, d.Equip, d.Spent}, "") {
		return fmt.Errorf("invalid Mint tally")
	}
	for i, row := range d.Choices {
		art := f.economy.Artifice
		if row.Label == "" || d.Triggers[i] == "" || row.Station == d.Choices[1-i].Station || row.Stone == d.Choices[1-i].Stone || art.Socket[row.Station].Needs[row.Stone] != 1 || art.Enchant[row.Station].Trigger != [2]string{"block", "dodge"}[i] || f.material(row.Stone).ID == "" {
			return fmt.Errorf("invalid tally setting %d", i)
		}
	}
	d.ink = r.Output
	return nil
}

type tallyOffer struct {
	id, label, stone string
	item             fieldItem
	charge           int
	old              *fieldItem
}

func setTally(g fieldItem, seal, gem, oldSeal, oldGem treatment) fieldItem {
	g.Enchant, g.Gem = seal.Name, gem.Name
	g.Power += seal.Power + gem.Power - oldSeal.Power - oldGem.Power
	g.Armor += seal.Armor + gem.Armor - oldSeal.Armor - oldGem.Armor
	g.Mana += seal.Mana + gem.Mana - oldSeal.Mana - oldGem.Mana
	return g
}

func (f *fieldSession) mintTallyOffers() ([]tallyOffer, string) {
	d := &f.secondToll.mint.Tally
	h := f.hero(f.Lineup[f.Leader])
	if !f.done("salt_wages") || f.activeLevel() < d.Level || f.inBattle() || f.Progress.HP[f.Leader] <= 0 || !f.near(f.place(mintAssay)) {
		return nil, ""
	}
	if f.Marks[mintTallyReset] > 0 {
		return nil, d.Done
	}
	if f.Marks[mintTallyMade] != 0 && f.Marks[mintTallyMaker+h.ID] == 0 {
		return nil, d.Maker
	}
	trade := f.economy.Artificer
	if !f.hasProfession(trade) || f.tradeXP(trade) == 0 {
		return nil, d.Learn
	}
	var old *fieldItem
	var prevSeal, prevGem treatment
	var base fieldItem
	claims := f.ingredientClaims()
	if n := f.Marks[mintTallyMade]; n > 0 {
		if !f.done("shoal_master") && !f.done("coal_orr") || f.activeLevel() < f.secondToll.mint.Order.Recut.Level {
			return nil, d.Return
		}
		for i := range f.Equipment {
			g := &f.Equipment[i]
			if g.ID == fmt.Sprintf("gear-%d", n) && g.Slot == d.Slot && g.Equipped && !g.Locked && g.OwnerID == h.ID {
				old = g
				break
			}
		}
		if old == nil {
			return nil, d.Maker
		}
		prevSeal, prevGem = f.trinketPair(*old)
		base = *old
	} else {
		if f.count(d.ink) <= claims.needed(d.ink) {
			return nil, d.Learn
		}
		base = f.classPiece(h, d.Slot)
		if base.ID == "" || f.wearer(base) != h.ID {
			return nil, d.Wearer
		}
		base.Name = d.Name
		base = f.buildGear(base, fmt.Sprintf("gear-%d", f.Serial+1), 0, d.Level, itemAffix{}, false)
		if need := f.requirement(base); need != "" {
			return nil, need
		}
		if f.bagFull(companyBag) && f.sparePack(base) == "" {
			return nil, d.Full
		}
	}
	line := d.Stock
	if old != nil {
		line = d.Spent
	}
	var offers []tallyOffer
	for _, row := range d.Choices {
		gem := f.artisanCost(f.economy.Artifice.Socket[row.Station])
		for j, trigger := range d.Choices {
			seal := f.artisanCost(f.economy.Artifice.Enchant[trigger.Station])
			if gem.Name == prevGem.Name && seal.Name == prevSeal.Name {
				continue
			}
			charge := gem.Gold + seal.Gold
			if old == nil {
				charge += d.Blank
			}
			if f.count(row.Stone) <= claims.needed(row.Stone) {
				continue
			}
			item := setTally(base, seal, gem, prevSeal, prevGem)
			key := fmt.Sprintf("tally:%s:%s:%s:%s:%d:%s:%s", h.ID, h.ClassID, base.ID, base.disposalKey(), charge, gem.Name, seal.Name)
			label := fmt.Sprintf("%s · %s · %dg", d.Triggers[j], row.Label, charge)
			offers = append(offers, tallyOffer{id: key, label: label, item: item, stone: row.Stone, charge: charge, old: old})
		}
	}
	return offers, line
}

func (f *fieldSession) mintTallyCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint.Tally
	offers, line := f.mintTallyOffers()
	if line == "" {
		return nil
	}
	c.Clue = d.Story + " " + line
	if len(offers) != 0 {
		h := f.hero(f.Lineup[f.Leader])
		kit := f.rewardLoadout(h)
		if offers[0].old == nil {
			c.Clue = d.Terms + " " + d.Return
		} else {
			c.Clue = d.Reset
		}
		c.Question = fmt.Sprintf("%s · %dg", h.Name, f.Gold)
		need := 0
		for _, o := range offers {
			if f.Gold < o.charge {
				if need == 0 || need > o.charge {
					need = o.charge
				}
				continue
			}
			add(o.id, o.label)
			c.Replies[len(c.Replies)-1].Preview = f.material(o.stone).Name + " · " + rewardComparison(f.comparison(o.item, &kit))
		}
		if need > 0 {
			c.Clue += " " + fmt.Sprintf(d.Budget, need)
		}
	}
	add("leave", f.secondToll.mint.Leave)
	return c
}

func (f *fieldSession) mintTallyReply(verb string) {
	d := &f.secondToll.mint.Tally
	offers, _ := f.mintTallyOffers()
	for _, o := range offers {
		if o.id != verb || f.Gold < o.charge {
			continue
		}
		f.Gold -= o.charge
		f.take(o.stone, 1)
		if o.old == nil {
			f.take(d.ink, 1)
			f.Serial++
			f.storeGear(o.item)
			f.questItem(mintTallyMade, f.Serial)
			f.questItem(mintTallyMaker+f.Lineup[f.Leader], 1)
			f.Progress.Message = d.Name + " · " + d.Equip + " · " + f.charmEffect(o.item)
		} else {
			*o.old = o.item
			f.questItem(mintTallyReset, 1)
			f.Progress.Message = d.Name + " · " + f.charmEffect(o.item)
		}
		f.practice(f.economy.Artificer, 2)
		f.craftEvent(f.economy.Artificer).GearID = o.item.ID
		return
	}
}
