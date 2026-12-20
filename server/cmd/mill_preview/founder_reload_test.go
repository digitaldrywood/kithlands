package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFounderCouncilJourney(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for branch, route := range d.Chronicle.Vows {
			for attempt, outcome := range []string{"direct", "repair"} {
				t.Run(d.ID+"/"+route.Title+"/"+outcome, func(t *testing.T) {
					f, _ := pilgrimWorld(t, 42+int64(branch*2+attempt), d.ID)
					for step := 0; step <= councilVisit; step++ {
						playChapter(t, f, d, step)
					}
					card := f.conversation()
					if card == nil || len(card.Replies) != 2 {
						t.Fatal("missing council choice", f.Progress.Message)
					}
					reply := "reply:" + card.Replies[branch].ID
					pulse(f, fieldCommand{Action: reply})
					f = reloadOrders(t, f)
					if f.vow(d) == nil || f.vow(d).Title != route.Title {
						t.Fatal("council route lost after reload")
					}
					for step := fieldwork; step < restoration; step++ {
						playChapter(t, f, d, step)
					}
					for _, stop := range route.Stops {
						if f.frame(false).Story.Objective != stop.Action {
							t.Fatal("expected evidence stop", stop.Action, f.frame(false).Story.Objective)
						}
						use(t, f, d.stepID(stop.Site))
						f = reloadOrders(t, f)
					}
					use(t, f, d.stepID(councilVisit))
					card = f.conversation()
					if card == nil || len(card.Replies) != 3 || card.Question != route.Question {
						t.Fatal("missing hearing", f.Progress.Message)
					}
					answer := route.Correct
					if outcome == "repair" {
						answer = (answer + 1) % 3
					}
					pulse(f, fieldCommand{Action: "reply:" + card.Replies[answer].ID})
					f = reloadOrders(t, f)
					if outcome == "repair" {
						if f.frame(false).Story.Objective != route.Repair.Action {
							t.Fatal("missing repair", f.frame(false).Story.Objective)
						}
						use(t, f, d.stepID(route.Repair.Site))
					}
					if f.Marks["kept:"+d.ID] != 2-attempt || len(f.Recent) == 0 || f.Recent[0].Name != route.Title {
						t.Fatal("unpaid promise", f.Progress.Message)
					}
					playChapter(t, f, d, restoration)
					use(t, f, d.stepID(homecoming))
					card = f.conversation()
					if card == nil || card.Errand == nil || card.Errand.Status != "ready" {
						t.Fatal("missing homecoming", f.Progress.Message)
					}
					xp, gold := f.Progress.XP, f.Gold
					claim := chapterReply(d.ID, card)
					pulse(f, fieldCommand{Action: claim})
					f = reloadOrders(t, f)
					pulse(f, fieldCommand{Action: claim})
					if f.Home != nil || f.Progress.XP != xp+card.Errand.XP || f.Gold != gold+card.Errand.Gold || f.Chapters[d.ID] != len(d.Steps) {
						t.Fatal("incorrect homecoming after reload", f.Progress.Message, f.Gold)
					}
					if len(f.Recent) == 0 || f.Recent[0].Loot == "" || !strings.HasSuffix(card.Errand.Item, f.Recent[0].Loot) {
						t.Fatal("missing promised heirloom", card.Errand.Item, f.Recent)
					}
					t.Logf("level %d, %d XP, %d gold", f.activeLevel(), f.Progress.XP, f.Gold)
				})
			}
		}
	}
}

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
