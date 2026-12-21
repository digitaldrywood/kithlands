package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func checkTrialPrompt(t *testing.T, v fieldFrame, site, label, preview string) {
	t.Helper()
	for _, p := range v.Nearby {
		if p.ID == site && p.Trial && p.Label == label && p.Preview == preview {
			return
		}
	}
	t.Fatalf("missing %s for %s: %+v", label, site, v.Nearby)
}

func TestTrialStatus(t *testing.T) {
	for _, test := range []struct{ kind, start, goal, board, want string }{
		{"gears", "3123", "0000", "0223", "1/4 aligned"},
		{"lamps", "", "000000000", "101010101", "4/9 out"},
		{"lamps", "", "111111111", "101010101", "5/9 lit"},
		{"pour", "", "440", "800", "1/3 at the mark"},
		{"signal", "", "421", "42", "2/3 caught"},
		{"trail", "@...#", "", "++@.#", "3/4 tiles visited"},
		{"push", "", "10", "@.*..", "Load to target · 2 west, 2 south"},
	} {
		d := trialDef{Kind: test.kind, Start: test.start, Goal: test.goal}
		if got := d.status(test.board); got != test.want {
			t.Errorf("%s got %q, want %q", test.kind, got, test.want)
		}
	}
}

func TestWorldGearBoard(t *testing.T) {
	for _, land := range fresh(t).storyDefs {
		t.Run(land.ID, func(t *testing.T) {
			f := fresh(t)
			v := pulse(f, fieldCommand{Action: "story:" + land.ID})
			step := 0
			var gears trialDef
			for i, q := range land.Trials {
				if q.Kind == "gears" {
					step, gears = 2*i+2, q
					break
				}
			}
			if v.GearBoard != gears.Start {
				t.Fatalf("arrival board %q, want %q", v.GearBoard, gears.Start)
			}
			if step == 0 {
				return
			}
			open := func(i int) {
				f.Chapters[land.ID] = i
				site := land.stepID(i)
				f.warp(f.place(site).point)
				v = pulse(f, fieldCommand{Action: "use:" + site})
				if v.Trial == nil {
					t.Fatalf("trial %d did not open", i)
				}
			}
			open(step)
			route := gears.solution(gears.Start)
			if len(route) < 2 {
				t.Fatal("expected a multi-move gear trial")
			}
			v = pulse(f, fieldCommand{Action: v.Trial.Serial + route[:1]})
			partial, _ := gears.replay(route[:1])
			if v.Trial == nil || v.GearBoard != partial {
				t.Fatalf("first move board %q, want %q", v.GearBoard, partial)
			}
			v = pulse(f, fieldCommand{Action: v.Trial.Serial + "close"})
			if v.Trial != nil || v.GearBoard != partial {
				t.Fatalf("closed board %q, want %q", v.GearBoard, partial)
			}
			f = reloadOrders(t, f)
			v = f.frame(false)
			if v.Trial != nil || v.GearBoard != partial {
				t.Fatalf("reloaded board %q, want %q", v.GearBoard, partial)
			}
			open(step)
			for _, move := range route[1:] {
				v = pulse(f, fieldCommand{Action: v.Trial.Serial + string(move)})
			}
			if v.Trial != nil || v.GearBoard != gears.Goal {
				t.Fatalf("solved board %q, want %q", v.GearBoard, gears.Goal)
			}
			if step == 2 {
				open(4)
				if v.GearBoard != gears.Goal {
					t.Fatalf("later trial lost solved board %q", v.GearBoard)
				}
			}
			f = contractParty(t, land.ID)
			v = pulse(f, fieldCommand{Action: "story:visit:" + land.ID})
			if f.Visiting != land.ID || v.GearBoard != gears.Goal {
				t.Fatalf("visiting %q with board %q, want %q", f.Visiting, v.GearBoard, gears.Goal)
			}
		})
	}
}

func TestTrialSolutions(t *testing.T) {
	for _, s := range fresh(t).storyDefs {
		for i, d := range s.Trials {
			t.Run(s.ID+"/"+d.Kind, func(t *testing.T) {
				route := d.solution(d.Start)
				if route == "" || len(route) > trialLimit {
					t.Fatalf("unsolvable %s", d.Title)
				}
				after := 2*i + 2
				f := fresh(t)
				pulse(f, fieldCommand{Action: "story:" + s.ID})
				f.Chapters[s.ID] = after
				site := s.stepID(after)
				f.warp(f.place(site).point)
				before := f.Masteries[s.ID].XP
				checkTrialPrompt(t, f.frame(false), site, "Start trial", d.Title)
				v := pulse(f, fieldCommand{Action: "use:" + site})
				act := func(key string) {
					if v.Trial == nil {
						t.Fatal("closed before last move")
					}
					v = pulse(f, fieldCommand{Action: v.Trial.Serial + key})
				}
				if d.Kind == "signal" {
					act("2")
					if !v.Trial.Manual {
						t.Fatal("could not pause")
					}
					if v.Trial.Needle == int(d.Goal[0]-'0') {
						act("3")
					}
					act("1")
					if v.Trial.Count != 0 {
						t.Fatal("timing ignored")
					}
				}
				for j, key := range route {
					if d.Kind == "signal" {
						for n := 0; n < 7 && v.Trial.Needle != int(d.Goal[j]-'0'); n++ {
							act("3")
						}
					}
					if v.Trial.Status == "" || v.Trial.Blocked&(1<<(key-'1')) != 0 {
						t.Fatal("missing progress or blocked solution", v.Trial, key)
					}
					act(string(key))
					if j == 0 {
						file := filepath.Join(t.TempDir(), "trial.json")
						if err := f.save(file); err != nil {
							t.Fatal(err)
						}
						var err error
						f, err = testGame(t).newField(fieldShared, file)
						if err != nil {
							t.Fatal(err)
						}
						next := f.frame(false)
						if next.Trial == nil || next.Trial.Serial != v.Trial.Serial || next.Trial.Board != v.Trial.Board || next.Trial.Manual != v.Trial.Manual || next.Trial.Status != v.Trial.Status || next.Trial.Blocked != v.Trial.Blocked {
							t.Fatal("lost trial checkpoint")
						}
						v = next
						act("close")
						checkTrialPrompt(t, v, site, "Resume trial · Move 2", d.Title)
						if v.Trial != nil || !strings.Contains(v.Story.Description, "Resume at move 2") {
							t.Fatal("missing paused trial", v.Story)
						}
						v = pulse(f, fieldCommand{Action: "use:" + site})
						if v.Trial == nil || v.Trial.Board != next.Trial.Board || v.Trial.Serial == next.Trial.Serial {
							t.Fatal("failed to resume", site)
						}
					}
				}
				if v.Trial != nil || f.Chapters[s.ID] != after+1 || f.Masteries[s.ID].XP != before+d.Mastery || f.Marks["trial:"+site] != 1 {
					t.Fatalf("trial not credited %+v, xp %d", v.Trial, f.Masteries[s.ID].XP)
				}
				if after == 2 && !strings.HasSuffix(v.Message, "  •  "+v.Story.Objective) {
					t.Fatal("missing next hunt", v.Message, v.Story.Objective)
				}
				// Replaying a finished trial still advances the chapter without farming XP.
				f.Chapters[s.ID] = after
				v = pulse(f, fieldCommand{Action: "use:" + site})
				if v.Trial.Award != 0 {
					t.Fatal("repeat bonus")
				}
				for range route {
					act("guide")
				}
				if f.Chapters[s.ID] != after+1 || f.Masteries[s.ID].XP != before+d.Mastery {
					t.Fatal("guided replay")
				}
			})
		}
	}
}

func TestCampTrialResume(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			for _, step := range []int{2, 4, sentinel} {
				if !f.storyAction("story:" + d.ID) {
					t.Fatal("start", step)
				}
				f.Chapters[d.ID] = step
				if step == sentinel {
					f.questItem("approach:"+d.ID, offerAid)
				}
				site := f.place(d.stepID(step))
				f.warp(site.point)
				use(t, f, site.ID)
				first := f.trialView(d)
				if first == nil {
					t.Fatal("missing trial", step)
				}
				next := pulse(f, fieldCommand{Action: first.Serial + "guide"}).Trial
				if next == nil || next.Count != 1 {
					t.Fatal("guide did not advance", step)
				}
				pulse(f, fieldCommand{Action: next.Serial + "close"})
				if !f.storyAction("story:leave") {
					t.Fatal("leave")
				}
				f = reloadOrders(t, f)
				c := f.storyCheckpoint(d.ID)
				want := first.Title + " · Resume at move 2 · Guided · No mastery"
				if c == nil || !strings.Contains(c.Recap, want) {
					t.Fatal("missing camp reminder", step, c)
				}
				if !f.storyAction("story:"+d.ID) || !strings.Contains(f.currentStoryCard().Description, want) {
					t.Fatal("missing journal reminder", step)
				}
				f.warp(site.point)
				use(t, f, site.ID)
				resumed := f.trialView(d)
				if resumed == nil || resumed.Board != next.Board || resumed.Award != 0 || !resumed.Guided {
					t.Fatal("lost guided board", step)
				}
				playChapter(t, f, d, step)
				if !f.storyAction("story:leave") || f.Practice[d.ID] != nil {
					t.Fatal("trial still pending", step)
				}
			}
		})
	}
}

func TestTrappedTrolley(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:brin"})
	d := f.story("brin")
	f.Chapters[d.ID] = 2
	site := f.place(d.stepID(2))
	f.warp(site.point)
	v := pulse(f, fieldCommand{Action: "use:" + site.ID})
	for _, cmd := range []string{"1", "1", "2", "3"} {
		v = pulse(f, fieldCommand{Action: v.Trial.Serial + cmd})
	}
	if !strings.Contains(v.Trial.Note, "Undo") || v.Trial.Guided || v.Trial.Award == 0 {
		t.Fatal("missing dead end warning", v.Trial)
	}
	path := filepath.Join(t.TempDir(), "trolley.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	back, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	resumed := back.frame(false).Trial
	if resumed == nil || resumed.Note != v.Trial.Note {
		t.Fatal("lost warning on reload", resumed)
	}
	pulse(back, fieldCommand{Action: resumed.Serial + "close"})
	if !back.storyAction("story:leave") {
		t.Fatal("leave trapped trial")
	}
	back = reloadOrders(t, back)
	if c := back.storyCheckpoint(d.ID); c == nil || !strings.Contains(c.Recap, "Resume at move 5") || !strings.Contains(c.Recap, "Undo") {
		t.Fatal("lost dead end warning at camp", c)
	}
	back.storyAction("story:" + d.ID)
	back.warp(site.point)
	use(t, back, site.ID)
	resumed = back.trialView(d)
	if resumed == nil || resumed.Note != trialDeadEnd {
		t.Fatal("missing warning on return")
	}
	next := pulse(back, fieldCommand{Action: resumed.Serial + "undo"}).Trial
	if next.Note != "" || next.Award != v.Trial.Award || next.Guided {
		t.Fatal("undo should recover mastery route", next)
	}
}

func TestTrialControls(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	f.Chapters[d.ID] = 2
	at := f.place(d.stepID(2))
	f.warp(at.point)
	v := pulse(f, fieldCommand{Action: "use:" + at.ID})
	first := v.Trial.Serial
	send := func(cmd string) *trialView {
		v = pulse(f, fieldCommand{Action: cmd})
		return v.Trial
	}
	if send(first+"1").Count != 1 {
		t.Fatal("did not move")
	}
	if send(first+"1").Count != 1 {
		t.Fatal("repeated stale input")
	}
	if send(v.Trial.Serial+"undo").Count != 0 || send(v.Trial.Serial+"guide").Award != 0 {
		t.Fatal("guidance")
	}
	if send(v.Trial.Serial+"reset").Count != 0 || !v.Trial.Guided {
		t.Fatal("reset restored mastery")
	}
	resume := v.Trial.Serial
	if send(resume+"close") != nil || send(resume+"guide") != nil {
		t.Fatal("input after close")
	}
	checkTrialPrompt(t, v, at.ID, "Resume trial · Move 1", "Guided · No mastery")
	send("use:" + at.ID)
	if v.Trial == nil || !v.Trial.Guided {
		t.Fatal("lost guidance flag")
	}
	cmd := v.Trial.Serial + "1"
	f.Foes[0].Chasing = true
	f.trialAction(cmd)
	f.Foes[0].Chasing = false
	f.warp(d.Start)
	f.trialAction(cmd)
	if f.Practice[d.ID].Trace != "" {
		t.Fatal("remote action or combat input")
	}
	for _, trace := range []string{"12x", "9", "1224", strings.Repeat("1", trialLimit+1)} {
		f.Practice[d.ID].Trace = trace
		if f.checkTrials(&f.expedition) == nil {
			t.Errorf("invalid trace %q", trace)
		}
	}
}
