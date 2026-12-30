package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEarnedLighter(t *testing.T) {
	root := os.Getenv("KITHLANDS_LIGHTER")
	if root == "" {
		t.Skip("requires earned Basin crossings after Marit")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, name := range []string{"active", "solo"} {
		modes := []string{"feed", "skiff", "retreat"}
		if name == "active" {
			modes = append(modes, "lash")
		}
		for _, mode := range modes {
			t.Run(name+"-"+mode, func(t *testing.T) {
				p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-tow.json"), name+"-"+mode)
				p.continuous = true
				f := p.f
				if f.level() != 27 || !f.inBasin(f.anchor()) || !f.done("basin_relief") || f.done("basin_tow") {
					t.Fatal("expected level 27 after the return punt")
				}
				xp := f.Progress.XP
				switch mode {
				case "skiff":
					pilotTowRun(p, dir, 1, save)
				default:
					pilotLighter(p, mode, save)
				}
				if p.wipes != 0 || f.Progress.XP-xp != f.secondToll.basin.Jobs[basinTow].Quest.XP || !f.done("basin_tow") {
					p.fail("missed the tow")
				}
				reportPassage(t, mode, p.campaign)
				p.continuous = false
				trialCheckpoint(p, dir)
				p.visit(basinBack)
				if p.v.Council == nil || !strings.Contains(p.v.Council.Clue, f.secondToll.wood.Jobs[21].Quest.Name) {
					p.fail("lost Itta lead")
				}
				save("lead")
			})
		}
	}
}

func pilotLighter(p *pilgrimage, mode string, save func(string)) {
	c, f := p.campaign, p.f
	d := &f.secondToll.basin
	j := d.Jobs[basinTow]
	store := j.Steps[0].Site
	c.acceptQuest(j.Quest.ID)
	boatTravel(c, f.place(store).point)
	c.visit(store)
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Tow.Lighter.Warn) || f.foe(lighterPole) != nil || f.foe(lighterSling) != nil {
		c.fail("no warning before raid")
	}
	save("offer")
	replyPier(c, store, ":flatboat")
	if c.v.Council == nil || c.v.Council.Clue != d.Tow.Lighter.Help {
		c.fail("lost risk warning")
	}
	save("plan")
	action := "fight"
	food := f.lighterMeal()
	stock := f.count(food)
	mark := lighterBoth
	if mode == "feed" {
		action = "feed:" + food
		mark = lighterHold | lighterBit(lighterPole)
	}
	c.tick("reply:toll:" + store + ":" + action)
	for range 30 {
		if c.v.Combat {
			break
		}
		c.tick("")
	}
	if !c.v.Combat || f.Marks[lighterMark] != mark {
		c.fail("no boarding")
	}
	save("ambush")
	if mode == "retreat" {
		c.input(fieldCommand{Go: true, point: f.place(j.Steps[1].Site).point})
		for range 200 {
			if f.Marks[lighterMark] == 0 && !c.v.Combat {
				break
			}
			c.tick("")
		}
		if c.v.Combat || f.Marks[lighterMark] != 0 || c.wipes > 0 {
			c.fail("lost escape")
		}
	} else {
		for range 100 {
			if c.wipes > 0 || f.Marks[lighterMark] == lighterWon {
				break
			}
			if f.Marks[lighterMark] == lighterHold && !c.v.Combat {
				save("held")
				if f.count(food) != stock-1 || f.foe(lighterSling) != nil {
					c.fail("first wave let slinger through")
				}
				if c.v.Party[f.Leader].HP*4 < c.v.Party[f.Leader].MaxHP*3 && f.count("ration") > 0 {
					c.packedBreak(f.Leader, "ration")
				}
				pierChoice(c, store, ":sling")
				continue
			}
			if c.v.Combat {
				c.fight()
			} else {
				c.tick("")
			}
		}
		if mode == "feed" {
			stock--
		}
		if f.count(food) != stock {
			c.fail("wrong supper count")
		}
		if f.Marks[lighterMark] != lighterWon || c.wipes > 0 {
			c.fail(fmt.Sprintf("lost flatboat at %v mark %d", f.anchor(), f.Marks[lighterMark]))
		}
	}
	trips := []int{4}
	if mode == "retreat" {
		trips = []int{2, 2}
	}
	for i, load := range trips {
		boatTravel(c, f.place(store).point)
		verb := ":lash"
		if load == 2 {
			verb = ":two"
		}
		pierChoice(c, store, verb)
		if i == 0 {
			save("loaded")
		}
		for n := 1; n < towDock; n++ {
			site := j.Steps[n].Site
			boatTravel(c, f.place(site).point)
			v := c.v.Basin.Tow
			if v.Load != load || v.Wet == 0 || f.Marks[towLost] != 0 {
				c.fail("lost cargo at " + site)
			}
			c.t.Logf("%s %d aboard, %d%% wet", site, v.Load, v.Wet)
			pierChoice(c, site, ":bail")
		}
		boatTravel(c, f.place(basinLaunch).point)
		pierChoice(c, basinLaunch, ":land")
	}
	c.visit(j.Quest.NPC)
	c.claim(j.Quest.ID)
	save("result")
}

func TestLighterRecovery(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"wipe", "meal", "spill", "old"} {
		t.Run(mode, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			j := f.secondToll.basin.Jobs[basinTow]
			q := j.Quest
			store := j.Steps[0].Site
			f.questItem("done:wood_sills", 1)
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(basinFirst, 1)
			f.questItem(basinRescued, 3)
			f.warpInFormation(f.place(store).point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "lighter.json"), trialDir: dir}
			order := func(verb string) { c.f.detourHost = store; c.f.pierReply("reply:toll:" + store + ":" + verb) }
			order("lash")
			order("fight")
			if f.Marks[towLoad] != 0 || f.Marks[lighterMark] != 0 {
				c.fail("unearned boat")
			}
			switch mode {
			case "old":
				f.questItem(q.Event, 2)
				trialCheckpoint(p, dir)
				order("flatboat")
				order("two")
				if c.f.Marks[lighterMark] != 0 || c.f.Marks[towLoad] != 2 {
					c.fail("lost old tow")
				}
			case "meal":
				order("flatboat")
				order("feed:mill_soup")
				if f.Marks[lighterMark] != lighterPlan {
					c.fail("free ambush")
				}
				order("skiff")
				f.questItem("done:"+sieveQuest, 1)
				f.questItem(sieveMethod, 1)
				food := f.lighterMeal()
				f.give(food, 1)
				order("flatboat")
				f.memories = append(f.memories, questDef{ID: "test_reserved", Item: food, Goal: 1})
				f.questItem("accepted:test_reserved", 1)
				if f.boardLighter("feed:"+food) || f.count(food) != 1 {
					c.fail("used a reserved meal")
				}
				f.give(food, 1)
				order("feed:" + food)
				order("feed:" + food)
				if f.count(food) != 1 || f.Marks[lighterMark] != lighterHold|1 {
					c.fail("replayed meal")
				}
				f.lighterDrop(lighterPole)
				trialCheckpoint(p, dir)
				if c.f.Marks[lighterMark] != lighterHold || c.f.foe(lighterSling) != nil {
					c.fail("lost hold on reload")
				}
				order("lash")
				order("sling")
				if c.f.Marks[towLoad] != 0 || c.f.Marks[lighterMark] != 2 {
					c.fail("skipped slinger")
				}
			case "spill":
				f.Marks[lighterMark] = lighterWon
				order("lash")
				f.Marks[towWet] = 99000
				trialCheckpoint(p, dir)
				f = c.f
				if f.Marks[towLoad] != 4 || f.Marks[towWet] != 99000 {
					c.fail("lost full tow")
				}
				f.takeTowWater(f.anchor(), f.anchor().add(point{Z: 1}))
				if f.Marks[towLoad] != 2 || f.Marks[towLost] == 0 || f.progress(q) != 0 {
					c.fail("lost both halves")
				}
				order("moor")
				order("lash")
				if f.Marks[towLoad] != 4 || f.Marks[towWet] != 0 {
					c.fail("no new launch")
				}
			case "wipe":
				order("flatboat")
				order("fight")
				c.tick("")
				trialCheckpoint(p, dir)
				f = c.f
				f.graveyards = true
				e := f.foe(lighterPole)
				if f.Marks[lighterMark] != lighterBoth || e == nil || f.foe(lighterSling) == nil {
					c.fail("lost boarding on reload")
				}
				for range 3 {
					f.hurt(e, f.Leader, 5000, true)
				}
				if !f.departed() || f.Marks[lighterMark] != 0 || f.foe(lighterPole) != nil || f.foe(lighterSling) != nil || f.progress(q) != 0 {
					c.fail("raiders camped the body")
				}
			}
		})
	}
}
