package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStarterRewardsSurviveBulkDisposal(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("market").point)
	for _, d := range f.storyDefs {
		f.Equipment = nil
		f.chronicleReward(d)
		for _, prize := range d.Detour.Rewards {
			f.storeGear(f.errandGear(d, f.hero(d.ID), prize))
		}
		for _, gift := range f.Equipment {
			if gift.ID == "" || gift.Heirloom != d.ID && gift.ID != errandGearID(d.ID) {
				t.Fatal("missing reward identity", d.ID, gift.ID)
			}
			better := gift
			better.ID, better.Heirloom = "gear-upgrade", ""
			better.Mana++
			extra := better
			extra.ID = "gear-extra"
			f.Equipment = []fieldItem{better, gift, extra}
			review := f.frame(false)
			if !better.covers(gift) || !slices.Equal(review.Surplus, []string{extra.ID}) {
				t.Fatal(d.ID, gift.ID, review.Surplus)
			}
			for _, action := range []string{"surplus:", "reclaim:"} {
				f.commerce(action + gift.ID + "," + extra.ID)
				if len(f.Equipment) != 3 {
					t.Fatal("stale disposal removed a starter reward", d.ID, action)
				}
			}
			offer := f.gearOffer(gift, "market")
			info := f.describeGear(gift, &review, nil, gearBills{})
			if offer == nil || !strings.Contains(offer.Detail, "one-time") || !strings.Contains(info.SalvageHint, "one-time") {
				t.Fatal("missing individual warning", d.ID, gift.ID)
			}
		}
	}
}

func TestWatchRewardSurvivesBulkDisposal(t *testing.T) {
	f := fresh(t)
	f.questItem("done:letter", 1)
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:watch") {
		t.Fatal("missing watch offer")
	}
	f.questKill(f.foe("mill_bat"))
	f.questKill(f.foe("stalker"))
	if !f.questAction("quest:watch") || len(f.Equipment) == 0 {
		t.Fatal("missing watch reward")
	}
	f.Recent = nil
	f = reloadOrders(t, f)
	gift := f.Equipment[len(f.Equipment)-1]
	if gift.ID == "" || f.PaidQuests["watch"].GearID != gift.ID || gift.Slot != "hands" {
		t.Fatal("lost watch gloves receipt", gift.ID)
	}
	better, extra := gift, gift
	better.ID, extra.ID = "gear-upgrade", "gear-extra"
	better.Mana++
	f.warp(f.place("market").point)
	for _, action := range []string{"surplus:", "reclaim:"} {
		f.Equipment = []fieldItem{better, gift, extra}
		review := f.frame(false)
		if !better.covers(gift) || !slices.Equal(review.Surplus, []string{extra.ID}) {
			t.Fatal("expected only the ordinary gloves in bulk review", review.Surplus)
		}
		offer := f.gearOffer(gift, "market")
		info := f.describeGear(gift, &review, nil, gearBills{})
		if offer == nil || !strings.Contains(offer.Detail, "one-time") || !strings.Contains(info.SalvageHint, "one-time") {
			t.Fatal("missing individual disposal warning", gift.ID)
		}
		f.commerce(action + gift.ID + "," + extra.ID)
		if len(f.Equipment) != 3 {
			t.Fatal("stale review removed the watch reward", action)
		}
		f.commerce(action + extra.ID)
		if len(f.Equipment) != 2 || f.Equipment[1] != gift {
			t.Fatal("expected to keep the watch reward", action)
		}
	}
}

func TestHeirloomReceiptMigration(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	f.economy.StarterRewards.Heirloom = "rare"
	heirloom := f.chronicleReward(d)
	f.Equipment[0].Heirloom = ""
	ordinary := f.Equipment[0]
	ordinary.ID = "gear-ordinary"
	f.Equipment = append(f.Equipment, ordinary)
	paid := f.receipt(d.Name, 12, 10, heirloom.Name, "")
	paid.GearHeroID, paid.GearID = d.ID, heirloom.ID
	f = reloadOrders(t, f)
	f.Recent = nil
	f = reloadOrders(t, f)
	if f.Equipment[0].Rarity != "rare" || f.Equipment[0].Heirloom != d.ID || f.Equipment[1].Heirloom != "" || len(f.surplus()) != 0 {
		t.Fatal("lost provenance or tagged ordinary copy", f.Equipment)
	}
}

func TestCompanionKeepsakesSurviveBulkDisposal(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("market").point)
	finales := 0
	for _, q := range f.memories {
		if q.Keepsake == nil {
			continue
		}
		finales++
		for index, affix := range q.Keepsake.Affixes {
			t.Run(q.ID+"/"+affix, func(t *testing.T) {
				gift := f.keepsakeGear(q, affix)
				base, ok := f.equipmentTemplate(gift)
				if !ok {
					t.Fatal("missing charm template")
				}
				var ordinary fieldItem
				for _, mod := range f.economy.Affixes {
					if mod.Name == affix {
						ordinary = f.buildGear(base, "gear-ordinary", q.Quality, q.Level, mod, false)
					}
				}
				if !ordinary.covers(gift) {
					t.Fatal("expected an equivalent ordinary charm")
				}
				duplicate := ordinary
				duplicate.ID = "gear-duplicate"
				f.Equipment = []fieldItem{ordinary, gift, duplicate}
				review := f.frame(false)
				if !slices.Equal(review.Surplus, []string{duplicate.ID}) {
					t.Fatal("bulk review should list only the ordinary duplicate", review.Surplus)
				}
				action := []string{"surplus:", "reclaim:"}[index]
				f.commerce(action + gift.ID + "," + duplicate.ID)
				if len(f.Equipment) != 3 {
					t.Fatal("accepted a stale review")
				}
				f.commerce(action + duplicate.ID)
				if len(f.Equipment) != 2 || f.Equipment[1] != gift {
					t.Fatal("lost companion reward")
				}
				offer := f.gearOffer(gift, "market")
				if offer == nil || !strings.Contains(offer.Detail, "one-time") {
					t.Fatal("individual sale warning missing", offer)
				}
				info := f.describeGear(gift, &review, nil, gearBills{})
				if info.SalvageBlocked != "" || !strings.Contains(info.SalvageHint, "one-time") {
					t.Fatal("individual salvage warning missing", info.SalvageHint)
				}
			})
		}
	}
	if finales != len(f.heroes) {
		t.Fatal("expected a keepsake for every companion", finales)
	}
}

func TestFieldSurplus(t *testing.T) {
	f := fresh(t)
	f.Progress.XP = f.rules.Levels[9]
	f.Seed = 55
	f.Gold = 200
	for range 60 {
		f.rollGear("stonecut", 1)
	}
	f.Equipment[0].Equipped = true
	f.Equipment[1].Power = 200
	f.Equipment[2].Rarity = "artifact"
	if len(f.frame(false).Surplus) != 0 {
		t.Fatal("remote sale preview")
	}
	path := filepath.Join(t.TempDir(), "late.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	g.warp(g.place("market").point)
	ids := g.frame(false).Surplus
	if len(ids) != 10 {
		t.Fatal("expected one batch", ids)
	}
	for _, m := range g.Equipment[:3] {
		if slices.Contains(ids, m.ID) {
			t.Fatal("protected gear", m.ID)
		}
	}
	g.commerce("surplus:" + strings.Join(ids[:5], ","))
	if g.Gold != 200 || len(g.Equipment) != 60 {
		t.Fatal("partial approval")
	}
	total := 0
	for _, m := range g.Equipment {
		if slices.Contains(ids, m.ID) {
			total += m.Value
		}
	}
	g.commerce("surplus:" + strings.Join(ids, ","))
	g.commerce("surplus:" + strings.Join(ids, ","))
	if g.Gold != 200+total || len(g.Equipment) != 50 {
		t.Fatal("incorrect payment or stale replay")
	}
	g.warp(g.rules.Spawn)
	g.commerce("surplus:" + strings.Join(g.surplus(), ","))
	if len(g.Equipment) != 50 {
		t.Fatal("remote bulk sale")
	}
}

func TestMerchantBindings(t *testing.T) {
	f := fresh(t)
	f.Gold = 17
	for batch := 1; batch <= 6; batch++ {
		f.warp(f.place("shop_vara").point)
		for range 2 {
			f.commerce("buy:flax")
		}
		f.warp(f.place("bench_vara").point)
		var preview string
		for _, r := range f.frame(false).Recipes {
			if r.ID == "makeriverwrap" {
				preview = r.QualityRange
			}
		}
		f.commerce("make:makeriverwrap")
		if len(f.Equipment) != 1 || f.Equipment[0].TemplateID != "riverwrap" {
			t.Fatalf("batch %d, gold %d, %s", batch, f.Gold, f.Progress.Message)
		}
		item := f.Equipment[0]
		t.Logf("batch %d, gold %d, trade %d, preview %q, made %s", batch, f.Gold, f.tradeLevel("Weaving"), preview, item.Rarity)
		if item.Rarity != "uncommon" || preview != item.Rarity {
			t.Errorf("batch %d offered %q and made %s from shop supplies", batch, preview, item.Rarity)
		}
		f.warp(f.place("shop_vara").point)
		f.commerce("sell:" + item.ID)
	}
	if f.tradeLevel("Weaving") < 3 {
		t.Fatal("did not reach Master spinner")
	}
	for _, r := range f.economy.Recipes {
		if r.ID == "reedrobe" {
			if got := f.projectQuality(r); got != "rare or epic" {
				t.Fatal("gathered reeds should benefit from Master spinner", got)
			}
			return
		}
	}
	t.Fatal("missing Night mantle")
}

func TestFieldTradeLoop(t *testing.T) {
	for _, id := range []string{"oreblade", "brew"} {
		f := fresh(t)
		f.Progress.XP = f.rules.Levels[9]
		f.Gold = 100
		f.Progress.Potions = 0
		f.warp(f.place("market").point)
		for _, r := range f.economy.Recipes {
			if r.ID != id {
				continue
			}
			for m, n := range r.Needs {
				for range n {
					f.commerce("buy:" + m)
				}
			}
			for _, s := range f.world.Sites {
				if s.Kind == r.Station {
					f.warp(s.point)
					break
				}
			}
			f.commerce("make:" + id)
			if f.Trades[r.Profession] == 0 {
				t.Fatal("recipe blocked", id)
			}
			f.warp(f.place("market").point)
			for range f.Progress.Potions {
				f.commerce("sell:potion")
			}
			if len(f.Equipment) > 0 {
				f.commerce("sell:" + f.Equipment[0].ID)
			}
			if f.Gold >= 100 {
				t.Fatal("infinite buy/craft/sell loop", id, f.Gold)
			}
		}
	}
}

func TestFieldSurplusSalvage(t *testing.T) {
	f := fresh(t)
	f.Seed = 55
	for range 130 {
		f.rollGear("stonecut", 1)
	}
	f.warp(f.place("market").point)
	saved := f.Equipment[:9]
	saved[0].OwnerID = "rook"
	saved[1].PackID = "rook"
	saved[2].Locked = true
	saved[3].Upgrade = 2
	saved[4].Gem = "ember"
	saved[5].Enchant = "sap"
	saved[6].Equipped = true
	saved[7].Rarity = "legendary"
	saved[8].Rarity = "artifact"
	first := f.frame(false)
	if first.Reclaim == "" || len(first.Surplus) != 10 {
		t.Fatal("missing review", first.Surplus)
	}
	for _, g := range saved {
		if slices.Contains(first.Surplus, g.ID) {
			t.Fatal("protected gear in list", g.ID)
		}
	}
	cmd := "reclaim:" + strings.Join(first.Surplus, ",")
	gold := f.Gold
	mat := f.economy.Artifice.Salvage
	start := f.count(mat)
	f.warp(f.rules.Spawn)
	f.commerce(cmd)
	f.warp(f.place("market").point)
	f.Foes[0].Chasing = true
	f.commerce(cmd)
	f.Foes = nil
	f.commerce("reclaim:" + strings.Join(first.Surplus[:5], ","))
	for i := range f.Equipment {
		if f.Equipment[i].ID == first.Surplus[1] {
			f.Equipment[i].Locked = true
		}
	}
	f.commerce(cmd)
	if len(f.Equipment) != 130 || f.Gold != gold || f.count(mat) != start {
		t.Fatal("invalid or stale reclaim")
	}
	v := f.frame(false)
	total := 0
	for _, g := range f.Equipment {
		if slices.Contains(v.Surplus, g.ID) {
			if g.Locked {
				t.Fatal("lock bypassed")
			}
			n, _ := f.salvage(g, false)
			total += n
		}
	}
	f.events = nil
	cmd = "reclaim:" + strings.Join(v.Surplus, ",")
	f.commerce(cmd)
	f.commerce(cmd)
	if len(f.Equipment) != 130-len(v.Surplus) || f.Gold != gold || f.count(mat) != start+total || len(f.events) != 1 || f.events[0].Kind != "craft" {
		t.Fatal("reclaim not exact", f.count(mat), v.Reclaim, len(f.Equipment))
	}
}
