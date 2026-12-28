package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPilotBarge(t *testing.T) {
	if os.Getenv("KITHLANDS_BARGE") != "1" {
		t.Skip("set KITHLANDS_BARGE=1 for the fresh barge and river court route")
	}
	c := pilotFounder(t, "cleave")
	pilotLesson(c)
	pilotSupply(c)
	c.visit("camp")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "hull.json"), bonds: 1}
	p.checkpoint("First supplies")
	pilotToll(c, tollClerk)
	p.checkpoint("Die delivered")
	h, d := c.f.secondToll.hearing, c.f.secondToll.pier.barge
	for _, j := range []riverJob{d.Jobs[0], d.Jobs[1], h.Jobs[0], h.Jobs[1], d.Jobs[2], d.Jobs[3], h.Jobs[2], h.Jobs[3], d.Jobs[4], h.Jobs[4], d.Jobs[5]} {
		if c.v.Level < j.Quest.Level {
			supply := c.f.secondToll.pier.Jobs[1]
			c.acceptQuest(supply.Quest.ID)
			pierChoice(c, supply.Source, ":fetch")
			pierChoice(c, supply.Post, ":right")
			c.visit(supply.Quest.NPC)
			c.claim(supply.Quest.ID)
			p.checkpoint(supply.Quest.Name)
		}
		pilotRiverJob(p, j, 0)
	}
	pilotRiverJob(p, h.Petitions[c.f.paidRuling()-1], 0)
	c.visit("toll_case_elka")
	if c.v.Council == nil || c.v.Council.Clue != h.Residents[0] {
		c.fail("lost school crossing vote")
	}
	if c.f.bargeStage() != 3 {
		c.fail("missing Lintel crew")
	}
	pierChoice(c, hullRaft, ":out")
	g := d.Goods[0]
	count, gold := c.f.count(g.ID), c.f.Gold
	pierChoice(c, hullDeck, "")
	if c.f.count(g.ID) != count+1 || gold-c.f.Gold != g.Price {
		c.fail("boat stores unavailable")
	}
	pierChoice(c, hullDeck, ":back")
	c.visit("camp")
	p.checkpoint("Crew supplied")
}
