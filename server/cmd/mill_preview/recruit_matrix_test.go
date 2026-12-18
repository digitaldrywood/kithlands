package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Build a founder through normal input. Fork this temporary save to test a
// different class for each recruit without sharing inventory or progress.
func founderCamp(t *testing.T, g *game, id string) string {
	t.Helper()
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	v := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	if !v.Creating || len(v.Party) > 0 {
		t.Fatal("missing empty company")
	}
	v = pulse(f, fieldCommand{Action: "create:" + id + ":" + f.hero(id).Trait})
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: v, low: 100, walkQuests: true}}
	p.recruit(id)
	if p.approaches == 0 {
		t.Fatal("founder skipped local quest approaches")
	}
	if !f.unlocked(id) || !f.completedOrigin(id) || f.anchor() != f.rules.Spawn || f.soloID() != "" || f.Progress.Size != 1 || f.Lineup[0] != id || !p.v.CanSwap {
		t.Fatal("founder handoff", f.Lineup, p.v.Message)
	}
	file := filepath.Join(t.TempDir(), id+".json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestRecruitAcrossCareers(t *testing.T) {
	if os.Getenv("KITHLANDS_CAREERS") == "" {
		t.Skip("KITHLANDS_CAREERS=1 plays each class as a locked recruit")
	}
	g := testGame(t)
	g.chooseFounder = true
	camps := map[string]string{"alden": founderCamp(t, g, "alden"), "rook": founderCamp(t, g, "rook")}
	for _, h := range fresh(t).heroes {
		for _, path := range h.Paths {
			t.Run(h.ID+"/"+path, func(t *testing.T) {
				founder := "alden"
				if h.ID == founder {
					founder = "rook"
				}
				f, err := g.newField(fieldShared, camps[founder])
				if err != nil {
					t.Fatal(err)
				}
				f.step(fieldCommand{Init: true}, time.Unix(1, 0))
				pulse(f, fieldCommand{Action: "class:" + h.ID + ":" + path})
				pulse(f, fieldCommand{Action: "swap:" + h.ID})
				if f.unlocked(h.ID) || f.Lineup[0] != founder || f.hero(h.ID).ClassID != path {
					t.Fatal("early recruitment or missing class")
				}
				v := pulse(f, fieldCommand{Action: "story:" + h.ID})
				if len(v.Party) != 1 || v.Party[0].HeroID != h.ID || v.Party[0].Level != 1 || v.Story.ID != h.ID || f.unlocked(h.ID) {
					t.Fatal("incorrect recruit start", v.Party, v.Message)
				}
				p := &pilgrimage{campaign: &campaign{t: t, f: f, v: v, low: 100, walkQuests: true}}
				p.recruit(h.ID)
				if p.approaches == 0 {
					t.Fatal("recruit skipped local quest approaches")
				}
				if !f.unlocked(h.ID) || !f.completedOrigin(h.ID) || f.Chapters[h.ID] != len(f.story(h.ID).Steps) || f.soloID() != "" || f.anchor() != f.rules.Spawn || !p.v.CanSwap || p.encounters < 3 {
					t.Fatal("missing unlock", f.Chapters, p.encounters, p.v.Message)
				}
				active := slices.Contains(f.Lineup[:f.Progress.Size], h.ID)
				if active == (f.hero(h.ID).Role == f.hero(founder).Role) {
					t.Fatal("wrong role assignment", f.Lineup)
				}
				if active && !f.allAutomatic() {
					t.Fatal("first companion missing automatic orders", f.Lineup, f.Profiles)
				}
				p.turn("swap:" + h.ID)
				file := filepath.Join(t.TempDir(), "joined.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				r, err := g.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				view := r.step(fieldCommand{Init: true}, time.Unix(1, 0))
				i := slices.Index(r.Lineup[:r.Progress.Size], h.ID)
				if i < 0 || !r.unlocked(h.ID) || !r.unlocked(founder) || !r.completedOrigin(h.ID) || r.hero(h.ID).ClassID != path || r.Lineup != f.Lineup || view.Party[i].Level < 2 || view.Party[i].ClassName != f.hero(h.ID).Title || !view.CanSwap {
					t.Fatal("recruit failed to rejoin after reload", r.Lineup, view.Message)
				}
				if active && !r.allAutomatic() {
					t.Fatal("lost automatic orders after reload", r.Lineup, r.Profiles)
				}
				t.Logf("RECRUIT %s %s role=%s founder=%s auto=%t approaches=%d encounters=%d downs=%d low=%d level=%d", h.ID, path, r.hero(h.ID).Role, founder, active, p.approaches, p.encounters, p.downs, p.low, view.Party[i].Level)
			})
		}
	}
}
