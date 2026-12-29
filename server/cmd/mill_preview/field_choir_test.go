package main

import "testing"

func TestChoirPaths(t *testing.T) {
	f := fresh(t)
	f.choirJobs().checkLocalPaths(t)
	if f.pendingChoir("fenn") != nil {
		t.Fatal("concert offered before grate closed")
	}
}

func TestChoirSurge(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "fenn"))
	f.questItem("done:conch_crabs", 1)
	row := f.pendingWatch("fenn")
	if row == nil || row.ID != "choir_room" || !row.Offer {
		t.Fatal("no choir invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	say := localResponder(t, &f, "choir_")
	say("board", 0)
	q := int(uint64(f.Seed) % 3)
	say("gauge", (q+1)%3)
	if f.choirState().Reserve != 0 {
		t.Fatal("incorrect reading accepted")
	}
	say("gauge", q)
	say("bell", 2)
	if f.choirState().Singers != 0 {
		t.Fatal("wrong entrance")
	}
	old := say("pipe", 2)
	f.reply(old)
	say("bass", 0)
	say("bell", 1)
	if f.choirState().Singers != 7 {
		t.Fatal("lost a singer")
	}
	n := len(f.Equipment)
	old = say("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.Equipment[n].Slot != "cloak" {
		t.Fatal("brooch missing or duplicated")
	}
	say("board", 0)
	empty := f.choirState().Empty
	say("bellows", empty%3)
	if f.choirState().Shelter != "" {
		t.Fatal("wrong pulse count")
	}
	old = say("bellows", empty-1)
	f.Elapsed += f.choir.Surge
	f.tickChoir()
	if f.choirState().Ribs != 0 || f.choirState().Shelter != "" {
		t.Fatal("unsafe chamber")
	}
	say("bellows", empty-1)
	f.Elapsed += f.choir.Slide
	f = reloadOrders(t, f)
	v := f.choirState()
	if v.Slide != 1 || v.Surge <= 0 || v.Safe {
		t.Fatal("lost surge after reload", v)
	}
	f.warp(f.place(v.Shelter).point)
	f.Elapsed += v.Surge
	f.tickChoir()
	f.tickChoir()
	f.reply(old)
	if f.choirState().Ribs != 1 || f.choirState().Shelter != "" {
		t.Fatal("missing or repeated pulse")
	}
}

func TestChoirRecital(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "fenn"))
	for _, id := range []string{"conch_crabs", "choir_room", "choir_glass"} {
		f.questItem("done:"+id, 1)
	}
	pulse(f, fieldCommand{Action: "story:visit:fenn"})
	say := localResponder(t, &f, "choir_")
	say("board", 0)
	say("fork", 0)
	say("fork", 1)
	if f.choirVenue() != nil {
		t.Fatal("reconsideration sealed collar")
	}
	say("fork", 1)
	say("fork", 0)
	say("hall", 2)
	say("hall", 1)
	if f.choirState().Bar != 0 {
		t.Fatal("wrong cue did not reset")
	}
	say("hall", 2)
	pulse(f, fieldCommand{Action: "story:leave"})
	f = reloadOrders(t, f)
	row := f.pendingWatch("fenn")
	if row == nil || row.Progress != "1 / 4 bars" {
		t.Fatal("lost verse", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	if _, ok := f.choirOption(f.place("choir_stage")); ok {
		t.Fatal("unselected stage active")
	}
	say("hall", 0)
	say("hall", 2)
	say("hall", 1)
	if _, ok := f.choirOption(f.place("choir_top")); ok {
		t.Fatal("stairs open before payment")
	}
	say("board", 0)
	f = reloadOrders(t, f)
	f.Elapsed = 0
	for range 2 {
		f.Elapsed += f.choir.Interval
		v := f.choirState()
		if !v.Open || v.Venue != 2 || v.Voice != 3 || v.Lyric == "" {
			t.Fatal("no recurring verse", v)
		}
	}
}

func TestChoirValve(t *testing.T) {
	for _, mode := range []string{"vent", "hold-first"} {
		t.Run(mode, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "fenn"))
			f.questItem("done:conch_crabs", 1)
			f.questItem("done:choir_room", 1)
			pulse(f, fieldCommand{Action: "story:visit:fenn"})
			say := localResponder(t, &f, "choir_")
			say("board", 0)
			crystal := f.choir.Crystal
			start := f.count(crystal)
			vents := 0
			for i := range 3 {
				say("bellows", f.choirState().Empty-1)
				s := f.place(f.choirState().Shelter)
				f.warp(s.point)
				f.visitChoir(s)
				if _, ok := f.siteAction(s); ok || f.choirState().Ribs != i {
					t.Fatal("valve opened before baffle seated")
				}
				f.Elapsed += f.choir.Slide
				f = reloadOrders(t, f)
				if o, ok := f.siteAction(s); !ok || o.Label != f.choir.Valve || f.choirState().Valve == "" {
					t.Fatal("valve unavailable after reload", o, f.choirState())
				}
				for _, id := range f.choir.Shelters {
					if id != s.ID {
						f.visitChoir(f.place(id))
					}
				}
				if f.choirState().Ribs != i {
					t.Fatal("wrong shell vented")
				}
				if mode == "hold-first" && i == 0 {
					f.Elapsed += f.choirState().Surge
					f.visitChoir(s)
					f.tickChoir()
				} else {
					f.useSite(s.ID)
					f.interact()
					vents++
				}
				f = reloadOrders(t, f)
				f.useSite(s.ID)
				f.interact()
				f.Elapsed += f.choir.Surge
				f.tickChoir()
				if v := f.choirState(); v.Ribs != i+1 || v.Valve != "" || f.Marks["choir_vents"] != vents || f.count(crystal) != start {
					t.Fatal("rib or crystal credit before turn-in", v, vents, f.Marks["choir_vents"])
				}
			}
			old := say("board", 0)
			f = reloadOrders(t, f)
			f.reply(old)
			if !f.done("choir_glass") || f.count(crystal) != start+vents/3 {
				t.Fatal("unexpected spare crystal count", f.count(crystal)-start)
			}
		})
	}
}
