package main

import (
	"fmt"
	"slices"
)

const (
	mereFirst  = 13
	mereSort   = 14
	mereRace   = 16
	merePool   = "shelf_pool"
	mereFinish = "shelf_mere"
	mereTrade  = "shelf:counter"
	mereStart  = "shelf:cork"
	mereWinner = "shelf:race"
)

type shelfMere struct {
	Source, Give, Win    string
	Rank, Seconds, Prize int
	Water                shoalRule
	Night                []string
	Offers               []tallowOffer
}

func (f *fieldSession) checkMere() error {
	a := &f.secondToll.shelf.Mere
	node := f.economy.Nodes[a.Source]
	w := a.Water
	if node.Profession != "Fishing" || f.place(merePool).Kind != "fish" || f.place("shelf_lodge").Kind != "rest" || f.place("shelf_stove").Kind != "cook" || a.Give == "" || a.Rank < 2 || len(a.Night) != 2 || slices.Contains(a.Night, "") || len(a.Offers) != 2 || a.Seconds <= 0 || a.Prize <= 0 || a.Win == "" {
		return fmt.Errorf("missing Lantern Mere services")
	}
	if w.Name == "" || len(w.Pulls) < 3 || w.Marks < 1 || w.Marks > len(w.Pulls) || w.Land < 1 || w.ReleaseXP < 1 || slices.ContainsFunc(w.Pulls, func(p int) bool { return p < -2 || p > 2 }) {
		return fmt.Errorf("missing Lantern Mere fishing rules")
	}
	for _, o := range a.Offers {
		if m := f.material(o.Gift); o.Item != node.Item || o.Line == "" || m.ID == "" || m.Value >= f.material(node.Item).Value {
			return fmt.Errorf("bad offer at Lantern Mere")
		}
	}
	f.economy.Nodes[merePool] = node
	f.economy.Husbandry.Waters[merePool] = w
	return nil
}

func (f *fieldSession) mereSpare() int {
	node := f.economy.Nodes[merePool]
	if f.tradeLevel(node.Profession) < f.secondToll.shelf.Mere.Rank {
		return 0
	}
	return max(0, f.count(node.Item)-f.ingredientClaims().needed(node.Item))
}

func (f *fieldSession) mereDetails(i int, q *questDef) {
	d := &f.secondToll.shelf.Mere
	if i == mereFirst {
		q.Description += " " + d.Night[f.shoalIndex(shelfNight)]
	}
	if i == mereRace && f.Marks[mereTrade] != 0 {
		q.Benefit = d.Offers[f.shoalIndex(mereTrade)].Line
		if f.Marks[mereWinner] != 0 {
			q.ReadyLine = d.Win
			q.Gold += d.Prize
		}
		q.Coda = q.ReadyLine + " " + q.Benefit
	}
}

func (f *fieldSession) raceCork(n, k int) {
	if n == 0 {
		f.Marks[mereStart] = 1 + int(f.Elapsed*1000)
		return
	}
	if n == 1 {
		start := f.Marks[mereStart]
		if ms := 1 + int(f.Elapsed*1000) - start; start > 0 && ms >= 0 && ms <= 1000*f.secondToll.shelf.Mere.Seconds {
			f.Marks[mereWinner] = 1
		}
		delete(f.Marks, mereStart)
		return
	}
	f.Marks[mereTrade] = k + 1
}
