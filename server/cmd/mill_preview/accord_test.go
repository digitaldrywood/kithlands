package main

import (
	"path/filepath"
	"testing"
)

func TestGuardianAgreements(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			f.Chapters[d.ID] = fieldwork
			a := d.Chronicle.Accord
			method := "approach:" + d.ID
			settled := "settled:" + d.ID
			act := func(command string) fieldFrame { return pulse(f, fieldCommand{Action: command}) }
			aid := "reply:" + method + ":aid"
			act(aid)
			f.warp(f.place(d.stepID(fieldwork)).point)
			playChapter(t, f, d, fieldwork)
			c := f.conversation()
			if f.Marks[method] != 0 || c == nil || len(c.Replies) != 2 || c.Name != a.Voice {
				t.Fatal("no decision", c)
			}
			v := act(aid)
			act("reply:" + method + ":watch")
			if f.Marks[method] != offerAid || v.Envoy == nil || v.Story.Objective != a.Offer || f.foe(d.stepID(sentinel)) != nil || v.Council == nil || !v.Council.Solved {
				t.Fatal("approach not preserved")
			}
			if h := d.Habitat; h != nil && (v.Envoy.Model != h.Model || v.Envoy.Variant != "guardian" || v.Envoy.Name != d.Chronicle.Guard) {
				t.Fatal("wrong peaceful guardian", v.Envoy)
			}
			before := f.Progress.Wins
			use(t, f, d.stepID(sentinel))
			v = act("")
			if v.Trial == nil || v.Trial.Title != a.Trial.Title || v.Combat {
				t.Fatal("failed to approach", v.Story, v.Message)
			}
			v = act(v.Trial.Serial + "guide")
			if v.Trial == nil || v.Trial.Count != 1 {
				t.Fatal("guide failed")
			}
			reload := func() {
				file := filepath.Join(t.TempDir(), "guardian.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				g, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				f = g
				v = pulse(f, fieldCommand{Init: true})
			}
			reload()
			if v.Trial == nil || v.Trial.Count != 1 {
				t.Fatal("lost guardian trial")
			}
			for n := 0; n < trialLimit && v.Trial != nil; n++ {
				v = act(v.Trial.Serial + "guide")
			}
			if f.Chapters[d.ID] != restoration || f.Marks[settled] != offerAid || f.Marks[method] != 0 || f.Progress.Wins != before || v.Envoy != nil {
				t.Fatal("unresolved rescue", v.Message, f.Marks[settled])
			}
			reload()
			if f.Marks[settled] != offerAid || f.Marks["rescueXP:"+d.ID] != 1 {
				t.Fatal("lost agreement")
			}
			for _, step := range []int{restoration, homecoming} {
				playChapter(t, f, d, step)
			}
			if !f.completedOrigin(d.ID) {
				t.Fatal("could not finish after negotiating")
			}

			party := contractParty(t, d.ID)
			party.questItem(settled, f.Marks[settled])
			party.contractAction(d.ID)
			stages := party.contract(d.ID).Stages
			met := 0
			for i, s := range stages {
				party.Contract.Index = i
				live := party.contractStage()
				if s.Waves <= 1 {
					if live != s {
						t.Fatal("changed unrelated stage")
					}
					continue
				}
				v := party.frame(false)
				met++
				if v.Envoy == nil || live.Waves != s.Waves-1 || live.Room == s.Room || v.Story.Objective != a.Aid || party.contractGoal().ID != d.stepID(a.Room) {
					t.Fatal("no change to return mission")
				}
			}
			if met != 1 {
				t.Fatal("expected one rescue stage")
			}
			party.leaveContract(false)
			playContract(t, party, party.contract(d.ID), 1)
		})
	}
}

func TestGuardianPatrol(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.storyAction("story:" + d.ID)
	f.Chapters[d.ID] = sentinel
	f.warp(f.place(d.stepID(fieldwork)).point)
	frame := pulse(f, fieldCommand{Action: "reply:approach:" + d.ID + ":watch"})
	if frame.Council == nil || !frame.Council.Solved || frame.Envoy != nil || f.Marks["approach:"+d.ID] != standWatch {
		t.Fatal("patrol choice was ignored")
	}
	playChapter(t, f, d, sentinel)
	if f.Marks["settled:"+d.ID] != standWatch || f.Marks["rescueXP:"+d.ID] != 0 {
		t.Fatal("missing patrol")
	}
	f = contractParty(t, d.ID)
	f.questItem("settled:"+d.ID, standWatch)
	f.contractAction(d.ID)
	before := f.count(d.Chronicle.Resource)
	f.leaveContract(true)
	if f.count(d.Chronicle.Resource) != before+1 {
		t.Fatal("missing supplies")
	}
}
