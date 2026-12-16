package main

import (
	"path/filepath"
	"testing"
)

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
