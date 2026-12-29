package main

import (
	"os"
	"testing"
	"time"
)

func (c *campaign) reviewTrialPickup(id string) {
	f := c.f
	if c.budget == nil || len(f.rules.Levels) != 20 || c.v.Level < 15 || !f.done("salt_wages") || c.v.Combat || c.v.Council != nil {
		return
	}
	hero := f.Lineup[f.Leader]
	for _, g := range c.v.Inventory {
		if g.ID != id || g.GearDetails == nil {
			continue
		}
		if f.wearer(g) != hero || g.Change == nil {
			c.t.Logf("Pickup review %s %s: reserve for %s · %s", id, g.Name, g.Role, g.Requirement)
			return
		}
		if !bandImprovement(g.Change) {
			c.t.Logf("Pickup review %s %s: keep current %s · %s", id, g.Name, g.Slot, rewardComparison(g.Change))
			return
		}
		c.t.Logf("Pickup review %s %s: equip for %s · %s", id, g.Name, hero, rewardComparison(g.Change))
		c.tick("equip:" + id)
		if f.rewardLoadout(f.hero(hero)).worn[g.Slot].ID != id {
			c.fail("pickup upgrade not worn " + id)
		}
		return
	}
}

func TestEarnedIslandPickup(t *testing.T) {
	source := os.Getenv("KITHLANDS_PICKUP_MINT")
	if source == "" {
		t.Skip("requires a fresh founder Mint save with a known island upgrade")
	}
	dir := trialBandDir(t)
	path := restSaveCopy(t, source)
	g := trialGame20(t)
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, pressure: &partyPressure{}, provisioned: true, collectNearby: true}
	if !f.done("salt_wages") || f.Progress.Size != 1 || f.done("shoal_writ") {
		t.Fatal("need a solo founder at the Mint")
	}
	p := &pilgrimage{campaign: c, trialDir: dir, path: path, continuous: true, prepared: true}
	hero := f.Lineup[f.Leader]
	t.Logf("Mint %s seed %d", hero, f.Seed)
	pilotShoals(p, dir, 0)
	pilotLightship(p, dir, 0)
	if !f.done("shoal_light") || f != p.f || c.v.Level != 20 || c.wipes > 0 {
		c.fail("incomplete island journey")
	}
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	yardProof(t, loaded, "pickup-return.json")
	for _, change := range c.wear.upgrades {
		if change.source == "pickup" && c.wear.items[change.id].worn > 0 && change.hero == hero {
			if loaded.rewardLoadout(loaded.hero(change.hero)).worn[change.slot].ID != f.rewardLoadout(f.hero(change.hero)).worn[change.slot].ID {
				t.Fatal("lost pickup on reload")
			}
			return
		}
	}
	t.Fatal("no wearable pickup upgrade")
}
