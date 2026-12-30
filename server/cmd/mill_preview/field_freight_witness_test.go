package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreightWitness(t *testing.T) {
	for _, mode := range []string{"legacy", "sign", "protect"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.freight
			q := d.Jobs[1].Quest
			f.questItem("accepted:"+q.ID, 1)
			cart, book := q.To, d.Witness.Site
			if mode == "legacy" {
				f.questItem(q.Event, 1)
				f = reloadOrders(t, f)
				if p := f.freightBook(nil)[1]; p.To != d.Jobs[2].Quest.NPC || f.witnessCredit() != 0 || f.witnessSample(1) != "" {
					t.Fatal("lost old southbound cart")
				}
				return
			}
			f.warp(f.place(cart).point)
			f.detourHost = cart
			f.pierReply("reply:toll:" + cart + ":0")
			f = reloadOrders(t, f)
			if p := f.freightBook(nil)[1]; p.To != book || !strings.Contains(p.Objective, d.Witness.Clues[f.loadingRecord()]) || f.progress(q) != 0 {
				t.Fatal("missing register clue", p.Objective)
			}
			f.warp(f.place(book).point)
			f.detourHost = book
			reply := "reply:toll:" + book + ":"
			f.pierReply(reply + mode)
			f.pierReply(reply + fmt.Sprintf("row:%d", 1-f.loadingRecord()))
			if c := f.tollCard(); c == nil || !strings.Contains(c.Clue, d.Witness.Retry) || f.progress(q) != 0 {
				t.Fatal("no hint after incorrect tally", c)
			}
			f.pierReply(reply + fmt.Sprintf("row:%d", f.loadingRecord()))
			f = reloadOrders(t, f)
			f.detourHost = book
			if c := f.tollCard(); c == nil || len(c.Replies) != 2 || c.Question != d.Witness.Decision {
				t.Fatal("lost decision", c)
			}
			f.pierReply(reply + mode)
			f.detourHost = book
			f.pierReply(reply + "sign")
			if f.progress(q) != 1 || f.witnessNote() == "" || !strings.Contains(f.freightBook(nil)[1].ReadyLine, f.witnessNote()) {
				t.Fatal("missing or duplicate statement")
			}
			if mode == "protect" {
				if f.witnessCredit() != 0 || f.witnessSample(2) != d.Stock[0].Goods[1].ID {
					t.Fatal("unprotected witness")
				}
			} else if f.witnessCredit() != d.Witness.Credit || f.witnessSample(1) != "" {
				t.Fatal("invalid credit")
			}
		})
	}
}

func TestEarnedFreightWitness(t *testing.T) {
	root := os.Getenv("KITHLANDS_FREIGHT_TALLY")
	if root == "" {
		t.Skip("requires 1-freight.json and 3-freight.json before Starfall cart")
	}
	for _, n := range []int{1, 3} {
		for choice, mode := range []string{"sign", "protect"} {
			t.Run(fmt.Sprintf("%d-%s", n, mode), func(t *testing.T) {
				c := ferryCheckpoint(t, restSaveCopy(t, filepath.Join(root, fmt.Sprintf("%d-freight.json", n))))
				c.provisioned, c.dodgeWarnings = true, true
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "witness.json"), prepared: true}
				dir := os.Getenv("KITHLANDS_DRILL_SAVES")
				if dir != "" {
					dir = filepath.Join(dir, fmt.Sprintf("%d-%s", n, mode))
					if err := os.MkdirAll(dir, 0700); err != nil {
						t.Fatal(err)
					}
				}
				start, xp := p.f.Elapsed, p.f.Progress.XP
				d := c.f.secondToll.freight
				sample := d.Stock[1-choice].Goods[1].ID
				before := p.f.count(sample)
				p.runFreight(false, choice, dir)
				if !p.f.done(passBill) || p.wipes != 0 || p.f.count(sample) != before+choice || p.f.Marks[passWitness] != choice+1 {
					t.Fatal("wrong supplier payoff")
				}
				desk := d.Jobs[2].Steps[1].Site
				p.visit(desk)
				if dir != "" {
					if err := p.f.save(filepath.Join(dir, "fit.json")); err != nil {
						t.Fatal(err)
					}
				}
				gold := p.f.Gold
				price := d.Fitting.Price - (1-choice)*d.Witness.Credit
				if p.f.coatPrice() != price || len(p.f.freightCoats()) != 2 {
					t.Fatal("wrong coat terms", p.f.coatPrice(), price)
				}
				action := "reply:" + p.v.Council.Replies[len(d.Stock[choice].Goods)].ID
				p.turn(action)
				p.turn(action)
				p.checkpoint("Receipt for Edro")
				if p.f.Gold != gold-price || p.f.coatPrice() != d.Fitting.Price || p.f.count(sample) != before+choice || len(p.f.freightCoats()) != 0 {
					t.Fatal("lost or repeated payoff", p.f.Gold, gold, price)
				}
				t.Logf("WITNESS %d %s elapsed %.1fs +%d XP %dg coat +%d %s", n, mode, p.f.Elapsed-start, p.f.Progress.XP-xp, price, p.f.count(sample)-before, sample)
			})
		}
	}
}
