package main

import (
	"strings"
	"testing"
)

func TestWildLead(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		h := r.Hunt
		for _, id := range []string{r.ID, h.Host} {
			t.Run(id, func(t *testing.T) {
				f := fresh(t)
				host, next, npc, name := r.Steps[0].Site, h.Host, h.Host, h.Title
				if id == h.Host {
					host, next, npc, name = h.Host, r.ID, r.Steps[0].Site, r.Title
				}
				visit := func(site string) {
					s := f.place(site)
					f.warp(s.point)
					f.wildSite(s)
				}
				visit(host)
				f.reply("reply:accept:" + id)
				if _, ok := f.wildLead(id); ok {
					t.Fatal("follow-up before completion")
				}
				if id == h.Host {
					for n := range h.Goal {
						f.wildHuntKill(f.foe(h.Patrols[n%4]))
					}
				} else {
					for _, step := range r.Steps[1 : len(r.Steps)-1] {
						if step.Item != "" {
							source := f.place(step.Source)
							f.warp(source.point)
							f.useFacility(source, source.ID)
						}
						if step.Guardian != "" {
							f.questKill(f.foe(step.Guardian))
						}
						visit(step.Site)
					}
				}
				visit(host)
				at := f.anchor()
				f.reply("reply:complete:" + id)
				card := f.conversation()
				q, ok := f.wildLead(id)
				if !ok || q.ID != next || q.NPC != npc || q.Level != r.Level || q.Name != name {
					t.Fatalf("incorrect lead %+v", q)
				}
				if card == nil || !card.Solved || len(card.Replies) != 1 || card.Replies[0].ID != "track:"+next || !strings.Contains(card.Errand.Work, f.place(npc).Name) || !strings.Contains(card.Errand.Work, name) {
					t.Fatalf("missing local lead %+v", card)
				}
				if f.Pinned != "" {
					t.Fatal("automatically tracked follow-up")
				}
				f.reply("reply:track:" + next)
				if f.Pinned != next || f.conversation() != nil || f.anchor() != at || len(f.path) != 0 || f.pending != "" {
					t.Fatal("tracking should only pin the lead and close the receipt")
				}
				visit(npc)
				if c := f.conversation(); c == nil || c.Selected != next || c.Errand.Status != "offer" {
					t.Fatal("follow-up unavailable or automatically accepted")
				}
				f.reply("reply:accept:" + next)
				if _, ok := f.wildLead(id); ok {
					t.Fatal("re-offered active quest")
				}
			})
		}
	}
}

func TestRimeHuntLeads(t *testing.T) {
	for _, tc := range []struct {
		name     string
		level    int
		cart     string
		wantCart bool
	}{
		{"under level", 8, "", false},
		{"first trip", 9, "", true},
		{"past threshold", 10, "", true},
		{"carrying tally", 9, "accepted:", false},
		{"already paid", 10, "done:", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[tc.level-1] - f.Progress.XP)
			r := f.wild.Regions[3]
			h := r.Hunt
			f.warp(f.place(h.Host).point)
			f.questItem(h.Host, 1)
			f.questItem("hunt:"+h.Host, h.Goal)
			if tc.cart != "" {
				f.questItem(tc.cart+passCart, 1)
			}
			f.journalAction("tracking:off")
			f.wildSite(f.place(h.Host))
			f.reply("reply:complete:" + h.Host)
			card := f.conversation()
			if card == nil || !card.Solved || !f.HideObjective || f.Pinned != "" {
				t.Fatal("hunt receipt changed tracking or missing", card)
			}
			if !tc.wantCart {
				if len(card.Replies) != 1 || card.Replies[0].ID != "track:"+r.ID {
					t.Fatal("ineligible cart lead", card.Replies)
				}
				return
			}
			if len(card.Replies) != 2 || card.Replies[0].ID != "track:"+passCart || !strings.HasPrefix(card.Replies[0].Label, "Solo") || card.Replies[1].ID != "track:"+r.ID || !strings.HasPrefix(card.Replies[1].Label, "Elite") || strings.Contains(card.Replies[1].Preview, "Return to") {
				t.Fatal("missing solo and elite options", card.Replies)
			}
			at := f.anchor()
			f.reply("reply:track:" + passCart)
			if f.Pinned != passCart || f.HideObjective || f.anchor() != at || len(f.path) > 0 || f.pending != "" || f.Marks["accepted:"+passCart] != 0 {
				t.Fatal("pin moved or committed the party", f.Pinned)
			}
			f = reloadOrders(t, f)
			if f.frame(false).Guidance != passCart {
				t.Fatal("lost cart guidance")
			}
		})
	}
}
