package main

import (
	"strings"
	"testing"
)

func TestConchPaths(t *testing.T) {
	f := fresh(t)
	for _, crab := range f.conch.Crabs {
		id := crab.ID
		if f.foe(id) != nil {
			t.Fatal("snapclaw emerged before the note", id)
		}
	}
	for _, s := range f.world.Sites {
		if s.Kind != "conch" {
			continue
		}
		if _, ok := f.conchOption(s); ok {
			t.Fatal("concert visible from another homeland", s.ID)
		}
		from := f.story("fenn").Start
		for _, pt := range f.mesh.route(from, s.point) {
			if !f.mesh.clear(from, pt) {
				t.Errorf("blocked route to %s at %v", s.ID, from)
			}
			from = pt
		}
		if from.dist(s.point) > .01 {
			t.Errorf("unreachable concert site %s at %v", s.ID, s.point)
		}
	}
}

func TestConchReturn(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "fenn"))
	pulse(f, fieldCommand{Action: "story:visit:fenn"})
	open := func(site string) *councilCard {
		t.Helper()
		s := f.place("conch_" + site)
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
	answer("pearl", 0)
	f.warp(f.place("conch_board").point)
	pulse(f, fieldCommand{})
	if v := f.conchState(); v.Holding != "" || v.Tested != 0 {
		t.Fatal("remote pressure reading", v)
	}
	answer("spiral", 0)
	pulse(f, fieldCommand{})
	remaining := f.conchState().Hold
	f = reloadOrders(t, f)
	if remaining <= 0 || f.conchState().Hold != remaining {
		t.Fatal("hold changed during reload")
	}
	waitFor(t, f, func() bool { return f.conchState().Tested == 4 })
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("fenn")
	if row == nil || row.Progress != "1 / 3 doors" {
		t.Fatal("missing pressure report", row)
	}
	if v := pulse(f, fieldCommand{Action: row.Action}); v.Guidance != "conch_whistle" || v.QuestHosts["conch_board"] != "active" || len(v.Path) != 0 {
		t.Fatal("failed to resume pressure testing", v.Message)
	}
	for _, door := range []string{"fan", "pearl"} {
		answer(door, 0)
		waitFor(t, f, func() bool { return f.conchState().Holding == "" })
	}
	answer("fan", 0)
	if v := f.conchState(); v.Marked != 0 || v.Inward != 5 {
		t.Fatal("outward door marked", v)
	}
	answer("pearl", 0)
	answer("spiral", 0)
	reeds := f.count("reed")
	old := answer("board", 0)
	f.reply(old)
	if f.count("reed") != reeds+3 || !strings.Contains(f.PaidQuests["conch_whistle"].Loot, "gauge") {
		t.Fatal("lost or repeated gauge reward")
	}
	if card := open("board"); !strings.Contains(card.Clue, "Pearl door (northwest)") || !strings.Contains(card.Clue, "Spiral door (southeast)") || strings.Contains(card.Clue, "Fan door") {
		t.Fatal("Pip lost the marked doors", card.Clue)
	}
	answer("board", 0)
	f.Studies = map[string]heroStudy{}
	for i, id := range f.Lineup {
		if id != "fenn" && id != "" && f.hero(id).Passive.Profession != "Alchemy" {
			f.Leader = i
			break
		}
	}
	answer("pearl", 0)
	site := f.place("conch_pearl")
	if _, ok := f.conchOption(site); ok {
		t.Fatal("untrained visitor inspected gauge directly")
	}
	f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{"Alchemy"}}
	if _, ok := f.conchOption(site); !ok {
		t.Fatal("Alchemy at zero practice could not inspect gauge")
	}
	delete(f.Studies, f.Lineup[f.Leader])
	k := f.conchBandIndex()
	answer("tank", (k+1)%3)
	if f.Marks["conch_identified"] != 0 {
		t.Fatal("wrong gas accepted")
	}
	answer("tank", k)
	answer("plume", 0)
	if f.conchState().Traced != 0 {
		t.Fatal("followed rising bubbles")
	}
	answer("plume", 1)
	f.journalAction("tracking:off")
	choice := conchCurrent(f.conchState().Shape, open("eddy"))
	if choice < 0 {
		t.Fatal("no matching current")
	}
	f.reply("reply:conch:conch_bubbles:conch_eddy:trace:1:0")
	if f.conchState().Traced != 1 {
		t.Fatal("an old westward reply advanced the fork")
	}
	answer("eddy", (choice+1)%3)
	f = reloadOrders(t, f)
	if f.conchState().Traced != 1 || !f.HideObjective || !strings.Contains(open("eddy").Question, "doubles back") {
		t.Fatal("lost the current after reloading")
	}
	answer("eddy", choice)
	answer("shell", (k+1)%3)
	if f.conchState().Note != "" {
		t.Fatal("wrong note unlocked the concert")
	}
	answer("shell", k)
	crystals := f.count("crystal")
	answer("board", 0)
	if f.count("crystal") != crystals+2 {
		t.Fatal("missing crystals")
	}
	answer("board", 0)
	f.journalAction("tracking:off")
	for i := range f.conch.Crabs {
		old = answer("shell", k)
		f.reply(old)
		id := f.conch.Crabs[i].ID
		waitFor(t, f, func() bool { return f.foe(id) != nil })
		if f.foe(f.conch.Crabs[1-i].ID) != nil || f.natives[id] == nil || f.natives[id].habitat.Motion != "surge" {
			t.Fatal("incorrect snapclaw release", id)
		}
		enemy := f.foe(id)
		f.hit(enemy, f.Leader, enemy.MaxHP*2, "strike")
		if f.conchState().Cleared != i+1 {
			t.Fatal("snapclaw still blocking the grate")
		}
	}
	answer("grate", 0)
	if f.conchState().Sealed {
		t.Fatal("grate pinned over a chip")
	}
	answer("grate", 1)
	answer("board", 0)
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	v := pulse(f, fieldCommand{Action: "story:visit:fenn"})
	if v.Conch == nil || !v.Conch.Singing || !v.Conch.Sealed || v.QuestHosts["conch_board"] != "" || !v.HideObjective {
		t.Fatal("concert state lost", v.Conch)
	}
	shell := f.place("conch_shell")
	f.warp(shell.point)
	f.visitConch(shell)
	if len(f.events) == 0 || f.events[len(f.events)-1].Kind != "conch_note" || f.events[len(f.events)-1].Label != v.Conch.Note {
		t.Fatal("concert shell silent")
	}
}
