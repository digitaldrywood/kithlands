package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaltStores(t *testing.T) {
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("salt_netkeeper").point)
			for _, id := range []string{"salt_type", "salt_flask", "salt_berth", "salt_oil", houseCoal, "salt_oar", houseRoute} {
				f.questItem("done:"+id, 1)
			}
			f.questItem(houseShift, route)
			pilotSaltStores(t, f, route, false, route == 2)
		})
	}
}

func TestEarnedSaltStores(t *testing.T) {
	src := os.Getenv("KITHLANDS_NIGHT_SAVES")
	if src == "" {
		t.Skip("set KITHLANDS_NIGHT_SAVES to earned Lanternhook crossings")
	}
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("night%d.json", route)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done(houseRoute) || f.done(storeQuest) || f.Marks[houseShift] != route || len(f.PaidQuests) < 12 {
				t.Fatal("expected completed night crossing")
			}
			pilotSaltStores(t, f, route, true, route == 1)
		})
	}
}

func pilotSaltStores(t *testing.T, f *fieldSession, route int, earned, cart bool) {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "stores.json"), previous: f.Elapsed}
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("stores%d%t%s.json", route, earned, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	pilotLandingOrder(p, route, earned, cart, save)
	pilotLandingShare(p, route, earned, save)
}

func pilotLandingOrder(p *pilgrimage, route int, earned, cart bool, save func(string)) {
	c := p.campaign
	f, t := c.f, c.t
	d := &f.secondToll.house.stores
	q := d.Quest
	order := d.order(f)
	start, xp := f.Elapsed, f.Progress.XP
	if c.v.Level < 13 || f.houseRemaining() > 0 {
		c.fail("wrong night arrival")
	}
	c.acceptQuest(storeQuest)
	save("Maud")
	p.saltDirection(q.ID, order.Site, true, false)
	if target, _ := f.housePassage(order.Site); target != "" {
		c.fail("order went to served landing")
	}
	pierChoice(c, order.Site, ":order")
	if c.f.progress(q) != 1 {
		c.fail("missing delivery order")
	}
	p.checkpoint("Other landing")
	if cart {
		save("Strand")
		c.visit(d.Cart)
		if c.f.Marks["cleared:"+d.Guard] == 0 {
			c.turn("engage:" + d.Guard)
			for i := 0; i < 240 && c.f.Marks["cleared:"+d.Guard] == 0; i++ {
				c.fight()
			}
		}
		if c.f.Marks["cleared:"+d.Guard] == 0 || c.wipes > 0 {
			c.fail("cart still guarded")
		}
		save("Cart")
		pierChoice(c, d.Cart, ":cart")
	} else {
		use := func(name, action string) { pierChoice(c, housePrefix+name, ":"+action) }
		p.saltDirection(q.ID, housePrefix+"bag2", true, false)
		if earned {
			if route == 1 {
				use("bag2", "0")
				use("jug4", "0")
			} else {
				use("bag4", "0")
				use("jug2", "0")
			}
			p.checkpoint("One balanced sling")
			use("bag3", "1")
			p.saltDirection(q.ID, housePrefix+"jug3", true, false)
			save("Balance")
			use("jug3", "1")
		} else {
			use("bag4", "0")
			use("jug4", "0")
			if b := d.load(c.f); b.Weight != [2]int{4, 0} || c.f.progress(q) != 1 {
				c.fail("accepted excess weight")
			}
			use("jug4", "undo")
			if b := d.load(c.f); b.Weight != [2]int{} {
				c.fail("failed remote undo")
			}
			use("bag2", "0")
			use("jug4", "0")
			use("bag4", "1")
			use("jug2", "1")
			if b := d.load(c.f); !b.balanced() || c.f.progress(q) != 1 {
				c.fail("accepted incorrect split")
			}
			save("Balance")
			p.checkpoint("Right weight, wrong household")
			repair := []string{"bag4", "jug2"}
			hand := "1"
			if route == 2 {
				repair = []string{"bag2", "jug4"}
				hand = "0"
			}
			for _, name := range repair {
				use(name, "remove")
			}
			use("bag3", hand)
			use("jug3", hand)
		}
		if b := d.load(c.f); !b.balanced() || b.Water != order.Water || b.Flour != order.Flour {
			c.fail("wrong measures")
		}
		if c.f.Marks["cleared:"+d.Guard] != 0 {
			c.fail("scavenger caught the shore party")
		}
	}
	if c.f.progress(q) != 2 {
		c.fail("order not packed")
	}
	p.checkpoint("Load ready")
	p.saltDirection(q.ID, order.Site, true, false)
	pierChoice(c, order.Site, ":deliver")
	p.saltDirection(q.ID, d.Locker, true, false)
	c.visit(d.Locker)
	save("Locker")
	pierChoice(c, d.Locker, fmt.Sprintf(":%d", route-1))
	p.saltDirection(q.ID, q.NPC, true, true)
	if c.f.Marks[storeTaken] > 0 || c.f.Marks[storePick] != route {
		c.fail("premature provision")
	}
	p.checkpoint("Locked share")
	c.visit(q.NPC)
	c.claim(q.ID)
	t.Logf("Z03.49 route %d cart=%t time %.1fs distance %.1fm wins %d downs %d low %d%% XP %d to %d", route, cart, c.f.Elapsed-start, c.walked, c.kills, c.downs, c.low, xp, c.f.Progress.XP)
	p.checkpoint("Other landing served")
}

func pilotLandingShare(p *pilgrimage, route int, earned bool, save func(string)) {
	c := p.campaign
	d := &c.f.secondToll.house.stores
	item := d.Shares[route-1].Item
	c.visit(d.Locker)
	save("Share")
	if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, c.f.place(courtLarder).Name) {
		c.fail("missing bulk directions")
	}
	before := c.f.count(item)
	pierChoice(c, d.Locker, ":take")
	p.checkpoint("Locker checked")
	c.visit(d.Locker)
	if c.v.Council == nil || len(c.v.Council.Replies) != 1 || c.f.count(item) != before+1 || c.f.Marks[storeTaken] != c.f.provisionDay() {
		c.fail("missing or repeated share")
	}
	pierChoice(c, d.Locker, ":leave")
	if !earned {
		c.f.RestMinutes += 1440
		pierChoice(c, d.Locker, ":take")
		if c.f.count(item) != before+2 {
			c.fail("no next relief")
		}
	}
	target := housePrefix + c.f.secondToll.house.Lanes[route-1]
	pierChoice(c, housePrefix+"winch", ":ride")
	if !c.f.near(c.f.place(target)) {
		c.fail("night ferry lost")
	}
	pierChoice(c, target, ":ride")
}
