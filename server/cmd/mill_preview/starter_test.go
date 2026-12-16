package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func chapterReply(id string, card *councilCard) string {
	if card != nil && len(card.Replies) == 1 && (card.Replies[0].ID == "opening:"+id || card.Replies[0].ID == "homecoming:"+id) {
		return "reply:" + card.Replies[0].ID
	}
	return ""
}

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
		} else if (step == homecoming || step == 0) && f.near(s) && f.pending == "" && !f.inBattle() {
			cmd.Action = chapterReply(d.ID, f.conversation())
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
		if len(f.Recent) == 0 || f.Recent[0].XP != 2 {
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

func TestOriginHomecomingRequiresLocalConfirmation(t *testing.T) {
	f := fresh(t)
	d := f.story("rook")
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	for i := 0; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	site := d.stepID(homecoming)
	action := "reply:homecoming:" + d.ID
	gold, xp, gear, receipts := f.Gold, f.Progress.XP, len(f.Equipment), len(f.Recent)
	checkPending := func() {
		t.Helper()
		if f.soloID() != d.ID || f.Chapters[d.ID] != homecoming || f.unlocked(d.ID) || f.completedOrigin(d.ID) || f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear || len(f.Recent) != receipts {
			t.Fatal("origin closed or paid before confirmation", f.Progress.Message)
		}
	}
	use(t, f, site)
	if c := f.frame(false).Council; chapterReply(d.ID, c) != action {
		t.Fatal("missing local homecoming reply", c)
	} else if c.Errand == nil || !strings.Contains(c.Errand.Work, f.hero(d.ID).Name) || c.Errand.Item == "" {
		t.Fatal("missing recruit or heirloom", c.Errand)
	}
	pulse(f, fieldCommand{Action: "reply:homecoming:alden"})
	checkPending()
	path := filepath.Join(t.TempDir(), "pending.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	f = next
	if v := pulse(f, fieldCommand{Init: true}); chapterReply(d.ID, v.Council) != action {
		t.Fatal("missing pending homecoming after reload")
	}
	checkPending()
	pulse(f, fieldCommand{Action: "story:leave"})
	pulse(f, fieldCommand{Action: action})
	if f.unlocked(d.ID) || f.soloID() != "" || f.Chapters[d.ID] != homecoming {
		t.Fatal("stale homecoming reply after leaving")
	}
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	f.warp(f.place(d.stepID(fieldwork)).point)
	if f.near(f.place(site)) {
		t.Fatal("expected fieldwork to be away from the homecoming site")
	}
	pulse(f, fieldCommand{Action: action})
	checkPending()
	use(t, f, site)
	pulse(f, fieldCommand{Action: action})
	if !f.completedOrigin(d.ID) || !f.unlocked(d.ID) || f.soloID() != "" || f.anchor() != f.rules.Spawn || len(f.Recent) != receipts+1 || f.Gold <= gold || f.Marks["heirloom:"+d.ID] != 1 {
		t.Fatal("confirmed homecoming did not recruit and pay", f.Progress.Message)
	}
	gold, xp, gear = f.Gold, f.Progress.XP, len(f.Equipment)
	pulse(f, fieldCommand{Action: action})
	if f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != gear || len(f.Recent) != receipts+1 {
		t.Fatal("duplicate homecoming payout")
	}
}
