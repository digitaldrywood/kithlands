package main

import (
	"fmt"
	"slices"
)

const (
	secondCut  = "shoal:second-cut"
	sailLining = "shoal:sail-lining"
	packetCoat = 2
)

var ferryCutJobs = [...]int{5, 8, 5}

type ferryCut struct {
	Price                                             int
	Affix, Offer, Terms, Other, Lining, Benefit, Name string
}

type sailclothOrder struct {
	Counter                                                     struct{ Weapon, Grip, Later, Back, Receipt string }
	Cuts                                                        [3]ferryCut
	Name, Review, Buy, Back, Empty, Full, Poor, Receipt, Stitch string
	review                                                      string
}

func (d sailclothOrder) check(jobs []coalJob) error {
	if err := d.checkCounter(); err != nil {
		return err
	}
	if slices.Contains([]string{d.Name, d.Review, d.Buy, d.Back, d.Empty, d.Full, d.Poor, d.Receipt, d.Stitch}, "") {
		return fmt.Errorf("incomplete ferry outfitter")
	}
	for i, cut := range d.Cuts {
		q := jobs[ferryCutJobs[i]].Quest
		if i == packetCoat {
			q.Level = jobs[0].Quest.Level
			if cut.Name == "" {
				return fmt.Errorf("missing packet coat")
			}
		} else if cut.Lining == "" || cut.Benefit == "" {
			return fmt.Errorf("missing lining for %s", q.ID)
		}
		if cut.Price <= gearPrice(q.Quality, q.Level) || q.Keepsake == nil || !slices.Contains(q.Keepsake.Affixes, cut.Affix) || cut.Offer == "" || cut.Terms == "" || cut.Other == "" {
			return fmt.Errorf("invalid ferry cut for %s", q.ID)
		}
	}
	return nil
}

type ferryFitting struct {
	original                  *fieldItem
	gear                      fieldItem
	ticket, hero, worn, delta string
}

func (f *fieldSession) ferryLining(q questDef) []ferryFitting {
	receipt := f.PaidQuests[q.ID]
	id := f.Lineup[0]
	if receipt.GearID == "" || receipt.GearHeroID != id || f.Marks[loftRun] >= loftSafe {
		return nil
	}
	for i := range f.Equipment {
		original := &f.Equipment[i]
		if original.ID != receipt.GearID || !original.Equipped || original.OwnerID != id || original.Locked || original.Slot != f.secondToll.shoals.Slots[q.ID] || f.requirement(*original) != "" {
			continue
		}
		g := *original
		for g.Upgrade < len(f.economy.Artifice.Upgrades) {
			f.stampUpgrade(&g)
		}
		h := f.hero(id)
		kit := f.rewardLoadout(h)
		change := f.comparison(g, &kit)
		if max(change.Power, change.Armor, change.Mana) <= 0 {
			return nil
		}
		ticket := fmt.Sprintf("cut:line:%s:%s:%s:%s:%s:%d:%d", q.ID, id, h.ClassID, g.ID, original.disposalKey(), change.Power, change.Armor)
		return []ferryFitting{{original: original, gear: g, ticket: ticket, hero: id, delta: rewardComparison(change)}}
	}
	return nil
}

func (f *fieldSession) ferryFittings(site string) (int, []ferryFitting) {
	i := 0
	switch site {
	case shoalPrefix + "cod":
	case lightFerry:
		i = 1
	case shoalFerry:
		i = packetCoat
	default:
		return 0, nil
	}
	d := &f.secondToll.shoals
	if f.Marks[secondCut] != 0 || f.Progress.Size < 1 || len(d.Jobs) < 9 {
		return 0, nil
	}
	q := d.Jobs[ferryCutJobs[i]].Quest
	order := q.ID
	if i == packetCoat {
		if f.Progress.Size < 2 || f.done(shoalPass) || !f.shoalPermit() {
			return 0, nil
		}
		pattern := *q.Keepsake
		pattern.Name = d.Outfit.Cuts[i].Name
		q.Keepsake = &pattern
		q.Level = d.Jobs[0].Quest.Level
		order = shoalPass
	} else if !f.done(q.ID) {
		return 0, nil
	}
	dest, _ := f.shoalCrossing(site)
	if dest == "" {
		return 0, nil
	}
	if f.Progress.Size == 1 {
		return i, f.ferryLining(q)
	}
	var fits []ferryFitting
	for _, id := range f.Lineup[:f.Progress.Size] {
		if i == packetCoat && id == f.Lineup[0] || id == f.PaidQuests[order].GearHeroID || !f.canFitKeepsake(q, id) {
			continue
		}
		h := f.hero(id)
		fit := q
		fit.Companion = id
		g := f.keepsakeGear(fit, d.Outfit.Cuts[i].Affix)
		if g.TemplateID == "" || f.requirement(g) != "" {
			continue
		}
		kit := f.rewardLoadout(h)
		old := kit.worn[g.Slot]
		change := f.comparison(g, &kit)
		if max(change.Power, change.Armor, change.Mana, change.Haste, change.Ward) <= 0 && change.Gain == "" {
			continue
		}
		worn := old.Name
		if old.ID == "" {
			worn = d.Outfit.Empty
		}
		ticket := fmt.Sprintf("cut:%s:%s:%s:%s:%s", order, id, h.ClassID, old.ID, g.ID)
		fits = append(fits, ferryFitting{gear: g, ticket: ticket, hero: id, worn: worn, delta: rewardComparison(change)})
	}
	return i, fits
}

func (f *fieldSession) ferryOrderCard(site string, c *councilCard, add func(string, string)) {
	i, fits := f.ferryFittings(site)
	if len(fits) == 0 {
		return
	}
	d := &f.secondToll.shoals.Outfit
	cut := d.Cuts[i]
	for _, fit := range fits {
		if d.review != fit.ticket {
			continue
		}
		h := f.hero(fit.hero)
		g := fit.gear
		c.Quest = d.Name
		c.Question = fmt.Sprintf(d.Review, h.Name, g.Level, g.Name)
		c.Clue = fmt.Sprintf("%s → %s\n%s", fit.worn, fit.delta, cut.Other)
		if fit.original != nil {
			c.Clue = fmt.Sprintf("%s · %s\n%s", fit.delta, cut.Benefit, cut.Other)
		}
		c.Replies = nil
		switch {
		case f.Gold < cut.Price:
			c.Clue += " " + fmt.Sprintf(d.Poor, f.Gold, cut.Price)
		case fit.original != nil:
			add(fit.ticket+":buy", fmt.Sprintf(d.Stitch, cut.Price))
		case f.bagFull(companyBag) && f.sparePack(g) == "":
			c.Clue += " " + d.Full
		default:
			add(fit.ticket+":buy", fmt.Sprintf(d.Buy, cut.Price, h.Name))
		}
		add("cut:back", d.Back)
		return
	}
	for _, fit := range fits {
		label := fmt.Sprintf(cut.Offer, f.hero(fit.hero).Name, cut.Price)
		if fit.original != nil {
			label = fmt.Sprintf(cut.Lining, cut.Price)
		}
		add(fit.ticket, label)
		c.Replies[len(c.Replies)-1].Preview = fit.delta
	}
	c.Clue += "\n" + cut.Terms
}

func (f *fieldSession) ferryOrderReply(site, verb string) {
	d := &f.secondToll.shoals.Outfit
	review := d.review
	d.review = ""
	if !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if verb == "cut:back" {
		f.detourHost = site
		return
	}
	i, fits := f.ferryFittings(site)
	for _, fit := range fits {
		if verb == fit.ticket {
			d.review = verb
			f.detourHost = site
			return
		}
		if fit.ticket != review || verb != review+":buy" {
			continue
		}
		price := d.Cuts[i].Price
		g := fit.gear
		if f.Gold < price || fit.original == nil && f.bagFull(companyBag) && f.sparePack(g) == "" {
			return
		}
		f.Gold -= price
		if fit.original != nil {
			*fit.original = g
			f.questItem(sailLining, i+1)
		} else {
			f.Serial++
			f.storeGear(g)
			f.commerce("equip:" + g.ID)
		}
		f.questItem(secondCut, i+1)
		f.Progress.Message = fmt.Sprintf(d.Receipt, f.hero(fit.hero).Name, g.Name, price)
		f.detourHost = site
		return
	}
}
