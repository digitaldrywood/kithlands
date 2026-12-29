package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReedRoof(t *testing.T) {
	for side := range 2 {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:winter_rush_net", 1)
			f.questItem(rushNet, 2-side)
			f.warp(f.place("rush_guide").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "reed.json")}
			p.checkpoint("Old net")
			pilotReedRoof(p, side, false, "")
		})
	}
}

func TestPilotReedRoof(t *testing.T) {
	dir := os.Getenv("KITHLANDS_ROOF_PROOF")
	if dir == "" {
		t.Skip("set KITHLANDS_ROOF_PROOF for the fresh roof routes")
	}
	t.Setenv("KITHLANDS_REED", "1")
	for side, mode := range []string{"solo", "1"} {
		t.Run(mode, func(t *testing.T) {
			c := pilotFounder(t, "cleave")
			c.provisioned = mode == "solo"
			p := pilotWinterRoute(c, mode, true)
			pilotReedRoof(p, side, side == 1, filepath.Join(dir, mode))
		})
	}
}

func pilotReedRoof(p *pilgrimage, side int, weave bool, prefix string) {
	c := p.campaign
	r := c.f.secondToll.reeds.Roof
	q := r.Quest
	save := func(name string) {
		if prefix != "" {
			if err := c.f.save(prefix + "-" + name + ".json"); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	start, xp := c.f.Elapsed, c.f.Progress.XP
	net := c.f.shoalIndex(rushNet)
	save("before")
	c.acceptQuest(q.ID)
	for n := 0; n < q.Goal; n++ {
		s := r.step(n, net)
		reedDirection(c.t, c.v, q, s.Site, true, false)
		if n == 3 {
			wrong := r.West.Site
			if wrong == s.Site {
				wrong = r.East.Site
			}
			c.visit(wrong)
			if c.v.Council == nil || c.v.Council.Clue != r.Wrong[net] || c.f.progress(q) != 3 {
				c.fail("wrong rail failed to redirect")
			}
		}
		k := s.Correct
		if n == q.Goal-1 {
			c.visit(s.Site)
			save("choice")
			k = side
		} else if n > 0 {
			pierChoice(c, s.Site, fmt.Sprintf(":roof:%d:%d", n, 1-k))
			if c.f.progress(q) != n || c.f.Progress.Message != s.Retry {
				c.fail(fmt.Sprintf("retry %d failed", n))
			}
			if n == 1 {
				p.checkpoint("Roof retry")
			}
		}
		pierChoice(c, s.Site, fmt.Sprintf(":roof:%d:%d", n, k))
		if n == 1 && weave {
			n++
		}
		if c.f.progress(q) != n+1 || c.v.HospiceRoof != 0 {
			c.fail("premature workshop or lost progress")
		}
	}
	p.checkpoint("Covered bench")
	c.visit(q.NPC)
	item := r.Outcomes[side].Item
	before := c.f.count(item)
	c.claim(q.ID)
	p.checkpoint("Nelda’s payment")
	c.tick("reply:complete:" + q.ID)
	if c.f.count(item) != before+1 || c.f.Progress.XP != xp || c.f.PaidQuests[q.ID].XP != 0 || c.v.HospiceRoof != 1+side {
		c.fail("incorrect roof payout")
	}
	trade := [2]string{"First Aid", "Cooking"}[side]
	if !c.f.hasProfession(trade) {
		c.visit("rime_camp")
		for _, offer := range c.v.Professions {
			if offer.Name == trade && offer.Train != "" {
				c.turn(offer.Train)
				break
			}
		}
		if !c.f.hasProfession(trade) {
			c.fail("No training for " + trade)
		}
	}
	station := [2]string{"craft", "cook"}[side]
	sites := [2]string{r.West.Site, r.East.Site}
	c.visit(sites[side])
	save("open")
	a, _ := c.f.facilities()
	if a.ID != sites[side] || a.Kind != station || c.f.workshopSite(c.f.place(sites[1-side])).Kind != "toll" || c.f.serviceRoutes()[station].ID != a.ID {
		c.fail(fmt.Sprintf("wrong facility %s %s", a.ID, a.Kind))
	}
	recipe := [2]string{"bandage", "ration"}[side]
	count := c.f.count(recipe)
	c.turn("make:" + recipe)
	if c.f.count(item) != before || c.f.count(recipe) <= count {
		c.fail("failed to make " + recipe)
	}
	save("crafted")
	c.t.Logf("roof party %d, net %d, %s, %s, %.1fs, %d XP", c.f.Progress.Size, net+1, a.Name, recipe, c.f.Elapsed-start, c.f.Progress.XP-xp)
}
