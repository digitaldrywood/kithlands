package main

import (
	"fmt"
	"slices"
)

const (
	petitionSeal  = "freight:seal"
	petitionStage = "freight:petition"
	petitionWatch = "freight:watch"
	petitionLate  = "freight:late"
	petitionSplit = "freight:split"
	petitionHound = "freight_hound"
	petitionSling = "freight_slinger"
)

const (
	petitionAboard = iota + 1
	petitionWaiting
	petitionEscorted
	petitionFled
)

type freightFamily struct {
	Alternative                                                         pierGood
	Offer, Ask, Confirm, Name, Tell, Cover, Spend, Saved, Lost, Counter string
}

type freightPetition struct {
	Families                                              [2]freightFamily
	Back, Prepare, Lead, Hold, Fight, Both, Leave, Follow string
	Delay                                                 float64
}

func (f *fieldSession) checkPetition() error {
	d := f.secondToll.freight.Petition
	if len(f.secondToll.salt.Jobs) == 0 || len(f.secondToll.salt.Jobs[0].Steps) == 0 || d.Delay <= 0 || d.Delay > 20 || slices.Contains([]string{d.Back, d.Prepare, d.Lead, d.Hold, d.Fight, d.Both, d.Leave, d.Follow}, "") {
		return fmt.Errorf("invalid freight petition")
	}
	for i, r := range d.Families {
		if r.Alternative.Price <= 0 || f.material(r.Alternative.ID).ID == "" || len(f.secondToll.freight.Stock[i].Goods) != 2 || slices.Contains([]string{r.Offer, r.Ask, r.Confirm, r.Name, r.Tell, r.Cover, r.Spend, r.Saved, r.Lost, r.Counter}, "") {
			return fmt.Errorf("missing petition family %d", i)
		}
	}
	at := f.place(f.secondToll.salt.Jobs[0].Steps[0].Site)
	for _, id := range []string{petitionSling, petitionHound} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level == 10 && p.OwnPace && p.PacePhase > 0 && p.Opener != nil && at.dist(p.point) < 8 && f.mesh.clear(at.point, p.point)
		}) {
			return fmt.Errorf("missing customs patrol %s", id)
		}
	}
	return nil
}

func (f *fieldSession) petitionFamily() *freightFamily {
	i := f.Marks[petitionSeal]
	if i != 1 && i != 2 {
		return nil
	}
	return &f.secondToll.freight.Petition.Families[2-i]
}

func (f *fieldSession) petitionOffer() bool {
	return f.Marks[passJoint] == 0 && f.Marks[petitionSeal] == 0 && !f.done(saltNames) && f.Marks["accepted:"+saltNames] == 0 && f.freightClaim() != nil
}

func (f *fieldSession) petitionSign(site, verb string) bool {
	d := &f.secondToll.freight
	if !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return false
	}
	claim := f.freightClaim()
	if claim == nil {
		return false
	}
	if verb == "carry:"+claim.Cargo.Site && f.petitionOffer() && site == d.Jobs[2].Steps[1].Site && f.Marks["proved:"+claim.Cargo.Site] > 0 {
		f.Marks[petitionSeal] = f.Marks[passCargo]
		f.Marks[passCargo] = 3 - f.Marks[passCargo]
		f.dirty = true
		f.prepareFreight()
		f.Progress.Message = f.freightStep(d.Jobs[2], 1).Task
		return true
	}
	if f.petitionFamily() == nil {
		return false
	}
	switch verb {
	case "cancel":
		f.Marks[passCargo] = f.Marks[petitionSeal]
		delete(f.Marks, petitionSeal)
		f.dirty = true
		f.prepareFreight()
		f.Progress.Message = d.Jobs[2].Steps[1].Task
	case "confirm:" + claim.Cargo.Site:
		if site != d.Jobs[2].Steps[1].Site || f.Marks["proved:"+claim.Cargo.Site] == 0 {
			return false
		}
		f.Marks[passCargo] = f.Marks[petitionSeal]
		if sample := f.witnessSample(f.Marks[passCargo]); sample != "" {
			f.give(sample, 1)
		}
		f.questItem(passCounter, f.Marks[passCargo])
		f.questItem(petitionStage, petitionAboard)
		f.questItem(d.Jobs[2].Quest.Event, 1)
		f.Progress.Message = d.Jobs[2].Quest.ReturnNote
		f.prepareFreight()
	default:
		return false
	}
	return true
}

func petitionBit(id string) int {
	switch id {
	case petitionHound:
		return 1
	case petitionSling:
		return 2
	}
	return 0
}

type petitionLot struct {
	pierGood
	key string
}

func (f *fieldSession) petitionGoods() []petitionLot {
	r := f.petitionFamily()
	if r == nil || f.Marks[petitionStage] != petitionEscorted {
		return nil
	}
	g := f.secondToll.freight.Stock[2-f.Marks[petitionSeal]].Goods
	first, second := "sold:petition:"+g[0].ID, "sold:petition:"+g[1].ID
	var lots []petitionLot
	if f.Marks[first] == 0 {
		lots = append(lots, petitionLot{g[0], first}, petitionLot{r.Alternative, first})
	}
	if f.Marks[second] == 0 && f.Marks[petitionSplit] == 0 {
		lots = append(lots, petitionLot{g[1], second})
	}
	return lots
}

func (f *fieldSession) petitionPlan(c *councilCard, add func(string, string), site string) bool {
	r := f.petitionFamily()
	if r == nil || !f.done(passBill) || site != f.secondToll.salt.Jobs[0].Steps[0].Site {
		return false
	}
	d := &f.secondToll.freight.Petition
	switch f.Marks[petitionStage] {
	case petitionWaiting:
		if f.Marks[petitionWatch] != 0 {
			return false
		}
		c.Quest, c.Question, c.Clue = r.Name, d.Hold, r.Cover
		add("guard", d.Both)
		add("split", r.Spend)
		add("retire", d.Leave)
	case petitionEscorted:
		stock := f.secondToll.freight.Stock[2-f.Marks[petitionSeal]]
		c.Quest, c.Question, c.Clue = r.Name, stock.Name, r.Counter
		lots := f.petitionGoods()
		if len(lots) == 0 {
			return false
		}
		for _, g := range lots {
			add(fmt.Sprintf("stall:%s:%d", g.ID, f.Gold), fmt.Sprintf("%s · %dg", f.material(g.ID).Name, g.Price))
		}
	default:
		return false
	}
	return true
}

func (f *fieldSession) petitionReply(site, verb string) bool {
	if f.petitionFamily() == nil || site != f.secondToll.salt.Jobs[0].Steps[0].Site || !f.done(passBill) || !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return false
	}
	switch f.Marks[petitionStage] {
	case petitionWaiting:
		if f.Marks[petitionWatch] != 0 {
			return true
		}
		switch verb {
		case "guard":
			f.openPetition(3)
		case "split":
			f.Marks[petitionSplit] = 1
			first := f.Marks[petitionSeal]
			f.Marks[petitionLate] = 3 - first
			f.Cooldowns[petitionLate] = f.secondToll.freight.Petition.Delay
			f.openPetition(first)
		case "retire":
			f.closePetition(false)
		default:
			return true
		}
	case petitionEscorted:
		for _, g := range f.petitionGoods() {
			if verb != fmt.Sprintf("stall:%s:%d", g.ID, f.Gold) {
				continue
			}
			if f.Gold < g.Price {
				f.Progress.Message = f.secondToll.pier.Empty
				break
			}
			f.Gold -= g.Price
			f.give(g.ID, 1)
			f.questItem(g.key, 1)
			f.Progress.Message = fmt.Sprintf("%s · −%dg", f.material(g.ID).Name, g.Price)
			break
		}
	default:
		return false
	}
	f.detourHost = ""
	return true
}

func (f *fieldSession) openPetition(bits int) {
	f.Marks[petitionWatch] |= bits
	for i, id := range []string{petitionHound, petitionSling} {
		if bits&(1<<i) == 0 {
			continue
		}
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Chasing = true
			e.Muster = f.secondToll.salt.Jobs[0].Steps[0].Site
			e.Timer = 1
			if f.foe(f.Target) == nil {
				f.Target = e.ID
			}
		}
	}
	f.Progress.Message = f.secondToll.freight.Petition.Fight
	f.dirty = true
}

func (f *fieldSession) closePetition(win bool) {
	delete(f.Marks, petitionWatch)
	delete(f.Marks, petitionLate)
	delete(f.Cooldowns, petitionLate)
	f.prepareSaltCeasefire()
	if r := f.petitionFamily(); r != nil {
		if win {
			f.Marks[petitionStage] = petitionEscorted
			f.Progress.Message = r.Saved
		} else {
			f.Marks[petitionStage] = petitionFled
			f.Progress.Message = r.Lost
		}
		f.questItem(f.secondToll.salt.Jobs[0].Quest.Event, 1)
	}
	f.dirty = true
}

func (f *fieldSession) checkPetitionWatch() {
	for _, id := range []string{petitionHound, petitionSling} {
		if f.Marks[petitionWatch]&petitionBit(id) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			f.closePetition(false)
			return
		}
	}
	if late := f.Marks[petitionLate]; late != 0 && (f.Marks[petitionWatch] == 0 || f.Cooldowns[petitionLate] <= 0) {
		delete(f.Marks, petitionLate)
		f.openPetition(late)
		f.Progress.Message = f.secondToll.freight.Petition.Follow
	} else if f.Marks[petitionWatch] == 0 {
		f.closePetition(true)
	}
}
