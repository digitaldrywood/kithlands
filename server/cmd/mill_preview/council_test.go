package main

import (
	"path/filepath"
	"strconv"
	"testing"
)

func TestResidents(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			cmd := fieldCommand{Action: "reply:" + d.ID + "-" + strconv.Itoa(d.Council.Correct)}
			pulse(f, cmd)
			if len(f.Equipment) != 0 {
				t.Fatal("reward before speaking")
			}
			pulse(f, fieldCommand{Action: "use:" + d.stepID(-2)})
			waitFor(t, f, func() bool { return f.conversation() != nil })
			if f.pending != "" || !f.near(f.place(d.stepID(-2))) {
				t.Fatal("a passerby interrupted the walk to the council hall")
			}
			c := f.conversation()
			if c.Reward == "" || len(c.Replies) != 3 || c.Solved {
				t.Fatal("incomplete council", c)
			}
			if len(d.Council.Hints) != 3 || d.Council.Hints[d.Council.Correct] != "" {
				t.Fatal("expected hints for the two incorrect answers")
			}
			previous := ""
			for attempt := 1; attempt <= 2; attempt++ {
				i := (d.Council.Correct + 3 - attempt) % 3
				wrong := fieldCommand{Action: "reply:" + c.Replies[i].ID}
				feedback := pulse(f, wrong).Council
				if feedback.Solved || len(f.Equipment) != 0 || len(f.Recent) != 0 {
					t.Fatal("wrong response gave reward")
				}
				if feedback.Response == "" || feedback.Response == previous || feedback.Response != d.Council.Hints[i] || len(feedback.Replies) != 3-attempt {
					t.Fatalf("wrong hint for %s: %+v", wrong.Action, feedback)
				}
				previous = feedback.Response
				if pulse(f, wrong).Council.Response != previous {
					t.Fatal("replayed answer changed the hint")
				}
			}
			earned := pulse(f, cmd).Council
			if !earned.Solved || earned.Reward == "" || len(f.Equipment) != 1 || f.Equipment[0].Role != f.hero(d.ID).Role {
				t.Fatal("missing or wrong reward")
			}
			want := questPayout{Name: d.Resident, Loot: earned.Reward, GearID: f.Equipment[0].ID, GearHeroID: d.ID}
			if len(f.Recent) != 1 || f.Recent[0] != want {
				t.Fatalf("expected resident receipt %+v, got %+v", want, f.Recent)
			}
			path := filepath.Join(t.TempDir(), "resume.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if pulse(g, cmd).Council != nil || len(g.Equipment) != 1 {
				t.Fatal("resumed a lesson without speaking")
			}
			use(t, g, d.stepID(-2))
			if returned := pulse(g, cmd).Council; !returned.Solved || returned.Reward != "" || len(g.Equipment) != 1 {
				t.Fatal("duplicate reward")
			}
			if len(g.Recent) != 1 || g.Recent[0] != want {
				t.Fatalf("resident receipt changed after reload and revisit: %+v", g.Recent)
			}
		})
	}
}
