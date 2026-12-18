package main

import (
	"path/filepath"
	"strconv"
	"testing"
)

func TestResidentReunion(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			f.storyAction("story:" + d.ID)
			f.warp(f.place(d.stepID(-2)).point)
			f.advanceStory(d.stepID(-2), false)
			f.reply("reply:" + d.ID + "-" + strconv.Itoa(d.Council.Correct))
			if c := f.frame(false).Council; c == nil || c.Reward == "" || c.Clue != d.Council.Response {
				t.Fatalf("lost first answer %+v", c)
			}
			for i, line := range d.Council.Reunion {
				key := "pledge:" + d.ID + ":" + strconv.Itoa(i)
				f.Marks[key] = 1
				f.advanceStory(d.stepID(-2), false)
				c := f.frame(false).Council
				if c == nil || c.Clue != line || c.Reward != "" || len(c.Replies) < 2 {
					t.Fatalf("lost reunion or training %+v", c)
				}
				delete(f.Marks, key)
			}
		})
	}
}

func TestHomelandTraining(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ID+"/"+hero.ClassID, func(t *testing.T) {
			f := fresh(t)
			f.changeClass(hero.ID + ":" + hero.ClassID)
			d := f.story(hero.ID)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			pulse(f, fieldCommand{Action: "use:" + d.stepID(-2)})
			waitFor(t, f, func() bool { return f.conversation() != nil })
			f.study("lesson:" + hero.ID + ":" + hero.ClassID + ":0")
			if f.lesson(hero.ID).Name != "" {
				t.Fatal("trained before council")
			}
			v := pulse(f, fieldCommand{Action: "reply:" + d.ID + "-" + strconv.Itoa(d.Council.Correct)})
			if !v.Council.Solved || len(v.Council.Replies) != 2 {
				t.Fatal("missing lessons")
			}
			for j, reply := range v.Council.Replies {
				if f.journalAction(reply.ID) {
					t.Fatal("journal intercepted trainer reply", reply.ID)
				}
				node := f.rules.Mastery.Trees.Lessons[hero.ClassID][j]
				before := f.talent(0, node.Kind)
				pulse(f, fieldCommand{Action: reply.ID})
				if f.lesson(hero.ID).Name != node.Name || f.talent(0, node.Kind) != before+node.Value {
					t.Fatal("lesson missing", node.Name)
				}
				pulse(f, fieldCommand{Action: reply.ID})
				if f.talent(0, node.Kind) != before+node.Value {
					t.Fatal("stacked")
				}
			}
			first := f.rules.Mastery.Trees.Lessons[hero.ClassID][0]
			if f.talent(0, first.Kind) != 0 {
				t.Fatal("previous technique remained")
			}
			path := filepath.Join(t.TempDir(), "lesson.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			g, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if g.lesson(hero.ID) != f.lesson(hero.ID) {
				t.Fatal("lost lesson after restart")
			}
			g.warp(g.rules.Spawn)
			g.study(v.Council.Replies[0].ID)
			if g.lesson(hero.ID) != f.lesson(hero.ID) {
				t.Fatal("could change at a distance")
			}
		})
	}
}
