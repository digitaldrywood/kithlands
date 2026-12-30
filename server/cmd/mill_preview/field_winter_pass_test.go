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
		if q.ID == passKit {
			p.packWinterMeals(q.NPC)
		}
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
			p.checkpoint("Broken brass")
			book := d.Witness.Site
			p.freightDirection(q.ID, book, false, true, false)
			p.visit(book)
			proof("book")
			replyPier(c, book, fmt.Sprintf(":row:%d", p.f.loadingRecord()))
			proof("witness")
			if choice == 0 {
				replyPier(c, book, ":sign")
			} else {
				replyPier(c, book, ":protect")
			}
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
	if card == nil || len(card.Replies) != len(d.Stock[choice].Goods)+len(p.f.freightCoats()) || card.Question != d.Stock[choice].Name {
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

func TestFreightPounce(t *testing.T) {
	for _, response := range []string{"guard", "dodge", "late", "miss"} {
		t.Run(response, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:"+passCart, 1)
			f.questItem("accepted:"+passBill, 1)
			f.questItem(passCargo, 1)
			f.prepareFreight()
			i, wolf := f.liveFoe(passWolf)
			f.warp(wolf.add(point{X: 4}))
			f.Target = passWolf
			f.advanceFoe(i, .1)
			f.advanceFoe(i, .2)
			if !liveBlast(wolf) {
				t.Fatalf("wolf did not open at %v against %v: %s", wolf.point, f.anchor(), wolf.Status)
			}
			f = reloadOrders(t, f)
			wolf = &f.Foes[i]
			p := f.currentPatrol(i)
			v := f.frame(false)
			if wolf.Cast != p.Opener.Name || v.Enemies[i].CastWarning == "" || v.Party[tank].DodgeExit == nil {
				t.Fatalf("lost the pounce warning on reload: %+v, %q, exit %v", wolf.fieldCast, v.Enemies[i].CastWarning, v.Party[tank].DodgeExit)
			}
			hp := f.Progress.HP[tank]
			switch response {
			case "guard":
				f.Shield = wolf.Remaining + 1
			case "dodge":
				f.Members[tank] = *v.Party[tank].DodgeExit
			}
			f.advanceFoe(i, wolf.Remaining+.01)
			if response == "guard" || response == "dodge" {
				if liveBlast(wolf) || f.frame(false).Party[tank].Wound > 0 || response == "dodge" && (f.Progress.HP[tank] != hp || wolf.Stun <= 0) {
					t.Fatal("answered pounce still threatened a bite")
				}
				return
			}
			if wolf.Cast != p.FollowUp.Name || hp-f.Progress.HP[tank] != v.Party[tank].ImpactDamage {
				t.Fatal("missed pounce did not match forecast or start bite")
			}
			v = f.frame(false)
			if v.Enemies[i].CastWarning == "" || v.Party[tank].DodgeExit == nil || v.Party[tank].Wound > 0 {
				t.Fatal("no second chance to prevent the wound")
			}
			if response == "late" {
				f.Members[tank] = *v.Party[tank].DodgeExit
			}
			f.advanceFoe(i, wolf.Remaining+.01)
			if (f.frame(false).Party[tank].Wound > 0) != (response == "miss") || f.Progress.HP[tank] <= 0 {
				t.Fatal("unexpected bite wound or lethal opener")
			}
		})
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

func TestPilotQuayguard(t *testing.T) {
	src := os.Getenv("KITHLANDS_COAT_REPLAY")
	if src == "" {
		t.Skip("requires an earned L10 solo save at the freight counter")
	}
	t.Setenv("KITHLANDS_HOUSE", "1")
	t.Setenv("KITHLANDS_LARDER", "1")
	for choice, mode := range []string{"keep", "Fox", "Heron"} {
		t.Run(mode, func(t *testing.T) {
			path := restSaveCopy(t, src)
			c := restReplay(t, path)
			c.walkQuests, c.dodgeWarnings, c.provisioned = true, true, true
			c.measureGearWear()
			p := &pilgrimage{campaign: c, path: path, prepared: true}
			proof := func(label string) {
				if dir := os.Getenv("KITHLANDS_COAT_PROOF"); dir != "" {
					if err := c.f.save(filepath.Join(dir, mode+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			d := &c.f.secondToll.freight
			desk := d.Jobs[2].Steps[1].Site
			coats := c.f.freightCoats()
			c.visit(desk)
			if len(coats) != 2 || c.v.Council == nil || len(c.v.Council.Replies) != 4 {
				c.fail("no fittings")
			}
			proof("offer")
			start, gold := c.f.Elapsed, c.f.Gold
			id := ""
			if choice != 0 {
				g := coats[choice-1]
				id = g.ID
				price := c.f.coatPrice()
				action := "reply:" + c.v.Council.Replies[choice+1].ID
				t.Log(c.v.Council.Clue, c.v.Council.Replies[choice+1].Label)
				c.turn(action)
				c.turn(action)
				if c.f.Gold != gold-price || len(c.f.freightCoats()) != 0 {
					c.fail("invalid cost")
				}
				c.turn("equip:" + id)
				p.checkpoint("Fitted")
				if c.f.rewardLoadout(c.f.hero("alden")).worn["body"].ID != id || len(c.f.freightCoats()) != 0 {
					c.fail("lost fitting")
				}
				proof("fitted")
			}
			pilotSaltArrival(p, 1)
			pilotSaltDive(p, 2, 2)
			p.visit("salt_camp")
			p.campFit()
			pilotNight(p, 4, 2)
			p.sharesRecovery()
			pilotSaltWorks(p, false, 3)
			p.sharesRecovery()
			pilotSaltSound(p, false, 2, 1)
			pilotNight(p, 5, 2)
			pilotSaltWorks(p, false, 4)
			p.sharesRecovery()
			pilotSaltSound(p, false, 2, 3)
			pilotMint(p, 2, false)
			if p.v.Level < 15 {
				pilotCoal(p, false, 1, 1)
			}
			p.checkpoint("Orchard")
			proof("orchard")
			kit := c.f.rewardLoadout(c.f.hero("alden"))
			if c.downs != 0 || c.v.Level != 15 || kit.worn["feet"].ID == "" || kit.worn["hands"].ID == "" || id != "" && kit.worn["body"].ID != id {
				c.fail("failed passage")
			}
			t.Logf("Quayguard %s %.1fs combat %.1fs min %d%% HP %d XP gold %d→%d kills %d, rations %d water %d, %d worn", mode, c.f.Elapsed-start, float64(c.combat)/10, c.low, c.f.Progress.XP, gold, c.f.Gold, c.kills, c.f.count("ration"), c.f.count("water"), len(kit.worn))
		})
	}
}

func TestFreightCoats(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.freight
	if len(f.freightCoats()) != 0 {
		t.Fatal("premature fitting")
	}
	f.questItem("done:"+passBill, 1)
	n := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Leader, f.Progress.Size = 0, 1
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			h := f.hero(origin.ID)
			coats := f.freightCoats()
			if len(coats) != 2 || coats[0].Power <= coats[1].Power || coats[0].Mana >= coats[1].Mana || coats[0].Armor >= coats[1].Armor || coats[0].Haste <= coats[1].Haste || coats[0].Ward >= coats[1].Ward {
				t.Fatal("missing choice", origin.ID, class)
			}
			for _, coat := range coats {
				if coat.ArmorType != h.StarterArmor || coat.Role != h.Role || coat.Level != d.Jobs[2].Quest.Level || coat.Slot != "body" || f.requirement(coat) != "" || coat.Value >= f.coatPrice() {
					t.Fatal("wrong fit", origin.ID, class, h.StarterArmor, coat.Name, f.requirement(coat))
				}
				f.Equipment = []fieldItem{coat}
				f.commerce("equip:" + coat.ID)
				if f.rewardLoadout(h).worn["body"].ID != coat.ID {
					t.Fatal("not wearable", origin.ID, class)
				}
				f.Equipment = nil
			}
			n++
		}
	}
	t.Logf("%d paths × 2 linings", n)
}

func TestFreightReceipt(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	for _, id := range f.Lineup {
		m := f.Masteries[id]
		m.Training = f.Progress.XP
		f.Masteries[id] = m
	}
	f.rest(&f.Progress)
	f.questItem("done:"+passBill, 1)
	f.questItem(passCounter, 2)
	d := f.secondToll.freight
	desk := d.Jobs[2].Steps[1].Site
	f.warp(f.place(desk).point)
	f.detourHost = desk
	offer := func() string {
		t.Helper()
		card := f.tollCard()
		if card == nil || len(card.Replies) != 4 {
			t.Fatal("no fitting", f.Lineup[f.Leader], card)
		}
		return "reply:" + card.Replies[2].ID
	}
	gold := d.Fitting.Price
	f.Gold = gold - 1
	before := len(f.Equipment)
	f.pierReply(offer())
	if f.Gold != gold-1 || len(f.Equipment) != before {
		t.Fatal("purchased without funds")
	}
	f.Gold = gold
	old := offer()
	f.Leader = 1
	f.pierReply(old)
	f.Leader = 0
	f.questItem("done:"+passKit, 1)
	f.pierReply(old)
	if len(f.Equipment) != before || f.coatPrice() != gold-1 {
		t.Fatal("wrong wearer or stale price")
	}
	action := offer()
	f.pierReply(action)
	f.pierReply(action)
	if f.Gold != 1 || len(f.Equipment) != before+1 || len(f.freightCoats()) != 0 {
		t.Fatal("lost rebate or duplicate")
	}
	f = reloadOrders(t, f)
	if len(f.freightCoats()) != 0 {
		t.Fatal("lost receipt")
	}
	f.Gold = gold
	f.detourHost = desk
	f.Leader = 1
	f.pierReply(offer())
	if f.Gold != 1 || len(f.Equipment) != before+2 || f.Equipment[before].ID == f.Equipment[before+1].ID {
		t.Fatal("no companion fitting")
	}
}

func TestFreightJoint(t *testing.T) {
	for _, mode := range []string{"split", "growers", "infirmary"} {
		t.Run(mode, func(t *testing.T) {
			f, path := fresh(t), filepath.Join(t.TempDir(), "freight.json")
			f.openSchool()
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.questItem("done:"+passCart, 1)
			f.questItem("accepted:"+passBill, 1)
			d := f.secondToll.freight
			j := d.Jobs[2]
			balance, desk := j.Steps[0].Site, j.Steps[1].Site
			west, east := d.Stock[0], d.Stock[1]
			reply := func(site, verb string) {
				t.Helper()
				f.warp(f.place(site).point)
				f.detourHost = site
				f.pierReply("reply:toll:" + site + ":" + verb)
			}
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g := testGame(t)
				var err error
				f, err = g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
			}
			clearGuard := func(enemy string) {
				t.Helper()
				e := f.foe(enemy)
				if e == nil {
					t.Fatalf("no guard %s", enemy)
				}
				e.HP = 0
				f.freightKill(enemy)
			}
			reply(balance, "joint")
			if !f.jointPending() {
				t.Fatal("balance refused joint shipment")
			}
			reload()
			i, bat := f.liveFoe(east.Enemy)
			if bat == nil || bat.dist(d.Joint.Perch) > 1 || f.currentPatrol(i).Opener == nil || f.freightStep(j, 1).Task != d.Joint.Task {
				t.Fatal("lost joint shipment on reload", i, bat, f.Marks[passJoint], f.freightStep(j, 1).Task)
			}
			if w, _ := f.liveFoe(west.Enemy); w < 0 || f.currentPatrol(w).Opener != nil {
				t.Fatal("joint claim stacked the wolf pounce with the bat")
			}
			if mode == "split" {
				reply(balance, "split")
				reload()
				if f.foe(east.Enemy) != nil || f.foe(west.Enemy) == nil || f.currentPatrol(i).Opener != nil || f.freightStep(j, 1).Task != west.Cargo.Task {
					t.Fatal("separating the loads lost the normal route")
				}
			}
			clearGuard(west.Enemy)
			if mode != "split" {
				reply(west.Cargo.Site, fmt.Sprint(west.Cargo.Correct))
				if f.Marks["proved:"+west.Cargo.Site] != 0 {
					t.Fatal("one kill satisfied joint claim")
				}
				reload()
				if f.foe(west.Enemy) != nil {
					t.Fatal("first guard respawned")
				}
				clearGuard(east.Enemy)
			}
			reply(west.Cargo.Site, fmt.Sprint(west.Cargo.Correct))
			choice := 0
			if mode == "infirmary" {
				choice = 1
				reply(desk, "switch")
				reply(east.Cargo.Site, fmt.Sprint(east.Cargo.Correct))
			}
			reload()
			extra := d.Stock[1-choice].Goods[0].ID
			parcel := d.Stock[1-choice].Goods[1].ID
			heldParcel := f.count(parcel)
			f.setCount(extra, 0)
			if mode == "infirmary" {
				f.give(extra, 2)
				f.questItem(passWitness, 2)
			}
			f.RouteLoot = false
			hero := f.Lineup[f.Leader]
			for _, owner := range []string{hero, companyBag} {
				for range f.freeSpaces(owner) {
					f.rollGear("", 1)
					if owner != companyBag {
						f.Equipment[len(f.Equipment)-1].PackID = owner
					}
				}
				if !f.bagFull(owner) {
					t.Fatal("expected a full pack", owner)
				}
			}
			other := d.Stock[choice].Goods[0].ID
			held, want := f.count(other), f.count(extra)
			reply(desk, "sign:"+d.Stock[1-choice].Cargo.Site)
			if f.Marks[passCounter] != 0 || f.count(extra) != want || f.count(other) != held || f.count(parcel) != heldParcel {
				t.Fatal("stale signature paid out")
			}
			if mode != "split" {
				want++
			}
			reply(desk, "sign:"+d.Stock[choice].Cargo.Site)
			reload()
			reply(desk, "switch")
			reply(desk, "sign:"+d.Stock[choice].Cargo.Site)
			if f.freeSpaces(hero) != 0 || f.freeSpaces(companyBag) != 0 || f.count(other) != held {
				t.Fatal("sample affected equipment slots or supplied both crews")
			}
			if f.Marks[passCounter] != choice+1 || f.count(extra) != want || f.count(parcel) != heldParcel+choice || f.progress(j.Quest) != j.Quest.Goal {
				t.Fatal("wrong supplier or duplicate sample")
			}
		})
	}
}

func TestPilotFreightJoint(t *testing.T) {
	src := os.Getenv("KITHLANDS_FREIGHT_BALANCE")
	if src == "" {
		t.Skip("requires an earned L10 save with the delivery due at the customs balance")
	}
	g := testGame(t)
	g.chooseFounder = true
	base, err := g.newField(fieldShared, restSaveCopy(t, src))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"idle", "wolf", "bat", "healer"} {
		if mode == "healer" && base.Progress.Size != 3 {
			continue
		}
		t.Run(mode, func(t *testing.T) {
			f := copyCareer(t, base)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, pressure: &partyPressure{}, patrolCasts: map[string]int{}, patrolStops: map[string]int{}, patrolImpacts: map[string]int{}}
			d := f.secondToll.freight
			j := d.Jobs[2]
			pierChoice(c, j.Steps[0].Site, ":joint")
			wolf, bat := d.Stock[0], d.Stock[1]
			c.input(fieldCommand{Go: true, point: f.place(wolf.Cargo.Site).point})
			engaged, linked := false, false
			for k := 0; k < 700 && c.wipes == 0 && c.v.Afterlife == nil; k++ {
				if !c.v.Combat {
					if engaged {
						break
					}
					c.tick("")
					continue
				}
				if !engaged {
					engaged = true
					if mode == "healer" {
						i := healer
						c.input(fieldCommand{Leader: &i})
					}
					if mode == "bat" {
						c.turn("engage:" + bat.Enemy)
					} else if mode != "idle" {
						c.turn("engage:" + wolf.Enemy)
					}
				}
				if a, b := f.foe(wolf.Enemy), f.foe(bat.Enemy); a != nil && b != nil && a.Chasing && b.Chasing {
					linked = true
				}
				if mode == "idle" {
					c.tick("")
				} else {
					c.fight()
				}
			}
			t.Logf("joint freight kills %d, low %d%%, damage %d, healing %d, casts %v, stops %v, impacts %v", c.kills, c.low, c.pressure.damage, c.pressure.heal, c.patrolCasts, c.patrolStops, c.patrolImpacts)
			if !linked {
				t.Fatal("the two guards never engaged together")
			}
			if mode == "idle" {
				return
			}
			if f.jointPending() || c.wipes != 0 {
				t.Fatal("failed to clear both guards")
			}
			pierChoice(c, wolf.Cargo.Site, fmt.Sprint(":", wolf.Cargo.Correct))
			extra := bat.Goods[0].ID
			before := f.count(extra)
			pierChoice(c, j.Steps[1].Site, ":sign:"+wolf.Cargo.Site)
			c.visit(j.Quest.NPC)
			c.claim(passBill)
			if !f.done(passBill) || f.count(extra) != before+1 {
				t.Fatal("missing signed bill or sample")
			}
		})
	}
}

func TestFreightFittingLead(t *testing.T) {
	for _, elite := range []bool{false, true} {
		f := fresh(t)
		f.openSchool()
		d := &f.secondToll.freight
		j := d.Jobs[2]
		q := j.Quest
		desk := f.place(j.Steps[1].Site)
		f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
		f.rest(&f.Progress)
		f.questItem("done:"+passCart, 1)
		f.questItem("accepted:"+passBill, 1)
		f.questItem(q.Event, q.Goal)
		choice, price := 1, d.Fitting.Price
		if elite {
			f.questItem("done:"+passKit, 1)
			choice, price = 2, price-1
		}
		f.questItem(passCounter, choice)
		f.warp(f.place(q.NPC).point)
		use(t, f, q.NPC)
		card := f.conversation()
		hero := f.hero("alden")
		base := f.classPiece(hero, d.Fitting.Slot)
		expect := fmt.Sprintf("Buy %s %s for %dg at the %s.", d.Fitting.Name, base.Name, price, desk.Name)
		if card == nil || card.Errand == nil || card.Errand.Item != expect {
			t.Fatalf("missing %q on ready card %+v", expect, card)
		}
		pulse(f, fieldCommand{Action: "reply:complete:" + q.ID})
		if f.PaidQuests[q.ID].Loot != expect {
			t.Fatal("missing quote on receipt", f.PaidQuests[q.ID])
		}
		f = reloadOrders(t, f)
		complete := false
		for _, job := range f.freightBook(nil) {
			if job.ID == q.ID && job.Coda == d.FittingLead {
				complete = true
			}
		}
		if !complete {
			t.Fatal("lost desk directions")
		}
		f.warp(desk.point)
		use(t, f, desk.ID)
		card = f.tollCard()
		if card == nil || len(card.Replies) != 4 {
			t.Fatal("missing counter", card)
		}
		kit := f.rewardLoadout(hero)
		for i, g := range f.freightCoats() {
			offer := card.Replies[2+i]
			if offer.Label != fmt.Sprintf("Buy %s coat · %dg", g.Affix, price) || offer.Preview != rewardComparison(f.comparison(g, &kit)) {
				t.Fatal("missing comparison", offer)
			}
		}
	}
}
