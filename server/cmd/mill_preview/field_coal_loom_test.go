package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotLoom(p *pilgrimage, after string) {
	c := p.campaign
	if c.roles == nil || c.roles.matched == nil {
		return
	}
	mode := os.Getenv("KITHLANDS_LOOM")
	if mode == "" {
		return
	}
	d := &c.f.secondToll.coal.Yard.Loom
	q := d.Quest
	pick := 0
	if mode == "hire" {
		pick = 1
	} else if mode != "weave" {
		c.fail("choose hire or weave")
	}
	steps := func(n, k int) {
		s := d.Stops[n]
		coalGuide(p, q, s.Site, true)
		c.visit(s.Site)
		saveFerra(c, fmt.Sprintf("loom-%d", n))
		replyPier(c, s.Site, fmt.Sprintf(":loom:%d:%d", n, k))
		if c.f.progress(q) != n+1 {
			c.fail(fmt.Sprintf("loom stage %d", n))
		}
	}
	switch after {
	case q.After:
		c.acceptQuest(q.ID)
		steps(0, 1)
		practice, gold := c.f.tradeXP(d.Trade), c.f.Gold
		steps(1, pick)
		if pick == 0 && c.f.tradeXP(d.Trade) <= practice || pick == 1 && c.f.Gold != gold-d.Price {
			c.fail("loom terms")
		}
		steps(2, 1)
	case coilQuest:
		steps(3, 1)
	case "coal_draft":
		steps(4, pick)
		coalGuide(p, q, d.End, true)
		c.visit(d.End)
		gold, xp := c.f.Gold, c.f.Progress.XP
		c.claim(q.ID)
		if c.f.Gold != gold || c.f.Progress.XP != xp {
			c.fail("unexpected loom payout")
		}
		if c.f.Marks[d.Panels[0].Wear] == 0 || c.f.Marks[d.Panels[1].Wear] == 0 {
			c.fail("missed lamp or vent protection")
		}
		if c.f.Marks[loomGift] != pick+1 {
			c.fail("loom ending")
		}
		saveFerra(c, "loom-end")
	default:
		return
	}
	c.t.Logf("loom %s after %s strength=%d spent lamp=%d vent=%d gold=%d practice=%d", mode, after, c.f.clothStrength(), c.f.Marks[d.Panels[0].Wear], c.f.Marks[d.Panels[1].Wear], c.f.Gold, c.f.tradeXP(d.Trade))
}

func pilotLoomShelter(c *campaign, site string) {
	c.input(fieldCommand{Go: true, point: c.f.place(site).point})
	for range 200 {
		if c.v.Combat {
			break
		}
		c.tick("")
	}
	v := c.v.EmberCloth
	if !c.v.Combat || v == nil || v.Spent {
		c.fail("missing arch curtain")
	}
	c.input(fieldCommand{Go: true, point: v.point})
	for range 100 {
		if c.f.anchor().dist(v.point) < 1 {
			saveFerra(c, "loom-under")
			for range 60 {
				if !c.v.Combat || c.v.EmberCloth == nil || c.v.EmberCloth.Remaining < v.Limit {
					break
				}
				c.tick("")
			}
			return
		}
		if len(c.f.path) == 0 {
			c.input(fieldCommand{Go: true, point: v.point})
		} else {
			c.tick("")
		}
	}
	c.fail("cannot take shelter at the vent")
}

func TestEmberLoom(t *testing.T) {
	dir := trialBandDir(t)
	c := utilityPilot(t, "kest", "anchor", -1)
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "loom.json")}
	d := &c.f.secondToll.coal.Yard.Loom
	if len(c.f.loomBook(nil)) != 0 || c.f.place(d.Stops[0].Site).ID != "" {
		t.Fatal("public loom")
	}
	trialCheckpoint(p, dir)
	f := c.f
	d = &f.secondToll.coal.Yard.Loom
	q := d.Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	if len(f.loomBook(nil)) != 0 {
		t.Fatal("before Myra")
	}
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	test := func(n, k int) {
		s := d.Stops[n]
		f.warp(f.place(s.Site).point)
		f.loomReply(s.Site, fmt.Sprintf("loom:%d:%d", n, k))
	}
	f.setCount(d.Fibre, 0)
	test(0, 0)
	if f.progress(q) != 0 || f.count(d.Fibre) != 0 {
		t.Fatal("bad warp")
	}
	test(0, 1)
	test(0, 1)
	if f.progress(q) != 1 || f.count(d.Fibre) != d.Quantity {
		t.Fatal("salvage", f.Progress.Message)
	}
	f.Gold = d.Price - 1
	test(1, 0)
	if f.progress(q) != 1 || f.count(d.Fibre) != d.Quantity {
		t.Fatal("untrained weaver")
	}
	test(1, 1)
	if f.progress(q) != 1 || f.Gold != d.Price-1 {
		t.Fatal("free hire")
	}
	f.warp(f.place("camp").point)
	pulse(f, fieldCommand{Action: "trade:learn:" + d.Trade})
	f.gainTrade(d.Trade, 5)
	before := f.tradeXP(d.Trade)
	test(1, 0)
	earned := f.tradeXP(d.Trade)
	test(1, 0)
	if f.progress(q) != 2 || earned <= before || f.tradeXP(d.Trade) != earned || f.count(d.Fibre) != 0 || f.clothStrength() != d.Limit[2] {
		t.Fatal("master work", f.Progress.Message)
	}
	test(2, 0)
	test(3, 1)
	if f.progress(q) != 3 {
		t.Fatal("skipped coil")
	}
	f.questItem("done:coal_coil", 1)
	test(3, 1)
	test(4, 0)
	if f.progress(q) != 4 {
		t.Fatal("skipped draft")
	}
	f.questItem("done:coal_draft", 1)
	trialCheckpoint(p, dir)
	f = c.f
	test(4, 1)
	test(4, 0)
	f.questItem("done:"+loomJob, 1)
	shelter := d.Panels[2]
	f.warp(shelter.point)
	if f.Marks[loomGift] != loomShelter || f.emberView() == nil || !f.emberView().Wide || f.clothHit(f.foe(shelter.Foes[0]), f.Leader, 60) != 60-d.Cover[1] {
		t.Fatal("grate shelter")
	}
	trialCheckpoint(p, dir)
	f = c.f
	if f.Marks[shelter.Wear] != d.Cover[1] {
		t.Fatal("lost shelter")
	}
	delete(f.Marks, shelter.Wear)
	delete(f.Marks, shelter.Fold)
	delete(f.Marks, loomGift)
	delete(f.Marks, "done:"+loomJob)
	f.Marks[q.Event] = 4
	test(4, 0)
	test(4, 1)
	if f.Marks[loomGift] != loomPattern || f.Marks[d.Panels[2].Fold] != 0 {
		t.Fatal("double claim")
	}
	f.questItem("done:"+loomJob, 1)
	for i, post := range d.Panels[:2] {
		e := f.foe(post.Foes[0])
		if e == nil {
			t.Fatal(post.Foes)
		}
		f.warp(f.place("camp").point)
		if f.emberView() != nil || f.clothHit(e, f.Leader, 60) != 60 {
			t.Fatal("distant protection")
		}
		f.warp(post.point)
		f.events = nil
		health := f.Progress.HP[f.Leader]
		expected := f.hitValue(e, f.Leader, health, 44, false, f.guarded(f.Leader), false, nil)
		f.applyHit(e, f.Leader, 44, false, "", -1)
		if len(f.events) != 1 || f.events[0].Absorbed != 0 || expected-d.Cover[i] != health-f.Progress.HP[f.Leader] {
			t.Fatal("missed cover", i)
		}
		trialCheckpoint(p, dir)
		f = c.f
		e = f.foe(post.Foes[0])
		if v := f.emberView(); v == nil || v.Wide != (i == 1) || v.Remaining != v.Limit-d.Cover[i] {
			t.Fatal("wear on reload", v)
		}
		for range 6 {
			f.clothHit(e, f.Leader, 60)
		}
		if !f.emberView().Spent || f.clothHit(e, f.Leader, 60) != 60 {
			t.Fatal("unlimited cover")
		}
		f.warp(f.place(post.Post).point)
		gold := f.Gold
		f.loomReply(post.Post, "loom:mend")
		if f.Marks[post.Wear] == 0 {
			t.Fatal("free mend")
		}
		if i == 0 {
			f.loomReply(post.Post, "loom:pay")
			f.loomReply(post.Post, "loom:pay")
			gold -= d.Repair
		} else {
			f.give(d.Fibre, 2)
			f.loomReply(post.Post, "loom:mend")
			f.loomReply(post.Post, "loom:mend")
			if f.count(d.Fibre) != 1 {
				t.Fatal("flax replay")
			}
		}
		if f.Gold != gold || f.Marks[post.Wear] != 0 {
			t.Fatal("repair replay")
		}
	}
}
