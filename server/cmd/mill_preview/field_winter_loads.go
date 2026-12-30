package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	cargoPrefix  = "toll_pier_load_"
	cargoDefense = "cargo:defend"
	cargoOrder   = "cargo:order"
)

type winterCargo struct {
	Provisions struct {
		Stops                           map[string]string
		Meals                           int
		Food, Drink, Eat, Sip, Practice string
	}
	rig               winterRig
	Glint             rescueCloak
	Ridge             ridgeRescue
	Tallies           charcoalTallies
	Forge             freightFitting
	Quench            winterQuench
	Stable, SmithLead string
	Jobs              []cargoJob
	Reset             string
	Dray              winterDray
}

type cargoJob struct {
	Quest             questDef
	Step, Finish      riverStep
	Foes              []string
	Item, FullBenefit string
	ExtraXP           int
	SecondDelay       float64
}

func (f *fieldSession) initCargo(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winter_loads.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.cargo
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 4 || d.Reset == "" || d.SmithLead == "" {
		return fmt.Errorf("missing winter loads")
	}
	prev := ""
	for i, id := range []string{"load_coke", "load_valve", "load_wick", "load_dose"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if j.ExtraXP < 0 || (j.ExtraXP > 0) != (j.FullBenefit != "") {
			return fmt.Errorf("invalid full load reward %q", id)
		}
		if j.SecondDelay <= 0 || q.ID != id || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" || q.Level != 6+i || q.XP <= 0 || q.Gold < 0 || len(j.Foes) != 2 || !strings.HasPrefix(j.Step.Site, cargoPrefix) || j.Finish.Retry == "" || j.Finish.Correct < 0 || j.Finish.Correct >= len(j.Finish.Choices) {
			return fmt.Errorf("invalid cargo %q", id)
		}
		for _, s := range []riverStep{j.Step, j.Finish} {
			if s.Task == "" || s.Line == "" || len(s.Choices) != 2 {
				return fmt.Errorf("missing instructions at %s", id)
			}
		}
		q.After, q.Goal, q.Event = prev, 2, "cargo:"+id
		q.To, q.Objective = j.Step.Site, j.Step.Task
		prev = id
	}
	if err = d.initQuench(); err != nil {
		return err
	}
	if err = f.initRig(dir); err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{"winterloads", b})
}

func (f *fieldSession) checkCargo() error {
	if err := f.checkRescueCloak(); err != nil {
		return err
	}
	if err := f.checkTallies(); err != nil {
		return err
	}
	if err := f.checkRidgeBells(); err != nil {
		return err
	}
	cargo := &f.secondToll.cargo
	stock := cargo.Provisions
	if strings.Count(stock.Practice, "%s") != 3 || strings.Count(stock.Practice, "%d") != 1 || strings.Count(stock.Practice, "%.0f") != 1 || len(stock.Stops) == 0 || stock.Meals < 1 || stock.Eat == "" || stock.Sip == "" || f.material(stock.Food).Use != "Eat" || f.material(stock.Drink).Use != "Drink" || f.economy.Vendor[stock.Food] <= 0 || f.economy.Vendor[stock.Drink] <= 0 {
		return fmt.Errorf("invalid winter provisions")
	}
	for host, town := range stock.Stops {
		shop := town + "_trade"
		if f.place(host).ID == "" || f.place(shop).Kind != "merchant" || f.place(town+"_camp").Kind != "rest" {
			return fmt.Errorf("invalid winter stop %s", host)
		}
	}
	if err := cargo.Dray.check(); err != nil {
		return err
	}
	if f.place(cargo.Stable).Kind != "merchant" {
		return fmt.Errorf("missing pump stable")
	}
	if err := f.checkFitting(&cargo.Forge, "main_hand", cargo.Jobs[1].Quest.Level, 0); err != nil {
		return err
	}
	d := &cargo.rig
	if f.place(d.Fare.Site).Kind != "toll" || f.place(d.Quest.NPC).Kind != "npc" {
		return fmt.Errorf("missing rescue sling")
	}
	seen := map[string]bool{}
	for _, j := range f.secondToll.cargo.Jobs {
		site := f.place(j.Step.Site)
		if f.place(j.Quest.NPC).Kind != "npc" || site.Kind != "toll" || f.material(j.Item).ID == "" {
			return fmt.Errorf("invalid recovery %s", j.Quest.ID)
		}
		for _, id := range j.Foes {
			if seen[id] || !strings.HasPrefix(id, "load_") {
				return fmt.Errorf("duplicate cargo patrol %s", id)
			}
			for _, p := range f.world.Patrols {
				if p.ID == id && p.Level == j.Quest.Level && f.mesh.clear(site.point, p.point) && site.dist(p.point) < 5 {
					seen[id] = true
					break
				}
			}
			if !seen[id] {
				return fmt.Errorf("missing or disconnected cargo patrol %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) recoveryStock() (int, int) {
	meals, drinks := 0, 0
	for _, m := range f.economy.Materials {
		if f.rules.Supplies[m.ID].Seconds <= 0 {
			continue
		}
		switch m.Use {
		case "Eat":
			meals += f.count(m.ID)
		case "Drink":
			drinks += f.count(m.ID)
		}
	}
	return meals, drinks
}

func (f *fieldSession) winterPractice() (fieldSite, string) {
	cargo := &f.secondToll.cargo
	for _, j := range cargo.Jobs {
		q := j.Quest
		if q.Level < 2 || q.Level > len(f.rules.Levels) || f.activeLevel()+1 != q.Level || !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] != 0 {
			continue
		}
		for _, r := range f.wild.Regions {
			if r.ID != cargo.Provisions.Stops[q.NPC] || !f.done(r.Hunt.Host) || !f.inHuntDistrict(r, f.anchor()) {
				continue
			}
			site, _ := f.huntingGround(r.Hunt, nil)
			needed := f.rules.Levels[q.Level-1] - f.Progress.XP
			if site.ID != "" && needed > 0 {
				return site, fmt.Sprintf(cargo.Provisions.Practice, needed, q.Name, site.Name, site.dist(f.anchor()), compassDirection(f.anchor(), site.point))
			}
		}
	}
	return fieldSite{}, ""
}

func (f *fieldSession) winterPackingAdvice(host fieldSite) string {
	stock := f.secondToll.cargo.Provisions
	town := stock.Stops[host.ID]
	if town == "" || f.Progress.Size != 1 {
		return ""
	}
	meals, drinks := f.recoveryStock()
	item, tip := stock.Food, stock.Eat
	if meals < stock.Meals {
		tip = fmt.Sprintf("Solo tip · Pack %d meals (%d on hand). %s", stock.Meals, meals, tip)
	} else if drinks == 0 {
		item, tip = stock.Drink, stock.Sip
	} else {
		return ""
	}
	shop := f.place(town + "_trade")
	price, _ := f.ask(f.economy.Exchange.Markets[shop.ID], item)
	if f.Gold < price {
		camp := f.place(town + "_camp")
		return fmt.Sprintf("Rest for free between fights at %s, %.0f m %s.", camp.Name, camp.dist(host.point), compassDirection(host.point, camp.point))
	}
	return fmt.Sprintf("%s\n%s · %.0f m %s · %s %dg", tip, shop.Name, shop.dist(host.point), compassDirection(host.point, shop.point), f.material(item).Name, price)
}

func (f *fieldSession) cargoBook(book []questDef) []questDef {
	for _, j := range f.secondToll.cargo.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		n := f.progress(q)
		if j.ExtraXP > 0 && n > 0 && f.Marks["haul:"+q.ID] == 2 && !f.done(q.ID) {
			q.XP += j.ExtraXP
			q.Benefit = j.FullBenefit
		}
		if f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else if n == 1 {
			q.Objective = j.Finish.Task
		}
		if q.ID == drayJob {
			f.drayGuide(&q)
		}
		book = append(book, q)
	}
	return f.cloakBook(f.appendRig(f.quenchBook(book)))
}

func (f *fieldSession) cargoActivity(site string) (*cargoJob, int) {
	for i := range f.secondToll.cargo.Jobs {
		j := &f.secondToll.cargo.Jobs[i]
		q := j.Quest
		if j.Step.Site == site && f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(q) < q.Goal {
			return j, i + 1
		}
	}
	return nil, 0
}

func (f *fieldSession) cargoCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.cargo.rig
	for i, s := range f.secondToll.cargo.Ridge.Stations {
		if site.ID == s.Site {
			return f.ridgeCard(i, c, add)
		}
	}
	tallies := &f.secondToll.cargo.Tallies
	for i, id := range tallies.Sites {
		if site.ID == id {
			return f.tallyCard(i, c, add)
		}
	}
	if site.ID == d.Fare.Site {
		return f.rigCard(c, add)
	}
	if f.quenchCard(site.ID, c, add) {
		return c
	}
	if f.cargoForgeOpen(site.ID) {
		return f.cargoForgeCard(site, c, add)
	}
	if f.cloakCard(site.ID, c, add) {
		return c
	}
	j, _ := f.cargoActivity(site.ID)
	if j == nil && f.tallySupperReady(site.ID) {
		c.Quest, c.Question = site.Name, tallies.MealLine
		add("supper", tallies.Supper)
		return c
	}
	if j == nil || f.Marks[cargoDefense] != 0 {
		return nil
	}
	s := j.Step
	n := f.progress(j.Quest)
	if n == 1 {
		s = j.Finish
		if f.Marks["retry:"+site.ID] != 0 {
			s.Task = s.Retry
		}
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if j.Quest.ID == drayJob && n == 0 {
		sled := &f.secondToll.cargo.Dray
		if f.Marks[drayStage] > 0 {
			c.Question, c.Clue = f.drayTask(), sled.Guide
			add("park", sled.Park)
			return c
		}
		c.Clue += " " + sled.Hint
	}
	if n == 0 {
		if hint := f.doorHelp(j.Foes[0]); hint != "" {
			c.Clue += " " + hint
		}
	}
	if _, hint := f.ridgeDray(j); n == 0 && hint != "" {
		c.Clue += " " + hint
	}
	if _, help := f.quenchHelp(j); n == 0 && help != "" {
		c.Clue += " " + help
	}
	for i, label := range s.Choices {
		if n == 0 && i == 1 && j.ExtraXP > 0 {
			q := j.Quest
			label += fmt.Sprintf(" · +%d XP", f.questXP(q.Level, q.XP+j.ExtraXP)-f.questXP(q.Level, q.XP))
		}
		add(fmt.Sprintf("%d:%d", n, i), label)
	}
	if j.Quest.ID == drayJob && n == 0 {
		add("sled", f.secondToll.cargo.Dray.Offer)
	}
	if n == 0 && f.done(d.Quest.ID) {
		add("0:2", d.Split)
	}
	if f.tallySupperReady(site.ID) {
		add("supper", tallies.Supper)
	}
	return c
}

func (f *fieldSession) cargoReply(site, verb string) {
	d := &f.secondToll.cargo.rig
	for i, s := range f.secondToll.cargo.Ridge.Stations {
		if site == s.Site {
			f.ridgeReply(i, verb)
			return
		}
	}
	tallies := &f.secondToll.cargo.Tallies
	if verb == "supper" && f.tallySupperReady(site) {
		f.give(tallies.Dish, 1)
		f.questItem(tallySupper, 1)
		f.Progress.Message = tallies.Taken
		f.detourHost = ""
		return
	}
	for i, id := range tallies.Sites {
		if site == id {
			f.tallyReply(i, verb)
			return
		}
	}
	if site == d.Fare.Site {
		f.rigReply(verb)
		return
	}
	if strings.HasPrefix(verb, "quench:") {
		f.quenchReply(verb)
		return
	}
	if f.cargoForgeOpen(site) {
		f.cargoForgeReply(verb)
		return
	}
	if strings.HasPrefix(verb, "glint:") {
		f.cloakReply(site, verb)
		return
	}
	j, index := f.cargoActivity(site)
	if j == nil || f.Marks[cargoDefense] != 0 {
		return
	}
	f.detourHost = ""
	q := j.Quest
	if f.progress(q) == 1 {
		if verb != fmt.Sprintf("1:%d", j.Finish.Correct) {
			f.questItem("retry:"+site, 1)
			f.Progress.Message = j.Finish.Retry
			return
		}
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
		return
	}
	if q.ID == drayJob && f.drayReply(verb) {
		return
	}
	size := 1
	switch verb {
	case "0:0":
	case "0:1":
		size = 2
	case "0:2":
		if !f.done(d.Quest.ID) {
			return
		}
		f.Marks[rigWave] = index
	default:
		return
	}
	f.Marks[cargoDefense] = index
	f.Marks["haul:"+q.ID] = size
	delay, help := f.quenchHelp(j)
	lead, hint := f.ridgeDray(j)
	for n, id := range j.Foes[:size] {
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Chasing, e.Timer = true, lead+float64(n)*(j.SecondDelay+delay)
		}
	}
	f.Progress.Message = j.Step.Line
	if hint != "" {
		f.Progress.Message = hint
	}
	if size == 2 && help != "" {
		f.Progress.Message = help
	}
	f.dirty = true
}

func (f *fieldSession) endCargo(msg string) {
	delete(f.Marks, rigWave)
	delete(f.Marks, cargoDefense)
	for i := range f.Foes {
		e := &f.Foes[i]
		if strings.HasPrefix(e.ID, "load_") {
			if e.HP <= 0 && e.LootID != "" && strings.HasPrefix(e.ID, ridgeGuard) {
				continue
			}
			e.disengage()
			e.HP, e.Returning, e.Status = 0, false, ""
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
	if msg != "" {
		f.Progress.Message = msg
		f.dirty = true
	}
}

func (f *fieldSession) checkCargoDefense() {
	if f.Marks[drayStage] != 0 {
		f.advanceDray()
	}
	i := f.Marks[cargoDefense]
	if i == 0 {
		return
	}
	d := &f.secondToll.cargo
	if i > len(d.Jobs) && i <= len(d.Jobs)+len(d.Ridge.Stations) {
		s := d.Ridge.Stations[i-len(d.Jobs)-1]
		if f.departed() || !f.tollAvailable() || !f.ridgeAvailable() || f.place(s.Site).dist(f.anchor()) > 11 || !f.cargoEngaged() {
			f.endCargo(d.Ridge.Retreat)
		}
		return
	}
	if i < 1 || i > len(d.Jobs) {
		f.endCargo(d.Reset)
		return
	}
	j := &d.Jobs[i-1]
	q := j.Quest
	if f.departed() || !f.tollAvailable() || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.progress(q) != 0 || f.place(j.Step.Site).dist(f.anchor()) > 11 {
		f.endCargo(d.Reset)
		return
	}
	if !f.cargoEngaged() {
		f.endCargo(d.Reset)
	}
}

func (f *fieldSession) cargoDefeat() {
	i := f.Marks[cargoDefense]
	if i < 1 || i > len(f.secondToll.cargo.Jobs) {
		return
	}
	j := &f.secondToll.cargo.Jobs[i-1]
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP > 0 && strings.HasPrefix(e.ID, "load_") {
			return
		}
	}
	if f.Marks[rigWave] == i {
		delete(f.Marks, rigWave)
		f.revivePatrol(j.Foes[1])
		if e := f.foe(j.Foes[1]); e != nil {
			e.Chasing, e.Timer = true, 1.85
			f.Marks["haul:"+j.Quest.ID] = 2
			f.Progress.Message = f.secondToll.cargo.rig.SecondGuard
			f.dirty = true
		} else {
			f.endCargo(f.secondToll.cargo.Reset)
		}
		return
	}
	f.questItem(j.Quest.Event, 1)
	f.endCargo(j.Finish.Task)
}

func (f *fieldSession) payCargo(q questDef) {
	d := &f.secondToll.cargo
	if q.ID == d.Quench.Quest.ID && f.Marks[quenchWard] != 0 {
		f.give(d.Provisions.Drink, d.Quench.Waters)
	}
	for _, j := range f.secondToll.cargo.Jobs {
		if j.Quest.ID == q.ID {
			f.give(j.Item, min(2, max(1, f.Marks["haul:"+q.ID])))
			return
		}
	}
}

func (f *fieldSession) cargoEngaged() bool {
	active := false
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP > 0 && strings.HasPrefix(e.ID, "load_") {
			if e.Returning || !e.Chasing {
				return false
			}
			active = true
		}
	}
	return active
}

func (f *fieldSession) cargoForgeOpen(site string) bool {
	jobs := f.secondToll.cargo.Jobs
	return site == jobs[0].Step.Site && f.done(jobs[1].Quest.ID) && f.Marks[cargoOrder] == 0
}

func (f *fieldSession) cargoWeapon(a itemAffix) fieldItem {
	d := &f.secondToll.cargo
	h := f.hero(f.Lineup[f.Leader])
	base := f.classPiece(h, d.Forge.Slot)
	if base.ID == "" || f.wearer(base) != h.ID {
		return fieldItem{}
	}
	return f.buildGear(base, "gear-winter_order", d.Forge.Quality, d.Jobs[1].Quest.Level, a, a.Name == d.Forge.Haste)
}

func (f *fieldSession) cargoOrderToken(a itemAffix) string {
	h := f.hero(f.Lineup[f.Leader])
	return fmt.Sprintf("buy:weapon:%s:%s:%s:%d", h.ID, h.ClassID, a.Name, f.Gold)
}

func (f *fieldSession) cargoForgeCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.cargo
	c.Quest = d.Forge.Name
	if f.detourHost != site.ID {
		return c
	}
	h := f.hero(f.Lineup[f.Leader])
	item := d.Jobs[0].Item
	price := f.fuelPrice()
	c.Question = fmt.Sprintf("%s · %s · Lv %d", h.Name, f.regalia(h).Main, d.Jobs[1].Quest.Level)
	c.Clue = fmt.Sprintf("%s  %d/%dg · %s %d/1", d.Forge.Terms, f.Gold, price, f.material(item).Name, f.count(item))
	g := f.cargoWeapon(d.Forge.affixes[0])
	switch {
	case g.ID == "":
		c.Clue += " Switch to the wearer first."
	case f.requirement(g) != "":
		c.Clue += " " + f.requirement(g)
	case f.bagFull(companyBag) && f.sparePack(g) == "":
		c.Clue += " Make room for the weapon."
	case f.count(item) <= f.ingredientClaims().needed(item):
		c.Clue += " Bring spare ore from the market."
	case f.Gold < price:
		c.Clue += fmt.Sprintf(" Short %dg.", price-f.Gold)
	default:
		kit := f.rewardLoadout(h)
		for _, a := range d.Forge.affixes {
			piece := f.cargoWeapon(a)
			add(f.cargoOrderToken(a), fmt.Sprintf("%s · %dg + 1 ore", a.Name, price))
			c.Replies[len(c.Replies)-1].Preview = rewardComparison(f.comparison(piece, &kit))
		}
	}
	add("leave", "Keep the ore")
	return c
}

func (f *fieldSession) cargoForgeReply(verb string) {
	d := &f.secondToll.cargo
	f.detourHost = ""
	for _, a := range d.Forge.affixes {
		if f.Marks[cargoOrder] != 0 || f.Gold < f.fuelPrice() || verb != f.cargoOrderToken(a) {
			continue
		}
		g := f.cargoWeapon(a)
		if g.ID == "" || !f.take(d.Jobs[0].Item, 1) {
			return
		}
		price := f.fuelPrice()
		f.Gold -= price
		f.storeGear(g)
		f.questItem(cargoOrder, 1)
		if f.Pinned == pumpRoute {
			f.Pinned = ""
		}
		f.Progress.Message = fmt.Sprintf("%s · −%dg · −1 ore", f.fitted(g).Name, price)
		return
	}
}
