package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestMasterBreakout(t *testing.T) {
	masterRoutes(t, "anchor", []string{"kest", "fenn"}, pilotBreakout)
}

func pilotBreakout(c *campaign) { runBreakout(c, nil) }

func runBreakout(c *campaign, save func(string)) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "two_ports_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	d := f.drills["anchor"]
	for n, target := range []string{"iron_key", "iron_sapper"} {
		step := d.Steps[n]
		guided := false
		for _, row := range c.v.Quests {
			if row.ID == id && row.Action == "use:"+step.Entry && strings.Contains(row.Objective, f.ability(f.tacticSkill(d.Skill)).Name) {
				guided = true
			}
		}
		if !guided {
			c.fail("missing direction " + target)
		}
		entry := f.place(step.Entry).point
		c.input(fieldCommand{Go: true, point: entry})
		for range 400 {
			if e := f.foe(target); e != nil && e.dist(f.anchor()) < 8 && f.mesh.clear(f.anchor(), e.point) {
				break
			}
			if c.v.Combat {
				c.fight()
			} else if len(f.path) == 0 {
				if f.anchor().dist(entry) < 1 {
					c.fail("reached start without finding " + target)
				}
				c.input(fieldCommand{Go: true, point: entry})
			} else {
				c.tick("")
			}
		}
		c.t.Log("approach", target, f.anchor(), f.Progress.HP[0], f.Mana[0], c.v.Message)
		waiting, pinned := false, false
		c.turn("engage:" + target)
		for range 200 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[0] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id || c.v.Combat && f.Target != target {
				c.fight()
				continue
			}
			if !waiting && c.v.Focus != nil && strings.HasPrefix(c.v.Focus.CampCue, "Follow") {
				if save != nil {
					save("follow")
				}
				waiting = true
			}
			if c.v.Focus != nil && strings.HasPrefix(c.v.Focus.CampCue, "Pin now") {
				gateMarked := false
				for _, row := range c.v.Quests {
					if row.ID == id && row.Action == "use:"+step.Site {
						gateMarked = true
					}
				}
				if !gateMarked {
					c.fail("gate missing during chase")
				}
				if !pinned && save != nil {
					save(target)
				}
				pinned = true
				c.tick("slash")
			} else if len(f.path) == 0 && e.dist(f.anchor()) > 2.3 {
				c.tick("engage:" + target)
			} else {
				c.tick("")
			}
		}
		if !pinned || n == 1 && !waiting || f.Marks["drill:"+id] != n+1 {
			c.fail("no earned arrest " + target)
		}
	}
	c.visit("warden")
	c.claim(id)
	c.visit("camp")
	v := f.masteryView(home).Talents.Stance
	if v == nil || v.Switch == "" || v.Chosen {
		c.fail("no alternate stance")
	}
	c.tick(v.Switch)
	c.t.Logf("CL04.3 %s elapsed=%.1f encounters=%d low=%d", home, f.Elapsed-start, c.encounters, c.low)
}

func TestMasterShortChain(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rook", "mira", "kest"} {
		f.unlock(id)
	}
	f.openSchool()
	f.changeClass("kest:anchor")
	f.swap("kest")
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	d, q := f.masterDrill("kest")
	if d == nil || d.Class != "anchor" || f.Lineup[0] != "kest" {
		t.Fatal("missing Ironbound", f.Lineup, f.Progress.Message)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no offer")
	}
	for i := range f.Foes {
		f.holdDrill(&f.Foes[i])
	}
	e := f.foe(d.Steps[0].ID)
	if e == nil {
		t.Fatal("no runner")
	}
	f.Target = e.ID
	if focus := f.focusReadout(); focus.KillXP != 0 || focus.Quest == nil {
		t.Fatal("misleading XP", focus)
	}
	e.point = f.anchor()
	f.Cooldowns[d.Skill] = 1
	if cue := f.focusReadout().CampCue; strings.HasPrefix(cue, "Pin now") || !strings.Contains(cue, "1.0 s") {
		t.Fatal("pin on cooldown", cue)
	}
	delete(f.Cooldowns, d.Skill)
	mana := f.Mana[tank]
	f.Mana[tank] = 0
	if cue := f.focusReadout().CampCue; !strings.Contains(cue, "mana") {
		t.Fatal("pin without mana", cue)
	}
	f.Mana[tank] = mana
	e.point = f.place(d.Steps[0].Site).point
	e.Chasing = true
	if !f.breakout(e, .1) || f.Target != "" || e.HP != 0 || f.progress(q) != 0 || f.Progress.Message != d.Steps[0].Retry {
		t.Fatal("escape did not reset")
	}
	if rows := f.drillBook(nil); len(rows) != 1 || rows[0].To != d.Steps[0].Entry {
		t.Fatal("lost escape route")
	}
	f.questItem(q.Event, q.Goal)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("claim")
	}
	f.warp(f.rules.Spawn)
	v := f.learnedDrill("kest")
	if v == nil || v.Switch == "" {
		t.Fatal("missing alternate")
	}
	f.chooseMastery(v.Switch[len("mastery:"):])
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 30, D: 30}}, nil)
	f.Foes = f.Foes[:3]
	for i := range f.Foes {
		other := &f.Foes[i]
		other.point = point{X: []float64{1, 2.7, 3}[i]}
		other.HP, other.Chasing = 500, true
	}
	f.castSlash(&f.Foes[0])
	if f.Foes[0].Lockdown != 3.5 || f.Foes[1].Lockdown != 3.5 || f.Foes[2].Bind != 0 || !f.ability(f.tacticSkill("slash")).AOE {
		t.Fatal("wrong radius or duration", f.classEffect(0), f.Foes[0].Lockdown, f.Foes[1].Lockdown, f.Foes[2].Bind)
	}
}

func TestEarnedIronboundRecruit(t *testing.T) {
	recruitForIslands(t, "kest", "iron", "anchor")
}

func TestEarnedSkaldRecruit(t *testing.T) {
	p, save, dir := recruitForIslands(t, "fenn", "skald", "song")
	trainAtShelf(p, save, dir, "fenn")
}

func recruitForIslands(t *testing.T, id, tag, career string) (*pilgrimage, func(string), string) {
	t.Helper()
	source := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if source == "" {
		t.Skip("requires earned trio Coal Orchard save")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillPilot(t, dir, source, "trio", tag)
	c := p.campaign
	c.budget = &journeyBudget{}
	c.measureGearWear()
	if !c.f.done("coal_roof") || c.f.unlocked(id) || c.f.done("shoal_writ") {
		c.fail("expected company before recruitment and the islands")
	}
	recallDrillPilot(c)
	offered := false
	for _, hero := range c.v.Roster {
		if hero.ID == id && !hero.Available && hero.Homeland != "" && slices.Contains(hero.Paths, career) {
			offered = true
			t.Logf("Recruit %s %s · %s · %v", id, hero.Homeland, hero.ClassID, hero.Paths)
		}
	}
	if !offered {
		c.fail("missing story for " + id)
	}
	save("roster")
	if id == "fenn" {
		c.turn("class:" + id + ":" + career)
	}
	p.recruit(id)
	c.visit("camp")
	if c.f.Lineup[1] != id {
		c.turn("swap:" + id)
	}
	t.Logf("%s recruited %v %d training L%d · %s", id, c.f.Lineup, c.f.Masteries[id].Training, c.f.heroLevel(id), c.v.Message)
	if c.f.Lineup[1] != id || !c.f.completedOrigin(id) {
		c.fail(id + " did not join")
	}
	p.campFit()
	trialCheckpoint(p, dir)
	save(id)
	pilotShoals(p, dir, 1)
	trialCheckpoint(p, dir)
	save("shoals")
	t.Logf("Shoals %d training L%d", c.f.Masteries[id].Training, c.f.heroLevel(id))
	pilotLightship(p, dir, 1)
	trialCheckpoint(p, dir)
	save("ship")
	t.Logf("Lightship %d training L%d", c.f.Masteries[id].Training, c.f.heroLevel(id))
	return p, save, dir
}

func TestEarnedIronboundShelf(t *testing.T) {
	src := os.Getenv("KITHLANDS_IRONBOUND_SHIP")
	if src == "" {
		t.Skip("requires iron-ship.json from TestEarnedIronboundRecruit")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, src, "iron")
	trainAtShelf(p, save, dir, "kest")
}

func trainAtShelf(p *pilgrimage, save func(string), dir, id string) {
	p.t.Helper()
	c := p.campaign
	if !c.f.done(diveFinal) || c.f.done("shelf_watch") || !c.f.completedOrigin(id) || c.f.Lineup[1] != id {
		c.fail("missing Lightship handoff")
	}
	c.budget = &journeyBudget{}
	mintGuide(p, "shelf_parallax", "salt_out", false)
	p.route("salt_out")
	pilotShelf(p, dir, 1)
	pierChoice(c, shelfSail, ":cross")
	trialCheckpoint(p, dir)
	save("watch")
	pilotShelfBell(p, dir, 1)
	save("bell")
	pilotShelfHaven(p, dir, 1)
	trialCheckpoint(p, dir)
	p.t.Logf("Haven %d training L%d", c.f.Masteries[id].Training, c.f.heroLevel(id))
	save("haven")
	if c.f.heroLevel(id) != 20 || c.wipes != 0 {
		c.fail("not ready for class practice")
	}
}

func TestEarnedIronbound(t *testing.T) {
	src := os.Getenv("KITHLANDS_IRONBOUND_HAVEN")
	if src == "" {
		t.Skip("requires iron-haven.json from TestEarnedIronboundShelf")
	}
	dir := trialBandDir(t)
	for _, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, "break-"+variant)
			c := p.campaign
			if !c.f.done(shelfHaven) || !c.f.completedOrigin("kest") || c.f.heroLevel("kest") != 20 {
				c.fail("expected earned Kest")
			}
			recallDrillPilot(c)
			if variant == "solo" {
				c.turn("class:rook:ward")
				c.turn("class:mira:cleave")
			}
			c.turn("class:kest:anchor")
			if variant == "trio" {
				c.turn("class:alden:chain")
				c.turn("swap:alden")
				c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: "kest", Switch: "auto"}})
			}
			c.visit("camp")
			trialCheckpoint(p, dir)
			d, q := c.f.masterDrill("kest")
			if d == nil || d.Class != "anchor" || c.f.Lineup[c.f.Leader] != "kest" || variant == "solo" && c.f.Progress.Size != 1 || variant == "trio" && (!c.f.signatures() || !c.f.allAutomatic()) {
				c.fail("formation")
			}
			start := c.f.Elapsed
			save("offer")
			runBreakout(c, save)
			trialCheckpoint(p, dir)
			save("short")
			for n := range 3 {
				v := c.f.masteryView("kest").Talents.Stance
				active := variant == "trio" && n != 1
				if v == nil || v.Chosen != (n != 1) || v.Active != active || v.Switch == "" || v.Effect != d.Description {
					c.fail("invalid selection")
				}
				effect := c.f.classEffect(tank)
				if active && (effect.Radius != 2.8 || effect.Seconds != 3.5) || !active && (effect.Radius != 4 || effect.Seconds != 2.5) {
					t.Fatalf("invalid effect %+v", effect)
				}
				if n < 2 {
					c.tick(v.Switch)
					trialCheckpoint(p, dir)
					if n == 0 {
						save("original")
					}
				}
			}
			if c.wipes != 0 || !c.f.done(q.ID) || c.f.PaidQuests[q.ID].XP != q.XP {
				c.fail("drill not earned")
			}
			t.Logf("Earned breakout %s %.1fs low %d%%", variant, c.f.Elapsed-start, c.low)
		})
	}
}
