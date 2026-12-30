package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGrainBank(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"old", "light", "retreat", "keep"} {
		t.Run(mode, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "keep" {
				f.unlock("rook")
				f.unlock("mira")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:basin_march", 1)
			d := &f.secondToll.basin
			j := d.Jobs[basinGrist]
			f.warpInFormation(f.place(j.Quest.NPC).point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, pressure: &partyPressure{}}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "bank.json"), trialDir: dir}
			c.acceptQuest(j.Quest.ID)
			c.visit(j.Steps[0].Site)
			if mode == "old" {
				f.questItem(j.Quest.Event, 1)
				f.questItem(basinMeal, 1)
				trialCheckpoint(p, dir)
				if c.f.Marks[grainWatch] != 0 || c.f.foe(grainChief) != nil {
					c.fail("ambushed old sack")
				}
				pierChoice(c, j.Steps[1].Site, ":3:1:0")
				if c.f.progress(j.Quest) != 2 {
					c.fail("legacy kiln blocked")
				}
				return
			}
			pilotGrainBank(p, dir, mode)
		})
	}
}

func TestEarnedGrainBank(t *testing.T) {
	src := os.Getenv("KITHLANDS_GRAIN_BANK")
	if src == "" {
		t.Skip("requires a grain chute save from TestEarnedBasinNavigation")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, mode := range []string{"preset", "auto", "retreat"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillWithGame(t, g, dir, src, mode)
			if p.f.Progress.Size != 3 || !p.f.done("basin_march") || p.f.done("basin_grist") {
				t.Fatal("need earned grain trio")
			}
			p.pressure = &partyPressure{}
			if mode != "retreat" {
				p.roadOrders(mode)
			}
			pilotGrainBank(p, dir, mode)
		})
	}
}

func pilotGrainBank(p *pilgrimage, dir, mode string) {
	c := p.campaign
	j := c.f.secondToll.basin.Jobs[basinGrist]
	a := c.f.secondToll.basin.Grain
	chute := j.Steps[0].Site
	c.visit(chute)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, a.Warn) || len(c.v.Council.Replies) < 2 {
		c.fail("no grain warning")
	}
	choice := ":3:0:1"
	if mode == "light" {
		choice = ":3:0:0"
	}
	replyPier(c, chute, choice)
	trialCheckpoint(p, dir)
	if mode == "retreat" {
		c.input(fieldCommand{Go: true, point: c.f.place(a.Bank.Site).point})
		for range 160 {
			if c.v.Combat {
				break
			}
			c.tick("")
		}
		if !c.v.Combat {
			c.fail("missed ambush")
		}
		c.input(fieldCommand{Go: true, point: c.f.place(chute).point})
		for range 200 {
			if !c.v.Combat && c.f.near(c.f.place(chute)) {
				break
			}
			c.tick("")
		}
		if c.v.Combat || c.wipes != 0 {
			c.fail("blocked retreat")
		}
		pierChoice(c, chute, ":lighten")
		trialCheckpoint(p, dir)
	}
	keep := mode != "light" && mode != "retreat"
	start := c.f.Elapsed
	if keep {
		if c.f.Marks[grainWatch] != grainCrew {
			c.fail("missing pair")
		}
		c.visit(a.Bank.Site)
		trialCheckpoint(p, dir)
	}
	if c.f.Marks[grainWatch] != grainLast {
		c.fail("lost captain")
	}
	c.visit(a.Gate.Site)
	if c.f.Marks[grainWatch] != 0 || c.wipes != 0 {
		c.fail("gate held")
	}
	s := c.f.basinStep(basinGrist, 1)
	before := 0
	for _, pile := range c.f.Drops {
		for _, item := range pile.Items {
			if item.ID == a.Prize {
				before += item.Quantity
			}
		}
	}
	want := 1
	if keep {
		want = 3
	}
	if c.kills != want || keep && (before < 2 || c.encounters != 2) {
		c.fail("lost grain reward")
	}
	c.t.Logf("grain %s %.1fs kills %d low %d downs %d HP %v mana %v ration drops %d", mode, c.f.Elapsed-start, c.kills, c.low, c.downs, c.f.Progress.HP, c.f.Mana, before)
	pierChoice(c, s.Site, ":3:1:"+strconv.Itoa(s.Correct))
	c.visit(j.Quest.NPC)
	c.claim(j.Quest.ID)
	trialCheckpoint(p, dir)
	if !c.f.done(j.Quest.ID) || c.f.foe(grainChief) != nil {
		c.fail("lost meal")
	}
}

func TestEarnedSoloGrain(t *testing.T) {
	src := os.Getenv("KITHLANDS_SOLO_GRAIN")
	if src == "" {
		t.Skip("requires level 25 solo after Shelf yard")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	p, save := earnedDrillWithGame(t, g, dir, src, "solo")
	if p.f.level() != 25 || p.f.Progress.Size != 1 || !p.f.done("basin_march") || p.f.done("basin_grist") {
		t.Fatal("need a solo mill hand")
	}
	p.pressure = &partyPressure{}
	p.continuous = true
	pierChoice(p.campaign, shelfBack, ":punt")
	if pilotBasinRescue(p, dir, "solo", 0, save) != basinTow || !p.f.done("basin_relief") || p.f.Marks[basinRescued] != 3 || p.wipes != 0 || p.kills != 1 || p.f.done("basin_jaw") {
		p.fail("failed solo crossing")
	}
	reportPassage(t, "Solo mill to both families", p.campaign)
}
