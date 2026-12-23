package main

import (
	"strings"
	"testing"
)

func TestClassRegalia(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	for _, h := range fresh(t).heroes {
		for _, path := range h.Paths {
			f, err := g.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + path})
			hero := f.hero(h.ID)
			name := f.rollGear("", 2)
			m := f.Equipment[0]
			f.commerce("equip:" + m.ID)
			fitted := f.fitted(f.Equipment[0])
			if fitted.Form != hero.StarterProp || fitted.OwnerID != h.ID || fitted.Name != name || !strings.Contains(name, m.Affix) || fitted.Power != m.Power {
				t.Fatalf("%s %s: %+v", h.ID, path, fitted)
			}
			if f.Equipment[0].Form != "" || f.Equipment[0].Regalia != "" {
				t.Fatal("presentation persisted")
			}
		}
	}
}
