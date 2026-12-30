package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMintGrip(t *testing.T) {
	f := mintPilot(t, true).f
	d := &f.secondToll.mint.Order
	site := f.secondToll.mint.Jobs[1].Steps[0].Site
	f.questItem("done:salt_wages", 1)
	f.Gold = d.Price + 180
	f.setCount(d.Item, 2)
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	f.reply("reply:" + f.tollCard().Replies[0].ID)
	f.warpInFormation(f.place(site).point)
	f.detourHost = site
	if card := f.tollCard(); card == nil || len(card.Replies) != 1 || !strings.Contains(card.Clue, "Equip") {
		t.Fatal("unequipped offer", card)
	}
	f.commerce("equip:" + mintWeaponID)
	f.detourHost = site
	card := f.tollCard()
	if card == nil || len(card.Replies) != 3 || !strings.Contains(card.Question, "180g") {
		t.Fatal("missing grip", card)
	}
	ticket := "reply:" + card.Replies[0].ID
	f.reply("reply:" + card.Replies[2].ID)
	f.detourHost = site
	f.memories = append(f.memories, questDef{ID: "test_ore", Item: d.Item, Goal: 1})
	f.questItem("accepted:test_ore", 1)
	f.reply(ticket)
	if f.count(d.Item) != 1 || f.Gold != 180 || len(f.tollCard().Replies) != 1 {
		t.Fatal("spent promised iron")
	}
	f.questItem("done:test_ore", 1)
	h := f.Lineup[f.Leader]
	s := f.Studies[h]
	s.Primaries = []string{"Blacksmithing"}
	s.Practice = map[string]int{"Blacksmithing": 5}
	f.Studies[h] = s
	f.reply(ticket)
	card = f.tollCard()
	if f.Gold != 180 || card == nil || !strings.Contains(card.Question, "90g") {
		t.Fatal("accepted stale rate", card)
	}
	ticket = "reply:" + card.Replies[0].ID
	f.reply(ticket)
	f.reply(ticket)
	card = f.tollCard()
	if f.Gold != 180 || f.count(d.Item) != 1 || card == nil || len(card.Replies) != 3 || !strings.Contains(card.Question, f.gripOffer().weapon) || !strings.Contains(card.Clue, "Catch") || !strings.Contains(card.Replies[2].Label, "90g") {
		t.Fatal("missing confirmation", card)
	}
	f.reply("reply:" + card.Replies[0].ID)
	f.reply(ticket + ":pay")
	if f.Gold != 180 || f.count(d.Item) != 1 {
		t.Fatal("payment after going back")
	}
	f.reply(ticket)
	f.reply(ticket + ":pay")
	f = reloadOrders(t, f)
	f.detourHost = site
	f.reply(ticket)
	if f.Gold != 90 || f.count(d.Item) != 0 || f.Marks[mintGrip] != gripCatch || f.tradeXP("Blacksmithing") <= 5 {
		t.Fatal("receipt", f.Gold, f.count(d.Item), f.Marks[mintGrip])
	}
	d = &f.secondToll.mint.Order
	f.questItem("done:shoal_light", 1)
	proposeTwenty(t, f)
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.Gold = d.Recut.Personal
	f.setCount("amber", 1)
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	card = f.tollCard()
	if card == nil || len(card.Replies) < 2 {
		t.Fatal("missing recut", card)
	}
	f.reply("reply:" + card.Replies[0].ID)
	kit := f.rewardLoadout(f.hero(h))
	original := kit.worn[d.Slot]
	info := GearDetails{}
	f.describeStats(&info, original, nil)
	if original.Level != 20 || !strings.Contains(info.CombatEffect, "Catch") || f.comparison(fieldItem{Slot: d.Slot}, &kit).Loss != info.CombatEffect || f.comparison(original, nil).Gain != info.CombatEffect {
		t.Fatal("grip missing after recut", original, info.CombatEffect)
	}
	f.handoff(healer)
	_, bat := f.liveFoe("ferry")
	f.warp(bat.point)
	bat.HP = 500
	bat.Chasing = true
	f.Mana[tank] = 42
	f.resolveOrderedCast("interrupt", bat, true, "")
	if f.Mana[tank] != 42 {
		t.Fatal("empty interrupt", f.Mana)
	}
	f.markCast(bat, "wing", 1, 2, f.anchor())
	f.resolveOrderedCast("interrupt", bat, true, "")
	f.resolveOrderedCast("interrupt", bat, false, "")
	if f.Mana[tank] != 47 || bat.Remaining > 0 || f.Leader != healer {
		t.Fatal("automated catch", f.Mana, bat.Remaining, f.Leader)
	}
}

func TestMintGripArea(t *testing.T) {
	f, e := heritageWarning(t, "sol")
	s := f.ancestralAbility()
	other := *e
	other.ID = "second"
	f.markCast(&other, "Volley", 1, 2, f.anchor())
	f.Foes = append(f.Foes, other)
	f.questItem(mintGrip, gripCatch)
	f.Equipment = append(f.Equipment, fieldItem{ID: mintWeaponID, Slot: "main_hand", Equipped: true, OwnerID: f.Lineup[f.Leader]})
	f.Mana[f.Leader] = 80
	f.useHeritage(s)
	count := 0
	for _, hit := range f.events {
		if hit.StoppedCast != "" {
			count++
		}
	}
	if count != 2 || f.Mana[f.Leader] != 85-float64(s.Cost) {
		t.Fatal("multiple targets on one cast", count, f.Mana, s.Cost)
	}
}

func TestMintGripDodge(t *testing.T) {
	f := mintPilot(t, true).f
	d := &f.secondToll.mint.Order
	f.Leader = healer
	f.questItem("done:salt_wages", 1)
	f.questItem(mintOrdered, 1)
	f.storeGear(f.mintWeapon(d.affixes[0]))
	f.commerce("equip:" + mintWeaponID)
	f.setCount(d.Item, 1)
	f.Gold = 180
	site := f.secondToll.mint.Jobs[1].Steps[0].Site
	f.warpInFormation(f.place(site).point)
	f.detourHost = site
	card := f.tollCard()
	if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Replies[0].Label, "Slip") {
		t.Fatal("offered useless interrupt", card)
	}
	f.reply("reply:" + card.Replies[0].ID)
	f.reply("reply:" + card.Replies[0].ID + ":pay")
	if f.Marks[mintGrip] != gripSlip || f.Gold != 0 {
		t.Fatal("missing Slip")
	}
	f.handoff(tank)
	i, bat := f.liveFoe("ferry")
	f.warp(bat.point)
	bat.Chasing = true
	echo := f.currentPatrol(i).FollowUp
	f.Mana = [3]float64{30, 30, 30}
	f.markCast(bat, echo.Name, combatStep, echo.Radius, f.Members[healer])
	f.Members[healer] = bat.add(point{Z: 5})
	f.advanceFoe(i, combatStep)
	if f.Mana != [3]float64{30, 30, 33} {
		t.Fatal("missed marked dodge", f.Mana)
	}
	f.markCast(bat, echo.Name, combatStep, echo.Radius, bat.point)
	f.advanceFoe(i, combatStep)
	if f.Mana[healer] != 33 {
		t.Fatal("repeated reward from outside", f.Mana)
	}
	f.Mana[healer] = 99
	f.triggerGrip(gripSlip, 7)
	if f.Mana[healer] != 100 {
		t.Fatal("overflow")
	}
	bat.Chasing = false
	f.commerce("equip:" + mintWeaponID)
	f.Mana[healer] = 30
	f.triggerGrip(gripSlip, 7)
	if f.Mana[healer] != 30 {
		t.Fatal("benefit in bag")
	}
}

func TestEarnedMintGrips(t *testing.T) {
	root := os.Getenv("KITHLANDS_MINT_ORDER")
	if root == "" {
		t.Skip("earned level 15 trial after Back pay")
	}
	dir := trialBandDir(t)
	for i, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			path := restSaveCopy(t, filepath.Join(root, mode+"183.json"))
			f, err := trialGame20(t).newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, collectNearby: true, provisioned: true}
			p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true}
			d := &f.secondToll.mint.Order
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			pierChoice(c, mintLift, ":descend")
			p.visit(d.Site)
			gold, iron := f.Gold, f.count(d.Item)
			c.turn("reply:" + c.v.Council.Replies[0].ID)
			c.turn("equip:" + mintWeaponID)
			site := f.secondToll.mint.Jobs[1].Steps[0].Site
			p.visit(site)
			p.saveMintGuide(mode + "-grip")
			replyPier(c, site, []string{":slip", ":catch"}[i])
			if f.Gold != gold-d.Price || f.count(d.Item) != iron-1 || c.v.Council == nil || len(c.v.Council.Replies) != 3 {
				c.fail("preview spent resources")
			}
			p.saveMintGuide(mode + "-confirm")
			replyPier(c, site, ":pay")
			if f.Marks[mintGrip] != []int{gripSlip, gripCatch}[i] || gold-f.Gold != 340 || iron-f.count(d.Item) != 2 {
				c.fail("grip receipt")
			}
			p.saveMintGuide(mode + "-fitted")
			t.Logf("%s paid %d of %dg and 2 of %d iron, %s", mode, gold-f.Gold, gold, iron, d.Grip.effect(f.Marks[mintGrip]))
			pierChoice(c, mintReturn, ":ascend")
		})
	}
}
