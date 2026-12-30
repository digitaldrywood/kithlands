package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func savePumpRoad(p *pilgrimage, label string) {
	if dir := os.Getenv("KITHLANDS_PUMP_PROOF"); dir != "" {
		if err := p.f.writeSave(filepath.Join(dir, fmt.Sprintf("%d-%s.json", p.f.Progress.Size, label)), os.Link); err != nil {
			p.t.Fatal(err)
		}
	}
}

func pilotPumpEvidence(p *pilgrimage, path int) {
	f := p.f
	start, xp := f.Elapsed, f.Progress.XP
	savePumpRoad(p, "start")
	pilotSaltSound(p, false, path, 2)
	savePumpRoad(p, "choice")
	p.sharesRecovery()
	if f.intakePacking() != "" || f.count("ration") <= f.ingredientClaims().needed("ration")+2 {
		for _, b := range f.provisionBundles(courtLarder) {
			if b.Item == "ration" && f.Gold >= b.Price {
				before := f.count(b.Item)
				pierChoice(p.campaign, courtLarder, ":"+b.action(f.Gold))
				if f.count(b.Item) != before+b.Count {
					p.fail("missing Court supplies")
				}
				p.t.Logf("Larder +%d for %dg before Eleven buttons", b.Count, b.Price)
				break
			}
		}
	}
	pilotPumpRoll(p, path-1, 1, path-1, func(label string) {
		if label == "claim" {
			savePumpRoad(p, label)
		}
	}, true)
	if f != p.f || f.done("salt_cove") || p.v.Level < 14 || f.mintAccess() {
		p.fail("lost pump route")
	}
	savePumpRoad(p, "roll")
	p.visit("salt_linn")
	savePumpRoad(p, "linn")
	p.t.Logf("Payroll fork L%d +%dXP %.1fs", f.level(), f.Progress.XP-xp, f.Elapsed-start)
}

func pilotPayWindow(p *pilgrimage, path int) {
	f := p.f
	if f.done("salt_cove") || f.Marks[underCounter] != path || !f.done("salt_wages") || !f.intakeOpen(mintPayWindow) {
		p.fail("missing pay window")
	}
	pierChoice(p.campaign, mintLift, ":descend")
	p.visit(mintPayWindow)
	savePumpRoad(p, "window")
	d := f.underService()
	if p.v.Council == nil || !strings.Contains(p.v.Council.Clue, f.intakeCrew().Line) {
		p.fail("missing Nell’s runner")
	}
	if f.count(d.Supply) > f.ingredientClaims().needed(d.Supply) {
		gold, n, qty := f.Gold, f.count(d.Supply), f.count(d.Reward)
		replyPier(p.campaign, mintPayWindow, fmt.Sprintf(":pump:trade:%d", gold))
		if f.Gold != gold-d.Fee || f.count(d.Supply) != n-1 || f.count(d.Reward) != qty+1 {
			p.fail("lost exchange")
		}
		p.t.Logf("Paid %dg + 1 %s for %s", d.Fee, d.Supply, d.Reward)
	}
	pierChoice(p.campaign, mintReturn, ":ascend")
}

func TestMintEvidence(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:salt_flask", 1)
	f.setCount("ration", 0)
	if f.intakePacking() == "" {
		t.Fatal("no food lead")
	}
	f.setCount("ration", f.secondToll.works.undertow.Supplies.Meals)
	if f.intakePacking() != "" {
		t.Fatal("warned a stocked visitor")
	}
	f.questItem("accepted:"+mintStart, 1)
	f.questItem("done:"+underJob, 1)
	f.questItem(underExit, 1)
	if f.mintAccess() {
		t.Fatal("skipped Linn")
	}
	f.questItem("done:salt_moth", 1)
	if !f.mintAccess() {
		t.Fatal("missing payroll")
	}
	delete(f.Marks, underExit)
	if f.mintAccess() {
		t.Fatal("invalid rescue")
	}
	f.questItem("done:salt_cove", 1)
	if !f.mintAccess() {
		t.Fatal("lost ordinary route")
	}
	f.questItem(underExit, 1)
	f.questItem("done:salt_wages", 1)
	f.questItem(mintWages, 2)
	if f.intakeOpen(mintPayWindow) || !f.intakeOpen(underPrefix+"board") {
		t.Fatal("changed existing settlement")
	}
}

func TestUndertowPayWindow(t *testing.T) {
	for _, row := range []struct{ shift, first int }{{1, 1}, {2, 1}, {2, 2}, {1, 2}} {
		t.Run(fmt.Sprintf("shift%d-first%d", row.shift, row.first), func(t *testing.T) {
			f := mintPilot(t, false).f
			window := f.place(mintPayWindow)
			f.warp(window.point)
			f.questItem("done:"+underJob, 1)
			f.questItem(underExit, row.shift)
			f.questItem("done:salt_payroll", 1)
			f.questItem("accepted:salt_wages", 1)
			card := f.pierCard(window)
			if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, f.intakeCrew().First) {
				t.Fatalf("missing delivery conditions %+v", card)
			}
			f.mintReply(window.ID, fmt.Sprintf("0:%d", row.first-1))
			if f.intakeOpen(window.ID) || f.Marks[mintWages] != row.first {
				t.Fatal("trading before hand-in")
			}
			f.questItem("done:salt_wages", 1)
			if !f.intakeOpen(underPrefix+"board") || f.intakeOpen(window.ID) != (row.shift == row.first) {
				t.Fatal("misdirected runner")
			}
			svc := f.underService()
			f.setCount(svc.Supply, 3)
			f.Gold = 99
			before := f.count(svc.Reward)
			for range 2 {
				f.mintReply(window.ID, "pump:trade:99")
			}
			n := 0
			if row.shift == row.first {
				n = 1
			}
			if f.count(svc.Supply) != 3-n || f.count(svc.Reward) != before+n || f.Gold != 99-n*svc.Fee {
				t.Fatal("stale or unauthorized exchange")
			}
			f.warp(f.place(mintReturn).point)
			f.mintReply(window.ID, fmt.Sprintf("pump:trade:%d", f.Gold))
			if f.count(svc.Supply) != 3-n {
				t.Fatal("remote sale")
			}
		})
	}
}

func TestEarnedMintEvidence(t *testing.T) {
	root := os.Getenv("KITHLANDS_PUMP_SOURCES")
	if root == "" {
		t.Skip("needs fresh L14 solo and trio saves at the Shares before departing for Linn")
	}
	dir := trialBandDir(t)
	for _, size := range []int{1, 3} {
		for _, paper := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-roll-%t", size, paper), func(t *testing.T) {
				p := trialMintRoad(t, filepath.Join(root, fmt.Sprintf("%d-start.json", size)), dir, size)
				p.continuous, p.provisioned = true, size == 1
				f := p.f
				if f.done("salt_moth") || !f.done(worksEnd) || f.done(underJob) || f.done("salt_cove") || f.done(mintStart) {
					t.Fatal("wrong fork")
				}
				start, xp := f.Elapsed, f.Progress.XP
				path := 2
				if size == 3 {
					path = 1
				}
				if paper {
					pilotPumpEvidence(p, path)
					if !mintGuideEntry(t, p.v, "salt_cove").Offer {
						t.Fatal("lost ordinary box")
					}
				} else {
					pilotSaltSound(p, false, path, 3)
					if !mintGuideEntry(t, p.v, underJob).Offer {
						t.Fatal("lost pumpworks")
					}
				}
				if !mintGuideEntry(t, p.v, mintStart).Offer || f.mintAccess() {
					t.Fatal("entry before acceptance")
				}
				t.Logf("Evidence %.1fs +%d XP, tracker %s", f.Elapsed-start, f.Progress.XP-xp, p.v.Guidance)
				pilotMint(p, path, size == 3)
				if paper {
					pilotPayWindow(p, path)
				}
				if p.wipes != 0 || p.f != f || !f.done("salt_wages") || f.done("salt_cove") == paper || f.done(underJob) != paper || f.intakeOpen(mintPayWindow) != paper {
					t.Fatal("lost route at Mint")
				}
				t.Logf("Mint paid %.1fs +%d XP, low %d%%", f.Elapsed-start, f.Progress.XP-xp, p.low)
				p.continuous = false
				trialCheckpoint(p, dir)
				if !p.f.mintAccess() || p.f.intakeOpen(mintPayWindow) != paper {
					t.Fatal("lost access after return")
				}
			})
		}
	}
}
