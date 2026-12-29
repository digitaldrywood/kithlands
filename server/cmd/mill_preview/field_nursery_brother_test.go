package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCradlePrices(t *testing.T) {
	f := fresh(t)
	for _, s := range f.nursery.Brother.Shifts {
		m := f.material(s.Item)
		paid := 0
		for _, g := range f.secondToll.pier.barge.Goods {
			if s.Item == g.ID {
				paid = g.Price
			}
		}
		if m.ID == "" || paid <= m.Value {
			t.Fatal("missing or unsafe price", s.Item, paid)
		}
		for merchant := range f.economy.Exchange.Markets {
			if f.localBid(m, merchant) >= paid {
				t.Fatal("profitable resale", merchant, s.Item)
			}
		}
		for _, yard := range f.economy.Exchange.Works.Yards {
			if yard.Demand == m.ID && yard.Bid >= paid {
				t.Fatal("profitable licensed resale", s.Item)
			}
		}
	}
}

func TestCradleVisit(t *testing.T) {
	for _, test := range []struct {
		founder string
		shift   int
	}{{"rook", offerAid}, {"rook", standWatch}, {"alden", standWatch}} {
		key := fmt.Sprintf("%s%d", test.founder, test.shift)
		t.Run(key, func(t *testing.T) {
			f, path := pilgrimWorld(t, 101, test.founder)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
			p := &pilgrimage{campaign: c, path: path}
			if test.founder != "rook" {
				p.recruit(test.founder)
				c.visit("camp")
				c.turn("story:rook")
			}
			d := f.story("rook")
			for i := 0; i < sentinel; i++ {
				playChapter(t, f, d, i)
			}
			if card := f.conversation(); card == nil || !card.Approach {
				c.fail("missing Tollman choice")
			}
			pulse(f, fieldCommand{Action: "reply:approach:rook:" + []string{"aid", "watch"}[test.shift-1]})
			for i := sentinel; i <= homecoming; i++ {
				playChapter(t, f, d, i)
			}
			c.tick("")
			if !f.completedOrigin("rook") || f.Marks["settled:rook"] != test.shift || f.cradleShift() != 0 {
				c.fail("wrong Tollman outcome")
			}
			c.visit("camp")
			c.turn("story:visit:rook")
			if c.f.activeLevel() < 3 {
				c.fail("underlevel")
			}
			pilotNursery(c)
			save := func(label string) {
				if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
					path := filepath.Join(root, key+"-"+label+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			reload := func() {
				c.f = reloadOrders(t, c.f)
				c.v = c.f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			b := c.f.nursery.Brother
			xp, gold, start := c.f.Progress.XP, c.f.Gold, c.f.Elapsed
			item := b.Shifts[test.shift-1].Item
			before := c.f.count(item)
			t.Logf("Cradle start %s L%d at %.1fs XP %d gold %d", key, c.v.Level, start, xp, gold)
			save("before")
			reload()
			c.approachQuest("use:" + b.Site)
			if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != b.Site {
				c.fail(fmt.Sprintf("wrong cradle prompt %+v", c.v.Nearby))
			}
			save("call")
			nurseryInput(c, b.Site, 0)
			if c.v.Council == nil || c.v.Council.Name != b.Name || c.f.cradleShift() != test.shift || !strings.Contains(c.v.Council.Question, b.Shifts[test.shift-1].Offer) {
				c.fail("missing Isk")
			}
			save("visit")
			purchase := nurseryInput(c, b.Site, 0)
			c.visit(b.Site)
			c.turn(purchase)
			if c.f.count(item) != before+1 || c.f.Gold != gold-test.shift || c.f.Progress.XP != xp {
				c.fail("replayed purchase or extra XP")
			}
			reload()
			if c.f.cradleShift() != test.shift || c.f.count(item) != before+1 {
				c.fail("lost cradle help")
			}
			c.visit(b.Site)
			if c.v.Council == nil || c.v.Council.Clue != b.Later {
				c.fail("forgot hatch")
			}
			nurseryInput(c, b.Site, 1)
			probe := reloadOrders(t, c.f)
			probe.Gold = 0
			probe.detourHost = b.Site
			if card := probe.nurseryCard(); card == nil || len(card.Replies) != 1 || card.Replies[0].ID != "nursery:bye" {
				c.fail("free recovery supplies")
			}
			t.Logf("Cradle return %s %.1fs XP %d gold %d", key, c.f.Elapsed-start, c.f.Progress.XP, c.f.Gold)
			trainingErrand(c, "rook")
			if c.v.Level < 4 {
				c.fail("not ready to restore flue")
			}
			h := newHomelandPilot(c, "H02", "rook", "flue_", "board", false)
			h.offer("flue_mortar", 4)
			h.say("mason", 0)
			save("mason")
			h.say("mason", 0)
			span := c.f.flue.Pulse
			if test.shift == offerAid {
				span += float64(b.Extra)
			}
			if v := c.v.Flue; v == nil || v.Pulse > span || v.Pulse < span-1.5 {
				c.fail(fmt.Sprintf("wrong mortar %.1f %+v", span, v))
			}
			reload()
			if c.v.Flue == nil || c.v.Flue.Pulse < span-2 {
				c.fail("lost mortar")
			}
			h.say("north", 0)
			h.say("south", 1)
			h.say("arch", 0)
			h.finish("flue_mortar")
			reload()
			m := c.f.flueTask(&c.f.flue.Quests[1], "")
			if strings.Contains(m.Line, "Isk") != (test.shift == standWatch) {
				c.fail("wrong bench help")
			}
			save("mortar")
			t.Logf("Cradle %s L%d mortar %.1fs chalk %t", key, c.v.Level, span, test.shift == standWatch)
		})
	}
}

func TestCradleBasketNotes(t *testing.T) {
	f := fresh(t)
	f.questItem("done:nursery_wall", 1)
	f.questItem(nurseryCalled, 1)
	b := f.nursery.Brother
	if f.cradleShift() != 0 || f.nurseryBrotherCard(&councilCard{}).Question != b.Waiting {
		t.Fatal("granted a shift before settling the Tollman")
	}
	f.Marks["settled:rook"] = standWatch
	q := &f.flue.Quests[1]
	for seed := range 8 {
		f.Seed = int64(seed)
		for i := range f.flue.Baskets {
			rack := f.flueTask(q, "")
			f.advanceFlue(rack, 0)
			bench := f.flueTask(q, "")
			clue := fmt.Sprintf(b.Chalk, f.place(bench.Site).Name)
			if rack.mode != "carry" || bench.mode != "place" || bench.Correct != 0 || !strings.Contains(rack.Line, clue) {
				t.Fatal("chalk led to unsafe bench", seed, i, rack.Line, bench)
			}
			f.advanceFlue(bench, 0)
		}
		if f.flueState().Counts != [3]int{2, 2, 2} {
			t.Fatal("uneven benches", seed)
		}
		delete(f.Marks, "flue_placed")
		for _, bench := range f.flue.Benches {
			delete(f.Marks, "load:"+bench.Site)
		}
	}
}
