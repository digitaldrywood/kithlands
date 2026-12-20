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
	for range f.economy.Storage.Company + 2 {
		f.rollGear("weirguard_head", 1)
	}
	prev := f.Gold
	f.leaveContract(true)
	got := f.Recent[0]
	if got.GearID == "" || got.GearID != f.Equipment[len(f.Equipment)-1].ID || f.Recent[1].GearID != "" {
		t.Fatal("receipt lost the exact relic with full bags", got)
	}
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

func TestHomelandTrainingReceipt(t *testing.T) {
	f := fresh(t)
	f.storyAction("story:alden")
	f.awardXP(f.rules.Levels[14])
	d := f.story("alden")
	track := f.Masteries[d.ID]
	track.Training = f.rules.Levels[9]
	f.Masteries[d.ID] = track
	f.warp(f.place(stopID(d.ID, 0)).point)
	f.detourHost = d.ID
	key := detourID(d.ID)
	f.Marks = map[string]int{key: 1, "lit:" + key: 7}
	card := f.detourCard()
	if card == nil || card.Errand.Training != "Alden 5 XP" || card.Errand.XP != 3 {
		t.Fatal("delivery preview", card)
	}
	f.reply("reply:" + card.Replies[0].ID)
	if paid := f.PaidQuests[key]; paid.GearID != errandGearID(d.ID) || paid.Training != card.Errand.Training || paid.XP != card.Errand.XP {
		t.Fatal("delivery payment", paid)
	}
	f.warp(f.place(fellowID(d.ID, 0)).point)
	f.meeting.fellow = d.ID
	if offer := f.fellowCard(d); offer == nil || !strings.Contains(offer.Reward, "Training · Alden 2 XP") {
		t.Fatal("guide offer", offer)
	}
	run := &fellowshipRun{Guide: d.Fellow.home, Stage: len(d.Fellow.Paths[0].Stops) - 1}
	f.Fellows = map[string]*fellowshipRun{d.ID: run}
	var active, paused fieldFrame
	f.fellowFrame(d, &active)
	if !strings.HasPrefix(active.Fellow.Reward, "1 company XP · ") || !strings.Contains(active.Fellow.Reward, "Training · Alden 2 XP") {
		t.Errorf("active guide reward %q", active.Fellow.Reward)
	}
	run.Paused = true
	f.fellowFrame(d, &paused)
	if resume := f.fellowCard(d); resume == nil || len(paused.Quests) != 1 || paused.Quests[0].Reward != active.Fellow.Reward || resume.Reward != active.Fellow.Reward {
		t.Fatal("paused guide reward", paused.Quests)
	}
	other := f.story("brin")
	f.Fellows[other.ID] = &fellowshipRun{Paused: true}
	if row := f.pendingGuide(other.ID); row == nil || !strings.HasPrefix(row.Reward, "8 XP · ") || strings.Contains(row.Reward, "Alden") {
		t.Errorf("inactive guide reward %+v", row)
	}
	run.Paused = false
	run.Pending = true
	guide := f.fellowCard(d)
	if guide == nil || guide.Errand.Training != "Alden 2 XP" || guide.Errand.XP != 1 {
		t.Fatal("guide preview", guide)
	}
	f.fellowReply("reply:" + guide.Replies[0].ID)
	if paid := f.PaidQuests[fellowID(d.ID, 0)]; paid.Training != guide.Errand.Training || paid.XP != guide.Errand.XP {
		t.Fatal("guide payment", paid)
	}
	track.Training = f.Progress.XP
	f.Masteries[d.ID] = track
	f.warp(f.place(stopID(d.ID, 0)).point)
	f.detourHost = d.ID
	if got := f.detourCard().Errand.Training; got != card.Errand.Training {
		t.Fatal("historical training", got)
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
	var preview string
	for _, row := range f.frame(false).Quests {
		if row.ID == "letter" {
			preview = row.Reward
		}
	}
	if !strings.Contains(preview, "2 company XP") || !strings.Contains(preview, want) {
		t.Fatalf("journal omitted personal training before turn-in: %q", preview)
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
	if rows[0].Reward != preview || g.Recent[0].Training != "" {
		t.Fatal("historical training", rows[0].Reward, g.Recent[0])
	}
}
