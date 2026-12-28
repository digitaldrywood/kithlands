package main

import "testing"

func TestHearingPaths(t *testing.T) {
	f := fresh(t)
	f.hearingJobs().checkLocalPaths(t)
	if f.pendingHearing("vara") != nil {
		t.Fatal("hearing before Tor speaks")
	}
}
func TestHearingRecords(t *testing.T) {
	f := reloadOrders(t, contractParty(t, "vara"))
	f.questItem("done:testimony_mouth", 1)
	row := f.pendingWatch("vara")
	if row == nil || row.ID != "hearing_tube_test" || !row.Offer {
		t.Fatal("missing invitation", row)
	}
	pulse(f, fieldCommand{Action: row.Action})
	answer := localResponder(t, &f, "hearing_")
	answer("board", 0)
	answer("tube", 0)
	answer("cell", 0)
	if v := f.hearingState(); v.Fitted || !v.Carried {
		t.Fatal("reversed tube connected")
	}
	answer("cell", 1)
	answer("chair", 0)
	k := f.hearingSignal()
	f = reloadOrders(t, f)
	answer("cell", (k+1)%3)
	if f.Marks["hearing_repeated"] != 0 {
		t.Fatal("wrong answer accepted")
	}
	answer("cell", k)
	answer("board", 0)
	if !f.hearingState().Ivory {
		t.Fatal("missing ornament")
	}
	answer("board", 0)
	answer("accuser", 0)
	if f.hearingState().Sheets != 0 {
		t.Fatal("accepted false confession")
	}
	answer("accuser", 2)
	answer("mer", 1)
	answer("osa", 0)
	answer("board", 0)
	if f.Marks["hearing_word_found"] != 0 {
		t.Fatal("accepted wrong word")
	}
	answer("board", 1)
	n := len(f.Equipment)
	old := answer("board", 0)
	f.reply(old)
	if len(f.Equipment) != n+1 || f.PaidQuests["hearing_word"].GearID != f.Equipment[n].ID {
		t.Fatal("lost or repeated sash")
	}
}
func TestHearingReturn(t *testing.T) {
	for i, name := range []string{"live", "signed"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "vara"))
			for _, id := range []string{"testimony_mouth", "hearing_tube_test", "hearing_word"} {
				f.questItem("done:"+id, 1)
			}
			pulse(f, fieldCommand{Action: "story:visit:vara"})
			answer := localResponder(t, &f, "hearing_")
			answer("board", 0)
			answer("chair", 1-i)
			answer("chair", 1)
			if f.hearingState().Route != 0 {
				t.Fatal("route locked on reconsider")
			}
			answer("chair", i)
			answer("chair", 0)
			loc := []string{"accuser", "board"}[i]
			answer(loc, 1-i)
			if f.hearingState().Evidence != 0 {
				t.Fatal("unsound evidence admitted")
			}
			answer(loc, i)
			answer("cell", 0)
			pulse(f, fieldCommand{Action: "story:leave"})
			f = reloadOrders(t, f)
			row := f.pendingWatch("vara")
			if row == nil || row.Progress != "2 / 3 steps" {
				t.Fatal("lost deposition", row)
			}
			pulse(f, fieldCommand{Action: row.Action})
			f.journalAction("tracking:off")
			if f.hearingState().Route != i+1 {
				t.Fatal("changed deposition type")
			}
			answer("chair", 0)
			answer("seal", 2)
			if f.hearingState().Sealed {
				t.Fatal("sealed reversed meaning")
			}
			answer("seal", 1)
			answer("cell", 0)
			if f.hearingState().Open || !f.hearingState().Released {
				t.Fatal("missing Tor at hall")
			}
			answer("room", 0)
			answer("board", 0)
			f = reloadOrders(t, f)
			if !f.HideObjective || !f.hearingState().Open {
				t.Fatal("lost hearing room")
			}
			gold, xp := f.Gold, f.Progress.XP
			old := answer("room", 0)
			f.reply(old)
			c := f.hearingCard()
			if c == nil || c.Clue != f.hearing.Routes[i].Stories[1] || f.Gold != gold || f.Progress.XP != xp {
				t.Fatal("replayed story or payout")
			}
		})
	}
}
