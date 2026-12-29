package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDockPassage(t *testing.T) {
	dir := trialBandDir(t)
	p := mintPilot(t, true)
	if p.f.dockPassageAvailable() {
		t.Fatal("available at live cap")
	}
	trialCheckpoint(p, dir)
	f := p.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	d := &f.secondToll.shoals.Passage
	f.questItem("done:shoal_post", 1)
	f.questItem("accepted:"+passageQuest, 1)
	f.questItem(shoalFirst, 1)
	if n, _ := f.dockPassageStage(d.Steps.Site); n != -1 {
		t.Fatal("skipped Haul")
	}
	f.questItem("done:shoal_master", 1)
	if n, _ := f.dockPassageStage(d.Steps.Site); n != 0 {
		t.Fatal("missing first step")
	}
	f.questItem(d.Quest.Event, 1)
	c := d.Crews[0]
	if q := f.dockPassageQuest(); q.To != c.Site || !strings.Contains(q.Objective, "Tilla") {
		t.Fatal("meal-first did not leave Tilla on the pier", q.To)
	}
	f.setCount(c.Item, c.Count)
	f.Gold = d.Fee - 1
	f.warpInFormation(f.place(c.Site).point)
	f.detourHost = c.Site
	worker := f.Lineup[f.Leader]
	rec := f.Studies[worker]
	if rec.Training == nil {
		rec.Training = map[string]tradeTraining{}
	}
	rec.Training[c.Trade] = tradeTraining{Skill: 1, Cap: 75}
	f.Studies[worker] = rec
	ticket := "reply:toll:" + c.Site + ":passage:work:" + worker
	f.reply("reply:toll:" + c.Site + ":passage:hire")
	if f.Gold != d.Fee-1 || f.progress(d.Quest) != 1 {
		t.Fatal("unfunded hire")
	}
	f.memories = append(f.memories, questDef{ID: "spare_wrap", Item: c.Item, Goal: 1})
	f.questItem("accepted:spare_wrap", 1)
	f.reply(ticket)
	if f.count(c.Item) != c.Count || f.progress(d.Quest) != 1 {
		t.Fatal("spent a reserved bandage")
	}
	f.questItem("done:spare_wrap", 1)
	f.reply(ticket)
	if f.count(c.Item) != 0 || f.progress(d.Quest) != 2 {
		t.Fatal("missing treatment", f.tollCard())
	}
	f.setCount(c.Item, c.Count)
	f.detourHost = c.Site
	f.reply(ticket)
	if f.count(c.Item) != c.Count || f.progress(d.Quest) != 2 {
		t.Fatal("double charge")
	}
	f.warpInFormation(f.place(lightReturn).point)
	f.detourHost = lightReturn
	f.reply("reply:toll:" + lightReturn + ":passage:mint")
	if !f.near(f.place(lightReturn)) {
		t.Fatal("early boat")
	}
}

func TestEarnedDockPassage(t *testing.T) {
	root := os.Getenv("KITHLANDS_PAY_BOAT")
	if root == "" {
		t.Skip("directory with preset-won.json and three/active-payout.json from both Haul endings before Aster")
	}
	dir := trialBandDir(t)
	for watch, path := range []string{"preset-won.json", "three/active-payout.json"} {
		name := []string{"day", "night"}[watch]
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, path), name)
			c := p.campaign
			f := p.f
			d := &f.secondToll.shoals.Passage
			if f.dockWatches() != watch || f.done(d.Quest.After) {
				t.Fatal("wrong crew")
			}
			c.visit(d.Quest.NPC)
			p.turnInFitting(f.secondToll.shoals.Jobs[16].Quest, 0)
			save("offer")
			before, paid, clock := f.Progress.XP, f.Gold, f.Elapsed
			c.acceptQuest(passageQuest)
			crew := d.Crews[f.shoalIndex(shoalFirst)]
			stock := f.count(crew.Item)
			for n := range d.Quest.Goal {
				s := f.dockPassagePrompt(n)
				mintGuide(p, passageQuest, s.Site, true)
				c.visit(s.Site)
				if n == 1 {
					save("crew")
					if watch == 0 {
						replyPier(c, s.Site, ":passage:work:"+f.Lineup[f.Leader])
						stock -= crew.Count
					} else {
						replyPier(c, s.Site, ":passage:hire")
						paid -= d.Fee
					}
					trialCheckpoint(p, dir)
					f = p.f
				} else {
					if n == 2 {
						replyPier(c, s.Site, fmt.Sprintf(":passage:%d:%d", n, 1-s.Correct))
						if f.progress(d.Quest) != n || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, crew.Wrong) {
							t.Fatal("wrong lever gave no warning", c.v.Council)
						}
					}
					replyPier(c, s.Site, fmt.Sprintf(":passage:%d:%d", n, s.Correct))
				}
				if f.progress(d.Quest) != n+1 || f.Gold != paid || f.count(crew.Item) != stock {
					t.Fatal("wrong receipt", n, f.Gold, paid, f.progress(d.Quest), f.count(crew.Item), stock)
				}
			}
			c.visit(d.Quest.NPC)
			arrival := f.Progress.XP
			c.claim(passageQuest)
			if f.Progress.XP != arrival || f.PaidQuests[passageQuest].XP != 0 || f.Gold != paid || f.count(crew.Item) != stock || !f.done(passageQuest) {
				t.Fatal("unexpected pay", f.Progress.XP, before, f.Gold, paid)
			}
			save("route")
			t.Logf("Passage %.1fs approach combat XP %d, assignment XP 0, gold %d, %d %s left, %s", f.Elapsed-clock, arrival-before, paid, stock, crew.Item, f.dockPassageQuest().Coda)
			trialCheckpoint(p, dir)
			f = p.f
			row := journalEntry{ID: "salt_temper", Action: "use:" + f.secondToll.mint.Order.Site}
			if !f.shoalDirection(&row, f.anchor()) || row.Action != "use:"+lightReturn || row.Label != d.Rides[0] {
				t.Fatal("wrong Mint marker", row.Label)
			}
			c.visit(lightReturn)
			save("sail")
			card := c.v.Council
			if card == nil || len(card.Replies) != 2+watch || !strings.HasSuffix(card.Replies[0].ID, ":cross") {
				t.Fatal("lost original crossing", card)
			}
			if watch == 0 {
				c.turn("reply:toll:" + lightReturn + ":passage:wagon")
				if !f.near(f.place(lightReturn)) {
					t.Fatal("wrong watch got wagon")
				}
				replyPier(c, lightReturn, ":passage:mint")
				if !f.near(f.place(mintLift)) {
					t.Fatal("wrong landing")
				}
				pierChoice(c, mintLift, ":descend")
				if !f.inMint(f.anchor()) {
					t.Fatal("Mint inaccessible")
				}
				pierChoice(c, mintReturn, ":ascend")
			} else {
				row = journalEntry{ID: "coal_call", Action: "use:" + coalTram}
				if !f.shoalDirection(&row, f.anchor()) || row.Label != d.Rides[1] {
					t.Fatal("wrong wagon marker", row.Label)
				}
				replyPier(c, lightReturn, ":passage:wagon")
				if !f.near(f.place(coalTram)) {
					t.Fatal("wrong wagon landing")
				}
				pierChoice(c, coalTram, ":out")
				pierChoice(c, coalHome, ":back")
			}
			save("return")
		})
	}
}
