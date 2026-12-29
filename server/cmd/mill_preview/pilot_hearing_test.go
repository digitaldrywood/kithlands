package main

import (
	"strings"
	"testing"
)

func pilotHearing(c *campaign, route int) {
	c.t.Helper()
	if c.f.errandID() != "vara" || c.f.activeLevel() < 6 || !c.f.done("testimony_mouth") || route < 1 || route > 2 {
		c.fail("expected level six visit after hearing Tor")
	}
	p := newHomelandPilot(c, "H07", "vara", "hearing_", "board", false)
	p.offer("hearing_tube_test", 4)
	p.say("tube", 0)
	p.say("cell", 1)
	p.say("chair", 0)
	if c.v.Hearing == nil || !c.v.Hearing.Tested || c.v.Hearing.Carried {
		c.fail("loose speaking tube")
	}
	note := p.row("hearing_tube_test").Description
	card := p.open("cell")
	reply := ""
	for _, r := range card.Replies {
		if strings.Contains(note, r.Label) {
			reply = r.ID
		}
	}
	if reply == "" {
		c.fail("journal missing test phrase")
	}
	c.turn("reply:" + reply)
	p.finish("hearing_tube_test")
	p.offer("hearing_word", 5)
	p.say("osa", 0)
	p.say("mer", 1)
	p.say("accuser", 2)
	if c.v.Hearing.Sheets != 7 || !strings.Contains(p.row("hearing_word").Description, "never gave") {
		c.fail("lost reconstructed confession")
	}
	p.say("board", 1)
	n := len(c.f.Equipment)
	p.finish("hearing_word")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "waist" || c.f.PaidQuests["hearing_word"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted sash")
	}
	p.offer("hearing_order", 6)
	p.say("chair", route-1)
	if c.v.Hearing.Route != 0 {
		c.fail("hearing committed too early")
	}
	p.say("chair", 0)
	if route == 1 {
		p.say("accuser", 0)
	} else {
		p.say("board", 1)
	}
	p.say("cell", 0)
	p.say("chair", 0)
	if c.v.Hearing.Evidence != 3 || c.v.Hearing.Released {
		c.fail("missing deposition or premature release")
	}
	note = p.row("hearing_order").Description
	card = p.open("seal")
	record := strings.Split(note, "\n")
	if len(record) < 4 || len(card.Replies) != 3 {
		c.fail("missing court records")
	}
	correction := -1
	for i, line := range record[len(record)-3:] {
		if !strings.Contains(card.Clue, line) {
			if correction >= 0 {
				c.fail("multiple errors in the clerk’s copy")
			}
			correction = i
		}
	}
	if correction < 0 {
		c.fail("no error in the clerk’s copy")
	}
	c.turn("reply:" + card.Replies[correction].ID)
	if !c.v.Hearing.Sealed {
		c.fail("valid correction rejected")
	}
	p.say("cell", 0)
	p.say("room", 0)
	p.finish("hearing_order")
	if !c.v.Hearing.Open || !c.v.Hearing.Released || c.v.Hearing.Route != route || c.v.QuestHosts["hearing_board"] != "" {
		c.fail("missing room or stale offer")
	}
	card = p.open("room")
	if len(card.Replies) != 1 || card.Quest != []string{"Listening room", "Reading room"}[route-1] {
		c.fail("wrong records hall")
	}
	first := card.Clue
	c.turn("reply:" + card.Replies[0].ID)
	if c.v.Council == nil || c.v.Council.Clue == first {
		c.fail("missing second account")
	}
}
func TestHearingPilot(t *testing.T) {
	for i, name := range []string{"live", "signed"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "vara"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:vara"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotTestimony(c)
			pilotHearing(c, i+1)
		})
	}
}
