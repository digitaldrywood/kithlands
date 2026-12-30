package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPupilJourneys(t *testing.T) {
	catalog := fresh(t)
	for _, d := range catalog.storyDefs {
		if d.ID != "alden" && os.Getenv("KITHLANDS_PUPILS") != "1" {
			continue
		}
		for j, tool := range d.Opening.Kit.Tools {
			t.Run(d.ID+"/"+tool.Name, func(t *testing.T) {
				c := ferryCheckpoint(t, filepath.Join(t.TempDir(), "home.json"))
				c.dodgeWarnings, c.provisioned = true, true
				c.tick("create:" + d.ID + ":" + catalog.hero(d.ID).Paths[0])
				f := c.f
				toTern := d.ID == "alden" && os.Getenv("KITHLANDS_PUPIL_TERN") == "1"
				if toTern {
					pilotBakery(c)
				}
				key := "pupil:" + d.ID + ":"
				k := d.Opening.Kit
				save := func(label string) {
					if dir := os.Getenv("KITHLANDS_PUPIL_SAVES"); dir != "" {
						path := filepath.Join(dir, fmt.Sprintf("%s-%d-%s.json", d.ID, j, label))
						if _, err := os.Lstat(path); !os.IsNotExist(err) {
							t.Fatal(path)
						}
						if err := f.save(path); err != nil {
							t.Fatal(err)
						}
					}
				}
				choose := func(id string) {
					t.Helper()
					if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return a.ID == id }) {
						t.Fatalf("missing %s at %v in %+v (%s)", id, f.anchor(), c.v.Council, c.v.Message)
					}
					c.tick("reply:" + id)
				}
				c.visit(d.stepID(0))
				choose("kit:" + d.ID)
				c.visit(d.stepID(-2))
				choose(fmt.Sprintf("fitkit:%s:1:%d", d.ID, j))
				c.visit(d.stepID(0))
				choose(fmt.Sprintf("fitkit:%s:%d:%d", d.ID, openingSlow+j, tool.Correct))
				for range 600 {
					if v := c.v.Council; v != nil && len(v.Replies) > 0 && v.Replies[0].ID == "homecoming:"+d.ID {
						break
					}
					switch {
					case c.v.Combat:
						c.fight()
					case f.pending != "" || c.v.Remaining > 0:
						c.turn("")
					case c.v.Trial != nil:
						v := c.v.Trial
						route := v.solution(v.Board)
						if route == "" || v.Guided {
							c.fail("no puzzle solution")
						}
						c.turn(v.Serial + route[:1])
					default:
						c.turn(c.storyCommand())
					}
				}
				save("offer")
				if chapterReply(d.ID, c.v.Council) != "reply:homecoming:"+d.ID {
					c.fail("no direct return")
				}
				start, walk, xp, gold := f.Elapsed, c.walked, f.Progress.XP, f.Gold
				choose(key + "begin")
				c.visit(d.stepID(-2))
				choose(key + "1:0")
				c.visit(d.stepID(2))
				save("rescue")
				correct := (k.Pupil.First + j) % 2
				choose(fmt.Sprintf("%s2:%d", key, 1-correct))
				if f.pupilStep(d.ID) != pupilFind {
					c.fail("unsafe signal skipped rescue")
				}
				choose(fmt.Sprintf("%s2:%d", key, correct))
				save("cross")
				for _, n := range []int{pupilSignal, pupilCross} {
					if c.v.Story.Beacon == nil || f.pupilStep(d.ID) != n {
						c.fail("missing route")
					}
					target := c.v.Story.Beacon.point
					c.input(fieldCommand{Go: true, point: target})
					for count := 0; count < 120 && f.pupilStep(d.ID) == n; count++ {
						c.tick("")
					}
					if f.pupilStep(d.ID) != n+1 {
						c.fail(fmt.Sprintf("missed %v from %v via %v host %s", target, f.anchor(), f.groundRoute(target), f.hostAt(target).ID))
					}
				}
				c.visit(d.stepID(0))
				choose(fmt.Sprintf("%s5:%d", key, tool.Correct))
				c.visit(d.stepID(-2))
				save("report")
				choose(key + "6:0")
				c.visit(d.stepID(homecoming))
				if f.Progress.XP != xp || f.Gold != gold || f.Marks[pupilKey(d.ID)] != pupilRescued+j || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, k.Pupil.Finish) {
					c.fail("missing homecoming")
				}
				if c.wipes > 0 || c.downs > 0 {
					c.fail("defeat during opening")
				}
				t.Logf("%s %s %.1fs +%.1fs +%.1fm %d wins", d.ID, tool.Name, f.Elapsed, f.Elapsed-start, c.walked-walk, f.Progress.Wins)
				choose("homecoming:" + d.ID)
				save("home")
				f = reloadOrders(t, f)
				for _, id := range []string{cableRat, cableKnife, bellWest, bellEast} {
					i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
					if i < 0 {
						t.Fatal("missing patrol", id)
					}
					e := f.Foes[i]
					s := f.world.Patrols[i].Opener
					f.markOpeningCast(&e, s.Name, s.Windup, s.Radius, f.anchor())
					if f.preparedTool(id) != openingReadySlow+j || j == 0 && e.Duration != s.Windup+.65 || j == 1 && e.Radius != s.Radius*.75 {
						t.Fatal("missed earned aid for", id)
					}
				}
				if f.preparedTool("toll_lookout") != 0 || f.preparedTool(d.stepID(1)) != 0 {
					t.Fatal("unrelated benefit")
				}
				if toTern {
					f = c.f
					c.visit("camp")
					c.turn("story:visit:alden")
					pilotWatch(c)
					c.turn("story:leave")
					pilotLesson(c)
					pilotSupply(c)
					p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "pupil.json"), bonds: 1, prepared: true, continuous: true}
					p.collectNearby = true
					p.patrolQuests("letter")
					p.patrolQuests("watch")
					if os.Getenv("KITHLANDS_ACROSS_TERN") == "1" {
						pilotAcross(c, true, j == 1, func(label string) { save("trained-" + label) })
					}
					p.refit()
					p.route("market", "buy:potion", "buy:potion", "roads")
					pilotTernStart(c)
					save("trail")
					dest := c.f.place("toll_pier_ice_reed")
					c.input(fieldCommand{Go: true, point: dest.point})
					for count := 0; count < 450; count++ {
						if i, e := c.f.liveFoe(cableRat); e != nil && e.Remaining > 0 {
							s := c.f.world.Patrols[i].Opener
							if j == 0 && e.Duration != s.Windup+.65 || j == 1 && e.Radius != s.Radius*.75 {
								c.fail("unmodified net rush")
							}
							t.Logf("Net rush %s %.2fs %.2fm", tool.Name, e.Duration, e.Radius)
							save("rush")
							break
						}
						if c.f.foe(cableRat) == nil || count == 449 {
							c.fail("missed net rush")
						}
						c.tick("")
					}
					c.visit("toll_pier_ice_reed")
					if !c.f.cableClear() || c.wipes+c.downs != 0 {
						c.fail("failed cable")
					}
					if os.Getenv("KITHLANDS_ACROSS_TERN") == "1" {
						save("brake")
						if j == 1 && (c.v.Council == nil || !strings.Contains(c.v.Council.Clue, k.Pupil.Name)) {
							c.fail("no brake help")
						}
						startBrake := f.Elapsed
						replyPier(c, "toll_pier_ice_reed", ":winter_brake:0:0")
						startWindow := float64(f.Marks[ternDeadline] - f.brakeWindow())
						if startWindow < startBrake || startWindow > f.Elapsed+1 {
							c.fail(fmt.Sprintf("wrong deadline %.1f start %.1f expected %d s", startWindow, startBrake, f.brakeWindow()))
						}
						pierChoice(c, "toll_pier_ice_boat", ":winter_brake:1:0")
						pilotTernLamp(c, ternWest)
						pierChoice(c, ternWest, ":winter_light:1:0")
						pilotTernFinish(c, ternWest)
					}
					t.Logf("Tern %s %.1fs level%d low%d", tool.Name, c.f.Elapsed, c.v.Level, c.low)
				}
			})
		}
	}
}

func TestPupilCrossingOffRamp(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		for _, n := range []int{pupilSignal, pupilCross} {
			pt := f.pupilPoint(d, n)
			q, _ := f.mesh.project(pt)
			if pt.dist(q) > .05 || f.hostAt(pt).ID != "" || !f.mesh.clear(f.place(d.stepID(2)).point, pt) {
				t.Errorf("%s inaccessible mark %v beside %s", d.ID, pt, f.hostAt(pt).ID)
			}
		}
	}
	d := f.story("vara")
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	f.Chapters[d.ID] = homecoming
	host := d.stepID(homecoming)
	f.warp(f.place(host).point)
	f.advanceStory(host, false)
	legacy := f.conversation()
	if chapterReply(d.ID, legacy) != "reply:homecoming:"+d.ID || len(legacy.Replies) != 3 {
		t.Fatal("changed legacy ring choices")
	}
	f.questItem(kitKey(d.ID), openingReadyNarrow)
	f.reply("reply:keeper:0")
	if f.Marks[keeperVoice] != 1 {
		t.Fatal("lost ring choice")
	}
	chooseKit(t, f, "pupil:vara:begin")
	f = reloadOrders(t, f)
	f.advanceStory(host, false)
	if c := f.conversation(); c == nil || c.Errand != nil || len(c.Replies) != 2 {
		t.Fatal("missing return option", c)
	}
	f.reply("reply:pupil:vara:6:0")
	if f.pupilStep(d.ID) != pupilTeacher {
		t.Fatal("stale reward")
	}
	chooseKit(t, f, "pupil:vara:leave")
	if f.pupilStep(d.ID) != 0 || f.Marks[keeperVoice] != 1 || chapterReply(d.ID, f.conversation()) != "reply:homecoming:"+d.ID {
		t.Fatal("lost normal choice")
	}
	chooseKit(t, f, "homecoming:vara")
	if f.preparedTool(cableKnife) != 0 || !f.completedOrigin(d.ID) {
		t.Fatal("unearned copy")
	}
}
