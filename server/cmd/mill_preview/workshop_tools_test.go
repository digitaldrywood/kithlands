package main

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

func TestWorkshopToolTransactions(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	f.Gold = 10000
	for _, y := range f.economy.Exchange.Works.Yards {
		offer := func() toolCard { return f.toolFrame(y, "market", false) }
		if offer().Lot != nil {
			t.Fatal("untrained tool")
		}
		f.Trades[y.Process.Profession] = 5
		key := y.toolMark()
		c := offer()
		if c.Lot == nil {
			t.Fatal("missing offer", c)
		}
		before := f.Gold
		f.Gold--
		f.commerce(c.Lot.Command)
		f.Gold++
		f.warp(f.place("camp").point)
		f.commerce(c.Lot.Command)
		if f.Marks[key] != 0 {
			t.Fatal("stale or remote installation")
		}
		f.warp(f.place("market").point)
		f.commerce(c.Lot.Command)
		f.commerce(c.Lot.Command)
		if f.Marks[key] != 1 || f.Gold != before-y.Tool.Price || offer().Lot != nil {
			t.Fatal("double payment")
		}
		for _, id := range y.Tool.Resources {
			if f.toolYield(id) != y.Tool.Quantity {
				t.Fatal("missing harvest bonus", id)
			}
		}
		f.Marks[y.key()] = 2
		due := f.Elapsed + float64(y.Interval)
		f.Refill[y.key()] = due
		wallet, stock := f.Gold, maps.Clone(f.Goods)
		f.practice(y.Export.Profession, 1)
		due -= float64(f.economy.Exchange.Works.PracticeSeconds)
		if f.Refill[y.key()] != due {
			t.Fatal("profession practice did not advance shift")
		}
		// Overshooting resets only the two gauges. Replaying an old move,
		// switching merchants or waiting past the deadline cannot earn a reward.
		for i := 0; i < 12; i++ {
			m := offer().Moves[0].Command
			f.commerce(m)
			revision := f.Marks[key]
			f.commerce(m)
			if f.Marks[key] != revision {
				t.Fatal("repeated move")
			}
			if slices.Equal(offer().Current, []int{0, 0}) {
				break
			}
		}
		if !slices.Equal(offer().Current, []int{0, 0}) || due != f.Refill[y.key()] {
			t.Fatal("wrong overshoot")
		}
		initial := offer()
		f.commerce(initial.Moves[0].Command)
		checkpoint := offer()
		file := filepath.Join(t.TempDir(), "shift.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		loaded, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		f = loaded
		f.Foes = nil
		if !slices.Equal(offer().Current, checkpoint.Current) || !slices.Equal(offer().Target, initial.Target) || !slices.Equal(offer().Moves, checkpoint.Moves) {
			t.Fatal("changed on reload")
		}
		for range 4 {
			now := offer()
			if len(now.Moves) == 0 {
				break
			}
			f.commerce(now.Moves[dialMove(now)].Command)
		}
		if f.Refill[y.key()] > f.Elapsed || len(offer().Moves) != 0 || f.Gold != wallet || !maps.Equal(f.Goods, stock) {
			t.Fatal("wrong completion", y.Name)
		}
		f.Refill[y.key()] = f.Elapsed + 10
		f.Marks[y.key()]++
		m := offer().Moves[0].Command
		f.warp(f.place("shop_alden").point)
		f.commerce(m)
		f.warp(f.place("market").point)
		f.commerce(initial.Moves[0].Command)
		if !slices.Equal(offer().Current, []int{0, 0}) {
			t.Fatal("old shift accepted")
		}
		f.Elapsed += 12
		before = f.Marks[key]
		f.commerce(m)
		if f.Marks[key] != before {
			t.Fatal("expired command accepted")
		}
	}
}

func TestWorkshopHarvest(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	y := f.economy.Exchange.Works.Yards[0]
	f.Marks = map[string]int{y.toolMark(): 1}
	f.warp(f.place("fern").point)
	use(t, f, "fern")
	if f.count("fern") != 1+y.Tool.Quantity {
		t.Fatal("tool did not apply at field node")
	}
	f.warp(f.place("farm").point)
	f.Beds["farm"] = farmBed{ID: "pumpkin"}
	use(t, f, "farm")
	if f.count("pumpkin") != f.seed("pumpkin").Yield+y.Tool.Quantity {
		t.Fatal("tool did not apply in garden")
	}
}
func TestWorkshopValidation(t *testing.T) {
	f := fresh(t)
	y := &f.economy.Exchange.Works.Yards[0]
	y.Tool.Moves[0] = y.Tool.Moves[1]
	if f.checkTools() == nil {
		t.Fatal("accepted ambiguous gauges")
	}
}
