package main

import (
	"path/filepath"
	"testing"
)

func TestLegacySeal(t *testing.T) {
	f := fresh(t)
	for i := range 2 {
		f.rollGear("feather", 1)
		g := &f.Equipment[i]
		g.TemplateID = ""
		g.SetName = ""
		g.Name = "Goldfinch seal"
		g.Affix = ""
		if i == 1 {
			g.Name += " of the Fox"
			g.Affix = "Fox"
		}
	}
	path := filepath.Join(t.TempDir(), "renamed.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		next, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if len(next.Equipment) != 2 {
			t.Fatal("missing heirloom")
		}
		for i, got := range next.Equipment {
			want := f.Equipment[i]
			if got.TemplateID != "feather" || got.SetName != "Moondrop" || got.Name != want.Name || got.Power != want.Power || got.Value != want.Value || got.Affix != want.Affix || got.ID != want.ID {
				t.Fatal(got)
			}
		}
		if err = next.save(path); err != nil {
			t.Fatal(err)
		}
	}
	g := f.Equipment[0]
	g.TemplateID = "removed"
	if _, ok := f.equipmentTemplate(g); ok {
		t.Fatal("explicit template guessed from name")
	}
	g.TemplateID = ""
	g.Role = "Tank"
	if _, ok := f.equipmentTemplate(g); ok {
		t.Fatal("incompatible role guessed from name")
	}
}
