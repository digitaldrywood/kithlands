package main

import (
	"strconv"
	"testing"
)

func TestResidents(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			supply := d.Council.Supply
			before := f.count(supply)
			want := questPayout{Name: d.Resident, Loot: f.material(supply).Name + " ×1"}
			cmd := fieldCommand{Action: "reply:" + d.ID + "-" + strconv.Itoa(d.Council.Correct)}
			pulse(f, cmd)
			if len(f.Equipment) != 0 || f.count(supply) != before {
				t.Fatal("reward before speaking")
			}
			pulse(f, fieldCommand{Action: "use:" + d.stepID(-2)})
			waitFor(t, f, func() bool { return f.conversation() != nil })
			if f.pending != "" || !f.near(f.place(d.stepID(-2))) {
				t.Fatal("a passerby interrupted the walk to the council hall")
			}
			c := f.conversation()
			if c.Reward != want.Loot || len(c.Replies) != 3 || c.Solved {
				t.Fatal("incomplete council", c)
			}
			if len(d.Council.Hints) != 3 || d.Council.Hints[d.Council.Correct] != "" {
				t.Fatal("expected hints for the two incorrect answers")
			}
			previous := ""
			for attempt := 1; attempt <= 2; attempt++ {
				i := (d.Council.Correct + 3 - attempt) % 3
				wrong := fieldCommand{Action: "reply:" + c.Replies[i].ID}
				feedback := pulse(f, wrong).Council
				if feedback.Solved || len(f.Equipment) != 0 || len(f.Recent) != 0 || f.count(supply) != before {
					t.Fatal("wrong response gave reward")
				}
				if feedback.Response == "" || feedback.Response == previous || feedback.Response != d.Council.Hints[i] || len(feedback.Replies) != 3-attempt {
					t.Fatalf("wrong hint for %s: %+v", wrong.Action, feedback)
				}
				previous = feedback.Response
				if pulse(f, wrong).Council.Response != previous {
					t.Fatal("replayed answer changed the hint")
				}
			}
			earned := pulse(f, cmd).Council
			if !earned.Solved || earned.Reward != want.Loot || earned.FollowUp == "" || len(f.Equipment) != 0 || f.count(supply) != before+1 {
				t.Fatal("missing or wrong reward")
			}
			if len(f.Recent) != 1 || f.Recent[0] != want {
				t.Fatalf("expected resident receipt %+v, got %+v", want, f.Recent)
			}
			g := reloadOrders(t, f)
			if pulse(g, cmd).Council != nil || len(g.Equipment) != 0 || g.count(supply) != before+1 {
				t.Fatal("resumed a lesson without speaking")
			}
			use(t, g, d.stepID(-2))
			if returned := pulse(g, cmd).Council; !returned.Solved || returned.Reward != "" || returned.FollowUp != "" || len(g.Equipment) != 0 || g.count(supply) != before+1 {
				t.Fatal("duplicate reward")
			}
			if len(g.Recent) != 1 || g.Recent[0] != want {
				t.Fatalf("resident receipt changed after reload and revisit: %+v", g.Recent)
			}
		})
	}
}

func TestResidentFullBags(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	f.give("brook", 1)
	before, serial := f.count("brook"), f.Serial
	use(t, f, d.stepID(-2))
	card := pulse(f, fieldCommand{Action: "reply:alden-" + strconv.Itoa(d.Council.Correct)}).Council
	if card.Reward != "Brook trout ×1" || card.FollowUp != "Cooking 1 · Mint broth · Add River mint" {
		t.Fatal(card)
	}
	if f.count("brook") != before+1 || f.freeSpaces(companyBag) != 0 || f.Serial != serial {
		t.Fatal("resident supply did not stack independently of gear")
	}
	g := reloadOrders(t, f)
	if g.count("brook") != before+1 || g.freeSpaces(companyBag) != 0 || g.Serial != serial {
		t.Fatal("full bag lost a supply or gear on reload")
	}
}

func TestResidentLegacyPrize(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	pulse(f, fieldCommand{Action: "story:" + d.ID})
	f.questItem("council:"+d.ID, 1)
	prize := f.heroRewardAt(d.ID, "sunrise", 1, 1)
	paid := f.receipt(d.Resident, 0, 0, prize.Name, "")
	paid.GearID, paid.GearHeroID = prize.ID, d.ID
	before := f.count(d.Council.Supply)
	g := reloadOrders(t, f)
	use(t, g, d.stepID(-2))
	card := pulse(g, fieldCommand{Action: "reply:alden-" + strconv.Itoa(d.Council.Correct)}).Council
	if !card.Solved || card.Reward != "" || g.count(d.Council.Supply) != before || len(g.Equipment) != 1 || g.Equipment[0].ID != prize.ID || len(g.Recent) != 1 || g.Recent[0] != *paid {
		t.Fatal("legacy quiz grant changed", card, g.Equipment, g.Recent)
	}
}

func TestResidentCookingRewardValidation(t *testing.T) {
	f := fresh(t)
	f.storyDefs[0].Council.Supply = "iron"
	if f.checkQuestRewards() == nil {
		t.Fatal("resident offered an ingredient the recipe cannot use")
	}
}
