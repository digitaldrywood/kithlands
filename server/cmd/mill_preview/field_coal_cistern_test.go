package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAshCistern(t *testing.T) {
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			if f.place(choirPrefix+"drain").ID != "" || f.cisternView() != nil || f.secondToll.coal.Choir.cistern != nil {
				t.Fatal("cistern leaked into live")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			for _, id := range []string{sowFinish, "coal_breath", "coal_draw", "coal_interval", "coal_roof"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem(choirRoof, 2-i)
			pilotAshCistern(t, dir, f, "", false)
		})
	}
}

func TestEarnedAshCistern(t *testing.T) {
	root := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_CISTERN_SAVES to solo and trio roof wagons")
	}
	dir := trialBandDir(t)
	for i, key := range []string{"solo", "trio"} {
		t.Run(key, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			raw, err := os.ReadFile(filepath.Join(root, key, "roof.json"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "roof.json")
			if err = os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if f.Marks[choirRoof] != i+1 || !f.done("coal_roof") || f.done(cisternQuest) || len(f.PaidQuests) < 16 {
				t.Fatal("expected earned roof wagon")
			}
			pilotAshCistern(t, dir, f, key, false)
		})
	}
}

func pilotAshCistern(t *testing.T, dir string, f *fieldSession, key string, rig bool) {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "cistern.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	if key == "" {
		c.f.awardXP(c.f.rules.Levels[18] - c.f.Progress.XP)
		c.f.rest(&c.f.Progress)
		c.f.warpInFormation(c.f.place("choir_pell").point)
		c.turn("")
	}
	d := c.f.secondToll.coal.Choir.cistern
	side := c.f.shoalIndex(choirRoof)
	load := d.Loads[side]
	q := d.Quest
	seen := map[string]bool{}
	save := func(label string) {
		if seen[label] {
			return
		}
		seen[label] = true
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			prefix := key
			if prefix == "" {
				prefix = fmt.Sprintf("level19-%d", c.f.Progress.Size)
			}
			path := filepath.Join(root, prefix+"-"+label+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal(path)
			}
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	if c.f.foe(cisternBoss) != nil {
		c.fail("early siphon")
	}
	c.visit("choir_bunk")
	start, xp := c.f.Elapsed, c.f.Progress.XP
	c.acceptQuest(q.ID)
	act := func(n, k int) {
		s := d.Steps[n].Site
		mintGuide(p, q.ID, s, true)
		c.approachQuest("use:" + s)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != s {
			c.fail(fmt.Sprintf("wrong prompt at %s %+v", s, c.v.Nearby))
		}
		if n == 1 {
			save("before")
		}
		pierChoice(c, s, fmt.Sprintf(":cistern:%d:%d", n, k))
	}
	act(0, 0)
	act(1, 0)
	trialCheckpoint(p, dir)
	drain := d.Steps[2].Site
	mintGuide(p, q.ID, drain, true)
	if c.f.foe(cisternBoss) == nil || c.v.Cistern == nil || c.v.Cistern.Progress != 2 {
		c.fail("lost wake")
	}
	center := c.f.place(drain).point
	if key == "" {
		probe := *c.f.foe(cisternBoss)
		probe.HP = probe.MaxHP / 2
		probe.Cast = d.Reverse
		expected := probe.HP + probe.MaxHP*d.Repair/100
		if !c.f.resolveReverse(&probe) || probe.HP != expected || probe.Stun != 0 || c.f.Marks[cisternVents] != 0 || c.f.cisternParcels() != 1 {
			c.fail("empty grate failed to mend the shell")
		}
	}
	c.input(fieldCommand{Go: true, point: center})
	for k := 0; k < 50 && !c.v.Combat && c.f.anchor().dist(center) > 5; k++ {
		c.turn("")
	}
	c.turn("engage:" + cisternBoss)
	for i := 0; i < 700 && c.f.Marks[cisternAwake] > 0 && c.wipes == 0; i++ {
		v := c.v.Cistern
		if v == nil {
			c.fail("left cistern")
		}
		switch v.Cue {
		case "drain":
			if !seen["active"] && key == "" {
				trialCheckpoint(p, dir)
				if c.v.Cistern.Cue != "drain" || c.v.Cistern.Remaining <= 0 {
					c.fail("lost reverse flow on reload")
				}
			}
			save("active")
			if v.Occupied {
				save("occupied")
				c.tick("")
			} else if len(c.f.path) == 0 {
				c.input(fieldCommand{Go: true, point: center})
			} else {
				c.tick("")
			}
		case "dodge":
			save("dodge")
			if exit := c.v.Party[c.f.Leader].DodgeExit; exit != nil && len(c.f.path) == 0 {
				c.input(fieldCommand{Go: true, point: *exit})
			} else {
				c.tick("")
			}
		default:
			if v.Cue == "vented" {
				save("vented")
			}
			c.fight()
		}
	}
	t.Logf("Siphon %s L%d wins %d vents %d cues %v HP %v low %d%% downs %d time %.1fs", key, c.v.Level, c.kills, c.f.Marks[cisternVents], seen, c.f.Progress.HP, c.low, c.downs, c.f.Elapsed-start)
	if c.wipes > 0 || c.f.progress(q) != 3 || !seen["vented"] || !seen["occupied"] || c.f.Marks[cisternVents] == 0 {
		c.fail("missed counter")
	}
	save("open")
	trialCheckpoint(p, dir)
	if c.f.foe(cisternBoss) != nil || c.v.Cistern.Cue != "open" {
		c.fail("pump restarted")
	}
	act(3, 1-side)
	if c.f.progress(q) != 3 {
		c.fail("wrong landing")
	}
	act(3, side)
	save("aftermath")
	if rig {
		pilotCisternLadder(p, dir, d, save)
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	c.visit(d.Steps[0].Site)
	save("paid")
	before, gold := c.f.count(load.Item), c.f.Gold
	pierChoice(c, d.Steps[0].Site, ":gift")
	trialCheckpoint(p, dir)
	if c.f.count(load.Item) != before+2 || c.f.Marks[cisternSupply] != 1 || c.f.Gold != gold {
		c.fail("lost parcels")
	}
	pierChoice(c, d.Steps[0].Site, ":buy:1")
	if c.f.Gold != gold-load.Price || c.f.count(load.Item) != before+3 || c.f.Marks[choirRoof] != side+1 || !c.f.done(q.ID) {
		c.fail("hamper purchase")
	}
	t.Logf("Cistern %s time %.1fs walked %.1fm XP %d to %d gold %d", key, c.f.Elapsed-start, c.walked, xp, c.f.Progress.XP, c.f.Gold)
	if rig {
		pilotLadderReturn(p, dir, d, save)
	}
	if c.v.Level >= 20 {
		c.acceptQuest("coal_orr")
	} else {
		for _, q := range c.f.openBook() {
			if q.ID == "coal_orr" {
				c.fail("early Orr")
			}
		}
	}
}
