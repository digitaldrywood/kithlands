package main

import (
	"path/filepath"
	"strconv"
	"testing"
)

func visitAssignment(c *campaign, key string) {
	c.t.Helper()
	for range 180 {
		if c.v.Combat {
			c.fight()
			continue
		}
		if c.v.TownWork == nil {
			c.fail("lost town project")
		}
		var order workOrder
		for _, w := range c.v.TownWork.Tasks {
			if w.ID == key {
				order = w
				break
			}
		}
		if order.ID != key {
			c.fail("missing assignment " + key)
		}
		goal := c.f.anchor().add(point{order.DX, order.DZ})
		if goal.dist(order.place.point) > .001 {
			c.fail("incorrect work site bearing " + key)
		}
		if len(order.Options) == 2 {
			if order.place.storyHost() && (len(c.v.Nearby) < 2 || c.v.Nearby[0].ID != order.place.ID || c.v.Nearby[1].ID != "@roster") {
				c.t.Fatalf("expected conversation before project at %s, got %v", key, c.v.Nearby)
			}
			return
		}
		if len(c.f.path) > 0 || c.v.Remaining > 0 {
			c.turn("")
		} else {
			c.v = pulse(c.f, fieldCommand{Go: true, point: goal})
			c.ticks++
			c.actions++
			if !c.v.Combat && len(c.f.path) > 0 && c.v.TownWork.Route == nil {
				c.t.Fatalf("missing project route to %s", key)
			}
		}
	}
	c.t.Fatalf("blocked %s at %v: %v", key, c.f.anchor(), c.v.TownWork)
}

func TestTownProjectBearing(t *testing.T) {
	host := fieldSite{Kind: "story", Prop: "npc"}
	bench := fieldSite{Kind: "bench"}
	stop := []point{{X: conversationDistance}}
	if !host.routeEndsHere(stop) || bench.routeEndsHere(stop) {
		t.Fatal("only a host should match a conversation stop")
	}
	if host.routeEndsHere(nil) || host.routeEndsHere([]point{{X: 1.8}}) || !bench.routeEndsHere([]point{{}}) {
		t.Fatal("incorrect project bearing for ordinary ground travel")
	}
}

func TestVisitingInstructorBesideProject(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
			site := d.stepID(-2)
			f.warp(f.place(site).point)
			for _, trained := range []bool{false, true} {
				v := pulse(f, fieldCommand{})
				if len(v.Nearby) < 2 || v.Nearby[0].ID != site || v.Nearby[1].ID != "@roster" {
					t.Fatalf("expected instructor and project, got %+v", v.Nearby)
				}
				card := pulse(f, fieldCommand{Action: "use:" + v.Nearby[0].ID}).Council
				if card == nil || card.Solved != trained || card.Name != d.Resident {
					t.Fatalf("unexpected instructor interaction %+v", card)
				}
				if !trained {
					pulse(f, fieldCommand{Action: "reply:" + card.Replies[d.Council.Correct].ID})
				}
				pulse(f, fieldCommand{Action: "reply:" + card.Dismiss})
			}
		})
	}
}

func TestTownProjects(t *testing.T) {
	for i, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			c := &campaign{t: t, f: contractParty(t, d.ID), low: 100}
			c.tick("story:visit:" + d.ID)
			first := d.Project.Tasks[0]
			retired := d.ID + ":" + first.At + ":go"
			start := c.f.anchor()
			if c.f.projectAction(retired) {
				t.Fatal("obsolete project command still recognized")
			}
			c.tick("story:work:" + retired)
			if c.f.anchor() != start || len(c.f.path) != 0 || c.f.pending != "" {
				t.Fatal("obsolete project command started travel")
			}
			if c.f.storyAction("story:work:"+d.ID+":"+first.At+":1") || c.f.storyAction("story:work:"+d.ID+":bench:1") {
				t.Fatal("accepted remote assignment")
			}
			for j, task := range d.Project.Tasks {
				key := d.ID + ":" + task.At
				visitAssignment(c, key)
				act := "story:work:" + key + ":"
				id := c.f.Lineup[c.f.roleIndex(c.f.roleOrder(task.Role))]
				before := c.f.Masteries[id].XP
				c.tick(act + strconv.Itoa(3-task.Correct))
				if c.f.done("town:"+key) || c.f.Masteries[id].XP != before {
					t.Fatal("paid wrong choice")
				}
				c.tick(act + strconv.Itoa(task.Correct))
				c.tick(act + strconv.Itoa(task.Correct))
				if !c.f.done("town:"+key) || c.f.Masteries[id].XP != before+d.Project.prize.Mastery {
					t.Fatal("assignment reward", id, before, c.f.Masteries[id])
				}
				if j == 0 {
					path := filepath.Join(t.TempDir(), "joint.json")
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
					g, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					c.f = g
					c.tick("story:leave")
					c.tick("story:visit:" + d.ID)
					if !c.f.done("town:" + key) {
						t.Fatal("lost work")
					}
				}
			}
			visitAssignment(c, d.ID+":bench")
			g := c.f
			gold, n, xp := g.Gold, g.count(d.Detour.Item), g.Trades[d.Wayside.Trade]
			choice := 1 + i%2
			action := "story:work:" + d.ID + ":bench:"
			c.tick(action + strconv.Itoa(choice))
			c.tick(action + strconv.Itoa(3-choice))
			if choice == 1 {
				gold += d.Project.prize.Gold
			} else {
				n += d.Project.prize.Quantity
			}
			if g.Gold != gold || g.count(d.Detour.Item) != n || g.Trades[d.Wayside.Trade] <= xp || c.v.TownWork.Need != d.Project.Finish || len(c.v.TownWork.Tasks) != 0 {
				t.Fatal("joint payment", g.Progress.Message)
			}
			if g.trail(d).active || g.Chapters[d.ID] != len(d.Steps) {
				t.Fatal("mutated original story")
			}
		})
	}
}

func TestTownProjectSolo(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.Chapters = map[string]int{d.ID: len(d.Steps)}
	c := &campaign{t: t, f: f, low: 100}
	c.tick("story:visit:" + d.ID)
	if c.v.TownWork == nil {
		t.Fatal("missing board")
	}
	for _, w := range c.v.TownWork.Tasks {
		if w.Role == f.Company[0].Role {
			visitAssignment(c, w.ID)
			c.tick("story:work:" + w.ID + ":1")
			if !f.done("town:" + w.ID) {
				t.Fatal("solo specialist could not work")
			}
		} else if w.Ready || f.storyAction("story:work:"+w.ID+":1") {
			t.Fatal("missing specialist accepted")
		}
	}
}
