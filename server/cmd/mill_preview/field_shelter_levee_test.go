package main

import (
	"strings"
	"testing"
	"time"
)

const leveePost = "utility_shelter_"
const leveeDoor = leveePost + "levee"

func TestShelterLevee(t *testing.T) {
	for i, home := range []string{"rook", "brin", "alden", "sol"} {
		t.Run(home, func(t *testing.T) {
			f := utilityPilot(t, home, "oath", -1).f
			f.Seed = int64(i + 4)
			_, q, _ := f.currentUtility()
			door := f.place(leveeDoor)
			if _, ok := f.utilityOption(door); ok {
				t.Fatal("no seal")
			}
			f.questItem("done:"+q.ID, 1)
			choose := localResponder(t, &f, leveePost)
			choose("levee", 1)
			if f.Marks[q.Event+":aid"] != 0 || f.restArea() != "" {
				t.Fatal("forced offer")
			}
			choose("levee", 0)
			choose("levee", 0)
			for n := range 2 {
				side := (n + i) % 2
				bell := []string{"bath", "bluff"}[side]
				safe := (side + i) % 2
				choose(bell, 2)
				choose(bell, 1-safe)
				if f.Marks[q.Event+":calls"]&(1<<side) != 0 {
					t.Fatal("wrong dispatch")
				}
				stale := choose(bell, safe)
				if f.events[len(f.events)-1].Label != []string{"high", "low"}[safe] {
					t.Fatal("wrong note")
				}
				f = reloadOrders(t, f)
				f.reply(stale)
				if _, ok := f.utilityOption(f.place(leveePost + bell)); ok {
					t.Fatal("duplicate bell")
				}
				f.warp(door.point)
				if f.restArea() != "" {
					t.Fatal("premature rest")
				}
			}
			choose("levee", 2)
			choose("levee", 1-i/2)
			if f.restArea() != "" {
				t.Fatal("split household")
			}
			stale := choose("levee", i/2)
			f = reloadOrders(t, f)
			f.reply(stale)
			if f.restArea() != door.Name || f.Marks["pilgrim_refuges"] != 1 {
				t.Fatal("unregistered shelter", f.restArea())
			}
			start := f.RestedAt + 60
			f.settleRest(time.Unix(start, 0))
			before := f.restedView(home).RestedXP
			f.Foes[0].Chasing = true
			f.settleRest(time.Unix(start+86400, 0))
			if f.restedView(home).RestedXP != before {
				t.Fatal("rested during combat")
			}
			f.Foes[0].Chasing = false
			f.settleRest(time.Unix(start+172800, 0))
			if f.restedView(home).RestedXP <= before {
				t.Fatal("no rested experience")
			}
		})
	}
}

func pilotLevee(p *pilgrimage) {
	p.t.Helper()
	start, kills, downs := p.f.Elapsed, p.kills, p.downs
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "sun_camp")
	p.utilityUse(leveeDoor, 0)
	for _, bell := range []string{"bluff", "bath"} {
		p.visit(leveePost + bell)
		card := p.v.Council
		if card == nil || len(card.Replies) != 3 {
			p.fail("no rescue at " + bell)
		}
		n := 0
		if strings.Contains(card.Question, "jetty") {
			n = 1
		}
		p.tick("reply:" + card.Replies[n].ID)
		p.checkpoint("Rescue at " + bell)
	}
	p.visit(leveeDoor)
	card := p.v.Council
	if card == nil || !strings.Contains(card.Question, "Bathhouse") {
		p.fail("missing families")
	}
	n := 0
	if strings.Contains(card.Question, "Bathhouse • Three") {
		n = 1
	}
	p.tick("reply:" + card.Replies[n].ID)
	p.checkpoint("Levee refuge")
	if p.v.RestArea != p.f.place(leveeDoor).Name || p.v.CanSwap || p.v.Utility[leveeDoor] != 11 || p.downs != downs {
		p.fail("lost levee refuge")
	}
	p.t.Logf("CL12.2 Sunwash %.1fs kills %d downs %d", p.f.Elapsed-start, p.kills-kills, p.downs-downs)
	p.visit("sun_back")
}
