package main

import (
	"fmt"
	"slices"
)

const secondCut = "shoal:second-cut"

var ferryCutJobs = [...]int{5, 8}

type ferryCut struct {
	Price                      int
	Affix, Offer, Terms, Other string
}

type sailclothOrder struct {
	Cuts                                                [2]ferryCut
	Name, Review, Buy, Back, Empty, Full, Poor, Receipt string
	review                                              string
}

func (d sailclothOrder) check(jobs []coalJob) error {
	if slices.Contains([]string{d.Name, d.Review, d.Buy, d.Back, d.Empty, d.Full, d.Poor, d.Receipt}, "") {
		return fmt.Errorf("incomplete ferry outfitter")
	}
	for i, cut := range d.Cuts {
		q := jobs[ferryCutJobs[i]].Quest
		if cut.Price <= gearPrice(q.Quality, q.Level) || q.Keepsake == nil || !slices.Contains(q.Keepsake.Affixes, cut.Affix) || cut.Offer == "" || cut.Terms == "" || cut.Other == "" {
			return fmt.Errorf("invalid ferry cut for %s", q.ID)
		}
	}
	return nil
}

type ferryFitting struct {
	gear                      fieldItem
	ticket, hero, worn, delta string
}

func (f *fieldSession) ferryFittings(site string) (int, []ferryFitting) {
	i := 0
	switch site {
	case shoalPrefix + "cod":
	case lightFerry:
		i = 1
	default:
		return 0, nil
	}
	d := &f.secondToll.shoals
	if f.Marks[secondCut] != 0 || f.Progress.Size < 2 || len(d.Jobs) < 9 {
		return 0, nil
	}
	q := d.Jobs[ferryCutJobs[i]].Quest
	if !f.done(q.ID) {
		return 0, nil
	}
	dest, _ := f.shoalCrossing(site)
	if dest == "" {
		return 0, nil
	}
	var fits []ferryFitting
	for _, id := range f.Lineup[:f.Progress.Size] {
		if id == f.PaidQuests[q.ID].GearHeroID || !f.canFitKeepsake(q, id) {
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
		ticket := fmt.Sprintf("cut:%s:%s:%s:%s:%s", q.ID, id, h.ClassID, old.ID, g.ID)
		fits = append(fits, ferryFitting{g, ticket, id, worn, rewardComparison(change)})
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
		c.Replies = nil
		switch {
		case f.Gold < cut.Price:
			c.Clue += " " + fmt.Sprintf(d.Poor, f.Gold, cut.Price)
		case f.bagFull(companyBag) && f.sparePack(g) == "":
			c.Clue += " " + d.Full
		default:
			add(fit.ticket+":buy", fmt.Sprintf(d.Buy, cut.Price, h.Name))
		}
		add("cut:back", d.Back)
		return
	}
	for _, fit := range fits {
		add(fit.ticket, fmt.Sprintf(cut.Offer, f.hero(fit.hero).Name, cut.Price))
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
		if f.Gold < price || f.bagFull(companyBag) && f.sparePack(g) == "" {
			return
		}
		f.Gold -= price
		f.Serial++
		f.storeGear(g)
		f.commerce("equip:" + g.ID)
		f.questItem(secondCut, i+1)
		f.Progress.Message = fmt.Sprintf(d.Receipt, f.hero(fit.hero).Name, g.Name, price)
		f.detourHost = site
		return
	}
}
