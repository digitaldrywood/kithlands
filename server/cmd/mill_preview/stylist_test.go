package main

import (
	"path/filepath"
	"testing"
)

func TestCompanionLooks(t *testing.T) {
	f := fresh(t)
	f.creating = true
	f.creationStep(fieldCommand{Action: "create:alden:cleave:Wren"})
	f.endSolo()
	f.unlock("rook")
	if f.Progress.Size < 2 {
		t.Fatal(f.Lineup)
	}
	v := pulse(f, fieldCommand{Action: "style:alden:110145:laurel"})
	if v.Party[0].Appearance != "110145" {
		t.Fatal(v.Message, v.Party)
	}
	v = pulse(f, fieldCommand{Action: "style:rook:021214:"})
	if v.Party[1].Appearance != "021214" {
		t.Fatal(v.Message, v.Party)
	}
	for _, bad := range []string{"rook:123456:", "rook:000000:bogus", "mira:000005:", "alden:000000:hat:extra", "rook:12345:"} {
		f.restyle(bad)
	}
	if len(f.Styles) != 1 {
		t.Fatal(f.Styles)
	}
	path := filepath.Join(t.TempDir(), "adventure.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v = g.frame(true)
	if v.Party[0].Appearance != "110145" || v.Party[0].Headwear != "laurel" || v.Party[1].Appearance != "021214" || len(v.Customization) != 6 {
		t.Fatal(v.Party)
	}
	g.restyle("rook:000000:")
	if len(g.Styles) != 0 {
		t.Fatal(g.Styles)
	}
}
