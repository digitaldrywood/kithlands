package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontierClaimReplacement(t *testing.T) {
	f := tideParty(t)
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.Seed = 152605916633885
	f.Rescue.Active, f.Rescue.Reckoning = true, true
	f.Rescue.Index = len(f.rescue.Stages) - 1
	f.Rescue.Ready = true
	f.Rescue.Clears = len(f.rescue.Return.Tiers) - 1
	f.deployFrontier()
	f.warp(f.place(f.frontierStage().ID).point)
	prize := f.rescue.Return.Rewards[0]
	for _, prior := range f.rescue.Return.Rewards[:2] {
		old := f.tideRing(prior)
		f.Serial++
		f.storeGear(old)
		pulse(f, fieldCommand{Action: "equip:" + old.ID})
	}
	id := f.wearer(f.tideRing(prize))
	leader := healer
	pulse(f, fieldCommand{Leader: &leader})
	f.openLanding()
	choice := f.landingCard().Errand.Choices[1]
	if f.Leader != healer || !strings.Contains(choice.Summary, f.hero(id).Name) || choice.ID != prize.Base || !strings.Contains(choice.Comparison, "+1 power") || !strings.Contains(choice.Comparison, "-1 armor") || !strings.Contains(choice.Comparison, "+1 haste") || !strings.Contains(choice.Comparison, "-1 ward") {
		t.Fatal("replacement loss hidden", choice)
	}
	f.Progress.XP = f.rules.Levels[7]
	locked := f.landingCard().Errand.Choices[1]
	if locked.Name != choice.Name || !strings.Contains(locked.Comparison, "Requires level") {
		t.Fatal("level restriction hidden", locked)
	}
}

func TestFrontierClaim(t *testing.T) {
	plan := fresh(t).rescue
	for tier, name := range append([]string{plan.Name}, plan.Return.TierNames...) {
		t.Run(name, func(t *testing.T) {
			f := tideParty(t)
			r := &f.Rescue
			r.Active = true
			gold, xp, gear := plan.Gold, plan.XP, 0
			if tier == 0 {
				r.Index = plan.Boundary - 2
				if !f.take(plan.Reward.ID, 1) || !f.frontierStage().Keepsake {
					t.Fatal("missing compass crafting step")
				}
				f.advanceFrontier()
				if len(f.Recent) == 0 || f.Recent[0].Loot != plan.Reward.Name || !strings.Contains(f.Progress.Message, plan.Reward.Name) {
					t.Fatal("missing compass at crafting")
				}
			} else {
				r.Index = len(plan.Stages) - 1
				r.Reckoning = true
				r.Clears = tier - 1
				f.awardXP(max(0, f.rules.Levels[plan.Return.Tiers[tier-1].Level-1]-f.Progress.XP))
				gold, xp, gear = plan.Return.Gold, plan.Return.XP, 1
			}
			f.deployFrontier()
			index := r.Index
			final := f.place(f.frontierStage().ID)
			f.warp(final.point)
			beforeGold, beforeXP, beforeGear := f.Gold, f.Progress.XP, len(f.Equipment)
			serial := f.Serial
			var preview errandChoice
			unpaid := func() {
				t.Helper()
				if f.Serial != serial || f.Gold != beforeGold || f.Progress.XP != beforeXP || len(f.Equipment) != beforeGear || f.count(plan.Reward.ID) != 1 || f.Rescue.Clears != max(0, tier-1) || f.Rescue.Index != index {
					t.Fatal("premature or repeated reward", f.Progress.Message)
				}
			}
			claim := fieldCommand{Action: "reply:frontier:claim"}
			var prize tidePrize
			if tier > 0 {
				pick := 2 * (tier - 1)
				prize = plan.Return.Rewards[pick%len(plan.Return.Rewards)]
				claim.Action += ":" + prize.Base
			}
			pulse(f, claim)
			unpaid()
			use(t, f, final.ID)
			waitFor(t, f, func() bool { return f.Rescue.Ready })
			unpaid()
			if !f.Rescue.Active || f.anchor() != final.point {
				t.Fatal("left before turn-in")
			}
			checkCard := func() {
				t.Helper()
				card := f.frame(false).Council
				if card == nil || card.Errand == nil || card.Errand.Status != "ready" || card.Errand.Gold != gold || card.Errand.XP != xp {
					t.Fatalf("missing payout preview %+v", card)
				}
				if tier == 0 && (card.Errand.Bonus != "" || strings.Contains(f.frame(false).Frontier.Reward, plan.Reward.Name)) {
					t.Fatal("promised another compass")
				}
				if tier > 0 {
					if len(card.Errand.Choices) != len(plan.Return.Rewards) {
						t.Fatalf("incorrect ring options %+v", card.Errand.Choices)
					}
					for i, option := range card.Errand.Choices {
						if option.ID == prize.Base {
							if preview.ID != "" && preview != option {
								t.Fatal("ring changed after reopening", option, preview)
							}
							preview = option
						}
						if option.ID != plan.Return.Rewards[(tier-1+i)%len(plan.Return.Rewards)].Base {
							t.Fatal("incorrect ring order", option.ID)
						}
					}
				}
			}
			checkCard()
			if tier > 0 {
				pulse(f, fieldCommand{Action: "reply:frontier:claim"})
				pulse(f, fieldCommand{Action: "reply:frontier:claim:unknown"})
				unpaid()
			}
			path := filepath.Join(t.TempDir(), "pending.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if !f.Rescue.Active || !f.Rescue.Ready || !f.near(final) {
				t.Fatal("lost pending turn-in")
			}
			pulse(f, claim)
			unpaid()
			use(t, f, final.ID)
			checkCard()
			f.Members[f.Leader] = final.point.add(point{X: 4})
			pulse(f, claim)
			unpaid()
			pulse(f, fieldCommand{Action: "frontier:leave"})
			if f.Rescue.Active || !f.Rescue.Ready {
				t.Fatal("lost pending claim on leaving")
			}
			unpaid()
			action := "frontier:go"
			if tier > 0 {
				action = "frontier:reckoning"
			}
			pulse(f, fieldCommand{Action: action})
			if !f.Rescue.Active || !f.Rescue.Ready {
				t.Fatal("could not resume pending claim")
			}
			f.warp(final.point)
			use(t, f, final.ID)
			checkCard()
			unpaid()
			pulse(f, claim)
			pulse(f, claim)
			if f.Rescue.Active || f.Rescue.Ready || f.Rescue.Reckoning || f.Rescue.Clears != tier || f.Rescue.Index != plan.Boundary || f.anchor() != f.rules.Spawn || f.count(plan.Reward.ID) != 1 || f.Gold != beforeGold+gold || f.Progress.XP != beforeXP+xp || len(f.Equipment) != beforeGear+gear {
				t.Fatal("claim did not pay once and return to camp", f.Progress.Message)
			}
			if tier == 0 && (len(f.Recent) < 2 || f.Recent[0].Loot != "" || f.Recent[0].Gold != gold || f.Recent[0].XP != xp || f.Recent[1].Loot != plan.Reward.Name) {
				t.Fatal("wrong reward history after claim", f.Recent)
			}
			if tier > 0 {
				item := f.Equipment[beforeGear]
				legacy := item
				legacy.Icon = "gem"
				if item.Icon != prize.Icon || f.fitted(legacy).Icon != prize.Icon {
					t.Fatal("missing tide ring art", item.Icon)
				}
				id := f.wearer(item)
				hero := f.hero(id)
				if id == "" || f.Recent[0].GearHeroID != id || f.Recent[0].GearID != item.ID || !strings.Contains(preview.Summary, hero.Name) {
					t.Fatal("wrong recipient", preview, f.Recent[0])
				}
				p, a, m, h, w := f.heroBonuses(id, f.gearLoadout(id))
				pulse(f, fieldCommand{Action: "equip:" + item.ID})
				if f.Equipment[beforeGear].OwnerID != id {
					t.Fatal("could not equip prize", f.Progress.Message)
				}
				p2, a2, m2, h2, w2 := f.heroBonuses(id, f.gearLoadout(id))
				change := gearChange{Power: p2 - p, Armor: a2 - a, Mana: m2 - m, Haste: h2 - h, Ward: w2 - w}
				if f.Serial != serial+1 || item.Level != plan.Return.Tiers[tier-1].Level || item.Name != preview.Name || !strings.Contains(preview.Summary, item.Role) || item.Icon != preview.Icon || rewardComparison(&change) != preview.Comparison || item.TemplateID != prize.Base || !strings.HasPrefix(item.Name, prize.Name) {
					t.Fatalf("wrong tide prize %+v", item)
				}
			}
		})
	}
}
