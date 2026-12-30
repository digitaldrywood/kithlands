package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pilotWool(c *campaign, q questDef, id string) {
	saveFerra(c, "gwen")
	c.tick("talk:" + q.ID)
	if id == "cash" {
		c.claim(q.ID)
		return
	}
	if c.f.Lineup[c.f.Leader] != id {
		if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Batch, func(a answer) bool { return a.ID == "fit:"+q.ID+":"+id }) {
			c.fail("missing Fit for " + id)
		}
		c.tick("reply:fit:" + q.ID + ":" + id)
	}
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 3 || card.Errand.Choices[0].Cash != q.Gold || len(card.Replies) != 3 {
		c.fail("no meadow wages")
	}
	pick := 1
	if c.f.hero(id).Role == "Healer" {
		pick = 2
	}
	offer := card.Errand.Choices[pick]
	if !strings.HasPrefix(offer.Summary, c.f.hero(id).Name+" · ") || offer.Comparison == "" {
		c.fail("unnamed wool recipient")
	}
	gold := c.f.Gold
	c.turn("reply:" + card.Replies[pick].ID)
	paid := c.f.PaidQuests[q.ID]
	if !c.f.done(q.ID) || c.f.Gold != gold || paid.Gold != 0 || paid.GearHeroID != id || paid.GearID == "" || c.equipRoadFitting(q) == c.keepingMintKit() {
		c.fail("meadow payout")
	}
	c.t.Logf("Meadow %s took %s, %s, %s", id, offer.Name, offer.Summary, offer.Comparison)
	saveFerra(c, "worn")
}

func TestWoolWages(t *testing.T) {
	live := fresh(t)
	if live.woolOffer(live.secondToll.coal.Meadow.Jobs[4].Quest) || live.economy.Drops.QuestSlots[woolQuest] != "" {
		t.Fatal("public wages changed")
	}
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{}, time.Unix(1, 0))
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.awardXP(f.rules.Levels[15] - f.Progress.XP)
	f.rest(&f.Progress)
	q := f.secondToll.coal.Meadow.Jobs[4].Quest
	f.questItem("done:"+backPayQuest, 1)
	for _, j := range f.secondToll.coal.Meadow.Jobs {
		f.questItem("done:"+j.Quest.After, 1)
	}
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, q.Goal)
	f.questItem(flockHunt, 1)
	f.warpInFormation(f.place(q.NPC).point)
	path := filepath.Join(t.TempDir(), "prior.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"cash", "alden", "rook", "mira"} {
		t.Run(id, func(t *testing.T) {
			f, err := testGame(t).newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			card := pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
			if card == nil || card.Errand == nil || card.Errand.Gold != 0 || len(card.Errand.Choices) != 3 || card.Errand.Choices[0].Cash != q.Gold || len(card.Replies) != 3 {
				t.Fatal("no wage choice")
			}
			first := card.Errand.Choices[1].ID
			if i >= 2 {
				card = pulse(f, fieldCommand{Action: "reply:fit:" + q.ID + ":" + id}).Council
				if card == nil || len(card.Replies) != 3 || f.questChoice("quest:"+q.ID, first) {
					t.Fatal("stale fit")
				}
			}
			pick := min(2, i)
			gold, items := f.Gold, len(f.Equipment)
			selected := card.Errand.Choices[pick]
			action := "reply:" + card.Replies[pick].ID
			frame := pulse(f, fieldCommand{Action: action})
			paid := f.PaidQuests[q.ID]
			wantItem := ""
			if pick != 0 {
				wantItem = selected.Name
			}
			receipt := frame.Council
			if !f.done(q.ID) || paid.Loot != wantItem || receipt == nil || receipt.Errand == nil || receipt.Errand.Item != wantItem || pick != 0 && receipt.Errand.Quantity != 1 || receipt.Errand.Gold != paid.Gold || receipt.Question != "" || !strings.Contains(receipt.Clue, f.secondToll.coal.Meadow.Endings[0]) {
				t.Fatal("missing payment or ending", id, paid)
			}
			if pick == 0 {
				if paid.Gold != q.Gold || f.Gold != gold+q.Gold || len(f.Equipment) != items || paid.GearID != "" {
					t.Fatal("cash changed")
				}
			} else {
				j := slices.IndexFunc(frame.Inventory, func(g fieldItem) bool { return g.ID == paid.GearID })
				if paid.Gold != 0 || f.Gold != gold || len(f.Equipment) != items+1 || paid.GearHeroID != id || j < 0 {
					t.Fatal("wrong pay", paid)
				}
				g := frame.Inventory[j]
				if g.Value >= q.Gold || g.Slot != "legs" || f.requirement(g) != "" || g.Change == nil || g.Change.noGain() || rewardComparison(g.Change) != selected.Comparison || !strings.Contains(selected.Summary, fmt.Sprintf("%dg", q.Gold)) {
					t.Fatal("bad comparison", g, selected)
				}
				pulse(f, fieldCommand{Action: "reply:wear_reward:" + q.ID + ":" + id + ":" + g.ID})
				if f.rewardLoadout(f.hero(id)).worn[g.Slot].ID != g.ID {
					t.Fatal("receipt equip failed", id)
				}
			}
			p := &pilgrimage{campaign: &campaign{t: t, f: f}, path: filepath.Join(t.TempDir(), "paid.json")}
			trialCheckpoint(p, dir)
			f = p.f
			if f.questChoice("quest:"+q.ID, first) || f.questAction("quest:"+q.ID) || f.PaidQuests[q.ID] != paid || f.Gold != gold+paid.Gold || pick != 0 && f.rewardLoadout(f.hero(id)).worn["legs"].ID != paid.GearID {
				t.Fatal("reload payout")
			}
		})
	}
	f.ClassChoices = map[string]string{}
	f.Progress.Size = 1
	count := 0
	for _, h := range f.heroes {
		for _, class := range h.Paths {
			f.ClassChoices[h.ID] = class
			f.Lineup[0] = h.ID
			f.Masteries[h.ID] = f.Masteries["alden"]
			card := &councilCard{Errand: &errandDetails{}}
			f.woolCard(q, questMeeting{}, card, "")
			if len(card.Errand.Choices) != 3 {
				t.Fatal("no fitting", h.ID, class)
			}
			for _, pick := range card.Errand.Choices[1:] {
				g, id := f.takeWool(q, pick.ID)
				if id != h.ID || g.ID == "" || f.requirement(g) != "" || g.Slot != "legs" || g.Value >= q.Gold {
					t.Fatal("illegal fit", h.ID, class, g)
				}
			}
			count++
		}
	}
	if count != 38 {
		t.Fatal(count)
	}
	card := &councilCard{Errand: &errandDetails{}}
	f.woolCard(q, questMeeting{}, card, "")
	token := card.Errand.Choices[1].ID
	piece, _ := f.takeWool(q, token)
	for !f.bagFull(companyBag) {
		f.Equipment = append(f.Equipment, piece)
	}
	piece.PackID = f.Lineup[0]
	for !f.bagFull(piece.PackID) {
		f.Equipment = append(f.Equipment, piece)
	}
	card = &councilCard{Errand: &errandDetails{}}
	f.woolCard(q, questMeeting{}, card, "")
	if g, _ := f.takeWool(q, token); len(card.Replies) != 1 || card.Errand.Choices[0].Cash != q.Gold || g.ID != "" {
		t.Fatal("no room should leave wages available")
	}
}
