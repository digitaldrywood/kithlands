package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestHayloftRounds(t *testing.T) {
	for _, mode := range []string{"healer", "book", "expert"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			foe := f.foe("hedge")
			if mode == "healer" {
				f.Leader = healer
			}
			l := &f.studiesB.aid
			if len(f.appendHayloft(nil)) != 0 {
				t.Fatal("early rounds")
			}
			prior := orderTrial(t, f, "ribbon_aid", l, &l.tradeOrder)
			order := l.rounds()
			if len(f.appendHayloft(nil)) != 0 {
				t.Fatal("unfinished rescue")
			}
			f.questItem("done:"+prior.ID, 1)
			f.saveTraining("First Aid", tradeTraining{Skill: 49, Cap: 75})
			if len(f.appendHayloft(nil)) != 0 {
				t.Fatal("early skill")
			}
			f.saveTraining("First Aid", tradeTraining{Skill: 50, Cap: 150})
			q, ok := f.tradeOrderQuest(&order)
			if !ok || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("missing offer", q.ID, f.Progress.Message)
			}
			if mode == "book" {
				f.give("aid_manual", 1)
			}
			if mode == "expert" {
				f.saveTraining("First Aid", tradeTraining{Skill: 125, Cap: 225})
			}
			manual := f.count("aid_manual")
			f.setCount(l.Clinic.Padded, 0)
			f.setCount(l.pattern.Output, 0)
			f.setCount(l.Honey, 0)
			f.setCount(l.Cloth, 0)
			guide := func(to, recipe string) {
				t.Helper()
				rows := f.appendHayloft(nil)
				if len(rows) != 1 || rows[0].To != to || rows[0].lessonRecipe != recipe {
					t.Fatalf("expected %s/%s, got %+v", to, recipe, rows)
				}
			}
			guide(l.Source, "")
			f.give(l.Honey, 2)
			guide(l.Vendor, "")
			f.give(l.Cloth, 3)
			guide(q.To, l.Clinic.Padded)
			f.warp(f.place(q.To).point)
			f.commerce("make:" + l.Clinic.Padded)
			f.commerce("make:" + l.Recipe)
			guide(order.Post, "")
			at := func() {
				s := f.place(order.Post)
				f.warp(s.point)
				f.visitWorkshop(s)
			}
			for i, a := range l.Clinic.Cases {
				at()
				right := trialReply(t, f, a.Right)
				wrong := trialReply(t, f, 1-a.Right)
				f.kilnReply(wrong)
				if f.supply.patient || f.count(a.Item) != 1 || !strings.Contains(f.workshopCard().Clue, a.Retry) {
					t.Fatal("retry", f.Progress.Message)
				}
				f.give(a.Item, 1)
				f.kilnReply(right)
				if f.supply.patient {
					t.Fatal("stale choice")
				}
				f.take(a.Item, 1)
				f.kilnReply(right)
				f.hurt(foe, f.Leader, 4, true)
				if f.supply.patient || f.count(a.Item) != 1 {
					t.Fatal("hit interrupted treatment consumed a wrap")
				}
				f.rest(&f.Progress)
				at()
				f.kilnReply(right)
				pulse(f, fieldCommand{DX: 1})
				pulse(f, fieldCommand{})
				if f.supply.patient || f.count(a.Item) != 1 {
					t.Fatal("walking consumed a wrap")
				}
				at()
				hp := f.Progress.HP
				f.kilnReply(right)
				f.advanceSupply(2)
				if mode == "healer" {
					path := filepath.Join(t.TempDir(), "rounds.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					next, err := testGame(t).newField(stagedReliefRules(t, f.rules.Levels), path)
					if err != nil {
						t.Fatal(err)
					}
					f = next
					f.Foes = nil
					l = &f.studiesB.aid
				}
				if f.supply.Cast != a.Cast || f.supply.Remaining != 4 || f.count(a.Item) != 1 {
					t.Fatal("lost treatment", f.supply, f.Progress.Message)
				}
				f.advanceSupply(4)
				if f.Progress.HP != hp || f.Marks[q.Event] != i+1 || f.count(a.Item) != 0 {
					t.Fatal("misdirected dressing", hp, f.Progress.HP, f.Progress.Message)
				}
				at()
				f.kilnReply(right)
				if f.supply.patient || f.Marks[q.Event] != i+1 {
					t.Fatal("repeat")
				}
			}
			if mode == "healer" {
				if f.count("aid_manual") != 1 {
					t.Fatal("missing manual")
				}
			} else if f.count("aid_manual") != manual || f.count(l.Clinic.Padded) != 2 {
				t.Fatal("incorrect supplies")
			}
			guide(q.NPC, "")
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
				t.Fatal("turn in", f.Progress.Message)
			}
		})
	}
}

func TestHayloftStores(t *testing.T) {
	f := fresh(t)
	l := &f.studiesB.aid
	if f.rueOpen() {
		t.Fatal("premature stores")
	}
	prior := orderTrial(t, f, "ribbon_aid", l, &l.tradeOrder)
	if f.rueOpen() {
		t.Fatal("store took over escort")
	}
	f.questItem("done:"+prior.ID, 1)
	f.saveTraining("First Aid", tradeTraining{Skill: 50, Cap: 150})
	s := f.place(l.Extra[1])
	f.warp(s.point)
	f.setCount(l.Honey, 1)
	f.setCount(l.Fruit, l.Stores.Apples*l.Stores.Baskets)
	f.Refill[l.Source] = f.Elapsed + 45
	ready := f.Refill[l.Source]
	check := func(want bool) {
		t.Helper()
		if f.rueOpen() != want {
			t.Fatal("wrong store availability")
		}
		for _, item := range f.frame(false).Inventory {
			if item.ID == l.Honey {
				if strings.Contains(item.Description, l.Stores.Hint) != want {
					t.Fatal("incorrect lead", item.Description)
				}
				return
			}
		}
		t.Fatal("missing jar")
	}
	check(true)
	f.visitWorkshop(s)
	before := trialReply(t, f, 0)
	f.take(l.Fruit, 1)
	f.kilnReply(before)
	if f.Marks[rueBaskets] != 0 || f.count(l.Honey) != 1 {
		t.Fatal("stale exchange")
	}
	f.give(l.Fruit, 1)
	for n := 1; n <= l.Stores.Baskets; n++ {
		f.visitWorkshop(s)
		reply := trialReply(t, f, 0)
		f.kilnReply(reply)
		f.visitWorkshop(s)
		f.kilnReply(reply)
		if f.Marks[rueBaskets] != n || f.count(l.Honey) != 1+n*l.Stores.Jars || f.count(l.Fruit) != (l.Stores.Baskets-n)*l.Stores.Apples || f.Refill[l.Source] != ready {
			t.Fatalf("invalid exchange %d", n)
		}
	}
	check(false)
}
