package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestRevisitSolvedSites(t *testing.T) {
	for _, tc := range []struct {
		id, host, after, verb, exit string
		sites                       []string
		early                       int
	}{
		{"bells", "shaft", "mine", "Ring", "vault_exit", []string{"dawn", "dusk"}, 1},
		{"bells", "shaft", "mine", "Ring", "vault_exit", []string{"dawn", "dusk"}, 2},
		{"orchard", "hermit", "watch", "Sample", "amber_exit", []string{"elm_key", "ash_key", "yew_key"}, 3},
	} {
		t.Run(fmt.Sprintf("%s_%d", tc.id, tc.early), func(t *testing.T) {
			f := fresh(t)
			f.questItem("done:"+tc.after, 1)
			if tc.id == "orchard" {
				for f.lights() != 7 {
					f.questSite(f.court.Wings[f.court.nextTree[f.lights()]].Site)
				}
			} else {
				for _, id := range tc.sites[:tc.early] {
					f.questSite(f.place(id))
				}
			}
			f.warp(f.place(tc.host).point)
			offer := pulse(f, fieldCommand{Action: "talk:" + tc.id}).Council
			if offer == nil || offer.Errand == nil || offer.Errand.Status != "offer" || offer.Errand.Goal != len(tc.sites) || !strings.HasPrefix(offer.Question, tc.verb) {
				t.Fatal("wrong offer", offer)
			}
			pulse(f, fieldCommand{Action: "reply:accept:" + tc.id})
			task := func() journalEntry {
				for _, row := range f.frame(false).Quests {
					if row.ID == tc.id {
						return row
					}
				}
				t.Fatal("missing task")
				return journalEntry{}
			}
			if task().Ready || f.questAction("quest:"+tc.id) {
				t.Fatal("paid for early work")
			}
			for i := range f.Foes {
				f.Foes[i].HP = 0
				f.Foes[i].Respawn = 600
			}
			for i := range tc.sites {
				site := f.place(tc.sites[len(tc.sites)-1-i])
				f.warp(site.point)
				if row := task(); row.Action != "use:"+tc.sites[0] || row.Ready || row.Progress != fmt.Sprintf("%d / %d", i, len(tc.sites)) {
					t.Fatal("bad clue", row)
				}
				if opt, ok := f.siteAction(site); !ok || !strings.HasPrefix(opt.Label, tc.verb) {
					t.Fatal(opt)
				}
				for range 2 {
					pulse(f, fieldCommand{Action: "use:" + site.ID})
				}
				if i == 0 {
					f = reloadOrders(t, f)
				}
				if tc.id == "orchard" && (f.lights() != 7 || f.Marks["amber:opened"] != 1) || tc.id == "bells" && f.Marks["bells"] != 2 {
					t.Fatal("changed permanent gate state")
				}
			}
			if row := task(); !row.Ready || row.Action != "use:"+tc.exit || f.questAction("quest:"+tc.id) {
				t.Fatal("bad return", row)
			}
			f.warp(f.place(tc.host).point)
			if !f.questAction("quest:"+tc.id) || f.questAction("quest:"+tc.id) {
				t.Fatal("expected one reward")
			}
		})
	}
}
