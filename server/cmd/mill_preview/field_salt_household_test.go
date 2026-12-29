package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedHousehold(t *testing.T) {
	src := os.Getenv("KITHLANDS_WRIT_FREIGHT")
	if src == "" {
		t.Skip("needs earned level 10 Saffron Quay save after freight")
	}
	for _, arm := range []struct {
		name                                   string
		arrival, branch, pick, bearer, choices int
	}{{"carry", 3, 1, 0, handCarry, 2}, {"runner", 1, 2, 2, handRunner, 3}} {
		t.Run(arm.name, func(t *testing.T) {
			path := restSaveCopy(t, src)
			c := ferryCheckpoint(t, path)
			p := &pilgrimage{campaign: c, path: path, continuous: true}
			save := func(tag string) {
				if dir := os.Getenv("KITHLANDS_WRIT_SAVES"); dir != "" {
					out := filepath.Join(dir, arm.name+"-"+tag+".json")
					if _, err := os.Lstat(out); !os.IsNotExist(err) {
						t.Fatal("occupied output", out)
					}
					if err := p.f.save(out); err != nil {
						t.Fatal(err)
					}
				}
			}
			start := p.f.Elapsed
			pilotSaltArrival(p, arm.arrival)
			pilotSaltHearing(p, arm.branch, arm.branch, func(p *pilgrimage, s diveStep) int {
				p.visit(s.Site)
				save("court")
				if p.v.Council == nil || len(s.Choices) != arm.choices || !strings.Contains(p.v.Council.Clue, p.f.secondToll.salt.Depths[p.f.saltDepth()].House) {
					t.Fatal("missing hearing", s)
				}
				return arm.pick
			})
			if p.f.Marks[householdPaper] != arm.bearer {
				p.fail("wrong bearer")
			}
			p.visit("salt_camp")
			p.campFit()
			pilotNight(p, 4, arm.branch)
			p.visit("salt_camp")
			pilotSaltWorks(p, false, 3)
			pilotSaltSound(p, false, arm.branch, 1)
			pilotNight(p, 5, arm.branch)
			pilotSaltWorks(p, false, 4)
			pilotSaltSound(p, false, arm.branch, 3)
			pilotMintShift(p, arm.branch, false, nil, func(p *pilgrimage, q questDef) {
				s := p.f.mintStep(2, 0)
				p.visit(s.Site)
				save("writ")
				replyPier(c, s.Site, ":0:1")
				s = p.f.mintStep(2, 1)
				mintGuide(p, q.ID, s.Site, true)
				p.visit(s.Site)
				save("foil")
				replyPier(c, s.Site, fmt.Sprintf(":foil:%d", 1-s.Correct))
				if p.f.Marks[householdCase] != wrongFoil || p.f.progress(q) != 1 {
					p.fail("wrong stub served")
				}
				save("retry")
				pierChoice(c, s.Site, fmt.Sprintf(":foil:%d", s.Correct))
				if p.f.Marks[householdCase] != saleStopped || p.f.progress(q) != 1 || p.f.familyShop(s.Site) {
					p.fail("premature counter")
				}
			})
			p.continuous = false
			p.checkpoint("Paid shift")
			if p.wipes != 0 || !p.f.done("salt_payroll") || p.f.Marks[householdCase] != saleStopped {
				p.fail("sale went ahead")
			}
			pierChoice(c, mintLift, ":descend")
			site := p.f.secondToll.mint.Jobs[2].Steps[1].Site
			p.visit(site)
			save("shop")
			b := p.f.secondToll.dive.Larder.Bundles[0]
			stock, gold := p.f.count(b.Item), p.f.Gold
			replyPier(c, site, ":"+b.action(gold))
			if p.f.count(b.Item) != stock+b.Count || p.f.Gold != gold-b.Price {
				p.fail("missing meal")
			}
			pierChoice(c, mintReturn, ":ascend")
			site = p.f.secondToll.salt.Jobs[1].Steps[0].Site
			p.visit(site)
			save("rail")
			if p.v.Council == nil || !strings.Contains(p.v.Council.Clue, p.f.secondToll.salt.Depths[p.f.saltDepth()].House) {
				p.fail("missing supper counter")
			}
			t.Logf("%s from freight to rail %.1fs %d fights %d downs", arm.name, p.f.Elapsed-start, p.kills, p.downs)
		})
	}
}

func TestHouseholdContinuity(t *testing.T) {
	for _, mode := range []string{"old", "decline", "withdraw", "paid"} {
		t.Run(mode, func(t *testing.T) {
			p := mintPilot(t, false)
			f := p.f
			f.Seed |= 1
			jobs := f.secondToll.mint.Jobs
			q := jobs[2].Quest
			for _, j := range jobs[:2] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem("mint:roll", 1)
			f.questItem("done:"+saltWrit, 1)
			f.questItem(saltSettlement, 2)
			f.questItem(diveRuling, 2)
			if mode != "old" {
				f.questItem(householdPaper, handRunner)
			}
			station := func(n int) *councilCard {
				s := f.mintStep(2, n)
				f.warp(f.place(s.Site).point)
				f.detourHost = s.Site
				c := f.tollCard()
				if c == nil {
					t.Fatal("missing station", s.Site)
				}
				return c
			}
			reply := func(n, k int) {
				c := station(n)
				if k >= len(c.Replies) {
					t.Fatal("missing answer", c)
				}
				f.reply("reply:" + c.Replies[k].ID)
			}
			f = reloadOrders(t, f)
			west := station(0)
			if mode == "old" {
				if len(west.Replies) != 1 || f.stayedHouse() != "" {
					t.Fatal("retroactive sale")
				}
				reply(0, 0)
			} else if mode == "decline" {
				reply(0, 0)
			} else {
				reply(0, 1)
				f = reloadOrders(t, f)
				if !f.householdPending() || f.progress(q) != 1 {
					t.Fatal("lost pending stub")
				}
				c := station(1)
				f.reply("reply:toll:" + jobs[2].Steps[1].Site + ":1:1")
				if f.progress(q) != 1 || len(c.Replies) != 3 || !strings.Contains(c.Clue, f.secondToll.salt.Depths[1].House) {
					t.Fatal("used old stamp command")
				}
				retry := "reply:" + c.Replies[2].ID
				if mode == "withdraw" {
					reply(1, 2)
				} else {
					reply(1, f.saltDepth())
				}
				station(1)
				f.reply(retry)
			}
			f = reloadOrders(t, f)
			s := f.mintStep(2, 1)
			if s.Site != jobs[2].Steps[1].Site || f.householdPending() {
				t.Fatal("stuck at wheel")
			}
			reply(1, s.Correct)
			if f.progress(q) != q.Goal || f.familyShop(s.Site) {
				t.Fatal("payroll bypass")
			}
			f.questItem("done:"+q.ID, 1)
			f = reloadOrders(t, f)
			if f.familyShop(s.Site) != (mode == "paid") || f.familyShop(f.secondToll.salt.Jobs[1].Steps[0].Site) != (mode == "paid") {
				t.Fatal("wrong family outcome")
			}
			if (mode == "withdraw" || mode == "decline") && f.stayedHouse() != f.familyLine(f.secondToll.mint.Stay.Shelter) {
				t.Fatal("missing consequence")
			}
		})
	}
}

func pilotTraceSale(p *pilgrimage, q questDef) {
	p.t.Helper()
	f := p.f
	if f.Marks[householdPaper] == 0 {
		p.fail("no household at the mint")
	}
	start := f.Elapsed
	pierChoice(p.campaign, f.mintStep(2, 0).Site, ":0:1")
	if !f.householdPending() {
		p.fail("no trace on the writ")
	}
	s := f.mintStep(2, 1)
	mintGuide(p, q.ID, s.Site, true)
	pierChoice(p.campaign, s.Site, fmt.Sprintf(":foil:%d", s.Correct))
	if f.Marks[householdCase] != saleStopped || f.progress(q) != 1 {
		p.fail("sale not stopped before payroll")
	}
	p.t.Logf("Writ traced %.1fs bearer=%d clerk=%s", f.Elapsed-start, f.Marks[householdPaper], s.Site)
}
