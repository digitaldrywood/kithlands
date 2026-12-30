package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValveCompanion(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	f.ExplicitOffers = true
	d := &f.secondToll.coal.Choir
	q := d.Jobs[1].Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	site := f.choirStep(1, 1).Site
	f.warpInFormation(f.place(site).point)
	p.visit(site)
	if p.v.Council == nil || len(p.v.Council.Replies) != 3 {
		p.fail("changed untrained options")
	}
	hero := f.Lineup[1]
	lesson := f.classUtilities[f.hero(hero).ClassID].Quest.ID + "_" + hero
	f.questItem("done:"+lesson, 1)
	p.turn("use:" + site)
	if p.v.Council == nil || !strings.Contains(p.v.Council.Clue, f.hero(hero).Name) {
		t.Fatalf("no handoff for %s at %d, %s, %+v", hero, f.heroLevel(hero), lesson, p.v.Council)
	}
	leader := 1
	p.input(fieldCommand{Leader: &leader})
	read := ":grate:read:" + lesson
	pierChoice(p.campaign, site, read)
	replyPier(p.campaign, site, read+":back")
	if f.Marks[grateWave] != 0 || f.progress(q) != 1 || len(p.v.Council.Replies) != 4 {
		p.fail("could not decline")
	}
	replyPier(p.campaign, site, read)
	leader = 0
	p.input(fieldCommand{Leader: &leader})
	p.tick("reply:toll:" + site + read + ":0")
	if f.Marks[grateWave] != 0 || f.progress(q) != 1 {
		p.fail("stale reading accepted")
	}
	leader = 1
	p.input(fieldCommand{Leader: &leader})
	p.visit(site)
	if len(p.v.Council.Replies) == 4 {
		replyPier(p.campaign, site, read)
	}
	replyPier(p.campaign, site, read+":0")
	if f.Marks[grateWave] != grateSmoke|(2<<(2*f.choirSupply())) {
		p.fail("wrong wave")
	}
	trialCheckpoint(p, dir)
	f = p.f
	if !p.v.Combat || f.Marks[grateWave]&grateSmoke == 0 {
		p.fail("lost wave")
	}
	p.input(fieldCommand{Go: true, point: f.place(choirPrefix + "pipe").point})
	for range 150 {
		p.tick("")
		if !p.v.Combat {
			break
		}
	}
	if f.Marks[grateWave] != 0 || f.progress(q) != 1 || p.wipes != 0 {
		p.fail("unresolved retreat")
	}
	pierChoice(p.campaign, site, ":1:0")
	if f.Marks[grateResult] != grateCrawl {
		p.fail("lost crawl")
	}
}

func TestEarnedValveLessons(t *testing.T) {
	root := os.Getenv("KITHLANDS_GRATE_FOUNDERS")
	if root == "" {
		t.Skip("requires Rook Mint or valve saves from solo founders")
	}
	dir := trialBandDir(t)
	for side, career := range []string{"ward", "flame"} {
		t.Run(career, func(t *testing.T) {
			name := "rook-" + career
			source := filepath.Join(root, name+"-valve.json")
			_, err := os.Stat(source)
			fromMint := os.IsNotExist(err)
			if fromMint {
				source = filepath.Join(root, name+"-mint.json")
			}
			path := restSaveCopy(t, source)
			f, err := trialGame20(t).newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if f.Progress.Size != 1 || f.Lineup[0] != "rook" || f.hero("rook").ClassID != career || f.TrialReserveID != "" {
				t.Fatal("wrong founder")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, collectNearby: true, provisioned: true}
			p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true}
			d := &f.secondToll.coal.Choir
			draw := d.Jobs[1].Quest
			if fromMint {
				if f.level() != 15 || !f.done("salt_wages") || f.done("coal_wind") {
					p.fail("expected Mint")
				}
				if side == 0 {
					pilotSeam(c)
				} else {
					pilotBeacon(c)
				}
				p.visit("camp")
				p.saveMintGuide(name + "-trained")
				orchardApproach(p, 0, 2-side, true)
				pilotYard(p, dir, false, 4)
				pilotSounding(p, dir, false)
				lamp := d.Jobs[0]
				c.acceptQuest(lamp.Quest.ID)
				pierChoice(c, choirHoist, ":sink")
				pierChoice(c, lamp.Steps[0].Site, ":0:0")
				pilotLamps(p, dir, false, nil)
				pierChoice(c, lamp.Steps[1].Site, ":1:1")
				pierChoice(c, choirReturn, ":rise")
				c.visit(lamp.Quest.NPC)
				c.claim(lamp.Quest.ID)
				pierChoice(c, choirHoist, ":sink")
				p.bunk("choir_bunk")
				c.acceptQuest(draw.ID)
				first := f.choirStep(1, 0)
				pierChoice(c, first.Site, fmt.Sprintf(":0:%d", first.Correct))
				p.bunk("choir_bunk")
				p.saveMintGuide(name + "-valve")
			}
			site := f.choirStep(1, 1).Site
			lesson := f.classUtilities[career].Quest.ID + "_rook"
			if !f.done(lesson) || f.PaidQuests[lesson].XP <= 0 || f.progress(draw) != 1 {
				p.fail("missing lesson or valve")
			}
			c.visit(site)
			p.saveMintGuide(name + "-offer")
			verb := "grate:read:" + lesson
			replyPier(c, site, ":"+verb)
			_, tool, _ := d.Grate.tool(f)
			if tool == nil || c.v.Council == nil || c.v.Council.Question != tool.Question {
				p.fail("missing reading")
			}
			replyPier(c, site, fmt.Sprintf(":%s:%d", verb, 1-tool.Correct))
			if f.inBattle() || f.Marks[grateWave] != 0 || f.progress(draw) != 1 || c.v.Council == nil || c.v.Council.Question != tool.Retry {
				p.fail("unsafe retry")
			}
			pilotGrate(c, site, fmt.Sprintf("read:%s:%d", lesson, tool.Correct), func(stage string) {
				if f.Marks[grateWave]&(grateWedge-1) != 1<<(2*f.choirSupply()+side) {
					p.fail("wrong opening foe")
				}
				p.saveMintGuide(name + "-" + stage)
			})
			pierChoice(c, d.Jobs[1].Steps[2].Site, ":2:0")
			c.visit(draw.NPC)
			c.claim(draw.ID)
			if p.wipes != 0 || p.f != f || !f.done(draw.ID) {
				p.fail("lost fitters")
			}
			p.saveMintGuide(name + "-saved")
			p.continuous = false
			p.checkpoint("Valve lesson")
			p.acceptQuest("coal_interval")
			for n := range 4 {
				step := p.f.choirStep(2, n)
				if n == 1 && step.Site != d.Jobs[1].Steps[2].Site {
					p.fail("no fitter relay")
				}
				pierChoice(c, step.Site, fmt.Sprintf(":%d:0", n))
			}
			p.visit(d.Jobs[2].Quest.NPC)
			p.claim("coal_interval")
			if !p.f.done("coal_interval") || p.f.Marks[grateResult] != grateWon {
				p.fail("lost relay")
			}
		})
	}
}
