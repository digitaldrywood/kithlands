package main

import (
	"strings"
	"testing"
)

func TestAshNurseryPaths(t *testing.T) {
	f := fresh(t)
	for _, s := range f.world.Sites {
		if s.Kind != "nursery" {
			continue
		}
		if _, ok := f.nurseryOption(s); ok {
			t.Fatal("nursery available outside the orchard", s.ID)
		}
		start := f.story("rook").Start
		for _, p := range f.mesh.route(start, s.point) {
			if !f.mesh.clear(start, p) {
				t.Errorf("blocked on route to %s from %v to %v", s.ID, start, p)
			}
			start = p
		}
		if start.dist(s.point) > .01 {
			t.Errorf("%s unreachable at %v, got %v", s.ID, s.point, start)
		}
	}
}

func TestAshNurseryParty(t *testing.T) {
	f := contractParty(t, "rook")
	c := &campaign{t: t, f: reloadOrders(t, f), walkQuests: true, low: 100}
	c.tick("")
	c.turn("story:visit:rook")
	c.turn("tracking:off")
	pilotNursery(c)
	c.turn("story:leave")
	c.f = reloadOrders(t, c.f)
	c.tick("")
	if c.v.Nursery != nil || c.f.pendingNursery("rook") != nil {
		t.Fatal("nursery state leaked out of the orchard")
	}
	c.turn("story:visit:rook")
	if c.v.Nursery == nil || !c.v.Nursery.Knocks || !c.v.Nursery.Quiet || c.v.Nursery.Tapped != 7 || !c.v.HideObjective {
		t.Fatal("lost nursery repairs or tracking setting")
	}
}

func TestAshNurseryPuzzles(t *testing.T) {
	f := contractParty(t, "rook")
	f.Studies = map[string]heroStudy{}
	f = reloadOrders(t, f)
	pulse(f, fieldCommand{Action: "story:visit:rook"})
	respond := func(site string, index int) string {
		t.Helper()
		s := f.place("nursery_" + site)
		f.warp(s.point)
		f.useSite(s.ID)
		f.interact()
		c := f.conversation()
		if c == nil || index >= len(c.Replies) || f.detourHost != s.ID {
			t.Fatalf("bad interaction %s: %+v", site, c)
		}
		action := "reply:" + c.Replies[index].ID
		f.reply(action)
		return action
	}
	respond("tray", 0)
	blue := f.place("nursery_blue")
	tone := f.nursery.Tones[f.nurseryTone(1)]
	if o, ok := f.nurseryOption(blue); !ok || strings.Contains(o.Label, tone.Name) {
		t.Fatal("an untested shell must not announce the sound", o)
	}
	action := respond("blue", 0)
	f.reply(action)
	if f.nurseryState().Tapped != 2 || f.Marks["work:nursery_knock"] != 0 {
		t.Fatal("repeated shell tap advanced the count")
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("rook")
	if row == nil || row.Progress != "1 / 3 shells" || !strings.Contains(row.Description, "Blue shell") {
		t.Fatal("lost sound notes", row)
	}
	if v := pulse(f, fieldCommand{Action: row.Action}); v.Visiting != "rook" || v.Guidance != "nursery_knock" || v.QuestHosts["nursery_tray"] != "active" {
		t.Fatal("failed to resume at the nursery", v.Message)
	}
	if o, ok := f.nurseryOption(blue); !ok || !strings.Contains(o.Label, tone.Name) {
		t.Fatal("lost the blue shell sound on return", o)
	}
	replay := respond("blue", 0)
	if replay == action || f.nurseryState().Tapped != 2 || !strings.Contains(f.Progress.Message, tone.Line) {
		t.Fatal("listening again should repeat the same sound without changing progress")
	}
	respond("red", 0)
	respond("ochre", 0)
	sample, wrong := "", ""
	for i, color := range []string{"ochre", "blue", "red"} {
		if f.nurseryTone(i) == 0 {
			sample = color
		} else {
			wrong = color
		}
	}
	f.reply(replay)
	for i, shell := range f.nursery.Shells {
		if o, ok := f.nurseryOption(f.place(shell.Site)); !ok || !strings.Contains(o.Label, f.nursery.Tones[f.nurseryTone(i)].Name) {
			t.Fatal("missing sound before wrapping", shell.Site, o)
		}
	}
	respond(wrong, 0)
	if f.nurseryState().Sample != "" {
		t.Fatal("wrong half accepted")
	}
	respond(sample, 0)
	water := f.count("water")
	payout := respond("tray", 0)
	f.reply(payout)
	if f.count("water") != water+2 || !strings.Contains(f.PaidQuests["nursery_knock"].Loot, "fork") {
		t.Fatal("missing or doubled water or tuning fork")
	}
	respond("tray", 0)
	f.Leader = tank
	if f.Lineup[tank] == "rook" || f.nurseryHeat() {
		t.Fatal("untrained visitor used Coal heart")
	}
	if f.Studies == nil {
		f.Studies = make(map[string]heroStudy)
	}
	f.Studies[f.Lineup[tank]] = heroStudy{Primaries: []string{"Blacksmithing"}}
	if !f.nurseryHeat() {
		t.Fatal("trained smith could not work copper")
	}
	delete(f.Studies, f.Lineup[tank])
	respond("brazier", 0)
	if f.Marks["work:nursery_seam"] != 0 {
		t.Fatal("overheated strip accepted")
	}
	respond("brazier", 1)
	respond("cradle", 0)
	respond("pipe", 1)
	if f.Marks["work:nursery_seam"] != 2 {
		t.Fatal("mirrored stamp was accepted")
	}
	respond("pipe", 2)
	respond("pipe", 0)
	iron := f.count("iron")
	respond("tray", 0)
	if f.count("iron") != iron+2 || !strings.Contains(f.PaidQuests["nursery_seam"].Loot, "rubbing") {
		t.Fatal("missing iron or stamp rubbing")
	}
	respond("tray", 0)
	respond("tiles", 1)
	respond("south", 1)
	if f.nurseryState().Tiles != 2 {
		t.Fatal("wrong orientation lost a tile")
	}
	respond("south", 0)
	f = reloadOrders(t, f)
	if v := f.nurseryState(); v.Tiles != 1 || !v.South || v.North || v.Newt != "south" {
		t.Fatalf("lost partial valve puzzle %+v", v)
	}
	if _, ok := f.nurseryOption(f.place("nursery_drain")); ok {
		t.Fatal("drain unblocked early")
	}
	respond("north", 1)
	respond("drain", 0)
	if f.nurseryState().Quiet {
		t.Fatal("newt escaped with blocked exit")
	}
	respond("drain", 1)
	respond("cradle", 0)
	if f.nurseryState().Knocks {
		t.Fatal("wrong rhythm woke the shell")
	}
	respond("cradle", 2)
	respond("tray", 0)
	if !f.done("nursery_wall") || f.nurseryState().Newt != "gone" {
		t.Fatal("newt still trapped")
	}
}
