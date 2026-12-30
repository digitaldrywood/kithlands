package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type pierGood struct {
	ID    string
	Price int
}

type pierJob struct {
	Quest                                                   questDef
	Item, Trade, Source, Post, Fetch, Carry, Bring, Collect string
	Scene, Choice, Wrong, Retry, Deliver, Result, Voucher   string
	Gift, Contract, Cargo, Delivery                         string
	Quantity                                                int
	Goods                                                   []pierGood
}

type pierSupply struct {
	rota                                             quayRota
	barge                                            bargeDef
	culvert                                          emberCulvert
	counterfoil                                      freightSlip
	bloom                                            bloomWalk
	cutting                                          walkingCutting
	knock                                            knockWalk
	pan                                              shortPan
	seat                                             workersCart
	fry                                              fryRun
	objection                                        objectionCase
	Charter                                          pierCharter
	Jobs                                             []pierJob
	Run                                              questDef
	Bills, Desk, Stall, Unload, Open, Counter, Empty string
}

func (f *fieldSession) initPierSupply(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_pier_supply.json"))
	if err != nil {
		return err
	}
	p := &f.secondToll.pier
	if err = json.Unmarshal(b, p); err != nil {
		return err
	}
	for i := range p.Jobs {
		j := &p.Jobs[i]
		j.Quest.Goal, j.Quest.Event, j.Quest.To = 1, "pier:"+j.Quest.ID, j.Source
	}
	p.Run.Goal, p.Run.Event, p.Run.To = 2, "pier:"+p.Run.ID, p.Desk
	p.Charter.Quest.Goal, p.Charter.Quest.Event, p.Charter.Quest.To = 1, "pier:"+p.Charter.Quest.ID, p.Charter.Ferry
	if err := f.mergeRealms(realmLayer{"pier_supply", b}); err != nil {
		return err
	}
	if err := f.initLongRein(dir); err != nil {
		return err
	}
	if err := f.initCulvert(dir); err != nil {
		return err
	}
	if err := f.initCounterfoil(dir); err != nil {
		return err
	}
	if err := f.initBloom(dir); err != nil {
		return err
	}
	if err := f.initCutting(dir); err != nil {
		return err
	}
	if err := f.initKnock(dir); err != nil {
		return err
	}
	if err := f.initPan(dir); err != nil {
		return err
	}
	if err := f.initSeat(dir); err != nil {
		return err
	}
	if err := f.initFry(dir); err != nil {
		return err
	}
	if err := f.initObjection(dir); err != nil {
		return err
	}
	if err := f.initRota(dir); err != nil {
		return err
	}
	return f.initBarge(dir)
}

func (f *fieldSession) checkPierSupply() error {
	if err := f.checkLongRein(); err != nil {
		return err
	}
	p := &f.secondToll.pier
	seen := map[string]bool{}
	valid := func(q questDef) bool {
		if q.ID == "" || seen[q.ID] || q.Name == "" || q.Description == "" || q.Objective == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 0 || q.Level < 1 || q.Level > len(f.rules.Levels) || f.place(q.NPC).Kind != "npc" {
			return false
		}
		seen[q.ID] = true
		return true
	}
	site := func(id string) bool {
		if !strings.HasPrefix(id, "toll_pier_") || seen[id] || f.place(id).Kind != "toll" {
			return false
		}
		seen[id] = true
		return true
	}
	if len(p.Jobs) != 3 || !valid(p.Run) || !site(p.Desk) || !site(p.Stall) || p.Bills == "" || p.Unload == "" || p.Open == "" || p.Counter == "" || p.Empty == "" {
		return fmt.Errorf("invalid second pier freight run")
	}
	for _, q := range f.secondToll.rescue.Jobs {
		if !valid(q) {
			return fmt.Errorf("invalid rescue job %q", q.ID)
		}
	}
	for _, suffix := range []string{"reed", "oil", "tent", "hart", "smith"} {
		id := rescuePrefix + suffix
		if !site(id) || !f.wild.Wilderness.inside(f.place(id).point) {
			return fmt.Errorf("missing rescue site %q", id)
		}
	}
	for _, j := range f.secondToll.tern.Jobs {
		if !valid(j.Quest) || !f.wild.Wilderness.inside(f.place(j.Quest.NPC).point) {
			return fmt.Errorf("invalid Tern quest %q", j.Quest.ID)
		}
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, "toll_pier_ice_") || f.place(s.Site).Kind != "toll" || !f.wild.Wilderness.inside(f.place(s.Site).point) {
				return fmt.Errorf("invalid Tern step %q", s.Site)
			}
		}
	}
	for _, id := range []string{ternEast, ternWest, ternHart, ternForge} {
		if !site(id) || !f.wild.Wilderness.inside(f.place(id).point) {
			return fmt.Errorf("missing berth %s", id)
		}
	}
	for _, q := range f.secondToll.walk.Quests {
		if !valid(q) {
			return fmt.Errorf("invalid winch quest %q", q.ID)
		}
	}
	for _, id := range []string{ropeBell, ropePost, ropeDrum} {
		if !site(id) {
			return fmt.Errorf("missing ropewalk station %q", id)
		}
	}
	if !valid(p.Charter.Quest) || !site(p.Charter.Road) || !site(p.Charter.Receiver) {
		return fmt.Errorf("invalid charter")
	}
	if err := f.checkSaltMint(); err != nil {
		return err
	}
	if err := f.checkCoalArrival(); err != nil {
		return err
	}
	if err := f.checkShoals(); err != nil {
		return err
	}
	if err := f.checkShelf(); err != nil {
		return err
	}
	if err := f.checkBasin(); err != nil {
		return err
	}
	if err := f.checkWood(); err != nil {
		return err
	}
	if err := f.checkSaltSound(); err != nil {
		return err
	}
	if err := f.checkSaltWorks(); err != nil {
		return err
	}
	if err := f.checkSaltHouse(); err != nil {
		return err
	}
	if err := f.checkSaltDive(); err != nil {
		return err
	}
	if err := f.checkBellCoat(); err != nil {
		return err
	}
	if err := f.checkSaltArrival(); err != nil {
		return err
	}
	if err := f.checkFreight(); err != nil {
		return err
	}
	if err := f.checkReedCrown(); err != nil {
		return err
	}
	if err := f.checkRimeLine(); err != nil {
		return err
	}
	if err := f.checkCargo(); err != nil {
		return err
	}
	if err := f.checkCollar(); err != nil {
		return err
	}
	if err := f.checkFerryNets(); err != nil {
		return err
	}
	if err := f.checkHind(); err != nil {
		return err
	}
	if err := f.checkCulvert(); err != nil {
		return err
	}
	if err := f.checkCounterfoil(); err != nil {
		return err
	}
	if err := f.checkBloom(); err != nil {
		return err
	}
	if err := f.checkCutting(); err != nil {
		return err
	}
	if err := f.checkKnock(); err != nil {
		return err
	}
	if err := f.checkPan(); err != nil {
		return err
	}
	if err := f.checkSeat(); err != nil {
		return err
	}
	if err := f.checkFry(); err != nil {
		return err
	}
	if err := f.checkObjection(); err != nil {
		return err
	}
	if err := f.checkRota(); err != nil {
		return err
	}
	if err := f.checkBarge(); err != nil {
		return err
	}
	if err := f.checkHearing(); err != nil {
		return err
	}
	if err := f.checkCharter(); err != nil {
		return err
	}
	for _, j := range p.Jobs {
		if !valid(j.Quest) || !site(j.Source) || !site(j.Post) || j.Fetch == "" || j.Carry == "" || j.Bring == "" || j.Collect == "" || j.Scene == "" || j.Choice == "" || j.Wrong == "" || j.Retry == "" || j.Deliver == "" || j.Result == "" || j.Contract == "" || j.Delivery == "" || j.Cargo == "" || j.Quantity < 1 || f.material(j.Item).ID == "" || f.material(j.Gift).ID == "" || j.Trade != "" && !f.knownTrade(j.Trade) || len(j.Goods) != 2 {
			return fmt.Errorf("invalid pier job %q", j.Quest.ID)
		}
		for _, g := range j.Goods {
			item := f.material(g.ID)
			if item.ID == "" || g.Price <= item.Value {
				return fmt.Errorf("invalid second pier price %q", g.ID)
			}
		}
	}
	return nil
}

func (f *fieldSession) pierContract() *pierJob {
	for i := range f.secondToll.pier.Jobs {
		j := &f.secondToll.pier.Jobs[i]
		if f.Marks["bill:"+j.Quest.ID] > 0 && f.done(j.Quest.ID) {
			return j
		}
	}
	return nil
}

func (f *fieldSession) pierReady(j *pierJob) bool {
	return f.count(j.Item) > 0 && (j.Trade == "" || f.hasProfession(j.Trade))
}

func (f *fieldSession) appendPierSupply(book []questDef) []questDef {
	if !f.tollAvailable() {
		return book
	}
	p := &f.secondToll.pier
	start := len(book)
	book = f.diveBook(f.saltBook(f.freightBook(book)))
	book = f.houseBook(book)
	book = f.worksBook(book)
	book = f.soundBook(book)
	book = f.mintBook(book)
	roadStart := len(book)
	book = f.shoalBook(book)
	book = f.woodBook(book)
	book = f.shelfBook(book)
	book = f.basinBook(book)
	book = f.coalBook(book)
	book = f.roadHuntBook(book)
	f.previewRoadXP(book[roadStart:])
	book = f.reedBook(book)
	book = f.lineBook(f.cargoBook(book))
	book = f.collarBook(book)
	book = f.ferryNetBook(book)
	book = f.hindBook(book)
	book = f.rescueBook(f.winterBook(f.ropeBook(book)))
	if len(f.PriorWages) > 0 {
		for i := start; i < len(book); i++ {
			book[i].Gold = f.offerGold(&book[i])
		}
	}
	supplied := false
	book = f.appendBarge(book)
	book = f.appendCulvert(book)
	book = f.appendCounterfoil(book)
	book = f.appendBloom(book)
	book = f.appendCutting(book)
	book = f.appendKnock(book)
	book = f.appendPan(book)
	book = f.appendSeat(book)
	book = f.appendFry(book)
	book = f.appendRota(book)
	book = f.appendObjection(book)
	for i := range p.Jobs {
		j := &p.Jobs[i]
		q := j.Quest
		supplied = supplied || f.done(q.ID)
		if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		switch {
		case f.done(q.ID) || f.progress(q) >= q.Goal:
			q.To, q.Objective = q.NPC, q.ReturnNote
		case f.Marks["carry:"+q.ID] > 0:
			q.To, q.Objective = j.Post, j.Carry
		case f.pierReady(j):
			q.To, q.Objective = j.Post, j.Bring
		}
		book = append(book, q)
	}
	q := p.Run
	if !supplied || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return f.appendCharter(book)
	}
	if j := f.pierContract(); j != nil {
		q.To, q.Objective, q.Benefit = p.Stall, j.Delivery, j.Contract
		if f.done(q.ID) || f.progress(q) >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		}
	}
	return f.appendCharter(append(book, q))
}

func (f *fieldSession) payPierSupply(q questDef) {
	if q.ID == "wood_pale" && f.Marks[paleFruit] >= 2 {
		f.give(f.secondToll.basin.Pale.Rings, 2)
		return
	}
	if q.ID == roundsQuest && f.Marks[paleCare] == 1 && f.Marks[palePip] >= 2 {
		f.give(f.roundsRecipe().Output, 1)
		return
	}
	if q.ID == springShift {
		d := &f.secondToll.coal.Choir.Spring
		f.give(d.Stock, d.Quantity)
		return
	}
	f.payCargo(q)
	if q.ID == f.secondToll.pier.rota.Quest.ID {
		if b := f.rotaService(); b != nil {
			for _, id := range b.Gift {
				f.give(id, 1)
			}
		}
		return
	}
	if r := f.Marks[rimeRoute]; q.ID == f.secondToll.line.Quest.ID && r > 0 && r <= len(f.secondToll.line.Routes) {
		f.give(f.secondToll.line.Routes[r-1].Gift, 2)
	}
	if q.ID == "hull_load" {
		cache := f.secondToll.pier.barge.Cache
		f.give(cache.ID, cache.Quantity)
		return
	}
	for _, j := range f.secondToll.pier.Jobs {
		if q.ID == j.Quest.ID && j.Voucher == "" {
			f.give(j.Gift, j.Quantity)
			return
		}
	}
}

func (f *fieldSession) pierCard(site fieldSite) *councilCard {
	return f.fillPierCard(site, &councilCard{})
}

func (f *fieldSession) fillPierCard(site fieldSite, c *councilCard) *councilCard {
	p := &f.secondToll.pier
	*c = councilCard{Name: site.Name, HeroID: f.Lineup[f.Leader]}
	add := func(id, label string) {
		c.Replies = append(c.Replies, answer{ID: "toll:" + site.ID + ":" + id, Label: label})
	}
	if p := f.rootPlotAt(site.ID); p != nil {
		return f.rootCard(p, c, add)
	}
	if strings.HasPrefix(site.ID, reinPrefix) {
		return f.reinCard(site, c, add)
	}
	if s := f.workSignalAt(site.ID); s != nil && f.signalCard(s, c, add) {
		return c
	}
	if site.ID == p.rota.Site {
		return f.rotaCard(c, add)
	}
	if strings.HasPrefix(site.ID, thrushPrefix) {
		return f.thrushCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, objectionPrefix) {
		return f.objectionCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, panPrefix) {
		return f.panCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, seatPrefix) {
		return f.seatCard(site.ID, c, add)
	}
	if site.ID == p.fry.Choice.Site {
		return f.fryCard(c, add)
	}
	if strings.HasPrefix(site.ID, cuttingPrefix) {
		return f.cuttingCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, knockPrefix) {
		return f.knockCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, slipPrefix) {
		return f.slipCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, bloomPrefix) {
		return f.bloomCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, emberPrefix) {
		return f.culvertCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, coalPrefix) || strings.HasPrefix(site.ID, sowPrefix) || strings.HasPrefix(site.ID, choirPrefix) {
		if primary := f.coalCard(site, c, add); primary != nil {
			if site.ID == coalHome && f.activeLevel() >= 20 && f.done("coal_roof") && !f.done("wood_sills") {
				primary.Clue = strings.TrimSpace(primary.Clue + " " + f.secondToll.basin.Passage.Orchard)
			}
			return primary
		}
		return f.musterCard(site.ID, c, add)
	}
	if f.paleCard(site.ID, c, add) {
		return c
	}
	if strings.HasPrefix(site.ID, basinPrefix) {
		return f.basinCard(site, c, add)
	}
	if site.ID == woodHome || site.ID == shelfBack {
		if site.ID == woodHome {
			f.woodCard(site, c, add)
		} else {
			f.shelfCard(site, c, add)
		}
		if f.basinPass(site.ID, "punt") != "" {
			add("punt", f.secondToll.basin.Punt)
			if !f.done("basin_fry") {
				c.Clue = strings.TrimSpace(c.Clue + " " + f.basinLead(f.secondToll.basin.Passage.Board))
			}
		}
		return c
	}
	if strings.HasPrefix(site.ID, shelfPrefix) {
		return f.shelfCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, woodPrefix) {
		return f.woodCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, shoalPrefix) {
		if primary := f.shoalCard(site, c, add); primary != nil {
			if site.ID == lightReturn && f.activeLevel() >= 20 && f.done("shoal_light") && !f.done(shelfWatch) {
				primary.Clue = strings.TrimSpace(primary.Clue + " " + f.secondToll.basin.Passage.Light)
			}
			return primary
		}
		return f.musterCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, mintPrefix) {
		return f.mintCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, soundPrefix) {
		return f.portCard(site, c, add, f.soundCard(site, c, add))
	}
	if strings.HasPrefix(site.ID, worksPrefix) {
		return f.portCard(site, c, add, f.worksCard(site, c, add))
	}
	if strings.HasPrefix(site.ID, housePrefix) {
		return f.houseCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, divePrefix) || site.ID == diveBell && f.done(saltBell) {
		return f.portCard(site, c, add, f.diveCard(site, c, add))
	}
	if strings.HasPrefix(site.ID, saltPrefix) {
		return f.saltCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, passPrefix) {
		return f.freightCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, rushPrefix) {
		return f.reedCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, rimeLinePrefix) {
		return f.lineCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, cargoPrefix) {
		return f.cargoCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, rescuePrefix) {
		return f.rescueCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, chainPrefix) {
		return f.collarCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, ivaPrefix) {
		return f.ferryNetCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, hindPrefix) {
		return f.hindCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, "toll_pier_ice_") {
		return f.ternCard(site, c, add)
	}
	if site.ID == ropeBell || site.ID == ropePost || site.ID == ropeDrum {
		return f.ropeCard(site.ID, c, add)
	}
	if site.ID == p.Charter.Road || site.ID == p.Charter.Receiver {
		return f.charterCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, "toll_pier_hull_") {
		return f.bargeCard(site, c, add)
	}
	for i := range p.Jobs {
		j := &p.Jobs[i]
		q := j.Quest
		if site.ID != j.Source && site.ID != j.Post {
			continue
		}
		c.Quest = q.Name
		if f.done(q.ID) && j.Voucher != "" && site.ID == j.Post && f.Marks["redeem:"+q.ID] == 0 {
			c.Clue = q.ReadyLine
			add("redeem", j.Voucher)
			return c
		}
		if f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || f.progress(q) >= q.Goal {
			return nil
		}
		carrying := f.Marks["carry:"+q.ID] > 0
		switch {
		case site.ID == j.Source:
			if carrying {
				return nil
			}
			c.Clue = j.Fetch
			add("fetch", j.Collect)
		case carrying:
			c.Clue = j.Scene
			if f.Marks["retry:"+q.ID] > 0 {
				c.Question = j.Retry
			}
			add("right", j.Choice)
			add("wrong", j.Wrong)
			if i%2 == 1 {
				slices.Reverse(c.Replies)
			}
		case f.pierReady(j):
			c.Clue = j.Bring
			token, warning := f.supplyRisk(q.ID, map[string]int{j.Item: 1})
			c.Question = warning
			add(fmt.Sprintf("give:%d%s", f.count(j.Item), token), j.Deliver)
		default:
			return nil
		}
		return c
	}
	q := p.Run
	c.Quest = q.Name
	contract := f.pierContract()
	switch {
	case site.ID == p.Desk && contract == nil && !f.done(q.ID) && f.Marks["accepted:"+q.ID] > 0:
		c.Clue = p.Bills
		for _, j := range p.Jobs {
			if !f.done(j.Quest.ID) {
				continue
			}
			var prices []string
			for _, g := range j.Goods {
				prices = append(prices, fmt.Sprintf("%s %d", f.material(g.ID).Name, g.Price))
			}
			add("bill:"+j.Quest.ID, j.Contract+" · "+strings.Join(prices, ", "))
		}
		if len(c.Replies) == 0 {
			return nil
		}
	case site.ID == p.Stall && contract != nil:
		if f.done(q.ID) {
			c.Clue = contract.Contract + ". " + p.Counter
			for _, g := range contract.Goods {
				add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
			}
		} else if f.Marks["accepted:"+q.ID] > 0 && f.progress(q) == 1 {
			c.Clue = contract.Cargo + " · " + contract.Delivery
			add("unload", p.Unload)
		} else {
			return nil
		}
	default:
		return nil
	}
	return c
}

func (f *fieldSession) pierReply(action string) {
	host := f.detourHost
	c := f.tollCard()
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	verb := strings.TrimPrefix(action, "reply:toll:"+host+":")
	if strings.HasPrefix(verb, "pale:") {
		f.paleReply(host, verb)
		return
	}
	if p := f.rootPlotAt(host); p != nil {
		f.rootReply(p, verb)
		return
	}
	if strings.HasPrefix(host, reinPrefix) {
		f.reinReply(host, verb)
		return
	}
	if strings.HasPrefix(verb, "port:") {
		f.portReply(host, verb)
		return
	}
	if s := f.workSignalAt(host); s != nil && s.offered(f) != nil {
		f.signalDispatch(s, verb)
		return
	}
	if verb == "punt" || strings.HasPrefix(host, basinPrefix) {
		f.basinReply(host, verb)
		return
	}
	if verb == "muster" || verb == "muster-later" {
		f.detourHost = ""
		if verb == "muster" {
			f.beginMuster(host)
		}
		return
	}
	p := &f.secondToll.pier
	if host == p.rota.Site {
		f.rotaReply(verb)
		return
	}
	if strings.HasPrefix(host, thrushPrefix) {
		f.thrushReply(host, verb)
		return
	}
	if strings.HasPrefix(host, objectionPrefix) {
		f.objectionReply(host, verb)
		return
	}
	if strings.HasPrefix(host, panPrefix) {
		f.panReply(verb)
		return
	}
	if strings.HasPrefix(host, seatPrefix) {
		f.seatReply(verb)
		return
	}
	if host == p.fry.Choice.Site {
		f.fryReply(verb)
		return
	}
	if strings.HasPrefix(host, cuttingPrefix) {
		f.cuttingReply(verb)
		return
	}
	if strings.HasPrefix(host, knockPrefix) {
		f.knockReply(host, verb)
		return
	}
	if strings.HasPrefix(host, slipPrefix) {
		f.slipReply(verb)
		return
	}
	if strings.HasPrefix(host, bloomPrefix) {
		f.bloomReply(verb)
		return
	}
	if strings.HasPrefix(host, emberPrefix) {
		f.culvertReply(verb)
		return
	}
	if strings.HasPrefix(host, coalPrefix) || strings.HasPrefix(host, sowPrefix) || strings.HasPrefix(host, choirPrefix) {
		f.coalReply(host, verb)
		return
	}
	if strings.HasPrefix(host, shelfPrefix) {
		f.shelfReply(host, verb)
		return
	}
	if strings.HasPrefix(host, woodPrefix) {
		f.woodReply(host, verb)
		return
	}
	if strings.HasPrefix(host, shoalPrefix) {
		f.shoalReply(host, verb)
		return
	}
	if strings.HasPrefix(host, mintPrefix) {
		f.mintReply(host, verb)
		return
	}
	if strings.HasPrefix(host, soundPrefix) {
		f.soundReply(host, verb)
		return
	}
	if strings.HasPrefix(host, worksPrefix) {
		f.worksReply(host, verb)
		return
	}
	if strings.HasPrefix(host, housePrefix) {
		f.houseReply(host, verb)
		return
	}
	if strings.HasPrefix(host, divePrefix) || host == diveBell && f.done(saltBell) {
		f.diveReply(host, verb)
		return
	}
	if strings.HasPrefix(host, saltPrefix) {
		f.saltReply(host, verb)
		return
	}
	if strings.HasPrefix(host, passPrefix) {
		f.freightReply(host, verb)
		return
	}
	if strings.HasPrefix(host, rushPrefix) {
		f.reedReply(host, verb)
		return
	}
	if strings.HasPrefix(host, rimeLinePrefix) {
		f.lineReply(verb)
		return
	}
	if strings.HasPrefix(host, cargoPrefix) {
		f.cargoReply(host, verb)
		return
	}
	if strings.HasPrefix(host, rescuePrefix) {
		f.rescueReply(verb)
		return
	}
	if strings.HasPrefix(host, chainPrefix) {
		f.collarReply(verb)
		return
	}
	if strings.HasPrefix(host, ivaPrefix) {
		f.ferryNetReply(host, verb)
		return
	}
	if strings.HasPrefix(host, hindPrefix) {
		f.hindReply(host, verb)
		return
	}
	if strings.HasPrefix(host, "toll_pier_ice_") {
		f.ternReply(host, verb)
		return
	}
	if host == ropeBell || host == ropePost || host == ropeDrum {
		f.ropeReply(verb)
		return
	}
	if host == p.Charter.Road || host == p.Charter.Receiver {
		f.charterReply(verb)
		return
	}
	if strings.HasPrefix(host, "toll_pier_hull_") {
		f.bargeReply(host, verb)
		return
	}
	for _, j := range p.Jobs {
		q := j.Quest
		if host != j.Source && host != j.Post {
			continue
		}
		switch verb {
		case "fetch":
			f.questItem("carry:"+q.ID, 1)
			f.Progress.Message = j.Carry
		case "redeem":
			f.questItem("redeem:"+q.ID, 1)
			f.give(j.Gift, j.Quantity)
			f.Progress.Message = j.Voucher
		case "wrong":
			if f.Marks["retry:"+q.ID] == 0 {
				f.questItem("retry:"+q.ID, 1)
			}
			f.Progress.Message = j.Retry
			return
		default:
			if verb != "right" && !f.take(j.Item, 1) {
				return
			}
			delete(f.Marks, "carry:"+q.ID)
			f.questItem(q.Event, 1)
			f.Progress.Message = j.Result + " " + q.ReturnNote
		}
		f.detourHost = ""
		return
	}
	if host == p.Desk {
		f.questItem(verb, 1)
		f.questItem(p.Run.Event, 1)
		f.Progress.Message = f.pierContract().Delivery
	} else if verb == "unload" {
		f.questItem(p.Run.Event, 1)
		f.Progress.Message = p.Open
	} else {
		f.buyPierGood(f.pierContract().Goods, verb)
		return
	}
	f.detourHost = ""
}

func (f *fieldSession) buyPierGood(goods []pierGood, verb string) {
	for _, g := range goods {
		if !strings.HasPrefix(verb, "buy:"+g.ID+":") {
			continue
		}
		if f.Gold < g.Price {
			f.Progress.Message = f.secondToll.pier.Empty
			return
		}
		f.Gold -= g.Price
		f.give(g.ID, 1)
		f.Progress.Message = fmt.Sprintf("%s · −%d gold", f.material(g.ID).Name, g.Price)
		return
	}
}
