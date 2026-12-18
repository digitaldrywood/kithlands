package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGuildLots(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	f.Gold = 18
	quote := func(sell bool) *guildLot {
		t.Helper()
		var v fieldFrame
		f.economyFrame(&v)
		items := v.Shop
		if sell {
			items = v.Inventory
		}
		for _, g := range items {
			if g.ID == "mint" {
				return g.Lot
			}
		}
		t.Fatal("mint missing")
		return nil
	}
	buy := quote(false)
	if buy == nil || buy.quantity != 3 || !strings.Contains(buy.Detail, "-15 gold") {
		t.Fatal("over budget", buy)
	}
	f.warp(f.place("rime_trade").point)
	f.commerce(buy.Command)
	f.warp(f.place("market").point)
	f.Gold = 10
	f.commerce(buy.Command)
	if f.Gold != 10 || f.count("mint") != 0 {
		t.Fatal("stale purchase")
	}
	f.Gold = 18
	f.commerce(buy.Command)
	f.commerce(buy.Command)
	if f.Gold != 3 || f.count("mint") != 3 || f.Marks["buy"] != 3 || quote(false) != nil || len(f.events) != 1 {
		t.Fatal("purchase replay")
	}
	sale := quote(true)
	if sale == nil || sale.quantity != 3 {
		t.Fatal("sale quote", sale)
	}
	f.commerce(sale.Command)
	f.commerce(sale.Command)
	if f.Gold != 9 || f.count("mint") != 0 || f.Marks["sell"] != 3 || len(f.events) != 2 {
		t.Fatal("sale replay")
	}
	f.warp(f.place("bench").point)
	f.give("mint", 9)
	f.give("flax", 9)
	recipe := func() *guildLot {
		t.Helper()
		var v fieldFrame
		f.economyFrame(&v)
		for _, r := range v.Recipes {
			if r.ID == "guild_flaxlinen" {
				return r.Lot
			}
		}
		t.Fatal("missing linen")
		return nil
	}
	lot := recipe()
	if lot == nil || lot.quantity != 5 {
		t.Fatal("unexpected lot", lot)
	}
	f.take("flax", 1)
	f.commerce(lot.Command)
	if f.count("flaxlinen") != 0 {
		t.Fatal("stale ingredient count")
	}
	cmd := recipe().Command
	f.warp(f.place("market").point)
	f.commerce(cmd)
	f.warp(f.place("bench").point)
	f.commerce(cmd)
	f.commerce(cmd)
	if f.count("flax") != 3 || f.count("mint") != 4 || f.count("flaxlinen") != 5 || recipe().quantity != 3 || f.Trades["Tailoring"] != 10 || f.Marks["craft:guild_flaxlinen"] != 5 || len(f.events) != 3 {
		t.Fatal("batch mismatch")
	}
}
func TestGuildPatrons(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.Gold = 30000
	f.Marks = map[string]int{"seals": 200}
	for _, y := range f.economy.Exchange.Works.Yards {
		f.warp(f.place(y.Merchant).point)
		f.give(y.Process.Output, 12)
		f.give(y.Process.Extra, 12)
		if f.patronCard(y, y.Patron.Slots[0], false).Ready {
			t.Fatal("missing mastery gate")
		}
		f.Marks[y.key()] = 7
		f.Marks[y.key()+":process"] = 3
		f.Marks[y.key()+":export"] = 3
		for lead := range f.Progress.Size {
			f.Leader = lead
			owner := f.Lineup[lead]
			f.warp(f.place(y.Merchant).point)
			for _, slot := range y.Patron.Slots {
				v := fieldFrame{}
				f.economyFrame(&v)
				i := slices.IndexFunc(v.Orders, func(o orderCard) bool { return o.PatronSlot == slot })
				if i < 0 || v.Orders[i].Lot == nil {
					t.Fatal("no commission", y.Name, slot)
				}
				wantPack := expectedDelivery(f, owner, slot)
				cmd := v.Orders[i].Lot.Command
				before := len(f.Equipment)
				gold, seals := f.Gold, f.Marks["seals"]
				if before == 0 {
					buyer := f.Lineup[f.Leader]
					f.commerce("bag:filter:" + buyer + ":manual")
					cash, marks := f.Gold, f.Marks["seals"]
					f.commerce(cmd)
					if len(f.Equipment) != 0 || f.Gold != cash || f.Marks["seals"] != marks {
						t.Fatal("accepted a stale pack destination")
					}
					f.commerce("bag:filter:" + buyer + ":any")
				}
				f.Leader = (lead + 1) % f.Progress.Size
				f.commerce(cmd)
				f.Leader = lead
				f.Gold = 0
				f.commerce(cmd)
				f.Gold = gold
				f.warp(f.place("camp").point)
				f.commerce(cmd)
				if len(f.Equipment) != before || f.Marks["seals"] != seals {
					t.Fatal("unauthorized order")
				}
				f.warp(f.place(y.Merchant).point)
				f.commerce(cmd)
				f.commerce(cmd)
				if len(f.Equipment) != before+1 || f.Gold != gold-y.Patron.Gold || f.Marks["seals"] != seals-y.Patron.Seals {
					t.Fatal("commission replay", slot)
				}
				got := f.Equipment[before]
				if got.Equipped || got.PackID != wantPack || got.Locked != (wantPack == "") || got.Slot != slot || got.Affix == "" || got.Rarity != "artifact" || f.proficiency(f.hero(owner), got) != "" {
					t.Fatal("unusable delivery", got)
				}
				f.commerce("sell:" + got.ID)
				f.commerce("salvage:" + got.ID)
				f.commerce("lot:sell:" + got.ID + ":any")
				if len(f.Equipment) != before+1 {
					t.Fatal("protected equipment lost")
				}
			}
		}
	}
	file := filepath.Join(t.TempDir(), "delivery.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil || !slices.Equal(g.Equipment, f.Equipment) {
		t.Fatal("lost commission", err)
	}
}

func TestCommissionOverflow(t *testing.T) {
	for _, mode := range []string{"duplicate", "full", "both full"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.Foes = nil
			f.RouteLoot = true
			y := f.economy.Exchange.Works.Yards[0]
			f.warp(f.place(y.Merchant).point)
			f.Gold = 30000
			f.Marks = map[string]int{"seals": 200, y.key(): 7, y.key() + ":process": 3, y.key() + ":export": 3}
			f.give(y.Process.Output, 12)
			f.give(y.Process.Extra, 12)
			owner := f.Lineup[f.Leader]
			slot := y.Patron.Slots[0]
			for _, s := range f.economy.GearSlots {
				if (mode == "duplicate") != (s.ID == slot) {
					continue
				}
				if f.bagFull(owner) {
					break
				}
				f.rollGear(f.classPiece(f.hero(owner), s.ID).ID, 1)
				f.Equipment[len(f.Equipment)-1].PackID = owner
			}
			if mode != "duplicate" && !f.bagFull(owner) {
				t.Fatal("fixture needs full pack")
			}
			if mode == "both full" {
				for !f.bagFull(companyBag) {
					f.rollGear(f.classPiece(f.hero(owner), slot).ID, 1)
					f.Equipment[len(f.Equipment)-1].PackID = ""
				}
			}
			card := f.patronCard(y, slot, false)
			if !card.Ready {
				t.Fatal(card.Progress)
			}
			if !strings.Contains(card.Lot.Detail, "company bag (locked)") {
				t.Fatal("incorrect delivery preview", card.Lot.Detail)
			}
			before := slices.Clone(f.Equipment)
			f.commerce(card.Lot.Command)
			if len(f.Equipment) != len(before)+1 || !slices.Equal(before, f.Equipment[:len(before)]) {
				t.Fatal("delivery displaced equipment")
			}
			got := f.Equipment[len(before)]
			if bagOwner(got) != companyBag || !got.Locked || !strings.Contains(f.Progress.Message, "company bag") {
				t.Fatalf("unprotected overflow %v: %s", got, f.Progress.Message)
			}
			file := filepath.Join(t.TempDir(), "overflow.json")
			if err := f.save(file); err != nil {
				t.Fatal(err)
			}
			next, err := testGame(t).newField(fieldShared, file)
			if err != nil || !slices.Equal(next.Equipment, f.Equipment) {
				t.Fatal("lost overflow", err)
			}
		})
	}
}

func TestGuildPausedOrder(t *testing.T) {
	f, local, personal := overlappingOrders(t, "brew", "bond_fenn_2")
	r, _ := f.questRecipe(local)
	for id, n := range r.Needs {
		f.setCount(id, n*4)
	}
	f.unlock("mira")
	f.warp(f.rules.Spawn)
	f.swap("mira")
	f = reloadOrders(t, f)
	f.warp(f.place(local.To).point)
	lot := f.recipeLot(r, local.To)
	if lot == nil || lot.quantity != 2 || !strings.Contains(lot.Detail, local.Name) || strings.Contains(lot.Detail, personal.Name) {
		t.Fatal("incorrect allocation with Fenn away", lot)
	}
	f.commerce(lot.Command)
	if f.progress(local) != 1 || f.progress(personal) != 0 {
		t.Fatal("incorrect order credit")
	}
	review := f.batchReview(r, local.To, f.ingredientClaims(), false)
	if review == nil || !strings.Contains(review.Detail, personal.Name) {
		t.Fatal("missing paused order review", review)
	}
	f.commerce("make:" + r.ID)
	for item, n := range r.Needs {
		if f.count(item) != n*2 {
			t.Fatal("single batch consumed paused supplies", item)
		}
	}
	f.warp(f.rules.Spawn)
	f.swap("fenn")
	f.warp(f.place(local.To).point)
	f.commerce(review.Command)
	if f.progress(personal) != 0 {
		t.Fatal("old personal quote filled a resumed order")
	}
	lot = f.recipeLot(r, local.To)
	if lot == nil || lot.quantity != 2 || !strings.Contains(lot.Detail, personal.Name) {
		t.Fatal("missing resumed order", lot)
	}
	f.commerce(lot.Command)
	if f.progress(personal) != 2 {
		t.Fatal("resumed order lost credit")
	}
}

func TestGuildQuestMaterials(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.give("flax", 5)
	f.give("mint", 5)
	f.warp(f.place("bench").point)
	linen := func() fieldRecipe {
		t.Helper()
		var v fieldFrame
		f.economyFrame(&v)
		for _, r := range v.Recipes {
			if r.ID == "guild_flaxlinen" {
				return r
			}
		}
		t.Fatal("missing linen recipe")
		return fieldRecipe{}
	}
	stale := linen().Lot
	if stale == nil || stale.quantity != 5 {
		t.Fatal("expected five batches before accepting the patch", stale)
	}
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:cloth") {
		t.Fatal("missing patch offer")
	}
	f.warp(f.place("bench").point)
	f.commerce(stale.Command)
	if f.count("flax") != 5 || f.count("mint") != 5 || f.count("flaxlinen") != 0 {
		t.Fatal("old quote spent the newly reserved flax")
	}
	r := linen()
	if r.Lot == nil || r.Lot.quantity != 3 {
		t.Fatal("expected three batches after setting aside two flax", r.Lot)
	}
	f.commerce(r.Lot.Command)
	if f.count("flax") != 2 || f.count("mint") != 2 || f.count("flaxlinen") != 3 {
		t.Fatal("bulk crafting spent the patch materials")
	}
	if r = linen(); r.Lot != nil || !strings.Contains(r.Description, "Cloth for the ferryman") {
		t.Fatal("missing quest warning when only reserved flax remains", r.Description, r.Lot)
	}
	if r.BatchReview == nil || !strings.Contains(r.BatchReview.Detail, "Cloth for the ferryman") {
		t.Fatal("missing single batch review", r.BatchReview)
	}
	f.commerce("make:" + r.ID)
	if f.count("flax") != 2 || f.count("flaxlinen") != 3 {
		t.Fatal("unreviewed batch consumed quest supplies")
	}
	f.give("flax", 1)
	f.commerce(r.BatchReview.Command)
	if f.count("flax") != 3 || linen().BatchReview != nil {
		t.Fatal("stale confirmation spent spare supplies")
	}
	f.commerce("make:" + r.ID)
	if f.count("flax") != 2 || f.count("flaxlinen") != 4 {
		t.Fatal("spare supplies required review")
	}
	f.give("mint", 1)
	review := linen().BatchReview
	f.commerce(review.Command)
	f.commerce(review.Command)
	if f.count("flax") != 1 || f.count("mint") != 1 || f.count("flaxlinen") != 5 {
		t.Fatal("expected one reviewed batch", f.Progress.Message)
	}
	f.give("flax", 1)
	f.RecipePin = r.ID
	before := pulse(f, fieldCommand{Action: "use:bench"})
	if !slices.ContainsFunc(before.Quests, func(row journalEntry) bool {
		return row.ID == "cloth" && row.Recipe == "quest_cloth" && row.Action == "use:bench"
	}) || f.RecipePin != r.ID {
		t.Fatal("lost quest recipe or personal pin")
	}
	weavePatch(t, f)
	if !f.questAction("quest:cloth") {
		t.Fatal("could not turn in the patch after bulk crafting")
	}
}
