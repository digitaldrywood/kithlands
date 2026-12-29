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

func TestTideBeacon(t *testing.T) {
	for venue := 1; venue <= 2; venue++ {
		t.Run(fmt.Sprint(venue), func(t *testing.T) {
			c := eliteFixture(t, "fenn", "side_refrain", 9, true)
			c.f.openSchool()
			c.f.questItem("done:conch_crabs", 1)
			c.f.questItem("done:choir_verse", 1)
			c.f.questItem("choir_venue", venue)
			c.f.questItem("side_refrain:credit", 3-venue)
			pilotTideBeacon(c, venue, 3-venue, false)
		})
	}
}

func TestEarnedTideBeacon(t *testing.T) {
	src := os.Getenv("KITHLANDS_REFRAIN_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh crossings or KITHLANDS_REFRAIN_SAVES to two harbor saves")
	}
	for venue := 1; venue <= 2; venue++ {
		t.Run(fmt.Sprint(venue), func(t *testing.T) {
			if src == "" {
				p := pilotQuay(t, venue)
				p.campaign.turn("story:leave")
				pilotTideBeacon(p.campaign, venue, venue, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("refrain%d.json", venue)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_refrain") || !f.done("choir_verse") || f.done(beaconQuest) || f.Marks["choir_venue"] != venue {
				t.Fatal("expected a completed delivery under each choir choice")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotTideBeacon(c, venue, venue, true)
		})
	}
}

func pilotTideBeacon(c *campaign, venue, credit int, earned bool) {
	c.t.Helper()
	const prefix = beaconQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "refrain.json"), previous: c.f.Elapsed}
	c.turn("story:visit:fenn:" + beaconQuest)
	s := newHomelandPilot(c, "H06", "fenn", prefix, "lio", false)
	v := func() reefView { return c.v.Side[beaconQuest].(reefView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("beacon%d%t%s.json", credit, earned, label))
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
	s.offer(beaconQuest, 9)
	save("Lio")
	c.turn("story:leave")
	c.turn("pin:" + beaconQuest)
	walkToFerry(c)
	witness := []string{"widow", "cut"}[credit-1]
	reach(witness)
	s.say(witness, 0)
	c.visit("brine_back")
	c.visit("camp")
	c.turn("story:visit:fenn:" + beaconQuest)
	reach("dock")
	s.say("dock", 0)
	for leg := 1; leg <= 8; leg++ {
		if leg == 5 {
			reach("far")
			s.say("far", 0)
		}
		a := v()
		if !a.Active || a.Leg != leg || a.Credit != credit || a.Venue != venue || a.Watch != 0 || a.Grounded {
			c.fail(fmt.Sprintf("bad skiff %+v", a))
		}
		row := leg
		if row > 4 {
			row = 9 - row
		}
		steer := a.Goal - a.Lane - a.Drift
		site := func(dir int) string { return fmt.Sprintf("%d_%s", row, []string{"west", "hold", "east"}[dir+1]) }
		if leg == 2 || leg == 6 {
			bad := site((steer+2)%3 - 1)
			reach(bad)
			s.say(bad, 0)
			if !v().Grounded || v().Leg != leg {
				c.fail("grounding skipped a gate")
			}
			p.checkpoint("Keel on sand")
			if !v().Grounded || v().Leg != leg {
				c.fail("lost grounding")
			}
			if leg == 2 {
				save("Grounded")
			}
		}
		id := site(steer)
		reach(id)
		if leg == 1 || leg == 7 {
			save(fmt.Sprintf("Gate%d", leg))
		}
		card := s.open(id)
		if len(card.Replies) != 1 {
			c.fail("missing light")
		}
		token := "reply:" + card.Replies[0].ID
		c.turn(token)
		c.turn(token)
		if v().Step != a.Step+1 || v().Grounded {
			c.fail("failed or repeated turn")
		}
		if leg == 3 {
			save("Sailing")
			p.checkpoint("Outbound crossing")
			if v().Leg != 4 {
				c.fail("lost crossing")
			}
		}
	}
	reach("dock")
	s.say("dock", venue-1)
	if v().Watch != 0 {
		c.fail("premature service")
	}
	s.finish(beaconQuest)
	c.turn("story:leave")
	p.checkpoint("Both lights")
	c.turn("story:visit:fenn")
	if v().Watch != venue || v().Active {
		c.fail("watch lost")
	}
	action := reach("dock")
	save("Watch")
	if venue == 1 {
		if c.f.sideRest() != "" {
			c.fail("ferry also offers beds")
		}
		c.tick(action)
		if c.f.anchor().dist(c.f.place(prefix+"east").point) > 1 {
			c.fail("missed east landing")
		}
		p.checkpoint("East ferry")
		c.tick(reach("east"))
		if c.f.anchor().dist(c.f.place(prefix+"dock").point) > 1 {
			c.fail("missed home landing")
		}
	} else {
		if c.f.restArea() != c.f.place(prefix+"dock").Name {
			c.fail("no rested benefit")
		}
		if !earned {
			c.f.Progress.HP[c.f.Leader] = 1
		}
		c.tick(action)
		if c.f.Progress.HP[c.f.Leader] <= 1 || c.f.sideRest() == "" {
			c.fail("night watch unavailable")
		}
	}
}

func TestBeaconBounds(t *testing.T) {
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
		if a.ID == "fenn" {
			bounds = a.fieldRect
		}
	}
	if bounds.D == 0 {
		t.Fatal("missing Glasshouse map")
	}
	for _, a := range world.Areas {
		if !strings.HasPrefix(a.ID, "fenn_trail_beacon_") {
			continue
		}
		for _, b := range world.Areas {
			if b.Story != "fenn" || strings.HasPrefix(b.ID, "fenn_trail_beacon_") || b.Z < 22 || a.Z < 22 {
				continue
			}
			if math.Abs(a.X-b.X) < (a.W+b.W)/2 && math.Abs(a.Z-b.Z) < (a.D+b.D)/2 {
				t.Errorf("crossing overlaps %s and %s", a.ID, b.ID)
			}
		}
	}
	for _, s := range f.world.Sites {
		if !strings.HasPrefix(s.ID, "side_beacon_") {
			continue
		}
		if s.X < -700 && !bounds.inside(s.point) {
			t.Errorf("outside chart %s", s.ID)
		}
		if p, _ := f.mesh.project(s.point); p != s.point {
			t.Errorf("off path %s: %v", s.ID, p)
		}
	}
	for z := 17; z <= 70; z++ {
		for x := -852; x <= -848; x += 2 {
			p := point{float64(x), float64(z)}
			if q, _ := f.mesh.project(p); q == p {
				t.Fatalf("boat over land at %v", p)
			}
		}
	}
}
