package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNightPost(t *testing.T) {
	if fresh(t).nightPostReady() {
		t.Fatal("post outside trial")
	}
	dir := trialBandDir(t)
	for _, owned := range []bool{false, true} {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		f.awardXP(f.rules.Levels[14] - f.Progress.XP)
		f.rest(&f.Progress)
		f.warp(f.place(mintReturn).point)
		r := f.reins
		d := &r.Mail
		id := f.postRider()
		f.questItem("completed_origin:"+id, 1)
		if owned {
			f.questItem("mount:"+id, 1)
		}
		m, price := f.postPrice()
		if price != d.Price && owned || !owned && price != d.Price+m.Cost {
			t.Fatal("wrong charge", price)
		}
		gold := price - 1
		f.Gold = gold
		f.detourHost = mintReturn
		f.postReply(mintReturn, "post:open")
		if f.postReview(mintReturn) {
			t.Fatal("post before pay")
		}
		f.questItem("done:"+diveFinal, 1)
		f.questItem("done:"+r.Requires, 1)
		f.postReply(mintReturn, "post:open")
		c := f.pierCard(f.place(mintReturn))
		if c == nil || !strings.Contains(c.Clue, fmt.Sprintf(d.Need, 1)) || !strings.Contains(c.Question, m.Name) {
			t.Fatal("no shortfall", c)
		}
		bill := fmt.Sprintf("post:buy:%s:%d:%d", id, price, gold)
		f.postReply(mintReturn, bill)
		if f.Gold != gold || f.Marks[postPaid] != 0 {
			t.Fatal("unfunded")
		}
		f.Gold++
		f.postReply(mintReturn, bill)
		if f.Gold != price {
			t.Fatal("stale balance")
		}
		bill = fmt.Sprintf("post:buy:%s:%d:%d", id, price, price)
		f.postReply(mintReturn, bill)
		if f.Gold != 0 || f.Marks[postPaid] != 1 || f.Marks["mount:"+id] != 1 {
			t.Fatal("wrong purchase", f.Gold)
		}
		f.Gold = price
		f.postReply(mintReturn, bill)
		f.postReply(mintReturn, "post:ride:"+d.Office)
		if f.Gold != price || !f.near(f.place(mintReturn)) {
			t.Fatal("repeat payment or escape")
		}
		f.warp(f.place(r.Post).point)
		f.detourHost = r.Post
		f.postReply(r.Post, "post:open")
		dest := d.Stops[2]
		ride := "post:ride:" + dest.Site
		blocked := func() {
			t.Helper()
			f.postReply(r.Post, ride)
			if !f.near(f.place(r.Post)) {
				t.Fatal("illegal transfer")
			}
		}
		blocked()
		f.questItem("done:"+dest.After, 1)
		blocked()
		f.questItem("post:seen:"+dest.Site, 1)
		f.questItem("toll:walking", 1)
		blocked()
		delete(f.Marks, "toll:walking")
		f.Marks[pressureRoute] = pressureWalk
		blocked()
		delete(f.Marks, pressureRoute)
		f.Marks[saltWatch] = 1
		blocked()
		delete(f.Marks, saltWatch)
		f.Rescue.Active = true
		blocked()
		f.Rescue.Active = false
		f.Casting.Remaining = 1
		blocked()
		f.Casting.Remaining = 0
		f.postReply(r.Post, ride)
		if !f.near(f.place(dest.Site)) || f.Gold != price {
			t.Fatal("missing paid ride", f.postHeld(), f.Progress.Message)
		}
	}
}

func TestEarnedNightPost(t *testing.T) {
	root := os.Getenv("KITHLANDS_NIGHT_POST")
	if root == "" {
		t.Skip("set KITHLANDS_NIGHT_POST to both earned Mint departures")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			size := 1 + 2*i
			source := filepath.Join(root, name+"183.json")
			baseline := trialMintRoad(t, source, dir, size)
			r := baseline.f.reins
			start := baseline.f.Elapsed
			baseline.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			baseline.visit(r.Post)
			base := baseline.f.Elapsed - start
			p := trialMintRoad(t, source, dir, size)
			save := func(label string) {
				t.Helper()
				if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
					if err := p.f.writeSave(filepath.Join(out, name+"-"+label+".json"), os.Link); err != nil {
						t.Fatal(err)
					}
				}
			}
			d := &r.Mail
			gold := p.f.Gold
			xp := p.f.Progress.XP
			id := p.f.postRider()
			m, price := p.f.postPrice()
			if price != m.Cost+d.Price || p.v.Mount.Owned || !p.f.postKnown(d.Stops[1]) || p.f.postKnown(d.Stops[2]) || p.f.postKnown(d.Stops[3]) {
				t.Fatal("expected a new departure", price, p.v.Mount, p.f.postKnown(d.Stops[1]))
			}
			p.visit(d.Office)
			save("offer")
			replyPier(p.campaign, d.Office, ":post:open")
			save("quote")
			if p.f.Gold != gold || p.v.Council == nil || !strings.Contains(p.v.Council.Question, m.Name) {
				p.fail("missing quote")
			}
			pay := fmt.Sprintf(":post:buy:%s:%d:%d", id, price, gold)
			replyPier(p.campaign, d.Office, pay)
			if p.f.Gold != gold-price || p.wear.mounts != price || !p.v.Mount.Owned || p.f.Marks[postPaid] != 1 {
				p.fail("wrong bill")
			}
			save("paid")
			replyPier(p.campaign, d.Office, ":post:ride:"+r.Post)
			if !p.f.near(p.f.place(r.Post)) || p.f.Progress.XP != xp || p.f.Gold != gold-price {
				p.fail("paid ride failed")
			}
			t.Logf("Vale to Long rein %.1fs / %.1fm via road, %.1fs / %.1fm via post including purchase, %d to %dg", base, baseline.walked, p.f.Elapsed-start, p.walked, gold, p.f.Gold)
			trialCheckpoint(p, dir)
			p.continuous, p.skipBunks = true, true
			if i == 0 {
				approachYard(p, 0)
				pierChoice(p.campaign, coalTram, ":out")
			} else {
				p.roadOrders("preset")
				p.fittings = roadFittings(true)
				pilotShoalRoute(p, dir, 1, nil, "", "shoal_shelter")
			}
			rail := r.Stops[i]
			p.visit(rail)
			save("rail")
			replyPier(p.campaign, rail, ":post:open")
			gold = p.f.Gold
			xp = p.f.Progress.XP
			pin := p.f.Pinned
			replyPier(p.campaign, rail, ":post:ride:"+d.Office)
			if !p.f.near(p.f.place(d.Office)) || p.f.Pinned != pin {
				p.fail("lost pin or wrong arrival")
			}
			trialCheckpoint(p, dir)
			p = trialMintRoad(t, p.path, dir, size)
			p.visit(d.Office)
			save("return")
			replyPier(p.campaign, d.Office, ":post:ride:"+rail)
			if !p.f.near(p.f.place(rail)) || p.f.Gold != gold || p.f.Progress.XP != xp || p.f.Pinned != pin || !p.v.Mount.Owned {
				p.fail("lost post after reload")
			}
			t.Logf("returned to %s L%d after reload, %d XP %dg", rail, p.v.Level, xp, gold)
		})
	}
}
