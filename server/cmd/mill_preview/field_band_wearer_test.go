package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBandCompanionRewards(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{}, time.Unix(1, 0))
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll
	mira := f.Masteries["mira"]
	f.Masteries["mira"] = masteryTrack{}
	if f.canFitKeepsake(d.shoals.Jobs[16].Quest, "mira") {
		t.Fatal("offered a level 20 belt to an untrained companion")
	}
	f.Masteries["mira"] = mira
	for _, j := range d.coal.Yard.Jobs[:2] {
		f.questItem("done:"+j.Quest.After, 1)
	}
	for _, run := range []struct {
		q    questDef
		hero string
		pick int
	}{
		{d.shoals.Jobs[2].Quest, "mira", 1},
		{d.shoals.Jobs[5].Quest, "mira", 0},
		{d.shoals.Jobs[8].Quest, "rook", 1},
		{d.coal.Yard.Jobs[1].Quest, "mira", 0},
		{d.shoals.Jobs[16].Quest, "mira", 0},
		{d.coal.Yard.Jobs[3].Quest, "rook", 0},
		{d.coal.Choir.Jobs[3].Quest, "mira", 0},
	} {
		q, id := run.q, run.hero
		f.questItem("done:"+q.After, 1)
		f.warpInFormation(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing offer", q.ID)
		}
		f.questItem(q.Event, q.Goal)
		pulse(f, fieldCommand{Action: "talk:" + q.ID})
		fit := "reply:fit:" + q.ID + ":" + id
		card := pulse(f, fieldCommand{Action: fit}).Council
		if card == nil || card.Selected != q.ID || card.Errand == nil || len(card.Errand.Choices) != 2 || len(card.Replies) != 2 {
			t.Fatal("missing comparison", q.ID, id)
		}
		choice := card.Errand.Choices[run.pick]
		if !strings.HasPrefix(choice.Summary, f.hero(id).Name+" · ") {
			t.Fatal("wrong hero", q.ID, choice.Summary)
		}
		before := f.gearBonus(id)
		leader := f.Lineup[f.Leader]
		base := f.gearBonus(leader)
		frame := pulse(f, fieldCommand{Action: "reply:" + card.Replies[run.pick].ID})
		paid := f.PaidQuests[q.ID]
		i := slices.IndexFunc(frame.Inventory, func(g fieldItem) bool { return g.ID == paid.GearID })
		if paid.GearHeroID != id || i < 0 || frame.Inventory[i].GearDetails == nil || frame.Inventory[i].Requirement != "" {
			t.Fatal("unusable gear", q.ID, id)
		}
		delta := frame.Inventory[i].Change
		if delta == nil || rewardComparison(delta) != choice.Comparison {
			t.Fatal("misleading comparison", q.ID, choice.Comparison, delta)
		}
		pulse(f, fieldCommand{Action: "equip:" + paid.GearID})
		expected := gearStats{Power: before.Power + delta.Power, Armor: before.Armor + delta.Armor, Mana: before.Mana + delta.Mana}
		if f.Lineup[f.Leader] != leader || f.gearBonus(leader) != base || f.gearBonus(id) != expected || f.rewardLoadout(f.hero(id)).worn[frame.Inventory[i].Slot].ID != paid.GearID {
			t.Fatal("unexpected equipment change", q.ID, id, expected, f.gearBonus(id))
		}
	}
}
