package main

import (
	"fmt"
	"path/filepath"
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
			f.cast("retreat")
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
			if offer.Level != contractLevel(tier) || offer.XP != wantXP || offer.Gold != wantGold || !strings.Contains(offer.Item, prize.Name) || offer.Icon != prize.Icon {
				t.Fatalf("incorrect preview %+v for %s", offer, prize.Name)
			}
			leader := (f.Leader + 1) % f.Progress.Size
			pulse(f, fieldCommand{Leader: &leader})
			again := pulse(f, talk).Council
			if again == nil || again.Errand == nil || f.Leader != leader || again.Errand.Item != offer.Item || again.Errand.Bonus != offer.Bonus || f.Serial != serial {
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
			checkTurnInGear(t, f, offer, d.ID, gear)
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
	if card == nil || card.Errand == nil || card.Errand.Item != active.Item {
		t.Fatal("missing matching relic offer", card)
	}
	if card.Errand.Bonus != active.Bonus {
		t.Fatalf("same relic compared against active %q and benched %q", active.Bonus, card.Errand.Bonus)
	}
}
