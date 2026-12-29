package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func (p *pilgrimage) freightDirection(id, target string, delta, local, ready bool) {
	p.t.Helper()
	region := "Cloudbreak"
	if delta {
		region = p.f.almanac.Places["delta"].Name
	}
	for _, row := range p.v.Quests {
		if row.ID != id {
			continue
		}
		if id == passBill && !ready {
			if claim := p.f.freightClaim(); claim != nil && target == claim.Cargo.Site {
				want := claim.Cargo.Task
				if p.f.Marks["cleared:"+claim.Enemy] != 0 {
					want = claim.Recover
				}
				if row.Objective != want {
					p.t.Fatalf("cargo tracker %q, want %q", row.Objective, want)
				}
			}
		}
		if row.Action != "use:"+target || row.Ready != ready || row.Local != local || row.Region != region {
			p.t.Fatalf("%s expected %s region %q local %t ready %t, got %s region %q local %t ready %t", id, target, region, local, ready, row.Action, row.Region, row.Local, row.Ready)
		}
		return
	}
	p.t.Fatal("missing freight order", id)
}

func pilotFreight(p *pilgrimage, elite bool) {
	choice := 0
	if elite {
		choice = 1
	}
	p.runFreight(elite, choice, "")
}

func (p *pilgrimage) runFreight(elite bool, choice int, dir string) {
	c := p.campaign
	if c.wear == nil {
		c.measureGearWear()
	}
	d := c.f.secondToll.freight
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	proof := func(name string) {
		if dir != "" {
			if err := p.f.save(filepath.Join(dir, name+".json")); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	for _, j := range d.Jobs {
		q := j.Quest
		if !elite && q.ID == passKit {
			continue
		}
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			p.freightDirection(q.ID, s.Site, q.ID == passBill, true, false)
			if q.ID == passBill && n == 0 {
				proof("balance")
				pierChoice(c, s.Site, fmt.Sprintf(":%d", choice))
				p.checkpoint("Freight seizure")
				stall := d.Stock[choice]
				cargo := stall.Cargo
				p.freightDirection(q.ID, cargo.Site, true, true, false)
				proof("dispatch")
				c.visit(cargo.Site)
				if c.f.foe(stall.Enemy) != nil {
					c.turn("reply:toll:" + cargo.Site + ":wait")
					c.turn("engage:" + stall.Enemy)
					for k := 0; k < 120 && c.f.foe(stall.Enemy) != nil && c.v.Afterlife == nil; k++ {
						c.fight()
					}
				}
				if c.f.Marks["cleared:"+stall.Enemy] != 1 || c.f.freightStep(j, 1).Task != stall.Recover {
					c.fail("missing recovery instruction")
				}
				p.freightDirection(q.ID, cargo.Site, true, true, false)
				p.checkpoint("Guard cleared")
				p.freightDirection(q.ID, cargo.Site, true, true, false)
				proof("cleared")
				pierChoice(c, cargo.Site, fmt.Sprintf(":%d", 1-cargo.Correct))
				p.freightDirection(q.ID, cargo.Site, true, true, false)
				if c.f.Marks[passCounter] != 0 {
					c.fail("committed supplier on bad freight proof")
				}
				proof("recover")
				pierChoice(c, cargo.Site, fmt.Sprintf(":%d", cargo.Correct))
				p.checkpoint("Cart receipt")
				proof("receipt")
			} else if n == 0 {
				pierChoice(c, s.Site, fmt.Sprintf(":%d", 1-s.Correct))
				if c.f.progress(q) != 0 {
					c.fail("accepted wrong freight bill")
				}
				pierChoice(c, s.Site, fmt.Sprintf(":%d", s.Correct))
			} else {
				pierChoice(c, s.Site, ":sign:"+d.Stock[choice].Cargo.Site)
			}
		}
		host := q.NPC
		if q.ID == passCart {
			host = d.Jobs[2].Quest.NPC
			p.checkpoint("Southbound cart")
			p.freightDirection(q.ID, "sun_road", true, false, true)
			p.visit("sun_road")
		}
		p.freightDirection(q.ID, host, q.ID != passKit, true, true)
		c.visit(host)
		c.claim(q.ID)
		p.checkpoint(q.Name)
	}
	j := d.Jobs[2]
	desk := j.Steps[1].Site
	p.visit(desk)
	card := p.v.Council
	if card == nil || len(card.Replies) != 2 || card.Question != d.Stock[choice].Name {
		p.fail("missing freight counter")
	}
	g := d.Stock[choice].Goods[0]
	price := g.Price
	if elite {
		price--
	}
	gold, held, spent := p.f.Gold, p.f.count(g.ID), p.wear.bought
	action := "reply:" + card.Replies[0].ID
	p.turn(action)
	p.turn(action)
	p.checkpoint("Freight receipt")
	proof("counter")
	if p.wear.bought != spent+price || p.f.Gold != gold-price || p.f.count(g.ID) != held+1 || p.f.Marks[passCounter] != choice+1 {
		p.fail("incorrect freight bill or lost choice")
	}
	p.t.Logf("Freight elite %t %.1fs XP %d to %d kills %d %s %dg", elite, p.f.Elapsed-start, xp, p.f.Progress.XP, p.kills-kills, g.ID, price)
}

func TestFreightRoad(t *testing.T) {
	for _, elite := range []bool{false, true} {
		t.Run(fmt.Sprintf("elite%t", elite), func(t *testing.T) {
			makeField := fresh
			if elite {
				makeField = marchingTrio
			}
			f := makeField(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("rime_home").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "freight.json")}
			pilotFreight(p, elite)
		})
	}
}

func TestFreightGuards(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[7] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.freight
	f.warp(f.place(d.Jobs[0].Quest.NPC).point)
	if f.questAction("quest:accept:"+passCart) || !f.questAction("quest:accept:"+passKit) {
		t.Fatal("bad freight level gate")
	}
	site := f.place(d.Jobs[0].Quest.To)
	f.warp(site.point)
	use(t, f, site.ID)
	f.reply("reply:toll:" + site.ID + ":1")
	if f.progress(d.Jobs[0].Quest) != 0 || f.foe(d.Guardian) == nil {
		t.Fatal("stole the roll before defeating White Howl")
	}
	f.warp(f.place("camp").point)
	if f.place("load_steward").dist(f.place("sun_road").point) < 4 {
		t.Fatal("steward obscures arch")
	}
}

func TestPilotFreightClaims(t *testing.T) {
	src := os.Getenv("KITHLANDS_FREIGHT_REPLAY")
	if src == "" {
		t.Skip("requires earned L10 at Starfall, before the cart")
	}
	for choice, name := range []string{"growers", "infirmary"} {
		t.Run(name, func(t *testing.T) {
			path := restSaveCopy(t, src)
			c := restReplay(t, path)
			if c.v.Level != 10 || c.f.done(passCart) {
				c.fail("expected arrival at level 10")
			}
			c.walkQuests, c.dodgeWarnings, c.provisioned = true, true, true
			p := &pilgrimage{campaign: c, path: path, prepared: true}
			dir := os.Getenv("KITHLANDS_FREIGHT_PROOF")
			if dir != "" {
				dir = filepath.Join(dir, name)
			}
			p.runFreight(false, choice, dir)
			if p.kills != 1 || p.wipes != 0 {
				p.fail("expected one patrol and no wipe")
			}
			pilotSaltArrival(p, 1)
			pilotSaltDive(p, 2, 2)
			for _, stock := range p.f.secondToll.freight.Stock {
				if p.f.foe(stock.Enemy) != nil {
					p.fail("guard returned after Saltglass")
				}
			}
		})
	}
}

func TestFreightEvidence(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	d := f.secondToll.freight
	j := d.Jobs[2]
	q := j.Quest
	desk := j.Steps[1].Site
	f.questItem("done:"+passCart, 1)
	f.questItem("accepted:"+passBill, 1)
	f.questItem(q.Event, 1)
	card := func(id string) *councilCard {
		f.warp(f.place(id).point)
		f.detourHost = id
		return f.tollCard()
	}
	reply := func(id, verb string) { f.pierReply("reply:toll:" + id + ":" + verb) }
	if c := card(desk); c == nil || len(c.Replies) != 2 || c.Replies[1].Label != j.Steps[1].Choices[1] {
		t.Fatal("older weighed cart lost the original two suppliers")
	}
	reply(desk, "1")
	if f.Marks[passCounter] != 2 || f.progress(q) != q.Goal {
		t.Fatal("legacy contract failed")
	}
	delete(f.Marks, passCounter)
	f.Marks[q.Event] = 1
	f.Marks[passCargo] = 1
	f.prepareFreight()
	for i, stock := range d.Stock {
		site := stock.Cargo.Site
		if card(desk) != nil || card(d.Stock[1-i].Cargo.Site) != nil {
			t.Fatal("could skip evidence at another site")
		}
		if c := card(site); c == nil || len(c.Replies) != 1 || c.Clue != stock.Danger {
			t.Fatal("missing live patrol warning", site, c)
		}
		verb := fmt.Sprint(stock.Cargo.Correct)
		reply(site, verb)
		if f.Marks["proved:"+site] != 0 {
			t.Fatal("claimed while guarded")
		}
		f.foe(stock.Enemy).HP = 0
		f.freightKill(stock.Enemy)
		for n, e := range f.Foes {
			if e.ID == stock.Enemy {
				f.advanceFoe(n, 2*f.rules.Foes[e.Kind].Respawn)
				if f.foe(e.ID) != nil {
					t.Fatal("patrol respawned before evidence collection")
				}
			}
		}
		reply(site, verb)
		if c := card(desk); c == nil || c.Replies[0].Label != stock.Sign {
			t.Fatal("no signature after claiming", site, c)
		}
		reply(desk, "switch")
		if f.Marks[passCounter] != 0 || f.progress(q) != 1 {
			t.Fatal("switch committed to supplier")
		}
	}
	if card(desk) == nil {
		t.Fatal("lost first receipt")
	}
	reply(desk, "sign:"+d.Stock[1].Cargo.Site)
	if f.Marks[passCounter] != 0 {
		t.Fatal("stale signature committed the wrong supplier")
	}
	reply(desk, "sign:"+d.Stock[0].Cargo.Site)
	if f.Marks[passCounter] != 1 || f.progress(q) != q.Goal {
		t.Fatal("could not return to the first supplier")
	}
}

func TestFreightFirstArrival(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[6] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("sun_road").point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	c.visit("sun_road")
	verifyQuayArrival(c)
	if src := os.Getenv("KITHLANDS_FREIGHT_VISITOR"); src != "" {
		visitor := restReplay(t, restSaveCopy(t, src))
		visitor.walkQuests = true
		verifyQuayArrival(visitor)
	}
}
func verifyQuayArrival(c *campaign) {
	f := c.f
	start, hp := f.Elapsed, c.v.Party[0]
	floor := 100 * hp.HP / hp.MaxHP
	for _, stock := range f.secondToll.freight.Stock {
		c.visit(stock.Cargo.Site)
		if c.v.Level != 7 || f.foe(stock.Enemy) != nil || c.encounters != 0 || c.v.Combat || c.low < floor || c.v.Council != nil {
			c.fail("unsafe first visit")
		}
	}
	c.visit("sun_camp")
	if c.encounters != 0 || c.low < floor {
		c.fail("unsafe return to town")
	}
	c.t.Logf("L7 %.1fs start %d%% minimum %d%% encounters %d", f.Elapsed-start, floor, c.low, c.encounters)
}
