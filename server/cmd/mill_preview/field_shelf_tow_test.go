package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEarnedShelfTow(t *testing.T) {
	root := os.Getenv("KITHLANDS_TOW_SAVES")
	if root == "" {
		t.Skip("requires earned Lightship landings")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(root, name+"-shares.json")
			if _, err := os.Stat(path); os.IsNotExist(err) {
				p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-home.json"), name)
				if p.v.Level != 20 || !p.f.done(diveFinal) || p.f.done(shelfWatch) || p.f.Progress.Size != 1+side*2 {
					p.fail("expected earned Lightship return")
				}
				p.continuous = true
				p.route("salt_out")
				pilotShelf(p, dir, side)
				pierChoice(p.campaign, shelfSail, ":cross")
				p.visit("shelf_inn")
				pilotNetShares(p, dir, 0, side, false)
				save("shares")
				path = p.path
			}
			for room, mode := range []string{"plain", "splice"} {
				t.Run(mode, func(t *testing.T) {
					p, save := earnedDrillFrom(t, dir, path, name+"-"+mode)
					if !p.f.done(shelfDividend) || p.f.Marks[netTrade] != side+1 || p.f.done(p.f.secondToll.shelf.Tow.Quest.ID) {
						p.fail("expected Net Row before rescue")
					}
					pilotKeel(p, dir, mode, room, save)
				})
			}
		})
	}
}

func pilotKeel(p *pilgrimage, dir, mode string, room int, save func(string)) {
	c := p.campaign
	d := &c.f.secondToll.shelf.Tow
	q := d.Quest
	t := d.Trades[room]
	cord := c.f.secondToll.shelf.Nets.Cord
	start, gold, xp, flax := c.f.Elapsed, c.f.Gold, c.f.Progress.XP, c.f.count(cord)
	if mode == "splice" {
		flax--
	}
	c.acceptQuest(q.ID)
	mintGuide(p, q.ID, d.Capstan, true)
	c.visit(d.Capstan)
	save("rig")
	if v := c.f.shelfTowState(); v == nil || v.Bow != 0 || v.Stern != 0 || v.Limit != d.Limit {
		p.fail("wrong starting view")
	}
	replyPier(c, d.Capstan, ":tow:"+mode)
	c.f.keelReply(d.Capstan, "tow:"+mode)
	if c.f.count(cord) != flax || c.f.progress(q) != 1 {
		p.fail("bad rig")
	}
	a, b := towBow, towStern
	lead := c.f.shoalIndex(netTrade)
	if lead == 1 {
		a, b = b, a
	}
	wrong := fmt.Sprintf(":tow:haul:%d:%d:3", c.f.Marks[a], c.f.Marks[b])
	pierChoice(c, d.Posts[lead], wrong)
	if c.f.Marks[a] != 0 || c.f.Marks[b] != 0 || c.f.progress(q) != 1 {
		p.fail("boat did not slip")
	}
	trialCheckpoint(p, dir)
	f := c.f
	a, b = towBow, towStern
	limit := d.Lead[f.shoalIndex(towSplice)]
	pulls := 0
	for f.progress(q) == 1 && pulls < 20 {
		k := 0
		if f.Marks[a] > f.Marks[b] {
			k = 1
		}
		site := d.Posts[k]
		mintGuide(p, q.ID, site, true)
		x, y := f.Marks[a], f.Marks[b]
		if k == 1 {
			x, y = y, x
		}
		haul := min(d.Limit-x, limit)
		c.visit(site)
		if pulls == 1 {
			save("pull")
		}
		act := fmt.Sprintf("tow:haul:%d:%d:%d", x, y, haul)
		replyPier(c, site, ":"+act)
		f.keelReply(site, act)
		if f.Marks[[2]string{a, b}[k]] != x+haul {
			p.fail("stale haul")
		}
		pulls++
	}
	if f.progress(q) != 2 || f.Marks[a] != d.Limit || f.Marks[b] != d.Limit {
		p.fail("uneven keel")
	}
	mintGuide(p, q.ID, d.Rack, true)
	c.visit(d.Rack)
	save("choice")
	replyPier(c, d.Rack, fmt.Sprintf(":tow:dry:%d", room))
	if f.Marks[towShop] != room+1 || f.progress(q) != 3 {
		p.fail("missing trade")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	if f.Gold != gold || f.Progress.XP != xp || c.wipes != 0 || f.count(cord) != flax {
		p.fail("unexpected tow payout or loss")
	}
	trialCheckpoint(p, dir)
	c.visit(d.Rack)
	save("return")
	if v := c.f.shelfTowState(); v == nil || v.Bow != d.Limit || v.Stern != d.Limit {
		p.fail("lost lift after claim")
	}
	before := c.f.count(t.ID)
	token := fmt.Sprintf("tow:buy:%s:%d:%d", t.ID, t.Price, gold)
	replyPier(c, d.Rack, ":"+token)
	c.f.keelReply(d.Rack, token)
	trialCheckpoint(p, dir)
	if c.f.Gold != gold-t.Price || c.f.count(t.ID) != before+1 || !c.f.done(q.ID) {
		p.fail("wrong shop receipt")
	}
	if _, rate, _ := c.f.shelfOffer(shelfPrefix + "stall"); rate != 1 {
		p.fail("lost soup or dressings")
	}
	c.t.Logf("tow %s %.1fs %d pulls %d flax left, %s at %dg, %d downs", mode, c.f.Elapsed-start, pulls, flax, t.ID, t.Price, c.downs)
}

func TestShelfTowRecovery(t *testing.T) {
	f := fresh(t)
	if f.shelfTowState() != nil || f.place("toll_pier_shelf_capstan").ID != "" {
		t.Fatal("private challenge exposed")
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	dir := trialBandDir(t)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "tow.json")}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.shelf.Tow
	q := d.Quest
	f.warpInFormation(f.place(q.NPC).point)
	if f.questAction("quest:accept:" + q.ID) {
		t.Fatal("early lift")
	}
	f.questItem("done:"+diveFinal, 1)
	f.questItem("done:"+shelfWatch, 1)
	f.questItem("done:"+shelfDividend, 1)
	f.questItem(netTrade, 2)
	f.Gold = 100
	f.setCount(f.secondToll.shelf.Nets.Cord, 0)
	c.tick("")
	pilotKeel(p, dir, "plain", 1, func(stage string) {
		if stage == "rig" {
			c.f.keelReply(d.Capstan, "tow:splice")
			if c.f.progress(q) != 0 {
				t.Fatal("free splice")
			}
		}
	})
}

func TestReturnBrocade(t *testing.T) {
	root := os.Getenv("KITHLANDS_TOW_RETURN")
	if root == "" {
		t.Skip("requires a crew at Luce’s rack")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, root, "first")
	c := p.campaign
	d := &c.f.secondToll.shelf.Tow
	offer := d.Trades[0]
	c.visit(d.Rack)
	pierChoice(c, d.Rack, fmt.Sprintf(":tow:buy:%s:%d:%d", offer.ID, offer.Price, c.f.Gold))
	recallDrillPilot(c)
	p.turn("trade:learn:Enchanting")
	p.visit("bench")
	for i := 0; i < 3 && c.f.tradeLevel("Enchanting") < 2; i++ {
		p.turn("make:guild_ironink")
	}
	if c.f.tradeLevel("Enchanting") < 2 || c.f.count(offer.ID) < 1 {
		p.fail("missing loom supplies")
	}
	before := len(c.f.Equipment)
	p.turn("make:brocade_guard")
	if len(c.f.Equipment) != before+1 || c.f.count(offer.ID) != 0 {
		p.fail("brocade ring")
	}
	g := c.f.Equipment[before]
	p.turn("equip:" + g.ID)
	trialCheckpoint(p, dir)
	if !c.f.Equipment[before].Equipped || c.f.Equipment[before].OwnerID != "alden" {
		p.fail("ring lost")
	}
	t.Logf("Luce to %s L%d, %d power %d armor", g.Name, g.Level, g.Power, g.Armor)
	save("worn")
}
