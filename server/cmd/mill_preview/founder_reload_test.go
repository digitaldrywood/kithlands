package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Regression for closing the game before completing the first objective.
func TestFounderFirstReload(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "founder.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	if v.Creating || v.Story.Action == "" {
		t.Fatal("failed to create", v.Message)
	}
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Chapters == nil {
		t.Fatal("missing chapter state after founder reload")
	}
	pulse(f, fieldCommand{Action: v.Story.Action})
	waitFor(t, f, func() bool { return f.pending == "" })
	reply := chapterReply("alden", f.conversation())
	if f.Chapters["alden"] != 0 || reply != "reply:opening:alden" {
		t.Fatal("missing founder offer after reload", reply)
	}
	if offer := f.conversation().Errand; offer == nil || offer.XP != originBaseXP || offer.Gold != 10 {
		t.Fatal("missing founder offer rewards", offer)
	}
	pulse(f, fieldCommand{Action: reply})
	if f.Chapters["alden"] != 1 {
		t.Fatal("founder offer did not advance")
	}
	d := f.story("alden")
	for i := 1; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	use(t, f, d.stepID(homecoming))
	card := f.conversation()
	if card == nil || !strings.Contains(card.Reward, "12 XP · 10 gold") || strings.Contains(card.Reward, "joins") {
		t.Fatal("wrong founder reward preview", card)
	}
	xp, gold := f.Progress.XP, f.Gold
	pulse(f, fieldCommand{Action: chapterReply(d.ID, card)})
	if f.Progress.XP != xp+originBaseXP || f.Gold != gold+10 || len(f.Recent) == 0 || f.Recent[0].XP != originBaseXP || f.Recent[0].Gold != 10 || f.Recent[0].Loot == "" {
		t.Fatal("missing founder homecoming reward", f.Recent)
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	for i := 0; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	xp, gold, receipts := f.Progress.XP, f.Gold, len(f.Recent)
	if reward := f.homecomingCard(d).Reward; reward != "" {
		t.Fatal("replay promised another reward", reward)
	}
	playChapter(t, f, d, homecoming)
	if f.Progress.XP != xp || f.Gold != gold || len(f.Recent) != receipts {
		t.Fatal("replay paid twice")
	}
}
