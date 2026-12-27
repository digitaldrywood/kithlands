package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func checkTravelReward(t *testing.T, f *fieldSession, id, benefit, status string) {
	t.Helper()
	c := f.conversation()
	if c == nil || c.Errand == nil || c.Errand.Status != status || strings.Count(c.Errand.Item, benefit) != 1 {
		t.Fatalf("missing or repeated %s on %s", benefit, id)
	}
	if status != "done" {
		return
	}
	paid := f.PaidQuests[id]
	if paid.Loot != c.Errand.Item || len(f.Recent) == 0 || f.Recent[0] != paid {
		t.Fatalf("travel receipt %v differs from %s", paid, c.Errand.Item)
	}
	rows := []journalEntry{{ID: id, Done: true}}
	f.paidRewards(rows)
	if rows[0].Reward != paid.summary() {
		t.Fatalf("journal %q differs from receipt %q", rows[0].Reward, paid.summary())
	}
	old := paid
	old.Loot = "Legacy prize"
	f.PaidQuests[id] = old
	f.paidRewards(rows)
	if !strings.Contains(rows[0].Reward, old.Loot) || strings.Count(rows[0].Reward, benefit) != 1 || f.PaidQuests[id] != old {
		t.Fatalf("lost historical reward %s", rows[0].Reward)
	}
	f.PaidQuests[id] = paid
}

func checkCrossingLit(t *testing.T, f *fieldSession, want []string) {
	t.Helper()
	if got := f.frame(false).CrossingLit; !slices.Equal(got, want) {
		t.Fatalf("crossing lit %v, want %v", got, want)
	}
}

func TestCrossingKeeperSignals(t *testing.T) {
	for i, cue := range []string{"toll_shards", "toll", "toll_final"} {
		for _, interrupt := range []bool{false, true} {
			f := marchingTrio(t)
			checkPhaseSignal(t, f, f.tollKeeper(), f.wild.Crossing.Keeper.Phases[i], cue, interrupt)
		}
	}
}

func TestHuntPhaseSignals(t *testing.T) {
	for id, target := range fresh(t).economy.Hunts.bySite {
		for _, phase := range target.Phases {
			t.Run(phase.Name, func(t *testing.T) {
				if phase.Release == "" {
					t.Fatal("no release effect")
				}
				for _, interrupt := range []bool{false, true} {
					f := marchingTrio(t)
					f.callQuarry(id)
					checkPhaseSignal(t, f, f.foe(id), phase, phase.Release, interrupt)
				}
			})
		}
	}
}

func checkPhaseSignal(t *testing.T, f *fieldSession, e *foeState, phase fieldPhase, cue string, interrupt bool) {
	t.Helper()
	e.disengage()
	e.Returning, e.Chasing = false, true
	f.warpInFormation(e.point.add(point{Z: 1.3}))

	e.Cast, e.Remaining, e.Radius = phase.Name, phase.Windup, phase.Radius
	e.AOEX, e.AOEZ = f.anchor().X, f.anchor().Z
	e.HP = e.MaxHP / 4
	view := f.frame(false)
	index := slices.IndexFunc(view.Enemies, func(v fieldEnemy) bool { return v.ID == e.ID })
	if index < 0 || view.Enemies[index].WindupCue != cue {
		t.Fatalf("missing %s warning for %s", cue, phase.Name)
	}
	f.events = nil
	if interrupt {
		f.resolveCast("interrupt", e)
		if e.HP <= 0 || liveBlast(e) {
			t.Fatalf("expected a living, interrupted opponent during %s", phase.Name)
		}
	}
	foe := slices.IndexFunc(f.Foes, func(v foeState) bool { return v.ID == e.ID })
	f.advanceFoe(foe, phase.Windup)
	count := 0
	for _, ev := range f.events {
		if ev.Kind != "rupture" || ev.Actor != e.ID {
			continue
		}
		count++
		if ev.Label != cue || ev.X != view.Enemies[index].AOEX || ev.Z != view.Enemies[index].AOEZ || ev.Radius != phase.Radius {
			t.Fatalf("wrong release for %s: %+v", phase.Name, ev)
		}
	}
	if count > 1 || (count == 0) != interrupt {
		t.Fatalf("%s interrupted=%v releases=%d", phase.Name, interrupt, count)
	}
}

func TestCrossingFixtures(t *testing.T) {
	dir := os.Getenv("KITHLANDS_RELAY_SAVES")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) > 0 {
		t.Fatalf("expected empty relay directory %s: %v", dir, err)
	}
	f := marchingTrio(t)
	f.Seed = 2048
	f.Progress.XP = f.rules.Levels[6]
	f.rest(&f.Progress)
	f.journalAction("guide:seen")
	title := f.wild.Crossing
	f.questItem("accepted:"+title.ID, 1)
	f.Pinned = title.ID
	for i := range f.Foes {
		if f.Foes[i].ID != title.Guardian {
			f.Foes[i].HP, f.Foes[i].Respawn = 0, 600
		}
	}
	var lit []string
	export := func(id string, leader int, formation string) {
		t.Helper()
		pulse(f, fieldCommand{Leader: &leader, Formation: formation})
		f.warpInFormation(f.place(id).point.add(point{Z: 1.15}))
		path := filepath.Join(dir, id+".json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = next
		v := pulse(f, fieldCommand{})
		if !slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == id }) {
			t.Fatalf("missing interaction at %s: %v", id, v.Nearby)
		}
		checkCrossingLit(t, f, lit)
		use(t, f, id)
		lit = append(lit, id)
		checkCrossingLit(t, f, lit)
	}
	for i, s := range title.Shrines {
		export(s.Site, i, s.Formation)
	}
	for _, s := range f.song() {
		export(s.Note, 0, "spread")
	}
}

func TestCrossingSequence(t *testing.T) {
	f := fresh(t)
	title := f.wild.Crossing
	if f.crossingAvailable(title.Shrines[0].Site) || f.tollKeeper().HP > 0 {
		t.Fatal("crossing before recruitment")
	}
	f.unlock("rook")
	f.unlock("mira")
	first := title.Shrines[0]
	for _, gap := range []float64{2, 1.8} {
		f.warp(f.place(first.Site).point.add(point{0, gap}))
		shown := slices.ContainsFunc(f.frame(false).Nearby, func(o fieldOption) bool { return o.ID == first.Site })
		if shown != (gap < 1.9) || shown == f.remoteQuestAction("use:"+first.Site) {
			t.Fatalf("interaction prompt at %.1f metres: %v", gap, shown)
		}
	}
	pulse(f, fieldCommand{Formation: first.Formation})
	use(t, f, first.Site)
	if c := f.conversation(); c == nil || c.Selected != title.ID || c.Errand.Status != "offer" || f.Marks[readings] != 0 {
		t.Fatal("missing shrine offer or credited without consent")
	}
	checkTravelReward(t, f, title.ID, "two shortcuts", "offer")
	accept := "reply:accept:" + title.ID
	f.reply("reply:complete:" + title.ID)
	f.warp(f.place(title.Seal).point)
	f.reply(accept)
	if f.Marks["accepted:"+title.ID] != 0 || f.Marks[passage] != 0 {
		t.Fatal("accepted remotely or completed at first shrine")
	}
	f.warp(f.place(first.Site).point)
	use(t, f, first.Site)
	pulse(f, fieldCommand{Action: accept})
	f.reply(accept)
	if f.Marks["accepted:"+title.ID] != 1 || f.Marks[readings] != 0 || f.Pinned != title.ID {
		t.Fatal("accept must pin once without reading a shrine")
	}
	var lit []string
	checkCrossingLit(t, f, lit)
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
		lit = append(lit, s.Site)
		checkCrossingLit(t, f, lit)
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
	checkCrossingLit(t, f, lit)
	for seed := 1; seed <= 6; seed++ {
		f.Seed = int64(seed)
		order := f.song()
		for _, i := range []int{0, 2} {
			f.warp(f.place(order[i].Note).point)
			use(t, f, order[i].Note)
			if i == 0 {
				checkCrossingLit(t, f, append(slices.Clone(lit), order[i].Note))
			} else {
				checkCrossingLit(t, f, lit)
			}
		}
		if f.Marks[bells] != 0 || f.tollKeeper().HP != 0 {
			t.Fatal("incorrect song opened passage", seed)
		}
	}
	for i, s := range f.song() {
		f.warp(f.place(s.Note).point)
		use(t, f, s.Note)
		lit = append(lit, s.Note)
		checkCrossingLit(t, f, lit)
		if i == 1 {
			f = reloadOrders(t, f)
			checkCrossingLit(t, f, lit)
			f.Progress.Size, f.Leader = 1, 0
			checkCrossingLit(t, f, lit)
			f.Progress.Size = 3
		}
	}
	if f.tollKeeper().HP <= 0 {
		t.Fatal("correct notes did not wake the keeper")
	}
	checkGuardianPrompt(t, f, title.Seal, title.Title, f.tollKeeper())
	keeper := f.tollKeeper()
	keeper.HP, keeper.Respawn = 0, 12.5
	var frame fieldFrame
	f.crossingFrame(&frame)
	if frame.Quests[0].Objective != keeper.Name+" returns in 13s" {
		t.Fatal("missing keeper countdown", frame.Quests[0].Objective)
	}
	f.visitCrossing(title.Seal)
	if f.Marks[passage] > 0 {
		t.Fatal("bypassed guardian")
	}
}

func (p *pilgrimage) crossingJourney() {
	t := p.f.wild.Crossing
	p.route("pin:"+t.ID, "roads", t.Shrines[0].Site, "reply:accept:"+t.ID)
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
	lead := 0
	p.v = pulse(p.f, fieldCommand{Leader: &lead, Formation: "spread"})
	p.ticks++
	p.actions++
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
	p.turn("reply:complete:" + t.ID)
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
	complete := "reply:complete:" + tDef.ID
	g.warp(g.place(tDef.Seal).point)
	g.reply(complete)
	use(t, g, tDef.Seal)
	if c := g.conversation(); c == nil || c.Errand.Status != "ready" || g.Marks[passage] != 0 || g.Gold != before {
		t.Fatal("missing local turn-in or automatic payment")
	}
	g.warp(g.place(tDef.Shrines[0].Site).point)
	g.reply(complete)
	if g.Marks[passage] != 0 || g.Gold != before {
		t.Fatal("remote turn-in")
	}
	g.warp(g.place(tDef.Seal).point)
	use(t, g, tDef.Seal)
	checkTravelReward(t, g, tDef.ID, "two shortcuts", "ready")
	pulse(g, fieldCommand{Action: complete})
	checkTravelReward(t, g, tDef.ID, "two shortcuts", "done")
	g.reply(complete)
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
