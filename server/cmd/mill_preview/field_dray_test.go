package main

import (
	"os"
	"path/filepath"
	"testing"
)

func sledWalk(c *campaign, to point) {
	c.t.Helper()
	for range 200 {
		if c.v.Combat {
			c.fight()
			continue
		}
		if c.f.anchor().dist(to) < .2 {
			return
		}
		eliteWalk(c, to)
	}
	c.fail("stalled in the snow")
}

func checkSled(c *campaign, stage int, braked bool) {
	c.t.Helper()
	row := c.utilityRow(drayJob)
	v := c.v.Dray
	if v == nil || v.Stage != stage || v.Reset != braked || row.Beacon == nil || row.Beacon.ID != "dray_brace" || row.Beacon.point != v.point {
		c.t.Fatalf("missing shelter %d brake %t at %v: target %+v action %s beacon %+v status %s", stage, braked, c.f.anchor(), v, row.Action, row.Beacon, c.f.Progress.Message)
	}
}

func pilotMedicineSled(p *pilgrimage) {
	c := p.campaign
	j := c.f.secondToll.cargo.Jobs[3]
	q := j.Quest
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	save := func(label string) {
		if dir := os.Getenv("KITHLANDS_SLED_SAVES"); dir != "" {
			if err := c.f.writeSave(filepath.Join(dir, label+".json"), os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	c.acceptQuest(q.ID)
	c.visit(j.Step.Site)
	save("offer")
	replyPier(c, j.Step.Site, ":sled")
	checkSled(c, 1, false)
	save("start")
	for n := 1; n <= 3; n++ {
		checkSled(c, n, false)
		if n == 2 {
			save("middle")
		}
		sledWalk(c, c.v.Dray.point)
	}
	if c.f.progress(q) != q.Goal || c.v.Dray != nil || c.f.Marks[draySafe] != 1 || c.f.Marks[cargoDefense] != 0 {
		c.fail("sled did not reach the carter")
	}
	p.checkpoint("Medicine by sled")
	c.visit(q.NPC)
	save("ready")
	before := c.f.count(j.Item)
	c.claim(q.ID)
	p.checkpoint("Winter delivery")
	if c.f.count(j.Item) != before+1 || !c.f.done(q.ID) || c.f.questAction("quest:"+q.ID) {
		c.fail("wrong sled claim")
	}
	c.t.Logf("Sled receipt %s %.1fs XP %d to %d kills %d %s x1", q.ID, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, j.Item)
}

func stagedDray(t *testing.T, team bool) *campaign {
	setup := fresh
	if team {
		setup = marchingTrio
	}
	f := setup(t)
	f.openSchool()
	jobs := f.secondToll.cargo.Jobs
	j := jobs[3]
	f.awardXP(f.rules.Levels[j.Quest.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(j.Quest.NPC).point)
	for _, prior := range jobs[:3] {
		f.questItem("done:"+prior.Quest.ID, 1)
	}
	if team {
		f.Marks["haul:load_wick"] = 2
	}
	if !f.questAction("quest:accept:" + j.Quest.ID) {
		t.Fatal("missing medicine job")
	}
	f.warp(f.place(j.Step.Site).point)
	return &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkQuests: true, dodgeWarnings: true, low: 100}
}

func TestDrayRoute(t *testing.T) {
	for _, team := range []bool{false, true} {
		c := stagedDray(t, team)
		j := c.f.secondToll.cargo.Jobs[3]
		d := c.f.secondToll.cargo.Dray
		pierChoice(c, j.Step.Site, ":sled")
		checkSled(c, 1, false)
		if (c.v.Dray.Radius == d.Wide) != team {
			t.Fatal("wick padding")
		}
		for range 100 {
			if c.v.Dray.Reset {
				break
			}
			c.input(fieldCommand{DX: 1})
		}
		checkSled(c, 1, true)
		p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sled.json")}
		p.checkpoint("Brake")
		checkSled(c, 1, true)
		sledWalk(c, c.v.Dray.point)
		checkSled(c, 1, false)
		for n := 1; n <= 3; n++ {
			checkSled(c, n, false)
			sledWalk(c, c.v.Dray.point)
		}
		if c.v.Dray != nil || c.f.Marks[draySafe] != 1 || c.f.progress(j.Quest) != j.Quest.Goal {
			c.fail("delivery lost")
		}
		p.checkpoint("Padded runner")
		c.visit(j.Quest.NPC)
		before := c.f.count(j.Item)
		c.claim(j.Quest.ID)
		if c.f.count(j.Item) != before+1 || c.f.questAction("quest:"+j.Quest.ID) {
			c.fail("sled reward")
		}
	}
}

func TestDrayRetreat(t *testing.T) {
	c := stagedDray(t, false)
	j := c.f.secondToll.cargo.Jobs[3]
	pierChoice(c, j.Step.Site, ":sled")
	c.f.cargoReply(j.Step.Site, "0:1")
	if c.f.Marks[cargoDefense] != 0 {
		t.Fatal("combined loads")
	}
	pierChoice(c, j.Step.Site, ":park")
	if c.v.Dray != nil {
		t.Fatal("parking failed")
	}
	pierChoice(c, j.Step.Site, ":sled")
	c.f.rider = "test"
	c.f.checkCargoDefense()
	c.f.rider = ""
	if c.f.drayView() != nil || c.f.progress(j.Quest) != 0 {
		t.Fatal("mounting took medicine")
	}
	c.f.cargoReply(j.Step.Site, "0:0")
	if c.f.Marks[cargoDefense] == 0 {
		t.Fatal("ordinary salvage unavailable")
	}
}

func TestDrayGuard(t *testing.T) {
	c := stagedDray(t, false)
	j := c.f.secondToll.cargo.Jobs[3]
	pierChoice(c, j.Step.Site, ":sled")
	d := c.f.secondToll.cargo.Dray
	c.f.warp(point{X: d.Shelters[0].X, Z: d.Road})
	c.tick("")
	checkSled(c, 1, false)
	c.tick("guard")
	if c.f.Shield <= 0 || c.f.Cooldowns["guard"] <= 0 {
		t.Fatalf("no paid guard: %s", c.f.Progress.Message)
	}
	checkSled(c, 2, false)
	c.f.warp(point{X: d.Shelters[1].X, Z: d.Road + d.HalfWidth + 1})
	c.tick("")
	if c.v.Dray != nil || c.f.progress(j.Quest) != 0 {
		t.Fatal("off-road recovery")
	}
}

func TestDrayLegacy(t *testing.T) {
	c := stagedDray(t, false)
	j := c.f.secondToll.cargo.Jobs[3]
	c.f.Marks["haul:"+drayJob] = 2
	c.f.questItem(j.Quest.Event, 1)
	c.tick("")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "chest.json")}
	p.checkpoint("Load defended")
	c.f.cargoReply(j.Step.Site, "sled")
	if c.f.drayView() != nil || c.f.Marks["haul:"+drayJob] != 2 || c.f.progress(j.Quest) != 1 {
		t.Fatal("overwrote chest at sort")
	}
	pierChoice(c, j.Step.Site, ":1:0")
	if c.f.progress(j.Quest) != 2 || c.f.Marks[draySafe] != 0 {
		t.Fatal("failed sort")
	}
}

func TestDrayEarnedReload(t *testing.T) {
	dir := os.Getenv("KITHLANDS_SLED_REPLAY")
	if dir == "" {
		t.Skip("set KITHLANDS_SLED_REPLAY to a fresh trial sled directory")
	}
	rules := trialBandDir(t)
	for i, stage := range []string{"start", "middle"} {
		p := soloMintRoad(t, filepath.Join(dir, stage+".json"), rules)
		c := p.campaign
		checkSled(c, i+1, false)
		goal := c.v.Dray.point
		sledWalk(c, point{X: goal.X - 3.5, Z: goal.Z})
		checkSled(c, i+1, false)
		if out := os.Getenv("KITHLANDS_SLED_SAVES"); out != "" {
			if err := c.f.writeSave(filepath.Join(out, stage+"-near.json"), os.Link); err != nil {
				t.Fatal(err)
			}
		}
		sledWalk(c, goal)
		checkSled(c, i+2, false)
	}
}
