package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCharcoalSeals(t *testing.T) {
	for i, route := range []string{"forge", "meal", "ordered"} {
		t.Run(route, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			d := &f.secondToll.cargo
			f.awardXP(f.rules.Levels[6] - f.Progress.XP)
			f.rest(&f.Progress)
			if route == "ordered" {
				f.questItem(cargoOrder, 1)
			}
			r := f.wild.Regions[2]
			f.warp(f.place(fuelHunt).point)
			if !f.wildHostReply(fuelHunt, "accept") || f.fuelOffer() {
				t.Fatal("no valve")
			}
			f.questItem("done:load_valve", 1)
			kills := 4
			if route == "ordered" {
				e := f.foe(r.Hunt.Patrols[4])
				f.hit(e, 0, e.MaxHP*3, "attack")
				kills++
			}
			for side := range 2 {
				k := (i + side) % 2
				site := d.Tallies.Sites[k]
				f.warp(f.place(site).point)
				f.detourHost = site
				if f.tollCard() != nil {
					t.Fatal("premature tally")
				}
				for _, target := range r.Hunt.Targets {
					e := f.foe(target.Grounds[k])
					f.hit(e, 0, e.MaxHP*3, "attack")
				}
				f.warp(f.place(site).point)
				f.detourHost = site
				act := func(verb string) { f.pierReply("reply:toll:" + site + ":" + verb) }
				if side == 0 {
					act("copy")
					f = reloadOrders(t, f)
					if f.Marks[tallyHalf] != k+1 || f.huntNotice(r).Ready {
						t.Fatal("missing clue")
					}
					continue
				}
				s := d.Tallies.Slips[uint64(f.Seed)%uint64(len(d.Tallies.Slips))]
				act(fmt.Sprintf("seal:%d", (s.Correct+1)%3))
				c := f.tollCard()
				if c == nil || f.Marks[tallySeal] != 0 || !strings.Contains(c.Clue, s.West) || !strings.Contains(c.Clue, s.East) || c.Question != d.Tallies.Wrong {
					t.Fatal("lost clues", c)
				}
				act(fmt.Sprintf("seal:%d", s.Correct))
				f = reloadOrders(t, f)
				f.detourHost = site
				if route == "ordered" {
					act("forge")
					if f.Marks[tallyChoice] != 0 {
						t.Fatal("invalidated previous order")
					}
					act("meal")
				} else {
					act(route)
				}
				act("forge")
			}
			f = reloadOrders(t, f)
			f.warp(f.place(fuelHunt).point)
			before, wins := f.Progress.XP, f.Progress.Wins
			xp := r.Hunt.XP
			for _, target := range r.Hunt.Targets {
				if route != "ordered" || target.Kind != "slime" {
					xp += killXP(f.activeLevel(), r.Level, f.rules.Foes[target.Kind].XP)
				}
			}
			if f.Marks["hunt:"+fuelHunt] != kills || !f.huntNotice(r).Ready || f.fuelPrice() != d.Forge.Price || !f.wildHostReply(fuelHunt, "complete") || f.wildHostReply(fuelHunt, "complete") || f.Progress.XP-before != xp || f.Progress.Wins != wins || f.count("iron") != 1 {
				t.Fatal("wrong credit", f.Marks[tallyChoice], f.Progress.XP-before, xp, f.Progress.Message)
			}
			f = reloadOrders(t, f)
			if route == "forge" {
				site := d.Jobs[0].Step.Site
				f.warp(f.place(site).point)
				f.detourHost = site
				f.Gold = d.Forge.Price - d.Tallies.Discount
				card := f.tollCard()
				if card == nil || len(card.Replies) != 3 {
					t.Fatal("missing discount", card)
				}
				buy := "reply:" + card.Replies[0].ID
				f.pierReply(buy)
				f.pierReply(buy)
				if f.Marks[cargoOrder] != 1 || f.Gold != 0 || f.count("iron") != 0 || f.tallySupperReady(d.Jobs[2].Step.Site) {
					t.Fatal("bad order", f.Progress.Message)
				}
				return
			}
			site := d.Jobs[2].Step.Site
			f.warp(f.place(site).point)
			f.detourHost = site
			take := "reply:toll:" + site + ":supper"
			f.pierReply(take)
			f = reloadOrders(t, f)
			f.detourHost = site
			f.pierReply(take)
			if f.count(d.Tallies.Dish) != 1 || f.fuelPrice() != d.Forge.Price {
				t.Fatal("bad ration", f.Progress.Message)
			}
		})
	}
}

func pilotFuel(p *pilgrimage, branch string) {
	save := func(stage string) {
		if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
			name := filepath.Join(dir, fmt.Sprintf("%d-%s-%s.json", p.f.Progress.Size, branch, stage))
			if _, err := os.Lstat(name); !os.IsNotExist(err) {
				p.t.Fatal(name)
			}
			if err := p.f.save(name); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	save("valve")
	start, xp, kills := p.f.Elapsed, p.f.Progress.XP, p.kills
	r := p.f.wild.Regions[2]
	p.visit(fuelHunt)
	p.turn("reply:accept:" + fuelHunt)
	if branch == "hunt" {
		p.completeDistrictHunt(r)
	} else {
		d := p.f.secondToll.cargo.Tallies
		for _, i := range []int{1, 0} {
			site := d.Sites[i]
			for _, target := range r.Hunt.Targets {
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
					} else if ground := p.f.place(id + "_ground"); !p.f.near(ground) {
						p.input(fieldCommand{Go: true, point: ground.point})
					} else {
						p.turn("engage:" + id)
					}
				}
				if p.f.Marks["sweep:"+id] == 0 {
					p.fail("missed " + id)
				}
			}
			p.visit(site)
			save(fmt.Sprintf("desk-%d", i))
			if i == 1 {
				replyPier(p.campaign, site, ":copy")
				p.checkpoint("First tally")
				continue
			}
			slip := d.Slips[uint64(p.f.Seed)%uint64(len(d.Slips))]
			replyPier(p.campaign, site, fmt.Sprintf(":seal:%d", slip.Correct))
			save("route")
			replyPier(p.campaign, site, ":"+branch)
		}
		p.visit(fuelHunt)
		save("return")
		p.turn("reply:complete:" + fuelHunt)
	}
	if p.wipes != 0 || !p.f.done(fuelHunt) {
		p.fail("missing Enna hand-in")
	}
	p.t.Logf("Charcoal %s party%d %.1fs %d kills +%d XP level %d downs %d", branch, p.f.Progress.Size, p.f.Elapsed-start, p.kills-kills, p.f.Progress.XP-xp, p.v.Level, p.downs)
	save("paid")
	if p.v.Level < 8 {
		q := p.f.secondToll.cargo.Quench.Quest
		c := p.v.Council
		if c == nil || len(c.Replies) < 2 || c.Replies[0].ID != "track:"+q.ID {
			p.fail("missing water lead")
		}
		p.t.Logf("Tobel lead: %s at %d/%d XP", c.Replies[0].Label, p.f.Progress.XP, p.f.nextLevelXP())
		p.turn("reply:track:" + q.ID)
		if p.f.Pinned != q.ID || p.f.Marks["accepted:"+q.ID] != 0 {
			p.fail("misdirected water lead")
		}
		pilotQuench(p.campaign, "ward", false)
		if p.v.Level < 8 || p.wipes != 0 {
			p.fail("water delivery failed")
		}
	}
	p.visit("clinker_camp")
}

func TestEarnedCharcoalTallies(t *testing.T) {
	src := os.Getenv("KITHLANDS_FUEL_REPLAY")
	if src == "" {
		t.Skip("set KITHLANDS_FUEL_REPLAY to a valve save from KITHLANDS_FUEL_BRANCH=hunt KITHLANDS_LOAD=solo")
	}
	for _, branch := range []string{"hunt", "forge", "meal"} {
		t.Run(branch, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, src, branch)
			party := p.f.Progress.Size > 1
			p.provisioned, p.collectNearby, p.prepared = !party, !party, !party
			pilotFuel(p, branch)
			d := &p.f.secondToll.cargo
			if branch == "forge" {
				gold := p.f.Gold
				p.visit(d.Jobs[0].Step.Site)
				save("quote")
				if p.v.Council == nil || len(p.v.Council.Replies) != 3 {
					p.fail("forge closed")
				}
				p.turn("reply:" + p.v.Council.Replies[0].ID)
				if p.f.Marks[cargoOrder] != 1 || gold-p.f.Gold != d.Forge.Price-d.Tallies.Discount {
					p.fail("forge receipt")
				}
			}
			p.visit("clinker_down")
			p.visit("rime_camp")
			p.campFit()
			pilotLoad(p, 2, party)
			if branch == "meal" {
				site := d.Jobs[2].Step.Site
				p.visit(site)
				save("supper")
				replyPier(p.campaign, site, ":supper")
				if p.f.count(d.Tallies.Dish) != 1 {
					p.fail("missing supper")
				}
			}
		})
	}
}

func TestCharcoalWaterLead(t *testing.T) {
	for _, route := range []string{"short", "active", "paid", "enough"} {
		t.Run(route, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			d := &f.secondToll.cargo
			q := d.Quench.Quest
			r := f.wild.Regions[2]
			f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:"+q.After, 1)
			f.questItem(fuelHunt, 1)
			f.questItem("hunt:"+fuelHunt, r.Hunt.Goal)
			switch route {
			case "active":
				f.questItem("accepted:"+q.ID, 1)
			case "paid":
				f.questItem("done:"+q.ID, 1)
			case "enough":
				f.awardXP(f.rules.Levels[q.Level] - f.Progress.XP)
			}
			f.journalAction("tracking:off")
			f.warp(f.place(fuelHunt).point)
			f.wildSite(f.place(fuelHunt))
			f.reply("reply:complete:" + fuelHunt)
			c := f.conversation()
			if c == nil || !c.Solved || !f.HideObjective || len(c.Replies) == 0 {
				t.Fatal("no receipt", c)
			}
			if route == "short" {
				if len(c.Replies) != 2 || c.Replies[0].ID != "track:"+q.ID || !strings.Contains(c.Replies[0].Label, "32 XP") {
					t.Fatal("no water offer", c.Replies)
				}
			} else if len(c.Replies) != 1 || c.Replies[0].ID != "track:"+r.ID {
				t.Fatal("wrong water offer", c.Replies)
			}
		})
	}
}
