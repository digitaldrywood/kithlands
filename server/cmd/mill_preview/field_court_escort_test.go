package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCourtEscortPaths(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.ExplicitOffers = true
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.questItem("done:salt_flask", 1)
	paths := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Company[0].Role = f.hero(origin.ID).Role
			f.Progress.Size, f.Leader = 1, 0
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			_, lesson, ok := f.currentUtility()
			if !ok || f.escortLicensed() || len(f.escortBook(nil)) != 0 {
				t.Fatal("untrained", class, origin.ID)
			}
			f.questItem("done:"+lesson.ID, 1)
			q, r := f.escortQuest()
			if q.ID == "" || f.ability(f.tacticSkill(r.Skill)).Owner != 0 || f.escortLicensed() {
				t.Fatal("wrong role", class, origin.ID)
			}
			f.questItem("accepted:"+q.ID, 1)
			for _, s := range r.Legs {
				row := f.escortBook(nil)[0]
				if row.To != s.Site || !strings.Contains(row.Objective, f.ability(f.tacticSkill(r.Skill)).Name) {
					t.Fatal("wrong objective", row.Name, row.Objective)
				}
				f.escortDefeat(s.Enemy)
				if f.progress(q)%2 != 0 {
					t.Fatal("kill without demonstration")
				}
				f.questItem(q.Event, 1)
				f.escortDefeat(s.Enemy)
			}
			if f.progress(q) != q.Goal || f.escortLicensed() || strings.Contains(f.escortBook(nil)[0].Description, "%s") {
				t.Fatal("unclaimed", q.ID)
			}
			f.questItem("done:"+q.ID, 1)
			if !f.escortLicensed() {
				t.Fatal("seal missing", q.ID)
			}
			paths++
		}
	}
	t.Log(paths, "legal paths")
}

func TestEarnedCourtEscort(t *testing.T) {
	root := os.Getenv("KITHLANDS_ESCORTS")
	if root == "" {
		t.Skip("requires fresh founder matrix Mint saves")
	}
	dir := trialBandDir(t)
	for _, route := range []struct {
		name  string
		learn func(*campaign)
	}{
		{"alden-cleave", pilotSluice}, {"rook-flame", pilotBeacon}, {"mira-spring", pilotSpringhead},
		{"rook-ward", pilotSeam}, {"rook-leech", func(c *campaign) { pilotPrints(c, 0) }}, {"kest-anchor", pilotCapstan},
		{"alden-chain", pilotStag}, {"kest-frost", pilotFloe}, {"fenn-song", func(c *campaign) { pilotBallad(c, 1) }},
		{"fenn-barrier", pilotGlasscase}, {"mira-bloom", pilotSeedbed}, {"rook-oath", func(c *campaign) { pilotShelter(c, 1) }},
	} {
		t.Run(route.name, func(t *testing.T) {
			path := restSaveCopy(t, filepath.Join(root, route.name+"-mint.json"))
			f, err := trialGame20(t).newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if f.Progress.Size != 1 || f.level() != 15 || !f.done("salt_wages") || f.TrialReserveID != "" || f.Lineup[0]+"-"+f.hero(f.Lineup[0]).ClassID != route.name {
				t.Fatal("wrong trial input")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, collectNearby: true, provisioned: true}
			p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true}
			start := f.Elapsed
			p.previous = start
			route.learn(c)
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
			p.escortRoad(route.name, start)
		})
	}
}

func (p *pilgrimage) escortRoad(name string, start float64) {
	c := p.campaign
	save := func(stage string) {
		if root := os.Getenv("KITHLANDS_DRILL_SAVES"); root != "" {
			file := filepath.Join(root, name+"-"+stage+".json")
			if _, err := os.Stat(file); !os.IsNotExist(err) {
				c.t.Fatal(file)
			}
			if err := c.f.save(file); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	q, r := c.f.escortQuest()
	if q.ID == "" || c.f.escortLicensed() {
		c.fail("no new escort")
	}
	c.visit(q.NPC)
	save("offer")
	entered := c.f.Elapsed
	c.acceptQuest(q.ID)
	for i, s := range r.Legs {
		c.input(fieldCommand{Go: true, point: c.f.place(s.Site).point})
		acted := false
		for tick := 0; tick < 400 && c.f.progress(q) < 2*i+2; tick++ {
			e := c.f.foe(s.Enemy)
			if e == nil {
				c.fail("missed " + s.Counter)
			}
			if !c.v.Combat && e.dist(c.f.anchor()) > 10 {
				if len(c.f.path) == 0 {
					c.input(fieldCommand{Go: true, point: c.f.place(s.Site).point})
				} else if s.Counter == "range" && e.dist(c.f.anchor()) < 17 {
					c.tick("")
				} else {
					c.turn("")
				}
				continue
			}
			if c.v.Combat && c.v.Target != s.Enemy {
				c.fight()
				continue
			}
			if c.f.progress(q) == 2*i+1 {
				c.fight()
				continue
			}
			if !acted {
				save(fmt.Sprintf("lane%d", i))
				acted = true
			}
			if c.v.Target != e.ID {
				if s.Counter == "range" {
					c.tick("engage:" + e.ID)
				} else {
					c.turn("engage:" + e.ID)
				}
				continue
			}
			dist := e.dist(c.f.anchor())
			if s.Counter == "range" && c.f.readiness(c.f.ability(c.f.tacticSkill(r.Skill))).Reason != "" {
				c.tick("")
				continue
			}
			if s.Counter == "shield" && !c.f.guarded(c.f.Leader) {
				c.turn("guard")
				continue
			}
			ready := true
			switch s.Counter {
			case "finish":
				ready = e.HP*2 < e.MaxHP
			case "windup":
				ready = liveBlast(e)
			case "draw":
				ready = c.v.Party[c.f.Leader].HP < c.v.Party[c.f.Leader].MaxHP
			case "echo":
				ready = e.Hits > 0 && !liveBlast(e)
			case "close":
				if dist > s.Distance {
					c.input(fieldCommand{Go: true, point: e.point})
					continue
				}
			}
			if r.Skill == "mend" && c.f.injured(c.f.Progress) < 0 {
				ready = false
			}
			if !ready || c.v.Remaining > 0 {
				c.turn("")
				continue
			}
			c.turn(r.Skill)
		}
		if c.f.progress(q) != 2*i+2 {
			c.fail("failed " + s.Counter)
		}
		for ticks := 0; c.v.Combat && ticks < 100; ticks++ {
			c.fight()
		}
		c.visit("salt_camp")
	}
	c.visit(q.NPC)
	save("claim")
	c.claim(q.ID)
	p.continuous = false
	p.checkpoint("Runner seal")
	c.visit(courtLarder)
	save("larder")
	gold, stock := c.f.Gold, c.f.count("ration")
	pierChoice(c, courtLarder, ":buy:ration:6:6:"+fmt.Sprint(gold))
	if !c.f.escortLicensed() || c.f.count("ration") != stock+6 || c.f.Gold != gold-6 || c.wipes > 0 {
		c.fail("seal purchase or safety")
	}
	c.t.Logf("Escort %s %.1fs, %.1fs incl training, %d kills, low %d%%, %d downs", name, c.f.Elapsed-entered, c.f.Elapsed-start, c.kills, c.low, c.downs)
}

func TestCourtEscortRelay(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.ExplicitOffers = true
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.questItem("done:salt_flask", 1)
	for _, hero := range f.Lineup {
		m := f.Masteries[hero]
		m.Training = f.Progress.XP
		f.Masteries[hero] = m
		u := f.classUtilities[f.hero(hero).ClassID]
		f.questItem("done:"+u.Quest.ID+"_"+hero, 1)
	}
	f.rest(&f.Progress)
	f.warpInFormation(f.place("salt_jessa").point)
	lead := 1
	pulse(f, fieldCommand{Leader: &lead})
	q, r := f.escortQuest()
	if q.ID == "" || f.Leader != lead || r.Skill != "spark" || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("no Rook offer", q.ID)
	}
	e := f.foe(r.Legs[0].Enemy)
	f.warpInFormation(point{X: e.X - 4, Z: e.Z})
	e.HP = e.MaxHP/2 - 1
	f.resolveOrderedCast("spark", e, true, "")
	if f.progress(q) != 0 {
		t.Fatal("automatic cast earned credit")
	}
	e.HP = e.MaxHP/2 - 1
	f.resolveOrderedCast("spark", e, false, "")
	if f.progress(q) != 1 {
		t.Fatal("manual cast missed", f.progress(q), e.HP)
	}
	lead = 0
	pulse(f, fieldCommand{Leader: &lead})
	f.escortDefeat(e.ID)
	if f.Leader != lead || f.progress(q) != 2 || f.escortLicensed() {
		t.Fatal("lost progress on handoff", f.Leader, f.progress(q))
	}
	f.questItem(q.Event, 2)
	f.questItem("done:"+q.ID, 1)
	if f.escortLicensed() {
		t.Fatal("borrowed another hero's seal")
	}
	lead = 1
	pulse(f, fieldCommand{Leader: &lead})
	if !f.escortLicensed() {
		t.Fatal("seal did not follow qualified leader")
	}
	f.Gold = 100
	kit := f.provisionBundles(courtLarder)
	if kit[0].Count != 6 || kit[1].Count != 18 || kit[2].Count != 3 {
		t.Fatal("wrong seal quantities", kit)
	}
	stale := kit[2].action(f.Gold)
	lead = 0
	pulse(f, fieldCommand{Leader: &lead})
	f.buyProvisions(courtLarder, stale)
	if f.Gold != 100 || f.provisionBundles(courtLarder)[2].Count != 2 {
		t.Fatal("old leader’s price honored")
	}
}

func TestEarnedCourtParty(t *testing.T) {
	path := os.Getenv("KITHLANDS_ESCORT_PARTY")
	if path == "" {
		t.Skip("requires earned regular west road crew")
	}
	p, _ := earnedDrillFrom(t, fieldShared, path, "crew")
	c := p.campaign
	if c.f.Progress.Size != 3 || c.f.Lineup != [3]string{"alden", "rook", "mira"} {
		t.Fatal("wrong crew")
	}
	p.continuous = true
	start := c.f.Elapsed
	p.previous = start
	recallDrillPilot(c)
	lead := 1
	c.input(fieldCommand{Leader: &lead})
	pilotBeacon(c)
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	p.escortRoad("crew", start)
}

func TestEarnedCourtSolo(t *testing.T) {
	path := os.Getenv("KITHLANDS_ESCORT_SOLO")
	if path == "" {
		t.Skip("requires an earned public west road solo founder")
	}
	p, _ := earnedDrillFrom(t, fieldShared, path, "solo")
	c := p.campaign
	if c.f.Progress.Size != 1 || c.f.Lineup[0] != "alden" || !c.f.done("salt_flask") {
		t.Fatal("wrong solo founder")
	}
	p.continuous = true
	start := c.f.Elapsed
	p.previous = start
	recallDrillPilot(c)
	class := c.f.hero("alden").ClassID
	switch class {
	case "cleave":
		pilotSluice(c)
	case "oath":
		pilotShelter(c, 1)
	default:
		t.Fatal("expected Alden as a Mill Warden or Oathkeeper")
	}
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	p.escortRoad("public-"+class, start)
}
