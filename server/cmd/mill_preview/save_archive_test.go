package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// Opt in with a folder containing copies of previously playable expeditions.
// The migration and second load only touch the test's disposable copy.
func TestSaveArchive(t *testing.T) {
	root := os.Getenv("KITHLANDS_SAVE_ARCHIVE")
	if root == "" {
		t.Skip("set KITHLANDS_SAVE_ARCHIVE to a directory of expedition JSON files")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	tmp := filepath.Join(t.TempDir(), "journey.json")
	n := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := entry.Name()
		n++
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(tmp, data, 0600); err != nil {
			t.Fatal(err)
		}
		a, err := g.newField(fieldShared, tmp)
		if err != nil {
			t.Errorf("%s: load: %v", name, err)
			continue
		}
		if err = a.save(tmp); err != nil {
			t.Fatal(err)
		}
		b, err := g.newField(fieldShared, tmp)
		if err != nil {
			t.Errorf("%s: reload: %v", name, err)
			continue
		}
		if a.Lineup != b.Lineup || a.Gold != b.Gold || a.Progress.XP != b.Progress.XP || a.Founder != b.Founder || a.FounderLook != b.FounderLook || !maps.Equal(a.Unlocked, b.Unlocked) || !maps.Equal(a.Marks, b.Marks) || !maps.Equal(a.Trades, b.Trades) || len(a.Equipment) != len(b.Equipment) {
			t.Errorf("%s: progression changed after reload", name)
			continue
		}
		for i, item := range a.Equipment {
			next := b.Equipment[i]
			if item.ID != next.ID || item.OwnerID != next.OwnerID || item.TemplateID != next.TemplateID || item.Name != next.Name || item.Locked != next.Locked {
				t.Errorf("%s: equipment changed at %d", name, i)
				break
			}
		}
	}
	if n == 0 {
		t.Fatal("no save files")
	}
	t.Logf("Checked %d historical saves", n)
}
