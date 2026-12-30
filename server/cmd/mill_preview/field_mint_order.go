package main

import (
	"fmt"
	"strings"
)

const mintOrdered = "mint:ordered"
const tramOrder = "wagon-order"

type mintOrder struct {
	Wagon, WagonBack, WagonLine string
	freightFitting
	Grip                          mintGripDef
	Recut                         mintRecutDef
	Site, Item, Lead, Short, Keep string
	Level                         int
}

func (f *fieldSession) checkMintOrder() error {
	d := &f.secondToll.mint.Order
	if d.WagonLine == "" || d.WagonBack == "" || strings.Count(d.Wagon, "%d") != 1 || strings.Count(d.Wagon, "%s") != 1 {
		return fmt.Errorf("invalid wagon weapon order")
	}
	if d.Site != f.secondToll.mint.Jobs[4].Steps[1].Site || d.Level != 15 || f.material(d.Item).ID == "" || d.Short == "" || d.Keep == "" || strings.Count(d.Lead, "%d") != 1 || strings.Count(d.Lead, "%s") != 1 {
		return fmt.Errorf("invalid Mint weapon order")
	}
	if !d.Grip.valid() {
		return fmt.Errorf("invalid Mint grip")
	}
	if err := f.checkRecut(); err != nil {
		return err
	}
	return f.checkFitting(&d.freightFitting, "main_hand", d.Level, 0)
}

func (f *fieldSession) mintOrderOpen() bool {
	return f.done("salt_wages") && f.Marks[mintOrdered] == 0 && f.Marks[rescueBillet] == 0
}

func (f *fieldSession) trackMintOrder(c *councilCard, add func(string, string)) {
	if !f.mintOrderOpen() || !f.canTrackPan() {
		return
	}
	d := &f.secondToll.mint.Order
	h := f.hero(f.Lineup[f.Leader])
	add("track-order", fmt.Sprintf("Track Lv %d weapon · %dg + 1 %s", d.Level, d.Price, f.material(d.Item).Name))
	f.previewMintOrder(&c.Replies[len(c.Replies)-1], h)
}

func (f *fieldSession) previewMintOrder(option *answer, h fieldHero) {
	d := &f.secondToll.mint.Order
	if f.heroLevel(h.ID) < d.Level {
		option.Preview = fmt.Sprintf("%s · Lv %d · Switch to a Lv %d hero", h.Name, f.heroLevel(h.ID), d.Level)
		return
	}
	kit := f.rewardLoadout(h)
	for _, a := range d.affixes {
		g := f.mintWeapon(a)
		if f.wearer(g) != h.ID || f.requirement(g) != "" {
			continue
		}
		delta := f.comparison(g, &kit)
		if delta.Loss == "" && min(delta.Power, delta.Armor, delta.Mana, delta.Haste, delta.Ward) >= 0 && (delta.Gain != "" || max(delta.Power, delta.Armor, delta.Mana, delta.Haste, delta.Ward) > 0) {
			option.Preview = h.Name + " · " + a.Name + " · " + rewardComparison(delta)
			return
		}
	}
	option.Preview = "Compare both finishes before spending."
}

func (f *fieldSession) mintWeapon(a itemAffix) fieldItem {
	d := &f.secondToll.mint.Order
	h := f.hero(f.Lineup[f.Leader])
	return f.buildGear(f.classPiece(h, d.Slot), mintWeaponID, d.Quality, d.Level, a, a.Name == d.Haste)
}

func (f *fieldSession) mintTicket(a itemAffix) string {
	h := f.hero(f.Lineup[f.Leader])
	return fmt.Sprintf("order:%s:%s:%s:%d", h.ID, h.ClassID, a.Name, f.Gold)
}

func (f *fieldSession) mintOrderCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint.Order
	c.Quest = d.Name
	tram := f.detourHost == coalTram && f.secondToll.mint.Board.page == tramOrder
	if !tram && f.detourHost != d.Site {
		return c
	}
	if tram {
		return f.mintOrderOptions(c, add, "wagon-back", d.WagonBack)
	}
	return f.mintOrderOptions(c, add, "leave", d.Keep)
}

func (f *fieldSession) mintOrderOptions(c *councilCard, add func(string, string), back, label string) *councilCard {
	d := &f.secondToll.mint.Order
	h := f.hero(f.Lineup[f.Leader])
	kit := f.rewardLoadout(h)
	item := f.material(d.Item).Name
	c.Question = fmt.Sprintf("%s · %s · Lv %d", h.Name, f.regalia(h).Main, d.Level)
	if old := kit.worn[d.Slot]; old.ID != "" {
		c.Question += fmt.Sprintf(" · Wearing %s (Lv %d)", f.fitted(old).Name, old.Level)
	} else {
		c.Question += " · Starter kit"
	}
	c.Clue = fmt.Sprintf("%s  %d/%dg · %s %d/1", d.Terms, f.Gold, d.Price, item, f.count(d.Item))
	g := f.mintWeapon(d.affixes[0])
	switch {
	case f.wearer(g) != h.ID:
		c.Clue += " Switch to the wearer first."
	case f.heroLevel(h.ID) < d.Level:
		c.Clue += fmt.Sprintf(" Requires level %d.", d.Level)
	case f.requirement(g) != "":
		c.Clue += " " + f.requirement(g)
	case f.bagFull(companyBag) && f.sparePack(g) == "":
		c.Clue += " Make room in Bags."
	case f.count(d.Item) <= f.ingredientClaims().needed(d.Item):
		c.Clue += " " + d.Short
	case f.Gold < d.Price:
		c.Clue += fmt.Sprintf(" Short %dg.", d.Price-f.Gold)
	default:
		future := f.mintRecutReady() && f.heroLevel(h.ID) >= d.Recut.Level
		if future {
			price, _ := f.recutPrice()
			c.Clue += fmt.Sprintf(" Recut later · %dg + 1 %s or %s.", price, f.material(d.Recut.Stones[0]).Name, f.material(d.Recut.Stones[1]).Name)
		}
		for _, a := range d.affixes {
			original := f.mintWeapon(a)
			change := f.comparison(original, &kit)
			label := a.Name
			if change.Gain == "" && max(change.Power, change.Armor, change.Mana, change.Haste, change.Ward) <= 0 {
				label += " · No upgrade"
			}
			add(f.mintTicket(a), fmt.Sprintf("%s · %dg + 1 %s", label, d.Price, item))
			preview := rewardComparison(change)
			if future {
				base, _ := f.equipmentTemplate(original)
				upgrade := f.comparison(f.recutWeapon(original, base), &kit)
				preview = fmt.Sprintf("Now %s\nRecut %s", preview, rewardComparison(upgrade))
			}
			c.Replies[len(c.Replies)-1].Preview = preview
		}
	}
	add(back, label)
	return c
}

func (f *fieldSession) mintOrderReply(verb string) {
	f.placeMintOrder(verb, f.secondToll.mint.Order.Grip.Lead)
}

func (f *fieldSession) placeMintOrder(verb, lead string) {
	if !f.mintOrderOpen() {
		return
	}
	d := &f.secondToll.mint.Order
	for _, a := range d.affixes {
		if verb != f.mintTicket(a) {
			continue
		}
		g := f.mintWeapon(a)
		if !f.take(d.Item, 1) {
			return
		}
		f.Gold -= d.Price
		f.storeGear(g)
		f.questItem(mintOrdered, 1)
		if f.Pinned == temperRoute {
			f.Pinned = ""
		}
		f.Progress.Message = fmt.Sprintf("%s · −%dg · −1 %s · Equip in Bags · %s", f.fitted(g).Name, d.Price, f.material(d.Item).Name, lead)
		return
	}
}
