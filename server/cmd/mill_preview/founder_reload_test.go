package main

import (
	"path/filepath"
	"testing"
)

// Regression for closing the game before completing the first objective.
func TestFounderFirstReload(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "founder.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	if v.Creating || v.Story.Action == "" {
		t.Fatal("failed to create", v.Message)
	}
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Chapters == nil {
		t.Fatal("missing chapter state after founder reload")
	}
	pulse(f, fieldCommand{Action: v.Story.Action})
	waitFor(t, f, func() bool { return f.pending == "" })
	reply := chapterReply("alden", f.conversation())
	if f.Chapters["alden"] != 0 || reply != "reply:opening:alden" {
		t.Fatal("missing founder offer after reload", reply)
	}
	pulse(f, fieldCommand{Action: reply})
	if f.Chapters["alden"] != 1 {
		t.Fatal("founder offer did not advance")
	}
}
