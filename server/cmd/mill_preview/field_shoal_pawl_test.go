package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func saveRoly(c *campaign, stage string) {
	plan := os.Getenv("KITHLANDS_ROLY")
	if plan != "lift" && plan != "miss" {
		c.fail("expected Roly lift or miss")
	}
	if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
		if err := c.f.writeSave(filepath.Join(out, fmt.Sprintf("%d-%s-%s.json", c.f.Progress.Size, plan, stage)), os.Link); err != nil {
			c.t.Fatal(err)
		}
	}
}

func pilotRolyLitter(c *campaign, s riverStep) {
	c.t.Helper()
	c.visit(s.Site)
	saveRoly(c, "litter")
	replyPier(c, s.Site, ":"+c.f.shoalAnswer(5, 2, 1, s))
	s = c.f.shoalStep(5, 2)
	if len(c.v.Party) == 1 && c.f.shoalIndex(shoalFreight) == 1 {
		scoutLoft(c, s.Site, loftHound)
	}
	c.visit(s.Site)
	if !c.f.litterClear() {
		lane := c.f.secondToll.shoals.Litter.Routes[c.f.shoalIndex(shoalFreight)]
		c.turn("engage:" + lane.Guard)
		for ticks := 0; ticks < 400 && c.v.Combat; ticks++ {
			c.fight()
		}
		c.visit(s.Site)
	}
	replyPier(c, s.Site, ":"+c.f.shoalAnswer(5, 2, 0, s))
	if c.f.Marks[shoalLitter] != 2 {
		c.fail("litter not secured")
	}
}

func pilotRolyRig(p *pilgrimage, dir string, q questDef, n int, s riverStep) {
	c := p.campaign
	if n == 0 {
		c.visit(s.Site)
		saveRoly(c, "bench")
		replyPier(c, s.Site, ":roly")
		if c.f.Marks[rolyMark] != rolySound {
			c.fail("lost sounding")
		}
		return
	}
	start, kills := c.f.Elapsed, c.kills
	for _, stage := range []string{"tide", "catch"} {
		s = c.f.shoalStep(12, 1)
		mintGuide(p, q.ID, s.Site, true)
		c.visit(s.Site)
		saveRoly(c, stage)
		k := s.Correct
		if stage == "catch" && os.Getenv("KITHLANDS_ROLY") == "miss" {
			k = 1 - k
		}
		replyPier(c, s.Site, ":"+c.f.shoalAnswer(12, 1, k, s))
		trialCheckpoint(p, dir)
	}
	if os.Getenv("KITHLANDS_ROLY") == "miss" {
		s = c.f.shoalStep(12, 1)
		if c.f.Marks[rolyMark] != rolyLost || s.Site != c.f.secondToll.shoals.Jobs[12].Steps[1].Site || c.f.progress(q) != 1 {
			c.fail("missed pulley bypassed the guard")
		}
		saveRoly(c, "lost")
		mintGuide(p, q.ID, s.Site, true)
		pierChoice(c, s.Site, ":"+c.f.shoalAnswer(12, 1, s.Correct, s))
	} else if c.f.Marks[rolyMark] != rolySaved {
		c.fail("missed Roly’s pulley")
	}
	c.t.Logf("Roly %s %.1fs %d kills", os.Getenv("KITHLANDS_ROLY"), c.f.Elapsed-start, c.kills-kills)
}

func TestEarnedRoly(t *testing.T) {
	root := os.Getenv("KITHLANDS_ROLY_DIR")
	if root == "" {
		t.Skip("requires solo183 and trio183 at the Mint")
	}
	dir := trialBandDir(t)
	for _, row := range []struct {
		file, plan string
		side       int
	}{{"trio", "lift", 1}, {"solo", "lift", 0}, {"trio", "miss", 1}} {
		t.Run(row.file+"-"+row.plan, func(t *testing.T) {
			t.Setenv("KITHLANDS_ROLY", row.plan)
			p := trialMintRoad(t, filepath.Join(root, row.file+"183.json"), dir, 1+2*row.side)
			p.continuous = true
			p.pressure = &partyPressure{}
			pilotShoals(p, dir, row.side)
			pilotLightship(p, dir, row.side)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.wipes != 0 || p.v.Level != 20 || !p.f.done("shoal_light") {
				p.fail("lost Aster’s ending")
			}
			for _, q := range p.f.openBook() {
				if q.ID == "shoal_light" {
					d := p.f.secondToll.shoals.Litter.Pawl
					if strings.Contains(q.ReadyLine, d.Ending) != (row.plan == "lift") || strings.Contains(q.ReadyLine, d.Dive) != (row.plan == "miss") {
						p.fail("incorrect Roly ending")
					}
					return
				}
			}
			p.fail("missing Lightship history")
		})
	}
}

func TestRolyRig(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[17])
	f.rest(&f.Progress)
	p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "roly.json")}
	rig := f.secondToll.shoals.Jobs[12]
	q := rig.Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	bench := rig.Steps[0].Site
	f.warp(f.place(bench).point)
	f.questItem(shoalLitter, 2)
	f.shoalReply(bench, "roly")
	if f.rolyOffer(12, 0) != "" || f.progress(q) != 0 || f.shoalStep(12, 1).Site != rig.Steps[1].Site {
		t.Fatal("changed an existing rescue")
	}
	f.questItem(rolyMark, rolyBoots)
	f.shoalReply(bench, "roly")
	f.shoalReply(bench, "roly")
	trialCheckpoint(p, dir)
	f = p.f
	s := f.shoalStep(12, 1)
	if f.progress(q) != 1 || f.Marks[rolyMark] != rolySound || s.Site == rig.Steps[1].Site {
		t.Fatal("lost diver route")
	}
	click := f.shoalAnswer(12, 1, 1-s.Correct, s)
	f.shoalReply(s.Site, click)
	if f.Marks[rolyMark] != rolySound {
		t.Fatal("remote sounding")
	}
	f.warp(f.place(s.Site).point)
	f.shoalReply(s.Site, click)
	trialCheckpoint(p, dir)
	f = p.f
	guard := f.shoalStep(12, 1)
	f.warp(f.place(guard.Site).point)
	f.shoalReply(guard.Site, click)
	if f.progress(q) != 1 || f.Marks[rolyMark] != rolyLost || guard.Site != rig.Steps[1].Site || guard.Task != f.secondToll.shoals.Litter.Pawl.Lost {
		t.Fatal("stale sounding claimed the blocks")
	}
	lamp := f.secondToll.shoals.Jobs[15].Quest
	f.rolyStory(&lamp)
	if !strings.Contains(lamp.ReadyLine, f.secondToll.shoals.Litter.Pawl.Dive) {
		t.Fatal("missing recovery ending")
	}
}
