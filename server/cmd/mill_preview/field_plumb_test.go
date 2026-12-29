package main

import (
	"strings"
	"testing"
)

func TestPlumbPaths(t *testing.T) {
	f := fresh(t)
	for _, id := range f.plumb.Mites {
		if f.foe(id) != nil {
			t.Fatal("stone mite emerged before the brace", id)
		}
	}
	for _, s := range f.world.Sites {
		if s.Kind != "plumb" {
			continue
		}
		if _, ok := f.plumbOption(s); ok {
			t.Fatal("council visible from another homeland", s.ID)
		}
		from := f.story("brin").Start
		for _, pt := range f.mesh.route(from, s.point) {
			if !f.mesh.clear(from, pt) {
				t.Errorf("blocked route to %s at %v", s.ID, from)
			}
			from = pt
		}
		if from.dist(s.point) > .01 {
			t.Errorf("unreachable council site %s at %v", s.ID, s.point)
		}
	}
}

func TestPlumbReturn(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "brin"))
	pulse(f, fieldCommand{Action: "story:visit:brin"})
	open := func(site string) *councilCard {
		t.Helper()
		s := f.place("plumb_" + site)
		f.warp(s.point)
		f.useSite(s.ID)
		f.interact()
		c := f.conversation()
		if c == nil || f.detourHost != s.ID {
			t.Fatalf("missing interaction at %s: %+v", site, c)
		}
		return c
	}
	answer := func(site string, index int) string {
		t.Helper()
		card := open(site)
		if index >= len(card.Replies) {
			t.Fatalf("missing response %d at %s: %+v", index, site, card)
		}
		cmd := "reply:" + card.Replies[index].ID
		f.reply(cmd)
		return cmd
	}
	answer("board", 0)
	old := answer("rope", 0)
	f.reply(old)
	if f.plumbState().Cups != 2 {
		t.Fatal("duplicate cup placement")
	}
	if _, ok := f.plumbOption(f.place("plumb_press")); ok {
		t.Fatal("press usable before all three cups")
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("brin")
	if row == nil || row.Progress != "1 / 3 cups" {
		t.Fatal("missing partial council job", row)
	}
	if v := pulse(f, fieldCommand{Action: row.Action}); v.Guidance != "plumb_cups" || v.QuestHosts["plumb_board"] != "active" || len(v.Path) != 0 {
		t.Fatal("camp reminder did not return to the cups", v.Message)
	}
	answer("pick", 0)
	answer("lamp", 0)
	answer("press", 0)
	affected := int(uint64(f.Seed) % 3)
	answer("press", (affected+1)%3)
	if f.Marks["plumb_diagram"] != 0 {
		t.Fatal("marked dry cup")
	}
	answer("press", affected)
	food := f.count("ration")
	old = answer("board", 0)
	f.reply(old)
	if f.count("ration") != food+2 || !strings.Contains(f.PaidQuests["plumb_cups"].Loot, "diagram") {
		t.Fatal("lost or doubled seat reward")
	}
	answer("board", 0)
	f.Leader = striker
	f.Studies = map[string]heroStudy{}
	if f.Lineup[striker] == "brin" || len(open("board").Replies) != 1 {
		t.Fatal("untrained visitor sensed the hollow")
	}
	f.Studies[f.Lineup[striker]] = heroStudy{Primaries: []string{"Mining"}}
	if len(open("board").Replies) != 2 {
		t.Fatal("Mining at zero practice did not grant sounding shortcut")
	}
	delete(f.Studies, f.Lineup[striker])
	answer("board", 0)
	for _, seat := range []string{"rope", "pick", "lamp"} {
		answer(seat, 0)
	}
	if f.plumbState().Trace != 0 {
		t.Fatal("public hammer bypassed the sill")
	}
	answer("sill", 0)
	if f.plumbState().Trace != 0 {
		t.Fatal("wrong seam advanced the trace")
	}
	answer("sill", 1)
	answer("joint", 0)
	answer("foot", 1)
	iron := f.count("iron")
	answer("board", 0)
	if f.count("iron") != iron+3 || !strings.Contains(f.PaidQuests["plumb_footing"].Loot, "chalk") {
		t.Fatal("lost chalk pouch or iron")
	}
	answer("board", 0)
	f.journalAction("tracking:off")
	f.warp(f.place("plumb_lever").point)
	quiet := func() bool {
		v := f.plumbState()
		return !v.Tremor && v.Window >= 4
	}
	waitFor(t, f, func() bool { return f.plumbState().Tremor })
	pull := answer("lever", 0)
	if card := f.plumbCard(); card == nil || len(card.Replies) != 1 || "reply:"+card.Replies[0].ID != pull {
		t.Fatal("tremor closed the lever")
	}
	if v := f.plumbState(); v.Hold != 0 || v.Braces != 0 {
		t.Fatal("lever moved during a tremor", v)
	}
	waitFor(t, f, func() bool { v := f.plumbState(); return !v.Tremor && v.Window > 0 && v.Window <= 1 })
	f.reply(pull)
	if f.plumbCard() == nil || f.plumbState().Hold > 0 {
		t.Fatal("late pull should leave the handle ready for another try")
	}
	waitFor(t, f, func() bool { return f.plumbState().Tremor })
	if v := f.plumbState(); v.Hold != 0 || v.Braces != 0 || f.foe("plumb_mite_1") != nil {
		t.Fatal("late hold survived a tremor", v)
	}
	waitFor(t, f, quiet)
	f.reply(pull)
	if f.plumbState().Hold <= 0 {
		t.Fatal("missing active brace")
	}
	f.warp(f.place("plumb_lamp").point)
	pulse(f, fieldCommand{})
	if f.Refill["plumb_lever"] != 0 {
		t.Fatal("continued to hold at a distance")
	}
	f.warp(f.place("plumb_lever").point)
	for i, id := range f.plumb.Mites {
		waitFor(t, f, quiet)
		answer("lever", 0)
		pulse(f, fieldCommand{})
		if i == 0 {
			remaining := f.plumbState().Hold
			f = reloadOrders(t, f)
			if remaining <= 0 || f.plumbState().Hold != remaining || !f.HideObjective {
				t.Fatal("reload changed a hold or enabled tracking")
			}
		}
		waitFor(t, f, func() bool { return f.foe(id) != nil })
		if v := f.plumbState(); v.Braces != i+1 || v.Mites != i || v.Settled || v.Hold > 0 || f.foe(f.plumb.Mites[1-i]) != nil {
			t.Fatal("invalid latch state", v)
		}
		enemy := f.foe(id)
		f.hit(enemy, f.Leader, enemy.MaxHP*2, "strike")
		if f.plumbState().Mites != i+1 {
			t.Fatal("missing mite defeat", id)
		}
	}
	if !f.plumbState().Settled || f.plumbState().Petition {
		t.Fatal("petition should be lying under the table")
	}
	answer("table", 0)
	answer("board", 0)
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	if next := f.pendingWatch("brin"); next == nil || next.ID != "quorum_sight" || !next.Offer || next.Level != 4 || f.frame(false).Plumb != nil {
		t.Fatal("expected level four invitation after plumb closed")
	}
	v := pulse(f, fieldCommand{Action: "story:visit:brin"})
	if v.Plumb == nil || !v.Plumb.Petition || !v.Plumb.Settled || v.Plumb.Window != 0 || v.QuestHosts["plumb_board"] != "" || !v.HideObjective {
		t.Fatal("council state lost on return", v.Message, v.Plumb)
	}
	if card := open("board"); !strings.Contains(card.Clue, "lodge hammer") {
		t.Fatal("Nim forgot the borrowed hammer after a return", card.Clue)
	}
}

func TestPlumbShaleBurst(t *testing.T) {
	f, _ := pilgrimWorld(t, 2048, "brin")
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	lever := f.place(f.plumb.Lever.Site)
	f.warp(lever.add(point{X: -1.06, Z: .25}))
	f.Marks["plumb_braces"] = 2
	f.Marks["plumb_defeated"] = 1
	id := f.plumb.Mites[1]
	f.prepareStoneMites()
	waitFor(t, f, func() bool { return f.foe(id) != nil && liveBlast(f.foe(id)) })
	for _, answer := range []string{"wait", "dodge", "guard"} {
		run := reloadOrders(t, f)
		i, e := run.liveFoe(id)
		v := run.frame(false)
		m := v.Party[0]
		if e == nil || e.Remaining < 2 || v.Enemies[i].CastWarning == "" || m.DodgeExit == nil || m.ImpactDamage <= 0 || m.ImpactLethal {
			t.Fatal("lost Ironback warning on reload", m.Impact, m.ImpactDamage, m.DodgeExit)
		}
		for range 8 {
			pulse(run, fieldCommand{})
		}
		cmd := fieldCommand{}
		switch answer {
		case "dodge":
			cmd = fieldCommand{Go: true, point: *m.DodgeExit}
		case "guard":
			cmd.Action = "guard"
		}
		hp := run.Progress.HP[0]
		pulse(run, cmd)
		waitFor(t, run, func() bool { return !liveBlast(e) })
		lost := hp - run.Progress.HP[0]
		if answer == "wait" && lost != m.ImpactDamage || answer == "dodge" && lost != 0 || answer == "guard" && (lost <= 0 || lost >= m.ImpactDamage) {
			t.Fatalf("%s at lever: lost %d HP, unguarded forecast %d", answer, lost, m.ImpactDamage)
		}
	}
}
