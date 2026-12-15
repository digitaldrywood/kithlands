package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fallenCompany(t *testing.T) *fieldSession {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	f.graveyards = true
	pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	pulse(f, fieldCommand{Action: "story:leave"})
	e := f.foe("ravens")
	f.warp(e.add(point{X: -1.5}))
	waitFor(t, f, f.departed)
	return f
}

func TestGraveyardWalk(t *testing.T) {
	f := fallenCompany(t)
	path := filepath.Join(t.TempDir(), "test.json")
	reload := func() {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := f.game.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		next.graveyards = true
		f = next
	}
	reload()
	if dir := os.Getenv("KITHLANDS_FALLEN_DIR"); dir != "" {
		out, err := os.MkdirTemp(dir, "fallen-*")
		if err != nil {
			t.Fatal(err)
		}
		if err = f.save(filepath.Join(out, "fallen.json")); err != nil {
			t.Fatal(err)
		}
		t.Log(out)
	}
	body := f.anchor()
	v := pulse(f, fieldCommand{Action: "retreat", DX: 1})
	if v.Afterlife.Stage != "fallen" || v.Party[0].HP != 0 || v.Combat || f.anchor() != body {
		t.Fatal("not fallen", v.Message)
	}
	v = pulse(f, fieldCommand{Action: "recovery:release"})
	if v.Afterlife.Stage != "spirit" || f.anchor() != f.rules.Spawn {
		t.Fatal("missing spirit", v.Message)
	}
	reload()
	pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if !f.departed() {
		t.Fatal("reclaimed from afar")
	}
	pulse(f, fieldCommand{Action: "loot-auto:on"})
	if f.AutoLoot {
		t.Fatal("accepted an ordinary command while dead")
	}
	pulse(f, fieldCommand{Action: "recovery:walk"})
	if len(f.path) == 0 {
		t.Fatal("no path")
	}
	pulse(f, fieldCommand{DX: 1})
	if len(f.path) != 0 {
		t.Fatal("did not override")
	}
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	v = pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if v.Afterlife != nil || v.Party[0].HP != v.Party[0].MaxHP || f.anchor().dist(body) > 3 {
		t.Fatal("failed to reclaim", v.Message)
	}
}

func TestGraveyardRevive(t *testing.T) {
	f := fallenCompany(t)
	v := pulse(f, fieldCommand{Action: "recovery:revive"})
	if v.Afterlife.Stage != "weak" || v.Afterlife.Remaining != weaknessDuration || f.anchor() != f.rules.Spawn {
		t.Fatal("not revived at camp", v.Message)
	}
	path := filepath.Join(t.TempDir(), "weak.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if next.Afterlife.Stage != "weak" || next.Afterlife.Remaining != weaknessDuration {
		t.Fatal("lost weakness")
	}
	damage := func(f *fieldSession) int {
		e := f.foe("ravens")
		before := e.HP
		f.hit(e, 0, 10, "link")
		return before - e.HP
	}
	if damage(f) != 8 {
		t.Fatal("weakness did not apply")
	}
	pulse(next, fieldCommand{})
	next.Afterlife.Remaining = .1
	v = pulse(next, fieldCommand{})
	if v.Afterlife != nil || damage(next) != 10 {
		t.Fatal("weakness did not end")
	}
}

func TestGraveyardHomeland(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		f := fresh(t)
		f.graveyards = true
		pulse(f, fieldCommand{Action: "story:" + d.ID})
		playChapter(t, f, d, 0)
		e := f.foe(d.stepID(1))
		f.warp(e.point)
		if !f.hurt(e, 0, 5000, false) || !f.departed() {
			t.Fatal("expected graveyard", d.ID)
		}
		v := pulse(f, fieldCommand{Action: "recovery:release"})
		if f.anchor() != d.Start || f.Chapters[d.ID] != 1 || v.Story.ID != d.ID {
			t.Fatal("lost starter", d.ID, v.Message)
		}
		pulse(f, fieldCommand{Action: "recovery:walk"})
		waitFor(t, f, f.canReclaim)
	}
}

func TestGraveyardParty(t *testing.T) {
	f, _ := belfryTrial(t, 6)
	e := f.foe("ravens")
	f.warp(e.point)
	f.graveyards = true
	for i := range 3 {
		wiped := f.hurt(e, f.Leader, 5000, true)
		if wiped != (i == 2) || f.departed() != wiped {
			t.Fatal("expected only full wipe to release", i)
		}
	}
	pulse(f, fieldCommand{Action: "recovery:release"})
	v := pulse(f, fieldCommand{Action: "recovery:revive"})
	for _, m := range v.Party {
		if m.HP != m.MaxHP || m.point != f.rules.Spawn {
			t.Fatal("failed to restore party", m)
		}
	}
}

func TestGraveyardDisconnected(t *testing.T) {
	f, e := belfryTrial(t, 6)
	f.graveyards = true
	for range 3 {
		f.hurt(e, f.Leader, 5000, true)
	}
	if f.departed() || f.anchor() != f.rules.Spawn || f.Progress.HP[f.Leader] == 0 {
		t.Fatal("stranded after an instance wipe")
	}
}

func TestGraveyardGrace(t *testing.T) {
	f := fallenCompany(t)
	pulse(f, fieldCommand{Action: "recovery:release"})
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	v := pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if v.Afterlife != nil || v.ReturningGrace != 5 || v.Combat {
		t.Fatal("missing grace", v.Message)
	}
	enemyHP := f.foe("ravens").HP
	for range 20 {
		pulse(f, fieldCommand{})
	}
	path := filepath.Join(t.TempDir(), "protected.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.game.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v = pulse(next, fieldCommand{Init: true})
	if v.ReturningGrace < 2.99 || v.ReturningGrace > 3.01 {
		t.Fatal("protection reset on reload", v.ReturningGrace)
	}
	for range 29 {
		v = pulse(next, fieldCommand{})
	}
	if v.Combat || v.ReturningGrace <= 0 || next.foe("ravens").HP != enemyHP || v.Party[0].HP != v.Party[0].MaxHP {
		t.Fatal("unprotected", v.Message, v.ReturningGrace)
	}
	pulse(next, fieldCommand{})
	v = pulse(next, fieldCommand{})
	if !v.Combat || v.ReturningGrace != 0 {
		t.Fatal("patrol failed to reengage", v.Message)
	}
	for _, cmd := range []fieldCommand{{Target: "ravens"}, {Action: "engage:ravens"}, {Action: "slash"}, {Action: "use:mint"}} {
		restored, err := f.game.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		restored.dirty = false
		v = pulse(restored, cmd)
		if v.ReturningGrace != 0 || !restored.dirty {
			t.Fatal("command kept protection", cmd)
		}
	}
	before := f.anchor()
	v = pulse(f, fieldCommand{DX: -1})
	if v.ReturningGrace == 0 || before == f.anchor() {
		t.Fatal("movement cancelled grace")
	}
	f.ReturningGrace = 6
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err = f.game.newField(fieldShared, path); err == nil {
		t.Fatal("invalid timer accepted")
	}
}
