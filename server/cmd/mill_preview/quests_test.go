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

func TestVaultRewardDirections(t *testing.T) {
	for _, order := range []string{"bells first", "queen first"} {
		t.Run(order, func(t *testing.T) {
			f := fresh(t)
			check := func(id, action string, ready bool) {
				t.Helper()
				for _, q := range f.frame(false).Quests {
					if q.ID == id {
						if q.Action != action || q.Ready != ready {
							t.Fatalf("%s at %v got %s ready=%v, want %s ready=%v", id, f.anchor(), q.Action, q.Ready, action, ready)
						}
						return
					}
				}
				t.Fatalf("missing %s", id)
			}
			claim := func(id, npc string) {
				t.Helper()
				f.warp(f.place(npc).point)
				check(id, "quest:"+id, true)
				if !f.questAction("quest:"+id) || f.questAction("quest:"+id) {
					t.Fatalf("expected one reward for %s", id)
				}
			}
			f.questItem("done:mine", 1)
			f.questSite(f.place("gateway"))
			check("bells", "use:dawn", false)
			f.questSite(f.place("dusk"))
			f.questSite(f.place("dusk"))
			check("bells", "use:dawn", false)
			f.questSite(f.place("dawn"))
			check("bells", "use:vault_exit", true)
			if order == "bells first" {
				f.questSite(f.place("vault_exit"))
				claim("bells", "shaft")
				f.questSite(f.place("gateway"))
				check("queen", "use:vault_seal", false)
			}
			f.questSite(f.place("vault_seal"))
			f.questKill(f.foe("vault_belfry"))
			if order == "queen first" {
				check("bells", "use:vault_return", true)
				f.questSite(f.place("vault_return"))
				claim("bells", "shaft")
			} else {
				check("queen", "use:vault_return", true)
				f.questSite(f.place("vault_return"))
			}
			f.questSite(f.place("gateway"))
			check("queen", "use:vault_exit", true)
			f.questSite(f.place("vault_exit"))
			check("queen", "use:warden", true)
			claim("queen", "warden")
		})
	}
}

func TestHuntingGrounds(t *testing.T) {
	f := fresh(t)
	f.questItem("done:letter", 1)
	for i, want := range []string{"use:mill_span", "use:east_cut", "use:warden"} {
		got := ""
		for _, q := range f.frame(false).Quests {
			if q.ID == "watch" {
				got = q.Action
			}
		}
		if got != want {
			t.Fatalf("after %d kills routed to %q, want %q", i, got, want)
		}
		f.questItem("kill:bat", 1)
	}
	for _, q := range append(f.questBook[:len(f.questBook):len(f.questBook)], f.memories...) {
		if q.Alternate == "" {
			continue
		}
		for _, id := range []string{q.To, q.Alternate} {
			site := f.place(id)
			if _, shown := f.siteAction(site); shown {
				t.Fatal("spurious nearby action", id)
			}
			close := false
			for _, p := range f.world.Patrols {
				if "kill:"+p.Kind == q.Event && p.dist(site.point) < 8 && f.mesh.clear(p.point, site.point) {
					close = true
				}
			}
			if !close {
				t.Error("no patrol near search", id)
			}
		}
	}
}

func TestValePatrolChain(t *testing.T) {
	f := fresh(t)
	f.questItem("done:watch", 1)
	completed := 0
	for _, q := range f.questBook {
		if len(q.Patrols) == 0 {
			continue
		}
		accept := "quest:accept:" + q.ID
		f.warp(f.place("camp").point)
		if f.questAction(accept) {
			t.Fatal("remote acceptance", q.ID)
		}
		f.questKill(f.foe(q.Patrols[0]))
		f.warp(f.place(q.NPC).point)
		if !f.questAction(accept) || f.questAction(accept) || f.progress(q) != 0 {
			t.Fatal("acceptance", q.ID)
		}
		f.questKill(f.foe("mill_bat"))
		if f.progress(q) != 0 {
			t.Fatal("unrelated credit", q.ID)
		}
		for i := range q.Goal {
			if f.questAction("quest:" + q.ID) {
				t.Fatal("premature claim", q.ID)
			}
			f.questKill(f.foe(q.Patrols[i%len(q.Patrols)]))
		}
		before := f.Progress.XP
		xp := f.questXP(q.Level, q.XP)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) || f.Progress.XP != before+xp {
			t.Fatal("reward", q.ID)
		}
		completed++
	}
	if completed != 3 {
		t.Fatal(completed)
	}
}
