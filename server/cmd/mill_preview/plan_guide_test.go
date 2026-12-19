package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestPlanGuide(t *testing.T) {
	f := marchingTrio(t)
	var world struct{ Plans map[string][]planSummary }
	if err := json.Unmarshal(f.raw, &world); err != nil {
		t.Fatal(err)
	}
	for i := range f.Progress.Size {
		role := f.Company[i].Role
		guide := world.Plans[role]
		if len(guide) != len(f.rules.Tactics[role]) || len(guide) == 0 {
			t.Fatalf("no choices for %s", role)
		}
		for j := range guide {
			if guide[j].Evade != f.rules.Tactics[role][j].Evade {
				t.Errorf("%s plan %d shows the wrong dodge setting", role, j)
			}
			f.command(fieldOrder{Mode: "plan", Hero: f.Lineup[i], Plan: &j})
			card := f.tacticCard(i)
			if i == f.Leader {
				if card.Mode != 0 {
					t.Fatal("automatic skills on leader")
				}
			} else if card.Mode != j || card.Label != guide[j].Label || card.Detail != guide[j].Detail {
				t.Errorf("plan %s %d %+v", role, j, card)
			}
		}
		before, _ := f.plan(i)
		for _, j := range []int{-1, len(guide), 99} {
			f.command(fieldOrder{Mode: "plan", Hero: f.Lineup[i], Plan: &j})
		}
		f.command(fieldOrder{Mode: "plan", Hero: f.Lineup[i]})
		if after, _ := f.plan(i); after != before {
			t.Fatal("invalid order changed tactics")
		}
	}
	file := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for i := range f.Progress.Size {
		if g.tacticCard(i).Mode != f.tacticCard(i).Mode {
			t.Fatal("lost order")
		}
	}
}
