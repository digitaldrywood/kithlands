package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func choirPilot(t *testing.T, dir string, boss bool) *pilgrimage {
	mk := fresh
	water := 1
	if boss {
		mk = marchingTrio
		water = 2
	}
	f := mk(t)
	f.openSchool()
	f.awardXP(10707 - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place("salt_clerk").point)
	for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_water", "coal_lift", sowFinish} {
		f.questItem("done:"+id, 1)
	}
	f.questItem(coalWater, water)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "choir.json")}
	if f.place(choirHoist).ID != "" || f.inChoir(f.anchor()) {
		t.Fatal("live Choir leak")
	}
	trialCheckpoint(p, dir)
	return p
}

func TestKilnChoir(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p := choirPilot(t, dir, i != 0)
			pierChoice(p.campaign, coalTram, ":out")
			pierChoice(p.campaign, choirHoist, ":leave")
			if p.f.inChoir(p.f.anchor()) || p.f.choirAccess() || len(p.f.mesh.route(p.f.place(choirHoist).point, p.f.place(choirReturn).point)) != 0 {
				t.Fatal("early access")
			}
			pilotKilnChoir(p, dir, i+1, i != 0)
		})
	}
}

func pilotKilnChoir(p *pilgrimage, dir string, valve int, boss bool) {
	pilotChoirShift(p, dir, valve, boss, 0)
}

func pilotChoirShift(p *pilgrimage, dir string, valve int, boss bool, shift int) {
	pilotChoirWithDraw(p, dir, valve, boss, shift, nil)
}

func pilotChoirWithDraw(p *pilgrimage, dir string, valve int, boss bool, shift int, atDraw func()) {
	pilotChoirRoute(p, dir, valve, boss, shift, atDraw, nil)
}
func pilotChoirRoute(p *pilgrimage, dir string, valve int, boss bool, shift int, atDraw func(), call func(string)) {
	c := p.campaign
	d := c.f.secondToll.coal.Choir
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	for _, i := range []int{0, 1, 2, 4, 3} {
		j := d.Jobs[i]
		q := j.Quest
		if c.f.done(q.ID) || i == 3 && !boss {
			continue
		}
		if c.v.Level < q.Level {
			c.fail("underlevel " + q.ID)
		}
		if i != 0 && !c.f.inChoir(c.f.anchor()) {
			pierChoice(c, choirHoist, ":sink")
		}
		if i > 0 {
			p.bunk("choir_bunk")
		}
		c.acceptQuest(q.ID)
		if i == 1 && atDraw != nil {
			atDraw()
		}
		if i == 0 {
			mintGuide(p, q.ID, choirHoist, false)
			cage := c.f.place(choirHoist).Name
			if !strings.Contains(mintGuideEntry(c.t, c.v, q.ID).Objective, cage) {
				c.fail("missing lift upstairs")
			}
			pierChoice(c, choirHoist, ":sink")
			trialCheckpoint(p, dir)
			task := mintGuideEntry(c.t, c.v, q.ID).Objective
			if strings.Contains(strings.ToLower(task), "cage") || !strings.Contains(task, "lamp") {
				c.fail("wrong directions downstairs: " + task)
			}
		}
		for n := range j.Steps {
			if i == 4 && n == 1 && c.f.Marks[cartPhase] == cartReady {
				pilotSlate(p, dir, q, !p.continuous && shift == 0)
			}
			if shift == i && n == 1 && i > 0 {
				continue
			}
			s := c.f.choirStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			if shift != 0 && i == 0 && n == 1 {
				pilotHood(p, dir, q, s.Site)
			}
			if i == 0 && n == 1 && c.f.Marks[lampPhase] == lampChoice {
				c.beforeRoadFight()
				pilotLamps(p, dir, boss, nil)
				s = c.f.choirStep(i, n)
			}
			if i == 2 && n == 0 && c.f.bridgeThreat() {
				action := "fight"
				if c.f.Marks[bridgeAlarm] == bridgeWet {
					action = "hose"
				}
				c.beforeRoadFight()
				if p.wantAwning() && strings.HasSuffix(os.Getenv("KITHLANDS_AWNING"), "call") {
					pilotChainThieves(p, "awning", p.saveMintGuide)
				} else {
					pilotChainThieves(p, action, nil)
				}
				s = c.f.choirStep(i, n)
			}
			if shift == i && i > 0 && n == 0 {
				pilotTovaCall(p, dir, i, q, s)
				continue
			}
			if i == 3 && n == 0 && call != nil {
				call(s.Site)
				continue
			}
			if i == 3 && n == 1 {
				c.beforeRoadFight()
				pilotChoirKeeper(p, s.Site)
				break
			}
			choice := s.Correct
			if i == 3 && n == 0 {
				choice = c.f.choirSupply()
				if c.f.Marks[strikerFelt] == wrapDrum {
					choice = 0
				}
				if out := os.Getenv("KITHLANDS_ORR_PROOF"); out != "" {
					c.visit(s.Site)
					c.t.Setenv("KITHLANDS_YARD_PROOF", out)
					yardProof(c.t, c.f, fmt.Sprintf("striker-%d-%d.json", choice, c.f.Progress.XP))
				}
			}
			if i == 2 && c.f.Marks[leafBlank] == leafReed && shift != 2 {
				if n == 1 {
					c.visit(s.Site)
					saveCopperLeaf(p, "valve")
					choice = 1
				}
				if n == 2 {
					c.visit(s.Site)
					saveCopperLeaf(p, "pipe")
					pierChoice(c, s.Site, fmt.Sprintf(":2:%d", 1-choice))
					if c.f.progress(q) != 2 || c.f.choirTime() <= 0 {
						c.fail("wrong note advanced chord")
					}
				}
			}
			if i == 4 && n == 0 {
				choice = valve - 1
			}
			if i == 0 && n == 1 && !p.continuous {
				pierChoice(c, s.Site, ":1:0")
				if c.f.progress(q) != 1 {
					c.fail("bad draught")
				}
			}
			if i == 2 && n == 2 {
				trialCheckpoint(p, dir)
				if !boss && !p.continuous && shift != 2 {
					for k := 0; k < 400 && c.f.choirTime() > 0; k++ {
						c.turn("")
					}
					c.turn("")
					first := j.Steps[0].Site
					mintGuide(p, q.ID, first, true)
					pierChoice(c, first, ":2:0")
					if c.f.progress(q) != 1 {
						c.fail("stale valve")
					}
					s = c.f.choirStep(i, 1)
					pierChoice(c, s.Site, ":1:0")
					s = c.f.choirStep(i, n)
				}
			}
			if i == 2 && n == 3 && p.continuous && os.Getenv("KITHLANDS_STRIKER") != "" {
				c.visit(s.Site)
				pilotStriker(c, s.Site, os.Getenv("KITHLANDS_STRIKER"))
			} else if i == 1 && n == 1 && c.roles != nil && c.roles.matched != nil && os.Getenv("KITHLANDS_GRATE") != "" {
				c.visit(s.Site)
				pilotGrate(c, s.Site, os.Getenv("KITHLANDS_GRATE"), nil)
			} else {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			}
			if c.wipes != wipes || c.f.progress(q) != n+1 {
				c.fail("Choir step " + s.Site)
			}
			if n == 0 {
				trialCheckpoint(p, dir)
			}
		}
		if i == 0 {
			mintGuide(p, q.ID, choirReturn, false)
			pierChoice(c, choirReturn, ":rise")
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		if i == 4 && p.continuous && os.Getenv("KITHLANDS_CAGE_PARCEL") == "fitters" {
			saveFerra(c, "report")
			c.tick("talk:" + q.ID)
			if report := c.f.fitterReport(); report == "" || c.v.Council == nil || c.v.Council.Errand == nil || !strings.Contains(c.v.Council.Clue, report) {
				c.fail("missing fitter report")
			}
		}
		if i == 3 {
			p.turnInFitting(q, 0)
			if p.fittings != nil {
				c.equipFitting(q)
			}
		} else {
			c.claim(q.ID)
		}
		trialCheckpoint(p, dir)
		if i == 4 && p.continuous && os.Getenv("KITHLANDS_CAGE_PARCEL") != "" {
			pilotCageShipment(p, dir)
		}
		if q.ID == "coal_roof" && p.wantAwning() {
			p.saveMintGuide("roof")
			c.visit(choirReturn)
			if c.v.Council == nil || c.f.awningEnd() == "" || !strings.Contains(c.v.Council.Clue, c.f.awningEnd()) {
				c.fail("missing spare roof outcome")
			}
			c.t.Logf("Shelter: %s", c.f.awningEnd())
		}
		c.t.Logf("Choir %s %d XP at %.1fs", q.ID, c.f.Progress.XP, c.f.Elapsed)
	}
	if c.f.Marks[choirRoof] != valve || c.f.foe(choirKeeper) != nil || c.v.Level < 20 {
		c.fail("lost Choir progress")
	}
	pierChoice(c, choirReturn, ":home")
	if p.continuous && os.Getenv("KITHLANDS_FERRA") == "1" && os.Getenv("KITHLANDS_CAGE_PARCEL") == "" {
		pilotFerraParcel(p, dir)
	}
	if !c.f.near(c.f.place(coalHome)) {
		c.fail("wrong return")
	}
	c.t.Logf("Choir elite %t %.1fs XP %d to %d kills %d min HP %d%% downs %d", boss, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func pilotChoirKeeper(p *pilgrimage, site string) {
	c := p.campaign
	d := c.f.secondToll.coal.Choir
	e := c.f.foe(choirKeeper)
	if e == nil {
		c.fail("no warden")
	}
	c.input(fieldCommand{Formation: "spread"})
	start, stock, wipes := c.f.Elapsed, c.f.count(d.Prize), c.wipes
	pickup := c.collectNearby
	c.collectNearby = false
	c.input(fieldCommand{Go: true, point: c.f.place(site).point})
	for k := 0; k < 60 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
		c.turn("")
	}
	c.turn("engage:" + choirKeeper)
	for k := 0; k < 750 && c.f.Marks[choirCall] != 0 && c.wipes == wipes; k++ {
		if k > 20 && !c.v.Combat && len(c.f.path) == 0 {
			c.fail("lost Orr")
		}
		if !c.companionCombat() && c.f.rescuing(e) && liveBlast(e) {
			if e.CrewBeat == 0 && e.Cast == d.Phases[0].Name && e.Remaining > 1.5 {
				c.tick("interrupt")
			} else if exit := c.v.Party[c.f.Leader].DodgeExit; exit != nil {
				c.input(fieldCommand{Go: true, point: *exit})
			} else {
				c.tick("")
			}
			continue
		}
		c.fight()
	}
	c.t.Logf("Keeper fight %.1fs HP %v min %d%% downs %d", c.f.Elapsed-start, c.f.Progress.HP, c.low, c.downs)
	if c.f.Marks[choirCall] != 0 || e.LootID == "" || stock != c.f.count(d.Prize) {
		c.fail("Orr survived or automatic loot")
	}
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(d.Prize) < stock+2 {
		c.fail("missing crystals")
	}
	c.collectNearby = pickup
}

func TestKilnChoirWipe(t *testing.T) {
	dir := trialBandDir(t)
	for _, walk := range []bool{false, true} {
		t.Run(fmt.Sprint(walk), func(t *testing.T) {
			p := choirPilot(t, dir, true)
			f := p.f
			f.graveyards = true
			d := f.secondToll.coal.Choir
			for _, j := range d.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			q := d.Jobs[3].Quest
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			f.questItem(choirCall, 1)
			f.revivePatrol(choirKeeper)
			e := f.foe(choirKeeper)
			if e == nil {
				t.Fatal("boss absent")
			}
			f.warpInFormation(e.point)
			e.Chasing = true
			e.HP /= 2
			for k := 0; k < 3; k++ {
				f.hurt(e, f.Leader, 5000, true)
			}
			if !f.departed() || e.Chasing || e.HP != e.MaxHP {
				t.Fatal("failed reset after wipe")
			}
			trialCheckpoint(p, dir)
			f = p.f
			f.graveyards = true
			if !f.departed() || f.foe(choirKeeper) == nil || f.progress(q) != 1 {
				t.Fatal("lost encounter on reload")
			}
			if walk {
				pulse(f, fieldCommand{Action: "recovery:release"})
				if f.anchor() != f.place(choirReturn).point {
					t.Fatal("outside Choir after release")
				}
				pulse(f, fieldCommand{Action: "recovery:walk"})
				waitFor(t, f, f.canReclaim)
				pulse(f, fieldCommand{Action: "recovery:reclaim"})
				if f.departed() || f.ReturningGrace <= 0 {
					t.Fatal("cannot reclaim")
				}
			} else {
				pulse(f, fieldCommand{Action: "recovery:revive"})
				if f.Afterlife == nil || f.Afterlife.Stage != "weak" || f.anchor() != f.place(choirReturn).point {
					t.Fatal("wrong revival")
				}
				use(t, f, choirReturn)
				f.reply("reply:toll:" + choirReturn + ":rise")
				if f.inChoir(f.anchor()) {
					t.Fatal("trapped after wipe")
				}
			}
		})
	}
}

func TestOilThiefSolo(t *testing.T) {
	dir := trialBandDir(t)
	for _, hero := range []string{"rook:flame", "alden:cleave"} {
		t.Run(hero, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, dodgeWarnings: true, patrolCasts: map[string]int{}}
			c.tick("create:" + hero + ":Dana")
			if c.v.Creating || f.Progress.Size != 1 {
				t.Fatal("expected solo founder")
			}
			f.openSchool()
			i, e := f.liveFoe(choirThief)
			if e == nil {
				t.Fatal("missing Oil thief")
			}
			patrol := f.currentPatrol(i)
			if patrol.Opener == nil || patrol.Opener.VolleyBeyond != 2 || patrol.FollowUp == nil || patrol.FollowUp.Windup < 2 {
				t.Fatal("missing close counter or torch warning")
			}
			f.awardXP(f.rules.Levels[e.Level-1] - f.Progress.XP)
			f.rest(&f.Progress)
			q := f.secondToll.coal.Choir.Jobs[1].Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(coalWater, 1)
			f.warpInFormation(e.add(point{X: -9}))
			c.v = f.frame(false)
			start := f.Progress.HP[0]
			c.turn("engage:" + e.ID)
			for c.ticks < 500 && c.wipes == 0 && e.HP > 0 {
				c.fight()
			}
			t.Logf("Oil thief %.1fs HP %d to %d, low %d%%, counters %d, casts %v", float64(c.combat)/10, start, f.Progress.HP[0], c.low, c.counters, c.patrolCasts)
			if c.patrolCasts[patrol.Opener.Name] != 1 || (c.patrolCasts[patrol.FollowUp.Name] == 1) != (hero == "rook:flame") {
				t.Fatal("unexpected torch sequence", c.patrolCasts)
			}
			if f.Marks[choirLens] != lensSaved && hero == "alden:cleave" || f.Marks[choirLens] != lensMelted && hero == "rook:flame" {
				t.Fatal("incorrect torch outcome", f.Marks[choirLens])
			}
			if c.kills != 1 || c.wipes != 0 || e.HP > 0 {
				t.Fatal("failed to defeat thief")
			}
		})
	}
}

func TestThiefLensEligibility(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.coal.Choir
	q := d.Jobs[1].Quest
	e := f.foe(choirThief)
	f.questItem("done:"+q.After, 1)
	check := func() {
		t.Helper()
		pile := &lootPile{}
		f.coalDrop(e, pile)
		if len(pile.Items) != 0 || f.Marks[choirLens] != 0 {
			t.Fatal("lens outside the east lamp job")
		}
	}
	check()
	f.questItem("accepted:"+q.ID, 1)
	f.Marks[coalWater] = 2
	check()
	f.Marks[coalWater] = 1
	f.questItem(q.Event, 1)
	check()
	delete(f.Marks, q.Event)
	f.resolveThiefLens(nil)
	e.disengage()
	pile := &lootPile{}
	f.coalDrop(e, pile)
	if f.Marks[choirLens] != lensMelted || len(pile.Items) != 0 {
		t.Fatal("retreat restored melted amber")
	}
}

func TestEarnedThiefLens(t *testing.T) {
	path := os.Getenv("KITHLANDS_LENS_REPLAY")
	if path == "" {
		t.Skip("requires a trial east hot lamp save at Pell")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"idle", "close", "handoff"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, path, mode)
			c := p.campaign
			f := c.f
			c.pressure = &partyPressure{}
			c.patrolCasts = map[string]int{}
			c.patrolStops = map[string]int{}
			d := f.secondToll.coal.Choir
			q := d.Jobs[1].Quest
			if f.Progress.Size != 3 || f.choirSupply() != 0 || f.Marks["accepted:"+q.ID] != 1 || f.progress(q) != 0 {
				t.Fatal("expected an east lamp trio")
			}
			if mode == "handoff" {
				j := 1
				c.input(fieldCommand{Leader: &j})
			}
			stock := f.count(d.Lens.Item)
			site := d.Jobs[1].Steps[0].Site
			c.input(fieldCommand{Go: true, point: f.place(site).point})
			for i := 0; i < 450 && !c.v.Combat; i++ {
				c.tick("")
			}
			e := f.foe(choirThief)
			if !c.v.Combat || e == nil || c.v.Target != choirThief {
				t.Fatal("thief not engaged")
			}
			save("spill")
			start := f.Elapsed
			i, _ := f.liveFoe(choirThief)
			opener := f.currentPatrol(i).Opener.Name
			if mode == "close" {
				c.input(fieldCommand{Go: true, point: e.point})
			}
			for i := 0; i < 480 && c.v.Combat; i++ {
				if mode == "idle" || mode == "close" && e.Cast == opener {
					c.tick("")
				} else {
					c.fight()
				}
			}
			t.Logf("%s %.1fs, %d hits, %d damage, %d direct heals for %d plus %d passive, casts %v stops %v", mode, f.Elapsed-start, c.pressure.hits, c.pressure.damage, c.pressure.casts, c.pressure.heal, c.pressure.passive, c.patrolCasts, c.patrolStops)
			if c.kills != 1 || c.downs != 0 || f.count(d.Lens.Item) != stock || mode == "handoff" && c.patrolStops[opener] == 0 {
				t.Fatal("unexpected resolution")
			}
			loot := e.LootID
			trialCheckpoint(p, dir)
			save("body")
			want := lensSaved
			if mode == "idle" {
				want = lensMelted
			}
			if c.f.Marks[choirLens] != want {
				t.Fatal("lost lens decision")
			}
			duplicate := &lootPile{}
			c.f.coalDrop(e, duplicate)
			if len(duplicate.Items) > 0 {
				t.Fatal("duplicate amber")
			}
			if want == lensSaved {
				if loot == "" {
					t.Fatal("no corpse")
				}
				c.turn("approach-loot:" + loot)
				for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
					c.turn("")
				}
				c.turn("loot:" + loot + ":all")
				c.turn("loot:" + loot + ":all")
				if c.f.count(d.Lens.Item) != stock+1 {
					c.fail("wrong lens count")
				}
			}
			c.visit(site)
			save("lamp")
			pierChoice(c, site, ":0:1")
			if c.f.progress(q) != 1 {
				c.fail("lamp blocked")
			}
		})
	}
}

func TestEarnedWestCondense(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned solo183.json and trio183.json at the post-Mint handoff")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			if p.f.Progress.Size != 1+2*side || !p.f.done("salt_wages") || p.f.done("coal_wind") {
				t.Fatal("expected post-Mint party")
			}
			p.continuous = true
			orchardApproach(p, side, 2, false)
			reserveGear(p, hold)
			pilotYard(p, dir, false, 4)
			pilotSounding(p, dir, side == 1)
			reserveGear(p, hold)
			pilotChoirWithDraw(p, dir, side+1, side == 1, 0, func() {
				if p.f.choirSupply() != 1 || p.v.Level != 19 {
					t.Fatal("expected west at level 19")
				}
				path := filepath.Join(t.TempDir(), "pell.json")
				if err := p.f.save(path); err != nil {
					t.Fatal(err)
				}
				t.Run("filter", func(t *testing.T) { checkEarnedFilter(t, dir, path, name) })
				modes := []string{"basic", "active"}
				if side == 1 {
					modes = append(modes, "handoff")
				}
				for _, mode := range modes {
					t.Run(mode, func(t *testing.T) { checkWestCondense(t, dir, path, name, mode) })
				}
			})
			if !p.f.done("coal_roof") || p.wipes != 0 {
				t.Fatal("failed west route")
			}
			p.continuous = false
			p.checkpoint("West route return")
		})
	}
}

func checkWestCondense(t *testing.T, dir, path, name, mode string) {
	p, save := earnedDrillFrom(t, dir, path, "west-"+name+"-"+mode)
	c, f := p.campaign, p.f
	c.pressure = &partyPressure{}
	c.patrolStops = map[string]int{}
	c.patrolCasts = map[string]int{}
	if mode == "handoff" {
		rook := 1
		c.input(fieldCommand{Leader: &rook})
		if f.Leader != rook || f.Lineup[rook] != "rook" {
			t.Fatal("expected Rook to take over")
		}
	}
	site := f.choirStep(1, 0).Site
	c.input(fieldCommand{Go: true, point: f.place(site).point})
	for i := 0; i < 450 && !c.v.Combat; i++ {
		c.tick("")
	}
	i, e := f.liveFoe("choir_midge")
	if !c.v.Combat || e == nil || c.v.Target != e.ID {
		t.Fatal("steam bladder not engaged")
	}
	save("pull")
	opener := f.currentPatrol(i).Opener.Name
	start := f.Elapsed
	poisoned := false
	if mode == "basic" {
		c.tick("engage:" + e.ID)
	}
	for i := 0; i < 480 && c.v.Combat; i++ {
		if mode == "basic" {
			c.tick("")
		} else {
			c.fight()
		}
		for _, id := range f.Lineup[:f.Progress.Size] {
			poisoned = poisoned || f.Cooldowns["poison:"+id] > 0
		}
	}
	t.Logf("%.1fs, low %d%%, damage %d, direct heals %d, poison %t, stops %v", f.Elapsed-start, c.low, c.pressure.damage, c.pressure.casts, poisoned, c.patrolStops)
	if c.patrolCasts[opener] == 0 || c.v.Combat {
		t.Fatal("unresolved opener or fight")
	}
	if mode == "basic" {
		if !poisoned || c.pressure.damage == 0 {
			t.Fatal("standing in steam had no cost")
		}
		if f.Progress.Size == 1 && c.wipes != 1 || f.Progress.Size == 3 && (c.kills != 1 || c.downs != 0 || c.pressure.casts == 0) {
			t.Fatal("unexpected unassisted outcome")
		}
		return
	}
	if poisoned || c.kills != 1 || c.downs != 0 || c.wipes != 0 {
		t.Fatal("failed to avoid the poison")
	}
	if mode == "handoff" && c.patrolStops[opener] == 0 {
		t.Fatal("missed interrupt")
	}
}

func TestOrrStriker(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []int{1, hammerDamped, pipeDamped} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			p := choirPilot(t, dir, true)
			f := p.f
			d := &f.secondToll.coal.Choir
			for _, j := range d.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			q := d.Jobs[3].Quest
			f.questItem("accepted:"+q.ID, 1)
			site := d.Jobs[3].Steps[0].Site
			f.warpInFormation(f.place(site).point)
			if mode == 1 {
				f.questItem(choirCall, 1)
				f.questItem(q.Event, 1)
				f.revivePatrol(choirKeeper)
			} else {
				f.kilnChoirReply(site, "0:2")
				if f.Marks[choirCall] != 0 {
					t.Fatal("unknown tone called Orr")
				}
				f.kilnChoirReply(site, fmt.Sprintf("0:%d", mode-hammerDamped))
				f.kilnChoirReply(site, "0:0")
			}
			trialCheckpoint(p, dir)
			f = p.f
			d = &f.secondToll.coal.Choir
			i, e := f.liveFoe(choirKeeper)
			if e == nil || f.Marks[choirCall] != mode || f.progress(q) != 1 {
				t.Fatal("lost striker choice", f.Marks[choirCall], f.progress(q))
			}
			e.HP = e.MaxHP / 2
			initial := e.HP
			f.choirImpact(e, d.Phases[0].Name, 2)
			want := d.Repair
			if mode == hammerDamped {
				want = 0
			} else if mode == pipeDamped {
				want = d.Striker.Repair
			}
			if e.HP-initial != e.MaxHP*want*2/100 {
				t.Fatal("wrong repair", e.HP-initial)
			}
			f.warpInFormation(e.point)
			e.Chasing = true
			for j := range f.Progress.Size {
				f.Mana[j] = 40
				f.Members[j] = e.point
			}
			f.Mana[striker] = 100
			f.Members[striker].X += 1
			phase := f.combatSpec(e.fieldEnemy).Phases[1]
			f.markLevy(e, phase, tank)
			if e.AOEX != f.Members[striker].X {
				t.Fatal("missed richest mana target")
			}
			if cue := f.frame(false).Enemies[i]; cue.PriorityWarning != (mode != 1) || cue.CastWarning != phase.Levy.Warning {
				t.Fatal("lost pitch warning", cue.CastWarning)
			}
			f.advanceFoe(i, phase.Windup)
			drain := 0
			if mode == hammerDamped {
				drain = d.Striker.Drain
			}
			if f.Mana[striker] != 100-float64(drain) || e.Aftershock != (mode != pipeDamped) {
				t.Fatalf("mana %.1f echo %t", f.Mana[striker], e.Aftershock)
			}
		})
	}
}

func TestEarnedOrrStriker(t *testing.T) {
	path := os.Getenv("KITHLANDS_GLASS_STRIKER")
	if path == "" {
		t.Skip("requires three earned heroes at the glass striker")
	}
	dir := trialBandDir(t)
	for choice, label := range []string{"hammer", "pipe"} {
		t.Run(label, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, path, "orr-"+label)
			c := p.campaign
			d := &c.f.secondToll.coal.Choir
			q := d.Jobs[3].Quest
			if c.f.Progress.Size != 3 || !c.f.done(q.After) || c.f.progress(q) != 0 || c.f.Marks[choirCall] != 0 {
				t.Fatal("wrong striker save")
			}
			site := d.Jobs[3].Steps[0].Site
			pierChoice(c, site, fmt.Sprintf(":0:%d", choice))
			trialCheckpoint(p, dir)
			c.input(fieldCommand{Formation: "spread"})
			e := c.f.foe(choirKeeper)
			if e == nil {
				t.Fatal("no keeper")
			}
			c.input(fieldCommand{Go: true, point: c.f.place(d.Jobs[3].Steps[1].Site).point})
			for k := 0; k < 60 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
				c.turn("")
			}
			c.turn("engage:" + choirKeeper)
			c.pressure = &partyPressure{}
			seen := map[string]bool{}
			for n := 0; n < 750 && c.wipes == 0 && c.f.Marks[choirCall] != 0; n++ {
				for i, phase := range d.Phases[:2] {
					if e.Cast == phase.Name && liveBlast(e) && !seen[phase.Name] {
						seen[phase.Name] = true
						save(fmt.Sprintf("note-%d", i))
					}
				}
				c.fight()
			}
			if c.wipes != 0 || c.f.Marks[choirCall] != 0 || e.LootID == "" || c.f.progress(q) != q.Goal || len(seen) == 0 {
				t.Fatal("lost encounter", c.wipes, e.HP, c.f.progress(q), seen)
			}
			t.Logf("Orr %s heard %v, low %d%% damage %d healing %d", label, seen, c.low, c.pressure.damage, c.pressure.heal)
		})
	}
}

func TestOrrDrum(t *testing.T) {
	dir := trialBandDir(t)
	for _, trio := range []bool{false, true} {
		t.Run(fmt.Sprintf("trio=%t", trio), func(t *testing.T) {
			p := choirPilot(t, dir, trio)
			f := p.f
			d := &f.secondToll.coal.Choir
			for _, j := range d.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem("accepted:"+d.Jobs[3].Quest.ID, 1)
			f.questItem(choirCall, hammerDamped)
			f.revivePatrol(choirKeeper)
			i, e := f.liveFoe(choirKeeper)
			center := e.point
			far := center.add(point{Z: -6})
			f.warpInFormation(far)
			for j := range f.Progress.Size {
				f.Members[j] = far
			}
			e.HP = e.MaxHP / 4
			e.Phase = 3
			e.Threat[0] = 1
			e.Chasing = true
			phase := d.Phases[2]
			want := e.HP - e.MaxHP*d.Shatter/100
			roar := func() { f.markCast(e, phase.Name, phase.Windup, phase.Radius, center) }
			roar()
			f.advanceFoe(i, phase.Windup)
			if !e.DrumCracked || e.Aftershock || e.HP != want {
				t.Fatal("first miss", e.DrumCracked, e.Cast, e.HP, want)
			}
			f.Members[0] = center
			roar()
			if cue := f.frame(false).Enemies[i]; !cue.PriorityWarning || cue.CastWarning != d.Striker.Bait {
				t.Fatal("missing bait cue", cue.CastWarning)
			}
			f.Members[0] = far
			f.advanceFoe(i, phase.Windup)
			if e.HP != want || e.Aftershock {
				t.Fatal("bait and evade", e.HP, e.Cast)
			}
			roar()
			trialCheckpoint(p, dir)
			f = p.f
			i, e = f.liveFoe(choirKeeper)
			if cue := f.frame(false).Enemies[i]; !cue.PriorityWarning || cue.ReboundTarget == "" || cue.CastWarning != fmt.Sprintf(d.Striker.Empty, cue.ReboundTarget) {
				t.Fatal("empty after reload", cue.CastWarning, cue.ReboundTarget)
			}
			f.advanceFoe(i, phase.Windup)
			if !e.Aftershock || e.Cast != phase.Rebound || e.HP != want || e.Remaining != f.rules.Resonance.Windup || (point{e.AOEX, e.AOEZ}) != far {
				t.Fatal("empty drum follow-up", e.Cast, e.Remaining, e.HP)
			}
			trialCheckpoint(p, dir)
			f = p.f
			i, e = f.liveFoe(choirKeeper)
			if cue := f.frame(false).Enemies[i]; !cue.PriorityWarning || cue.CastWarning != d.Striker.Slate {
				t.Fatal("missing slate cue", cue.CastWarning)
			}
			hp := f.Progress.HP
			for j := range f.Progress.Size {
				f.Members[j] = center
			}
			f.advanceFoe(i, e.Remaining)
			if f.Progress.HP != hp || e.Aftershock {
				t.Fatal("escaped slate", hp, f.Progress.HP, e.Cast)
			}
			roar()
			if f.stopCast(e) != phase.Name || e.Aftershock {
				t.Fatal("interrupted roar still dropped slate")
			}
			e.disengage()
			if e.DrumCracked {
				t.Fatal("drum stayed broken after retreat")
			}
		})
	}
}

func TestEarnedRoofBell(t *testing.T) {
	source := os.Getenv("KITHLANDS_ROOF_BELL")
	if source == "" {
		t.Skip("set KITHLANDS_ROOF_BELL to a fresh trial trio at the striker before opening the roof line")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"dorm", "cage"} {
		t.Run(name, func(t *testing.T) {
			p := wireCrewPilot(t, dir, source, 1)
			c := p.campaign
			d := c.f.secondToll.coal.Choir
			j := d.Jobs[4]
			orr := d.Jobs[3]
			if c.f.Marks[choirRoof] != 0 || c.f.progress(d.Jobs[2].Quest) != 3 {
				t.Fatal("expected unopened slate line")
			}
			pierChoice(c, strikerSite, ":3:0")
			p.claim("coal_interval")
			p.acceptQuest(j.Quest.ID)
			c.visit(j.Steps[0].Site)
			if c.v.Council == nil || len(c.v.Council.Replies) < 2 || c.v.Council.Replies[side].Label != d.RoofHelp.Choices[side] {
				c.fail("no slate preview")
			}
			p.saveMintGuide(name + "-points")
			replyPier(c, j.Steps[0].Site, fmt.Sprintf(":0:%d", side))
			if c.f.roofCrew() != 0 {
				t.Fatal("crew before delivery")
			}
			pilotSlate(p, dir, j.Quest, false)
			pierChoice(c, j.Steps[1].Site, ":1:0")
			p.claim(j.Quest.ID)
			p.acceptQuest(orr.Quest.ID)
			c.visit(strikerSite)
			p.saveMintGuide(name + "-striker")
			p.continuous = false
			trialCheckpoint(p, dir)
			if c.f.roofCrew() != side+1 {
				t.Fatal("roof lost")
			}
			c.visit(strikerSite)
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.RoofHelp.Offer[side]) {
				c.fail("missing crew pledge")
			}
			replyPier(c, strikerSite, ":0:0")
			c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: c.f.Lineup[c.f.Leader], Switch: "auto"}})
			c.input(fieldCommand{Formation: "spread"})
			start := c.f.Elapsed
			i, e := c.f.liveFoe(choirKeeper)
			op := c.f.currentPatrol(i).Opener
			c.input(fieldCommand{Go: true, point: c.f.place(orr.Steps[1].Site).point})
			for k := 0; k < 60 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
				c.tick("")
			}
			c.tick("engage:" + choirKeeper)
			seen := false
			for k := 0; k < 750 && c.f.Marks[choirCall] != 0 && c.wipes == 0; k++ {
				if e.Cast == op.Name && liveBlast(e) {
					if !seen {
						cue := c.v.Enemies[i]
						if cue.CastWarning != d.RoofHelp.Warning[side] || !cue.PriorityWarning {
							t.Fatal("lost bell warning", cue.CastWarning)
						}
						p.saveMintGuide(name + "-bell")
						seen = true
					}
					if exit := c.v.Party[c.f.Leader].DodgeExit; exit != nil {
						c.input(fieldCommand{Go: true, point: *exit})
					} else {
						c.tick("")
					}
					if !liveBlast(e) {
						t.Logf("after bell HP=%d/%d stun=%.2f message=%s", e.HP, e.MaxHP, e.Stun, c.f.Progress.Message)
						if e.Stun < op.Recovery-.15 || side == 1 && e.Stun < op.Recovery+d.RoofHelp.Hold-.15 || side == 0 && e.HP > e.MaxHP-e.MaxHP*d.RoofHelp.Brine/100 {
							t.Logf("crew positions %+v", c.f.Members)
							c.fail("missed crew response")
						}
					}
					continue
				}
				c.fight()
			}
			if !seen || c.wipes > 0 || c.f.progress(orr.Quest) != orr.Quest.Goal || e.LootID == "" {
				c.fail("lost duel")
			}
			t.Logf("Orr %.1fs, min %d%%", c.f.Elapsed-start, c.low)
		})
	}
}

func TestRoofBell(t *testing.T) {
	dir := trialBandDir(t)
	for _, team := range []bool{false, true} {
		t.Run(fmt.Sprint(team), func(t *testing.T) {
			p := choirPilot(t, dir, team)
			f := p.f
			f.questItem(choirCall, choirRescue)
			f.questItem("done:coal_roof", 1)
			d := &f.secondToll.coal.Choir
			for _, test := range []struct {
				roof     int
				response string
			}{
				{0, "clear"}, {1, "clear"}, {2, "clear"}, {1, "block"}, {2, "hit"}, {1, "empty"}, {2, "interrupt"},
			} {
				f.Marks[choirRoof] = test.roof
				f.revivePatrol(choirKeeper)
				i, e := f.liveFoe(choirKeeper)
				op := f.currentPatrol(i).Opener
				center := e.point
				far := e.add(point{Z: -6})
				f.warpInFormation(far)
				for j := range f.Progress.Size {
					f.Members[j] = far
				}
				if test.response != "empty" {
					f.Members[0] = center
				}
				f.Shield = 0
				e.Chasing = true
				e.Hits = 2
				f.markCast(e, op.Name, op.Windup, op.Radius, center)
				want, stun := e.MaxHP, 0.0
				switch test.response {
				case "clear":
					f.Members[0] = far
					stun = op.Recovery
					switch test.roof {
					case 1:
						want -= want * d.RoofHelp.Brine / 100
					case 2:
						stun += d.RoofHelp.Hold
					}
				case "block":
					f.Shield = 5
				case "interrupt":
					f.stopCast(e)
				}
				if e.Remaining > 0 {
					f.advanceFoe(i, e.Remaining)
				}
				if e.HP != want || e.Stun != stun || e.CrewBeat != 0 || f.Marks[choirCall] != choirRescue {
					t.Fatalf("%+v hp %d/%d stun %.2f/%.2f beat %d", test, e.HP, want, e.Stun, stun, e.CrewBeat)
				}
			}
		})
	}
}
