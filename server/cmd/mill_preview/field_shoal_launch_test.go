package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func pilotLaunch(p *pilgrimage, save func(string)) {
	c := p.campaign
	f := c.f
	d := &f.secondToll.shoals.Launch
	cargo := f.provingCargo()
	q := f.secondToll.shoals.Jobs[9].Quest
	if c.v.Launch == nil || c.v.Launch.Boating || f.Marks[provingRun] != provingOut {
		c.fail("missing boat offer")
	}
	start := f.Elapsed
	answer := func(site string) {
		mintGuide(p, q.ID, site, true)
		pierChoice(c, site, fmt.Sprintf(":2:0:%d", f.shoalToken()))
	}
	answer(shoalCoast)
	if c.v.Launch == nil || !c.v.Launch.Boating || f.rider != "" {
		c.fail("missing launch")
	}
	if save != nil {
		save("board")
	}
	waypoints := []point{{0, 1573}, {-22.5, 1573}, {-22.5, 1561}, {-48.5, 1561}, {-48.5, 1573}, {-58, 1573}}
	if f.Marks[shoalFirst] == 2 {
		waypoints = []point{{0, 1573}, {18.5, 1573}, {18.5, 1561}, {31, 1561}, {31, 1573}, {44.5, 1573}, {44.5, 1561}, {58, 1561}}
	}
	for i, to := range waypoints {
		if i == 0 {
			for k := 0; k < 40 && f.anchor().Z < to.Z-.2; k++ {
				c.input(fieldCommand{DZ: 1})
			}
		} else {
			c.input(fieldCommand{Go: true, point: to})
			for k := 0; k < 120 && len(f.path) > 0; k++ {
				c.tick("")
			}
		}
		c.tick("")
		if f.anchor().dist(to) > .6 || c.v.Launch == nil || c.v.Launch.Risk != 0 {
			c.fail(fmt.Sprintf("bad course at %v expected %v risk=%d", f.anchor(), to, f.Marks[provingRisk]))
		}
		if save != nil && i == 2 {
			save("crossing")
		}
	}
	if c.matchingRescues() {
		pilotReturnRescue(p, p.trialDir, f.shoalIndex(shoalFirst), start, nil)
		return
	}
	answer(cargo.Deliver.Site)
	if c.v.Launch == nil || !c.v.Launch.Delivered {
		c.fail("passenger still aboard")
	}
	if save != nil {
		save("ferry")
	}
	answer(d.Return.Site)
	if c.v.Launch != nil || !f.near(f.place(shoalCoast)) || f.progress(q) != 3 || f.Marks[provingReceipt] != 1 {
		c.fail("missing delivery stamp")
	}
	c.t.Logf("Launch cargo=%d elapsed=%.1fs", f.Marks[shoalFirst], f.Elapsed-start)
}

func TestEarnedLaunch(t *testing.T) {
	source := os.Getenv("KITHLANDS_LAUNCH_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_LAUNCH_REPLAY to an earned post-reef save before the eel")
	}
	dir := trialBandDir(t)
	for side := range 2 {
		name := fmt.Sprintf("boat%d", side)
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, source, name)
			c, f := p.campaign, p.f
			j := f.secondToll.shoals.Jobs[9]
			if !f.done("shoal_reef") || f.progress(j.Quest) != 0 || f.done(j.Quest.ID) {
				c.fail("expected an earned start to Beck’s licence")
			}
			pierChoice(c, j.Steps[0].Site, ":0:0:0")
			c.visit(shoalCoast)
			save("coast")
			replyPier(c, shoalCoast, fmt.Sprintf(":1:%d:0", side))
			pilotLaunch(p, save)
			c.visit(j.Quest.NPC)
			save("stamped")
			xp, gold := f.Progress.XP, f.Gold
			c.claim(j.Quest.ID)
			if !f.done(j.Quest.ID) || f.Gold != gold+j.Quest.Gold || f.Progress.XP-xp+f.roadCredit(j.Quest.ID) != j.Quest.XP {
				c.fail("licence still waiting")
			}
			save("paid")
			c.tick("reply:toll:" + f.secondToll.shoals.Launch.Return.Site + ":2:0:0")
			if f.progress(j.Quest) != 3 || f.Gold != gold+j.Quest.Gold || f.Progress.XP-xp+f.roadCredit(j.Quest.ID) != j.Quest.XP {
				t.Fatal("duplicate approval")
			}
		})
	}
}

func checkLaunchShorePin(p *pilgrimage) {
	p.t.Helper()
	d := &p.f.secondToll.shoals
	p.turn("pin:" + d.bolts.Quest.ID)
	moor := d.Launch.Return.Site
	mintGuide(p, d.bolts.Quest.ID, moor, false)
	if p.v.Pinned != d.bolts.Quest.ID || !slices.Contains(p.v.Available, moor) || !p.f.onLaunch(p.f.anchor()) {
		p.fail("launch pin did not mark an accessible mooring")
	}
}

func checkLandedPin(p *pilgrimage) {
	p.t.Helper()
	q := p.f.secondToll.shoals.bolts.Quest
	mintGuide(p, q.ID, q.NPC, true)
	if p.v.Pinned != q.ID || p.f.onLaunch(p.f.anchor()) {
		p.fail("shore errand not restored after landing")
	}
}

func TestLaunchRecovery(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"meal", "stretcher", "legacy"} {
		t.Run(mode, func(t *testing.T) {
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
			q := d.Jobs[9].Quest
			f.questItem("done:"+diveFinal, 1)
			for _, j := range d.Jobs[:9] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			f.questItem("mount:alden", 1)
			f.warpInFormation(f.place(shoalCoast).point)
			if mode == "legacy" {
				f.questItem(q.Event, 1)
				f.questItem(shoalFirst, 1)
				trialCheckpoint(p, dir)
				s := d.Jobs[9].Steps[2]
				mintGuide(p, q.ID, s.Site, true)
				pierChoice(c, s.Site, ":2:0:0")
				if c.f.progress(q) != 3 || c.v.Launch != nil || c.f.Marks[provingReceipt] != 0 {
					t.Fatal("lost old stamp")
				}
				return
			}
			trialCheckpoint(p, dir)
			side := 0
			if mode == "stretcher" {
				side = 1
			}
			pierChoice(c, shoalCoast, fmt.Sprintf(":1:%d:0", side))
			moor := d.Launch.Return.Site
			pierChoice(c, shoalCoast, ":2:0:0")
			checkLaunchShorePin(p)
			mintGuide(p, q.ID, c.f.provingCargo().Deliver.Site, true)
			pierChoice(c, moor, ":launch:back")
			checkLandedPin(p)
			c.turn("pin:" + q.ID)
			if c.v.Launch == nil || c.v.Launch.Boating || c.f.progress(q) != 2 {
				c.fail("lost return to shore")
			}
			c.tick("mount:ride:alden")
			pierChoice(c, shoalCoast, ":2:0:0")
			c.tick("mount:ride:alden")
			if c.f.rider != "" || !c.v.Launch.Boating {
				c.fail("mounted at sea")
			}
			if mode == "meal" {
				walkShore(c, []point{{-15, 1560}, {-2, 1560}})
			} else {
				for _, cmd := range []fieldCommand{{DZ: 1}, {DX: 1}, {DZ: -1}} {
					for range 6 {
						c.input(cmd)
					}
				}
			}
			cargo := c.f.provingCargo()
			if c.v.Launch.Risk != 100 || c.v.Launch.Shelter == nil {
				c.fail(fmt.Sprintf("lost risk %+v", c.v.Launch))
			}
			trialCheckpoint(p, dir)
			if c.v.Launch == nil || c.v.Launch.Risk != 100 || c.f.progress(q) != 2 {
				c.fail("lost distressed load")
			}
			mintGuide(p, q.ID, cargo.Shelter.Site, true)
			pierChoice(c, cargo.Shelter.Site, ":2:0:0")
			if c.v.Launch.Risk != 0 || c.v.Launch.Shelter != nil {
				c.fail("failed repair")
			}
			pierChoice(c, cargo.Deliver.Site, ":2:0:0")
			trialCheckpoint(p, dir)
			if c.v.Launch == nil || !c.v.Launch.Delivered {
				c.fail("wrong return state")
			}
			c.tick("retreat")
			for i := 0; i < 24 && c.f.onLaunch(c.f.anchor()); i++ {
				c.tick("")
			}
			if c.v.Launch != nil || c.f.onLaunch(c.f.anchor()) {
				c.fail("launch followed recall")
			}
			c.f.warpInFormation(c.f.place(shoalCoast).point)
			c.tick("")
			mintGuide(p, q.ID, shoalCoast, true)
			pierChoice(c, shoalCoast, ":2:0:0")
			if !c.f.near(c.f.place(cargo.Deliver.Site)) || c.v.Launch == nil || !c.v.Launch.Delivered {
				c.fail("recall lost the empty boat")
			}
			pierChoice(c, moor, ":2:0:0")
			if c.v.Launch != nil || c.f.progress(q) != 3 || c.f.Marks[provingReceipt] != 2 {
				c.fail("missing recovered cargo")
			}
			c.visit(q.NPC)
			c.claim(q.ID)
			pierChoice(c, shoalCoast, ":cross")
			pierChoice(c, lightFerry, ":cross")
			c.acceptQuest(d.Jobs[11].Quest.ID)
			pierChoice(c, c.f.shoalStep(11, 0).Site, ":0:1:0")
			if c.f.Marks[unloadStage] != 1 {
				c.fail("lost full deckhand shift")
			}
		})
	}
}
