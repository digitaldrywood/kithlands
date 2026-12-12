package main

import (
	"path/filepath"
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
				if c.f.pending != "" || c.v.Remaining > 0 {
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
				c.turn("use:" + c.v.Detour.Destination)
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
