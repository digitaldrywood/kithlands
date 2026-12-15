package main

import (
	"path/filepath"
	"testing"
)

func playChapter(t *testing.T, f *fieldSession, d storyDef, step int) {
	t.Helper()
	s := f.place(d.stepID(step))
	pulse(f, fieldCommand{Action: "use:" + s.ID})
	for tick := range 550 {
		if f.Chapters[d.ID] > step {
			return
		}
		var cmd fieldCommand
		if trial := f.trialView(d); trial != nil {
			cmd.Action = trial.Serial + "guide"
		} else if tick%6 == 0 {
			if f.frame(false).Combat {
				for _, skill := range f.frame(false).Skills {
					if skill.Remaining == 0 && !skill.Locked && f.Casting.Remaining == 0 && skill.ID != "retreat" && skill.ID != "potion" && skill.ID != "guard" {
						cmd.Action = skill.ID
						break
					}
				}
			} else if len(f.path) == 0 {
				cmd.Action = "use:" + s.ID
			}
		}
		pulse(f, cmd)
	}
	t.Fatalf("stuck in %s step %d by %v destination %v, %s, party HP %v", d.ID, step, f.anchor(), s.point, f.Progress.Message, f.Progress.HP)
}
func TestVeteranOriginReceipt(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[10])
	for _, d := range f.storyDefs {
		if f.unlocked(d.ID) {
			continue
		}
		pulse(f, fieldCommand{Action: "story:" + d.ID})
		for i := range d.Steps {
			playChapter(t, f, d, i)
		}
		if len(f.Recent) == 0 || f.Recent[0].XP != 1 {
			t.Fatal("expected reduced origin XP in journal", f.Recent)
		}
		return
	}
	t.Fatal("missing recruit")
}

func TestOriginsAsFirstUnlock(t *testing.T) {
	for _, story := range fresh(t).storyDefs {
		t.Run(story.ID, func(t *testing.T) {
			f := fresh(t)
			v := pulse(f, fieldCommand{Action: "story:" + story.ID})
			if v.Story.ID != story.ID || v.Party[0].HeroID != story.ID || len(v.Party) != 1 {
				t.Fatal("failed to enter prologue", v.Story, v.Message)
			}
			f.advanceStory(story.stepID(4), false)
			if f.Chapters[story.ID] != 0 {
				t.Fatal("out-of-order objective")
			}
			for i := range story.Steps {
				playChapter(t, f, story, i)
				if i == 1 {
					path := filepath.Join(t.TempDir(), "journey.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					next, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					f = next
					if !f.storyAction("story:leave") || !f.storyAction("story:"+story.ID) || f.Chapters[story.ID] != 2 {
						t.Fatal("lost checkpoint")
					}
				}
			}
			if !f.unlocked(story.ID) || f.soloID() != "" || f.anchor() != f.rules.Spawn {
				t.Fatal("failed to return with recruit")
			}
			f.swap(story.ID)
			ok := false
			for _, m := range f.frame(false).Party {
				if m.HeroID == story.ID {
					ok = true
				}
			}
			if !ok {
				t.Fatal("new recruit missing")
			}
		})
	}
}
