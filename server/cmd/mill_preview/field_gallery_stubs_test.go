package main

import (
	"fmt"

	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGalleryStubs(t *testing.T) {
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			c := eliteFixture(t, "vara", "side_appeal", 9, true)
			c.f.openSchool()
			c.f.questItem("done:testimony_mouth", 1)
			c.f.questItem("done:hearing_order", 1)
			c.f.questItem("hearing_route", route)
			c.f.questItem("side_appeal:seal", 3-route)
			pilotGalleryStubs(c, route, 3-route, false)
		})
	}
}

func TestEarnedGalleryStubs(t *testing.T) {
	src := os.Getenv("KITHLANDS_APPEAL_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh appeals or KITHLANDS_APPEAL_SAVES to two court saves")
	}
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			if src == "" {
				p := pilotAnchorAppeal(t, route)
				p.campaign.turn("story:leave")
				pilotGalleryStubs(p.campaign, route, route, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("appeal%d.json", route)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_appeal") || !f.done("hearing_order") || f.done(stubsQuest) || f.Marks["hearing_route"] != route {
				t.Fatal("expected a completed delivery under each hearing choice")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotGalleryStubs(c, route, route, true)
		})
	}
}

func pilotGalleryStubs(c *campaign, route, seal int, earned bool) {
	c.t.Helper()
	const prefix = stubsQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "appeal.json"), previous: c.f.Elapsed}
	c.turn("story:visit:vara:" + stubsQuest)
	s := newHomelandPilot(c, "H07", "vara", prefix, "sela", false)
	v := func() seatView { return c.v.Side[stubsQuest].(seatView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("stubs%d%t%s.json", seal, earned, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	reach := func(id string) string {
		c.t.Helper()
		c.approachQuest("use:" + prefix + id)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != prefix+id {
			c.fail(fmt.Sprintf("wrong first prompt %s %+v", id, c.v.Nearby))
		}
		return "use:" + c.v.Nearby[0].ID
	}
	card := func(id string) *councilCard {
		c.t.Helper()
		if c.f.detourHost != prefix+id || c.v.Council == nil {
			c.turn(reach(id))
		}
		if c.f.detourHost != prefix+id || c.v.Council == nil {
			c.fail("no case desk at " + id)
		}
		return c.v.Council
	}
	say := func(id string, k int) string {
		c.t.Helper()
		rows := card(id).Replies
		if k >= len(rows) {
			c.fail("missing reply at " + id)
		}
		token := "reply:" + rows[k].ID
		c.turn(token)
		return token
	}
	s.offer(stubsQuest, 9)
	if v().Route != route || v().Seal != seal {
		c.fail("wrong hearing history")
	}
	save("Sela")
	say("frame", 0)
	c.turn("story:leave")
	c.turn("pin:" + stubsQuest)
	walkToFerry(c)
	c.visit("brine_down")
	if !earned {
		c.approachQuest("use:" + prefix + "order")
		c.turn("use:" + prefix + "order")
		if c.v.Council != nil || v().Step != 1 {
			c.fail("skipped witness order")
		}
	}
	ids := []string{"buyer", "press", "perrin", "talvi"}
	if seal == 2 {
		ids = []string{"talvi", "perrin", "press", "buyer"}
	}
	for i, id := range ids {
		stale := say(id, 0)
		if id == "buyer" {
			save("Iva")
		}
		c.turn(stale)
		if i == 0 {
			before := v()
			say(id, 0)
			if v() != before {
				c.fail("duplicate testimony")
			}
		}
		if i == 1 {
			before := v()
			p.checkpoint("Two depositions")
			if v() != before {
				c.fail("lost evidence")
			}
		}
	}
	if v().Evidence != 15 || v().Step != 2 {
		c.fail("incomplete file")
	}
	if !earned {
		say("order", 0)
		if v().Step != 2 {
			c.fail("wrong custody accepted")
		}
	}
	say("order", 2)
	c.visit("rowan_back")
	c.visit("camp")
	c.turn("story:visit:vara:" + stubsQuest)
	say("frame", route-1)
	say("frame", route-1)
	if v().Controls == 3 || v().Step != 3 {
		c.fail("counted one control twice")
	}
	p.checkpoint("One comparison")
	say("frame", 2-route)
	if v().Controls != 3 || v().Step != 4 {
		c.fail("comparison incomplete")
	}
	sample := card("frame").Clue
	if seal == 1 && !strings.Contains(sample, "white") || seal == 2 && !strings.Contains(sample, "soaked") {
		c.fail("wrong torn edge")
	}
	save("Sample")
	say("frame", 0)
	say("docket", 3)
	for page := 1; page <= 4; page++ {
		if v().Review != page || card("docket").Clue == "" {
			c.fail("empty case notes")
		}
		if page == 3 {
			p.checkpoint("Review controls")
		}
		if page < 4 {
			say("docket", 0)
		}
	}
	if !strings.Contains(sample, card("docket").Clue) {
		c.fail("wrong exhibit")
	}
	say("docket", 1)
	say("docket", 0)
	if v().Step != 6 || v().Allegation != 1 {
		c.fail("finding evaluated before proof")
	}
	p.checkpoint("Provisional allegation")
	say("docket", 3-seal)
	if v().Step != 5 || !v().Rejected || v().Filed || v().Policy != 0 {
		c.fail("wrong party blamed")
	}
	p.checkpoint("Rejected allegation")
	save("Ruling")
	if !v().Rejected || v().Step != 5 {
		c.fail("lost rejection")
	}
	say("docket", seal)
	say("docket", 0)
	if v().Step != 5 || !v().Rejected {
		c.fail("accepted an unsupported accusation")
	}
	say("docket", seal)
	say("docket", 3-seal)
	if v().Step != 7 || v().Rejected {
		c.fail("valid finding refused")
	}
	say("row", route-1)
	if v().Policy != 0 {
		c.fail("early service")
	}
	s.finish(stubsQuest)
	c.turn("story:leave")
	p.checkpoint("Free public seating")
	c.turn("story:visit:vara")
	if !v().Filed || v().Policy != route || c.f.Marks["side_appeal:seal"] != seal || c.f.Marks["hearing_route"] != route {
		c.fail("lost policy or earlier ruling")
	}
	c.tick(reach("docket"))
	if !strings.Contains(c.v.Message, []string{"Perrin", "Talvi"}[seal-1]) {
		c.fail("wrong posted finding")
	}
	action := reach("row")
	save("Policy")
	if route == 1 {
		n := c.f.count("flax")
		if !v().Ready {
			c.fail("no printer")
		}
		c.tick(action)
		p.checkpoint("Press supplies")
		c.tick(action)
		if c.f.count("flax") != n+1 || v().Ready {
			c.fail("lost or repeated printing allowance")
		}
		if !earned {
			c.f.RestMinutes += 1440
			c.tick(action)
			if c.f.count("flax") != n+2 {
				c.fail("missing new allowance")
			}
		}
	} else {
		if c.f.restArea() != c.f.place(prefix+"row").Name || v().Ready {
			c.fail("bench missing")
		}
		c.tick(action)
		if c.v.Message != "Party restored." {
			c.fail("bench unavailable")
		}
	}
}
