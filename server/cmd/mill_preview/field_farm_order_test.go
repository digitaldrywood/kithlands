package main

import (
	"slices"
	"strconv"
	"testing"
)

func TestFarmingLesson(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[2]
	f.rest(&f.Progress)
	do := func(cmd string) { pulse(f, fieldCommand{Action: cmd}) }
	do("trade:learn:Mining")
	do("trade:learn:Logging")
	hero := f.Lineup[f.Leader]
	slots := f.primaries(hero)
	l := workshopAssignment(t, f, "field_compost")
	q, ok := f.workshopQuest(l)
	f.warp(f.place(q.NPC).point)
	if !ok || len(slots) != 2 || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("common trade inaccessible", f.Progress.Message)
	}
	read := func() journalEntry {
		for _, row := range f.frame(false).Quests {
			if row.ID == q.ID {
				return row
			}
		}
		t.Fatal("missing order")
		return journalEntry{}
	}
	f.setCount("apple", 1)
	f.setCount("mint", 0)
	if read().Supply != "mint" || read().Action != "use:market" {
		t.Fatal("missing supplier without Herbalism")
	}
	f.setCount("mint", 1)
	f.warp(f.place(q.To).point)
	do("make:field_compost")
	if f.progress(q) != 1 || f.count("compost") != 1 || read().Action != "use:plot" {
		t.Fatal("no compost or sowing direction", f.Progress.Message)
	}
	f.warp(f.place("plot").point)
	do("seed:flax")
	if read().Objective != l.Farm.Feed {
		t.Fatal("missing compost prompt", read().Objective)
	}
	do("compost:plot")
	do("compost:plot")
	if f.count("compost") != 0 || !f.Beds["plot"].Fed || f.Beds["plot"].Order != q.Event || f.ingredientClaims().needed("apple") != 0 {
		t.Fatal("lost treated crop")
	}
	f = reloadOrders(t, f)
	if read().Objective != l.Farm.Grow {
		t.Fatal("lost harvest lead", read().Objective)
	}
	f.give("flax", 1)
	if f.progress(q) != 1 {
		t.Fatal("old flax skipped harvest")
	}
	for range 10 {
		v := f.frame(false)
		if f.Beds["plot"].Due <= f.Elapsed {
			break
		}
		if len(v.Channels) == 0 || v.Channels[0].Command == "" {
			t.Fatal("missing irrigation controls")
		}
		row := v.Channels[0]
		if row.Board {
			do(row.Command + strconv.Itoa(plotChoice(row.Wet)))
		} else {
			do(row.Command + "a")
		}
	}
	before := f.count("flax")
	use(t, f, "plot")
	if f.progress(q) != 2 || f.count("flax") < before+3 || f.count("rootgold") == 0 || read().Objective != l.Farm.Train {
		t.Fatal("failed harvest or training guide", f.Progress.Message)
	}
	f.warp(f.place(q.To).point)
	do("trade:train:First Aid:75:" + hero)
	if read().Recipe != "bandage" || f.ingredientClaims().needed("flax") != 1 {
		t.Fatal("missing dressing directions", f.Progress.Message)
	}
	bandages := f.count("bandage")
	do("make:bandage")
	if f.progress(q) != 3 || f.count("bandage") != bandages+1 || f.ingredientClaims().needed("bandage") != 1 {
		t.Fatal("missing dressing", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.warp(f.place(l.Post).point)
	use(t, f, l.Post)
	c := f.conversation()
	if c == nil || len(c.Replies) != 1 {
		t.Fatal("missing medic", f.Progress.Message)
	}
	f.reply("reply:" + c.Replies[0].ID)
	f.reply("reply:" + c.Replies[0].ID)
	if f.progress(q) != 4 || f.count("bandage") != bandages || !slices.Equal(slots, f.primaries(hero)) {
		t.Fatal("bad dressing handoff")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.count("flax") < before+2 {
		t.Fatal("lost harvest")
	}
	f.warp(f.place("plot").point)
	do("seed:flax")
	if f.Beds["plot"].ID != "flax" {
		t.Fatal("could not replant without seed stock")
	}
}
