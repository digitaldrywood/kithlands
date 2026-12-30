package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	passPrefix   = "toll_pier_pass_"
	freightGuard = "freight_guard_"
	passWolf     = "freight_guard_west"
	passBat      = "freight_guard_east"
	passJoint    = "winter:joint"
	passCargo    = "winter:cargo"
	passCounter  = "winter:supplier"
	passKit      = "winter_roll"
	passCart     = "winter_cart"
	passBill     = "winter_invoice"
)

type freightFitting struct {
	Slot, Name, Terms, Haste string
	Quality, Price           int
	Finishes                 []string
	affixes                  []itemAffix
}

type freightRoute struct {
	Witness     freightWitness
	Petition    freightPetition
	Restoration heirloomWorkshop
	Joint       struct {
		Offer, Task, Line, Split string
		Perch                    point
	}
	Fitting                                  freightFitting
	Guardian, Danger, Retreat, Saved, Rebate string
	FittingLead, Flank, CloseGuard           string
	Jobs                                     []riverJob
	Stock                                    []freightStock
}

type freightStock struct {
	Name, Clue, Recover                string
	Goods                              []pierGood
	Cargo                              riverStep
	Enemy, Danger, Leave, Sign, Switch string
}

func (f *fieldSession) initFreight(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winter_pass.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.freight
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 3 || len(d.Stock) != 2 || d.Danger == "" || d.Retreat == "" || d.Saved == "" || d.Rebate == "" || d.FittingLead == "" || d.Flank == "" || strings.Count(d.CloseGuard, "%") != 1 || !strings.Contains(d.CloseGuard, "%s") {
		return fmt.Errorf("missing winter freight")
	}
	for i, id := range []string{passKit, passCart, passBill} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != 8+i || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.Benefit == "" || q.ReturnNote == "" || q.XP <= 0 || q.Gold < 0 || len(j.Steps) != [3]int{1, 1, 2}[i] {
			return fmt.Errorf("invalid freight order %s", id)
		}
		q.Goal, q.Event = len(j.Steps), "freight:"+q.ID
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		if q.ID == passBill {
			q.After = passCart
		}
	}
	return f.mergeRealms(realmLayer{"winterpass", b})
}

func (f *fieldSession) checkFitting(fit *freightFitting, slot string, level, rebate int) error {
	if fit.Slot != slot || fit.Name == "" || fit.Terms == "" || fit.Quality <= 0 || fit.Quality >= len(f.economy.Rarities) || fit.Price-rebate <= gearPrice(fit.Quality, level) || len(fit.Finishes) != 2 || fit.Finishes[0] == fit.Finishes[1] {
		return fmt.Errorf("invalid freight fitting")
	}
	if !slices.Contains(fit.Finishes, fit.Haste) || !f.wearTier(level).Secondary {
		return fmt.Errorf("invalid quick finish %q", fit.Haste)
	}
	fit.affixes = nil
	for _, name := range fit.Finishes {
		idx := slices.IndexFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name })
		if idx < 0 {
			return fmt.Errorf("invalid freight finish %q", name)
		}
		fit.affixes = append(fit.affixes, f.economy.Affixes[idx])
	}
	return nil
}

func (f *fieldSession) checkFreight() error {
	if err := f.checkPetition(); err != nil {
		return err
	}
	if !f.validWorkshop() {
		return fmt.Errorf("invalid heirloom workshops")
	}
	d := &f.secondToll.freight
	if !d.Witness.valid(f) {
		return fmt.Errorf("invalid loading book")
	}
	if err := f.checkFitting(&d.Fitting, "body", d.Jobs[2].Quest.Level, 1+d.Witness.Credit); err != nil {
		return err
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == d.Guardian && p.Level == d.Jobs[0].Quest.Level && p.dist(f.place(d.Jobs[0].Quest.To).point) < 7
	}) {
		return fmt.Errorf("missing freight guardian")
	}
	validStop := func(s riverStep) bool {
		return strings.HasPrefix(s.Site, passPrefix) && f.place(s.Site).Kind == "toll" && s.Task != "" && s.Line != "" && len(s.Choices) == 2 && s.Correct >= 0 && s.Correct < 2
	}
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing clerk %q", j.Quest.NPC)
		}
		for n, s := range j.Steps {
			if !validStop(s) || n == 0 && j.Quest.ID != passBill && s.Retry == "" {
				return fmt.Errorf("invalid freight stop %s", s.Site)
			}
		}
	}
	if d.Stock[0].Enemy != passWolf || d.Stock[1].Enemy != passBat || !f.mesh.clear(d.Joint.Perch, d.Joint.Perch.add(point{X: 1})) || d.Joint.Offer == "" || d.Joint.Task == "" || d.Joint.Line == "" || d.Joint.Split == "" || d.Joint.Perch.dist(f.place(d.Stock[0].Cargo.Site).point) > 5 {
		return fmt.Errorf("invalid joint freight")
	}
	for i, stall := range d.Stock {
		cargo := stall.Cargo
		if !validStop(cargo) || cargo.Site == d.Stock[1-i].Cargo.Site || cargo.Site == d.Jobs[2].Steps[1].Site || cargo.Retry == "" || stall.Recover == "" {
			return fmt.Errorf("invalid freight cargo %q", cargo.Site)
		}
		if stall.Danger == "" || stall.Leave == "" || stall.Sign == "" || stall.Switch == "" {
			return fmt.Errorf("invalid freight claim %q", stall.Name)
		}
		if !strings.HasPrefix(stall.Enemy, freightGuard) || stall.Enemy == d.Stock[1-i].Enemy || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == stall.Enemy && p.Group == "pass_cargo" && p.Opener != nil && (i == 1 || p.FollowUp != nil) && p.Level == d.Jobs[2].Quest.Level && p.dist(f.place(cargo.Site).point) < 7
		}) {
			return fmt.Errorf("missing freight patrol %q", stall.Enemy)
		}
		if stall.Name == "" || stall.Clue == "" || len(stall.Goods) != 2 {
			return fmt.Errorf("missing freight stock")
		}
		for _, g := range stall.Goods {
			if m := f.material(g.ID); m.ID == "" || g.Price-1 <= m.Value {
				return fmt.Errorf("invalid freight price %s", g.ID)
			}
		}
	}
	return nil
}

func (f *fieldSession) freightClaim() *freightStock {
	d := &f.secondToll.freight
	i := f.Marks[passCargo] - 1
	if i < 0 || i >= len(d.Stock) {
		return nil
	}
	return &d.Stock[i]
}

func (f *fieldSession) jointPending() bool {
	if f.Marks[passJoint] == 0 {
		return false
	}
	for _, s := range f.secondToll.freight.Stock {
		if f.Marks["cleared:"+s.Enemy] == 0 {
			return true
		}
	}
	return false
}

func (f *fieldSession) freightSample() string {
	if f.Marks[passJoint] == 0 || f.jointPending() || f.freightClaim() == nil {
		return ""
	}
	return f.secondToll.freight.Stock[2-f.Marks[passCargo]].Goods[0].ID
}

func (f *fieldSession) prepareFreight() {
	claim := f.freightClaim()
	for i := range f.Foes {
		e := &f.Foes[i]
		if !strings.HasPrefix(e.ID, freightGuard) {
			continue
		}
		if claim == nil || (claim.Enemy != e.ID && f.Marks[passJoint] == 0) || f.Marks["accepted:"+passBill] == 0 || f.done(passBill) || f.Marks["proved:"+claim.Cargo.Site] != 0 || f.Marks["cleared:"+e.ID] != 0 {
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
			continue
		}
		if e.HP == 0 {
			e.disengage()
			e.point = f.currentPatrol(i).point
			e.Returning, e.Status, e.Respawn = false, "", 0
		}
	}
}

func (f *fieldSession) freightKill(id string) {
	if !strings.HasPrefix(id, freightGuard) {
		return
	}
	if claim := f.freightClaim(); claim != nil && (claim.Enemy == id || f.Marks[passJoint] != 0) {
		f.questItem("cleared:"+id, 1)
		f.Progress.Message = f.freightStep(f.secondToll.freight.Jobs[2], 1).Task
	}
}

func (f *fieldSession) freightStep(j riverJob, n int) riverStep {
	if j.Quest.ID == passCart {
		return f.tallyStep(j.Steps[n])
	}
	if j.Quest.ID == passBill && n == 1 {
		if claim := f.freightClaim(); claim != nil && f.Marks["proved:"+claim.Cargo.Site] == 0 {
			s := claim.Cargo
			if f.jointPending() {
				s.Task = f.secondToll.freight.Joint.Task
			} else if f.Marks["cleared:"+claim.Enemy] != 0 {
				s.Task = claim.Recover
			}
			return s
		}
	}
	return j.Steps[n]
}

func (f *fieldSession) freightHuntLead(id string, cart questDef) bool {
	r, ok := f.nearbyHunt(id)
	return ok && f.inHuntDistrict(r, f.place(cart.NPC).point) && f.hostStatus(cart) == "offer"
}

func (f *fieldSession) freightBook(book []questDef) []questDef {
	d := &f.secondToll.freight
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			if q.ID == passCart {
				q.NPC = d.Jobs[2].Quest.NPC
				if note := f.witnessNote(); note != "" {
					q.ReadyLine += " " + note
					q.Coda = note
				}
			}
			if q.ID == passBill {
				if f.done(q.ID) {
					q.Coda = d.FittingLead
				} else {
					hero := f.hero(f.Lineup[f.Leader])
					piece := f.classPiece(hero, d.Fitting.Slot)
					q.Benefit = fmt.Sprintf("Buy %s %s for %dg at the %s.", d.Fitting.Name, piece.Name, f.coatPrice(), f.place(j.Steps[1].Site).Name)
					if r := f.petitionFamily(); r != nil {
						q.ReadyLine = r.Tell
					}
				}
				if sample := f.witnessSample(f.Marks[passCounter]); sample != "" {
					msg := fmt.Sprintf(d.Witness.Parcel, f.material(sample).Name)
					q.ReadyLine += " " + msg
					if f.done(q.ID) {
						q.Coda += " " + msg
					}
				}
			}
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			step := f.freightStep(j, n)
			q.To, q.Objective = step.Site, step.Task
			if q.ID == passKit && f.done("winter_bell") {
				q.Description += " " + d.Saved
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) howlHint(e *foeState, m fieldMember) {
	if e.ID != f.Target || f.attackReach(f.Leader) > 3 || e.Returning || e.HP <= 0 || e.Stun > 0 || m.HP <= 0 {
		return
	}
	d := &f.secondToll.freight
	if liveBlast(e) {
		if exit := m.DodgeExit; exit != nil && e.ImpactSlots != 0 && e.dist(*exit) < f.anchor().dist(*exit) {
			e.FlankExit = true
			e.PriorityWarning = true
			e.CastWarning = d.Flank
		}
		return
	}
	if e.Chasing && e.dist(f.anchor()) <= 5 && !f.guarded(f.Leader) {
		guard := f.readinessAt(f.ability(f.tacticSkill("guard")), e, false)
		if guard.Learned && guard.Owner == f.Leader && !guard.Locked && guard.Reason == "" && guard.Remaining == 0 {
			e.DrillHint = fmt.Sprintf(d.CloseGuard, guard.Name)
		}
	}
}

func (f *fieldSession) freightJob(site string) (questDef, riverStep) {
	for _, j := range f.secondToll.freight.Jobs {
		q := j.Quest
		if n := f.progress(q); f.Marks["accepted:"+q.ID] != 0 && !f.done(q.ID) && f.done(q.After) && n < q.Goal {
			if q.ID == passBill && n == 1 && site == j.Steps[0].Site && (f.jointPending() || f.petitionFamily() != nil) && !f.inBattle() {
				return q, j.Steps[0]
			}
			if s := f.freightStep(j, n); s.Site == site {
				return q, s
			}
		}
	}
	return questDef{}, riverStep{}
}

func (f *fieldSession) freightShop() freightStock {
	d := &f.secondToll.freight
	choice := f.Marks[passCounter]
	if !f.done(passBill) || choice < 1 || choice > len(d.Stock) {
		return freightStock{}
	}
	shop := d.Stock[choice-1]
	if f.done(passKit) {
		shop.Goods = slices.Clone(shop.Goods)
		for i := range shop.Goods {
			shop.Goods[i].Price--
		}
		shop.Clue += " " + d.Rebate
	}
	return shop
}

func (f *fieldSession) freightCoats() []fieldItem {
	d := &f.secondToll.freight
	fit := &d.Fitting
	if !f.done(passBill) || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return nil
	}
	h := f.hero(f.Lineup[f.Leader])
	if f.Marks["coat:"+h.ID] != 0 {
		return nil
	}
	base := f.classPiece(h, fit.Slot)
	if base.ID == "" {
		return nil
	}
	base.Name = fit.Name + " " + base.Name
	var choices []fieldItem
	for _, lining := range fit.affixes {
		g := f.buildGear(base, "gear-freight_"+h.ID, fit.Quality, d.Jobs[2].Quest.Level, lining, lining.Name == fit.Haste)
		if f.proficiency(h, g) == "" {
			choices = append(choices, g)
		}
	}
	return choices
}

func (f *fieldSession) coatPrice() int {
	price := f.secondToll.freight.Fitting.Price
	if f.done(passKit) {
		price--
	}
	return price - f.witnessCredit()
}

func (f *fieldSession) coatOffer(g fieldItem) string {
	return fmt.Sprintf("buy:coat:%s:%s:%s:%d:%d", g.ID, g.TemplateID, g.Affix, f.coatPrice(), f.Gold)
}

func (f *fieldSession) freightCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.freight
	if f.done(passBill) && site.ID == d.Jobs[2].Steps[0].Site {
		return f.heirloomCard(site.ID, c, add, false)
	}
	if f.done(passBill) && site.ID == d.Jobs[2].Steps[1].Site {
		shop := f.freightShop()
		if len(shop.Goods) == 0 {
			return nil
		}
		c.Quest, c.Question, c.Clue = d.Jobs[2].Quest.Name, shop.Name, shop.Clue
		for _, g := range shop.Goods {
			add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
		}
		if f.detourHost != site.ID {
			return c
		}
		if coats := f.freightCoats(); len(coats) > 0 {
			hero := f.hero(f.Lineup[f.Leader])
			kit := f.rewardLoadout(hero)
			c.Quest = strings.TrimSuffix(coats[0].Name, " of the "+coats[0].Affix)
			c.Clue = fmt.Sprintf("%s · %s · %dg. %s", hero.Name, coats[0].ArmorType, f.Gold, d.Fitting.Terms)
			if credit := f.witnessCredit(); credit > 0 {
				c.Clue += " " + fmt.Sprintf(d.Witness.Coupon, credit)
			}
			for _, g := range coats {
				add(f.coatOffer(g), fmt.Sprintf("Buy %s coat · %dg", g.Affix, f.coatPrice()))
				c.Replies[len(c.Replies)-1].Preview = rewardComparison(f.comparison(g, &kit))
			}
		}
		return c
	}
	q, s := f.freightJob(site.ID)
	if q.ID == "" {
		return nil
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if site.ID == d.Witness.Site {
		f.witnessCard(c, add)
		return c
	}
	if q.ID == passKit && slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == d.Guardian && e.HP > 0 }) {
		c.Clue = d.Danger
		add("wait", d.Retreat)
		return c
	}
	if claim := f.freightClaim(); q.ID == passBill && f.progress(q) == 1 && claim != nil {
		if site.ID == d.Jobs[2].Steps[0].Site {
			if r := f.petitionFamily(); r != nil {
				c.Question, c.Clue = r.Name, r.Ask
				add("cancel", d.Petition.Back)
				return c
			}
			c.Question, c.Clue = d.Joint.Task, d.Joint.Line
			add("split", d.Joint.Split)
			return c
		}
		if site.ID == claim.Cargo.Site {
			if f.Marks["cleared:"+claim.Enemy] == 0 || f.jointPending() {
				c.Clue = claim.Danger
				if f.Marks[passJoint] != 0 {
					c.Clue = d.Joint.Line
				}
				add("wait", claim.Leave)
				return c
			}
			if f.Marks["retry:"+site.ID] != 0 {
				c.Question = s.Retry
			}
		} else {
			if r := f.petitionFamily(); r != nil {
				c.Question, c.Clue = r.Name, r.Confirm
				add("confirm:"+claim.Cargo.Site, d.Petition.Prepare)
				add("cancel", d.Petition.Back)
				return c
			}
			sign := claim.Sign
			if sample := f.freightSample(); sample != "" {
				sign += " · +1 " + f.material(sample).Name
			}
			if sample := f.witnessSample(f.Marks[passCargo]); sample != "" {
				sign += " · +1 " + f.material(sample).Name
			}
			add("sign:"+claim.Cargo.Site, sign)
			add("switch", claim.Switch)
			if f.petitionOffer() {
				r := d.Petition.Families[2-f.Marks[passCargo]]
				c.Clue = r.Ask
				add("carry:"+claim.Cargo.Site, r.Offer)
			}
			return c
		}
	} else if f.Marks["retry:"+q.ID] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("%d", i), label)
	}
	if q.ID == passBill && f.progress(q) == 0 {
		add("joint", d.Joint.Offer)
	}
	return c
}

func (f *fieldSession) freightReply(site, verb string) {
	if strings.HasPrefix(verb, "restore:") && f.done(passBill) && site == f.secondToll.freight.Jobs[2].Steps[0].Site {
		f.heirloomReply(verb, false)
		return
	}
	if strings.HasPrefix(verb, "buy:coat:") {
		d := &f.secondToll.freight
		if site != d.Jobs[2].Steps[1].Site || len(f.freightShop().Goods) == 0 {
			return
		}
		for _, g := range f.freightCoats() {
			if f.coatOffer(g) != verb {
				continue
			}
			price := f.coatPrice()
			if f.Gold < price {
				f.Progress.Message = f.secondToll.pier.Empty
				return
			}
			if f.witnessCredit() > 0 {
				f.questItem(passCredit, 1)
			}
			f.Gold -= price
			f.storeGear(g)
			f.questItem("coat:"+f.Lineup[f.Leader], 1)
			f.Progress.Message = fmt.Sprintf("%s · −%d gold", g.Name, price)
			return
		}
		return
	}
	if strings.HasPrefix(verb, "buy:") {
		f.buyPierGood(f.freightShop().Goods, verb)
		return
	}
	f.detourHost = ""
	if verb == "wait" {
		f.Progress.Message = f.secondToll.freight.Danger
		if claim := f.freightClaim(); claim != nil && claim.Cargo.Site == site {
			f.Progress.Message = claim.Danger
			if f.jointPending() {
				f.Progress.Message = f.secondToll.freight.Joint.Task
			}
		}
		return
	}
	q, s := f.freightJob(site)
	if q.ID == "" {
		return
	}
	if q.ID == passCart && site == f.secondToll.freight.Witness.Site {
		f.witnessReply(q, site, verb)
		return
	}
	choice := 0
	if verb == "1" {
		choice = 1
	}
	if q.ID == passBill {
		claim := f.freightClaim()
		if f.progress(q) == 1 && (strings.HasPrefix(verb, "carry:") || strings.HasPrefix(verb, "confirm:") || verb == "cancel") {
			f.petitionSign(site, verb)
			return
		}
		if f.petitionFamily() != nil && (claim == nil || site != claim.Cargo.Site) {
			return
		}
		switch {
		case f.progress(q) == 0:
			if verb == "joint" {
				f.questItem(passJoint, 1)
			}
			f.Marks[passCargo] = 1 + choice
			f.questItem(q.Event, 1)
			f.prepareFreight()
			f.Progress.Message = f.freightStep(f.secondToll.freight.Jobs[2], 1).Task
			return
		case verb == "split":
			delete(f.Marks, passJoint)
			f.dirty = true
			f.prepareFreight()
			f.Progress.Message = f.freightStep(f.secondToll.freight.Jobs[2], 1).Task
			return
		case claim == nil:
			f.questItem(passCounter, 1+choice)
		case site == claim.Cargo.Site:
			if choice != s.Correct {
				f.questItem("retry:"+site, 1)
				f.Progress.Message = s.Retry
				return
			}
			f.questItem("proved:"+site, 1)
			f.Progress.Message = f.secondToll.freight.Jobs[2].Steps[1].Task
			return
		case verb == "switch":
			f.Marks[passCargo] = 3 - f.Marks[passCargo]
			f.dirty = true
			f.prepareFreight()
			f.Progress.Message = f.freightStep(f.secondToll.freight.Jobs[2], 1).Task
			return
		case verb == "sign:"+claim.Cargo.Site:
			if sample := f.freightSample(); sample != "" {
				f.give(sample, 1)
			}
			if sample := f.witnessSample(f.Marks[passCargo]); sample != "" {
				f.give(sample, 1)
			}
			f.questItem(passCounter, f.Marks[passCargo])
		default:
			return
		}
	} else if choice != s.Correct {
		f.questItem("retry:"+q.ID, 1)
		f.Progress.Message = s.Retry
		return
	}
	if q.ID == passCart {
		f.questItem(passRecord, 1)
		f.Progress.Message = f.tallyStep(s).Task
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
}
