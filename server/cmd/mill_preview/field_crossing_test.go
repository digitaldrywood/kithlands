package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestCrossingSequence(t *testing.T) {
	f := fresh(t)
	title := f.wild.Crossing
	if f.crossingAvailable(title.Shrines[0].Site) || f.tollKeeper().HP > 0 {
		t.Fatal("crossing before recruitment")
	}
	f.unlock("rook")
	f.unlock("mira")
	for i, s := range title.Shrines {
		f.warp(f.place(s.Site).point)
		if i > 0 {
			pulse(f, fieldCommand{Formation: s.Formation})
			use(t, f, s.Site)
			if f.Marks[readings] != i {
				t.Fatal("repeat witness")
			}
		}
		pulse(f, fieldCommand{Leader: &i, Formation: title.Shrines[(i+1)%3].Formation})
		use(t, f, s.Site)
		if f.Marks[readings] != i {
			t.Fatal("wrong formation")
		}
		pulse(f, fieldCommand{Formation: s.Formation})
		use(t, f, s.Site)
		if f.Marks[readings] != i+1 {
			t.Fatal("read failed")
		}
	}
	file := filepath.Join(t.TempDir(), "road.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	if next.song() != f.song() || next.Marks[readings] != 3 || next.tollKeeper().HP != 0 {
		t.Fatal("lost clues")
	}
	f = next
	for seed := 1; seed <= 6; seed++ {
		f.Seed = int64(seed)
		order := f.song()
		for _, i := range []int{0, 2} {
			f.warp(f.place(order[i].Note).point)
			use(t, f, order[i].Note)
		}
		if f.Marks[bells] != 0 || f.tollKeeper().HP != 0 {
			t.Fatal("incorrect song opened passage", seed)
		}
	}
	for _, s := range f.song() {
		f.warp(f.place(s.Note).point)
		use(t, f, s.Note)
	}
	if f.tollKeeper().HP <= 0 {
		t.Fatal("correct notes did not wake the keeper")
	}
	f.visitCrossing(title.Seal)
	if f.Marks[passage] > 0 {
		t.Fatal("bypassed guardian")
	}
}

func (p *pilgrimage) crossingJourney() {
	t := p.f.wild.Crossing
	p.route("pin:"+t.ID, "roads")
	for i, s := range t.Shrines {
		leader := i
		p.v = pulse(p.f, fieldCommand{Leader: &leader, Formation: s.Formation})
		p.ticks++
		p.actions++
		p.visit(s.Site)
		if p.f.Marks[readings] != i+1 || p.f.Marks["witness:"+p.f.Lineup[i]] != i+1 {
			p.fail("missed shrine " + s.Site)
		}
		p.checkpoint(s.Region + " witness")
	}
	p.visit(t.Map)
	song := p.f.song()
	p.route(song[0].Note, song[2].Note)
	if p.f.Marks[bells] != 0 {
		p.fail("failed to retry")
	}
	p.route(song[0].Note, song[1].Note)
	p.checkpoint("Second note")
	p.visit(song[2].Note)
	p.checkpoint("The Toll Collector")
	p.visit(t.Seal)
	for range 200 {
		if p.f.Marks["guardian:"+t.Guardian] == 1 {
			break
		}
		if p.v.Combat {
			p.fight()
		} else {
			p.turn("engage:" + t.Guardian)
		}
	}
	if p.f.Marks["guardian:"+t.Guardian] != 1 {
		p.fail("keeper still awake")
	}
	if p.f.Marks[passage] == 0 {
		p.visit(t.Seal)
	}
	if p.f.Marks[passage] != 1 || p.f.Pinned != "" {
		p.fail("seal still closed")
	}
	p.checkpoint("Ferry released")
	p.visit("relay_gate_peak")
	if !p.f.near(p.f.place("relay_gate_coast")) {
		p.fail("shortcut closed")
	}
	p.visit("brine_back")
	if !p.f.near(p.f.place("roads")) || !slices.Contains(p.v.Available, "relay_gate_peak") {
		p.fail("lost route home")
	}
	p.checkpoint("Home by the fifth crossing")
}

func TestCrossingLegacyAndPassage(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.rest(&f.Progress)
	tDef := f.wild.Crossing
	// A pre-crossing patrol list ends before the newly appended guardian.
	f.Foes = slices.DeleteFunc(f.Foes, func(e foeState) bool { return e.ID == tDef.Guardian })
	path := filepath.Join(t.TempDir(), "old.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.tollKeeper() == nil || g.tollKeeper().HP != 0 || len(g.Foes) != len(g.world.Patrols) {
		t.Fatal("old patrols not reconciled")
	}
	g.questItem(readings, 3)
	g.questItem(bells, 3)
	g.questKill(g.tollKeeper())
	before := g.Gold
	g.visitCrossing(tDef.Seal)
	g.visitCrossing(tDef.Seal)
	if g.Marks[passage] != 1 || g.Gold != before+tDef.Gold || len(g.Equipment) != 1 {
		t.Fatal("bad ferry reward")
	}
	if err = g.save(path); err != nil {
		t.Fatal(err)
	}
	h, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	for from, to := range tDef.Gates {
		h.warp(h.place(from).point)
		use(t, h, from)
		if !h.near(h.place(to)) || h.tollKeeper().HP != 0 {
			t.Fatal("lost crossing after reload", from)
		}
	}
}
