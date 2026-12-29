package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMintOrder(t *testing.T) {
	f := mintPilot(t, true).f
	d := &f.secondToll.mint.Order
	f.Gold = d.Price
	f.setCount(d.Item, 1)
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	if f.tollCard() != nil {
		t.Fatal("offered before wages")
	}
	f.questItem("done:salt_wages", 1)
	card := f.tollCard()
	if card == nil || len(card.Replies) != 3 {
		t.Fatal("missing offers", card)
	}
	ticket := "reply:" + card.Replies[1].ID
	f.reply("reply:" + card.Replies[2].ID)
	if f.Gold != d.Price || f.count(d.Item) != 1 || !f.mintOrderOpen() {
		t.Fatal("charged for leaving")
	}
	f.detourHost = d.Site
	f.memories = append(f.memories, questDef{ID: "test_ore", Item: d.Item, Goal: 1})
	f.questItem("accepted:test_ore", 1)
	f.reply(ticket)
	if f.count(d.Item) != 1 || f.Gold != d.Price || len(f.tollCard().Replies) != 1 {
		t.Fatal("spent promised iron")
	}
	f.questItem("done:test_ore", 1)
	f.Gold--
	f.reply(ticket)
	if f.count(d.Item) != 1 || f.Gold != d.Price-1 || len(f.tollCard().Replies) != 1 {
		t.Fatal("accepted stale price")
	}
	f.Gold++
	f.reply(ticket)
	f.detourHost = d.Site
	f.reply(ticket)
	if f.Gold != 0 || f.count(d.Item) != 0 || f.mintOrderOpen() {
		t.Fatal("bad receipt")
	}
	g := f.Equipment[len(f.Equipment)-1]
	if g.OwnerID != "" || g.Equipped || g.Affix != d.Finishes[1] {
		t.Fatal("auto equip or wrong finish")
	}
	f.commerce("equip:" + g.ID)
	f = reloadOrders(t, f)
	if f.mintOrderOpen() || f.rewardLoadout(f.hero("alden")).worn[d.Slot].ID != g.ID {
		t.Fatal("lost weapon or stock state")
	}
}

func TestMintOrderCareers(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.mint.Order
	f.questItem("done:salt_wages", 1)
	f.Gold = d.Price
	f.setCount(d.Item, 1)
	f.warp(f.place(d.Site).point)
	f.detourHost = d.Site
	if len(f.tollCard().Replies) != 1 {
		t.Fatal("underlevel purchase")
	}
	f.awardXP(f.rules.Levels[d.Level-1] - f.Progress.XP)
	f.ClassChoices = map[string]string{}
	count := 0
	for _, h := range f.heroes {
		for _, path := range h.Paths {
			f.Lineup[0] = h.ID
			f.ClassChoices[h.ID] = path
			f.Masteries[h.ID] = f.Masteries["alden"]
			card := f.tollCard()
			if card == nil || len(card.Replies) != 3 || card.Replies[0].Preview == "" || card.Replies[0].Preview == card.Replies[1].Preview {
				t.Fatal("no class comparison", h.ID, path, card)
			}
			for i, a := range d.affixes {
				g := f.mintWeapon(a)
				if g.TemplateID == "" || f.requirement(g) != "" || f.wearer(g) != h.ID || g.Level != d.Level || !strings.Contains(card.Replies[i].ID, ":"+path+":") {
					t.Fatal("wrong weapon", h.ID, path, g)
				}
				f.Equipment = []fieldItem{g}
				f.commerce("equip:" + g.ID)
				if f.rewardLoadout(f.hero(h.ID)).worn[d.Slot].ID != g.ID {
					t.Fatal("cannot wear", h.ID, path, a.Name)
				}
				f.Equipment = nil
			}
			count++
		}
	}
	t.Logf("Compared %d careers with both finishes", count)
	if count < 38 {
		t.Fatal("missing careers", count)
	}
	g := f.mintWeapon(d.affixes[0])
	g.ID, g.OwnerID, g.Equipped = "gear-old", f.Lineup[0], true
	g.Power += 3
	f.storeGear(g)
	card := f.tollCard()
	if !strings.Contains(card.Question, "Wearing") || !strings.Contains(card.Replies[0].Label, "No upgrade") || !strings.Contains(card.Replies[0].Preview, "-") {
		t.Fatal("misleading better weapon comparison", card)
	}
}

func TestEarnedMintOrder(t *testing.T) {
	root := os.Getenv("KITHLANDS_MINT_ORDER")
	if root == "" {
		t.Skip("fresh level 15 trial solo183 and trio183 saves after Back pay")
	}
	dir := trialBandDir(t)
	for side, mode := range []string{"solo", "trio"} {
		routes := []string{"buy", "keep"}
		if side == 1 {
			routes = append(routes, "fit")
		}
		for _, route := range routes {
			t.Run(mode+"-"+route, func(t *testing.T) {
				purchase := route != "keep"
				path := restSaveCopy(t, filepath.Join(root, mode+"183.json"))
				f, err := trialGame20(t).newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				if f.TrialReserveID != "" || f.TalentPlan == nil || f.TalentPlan.OpenThrough != 20 || f.Progress.Size != 1+side*2 || f.activeLevel() != 15 || !f.mintOrderOpen() {
					t.Fatal("expected fresh trial after Back pay")
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, collectNearby: true, provisioned: true}
				c.measureGearWear()
				p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true}
				d := &f.secondToll.mint.Order
				start := f.Elapsed
				p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
				pierChoice(c, mintLift, ":descend")
				p.visit(mintReturn)
				if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, f.place(d.Site).Name) {
					c.fail("missing pan directions")
				}
				if purchase {
					p.saveMintGuide(mode + "-" + route + "-cage")
				}

				p.visit(d.Site)
				card := p.v.Council
				if card == nil || len(card.Replies) != 3 {
					t.Fatal("missing order", card)
				}
				t.Log("Order", card.Question, card.Clue, card.Replies)
				gold, iron := f.Gold, f.count(d.Item)
				uid := f.mintWeapon(d.affixes[side]).ID
				if purchase {
					p.saveMintGuide(mode + "-" + route + "-order")
					c.turn("reply:" + card.Replies[side].ID)
					c.turn("equip:" + uid)
					gold -= d.Price
					iron--
				} else {
					replyPier(c, d.Site, ":leave")
				}
				if f.Gold != gold || f.count(d.Item) != iron || (f.rewardLoadout(f.hero("alden")).worn[d.Slot].ID == uid) != purchase {
					c.fail("wrong receipt")
				}
				pierChoice(c, mintReturn, ":ascend")
				if side == 0 {
					pilotShoals(p, dir, side)
					pilotLightship(p, dir, side)
				} else {
					if route == "fit" {
						p.fittings = &trialFittings{compare: true, wearers: map[string]string{"coal_draft": "mira"}}
					}
					orchardPassage(p, dir, side, bandReserve{}, true)
				}
				if p.f != f || p.v.Level != 20 || p.wipes != 0 {
					c.fail("unfinished road")
				}
				kit := f.rewardLoadout(f.hero("alden"))
				power, armor, mana, haste, ward := f.heroBonuses("alden", kit)
				t.Logf("Ending kit %s raw %+v with effects power %d armor %d mana %d haste %d ward %d speed %.3f tempo %.3f heavy reduction %.3f", kit.worn["main_hand"].Name, kit.raw, power, armor, mana, haste, ward, f.attackSpeed(0, haste, false), f.talent(0, "tempo"), f.talent(0, "heavy"))
				worn := 0.0
				if purchase {
					w := p.wear.items[uid]
					if w == nil || w.worn <= 0 || w.source != "commission" || p.wear.gear < d.Price {
						t.Fatal("unmeasured purchase", w)
					}
					worn = w.worn
					reward := []string{"shoal_tiller", "coal_draft"}[side]
					paid := f.PaidQuests[reward]
					p.verifyMintReward(reward, paid.GearID, uid, route == "fit")
				}
				t.Logf("Order road %s buy=%t worn %.1fs total %.1fs combat %.1fs low %d%% gold %d meals %d water %d dressings %d", mode, purchase, worn, f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.low, f.Gold, p.budget.food, p.budget.water, p.budget.aid)
				p.continuous = false
				p.checkpoint("Mint weapon ledger")
				if p.f.mintOrderOpen() == purchase {
					t.Fatal("bad ledger after reload")
				}
			})
		}
	}
}

func TestMintWeaponLegacy(t *testing.T) {
	dir := trialBandDir(t)
	g := trialGame20(t)
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave"})
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	for _, level := range []int{18, 19, 20} {
		for _, haste := range []bool{false, true} {
			base := f.classPiece(f.hero("alden"), "main_hand")
			item := f.buildGear(base, fmt.Sprintf("gear-%d", len(f.Equipment)+1), 2, level, f.economy.Affixes[0], haste)
			if item.Haste+item.Ward != 2 || !f.validAttributes(item, base) {
				t.Fatal("missing enhanced stat", item)
			}
			item.Haste /= 2
			item.Ward /= 2
			f.storeGear(item)
			for _, mutate := range []func(*fieldItem){
				func(i *fieldItem) { i.Might++ },
				func(i *fieldItem) { i.Minimum-- },
				func(i *fieldItem) { i.Ward, i.Haste = 1, 1 },
				func(i *fieldItem) { i.Ward, i.Haste = 0, 0 },
				func(i *fieldItem) { i.Haste = 3 },
			} {
				bad := item
				mutate(&bad)
				if err := f.restoreItems([]fieldItem{bad}); err == nil {
					t.Fatal("accepted invalid legacy weapon", bad)
				}
			}
		}
	}
	path := filepath.Join(t.TempDir(), "original.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	restored, err := g.newField(dir, path)
	if err != nil || len(restored.Equipment) != len(f.Equipment) {
		t.Fatal("lost original items", err)
	}
	for i, item := range restored.Equipment {
		if item.itemAttributes != f.Equipment[i].itemAttributes {
			t.Fatal("changed old weapon", item)
		}
	}
}

func (p *pilgrimage) verifyMintReward(reward, gear, uid string, companion bool) {
	p.t.Helper()
	f := p.f
	wearer := "alden"
	if companion {
		wearer = "mira"
	}
	w := p.wear.items[gear]
	if w == nil || companion && w.worn <= 0 {
		p.t.Fatal("missing fitted reward", reward, wearer)
	}
	var prize fieldItem
	kit := gearLoadout{worn: map[string]fieldItem{}}
	for _, item := range f.Equipment {
		if item.ID == gear {
			prize = item
			continue
		}
		if item.OwnerID == wearer && item.Slot != "main_hand" || !companion && item.ID == uid {
			kit.add(item)
			kit.worn[item.Slot] = item
		}
	}
	if prize.Haste+prize.Ward != 2 || f.wearer(prize) != wearer {
		p.t.Fatal("missing secondary or wrong recipient", prize)
	}
	delta := f.comparison(prize, &kit)
	if delta.Haste <= 0 && delta.Ward <= 0 {
		p.t.Fatal("missing upgrade", reward, delta)
	}
	p.t.Logf("%s Lv%d %s haste=%d ward=%d worn=%.1fs vs prior %s", reward, prize.Level, wearer, prize.Haste, prize.Ward, w.worn, rewardComparison(delta))
}
