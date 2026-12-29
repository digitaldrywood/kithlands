package main

import (
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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

func TestIrrigationDraws(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.warpInFormation(f.place("farm").point)
	solve := func(crop string) farmPlay {
		t.Helper()
		f.commerce("seed:" + crop)
		for range 10 {
			c := f.frame(false).Channels[0]
			if c.Command == "" || c.ID != "farm" {
				t.Fatal("missing channels", c)
			}
			if !c.Board {
				return c
			}
			f.commerce(c.Command + strconv.Itoa(plotChoice(c.Wet)))
		}
		t.Fatal("unsolved bed")
		return farmPlay{}
	}
	for i, id := range []string{"flax", "sage", "apple"} {
		c := solve(id)
		if c.First == "" {
			t.Fatal("first rotations lost instant harvest", c)
		}
		f.commerce(c.Command + "a")
		f.commerce(c.Command + "a")
		f.tend("farm")
		if n, _ := f.plotWater("farm"); n != 2-i || f.Beds["farm"].ID != "" {
			t.Fatal("wrong draw count", n)
		}
	}
	f = reloadOrders(t, f)
	f.Foes = nil
	next := 1
	pulse(f, fieldCommand{Leader: &next})
	if f.Leader != next {
		t.Fatal("did not switch")
	}
	f.warpInFormation(f.place("farm").point)
	c := solve("sage")
	if c.First != "" || c.Second == "" || !strings.Contains(c.Detail, "second bite") {
		t.Fatal("missing refill guidance", c)
	}
	original := f.Beds["farm"]
	f.commerce(c.Command + "a")
	if f.Beds["farm"] != original {
		t.Fatal("ripened empty plot after swapping")
	}
	if n, _ := f.plotWater("orchard"); n != 3 {
		t.Fatal("drained another plot")
	}
	f.commerce(c.Command + "b")
	f.tend("farm")
	b := f.Beds["farm"]
	if !b.Flow.Prize || !b.Watered || b.Due >= original.Due {
		t.Fatal("lost normal water or root gold")
	}
	ready := f.Refill["irrigation:farm"] - 2*float64(f.economy.Husbandry.Irrigation.Seconds)
	f.Elapsed = ready - .01
	if n, left := f.plotWater("farm"); n != 0 || left != 1 {
		t.Fatal("early draw", n, left)
	}
	before := f.count("rootgold")
	f.tend("farm")
	if f.count("rootgold") != before+1 {
		t.Fatal("missing root gold")
	}
	f.Elapsed = ready
	if n, _ := f.plotWater("farm"); n != 1 {
		t.Fatal("missing timed refill", n)
	}
	f.Elapsed = f.Refill["irrigation:farm"]
	if n, left := f.plotWater("farm"); n != 3 || left != 0 {
		t.Fatal("missed full recharge", n, left)
	}
}

func TestIrrigationCatch(t *testing.T) {
	for _, finish := range []string{"a", "b"} {
		t.Run(finish, func(t *testing.T) {
			f := fresh(t)
			f.Foes = nil
			for _, id := range []string{"plot", "farm", "farm"} {
				f.warp(f.place(id).point)
				f.commerce("seed:flax")
				for range 9 {
					a := f.frame(false).Channels[0]
					if !a.Board {
						f.commerce(a.Command + "a")
						break
					}
					f.commerce(a.Command + strconv.Itoa(plotChoice(a.Wet)))
				}
				f.tend(id)
			}
			f.warp(f.place("millrace").point)
			use(t, f, "millrace")
			w := f.economy.Husbandry.Waters["millrace"]
			for range w.Pulls {
				a := f.frame(false).Angling[0]
				f.commerce(a.Command + lineChoice(f.Lines["millrace"], w))
			}
			if n, _ := f.plotWater("farm"); n != 1 {
				t.Fatal("early refill", n)
			}
			a := f.frame(false).Angling[0]
			f.commerce(a.Command + finish)
			if !strings.Contains(f.Progress.Message, "+1 draw") {
				t.Fatal("missing refill feedback", f.Progress.Message)
			}
			f.commerce(a.Command + finish)
			if n, _ := f.plotWater("farm"); n != 2 {
				t.Fatal("wrong refill", n, f.Progress.Message)
			}
			if n, _ := f.plotWater("plot"); n != 2 {
				t.Fatal("refilled wetter plot", n)
			}
		})
	}
}

func TestIrrigationRoute(t *testing.T) {
	save := os.Getenv("KITHLANDS_IRRIGATION")
	if save == "" {
		t.Skip("set KITHLANDS_IRRIGATION to a solo save by the camp market")
	}
	c := restReplay(t, restSaveCopy(t, save))
	f := c.f
	proof := func(stage string) {
		if dir := os.Getenv("KITHLANDS_IRRIGATION_PROOF"); dir != "" {
			if err := f.save(filepath.Join(dir, stage+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	start := f.Elapsed
	c.approachQuest("use:plot")
	for i, id := range []string{"flax", "apple", "flax", "apple"} {
		c.tick("seed:" + id)
		for range 10 {
			a := c.v.Channels[0]
			if a.ID != "plot" || a.Command == "" {
				c.fail("missing channels")
			}
			if !a.Board {
				break
			}
			c.tick(a.Command + strconv.Itoa(plotChoice(a.Wet)))
		}
		if i == 0 {
			proof("full")
		}
		if i == 3 {
			if c.v.Channels[0].First != "" {
				c.fail("plot not empty")
			}
			proof("empty")
			c.visit("millrace")
			w := f.economy.Husbandry.Waters["millrace"]
			for range w.Pulls {
				a := c.v.Angling[0]
				c.tick(a.Command + lineChoice(f.Lines["millrace"], w))
			}
			proof("catch")
			c.tick(c.v.Angling[0].Command + "a")
			if !strings.Contains(c.v.Message, "+1 draw") {
				c.fail("catch failed to refill")
			}
			c.approachQuest("use:plot")
			proof("refilled")
		}
		a := c.v.Channels[0]
		if a.Board || a.First == "" || a.Command == "" {
			c.fail("no draw")
		}
		before := f.count(id)
		c.tick(a.Command + "a")
		c.tick(f.tendCommand("plot"))
		if f.count(id) <= before {
			c.fail("missed harvest")
		}
	}
	t.Logf("Four harvests and a catch in %.1fs at level %d", f.Elapsed-start, c.v.Level)
}
