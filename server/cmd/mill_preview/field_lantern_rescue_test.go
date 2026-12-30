package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEarnedSkiff(t *testing.T) {
	dir := os.Getenv("KITHLANDS_NIGHT_SAVES")
	if dir == "" {
		t.Skip("requires earned night crossings")
	}
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := restSaveCopy(t, filepath.Join(dir, fmt.Sprintf("night%d.json", route)))
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if !f.done(houseRoute) || f.done(storeQuest) || f.Marks[houseShift] != route {
				t.Fatal("wrong ferry")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
			p := &pilgrimage{campaign: c, path: path, previous: f.Elapsed}
			save := func(stage string) {
				if root := os.Getenv("KITHLANDS_SKIFF_OUTPUT"); root != "" {
					dest := filepath.Join(root, fmt.Sprintf("route%d-%s.json", route, stage))
					if _, e := os.Lstat(dest); os.IsNotExist(e) {
						if e = c.f.save(dest); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
			pilotLandingOrder(p, route, true, route == 1, func(string) {})
			d := &c.f.secondToll.house.stores
			q := d.Rescue.Quest
			landing := d.order(c.f).Site
			start, xp, gold := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
			c.visit(q.NPC)
			c.acceptQuest(q.ID)
			p.saltDirection(q.ID, landing, true, false)
			pierChoice(c, landing, ":skiff:trail")
			p.saltDirection(q.ID, d.Cart, true, false)
			c.visit(d.Cart)
			save("care")
			i := route - 1
			care := d.Rescue.Care[i]
			before := c.f.count(care.Item)
			replyPier(c, d.Cart, fmt.Sprintf(":skiff:care%d", i))
			p.checkpoint("Under way")
			if c.f.count(care.Item) != before-care.Cost || c.f.progress(q) != 2 {
				c.fail("incorrect treatment")
			}
			pierChoice(c, landing, ":skiff:carry")
			c.visit(skiffWinch)
			save("roster")
			replyPier(c, skiffWinch, []string{":passengers", ":medicine"}[i])
			p.checkpoint("Skiff roster")
			if c.f.Marks[skiffRoster] != route || c.f.progress(q) != 4 {
				c.fail("lost crew choice")
			}
			c.visit(q.NPC)
			c.claim(q.ID)
			p.checkpoint("Two coats")
			if !c.f.done(q.ID) || c.f.Progress.XP < xp+q.XP || c.f.Gold < gold+q.Gold {
				c.fail("unpaid rescue")
			}
			if route == 1 {
				pierChoice(c, skiffWinch, ":skiff:out")
				if !c.f.near(c.f.place(landing)) {
					c.fail("incorrect new landing")
				}
				pierChoice(c, landing, ":skiff:back")
				if !c.f.near(c.f.place(skiffWinch)) {
					c.fail("no return ferry")
				}
				pierChoice(c, skiffWinch, ":ride")
				if !c.f.near(c.f.place(housePrefix + c.f.secondToll.house.Lanes[i])) {
					c.fail("lost original ferry")
				}
			} else {
				item := d.Rescue.Care[0].Item
				stock := c.f.count(item)
				pierChoice(c, d.Locker, ":skiff:dressing")
				p.checkpoint("Dressing collected")
				pierChoice(c, d.Locker, ":take")
				if c.f.count(item) != stock+1 || c.f.Marks[skiffDressing] != c.f.provisionDay() {
					c.fail("lost dressing")
				}
			}
			t.Logf("Rescue %d %.1fs %d downs", route, c.f.Elapsed-start, c.downs)
		})
	}
}

func TestSkiffRoster(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.ExplicitOffers = true
	f.Initiate = ""
	d := &f.secondToll.house.stores
	f.warp(f.place(d.Locker).point)
	f.questItem(storePick, 1)
	f.Marks[houseShift] = 2
	f.questItem("done:"+houseRoute, 1)
	f.questItem("done:"+storeQuest, 1)
	claim := func() {
		f.detourHost = d.Locker
		f.pierReply("reply:toll:" + d.Locker + ":skiff:dressing")
	}
	item := d.Rescue.Care[0].Item
	before := f.count(item)
	claim()
	if f.count(item) != before || f.frame(true).SkiffAt != "" {
		t.Fatal("reward before rescue")
	}
	f.questItem("accepted:"+skiffQuest, 1)
	for _, site := range []string{d.Cart, d.Cart, d.order(f).Site, skiffWinch} {
		if got := f.frame(true).SkiffAt; got != site {
			t.Fatalf("expected %s found %s", site, got)
		}
		f.questItem(d.Rescue.Quest.Event, 1)
	}
	f.questItem("done:"+skiffQuest, 1)
	f.Marks[skiffRoster] = 1
	claim()
	if f.count(item) != before {
		t.Fatal("passenger boat issued dressing")
	}
	f.Marks[skiffRoster] = 2
	claim()
	claim()
	if f.count(item) != before+1 || f.Marks[storeTaken] != 0 {
		t.Fatal("wrong daily dressing or consumed daily share")
	}
	f.RestMinutes += 1440
	claim()
	if f.count(item) != before+2 {
		t.Fatal("no dawn replenishment")
	}
}
