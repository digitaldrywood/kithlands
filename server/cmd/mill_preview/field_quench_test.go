package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestQuench(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.cargo
	q := d.Quench.Quest
	site := d.Jobs[1].Step.Site
	f.warp(f.place(site).point)
	f.detourHost = site
	f.questItem("done:"+q.After, 1)
	if f.tollCard() != nil {
		t.Fatal("offered before acceptance")
	}
	f.questItem("accepted:"+q.ID, 1)
	first := f.tollCard().Replies[0]
	f.pierReply("reply:" + first.ID)
	if f.quenchLevels() != [3]int{3, 5, 0} {
		t.Fatal(f.quenchLevels())
	}
	f.pierReply("reply:" + first.ID)
	f.pierReply("reply:toll:" + site + ":quench:equal")
	if f.progress(q) != 0 || f.quenchLevels() != [3]int{3, 5, 0} {
		t.Fatal("stale or invalid pour")
	}
	f = reloadOrders(t, f)
	if f.quenchLevels() != [3]int{3, 5, 0} {
		t.Fatal("lost pail")
	}
}

func TestEarnedQuench(t *testing.T) {
	src := os.Getenv("KITHLANDS_QUENCH")
	if src == "" {
		t.Skip("requires a delivery save after the pump repair")
	}
	for _, mode := range []string{"equal", "ward"} {
		t.Run(mode, func(t *testing.T) {
			c := restReplay(t, restSaveCopy(t, src))
			c.walkQuests, c.dodgeWarnings, c.provisioned, c.collectNearby = true, true, true, true
			pilotQuench(c, mode, false)
		})
	}
}

func TestQuenchCover(t *testing.T) {
	for _, ward := range []bool{false, true} {
		for _, index := range []int{2, 3} {
			f := fresh(t)
			f.openSchool()
			d := &f.secondToll.cargo
			j := &d.Jobs[index]
			f.questItem("done:"+j.Quest.After, 1)
			f.questItem("accepted:"+j.Quest.ID, 1)
			f.questItem("done:"+d.Quench.Quest.ID, 1)
			if ward {
				f.questItem(quenchWard, 1)
			}
			f = reloadOrders(t, f)
			d = &f.secondToll.cargo
			j = &d.Jobs[index]
			f.warp(f.place(j.Step.Site).point)
			f.cargoReply(j.Step.Site, "0:1")
			guard := f.foe(j.Foes[1])
			wait := j.SecondDelay
			if ward == (index == 2) {
				wait += d.Quench.Delay
			}
			if !guard.Chasing || guard.Timer != wait || f.foe(j.Foes[0]).Timer != 0 {
				t.Fatal(index, ward, guard.Timer, wait)
			}
		}
	}
}

func pilotQuench(c *campaign, mode string, fit bool) {
	t := c.t
	t.Helper()
	d := &c.f.secondToll.cargo
	w := &d.Quench
	q := w.Quest
	pump, smith := d.Jobs[1].Step.Site, d.Jobs[0].Step.Site
	start := c.f.Elapsed
	save := func(stage string) {
		if dir := os.Getenv("KITHLANDS_QUENCH_OUT"); dir != "" {
			if err := c.f.save(filepath.Join(dir, mode+"-"+stage+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	c.acceptQuest(q.ID)
	c.visit(pump)
	save("pump")
	moves := [][2]int{{0, 1}}
	reward := w.Wages
	if mode == "equal" {
		moves = append(moves, [2]int{1, 2}, [2]int{2, 0}, [2]int{1, 2}, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 0})
		reward = q.Gold
	}
	for _, m := range moves {
		v := c.f.quenchLevels()
		replyPier(c, pump, fmt.Sprintf(":quench:%d:%d:%d:%d", v[1], v[2], m[0], m[1]))
	}
	save("split")
	replyPier(c, pump, ":quench:"+mode)
	c.visit(smith)
	save("smith")
	replyPier(c, smith, ":quench:deliver")
	if c.f.progress(q) != 2 || c.v.Council == nil || c.v.Council.Quest != d.Forge.Name {
		c.fail("no smith after delivery")
	}
	save("order")
	if fit {
		if len(c.v.Council.Replies) < 3 {
			c.fail("cannot afford order: " + c.v.Council.Clue)
		}
		c.turn("reply:" + c.v.Council.Replies[0].ID)
		g := c.f.cargoWeapon(d.Forge.affixes[0])
		c.turn("equip:" + g.ID)
		if c.f.rewardLoadout(c.f.hero(c.f.Lineup[c.f.Leader])).worn[d.Forge.Slot].ID != g.ID {
			c.fail("missed smith upgrade")
		}
	} else {
		replyPier(c, smith, ":leave")
	}
	c.visit(q.NPC)
	gold, water := c.f.Gold, c.f.count(d.Provisions.Drink)
	c.claim(q.ID)
	if mode == "ward" {
		water += w.Waters
	}
	if c.f.Gold != gold+reward || c.f.count(d.Provisions.Drink) != water {
		t.Fatal(c.f.Gold-gold, c.f.count(d.Provisions.Drink)-water)
	}
	t.Logf("%.1fs %d downs, %d gold", c.f.Elapsed-start, c.downs, reward)
}
