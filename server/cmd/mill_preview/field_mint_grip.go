package main

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	mintGrip  = "mint:grip"
	gripCatch = 1
	gripSlip  = 2
)

type mintGripDef struct {
	review                                 string
	Name, Lead, Terms, Catch, Slip         string
	Commission, Personal, Interrupt, Dodge int
}

func (d mintGripDef) valid() bool {
	return d.Name != "" && d.Lead != "" && d.Terms != "" && strings.Count(d.Catch, "%d%%") == 1 && strings.Count(d.Slip, "%d%%") == 1 &&
		d.Commission > d.Personal && d.Personal > 0 && d.Interrupt > d.Dodge && d.Interrupt <= 100 && d.Dodge > 0
}

func (d mintGripDef) effect(choice int) string {
	switch choice {
	case gripCatch:
		return fmt.Sprintf(d.Catch, d.Interrupt)
	case gripSlip:
		return fmt.Sprintf(d.Slip, d.Dodge)
	}
	return ""
}

func (f *fieldSession) gripStation(site string) bool {
	return site == f.secondToll.mint.Jobs[1].Steps[0].Site && f.done("salt_wages") && f.Marks[mintOrdered] > 0
}

func (f *fieldSession) gripInterrupt() bool {
	h := f.hero(f.Lineup[f.Leader])
	if f.ability(f.tacticSkill("interrupt")).Owner == f.Leader || (h.Trait == "frost" && f.signatures() && f.roleIndex(striker) == f.Leader) {
		return true
	}
	switch f.rules.Ancestry[h.ID].ID {
	case "quake", "rime", "gale":
		return true
	}
	return false
}

type gripOffer struct {
	price                         int
	trade, ticket, reason, weapon string
}

func (f *fieldSession) gripOffer() gripOffer {
	d := &f.secondToll.mint.Order
	_, trade := f.recutPrice()
	q := gripOffer{price: d.Grip.Commission, trade: trade}
	if trade != "" {
		q.price = d.Grip.Personal
	}
	h := f.hero(f.Lineup[f.Leader])
	g := f.rewardLoadout(h).worn[d.Slot]
	switch {
	case f.Marks[mintGrip] != 0:
		q.reason = d.Grip.effect(f.Marks[mintGrip])
	case f.inBattle():
		q.reason = "Finish the fight first."
	case g.ID != mintWeaponID:
		q.reason = "Equip the Mint weapon and lead with its wearer."
	case g.Locked:
		q.reason = "Unlock the weapon in Bags first."
	case f.requirement(g) != "":
		q.reason = f.requirement(g)
	case f.count(d.Item) <= f.ingredientClaims().needed(d.Item):
		q.reason = d.Short
	case f.Gold < q.price:
		q.reason = fmt.Sprintf("Short %dg.", q.price-f.Gold)
	default:
		q.weapon = f.fitted(g).Name
		q.ticket = fmt.Sprintf("grip:%s:%s:%s:%d:%d:", h.ID, h.ClassID, g.disposalKey(), q.price, f.Gold)
	}
	return q
}

func (f *fieldSession) gripChoice(q gripOffer, verb string) int {
	if q.ticket != "" {
		switch verb {
		case q.ticket + "catch":
			if f.gripInterrupt() {
				return gripCatch
			}
		case q.ticket + "slip":
			return gripSlip
		}
	}
	return 0
}

func (f *fieldSession) gripCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint.Order
	c.Quest = d.Grip.Name
	if f.detourHost != f.secondToll.mint.Jobs[1].Steps[0].Site {
		return c
	}
	return f.gripOptions(c, add, "leave", d.Keep)
}

func (f *fieldSession) gripOptions(c *councilCard, add func(string, string), back, label string) *councilCard {
	d := &f.secondToll.mint.Order
	q := f.gripOffer()
	c.Question = f.hero(f.Lineup[f.Leader]).Name
	c.Clue = q.reason
	if f.Marks[mintGrip] != 0 {
		add("leave", f.secondToll.mint.Leave)
		return c
	}
	price := fmt.Sprintf("%dg + 1 %s", q.price, f.material(d.Item).Name)
	c.Question += " · " + price
	if q.trade != "" {
		c.Question += " · " + q.trade
	}
	if q.ticket != "" {
		c.Question = q.weapon + " · " + c.Question
		if choice := f.gripChoice(q, d.Grip.review); choice != 0 {
			c.Question = q.weapon + " · Only while equipped"
			c.Clue = d.Grip.effect(choice) + " · Once per cast."
			add("grip:back", "Review the options")
			add(back, label)
			add(d.Grip.review+":pay", "Pay "+price+" · Permanent")
			return c
		}
		c.Clue = d.Grip.Terms
		if f.gripInterrupt() {
			add(q.ticket+"catch", d.Grip.effect(gripCatch))
		}
		add(q.ticket+"slip", d.Grip.effect(gripSlip))
	}
	add(back, label)
	return c
}

func (f *fieldSession) gripReply(verb string) {
	f.fitMintGrip(verb, f.secondToll.mint.Jobs[1].Steps[0].Site)
}

func (f *fieldSession) fitMintGrip(verb, site string) {
	d := &f.secondToll.mint.Order
	q := f.gripOffer()
	review := d.Grip.review
	d.Grip.review = ""
	if verb == "grip:back" || f.gripChoice(q, verb) != 0 {
		if verb != "grip:back" {
			d.Grip.review = verb
		}
		f.detourHost = site
		return
	}
	choice := f.gripChoice(q, review)
	if choice == 0 || verb != review+":pay" {
		return
	}
	if !f.take(d.Item, 1) {
		return
	}
	f.Gold -= q.price
	f.questItem(mintGrip, choice)
	if q.trade != "" {
		f.practice(q.trade, 2)
		f.craftEvent(q.trade)
	} else {
		f.tradeEvent("craft")
	}
	f.Progress.Message = fmt.Sprintf("%s · −%dg · −1 %s", d.Grip.effect(choice), q.price, f.material(d.Item).Name)
}

func (f *fieldSession) triggerGrip(choice int, eligible uint8) {
	if eligible == 0 || f.Marks[mintGrip] != choice {
		return
	}
	for i := range f.Progress.Size {
		if eligible&(1<<i) == 0 || f.Progress.HP[i] <= 0 || f.Mana[i] >= fieldMaxMana {
			continue
		}
		for j := range f.Equipment {
			g := &f.Equipment[j]
			if g.ID != mintWeaponID || !g.Equipped || g.OwnerID != f.Lineup[i] {
				continue
			}
			d := &f.secondToll.mint.Order.Grip
			percent := d.Interrupt
			if choice == gripSlip {
				percent = d.Dodge
			}
			before := f.Mana[i]
			f.Mana[i] = min(fieldMaxMana, before+fieldMaxMana*float64(percent)/100)
			id := strconv.Itoa(i)
			f.events = append(f.events, fieldEvent{Actor: id, Target: id, Kind: "technique", Label: fmt.Sprintf("%s +%.1f mana", d.Name, f.Mana[i]-before)})
			f.dirty = true
			return
		}
	}
}
