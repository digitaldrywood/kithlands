package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestWatchChestSeals(t *testing.T) {
	for _, route := range [][]string{{"abbey", "cache", "altar"}, {"crown", "strongbox", "reliquary"}} {
		t.Run(route[0], func(t *testing.T) {
			f := marchingTrio(t)
			first := f.place(route[0])
			f.useFacility(first, "")
			f.warp(f.place("hermit").point)
			if !f.questAction("quest:accept:cache") {
				t.Fatal("missing offer")
			}
			q := questDef{}
			for _, entry := range f.questBook {
				if entry.ID == "cache" {
					q = entry
				}
			}
			if f.progress(q) != 0 || f.Marks["seal:"+first.ID] != 0 {
				t.Fatal("credited work before acceptance")
			}
			before := f.Gold
			for i, id := range route {
				site := f.place(id)
				f.warp(site.point)
				if i == 0 {
					if !f.inspectSite(site) || f.inspectSite(site) || f.Gold != before {
						t.Fatal("repeat inspection or payment")
					}
				} else if !f.useFacility(site, "") || f.useFacility(site, "") || len(f.lootReceipt) < 2 {
					t.Fatal("missing or duplicate chest loot")
				}
				if f.progress(q) != i+1 || !strings.Contains(f.Progress.Message, q.Seals[id].Finding) {
					t.Fatal(id, f.Progress.Message)
				}
				f = reloadOrders(t, f)
				if !strings.HasPrefix(f.questDirections(q).Description, site.Name+" • "+q.Seals[id].Finding) {
					t.Fatal("lost latest seal", id)
				}
			}
			f.warp(f.place(q.NPC).point)
			c := pulse(f, fieldCommand{Action: "talk:cache"}).Council
			if c == nil || c.Clue != q.Seals[route[2]].Ready {
				t.Fatal("wrong testimony", c)
			}
			if !f.questAction("quest:cache") || f.questAction("quest:cache") {
				t.Fatal("watch reward")
			}
			f = reloadOrders(t, f)
			history := func() string {
				for _, row := range f.frame(false).Quests {
					if row.ID == q.ID && row.Done {
						return row.Description
					}
				}
				t.Fatal("missing completed watch quest")
				return ""
			}
			want := q.Coda + "\nOld Tor • “" + q.Seals[route[2]].Ready + "”"
			for i := len(route) - 1; i >= 0; i-- {
				id := route[i]
				want += "\n" + f.place(id).Name + " • " + q.Seals[id].Finding
			}
			if got := history(); got != want {
				t.Fatal("missing or misplaced seal", got)
			}
			delete(f.Marks, "seal:"+route[2])
			if got := history(); strings.Contains(got, "Old Tor") || !strings.Contains(got, q.Seals[route[1]].Finding) {
				t.Fatal("assigned a witness response without a final seal", got)
			}
			for _, id := range route {
				delete(f.Marks, "seal:"+id)
			}
			if got := history(); got != q.Coda {
				t.Fatal("legacy completion lost its conclusion", got)
			}
		})
	}
}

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
			if tc.id == "orchard" {
				if !strings.Contains(task().Description, "sap") {
					t.Fatal("missing sample findings", task())
				}
				card := pulse(f, fieldCommand{Action: "talk:orchard"}).Council
				if card == nil || !strings.Contains(card.Clue, "Yew") {
					t.Fatal("Tor did not identify the tree", card)
				}
				paid := pulse(f, fieldCommand{Action: "reply:complete:orchard"}).Council
				f = reloadOrders(t, f)
				if paid == nil || !task().Done || !strings.Contains(paid.Clue, "ribbon") || !strings.Contains(task().Description, paid.Clue) || f.questAction("quest:orchard") {
					t.Fatal("missing orchard resolution or duplicate reward", paid, task())
				}
				return
			}
			if !f.questAction("quest:"+tc.id) || f.questAction("quest:"+tc.id) {
				t.Fatal("expected one reward")
			}
		})
	}
}
