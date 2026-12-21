package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomelandRenewal(t *testing.T) {
	f := marchingTrio(t)
	f.Chapters = map[string]int{}
	f.Marks = map[string]int{}
	if f.renewalStage(storyDef{}) != 0 {
		t.Fatal("empty homeland")
	}
	for _, d := range f.storyDefs {
		delete(f.Marks, "completed_origin:"+d.ID)
		for step, want := range []int{0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 3} {
			f.Chapters[d.ID] = step
			if got := f.renewalStage(d); got != want {
				t.Errorf("%s step %d got %d want %d", d.ID, step, got, want)
			}
		}
		f.Chapters[d.ID] = 0
		f.Marks["completed_origin:"+d.ID] = 1
		if f.renewalStage(d) != 3 {
			t.Fatalf("%s lost completed scenery on return", d.ID)
		}
	}
}

func TestKeptRenewal(t *testing.T) {
	for _, id := range []string{"rook", "fenn"} {
		for branch, key := range []string{"first", "second"} {
			t.Run(id+"/"+key, func(t *testing.T) {
				f := fresh(t)
				d := f.story(id)
				f.storyAction("story:" + id)
				for step := 0; step <= councilVisit; step++ {
					playChapter(t, f, d, step)
				}
				card := f.conversation()
				if card == nil || len(card.Replies) != 2 {
					t.Fatal("missing pledge", card)
				}
				pulse(f, fieldCommand{Action: "reply:" + card.Replies[branch].ID})
				if f.Marks["vow:"+id] != branch+1 || f.frame(false).Tending != 0 {
					t.Fatal("premature restoration")
				}
				for step := fieldwork; step < len(d.Steps); step++ {
					if step == restoration {
						playVow(t, f, d, branch, branch == 1)
					}
					playChapter(t, f, d, step)
					if step == restoration && f.frame(false).Tending != branch+1 {
						t.Fatal("lost pledge after restoring")
					}
				}
				if f.frame(false).Tending != 0 {
					t.Fatal("tending leaked to camp")
				}
				pulse(f, fieldCommand{Action: "story:visit:" + id})
				f = reloadOrders(t, f)
				v := f.frame(false)
				if v.Renewal != 3 || v.Tending != branch+1 {
					t.Fatal("return lost branch", v.Renewal, v.Tending)
				}
				if root := os.Getenv("FIELD_TENDING_FIXTURES"); root != "" {
					dir := filepath.Join(root, key, id+"-return")
					if err := os.MkdirAll(dir, 0700); err != nil {
						t.Fatal(err)
					}
					site := f.place(d.stepID(map[string]int{"rook": 4, "fenn": 9}[id]))
					f.warp(site.point.add(point{0, 2.8}))
					if err := f.save(filepath.Join(dir, "company.json")); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestRenewalJourney(t *testing.T) {
	for _, id := range []string{"rook", "fenn"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			d := f.story(id)
			v := pulse(f, fieldCommand{Action: "story:" + id})
			if v.Story.ID != id || v.Renewal != 0 || v.OriginStep != 0 {
				t.Fatal("unexpected opening", v.Story.ID, v.Renewal)
			}
			for i := range d.Steps {
				playChapter(t, f, d, i)
				if i == 1 || i == 2 || i == 4 || i == 8 {
					file := filepath.Join(t.TempDir(), "journey.json")
					if err := f.save(file); err != nil {
						t.Fatal(err)
					}
					loaded, err := testGame(t).newField(fieldShared, file)
					if err != nil {
						t.Fatal(err)
					}
					f = loaded
					frame := f.frame(false)
					if frame.OriginStep != i+1 {
						t.Fatalf("after reloading step %d, got %d completed", i, frame.OriginStep)
					}
					if got := frame.Renewal; got != map[int]int{4: 1, 8: 2}[i] {
						t.Fatalf("site after %d = %d", i, got)
					}
				}
			}
			if camp := f.frame(false); camp.Renewal != 0 || camp.OriginStep != 0 {
				t.Fatal("scenery leaked to camp")
			}
			v = pulse(f, fieldCommand{Action: "story:visit:" + id})
			if v.Visiting != id || v.Renewal != 3 || v.Tending != 0 || v.OriginStep != len(d.Steps) {
				t.Fatal("no renewal on return", v.Visiting, v.Renewal, f.Progress.Message)
			}
			// Optional QA export of a completed story using a fresh directory.
			if root := os.Getenv("FIELD_RENEWAL_FIXTURES"); root != "" {
				dir, err := os.MkdirTemp(root, id+"-")
				if err != nil {
					t.Fatal(err)
				}
				site := f.place(d.stepID(map[string]int{"rook": 4, "fenn": 9}[id]))
				f.warp(site.point.add(point{0, 2.8}))
				if err := f.save(filepath.Join(dir, "company.json")); err != nil {
					t.Fatal(err)
				}
			}

		})
	}
}
