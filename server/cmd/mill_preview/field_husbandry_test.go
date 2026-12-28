package main

import (
	"math/bits"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

func lineChoice(r lineRun, w shoalRule) string {
	if r.Step >= len(w.Pulls) {
		if r.Marks >= w.Marks {
			return "b"
		}
		return ""
	}
	for _, key := range []string{"a", "b"} {
		x := r
		x.Tension += w.Pulls[(x.Step+x.Offset)%len(w.Pulls)]
		if key == "a" {
			x.Tension += 2
		} else {
			x.Tension -= 2
		}
		if x.Tension <= 0 || x.Tension >= 8 {
			continue
		}
		if x.Tension >= 3 && x.Tension <= 5 {
			x.Marks++
		}
		x.Step++
		if lineChoice(x, w) != "" {
			return key
		}
	}
	return ""
}

func plotChoice(wet int) int {
	for mask := 1; mask <= allWatered; mask++ {
		board := wet
		for i := range 9 {
			if mask&(1<<i) != 0 {
				board ^= sluice(i)
			}
		}
		if board == allWatered {
			return bits.TrailingZeros(uint(mask))
		}
	}
	return -1
}

func TestFieldHusbandry(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for id, w := range f.economy.Husbandry.Waters {
		for i := range w.Pulls {
			if lineChoice(lineRun{Offset: i, Tension: 4}, w) == "" {
				t.Fatal("unwinnable cast", id, i)
			}
		}
		f.warp(f.place(id).point)
		use(t, f, id)
		r := f.Lines[id]
		if r.Tension != 4 {
			t.Fatal("no line", id)
		}
		item := f.economy.Nodes[id].Item
		initial := f.count(item)
		for step := 0; step <= len(w.Pulls); step++ {
			v := f.frame(false)
			i := slices.IndexFunc(v.Angling, func(c farmPlay) bool { return c.ID == id })
			if i < 0 || v.Angling[i].Command == "" {
				t.Fatal("offer missing", v.Angling)
			}
			cmd := v.Angling[i].Command + lineChoice(f.Lines[id], w)
			if step == 0 {
				f.warp(f.place("market").point)
				f.commerce(cmd)
				if f.Lines[id] != r {
					t.Fatal("accepted distant tug")
				}
				f.warp(f.place(id).point)
			}
			if step == len(w.Pulls) {
				cmd = v.Angling[i].Command + "a"
			}
			f.commerce(cmd)
			after := f.Lines[id]
			f.commerce(cmd)
			if f.Lines[id] != after {
				t.Fatal("duplicate tug")
			}
		}
		if f.count(item) != initial+w.Land || f.Lines[id].Turn != 0 {
			t.Fatal("wrong landing")
		}
	}
	for wet := 0; wet < allWatered; wet++ {
		if plotChoice(wet) < 0 {
			t.Fatal("unreachable board", wet)
		}
	}
}

func TestHusbandryRotation(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("farm").point)
	for _, id := range []string{"flax", "sage", "sage"} {
		rotated := f.LastCrop["farm"] != "" && f.LastCrop["farm"] != id
		f.commerce("seed:" + id)
		start := f.Beds["farm"].Flow
		if start.Turn <= 0 || start.Rotated != rotated {
			t.Fatal("missing rotation", start)
		}
		for range 9 {
			c := f.frame(false).Channels[0]
			if !c.Board {
				break
			}
			cmd := c.Command + strconv.Itoa(plotChoice(c.Wet))
			f.commerce(cmd)
			next := f.Beds["farm"]
			f.commerce(cmd)
			if next != f.Beds["farm"] {
				t.Fatal("stale tile")
			}
		}
		before := f.count(id)
		f.commerce(f.frame(false).Channels[0].Command + "a")
		use(t, f, "farm")
		want := f.seed(id).Yield + min(2, f.tradeLevel("Farming")/4) + f.harvestBonus("Farming")
		if rotated {
			want += f.economy.Husbandry.Rotation
		}
		if f.count(id)-before != want {
			t.Fatal("bad yield", id, f.count(id)-before, want)
		}
	}
}

func TestHusbandryToMarket(t *testing.T) {
	f := marchingTrio(t)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}}
	p.visit("plot")
	for range 9 {
		c := p.v.Channels[0]
		if !c.Board {
			break
		}
		p.turn(c.Command + strconv.Itoa(plotChoice(c.Wet)))
	}
	p.turn(p.v.Channels[0].Command + "b")
	p.visit("millrace")
	spot := f.economy.Husbandry.Waters["millrace"]
	for step := 0; step <= len(spot.Pulls); step++ {
		if step == 1 {
			file := filepath.Join(t.TempDir(), "run.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, file)
			if err != nil {
				t.Fatal(err)
			}
			if g.Lines["millrace"] != f.Lines["millrace"] || g.Beds["plot"] != f.Beds["plot"] {
				t.Fatal("lost garden")
			}
			f = g
			p.f = g
			p.v = g.step(fieldCommand{Init: true}, time.Unix(1, 0))
		}
		card := p.v.Angling[0]
		if card.Command == "" {
			t.Fatal("no challenge", card, p.v.Message)
		}
		p.turn(card.Command + lineChoice(f.Lines["millrace"], spot))
	}
	if f.count("opalscale") != 1 {
		t.Fatal("missing scale")
	}
	for range 32 {
		if f.Beds["plot"].Due <= f.Elapsed {
			break
		}
		p.turn("")
	}
	p.visit("plot")
	if f.count("rootgold") != 1 {
		t.Fatal("missing sap")
	}
	p.visit("bench")
	p.turn("make:weircloth")
	if f.count("weircloth") != 1 {
		t.Fatal("no brocade", p.v.Message)
	}
	p.visit("market")
	gold, seals := f.Gold, f.Marks["seals"]
	p.turn("order:market_brocade")
	p.turn("order:market_brocade")
	if f.Gold-gold != 26 || f.Marks["seals"] != seals+1 || f.count("weircloth") != 0 {
		t.Fatal("wrong trade", f.Gold-gold, p.v.Message)
	}
	t.Logf("Weir brocade to market • %d ticks • %d actions • %.0fm • +%dg", p.ticks, p.actions, p.walked, f.Gold-gold)
}

func TestHusbandrySlip(t *testing.T) {
	f := fresh(t)
	id := "millrace"
	f.warp(f.place(id).point)
	f.hook(id)
	n := f.Lines[id].Turn
	f.Lines[id] = lineRun{Turn: n, Tension: 7}
	item := f.economy.Nodes[id].Item
	f.give(item, 1)
	caught := f.count(item)
	cmd := "cultivate:millrace:" + strconv.Itoa(n) + ":a"
	f.Foes[0].Chasing = true
	f.commerce(cmd)
	if f.Lines[id].Turn != n {
		t.Fatal("accepted combat tug")
	}
	f.Foes = nil
	f.commerce(cmd)
	f.commerce(cmd)
	if f.count(item) != caught || f.Lines[id].Turn != 0 || f.count("opalscale") > 0 {
		t.Fatal("slip changed original catch")
	}
	f.Lines[id] = lineRun{Turn: n, Offset: -1, Tension: 4}
	f.commerce(cmd)
	if f.frame(false).Angling[0].Command != "" {
		t.Fatal("invalid saved line still active")
	}
}

func TestHusbandryBrocade(t *testing.T) {
	for _, level := range []int{1, 15} {
		testBrocadeAtLevel(t, level)
	}
}

func testBrocadeAtLevel(t *testing.T, level int) {
	t.Helper()
	f := fresh(t)
	f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
	low, high := 1, 2
	if level == 15 {
		low, high = 3, 3
	}
	f.Foes = nil
	f.warp(f.place("bench").point)
	f.Trades["Enchanting"] = 5
	for i, id := range []string{"brocade_guard", "brocade_tear", "brocade_arrow"} {
		f.give("weircloth", 1)
		f.give("ironink", 1)
		f.commerce("make:" + id)
		if len(f.Equipment) != i+1 || f.count("weircloth") != 0 || f.count("ironink") != 0 {
			t.Fatal("invalid ring", id, f.Progress.Message)
		}
		if rarity := slices.Index(f.economy.Rarities, f.Equipment[i].Rarity); rarity < low || rarity > high {
			t.Fatal("wrong ring tier", level, id, f.Equipment[i].Rarity)
		}
	}
	f.warp(f.place("brine_trade").point)
	f.give("weircloth", 1)
	before := f.Gold
	f.commerce("sell:weircloth")
	if f.Gold-before != 34 || f.count("weircloth") != 0 {
		t.Fatal("invalid coastal price", f.Progress.Message)
	}
}
