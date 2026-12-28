package main

import (
	"slices"
	"strings"
)

func pilotToll(c *campaign, claimant int) {
	c.t.Helper()
	if claimant != tollCrew && claimant != tollClerk {
		c.fail("unknown Second Toll claimant")
	}
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	choose := func(site string, index int) {
		c.t.Helper()
		c.approachQuest("use:" + site)
		c.turn("use:" + site)
		card := c.v.Council
		if card == nil {
			c.fail("missing dialogue at " + site)
		}
		if site == "toll_papers" {
			index = slices.IndexFunc(card.Replies, func(reply answer) bool {
				return strings.Count(card.Clue, reply.Label) == 2
			})
		}
		if index < 0 || index >= len(card.Replies) {
			c.fail("missing reply at " + site + " · " + card.Question)
		}
		c.turn("reply:" + card.Replies[index].ID)
	}

	choose("toll_crew", 0)
	choose("toll_papers", 0)
	choose("toll_crew", 0)
	if !c.f.done("toll_receipts") || c.f.Marks["toll:retry"] != 0 {
		c.fail("could not establish the double fare from the pier receipts")
	}

	choose("toll_crew", 0)
	choose("toll_prints", 0)
	choose("toll_crates", 0)
	choose("toll_gate", 0)
	choose("toll_crew", 0)
	if !c.f.done("toll_dock") || c.f.Marks["toll:gate"] != 1 || c.f.Marks["toll:snuck"] != 1 {
		c.fail("could not enter the dry dock under cover")
	}

	choose("toll_crew", claimant-1)
	if claimant == tollCrew {
		choose("toll_crew", 0)
	} else {
		choose("toll_clerk", 0)
	}
	if !c.f.done("toll_claim") || c.f.Marks["toll:claimant"] != claimant {
		c.fail("die delivery did not record the claimant")
	}

	gold := c.f.Gold
	if claimant == tollCrew {
		choose("toll_crew", 0)
		if !c.f.near(c.f.place("toll_skiff")) {
			c.fail("free outbound crossing missed the skiff")
		}
		choose("toll_skiff", 0)
		if !c.f.near(c.f.place("toll_crew")) || c.f.Gold != gold {
			c.fail("free return crossing failed")
		}
	} else {
		choose("toll_records", 0)
		if c.f.Marks["toll:refund"] != 1 || c.f.Gold != gold+c.f.secondToll.Refund {
			c.fail("records room key did not secure the refund")
		}
	}
	c.t.Logf("Second Toll claimant %d after watch decision %d · %.1fs, XP %d to %d, %d fights, claimant benefit %d gold", claimant, c.f.Marks["shift_crew"], c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.f.Gold-gold)
	c.visit("camp")
}
