package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMintPayChoices(t *testing.T) {
	f := mintPilot(t, true).f
	q := f.secondToll.mint.Jobs[4].Quest
	if q.ID != backPayQuest {
		t.Fatal(q.ID)
	}
	f.ClassChoices = map[string]string{}
	f.Progress.Size = 1
	count := 0
	for _, h := range f.heroes {
		for _, class := range h.Paths {
			f.ClassChoices[h.ID] = class
			f.Lineup[0] = h.ID
			f.Masteries[h.ID] = f.Masteries["alden"]
			c := &councilCard{Errand: &errandDetails{Gold: q.Gold}}
			f.backPayCard(q, c, "")
			if len(c.Replies) != 3 || c.Errand.Gold != 0 || c.Errand.Choices[0].Cash != q.Gold {
				t.Fatalf("no kit for %s %s %+v", h.ID, class, c)
			}
			for i, choice := range c.Errand.Choices[1:] {
				item := f.takeWageKit(q, choice.ID)
				if item.Slot != f.secondToll.mint.Pay.Slots[i] || choice.Name != f.fitted(item).Name || choice.Comparison == "" || f.requirement(item) != "" || item.Level != q.Level || item.Value >= q.Gold {
					t.Fatalf("bad fitting for %s %s %+v %+v", h.ID, class, choice, item)
				}
			}
			count++
		}
	}
	if count != 38 {
		t.Fatal(count)
	}
	token, g := f.wagePiece(q, "main_hand")
	f.Lineup[0] = "alden"
	if f.takeWageKit(q, token).ID != "" {
		t.Fatal("stale leader")
	}
	f.Lineup[0] = f.heroes[len(f.heroes)-1].ID
	for !f.bagFull(companyBag) {
		f.Equipment = append(f.Equipment, g)
	}
	g.PackID = f.Lineup[0]
	for !f.bagFull(g.PackID) {
		f.Equipment = append(f.Equipment, g)
	}
	c := &councilCard{Errand: &errandDetails{Gold: q.Gold}}
	f.backPayCard(q, c, "")
	if len(c.Replies) != 1 || c.Errand.Choices[0].Cash != q.Gold || f.takeWageKit(q, token).ID != "" {
		t.Fatal("no room should leave pay available")
	}
}

func TestEarnedBackPay(t *testing.T) {
	file := os.Getenv("KITHLANDS_BACK_PAY")
	if file == "" {
		t.Skip("requires a trial handoff to Edda")
	}
	dir := trialBandDir(t)
	for i, label := range []string{"cash", "weapon", "coat"} {
		t.Run(label, func(t *testing.T) {
			p := soloMintRoad(t, file, dir)
			c, f := p.campaign, p.f
			q := f.secondToll.mint.Jobs[4].Quest
			c.visit(q.NPC)
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 3 || len(card.Replies) != 3 || f.batchPage(q.ID, "complete") != nil {
				p.fail("missing kit choice")
			}
			gold, xp, n := f.Gold, f.Progress.XP, len(f.Equipment)
			before := slices.Clone(f.Equipment)
			choice := card.Errand.Choices[i]
			if out := os.Getenv("KITHLANDS_PAY_PROOF"); out != "" && i == 0 {
				if err := f.writeSave(filepath.Join(out, "offer.json"), os.Link); err != nil {
					t.Fatal(err)
				}
			}
			reply := "reply:" + card.Replies[i].ID
			c.turn(reply)
			paid := f.PaidQuests[q.ID]
			if !f.done(q.ID) || f.Gold-gold != choice.Cash || paid.Gold != choice.Cash || xp+paid.XP != f.Progress.XP || !slices.EqualFunc(before, f.Equipment[:n], func(a, b fieldItem) bool { return a.ID == b.ID && a.Equipped == b.Equipped && a.OwnerID == b.OwnerID }) {
				t.Fatalf("pay changed other equipment or currency %+v", paid)
			}
			if i > 0 {
				if len(f.Equipment) != n+1 || f.Equipment[n].Equipped || paid.GearID != f.Equipment[n].ID || choice.Name != f.fitted(f.Equipment[n]).Name {
					t.Fatal("wrong kit", paid)
				}
				c.turn("equip:" + paid.GearID)
			} else if len(f.Equipment) != n || choice.Cash != q.Gold {
				t.Fatal("cash included gear")
			}
			f.reply(reply)
			if f.Gold != gold+choice.Cash || len(f.Equipment) > n+1 || f.Progress.XP != xp+paid.XP {
				t.Fatal("double payment")
			}
			trialCheckpoint(p, dir)
			f = c.f
			h := f.hero(f.Founder)
			kit := f.rewardLoadout(h)
			if i > 0 && kit.worn[choice.Slot].ID != paid.GearID {
				t.Fatal("lost equipped kit")
			}
			if out := os.Getenv("KITHLANDS_PAY_PROOF"); out != "" {
				if err := f.writeSave(filepath.Join(out, label+".json"), os.Link); err != nil {
					t.Fatal(err)
				}
			}
			for _, job := range []string{"coal_draft", "shoal_tiller"} {
				var next questDef
				for _, j := range f.secondToll.coal.Sounding.Jobs {
					if j.Quest.ID == job {
						next = j.Quest
					}
				}
				for _, j := range f.secondToll.shoals.Jobs {
					if j.Quest.ID == job {
						next = j.Quest
					}
				}
				if next.Keepsake == nil {
					t.Fatal(job)
				}
				if !slices.ContainsFunc(next.Keepsake.Affixes, func(affix string) bool { return bandImprovement(f.comparison(f.keepsakeGear(next, affix), &kit)) }) {
					t.Fatal("no later upgrade", job)
				}
			}
			if i == 1 && !slices.ContainsFunc(f.secondToll.mint.Order.affixes, func(a itemAffix) bool { return bandImprovement(f.comparison(f.mintWeapon(a), &kit)) }) {
				t.Fatal("Mint order obsolete")
			}
			if i > 0 && !strings.Contains(choice.Comparison, "+") {
				t.Fatal(choice)
			}
			p.continuous = true
			pierChoice(c, mintReturn, ":ascend")
			start := f.Elapsed
			c.low = 100
			pilotCoal(p, true, 1, 2)
			t.Logf("Back pay %s %s %s, cost %dg vs full pay, %.1fs route %.1fs combat %d%% low", label, choice.Name, choice.Comparison, q.Gold-choice.Cash, f.Elapsed-start, float64(c.combat)*fieldPulse.Seconds(), c.low)
		})
	}
}
