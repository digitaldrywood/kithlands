package main

import (
	"fmt"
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
	for _, q := range []questDef{d.shoals.Jobs[16].Quest, d.shoals.Jobs[13].Quest, d.coal.Sounding.Jobs[2].Quest} {
		if f.canFitKeepsake(q, "mira") {
			t.Fatal("untrained companion offered", q.ID)
		}
	}
	f.Masteries["mira"] = mira
	for _, j := range d.coal.Yard.Jobs[:2] {
		f.questItem("done:"+j.Quest.After, 1)
	}
	f.questItem("done:"+d.coal.Sounding.Jobs[0].Quest.ID, 1)
	for _, run := range []struct {
		q    questDef
		hero string
		pick int
	}{
		{d.shoals.Jobs[2].Quest, "mira", 1},
		{d.shoals.Jobs[5].Quest, "mira", 0},
		{d.shoals.Jobs[8].Quest, "rook", 1},
		{d.coal.Yard.Jobs[1].Quest, "mira", 0},
		{d.shoals.Jobs[13].Quest, "rook", 0},
		{d.shoals.Jobs[16].Quest, "mira", 0},
		{d.coal.Yard.Jobs[3].Quest, "rook", 0},
		{d.coal.Sounding.Jobs[2].Quest, "mira", 1},
		{d.coal.Choir.Jobs[3].Quest, "mira", 0},
	} {
		q, id := run.q, run.hero
		f.questItem("done:"+q.After, 1)
		f.warpInFormation(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing offer", q.ID)
		}
		f.questItem(q.Event, q.Goal)
		offer := pulse(f, fieldCommand{Action: "talk:" + q.ID})
		if f.economy.Drops.QuestSlots[q.ID] == "main_hand" {
			i := slices.IndexFunc(offer.Quests, func(row journalEntry) bool { return row.ID == q.ID })
			if i < 0 || offer.Quests[i].Prize == nil || offer.Quests[i].Prize.Name != f.regalia(f.hero(f.Lineup[f.Leader])).Main {
				t.Fatal("journal lost class weapon", q.ID)
			}
		}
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
		slot := slices.Index(f.Lineup[:f.Progress.Size], id)
		beforeHeal := f.baseHealing(slot, 0)
		beforeArmor := normalAbsorb(offer.Party[slot].Armor)
		leader := f.Lineup[f.Leader]
		base := f.gearBonus(leader)
		frame := pulse(f, fieldCommand{Action: "reply:" + card.Replies[run.pick].ID})
		paid := f.PaidQuests[q.ID]
		i := slices.IndexFunc(frame.Inventory, func(g fieldItem) bool { return g.ID == paid.GearID })
		if paid.GearHeroID != id || i < 0 || frame.Inventory[i].GearDetails == nil || frame.Inventory[i].Requirement != "" {
			t.Fatal("unusable gear", q.ID, id)
		}
		if item := frame.Inventory[i]; item.Slot == "main_hand" && (item.Name != choice.Name || item.Form != f.hero(id).StarterProp || item.Regalia != f.regalia(f.hero(id)).ClassID || item.Haste > 0 != (run.pick == 0) || item.Ward > 0 != (run.pick == 1)) {
			t.Fatal("weapon changed after fitting", q.ID, item.Name, choice.Name)
		}
		delta := frame.Inventory[i].Change
		if delta == nil || rewardComparison(delta) != choice.Comparison {
			t.Fatal("misleading comparison", q.ID, choice.Comparison, delta)
		}
		worn := pulse(f, fieldCommand{Action: "equip:" + paid.GearID})
		if slot == f.roleIndex(healer) && delta.Power != 0 {
			want := fmt.Sprintf(" · Base heal %+d", f.baseHealing(slot, 0)-beforeHeal)
			if !strings.HasSuffix(choice.Summary, want) {
				t.Fatal(q.ID, choice.Summary, want)
			}
		} else if delta.Armor != 0 {
			want := fmt.Sprintf(" · Absorb cap %d→%d", beforeArmor, normalAbsorb(worn.Party[slot].Armor))
			if !strings.HasSuffix(choice.Summary, want) {
				t.Fatal(q.ID, choice.Summary, want)
			}
		}
		expected := gearStats{Power: before.Power + delta.Power, Armor: before.Armor + delta.Armor, Mana: before.Mana + delta.Mana}
		if f.Lineup[f.Leader] != leader || f.gearBonus(leader) != base || f.gearBonus(id) != expected || f.rewardLoadout(f.hero(id)).worn[frame.Inventory[i].Slot].ID != paid.GearID {
			t.Fatal("unexpected equipment change", q.ID, id, expected, f.gearBonus(id))
		}
	}
}
