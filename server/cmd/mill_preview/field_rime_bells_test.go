package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRidgeBellRetreat(t *testing.T) {
	for _, first := range []int{0, 1} {
		f := marchingTrio(t)
		f.openSchool()
		h := f.ridgeHuntDef()
		d := f.secondToll.cargo.Ridge
		f.warp(f.place(h.Host).point)
		f.wildHostReply(h.Host, "accept")
		for _, target := range h.Targets {
			id := target.Grounds[first]
			e := f.foe(id)
			f.hit(e, 0, e.MaxHP*3, "attack")
		}
		if f.ridgeAvailable() {
			t.Fatal("lamps before wick delivery")
		}
		f.questItem("done:load_wick", 1)
		start := func(i int, verb string) {
			t.Helper()
			site := d.Stations[i].Site
			f.warp(f.place(site).point)
			use(t, f, site)
			card := f.tollCard()
			if card == nil {
				t.Fatal("missing lamp", i, f.inBattle(), f.Marks[ridgeLamp], f.Marks[cargoDefense], f.Progress.Message)
			}
			action := "reply:toll:" + site + ":" + verb
			pulse(f, fieldCommand{Action: action})
			if !f.cargoEngaged() {
				t.Fatal("no crew defense", card.Replies, f.Progress.Message)
			}
		}
		defeat := func(i, j int) {
			t.Helper()
			e := f.foe(d.Stations[i].Foes[j])
			if e == nil {
				t.Fatal("missing defender", i, j)
			}
			f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
		}
		start(first, "shade")
		f = reloadOrders(t, f)
		defeat(first, 0)
		if f.Marks[ridgeLamp] != 1<<first || f.Marks["hunt:"+ridgeHunt] != 3 {
			t.Fatal("lost first signal", f.Progress.Message)
		}
		other := 1 - first
		for _, target := range h.Targets {
			e := f.foe(target.Grounds[other])
			f.hit(e, 0, e.MaxHP*3, "attack")
		}
		start(other, "both")
		defeat(other, 1)
		f.warp(f.place(h.Host).point)
		f.checkCargoDefense()
		f = reloadOrders(t, f)
		if f.cargoEngaged() || f.Marks["hunt:"+ridgeHunt] != 6 || f.wildHostReply(h.Host, "complete") {
			t.Fatal("premature credit")
		}
		start(other, "shade")
		if f.foe(d.Stations[other].Foes[1]) != nil {
			t.Fatal("duplicate ooze")
		}
		defeat(other, 0)
		f = reloadOrders(t, f)
		if f.Marks[ridgeLamp] != 3 || f.Marks["hunt:"+ridgeHunt] != 7 || f.ridgeAvailable() {
			t.Fatal("missing rescue", f.Progress.Message)
		}
		f.warp(f.place(h.Host).point)
		if !f.wildHostReply(h.Host, "complete") || f.wildHostReply(h.Host, "complete") {
			t.Fatal("wrong payout")
		}
		if delay, _ := f.ridgeDray(&f.secondToll.cargo.Jobs[3]); delay != d.Delay {
			t.Fatal("dray unchanged")
		}
	}
}

func pilotRidgeBranch(p *pilgrimage, party bool) {
	mode := os.Getenv("KITHLANDS_RIDGE_BRANCH")
	save := func(stage string) {
		if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
			name := filepath.Join(dir, fmt.Sprintf("%d-%s-%s.json", p.f.Progress.Size, mode, stage))
			if _, err := os.Lstat(name); !os.IsNotExist(err) {
				p.t.Fatal(name)
			}
			if err := p.f.save(name); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	save("start")
	start, kills, xp := p.f.Elapsed, p.kills, p.f.Progress.XP
	p.visit(ridgeHunt)
	p.turn("reply:accept:" + ridgeHunt)
	if mode == "hunt" {
		p.completeDistrictHunt(p.f.wild.Regions[3])
	} else {
		h := p.f.ridgeHuntDef()
		for i, s := range p.f.secondToll.cargo.Ridge.Stations {
			for _, target := range h.Targets {
				id := target.Grounds[i]
				for range 350 {
					if p.v.Combat {
						p.fight()
						continue
					}
					if p.f.Marks["sweep:"+id] > 0 {
						break
					}
					if p.f.engaging != "" || len(p.f.path) > 0 {
						p.turn("")
					} else if site := p.f.place(id + "_ground"); !p.f.near(site) {
						p.input(fieldCommand{Go: true, point: site.point})
					} else {
						p.turn("engage:" + id)
					}
				}
				if p.f.Marks["sweep:"+id] == 0 {
					p.fail("missed " + id)
				}
			}
			for j := 0; j < 2 && p.f.Marks[ridgeLamp]&(1<<i) == 0; j++ {
				p.visit(s.Site)
				save(fmt.Sprintf("lamp%d-%d", i, j))
				verb := ":shade"
				if p.v.Council == nil {
					p.fail("no lamp offer " + s.Site)
				}
				for _, a := range p.v.Council.Replies {
					if strings.HasSuffix(a.ID, ":clear") {
						verb = ":clear"
					}
					if strings.HasSuffix(a.ID, ":both") && party {
						verb = ":both"
					}
				}
				replyPier(p.campaign, s.Site, verb)
				for range 350 {
					if p.f.Marks[cargoDefense] == 0 && !p.v.Combat {
						break
					}
					p.fight()
				}
			}
			p.checkpoint("Lit " + s.Site)
		}
		if p.f.Marks[ridgeLamp] != 3 || p.f.huntStatus(h) != "ready" {
			p.fail("missing ridge finish")
		}
		p.visit(ridgeHunt)
		p.turn("reply:complete:" + ridgeHunt)
	}
	if !p.f.done(ridgeHunt) || p.wipes > 0 {
		p.fail("ridge hunt failed")
	}
	p.visit("rime_camp")
	save("return")
	p.t.Logf("Ridge %s party %d %.1fs %d kills +%d XP level %d downs %d", mode, p.f.Progress.Size, p.f.Elapsed-start, p.kills-kills, p.f.Progress.XP-xp, p.v.Level, p.downs)
}

func TestEarnedRidgeBell(t *testing.T) {
	path := os.Getenv("KITHLANDS_RIDGE_REPLAY")
	if path == "" {
		t.Skip("use a fresh KITHLANDS_LOAD run with KITHLANDS_RIDGE_BRANCH=hunt and KITHLANDS_DRILL_SAVES set")
	}
	for _, mode := range []string{"hunt", "lamps"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("KITHLANDS_RIDGE_BRANCH", mode)
			p, _ := earnedDrillFrom(t, fieldShared, path, mode)
			party := p.f.Progress.Size > 1
			p.provisioned, p.collectNearby, p.prepared = !party, !party, !party
			pilotRidgeBranch(p, party)
			p.campFit()
			pilotLoad(p, 3, party)
			if p.wipes > 0 || !p.f.done("load_dose") {
				p.fail("dray failed")
			}
		})
	}
}
