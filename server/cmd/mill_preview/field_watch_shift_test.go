package main

import (
	"strings"
	"testing"
)

func TestWatchShiftPaths(t *testing.T) {
	f := fresh(t)
	for _, s := range f.world.Sites {
		if s.Kind != "shift" {
			continue
		}
		start := f.story("alden").Start
		for _, p := range f.mesh.route(start, s.point) {
			if !f.mesh.clear(start, p) {
				t.Errorf("%s blocked at %v -> %v", s.ID, start, p)
			}
			start = p
		}
		if start.dist(s.point) > .01 {
			t.Errorf("%s unreachable at %v, got %v", s.ID, s.point, start)
		}
	}
}

func TestWatchShiftArc(t *testing.T) {
	f := fresh(t)
	host := f.place("shift_ivo")
	if _, ok := f.siteAction(host); ok {
		t.Fatal("Ivo available outside Kingfisher Weir")
	}
	f.Visiting = "alden"
	talk := func(id string) *councilCard {
		t.Helper()
		s := f.place(id)
		if _, ok := f.siteAction(s); !ok {
			t.Fatalf("no option for %s", id)
		}
		f.warp(s.point)
		f.useSite(id)
		f.interact()
		c := f.conversation()
		if c == nil || f.detourHost != id {
			t.Fatalf("no conversation for %s: %s", id, f.Progress.Message)
		}
		return c
	}
	choose := func(id string, n int) string {
		t.Helper()
		c := talk(id)
		if n >= len(c.Replies) {
			t.Fatalf("missing choice %d at %s: %+v", n, id, c)
		}
		action := "reply:" + c.Replies[n].ID
		f.reply(action)
		return action
	}
	check := func(id string, ready bool) {
		t.Helper()
		var frame fieldFrame
		f.watchFrame(&frame)
		if len(frame.Quests) == 0 {
			t.Fatal("empty watch journal")
		}
		row := frame.Quests[len(frame.Quests)-1]
		if row.ID != id || row.Ready != ready || row.Action == "" {
			t.Fatalf("wrong objective for %s: %+v", id, row)
		}
	}
	rations, flax := f.count("ration"), f.count("flax")
	check("shift_knots", false)
	choose(host.ID, 0)
	for _, site := range []string{host.ID, "shift_ropewalk"} {
		if c := talk(site); !strings.Contains(c.Clue, "Reed loop") || strings.Contains(c.Clue, "Second cord") {
			t.Fatalf("unexpected dock board at %s: %s", site, c.Clue)
		}
	}
	choose("shift_ropewalk", 0)
	if f.Marks["work:shift_knots"] != 0 || !strings.Contains(talk("shift_ropewalk").Question, "loop") {
		t.Fatal("wrong match must offer a hint")
	}
	stale := choose("shift_ropewalk", 1)
	f.reply(stale)
	if f.Marks["work:shift_knots"] != 1 {
		t.Fatal("stale answer advanced quest")
	}
	choose("shift_ropewalk", 0)
	if c := talk("shift_ropewalk"); !strings.Contains(c.Clue, "Second cord · Bell cross") || strings.Contains(c.Clue, "Two Reed loops") {
		t.Fatalf("unexpected cord evidence: %s", c.Clue)
	}
	choose("shift_ropewalk", 2)
	check("shift_knots", true)
	f.journalAction("pin:shift_knots")
	if frame := f.frame(false); f.journalView().Pinned != "shift_knots" || frame.guidance() != "shift_knots" {
		t.Fatal("watch quest cannot be pinned")
	}
	payout := choose(host.ID, 0)
	f.reply(payout)
	if f.Pinned == "shift_knots" {
		t.Fatal("completed quest still pinned")
	}
	if f.count("ration") != rations+2 || !f.done("shift_knots") {
		t.Fatal("missing or duplicate rations")
	}
	if len(talk(host.ID).Replies) != 0 {
		t.Fatal("level two quest available too soon")
	}
	f.Progress.XP = f.rules.Levels[2]
	f.Lineup[f.Leader] = "alden"
	choose(host.ID, 0)
	if c := talk(host.ID); !strings.Contains(c.Question, "River calendar") {
		t.Fatalf("missing calendar shortcut: %+v", c)
	}
	choose(host.ID, 1)
	choose("shift_apprentice", 2)
	check("shift_green", true)
	choose(host.ID, 0)
	if f.count("flax") != flax+3 {
		t.Fatal("missing flax")
	}
	choose(host.ID, 0)
	choose("shift_lantern", 0)
	for i, id := range []string{"shift_bat_1", "shift_bat_2"} {
		choose("shift_screen", 1-i)
		if f.watchBatActive(id) {
			t.Fatal("incorrect screen placement released bat")
		}
		choose("shift_screen", i)
		e := f.foe(id)
		if e == nil || e.HP <= 0 || !f.watchBatActive(id) {
			t.Fatalf("missing %s", id)
		}
		f.hit(e, f.Leader, e.MaxHP*2, "strike")
		if e.HP != 0 || f.watchBatActive(id) {
			t.Fatalf("bat not cleared %s", id)
		}
	}
	choose("shift_screen", 0)
	check("shift_signal", true)
	choose(host.ID, 0)
	if !f.done("shift_signal") || f.PaidQuests["shift_signal"].Name == "" {
		t.Fatal("missing watch roll entry")
	}
}

func TestWatchShiftBakery(t *testing.T) {
	f := fresh(t)
	f.Visiting = "alden"
	f.Lineup[f.Leader] = "rook"
	f.Studies = map[string]heroStudy{}
	f.questItem("done:shift_knots", 1)
	f.questItem("accepted:shift_green", 1)
	q, n := f.watchCurrent()
	if step := f.watchStep(q, n); step.Site != "shift_oven" {
		t.Fatalf("no unskilled path: %+v", step)
	}
	f.Studies["rook"] = heroStudy{Practice: map[string]int{"Farming": 1}}
	if step := f.watchStep(q, n); step.Site != f.watchShift.Host {
		t.Fatalf("missing practiced farmer shortcut: %+v", step)
	}
}

func TestWatchShiftReload(t *testing.T) {
	f, path := pilgrimWorld(t, 2048, "alden")
	f.Progress.XP = f.rules.Levels[2]
	f.questItem("done:shift_knots", 1)
	f.questItem("done:shift_green", 1)
	f.questItem("accepted:shift_signal", 1)
	q, _ := f.watchCurrent()
	for i, step := range q.Steps {
		if step.Bat == "" {
			continue
		}
		f.Marks["work:"+q.ID] = i
		f.prepareWatchBats()
		f.warp(f.place(step.Site).point)
		f.journalAction("pin:" + q.ID)
		e := f.foe(step.Bat)
		e.HP--
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g := testGame(t)
		g.chooseFounder = true
		loaded, err := g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		frame := loaded.frame(false)
		if !loaded.watchBatActive(step.Bat) || loaded.foe(step.Bat).HP != e.HP || frame.guidance() != q.ID {
			t.Fatalf("lost encounter on reload at %s, guidance %s", step.Bat, frame.guidance())
		}
		return
	}
	t.Fatal("missing rescue encounter")
}

func TestWatchShiftProof(t *testing.T) {
	f, path := pilgrimWorld(t, 2048, "alden")
	f.Progress.XP = f.rules.Levels[2]
	f.questItem("done:shift_knots", 1)
	f.questItem("accepted:shift_green", 1)
	f.questItem("work:shift_green", 1)
	f.journalAction("pin:shift_green")
	xp, flax := f.Progress.XP, f.count("flax")
	reply := func(site string, index int) string {
		t.Helper()
		f.warp(f.place(site).point)
		f.visitWatch(f.place(site))
		card := f.watchCard()
		if card == nil || index >= len(card.Replies) {
			t.Fatalf("missing evidence choices at %s", site)
		}
		action := "reply:" + card.Replies[index].ID
		f.reply(action)
		return action
	}
	check := func(site string, ready bool) {
		t.Helper()
		var frame fieldFrame
		f.watchFrame(&frame)
		row := frame.Quests[len(frame.Quests)-1]
		if row.ID != "shift_green" || row.Ready != ready || row.Action != "use:"+site || f.Progress.XP != xp || f.count("flax") != flax || f.Pinned != "shift_green" {
			t.Fatalf("unexpected progress at %s: %+v", site, row)
		}
		if ready && !strings.Contains(row.Description, "white lantern") {
			t.Fatal("Josa never identified the buyer")
		}
	}
	reload := func() {
		t.Helper()
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g := testGame(t)
		g.chooseFounder = true
		loaded, err := g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = loaded
	}
	wrong := reply("shift_apprentice", 0)
	reload()
	check("shift_oven", false)
	reply("shift_oven", 2)
	f.reply(wrong)
	check("shift_oven", false)
	jar := reply("shift_oven", 0)
	reload()
	check("shift_apprentice", false)
	reply("shift_apprentice", 1)
	f.reply(jar)
	check("shift_apprentice", false)
	reply("shift_apprentice", 2)
	check("shift_ivo", true)
	receipt := reply("shift_ivo", 0)
	f.reply(receipt)
	if !f.done("shift_green") || f.count("flax") != flax+3 || f.Progress.XP != xp+7 {
		t.Fatal("wrong payment after presenting the dated sample")
	}
}

func TestWatchShiftDive(t *testing.T) {
	f, _ := pilgrimWorld(t, 2048, "alden")
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	f.questItem("done:shift_knots", 1)
	f.questItem("done:shift_green", 1)
	f.questItem("accepted:shift_signal", 1)
	f.questItem("work:shift_signal", 3)
	site := f.place("shift_screen")
	f.warp(site.point.add(point{X: -2.55, Z: .7}))
	f.visitWatch(site)
	card := f.watchCard()
	if card == nil || len(card.Replies) != 2 {
		t.Fatal("Fen did not offer the second screen placement")
	}
	f.reply("reply:" + card.Replies[1].ID)
	id := "shift_bat_2"
	pulse(f, fieldCommand{Action: "engage:" + id})
	waitFor(t, f, func() bool { e := f.foe(id); return e != nil && liveBlast(e) })
	f = reloadOrders(t, f)
	i, e := f.liveFoe(id)
	if e == nil || !liveBlast(e) || f.frame(false).Enemies[i].CastWarning == "" || e.Remaining < 1.9 {
		t.Fatal("missing dive warning after reload")
	}
	for range 8 {
		pulse(f, fieldCommand{})
	}
	here := f.Progress.HP[0]
	exit := f.frame(false).Party[0].DodgeExit
	if exit == nil {
		t.Fatal("no reachable dodge after reading the warning")
	}
	ignored := copyCareer(t, f)
	waitFor(t, ignored, func() bool { return ignored.Progress.HP[0] < here })
	if ignored.Progress.HP[0] <= 0 || ignored.Progress.HP[0]*2 < here {
		t.Fatal("single missed dive too punishing", here, ignored.Progress.HP[0])
	}
	pulse(f, fieldCommand{Go: true, point: *exit})
	waitFor(t, f, func() bool { return e.Remaining <= 0 })
	if f.Progress.HP[0] != here || e.Stun <= 0 {
		t.Fatal("stepping clear did not punish the missed dive", here, f.Progress.HP[0], e.Stun)
	}
}
