package main

import (
	"path/filepath"
	"testing"
)

func TestCoachSealReview(t *testing.T) {
	f := fresh(t)
	f.questItem("done:drovers", 1)
	f.warp(f.place("shaft").point)
	if !f.questAction("quest:accept:levy") {
		t.Fatal("missing toll quest")
	}
	for range 3 {
		f.questKill(f.foe("archer"))
		f.questKill(f.foe("watch"))
	}
	gold := f.Gold
	open := func() {
		t.Helper()
		if !f.openQuestHost("shaft") || f.hostCard().Replies[0].ID != "review_clue:levy" {
			t.Fatal("missing fare review")
		}
	}
	open()
	f.reply("reply:complete:levy")
	f.reply("reply:forfeit:levy")
	f.reply("reply:review_clue:levy")
	f.reply("reply:review_clue:levy")
	if f.done("levy") || f.Gold != gold || f.hostCard().Replies[0].ID != "forfeit:levy" {
		t.Fatal("review must leave the quest open")
	}
	open()
	f.reply("reply:forfeit:levy")
	if f.done("levy") {
		t.Fatal("stale confirmation after reopening")
	}
	f.reply("reply:review_clue:levy")
	f.reply("reply:forfeit:levy")
	if !f.done("levy") || f.Gold != gold+36 {
		t.Fatal("explicit refusal should pay only the base reward")
	}
}

func TestCoachSeal(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("camp").point)
	f.Gold = 100
	f.questItem("route:brine", 99)
	base := f.frame(false).Coaches[0]
	stale, price := base.ticket(false)
	f.questItem("done:levy", 1)
	if f.frame(false).Coaches[0] != base {
		t.Fatal("discount without evidence")
	}
	delete(f.Marks, "done:levy")
	f.questItem("picked:levy:evidence", 1)
	if f.frame(false).Coaches[0] != base {
		t.Fatal("discount before handoff")
	}
	f.questItem("done:levy", 1)
	f = reloadOrders(t, f)
	start := f.anchor()
	f.boardCoach(stale)
	if f.Gold != 100 || f.anchor() != start {
		t.Fatal("accepted stale full fare")
	}
	row := f.frame(false).Coaches[0]
	if row.Fare != price-3 || row.Pass != base.Pass || row.Discount != 3 {
		t.Fatal("incorrect fare after handoff", row)
	}
	fare, cost := row.ticket(false)
	f.Gold = cost
	f.boardCoach(fare)
	if f.Gold != 0 || f.anchor() == start {
		t.Fatal("could not ride with exact discounted fare")
	}
	f.warp(f.place("inn").point)
	f.questItem("coach:brine", 1)
	pass := f.frame(false).Coaches[0]
	if !pass.Paid || pass.Discount != 0 {
		t.Fatal("discount on prepaid route")
	}
}

func TestCoachTickets(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("camp").point)
	f.Gold = 2000
	for i, r := range f.wild.Coaches {
		dest, ok := f.coachDestination(r.Region)
		if !ok {
			t.Fatal(r.Region)
		}
		start := f.anchor()
		gold := f.Gold
		fare, price := r.ticket(false)
		f.boardCoach(fare)
		if f.anchor() != start || f.Gold != gold {
			t.Fatal("bypassed quest", fare)
		}
		if r.Region == "sun" {
			f.questItem(deltaDone, 1)
		} else {
			f.questItem("route:"+r.Region, 99)
		}
		routes := f.frame(false).Coaches
		if got := len(routes); got != i+1 {
			t.Fatal("missing coach", r.Region, got)
		}
		if routes[i].LandingZ != dest.Z {
			t.Fatal("wrong destination chart", routes[i])
		}
		f.boardCoach(fare + "0")
		f.Foes[0].Chasing = true
		f.boardCoach(fare)
		f.Foes[0].Chasing = false
		if f.anchor() != start || f.Gold != gold {
			t.Fatal("stale or combat payment")
		}
		f.Gold = price - 1
		f.boardCoach(fare)
		if f.anchor() != start || f.Gold != price-1 {
			t.Fatal("short fare")
		}
		f.Gold = gold
		f.boardCoach(fare)
		f.boardCoach(fare)
		if f.anchor() != dest || f.Gold != gold-price {
			t.Fatal("ticket charge", fare, f.anchor(), f.Gold)
		}
		f.warp(f.place("inn").point)
		pass, buy := r.ticket(true)
		f.boardCoach(pass)
		if f.anchor() != dest || f.Gold != gold-price-buy {
			t.Fatal("pass purchase")
		}
		f.warp(start)
	}
	path := filepath.Join(t.TempDir(), "bookings.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := g.frame(false)
	if len(v.Coaches) != len(f.wild.Coaches) {
		t.Fatal("lost passes")
	}
	for _, r := range v.Coaches {
		if !r.Paid {
			t.Fatal("lost pass", r.Region)
		}
		g.boardCoach(r.Region + ":ride")
		dest, _ := g.coachDestination(r.Region)
		if g.anchor() != dest || g.Gold != f.Gold {
			t.Fatal("paid twice")
		}
		g.warp(f.anchor())
	}
}
