package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func saveTova(p *pilgrimage, stage string) {
	if dest := os.Getenv("KITHLANDS_TOVA_PROOF"); dest != "" && p.continuous {
		file := filepath.Join(dest, fmt.Sprintf("%d-%s.json", p.f.Progress.Size, stage))
		if _, err := os.Lstat(file); !os.IsNotExist(err) {
			p.t.Fatal(file)
		}
		if err := p.f.save(file); err != nil {
			p.t.Fatal(err)
		}
	}
}

func pilotHood(p *pilgrimage, dir string, q questDef, gauge string) {
	c := p.campaign
	start, xp, gold := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
	c.visit(gauge)
	saveTova(p, "gauge")
	pierChoice(c, gauge, ":hood:begin")
	mintGuide(p, q.ID, choirTova, true)
	c.visit(choirTova)
	saveTova(p, "hood")
	pierChoice(c, choirTova, ":hood:start")
	if !p.continuous {
		pierChoice(c, hoodEast, ":hood:read")
		mintGuide(p, q.ID, hoodWest, true)
		pierChoice(c, hoodEast, ":hood:leave")
		mintGuide(p, q.ID, gauge, true)
		pierChoice(c, choirTova, ":hood:start")
	}
	mintGuide(p, q.ID, hoodWest, true)
	c.visit(hoodWest)
	if c.v.ChoirWicks == nil || *c.v.ChoirWicks != c.f.hoodWicks() {
		c.fail("the visible draught must match both grille readings")
	}
	saveTova(p, "west")
	pierChoice(c, hoodWest, ":hood:read")
	trialCheckpoint(p, dir)
	mintGuide(p, q.ID, hoodEast, true)
	c.visit(hoodEast)
	saveTova(p, "east")
	pierChoice(c, hoodEast, ":hood:read")
	mintGuide(p, q.ID, choirTova, true)
	c.visit(choirTova)
	saveTova(p, "trim")
	w := c.f.hoodWicks()
	k := 0
	if w[1] > w[0] {
		k = 1
	}
	if !p.continuous {
		pierChoice(c, choirTova, fmt.Sprintf(":hood:trim:%d", 1-k))
		trialCheckpoint(p, dir)
		if c.f.Marks[hoodHelp] != 0 || c.f.progress(q) != 1 {
			c.fail("unearned hood")
		}
	}
	pierChoice(c, choirTova, fmt.Sprintf(":hood:trim:%d", k))
	trialCheckpoint(p, dir)
	mintGuide(p, q.ID, gauge, true)
	if c.f.Marks[hoodHelp] != 1 || c.f.progress(q) != 1 || c.f.Progress.XP != xp || c.f.Gold != gold || c.f.pierCard(c.f.place(choirTova)) != nil {
		c.fail("duplicate hood")
	}
	if c.v.ChoirWicks != nil {
		c.fail("hood still showing unequal draught after repair")
	}
	c.t.Logf("Hood %.1fs", c.f.Elapsed-start)
}

func pilotTovaCall(p *pilgrimage, dir string, i int, q questDef, s riverStep) {
	c := p.campaign
	c.visit(s.Site)
	saveTova(p, "call")
	if i == 1 {
		item := c.f.hoodSupply()
		before := c.f.count(item)
		pierChoice(c, s.Site, ":assist:feed")
		if !p.continuous {
			pierChoice(c, s.Site, ":assist:cancel")
			if c.f.Marks[hoodStandby] != 0 {
				c.fail("standby")
			}
			pierChoice(c, s.Site, ":assist:feed")
			pierChoice(c, s.Site, fmt.Sprintf(":0:%d", 1-s.Correct))
			trialCheckpoint(p, dir)
			if c.f.progress(q) != 0 || c.f.Marks[hoodStandby] != 1 || c.f.count(item) != before {
				c.fail("invalid feed")
			}
		}
		pierChoice(c, s.Site, fmt.Sprintf(":0:%d", s.Correct))
		if c.f.count(item) != before+1 {
			c.fail("missing supply")
		}
	} else {
		calls := [2]string{":assist:west", ":assist:east"}
		low := int(c.f.Seed & 1)
		if !p.continuous {
			pierChoice(c, s.Site, calls[1-low])
			if c.f.progress(q) != 0 || c.f.choirTime() != 0 {
				c.fail("wrong end")
			}
			pierChoice(c, s.Site, calls[low])
			trialCheckpoint(p, dir)
			for range 400 {
				if c.f.choirTime() == 0 {
					break
				}
				c.turn("")
			}
			c.turn("")
			pierChoice(c, s.Site, ":2:0")
			if c.f.Marks[hoodHelp] != 1 || c.f.progress(q) != 0 {
				c.fail("expired helper")
			}
		}
		pierChoice(c, s.Site, calls[low])
	}
	trialCheckpoint(p, dir)
	saveTova(p, "assisted")
	if c.f.Marks[hoodHelp] != i+1 || c.f.progress(q) != 2 || c.f.Marks[hoodStandby] != 0 {
		c.fail("missing assistance")
	}
}

func TestChoirTova(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p := choirPilot(t, dir, i != 0)
			pierChoice(p.campaign, coalTram, ":out")
			pilotChoirShift(p, dir, i+1, i != 0, i+1)
			trialCheckpoint(p, dir)
			if p.f.Marks[hoodHelp] != i+2 {
				p.fail("lost shift")
			}
		})
	}
}

func TestEarnedTova(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires post-Mint solo183.json and trio183.json")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			p.continuous = true
			initial, start := p.f, p.f.Elapsed
			approachYard(p, i)
			reserveGear(p, hold)
			pilotYard(p, dir, false, 4)
			pilotSounding(p, dir, i == 1)
			reserveGear(p, hold)
			pilotChoirShift(p, dir, i+1, i == 1, i+1)
			pierChoice(p.campaign, coalHome, ":back")
			p.route("salt_back", "sun_back", "camp")
			p.campFit()
			if p.f != initial || p.wipes != 0 || p.v.Level != 20 {
				p.fail("broken journey")
			}
			p.continuous = false
			p.checkpoint("Tova final reload")
			if p.f.Marks[hoodHelp] != i+2 {
				p.fail("lost shift")
			}
			t.Logf("Tova %s %.1fs XP %d kills %d downs %d", name, p.f.Elapsed-start, p.f.Progress.XP, p.kills, p.downs)
		})
	}
}

func TestTovaRevisit(t *testing.T) {
	root := os.Getenv("KITHLANDS_TOVA_REPLAY")
	if root == "" {
		t.Skip("requires an earned 1-west.json")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, filepath.Join(root, "1-west.json"), "1")
	pierChoice(p.campaign, hoodWest, ":hood:read")
	trialCheckpoint(p, dir)
	pierChoice(p.campaign, hoodWest, ":hood:read")
	mintGuide(p, "coal_breath", hoodEast, true)
	p.visit(hoodEast)
	save("east")
	pierChoice(p.campaign, hoodEast, ":hood:read")
	trialCheckpoint(p, dir)
	mintGuide(p, "coal_breath", choirTova, true)
	p.visit(choirTova)
	save("trim")
}

func TestTovaKitchen(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p := choirPilot(t, dir, i == 1)
			f := p.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			q := f.secondToll.coal.Choir.Jobs[1].Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(hoodHelp, 1)
			s := f.choirStep(1, 0)
			f.warpInFormation(f.place(s.Site).point)
			for range f.freeSpaces(companyBag) {
				f.rollGear("", 1)
			}
			item := f.secondToll.coal.Spill.Wares[i].Item
			old, gear := f.count(item), len(f.Equipment)
			f.kilnChoirReply(s.Site, "assist:feed")
			answer := fmt.Sprintf("0:%d", s.Correct)
			f.kilnChoirReply(s.Site, answer)
			trialCheckpoint(p, dir)
			f = p.f
			f.kilnChoirReply(s.Site, "assist:feed")
			f.kilnChoirReply(s.Site, answer)
			if f.count(item) != old+1 || len(f.Equipment) != gear || f.freeSpaces(companyBag) != 0 || f.progress(q) != 2 || f.Marks[hoodHelp] != 2 {
				t.Fatal("lost or duplicated supply", item, f.count(item), f.progress(q), f.freeSpaces(companyBag), f.Marks[hoodHelp])
			}
		})
	}
}
