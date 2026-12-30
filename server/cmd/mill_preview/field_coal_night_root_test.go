package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNightRoot(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place(sowDoor).point)
	for _, s := range f.secondToll.coal.ShiftLine.Stops {
		f.questItem("done:"+s.After, 1)
	}
	f.questItem("done:coal_roof", 1)
	f.questItem(shiftPaid, 1)
	f.questItem("accepted:"+nightQuest, 1)
	d := f.secondToll.coal.Night
	r := d.Root
	f.setCount(r.Leaf, 1)
	f.setCount(r.Water, 1)
	try := func() {
		for _, act := range []string{"open", "root", fmt.Sprintf("eye%d", r.Correct), "cut"} {
			f.nightReply(sowDoor, act)
		}
	}
	try()
	if f.Marks[nightSprig] != 0 || f.count(r.Leaf) != 1 {
		t.Fatal("untrained cutting")
	}
	f.warpInFormation(f.place("coal_bunks").point)
	pulse(f, fieldCommand{Action: "trade:learn:" + r.Trade})
	if !f.hasProfession(r.Trade) {
		t.Fatal("no herbalist")
	}
	try()
	f.warpInFormation(f.place(sowDoor).point)
	f.memories = append(f.memories, questDef{ID: "night_delivery", Item: r.Water, Goal: 1})
	f.questItem("accepted:night_delivery", 1)
	try()
	if f.Marks[nightSprig] != 0 || f.count(r.Water) != 1 {
		t.Fatal("reserved water or remote mix")
	}
	delete(f.Marks, "accepted:night_delivery")
	f.nightReply(sowDoor, "open")
	f.nightReply(sowDoor, "burn")
	if f.Marks[nightSprig] != 0 {
		t.Fatal("bypassed identification")
	}
	try()
	if f.Marks[nightSprig] != 1 || f.count(r.Water) != 0 || f.count(r.Leaf) != 0 || f.count(r.Yield) != 1 {
		t.Fatal("wrong exchange")
	}
	f.setCount(r.Leaf, 1)
	f.setCount(r.Water, 1)
	try()
	if f.count(r.Leaf) != 1 || f.count(r.Water) != 1 || f.count(r.Yield) != 1 {
		t.Fatal("repeat harvest")
	}
}

func TestEarnedNightRoot(t *testing.T) {
	if os.Getenv("KITHLANDS_NIGHT_ROOT_SOLO") == "" && os.Getenv("KITHLANDS_NIGHT_ROOT_TRIO") == "" {
		t.Skip("set KITHLANDS_NIGHT_ROOT_SOLO or KITHLANDS_NIGHT_ROOT_TRIO to post-roof wagon saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		src := os.Getenv("KITHLANDS_NIGHT_ROOT_" + strings.ToUpper(name))
		if src == "" {
			continue
		}
		for route, outcome := range []string{"cut", "burn"} {
			t.Run(name+"-"+outcome, func(t *testing.T) {
				g := trialGame20(t)
				path := restSaveCopy(t, src)
				f, err := g.newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, provisioned: true, low: 100, pressure: &partyPressure{}}
				p := &pilgrimage{campaign: c, path: path, trialDir: dir}
				if f.Progress.Size != 1+2*side || !f.near(f.place(coalHome)) || !f.done("coal_roof") || f.Marks[nightSprig] != 0 {
					t.Fatal("need a completed Orchard at the tram")
				}
				save := func(tag string) {
					if out := os.Getenv("KITHLANDS_NIGHT_ROOT_PROOF"); out != "" {
						if err := c.f.writeSave(filepath.Join(out, name+"-"+outcome+"-"+tag+".json"), os.Link); err != nil {
							t.Fatal(err)
						}
					}
				}
				reload := func() { trialCheckpoint(p, dir); f = c.f }
				d := f.secondToll.coal.Night
				r, q := d.Root, d.Quest
				start := f.Elapsed
				if f.Marks[shiftPaid] == 0 {

					pierChoice(c, coalScales, ":line:open")
					replyPier(c, coalScales, ":line:hire")
				} else {
					pierChoice(c, coalHome, ":line:open")
					replyPier(c, coalHome, ":line:ride:"+coalScales)
				}
				c.acceptQuest(q.ID)
				c.visit("coal_bunks")
				c.tick("trade:learn:" + r.Trade)
				if !f.hasProfession(r.Trade) {
					c.fail("no training")
				}
				for _, b := range f.provisionBundles(coalStall) {
					if f.count(b.Item) < 3 {
						pierChoice(c, coalStall, ":"+b.action(f.Gold))
					}
				}
				pierChoice(c, coalScales, ":line:open")
				replyPier(c, coalScales, ":line:ride:"+d.Stages[2].Site)
				leaves := f.count(r.Leaf)
				c.visit(r.Patch)
				if f.count(r.Leaf) <= leaves || f.Refill[r.Patch] <= f.Elapsed {
					c.fail("no yard harvest")
				}
				c.visit(d.Stages[2].Site)
				if c.v.Council != nil && slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":line:open") }) {
					replyPier(c, d.Stages[2].Site, ":line:open")
				}
				replyPier(c, d.Stages[2].Site, ":line:ride:"+sowDoor)
				save("offer")
				pierChoice(c, sowDoor, ":night:open")
				leaves, water, output, practice := f.count(r.Leaf), f.count(r.Water), f.count(r.Yield), f.tradeXP(r.Trade)
				replyPier(c, sowDoor, ":night:root")
				replyPier(c, sowDoor, fmt.Sprintf(":night:eye%d", 1-r.Correct))
				if c.v.Council == nil || c.v.Council.Clue != r.Retry || f.count(r.Leaf) != leaves || f.count(r.Water) != water {
					c.fail("wrong root charged")
				}
				replyPier(c, sowDoor, fmt.Sprintf(":night:eye%d", r.Correct))
				replyPier(c, sowDoor, ":night:"+outcome)
				if f.count(r.Leaf) != leaves-1 || f.count(r.Water) != water-1 || f.tradeXP(r.Trade) <= practice || f.Marks[nightSprig] != route+1 {
					c.fail("wrong stain")
				}
				trained := f.tradeXP(r.Trade)
				reload()
				pierChoice(c, sowDoor, ":night:open")
				replyPier(c, sowDoor, ":night:aid")
				replyPier(c, sowDoor, ":night:away")
				reload()
				if f.Marks[nightSprig] != route+1 || f.count(r.Yield) != output+1-route || f.tradeXP(r.Trade) != trained {
					c.fail("lost cutting on restart")
				}
				pierChoice(c, sowDoor, ":night:open")
				choice := "aid"
				if side == 0 {
					choice = "iron"
				}
				replyPier(c, sowDoor, ":night:"+choice)
				if side == 1 {
					c.input(fieldCommand{Formation: "spread"})
				}
				for i, s := range d.Stages {
					if i > 0 {
						for k, hp := range f.Progress.HP[:f.Progress.Size] {
							if hp > 0 && hp*4 < f.member(f.Progress, k).MaxHP*3 && f.count("ration") > 0 {
								c.packedBreak(k, "ration")
							}
							if hp > 0 && f.Mana[k] < 50 && f.count("water") > 0 {
								c.packedBreak(k, "water")
							}
						}
						if i == 1 {
							c.visit(s.Site)
							save("bowl")
						}
						pierChoice(c, s.Site, ":night:open")
					}
					act := "kit"
					if side == 0 {
						act = "split"
					}
					if i == 0 {
						act = "lure"
					}
					smoked := i == 1 && route == 1
					if smoked {
						act = "smoke"
					}
					stamp := f.Elapsed
					replyPier(c, s.Site, ":night:"+act)
					if !c.v.Combat {
						c.fail("missing fight")
					}
					if smoked {
						if f.Marks[nightWave] != 2 || f.Marks[nightQueue] != 1 {
							c.fail("did not isolate pitch")
						}
						reload()
						if f.Marks[nightWave] != 2 || f.Marks[nightQueue] != 1 || f.nightDormant(s.Foes[1]) || !f.nightDormant(s.Foes[0]) || !f.nightDormant(s.Foes[2]) {
							c.fail("lost screen on reload")
						}
					}
					released := false
					for n := 0; n < 1600 && c.wipes == 0; n++ {
						if c.v.Combat {
							c.fight()
							continue
						}
						pending := f.Marks[nightQueue]
						if pending == 0 {
							break
						}
						if smoked {
							if pending != 1 || released {
								c.fail("wrong attacker waiting")
							}
							reload()
						}
						pierChoice(c, s.Site, ":night:open")
						if pending == 4 && f.nightSpare(s.Item) {
							replyPier(c, s.Site, ":night:divert")
							break
						}
						replyPier(c, s.Site, ":night:release")
						if smoked {
							if f.Marks[nightWave] != 1 || f.Marks[nightQueue] != 0 || !f.nightDormant(s.Foes[2]) {
								c.fail("hound joined through smoke")
							}
							released = true
						}
					}
					t.Logf("%s %s %.1fs HP=%v mana=%v kits=%d wedges=%d", s.Site, act, f.Elapsed-stamp, f.Progress.HP, f.Mana, f.Marks[nightAid], f.Marks[nightTools])
					if released != smoked || c.wipes != 0 || f.Marks[nightEvent] != i+2 {
						c.fail("stalled cart")
					}
				}
				pierChoice(c, coalScales, ":night:open")
				replyPier(c, coalScales, ":night:end1")
				c.visit(q.NPC)
				p.turnInFitting(q, 0)
				reload()
				if !f.done(q.ID) || f.Marks[nightSprig] != route+1 || f.count(r.Yield) != output+1-route || f.PaidQuests[q.ID].GearID == "" {
					c.fail("lost final result")
				}
				t.Logf("Night herbs %.1fs minimum HP %d%% downs %d wipes %d", f.Elapsed-start, c.low, c.downs, c.wipes)
			})
		}
	}
}
