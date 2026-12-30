package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedSeamRoad(t *testing.T) {
	out := os.Getenv("KITHLANDS_SEAM_ROAD")
	if out == "" {
		t.Skip("set a new proof directory and both earned Mint inputs")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p := trialMintRoad(t, os.Getenv([]string{"KITHLANDS_MATCHED_SOLO", "KITHLANDS_MATCHED_TRIO"}[side]), dir, side*2+1)
			c := p.campaign
			p.continuous, p.skipBunks = true, true
			if side == 1 {
				p.roadOrders("preset")
				p.fittings = roadFittings(true)
			}
			f := p.f
			start := f.Elapsed
			if f.wild.Reach.inside(f.anchor()) {
				p.route("salt_back", "sun_back")
			}
			p.visit("camp")
			if !f.hasProfession("Tailoring") {
				p.turn("trade:learn:Tailoring")
			}
			if !f.hasProfession("Tailoring") {
				c.fail("no Tailoring slot")
			}
			for n := 0; n < 3 && f.tradeLevel("Tailoring") < 2; n++ {
				p.route("market", "buy:flax", "buy:mint", "bench", "make:guild_flaxlinen")
			}
			if f.tradeLevel("Tailoring") < 2 {
				c.fail("could not train")
			}
			t.Logf("Tailoring %s rank %d in %.1fs", name, f.tradeLevel("Tailoring"), f.Elapsed-start)
			pilotShoals(p, dir, side)
			pierChoice(c, lightFerry, ":cross")
			if f != p.f || !f.done("shoal_post") || p.wipes != 0 {
				c.fail("lost crossing")
			}
			if err := f.save(filepath.Join(out, name+".json")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func pilotSeamStop(p *pilgrimage, dir string, i int, plan string) {
	c := p.campaign
	c.t.Helper()
	d := c.f.secondToll.shoals.seam
	q := d.Quest
	snap := func(label string) {
		if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
			if err := c.f.save(filepath.Join(out, plan+"-"+label+".json")); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	start := c.f.Elapsed
	switch i {
	case 11:
		c.acceptQuest(q.ID)
		mintGuide(p, q.ID, d.Hem, true)
		c.visit(d.Hem)
		snap("hem")
		replyPier(c, d.Hem, ":hem:one")
		replyPier(c, d.Hem, ":hem:two")
	case 12:
		mintGuide(p, q.ID, d.Bale, true)
		pierChoice(c, d.Bale, ":hem:bale")
	case 13:
		mintGuide(p, q.ID, d.Bench, true)
		c.visit(d.Bench)
		before := c.f.count(d.Roll)
		c.turn("make:" + d.Recipe)
		if c.f.count(d.Roll) != before+1 {
			c.fail("no new linen")
		}
		mintGuide(p, q.ID, d.Light, true)
		c.visit(d.Light)
		snap("cut")
		replyPier(c, d.Light, ":hem:"+plan)
		if c.f.count(d.Roll) != before || c.f.Marks[sailCut] == 0 {
			c.fail("failed to stitch")
		}
		trialCheckpoint(p, dir)
	case 14:
		mintGuide(p, q.ID, d.Light, true)
		c.visit(d.Light)
		snap("read")
		replyPier(c, d.Light, ":hem:wrong")
		replyPier(c, d.Light, ":hem:signal")
		saved := false
		for n := 0; n < 120 && c.v.Combat; n++ {
			if e := c.f.foe(lightThief); e != nil && e.Cast != "" && !saved {
				snap("thief")
				saved = true
			}
			c.haulTurn()
		}
		if c.wipes != 0 || c.f.progress(q) != 4 {
			c.fail("did not reveal thief")
		}
		trialCheckpoint(p, dir)
		c.visit(d.Light)
		snap("boats")
		replyPier(c, d.Light, ":hem:decoy")
		replyPier(c, d.Light, ":hem:boat")
		xp, gold := c.f.Progress.XP, c.f.Gold
		c.visit(q.NPC)
		snap("home")
		c.claim(q.ID)
		if !c.f.done(whiteSeam) || c.f.Progress.XP != xp || c.f.Gold != gold {
			c.fail("unearned seam reward")
		}
	}
	c.t.Logf("SEAM step %d in %.1fs, level %d", i, c.f.Elapsed-start, c.v.Level)
}

func TestEarnedWhiteSeam(t *testing.T) {
	root := os.Getenv("KITHLANDS_SEAM")
	if root == "" {
		t.Skip("requires earned landings from TestEarnedSeamRoad")
	}
	dir := trialBandDir(t)
	g := trialGame20(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			plan := []string{"hood", "flag"}[side]
			t.Setenv("KITHLANDS_SEAM_CUT", plan)
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+".json"), name)
			p.prepared, p.provisioned = true, true
			p.pressure = &partyPressure{}
			p.roles = &roadRoles{}
			if side == 1 {
				p.roadOrders("preset")
				p.fittings = roadFittings(true)
			}
			start := p.f.Elapsed
			pilotLightshipEnd(p, dir, side, func() {})
			if p.f.Marks[sailCut] != side+1 || !p.f.done(whiteSeam) || !p.f.done("shoal_light") || p.wipes != 0 {
				p.fail("lost sail")
			}
			save("returned")
			t.Logf("SEAM %s complete in %.1fs low %d, downs %d", name, p.f.Elapsed-start, p.low, p.downs)
		})
	}
}

func TestWhiteSeam(t *testing.T) {
	f := marchingTrio(t)
	if f.secondToll.shoals.seam != nil {
		t.Fatal("early seam offer")
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "seam.json")}
	trialCheckpoint(p, trialBandDir(t))
	f = p.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.shoals.seam
	q := d.Quest
	f.questItem("done:"+q.After, 1)
	f.schoolAction("learn:Tailoring")
	if len(f.whiteSeamBook(nil)) != 0 {
		t.Fatal("premature offer")
	}
	f.practice(d.Trade, 5)
	if len(f.whiteSeamBook(nil)) != 1 {
		t.Fatal("missing trained tailor")
	}
	f.questItem("accepted:"+q.ID, 1)
	f.questItem("done:shoal_hold", 1)
	f.questItem("done:shoal_rig", 1)
	f.questItem(q.Event, 1)
	f.give(d.Roll, 1)
	f.warp(f.place(d.Bale).point)
	count := f.count(d.Fiber)
	f.seamReply(d.Bale, "hem:bale")
	f.seamReply(d.Bale, "hem:bale")
	if f.count(d.Fiber) != count+1 || f.sailReady(d) {
		t.Fatal("repeated bale or old linen")
	}
	f.questItem("craft:"+d.Recipe, 1)
	f.warp(f.place(d.Light).point)
	f.Leader = 1
	f.seamReply(d.Light, "hem:hood")
	if f.Marks[sailCut] != 0 {
		t.Fatal("untrained stitch")
	}
	f.Leader = 0
	rank := f.tradeXP(d.Trade)
	f.seamReply(d.Light, "hem:hood")
	f.seamReply(d.Light, "hem:flag")
	if f.Marks[sailCut] != 1 || f.count(d.Roll) != 0 || f.tradeXP(d.Trade) <= rank {
		t.Fatal("repeat cut or no practice")
	}
	f.seamReply(d.Light, "hem:signal")
	if f.foe(lightThief) != nil {
		t.Fatal("opened before tiller")
	}
	f.questItem("done:shoal_tiller", 1)
	f.seamReply(d.Light, "hem:signal")
	e := f.foe(lightThief)
	if e == nil {
		t.Fatal("thief absent")
	}
	f.hit(e, 0, 10000, "attack")
	f.seamDown(e)
	if f.progress(q) != 4 {
		t.Fatal("skipped identifying boat")
	}
	f.seamReply(d.Light, "hem:decoy")
	if f.progress(q) != 4 {
		t.Fatal("wrong boat")
	}
	f.seamReply(d.Light, "hem:boat")
	f.questItem("done:"+q.ID, 1)
	f.Marks[lightGuards], f.Marks[lightPending] = 3, 3
	for _, id := range []string{eastSlinger, westMastiff} {
		f.revivePatrol(id)
		i, e := f.liveFoe(id)
		f.warp(e.point.add(point{X: 4}))
		for j := range f.Progress.Size {
			f.Members[j] = f.anchor()
		}
		s := f.world.Patrols[i].Opener
		aim := f.anchor()
		for cut := 0; cut <= 2; cut++ {
			f.Marks[sailCut] = cut
			active := id == eastSlinger && cut == 1 || id == westMastiff && cut == 2
			if (s.Warning != f.currentPatrol(i).Opener.Warning) != active {
				t.Fatalf("misleading %s choice %d", id, cut)
			}
			if id == eastSlinger && (f.volleyTarget(e, s) < 0) != active {
				t.Fatal("rear shot", cut)
			}
			if id == westMastiff && (f.sailAim(e, aim) != aim) != active {
				t.Fatal("lure", cut)
			}
		}
	}
	f.questItem("done:shoal_light", 1)
	if f.whiteSeamBook(nil)[0].Benefit != d.Legacy {
		t.Fatal("late guard promise")
	}
}
