package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func saveBreach(c *campaign, stage string) {
	if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
		if err := c.f.writeSave(filepath.Join(out, stage+".json"), os.Link); err != nil {
			c.t.Fatal(err)
		}
	}
}

func TestBreach(t *testing.T) {
	dir := trialBandDir(t)
	for i, name := range []string{"ledger", "amnesty"} {
		t.Run(name, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100, walkQuests: true}, path: filepath.Join(t.TempDir(), "twin.json")}
			c := p.campaign
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[19] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.shoals
			f.questItem("done:"+diveFinal, 1)
			f.questItem(diveRuling, i+1)
			for _, j := range d.Jobs[:10] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			q := d.breach.Quest
			f.questItem("accepted:"+q.ID, 1)
			f.warpInFormation(f.place(d.breach.Dock).point)
			trialCheckpoint(p, dir)
			dock := d.breach.Dock
			moor := d.Launch.Return.Site
			pierChoice(c, dock, []string{":breach:west", ":breach:east"}[i])
			checkLaunchShorePin(p)
			mintGuide(p, q.ID, d.Launch.Cargo[i].Deliver.Site, true)
			pierChoice(c, moor, ":breach:back")
			checkLandedPin(p)
			c.turn("pin:" + q.ID)
			if c.v.Launch != nil || c.f.progress(q) != 1 {
				c.fail("lost mooring")
			}
			pierChoice(c, dock, ":breach:resume")
			if i == 0 {
				walkShore(c, []point{{-15, 1560}, {-2, 1560}})
			} else {
				for _, cmd := range []fieldCommand{{DZ: 1}, {DX: 1}, {DZ: -1}} {
					for range 6 {
						c.input(cmd)
					}
				}
			}
			trialCheckpoint(p, dir)
			if c.v.Launch == nil || c.v.Launch.Risk != 100 || c.v.Launch.Shelter == nil {
				c.fail("lost distress")
			}
			pierChoice(c, d.Launch.Cargo[i].Shelter.Site, ":breach:brace")
			pierChoice(c, d.Launch.Cargo[i].Deliver.Site, []string{":breach:iska", ":breach:nerin"}[i])
			trialCheckpoint(p, dir)
			if c.f.progress(q) != 2 || c.v.Launch == nil {
				c.fail("lost first twin")
			}
			pierChoice(c, d.Launch.Cargo[1-i].Deliver.Site, []string{":breach:iska", ":breach:nerin"}[1-i])
			trialCheckpoint(p, dir)
			if c.f.progress(q) != 3 || c.v.Launch == nil {
				c.fail("lost second twin")
			}
			c.visit(moor)
			if c.v.Launch.Risk >= 100 {
				replyPier(c, moor, ":breach:back")
				trialCheckpoint(p, dir)
				pierChoice(c, dock, ":breach:resume")
				if c.v.Launch == nil || c.v.Launch.Shelter == nil || c.f.progress(q) != 3 {
					c.fail("lost return distress")
				}
				pierChoice(c, d.Launch.Cargo[1-i].Shelter.Site, ":breach:brace")
				c.visit(moor)
			}
			replyPier(c, moor, ":breach:land")
			if c.f.breachWing() != i || c.f.progress(q) != 4 {
				c.fail("wrong landing")
			}
			winch := d.breach.Winch[i]
			pierChoice(c, winch, ":breach:fight")
			if !c.v.Combat || c.f.foe(breachCrew[2*i]).Stun <= 0 {
				c.fail("missing snare")
			}
			c.input(fieldCommand{Go: true, point: c.f.place(dock).point})
			for k := 0; k < 80 && c.v.Combat; k++ {
				c.tick("")
			}
			if c.f.Marks[breachWatch] != 0 || c.f.progress(q) != 4 {
				c.fail("no retreat")
			}
			trialCheckpoint(p, dir)
			pierChoice(c, winch, ":breach:fight")
			if !c.v.Combat {
				c.fail("cannot retry")
			}
		})
	}
}

func TestBreachMint(t *testing.T) {
	src := os.Getenv("KITHLANDS_BREACH_MINT")
	if src == "" {
		t.Skip("requires a trial Mint trio")
	}
	dir := trialBandDir(t)
	p := trialMintRoad(t, src, dir, 3)
	p.continuous, p.skipBunks = true, true
	p.pressure = &partyPressure{}
	p.roles = &roadRoles{}
	p.roadOrders("preset")
	p.fittings = &trialFittings{compare: true, wearers: roadWearers(true)}
	pilotShoalRoute(p, dir, 1, nil, "", breachQuest)
}

func pilotBreachCourse(c *campaign, i int, back bool) {
	points := []point{{0, 1573}, {-22.5, 1573}, {-22.5, 1561}, {-48.5, 1561}, {-48.5, 1573}, {-58, 1573}}
	if i == 1 {
		points = []point{{0, 1573}, {18.5, 1573}, {18.5, 1561}, {31, 1561}, {31, 1573}, {44.5, 1573}, {44.5, 1561}, {58, 1561}}
	}
	if back {
		slices.Reverse(points)
	}
	for _, to := range points {
		if c.f.anchor().dist(to) < .5 {
			continue
		}
		c.input(fieldCommand{Go: true, point: to})
		for k := 0; k < 120 && len(c.f.path) > 0; k++ {
			c.tick("")
		}
		c.tick("")
		if c.f.anchor().dist(to) > .6 || c.v.Launch == nil || c.v.Launch.Risk != 0 {
			c.fail(fmt.Sprintf("unsafe course at %v expected %v risk=%d", c.f.anchor(), to, c.f.Marks[provingRisk]))
		}
	}
}

func TestEarnedBreach(t *testing.T) {
	src := os.Getenv("KITHLANDS_BREACH_POST")
	if src == "" {
		t.Skip("requires a trial Cod’s End trio")
	}
	dir := trialBandDir(t)
	for i, mode := range []string{"locker", "belt", "passive", "direct"} {
		t.Run(mode, func(t *testing.T) {
			p := trialMintRoad(t, src, dir, 3)
			c := p.campaign
			f := c.f
			p.skipBunks = true
			d := f.secondToll.shoals.breach
			q := d.Quest
			if !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] != 0 {
				t.Fatal("expected a newly returned Cod’s End crew")
			}
			start, xp, gold, limit := f.Elapsed, f.Progress.XP, f.Gold, f.bagLimit(companyBag, 0)
			defer func() {
				t.Logf("Breach %s %.1fs min=%d downs=%d wipes=%d regular_kills=%d potions=%d XP=%d gold=%d", mode, c.f.Elapsed-start, c.low, c.downs, c.wipes, c.kills, c.potionsTaken, c.f.Progress.XP-xp, c.f.Gold-gold)
			}()
			if mode != "direct" {
				c.acceptQuest(q.ID)
				first := i % 2
				c.visit(d.Dock)
				saveBreach(c, mode+"-davit")
				replyPier(c, d.Dock, []string{":breach:west", ":breach:east"}[first])
				for _, side := range []int{first, 1 - first} {
					pilotBreachCourse(c, side, false)
					site := f.secondToll.shoals.Launch.Cargo[side].Deliver.Site
					c.visit(site)
					saveBreach(c, fmt.Sprintf("%s-twin%d", mode, side))
					replyPier(c, site, []string{":breach:iska", ":breach:nerin"}[side])
					pilotBreachCourse(c, side, true)
				}
				pierChoice(c, f.secondToll.shoals.Launch.Return.Site, ":breach:land")
				if f.progress(q) != 4 || c.v.Launch != nil {
					c.fail("not ashore")
				}
				for n := 4; n < 6; n++ {
					side := f.breachWing()
					site := d.Winch[side]
					c.visit(site)
					saveBreach(c, fmt.Sprintf("%s-winch%d", mode, side))
					replyPier(c, site, ":breach:fight")
					if !c.v.Combat || f.Marks[breachWatch] != 3<<(side*2) {
						c.fail("missing linked opponents")
					}
					since := f.Elapsed
					for k := 0; k < 600 && c.v.Combat; k++ {
						if mode == "passive" {
							c.tick("")
						} else {
							c.fight()
						}
					}
					t.Logf("Breach wing %d snared=%v %.1fs hp=%v", side, side == first, f.Elapsed-since, f.Progress.HP)
					if mode == "passive" && c.wipes > 0 {
						if f.Marks[breachWatch] != 0 || f.progress(q) != n {
							c.fail("failed to preserve cleared winch")
						}
						return
					}
					if f.progress(q) != n+1 || f.Marks[breachWatch] != 0 || c.wipes != 0 {
						c.fail("failed to clear winch")
					}
				}
				if mode == "passive" {
					return
				}
				c.visit(d.Dock)
				saveBreach(c, mode+"-choice")
				replyPier(c, d.Dock, ":breach:"+mode)
				if f.progress(q) != q.Goal || f.bagLimit(companyBag, 0) != limit {
					c.fail("wrong settlement stage")
				}
				f.breachReply(d.Dock, ":breach:locker")
				f.breachReply(d.Dock, ":breach:belt")
				if f.Marks[breachFate] != i+1 {
					c.fail("resolution replayed")
				}
				c.visit(q.NPC)
				if i == 0 {
					c.claim(q.ID)
					limit += d.Spaces
				} else {
					p.turnInFitting(q, 1)
				}
				saveBreach(c, mode+"-paid")
				trialCheckpoint(p, dir)
				if !c.f.done(q.ID) || c.f.bagLimit(companyBag, 0) != limit || (c.f.PaidQuests[q.ID].GearID != "") != (i == 1) || c.f.Progress.XP != xp {
					c.fail("lost resolution")
				}
			}
			pierChoice(c, shoalCoast, ":cross")
			if !c.f.near(c.f.place("salt_out")) {
				c.fail("lost regular crossing")
			}
		})
	}
}

func TestEarnedReturnRescue(t *testing.T) {
	src := os.Getenv("KITHLANDS_TWIN_LAUNCH")
	if src == "" {
		t.Skip("requires earned trio crossings from TestEarnedLaunch")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"west", "east"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(src, fmt.Sprintf("boat%d-board.json", i)), name)
			c := p.campaign
			d := &p.f.secondToll.shoals
			post, q := d.Jobs[9].Quest, d.breach.Quest
			start, xp, limit := p.f.Elapsed, p.f.Progress.XP, p.f.bagLimit(companyBag, 0)
			pilotBreachCourse(c, i, false)
			pilotReturnRescue(p, dir, i, start, save)
			c.visit(post.NPC)
			c.claim(post.ID)
			if i == 0 {
				c.claim(q.ID)
				limit += d.breach.Spaces
			} else {
				p.turnInFitting(q, 1)
			}
			trialCheckpoint(p, dir)
			if !p.f.done(post.ID) || !p.f.done(q.ID) || p.f.bagLimit(companyBag, 0) != limit || (p.f.PaidQuests[q.ID].GearID != "") != (i == 1) || p.f.Progress.XP-xp+p.f.roadCredit(post.ID) != post.XP {
				c.fail("lost payment")
			}
			save("paid")
			t.Logf("Both jobs %.1fs, %d XP, min HP %d%%, downs %d", p.f.Elapsed-start, p.f.Progress.XP, c.low, c.downs)
			pierChoice(c, shoalCoast, ":cross")
			if !c.f.near(c.f.place("salt_out")) || c.v.Guidance != "shoal_hold" {
				c.fail("lost route to Aster")
			}
			mintGuide(p, "shoal_hold", lightFerry, false)
			c.visit("salt_out")
			if !c.f.near(c.f.place("salt_back")) || c.v.Guidance != "shoal_hold" {
				c.fail("lost route after returning to Saltglass")
			}
			mintGuide(p, "shoal_hold", "salt_back", false)
		})
	}
}

func TestReturnRescuePutIn(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100, walkQuests: true}, path: filepath.Join(t.TempDir(), "run.json")}
	c := p.campaign
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.shoals
	post, q := d.Jobs[9].Quest, d.breach.Quest
	f.questItem("done:"+diveFinal, 1)
	for _, j := range d.Jobs[:9] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem("accepted:"+post.ID, 1)
	f.questItem(post.Event, 1)
	f.warpInFormation(f.place(shoalCoast).point)
	trialCheckpoint(p, dir)
	pierChoice(c, shoalCoast, ":1:1:0")
	pierChoice(c, shoalCoast, ":2:0:0")
	f = c.f
	cargo := f.provingCargo()
	f.Marks[provingRisk] = 10000
	if len(f.launchStep().Choices) != 1 || f.launchStep().Site != cargo.Shelter.Site {
		t.Fatal("lost tender")
	}
	pierChoice(c, cargo.Shelter.Site, ":2:0:0")
	f.Progress.Size = 1
	if len(f.launchStep().Choices) != 1 {
		t.Fatal("solo rescue offer")
	}
	f.Progress.Size = 3
	pierChoice(c, cargo.Deliver.Site, ":2:1:0")
	if f.Marks[provingReceipt] != 2 || f.Marks[provingCover] != 0 || f.progress(q) != 2 {
		t.Fatal("lost assisted receipt or carried cover forward")
	}
	trialCheckpoint(p, dir)
	moor := d.Launch.Return.Site
	pierChoice(c, moor, ":breach:back")
	if c.f.progress(post) != 3 || c.f.progress(q) != 2 || c.f.Marks[provingRun] != 0 {
		t.Fatal("wrong early landing progress")
	}
	c.visit(post.NPC)
	c.claim(post.ID)
	trialCheckpoint(p, dir)
	pierChoice(c, d.breach.Dock, ":breach:resume")
	if c.v.Launch == nil || !c.v.Launch.Boating || !c.f.done(post.ID) || c.f.progress(q) != 2 || c.f.Marks[provingReceipt] != 2 {
		t.Fatal("lost first twin on resume")
	}
}

func pilotReturnRescue(p *pilgrimage, dir string, i int, start float64, save func(string)) {
	c := p.campaign
	d := &p.f.secondToll.shoals
	post, q := d.Jobs[9].Quest, d.breach.Quest
	if save == nil {
		save = p.saveMintGuide
	}
	site := d.Launch.Cargo[i].Deliver.Site
	c.visit(site)
	save("rescue")
	replyPier(c, site, fmt.Sprintf(":2:1:%d", p.f.shoalToken()))
	c.tick("reply:toll:" + site + ":2:1:0")
	if p.f.progress(q) != 2 || p.f.progress(post) != 2 || !p.f.returningWithTwins() || p.v.Pinned != q.ID {
		c.fail("missing first passenger")
	}
	trialCheckpoint(p, dir)
	other := d.Launch.Cargo[1-i].Deliver.Site
	mintGuide(p, q.ID, other, true)
	pilotBreachCourse(c, i, true)
	pilotBreachCourse(c, 1-i, false)
	pierChoice(c, other, []string{":breach:nerin", ":breach:iska"}[i])
	pilotBreachCourse(c, 1-i, true)
	pierChoice(c, d.Launch.Return.Site, ":breach:land")
	if p.v.Launch != nil || p.f.progress(q) != 4 || p.f.progress(post) != 3 || p.f.Marks[provingReceipt] != 1 {
		c.fail("missing rescue licence")
	}
	save("ashore")
	c.t.Logf("Twin landing %.1fs, %d XP", p.f.Elapsed-start, p.f.Progress.XP)
	for n := 4; n < 6; n++ {
		wing := p.f.breachWing()
		pierChoice(c, d.breach.Winch[wing], ":breach:fight")
		if !c.v.Combat || (p.f.foe(breachCrew[2*wing]).Stun > 0) != (wing == i) {
			c.fail("wrong snare")
		}
		for k := 0; k < 600 && c.v.Combat; k++ {
			c.fight()
		}
		if p.f.progress(q) != n+1 || c.wipes > 0 {
			c.fail("failed to clear winch")
		}
	}
	pierChoice(c, d.breach.Dock, []string{":breach:locker", ":breach:belt"}[i])
	save("twins")

}
