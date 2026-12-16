package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Use normal actions and the server clock. These routes are optional, even on
// a new character with no advanced skills, currency or party.
func TestDetourCampaign(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			c := campaign{t: t, f: fresh(t), low: 100}
			c.tick("story:" + d.ID)
			key := detourID(d.ID)
			host := c.f.place(stopID(d.ID, 0))
			c.f.visitDetour(host)
			if c.f.Marks[key] != 0 {
				t.Fatal("remote visit accepted")
			}
			reloaded := false
			for range 240 {
				if c.v.Detour == nil {
					t.Fatal("lost mission", c.v.Message)
				}
				if c.v.Detour.Complete {
					break
				}
				if c.v.Combat {
					c.fight()
					continue
				}
				if len(c.f.path) > 0 || c.f.pending != "" || c.v.Remaining > 0 {
					c.turn("")
					continue
				}
				if !reloaded && c.f.trail(d).count > 0 {
					s := filepath.Join(t.TempDir(), "checkpoint.json")
					if err := c.f.save(s); err != nil {
						t.Fatal(err)
					}
					old := c.f.trail(d)
					var err error
					c.f, err = testGame(t).newField(fieldShared, s)
					if err != nil {
						t.Fatal(err)
					}
					if got := c.f.trail(d); got != old {
						t.Fatalf("reload %+v -> %+v", old, got)
					}
					reloaded = true
				}
				if card := c.f.conversation(); card != nil && card.Quest != "" && len(card.Replies) == 1 {
					c.turn("reply:" + card.Replies[0].ID)
				} else if site := c.f.place(c.v.Detour.Destination); !c.f.near(site) {
					c.input(fieldCommand{Go: true, point: site.point})
				} else {
					c.turn("use:" + site.ID)
				}
			}
			if !reloaded || !c.v.Detour.Complete || c.f.Chapters[d.ID] != 0 || c.v.Pinned == key {
				t.Fatalf("blocked %+v by %v after %d ticks %s, quest %+v", c.f.trail(d), c.f.anchor(), c.ticks, c.v.Message, c.v.Quests[0])
			}
			gold := c.f.Gold
			c.f.visitDetour(host)
			if c.f.Gold != gold || gold < d.Detour.Gold || c.f.material(d.Detour.Item).Name == "" {
				t.Fatal("bad reward", gold, d.Detour.Item)
			}
			t.Logf("%s completed in %d ticks, %d actions, %.1fm", d.Detour.Name, c.ticks, c.actions, c.walked)
		})
	}
}

// Also cover the unchosen survey branches and the return trip from each
// outpost, which are not guaranteed to appear in the assisted playthrough.
func TestDetourPaths(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for i := range d.Detour.Stops {
			s := f.place(stopID(d.ID, i))
			if q, _ := f.mesh.project(s.point); q.dist(s.point) > .001 {
				t.Errorf("%s off the walkable floor", s.ID)
			}
			for _, pair := range [][2]point{{d.Start, s.point}, {s.point, d.Start}} {
				start, end := pair[0], pair[1]
				for _, step := range f.mesh.route(start, end) {
					if !f.mesh.clear(start, step) {
						t.Errorf("%s blocked at %v -> %v", s.ID, start, step)
					}
					start = step
				}
				if start.dist(end) > .01 {
					t.Errorf("%s unreachable from %v", s.ID, pair[0])
				}
			}
		}
	}
}

func TestDetourMistakes(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Detour.Mode != "order" && d.Detour.Mode != "links" {
			continue
		}
		f := fresh(t)
		f.storyAction("story:" + d.ID)
		visit := func(n int) {
			s := f.place(stopID(d.ID, n))
			f.warp(s.point)
			f.visitDetour(s)
		}
		visit(0)
		f.reply("reply:detour:" + d.ID + ":accept")
		visit(f.trail(d).next)
		visit(1 + f.trail(d).next%3)
		if d.Detour.Mode == "order" && f.trail(d).count != 0 {
			t.Fatal("incorrect sequence accepted", d.ID)
		}
		for range 5 {
			if f.trail(d).ready {
				break
			}
			visit(f.trail(d).next)
		}
		if !f.trail(d).ready {
			t.Fatal("unrecoverable puzzle", d.ID)
		}
	}
}

func TestDetourPin(t *testing.T) {
	f := fresh(t)
	home := f.frame(false).Quests[0].ID
	f.journalAction("pin:" + home)
	f.storyAction("story:alden")
	if f.frame(false).Pinned != home {
		t.Fatal("initial Vale pin lost")
	}
	id := detourID("alden")
	f.journalAction("pin:" + id)
	if f.frame(false).Pinned != id {
		t.Fatal("homeland pin missing")
	}
	f.journalAction("pin:auto")
	if f.frame(false).Pinned != home {
		t.Fatal("unpin cleared Vale pin")
	}
	f.journalAction("pin:" + id)
	f.storyAction("story:leave")
	if f.frame(false).Pinned != home {
		t.Fatal("return cleared Vale pin")
	}
	f.storyAction("story:alden")
	if f.frame(false).Pinned != id {
		t.Fatal("return to homeland lost pin")
	}
}

func TestDetourCargoReload(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if d.Detour.Mode != "ferry" {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + d.ID + ":accept")
			next := host.ID
			if d.Detour.Bakery != nil {
				f.Marks["load:"+detourID(d.ID)] = 1
				next = workID(d.ID, 0)
			}
			path := filepath.Join(t.TempDir(), "delivery.json")
			for _, want := range []string{d.ID, ""} {
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				loaded, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = loaded
				view := f.frame(false).Detour
				if view == nil || view.Cargo != want {
					t.Fatalf("expected cargo %q after reload, got %+v", want, view)
				}
				if want != "" {
					stop := f.place(view.Destination)
					f.warp(stop.point)
					f.visitDetour(stop)
				} else if view.Lit != 1 || view.Destination != next {
					t.Fatalf("lost first delivery after reload: %+v", view)
				}
			}
		})
	}
}

func TestDetourHostApproach(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.add(point{1.6, 1.6}))
			f.useSite(host.ID)
			f.resumeMarch()
			for range 20 {
				f.walkLeader(.05)
			}
			f.interact()
			at := f.anchor()
			if f.conversation() == nil || at.dist(host.point) < 1.6 || !f.near(host) {
				t.Fatalf("failed approach at %v to %v", at, host.point)
			}
			f.useSite(host.ID)
			f.walkLeader(.25)
			f.interact()
			if f.anchor() != at || f.conversation() == nil {
				t.Fatal("reopening moved the player")
			}
		})
	}
}

func TestDetourHostConversation(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			key := detourID(d.ID)
			prefix := "reply:detour:" + d.ID + ":"
			f.warp(host.point)
			f.reply(prefix + "accept")
			if f.conversation() != nil || f.trail(d).active {
				t.Fatal("proximity opened a quest")
			}
			talk := func(status, action string) {
				t.Helper()
				old := f.trail(d)
				gold := f.Gold
				f.events = nil
				f.visitDetour(host)
				v := f.frame(false)
				c := v.Council
				if old != f.trail(d) || gold != f.Gold || v.Detour.Host != host.ID || v.Detour.Status != status || c == nil || c.Name != d.Detour.Host || c.Quest != d.Detour.Name || c.Reward == "" || c.Response == "" {
					t.Fatalf("host %s, got %+v, %+v", status, v.Detour, c)
				}
				p := d.Detour
				info := c.Errand
				if info == nil || info.Item != f.material(p.Item).Name || info.Icon == "" || info.Quantity != 2 || info.Gold != p.Gold || info.Status != status || info.Count != old.count || info.Goal != old.goal || info.Lit != old.mask {
					t.Fatalf("wrong quest details %+v", info)
				}
				if (len(info.Steps) == 3) != (p.Mode == "ferry" || p.Mode == "gather" || p.Mode == "links") || (info.Cargo != "") != old.load {
					t.Fatalf("wrong checklist %+v", info)
				}
				cargo := ""
				if old.load && p.Mode == "ferry" {
					cargo = d.ID
				}
				if v.Detour.Cargo != cargo {
					t.Fatalf("cargo on %s: got %q, want %q", action, v.Detour.Cargo, cargo)
				}
				want := map[string]string{"offer": p.Hook, "active": p.Active, "ready": p.Ready, "done": p.Finish}
				if c.Clue == "" || c.Clue != want[status] || (c.Question == "") != (status == "ready" || status == "done") {
					t.Fatalf("unexpected dialogue for %s: %+v", status, c)
				}
				if len(f.events) != 1 || f.events[0].Kind != "council" || f.events[0].Target != host.ID {
					t.Fatal(f.events)
				}
				if action == "" {
					if c.Solved != (status == "done") || len(c.Replies) > 0 {
						t.Fatal("reopened reward")
					}
				} else if c.Solved || len(c.Replies) != 1 || "reply:"+c.Replies[0].ID != prefix+action {
					t.Fatalf("expected %s, got %+v", action, c)
				}
			}
			talk("offer", "accept")
			f.reply(prefix + "complete")
			f.reply(prefix + "refill")
			talk("offer", "accept")
			f.reply(prefix + "accept")
			talk("active", "")
			if d.Detour.Mode == "ferry" && d.Detour.Bakery == nil {
				if !strings.Contains(f.conversation().Response, d.Detour.Carry) {
					t.Fatal("missing cargo")
				}
				delete(f.Marks, "load:"+key)
				talk("active", "refill")
				f.reply(prefix + "accept")
				if f.trail(d).load {
					t.Fatal("duplicate accept refilled cargo")
				}
				f.reply(prefix + "refill")
				talk("active", "")
			}
			at := f.anchor()
			f.reply(prefix + "follow")
			if f.pending != "" || len(f.path) != 0 || f.anchor() != at {
				t.Fatal("dialogue moved player")
			}
			f.warp(host.point)
			f.pending = ""
			f.Marks["lit:"+key] = 7
			f.Marks["order:"+key] = len(d.Detour.Sequence)
			delete(f.Marks, "load:"+key)
			gold := f.Gold
			xp := f.Progress.XP
			talk("ready", "complete")
			reward := f.conversation().Errand.XP
			if reward < 1 || reward > d.Detour.XP || f.conversation().Errand.Level != d.Detour.Level {
				t.Fatal("invalid quest XP", reward)
			}
			f.reply(prefix + "complete")
			talk("done", "")
			f.reply(prefix + "complete")
			if f.Progress.XP != xp+reward || f.Gold != gold+d.Detour.Gold || f.Marks["done:"+key] != 1 {
				t.Fatal("incorrect payout")
			}
		})
	}
}

func TestDetourBakery(t *testing.T) {
	f := fresh(t)
	const id = "alden"
	f.storyAction("story:" + id)
	host := f.place(stopID(id, 0))
	f.warp(host.point)
	f.visitDetour(host)
	f.reply("reply:detour:alden:accept")
	f.reply("reply:detour:alden:refill")
	d := f.story(id)
	if f.trail(d).load || f.detourCard().Errand.Work == "" || f.frame(false).Detour.Work == "" {
		t.Fatal("accepted without work")
	}
	station := func(n int) fieldSite { return f.place(workID(id, n)) }
	work := func(n int) {
		t.Helper()
		site := station(n)
		f.warp(site.point)
		pulse(f, fieldCommand{Action: "use:" + site.ID})
		if f.gathering != site.ID {
			t.Fatalf("no cast at %s", site.Name)
		}
		for range 100 {
			pulse(f, fieldCommand{})
			if f.gathering == "" {
				return
			}
		}
		t.Fatal("cast never finished")
	}
	for _, n := range []int{2, 3} {
		if _, ok := f.siteAction(station(n)); ok {
			t.Fatal("missing ingredients accepted")
		}
	}
	f.warp(station(0).point)
	pulse(f, fieldCommand{Action: "use:" + station(0).ID})
	pulse(f, fieldCommand{DX: 1})
	if f.gathering != "" || f.Marks["wheat:"+detourID(id)] != 0 {
		t.Fatal("interrupted harvest counted")
	}
	work(0)
	work(1)
	path := filepath.Join(t.TempDir(), "wheat.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	f = loaded
	if f.Marks["wheat:"+detourID(id)] != 2 {
		t.Fatal("lost wheat")
	}
	for range 7 {
		work(1)
	}
	if _, ok := f.siteAction(station(0)); ok {
		t.Fatal("excess wheat")
	}
	for range 3 {
		work(2)
	}
	if _, ok := f.siteAction(station(2)); ok {
		t.Fatal("reused wheat")
	}
	work(3)
	if _, ok := f.siteAction(station(3)); ok || !f.trail(d).load || f.Marks["flour:"+detourID(id)] != 2 {
		t.Fatal("invalid basket")
	}
}

func TestDetourTaskChannels(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		if len(d.Detour.Tasks) == 0 {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			host := f.place(stopID(d.ID, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + d.ID + ":accept")
			site := f.place(stopID(d.ID, 3))
			f.warp(site.point)
			useSite := fieldCommand{Action: "use:" + site.ID}
			pulse(f, useSite)
			pulse(f, fieldCommand{DX: 1})
			if f.gathering != "" || f.Marks["work:"+site.ID] != 0 || f.trail(d).mask != 0 {
				t.Fatal("movement did not interrupt work")
			}
			for n, task := range d.Detour.Tasks {
				f.warp(site.point)
				opt, ok := f.siteAction(site)
				if !ok || opt.Label != task.Action {
					t.Fatal("wrong action", n, opt)
				}
				pulse(f, useSite)
				if f.gathering != site.ID || f.trail(d).mask != 0 {
					t.Fatal("missing channel", n)
				}
				for range 100 {
					pulse(f, fieldCommand{})
					if f.gathering == "" {
						break
					}
				}
				if n+1 < len(d.Detour.Tasks) {
					path := filepath.Join(t.TempDir(), "work.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					loaded, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					f = loaded
					v := f.frame(false).Detour
					if f.Marks["work:"+site.ID] != n+1 || v.Destination != site.ID || !strings.Contains(v.Work, d.Detour.Tasks[n+1].Action) {
						t.Fatalf("lost work %+v", v)
					}
				}
			}
			want, reversible := 4, d.Detour.Mode == "links"
			if reversible {
				want = d.Detour.Links[2]
			}
			if _, ok := f.siteAction(site); ok != reversible || f.trail(d).mask != want || f.Marks["work:"+site.ID] != 0 {
				t.Fatal("incorrect task completion")
			}
		})
	}
}

func TestLinkedStationRecovery(t *testing.T) {
	for _, id := range []string{"rook", "vara"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + id)
			d := f.story(id)
			host := f.place(stopID(id, 0))
			f.warp(host.point)
			f.visitDetour(host)
			f.reply("reply:detour:" + id + ":accept")
			if state := f.trail(d); !state.active || state.mask != 0 {
				t.Fatal("new puzzle must start dark", state)
			}
			key := "lit:" + detourID(id)
			path := filepath.Join(t.TempDir(), "puzzle.json")
			for initial := range 8 {
				f.Marks[key] = initial
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if g.trail(d).mask != initial {
					t.Fatal("lost signal", initial)
				}
				visited := 0
				for range 3 {
					state := g.trail(d)
					if state.ready {
						break
					}
					if state.next < 1 || state.next > 3 || visited&(1<<state.next) != 0 {
						t.Fatal("bad hint", initial, state)
					}
					visited |= 1 << state.next
					s := g.place(stopID(id, state.next))
					g.warp(s.point)
					g.visitDetour(s)
					next := g.trail(d)
					if next.mask != state.mask^d.Detour.Links[state.next-1] || !strings.Contains(g.Progress.Message, s.Name) {
						t.Fatal("wrong feedback", state, next, g.Progress.Message)
					}
				}
				if !g.trail(d).ready || g.trail(d).next != 0 || initial == 0 && visited != 14 {
					t.Fatal("incomplete route", initial, visited, g.trail(d))
				}
				g.warp(host.point)
				g.visitDetour(host)
				if c := g.conversation(); c == nil || c.Errand.Lit != 7 || c.Errand.Status != "ready" {
					t.Fatal("missing reward", initial)
				}
			}
			for _, bad := range [][]int{nil, {3, 7, 6}, {3, 2, 4}, {1, 1, 5}, {-1, 2, 6}, {3, 2, 14}} {
				p := *d.Detour
				p.Links = bad
				if p.validLinks() {
					t.Fatal("invalid puzzle", bad)
				}
			}
		})
	}
}
