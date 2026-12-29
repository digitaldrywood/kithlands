package main

import (
	"math/bits"
	"slices"
	"strings"
	"testing"
)

func TestAssayPaths(t *testing.T) { fresh(t).assayJobs().checkLocalPaths(t, "assay_scavenger") }
func TestAssayReturn(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "sol"))
	pulse(f, fieldCommand{Action: "story:visit:sol"})
	answer := localResponder(t, &f, "assay_")
	answer("board", 0)
	answer("rack", 0)
	for i := 0; i < 5; i++ {
		old := answer("basin", 0)
		f.reply(old)
		if i == 2 {
			f = reloadOrders(t, f)
		}
		v := f.assayState()
		if v.Tested != (1<<(i+1))-1 || v.Floating&^v.Tested != 0 {
			t.Fatal("premature reading", v)
		}
		side := (v.Floating >> i) & 1
		answer("basin", 1-side)
		if f.Marks["assay_sorted"] != i {
			t.Fatal("incorrect sort")
		}
		answer("basin", side)
	}
	if v := f.assayState(); v.SetAside != v.Floating || bits.OnesCount(uint(v.SetAside)) != 2 {
		t.Fatal("wrong stamped pieces", v)
	}
	answer("board", 0)
	rations := f.count("ration")
	old := answer("board", 0)
	f.reply(old)
	if f.count("ration") != rations+2 {
		t.Fatal("lost or duplicated payment")
	}
	answer("board", 0)
	f.Studies = map[string]heroStudy{}
	for i, id := range f.Lineup {
		if id != "" && id != "sol" {
			f.Leader = i
			break
		}
	}
	if _, ok := f.assayOption(f.place("assay_stove")); ok {
		t.Fatal("untrained visitor handled hot cup")
	}
	answer("tray", 0)
	answer("stove", 0)
	if f.assayState().WarmLeft < f.assay.Insulated-1 {
		t.Fatal("tray failed to insulate")
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("sol")
	if row == nil || row.Progress != "Wax clear" {
		t.Fatal("lost cup", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	f.journalAction("tracking:off")
	f.Elapsed += f.assay.Insulated
	if _, ok := f.assayOption(f.place("assay_seal")); ok {
		t.Fatal("cold wax usable")
	}
	answer("stove", 0)
	answer("seal", 0)
	if f.assayState().Exposed {
		t.Fatal("wrong die accepted")
	}
	answer("seal", 1)
	filings := f.count("filings")
	answer("board", 0)
	if f.count("filings") != filings+2 {
		t.Fatal("missing filings")
	}
	answer("board", 0)
	answer("gong", 0)
	if f.assayState().Rung {
		t.Fatal("hammered coin rang")
	}
	answer("gong", 1)
	waitFor(t, f, func() bool { return f.foe("assay_scavenger") != nil })
	e := f.foe("assay_scavenger")
	f.hit(e, f.Leader, e.MaxHP*2, "strike")
	if !f.assayState().Defeated || f.assayState().Recovered {
		t.Fatal("gold requires pickup")
	}
	answer("cache", 0)
	answer("board", 0)
	f = reloadOrders(t, f)
	v := f.frame(false)
	if v.Assay == nil || !v.Assay.Returned || !v.Assay.Recovered || !v.HideObjective || v.QuestHosts["assay_board"] != "" {
		t.Fatal("missing gold at table", v.Assay)
	}
}

func TestAssayRail(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "sol"))
	pulse(f, fieldCommand{Action: "story:visit:sol"})
	say := localResponder(t, &f, "assay_")
	say("board", 0)
	say("rack", 0)
	lower := say("basin", 1)
	f.reply(lower)
	f.journalAction("tracking:off")
	for side := range 2 {
		card := f.assayCard()
		if card == nil || len(card.Replies) != 3-side {
			t.Fatal("unexpected rail", card)
		}
		rim, _, _ := strings.Cut(card.Clue, "\n")
		correct := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.Contains(rim, a.Label) })
		if correct < 0 {
			t.Fatal("no rising tag", card.Clue)
		}
		cmd := "reply:" + card.Replies[correct].ID
		f.reply("reply:" + card.Replies[(correct+1)%len(card.Replies)].ID)
		if bits.OnesCount(uint(f.assayState().SetAside)) != side {
			t.Fatal("accepted a sunken tag")
		}
		f = reloadOrders(t, f)
		f.useSite("assay_basin")
		f.interact()
		if c := f.assayCard(); c == nil || !strings.Contains(c.Question, "sank") || !f.HideObjective {
			t.Fatal("lost retry", side)
		}
		f.reply(cmd)
		f.reply(cmd)
		if bits.OnesCount(uint(f.assayState().SetAside)) != side+1 {
			t.Fatal("stale tag selection")
		}
	}
	v := f.assayState()
	if v.SetAside != v.Floating || f.Marks["assay_sorted"] != 5 {
		t.Fatal("invalid rack", v)
	}
	say("board", 0)
	rations := f.count("ration")
	pay := say("board", 0)
	earned := f.Progress.XP
	f.reply(pay)
	if f.count("ration") != rations+2 || f.Progress.XP != earned {
		t.Fatal("duplicate rack payment")
	}
}
