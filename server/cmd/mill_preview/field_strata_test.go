package main

import (
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func seamPath(t *testing.T, w seamDef, pattern, grade, limit int) []int {
	t.Helper()
	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				r := seamRun{Pattern: pattern, Path: []int{3 * i, 3*j + 1, 3*k + 2}}
				g, c, ok := w.score(r)
				if ok && g >= grade && c <= limit {
					return r.Path
				}
			}
		}
	}
	t.Fatalf("unplayable %s pattern %d grade %d strain %d", w.Name, pattern, grade, limit)
	return nil
}

func TestSeamPatterns(t *testing.T) {
	f := fresh(t)
	b := f.economy.Husbandry.Prospecting
	for _, w := range b.Deposits {
		for pattern := range 8 {
			seamPath(t, w, pattern, w.Grade, b.Strain)
			seamPath(t, w, pattern, 0, b.Rich)
		}
		for _, tiles := range [][]int{{2}, {0, 7}, {-1}, {9}, {0, 1, 2, 3}} {
			if _, _, valid := w.score(seamRun{Path: tiles}); valid {
				t.Fatal("invalid path accepted", tiles)
			}
		}
	}
	if !f.validSeams(seamLedger{}) {
		t.Fatal("missing legacy ledger rejected")
	}
	for _, r := range []seamRun{{Turn: 2}, {Turn: 1, Pattern: -1}, {Turn: 1, Path: []int{2}}} {
		if f.validSeams(seamLedger{Turn: 1, Open: map[string]seamRun{"iron": r}}) {
			t.Fatalf("corrupt run %+v", r)
		}
	}
}

func TestSeamSurvey(t *testing.T) {
	f := fresh(t)
	b := f.economy.Husbandry.Prospecting
	offer := func(id string) seamView {
		v := f.frame(false)
		for _, c := range v.Seams {
			if c.ID == id {
				return c
			}
		}
		t.Fatal("offer missing", id)
		return seamView{}
	}
	for i, id := range []string{"iron", "crystal", "silver", "barrow"} {
		site := f.place(id)
		f.Foes = nil
		f.warp(site.point)
		use(t, f, id)
		r := f.Prospecting.Open[id]
		if r.Turn == 0 {
			t.Fatal("not earned", id)
		}
		w := b.Deposits[id]
		path := seamPath(t, w, r.Pattern, w.Grade, b.Strain)
		for k, slot := range path {
			c := offer(id)
			if len(c.Cuts) != 9 || !c.Cuts[slot].Ready || c.Command == "" {
				t.Fatalf("blocked %d %+v", slot, c)
			}
			cmd := c.Command + strconv.Itoa(slot)
			if k == 0 {
				f.warp(f.place("market").point)
				f.commerce(cmd)
				f.warp(site.point)
				f.commerce(c.Command + "2")
				f.commerce(c.Command + "b")
				if f.Prospecting.Turn != r.Turn {
					t.Fatal("distant or invalid cut accepted")
				}
			}
			pulse(f, fieldCommand{Action: cmd})
			n := f.Prospecting.Turn
			f.commerce(cmd)
			if n != r.Turn+k+1 || f.Prospecting.Turn != n || !slices.Equal(f.Prospecting.Open[id].Path, path[:k+1]) {
				t.Fatal("move or replay", id, k)
			}
			if k == 1 {
				file := filepath.Join(t.TempDir(), "survey.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				f.Foes = nil
			}
		}
		oldXP, gem, atlas := f.Trades["Mining"], f.count(b.Gem), f.count(b.Atlas)
		c := offer(id)
		if c.Second == "" {
			t.Fatal("no survey option")
		}
		f.commerce(c.Command + "b")
		f.commerce(c.Command + "b")
		f.commerce(c.Command + "a")
		if f.Trades["Mining"]-oldXP < b.Practice || !f.Prospecting.Mapped[id] || f.count(b.Gem) != gem+1 || f.count(b.Atlas) != atlas+i/3 {
			t.Fatal("incorrect survey reward", id)
		}
	}
	if f.seamLimit() != b.Strain+1 {
		t.Fatal("apprentice capacity not earned")
	}
	for _, survey := range []bool{false, true} {
		id := "iron"
		f.Refill[id] = 0
		f.warp(f.place(id).point)
		use(t, f, id)
		r := f.Prospecting.Open[id]
		w := b.Deposits[id]
		grade, limit := 0, b.Rich
		if survey {
			grade, limit = w.Grade, b.Strain
		}
		for _, slot := range seamPath(t, w, r.Pattern, grade, limit) {
			f.commerce(offer(id).Command + strconv.Itoa(slot))
		}
		c := offer(id)
		before, gem, atlas := f.count("iron"), f.count(b.Gem), f.count(b.Atlas)
		expected := before + 2
		if survey {
			expected = before
			f.commerce(c.Command + "b")
		}
		f.commerce(c.Command + "a")
		if f.count("iron") != expected || f.count(b.Gem) != gem || f.count(b.Atlas) != atlas {
			t.Fatal("bad ore or repeated rare", id, survey)
		}
	}
}

func TestRoadsideIron(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	const site = "mill_iron"
	if slices.Contains(f.frame(false).Trackable, site) {
		t.Fatal("tracking before learning Mining")
	}
	use(t, f, site)
	if !f.near(f.place(site)) || f.count("iron") != 0 || f.Refill[site] != 0 {
		t.Fatal("inaccessible or untrained gathering", f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
	v := pulse(f, fieldCommand{Action: "survey:Mining:track"})
	if v.SurveyIcons[site] == "" || v.SurveyIcons[site] != v.SurveyIcons["iron"] {
		t.Fatal("missing Mining survey", v.SurveyIcons)
	}
	use(t, f, site)
	if f.count("iron") != 1 || f.Refill[site]-f.Elapsed <= f.economy.Nodes["iron"].Delay || f.Prospecting.Turn != 0 || f.Refill["iron"] != 0 {
		t.Fatal("surface ore should have a slower, independent refill and no survey board", f.Progress.Message)
	}
	use(t, f, site)
	if f.count("iron") != 1 {
		t.Fatal("surface ore refilled early")
	}
	use(t, f, "ridge_iron")
	if f.count("iron") != 2 || f.Refill[site] <= f.Elapsed {
		t.Fatal("second outcrop must be accessible without waiting")
	}
	use(t, f, "smith")
	before := len(f.Equipment)
	pulse(f, fieldCommand{Action: "make:oreblade"})
	if f.count("iron") != 0 || len(f.Equipment) != before+1 || f.Equipment[before].TemplateID != "stonecut" {
		t.Fatal("could not forge starter blade", f.Progress.Message)
	}
	preview := f.gearAtSerial("", 0, 0, 1, f.Serial+1)
	if preview.Slot != "off_hand" || f.OpeningRolls != 0 {
		t.Fatal("opening weapon duplicated the forged blade", preview.Slot, f.OpeningRolls)
	}
	f = reloadOrders(t, f)
	if got := f.rollLimitedItem("", 0, 0, 1); got != preview {
		t.Fatal("lost complementary drop after reload", got.Name, preview.Name)
	}
}
