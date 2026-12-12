package main

import (
	"path/filepath"
	"testing"
)

func TestCourtLayout(t *testing.T) {
	for range 8 {
		f := fresh(t)
		f.questSite(f.court.Gate)
		f.questSite(f.place("amber_arch"))
		if f.anchor().Z < 0 || f.lights() == 7 {
			t.Fatal("unlocked at start")
		}
		if len(f.mesh.route(f.anchor(), f.place("amber_return").point)) != 0 {
			t.Fatal("unsealed den")
		}
		for _, r := range f.court.Wings {
			if len(f.mesh.route(f.anchor(), f.place(r.Site.ID).point)) == 0 {
				t.Fatal(r.Site.ID)
			}
		}
		f.questSite(f.place("elm_key"))
		path := filepath.Join(t.TempDir(), "field.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if g.lights() != f.lights() || g.place("yew_key") != f.place("yew_key") {
			t.Fatal("court changed on reload")
		}
		for _, id := range []string{"elm_key", "ash_key", "elm_key", "yew_key", "elm_key", "ash_key", "elm_key"} {
			g.questSite(g.place(id))
		}
		if g.lights() != 7 || g.Marks["amber:opened"] != 1 {
			t.Fatal(g.lights())
		}
		g.questSite(g.place("amber_arch"))
		if g.anchor().Z > -34 {
			t.Fatal("door locked")
		}
		g.questSite(g.place("amber_return"))
		if !g.near(g.court.Gate) {
			t.Fatal("stranded")
		}
	}
}

func TestCourtFight(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.XP = f.rules.Levels[7]
	f.grow()
	f.warp(f.court.Gate.point)
	c := campaign{f: f, t: t, v: f.frame(true)}
	c.visit("amber_gate")
	for i := 1; i <= 7 && f.lights() != 7; i++ {
		j := 0
		for n := i; n%2 == 0; n /= 2 {
			j++
		}
		c.visit(f.court.Wings[j].Site.ID)
	}
	if f.lights() != 7 {
		c.fail("still locked")
	}
	c.visit("amber_arch")
	c.turn("engage:vault_hound")
	for i := 0; i < 300 && f.Marks["kill:warden_hound"] == 0; i++ {
		c.fight()
	}
	if f.Marks["kill:warden_hound"] != 1 {
		c.fail("failed to defeat Vesper")
	}
	c.visit("amber_return")
	if !f.near(f.court.Gate) {
		c.fail("could not return")
	}
}
