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
	if card == nil || card.Quest != d.Name || card.Errand == nil || card.Errand.Status != "ready" || card.Errand.XP != originBaseXP || card.Errand.Gold != 10 || card.Errand.Work != "" || card.Errand.Bonus == "" {
		t.Fatal("wrong founder reward preview", card)
	}
	serial := f.Serial
	if f.homecomingCard(d).Errand.Item != card.Errand.Item || f.Serial != serial {
		t.Fatal("preview rerolled the heirloom")
	}
	xp, gold := f.Progress.XP, f.Gold
	pulse(f, fieldCommand{Action: chapterReply(d.ID, card)})
	if f.Progress.XP != xp+originBaseXP || f.Gold != gold+10 || len(f.Recent) == 0 || f.Recent[0].XP != originBaseXP || f.Recent[0].Gold != 10 || f.Recent[0].Loot == "" || !strings.HasSuffix(card.Errand.Item, f.Recent[0].Loot) {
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
	use(t, f, d.stepID(0))
	if offer := f.openingCard(d); offer == nil || offer.Errand.Received == "" || offer.Errand.Work != "" || offer.Errand.Item != "" || offer.Errand.Gold != 0 || offer.Errand.XP != 0 {
		t.Fatal("replay opening promised another reward", offer)
	}
	pulse(f, fieldCommand{Action: "reply:opening:" + d.ID})
	for i := 1; i < homecoming; i++ {
		playChapter(t, f, d, i)
	}
	xp, gold, receipts := f.Progress.XP, f.Gold, len(f.Recent)
	if reward := f.homecomingCard(d).Errand; reward == nil || reward.XP != 0 || reward.Gold != 0 || reward.Item != "" || reward.Received == "" {
		t.Fatal("replay promised another reward", reward)
	}
	playChapter(t, f, d, homecoming)
	if f.Progress.XP != xp || f.Gold != gold || len(f.Recent) != receipts {
		t.Fatal("replay paid twice")
	}
}
