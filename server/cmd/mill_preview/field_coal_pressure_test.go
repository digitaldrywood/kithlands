package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func savePressure(p *pilgrimage, name string) {
	if root := os.Getenv("KITHLANDS_PRESSURE_PROOF"); root != "" && p.continuous {
		path := filepath.Join(root, fmt.Sprintf("%d-%s.json", p.f.Progress.Size, name))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			p.t.Fatal(path)
		}
		if err := p.f.save(path); err != nil {
			p.t.Fatal(err)
		}
	}
}
func pilotPressure(p *pilgrimage, dir string, q questDef, gauge string, burst bool) {
	c := p.campaign
	c.visit(gauge)
	savePressure(p, "gauge")
	kills, wipes, start := c.kills, c.wipes, c.f.Elapsed
	if !p.continuous {
		pierChoice(c, gauge, ":1:1")
		trialCheckpoint(p, dir)
		if c.f.foe(cinderback) == nil || c.f.foe(pitchLarva) == nil {
			c.fail("absent brood")
		}
		pierChoice(c, gauge, ":1:0")
		trialCheckpoint(p, dir)
		if c.f.foe(cinderback) != nil || c.f.foe(pitchLarva) != nil {
			c.fail("brood escaped")
		}
	}
	if burst {
		pierChoice(c, gauge, ":1:1")
		savePressure(p, "burst")
		pilotBrood(p)
	} else {
		if p.continuous {
			pierChoice(c, gauge, ":1:0")
		}
		savePressure(p, "walk")
		pilotCaps(p, dir)
	}
	if c.wipes != wipes || c.f.progress(q) != 2 || c.v.SowPressure != nil || c.f.pierCard(c.f.place(gauge)) != nil {
		c.fail("wrong boiler pressure")
	}
	trialCheckpoint(p, dir)
	coalGuide(p, q, c.f.secondToll.coal.Sounding.Jobs[2].Steps[2].Site, true)
	c.t.Logf("Pressure burst=%t %.1fs kills=%d HP %v", burst, c.f.Elapsed-start, c.kills-kills, c.f.Progress.HP)
}

func pilotCaps(p *pilgrimage, dir string) {
	c := p.campaign
	move := func(at point) {
		c.input(fieldCommand{Go: true, point: at})
		for k := 0; k < 100 && len(c.f.path) > 0; k++ {
			c.tick("")
		}
		if c.f.anchor().dist(at) > .8 {
			c.fail("inaccessible cap")
		}
	}
	for i := range 3 {
		v := c.v.SowPressure
		if v == nil || v.Next != i {
			c.fail("missing cap")
		}
		for _, r := range c.v.Quests {
			if r.ID == draftQuest && (r.Beacon == nil || r.Beacon.point != v.Safe[i]) {
				c.fail("lost cap beacon")
			}
		}
		move(v.Safe[i])
		if i == 0 {
			savePressure(p, "first")
			trialCheckpoint(p, dir)
			if !p.continuous {
				move(v.Hot[1])
				if c.v.SowPressure == nil || c.v.SowPressure.Next != 0 {
					c.fail("steam did not trip cap")
				}
				trialCheckpoint(p, dir)
				move(v.Safe[0])
			}
		}
	}
	if c.f.Marks[pressureRoute] != pressureBled {
		c.fail("did not bleed pipe")
	}
}

func pilotBrood(p *pilgrimage) {
	c := p.campaign
	meal := c.f.secondToll.coal.Sounding.Pressure.Meal
	before, wipes, auto := c.f.count(meal), c.wipes, c.collectNearby
	c.collectNearby = false
	a, b := c.f.foe(cinderback), c.f.foe(pitchLarva)
	if a == nil || b == nil {
		c.fail("missing brood")
	}
	c.input(fieldCommand{Formation: "spread"})
	c.turn("engage:" + cinderback)
	linked := false
	for i := 0; i < 720 && c.wipes == wipes && c.f.Marks[pressureRoute] == pressureBurst; i++ {
		if a.Chasing && b.Chasing && !linked {
			linked = true
			savePressure(p, "linked")
		}
		if !c.v.Combat && c.f.engaging == "" {
			if a.HP > 0 {
				c.turn("engage:" + a.ID)
			} else {
				c.turn("engage:" + b.ID)
			}
		} else {
			c.fight()
		}
	}
	if !linked || c.wipes != wipes || c.f.Marks[pressureRoute] != pressureClear || c.f.count(meal) != before {
		c.fail(fmt.Sprintf("brood survived linked=%v kills=%d", linked, c.f.Marks[pressureKills]))
	}
	for _, e := range []*foeState{a, b} {
		if e.LootID == "" {
			continue
		}
		c.turn("approach-loot:" + e.LootID)
		for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
			c.turn("")
		}
		c.turn("loot:" + e.LootID + ":all")
	}
	if c.f.count(meal) != before+1 {
		c.fail("missing or duplicate chowder")
	}
	c.collectNearby = auto
}

func TestPressureSwap(t *testing.T) {
	root := os.Getenv("KITHLANDS_PRESSURE_REPLAY")
	if root == "" {
		t.Skip("requires earned pressure gauge saves")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"1", "3"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-gauge.json"), name)
			if i == 0 {
				stock := p.f.count("midsummer_pike")
				p.tick("")
				p.tick("consume:midsummer_pike")
				for tick := 0; tick < 80 && p.f.supply.Cast != ""; tick++ {
					p.tick("")
				}
				if p.f.supply.Cast != "" || p.f.count("midsummer_pike") != stock-1 || p.v.Party[0].HP != p.v.Party[0].MaxHP {
					p.fail("did not eat earned pike")
				}
				save("fed")
			}
			j := p.f.secondToll.coal.Sounding.Jobs[2]
			pilotPressure(p, dir, j.Quest, j.Steps[1].Site, i == 0)
		})
	}
}

func TestPressureRemembered(t *testing.T) {
	dir := trialBandDir(t)
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprint(legacy), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			j := f.secondToll.coal.Sounding.Jobs[2]
			q := j.Quest
			for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_water", "coal_lift", "coal_pitch", "coal_coil"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem("accepted:"+draftQuest, 1)
			f.questItem(q.Event, 1)
			gauge := j.Steps[1].Site
			f.warpInFormation(f.place(gauge).point)
			c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "draft.json")}
			if legacy {
				f.questItem(q.Event, 1)
				trialCheckpoint(p, dir)
				coalGuide(p, q, j.Steps[2].Site, true)
				if c.v.SowPressure != nil || c.f.foe(cinderback) != nil || c.f.foe(pitchLarva) != nil || c.f.pierCard(c.f.place(gauge)) != nil {
					t.Fatal("legacy intrusion")
				}
				pierChoice(c, j.Steps[2].Site, ":2:1")
				if c.f.progress(q) != 3 {
					t.Fatal("old arch blocked")
				}
				return
			}
			trialCheckpoint(p, dir)
			pierChoice(c, gauge, ":1:1")
			f = c.f
			first := f.foe(cinderback)
			if first == nil {
				t.Fatal("no cinderback")
			}
			first.HP = 0
			pile := lootPile{}
			f.broodDrop(cinderback, &pile)
			f.broodDrop(cinderback, &pile)
			if len(pile.Items) != 0 || f.progress(q) != 1 {
				t.Fatal("early payout")
			}
			pierChoice(c, gauge, ":1:0")
			trialCheckpoint(p, dir)
			pierChoice(c, gauge, ":1:1")
			trialCheckpoint(p, dir)
			f = c.f
			if f.foe(cinderback) != nil || f.foe(pitchLarva) == nil {
				t.Fatal("brood resurrected")
			}
			f.broodDrop(pitchLarva, &pile)
			f.broodDrop(pitchLarva, &pile)
			if len(pile.Items) != 1 || f.progress(q) != 2 {
				t.Fatal("lost or duplicate claim")
			}
		})
	}
}
