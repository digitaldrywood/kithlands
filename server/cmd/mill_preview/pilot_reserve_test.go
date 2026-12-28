package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func reservePilot(t *testing.T, source, dir string) (*pilgrimage, bandReserve) {
	t.Helper()
	save, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		after, err := os.ReadFile(source)
		if err != nil || !bytes.Equal(save, after) {
			t.Error("source save changed", err)
		}
	})
	work := t.TempDir()
	path := filepath.Join(work, "copy.json")
	if err = os.WriteFile(path, save, 0600); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	projected, hold := separateReserve(t, f)
	ledger := filepath.Join(work, "reserve.json")
	raw, err := json.Marshal(hold)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(ledger, raw, 0600); err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: projected, low: 100, walkQuests: true, dodgeWarnings: true, budget: &journeyBudget{}}
	p := &pilgrimage{campaign: c, path: filepath.Join(work, "trial.json")}
	trialCheckpoint(p, dir)
	a := p.f
	if a.level() != f.level() || a.Progress.XP+hold.Company != f.Progress.XP || a.XPCredit+hold.Credit != f.XPCredit || a.nextLevelXP() <= a.Progress.XP {
		t.Fatal("XP changed at handoff")
	}
	for id, old := range f.Masteries {
		track := a.Masteries[id]
		track.Training += hold.Heroes[id]
		if track != old || a.heroLevel(id) != f.heroLevel(id) {
			t.Fatal("changed hero", id)
		}
	}
	t.Cleanup(func() {
		var seen bandReserve
		b, err := os.ReadFile(ledger)
		if err != nil || json.Unmarshal(b, &seen) != nil || seen.Version != hold.Version || seen.Ceiling != hold.Ceiling || seen.Company != hold.Company || seen.Credit != hold.Credit || !maps.Equal(seen.Heroes, hold.Heroes) {
			t.Error("reserve lost", err)
		}
	})
	c.measureGearWear()
	t.Logf("Handoff L%d XP %d credit %d held %+v next %d", a.level(), a.Progress.XP, a.XPCredit, hold, a.nextLevelXP()-a.Progress.XP)
	return p, hold
}

func reserveGear(p *pilgrimage, hold bandReserve) {
	f := p.f
	for _, id := range f.Lineup[:f.Progress.Size] {
		worn, ready := 0, 0
		for _, g := range f.Equipment {
			if f.wearer(g) != id {
				continue
			}
			if f.requirement(g) == "" {
				ready++
			}
			if g.Equipped {
				if g.OwnerID != id || f.requirement(g) != "" {
					p.t.Fatal("wore ineligible gear", id, g.ID)
				}
				worn++
			}
		}
		p.t.Logf("Fit %s L%d lifetime training %d worn %d eligible %d", id, f.heroLevel(id), f.Masteries[id].Training+hold.Heroes[id], worn, ready)
	}
}

func TestReserveIslands(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the solo183.json and trio183.json directory")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			if p.f.Progress.Size != 1+2*side || !p.f.done("salt_wages") || p.f.done("shoal_writ") {
				t.Fatal("expected post-Mint founder")
			}
			start, xp := p.f.Elapsed, p.f.Progress.XP
			reserveGear(p, hold)
			pilotShoals(p, dir, side)
			reserveGear(p, hold)
			pilotLightship(p, dir, side)
			trialCheckpoint(p, dir)
			reserveGear(p, hold)
			if p.v.Level != 20 || p.wipes != 0 || p.f.Progress.XP+p.f.XPCredit < p.f.rules.Levels[19] {
				p.fail("missed level 20")
			}
			p.t.Logf("Return %.1fs earned %d lifetime %d credit %d downs %d", p.f.Elapsed-start, p.f.Progress.XP-xp, p.f.Progress.XP+hold.Company, p.f.XPCredit+hold.Credit, p.downs)
		})
	}
}
