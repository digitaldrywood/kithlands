package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestContractReturnVisits(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			seen := map[string]bool{}
			for clears := 0; clears < 4; clears++ {
				tier := min(clears+1, 3)
				visit := d.visit(tier)
				if clears < 3 && (seen[visit.Description] || seen[visit.Thanks]) {
					t.Fatal("repeated visit", tier)
				}
				seen[visit.Description], seen[visit.Thanks] = true, true
				listed := false
				for _, card := range f.frame(false).Contracts {
					if card.ID == d.ID {
						listed = card.Tier == tier && strings.Contains(card.Description, visit.Description)
					}
				}
				if !listed {
					t.Fatal("incorrect board story", tier)
				}
				f.contractAction(d.ID)
				if f.Contract == nil || !strings.Contains(f.frame(false).Story.Description, visit.Description) {
					t.Fatal("incorrect departure story", tier, f.Progress.Message)
				}
				if tier > 1 {
					for i, task := range visit.Tasks {
						f.Contract.Index = i
						stage := f.contractStage()
						if d.Stages[i].pairedPatrol() {
							task = visit.Routes[0]
						}
						if stage.Objective != task.Objective || stage.Room != d.Stages[i].Room || stage.Elite != d.Stages[i].Elite || stage.Seconds != task.Seconds {
							t.Fatal("incorrect return task", tier, i, stage)
						}
						if stage.Elite == "" && (stage.Kind != task.Kind || stage.Partner != task.Partner) {
							t.Fatal("incorrect return patrol", tier, i, stage)
						}
						if clears < 3 && (seen[stage.Objective] || stage.Objective == d.Stages[i].Objective) {
							t.Fatal("repeated objective", tier, stage.Objective)
						}
						seen[stage.Objective] = true
					}
					f.Contract.VisitTasks = false
					if f.contractStage() != d.Stages[f.Contract.Index] {
						t.Fatal("changed a legacy run")
					}
					f.Contract.VisitTasks = true
				}
				f.Contract.Index = len(d.Stages) - 1
				f.nextContractStage()
				f.warp(f.contractGoal().point)
				if clears == 1 {
					f = reloadOrders(t, f)
				}
				card := pulse(f, fieldCommand{Action: "use:" + f.contractGoal().ID}).Council
				if card == nil || card.Clue != visit.Thanks || f.Marks["contract:"+d.ID] != clears {
					t.Fatal("wrong turn-in before claim", tier, card)
				}
				pulse(f, fieldCommand{Action: "reply:contract:claim"})
				if f.Marks["contract:"+d.ID] != clears+1 {
					t.Fatal("missing visit", tier)
				}
			}
		})
	}
}

func TestContractPouchDirections(t *testing.T) {
	f := lootContractAtReturn(t, "alden", false)
	f.warp(f.contractGoal().point)
	f.contractSite(f.contractGoal())
	ash := f.Drops[0]
	plain := lootPile{ContractDrop: true}
	for _, drops := range [][]lootPile{nil, {plain, plain}, {plain, ash}, {ash, plain}} {
		f.Drops = drops
		text := f.contractCard().Question
		if !strings.Contains(text, "Choose a relic") || !strings.Contains(text, "Next contract · Lv 8") {
			t.Fatal(text)
		}
		if strings.Count(text, "glowing pouch")+strings.Count(text, "unclaimed loot") != min(1, len(drops)) {
			t.Fatal(text)
		}
		if strings.Contains(text, "Alchemy") != slices.ContainsFunc(drops, func(drop lootPile) bool { return drop.ID == ash.ID }) {
			t.Fatal(text)
		}
	}
}

func TestContractPouchWarning(t *testing.T) {
	f := lootContractAtReturn(t, "brin", false)
	f.warp(f.contractGoal().point)
	ash := f.Drops[0]
	ash.point = f.anchor().add(point{3, -4})
	plain := lootPile{point: f.anchor(), ContractDrop: true}
	unrelated := ash
	unrelated.ID = "old"
	unrelated.ContractDrop = false
	unrelated.point = f.anchor()
	f.Drops = []lootPile{unrelated, plain, ash}
	f.reviewContractExit()
	hint := f.economy.Hunts.Ash.Name + " · 5 m northeast"
	var frame fieldFrame
	f.contractFrame(&frame)
	if !strings.Contains(frame.Story.Description, hint) || !strings.Contains(frame.Story.Description, "to camp") {
		t.Fatal(frame.Story.Description)
	}
	if clue := f.contractExitCard().Clue; !strings.Contains(clue, hint) || !strings.Contains(clue, "battlefield") {
		t.Fatal(clue)
	}
	f.Contract.Ready = false
	f.meeting.contractRecall = true
	if clue := f.contractExitCard().Clue; !strings.Contains(clue, hint) || !strings.Contains(clue, "Recall") {
		t.Fatal(clue)
	}
	f.Drops = f.Drops[:2]
	if hint := f.pouchHint(); hint != "Unclaimed loot · within reach" {
		t.Fatal(hint)
	}
	f.Drops = f.Drops[:1]
	if f.pouchHint() != "" || strings.Contains(f.contractExitCard().Clue, "battlefield") {
		t.Fatal("unrelated drop triggered exit warning")
	}
}

func TestContractRelicPaths(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		for option, reply := range []string{"claim", "alternative"} {
			t.Run(d.ID+"/"+reply, func(t *testing.T) {
				for tier := 1; tier <= 3; tier++ {
					f := contractParty(t, d.ID)
					f.Marks = map[string]int{"contract:" + d.ID: tier - 1}
					f.contractAction(d.ID)
					if f.Contract == nil || f.Contract.Route != 0 {
						t.Fatal("changed a legacy departure", tier)
					}
					f.Contract.Index = len(d.Stages) - 1
					f.nextContractStage()
					f.warp(f.contractGoal().point)
					card := pulse(f, fieldCommand{Action: "use:" + f.contractGoal().ID}).Council
					want := d.Followups[min(tier, 2)-1].Routes[option]
					if card == nil || card.Errand.Choices[option].NextHunt != want.Objective {
						t.Fatal("missing route preview", tier, card)
					}
					pulse(f, fieldCommand{Action: "reply:contract:" + reply})
					f = reloadOrders(t, f)
					var board fieldFrame
					f.contractFrame(&board)
					if !slices.ContainsFunc(board.Contracts, func(c contractCard) bool {
						return c.ID == d.ID && strings.Count(c.Objective+"\n"+c.Description, want.Objective) == 1
					}) {
						t.Fatal("missing route at camp", tier)
					}
					f.contractAction(d.ID)
					if f.Contract == nil || f.Contract.Route != option+1 {
						t.Fatal("missing route at departure", tier)
					}
					f.Contract.Index = slices.IndexFunc(d.Stages, contractStage.pairedPatrol)
					f = reloadOrders(t, f)
					f.spawnWave()
					pair := f.contractEnemies()
					if pair[0].Kind != want.Kind || pair[1].Kind != want.Partner || f.contractStage().Objective != want.Objective {
						t.Fatal("wrong relic patrol", tier, want, f.contractStage())
					}
				}
			})
		}
	}
}

func TestContractAlternativeRewards(t *testing.T) {
	book := fresh(t).contractBook
	if len(book) != 9 {
		t.Fatal("unexpected contract count", len(book))
	}
	for _, d := range book {
		for tier := 1; tier <= 3; tier++ {
			t.Run(fmt.Sprintf("%s/%d", d.ID, tier), func(t *testing.T) {
				f := contractParty(t, d.ID)
				key := "contract:" + d.ID
				f.Marks = map[string]int{key: tier - 1}
				f.contractAction(d.ID)
				if f.Contract == nil || f.Contract.Tier != tier {
					t.Fatal("incorrect contract tier", f.Contract)
				}
				f.Contract.Index = len(d.Stages) - 1
				f.nextContractStage()
				f.warp(f.contractGoal().point)
				talk := fieldCommand{Action: "use:" + f.contractGoal().ID}
				claim := fieldCommand{Action: "reply:contract:alternative"}
				count, serial, gold := len(f.Equipment), f.Serial, f.Gold
				_, payout, quality := f.contractReward(d, tier)
				card := pulse(f, talk).Council
				if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 || len(card.Replies) != 2 || card.Replies[0].ID != "contract:claim" || card.Replies[1].ID != "contract:alternative" {
					t.Fatal("missing contract choices", card)
				}
				choices := card.Errand.Choices
				if choices[0].Slot == choices[1].Slot {
					t.Fatal("same slot offered twice", choices)
				}
				for i, base := range []string{d.Relic, d.Alternative} {
					prize := f.heroPrize(d.ID, base)
					piece := f.fittedFor(f.gearAtSerial(prize.ID, quality, quality, contractLevel(tier), serial+1), f.hero(d.ID))
					if strings.TrimPrefix(choices[i].Name, piece.Rarity+" ") != piece.Name || choices[i].Slot != piece.Slot {
						t.Fatal("wrong preview", choices[i], piece)
					}
				}
				pulse(f, fieldCommand{Action: "reply:contract:invalid"})
				f.meeting = questMeeting{}
				pulse(f, claim)
				if f.Contract == nil || f.Serial != serial || len(f.Equipment) != count || f.Gold != gold || f.Marks[key] != tier-1 || f.Marks["relic:"+d.ID] != 0 {
					t.Fatal("invalid or closed conversation paid out")
				}
				again := pulse(f, talk).Council
				if again == nil || again.Errand == nil || len(again.Errand.Choices) != 2 || again.Errand.Choices[1] != choices[1] {
					t.Fatal("alternative changed on reopening", again)
				}
				want := f.heroPrize(d.ID, d.Alternative)
				pulse(f, claim)
				pulse(f, claim)
				if f.Contract != nil || f.Serial != serial+1 || len(f.Equipment) != count+1 || f.Gold != gold+payout || f.Marks[key] != tier || f.Marks["relic:"+d.ID] != 2 || len(f.Recent) == 0 {
					t.Fatal("expected exactly one contract payout")
				}
				gear := f.Equipment[count]
				if gear.TemplateID != want.ID || gear.Slot != want.Slot || f.Recent[0].GearID != gear.ID || f.Recent[0].GearHeroID != d.ID {
					t.Fatal("wrong alternative or receipt", gear, f.Recent[0])
				}
			})
		}
	}
}

func TestContractBonusPreview(t *testing.T) {
	f := contractParty(t, "alden")
	for _, tc := range []struct {
		tempest                          bool
		tier                             int
		base, boosted, recruit, included string
	}{
		{false, 1, "30 gold • rare", "50 gold • epic", "Bring Brin for +20 gold and epic gear", "Alden · +20 gold and epic gear included above"},
		{true, 2, "78 gold • legendary", "104 gold • artifact", "Bring Brin for +26 gold and artifact gear", "Alden · +26 gold and artifact gear included above"},
		{true, 3, "117 gold • artifact", "143 gold • artifact", "Bring Brin for +26 gold", "Alden · +26 gold included above"},
	} {
		f.Tempest = tc.tempest
		f.Marks = map[string]int{"contract:alden": tc.tier - 1, "contract:brin": tc.tier - 1}
		var v fieldFrame
		f.contractFrame(&v)
		seen := 0
		for _, entry := range v.Contracts {
			switch entry.ID {
			case "alden":
				if !strings.Contains(entry.Reward, tc.boosted) || entry.Bonus != tc.included {
					t.Fatal(entry.Reward, entry.Bonus)
				}
			case "brin":
				if !strings.Contains(entry.Reward, tc.base) || entry.Bonus != tc.recruit {
					t.Fatal(entry.Reward, entry.Bonus)
				}
			default:
				continue
			}
			seen++
		}
		if seen != 2 {
			t.Fatal("missing contract preview")
		}
	}
}

func TestContractGuideSupplies(t *testing.T) {
	book := fresh(t)
	for _, d := range book.contractBook {
		for index, path := range book.story(d.ID).Fellow.Paths {
			t.Run(d.ID+"/"+path.Label, func(t *testing.T) {
				f := contractParty(t, d.ID)
				story := f.story(d.ID)
				f.Marks = map[string]int{"settled:" + d.ID: standWatch}
				f.Fellows = map[string]*fellowshipRun{d.ID: {Path: index, Stage: len(path.Stops), Guide: story.Fellow.home}}
				counts := map[string]int{story.Chronicle.Resource: 1}
				counts[path.Gift]++
				before := map[string]int{}
				for item := range counts {
					before[item] = f.count(item)
				}
				f.contractAction(d.ID)
				if f.Contract == nil {
					t.Fatal("missing contract")
				}
				f.Contract.Index = len(d.Stages) - 1
				f.nextContractStage()
				site := f.contractGoal()
				f.warp(site.point)
				v := pulse(f, fieldCommand{Action: "use:" + site.ID})
				if v.Council == nil || v.Council.Errand == nil || !strings.Contains(v.Council.Clue, path.Dispatch) || !strings.Contains(v.Council.Clue, d.Thanks) {
					t.Fatal("missing news from the chosen guide route")
				}
				var listing string
				for _, entry := range v.Contracts {
					if entry.ID == d.ID {
						listing = entry.Reward
					}
				}
				for item := range counts {
					if f.count(item) != before[item] {
						t.Fatal("preview paid supplies")
					}
				}
				claim := fieldCommand{Action: "reply:contract:claim"}
				pulse(f, claim)
				pulse(f, claim)
				if f.Contract != nil || len(f.Recent) == 0 {
					t.Fatal("claim missing")
				}
				for item, amount := range counts {
					if f.count(item) != before[item]+amount {
						t.Fatalf("incorrect %s payout", item)
					}
					name := f.material(item).Name
					want := fmt.Sprintf("%s ×%d", name, amount)
					for _, text := range []string{listing, v.Story.ContractBonus, v.Council.Errand.Bonus, f.Recent[0].Loot} {
						if !strings.Contains(text, want) || strings.Count(text, name+" ×") != 1 {
							t.Fatalf("want one %q in %q", want, text)
						}
					}
				}
			})
		}
	}
}

func TestContractRecallReview(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			pulse(f, fieldCommand{Action: "contract:" + d.ID})
			pulse(f, fieldCommand{Action: "contract:depart:" + d.ID})
			if f.Contract == nil {
				t.Fatal("missing contract")
			}
			f.Contract.Index = 1
			skill := f.tacticSkill("retreat")
			if got := f.ability(skill); got.Owner != f.Leader || !strings.Contains(got.Description, "first objective") {
				t.Fatal("missing reset warning", got)
			}
			f.Foes[0].Chasing = true
			if got := f.ability(skill); !strings.Contains(got.Description, "without confirmation") {
				t.Fatal("missing combat warning", got)
			}
			f.Foes[0].Chasing = false
			f.Contract.Ready = true
			if got := f.readiness(f.ability(skill)); !got.Locked || !strings.Contains(got.Description, "reward") {
				t.Fatal("missing turn-in warning", got)
			}
			f.Contract.Ready = false
			start := f.anchor()
			recall := fieldCommand{Action: "retreat"}
			confirm := fieldCommand{Action: "reply:contract:recall:" + d.ID}
			check := func() {
				t.Helper()
				if f.Contract == nil || f.Contract.Index != 1 || f.anchor() != start || f.CastID != "" || f.Cooldowns["retreat"] != 0 {
					t.Fatal("lost progress before confirmation", f.Progress.Message)
				}
			}
			card := pulse(f, recall).Council
			if card == nil || !strings.Contains(card.Clue, "Recall") || card.Replies[0].ID != "contract:stay" || "reply:"+card.Replies[1].ID != confirm.Action {
				t.Fatal("missing Recall warning", card)
			}
			check()
			pulse(f, fieldCommand{Action: "reply:contract:abandon:" + d.ID})
			check()
			pulse(f, fieldCommand{Action: "reply:contract:stay"})
			pulse(f, confirm)
			check()
			pulse(f, recall)
			pulse(f, confirm)
			if f.CastID != "retreat" || f.Contract == nil || f.conversation() != nil {
				t.Fatal("confirmation skipped cast", f.Progress.Message)
			}
			f.finishCast()
			if f.Contract != nil || f.anchor() != f.rules.Spawn || f.Cooldowns["retreat"] <= 0 {
				t.Fatal("recall did not return to camp with cooldown")
			}
		})
	}
}

func TestContractTurnIn(t *testing.T) {
	book := fresh(t).contractBook
	if len(book) != 9 {
		t.Fatalf("expected nine homelands, got %d", len(book))
	}
	for i, d := range book {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			tier := 1 + i%3
			key := "contract:" + d.ID
			f.questItem(key, tier-1)
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			pulse(f, fieldCommand{Action: key})
			pulse(f, fieldCommand{Action: "contract:depart:" + d.ID})
			if f.Contract == nil || f.Contract.Tier != tier {
				t.Fatal("contract not started")
			}
			claim := fieldCommand{Action: "reply:contract:claim"}
			site := f.place(f.story(d.ID).stepID(-2))
			gold, xp, count := f.Gold, f.Progress.XP, len(f.Equipment)
			unpaid := func() {
				t.Helper()
				if f.Gold != gold || f.Progress.XP != xp || len(f.Equipment) != count || f.Marks[key] != tier-1 {
					t.Fatal("contract paid before confirmation")
				}
			}
			f.warp(site.point)
			talk := fieldCommand{Action: "use:" + site.ID}
			pulse(f, talk)
			pulse(f, claim)
			unpaid()
			if f.Contract == nil || f.Contract.Ready {
				t.Fatal("premature completion")
			}
			f.Contract.Index = len(d.Stages) - 1
			end := f.contractGoal()
			f.warp(end.point)
			f.Foes[0].Chasing = true
			f.cast("retreat")
			f.Foes[0].Chasing = false
			if f.CastID != "retreat" {
				t.Fatal("could not start recall before victory", f.Progress.Message)
			}
			f.nextContractStage()
			f.finishCast()
			if f.Contract == nil || f.Cooldowns["retreat"] != 0 || !strings.Contains(f.Progress.Message, f.story(d.ID).Resident) {
				t.Fatal("recall during victory lost the reward or cooldown", f.Progress.Message)
			}
			f.cast("retreat")
			if f.CastID != "" || f.Cooldowns["retreat"] != 0 || !strings.Contains(f.Progress.Message, f.story(d.ID).Resident) {
				t.Fatal("recall bypassed the hand-in", f.Progress.Message)
			}
			if f.Contract == nil || !f.Contract.Ready || f.Contract.Index != len(d.Stages)-1 || f.anchor() != end.point || f.contractGoal().ID != site.ID || !f.remoteQuestAction(talk.Action) {
				t.Fatal("last stage should direct the party to the resident without travel")
			}
			pulse(f, claim)
			unpaid()
			path := filepath.Join(t.TempDir(), "return.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			gate := f.place(f.story(d.ID).stepID(-1))
			f.warp(gate.point)
			pulse(f, fieldCommand{Action: "use:" + gate.ID})
			if f.Contract == nil || !f.Contract.Ready || f.anchor() != gate.point || !strings.Contains(f.Progress.Message, f.story(d.ID).Resident) {
				t.Fatal("ordinary exit lost an unclaimed reward")
			}
			unpaid()
			exit := pulse(f, fieldCommand{Action: "contract:leave"}).Council
			if exit == nil || !strings.Contains(exit.Clue, f.story(d.ID).Resident) || !strings.Contains(exit.Clue, "forfeit") {
				t.Fatal("missing unclaimed reward warning", exit)
			}
			for _, action := range []string{"reply:contract:claim", "reply:contract:abandon:" + d.ID, "reply:contract:stay", "reply:contract:forfeit:" + d.ID} {
				pulse(f, fieldCommand{Action: action})
				if f.Contract == nil || !f.Contract.Ready {
					t.Fatal("lost pending hand-in", action)
				}
				unpaid()
			}
			pulse(f, fieldCommand{Action: "contract:leave"})
			pulse(f, fieldCommand{Action: "reply:contract:forfeit:" + d.ID})
			if f.Contract != nil || f.anchor() != f.rules.Spawn {
				t.Fatal("could not abandon")
			}
			unpaid()
			var err error
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if f.Contract == nil || !f.Contract.Ready || f.contractGoal().ID != site.ID || f.anchor() != end.point {
				t.Fatal("lost return on reload")
			}
			f.warp(site.point)
			pulse(f, claim)
			unpaid()
			serial := f.Serial
			f.Marks["settled:"+d.ID] = standWatch
			resource := f.story(d.ID).Chronicle.Resource
			before := f.count(resource)
			card := pulse(f, talk).Council
			if card == nil || card.Errand == nil || card.Errand.Status != "ready" || card.Name != f.story(d.ID).Resident {
				t.Fatalf("missing resident offer %+v", card)
			}
			wantXP := []int{8, 29, 60}[tier-1]
			_, wantGold, quality := f.contractReward(d, tier)
			prize := f.heroPrize(d.ID, d.Relic)
			offer := card.Errand
			if offer.Level != contractLevel(tier) || offer.XP != wantXP || offer.Gold != wantGold || len(offer.Choices) != 2 || !strings.Contains(offer.Choices[0].Name, prize.Name) || offer.Choices[0].Icon != prize.Icon {
				t.Fatalf("incorrect preview %+v for %s", offer, prize.Name)
			}
			leader := (f.Leader + 1) % f.Progress.Size
			pulse(f, fieldCommand{Leader: &leader})
			again := pulse(f, talk).Council
			if again == nil || again.Errand == nil || f.Leader != leader || !slices.Equal(again.Errand.Choices, offer.Choices) || again.Errand.Bonus != offer.Bonus || f.Serial != serial {
				t.Fatal("changing leaders must preserve the contracted hero's preview without rolling loot")
			}
			if gift := f.material(f.watchSupplies(d.ID)).Name; gift == "" || !strings.Contains(offer.Bonus, gift+" ×1") {
				t.Fatalf("missing watch gift %q in %q", gift, offer.Bonus)
			}
			f.Members[f.Leader] = end.point
			pulse(f, claim)
			unpaid()
			f.warp(site.point)
			pulse(f, talk)
			pulse(f, claim)
			pulse(f, claim)
			if f.Contract != nil || f.anchor() != f.rules.Spawn || f.Marks[key] != tier || f.Progress.XP != xp+wantXP || f.Gold != gold+wantGold || len(f.Equipment) != count+1 {
				t.Fatal("claim must pay once and return to camp")
			}
			if f.count(resource) != before+1 {
				t.Fatal("combat bonus must pay exactly one local material", resource, f.count(resource)-before)
			}
			gear := f.Equipment[count]
			if f.Serial != serial+1 || f.Recent[0].GearID != gear.ID {
				t.Fatal("expected one contract prize")
			}
			chosen := offer.Choices[0]
			if !strings.Contains(chosen.Summary, gear.Rarity) {
				t.Fatal("missing rarity", chosen)
			}
			checkTurnInGear(t, f, &errandDetails{rewardArt: chosen.rewardArt, Item: gear.Rarity + " " + chosen.Name, Icon: chosen.Icon, Bonus: chosen.Summary + " " + chosen.Comparison}, d.ID, gear)
			if gear.Level != offer.Level || gear.TemplateID != prize.ID || gear.Rarity != f.economy.Rarities[min(quality, len(f.economy.Rarities)-1)] {
				t.Fatalf("unexpected reward %s level %d %s", gear.TemplateID, gear.Level, gear.Rarity)
			}
		})
	}
}

func benchedContractPreview(t *testing.T) (*fieldSession, *errandDetails) {
	t.Helper()
	f := contractParty(t, "brin")
	d := f.contract("brin")
	f.Equipment[0].Equipped = false
	f.commerce("equip:" + f.Equipment[0].ID)
	if g := f.Equipment[0]; !g.Equipped || g.OwnerID != d.ID || g.TemplateID != d.Relic {
		t.Fatal("Brin must wear the existing relic", g)
	}
	_, quality := f.contractPrize(1, false)
	active := &errandDetails{Level: contractLevel(1)}
	f.previewTurnIn(active, f.heroPrize(d.ID, d.Relic), d.ID, quality)
	f.swap("alden")
	if g := f.Equipment[0]; g.Equipped || g.OwnerID != d.ID {
		t.Fatal("Brin must retain the relic on the bench", g)
	}
	f.contractAction(d.ID)
	if f.Contract == nil {
		t.Fatal("could not start contract without Brin")
	}
	f.Contract.Index = len(d.Stages) - 1
	f.nextContractStage()
	site := f.contractGoal()
	f.warp(site.point)
	return f, active
}

func TestBenchedContractPreview(t *testing.T) {
	f, active := benchedContractPreview(t)
	path := filepath.Join(t.TempDir(), "benched.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g := f.Equipment[0]; g.Equipped || g.OwnerID != "brin" {
		t.Fatal("loading must preserve the inactive relic", g)
	}
	card := pulse(f, fieldCommand{Action: "use:" + f.contractGoal().ID}).Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 || !strings.HasSuffix(active.Item, card.Errand.Choices[0].Name) {
		t.Fatal("missing matching relic offer", card)
	}
	if !strings.Contains(active.Bonus, card.Errand.Choices[0].Comparison) {
		t.Fatalf("same relic compared against active %q and benched %q", active.Bonus, card.Errand.Choices[0].Comparison)
	}
}
