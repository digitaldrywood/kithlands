package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPilotHearing(t *testing.T) {
	if os.Getenv("KITHLANDS_HEARING") != "1" {
		t.Skip("set KITHLANDS_HEARING=1 for both fresh founder hearings")
	}
	for i, name := range []string{"register", "crossing"} {
		t.Run(name, func(t *testing.T) {
			c := pilotFounder(t, "cleave")
			pilotLesson(c)
			pilotSupply(c)
			c.visit("camp")
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "river.json"), bonds: 1}
			p.checkpoint("First supplies")
			pilotToll(c, i+1)
			p.checkpoint("Die delivered")
			for _, j := range c.f.secondToll.hearing.Jobs {
				q := j.Quest
				if q.ID == "toll_verdict" && c.v.Level < q.Level {
					j := c.f.secondToll.pier.Jobs[i]
					c.acceptQuest(j.Quest.ID)
					pierChoice(c, j.Source, ":fetch")
					pierChoice(c, j.Post, ":right")
					c.visit(j.Quest.NPC)
					c.claim(j.Quest.ID)
					p.checkpoint(j.Quest.Name)
				}
				pilotRiverJob(p, j, i)
			}
			if c.f.paidRuling() != i+1 || c.f.PaidQuests["toll_verdict"].GearID == "" {
				c.fail("missing ruling or fitted gloves")
			}
			if i == 1 {
				pierChoice(c, "toll_case_hearing", ":out")
				pierChoice(c, "toll_case_landing", ":back")
			}
			c.visit("camp")
			p.checkpoint("Hearing returned")
		})
	}
}

func pilotRiverJob(p *pilgrimage, j riverJob, i int) {
	c, q := p.campaign, j.Quest
	c.acceptQuest(q.ID)
	for n, s := range j.Steps {
		if s.Site == hullDeck {
			pierChoice(c, hullRaft, ":out")
		}
		if n == 0 || j.Steps[n-1].Site != s.Site {
			c.visit(s.Site)
		}
		if s.Site == "toll_case_oath" {
			for n := 0; n < 25 && c.v.Council != nil && len(c.v.Council.Replies) == 0; n++ {
				c.turn("")
			}
		}
		r := s.Correct
		if s.Site == "toll_case_yard" || s.Site == "toll_case_hearing" {
			r = i
		}
		if c.v.Council == nil || r >= len(c.v.Council.Replies) {
			c.fail("missing witness or choice at " + s.Site)
		}
		c.turn("reply:" + c.v.Council.Replies[r].ID)
		if s.Site == "toll_case_rope" {
			p.checkpoint("Rope down")
		}
	}
	if j.Steps[len(j.Steps)-1].Site == hullDeck {
		pierChoice(c, hullDeck, ":back")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	p.checkpoint(q.Name)
}
