package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLastWatch(t *testing.T) {
	f := fresh(t)
	d := f.story("sol")
	w := d.Chronicle.Watch
	pendingHomecoming(t, f, d)
	use(t, f, d.stepID(homecoming))
	f.reply("reply:lastwatch:stay")
	if f.currentStoryCard().Objective != w.Sight {
		t.Fatal("no lookout")
	}
	f = reloadOrders(t, f)
	use(t, f, d.stepID(fieldwork))
	branch := f.memoryBranch(d.ID)
	if f.currentStoryCard().Description != w.Cuts[branch].Signal {
		t.Fatal("lost the red sail", f.currentStoryCard().Description)
	}
	use(t, f, d.stepID(restoration))
	f.reply(fmt.Sprintf("reply:lastwatch:light:%d", 1-branch))
	f = reloadOrders(t, f)
	use(t, f, d.stepID(restoration))
	if c := f.conversation(); c == nil || c.Question != w.Cuts[branch].Hint {
		t.Fatal("lost wrong turn hint", c)
	}
	f.reply(fmt.Sprintf("reply:lastwatch:light:%d", branch))
	f.reply("reply:lastwatch:send:1")
	if f.completedOrigin("sol") || f.Marks[lampPledge] != 0 {
		t.Fatal("chose aid from out of range")
	}
	legacy := reloadOrders(t, f)
	legacy.questItem("accepted:"+memoryID("sol", 2), 1)
	use(t, legacy, d.stepID(homecoming))
	if card := legacy.conversation(); card == nil || len(card.Replies) != 1 || card.Replies[0].ID != "lastwatch:send:1" {
		t.Fatal("crew changed an accepted delivery")
	}
	legacy.reply("reply:lastwatch:send:0")
	if legacy.Marks[lampPledge] != 0 || legacy.completedOrigin("sol") {
		t.Fatal("stale gift")
	}
	for i := range w.Aid {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := reloadOrders(t, f)
			use(t, g, d.stepID(homecoming))
			if card := g.conversation(); card == nil || len(card.Replies) != 2 || card.Replies[i].Label != w.Aid[i].Offer {
				t.Fatal("missing crew", card)
			}
			g.reply(fmt.Sprintf("reply:lastwatch:send:%d", i))
			if !g.completedOrigin("sol") || g.Marks[lampPledge] != i+1 || g.Marks[lampPaid] != 0 {
				t.Fatal("lost crew on return")
			}
			g = reloadOrders(t, g)
			g.Lineup[0] = "sol"
			if err := g.loadRoster(&g.fieldRoster, g.Progress.Size); err != nil {
				t.Fatal(err)
			}
			g.Progress.HP[0] = g.member(g.Progress, 0).MaxHP
			g.questItem("done:"+memoryID("sol", branch), 1)
			if i == 1 {
				g.questItem("done:"+memoryID("sol", 2), 1)
			}
			var q questDef
			for _, entry := range g.openBook() {
				if entry.ID == memoryID("sol", i+2) {
					q = entry
				}
			}
			if !strings.Contains(q.Description, w.Aid[i].Receipt) {
				t.Fatal("missing receipt", q.Description)
			}
			g.warp(g.place(q.NPC).point)
			h, a := g.count("honey"), g.count("apple")
			if !g.questAction("quest:accept:" + q.ID) {
				t.Fatal("no offer", q.ID, g.hostStatus(q))
			}
			g = reloadOrders(t, g)
			if g.questAction("quest:accept:"+q.ID) || g.Marks[lampPaid] != 1 {
				t.Fatal("second delivery")
			}
			if i == 0 {
				g.setCount("silver", 2)
				if g.bagContribution(q) != 2 || g.deliveryCount(q) != 3 || g.count("honey") != h || g.count("apple") != a {
					t.Fatal("wrong silver contribution")
				}
				investigateMemory(t, g, q)
				g.warp(g.place(q.NPC).point)
				claimMemory(t, g, q, 0)
				if !g.done(q.ID) || g.count("silver") != 0 {
					t.Fatal("wrong silver charge")
				}
			} else if g.count("honey") != h+1 || g.count("apple") != a+1 || g.progress(q) != 0 || g.hostStatus(q) != "active" {
				t.Fatal("basket changed baking credit")
			}
		})
	}
}

func TestFreshLastWatch(t *testing.T) {
	if os.Getenv("KITHLANDS_LAST_WATCH") != "1" {
		t.Skip("set KITHLANDS_LAST_WATCH=1 to guide both boats from creation")
	}
	for i, job := range []string{"leech", "oath"} {
		t.Run(job, func(t *testing.T) {
			c := ferryCheckpoint(t, filepath.Join(t.TempDir(), job+".json"))
			c.tick("create:sol:" + job)
			f := c.f
			d := f.story("sol")
			save := func(name string) {
				if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
					path := filepath.Join(dir, job+"-"+name+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			for range 480 {
				switch {
				case c.v.Combat:
					c.fight()
				case f.pending != "" || c.v.Remaining > 0:
					c.turn("")
				case i == 1 && f.pendingPledge(d):
					c.visit(d.stepID(councilVisit))
					c.tick("reply:pledge:sol:1")
					if f.memoryBranch("sol") != 1 {
						c.fail("pledge missing")
					}
				case c.v.Council != nil && len(c.v.Council.Replies) > 0 && strings.HasPrefix(c.v.Council.Replies[0].ID, "vow:sol:"):
					c.tick("reply:vow:sol:0")
				case c.v.Trial != nil:
					v := c.v.Trial
					route := v.solution(v.Board)
					if route == "" || v.Guided {
						c.fail("missing solution")
					}
					c.turn(v.Serial + route[:1])
				case c.v.Council != nil && len(c.v.Council.Replies) > 0 && c.v.Council.Replies[0].ID == "homecoming:sol":
					save("offer")
					c.tick("reply:lastwatch:stay")
					for _, step := range []int{fieldwork, restoration} {
						if c.v.Story.Action != "use:"+d.stepID(step) {
							c.fail("wrong watch target")
						}
						c.visit(d.stepID(step))
					}
					save("light")
					if c.v.Council == nil || c.v.Council.Clue != d.Chronicle.Watch.Cuts[f.memoryBranch("sol")].Signal {
						c.fail("missing clue")
					}
					c.tick(fmt.Sprintf("reply:lastwatch:light:%d", f.memoryBranch("sol")))
					c.visit(d.stepID(homecoming))
					save("landed")
					c.tick(fmt.Sprintf("reply:lastwatch:send:%d", i))
					if !f.completedOrigin("sol") || f.Marks[lampPledge] != i+1 || c.downs != 0 {
						c.fail("no homecoming")
					}
					save("camp")
					t.Logf("Sol %s %.1fs, %d foes, low %d%%, L%d, crew %d", job, f.Elapsed, c.kills, c.low, c.v.Level, i+1)
					return
				default:
					c.turn(c.storyCommand())
				}
			}
			c.fail("no watch")
		})
	}
}
