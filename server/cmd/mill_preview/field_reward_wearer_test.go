package main

import (
	"slices"
	"strings"
	"testing"
)

func readyPilotRing(t *testing.T) (*fieldSession, questDef) {
	t.Helper()
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	jobs := f.secondToll.sound.Jobs
	q := jobs[3].Quest
	for _, j := range jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.warpInFormation(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing pilot offer")
	}
	f.questItem(q.Event, q.Goal)
	return f, q
}

func TestPilotRingFit(t *testing.T) {
	for _, hero := range []string{"rook", "mira"} {
		t.Run(hero, func(t *testing.T) {
			f, q := readyPilotRing(t)
			gold, count, lead := f.Gold, len(f.Equipment), f.Leader
			card := pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
			if card == nil || !slices.ContainsFunc(card.Batch, func(a answer) bool { return strings.HasPrefix(a.ID, "accept_all:") }) || len(card.Replies) != 2 || card.Replies[0].ID != "complete:"+q.ID+":"+q.Keepsake.Affixes[0] {
				t.Fatalf("missing initial choice %+v", card)
			}
			first := "reply:" + card.Replies[0].ID
			other := "rook"
			if hero == other {
				other = "mira"
			}
			selectFit := func(id string) *councilCard {
				t.Helper()
				c := pulse(f, fieldCommand{Action: "reply:fit:" + q.ID + ":" + id}).Council
				if c == nil || len(c.Replies) != 2 || !strings.HasPrefix(c.Errand.Choices[0].Summary, f.hero(id).Name+" · ") {
					t.Fatalf("wrong preview for %s %+v", id, c)
				}
				return c
			}
			stale := "reply:" + selectFit(other).Replies[0].ID
			prize := selectFit(hero)
			for _, action := range []string{first, stale, "reply:fit:" + q.ID + ":unknown"} {
				pulse(f, fieldCommand{Action: action})
			}
			if f.done(q.ID) || f.Gold != gold || len(f.Equipment) != count || f.meeting.fitHero != hero {
				t.Fatal("stale payout")
			}
			claim := "reply:" + prize.Replies[1].ID
			pulse(f, fieldCommand{Action: claim})
			paid := f.PaidQuests[q.ID]
			if !f.done(q.ID) || paid.GearHeroID != hero || paid.GearID == "" || f.Leader != lead || f.Gold != gold+q.Gold || len(f.Equipment) != count+1 {
				t.Fatalf("wrong payout %+v", paid)
			}
			item := f.Equipment[count]
			if item.ID != paid.GearID || item.Name != prize.Errand.Choices[1].Name || f.wearer(item) != hero || f.requirement(item) != "" {
				t.Fatalf("wrong item %+v", item)
			}
			f = reloadOrders(t, f)
			pulse(f, fieldCommand{Action: claim})
			pulse(f, fieldCommand{Action: "equip:" + item.ID})
			if f.PaidQuests[q.ID].GearHeroID != hero || f.Gold != gold+q.Gold || len(f.Equipment) != count+1 || !slices.ContainsFunc(f.Equipment, func(g fieldItem) bool { return g.ID == item.ID && g.OwnerID == hero }) {
				t.Fatal("lost or duplicated reward")
			}
		})
	}
}

func TestPilotRingUnconfirmed(t *testing.T) {
	f, q := readyPilotRing(t)
	pulse(f, fieldCommand{Action: "talk:" + q.ID})
	pulse(f, fieldCommand{Action: "reply:fit:" + q.ID + ":rook"})
	f = reloadOrders(t, f)
	lead := slices.Index(f.Lineup[:], "mira")
	pulse(f, fieldCommand{Leader: &lead})
	card := pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
	if card == nil || !strings.HasPrefix(card.Errand.Choices[0].Summary, f.hero("mira").Name+" · ") {
		t.Fatal("stale preview after leader change")
	}
	if f.questChoice("quest:"+q.ID, "fit:rook:"+q.Keepsake.Affixes[0]) || f.canFitKeepsake(q, "unknown") {
		t.Fatal("forged claim")
	}
	q.Companion = "mira"
	if f.canFitKeepsake(q, "rook") {
		t.Fatal("personal item redirected")
	}
}

func TestFitReceipt(t *testing.T) {
	f, q := readyPilotRing(t)
	card := pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
	for _, id := range f.Lineup {
		i := slices.IndexFunc(card.Batch, func(a answer) bool { return a.ID == "fit:"+q.ID+":"+id })
		if i < 0 || card.Batch[i].Active != (id == f.Lineup[f.Leader]) || !strings.Contains(card.Batch[i].Preview, "empty") {
			t.Fatal(id, card.Batch)
		}
	}
	card = pulse(f, fieldCommand{Action: "reply:fit:" + q.ID + ":mira"}).Council
	card = pulse(f, fieldCommand{Action: "reply:" + card.Replies[0].ID}).Council
	paid := f.PaidQuests[q.ID]
	command := "wear_reward:" + q.ID + ":mira:" + paid.GearID
	if !slices.ContainsFunc(card.Batch, func(a answer) bool { return a.ID == command && strings.Contains(a.Label, f.hero("mira").Name) }) {
		t.Fatal("missing equip action", card.Batch)
	}
	count, gold, lead := len(f.Equipment), f.Gold, f.Leader
	pulse(f, fieldCommand{Action: "reply:" + strings.Replace(command, ":mira:", ":rook:", 1)})
	if f.Equipment[count-1].OwnerID != "" {
		t.Fatal("redirected fitted item")
	}
	card = pulse(f, fieldCommand{Action: "reply:" + command}).Council
	if card == nil || card.Errand.GearBag != "Worn by "+f.hero("mira").Name || slices.ContainsFunc(card.Batch, func(a answer) bool { return a.ID == command }) {
		t.Fatal("stale receipt after equipping", card)
	}
	pulse(f, fieldCommand{Action: "reply:" + command})
	f = reloadOrders(t, f)
	pulse(f, fieldCommand{Action: "reply:" + command})
	if len(f.Equipment) != count || f.Equipment[count-1].OwnerID != "mira" || f.Leader != lead || f.Gold != gold || f.PaidQuests[q.ID] != paid {
		t.Fatal("lost or toggled gear, reward or leader")
	}
}

func TestPilotRingSuggestion(t *testing.T) {
	f, q := readyPilotRing(t)
	wear := func(id string) {
		prior := q
		prior.Companion = id
		ring := f.keepsakeGear(prior, q.Keepsake.Affixes[0])
		ring.ID, ring.OwnerID = "prior-"+id, id
		f.Equipment = append(f.Equipment, ring)
	}
	wear("alden")
	wear("rook")
	leader, serial, gold, count := f.Leader, f.Serial, f.Gold, len(f.Equipment)
	card := pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
	suggested := 0
	for _, a := range card.Batch {
		if !strings.HasPrefix(a.ID, "fit:") || a.Task == "" {
			continue
		}
		suggested++
		if a.ID != "fit:"+q.ID+":mira" || a.Active || !strings.Contains(a.Task, f.hero("mira").Name+" · ") || !strings.Contains(a.Task, " · +") {
			t.Fatal("unexpected advice", a)
		}
	}
	if suggested != 1 || f.Leader != leader || f.Serial != serial || f.Gold != gold || len(f.Equipment) != count || f.done(q.ID) {
		t.Fatal("preview should only suggest the unserved hero", card.Batch)
	}
	wear("mira")
	card = pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
	if card == nil || slices.ContainsFunc(card.Batch, func(a answer) bool { return strings.HasPrefix(a.ID, "fit:") && a.Task != "" }) {
		t.Fatal("one equal choice cannot guarantee an upgrade", card)
	}
}

func TestValePartyFit(t *testing.T) {
	for _, id := range []string{"alden", "rook", "mira"} {
		t.Run(id, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[4] - f.Progress.XP)
			f.rest(&f.Progress)
			f.questItem("done:winter_light", 1)
			q := f.secondToll.survey.Rescue.Quest
			f.warpInFormation(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("missing offer")
			}
			f.questItem(q.Event, q.Goal)
			card := pulse(f, fieldCommand{Action: "talk:" + q.ID}).Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				t.Fatal("missing harness")
			}
			for _, h := range f.Lineup {
				i := slices.IndexFunc(card.Batch, func(a answer) bool { return a.ID == "fit:"+q.ID+":"+h })
				if i < 0 {
					t.Fatal("missing fit", h, card.Batch)
				}
				kit := f.rewardLoadout(f.hero(h))
				if gain, finish := f.fittingBenefit(q, h, &kit); finish != "" || gain == "" || card.Batch[i].Preview != "empty · "+gain {
					t.Fatal("missing guaranteed benefit", h, card.Batch[i])
				}
			}
			if id != f.Lineup[f.Leader] {
				card = pulse(f, fieldCommand{Action: "reply:fit:" + q.ID + ":" + id}).Council
			}
			lead, count := f.Leader, len(f.Equipment)
			view := card.Errand.Choices[0]
			card = pulse(f, fieldCommand{Action: "reply:complete:" + q.ID + ":" + view.ID}).Council
			paid := f.PaidQuests[q.ID]
			if card == nil || paid.GearHeroID != id || len(f.Equipment) != count+1 {
				t.Fatal("lost fitting", paid)
			}
			kit := f.rewardLoadout(f.hero(id))
			if actual := rewardComparison(f.comparison(f.Equipment[count], &kit)); actual != view.Comparison {
				t.Fatalf("preview %s, received %s", view.Comparison, actual)
			}
			equip := "wear_reward:" + q.ID + ":" + id + ":" + paid.GearID
			if !slices.ContainsFunc(card.Batch, func(a answer) bool { return a.ID == equip }) {
				t.Fatal("no equip on receipt", card.Batch)
			}
			pulse(f, fieldCommand{Action: "reply:" + equip})
			pulse(f, fieldCommand{Action: "reply:" + equip})
			f = reloadOrders(t, f)
			if f.Leader != lead || len(f.Equipment) != count+1 || f.rewardLoadout(f.hero(id)).worn["shoulders"].ID != paid.GearID {
				t.Fatal("harness lost after reload")
			}
		})
	}
}

func TestChainwalkerSingleFinish(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{})
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	q := f.secondToll.shoals.Jobs[2].Quest
	q.Companion = "mira"
	boots := f.keepsakeGear(q, "Oak")
	boots.ID, boots.OwnerID, boots.Equipped = "prior-mira", "mira", true
	boots.Power, boots.Might = 0, 0
	f.Equipment = append(f.Equipment, boots)
	kit := f.rewardLoadout(f.hero("mira"))
	oak := f.comparison(f.keepsakeGear(q, "Oak"), &kit)
	heron := f.comparison(f.keepsakeGear(q, "Heron"), &kit)
	if !bandImprovement(oak) || heron.Armor >= 0 {
		t.Fatal("expected an Oak upgrade and Heron tradeoff", q.ID, oak, heron)
	}
	q.Companion = ""
	tab := func() answer {
		t.Helper()
		card := &councilCard{Errand: &errandDetails{Choices: f.keepsakeChoices(q)}}
		f.previewFits(q, questMeeting{}, card)
		for _, a := range card.Batch {
			if a.ID == "fit:"+q.ID+":mira" {
				return a
			}
		}
		t.Fatal("missing Mira", card.Batch)
		return answer{}
	}
	if a := tab(); a.Task != "" || a.Preview != "Oak "+rewardComparison(oak) {
		t.Fatal("did not distinguish the safe finish", a)
	}
	f.Equipment[len(f.Equipment)-1].Ward++
	if a := tab(); a.Task != "" || strings.Contains(a.Preview, "Oak") {
		t.Fatal("advised losing ward", a)
	}
}
