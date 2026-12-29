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
	restPullWith(c, id, c.fight)
}

func restPullWith(c *campaign, id string, fight func()) {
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
			fight()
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

func TestPilotWatchMeal(t *testing.T) {
	source := os.Getenv("KITHLANDS_WATCH_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_WATCH_REPLAY to an earned solo post-Mint save after The long watch")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	p := &pilgrimage{campaign: c, path: path}
	proof := func(label string) {
		t.Helper()
		p.checkpoint(label)
		if root := os.Getenv("KITHLANDS_WATCH_PROOF"); root != "" {
			if err := p.f.save(filepath.Join(root, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	const item = "watch_pie"
	hero := p.f.Lineup[0]
	id := "split_watch_" + hero
	start, gold := p.f.Elapsed, p.f.Gold
	p.visit("camp")
	p.turn("recipe-pin:" + item)
	if p.v.RecipePlan == nil || len(p.v.RecipePlan.Lines) != 3 {
		p.fail("missing kitchen lead")
	}
	p.visit("market")
	for range 4 {
		p.turn("buy:apple")
	}
	p.visit("hearth")
	for range 4 {
		p.turn("make:ration")
	}
	p.acceptQuest(id)
	proof("order")
	p.route("market", "buy:brook", "hearth", "make:brook_skewer")
	if p.f.Marks["supply_lesson:"+id] != 1 {
		p.fail("no skewer credit")
	}
	pilotSkirmish(c, "scoria")
	pilotConsume(c, "brook_skewer")
	p.visit("warden")
	p.claim(id)
	proof("learned")
	p.route("market", "buy:brook", "buy:market_spice", "hearth")
	proof("kitchen")
	p.turn("make:" + item)
	if p.f.count(item) != 1 || len(p.f.Studies[hero].Primaries) != 0 {
		p.fail("no pie")
	}
	t.Logf("WATCH earned %.1fs skill %d gold %d→%d", p.f.Elapsed-start, p.f.secondarySkill("Cooking"), gold, p.f.Gold)
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	pierChoice(c, mintLift, ":descend")
	p.visit("mint_camp")
	proof("ready")
	trip := func(use bool) [3]int {
		t.Helper()
		c := restReplay(t, restSaveCopy(t, path))
		f := c.f
		start := f.Elapsed
		if use {
			c.tick("consume:" + item)
		} else {
			c.tick("")
		}
		for f.Elapsed-start < 8.1 {
			c.tick("")
		}
		if f.supply.id != "" || (f.MealPulses > 0) != use || f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP {
			c.fail("preparation at full HP")
		}
		restPull(c, "mint_gilt")
		first := f.Progress.HP[0]
		t0 := f.Elapsed
		for f.Elapsed-t0 < 16 {
			c.tick("")
		}
		recovered := f.Progress.HP[0]
		t.Logf("WATCH fed=%t first=%d idle=%.1fs recovered=%d left=%d", use, first, f.Elapsed-t0, recovered, f.MealPulses)
		restPull(c, mintSeizer)
		t.Logf("WATCH fed=%t second=%d low=%d%% %d kills %.1fs", use, f.Progress.HP[0], c.low, c.kills, f.Elapsed-start)
		return [3]int{first, recovered, f.Progress.HP[0]}
	}
	base, fed := trip(false), trip(true)
	if base[0] != fed[0] || base[1] >= fed[1] || base[2] >= fed[2] {
		t.Fatal("expected between-fight recovery", base, fed)
	}
}
