package main

import (
	"fmt"
	"strings"
	"testing"
)

func pilotQuorum(c *campaign, rule int) {
	c.t.Helper()
	if c.f.errandID() != "brin" || c.f.activeLevel() < 6 || !c.f.done("plumb_brace") || rule < 1 || rule > 2 {
		c.fail("expected level six visit to the settled table")
	}
	p := newHomelandPilot(c, "H04", "brin", "quorum_", "board", false)
	p.offer("quorum_sight", 4)
	p.say("apprentice", 0)
	p.say("stool", 0)
	p.say("dais", 0)
	p.say("dais", 0)
	if c.v.Quorum == nil || !c.v.Quorum.Carrying || c.v.Quorum.Height != 2 {
		c.fail("wrong sightline")
	}
	p.say("dais", 2)
	p.finish("quorum_sight")
	p.offer("quorum_copper", 5)
	p.say("die", 1)
	for range 6 {
		card := p.open("scale")
		choice := 0
		if strings.Contains(card.Clue, "Both pans are level") {
			choice = 2
		}
		c.turn("reply:" + card.Replies[choice].ID)
		if c.v.Quorum.Weighed {
			break
		}
	}
	if !c.v.Quorum.Weighed {
		c.fail("could not balance test token")
	}
	p.say("clerk", 0)
	card := p.open("scale")
	index := -1
	for i, label := range card.Replies {
		if strings.Contains(card.Clue, fmt.Sprintf("%s · %d drams", label.Label, c.v.Quorum.Weight-1)) {
			index = i
		}
	}
	if index < 0 {
		c.fail("no light ballot")
	}
	c.turn("reply:" + card.Replies[index].ID)
	p.say("clerk", 0)
	n := len(c.f.Equipment)
	p.finish("quorum_copper")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "wrists" || c.f.PaidQuests["quorum_copper"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted wristguards")
	}
	p.offer("quorum_vote", 6)
	p.say("dais", 0)
	p.say("dais", rule-1)
	if c.v.Quorum.Rule != 0 {
		c.fail("vote without confirmation")
	}
	p.say("dais", 0)
	if rule == 1 {
		p.say("lamp", 1)
		p.say("rope", 0)
		p.say("pick", 1)
	} else {
		p.say("pick", 0)
		p.say("lamp", 0)
		p.say("rope", 1)
	}
	if c.v.Quorum.Counted != 7 || c.v.Quorum.Rule != rule {
		c.fail("lost ballots")
	}
	p.say("dais", 2-rule)
	p.finish("quorum_vote")
	if !c.v.Quorum.Bridge || c.v.QuestHosts["quorum_board"] != "" {
		c.fail("bridge unavailable or stale offer")
	}
	p.say("near", 0)
	if !c.f.near(c.f.place("quorum_far")) {
		c.fail("crossing failed")
	}
	p.say("far", 0)
	if !c.f.near(c.f.place("quorum_near")) {
		c.fail("return crossing failed")
	}
}
func TestQuorumPilot(t *testing.T) {
	for i, name := range []string{"open", "screened"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "brin"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:brin"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotPlumb(c)
			pilotQuorum(c, i+1)
		})
	}
}
