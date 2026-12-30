package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pilotSaltWorks(p *pilgrimage, skilled bool, limit int) {
	pilotWorksRoute(p, skilled, limit, "field", nil)
}

func (p *pilgrimage) packForLinn() {
	f := p.f
	if meals, _ := f.recoveryStock(); meals >= f.secondToll.house.Packing.Meals || !f.done("salt_flask") {
		return
	}
	bundle := f.courtPrices()["Eat"]
	if bundle.Price == 0 || f.Gold < bundle.Price {
		return
	}
	p.visit(courtLarder)
	gold, before := f.Gold, f.count(bundle.Item)
	replyPier(p.campaign, courtLarder, ":"+bundle.action(gold))
	if f.Gold != gold-bundle.Price || f.count(bundle.Item) != before+bundle.Count {
		p.fail("missing provisions for Linn")
	}
	p.t.Logf("Court larder before Linn · %d to %d rations · %dg", before, f.count(bundle.Item), bundle.Price)
}

func TestRenPackingAdvice(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.ExplicitOffers = true
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	q := f.secondToll.works.Jobs[2].Quest
	f.questItem("done:salt_pans", 1)
	f.warp(f.place(q.NPC).point)
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, q.Goal)
	f.Gold = 80
	f.setCount("ration", 0)
	f.setCount("water", 1)
	tip := func() string {
		t.Helper()
		page := f.questPage(questMeeting{host: q.NPC, selected: q.ID})
		if page == nil || page.Errand == nil || page.Errand.Status != "ready" || page.Selected != q.ID {
			t.Fatal("missing ready hand-in at Ren")
		}
		return page.Errand.Work
	}
	if tip() != "" {
		t.Fatal("directions before the Court opens")
	}
	f.questItem("done:salt_flask", 1)
	if advice := tip(); !strings.Contains(advice, "Court larder · 64 m west") || !strings.Contains(advice, "Trail ration ×4 · 6g") {
		t.Fatal(advice)
	}
	if f.Gold != 80 || f.count("ration") != 0 {
		t.Fatal("checking directions spent gold")
	}
	_, lesson, ok := f.currentUtility()
	if !ok {
		t.Fatal("no utility")
	}
	f.questItem("done:"+lesson.ID, 1)
	license, _ := f.escortQuest()
	if license.ID == "" {
		t.Fatal("no escort")
	}
	f.questItem("done:"+license.ID, 1)
	if advice := tip(); !strings.Contains(advice, "Trail ration ×6 · 6g") {
		t.Fatal(advice)
	}
	f.setCount("ration", 4)
	if tip() != "" {
		t.Fatal("packing advice with full supplies")
	}
}

func (p *pilgrimage) sharesRecovery() {
	if len(p.v.Party) == 1 && 3*p.v.Party[0].HP < 2*p.v.Party[0].MaxHP {
		(&homelandPilot{c: p.campaign}).recover()
	}
	for _, member := range p.v.Party {
		if 3*member.HP < 2*member.MaxHP {
			p.visit("salt_camp")
			return
		}
	}
}

func pilotWorksRoute(p *pilgrimage, skilled bool, limit int, route string, save func(string)) {
	c := p.campaign
	start, xp, kills, downs := c.f.Elapsed, c.f.Progress.XP, c.kills, c.downs
	d := c.f.secondToll.works
	for i, j := range d.Jobs[:limit] {
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail("underlevel for " + q.ID)
		}
		if i > 0 && route == "camp" {
			p.visit("salt_camp")
		} else if i > 0 && (route == "field" || route == "haul") {
			p.sharesRecovery()
		}
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			if n < c.f.progress(q) {
				continue
			}
			if route == "haul" && i == 1 && n == 1 {
				c.sweepNet(save)
				continue
			}
			p.saltDirection(q.ID, s.Site, true, false)
			if route == "haul" && i == 2 && n == 0 {
				c.visit(s.Site)
				save("lens")
				replyPier(c, s.Site, ":mirror")
				if c.f.progress(q) != 2 {
					c.fail("salvaged mirror lost on return to Ren")
				}
				continue
			}
			if skilled && n == 0 && j.Resource != "" {
				node := c.f.economy.Nodes[j.Resource]
				before := c.f.count(node.Item)
				c.visit(j.Resource)
				stock := c.f.count(node.Item)
				if stock <= before || c.f.Refill[j.Resource] <= c.f.Elapsed {
					c.fail("missing renewable " + j.Resource)
				}
				p.checkpoint("Harvested " + node.Item)
				pierChoice(c, s.Site, ":supply")
				c.turn("reply:toll:" + s.Site + ":supply")
				if c.f.count(node.Item) != stock-1 || c.f.progress(q) != 2 {
					c.fail("incorrect delivery " + node.Item)
				}
				continue
			}
			if n == 0 {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, 1-s.Correct))
				if c.f.progress(q) != 0 {
					c.fail("wrong instruction advanced " + q.ID)
				}
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
			if i == 1 && n == 0 && route != "haul" && c.v.Council != nil && c.v.Council.Question == d.Haul.Question {
				replyPier(c, s.Site, ":walk")
			}
		}
		p.saltDirection(q.ID, q.NPC, true, true)
		c.visit(q.NPC)
		if p.continuous && q.ID == "salt_glare" {
			yardProof(c.t, c.f, fmt.Sprintf("%s-%d-ren.json", c.f.Lineup[0], c.f.Progress.Size))
		}
		c.claim(q.ID)
		p.checkpoint(q.Name)
		if c.fullStories && q.ID == "salt_roof" {
			p.sharesRecovery()
			pilotTideStitch(p, func(string) {})
		}
	}
	if c.downs > downs {
		c.fail("worker down")
	}
	c.t.Logf("Shares skilled %t %.1fs XP %d to %d kills %d min HP %d%%", skilled, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low)
}

func TestSaltWorks(t *testing.T) {
	for _, skilled := range []bool{true, false} {
		t.Run(fmt.Sprint(skilled), func(t *testing.T) {
			mk := fresh
			if skilled {
				mk = marchingTrio
			}
			f := mk(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			if skilled {
				for _, name := range []string{"Herbalism", "Mining"} {
					pulse(f, fieldCommand{Action: "trade:learn:" + name})
					if !f.hasProfession(name) {
						t.Fatal("missing", name, f.Progress.Message)
					}
				}
			}
			f.warp(f.place("salt_clerk").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "pans.json")}
			pilotSaltWorks(p, skilled, 4)
			if skilled {
				p.visit("salt_pike")
			}
			share := c.f.secondToll.works.Shares[0]
			gold, item, meal := c.f.Gold, c.f.count(share.Item), c.f.count(share.Reward)
			action := "pay0"
			if skilled {
				action = "swap0"
				item--
			} else {
				gold -= share.Price
			}
			pierChoice(c, worksTable, ":"+action)
			c.turn("reply:toll:" + worksTable + ":" + action)
			p.checkpoint("Parcel receipt")
			if c.f.Gold != gold || c.f.count(share.Item) != item || c.f.count(share.Reward) != meal+1 {
				c.fail("wrong meal price")
			}
		})
	}
}

func TestSaltWorksTerms(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.works
	j := d.Jobs[1]
	f.questItem("done:"+d.Jobs[0].Quest.ID, 1)
	f.questItem("accepted:"+j.Quest.ID, 1)
	node := f.economy.Nodes[j.Resource]
	f.give(node.Item, 1)
	stock := f.count(node.Item)
	site := j.Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	f.reply("reply:toll:" + site + ":supply")
	if f.count(node.Item) != stock || f.progress(j.Quest) != 0 {
		t.Fatal("unlicensed worker consumed stock")
	}
	for _, job := range d.Jobs[1:] {
		f.questItem("done:"+job.Quest.ID, 1)
	}
	f.Gold = 0
	f.warp(f.place(worksTable).point)
	use(t, f, worksTable)
	a := d.Shares[1]
	before := f.count(a.Reward)
	f.reply("reply:toll:" + worksTable + ":pay1")
	if f.count(a.Reward) != before || f.Gold != 0 {
		t.Fatal("unpaid compress")
	}
	use(t, f, worksTable)
	f.reply("reply:toll:" + worksTable + ":swap1")
	if f.count(a.Reward) != before+1 || f.count(node.Item) != stock-1 {
		t.Fatal("wrong reed exchange")
	}
}

func TestSaltWorksAppeal(t *testing.T) {
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.works
			for _, j := range d.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.warp(f.place("salt_ren").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "appeal.json")}
			j, a := d.Jobs[3], d.Accounts[i]
			c.acceptQuest(worksEnd)
			pierChoice(c, j.Steps[0].Site, ":0:0")
			pierChoice(c, worksTable, fmt.Sprintf(":appeal%d", i))
			p.checkpoint("One bill under appeal")
			p.saltDirection(worksEnd, a.Step.Site, true, false)
			pierChoice(c, a.Step.Site, fmt.Sprintf(":1:%d", 1-a.Step.Correct))
			if c.f.Marks[worksProven] != 0 || c.f.progress(j.Quest) != 1 {
				c.fail("unproven price change")
			}
			pierChoice(c, a.Step.Site, fmt.Sprintf(":1:%d", a.Step.Correct))
			p.checkpoint("Evidence for the crew")
			p.saltDirection(worksEnd, worksTable, true, false)
			pierChoice(c, worksTable, ":1:0")
			c.visit(j.Quest.NPC)
			c.claim(worksEnd)
			p.checkpoint("Price agreed")
			gold := c.f.Gold
			item := d.Shares[i].Reward
			before := c.f.count(item)
			pierChoice(c, worksTable, fmt.Sprintf(":pay%d", i))
			if c.f.Gold != gold-a.Price || c.f.count(item) != before+1 || c.f.tablePrice(1-i) != d.Shares[1-i].Price {
				c.fail("incorrect crew price")
			}
		})
	}
}

func TestShutterReflection(t *testing.T) {
	for _, move := range []string{"solo", "guard", "sidestep", "interrupt", "caught", "evade", "reload"} {
		t.Run(move, func(t *testing.T) {
			mk := marchingTrio
			if move == "solo" {
				mk = fresh
			}
			f := mk(t)
			f.awardXP(f.rules.Levels[11] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe(worksCrawler)
			if e == nil {
				t.Fatal("missing glass crawler")
			}
			p := f.currentPatrol(i)
			f.warp(e.add(point{Z: -3}))
			f.Members[striker] = e.add(point{X: 2, Z: -7})
			f.Members[healer] = e.add(point{X: -2, Z: -9})
			rear := f.Members[healer]
			f.Target = e.ID
			f.advanceFoe(i, .05)
			if !liveBlast(e) || e.Cast != p.Opener.Name || f.frame(false).Enemies[i].CastWarning != p.Opener.Warning {
				t.Fatal("missing flash warning", e.fieldCast)
			}
			switch move {
			case "guard":
				f.resolveCast("guard", e)
			case "sidestep":
				f.Members[tank].X += e.Radius + .5
			case "interrupt":
				f.stopCast(e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if move != "caught" && move != "evade" && move != "reload" {
				if liveBlast(e) {
					t.Fatal("unexpected reflection", e.fieldCast)
				}
				return
			}
			if move == "reload" {
				f = reloadOrders(t, f)
				e = &f.Foes[i]
			}
			if !liveBlast(e) || e.Cast != p.FollowUp.Name || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning || (point{e.AOEX, e.AOEZ}).dist(rear) > .01 {
				t.Fatal("missing reflected mark on healer", e.fieldCast, e.AOEX, e.AOEZ, rear)
			}
			hp := f.Progress.HP[healer]
			if move == "evade" {
				f.Members[healer].Z -= e.Radius + .5
			}
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || (f.Progress.HP[healer] < hp) != (move != "evade") {
				t.Fatal("reflection should hit its mark once", e.fieldCast, f.Progress.HP, hp)
			}
		})
	}
}

func (c *campaign) sweepNet(save func(string)) {
	c.t.Helper()
	if c.v.Council == nil || c.v.Council.Question != c.f.secondToll.works.Haul.Question {
		c.fail("net choice missing after marking the split")
	}
	save("offer")
	replyPier(c, worksCistern, ":haul")
	if !c.v.Combat || c.f.Marks[wetLine] != hauling {
		c.fail("no dragnet fight")
	}
	save("hold")
	for k := 0; k < 600 && c.v.Combat; k++ {
		c.fight()
	}
	if c.f.Marks[wetLine] != haulWon {
		c.fail("crew cut the line")
	}
	save("saved")
	pierChoice(c, worksCistern, ":1:0")
}

func TestEarnedWetHaul(t *testing.T) {
	dir := os.Getenv("KITHLANDS_WORKS_REPLAY")
	if dir == "" {
		t.Skip("needs solo.json and trio.json after The boat without a light")
	}
	for i, team := range []string{"solo", "trio"} {
		for _, mode := range []string{"direct", "camp", "haul"} {
			t.Run(team+"/"+mode, func(t *testing.T) {
				p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, team+".json"), team+"-"+mode)
				if p.f.Progress.Size != 1+2*i || !p.f.done("salt_oar") || p.f.done("salt_pans") {
					t.Fatal("expected a first trip to Ren after the night crossing")
				}
				start, xp := p.f.Elapsed, p.f.Progress.XP
				p.previous = start
				p.budget = &journeyBudget{}
				through := os.Getenv("KITHLANDS_WORKS_DEPART") == "1"
				stop := func() {
					if mode == "camp" {
						p.visit("salt_camp")
					} else if through {
						p.sharesRecovery()
					}
				}
				stop()
				route := mode
				if through && mode == "direct" {
					route = "field"
				}
				pilotWorksRoute(p, false, 3, route, save)
				if !p.f.done("salt_glare") || p.wipes != 0 || (p.f.Marks[wetLine] == haulWon) != (mode == "haul") {
					p.fail("lost the salvage decision after reload")
				}
				t.Logf("Shares %s %s %.1fs %.0fm +%d XP %d kills %.1fs combat minimum HP %d%% downs %d wipes %d hp %v", team, mode, p.f.Elapsed-start, p.walked, p.f.Progress.XP-xp, p.kills, float64(p.combat)*fieldPulse.Seconds(), p.low, p.downs, p.wipes, p.f.Progress.HP)
				if !through {
					return
				}
				if i == 0 {
					stop()
				}
				pilotSaltSound(p, false, 1, 1)
				pilotNight(p, 5, 1)
				pilotWorksRoute(p, false, 4, route, save)
				if i == 0 {
					stop()
				}
				pilotSaltSound(p, false, 1, 3)
				if i == 1 {
					pilotSaltSound(p, true, 1, 4)
				}
				pilotMint(p, 1, i == 1)
				p.checkpoint("Paid shift")
				if p.v.Level < 15 || !p.f.done("salt_wages") || p.wipes != 0 {
					p.fail("could not depart from Saltglass")
				}
				save("departure")
				b := p.budget
				t.Logf("Departure %s %s %.1fs %.0fm %d XP %d kills %.1fs combat minimum HP %d%% downs %d wipes %d rests %d food %d water %d aid %d", team, mode, p.f.Elapsed-start, p.walked, p.f.Progress.XP, p.kills, float64(p.combat)*fieldPulse.Seconds(), p.low, p.downs, p.wipes, b.rests, b.food, b.water, b.aid)
			})
		}
	}
}

func TestWetHaulRecovery(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		t.Run(fmt.Sprint(quiet), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.works
			j := d.Jobs[1]
			f.questItem("done:"+j.Quest.After, 1)
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.questItem(j.Quest.Event, 1)
			if quiet {
				f.questItem("done:"+d.thrush.Quest.ID, 1)
				f.questItem(thrushQuiet, 1)
			}
			f.warp(f.place(worksCistern).point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "dragnet.json")}
			p.checkpoint("Old split")
			c.visit(worksCistern)
			replyPier(c, worksCistern, ":walk")
			if c.f.Marks[wetLine] != 0 || c.v.Combat || c.f.worksStation(&j, 1).Site != j.Steps[1].Site {
				c.fail("ordinary path lost after reload")
			}
			pierChoice(c, worksCistern, ":haul")
			p.checkpoint("Hauling")
			if !c.v.Combat || c.f.worksStation(&j, 1).Site != worksCistern {
				c.fail("lost the haul")
			}
			if quiet {
				if c.f.foe(d.thrush.Wing) != nil {
					c.fail("disturbed Saltwing")
				}
				for k := 0; k < 400 && c.v.Combat; k++ {
					c.fight()
				}
				if c.f.Marks[wetLine] != haulWon {
					c.fail("missing quiet haul")
				}
				p.checkpoint("Saved salvage")
				pierChoice(c, worksCistern, ":1:0")
				c.turn("reply:toll:" + worksCistern + ":1:0")
				if c.f.progress(j.Quest) != 2 {
					c.fail("repeated salvage")
				}
				return
			}
			c.input(fieldCommand{Go: true, point: point{X: 73, Z: 748}})
			for k := 0; k < 90 && c.v.Combat; k++ {
				c.tick("")
			}
			p.checkpoint("Lost net")
			if c.v.Combat || c.f.Marks[wetLine] != hauling || c.f.worksStation(&j, 1).Site != j.Steps[1].Site || c.f.canHaul() {
				c.fail("lost the quiet road")
			}
			for n := 1; n <= 2; n++ {
				s := j.Steps[n]
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
			}
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			if !c.f.done(j.Quest.ID) || c.f.Marks[wetLine] == haulWon {
				c.fail("failed to walk after the cut")
			}
		})
	}
}
