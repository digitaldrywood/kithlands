package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSowOrder(t *testing.T) {
	for route := range 2 {
		f := fresh(t)
		l := &f.studiesB.sow
		q := orderTrial(t, f, "sow", l, &l.tradeOrder)
		post := f.place(l.Post)
		visit := func() { f.warp(post.point); f.visitWorkshop(post) }
		f.setCount(l.seed, 0)
		f.Gold = 0
		f.setCount(l.Fruit, 0)
		f.setCount(l.Crop, 3)
		visit()
		if c := f.workshopCard(); c == nil || len(c.Replies) != 0 {
			t.Fatal("stored squash bypassed harvest")
		}
		f.take(l.Crop, 3)
		grow := func(crop string) {
			t.Helper()
			f.detourHost = ""
			plot := "farm"
			f.warp(f.place(plot).point)
			f.commerce("seed:" + crop)
			if f.Beds[plot].ID != crop {
				t.Fatal("no crop", f.Progress.Message)
			}
			for range 10 {
				b := f.Beds[plot]
				if b.Flow.Wet == allWatered {
					f.irrigate(plot, b.Flow.Turn, "a")
					break
				}
				f.irrigate(plot, b.Flow.Turn, strconv.Itoa(plotChoice(b.Flow.Wet)))
			}
			f.tend(plot)
			if f.Beds[plot].ID != "" {
				t.Fatal("delayed harvest")
			}
		}
		grow(l.Fruit)
		visit()
		swap := trialReply(t, f, 0)
		f.kilnReply(swap)
		f.kilnReply(swap)
		if f.count(l.seed) != 1 || f.Gold != 0 || f.Marks[q.Event] != 0 {
			t.Fatal("bad recovery")
		}
		grow(l.Crop)
		if f.Marks[q.Event] != 1 || f.ingredientClaims().needed(l.Crop) < 3 {
			t.Fatal("missing crop reservation")
		}
		visit()
		old := trialReply(t, f, route)
		count := f.count(l.Crop)
		f.take(l.Crop, count-2)
		f.kilnReply(old)
		if f.Marks[q.Event] != 1 || f.count(l.Crop) != 2 {
			t.Fatal("short supply")
		}
		f.give(l.Crop, 1)
		act := trialReply(t, f, route)
		f.kilnReply(act)
		f.kilnReply(act)
		if f.Marks[q.Event] != 2 || f.count(l.Crop) != 0 || f.count(l.seed) != 1 {
			t.Fatal("lost seed or duplicate split")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("payout")
		}
		item := l.Choices[route].Bonus
		before := f.count(item)
		grow(l.Crop)
		if item == l.seed {
			before--
		}
		f.sowHarvest(l.Crop)
		if f.count(item) != before+1 {
			t.Fatal("daily harvest share")
		}
	}
}
func TestFounderSow(t *testing.T) {
	if os.Getenv("KITHLANDS_SOW") != "1" {
		t.Skip("set KITHLANDS_SOW=1 for earned Orchard fleece")
	}
	c := pilotFounder(t, "spring")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sow.json")}
	c.collectNearby = true
	pilotLesson(c)
	p.visit("camp")
	p.recruit("brin")
	p.visit("camp")
	p.checkpoint("Before farm lesson")
	pilotFarming(c)
	p.turn("trade:learn:Tailoring")
	for _, crop := range []string{"apple", "sage"} {
		c.approachQuest("use:plot")
		c.turn("seed:" + crop)
		for range 10 {
			if c.f.Beds["plot"].Due <= c.f.Elapsed {
				break
			}
			i := slices.IndexFunc(c.v.Channels, func(card farmPlay) bool { return card.ID == "plot" })
			if i < 0 || c.v.Channels[i].Command == "" {
				c.fail("missing channels for " + crop)
			}
			card := c.v.Channels[i]
			if card.Board {
				c.turn(card.Command + strconv.Itoa(plotChoice(card.Wet)))
			} else {
				c.turn(card.Command + "a")
			}
		}
		c.visit("plot")
	}
	if c.f.count("sunfibre") == 0 {
		c.fail("no sunfibre")
	}
	p.route("market", "buy:mint", "bench", "make:guild_flaxlinen")
	id := p.project("Farming", false)
	p.turn("equip:" + id)
	p.checkpoint("TR11 Orchard fleece equipped")
	for _, g := range c.f.Equipment {
		if g.ID == id && g.OwnerID == "alden" && c.f.tradeLevel("Farming") >= 3 {
			t.Logf("Farming XP %d", c.f.tradeXP("Farming"))
			return
		}
	}
	c.fail("missing fleece or training")
}

func rowIrrigate(c *campaign, plot, choice string) {
	c.t.Helper()
	for range 11 {
		i := slices.IndexFunc(c.v.Channels, func(card farmPlay) bool { return card.ID == plot })
		if i < 0 || c.v.Channels[i].Command == "" {
			c.fail("no controls at " + plot)
		}
		card := c.v.Channels[i]
		if !card.Board {
			c.turn(card.Command + choice)
			return
		}
		c.turn(card.Command + strconv.Itoa(plotChoice(card.Wet)))
	}
	c.fail("failed irrigation")
}

func TestPilotCiderRow(t *testing.T) {
	src := os.Getenv("KITHLANDS_ROW_REPLAY")
	if src == "" {
		t.Skip("set KITHLANDS_ROW_REPLAY to a solo camp save at level 11 or above")
	}
	for _, mode := range []string{"compost", "sap"} {
		t.Run(mode, func(t *testing.T) {
			path := restSaveCopy(t, src)
			c := restReplay(t, path)
			p := &pilgrimage{campaign: c, path: path}
			proof := func(label string) {
				if dir := os.Getenv("KITHLANDS_ROW_PROOF"); dir != "" {
					if err := c.f.save(filepath.Join(dir, mode+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			plant := func(plot, crop string) {
				c.approachQuest("use:" + plot)
				c.turn("seed:" + crop)
				if c.f.Beds[plot].ID != crop {
					c.fail("not planted " + crop)
				}
			}
			pilotFarming(c)
			if c.f.tradeLevel("Farming") < 2 {
				plant("plot", "apple")
				rowIrrigate(c, "plot", "a")
				c.visit("plot")
			}
			s := &c.f.studiesB.sow
			l := &s.Rotation
			r := l.pattern
			q, ok := c.f.tradeOrderQuest(&l.tradeOrder)
			if !ok || c.f.knowsPattern(r) {
				c.fail("missing rotation")
			}
			start, gold, skill := c.f.Elapsed, c.f.Gold, c.f.tradeXP(r.Profession)
			if mode == "compost" {
				p.visit("market")
				for _, item := range []string{"apple", "mint"} {
					if c.f.count(item) == 0 {
						c.turn("buy:" + item)
					}
				}
				p.route("bench", "make:field_compost")
			}
			c.acceptQuest(q.ID)
			proof("accepted")
			apples, sap := c.f.count(s.Fruit), c.f.count("rootgold")
			plant(l.Plot, s.Fruit)
			if mode == "compost" {
				c.turn("compost:" + l.Plot)
			}
			proof("apple")
			if mode == "sap" {
				rowIrrigate(c, l.Plot, "b")
				c.visit(l.Plot)
				plant("farm", "flax")
				rowIrrigate(c, "farm", "a")
				c.visit("farm")
				c.approachQuest("use:" + l.Plot)
				for range 500 {
					if c.f.Beds[l.Plot].Due <= c.f.Elapsed {
						break
					}
					c.turn("")
				}
			} else {
				rowIrrigate(c, l.Plot, "a")
			}
			c.visit(l.Plot)
			if c.f.progress(q) != 1 || c.f.count("rootgold") <= sap {
				c.fail("no sap")
			}
			delta := c.f.count(s.Fruit) - apples
			p.checkpoint("First harvest")
			sage := c.f.count(l.Herb)
			plant(l.Plot, l.Herb)
			proof("rotation")
			rowIrrigate(c, l.Plot, "a")
			c.visit(l.Plot)
			leaves := c.f.count(l.Herb) - sage
			if c.f.progress(q) != 2 || leaves <= c.f.seed(l.Herb).Yield || c.f.knowsPattern(r) {
				c.fail("no rotation")
			}
			p.visit(q.NPC)
			proof("ready")
			c.claim(q.ID)
			p.checkpoint("Seed lesson")
			if !c.f.knowsPattern(r) {
				c.fail("lost recipe")
			}
			p.visit("bench")
			proof("bench")
			seeds, fruit, herbs, root := c.f.count(r.Output), c.f.count(s.Fruit), c.f.count(l.Herb), c.f.count("rootgold")
			c.turn("make:" + r.ID)
			if c.f.count(r.Output) != seeds+1 || c.f.count(s.Fruit) != fruit-1 || c.f.count(l.Herb) != herbs-1 || c.f.count("rootgold") != root-1 {
				c.fail("missing seed")
			}
			before := c.f.count(l.Seed)
			plant("plot", l.Seed)
			rowIrrigate(c, "plot", "a")
			c.visit("plot")
			p.checkpoint("Sunroot")
			if c.f.count(l.Seed) <= before || c.f.count(r.Output) != seeds || c.downs != 0 {
				c.fail("sunroot crop failed")
			}
			proof("harvest")
			t.Logf("Rotation %s · %.1fs gold %d→%d practice %d→%d apples +%d sage +%d sunroot +%d", mode, c.f.Elapsed-start, gold, c.f.Gold, skill, c.f.tradeXP(r.Profession), delta, leaves, c.f.count(l.Seed)-before)
		})
	}
}

func TestCiderRow(t *testing.T) {
	f := fresh(t)
	l := &f.studiesB.sow.Rotation
	q := orderTrial(t, f, "sow", &f.studiesB.sow, &l.tradeOrder)
	crop := func(plot, id, mode string) {
		t.Helper()
		f.warp(f.place(plot).point)
		f.sow(plot, id)
		if mode == "dry" {
			f.Elapsed = f.Beds[plot].Due
		} else {
			for range 11 {
				b := f.Beds[plot]
				if b.Flow.Wet == allWatered {
					if draws, _ := f.plotWater(plot); mode == "a" && draws == 0 {
						f.Elapsed = b.Due
					} else {
						f.irrigate(plot, b.Flow.Turn, mode)
					}
					break
				}
				f.irrigate(plot, b.Flow.Turn, strconv.Itoa(plotChoice(b.Flow.Wet)))
			}
			if mode == "b" {
				f.Elapsed = f.Beds[plot].Due
			}
		}
		f.tend(plot)
		if f.Beds[plot].ID != "" {
			t.Fatal("failed harvest", id)
		}
	}
	crop("farm", "apple", "b")
	crop("orchard", "apple", "a")
	crop("orchard", "sage", "a")
	if f.progress(q) != 0 || f.canMake(l.pattern, l.pattern.Station) {
		t.Fatal("credited a different bed or no sap")
	}
	crop("orchard", "apple", "b")
	crop("orchard", "sage", "dry")
	if f.progress(q) != 1 || f.appendRotation(nil)[0].Objective != l.Retry {
		t.Fatal("credited dry sage")
	}
	f = reloadOrders(t, f)
	l = &f.studiesB.sow.Rotation
	crop("orchard", "sage", "a")
	crop("orchard", "apple", "a")
	crop("orchard", "flax", "a")
	crop("orchard", "sage", "a")
	if f.progress(q) != 1 {
		t.Fatal("credited broken rotation")
	}
	crop("orchard", "apple", "a")
	crop("orchard", "sage", "a")
	if f.progress(q) != 2 || f.knowsPattern(l.pattern) {
		t.Fatal("could not recover lost rotation")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.canMake(l.pattern, l.pattern.Station) || !strings.Contains(f.seedSource(l.Seed), l.Source) {
		t.Fatal("missing recipe", f.Progress.Message)
	}
	paid := f.Gold
	f.questAction("quest:" + q.ID)
	if f.Gold != paid {
		t.Fatal("paid twice")
	}
}
