package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedOrchardGuides(t *testing.T) {
	source := os.Getenv("KITHLANDS_ORCHARD_GUIDES")
	if source == "" {
		t.Skip("requires water.json after Against the wind and slate.json after A walking chord")
	}
	dir := trialBandDir(t)
	for route := range 2 {
		t.Run(fmt.Sprintf("water%d", route), func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(source, "water.json"), fmt.Sprintf("water%d", route))
			d := &p.f.secondToll.coal
			q := d.Jobs[7].Quest
			p.acceptQuest(q.ID)
			pierChoice(p.campaign, p.f.coalStep(7, 0).Site, fmt.Sprintf(":0:%d", route))
			pierChoice(p.campaign, p.f.coalStep(7, 1).Site, ":1:0")
			p.visit(q.NPC)
			save("neve")
			p.claim(q.ID)
			if q.ReturnNote == "" || strings.Contains(p.v.Council.Question, q.ReturnNote) {
				t.Fatal("settled errand still directs the player back", q.ID, q.ReturnNote, p.v.Council.Question)
			}
			clue := p.v.Council.Clue
			if !strings.HasPrefix(clue, d.Spill.Next) || !strings.Contains(clue, d.Spill.Posted[route]) || !strings.Contains(clue, p.f.secondToll.shoals.bowl.CoalLead) || p.v.Guidance != "coal_smoke" {
				t.Fatal("wrong Orchard lead", clue, p.v.Guidance)
			}
			p.turn("reply:track:coal_smoke")
			trialCheckpoint(p, dir)
			if p.v.Pinned != "coal_smoke" || p.v.Guidance != "coal_smoke" || p.f.Marks["accepted:coal_smoke"] != 0 || p.f.Marks["accepted:"+bowlQuest] != 0 {
				t.Fatal("tracking changed quest state")
			}
			save("myra-lead")
		})
		t.Run(fmt.Sprintf("slate%d", route), func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(source, "slate.json"), fmt.Sprintf("slate%d", route))
			d := &p.f.secondToll.coal.Choir
			q := d.Jobs[4].Quest
			p.acceptQuest(q.ID)
			pierChoice(p.campaign, p.f.choirStep(4, 0).Site, fmt.Sprintf(":0:%d", route))
			pilotSlate(p, dir, q, false)
			pierChoice(p.campaign, p.f.choirStep(4, 1).Site, ":1:0")
			p.visit(q.NPC)
			save("pell")
			p.claim(q.ID)
			if q.ReturnNote == "" || strings.Contains(p.v.Council.Question, q.ReturnNote) {
				t.Fatal("settled errand still directs the player back", q.ID, q.ReturnNote, p.v.Council.Question)
			}
			clue := p.v.Council.Clue
			if !strings.HasPrefix(clue, d.Switch[route]) || !strings.Contains(clue, d.HomeLead) || !strings.Contains(d.HomeLead, d.Home) || !strings.Contains(clue, p.f.secondToll.mint.News.Lead) {
				t.Fatal("wrong return instructions", clue)
			}
			trialCheckpoint(p, dir)
			p.visit(choirReturn)
			save("cage")
			c := p.v.Council
			if c == nil || len(c.Replies) < 2 || c.Replies[0].Label != d.Rise || c.Replies[1].Label != d.Home {
				t.Fatal("missing choice of rides", c)
			}
			xp, gold := p.f.Progress.XP, p.f.Gold
			p.turn("reply:" + c.Replies[1].ID)
			checkLanding(t, p.f, p.f.place(coalHome).point)
			if p.f.done("coal_orr") || p.f.Marks["accepted:coal_orr"] != 0 || p.f.Progress.XP != xp || p.f.Gold != gold {
				t.Fatal("unearned cost or boss credit")
			}
			save("tip-yard")
		})
	}
}
