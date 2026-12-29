package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPilotResupplyCamp(t *testing.T) {
	dir := os.Getenv("KITHLANDS_REST_PROOF")
	if dir == "" {
		t.Skip("set KITHLANDS_REST_PROOF to an empty directory")
	}
	for _, job := range []string{"cleave", "chain", "spring"} {
		t.Run(job, func(t *testing.T) {
			c := pilotFounder(t, job)
			c.collectNearby = true
			pilotLesson(c)
			pilotSupply(c)
			p := &pilgrimage{campaign: c, prepared: true}
			p.patrolQuests("letter")
			p.refit()
			p.visit("market")
			for _, id := range []string{"ration", "water"} {
				count, gold := p.f.count(id), p.f.Gold
				p.turn("buy:" + id)
				if p.f.count(id) != count+1 || p.f.Gold != gold-p.f.economy.Vendor[id] {
					p.fail("purchase " + id)
				}
			}
			p.visit("camp")
			if p.downs != 0 || len(p.v.Party) != 1 {
				p.fail("unsafe provisioning")
			}
			path := filepath.Join(dir, job+".json")
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("expected new save", path)
			}
			if err := p.f.save(path); err != nil {
				t.Fatal(err)
			}
			t.Logf("CAMP %s level %d %.1fs gear %d kills %d gold %d", job, p.v.Level, p.f.Elapsed, len(p.f.rewardLoadout(p.f.hero("alden")).worn), p.kills, p.f.Gold)
		})
	}
}

func restReplay(t *testing.T, path string) *campaign {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
	if c.v.Combat || len(c.v.Party) != 1 || len(f.rewardLoadout(f.hero("alden")).worn) == 0 {
		c.fail("expected geared solo save")
	}
	return c
}

func restPull(c *campaign, id string) {
	c.t.Helper()
	f := c.f
	target := f.foe(id)
	if target == nil {
		c.fail("missing " + id)
	}
	for range 120 {
		switch {
		case c.downs > 0:
			c.fail("unsafe encounter")
		case c.v.Combat:
			c.fight()
		case target.HP <= 0:
			return
		case len(f.path) > 0 || f.engaging != "":
			c.turn("")
		case target.dist(f.anchor()) <= engageRange:
			c.turn("engage:" + id)
		default:
			c.input(fieldCommand{Go: true, point: target.point})
		}
	}
	c.fail("timeout " + id)
}

func restOption(t *testing.T, path, choice string) {
	t.Helper()
	c := restReplay(t, path)
	f := c.f
	at := f.anchor()
	start := f.Elapsed
	hp, mana := f.Progress.HP[0], f.Mana[0]
	fullHP, fullMana := -1., -1.
	switch choice {
	case "camp", "mint_camp", "retreat":
		if choice != "retreat" {
			c.visit(choice)
		} else {
			c.tick("retreat")
			for range 20 {
				if f.Mana[0] == fieldMaxMana && f.Progress.HP[0] == c.v.Party[0].MaxHP {
					break
				}
				c.tick("")
			}
		}
		if f.Mana[0] != fieldMaxMana || f.Progress.HP[0] != c.v.Party[0].MaxHP {
			c.fail("no free refill")
		}
		c.input(fieldCommand{Go: true, point: at})
		for range 400 {
			if c.v.Combat || len(f.path) == 0 {
				break
			}
			c.tick("")
		}
		if f.anchor().dist(at) > 2 {
			c.fail("failed return")
		}
	default:
		count := f.count(choice)
		action := ""
		if choice != "idle" {
			action = "consume:" + choice
		}
		for i := range 100 {
			if i == 0 {
				c.tick(action)
			} else {
				c.tick("")
			}
			if fullHP < 0 && f.Progress.HP[0] >= c.v.Party[0].MaxHP {
				fullHP = f.Elapsed - start
			}
			if fullMana < 0 && f.Mana[0] >= fieldMaxMana {
				fullMana = f.Elapsed - start
			}
			if choice == "water" && fullMana >= 0 && f.supply.id != "" || choice == "ration" && fullHP >= 0 && f.supply.id != "" {
				c.fail("continued after full")
			}
			if choice != "idle" && f.supply.id == "" {
				break
			}
		}
		if choice != "idle" && (f.count(choice) != count-1 || f.supply.id != "" || choice == "water" && f.Mana[0] <= mana || choice == "ration" && f.Progress.HP[0] <= hp) {
			c.fail("ineffective " + choice)
		}
	}
	if c.downs != 0 || c.v.Combat {
		c.fail("interrupted recovery")
	}
	t.Logf("REST L%d %s %s HP %d→%d mana %.1f→%.1f cost %.1fs", c.v.Level, f.hero("alden").ClassID, choice, hp, f.Progress.HP[0], mana, f.Mana[0], f.Elapsed-start)
	if choice == "idle" && fullMana > 0 {
		t.Logf("Passive mana recovery %.1fs", fullMana)
	}
}

func restSaveCopy(t *testing.T, source string) string {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "copy.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPilotResupplyRoute(t *testing.T) {
	dir := os.Getenv("KITHLANDS_REST_PROOF")
	if dir == "" {
		t.Skip("set KITHLANDS_REST_PROOF to TestPilotResupplyCamp's saves")
	}
	for _, job := range []string{"cleave", "chain", "spring"} {
		t.Run(job, func(t *testing.T) {
			path := restSaveCopy(t, filepath.Join(dir, job+".json"))
			c := restReplay(t, path)
			restPull(c, "scoria")
			restPull(c, "saddle_thief")
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
			for _, choice := range []string{"idle", "ration", "water", "retreat", "camp"} {
				t.Run(choice, func(t *testing.T) { restOption(t, path, choice) })
			}
		})
	}
}

func TestPilotMintRecovery(t *testing.T) {
	source := os.Getenv("KITHLANDS_REST_MINT")
	if source == "" {
		t.Skip("set KITHLANDS_REST_MINT to the post-Mint solo camp return save")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	p := &pilgrimage{campaign: c}
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	pierChoice(c, mintLift, ":descend")
	p.visit("mint_camp")
	restPull(c, "mint_gilt")
	if err := p.f.save(path); err != nil {
		t.Fatal(err)
	}
	for _, choice := range []string{"idle", "ration", "water", "mint_camp"} {
		t.Run(choice, func(t *testing.T) { restOption(t, path, choice) })
	}
}
