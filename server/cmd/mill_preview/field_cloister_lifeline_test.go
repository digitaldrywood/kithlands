package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCloisterLifeline(t *testing.T) {
	for project := 1; project <= 2; project++ {
		t.Run(fmt.Sprint(project), func(t *testing.T) {
			c := eliteFixture(t, "sol", "side_payday", 9, true)
			c.f.openSchool()
			c.f.questItem("done:wage_table", 1)
			c.f.questItem("wage_service", project)
			c.f.questItem("side_payday:premium", 3-project)
			pilotCloisterLifeline(c, project, 3-project, false, project == 2)
		})
	}
}

func TestEarnedCloisterLifeline(t *testing.T) {
	src := os.Getenv("KITHLANDS_PAYDAY_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh rescues or KITHLANDS_PAYDAY_SAVES to two payday saves")
	}
	for project := 1; project <= 2; project++ {
		t.Run(fmt.Sprint(project), func(t *testing.T) {
			if src == "" {
				p := pilotFirstWage(t, project, project+1)
				p.campaign.turn("story:leave")
				pilotCloisterLifeline(p.campaign, project, project+1, true, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("payday%d.json", project)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_payday") || !f.done("wage_table") || f.done(lifelineQuest) || f.Marks["wage_service"] != project {
				t.Fatal("expected a completed delivery under each agreement")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotCloisterLifeline(c, project, project+1, true, true)
		})
	}
}

func pilotCloisterLifeline(c *campaign, project, premium int, earned, extra bool) {
	c.t.Helper()
	const prefix = lifelineQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "payday.json"), previous: c.f.Elapsed}
	c.turn("story:visit:sol:" + lifelineQuest)
	s := newHomelandPilot(c, "H09", "sol", prefix, "keld", false)
	v := func() lifelineView { return c.v.Side[lifelineQuest].(lifelineView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("lifeline%d%t%s.json", project, earned, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	reach := func(site string) string {
		c.t.Helper()
		c.approachQuest("use:" + prefix + site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != prefix+site {
			c.fail(fmt.Sprintf("wrong proximity at %s %+v", site, c.v.Nearby))
		}
		return "use:" + c.v.Nearby[0].ID
	}
	s.offer(lifelineQuest, 9)

	save("Keld")
	reach("nettan")
	s.say("nettan", 0)
	if !v().Following || v().Stage != 1 || v().Lane != project || v().Premium != premium {
		c.fail(fmt.Sprintf("wrong crew %+v", v()))
	}
	walk := func(to point) {
		c.input(fieldCommand{Go: true, point: to})
		for n := 0; n < 160 && len(c.f.path) > 0; n++ {
			c.tick("")
		}
		if c.f.anchor().dist(to) > .1 {
			c.fail(fmt.Sprintf("stranded at %v wanted %v", c.f.anchor(), to))
		}
	}
	walk(point{-1141, 13})
	if !v().Following || v().Z >= 19 {
		c.fail(fmt.Sprintf("escort lost %+v", v()))
	}
	save("Moving")
	p.checkpoint("Working rope")
	reach("nettan")
	s.say("nettan", 0)
	held := v().point
	walk(point{-1141, 8})
	if !v().Held || v().point != held {
		c.fail("hold ignored")
	}
	p.checkpoint("Held rope")
	if where, occupied := c.f.residentNear(held); !occupied || where != held {
		c.fail("formation lost Nettan after reload")
	}
	if _, occupied := c.f.residentNear(c.f.wage.watch.start); occupied {
		c.fail("formation still avoids the empty watch post")
	}
	reach("nettan")
	s.say("nettan", 0)
	if !earned {
		if project == 1 {
			c.turn("retreat")
			for n := 0; n < 40 && c.f.Visiting != ""; n++ {
				c.tick("")
			}
			if c.f.Visiting != "" {
				c.fail("recall failed")
			}
			p.checkpoint("Recalled")
			c.turn("story:visit:sol:" + lifelineQuest)
		} else {
			c.f.graveyards = true
			if !c.f.hurt(&c.f.Foes[0], c.f.Leader, 9000, true) {
				c.fail("party did not fall")
			}
			c.tick("")
			if c.f.departed() {
				c.tick("recovery:release")
				c.tick("recovery:revive")
			}
			if c.f.Visiting == "" {
				c.turn("story:visit:sol:" + lifelineQuest)
			}
			p.checkpoint("Relief after defeat")
		}
		if v().Following || !v().Held || s.row(lifelineQuest).Action != "use:"+prefix+"nettan" {
			c.fail(fmt.Sprintf("lost interruption %+v", v()))
		}
		reach("nettan")
		s.say("nettan", 0)
	}
	walk(point{-1141, 0})
	reach("anchor")
	s.say("anchor", 0)
	if v().Stage != 2 || !v().Held {
		c.fail("no hold at landing")
	}
	save("Landing")
	lane := []string{"west", "east"}[project-1]
	other := []string{"east", "west"}[project-1]
	reach(lane)
	save("Vent")
	s.say(lane, 0)
	if v().Cleared&(1<<(project-1)) == 0 {
		c.fail("vent open")
	}
	p.checkpoint("Closed vent")
	reach("nettan")
	if extra {
		s.say("nettan", 1)
		if premium == 1 {
			reach(other)
			s.say(other, 0)
		}
		if premium != 3 {
			reach("loft")
			save("Loft")
			s.say("loft", 0)
		}
		p.checkpoint("Signal loft")
		reach("nettan")
	}
	s.say("nettan", 0)
	if v().Stage != 3 || !v().Following || v().Rescued != extra {
		c.fail("failed muster")
	}
	if !earned {
		x := c.f.place(prefix + other).X
		walk(point{x, 0})
		walk(point{x, -12})
		if !v().Held {
			c.fail("watch crossed wrong gallery")
		}
		p.checkpoint("Wrong gallery")
		reach("nettan")
		s.say("nettan", 0)
		walk(point{x, 0})
	}
	x := c.f.place(prefix + lane).X
	walk(point{x, 0})
	walk(point{x, -11})
	save("Passage")
	if !v().Following || v().Z >= -9 {
		c.fail(fmt.Sprintf("failed to cross %+v", v()))
	}
	walk(point{x, -24})
	walk(point{-1137.5, -24})
	reach("refuge")
	save("Terms")
	s.say("refuge", 2-project)
	if v().Stage != 4 || v().Duty != 0 {
		c.fail("premature shift")
	}
	s.finish(lifelineQuest)
	c.turn("story:leave")
	p.checkpoint("Night watch")
	c.turn("story:visit:sol")
	action := reach("refuge")
	if v().Duty != 3-project || !v().Ready || v().Project != project || v().Rescued != extra || v().Following {
		c.fail("lost watch")
	}
	save("Duty")
	item := []string{"iron", "mill_soup"}[project-1]
	count := c.f.count(item)
	qty := 1
	if extra {
		qty++
	}
	c.tick(action)
	p.checkpoint("Night pay")
	c.tick(action)
	if c.f.count(item) != count+qty || v().Ready {
		c.fail("night pay duplicated or missed")
	}
	if !earned {
		c.f.RestMinutes += 1440
		c.tick(action)
		if c.f.count(item) != count+qty*2 || v().Ready {
			c.fail("missed relief")
		}
	}
}

func TestLifelineBounds(t *testing.T) {
	f := fresh(t)
	var world struct {
		Origins []struct {
			ID string
			fieldRect
		}
		Areas []struct {
			ID, Story string
			fieldRect
		}
	}
	if err := json.Unmarshal(f.raw, &world); err != nil {
		t.Fatal(err)
	}
	var bounds fieldRect
	for _, a := range world.Origins {
		if a.ID == "sol" {
			bounds = a.fieldRect
		}
	}
	if bounds.D == 0 {
		t.Fatal("missing Cloister map")
	}
	for _, a := range world.Areas {
		if !strings.HasPrefix(a.ID, "sol_trail_lifeline_") {
			continue
		}
		for _, b := range world.Areas {
			if b.Story != "sol" || strings.HasPrefix(b.ID, "sol_trail_lifeline_") || a.ID == "sol_trail_lifeline_0" {
				continue
			}
			if math.Abs(a.X-b.X) < (a.W+b.W)/2 && math.Abs(a.Z-b.Z) < (a.D+b.D)/2 {
				t.Errorf("gallery overlaps %s and %s", a.ID, b.ID)
			}
		}
	}
	for _, s := range f.world.Sites {
		if !strings.HasPrefix(s.ID, "side_lifeline_") {
			continue
		}
		if !bounds.inside(s.point) {
			t.Errorf("outside chart %s", s.ID)
		}
		if p, _ := f.mesh.project(s.point); p != s.point {
			t.Errorf("off path %s: %v", s.ID, p)
		}
	}
}
