package main

import (
	"os"
	"testing"
)

func TestPilotRiverPie(t *testing.T) {
	src := os.Getenv("KITHLANDS_PIE_REPLAY")
	if src == "" {
		t.Skip("requires earned L12 Saltglass save after The long watch")
	}
	const (
		alt  = "river_watch_pie"
		meal = "watch_pie"
		q    = "split_watch_alden"
		buff = "Second watch"
	)
	p, save := earnedDrillFrom(t, fieldShared, src, "pie")
	c := p.campaign
	recallDrillPilot(c)
	c.turn("class:mira:cleave")
	c.turn("class:fenn:anchor")
	c.turn("class:rook:leech")
	c.turn("swap:alden")
	if c.f.Lineup[0] != "alden" || c.f.Progress.Size != 1 || !c.f.done("apple_watch_alden") {
		t.Fatal("need solo founder", c.f.Lineup, c.f.Progress.Size, c.v.Message)
	}
	start, gold := p.f.Elapsed, p.f.Gold
	c.turn("recipe-pin:" + alt)
	if c.v.RecipePlan == nil || len(c.v.RecipePlan.Lines) != 3 {
		c.fail("no teacher")
	}
	save("pin")
	p.visit("market")
	for range 4 {
		p.turn("buy:apple")
	}
	p.visit("hearth")
	for range 4 {
		p.turn("make:ration")
	}
	if p.f.secondarySkill("Cooking") < 25 {
		c.fail("training")
	}
	p.acceptQuest(q)
	save("order")
	pilotPantryFish(c)
	p.route("hearth", "make:brook_skewer")
	pilotSkirmish(c, "scoria")
	pilotConsume(c, "brook_skewer")
	p.visit("warden")
	save("ready")
	p.claim(q)
	p.checkpoint("Night watch")
	beforeXP, beforeGold := c.f.Progress.XP, c.f.Gold
	c.tick("reply:complete:" + q)
	if c.f.Progress.XP != beforeXP || c.f.Gold != beforeGold || c.f.Marks["done:"+q] != 1 {
		c.fail("repeated watch payment")
	}
	save("learned")
	p.route("market", "buy:market_spice", "hearth")
	save("kitchen")
	fish, sage, brook, skill := p.f.count("trout"), p.f.count("sage"), p.f.count("brook"), p.f.secondarySkill("Cooking")
	p.turn("make:" + alt)
	if p.f.count(meal) != 1 || p.f.count("trout") != fish-1 || p.f.count("sage") != sage-1 || p.f.count("brook") != brook || p.f.count("market_spice") != 0 || p.f.secondarySkill("Cooking") != skill+5 {
		c.fail("incorrect pie")
	}
	save("baked")
	t.Logf("PIE earned L%d %.1fs Cooking %d→%d gold %d→%d", p.v.Level, p.f.Elapsed-start, skill, p.f.secondarySkill("Cooking"), gold, p.f.Gold)
	p.checkpoint("Baked")
	for _, team := range []string{"solo", "trio"} {
		t.Run(team, func(t *testing.T) {
			results := map[string][3]int{}
			for _, mode := range []string{"plain", "pie", "ration", "armor"} {
				t.Run(mode, func(t *testing.T) {
					run, proof := earnedDrillFrom(t, fieldShared, p.path, "pie-"+team+"-"+mode)
					if mode == "armor" {
						run.route("hearth", "make:fish")
						if run.f.Buffs["Well fed"] <= run.f.Elapsed {
							run.fail("no armor")
						}
					}
					run.visit("camp")
					if team == "trio" {
						run.route("class:rook:flame", "class:fenn:barrier", "swap:rook", "swap:fenn")
						if run.f.Progress.Size != 3 {
							run.fail("not a trio")
						}
					}
					run.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
					run.checkpoint("Saltglass")
					f := run.f
					first := f.Elapsed
					if mode == "pie" {
						run.tick("consume:" + meal)
					}
					for f.Elapsed-first < 8.1 {
						run.tick("")
					}
					if mode == "pie" {
						if f.MealPulses != 5 || f.Buffs[buff] <= f.Elapsed || f.count(meal) != 0 {
							run.fail("missing pie")
						}
						proof("fed")
					}
					restPull(run.campaign, "dive_bailiff")
					hp := f.Progress.HP
					clock := f.Elapsed
					if mode == "ration" && hp[0] < f.member(f.Progress, 0).MaxHP {
						run.tick("consume:ration")
					}
					for f.Elapsed-clock < 16 {
						run.tick("")
					}
					recovered := f.Progress.HP
					pulses := f.MealPulses
					if mode == "pie" {
						proof("rested")
					}
					restPull(run.campaign, "dive_spill")
					if mode == "pie" && hp == recovered && pulses != 5 {
						run.fail("spent pie on an unhurt crew")
					}
					results[mode] = [3]int{hp[0], recovered[0], f.Progress.HP[0]}
					t.Logf("PIE %s %s HP %v→%v pulses %d second %v %.1fs", team, mode, hp, recovered, pulses, f.Progress.HP, f.Elapsed-first)
				})
			}
			plain, control := results["plain"]
			pie, served := results["pie"]
			if team == "solo" && control && served && (plain[0] != pie[0] || plain[1] >= pie[1] || plain[2] >= pie[2]) {
				t.Fatal("no advantage between fights", plain, pie)
			}
		})
	}
}
