package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPaidQuestJournal(t *testing.T) {
	for _, mode := range []string{"current", "legacy", "missing"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.warp(f.place("warden").point)
			for _, id := range []string{"letter", "watch"} {
				if !f.questAction("quest:accept:" + id) {
					t.Fatal("missing offer", id)
				}
				for _, q := range f.questBook {
					if q.ID == id {
						for _, patrol := range q.Patrols {
							f.questKill(f.foe(patrol))
						}
					}
				}
				if !f.questAction("quest:"+id) || f.questAction("quest:"+id) {
					t.Fatal("invalid claim", id)
				}
			}
			gear := f.Recent[0].Loot
			if gear == "" || f.Recent[0].XP != 16 {
				t.Fatal(f.Recent)
			}
			if mode != "current" {
				f.PaidQuests = nil
			}
			if mode == "missing" {
				f.Recent = nil
			}
			path := filepath.Join(t.TempDir(), "journal.json")
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				var err error
				f, err = testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
			}
			reload()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.Equipment = nil
			for i := range 10 {
				f.receipt("Later adventure", i, i, "", "")
			}
			reload()
			if len(f.Recent) != 8 || f.Recent[7].Name != "Later adventure" || f.Progress.XP != f.rules.Levels[14] {
				t.Fatal("invalid history", f.Recent)
			}
			want := map[string]string{"letter": "12 XP · 8 gold", "watch": "16 XP · 12 gold · " + gear}
			for _, q := range f.frame(false).Quests {
				if reward, ok := want[q.ID]; ok {
					if mode == "missing" {
						reward = ""
					}
					if !q.Done || q.Reward != reward || q.Action != "" || q.Objective != "" || strings.Contains(q.Description, "1/1") {
						t.Errorf("%s reward %q, want %q", q.ID, q.Reward, reward)
					}
					delete(want, q.ID)
				}
				if q.ID == "mine" && !strings.HasPrefix(q.Reward, "4 XP · ") {
					t.Errorf("open offer did not update %s", q.Reward)
				}
			}
			if len(want) != 0 {
				t.Fatal("missing finished chapters", want)
			}
		})
	}
}

func TestContractReceipts(t *testing.T) {
	f := contractParty(t, "alden")
	for i := range 12 {
		f.receipt("past", i, i, "", "")
	}
	f.contractAction("alden")
	f.leaveContract(false)
	if len(f.Recent) != 8 || f.Recent[0].Gold != 11 || f.Recent[7].Gold != 4 {
		t.Fatalf("history after abort %+v", f.Recent)
	}
	f.contractAction("alden")
	prev := f.Gold
	f.leaveContract(true)
	got := f.Recent[0]
	if got.Name != f.contract("alden").Name || got.Gold <= 0 || got.Gold != f.Gold-prev || got.XP == 0 || got.Loot == "" {
		t.Fatal(got)
	}
	path := filepath.Join(t.TempDir(), "receipts.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(b.frame(true).Recent, f.Recent) {
		t.Fatal("history changed on reload")
	}
}

func TestPersonalTrainingReceipt(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(f.rules.Levels[14])
	if f.questTraining(6, 10) != "" {
		t.Fatal("uniform reward repeated")
	}
	f.swap("brin")
	for i, id := range f.Lineup[:2] {
		track := f.Masteries[id]
		track.Training = f.rules.Levels[10] - 1
		f.Masteries[id] = track
		f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
	}
	f.warp(f.place("warden").point)
	f.questSite(f.place("warden"))
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing letter offer")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	want := f.hero(f.Lineup[0]).Name + " 3 XP · " + f.hero(f.Lineup[1]).Name + " 3 XP"
	if got := f.questTraining(1, 12); got != want {
		t.Fatal("before leveling", got, want)
	}
	if !f.questAction("quest:letter") || f.Recent[0].Training != want || f.Recent[0].XP != 2 || f.questTraining(1, 12) != "" {
		t.Fatal("receipt must use pre-award levels", f.Recent)
	}
	path := filepath.Join(t.TempDir(), "mixed.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Recent) == 0 || g.Recent[0].Training != want || g.PaidQuests["letter"] != g.Recent[0] {
		t.Fatal("missing saved training", g.Recent, g.PaidQuests)
	}
	for range 8 {
		g.receipt("Later adventure", 0, 0, "", "")
	}
	rows := []journalEntry{{ID: "letter", Done: true}}
	g.paidRewards(rows)
	if !strings.Contains(rows[0].Reward, want) || g.Recent[0].Training != "" {
		t.Fatal("historical training", rows[0].Reward, g.Recent[0])
	}
}
