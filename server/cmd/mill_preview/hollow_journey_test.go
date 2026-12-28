package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// Drive the public click-to-walk and site actions from the creation screen.
// The first trail label marks the main path. The next one is the side branch.
func TestFounderHollowJourney(t *testing.T) {
	base := fresh(t)
	var world struct {
		Areas []struct {
			point
			ID, Name string
			Label    bool `json:"trail_label"`
		}
	}
	if err := json.Unmarshal(base.raw, &world); err != nil {
		t.Fatal(err)
	}
	if len(base.heroes) != 9 {
		t.Fatalf("expected nine founders, got %d", len(base.heroes))
	}
	for _, h := range base.heroes {
		t.Run(h.ID, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			c := campaign{t: t, f: f, low: 100}
			c.tick("create:" + h.ID + ":" + h.Paths[0])
			if c.v.Creating || c.v.Level != 1 || c.v.Story.ID != h.ID || len(c.v.Party) != 1 {
				c.fail("founder creation")
			}
			hollow := f.story(h.ID).Detour.Hollow
			var trail []point
			found := false
			for _, a := range world.Areas {
				if a.ID != h.ID+"_trail_hollow_"+strconv.Itoa(len(trail)) {
					continue
				}
				if a.Label {
					if a.Name != hollow.Name || len(trail) < 2 {
						t.Fatal("invalid first hollow label", a.ID, a.Name)
					}
					found = true
					break
				}
				trail = append(trail, a.point)
			}
			if !found {
				t.Fatal("missing approach")
			}
			approach := trail[len(trail)-2]
			c.v = pulse(f, fieldCommand{Go: true, point: approach})
			for range 600 {
				if f.anchor().dist(approach) < .3 {
					break
				}
				if c.v.Combat {
					c.fight()
				} else if len(f.path) == 0 {
					c.v = pulse(f, fieldCommand{Go: true, point: approach})
				} else {
					c.tick("")
				}
			}
			if f.anchor().dist(approach) >= .3 {
				c.fail("missed approach")
			}
			t.Logf("%s approach %v after %.1fs", hollow.Name, approach, f.Elapsed)
			chest := hollowChest(h.ID)
			gold, gear := f.Gold, len(f.Equipment)
			if f.lessonGear(chest) {
				gear++
			}
			c.visit(chest)
			if !strings.Contains(c.v.Message, hollow.Lesson.Label) || f.Gold != gold+18 || len(f.Equipment) != gear || f.Refill[chest] != 1 {
				c.fail("missing cache receipt")
			}
			t.Logf("chest %.1fs • %s", f.Elapsed, c.v.Message)
			c.visit("bench_" + h.ID)
			r := hollowRecipe(t, f, hollow.Lesson.Recipe)
			practice, receipt := 2, hollow.Cache
			if _, secondary := f.school.Secondary[r.Profession]; secondary {
				(&pilgrimage{campaign: &c}).learnSecondary(r.Profession)
				practice, receipt = 1, r.Profession+" 6/75 (+5)"
			} else if !f.hasProfession(r.Profession) {
				c.tick("trade:learn:" + r.Profession)
			}
			r = hollowRecipe(t, f, hollow.Lesson.Recipe)
			if !r.CanMake || r.LessonSource != hollow.Cache || !strings.Contains(r.Description, hollow.Lesson.Note) {
				c.fail("lesson unavailable")
			}
			xp, gain := f.tradeXP(r.Profession), f.practiceXP(r.Profession, practice)+1
			c.tick("make:" + r.ID)
			if f.tradeXP(r.Profession) != xp+gain || !strings.Contains(c.v.Message, receipt) || c.wipes != 0 {
				c.fail("missing craft bonus or wipe")
			}
			t.Logf("bench %.1fs • %s", f.Elapsed, c.v.Message)
		})
	}
}
