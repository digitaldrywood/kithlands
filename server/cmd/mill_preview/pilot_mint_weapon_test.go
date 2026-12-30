package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEarnedMintWeapons(t *testing.T) {
	root := os.Getenv("KITHLANDS_MINT_ORDER")
	if root == "" {
		t.Skip("requires fresh Mint trial arrivals at the mill")
	}
	dir := trialBandDir(t)
	for side, team := range []string{"solo", "trio"} {
		for _, islands := range []bool{true, false} {
			road, reward, end := "orchard", "coal_draft", "coal_roof"
			if islands {
				road, reward, end = "islands", "shoal_tiller", "shoal_light"
			}
			name := team + "-" + road
			t.Run(name, func(t *testing.T) {
				path := restSaveCopy(t, filepath.Join(root, team+"183.json"))
				f, err := trialGame20(t).newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				if f.TrialReserveID != "" || f.TalentPlan == nil || f.TalentPlan.OpenThrough != 20 || f.Progress.Size != 1+side*2 || f.activeLevel() != 15 || !f.mintOrderOpen() {
					t.Fatal("expected fresh Mint departure")
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, collectNearby: true, provisioned: side == 0 || islands}
				c.measureGearWear()
				p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true, skipBunks: true}
				if side == 1 {
					p.roadOrders("auto")
					p.fittings = &trialFittings{compare: true, wearers: roadWearers(islands)}
				}
				order := &f.secondToll.mint.Order
				guide := mintGuideEntry(t, p.v, "coal_wind")
				if !strings.Contains(guide.Description, f.secondToll.mint.TemperGuide.Name) || p.v.Guidance == temperRoute {
					t.Fatalf("road notice %q action %s", guide.Description, guide.Action)
				}
				start, startGold := f.Elapsed, f.Gold
				build := os.Getenv("KITHLANDS_MINT_BUILD")
				if build != "" {
					path, ok := map[string]int{"first": 0, "second": 1, "third": 2, "hybrid": 3}[build]
					if !ok {
						t.Fatal("unknown Mint build", build)
					}
					if !f.canSwap() {
						c.input(fieldCommand{Go: true, point: f.place("camp").point})
						for range 80 {
							if len(f.path) == 0 {
								break
							}
							c.tick("")
						}
					}
					for _, id := range f.Lineup[:f.Progress.Size] {
						view := f.talentFrame(id)
						if view.Available != f.heroLevel(id)-9 {
							t.Fatal("wrong training allowance", id, view.Available)
						}
						earnedTalentBuild(c, id, path)
					}
					p.visit("market")
					m := p.v.Mount
					if m == nil || m.BuyBlocked != "" {
						t.Fatal("missing stable", m)
					}
					atStable := f.Gold
					p.turn("mount:buy:" + m.Hero)
					if !p.v.Mount.Owned || f.Gold != atStable-m.Cost {
						t.Fatal("wrong stable charge")
					}
					p.rideRoad = true
				}
				p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
				pierChoice(c, mintLift, ":descend")
				p.visit(mintReturn)
				card := p.v.Council
				if card == nil {
					t.Fatal("missing cage dialogue")
				}
				track := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":track-order") })
				if track < 0 || !strings.Contains(card.Replies[track].Label, fmt.Sprintf("%dg", order.Price)) || card.Replies[track].Preview == "" {
					t.Fatal("missing cage comparison", card)
				}
				p.saveMintGuide(name + "-offer")
				t.Logf("Cage %s · %s", card.Replies[track].Label, card.Replies[track].Preview)
				at, gold, iron := f.anchor(), f.Gold, f.count(order.Item)
				replyPier(c, mintReturn, ":track-order")
				if p.v.Pinned != temperRoute || p.v.Guidance != temperRoute || f.anchor() != at || f.Gold != gold || f.count(order.Item) != iron {
					p.fail("tracking moved or charged")
				}
				mintGuide(p, temperRoute, order.Site, true)
				p.visit(order.Site)
				card = p.v.Council
				if card == nil || len(card.Replies) != 3 {
					t.Fatal("missing weapon", card)
				}
				uid := f.mintWeapon(order.affixes[side]).ID
				p.saveMintGuide(name + "-pan")
				t.Logf("Pan %s · %s", card.Question, card.Replies[side].Preview)
				c.turn("reply:" + card.Replies[side].ID)
				if f.Pinned == temperRoute || f.Gold != gold-order.Price || f.count(order.Item) != iron-1 || f.rewardLoadout(f.hero("alden")).worn[order.Slot].ID == uid {
					p.fail("charged wrong amount or forced purchase into hand")
				}
				p.saveMintGuide(name + "-bag")
				c.turn("equip:" + uid)
				if f.rewardLoadout(f.hero("alden")).worn[order.Slot].ID != uid {
					p.fail("could not equip")
				}
				pierChoice(c, mintReturn, ":ascend")
				if islands {
					pilotShoals(p, dir, side)
					pilotLightship(p, dir, side)
				} else {
					orchardPassage(p, dir, side, bandReserve{}, true)
				}
				if p.f != f || p.v.Level != 20 || !f.done(end) || p.wipes != 0 || p.v.Combat {
					p.fail("incomplete journey")
				}
				paid := f.PaidQuests[reward]
				first, last := p.wear.items[uid], p.wear.items[paid.GearID]
				if first == nil || first.worn <= 0 || last == nil || first.source != "commission" {
					t.Fatal("missing weapon tracking", first, last)
				}
				t.Logf("%s total %.1fs mint %.1fs %s to %s worn %.1fs combat %.1fs low %d%% downs %d gold %d to %d", name, f.Elapsed-start, first.worn, reward, paid.GearHeroID, last.worn, float64(c.combat)/10, c.low, c.downs, startGold, f.Gold)
				p.saveMintGuide(name + "-home")
				if build != "" {
					if p.mountedMetres == 0 || p.v.Level != 20 {
						t.Fatal("incomplete mounted build")
					}
					for _, id := range f.Lineup[:f.Progress.Size] {
						v := f.talentFrame(id)
						if v.Spent != 6 || v.Spent+v.Available != f.heroLevel(id)-9 {
							t.Fatal("lost trained points", id, v.Spent, v.Available)
						}
					}
					t.Logf("Trained %s %s riding %.1fm calls %d", name, build, p.mountedMetres, p.mountCalls)
					p.continuous = false
					p.checkpoint("Trained " + name)
				}
			})
		}
	}
}

func TestMintUpgradeDirections(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	d := &f.secondToll.mint.Order
	f.warpInFormation(f.place(mintReturn).point)
	f.detourHost = mintReturn
	if len(f.tollCard().Replies) != 1 {
		t.Fatal("premature weapon offer")
	}
	f.questItem("done:salt_wages", 1)
	f.setCount(d.Item, 1)
	f.Gold = d.Price
	card := f.tollCard()
	if len(card.Replies) != 3 || !strings.HasSuffix(card.Replies[2].ID, ":track-order") {
		t.Fatal("missing pan directions", card)
	}
	pin := "reply:" + card.Replies[2].ID
	at := f.anchor()
	f.reply(pin)
	if f.Pinned != temperRoute || f.anchor() != at || f.count(d.Item) != 1 || f.Gold != d.Price {
		t.Fatal("tracking spent goods or moved")
	}
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	f.reply("reply:" + f.tollCard().Replies[0].ID)
	f.commerce("equip:" + mintWeaponID)
	if f.Pinned != "" {
		t.Fatal("still pinned")
	}
	f.warpInFormation(at)
	f.detourHost = mintReturn
	f.reply(pin)
	if f.Pinned != "" || len(f.tollCard().Replies) != 2 {
		t.Fatal("offered twice")
	}
	for _, q := range []questDef{f.secondToll.shoals.Jobs[13].Quest, f.secondToll.coal.Sounding.Jobs[2].Quest} {
		choices := f.keepsakeChoices(q)
		if len(choices) != 2 {
			t.Fatal("missing choice", q.ID)
		}
		for _, piece := range choices {
			if !strings.Contains(piece.Summary, fmt.Sprintf("Lv %d → %d", d.Level, q.Level)) || piece.Comparison == "" {
				t.Fatal("unclear replacement", q.ID, piece)
			}
		}
	}
}
