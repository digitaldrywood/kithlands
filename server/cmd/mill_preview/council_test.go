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
			wrong := fieldCommand{Action: "reply:" + c.Replies[(d.Council.Correct+1)%3].ID}
			if pulse(f, wrong).Council.Solved || len(f.Equipment) != 0 || len(f.Recent) != 0 {
				t.Fatal("wrong response gave reward")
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
