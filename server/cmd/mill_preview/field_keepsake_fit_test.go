package main

import (
	"slices"
	"strings"
	"testing"
)

func TestKeepsakeFitsCurrentLeader(t *testing.T) {
	for lead := range 3 {
		f := marchingTrio(t)
		f.openSchool()
		f.awardXP(f.rules.Levels[14] - f.Progress.XP)
		f.rest(&f.Progress)
		d := f.secondToll.sound
		q := d.Jobs[3].Quest
		for _, j := range d.Jobs[:3] {
			f.questItem("done:"+j.Quest.ID, 1)
		}
		f.warpInFormation(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing patrol")
		}
		f.questItem(q.Event, q.Goal)
		pulse(f, fieldCommand{Leader: &lead})
		h := f.hero(f.Lineup[lead])
		old := f.rollLimitedItem(f.classPiece(h, d.Slot).ID, 0, 0, 12)
		f.storeGear(old)
		pulse(f, fieldCommand{Action: "equip:" + old.ID})
		v := pulse(f, fieldCommand{Action: "talk:" + q.ID})
		if f.Leader != lead || !f.Equipment[len(f.Equipment)-1].Equipped || v.Council == nil || v.Council.Errand == nil || len(v.Council.Errand.Choices) != 2 {
			t.Fatal("missing reward preview", lead, f.Leader, f.Progress.Message)
		}
		choice := v.Council.Errand.Choices[lead%2]
		idx := slices.IndexFunc(v.Quests, func(j journalEntry) bool { return j.ID == q.ID })
		if idx < 0 || v.Quests[idx].Prize == nil || v.Quests[idx].Prize.Wearer != h.Name || v.Quests[idx].Prize.Comparisons[choice.ID] != choice.Comparison || !strings.HasPrefix(choice.Summary, h.Name+" · ") {
			t.Fatal("wrong wearer or comparison", h.Name, choice)
		}
		v = pulse(f, fieldCommand{Action: "reply:complete:" + q.ID + ":" + choice.ID})
		gear := f.PaidQuests[q.ID].GearID
		at := slices.IndexFunc(v.Inventory, func(g fieldItem) bool { return g.ID == gear })
		if gear == "" || at < 0 || v.Inventory[at].Change == nil || rewardComparison(v.Inventory[at].Change) != choice.Comparison {
			t.Fatal("comparison did not match received ring", lead, choice, f.Progress.Message)
		}
	}
}
