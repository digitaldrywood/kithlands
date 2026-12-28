package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAlternateFounder(t *testing.T) {
	mode := os.Getenv("KITHLANDS_ALTERNATE")
	if mode != "shore" && mode != "solo" && mode != "trio" {
		t.Skip("set KITHLANDS_ALTERNATE=solo, trio or shore")
	}
	for _, flag := range []string{"REED", "FREIGHT", "SALT", "DIVE", "HOUSE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+flag, "1")
	}
	t.Setenv("KITHLANDS_COAL", "")
	shore := mode == "shore"
	if shore {
		mode = "solo"
		t.Setenv("KITHLANDS_MINT", "")
	}
	c := pilotFounder(t, "cleave")
	if c.wear == nil {
		c.measureGearWear()
	}
	p := pilotWinterLoads(c, mode)
	if c.f.done("coal_wind") || c.f.done("salt_wages") == shore || !c.f.done("salt_cove") {
		t.Fatal("wrong Mint detour or missed Saltglass")
	}
	if root := os.Getenv("KITHLANDS_ALT_DIR"); root != "" {
		out, err := os.MkdirTemp(root, "trial-")
		if err != nil {
			t.Fatal(err)
		}
		p.path = filepath.Join(out, mode+".json")
		t.Logf("Replay %s", p.path)
	}
	dir := trialBandDir(t)
	trialCheckpoint(p, dir)
	p.path = filepath.Join(t.TempDir(), "islands.json")
	reportAlternate(c, "Before the islands")
	side := 0
	if mode == "trio" {
		side = 1
	}
	pilotShoals(p, dir, side)
	reportAlternate(c, "After Tidemarks")
	pilotLightship(p, dir, side)
	reportAlternate(c, "After drydock")
}

func reportAlternate(c *campaign, label string) {
	c.report(label)
	for _, q := range c.f.openBook() {
		if c.f.done(q.ID) || strings.HasPrefix(q.ID, "coal_") || q.Level < 12 {
			continue
		}
		c.t.Logf("Alternate %s L%d XP %d after %s at %s", q.ID, q.Level, q.XP, q.After, q.NPC)
	}
	for _, e := range c.f.Equipment {
		if e.Equipped {
			c.t.Logf("Equipped %s %s %s", e.Slot, e.Name, e.Source)
		}
	}
}

func TestAlternateReplay(t *testing.T) {
	path := os.Getenv("KITHLANDS_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_REPLAY to a disposable post-Saltglass founder")
	}
	dir := trialBandDir(t)
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	c.measureGearWear()
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "replay.json")}
	side := 0
	if f.Progress.Size > 1 {
		side = 1
	}
	pilotShoals(p, dir, side)
	reportAlternate(c, "After Tidemarks")
	pilotLightship(p, dir, side)
	reportAlternate(c, "After drydock")
}
