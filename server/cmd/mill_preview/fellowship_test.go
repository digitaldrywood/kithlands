package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPausedGuideLocation(t *testing.T) {
	for _, mode := range []string{"resume", "claim"} {
		for _, d := range fresh(t).storyDefs {
			t.Run(mode+"/"+d.ID, func(t *testing.T) {
				f := contractParty(t, d.ID)
				if mode == "claim" {
					if !f.travelHome(d.ID) {
						t.Fatal("cannot visit homeland")
					}
				} else if !f.storyAction("story:" + d.ID) {
					t.Fatal("cannot start story")
				}
				path := d.Fellow.Paths[0]
				id := fellowID(d.ID, 0)
				at := f.place(fellowID(d.ID, path.Stops[0].At)).point
				r := &fellowshipRun{Guide: at}
				if mode == "claim" {
					r.Stage = len(path.Stops) - 1
					r.Pending = true
				}
				f.Fellows = map[string]*fellowshipRun{d.ID: r}
				if f.place(id).point != d.Fellow.home || !f.switchFellow("pause") {
					t.Fatal("active guide replaced the home objective")
				}
				f = reloadOrders(t, f)
				r = f.Fellows[d.ID]
				f.escort(.1)
				nearby := func(v fieldFrame) bool {
					return slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == id })
				}
				f.warp(d.Fellow.home)
				v := f.frame(false)
				if v.Fellow == nil || !v.Fellow.Paused || v.Fellow.Guide != at || f.place(id).point != at || nearby(v) || !f.remoteQuestAction("use:"+id) {
					t.Fatal("paused guide still uses home", at, d.Fellow.home, v.Fellow)
				}
				f.warp(at)
				if !nearby(f.frame(false)) || f.remoteQuestAction("use:"+id) {
					t.Fatal("missing local interaction")
				}
				v = pulse(f, fieldCommand{Action: "use:" + id})
				if v.Council == nil || len(v.Council.Replies) != 1 || v.Council.Replies[0].ID != "aid:"+mode+":"+d.ID || len(f.path) > 0 {
					t.Fatal("missing guide dialogue at pause position", v.Council)
				}
				gold := f.Gold
				f.fellowReply("reply:" + v.Council.Replies[0].ID)
				if r.Paused || r.Guide != at || f.place(id).point != d.Fellow.home {
					t.Fatal("reply moved guide or lost home objective", r.Guide)
				}
				if mode == "claim" {
					v = f.frame(false)
					if !v.Fellow.Returning || v.Fellow.Guide != at || f.Gold != gold+d.Fellow.Gold {
						t.Fatal("lost departure or reward", v.Fellow, f.Gold)
					}
				} else if !f.frame(false).Fellow.Active {
					t.Fatal("guide did not resume")
				}
			})
		}
	}
}

func TestGuideBenchClearance(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(d.ID+"/"+path.Label, func(t *testing.T) {
				f := fresh(t)
				f.storyAction("story:" + d.ID)
				for stage, stop := range path.Stops {
					if stop.Mode != "rush" {
						continue
					}
					at := f.place(fellowID(d.ID, path.Stops[stage-1].At)).point
					bench := at.add(point{Z: -1.18})
					f.warp(at)
					for _, start := range []point{at, bench, at.add(point{Z: -3}), at.add(point{Z: 3})} {
						if !f.mesh.clear(at, start) {
							continue
						}
						run := &fellowshipRun{Guide: start, Path: index, Stage: stage, Retry: true}
						f.Fellows = map[string]*fellowshipRun{d.ID: run}
						for i := range 60 {
							before := run.Guide
							f.escort(.05)
							if before.dist(run.Guide) > 4.85*.05+.00001 || !f.mesh.clear(before, run.Guide) || guideClearance(before, run.Guide, bench)+.00001 < min(before.dist(bench), 1.04) {
								t.Fatal("unsafe step", i, before, run.Guide, bench)
							}
						}
						if run.Guide.dist(bench) < 1.1 || run.Guide.dist(at) < 1.1 || run.Guide.dist(at) > 2.3 {
							t.Fatal("blocked workbench", start, run.Guide, at)
						}
						before := run.Guide
						f.escort(.1)
						if run.Guide != before {
							t.Fatal("guide did not settle")
						}
					}
				}
			})
		}
	}
}

func TestGuideDeadlines(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(d.ID+"/"+path.Label, func(t *testing.T) {
				f := fresh(t)
				f.storyAction("story:" + d.ID)
				for stage, stop := range path.Stops {
					if stop.Mode != "rush" {
						continue
					}
					run := &fellowshipRun{Path: index, Stage: stage - 1, Guide: d.Fellow.home}
					f.Fellows = map[string]*fellowshipRun{d.ID: run}
					v := f.frame(false)
					if v.Fellow.Station != stop.Station || v.Fellow.Pickup != fellowID(d.ID, path.Stops[stage-1].At) || !strings.Contains(v.Story.Description, stop.Action) || !strings.Contains(v.Fellow.Cue, "Timed run next") {
						t.Fatal("missing warning", v.Story)
					}
					run.Stage = stage
					run.Seconds = .1
					f.escort(.2)
					v = f.frame(false)
					if !run.Retry || v.Fellow.Station != stop.Station || v.Story.Objective != stop.Retry || !strings.Contains(v.Story.Description, stop.Action) || !strings.Contains(v.Message, stop.Miss) {
						t.Fatal("missing recovery", v.Story, v.Message)
					}
					origin := f.place(fellowID(d.ID, path.Stops[stage-1].At))
					f.warp(origin.point)
					f.visitFellow(origin)
					if run.Retry || run.Stage != stage || run.Seconds <= 0 || f.frame(false).Story.Objective != stop.Action {
						t.Fatal("did not restart", run)
					}
				}
			})
		}
	}
}

func TestGuideClockAfterLoading(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	d := f.story("alden")
	for i, stop := range d.Fellow.Paths[0].Stops {
		if stop.Mode != "rush" {
			continue
		}
		r := &fellowshipRun{Stage: i, Guide: d.Fellow.home, Seconds: .00001, Deadline: 15}
		f.Fellows = map[string]*fellowshipRun{d.ID: r}
		path := filepath.Join(t.TempDir(), "delivery.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		handler, err := testGame(t).fieldHandler(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		for index, url := range []string{"/step", "/step", "/step?list", "/step", "/step"} {
			body := "{}"
			if index == 0 {
				body = `{"init":true}`
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader(body)))
			if w.Code != 200 {
				t.Fatal(w.Code)
			}
			if url == "/step?list" {
				continue
			}
			var frame fieldFrame
			if err := json.Unmarshal(w.Body.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if index == 4 {
				if frame.Fellow == nil || frame.Fellow.Mode != "retry" {
					t.Fatal("delivery clock stayed paused", frame.Fellow)
				}
			} else if frame.Fellow == nil || frame.Fellow.TimeLeft != .00001 {
				t.Fatal("loading consumed the deadline", frame.Fellow)
			}
		}
		return
	}
	t.Fatal("missing delivery")
}

func TestGuideSignalWait(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	d := f.story("alden")
	path := d.Fellow.Paths[1]
	r := &fellowshipRun{Guide: d.Fellow.home, Path: 1, Gather: true}
	f.Fellows = map[string]*fellowshipRun{d.ID: r}
	site := f.place(fellowID(d.ID, path.Stops[0].At))
	f.warp(d.Fellow.home)
	if card := f.frame(false).Fellow; card.Window != 0 || !strings.Contains(card.Cue, "Walk to the ring") {
		t.Fatal("timing prompt before arrival", card)
	}
	f.warp(site.point)
	f.Foes = nil
	for _, cancel := range []bool{true, false} {
		if card := f.frame(false).Fellow; card.Window != 0 || !strings.Contains(card.Cue, "ring once") {
			t.Fatal("countdown before interacting", card)
		}
		v := pulse(f, fieldCommand{Action: "use:" + site.ID})
		if f.pending != site.ID || r.Stage != 0 || v.Fellow.Window <= 0 || !strings.Contains(v.Fellow.Cue, "Stay still") || !strings.Contains(v.Fellow.Cue, "Move to cancel") {
			t.Fatal("missing signal wait", f.pending, r.Stage, v.Fellow, v.Message, v.Combat)
		}
		if cancel {
			pulse(f, fieldCommand{DX: .2})
			for range 60 {
				pulse(f, fieldCommand{})
			}
			if f.pending != "" || r.Stage != 0 {
				t.Fatal("movement did not cancel the wait")
			}
		}
	}
	waitFor(t, f, func() bool { return r.Stage == 1 })
	v := f.frame(false)
	if f.pending != "" || v.Story.Objective != path.Stops[1].Action || !strings.Contains(v.Fellow.Cue, "Lead the way") {
		t.Fatal("signal did not advance once", f.pending, v.Story, v.Fellow)
	}
}

func TestGuideClocks(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	d := f.story("alden")
	path := d.Fellow.Paths[0]
	r := &fellowshipRun{Guide: d.Fellow.home}
	f.Fellows = map[string]*fellowshipRun{d.ID: r}
	seen := 0
	for i, stop := range path.Stops {
		r.Stage = i
		switch stop.Mode {
		case "rush":
			seen++
			f.warp(f.place(fellowID(d.ID, path.Stops[i-1].At)).point)
			f.startLeg(r, stop)
			budget := r.Seconds
			f.escort(1)
			f = reloadOrders(t, f)
			r = f.Fellows[d.ID]
			v := f.currentStoryCard()
			if r.Deadline != budget || r.Seconds != budget-1 || v.Objective != stop.Action {
				t.Fatal("lost delivery timer", r, v)
			}
			r.Deadline = 0
			f.escort(1)
			if card := f.frame(false).Fellow; card.TimeLeft != budget-2 || card.Window != budget-1 {
				t.Fatal("legacy timer gained time", card)
			}
			f.escort(budget)
			if card := f.frame(false).Fellow; card.Window != 0 || card.Mode != "retry" {
				t.Fatal("expired delivery still ticking", card)
			}
		case "pulse":
			seen++
			f.startLeg(r, stop)
			f.escort(guideSignalStart)
			if card := f.frame(false).Fellow; !card.Ready || card.Window != 0 || !strings.Contains(card.Cue, "Walk to the ring") {
				t.Fatal("distant signal", card)
			}
			f.warp(f.place(fellowID(d.ID, stop.At)).point)
			f.Foes[0].Chasing = true
			f.escort(1)
			f.Foes[0].Chasing = false
			f.escort(2)
			if card := f.frame(false).Fellow; !card.Ready || card.Window != 0 || card.TimeLeft != .5 || !strings.Contains(card.Cue, "Click the ring now") {
				t.Fatal("local signal", card)
			}
			f.escort(.5)
			if card := f.frame(false).Fellow; card.Ready || card.TimeLeft != guideSignalStart {
				t.Fatal("signal did not reset", card)
			}
		}
	}
	if seen != 2 {
		t.Fatal("expected a delivery and a signal")
	}
}

func TestGuideDeadlineKeepsPlayerOrders(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	d := f.story("alden")
	path := d.Fellow.Paths[0]
	for stage, stop := range path.Stops {
		if stop.Mode != "rush" {
			continue
		}
		run := &fellowshipRun{Stage: stage, Guide: d.Fellow.home, Seconds: .04}
		f.Fellows = map[string]*fellowshipRun{d.ID: run}
		origin := f.place(fellowID(d.ID, path.Stops[stage-1].At))
		delivery := f.place(fellowID(d.ID, stop.At))
		f.warp(origin.point)
		frame := pulse(f, fieldCommand{Go: true, point: delivery.point})
		if !run.Retry || len(frame.Path) == 0 || f.anchor() == origin.point || !strings.Contains(frame.Message, stop.Miss) {
			t.Errorf("missed deadline stopped walking: %v %v", frame.Path, frame.Message)
		}
		f.visitFellow(origin)
		run.Seconds = .04
		f.pending = "mint"
		f.escort(.1)
		if !run.Retry || f.pending != "mint" {
			t.Error("deadline cancelled unrelated gathering")
		}
		f.visitFellow(origin)
		run.Seconds = .04
		f.pending = delivery.ID
		f.escort(.1)
		if !run.Retry || f.pending != "" || len(f.path) != 0 || run.Stage != stage {
			t.Error("expired delivery still pending")
		}
		return
	}
	t.Fatal("missing timed delivery")
}

func TestGuideCombatHandoff(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	if !f.storyAction("story:" + d.ID) {
		t.Fatal(f.Progress.Message)
	}
	r := &fellowshipRun{Stage: 1, Guide: d.Fellow.home}
	f.Fellows = map[string]*fellowshipRun{d.ID: r}
	for _, action := range []string{"pause", "resume"} {
		f.Foes[0].Chasing = true
		before := *r
		if f.storyAction("story:"+action) || *r != before || f.Progress.Message != "Leave combat before you "+action+" this quest." {
			t.Fatal(action, r, f.Progress.Message)
		}
		f.Foes[0].Chasing = false
		if !f.storyAction("story:"+action) || r.Paused != (action == "pause") {
			t.Fatal(action, r, f.Progress.Message)
		}
	}
	r.Stage = len(d.Fellow.Paths[0].Stops) - 1
	r.Pending = true
	r.Paused = true
	if !f.storyAction("story:resume") || f.Progress.Message != "Return to "+d.Fellow.Name {
		t.Fatal("missing reward contact", f.Progress.Message)
	}
}

func TestGuideLegacyReceipt(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.Fellows = map[string]*fellowshipRun{d.ID: {Stage: len(d.Fellow.Paths[0].Stops)}}
	f.receipt("The Last Dry Boat", 8, 12, "Flax ×3", "")
	f.restorePayouts()
	if entry := f.PaidQuests[fellowID(d.ID, 0)]; entry != f.Recent[0] {
		t.Fatal("lost legacy guide reward", entry)
	}
}

func TestErrandGuideReturn(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			key := detourID(d.ID)
			f.questItem(key, 1)
			path := d.Fellow.Paths[0]
			f.Fellows = map[string]*fellowshipRun{d.ID: {Stage: 1, Guide: d.Fellow.home}}
			back := pulse(f, fieldCommand{Action: "story:errand:" + d.ID})
			if back.Guidance != key || !back.Fellow.Paused || back.Story.Name == d.Fellow.Title {
				t.Fatal("guide took over the errand", back.Guidance, back.Story.Name)
			}
			f = reloadOrders(t, f)
			site := f.place(fellowID(d.ID, 0))
			f.warp(site.point)
			f.visitFellow(site)
			card := f.fellowCard(d)
			if card == nil || len(card.Replies) != 1 || card.Question != path.Stops[0].Note || !strings.Contains(card.Clue, path.Label) {
				t.Fatal("guide lost the chosen path", card)
			}
			resume := "reply:" + card.Replies[0].ID
			f.fellowReply("reply:aid:" + d.ID + ":decline")
			f.fellowReply(resume)
			if !f.Fellows[d.ID].Paused {
				t.Fatal("dismissed dialogue resumed the guide")
			}
			f.visitFellow(site)
			f.fellowReply(resume)
			v := f.frame(false)
			if !v.Fellow.Active || v.Guidance != "@story" || v.Fellow.Reward != card.Reward || f.Fellows[d.ID].Stage != 1 {
				t.Fatal("guide restarted or lost focus", v.Fellow, v.Guidance)
			}
			if !f.switchFellow("pause") || f.frame(false).Guidance != key {
				t.Fatal("errand pin lost")
			}
			r := f.Fellows[d.ID]
			r.Stage, r.Pending, r.Retry = len(path.Stops)-1, true, false
			gold := f.Gold
			f.visitFellow(site)
			f.fellowReply(resume)
			if !r.Paused || !r.Pending || f.Gold != gold {
				t.Fatal("stale resume paid a reward")
			}
			for range 2 {
				f.fellowReply("reply:aid:claim:" + d.ID)
			}
			if f.Gold != gold+d.Fellow.Gold || f.fellowGift(d.ID) != path.Gift || f.frame(false).Guidance != key {
				t.Fatal("paused turn-in lost its reward or displaced the errand")
			}
		})
	}
}

func TestGuideFocus(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			key := detourID(d.ID)
			f.questItem(key, 1)
			f.journalAction("pin:" + key)
			f.journalAction("tracking:off")
			f.Fellows = map[string]*fellowshipRun{d.ID: {Paused: true, Guide: d.Fellow.home}}
			for _, step := range []int{fieldwork, sentinel} {
				f.Chapters[d.ID] = step
				if !f.storyAction("story:leave") || !f.storyAction("story:guide:"+d.ID) {
					t.Fatal("guide journey refused")
				}
				checkGuide := func() {
					t.Helper()
					v := f.frame(false)
					if v.Guidance != "@story" || !v.HideObjective || v.Story.ChoiceSite != "" || v.Story.ChoiceName != "" || v.Story.Instructor != "" || v.Story.Name != d.Fellow.Title || v.Story.ContractBonus != "" {
						t.Fatal("mixed objectives", v.Story, v.Guidance, v.HideObjective)
					}
				}
				checkGuide()
				file := filepath.Join(t.TempDir(), "focused.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				loaded, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				f = loaded
				checkGuide()
				paused := pulse(f, fieldCommand{Action: "story:pause"})
				if paused.Guidance != key || paused.Pinned != key || paused.Story.ChoiceSite != d.stepID(step-1) || paused.Story.ChoiceName == "" || f.Chapters[d.ID] != step {
					t.Fatal("lost chapter or pin", paused.Story, paused.Pinned, paused.Guidance)
				}
			}
			f.storyAction("story:resume")
			f.journalAction("pin:" + key)
			if v := f.frame(false); v.Guidance != key || v.HideObjective {
				t.Fatal("manual pin ignored")
			}
			f.journalAction("pin:auto")
			f.storyAction("story:pause")
			if f.frame(false).Pinned == key {
				t.Fatal("cleared pin returned")
			}
		})
	}
}

func TestFellowshipJournalReturn(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			action := "story:guide:" + d.ID
			if f.storyAction(action) {
				t.Fatal("started without an accepted route")
			}
			party := f.Lineup
			path := d.Fellow.Paths[0]
			f.Fellows = map[string]*fellowshipRun{d.ID: {Stage: len(path.Stops) - 1, Pending: true, Paused: true, Guide: d.Fellow.home}}
			file := filepath.Join(t.TempDir(), "resume.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			f, err := testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			var row *journalEntry
			for _, hero := range f.frame(false).Roster {
				if hero.ID == d.ID {
					row = hero.PendingGuide
				}
			}
			if row == nil || !row.Ready || row.Action != "story:visit:"+d.ID+":"+row.ID || row.ID != fellowID(d.ID, 0) {
				t.Fatal(row)
			}
			f.warp(f.place("market").point)
			if f.storyAction(action) || !f.Fellows[d.ID].Paused {
				t.Fatal("resumed away from camp")
			}
			f.warp(f.rules.Spawn)
			v := pulse(f, fieldCommand{Action: action})
			if v.Fellow == nil || !v.Fellow.Active || !v.Fellow.Ready || f.pendingGuide(d.ID) != nil || !f.completedOrigin(d.ID) {
				t.Fatal("lost turn-in", v.Fellow)
			}
			if row.Reward != v.Fellow.Reward {
				t.Fatal("guide reward changed on return", row.Reward, v.Fellow.Reward)
			}
			f.warp(d.Fellow.home)
			f.visitFellow(f.place(row.ID))
			gold := f.Gold
			f.fellowReply("reply:aid:claim:" + d.ID)
			f.fellowReply("reply:aid:claim:" + d.ID)
			if !f.storyAction("story:leave") || f.Lineup != party || f.Gold != gold+d.Fellow.Gold || f.pendingGuide(d.ID) != nil || f.storyAction(action) {
				t.Fatal("invalid return", f.Gold, gold, f.Lineup)
			}
		})
	}
}

func TestFellowshipOptIn(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			guide := f.place(fellowID(d.ID, 0))
			if d.Fellow.home != guide.point {
				t.Fatal("guide home differs from station", d.Fellow.home, guide.point)
			}
			pulse(f, fieldCommand{Go: true, point: guide.point})
			waitFor(t, f, func() bool { return len(f.path) == 0 })
			if !f.near(guide) || f.anchor().dist(guide.point) < 1.2 {
				t.Fatalf("walk stopped %.2f m from guide", f.anchor().dist(guide.point))
			}
			reply := fieldCommand{Action: "reply:aid:" + d.ID + ":0"}
			checkClosed := func() {
				t.Helper()
				v := pulse(f, reply)
				if f.Fellows[d.ID] != nil || v.Council != nil {
					t.Fatal("guide accepted an answer without a current conversation")
				}
			}
			checkClosed()
			talk := func() {
				t.Helper()
				v := pulse(f, fieldCommand{Action: "use:" + guide.ID})
				if v.Council == nil || len(v.Council.Replies) != len(d.Fellow.Paths) {
					t.Fatal("missing guide choices after interaction")
				}
			}
			talk()
			pulse(f, fieldCommand{Action: "reply:aid:" + d.ID + ":decline"})
			checkClosed()
			talk()
			pulse(f, fieldCommand{DX: .1})
			if !f.near(guide) {
				t.Fatal("step left conversation range")
			}
			checkClosed()
			talk()
			pulse(f, reply)
			if run := f.Fellows[d.ID]; run == nil || run.Path != 0 {
				t.Fatal("explicit reply did not start the journey")
			}
		})
	}
}

func TestFellowshipCorner(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	site := f.place(fellowID("alden", 1))
	at := site.point
	f.mesh = makeMesh([]fieldRect{{at, 14, 14}}, []fieldRect{{at.add(point{-2.25, 0}), 4, 4}})
	r := &fellowshipRun{Guide: at.add(point{-.7, 2.25})}
	f.Fellows = map[string]*fellowshipRun{"alden": r}
	f.warp(at.add(point{0, 5}))
	start := r.Guide
	r.Guide = f.anchor().add(point{0, -1})
	f.useSite(site.ID)
	waiting := r.Guide
	f.escort(.05)
	if f.pending != site.ID || r.Guide != waiting {
		t.Fatal("guide ran ahead to distant station", r.Guide)
	}
	f.pending, f.path = "", nil
	f.warp(at.add(point{0, 1.55}))
	r.Guide = start
	if f.mesh.clear(start, f.anchor()) || start.dist(f.anchor()) >= 1.24 || !f.near(site) {
		t.Fatal("invalid corner")
	}
	step := func() {
		t.Helper()
		before := r.Guide
		f.escort(.05)
		if before.dist(r.Guide) > .157001 || !f.mesh.clear(before, r.Guide) {
			t.Fatal("guide cut corner", before, r.Guide)
		}
	}
	for range 30 {
		step()
	}
	if !f.mesh.clear(r.Guide, f.anchor()) || r.Guide == start {
		t.Fatal("guide stopped behind corner", r.Guide)
	}
	r.Guide = at.add(point{-.4, 2.35})
	if !f.mesh.clear(r.Guide, f.anchor()) || f.mesh.clear(r.Guide, at) {
		t.Fatal("expected sight of player only")
	}
	f.visitFellow(site)
	if f.pending != site.ID {
		t.Fatal("expected guide to be out of sight of station", r.Guide)
	}
	for range 30 {
		step()
		if f.mesh.clear(r.Guide, at) {
			break
		}
	}
	f.interact()
	if r.Stage != 1 {
		t.Fatal("lead did not finish", r.Guide, f.Progress.Message)
	}
}

func TestFellowshipWalkHome(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:brin")
	site := f.place(fellowID("brin", 0))
	home := site.point
	f.mesh = makeMesh([]fieldRect{{home, 16, 16}}, []fieldRect{{home.add(point{-2, 0}), 2, 4}})
	f.warp(home.add(point{1.5, 0}))
	start := home.add(point{-4, 0})
	r := &fellowshipRun{Path: 1, Stage: len(f.story("brin").Fellow.Paths[1].Stops) - 1, Guide: start, Seconds: .1}
	f.Fellows = map[string]*fellowshipRun{"brin": r}
	f.visitFellow(site)
	if !r.Pending || r.Guide != start || f.fellowCard(f.story("brin")) == nil {
		t.Fatal("parcel turn-in moved guide or delayed reward", r)
	}
	for range 100 {
		before := r.Guide
		f.escort(.05)
		if before.dist(r.Guide) > .242501 || !f.mesh.clear(before, r.Guide) {
			t.Fatal("guide crossed wall", before, r.Guide)
		}
	}
	if r.Guide != home || !r.Pending || r.Retry || r.Seconds != 0 {
		t.Fatal("lost pending reward or missed home", r)
	}
}

func TestFellowshipPersonalSpace(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:brin")
	v := f.story("brin").Fellow
	home := v.home
	for _, tc := range []struct {
		name   string
		player point
		wall   bool
		wait   bool
	}{
		{"occupied", point{}, false, true},
		{"beside", point{-.5, .45}, false, true},
		{"crossing", point{-1.65, 0}, false, false},
		{"one side", point{-1.65, 0}, true, false},
	} {
		for _, dt := range []float64{.05, .1, maxFieldStep} {
			t.Run(fmt.Sprintf("%s/%.2f", tc.name, dt), func(t *testing.T) {
				var walls []fieldRect
				if tc.wall {
					walls = append(walls, fieldRect{home.add(point{-1.65, 1.3}), 2, 1.6})
				}
				f.mesh = makeMesh([]fieldRect{{home, 16, 16}}, walls)
				f.warp(home.add(tc.player))
				r := &fellowshipRun{Guide: home.add(point{-6, 0}), Stage: len(v.Paths[0].Stops)}
				f.Fellows = map[string]*fellowshipRun{"brin": r}
				for i := 0; i < 100; i++ {
					before := r.Guide
					f.dirty = false
					f.escort(dt)
					if before.dist(r.Guide) > 4.85*dt+.00001 || !f.mesh.clear(before, r.Guide) {
						t.Fatal("invalid return step", before, r.Guide)
					}
					for j := 0; j <= 20; j++ {
						p := before.add(r.Guide.sub(before).mul(float64(j) / 20))
						if p.dist(f.anchor()) < 1.04 {
							t.Fatal("guide crossed player", p.dist(f.anchor()))
						}
					}
				}
				if f.dirty || (r.Guide != home) != tc.wait || r.Guide.dist(home) > 2 {
					t.Fatal("guide did not settle", r.Guide, home)
				}
				f.warp(home.add(point{3, 0}))
				for range 20 {
					f.escort(dt)
				}
				if r.Guide != home {
					t.Fatal("guide did not resume", r.Guide)
				}
			})
		}
	}
}

func TestFellowshipClaimDuringReturn(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:brin")
	site := f.place(fellowID("brin", 0))
	v := f.story("brin").Fellow
	path := v.Paths[1]
	stage := len(path.Stops) - 1
	start := f.place(fellowID("brin", path.Stops[stage-1].At)).point
	f.warp(site.add(point{0, 1.65}))
	r := &fellowshipRun{Path: 1, Stage: stage, Guide: start, Seconds: .1}
	f.Fellows = map[string]*fellowshipRun{"brin": r}
	f.visitFellow(site)
	if !r.Pending || !f.switchFellow("pause") {
		t.Fatal("could not pause pending reward")
	}
	f.escort(.05)
	if r.Guide != start || !f.switchFellow("resume") {
		t.Fatal("paused guide moved")
	}
	f.visitFellow(site)
	gold := f.Gold
	f.fellowReply("reply:aid:claim:brin")
	check := func(at point, returning bool) {
		t.Helper()
		card := f.frame(false).Fellow
		if card == nil || card.Active || card.Result != path.Outcome || card.Returning != returning || card.Guide != at || f.Gold != gold+v.Gold {
			t.Fatal("incorrect guide position or reward", card, at, f.Gold)
		}
	}
	check(start, true)
	f.escort(.05)
	saved := r.Guide
	if saved == start || saved == site.point || !f.mesh.clear(start, saved) {
		t.Fatal("missing first step home", start, saved)
	}
	check(saved, true)
	file := filepath.Join(t.TempDir(), "return.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	f = loaded
	r = f.Fellows["brin"]
	check(saved, true)
	if dir := os.Getenv("KITHLANDS_RETURN_FIXTURE"); dir != "" {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := f.save(filepath.Join(dir, "return.json")); err != nil {
			t.Fatal(err)
		}
		visitor := f.anchor()
		f.warp(site.point)
		if err := f.save(filepath.Join(dir, "occupied.json")); err != nil {
			t.Fatal(err)
		}
		f.warp(visitor)
	}
	f.fellowReply("reply:aid:claim:brin")
	for range 400 {
		before := r.Guide
		f.escort(.05)
		if before.dist(r.Guide) > .242501 || !f.mesh.clear(before, r.Guide) {
			t.Fatal("invalid return step", before, r.Guide)
		}
		if r.Guide == site.point {
			break
		}
	}
	check(site.point, false)
	f.dirty = false
	f.escort(.05)
	if f.dirty {
		t.Fatal("settled guide dirtied save")
	}
}

// Walk every fork from the real solo spawn with no grants, teleportation
// or immunity. A rushed delivery must also be recoverable after a reload.
func TestFellowshipRoutes(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(fmt.Sprintf("%s/%d", d.ID, index), func(t *testing.T) {
				c := campaign{t: t, f: fresh(t), low: 100}
				c.turn("story:" + d.ID)
				if c.v.Fellow == nil || c.v.Fellow.Active {
					t.Fatal("unexpected mission")
				}
				guideID := fellowID(d.ID, 0)
				offer := func(v fieldFrame) journalEntry {
					t.Helper()
					for _, row := range v.Quests {
						if row.ID == guideID {
							return row
						}
					}
					return journalEntry{}
				}
				row := offer(c.v)
				if !row.Offer || row.Level != d.Fellow.Level || row.Action != "use:"+guideID || !strings.Contains(row.Description, c.f.material(path.Gift).Name) {
					c.fail("missing guide offer")
				}
				homePin := c.f.Pinned
				here := c.f.anchor()
				c.tick("pin:" + guideID)
				if !strings.Contains(c.v.Message, d.Fellow.Name) || c.v.Pinned != guideID || c.f.Pinned != homePin || c.f.anchor() != here || len(c.f.path) != 0 || c.f.Fellows[d.ID] != nil {
					c.fail("guide tracking changed journey")
				}
				c.tick("pin:" + detourID(d.ID))
				if c.v.Pinned != detourID(d.ID) {
					c.fail("errand did not replace guide pin")
				}
				c.tick("pin:" + guideID)
				c.tick("pin:auto")
				if c.v.Pinned != homePin {
					c.fail("unpin lost Vale objective")
				}
				c.tick("pin:" + guideID)
				interact := func(action string) {
					site := c.f.place(strings.TrimPrefix(action, "use:"))
					if site.Kind != "aid" || c.f.remoteQuestAction(action) == c.f.near(site) {
						c.fail("unexpected fellowship interaction range for " + action)
					}
					if !c.f.near(site) {
						c.input(fieldCommand{Go: true, point: site.point})
						return
					}
					c.turn(action)
				}
				visitGuide := func() {
					for range 150 {
						if c.v.Council != nil {
							return
						}
						switch {
						case c.v.Combat:
							c.fight()
						case len(c.f.path) > 0 || c.v.Remaining > 0:
							c.turn("")
						default:
							interact("use:" + c.v.Fellow.Visit)
						}
					}
					c.fail("could not reach fellowship guide")
				}
				visitGuide()
				if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
					c.fail("missing conversation")
				}
				quantity := d.Fellow.Quantity + path.Extra
				if !strings.Contains(c.v.Council.Replies[index].Preview, path.Stops[0].Action) || !strings.HasSuffix(c.v.Council.Replies[index].Label, fmt.Sprintf("×%d", quantity)) {
					c.fail("guide preview does not match the first stop")
				}
				reply := "reply:" + c.v.Council.Replies[index].ID
				c.turn(reply)
				if c.v.Fellow == nil || !c.v.Fellow.Active || offer(c.v).ID != "" || c.v.Pinned != homePin {
					c.fail("guide did not join")
				}
				c.turn("story:pause")
				paused := offer(c.v)
				if paused.Action != "story:resume" || paused.Reward != c.v.Fellow.Reward || paused.Offer || paused.Done || !strings.Contains(paused.Reward, c.f.material(path.Gift).Name) {
					c.fail("paused journey missing from journal")
				}
				if !c.v.Fellow.Paused || strings.HasPrefix(c.v.Story.Action, "use:aid_") {
					c.fail("lost campaign")
				}
				c.tick("pin:" + detourID(d.ID))
				c.turn(paused.Action)
				if c.v.Pinned != homePin || offer(c.v).ID != "" || c.v.Fellow.Paused {
					c.fail("resumed journey still hidden")
				}
				start := c.f.count(path.Gift)
				file := filepath.Join(t.TempDir(), "checkpoint.json")
				reload := func() {
					if err := c.f.save(file); err != nil {
						t.Fatal(err)
					}
					b, err := testGame(t).newField(fieldShared, file)
					if err != nil {
						t.Fatal(err)
					}
					if *c.f.Fellows[d.ID] != *b.Fellows[d.ID] {
						c.fail("reload changed checkpoint")
					}
					c.f = b
					c.tick("")
				}
				var gold, xp int
				checkpoint := false
				for range 390 {
					if c.v.Fellow == nil {
						c.fail("left the homeland")
					}
					if c.v.Fellow.Mode == "claim" || c.v.Fellow.Result != "" {
						break
					}
					gold, xp = c.f.Gold, c.f.Progress.XP
					if c.v.Combat {
						c.fight()
						continue
					}
					if !checkpoint && c.v.Fellow.Mode == "rush" {
						checkpoint = true
						if d.ID == "brin" {
							c.turn("story:leave")
							c.turn("story:rook")
							c.turn("story:leave")
							reload()
							c.turn("story:brin")
							if c.v.Fellow == nil || c.v.Fellow.Mode != "retry" || c.v.Story.Action != "use:"+fellowID(d.ID, path.Stops[c.f.Fellows[d.ID].Stage-1].At) {
								c.fail("leaving a story bypassed the timed delivery")
							}
						}
						if d.ID == "mira" && index == 0 {
							c.turn("story:pause")
							reload()
							if pending := offer(c.v); pending.Action != "story:resume" || !strings.Contains(pending.Description, path.Stops[c.f.Fellows[d.ID].Stage].Action) || pending.Objective != path.Stops[c.f.Fellows[d.ID].Stage].Retry {
								c.fail("lost parcel recovery instructions after reload")
							}
							c.turn(offer(c.v).Action)
							if c.v.Fellow.Mode != "retry" {
								c.fail("paused parcel retained")
							}
						}
						if d.ID == "alden" && index == 1 {
							for range 60 {
								if c.v.Fellow.Mode == "retry" {
									break
								}
								c.turn("")
							}
							if c.v.Fellow.Mode != "retry" {
								c.fail("no retry")
							}
						}
						reload()
					}
					if len(c.f.path) > 0 || c.f.pending != "" || c.v.Remaining > 0 {
						c.turn("")
						continue
					}
					if !strings.HasPrefix(c.v.Story.Action, "use:aid_") {
						c.fail("wrong objective")
					}
					interact(c.v.Story.Action)
				}
				if !checkpoint || c.v.Fellow.Mode != "claim" {
					c.fail("missing fellowship turn-in")
				}
				checkConclusion := func(text string) {
					t.Helper()
					if !strings.Contains(text, path.Stops[len(path.Stops)-1].Note) || !strings.Contains(text, path.Outcome) {
						t.Fatalf("missing guide ending in %q", text)
					}
				}
				checkPending := func() {
					checkConclusion(c.v.Story.Description)
					if c.v.Council != nil {
						checkConclusion(c.v.Council.Clue)
					}
					t.Helper()
					if c.v.Fellow == nil || c.v.Fellow.Mode != "claim" || c.v.Fellow.Result != "" || c.f.fellowGift(d.ID) != "" || c.f.count(path.Gift) != start || c.f.Gold != gold || c.f.Progress.XP != xp {
						c.fail("lost turn-in or paid before confirmation")
					}
				}
				checkPending()
				c.tick("story:pause")
				reload()
				unpaid := offer(c.v)
				if unpaid.Action != "story:resume" || unpaid.Objective != "Return to "+d.Fellow.Name || unpaid.Progress != fmt.Sprintf("%d / %d", len(path.Stops), len(path.Stops)) {
					c.fail("paused turn-in missing from journal")
				}
				c.tick(unpaid.Action)
				checkPending()
				claim := "aid:claim:" + d.ID
				c.turn("reply:" + claim)
				checkPending()
				guide := c.f.place(c.v.Fellow.Visit)
				previous := c.f.place(fellowID(d.ID, path.Stops[len(path.Stops)-2].At))
				c.input(fieldCommand{Go: true, point: previous.point})
				for range 15 {
					if !c.f.near(guide) {
						break
					}
					c.tick("")
				}
				if c.f.near(guide) {
					c.fail("still in conversation range")
				}
				c.turn("reply:" + claim)
				checkPending()
				c.input(fieldCommand{Go: true, point: guide.point})
				visitGuide()
				card := c.v.Council
				rewardXP := c.f.questXP(d.Fellow.Level, d.Fellow.XP)
				if d.Fellow.XP != 8 {
					c.fail("unexpected base fellowship XP")
				}
				if card == nil || card.Errand == nil || card.Errand.Status != "ready" || len(card.Replies) != 1 || card.Replies[0].ID != claim {
					c.fail("missing ready fellowship conversation")
				}
				if card.Errand.Gold != 12 || card.Errand.XP != rewardXP || card.Errand.Quantity != quantity || card.Errand.Item != c.f.material(path.Gift).Name {
					c.fail("wrong fellowship reward preview")
				}
				checkPending()
				c.turn("reply:aid:" + d.ID + ":decline")
				if c.v.Council != nil {
					c.fail("guide claim stayed open after dismissal")
				}
				c.turn("reply:" + claim)
				checkPending()
				visitGuide()
				c.turn("reply:" + claim)
				checkPaid := func() {
					checkConclusion(offer(c.v).Description)
					if c.v.Fellow == nil || c.v.Fellow.Result != path.Outcome || c.f.fellowGift(d.ID) != path.Gift || c.f.count(path.Gift) != start+quantity || c.f.Gold != gold+12 || c.f.Progress.XP != xp+rewardXP || c.f.Chapters[d.ID] != 0 {
						c.fail("wrong fellowship outcome, payment or chapter")
					}
				}
				checkPaid()
				c.turn("reply:" + claim)
				checkPaid()
				reload()
				c.turn(reply)
				c.turn("reply:" + claim)
				checkPaid()
				key := fellowID(d.ID, 0)
				want := questPayout{Name: d.Fellow.Title, XP: rewardXP, Gold: 12, Loot: fmt.Sprintf("%s ×%d", card.Errand.Item, quantity)}
				if earned := offer(c.v); c.f.PaidQuests[key] != want || !earned.Done || earned.Reward != want.summary() {
					c.fail("missing fellowship payout")
				}
				delete(c.f.PaidQuests, key)
				reload()
				if c.f.PaidQuests[key] != want {
					c.fail("lost recent payment from an older save")
				}
				c.f.Recent = nil
				reload()
				visitGuide()
				if !c.v.Council.Solved || c.v.Council.Reward != want.summary() || !strings.Contains(c.v.Council.Response, card.Errand.Item) {
					c.fail("missing permanent receipt or contract supply")
				}
				checkConclusion(c.v.Council.Response)
				checkPaid()
				delete(c.f.PaidQuests, key)
				reload()
				visitGuide()
				if c.v.Council.Reward != "" || !strings.Contains(c.v.Council.Response, card.Errand.Item) {
					c.fail("unknown historic payment or missing supply")
				}
				checkPaid()
				c.turn("story:leave")
				if c.v.Fellow != nil || c.f.fellowGift(d.ID) != path.Gift {
					c.fail("lost consequence")
				}
				for _, contract := range c.v.Contracts {
					if contract.ID == d.ID && !strings.Contains(contract.Reward, c.f.material(path.Gift).Name) {
						c.fail("missing contract supply")
					}
				}
				t.Logf("%s / %.1fs / %.1fm / %d encounters / %d actions", path.Label, c.f.Elapsed, c.walked, c.encounters, c.actions)
			})
		}
	}
}

func guideSupplyStage(t *testing.T, d storyDef) (*fellowshipRun, fellowStop) {
	t.Helper()
	for index, path := range d.Fellow.Paths {
		for stage, stop := range path.Stops {
			if len(stop.Sources) == 2 {
				return &fellowshipRun{Path: index, Stage: stage, Gather: true, Guide: d.Fellow.home}, stop
			}
		}
	}
	t.Fatal("missing supply stage")
	return nil, fellowStop{}
}

func TestGuideSupplyFocus(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			home := f.frame(false).Quests[0].ID
			f.journalAction("pin:" + home)
			pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
			r, stop := guideSupplyStage(t, d)
			f.Fellows = map[string]*fellowshipRun{d.ID: r}
			hunt := rarePrefix + d.ID
			level := f.economy.Hunts.bySite[hunt].baseLevel
			f.Hunting = map[string]int{hunt: level}
			start := f.anchor()
			for i, action := range []string{"track:town:" + d.ID + ":" + d.Project.Tasks[0].At, "pin:" + hunt} {
				want := []string{"@work", hunt}[i]
				if v := pulse(f, fieldCommand{Action: action}); v.Guidance != want {
					t.Fatal(action, v.Guidance)
				}
				if v := pulse(f, fieldCommand{Action: "guide:track:invalid"}); v.Guidance != want {
					t.Fatal("invalid source changed active task", v.Guidance)
				}
				source := fellowID(d.ID, stop.Sources[1-i].At)
				v := pulse(f, fieldCommand{Action: "guide:track:" + source})
				if v.Guidance != "@story" || v.Story.Action != "use:"+source || v.HideObjective || f.Pinned != home {
					t.Errorf("after %s tracking %s got %s %s pin %s", action, source, v.Guidance, v.Story.Action, f.Pinned)
				}
				if f.anchor() != start || len(f.path) != 0 || f.gathering != "" || r.Collected != 0 || f.Hunting[hunt] != level {
					t.Fatal("changed travel, collection or hunt progress")
				}
			}
			f = reloadOrders(t, f)
			if v := f.frame(false); v.Guidance != "@story" || v.Story.Action != "use:"+fellowID(d.ID, stop.Sources[0].At) || f.Pinned != home {
				t.Fatal("lost supply directions on reload", v.Guidance, v.Story.Action, f.Pinned)
			}
		})
	}
}

func TestGuideSupplies(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			for stage, work := range path.Stops {
				if len(work.Sources) == 0 {
					continue
				}
				t.Run(d.ID, func(t *testing.T) {
					f := fresh(t)
					f.storyAction("story:" + d.ID)
					r := &fellowshipRun{Path: index, Stage: stage, Guide: f.place(fellowID(d.ID, 0)).point}
					f.Fellows = map[string]*fellowshipRun{d.ID: r}
					station := f.place(fellowID(d.ID, work.At))
					if _, ok := f.fellowOption(station); !ok || r.quantity(d.Fellow) != 3 {
						t.Fatal("legacy route changed")
					}
					r.Gather = true
					alternate := fellowID(d.ID, work.Sources[1].At)
					here := f.anchor()
					pulse(f, fieldCommand{Action: "guide:track:" + alternate})
					pulse(f, fieldCommand{Action: "guide:track:" + station.ID})
					if f.frame(false).Story.Action != "use:"+alternate || f.anchor() != here || len(f.path) != 0 || f.gathering != "" || r.Collected != 0 {
						t.Fatal("supply tracking started work or accepted an unrelated site")
					}
					preference := filepath.Join(t.TempDir(), "preference.json")
					if err := f.save(preference); err != nil {
						t.Fatal(err)
					}
					resumed, err := testGame(t).newField(fieldShared, preference)
					if err != nil || resumed.frame(false).Story.Action != "use:"+alternate {
						t.Fatal("lost supply preference", err)
					}
					f = resumed
					r = f.Fellows[d.ID]
					for n, pos := range []int{1, 0} {
						if _, ok := f.fellowOption(station); ok {
							t.Fatal("station accepted incomplete supplies")
						}
						source := work.Sources[pos]
						site := f.place(fellowID(d.ID, source.At))
						f.warp(site.point)
						c := campaign{t: t, f: f, low: 100}
						c.turn("")
						for i := 0; i < 100 && c.v.Combat; i++ {
							c.fight()
						}
						if c.v.Combat || f.soloID() != d.ID {
							c.fail("cannot recover supplies")
						}
						f.warp(site.point)
						use := fieldCommand{Action: "use:" + site.ID}
						pulse(f, use)
						if f.gathering != site.ID {
							t.Fatal("source did not start a channel", site.ID, f.Progress.Message, f.inBattle(), f.anchor())
						}
						pulse(f, fieldCommand{DX: 1})
						if f.gathering != "" || len(f.frame(false).Fellow.Sources) != 2-n {
							t.Fatal("movement granted credit")
						}
						pulse(f, use)
						waitFor(t, f, func() bool { return f.gathering == "" })
						if _, ok := f.fellowOption(site); ok || r.Stage != stage || len(f.frame(false).Fellow.Sources) != 1-n {
							t.Fatal("source counted twice or skipped work", site.ID, f.Progress.Message, f.inBattle(), r.Collected)
						}
						if !f.switchFellow("pause") {
							t.Fatal("cannot pause collection")
						}
						save := filepath.Join(t.TempDir(), "supplies.json")
						if err := f.save(save); err != nil {
							t.Fatal(err)
						}
						g, err := testGame(t).newField(fieldShared, save)
						if err != nil {
							t.Fatal(err)
						}
						f = g
						r = f.Fellows[d.ID]
						if !f.switchFellow("resume") || len(f.frame(false).Fellow.Sources) != 1-n {
							t.Fatal("lost materials on resume")
						}
					}
					if _, ok := f.fellowOption(station); !ok || r.quantity(d.Fellow) != 5 {
						t.Fatal("missing assembly step or bonus")
					}
				})
			}
		}
	}
}

func TestGuideTrackingFromJournal(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			f.Fellows = map[string]*fellowshipRun{d.ID: {Guide: d.Fellow.home}}
			f.journalAction("pin:" + detourID(d.ID))
			if f.frame(false).Guidance != detourID(d.ID) {
				t.Fatal("missing local pin")
			}
			at := f.anchor()
			v := pulse(f, fieldCommand{Action: "pin:story:" + d.ID})
			if v.Guidance != "@story" || !v.Fellow.Active || v.Story.Name != d.Fellow.Title || len(f.path) != 0 || f.anchor() != at {
				t.Fatal("tracking did not focus the active guide in place")
			}
			if !f.storyAction("story:pause") || f.frame(false).Guidance != detourID(d.ID) {
				t.Fatal("pausing the guide lost the local pin")
			}
		})
	}
}

func TestGuidePinResume(t *testing.T) {
	f := fresh(t)
	home := f.frame(false).Quests[0].ID
	f.journalAction("pin:" + home)
	f.storyAction("story:alden")
	guide := fellowID("alden", 0)
	f.journalAction("pin:" + guide)
	save := filepath.Join(t.TempDir(), "guide.json")
	if err := f.save(save); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, save)
	if err != nil {
		t.Fatal(err)
	}
	v := g.story("alden").Fellow
	if title, objective := g.resumeNote(); title != v.Title || objective != "Talk to "+v.Name || g.frame(false).Pinned != guide || g.Fellows["alden"] != nil {
		t.Fatal("guide pin did not resume as an offer", title, objective)
	}
	g.storyAction("story:leave")
	if g.frame(false).Pinned != home {
		t.Fatal("guide pin displaced Vale quest")
	}
	g.journalAction("pin:" + guide)
	if g.frame(false).Pinned != home {
		t.Fatal("guide pinned outside homeland")
	}
}

func TestFellowshipContractSupply(t *testing.T) {
	const id = "alden"
	f := contractParty(t, id)
	d := f.story(id)
	for i, path := range d.Fellow.Paths {
		f.Fellows = map[string]*fellowshipRun{id: {Path: i, Stage: len(path.Stops)}}
		before := f.count(path.Gift)
		other := d.Fellow.Paths[1-i].Gift
		reserve := f.count(other)
		f.contractAction(id)
		if f.Contract == nil {
			t.Fatal("missing contract")
		}
		f.leaveContract(false)
		if f.count(path.Gift) != before {
			t.Fatal("abandon paid supplies")
		}
		f.contractAction(id)
		f.leaveContract(true)
		if f.count(path.Gift) != before+1 || f.count(other) != reserve {
			t.Fatal("contract paid wrong branch")
		}
	}
}

func TestFellowshipSaveValidation(t *testing.T) {
	f := fresh(t)
	if err := f.validateFellows(&f.expedition); err != nil {
		t.Fatal("legacy save rejected", err)
	}
	for _, run := range []*fellowshipRun{nil, {Stage: -1}, {Path: 2}, {Stage: 99}, {Guide: f.rules.Spawn}} {
		f.Fellows = map[string]*fellowshipRun{"mira": run}
		if f.validateFellows(&f.expedition) == nil {
			t.Fatal("invalid checkpoint accepted", run)
		}
	}
}

func TestLegacyPierEscort(t *testing.T) {
	f := contractParty(t, "fenn")
	if !f.storyAction("story:fenn") {
		t.Fatal("cannot enter Glasshouse Hollow")
	}
	for _, old := range []point{{-832, 2}, {-841, 3.5}} {
		next, _ := f.mesh.project(old)
		if next == old {
			t.Fatal("pier overlaps the old wall", old)
		}
		f.Fellows = map[string]*fellowshipRun{"fenn": {Guide: old, Stage: 1}}
		f.Members[f.Leader] = old
		f = reloadOrders(t, f)
		if r := f.Fellows["fenn"]; r == nil || r.Stage != 1 || r.Guide != next || f.anchor() != next {
			t.Fatal("lost player or escort at the old pier", old, next, r, f.anchor())
		}
		f = reloadOrders(t, f)
		if f.Fellows["fenn"].Guide != next {
			t.Fatal("escort moved twice")
		}
	}
	f.Fellows["fenn"].Guide = point{-832, -2}
	if f.validateFellows(&f.expedition) == nil {
		t.Fatal("accepted a location outside the former pier")
	}
}
