package main

import (
	"fmt"
	"os"
	"testing"
)

func TestEarnedDecoy(t *testing.T) {
	path := os.Getenv("KITHLANDS_DECOY_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_DECOY_REPLAY to the earned afterLightship save")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, path, name)
			if !p.f.done(diveFinal) || p.f.done(shelfWatch) || p.v.Level != 20 {
				t.Fatal("expected the earned Lightship return")
			}
			p.route("salt_out")
			pilotShelf(p, dir, side)
			pierChoice(p.campaign, shelfSail, ":cross")
			p.visit("shelf_inn")
			if side == 0 {
				p.turn("class:rook:ward")
				p.turn("class:mira:cleave")
				p.turn("swap:alden")
			}
			trialCheckpoint(p, dir)
			if p.f.Progress.Size != 1+2*side || p.f.Lineup[0] != "alden" {
				p.fail("wrong party size")
			}
			pilotDecoy(p, dir, side, save)
		})
	}
}

func pilotDecoy(p *pilgrimage, dir string, linked int, save func(string)) {
	c := p.campaign
	for _, id := range []string{woodWhale, shelfWhale, "wood_plumb", "wood_scions", "wood_head"} {
		if c.f.done(id) {
			c.fail("unexpected prior quest " + id)
		}
	}
	want := pilotDecoyCharts(p, dir, linked, save)
	c.visit(launchSlip)
	save("passages")
	gold, xp := c.f.Gold, c.f.Progress.XP
	for k, id := range landingIDs {
		if want&(1<<k) == 0 {
			if c.f.shelfPass(launchSlip, "launch:"+id) != "" {
				c.fail("sacrificed chart still works")
			}
			continue
		}
		pierChoice(c, launchSlip, ":launch:"+id)
		if !c.f.near(c.f.place(id)) {
			c.fail("wrong landing")
		}
		trialCheckpoint(p, dir)
		save(fmt.Sprintf("landing-%d", k))
		pierChoice(c, id, ":launch:"+launchSlip)
		if !c.f.near(c.f.place(launchSlip)) || gold != c.f.Gold || xp != c.f.Progress.XP {
			c.fail("repeat return reward")
		}
	}
}

func pilotDecoyCharts(p *pilgrimage, dir string, linked int, save func(string)) int {
	c := p.campaign
	start, kills, wipes := c.f.Elapsed, c.kills, c.wipes
	if c.f.launchMask() != 0 || c.f.foe(launchFoes[0]) != nil || c.f.foe(launchFoes[1]) != nil {
		c.fail("early launch")
	}
	for _, i := range []int{knockJob, decoyJob} {
		q := c.f.secondToll.shelf.Jobs[i].Quest
		c.acceptQuest(q.ID)
		for n := 0; n < q.Goal; n++ {
			s := c.f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n)+fmt.Sprint(k)) }
			switch {
			case i == knockJob && n == 1:
				press(1 - s.Correct)
				if c.f.progress(q) != n {
					c.fail("wrong bearing accepted")
				}
				trialCheckpoint(p, dir)
				c.visit(s.Site)
				save("bearing")
				press(s.Correct)
			case i == decoyJob && n == 1:
				c.visit(s.Site)
				save("decision")
				press(1)
				pierChoice(c, s.Site, ":"+c.f.shelfToken(i, n+1)+"1")
				if c.f.progress(q) != n || c.f.Marks[launchMode] != 0 {
					c.fail("cannot reconsider")
				}
				press(linked)
				trialCheckpoint(p, dir)
			case i == decoyJob && n == 2:
				c.input(fieldCommand{Formation: "spread"})
				c.visit(s.Site)
				save("ready")
				c.tick("reply:toll:" + s.Site + ":" + c.f.shelfToken(i, n) + "0")
				if c.f.Marks[launchActive] != 1+2*linked {
					c.fail("wrong engagement")
				}
				pilotLaunchFight(c, save, "first")
				trialCheckpoint(p, dir)
			case i == decoyJob && n == 3:
				if linked == 0 {
					if c.f.Marks[launchDown] != 1 || c.f.foe(launchFoes[1]) != nil {
						c.fail("hound joined early")
					}
					p.visit("shelf_inn")
					press(0)
					pilotLaunchFight(c, save, "second")
				}
				if c.f.Marks[launchDown] != 3 || c.f.progress(q) != n {
					c.fail("did not clear the slip")
				}
				press(0)
			default:
				press(s.Correct)
			}
			if c.f.progress(q) != n+1 || c.wipes > wipes {
				c.fail(fmt.Sprintf("stalled step %d of %s", n, q.ID))
			}
		}
		c.visit(q.NPC)
		if c.f.launchMask() != 0 {
			c.fail("early fare")
		}
		c.claim(q.ID)
		trialCheckpoint(p, dir)
	}
	want := 1 << c.f.shoalIndex(shelfNight)
	if linked == 1 {
		want = 3
	}
	if c.v.ShelfLaunch != want || c.kills-kills != 2 {
		c.fail("wrong launch or kills")
	}
	c.t.Logf("Launch party=%d spent=%.1fs kills=%d wipes=%d mask=%d", c.f.Progress.Size, c.f.Elapsed-start, c.kills-kills, c.wipes-wipes, want)
	return want
}

func pilotLaunchFight(c *campaign, save func(string), label string) {
	start, wipes := c.f.Elapsed, c.wipes
	for i := 0; i < 180 && c.f.Marks[launchActive] != 0 && c.wipes == wipes; i++ {
		if i == 2 {
			save(label)
		}
		if c.v.Combat {
			c.haulTurn()
		} else {
			c.tick("")
		}
	}
	c.t.Logf("Slip %s %.1fs low %v down %d", label, c.f.Elapsed-start, c.low, c.f.Marks[launchDown])
	if c.wipes > wipes || c.f.Marks[launchActive] != 0 {
		c.fail("slip wipe or reset")
	}
}

func TestShelfDecoyRecovery(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: t.TempDir() + "/decoy.json", trialDir: dir}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	for _, slot := range f.economy.GearSlots {
		base := f.classPiece(f.hero("alden"), slot.ID)
		item := f.rollLimitedItem(base.ID, 0, 0, 18)
		f.storeGear(item)
		f.commerce("equip:" + item.ID)
		if f.Equipment[len(f.Equipment)-1].OwnerID != "alden" {
			t.Fatal("cannot equip recovery control", slot.ID)
		}
	}
	f.rest(&f.Progress)
	f.questItem("done:"+diveFinal, 1)
	for _, j := range f.secondToll.shelf.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem("done:"+shelfKnock, 1)
	f.questItem(shelfNight, 2)
	f.questItem(shelfRope, 1)
	f.questItem("accepted:"+shelfDecoy, 1)
	q := f.secondToll.shelf.Jobs[decoyJob].Quest
	f.questItem(q.Event, 1)
	f.warpInFormation(f.place(launchSlip).point)
	trialCheckpoint(p, dir)
	press := func(n, k int) { pierChoice(c, launchSlip, ":"+c.f.shelfToken(decoyJob, n)+fmt.Sprint(k)) }
	press(1, 1)
	press(2, 0)
	trialCheckpoint(p, dir)
	if c.f.Marks[launchActive] != 3 || c.f.foe(launchFoes[0]) == nil || c.f.foe(launchFoes[1]) == nil {
		t.Fatal("lost linked patrol on reload")
	}
	c.tick("retreat")
	for i := 0; i < 24 && c.f.Marks[launchActive] != 0; i++ {
		c.tick("")
	}
	if c.f.Marks[launchActive] != 0 || c.f.Marks[launchDown] != 0 {
		c.fail("recall did not hold the slip")
	}
	c.f.warpInFormation(c.f.place(launchSlip).point)
	trialCheckpoint(p, dir)
	press(3, 1)
	press(1, 0)
	press(2, 1)
	if c.f.Marks[launchActive] != 2 || c.f.foe(launchFoes[0]) != nil {
		c.fail("failed to draw the hound alone")
	}
	c.f.graveyards = true
	if !c.f.fall() || c.f.Marks[launchActive] != 0 {
		c.fail("fall did not clear the slip")
	}
	pulse(c.f, fieldCommand{Action: "recovery:release"})
	pulse(c.f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, c.f, c.f.canReclaim)
	c.v = pulse(c.f, fieldCommand{Action: "recovery:reclaim"})
	if c.f.Afterlife != nil {
		c.fail("cannot recover at the slip")
	}
	p.visit("shelf_inn")
	trialCheckpoint(p, dir)
	press(3, 1)
	pilotLaunchFight(c, func(string) {}, "hound")
	trialCheckpoint(p, dir)
	if c.f.Marks[launchDown] != 2 || c.f.shelfStep(decoyJob, 3).Choices[0] != c.f.secondToll.shelf.Rudder.Call[0] {
		c.fail("wrong survivor after retry")
	}
	p.visit("shelf_inn")
	press(3, 0)
	pilotLaunchFight(c, func(string) {}, "collector")
	press(3, 0)
	pierChoice(c, landingIDs[1], ":"+c.f.shelfToken(decoyJob, 4)+"0")
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if c.v.ShelfLaunch != 2 || c.f.launchPass(launchSlip, landingIDs[0]) || !c.f.launchPass(launchSlip, landingIDs[1]) {
		c.fail("east landing unavailable")
	}
}
