package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLongRein(t *testing.T) {
	if f := fresh(t); f.reins != nil || f.place(reinPrefix+"post").ID != "" {
		t.Fatal("starter riding lesson exposed")
	}
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Init: true})
	d := f.reins
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(d.Post).point)
	id := f.Lineup[f.Leader]
	f.Gold = 380
	buy := fmt.Sprintf("buy:%s:%d", id, f.Gold)
	f.reinReply(d.Post, buy)
	if f.Gold != 380 {
		t.Fatal("early purchase")
	}
	f.questItem("done:"+d.Requires, 1)
	f.questItem("completed_origin:"+id, 1)
	f.reinReply(d.Post, buy)
	f.reinReply(d.Post, buy)
	f.reinReply(d.Post, "start:"+id)
	fit := fmt.Sprintf("fit:%s:%d", id, d.Price)
	f.reinReply(d.Post, fit)
	if f.Gold != d.Price || f.saddleSpace(id) != 0 || f.reinView() == nil {
		t.Fatal("early saddle or failed purchase", f.Gold, f.Progress.Message, f.mountCard(d.Post, false))
	}
	a, b := d.Gates[0].add(point{X: 1}), d.Gates[0].add(point{X: -1})
	f.rideGate(a, b)
	f.mountAction("ride:" + id)
	f.rideGate(b, a)
	f.rideGate(a.add(point{Z: 2}), b.add(point{Z: 2}))
	if f.reinView().Index != 1 || f.Progress.Message != d.Miss {
		t.Fatal("invalid pass", f.Progress.Message)
	}
	f.warp(d.Gates[0].add(point{X: .3}))
	f.mountAction("ride:" + id)
	pulse(f, fieldCommand{DX: -1})
	if f.reinView().Index != 2 {
		t.Fatal("mounted steering failed", f.anchor(), f.Progress.Message)
	}
	f.warp(f.place(d.Post).point)
	f.mountAction("ride:" + id)
	for i, g := range d.Gates {
		f.rideGate(g.add(point{X: -float64(d.heading(i))}), g)
	}
	f.Gold--
	f.reinReply(d.Post, fmt.Sprintf("fit:%s:%d", id, f.Gold))
	if f.saddleSpace(id) != 0 || f.Gold != d.Price-1 {
		t.Fatal("unpaid saddle")
	}
	f.Gold++
	f.reinReply(d.Post, fit)
	f.Gold = d.Price
	f.reinReply(d.Post, fit)
	if f.saddleSpace(id) != d.Spaces || f.Gold != d.Price {
		t.Fatal("fitting repeated or missing")
	}
}

func TestEarnedLongRein(t *testing.T) {
	if os.Getenv("KITHLANDS_REIN") != "1" {
		t.Skip("set KITHLANDS_REIN=1 and Mint inputs")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"orchard", "islands"} {
		t.Run(name, func(t *testing.T) {
			var p *pilgrimage
			if i == 0 {
				p = soloMintRoad(t, os.Getenv("KITHLANDS_MATCHED_SOLO"), dir)
			} else {
				p, _ = reservePilot(t, filepath.Join(os.Getenv("KITHLANDS_RESERVE_DIR"), "trio183.json"), dir)
			}
			c := p.campaign
			save := func(s string) {
				if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
					path := filepath.Join(out, name+"-"+s+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			p.previous = c.f.Elapsed
			d := c.f.reins
			id := c.f.Lineup[c.f.Leader]
			gold := c.f.Gold
			base := c.f.freeSpaces(id)
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			c.visit(d.Post)
			save("post")
			replyPier(c, d.Post, fmt.Sprintf(":buy:%s:%d", id, c.f.Gold))
			pierChoice(c, d.Post, ":start:"+id)
			start := c.f.Elapsed
			c.turn("mount:ride:" + id)
			save("gate")
			for n := range d.Gates {
				v := c.v.Rein
				if v == nil || v.Index != n+1 || !v.Riding {
					t.Fatalf("missing gate %d %+v %v %v", n+1, v, c.f.anchor(), c.f.Progress.Message)
				}
				c.input(fieldCommand{Go: true, point: v.point.add(point{X: float64(v.Turn) * .6})})
				for range 40 {
					if len(c.f.path) == 0 {
						break
					}
					c.turn("")
				}
				if n+1 == d.Turn {
					save("turn")
					p.checkpoint("Long rein turn")
					c.turn("mount:ride:" + id)
				}
			}
			if c.v.Rein != nil {
				t.Fatal("failed to finish", c.v.Rein)
			}
			c.visit(d.Post)
			save("passed")
			replyPier(c, d.Post, fmt.Sprintf(":fit:%s:%d", id, c.f.Gold))
			p.checkpoint("Long rein fitting")
			if c.wear.mounts != gold-c.f.Gold || c.f.freeSpaces(id) != base+d.Spaces || c.f.Gold != gold-d.Price-c.f.economy.Mounts[id].Cost {
				t.Fatal("missing saddle", base, c.f.freeSpaces(id), gold, c.f.Gold)
			}
			t.Logf("%s mounted course %.1fs %d→%dg", name, c.f.Elapsed-start, gold, c.f.Gold)
			p.rideRoad = true
			p.prepared = true
			if i == 0 {
				p.continuous = true
				pilotCoal(p, false, 1, 3)
				pierChoice(c, coalTram, ":out")
			} else {
				pilotShoalRoute(p, dir, 1, nil, "", c.f.secondToll.shoals.Jobs[3].Quest.ID)
			}
			stop := d.Stops[i]
			c.visit(stop)
			save("rail")
			b := c.f.provisionBundles(stop)[0]
			before := c.f.count(b.Item)
			gold = c.f.Gold
			replyPier(c, stop, ":"+id+":"+b.action(gold))
			if c.f.count(b.Item) != before+b.Count || c.f.Gold != gold-b.Price || p.mountedMetres == 0 {
				t.Fatal("pack rail purchase", b, c.f.Gold, p.mountedMetres)
			}
			t.Logf("%s %.1fm mounted, %d→%dg for +%d %s", name, p.mountedMetres, gold, c.f.Gold, b.Count, b.Item)
			if i == 1 {
				checkLoadedSaddle(t, p, dir, id)
			}
		})
	}
}

func checkLoadedSaddle(t *testing.T, p *pilgrimage, dir, id string) {
	t.Helper()
	c := p.campaign
	d := c.f.reins

	c.turn("mount:ride:" + id)
	if c.f.rider != id {
		t.Fatal("not mounted", c.f.Progress.Message)
	}
	for range c.f.freeSpaces(id) {
		c.f.storeGear(c.f.rollLimitedItem("sunrise", 2, 2, c.f.level()))
		c.f.Equipment[len(c.f.Equipment)-1].PackID = id
	}
	if c.f.freeSpaces(id) != 0 {
		t.Fatal("pack not full")
	}
	c.turn("mount:off")
	lead := (c.f.Leader + 1) % 3
	c.input(fieldCommand{Leader: &lead})
	trialCheckpoint(p, dir)
	if c.f.Leader != lead || c.f.freeSpaces(id) != 0 || c.f.saddleSpace(c.f.Lineup[lead]) != 0 || c.f.saddleSpace(id) != d.Spaces {
		t.Fatal("gear lost or reassigned on handoff")
	}
}
