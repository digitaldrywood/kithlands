package main

import "testing"

func TestReedwayPaths(t *testing.T) {
	fresh(t).reedwayJobs().checkLocalPaths(t, "reedway_fish_1", "reedway_fish_2")
}
func TestReedwayReturn(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "oren"))
	pulse(f, fieldCommand{Action: "story:visit:oren"})
	answer := localResponder(t, &f, "reedway_")
	answer("board", 0)
	answer("willow", 1)
	if f.reedwayState().Porches != 0 {
		t.Fatal("wrong measurement accepted")
	}
	answer("willow", 2)
	answer("alder", 0)
	answer("board", 0)
	if f.Marks["reedway_report"] != 0 {
		t.Fatal("wrong neighbor blamed")
	}
	answer("board", 1)
	reeds := f.count("reed")
	old := answer("board", 0)
	f.reply(old)
	if f.count("reed") != reeds+3 {
		t.Fatal("lost or repeated porch reward")
	}
	answer("board", 0)
	f.Studies = map[string]heroStudy{}
	for i, id := range f.Lineup {
		if id != "" && id != "oren" && f.hero(id).Passive.Name != "Root lore" {
			f.Leader = i
			break
		}
	}
	if _, ok := f.reedwayOption(f.place("reedway_bank")); ok {
		t.Fatal("untrained visitor read living tips")
	}
	f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{"Herbalism"}}
	if _, ok := f.reedwayOption(f.place("reedway_bank")); !ok {
		t.Fatal("Herbalism could not read buds")
	}
	delete(f.Studies, f.Lineup[f.Leader])
	answer("hoop", 0)
	answer("bend", 0)
	if f.reedwayState().Tested != 0 {
		t.Fatal("dead wood counted as alive")
	}
	answer("bend", 1)
	answer("stone", 0)
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("oren")
	if row == nil || row.Progress != "2 / 3 tips" {
		t.Fatal("lost root measurements", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	if v := f.reedwayState(); v.Tested != 6 || v.Growing != 4 || !v.Hoop {
		t.Fatal("lost survey", v)
	}
	f.journalAction("tracking:off")
	answer("bank", 0)
	answer("trap", 0)
	moss := f.count("moss")
	answer("board", 0)
	if f.count("moss") != moss+2 {
		t.Fatal("missing plants")
	}
	answer("board", 0)
	for i, id := range f.reedway.Fish {
		old = answer("trap", 0)
		f.reply(old)
		waitFor(t, f, func() bool { return f.foe(id) != nil })
		if f.foe(f.reedway.Fish[1-i]) != nil {
			t.Fatal("second fish emerged too soon")
		}
		e := f.foe(id)
		f.hit(e, f.Leader, e.MaxHP*2, "strike")
		if f.reedwayState().Cleared != i+1 {
			t.Fatal("wrong fish count")
		}
	}
	answer("trap", 0)
	if f.reedwayState().Lifted {
		t.Fatal("shoot should catch on wicker")
	}
	answer("trap", 1)
	answer("board", 0)
	f = reloadOrders(t, f)
	v := f.frame(false)
	if v.Reedway == nil || !v.Reedway.Lifted || !v.Reedway.Stable || !v.HideObjective || v.QuestHosts["reedway_board"] != "" {
		t.Fatal("missing sapling trail", v.Reedway)
	}
}
