package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMintBoard(t *testing.T) {
	for _, trial := range []bool{false, true} {
		f := fresh(t)
		if trial {
			var err error
			f, err = testGame(t).newField(trialBandDir(t), "")
			if err != nil {
				t.Fatal(err)
			}
		}
		f.openSchool()
		f.warp(f.place(mintReturn).point)
		f.detourHost = mintReturn
		f.awardXP(f.rules.Levels[13] - f.Progress.XP)
		f.questItem("done:"+diveFinal, 1)
		if f.canCompareRoads(mintReturn) {
			t.Fatal("available before Back pay")
		}
		f.questItem("done:salt_wages", 1)
		if f.canCompareRoads(mintReturn) {
			t.Fatal("available at level 14")
		}
		f.awardXP(f.rules.Levels[14] - f.Progress.XP)
		d := &f.secondToll.mint
		if f.canCompareRoads(mintReturn) != trial || f.canCompareRoads(d.Order.Site) {
			t.Fatal("invalid cap or station")
		}
		if !trial {
			continue
		}
		open := func(name string) *councilCard {
			f.reply("reply:toll:" + mintReturn + ":" + name)
			c := f.tollCard()
			if c == nil {
				t.Fatal("missing notice", name)
			}
			return c
		}
		f.setCount(d.Order.Item, 0)
		f.setCount(f.secondToll.shoals.Canvas.Item, 0)
		f.Gold = 2
		initial := f.tollCard()
		c := open("compare")
		if !strings.Contains(c.Question, "2g") || !strings.Contains(c.Clue, fmt.Sprint(d.Order.Price)) {
			t.Fatal("missing budget", c)
		}
		c = open("compare:ash")
		if !strings.Contains(c.Clue, d.Board.Grate[0]) {
			t.Fatal("no ore", c)
		}
		c = open("compare:coast")
		if !strings.Contains(c.Clue, d.Board.Guard[0]) {
			t.Fatal("no meal", c)
		}
		if !reflect.DeepEqual(initial, open("compare:back")) {
			t.Fatal("cage options changed")
		}
		f.setCount(d.Order.Item, 2)
		f.setCount(f.secondToll.shoals.Canvas.Item, 2)
		open("compare")
		if !strings.Contains(open("compare:ash").Clue, d.Board.Grate[1]) || !strings.Contains(open("compare:coast").Clue, d.Board.Guard[1]) {
			t.Fatal("spare items ignored")
		}
		f.detourHost = ""
		f.visitToll(f.place(mintReturn))
		if f.tollCard().Quest == d.Board.Title || d.Board.page != "" {
			t.Fatal("reopened in notice")
		}
		f.questItem(mintOrdered, 1)
		if !strings.Contains(open("compare").Clue, d.Board.Missing) {
			t.Fatal("recut offered without the original")
		}
		open("compare:back")
		f.storeGear(f.mintWeapon(d.Order.affixes[0]))
		h := f.Lineup[f.Leader]
		trade := d.Order.Recut.Trades[0]
		study := f.Studies[h]
		study.Primaries = []string{trade}
		study.Practice = map[string]int{trade: 5}
		f.Studies[h] = study
		if !strings.Contains(open("compare").Clue, fmt.Sprintf(d.Board.Recut, d.Order.Recut.Personal)) {
			t.Fatal("missing artisan price")
		}
		open("compare:back")
		f.questItem("accepted:coal_wind", 1)
		if f.canCompareRoads(mintReturn) {
			t.Fatal("still offering both roads")
		}
	}
}

func TestEarnedMintBoard(t *testing.T) {
	root, source := os.Getenv("KITHLANDS_RESERVE_DIR"), os.Getenv("KITHLANDS_MATCHED_SOLO")
	if root == "" || source == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR and KITHLANDS_MATCHED_SOLO for both Mint founders")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			var p *pilgrimage
			if mode == "solo" {
				p = soloMintRoad(t, source, dir)
			} else {
				p, _ = reservePilot(t, filepath.Join(root, "trio183.json"), dir)
			}
			reopen := func() {
				if mode == "trio" {
					trialCheckpoint(p, dir)
					return
				}
				if err := p.f.save(p.path); err != nil {
					t.Fatal(err)
				}
				f, err := trialGame20(t).newField(dir, p.path)
				if err != nil {
					t.Fatal(err)
				}
				p.f = f
				p.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			}
			p.turn("pin:coal_wind")
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			for _, site := range []string{mintLift, mintReturn} {
				p.visit(site)
				f := p.f
				first := p.v.Council
				if first == nil || f.Pinned != "coal_wind" {
					p.fail("lost cage or pin")
				}
				p.saveMintGuide(mode + "-" + site)
				gold, start, held, flags := f.Gold, f.anchor(), maps.Clone(f.Goods), maps.Clone(f.Marks)
				d := &f.secondToll.mint.Board
				for _, step := range []struct{ verb, title string }{{"compare", d.Title}, {"compare:ash", d.Ash}, {"compare:coast", d.Coast}, {"compare:back", first.Quest}} {
					replyPier(p.campaign, site, ":"+step.verb)
					c := p.v.Council
					if c == nil || c.Quest != step.title || f.Gold != gold || f.anchor() != start || !maps.Equal(held, f.Goods) || !maps.Equal(flags, f.Marks) || f.Pinned != "coal_wind" {
						p.fail("notice changed the journey " + step.verb)
					}
					if site == mintReturn {
						t.Log(c.Quest, c.Question, c.Clue)
					}
				}
				if !reflect.DeepEqual(first, p.v.Council) {
					p.fail("lost cage controls")
				}
				if site == mintLift {
					replyPier(p.campaign, site, ":descend")
					reopen()
				} else {
					replyPier(p.campaign, site, ":compare")
					reopen()
					p.visit(site)
					if p.v.Council == nil || !reflect.DeepEqual(first, p.v.Council) {
						p.fail("lost cage on reload")
					}
					if mode == "solo" {
						replyPier(p.campaign, site, ":ascend")
						if !p.f.near(p.f.place(mintLift)) {
							p.fail("ascend blocked")
						}
					} else {
						replyPier(p.campaign, site, ":quay")
						if !p.f.near(p.f.place("salt_out")) {
							p.fail("quay transfer blocked")
						}
					}
				}
			}
		})
	}
}
