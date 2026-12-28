package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
