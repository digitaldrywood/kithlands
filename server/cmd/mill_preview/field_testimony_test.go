package main

import "testing"

func TestTestimonyPaths(t *testing.T) { fresh(t).testimonyJobs().checkLocalPaths(t, "testimony_echo") }
func TestTestimonyReturn(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "vara"))
	pulse(f, fieldCommand{Action: "story:visit:vara"})
	answer := localResponder(t, &f, "testimony_")
	answer("board", 0)
	old := answer("steps", 0)
	f.reply(old)
	if f.testimonyState().Guards != 2 {
		t.Fatal("duplicate account")
	}
	answer("arch", 0)
	answer("mirror", 0)
	pulse(f, fieldCommand{})
	remaining := f.testimonyState().Delay
	f = reloadOrders(t, f)
	if remaining <= 0 || f.testimonyState().Delay != remaining {
		t.Fatal("mirror delay lost")
	}
	waitFor(t, f, func() bool { return f.testimonyState().Heard })
	answer("mirror", 0)
	if f.Marks["testimony_compared"] != 0 {
		t.Fatal("false charge accepted")
	}
	answer("mirror", 1)
	water := f.count("water")
	old = answer("board", 0)
	f.reply(old)
	if f.count("water") != water+2 {
		t.Fatal("lost pin reward or duplicate payment")
	}
	answer("board", 0)
	answer("mirror", 0)
	f.Studies = map[string]heroStudy{}
	for i, id := range f.Lineup {
		if id != "" && id != "vara" {
			f.Leader = i
			break
		}
	}
	if _, ok := f.testimonyOption(f.place("testimony_mirror")); ok {
		t.Fatal("untrained focus")
	}
	f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{"Weaving"}}
	if _, ok := f.testimonyOption(f.place("testimony_mirror")); !ok {
		t.Fatal("Weaving unavailable")
	}
	delete(f.Studies, f.Lineup[f.Leader])
	answer("loom", 0)
	if f.testimonyState().Fixed {
		t.Fatal("folded print usable")
	}
	answer("loom", 1)
	answer("dais", 1)
	if f.testimonyState().Masks != 0 {
		t.Fatal("wrong mask accepted")
	}
	answer("dais", 0)
	answer("cell", 1)
	answer("board", 0)
	answer("board", 0)
	answer("mirror", 1)
	answer("mirror", 2)
	if f.testimonyState().Exposed || f.testimonyState().Angle != 3 {
		t.Fatal("wrong direction released echo")
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("vara")
	if row == nil {
		t.Fatal("lost mirror objective")
	}
	pulse(f, fieldCommand{Action: row.Action})
	if v := f.testimonyState(); v.Angle != 3 || v.Masks != 3 || !v.Fixed {
		t.Fatal("lost evidence", v)
	}
	f.journalAction("tracking:off")
	answer("mirror", 0)
	answer("mirror", 0)
	answer("mirror", 2)
	waitFor(t, f, func() bool { return f.foe("testimony_echo") != nil })
	e := f.foe("testimony_echo")
	f.hit(e, f.Leader, e.MaxHP*2, "strike")
	if !f.testimonyState().Quiet || f.testimonyState().Freed {
		t.Fatal("Tor must speak")
	}
	answer("cell", 0)
	answer("board", 0)
	f = reloadOrders(t, f)
	v := f.frame(false)
	if v.Testimony == nil || !v.Testimony.Quiet || !v.Testimony.Freed || !v.HideObjective || v.QuestHosts["testimony_board"] != "" {
		t.Fatal("missing testimony", v.Testimony)
	}
}
