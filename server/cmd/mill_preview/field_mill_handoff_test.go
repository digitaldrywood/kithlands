package main

import (
	"os"
	"strings"
	"testing"
)

func TestEarnedMillHandoff(t *testing.T) {
	for _, road := range []struct{ source, next string }{
		{"KITHLANDS_ORCHARD_END", shoalPass},
		{"KITHLANDS_LIGHT_END", "coal_wind"},
	} {
		t.Run(road.next, func(t *testing.T) {
			source := os.Getenv(road.source)
			if source == "" {
				t.Skip("requires one finale before starting the other road")
			}
			dir := trialBandDir(t)
			p, save := earnedDrillWithGame(t, trialGame20(t), dir, source, road.next)
			c := p.campaign
			recallDrillPilot(c)
			c.visit("toll_crew")
			prior := c.v.Pinned
			c.tick("reply:toll:toll_crew:news")
			card := c.v.Council
			q := mintGuideEntry(t, c.v, road.next)
			if card == nil || card.Question == "" || len(card.Replies) != 2 || !strings.Contains(card.Replies[1].Label, q.Name) || !q.Offer || prior != c.v.Pinned {
				t.Fatalf("wrong lead for %s: %+v", road.next, card)
			}
			save("news")
			c.tick("reply:" + card.Replies[1].ID)
			trialCheckpoint(p, dir)
			save("pinned")
			for _, site := range []string{"roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out"} {
				mintGuide(p, road.next, site, false)
				if c.v.Pinned != road.next || c.v.Guidance != road.next || c.f.Marks["accepted:"+road.next] != 0 {
					t.Fatalf("lost choice at %s, pin %s, guidance %s", site, c.v.Pinned, c.v.Guidance)
				}
				c.visit(site)
			}
			q = mintGuideEntry(t, c.v, road.next)
			t.Log("arrived", q.Name, q.Action, q.Objective)
			if q.Action == "use:salt_back" || q.Action == "use:roads" || !q.Offer || c.v.Guidance != road.next {
				t.Fatal("wrong arrival", q)
			}
			save("arrived")
		})
	}
}

func TestMillHandoffProgress(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.questItem("done:"+diveFinal, 1)
	for _, end := range []string{"coal_roof", "shoal_light"} {
		f.questItem("done:"+end, 1)
		other := "coal_roof"
		if end == other {
			other = "shoal_light"
		}
		for n := 0; n < 30; n++ {
			q, why := f.otherMillRoad()
			if q == nil || why == "" || q.ID == "coal_orr" || q.ID == "shoal_paper" {
				t.Fatal("missing or optional lead after", end, n)
			}
			if q.ID == other {
				break
			}
			f.questItem("done:"+q.ID, 1)
			if n == 29 {
				t.Fatal("unreachable finale")
			}
		}
		delete(f.Marks, "done:"+end)
	}
}
