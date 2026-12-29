package main

import (
	"slices"
	"strings"
	"testing"
)

func TestAssayEarly(t *testing.T) {
	pilotLocalClasses(t, "sol", []string{"leech", "ward", "flame", "oath"}, pilotAssayRoute)
}
func pilotAssay(c *campaign) { pilotAssayRoute(c, false) }
func pilotAssayRoute(c *campaign, early bool) {
	c.t.Helper()
	p := newHomelandPilot(c, "B09", "sol", "assay_", "board", early)
	job := c.f.hero("sol").ClassID
	p.offer("assay_float", 1)
	p.say("rack", 0)
	if c.v.Assay == nil || !c.v.Assay.Collected || c.v.Assay.Tested != 0 {
		c.fail("offering rack did not empty before test")
	}
	c.approachQuest("use:assay_basin")
	if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "assay_basin" {
		c.fail("basin approach selected another interaction")
	}
	if early && (job == "ward" || job == "leech") {
		pilotAssayRail(p, job == "ward")
	} else {
		for i := 0; i < 5; i++ {
			p.say("basin", 0)
			if c.v.Assay == nil || c.v.Assay.Tested&(1<<i) == 0 {
				c.fail("missing offering reading")
			}
			p.say("basin", (c.v.Assay.Floating>>i)&1)
		}
	}
	if c.v.Assay.SetAside != c.v.Assay.Floating {
		c.fail("wrong offerings set aside")
	}
	p.say("board", 0)
	p.finish("assay_float")
	p.offer("assay_wax", 2)
	tray := job == "oath" || c.f.Lineup[c.f.Leader] != "sol"
	if tray {
		p.say("tray", 0)
	}
	p.say("stove", 0)
	if !c.v.Assay.Warm || tray != c.v.Assay.Tray {
		c.fail("cup not warmed")
	}
	p.say("seal", 1)
	if !c.v.Assay.Exposed {
		c.fail("missing stamp")
	}
	p.finish("assay_wax")
	p.offer("assay_tin", 3)
	p.recover()
	p.say("gong", 1)
	p.battle("assay_tin", "scavenger", func() bool { return c.v.Assay.Defeated })
	if c.v.Assay.Recovered {
		c.fail("gold collected at a distance")
	}
	pilotAssayCache(p)
	p.finish("assay_tin")
	if !c.v.Assay.Returned || !c.v.Assay.Recovered || c.v.QuestHosts["assay_board"] != "" {
		c.fail("missing gold or stale offer")
	}
}

func pilotAssayRail(p *homelandPilot, retry bool) {
	c := p.c
	c.t.Helper()
	if retry {
		c.turn("tracking:off")
		p.hidden = true
	}
	if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "assay_basin" {
		c.fail("expected basin as first action")
	}
	c.turn("use:" + c.v.Nearby[0].ID)
	if c.v.Council == nil || c.f.detourHost != "assay_basin" || len(c.v.Council.Replies) != 2 {
		c.fail("first action did not open the basin")
	}
	c.turn("reply:" + c.v.Council.Replies[1].ID)
	for side := range 2 {
		card := c.v.Council
		if card == nil || len(card.Replies) != 3-side || c.v.Assay.Tested != 31 {
			c.fail("missing the paired basin readings")
		}
		rim, _, _ := strings.Cut(card.Clue, "\n")
		pick := slices.IndexFunc(card.Replies, func(r answer) bool { return strings.Contains(rim, r.Label) })
		if pick < 0 {
			c.fail("no rising tag on this rail")
		}
		if retry && side == 1 {
			first := c.v.Assay.SetAside
			c.turn("reply:" + card.Replies[1-pick].ID)
			if c.v.Council == nil || first == 0 || c.v.Assay.SetAside != first || !strings.Contains(c.v.Council.Question, "sank") {
				c.fail("wrong second tag lost the first reading")
			}
		}
		c.turn("reply:" + card.Replies[pick].ID)
		if c.v.HideObjective != p.hidden {
			c.fail("assay changed tracking")
		}
	}
	if retry {
		c.turn("tracking:on")
		p.hidden = false
	}
}

func pilotAssayCache(p *homelandPilot) {
	c := p.c
	c.t.Helper()
	card := p.open("cache")
	for range 7 {
		if card == nil {
			c.fail("closed sweepings box")
		}
		if len(card.Replies) == 1 {
			c.turn("reply:" + card.Replies[0].ID)
			if c.v.Assay == nil || !c.v.Assay.Recovered {
				c.fail("missing gold in the open box")
			}
			return
		}
		choice := assayHookMove(c.t, card)
		c.turn("reply:" + card.Replies[choice].ID)
		card = c.v.Council
	}
	c.fail("could not open sweepings box")
}

func assayHookMove(t *testing.T, card *councilCard) int {
	t.Helper()
	lines := strings.Split(card.Clue, "\n")
	if len(lines) != 4 || len(card.Replies) != 3 {
		t.Fatalf("missing hook readings: %+v", card)
	}
	_, aim, _ := strings.Cut(lines[2], " · ")
	a, b, ok := strings.Cut(aim, " + ")
	if !ok {
		t.Fatal("missing pair of hollow tags", card.Clue)
	}
	matches := func(s string) bool { return strings.HasSuffix(s, " · "+aim) || strings.HasSuffix(s, " · "+b+" + "+a) }
	if matches(lines[3]) {
		return 2
	}
	if matches(card.Replies[1].Label) {
		return 1
	}
	return 0
}
