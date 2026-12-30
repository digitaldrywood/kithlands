package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotQuietBoards(c *campaign) {
	c.t.Helper()
	for i := 0; i < 3 && c.f.nextBoard() != nil; i++ {
		row := mintGuideEntry(c.t, c.v, "shoal_salt")
		if row.Beacon == nil || row.Beacon.ID != "shoal_quiet_boards" {
			c.fail("missing quiet crossing " + row.Objective)
		}
		walkShore(c, []point{row.Beacon.point})
	}
	if c.f.sampleHeld() || c.f.Marks[quietStride] != 4 {
		c.fail("quiet crossing unfinished")
	}
}

func TestReserveQuietBoards(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned solo183 and trio183")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			source, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			source.continuous = true
			pilotShoalRoute(source, dir, side, nil, "", "shoal_salt")
			j := source.f.secondToll.shoals.Jobs[3]
			if side == 0 {
				scoutShoal(source.campaign, j.Steps[0].Site, shaleSlug, loftHound, point{X: 12, Z: -2})
			}
			source.visit(j.Steps[0].Site)
			if source.wipes > 0 || source.v.Council == nil {
				source.fail("missed cask")
			}
			trialCheckpoint(source, dir)
			for _, route := range []string{"quiet", "ring"} {
				t.Run(route, func(t *testing.T) {
					p, save := earnedDrillFrom(t, dir, source.path, "boards-"+name+"-"+route)
					c := p.campaign
					start := c.f.Elapsed
					reclaimed := 0
					c.f.graveyards = true
					c.visit(j.Steps[0].Site)
					save("choice")
					if route == "quiet" {
						replyPier(c, j.Steps[0].Site, ":0:0:0")
						save("west")
						b := mintGuideEntry(c.t, c.v, j.Quest.ID).Beacon
						if b == nil {
							c.fail("no approach beacon")
						}
						walkShore(c, []point{b.add(point{X: -7})})
						save("approach")
						pilotQuietBoards(c)
						if c.kills != 0 {
							c.fail("quiet passage pulled guards")
						}
					} else {
						replyPier(c, j.Steps[0].Site, ":alarm")
						save("alert")
						if side == 0 && c.v.Party[0].HP < c.v.Party[0].MaxHP && c.f.count("ration") > 0 {
							c.tick("consume:ration")
							for k := 0; k < 160 && c.f.supply.Cast != ""; k++ {
								c.tick("")
							}
							if c.meals != 1 {
								c.fail("lost supper before guard fight")
							}
						}
						c.input(fieldCommand{Go: true, point: c.f.place(j.Steps[1].Site).point})
						linked := false
						for i := 0; i < 860 && c.f.Marks[saltWatch] > 0; i++ {
							if c.f.departed() {
								if side != 0 || c.wipes != 1 || reclaimed != 0 || c.kills != 1 || !linked {
									c.fail("guard wipe before securing one side")
								}
								reclaimGuardCrossing(p, dir, save)
								reclaimed++
								continue
							}
							if dog, guard := c.f.foe("shoal_barker"), c.f.foe("shoal_decoy"); !linked && dog != nil && guard != nil && dog.Chasing && guard.Chasing {
								linked = true
								save("linked")
								if side == 0 {
									c.turn("engage:shoal_decoy")
									continue
								}
							}
							if c.v.Combat && !linked && c.f.foe("shoal_decoy") != nil {
								c.tick("engage:shoal_decoy")
							} else if c.v.Combat {
								c.fight()
							} else if len(c.f.path) == 0 {
								c.input(fieldCommand{Go: true, point: c.f.place(j.Steps[1].Site).point})
							} else {
								c.tick("")
							}
						}
						if !linked || c.kills != 2 || c.f.Marks[saltWatch] != 0 || c.wipes != reclaimed {
							c.fail(fmt.Sprintf("guards linked=%v kills=%d wipes=%d mask=%d", linked, c.kills, c.wipes, c.f.Marks[saltWatch]))
						}
					}
					trialCheckpoint(p, dir)
					if route == "ring" {
						site := j.Steps[1].Site
						c.visit(site)
						save("well")
						choice := []string{"water", "wire"}[side]
						replyPier(c, site, ":well:"+choice)
						save("draw")
						trialCheckpoint(p, dir)
						if c.f.Marks[wellChoice] != []int{wellWater, wellWire}[side] {
							c.fail("lost the well at the scales")
						}
					}
					pierChoice(c, j.Steps[1].Site, ":1:1:0")
					pierChoice(c, j.Steps[2].Site, ":2:0:0")
					c.visit(j.Quest.NPC)
					save("return")
					xp := c.f.Progress.XP
					paid := c.f.roadCredit(j.Quest.ID)
					want := c.f.questXP(j.Quest.Level, j.Quest.XP)
					if paid != c.f.rules.RoadXP[j.Quest.ID].Foes[shaleSlug] {
						c.fail("missing slug credit before turn-in")
					}
					c.claim(j.Quest.ID)
					trialCheckpoint(p, dir)
					if !c.f.done(j.Quest.ID) || c.f.Progress.XP-xp+paid != want || c.wipes != reclaimed {
						c.fail("wrong salt outcome")
					}
					t.Logf("Crossed in %.1fs, %d kills, low %d%%, %d meals, %d wipes, %d reclaims", c.f.Elapsed-start, c.kills, c.low, c.meals, c.wipes, reclaimed)
				})
			}
		})
	}
}

func reclaimGuardCrossing(p *pilgrimage, dir string, save func(string)) {
	p.t.Helper()
	watch := p.f.Marks[saltWatch]
	if watch != 1 && watch != 2 {
		p.fail("lost surviving guard")
	}
	save("fallen")
	p.tick("recovery:release")
	trialCheckpoint(p, dir)
	p.f.graveyards = true
	if p.v.Afterlife == nil || p.v.Afterlife.Stage != "spirit" || p.f.Marks[saltWatch] != watch {
		p.fail("lost guard after release")
	}
	p.tick("recovery:walk")
	for i := 0; i < 300 && !p.f.canReclaim(); i++ {
		p.tick("")
	}
	if !p.f.canReclaim() {
		p.fail("no path back to the quay")
	}
	p.tick("recovery:reclaim")
	if p.v.Afterlife != nil || p.f.Marks[saltWatch] != watch || p.f.ReturningGrace <= 0 {
		p.fail("unsafe reclaim")
	}
	save("reclaimed")
	for _, id := range []string{"shoal_decoy", "shoal_barker"} {
		if saltWatchBit(id) == watch && p.f.foe(id) != nil {
			p.tick("engage:" + id)
			return
		}
	}
	p.fail("surviving guard absent on reclaim")
}

func TestQuietBoardRecovery(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[15] - f.Progress.XP)
	f.rest(&f.Progress)
	j := f.secondToll.shoals.Jobs[3]
	q := j.Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.Pinned = q.ID
	f.warpInFormation(point{-48, 1451})
	f.shoalReply(j.Steps[0].Site, "0:0:0")
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "cross.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	walkShore(c, []point{{-38, 1451}})
	c.f.shoalReply(j.Steps[1].Site, "1:1:0")
	if c.f.Marks[quietStride] != 1 || c.f.progress(q) != 1 {
		c.fail("missed board accepted")
	}
	for range 9 {
		c.input(fieldCommand{DX: -1, DZ: -1})
	}
	if c.f.Marks[quietStride] != 2 {
		c.fail("could not step back to chalk")
	}
	trialCheckpoint(p, dir)
	if row := mintGuideEntry(t, c.v, q.ID); row.Beacon == nil || row.Beacon.point != c.f.secondToll.shoals.Crossing.Boards[1].point {
		c.fail("missed second board on reload")
	}
	pilotQuietBoards(c)
	if mintGuideEntry(t, c.v, q.ID).Beacon != nil {
		c.fail("board still marked at scales")
	}
}

func TestEarnedBoardRecovery(t *testing.T) {
	src := os.Getenv("KITHLANDS_BOARD_REPLAY")
	if src == "" {
		t.Skip("requires solo alert and prior-version weighing saves")
	}
	dir := trialBandDir(t)
	old, _ := earnedDrillFrom(t, dir, filepath.Join(src, "old.json"), "old")
	j := old.f.secondToll.shoals.Jobs[3]
	if old.f.progress(j.Quest) != 1 || old.f.sampleHeld() {
		old.fail("old sample intercepted")
	}
	pierChoice(old.campaign, j.Steps[1].Site, ":1:1:0")
	if old.f.progress(j.Quest) != 2 {
		old.fail("legacy sample lost")
	}
	p, save := earnedDrillFrom(t, dir, filepath.Join(src, "alert.json"), "alarm")
	p.f.graveyards = true
	p.input(fieldCommand{Go: true, point: p.f.place(j.Steps[1].Site).point})
	for range 740 {
		if p.f.departed() {
			break
		}
		p.tick("")
	}
	if p.wipes != 1 || !p.f.departed() || p.f.Marks[saltWatch] == 0 {
		p.fail("missed defeat")
	}
	save("fallen")
	trialCheckpoint(p, dir)
	p.f.graveyards = true
	p.tick("recovery:revive")
	if p.f.departed() || p.v.Afterlife == nil || p.v.Afterlife.Stage != "weak" {
		p.fail("no graveyard recovery")
	}
	cask := j.Steps[0].Site
	if p.f.foe(shaleSlug) != nil {
		scoutShoal(p.campaign, cask, shaleSlug, loftHound, point{X: 12, Z: -2})
	}
	pierChoice(p.campaign, cask, ":muffle")
	trialCheckpoint(p, dir)
	p.f.shoalReply(cask, "alarm")
	if p.f.Marks[saltWatch] != 0 || p.f.foe("shoal_decoy") != nil || p.f.foe("shoal_barker") != nil || p.f.progress(j.Quest) != 1 {
		p.fail("guards returned")
	}
	pilotQuietBoards(p.campaign)
	pierChoice(p.campaign, j.Steps[1].Site, ":1:1:0")
	if p.f.progress(j.Quest) != 2 || p.wipes != 1 {
		p.fail("recovery lost sample")
	}
}

func TestShaleWell(t *testing.T) {
	dir := trialBandDir(t)
	for _, choice := range []string{"wire", "water", "muffle"} {
		t.Run(choice, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[15] - f.Progress.XP)
			f.rest(&f.Progress)
			j := f.secondToll.shoals.Jobs[3]
			f.questItem("done:"+j.Quest.After, 1)
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.Pinned = j.Quest.ID
			cask, scale := j.Steps[0].Site, j.Steps[1].Site
			f.warpInFormation(f.place(cask).point)
			f.shoalReply(cask, "alarm")
			if f.Marks[saltWatch] != 3 {
				t.Fatal("no guards")
			}
			start := f.count("water")
			if choice == "muffle" {
				f.shoalReply(cask, "muffle")
				f.Marks[quietStride] = 4
			} else {
				for _, id := range []string{"shoal_barker", "shoal_decoy"} {
					if f.wellOpen() {
						t.Fatal("living guard at well")
					}
					f.lightshipDrop(f.foe(id), &lootPile{})
				}
				f.shoalReply(scale, "well:water")
				if f.Marks[wellChoice] != 0 {
					t.Fatal("remote draw")
				}
			}
			f.warpInFormation(f.place(scale).point)
			f.Marks[bellCharge] = 1
			f.shoalReply(scale, "well:"+choice)
			f.shoalReply(scale, "well:water")
			f.shoalReply(scale, "well:wire")
			want := start
			if choice == "water" {
				want += f.secondToll.shoals.Crossing.Well.Bottles
			}
			if choice == "wire" {
				d := &f.secondToll.shoals
				for i, label := range []string{d.Crossing.Well.West, d.Crossing.Well.East} {
					f.Marks[falseBell] = i + 1
					if cue := f.bellInstruction(&d.Echo.Stops[i]); cue.Task != label || cue.Line != label {
						t.Fatal("stale shock warning", cue)
					}
				}
			}
			if f.count("water") != want || f.progress(j.Quest) != 1 || f.wellOpen() || f.wireLive(bankOoze) != (choice != "wire") || f.onBellWire(ferryman) != (choice != "wire") || (f.Marks[bellCharge] == 0) != (choice == "wire") {
				t.Fatalf("well %d bottles %d charge %d", f.Marks[wellChoice], f.count("water"), f.Marks[bellCharge])
			}
		})
	}
}
