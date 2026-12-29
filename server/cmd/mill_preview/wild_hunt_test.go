package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestDistrictPatrolForms(t *testing.T) {
	f := fresh(t)
	colors := map[string]bool{}
	check := func() {
		t.Helper()
		frame := f.frame(false)
		seen := 0
		for _, e := range frame.Enemies {
			coat, ok := f.wild.coats[e.ID]
			if !ok {
				continue
			}
			if coat.Creature != e.Name || coat.Livery != e.Livery || e.Kind != coat.Kind || e.Model != "" || e.Variant != "regional" {
				t.Fatalf("incorrect patrol form %+v", e)
			}
			seen++
			colors[e.Livery] = true
		}
		if seen != 20 || len(colors) != 8 {
			t.Fatal("missing patrol forms", seen, len(colors))
		}
	}
	check()
	for i := range f.Foes {
		e := &f.Foes[i]
		if _, ok := f.wild.coats[e.ID]; ok {
			e.Name = f.rules.Foes[e.Kind].Name
		}
	}
	file := filepath.Join(t.TempDir(), "old.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	check()
	for id, target := range f.economy.Hunts.bySite {
		if _, ok := f.wild.coats[id]; !ok {
			continue
		}
		f.callQuarry(id)
		for _, e := range f.frame(false).Enemies {
			if e.ID == id && (e.Name != target.Name || e.Livery != target.Livery || e.Variant == "regional") {
				t.Fatal("patrol overwrote quarry", e)
			}
		}
		f.huntLoot(f.foe(id), true, &lootPile{})
		check()
	}
}

func TestHuntWorkshopAccess(t *testing.T) {
	f := fresh(t)
	var world struct {
		Blocks []struct {
			fieldRect
			Hunt string
		}
	}
	if err := json.Unmarshal(f.raw, &world); err != nil {
		t.Fatal(err)
	}
	posts := map[string]fieldRect{}
	for _, b := range world.Blocks {
		if b.Hunt == "" {
			continue
		}
		if _, exists := posts[b.Hunt]; exists {
			t.Fatal("duplicate workshop", b.Hunt)
		}
		posts[b.Hunt] = b.fieldRect
	}
	if len(posts) != len(f.wild.Regions) {
		t.Fatal("expected one workshop in each district")
	}
	for _, r := range f.wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			host := f.place(r.Hunt.Host)
			post, ok := posts[host.ID]
			if !ok || post.dist(host.point) > 4 || f.mesh.clear(host.point, post.point) {
				t.Fatal("missing workshop collision near host", host.ID)
			}
			for _, s := range f.world.Sites {
				if post.inside(s.point) {
					t.Fatal("workshop obstructs interaction", s.ID)
				}
			}
			path := filepath.Join(t.TempDir(), "prior.json")
			f.warp(post.point)
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			back, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			start := back.anchor()
			if start == post.point || start.dist(post.point) > 1.1 {
				t.Fatal("could not safely restore older position", start)
			}
			for _, p := range []point{start, r.Arrival} {
				route := back.mesh.route(p, host.point)
				if len(route) == 0 || route[len(route)-1] != host.point {
					t.Fatal("cannot reach hunt host", p, host.ID)
				}
			}
		})
	}
}

func TestWildDistrictHunts(t *testing.T) {
	for i, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			h := r.Hunt
			host := f.place(h.Host)
			key := "hunt:" + h.Host
			path := filepath.Join(t.TempDir(), "district.json")
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				loaded, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = loaded
			}
			other := f.wild.Regions[(i+1)%len(f.wild.Regions)]
			e := f.foe(h.Patrols[0])
			accept, complete := "reply:accept:"+host.ID, "reply:complete:"+host.ID
			card := func(status string) *councilCard {
				t.Helper()
				c := f.conversation()
				if c == nil || c.Selected != host.ID || c.Name != host.Name || c.Quest != h.Title || c.Errand == nil || c.Errand.Level != r.Level || c.Errand.Status != status || c.Errand.Goal != h.Goal || c.Errand.Gold != h.Gold || c.Errand.Item == "" {
					t.Fatalf("expected %s, got %+v", status, c)
				}
				return c
			}
			f.wildHuntKill(e)
			f.wildSite(host)
			f.reply(accept)
			if f.conversation() != nil || f.Marks[h.Host] != 0 || f.Marks[key] != 0 {
				t.Fatal("remote acceptance or early credit")
			}
			f.warp(host.point)
			e.Chasing = true
			f.wildSite(host)
			f.reply(accept)
			if f.conversation() != nil || f.Marks[host.ID] != 0 {
				t.Fatal("hunt accepted in combat")
			}
			e.Chasing = false
			row := f.huntNotice(r)
			if row.Level != r.Level || row.Action != "use:"+host.ID || !strings.Contains(row.Reward, fmt.Sprintf("%d XP", f.questXP(r.Level, h.XP))) {
				t.Fatal("missing reward preview", row)
			}
			f.reply(accept)
			f.wildSite(host)
			offer := card("offer")
			f.reply(complete)
			f.reply("reply:follow:" + host.ID)
			if offer.Errand.XP != f.questXP(r.Level, h.XP) || len(offer.Replies) != 1 || "reply:"+offer.Replies[0].ID != accept || f.Marks[host.ID] != 0 || f.questAction("quest:accept:"+host.ID) {
				t.Fatal("invalid offer", offer)
			}
			f.reply(accept)
			f.reply(accept)
			f.reply(complete)
			card("active")
			if f.Pinned != host.ID || f.Marks[host.ID] != 1 || f.wildStep(r) != 0 {
				t.Fatal("acceptance or pin failed")
			}
			f.wildHuntKill(f.foe(other.Hunt.Patrols[0]))
			f.wildHuntKill(f.foe(r.ID + "_boss"))
			wrongLocation := *e
			wrongLocation.point = other.Arrival
			f.wildHuntKill(&wrongLocation)
			if f.Marks[key] != 0 {
				t.Fatal("foreign kill")
			}
			for n := 0; n < h.Goal; n++ {
				id := h.Patrols[n%4]
				for j := range f.Foes {
					if f.Foes[j].ID == id {
						e = &f.Foes[j]
						break
					}
				}
				if e.ID != id {
					t.Fatal("missing patrol", id)
				}
				f.warp(e.point)
				e.HP = e.MaxHP
				e.Respawn = 0
				hide := n == 0 || n == h.Goal-1
				if hide {
					f.journalAction("tracking:off")
				} else {
					f.journalAction("tracking:on")
				}
				f.hit(e, 0, e.HP, "link")
				if msg := f.Progress.Message; msg == "" || strings.Contains(msg, f.huntObjective(h)) == hide || hide && strings.Contains(msg, "Return to ") {
					t.Fatal("incorrect hunt notification", n, hide, msg)
				}
				f.hit(e, 0, e.MaxHP, "link")
				if n == 1 {
					reload()
				}
				if f.Marks[key] != n+1 || f.done(host.ID) || f.Pinned != host.ID {
					t.Fatal("credit lost or duplicated", n, f.Marks[key])
				}
			}
			f.journalAction("tracking:on")
			f.wildHuntKill(e)
			f.wildSite(host)
			f.reply(complete)
			if row := f.huntNotice(r); !row.Ready || row.StepsDone != h.Goal || row.Done || row.Action != "use:"+host.ID {
				t.Fatal("unexpected claim state", row)
			}
			f.warp(host.point)
			gold, xp, gear := f.Gold, f.Progress.XP, len(f.Equipment)
			expectedGear := gear + 1
			var expectedSupply int
			if h.Supply != nil {
				expectedGear = gear
				expectedSupply = f.count(h.Supply.Item) + h.Supply.Amount
			}
			award := f.questXP(r.Level, h.XP)
			use(t, f, host.ID)
			ready := card("ready")
			f.reply(accept)
			if ready.Errand.Count != h.Goal || len(ready.Replies) != 1 || "reply:"+ready.Replies[0].ID != complete || f.Gold != gold || f.done(host.ID) || f.questAction("quest:"+host.ID) {
				t.Fatal("unexpected automatic claim", ready)
			}
			f.reply(complete)
			paid := card("done")
			wantClue := h.Finish
			if h.Supply != nil && h.Supply.Handoff != "" {
				wantClue = h.Supply.Handoff
			}
			if paid.Clue != wantClue || paid.Clue == h.Story {
				t.Fatal("hunt still asks for help after payment", paid.Clue)
			}
			if !paid.Solved || len(paid.Replies) != 1 || paid.Replies[0].ID != "track:"+r.ID || paid.Errand.XP != award {
				t.Fatal("missing receipt", paid)
			}
			f.reply(complete)
			reload()
			if row := f.huntNotice(r); !row.Done || row.Description != h.Finish {
				t.Fatal("lost hunt ending", row.Description)
			}
			f.wildSite(host)
			f.reply(complete)
			if !f.done(host.ID) || f.Pinned != "" || f.Gold != gold+h.Gold || f.Progress.XP != xp+award || len(f.Equipment) != expectedGear || f.wildStep(r) != 0 {
				t.Fatal("incorrect payout", f.Progress.Message, f.Gold, gold, f.Progress.XP, xp, len(f.Equipment), gear)
			}
			if h.Supply != nil && f.count(h.Supply.Item) != expectedSupply {
				t.Fatal("wrong supply count after repeated turn-in", h.Supply.Item, f.count(h.Supply.Item))
			}
		})
	}
}

func TestWildHuntGuidance(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			h := r.Hunt
			f.warp(f.place(h.Host).point)
			f.questItem(h.Host, 1)
			for _, n := range []int{0, h.Goal} {
				f.Marks["hunt:"+h.Host] = n
				v := fieldFrame{Level: r.Level}
				f.wildFrame(&v)
				if got := v.guidance(); got != h.Host {
					t.Fatalf("hunt at %d/%d lost to %s", n, h.Goal, got)
				}
				v.Pinned = r.ID
				if got := v.guidance(); got != r.ID {
					t.Fatal("hunt displaced explicit route pin", got)
				}
			}
			f.questItem("done:"+h.Host, 1)
			v := fieldFrame{Level: r.Level}
			f.wildFrame(&v)
			if got := v.guidance(); got != r.ID {
				t.Fatal("paid hunt displaced next offer", got)
			}
		})
	}
}

func TestWildSharedPatrolNotice(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		for i, step := range r.Steps {
			if step.Item == "" {
				continue
			}
			h := r.Hunt
			for _, pin := range []string{r.ID, h.Host, "", "hidden"} {
				t.Run(step.Site+"/"+pin, func(t *testing.T) {
					f := fresh(t)
					f.AutoLoot = false
					f.questItem("route:"+r.ID, i)
					f.questItem(h.Host, 1)
					f.Pinned = pin
					if pin == "hidden" {
						f.journalAction("tracking:off")
					}
					for j := range step.Recovery {
						e := f.foe(h.Patrols[j])
						f.warp(e.point)
						preview := f.focusCredit(e)
						f.hit(e, 0, e.HP+100, "attack")
						msg := f.Progress.Message
						if f.Marks["hunt:"+h.Host] != j+1 || !strings.Contains(msg, "XP") {
							t.Fatal("lost kill", msg)
						}
						hunt := strings.Contains(msg, f.huntObjective(h))
						supply := strings.Contains(msg, "Recover ")
						switch pin {
						case "hidden":
							if preview != nil || hunt || supply {
								t.Fatal("hidden objective leaked", preview, msg)
							}
						case h.Host:
							if preview == nil || preview.Name != h.Title || !hunt || supply {
								t.Fatal("hunt not prioritized", preview, msg)
							}
						default:
							if preview == nil || preview.Count != j || preview.Goal != step.Recovery || hunt || supply != (j+1 < step.Recovery) {
								t.Fatal("recovery mismatch", preview, msg)
							}
						}
						if j+1 == step.Recovery && (f.lostSupply(r, step) == nil || !strings.Contains(msg, f.material(step.Item).Name)) {
							t.Fatal("lost supply drop", msg)
						}
					}
				})
			}
		}
	}
}

func TestWildHuntBothBanks(t *testing.T) {
	for _, region := range fresh(t).wild.Regions {
		t.Run(region.ID, func(t *testing.T) {
			for _, start := range []int{0, 2} {
				f := fresh(t)
				h := region.Hunt
				host := f.place(h.Host)
				f.warp(host.point)
				if !f.wildHostReply(h.Host, "accept") {
					t.Fatal("could not start hunt")
				}
				for range h.Goal {
					for _, id := range h.Patrols[start : start+2] {
						f.wildHuntKill(f.foe(id))
					}
				}
				f = reloadOrders(t, f)
				row := f.huntNotice(region)
				if row.Ready || row.StepsDone != h.Goal-2 || f.wildHostReply(h.Host, "complete") {
					t.Fatal("one bank paid for both", row)
				}
				for _, id := range h.Patrols[start : start+2] {
					if f.focusCredit(f.foe(id)) != nil || f.wildHuntKill(f.foe(id)) != "" {
						t.Fatal("duplicate patrol after reload", id)
					}
				}
				for _, id := range h.Patrols[2-start : 4-start] {
					e := f.foe(id)
					f.warp(e.point)
					if f.huntNotice(region).Action != "use:"+id+"_ground" || f.focusCredit(e) == nil {
						t.Fatal("missing patrol guidance", id)
					}
					f.wildHuntKill(e)
				}
				f.warp(host.point)
				if !f.huntNotice(region).Ready || !f.wildHostReply(h.Host, "complete") || f.wildHostReply(h.Host, "complete") {
					t.Fatal("expected one reward")
				}
			}
		})
	}
}

func TestWildHuntSpecies(t *testing.T) {
	for _, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			h := r.Hunt
			host := f.place(h.Host)
			f.warp(host.point)
			f.wildSite(host)
			f.reply("reply:accept:" + host.ID)
			key := "hunt:" + h.Host
			first, second := h.Targets[0], h.Targets[1]
			for n := range h.Goal {
				target := f.foe(first.Grounds[n%len(first.Grounds)])
				got := f.focusCredit(target)
				if n < first.Count {
					if got == nil || *got != (focusQuest{h.Title, n, first.Count}) {
						t.Fatal("wrong hunt quota", n, got)
					}
				} else if got != nil {
					t.Fatal("full species quota", got)
				}
				f.wildHuntKill(target)
			}
			want := fmt.Sprintf("%s %d/%d · %s 0/%d", first.Name, first.Count, first.Count, second.Name, second.Count)
			if row := f.huntNotice(r); row.Ready || row.StepsDone != first.Count || row.Objective != want || f.Marks[key] != first.Count || f.wildHostReply(host.ID, "complete") {
				t.Fatal("single species bypassed quota", row)
			}
			if c := f.conversation(); c == nil || c.Question != want {
				t.Fatal("dialogue quota mismatch", c)
			}
			f.Marks = map[string]int{h.Host: 1, key: h.Goal - 1}
			path := filepath.Join(t.TempDir(), "legacy.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			loaded, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if row := loaded.huntNotice(r); row.Ready || row.StepsDone != h.Goal-1 {
				t.Fatal("lost legacy credit", row)
			}
			loaded.wildHuntKill(loaded.foe(h.Patrols[1]))
			if row := loaded.huntNotice(r); !row.Ready || row.StepsDone != h.Goal {
				t.Fatal("legacy hunt incomplete", row)
			}
		})
	}
}
