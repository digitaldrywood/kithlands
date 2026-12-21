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
			if order.place.storyHost() && (len(c.v.Nearby) < 2 || c.v.Nearby[0].ID != order.place.ID || c.v.Nearby[1].ID != "story:project:"+key) {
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
				if len(v.Nearby) < 2 || v.Nearby[0].ID != site || v.Nearby[1].ID != "story:project:"+d.ID+":hall" {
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

func TestTownProjectConversations(t *testing.T) {
	for i, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			act := func(action string) *councilCard {
				return pulse(f, fieldCommand{Action: action}).Council
			}
			act("story:visit:" + d.ID)
			start := f.anchor()
			open := func(key string) *councilCard {
				t.Helper()
				card := act("story:project:" + key)
				if card == nil || card.Solved || card.Dismiss != "project:"+key+":close" || len(card.Replies) != 2 {
					t.Fatalf("invalid project card at %s: %+v", key, card)
				}
				for n, reply := range card.Replies {
					if reply.ID != "project:"+key+":"+strconv.Itoa(n+1) || reply.Label == "" {
						t.Fatalf("invalid choice at %s: %+v", key, reply)
					}
				}
				return card
			}
			for _, task := range d.Project.Tasks {
				key := d.ID + ":" + task.At
				reply := "reply:project:" + key + ":"
				correct := reply + strconv.Itoa(task.Correct)
				worker := f.Lineup[f.roleIndex(f.roleOrder(task.Role))]
				before := f.Masteries[worker].XP
				f.warp(start)
				if act("story:project:"+key) != nil || act(correct) != nil || f.done("town:"+key) || len(f.path) != 0 {
					t.Fatalf("remote work at %s", key)
				}
				f.warp(f.place(d.projectSite(task.At)).point)
				card := open(key)
				if act("reply:"+card.Dismiss) != nil || act(correct) != nil || f.done("town:"+key) {
					t.Fatalf("accepted reply after leaving %s", key)
				}
				open(key)
				wrong := act(reply + strconv.Itoa(3-task.Correct))
				if wrong == nil || wrong.Solved || task.Retry == "" || wrong.Response != task.Retry || f.done("town:"+key) || f.Masteries[worker].XP != before {
					t.Fatalf("invalid retry at %s: %+v", key, wrong)
				}
				result := act(correct)
				if result == nil || !result.Solved || result.Response == "" || result.FollowUp == "" {
					t.Fatalf("missing project outcome at %s: %+v", key, result)
				}
				act(correct)
				act("reply:" + result.Dismiss)
				if !f.done("town:"+key) || f.Masteries[worker].XP != before+d.Project.prize.Mastery || act("story:project:"+key) != nil {
					t.Fatalf("incorrect settlement or reopened task at %s", key)
				}
			}
			f.warp(f.place(d.projectSite("bench")).point)
			key := d.ID + ":bench"
			card := open(key)
			choice := i % 2
			gold, materials, receipts := f.Gold, f.count(d.Detour.Item), len(f.Recent)
			result := act("reply:" + card.Replies[choice].ID)
			if result == nil || !result.Solved || result.Reward == "" || !f.done("town:"+key) {
				t.Fatalf("missing bench reward: %+v", result)
			}
			act("reply:" + card.Replies[1-choice].ID)
			if choice == 0 {
				gold += d.Project.prize.Gold
			} else {
				materials += d.Project.prize.Quantity
			}
			if f.Gold != gold || f.count(d.Detour.Item) != materials || len(f.Recent) != receipts+1 {
				t.Fatal("bench payout changed after replay")
			}
		})
	}
}

func TestTownProjectTracking(t *testing.T) {
	towns := fresh(t).storyDefs
	for i, d := range towns {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
			first, next := d.Project.Tasks[0], d.Project.Tasks[1]
			f.warp(f.place(d.projectSite(first.At)).point)
			key := d.ID + ":" + first.At
			pulse(f, fieldCommand{Action: "story:project:" + key})
			v := pulse(f, fieldCommand{Action: "reply:project:" + key + ":" + strconv.Itoa(first.Correct)})
			track := "track:town:" + d.ID + ":" + next.At
			if v.Council == nil || !v.Council.Solved || len(v.Council.Replies) != 1 || v.Council.Replies[0].ID != track {
				t.Fatalf("missing next task %s on %+v", track, v.Council)
			}
			check := func(action string) {
				t.Helper()
				start := f.anchor()
				v := pulse(f, fieldCommand{Action: action})
				if v.Council != nil || v.Guidance != "@work" || v.TownWork == nil || v.TownWork.Route == nil || v.TownWork.Route.NextSite != d.projectSite(next.At) {
					t.Fatalf("lost project guidance after %q: %s %+v", action, v.Guidance, v.TownWork)
				}
				if f.anchor() != start || len(f.path) != 0 || f.pending != "" {
					t.Fatalf("tracking started travel after %q", action)
				}
			}
			check("reply:" + track)
			other := towns[(i+1)%len(towns)]
			check("track:town:" + other.ID + ":" + other.Project.Tasks[0].At)
			check("track:town:" + key)
			path := filepath.Join(t.TempDir(), "tracking.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			resumed, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f = resumed
			check("")
			f.warp(f.place(d.projectSite(next.At)).point)
			f.Pinned = "letter"
			at := f.anchor()
			v = pulse(f, fieldCommand{Action: "pin:story:" + d.ID})
			if v.Guidance != "@story" || v.TownWork.Route != nil || v.Pinned != "letter" || f.anchor() != at || len(f.path) != 0 {
				t.Fatal("resuming visit lost the Vale pin, moved or left a project tracked")
			}
			f = reloadOrders(t, f)
			if v = f.frame(false); v.Guidance != "@story" || v.TownWork.Route != nil {
				t.Fatal("reload displaced explicit visit tracking")
			}
			check(track)
			f.warp(d.Start)
			v = pulse(f, fieldCommand{Action: "pin:auto"})
			if v.Guidance == "@work" || v.TownWork == nil || v.TownWork.Route != nil {
				t.Fatalf("town task remained pinned after clearing: %+v", v.TownWork)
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
