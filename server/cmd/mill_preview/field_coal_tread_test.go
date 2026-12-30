package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestTreadKeyAndHammer(t *testing.T) {
	dir := trialBandDir(t)
	c := utilityPilot(t, "kest", "anchor", -1)
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "tread.json")}
	if len(c.f.treadBook(nil)) != 0 || c.f.economy.Drops.QuestSlots["coal_tread"] != "" {
		t.Fatal("public tread offer")
	}
	trialCheckpoint(p, dir)
	f := c.f
	d := &f.secondToll.coal.Yard.Tread
	q := d.Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	if len(f.treadBook(nil)) != 0 {
		t.Fatal("offered before hook repair")
	}
	f.warp(f.place("camp").point)
	pulse(f, fieldCommand{Action: "trade:learn:" + d.Trade})
	f.gainTrade(d.Trade, 5)
	if f.tradeLevel(d.Trade) < d.Rank {
		t.Fatal("smith not trained")
	}
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	wreck, fitter := d.Steps[0].Site, d.Steps[2].Site
	f.warp(f.place(wreck).point)
	f.treadReply(wreck, "tread:key")
	if f.progress(q) != 0 {
		t.Fatal("borrowed an unearned drum key")
	}
	_, lesson, ok := f.currentUtility()
	if !ok {
		t.Fatal("missing drum lesson")
	}
	f.questItem("done:"+lesson.ID, 1)
	use(t, f, wreck)
	f.reply("reply:toll:" + wreck + ":tread:key")
	if f.progress(q) != 2 {
		t.Fatal("did not salvage intact shoes", f.Progress.Message)
	}
	f.warp(f.place(fitter).point)
	f.setCount(d.Material, 0)
	f.Gold = d.Price - 1
	f.treadReply(fitter, "tread:forge")
	f.treadReply(fitter, "tread:hire")
	if f.progress(q) != 2 || f.Gold != d.Price-1 {
		t.Fatal("spent unavailable supplies")
	}
	f.give(d.Material, 1)
	xp := f.tradeXP(d.Trade)
	use(t, f, fitter)
	f.reply("reply:toll:" + fitter + ":tread:forge")
	if f.progress(q) != q.Goal || f.Gold != d.Price-1 || f.count(d.Material) != 0 || f.tradeXP(d.Trade) <= xp {
		t.Fatal("wrong forge payment", f.Progress.Message)
	}
	f.give(d.Material, 1)
	f.treadReply(fitter, "tread:forge")
	if f.count(d.Material) != 1 {
		t.Fatal("duplicate forging")
	}
}

func TestEarnedRailTread(t *testing.T) {
	path := os.Getenv("KITHLANDS_TREAD_REPLAY")
	if path == "" {
		t.Skip("requires a post-hook private Orchard save")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, path, "boots")
	c := p.campaign
	d := c.f.secondToll.coal.Yard.Tread
	q := d.Quest
	start := c.f.Elapsed
	save("offer")
	c.acceptQuest(q.ID)
	for i, s := range d.Steps {
		coalGuide(p, q, s.Site, true)
		c.visit(s.Site)
		save(fmt.Sprint(i))
		if i < 2 {
			pierChoice(c, s.Site, fmt.Sprintf(":tread:%d", 1-s.Correct))
			if c.f.progress(q) != i {
				c.fail("wrong tool accepted")
			}
			pierChoice(c, s.Site, fmt.Sprintf(":tread:%d", s.Correct))
		} else {
			gold := c.f.Gold
			pierChoice(c, s.Site, ":tread:later")
			if c.f.Gold != gold || c.f.progress(q) != i {
				c.fail("cancelled fitting charged")
			}
			pierChoice(c, s.Site, ":tread:hire")
			if c.f.Gold != gold-d.Price {
				c.fail("commission amount")
			}
		}
		trialCheckpoint(p, dir)
		if c.f.progress(q) != i+1 {
			c.fail("lost work after reload")
		}
	}
	c.visit(q.NPC)
	save("claim")
	id := c.f.Lineup[c.f.Progress.Size-1]
	p.fittings = &trialFittings{wearers: map[string]string{q.ID: id}}
	p.turnInFitting(q, 1)
	paid := c.f.PaidQuests[q.ID]
	c.turn("equip:" + paid.GearID)
	trialCheckpoint(p, dir)
	boots := c.f.rewardLoadout(c.f.hero(id)).worn[d.Slot]
	if boots.ID != paid.GearID || boots.Level != q.Level || boots.Value >= d.Price || c.f.pierCard(c.f.place(d.Steps[2].Site)) != nil || c.wipes > 0 {
		c.fail("lost boots or reopened order")
	}
	save("worn")
	t.Logf("Boots in %.1fs, %d kills, %d wipes, %s wears %s worth %d gold for %d", c.f.Elapsed-start, c.kills, c.wipes, id, boots.Name, boots.Value, d.Price)
}

func pilotWheelPin(p *pilgrimage, site string, early bool) {
	c := p.campaign
	d := &c.f.secondToll.coal.Yard.Tread
	if c.v.Council == nil || c.v.Council.Question != d.Chock {
		c.fail("lost bogie lead")
	}
	p.saveMintGuide("wheel")
	if !early {
		replyPier(c, site, ":tread:skip")
		return
	}
	replyPier(c, site, fmt.Sprintf(":tread:%d", d.Steps[0].Correct))
	replyPier(c, site, fmt.Sprintf(":tread:split:%d", d.Steps[1].Correct))
	if c.f.Marks[d.Quest.Event] != 2 || c.f.Marks["accepted:"+d.Quest.ID] != 0 {
		c.fail("lost salvage or automatic acceptance")
	}
}

func pilotHeelFitting(p *pilgrimage, early bool) {
	c := p.campaign
	d := &c.f.secondToll.coal.Yard.Tread
	q := d.Quest
	p.saveMintGuide("offer")
	c.acceptQuest(q.ID)
	start := 0
	if early {
		start = 2
	}
	if c.f.progress(q) != start {
		c.fail("incorrect boot start")
	}
	for i := start; i < 2; i++ {
		pierChoice(c, d.Steps[i].Site, fmt.Sprintf(":tread:%d", d.Steps[i].Correct))
	}
	gold := c.f.Gold
	pierChoice(c, d.Steps[2].Site, ":tread:hire")
	if c.f.Gold != gold-d.Price || c.f.progress(q) != q.Goal {
		c.fail("boot hire")
	}
	c.visit(q.NPC)
	prior := p.fittings
	id := c.f.Lineup[c.f.Progress.Size-1]
	p.fittings = &trialFittings{wearers: map[string]string{q.ID: id}, compare: true}
	p.turnInFitting(q, 0)
	c.equipFitting(q)
	p.fittings = prior
	if c.f.cleatWearer() != id {
		c.fail("cleats do not grip")
	}
	p.saveMintGuide("worn")
}

func TestPairedSalvage(t *testing.T) {
	dir := trialBandDir(t)
	for _, skip := range []bool{false, true} {
		t.Run(fmt.Sprint(skip), func(t *testing.T) {
			p := choirPilot(t, dir, false)
			f := p.f
			y := &f.secondToll.coal.Yard
			d := y.Tread
			hook := y.Jobs[1].Quest
			q := d.Quest
			wreck := d.Steps[0].Site
			f.questItem("done:"+hook.After, 1)
			f.questItem("accepted:"+hook.ID, 1)
			f.questItem(hook.Event, 1)
			f.warpInFormation(f.place(wreck).point)
			p.tick("")
			pierChoice(p.campaign, wreck, ":1:0")
			if f.pairedSalvage(wreck) {
				t.Fatal("unearned wheel pin")
			}
			pierChoice(p.campaign, wreck, ":1:1")
			if p.v.Council == nil || p.v.Council.Question != d.Chock {
				t.Fatal("no optional salvage prompt")
			}
			want := 0
			if skip {
				replyPier(p.campaign, wreck, ":tread:skip")
			} else {
				replyPier(p.campaign, wreck, ":tread:0")
				if p.v.Council == nil || p.v.Council.Question != d.Steps[0].Retry {
					t.Fatal("no retry")
				}
				replyPier(p.campaign, wreck, ":tread:1")
				trialCheckpoint(p, dir)
				f = p.f
				f.treadReply(wreck, "tread:0")
				if f.Marks[q.Event] != 1 || !f.pairedSalvage(wreck) {
					t.Fatal("lost chock or accepted stale reply")
				}
				pierChoice(p.campaign, wreck, ":tread:split:0")
				want = 2
			}
			f.treadReply(wreck, "tread:split:0")
			if f.Marks[q.Event] != want || f.Marks["accepted:"+q.ID] != 0 || f.pairedSalvage(wreck) || f.progress(hook) != 2 {
				t.Fatal("wrong hook progress or order")
			}
			f.questItem("done:"+hook.ID, 1)
			trialCheckpoint(p, dir)
			book := p.f.treadBook(nil)
			if len(book) != 1 || book[0].To != d.Steps[want].Site {
				t.Fatal("wrong offer after reload")
			}
		})
	}
}
