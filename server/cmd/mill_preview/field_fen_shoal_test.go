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

func TestFenShoal(t *testing.T) {
	for design := 1; design <= 2; design++ {
		t.Run(fmt.Sprint(design), func(t *testing.T) {
			c := eliteFixture(t, "oren", "side_winter", 9, true)
			c.f.openSchool()
			c.f.questItem("done:grovewalk_hinges", 1)
			c.f.questItem("grovewalk_design", design)
			c.f.questItem("side_winter:nest", 3-design)
			pilotFenShoal(c, design, 3-design, false)
		})
	}
}

func TestEarnedFenShoal(t *testing.T) {
	src := os.Getenv("KITHLANDS_WINTER_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh rescues or KITHLANDS_WINTER_SAVES to two winter saves")
	}
	for design := 1; design <= 2; design++ {
		t.Run(fmt.Sprint(design), func(t *testing.T) {
			if src == "" {
				p := pilotWinterRefuge(t, design, design)
				p.campaign.turn("story:leave")
				pilotFenShoal(p.campaign, design, design, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("winter%d.json", design)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_winter") || !f.done("grovewalk_hinges") || f.done(shoalQuest) || f.Marks["grovewalk_design"] != design {
				t.Fatal("expected a completed delivery under each grove design")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotFenShoal(c, design, design, true)
		})
	}
}

func pilotFenShoal(c *campaign, design, nest int, earned bool) {
	c.t.Helper()
	const prefix = shoalQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "winter.json"), previous: c.f.Elapsed}
	c.turn("story:visit:oren:" + shoalQuest)
	s := newHomelandPilot(c, "H08", "oren", prefix, "wren", false)
	v := func() shoalView { return c.v.Side[shoalQuest].(shoalView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("shoal%d%t%s.json", nest, earned, label))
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
	s.offer(shoalQuest, 9)
	save("Wren")
	reach("sluice")
	s.say("sluice", 0)
	if !v().Active || v().School != nest || v().Design != design || len(v().Booms) != 2 {
		c.fail(fmt.Sprintf("wrong start %+v", v()))
	}
	save("Start")
	walk := func(to point) {
		if c.f.anchor().dist(to) < .00001 {
			return
		}
		c.input(fieldCommand{Go: true, point: to})
		for n := 0; n < 150 && len(c.f.path) > 0; n++ {
			c.tick("")
		}
		if c.f.anchor().dist(to) > .001 {
			c.fail(fmt.Sprintf("stopped at %v before %v", c.f.anchor(), to))
		}
	}
	start := v().point
	walk(point{start.X, start.Z - 3})
	walk(point{start.X, 21})
	if !v().Blocked || v().Secured {
		c.fail(fmt.Sprintf("missed barrier %+v", v()))
	}
	save("Blocked")
	stalled := v().point
	p.checkpoint("Blocked brood")
	if !v().Blocked || v().point != stalled {
		c.fail("lost fish while away")
	}
	walk(point{-970, 21})
	reach("sluice")
	s.say("sluice", 0)
	if v().point != start || v().Blocked {
		c.fail("sluice failed to recall")
	}
	push := func(horizontal bool, end float64) {
		if v().Secured {
			return
		}
		fish, here := v().point, c.f.anchor()
		if horizontal {
			dir := math.Copysign(1, end-fish.X)
			walk(point{fish.X - dir*3, here.Z})
			walk(point{fish.X - dir*3, fish.Z})
			walk(point{end - dir*v().Radius, fish.Z})
		} else {
			dir := math.Copysign(1, end-fish.Z)
			walk(point{here.X, fish.Z - dir*3})
			walk(point{fish.X, fish.Z - dir*3})
			walk(point{fish.X, end - dir*v().Radius})
		}
		if v().Blocked {
			c.fail(fmt.Sprintf("snag from %v to %v horizontal %v %+v", fish, end, horizontal, v()))
		}
	}
	first, second := -965., -975.
	if design == 2 {
		first, second = second, first
	}
	for i, school := range []int{nest, 3 - nest, 3} {
		if v().School != school {
			c.fail(fmt.Sprintf("wrong group %d %+v", i, v()))
		}
		target := strings.TrimPrefix(v().Target, prefix)
		if i == 1 && !earned {
			held := v()
			reach(target)
			s.say(target, 1)
			if v().point != held.point || v().Saved != held.Saved || v().School != school {
				c.fail("recall lost sheltered brood")
			}
			walk(point{-970, 28})
			walk(c.f.place(prefix + "sluice").point)
		}
		if school == 3 {
			save("Adult")
			walk(point{c.f.anchor().X, 31})
			walk(point{-970, 31})
			push(true, second)
			push(false, 18)
			push(true, first)
			push(false, 8)
		} else {
			if math.Abs(v().X-first) > 2 {
				push(true, first)
			}
			push(false, 18)
			if i == 0 {
				save("Midway")
				p.checkpoint("Halfway across the meadow")
			}
			push(true, second)
			push(false, 28)
		}
		push(true, c.f.place(v().Target).X)
		if !v().Secured {
			c.fail(fmt.Sprintf("missed pool %+v", v()))
		}
		reach(target)
		s.say(target, 0)
		if v().Saved&(1<<(school-1)) == 0 {
			c.fail("shelter lost")
		}
	}
	if v().Active || len(v().Booms) > 0 || v().Saved != 7 {
		c.fail("unsafe meadow")
	}
	reach("weir")
	s.say("weir", nest-1)
	if v().Habitat != 0 {
		c.fail("premature reward")
	}
	s.finish(shoalQuest)
	c.turn("story:leave")
	p.checkpoint("Mudfish meadow")
	c.turn("story:visit:oren")
	action := reach("weir")
	if v().Habitat != nest || !v().Ready {
		c.fail("lost habitat")
	}
	save("Habitat")
	item := []string{"brook", "reed"}[nest-1]
	count := c.f.count(item)
	c.tick(action)
	p.checkpoint("Weir harvest")
	c.tick(action)
	if c.f.count(item) != count+1 || v().Ready {
		c.fail("harvest duplicated or missed")
	}
	if !earned {
		c.f.RestMinutes += 1440
		c.tick(action)
		if c.f.count(item) != count+2 || v().Ready {
			c.fail("no new harvest at dawn")
		}
	}
}

func TestFenWake(t *testing.T) {
	for design := 1; design <= 2; design++ {
		c := eliteFixture(t, "oren", "side_winter", 9, true)
		c.f.questItem("grovewalk_design", design)
		c.turn("story:visit:oren:" + shoalQuest)
		f := c.f
		a := f.grovewalk.fish
		a.start(f, design)
		from := a.view(f).point
		from.Z = 5
		to := point{from.X, 20}
		a.wade(f, from, to)
		long := a.view(f)
		if !long.Blocked || long.Z >= 13.2 {
			t.Fatalf("crossed boom %+v", long)
		}
		a.start(f, design)
		for i := 0; i < 150; i++ {
			next := from.add(point{0, .1})
			a.wade(f, from, next)
			from = next
		}
		if short := a.view(f); !short.Blocked || short.point.dist(long.point) > .101 {
			t.Fatalf("step mismatch %+v vs %+v", short, long)
		}
		a.start(f, design)
		initial := a.view(f).point
		a.wade(f, initial, initial)
		a.wade(f, initial.add(point{0, -1}), initial.add(point{0, -5}))
		if a.view(f).point != initial {
			t.Fatal("school disturbed while still or backing away")
		}
		a.wade(f, initial.add(point{.51, -3}), initial.add(point{.51, 1}))
		if fish := a.view(f).point; fish.X != initial.X || fish.Z < initial.Z+3 {
			t.Fatal("near-straight wade scattered school", fish)
		}
		f.placeSchool(point{-979, 18})
		a.wade(f, point{-982, 18}, point{-975, 18})
		if a.view(f).X <= -975 {
			t.Fatal("school stuck on margin")
		}
	}
}

func TestFenBounds(t *testing.T) {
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
		if a.ID == "oren" {
			bounds = a.fieldRect
		}
	}
	if bounds.D == 0 {
		t.Fatal("missing Meadow map")
	}
	for _, a := range world.Areas {
		if !strings.HasPrefix(a.ID, "oren_trail_shoal_") {
			continue
		}
		for _, b := range world.Areas {
			if b.Story != "oren" || strings.HasPrefix(b.ID, "oren_trail_shoal_") || b.ID != "oren_gallery" && (b.Z <= 0 || a.Z <= 1) {
				continue
			}
			if math.Abs(a.X-b.X) < (a.W+b.W)/2 && math.Abs(a.Z-b.Z) < (a.D+b.D)/2 {
				t.Errorf("meadow overlaps %s and %s", a.ID, b.ID)
			}
		}
	}
	for _, s := range f.world.Sites {
		if !strings.HasPrefix(s.ID, "side_shoal_") {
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
