package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func chooseKit(t *testing.T, f *fieldSession, id string) {
	t.Helper()
	c := f.conversation()
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return a.ID == id }) {
		t.Fatalf("missing %s at %v: %+v (%q)", id, f.anchor(), c, f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "reply:" + id})
}

func TestOpeningTools(t *testing.T) {
	catalog := fresh(t)
	for _, d := range catalog.storyDefs {
		if d.ID != "alden" && os.Getenv("KITHLANDS_OPENING_TOOLS") != "1" {
			continue
		}
		for j, tool := range d.Opening.Kit.Tools {
			t.Run(d.ID+"/"+tool.Name, func(t *testing.T) {
				var f *fieldSession
				if j == 0 {
					c := ferryCheckpoint(t, filepath.Join(t.TempDir(), "founder.json"))
					c.tick("create:" + d.ID + ":" + catalog.hero(d.ID).Paths[0])
					f = c.f
				} else {
					f = fresh(t)
					pulse(f, fieldCommand{Action: "story:" + d.ID})
				}
				save := func(label string) {
					if dir := os.Getenv("KITHLANDS_OPENING_SAVES"); dir != "" && j == 0 {
						path := filepath.Join(dir, d.ID+"-"+label+".json")
						if _, err := os.Lstat(path); !os.IsNotExist(err) {
							t.Fatal(path)
						}
						if err := f.save(path); err != nil {
							t.Fatal(err)
						}
					}
				}
				start := d.stepID(0)
				hall := d.stepID(-2)
				use(t, f, start)
				save("offer")
				if j == 1 {
					chooseKit(t, f, "opening:"+d.ID)
					f = reloadOrders(t, f)
					use(t, f, f.reminderSite(d))
					if d.Steps[0][0] != "npc" {
						pulse(f, fieldCommand{Action: "reply:reminder:" + d.ID})
					}
				}
				chooseKit(t, f, "kit:"+d.ID)
				xp, gold := f.Progress.XP, f.Gold
				if c := f.currentStoryCard(); c.Action != "use:"+hall {
					t.Fatalf("expected hall: %+v", c)
				}
				use(t, f, hall)
				save("tools")
				chooseKit(t, f, fmt.Sprintf("fitkit:%s:1:%d", d.ID, j))
				f = reloadOrders(t, f)
				if c := f.currentStoryCard(); c.Action != "use:"+start || c.Description != tool.Clue {
					t.Fatalf("expected fitting: %+v", c)
				}
				use(t, f, start)
				save("fitting")
				key := fmt.Sprintf("fitkit:%s:%d:", d.ID, openingSlow+j)
				chooseKit(t, f, key+fmt.Sprint(1-tool.Correct))
				if f.kitStage(d) != openingSlow+j {
					t.Fatal("wrong answer fitted")
				}
				chooseKit(t, f, key+fmt.Sprint(tool.Correct))
				save("prepared")
				f = reloadOrders(t, f)
				if f.kitStage(d) != openingReadySlow+j || f.Progress.XP != xp || f.Gold != gold {
					t.Fatal("kit reward changed", f.kitStage(d), f.Progress.XP, xp, f.Gold, gold)
				}
				for _, step := range []int{1, 3} {
					id := d.stepID(step)
					idx := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
					e := &f.Foes[idx]
					pulse(f, fieldCommand{Action: "use:" + id})
					waitFor(t, f, func() bool { return e.Remaining > 0 })
					var duration, radius float64
					if n := f.natives[id]; n != nil {
						duration, radius = n.Windup, n.Radius
					} else {
						duration, radius = d.Openers[step].Windup, d.Openers[step].Radius
					}
					if j == 0 {
						duration += .65
					} else {
						radius *= .75
					}
					if duration != e.Duration || radius != e.Radius {
						t.Fatalf("step %d: got %s %v s / %v m, want %v / %v", step, e.Cast, e.Duration, e.Radius, duration, radius)
					}
					if text, _, _, _ := f.openingWarning(idx, e, 1); !strings.Contains(text, tool.Name) {
						t.Fatal("missing visible cue", text)
					}
					t.Logf("step %d %s %.2fs / %.2fm", step, e.Cast, e.Duration, e.Radius)
					c := &campaign{t: t, f: f, v: f.frame(false), dodgeWarnings: true, provisioned: true, low: 100}
					for n := 0; n < 180 && f.Chapters[d.ID] == step; n++ {
						if c.v.Combat {
							c.fight()
						} else if f.pending != "" || c.v.Remaining > 0 {
							c.turn("")
						} else {
							c.turn(c.storyCommand())
						}
					}
					if f.Chapters[d.ID] != step+1 || c.wipes > 0 || c.downs > 0 {
						c.fail("missed " + id)
					}
					if f.preparedTool(id) != 0 || f.preparedTool(d.stepID(sentinel)) != 0 {
						t.Fatal("benefit survived chapter")
					}
					if step == 1 {
						playChapter(t, f, d, 2)
					}
				}
			})
		}
	}
}

func TestLeaveOpeningTools(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "story:alden"})
	d := f.story("alden")
	f.reply("reply:kit:alden")
	if f.Chapters[d.ID] != 0 || f.Marks[kitKey(d.ID)] != 0 {
		t.Fatal("started without speaker")
	}
	use(t, f, d.stepID(0))
	chooseKit(t, f, "kit:alden")
	use(t, f, d.stepID(-2))
	f.reply("reply:fitkit:alden:2:0")
	f.reply("reply:fitkit:mira:1:0")
	if f.kitStage(d) != openingSeek {
		t.Fatal("accepted stale tool")
	}
	chooseKit(t, f, "fitkit:alden:skip")
	if f.kitStage(d) != 0 || f.currentStoryCard().Action != "use:"+d.stepID(1) {
		t.Fatal("lost first patrol")
	}
}
