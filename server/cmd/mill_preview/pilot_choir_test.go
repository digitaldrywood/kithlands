package main

import (
	"fmt"
	"strings"
	"testing"
)

func pilotChoir(c *campaign, venue int) {
	c.t.Helper()
	if c.f.errandID() != "fenn" || c.f.activeLevel() < 6 || !c.f.done("conch_crabs") || venue < 1 || venue > 2 {
		c.fail("expected a level six return to the quiet houses")
	}
	p := newHomelandPilot(c, "H06", "fenn", "choir_", "board", false)
	p.offer("choir_room", 4)
	gauge := p.open("gauge")
	var used int
	_, reading, ok := strings.Cut(gauge.Clue, "\n")
	if _, err := fmt.Sscanf(reading, "Used · %d", &used); !ok || err != nil || used < 7 || used > 9 {
		c.fail("missing gauge reading")
	}
	c.turn("reply:" + gauge.Replies[9-used].ID)
	p.say("bell", 1)
	p.say("pipe", 2)
	p.say("bass", 0)
	p.finish("choir_room")
	p.offer("choir_glass", 5)
	for i := range 3 {
		p.say("bellows", c.v.Choir.Empty-1)
		if c.v.Choir.Surge <= 0 || c.v.Choir.Shelter == "" {
			c.fail("missing wave cue")
		}
		c.input(fieldCommand{Go: true, point: c.f.place(c.v.Choir.Shelter).point})
		for range 140 {
			if c.v.Choir.Surge <= 0 {
				break
			}
			c.tick("")
		}
		if c.v.Choir.Ribs != i+1 {
			c.fail("baffle missed the surge")
		}
	}
	n := len(c.f.Equipment)
	p.finish("choir_glass")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "neck" || c.f.PaidQuests["choir_glass"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted pendant")
	}
	p.offer("choir_verse", 6)
	p.say("fork", venue-1)
	p.say("fork", 0)
	site := "stage"
	score := []int{0, 1, 2, 0}
	if venue == 2 {
		site = "hall"
		score = []int{2, 0, 2, 1}
	}
	for _, note := range score {
		p.say(site, note)
		if c.v.Choir.Voice != note+1 || c.v.Choir.Lyric == "" {
			c.fail("silent cue")
		}
	}
	p.finish("choir_verse")
	if !c.v.Choir.Open || c.v.Choir.Venue != venue || c.v.QuestHosts["choir_board"] != "" {
		c.fail("unavailable stair or stale offer")
	}
	p.say("foot", 0)
	if !c.f.near(c.f.place("choir_top")) {
		c.fail("failed to climb stair")
	}
	p.say("top", 0)
	if !c.f.near(c.f.place("choir_foot")) {
		c.fail("failed to descend stair")
	}
}
func TestChoirPilot(t *testing.T) {
	for i, name := range []string{"stage", "hall"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "fenn"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:fenn"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotConch(c)
			pilotChoir(c, i+1)
		})
	}
}
