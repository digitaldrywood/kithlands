package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestVillageJournal(t *testing.T) {
	f := fresh(t)
	w := f.place("warden")
	f.questSite(w)
	if f.questAction("quest:letter") {
		t.Fatal("remote claim")
	}
	f.warp(w.point)
	if !f.questAction("quest:letter") || f.questAction("quest:letter") || f.questAction("quest:watch") {
		t.Fatal("invalid quest chain")
	}
	f.questItem("kill:bat", 2)
	if !f.questAction("quest:watch") {
		t.Fatal("missing watch reward")
	}
	f.warp(f.place("farmer").point)
	f.give("flax", 1)
	if f.questAction("quest:cloth") {
		t.Fatal("short delivery")
	}
	f.give("flax", 1)
	if !f.questAction("quest:cloth") || f.count("flax") != 0 || f.questAction("quest:cloth") {
		t.Fatal("duplicate delivery")
	}
}
func TestVaultAssembly(t *testing.T) {
	shapes := map[point]bool{}
	for range 16 {
		f := fresh(t)
		shapes[f.place("dawn").point] = true
		f.questSite(f.place("gateway"))
		for _, id := range []string{"dawn", "dusk", "reliquary", "strongbox", "vault_seal", "vault_exit"} {
			if len(f.mesh.route(f.anchor(), f.place(id).point)) == 0 {
				t.Fatalf("seed %d cannot reach %s", f.Seed, id)
			}
		}
		if len(f.mesh.route(f.anchor(), f.place("vault_return").point)) > 0 {
			t.Fatal("walked through seal")
		}
		f.questSite(f.place("dawn"))
		f.questSite(f.place("dawn"))
		f.questSite(f.place("vault_seal"))
		if f.anchor().X > 285 || f.Marks["bells"] != 1 {
			t.Fatal("single bell opened vault")
		}
		path := filepath.Join(t.TempDir(), "copy.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(f.raw, g.raw) || g.Marks["bells"] != 1 {
			t.Fatal("changed layout on restore")
		}
		g.questSite(g.place("dusk"))
		g.questSite(g.place("vault_seal"))
		if g.anchor().X < 285 {
			t.Fatal("failed to open vault")
		}
		g.questSite(g.place("vault_return"))
		if g.anchor() != g.place("gateway").point {
			t.Fatal("failed exit")
		}
	}
	if len(shapes) < 2 {
		t.Fatal("no layout variation")
	}
}
