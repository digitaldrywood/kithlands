package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFounderKiln(t *testing.T) {
	if os.Getenv("KITHLANDS_KILN") != "1" {
		t.Skip("set KITHLANDS_KILN=1 for a fresh smith through the kiln")
	}
	c := pilotFounder(t, "cleave")
	pilotLesson(c)
	pilotSupply(c)
	c.visit("camp")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "kiln.json")}
	p.checkpoint("Founder")
	c.collectNearby = true
	for _, id := range []string{"rook", "mira"} {
		p.visit("camp")
		p.recruit(id)
	}
	p.orders()
	p.route("market", "buy:mint", "millrace")
	p.vale()
	p.visit("camp")
	p.study("Leatherworking", "Blacksmithing")
	pilotSmith(c)
	if c.f.tradeLevel("Blacksmithing") < 2 {
		c.fail("did not reach rank 2")
	}
	p.checkpoint("First smith order")
	p.prepared = true
	p.orders()
	p.vaults()
	p.farRoads()
	p.contracts(1)
	p.rescue()
	p.checkpoint("Confluence")
	p.contracts(2)
	for i := range p.f.rescue.Return.Tiers {
		if p.f.heroLevel("alden") >= 12 {
			break
		}
		p.returnVoyage(i)
	}
	p.visit("camp")
	if c.f.Lineup[c.f.Leader] != "alden" {
		c.fail("not back with founder")
	}
	p.study("Leatherworking", "Blacksmithing")
	t.Logf("Smith rank %d · Alden level %d personal XP %d · level 12 threshold %d", p.f.tradeLevel("Blacksmithing"), p.f.heroLevel("alden"), p.f.Masteries["alden"].Training, p.f.rules.Levels[11])
	pilotSluice(c)
	p.checkpoint("Blackpine crossing")
	if !c.f.done("high_water_alden") {
		c.fail("lost Blackpine crossing after reload")
	}
	p.visit("camp")
	pilotKiln(c)
	p.checkpoint("Kiln tongs")
	if q, ok := c.f.kilnQuest(); !ok || !c.f.done(q.ID) {
		c.fail("lost tongs after reload")
	}
}
