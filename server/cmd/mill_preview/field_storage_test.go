package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

func TestStoragePersonalAndCompany(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("inn").point)
	f.unlock("brin")
	f.rollGear("weirguard_head", 1)
	f.Equipment[0].Locked = true
	g := f.Equipment[0]
	f.commerce("vault:deposit:" + g.ID + ":company")
	f.commerce("vault:deposit:" + g.ID + ":company")
	f.commerce("salvage:" + g.ID)
	if len(f.Equipment) != 0 || len(f.Vault) != 1 || f.Vault[0] != g {
		t.Fatal("not stored once", f.Progress.Message)
	}
	if len(f.frame(false).Storage.Vault) != 0 {
		t.Fatal("streaming full vault outside fitting panel")
	}
	v := pulse(f, fieldCommand{Fitting: "brin"})
	if v.Storage.Count != 1 || !v.Storage.Accessible || len(v.Storage.Vault) != 1 || v.Storage.Vault[0].ID != g.ID {
		t.Fatal("kingdom fitting did not expose vault")
	}
	path := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Foes = nil
	loaded.warp(loaded.place("market").point)
	loaded.commerce("vault:withdraw:" + g.ID)
	if len(loaded.Vault) != 1 {
		t.Fatal("remote withdrawal")
	}
	loaded.warp(loaded.place("brine_camp").point)
	for _, dest := range []string{"", "unknown", "mira", "brin:extra"} {
		loaded.commerce("vault:withdraw:" + g.ID + ":" + dest)
	}
	if len(loaded.Vault) != 1 {
		t.Fatal("misdirected withdrawal")
	}
	loaded.commerce("vault:withdraw:" + g.ID + ":brin")
	loaded.commerce("vault:withdraw:" + g.ID)
	if len(loaded.Equipment) != 1 || len(loaded.Vault) != 0 || loaded.Equipment[0].PackID != "brin" || !loaded.Equipment[0].Locked {
		t.Fatal("reserve withdrawal", loaded.Progress.Message)
	}
	loaded.commerce("vault:deposit:" + g.ID + ":company")
	if len(loaded.Vault) != 0 {
		t.Fatal("stale owner")
	}
	loaded.commerce("vault:deposit:" + g.ID + ":brin")
	loaded.commerce("vault:withdraw:" + g.ID)
	if len(loaded.Equipment) != 1 || loaded.Equipment[0] != g {
		t.Fatal("changed item after round trip")
	}
	if other := fresh(t); len(other.Vault) > 0 || len(other.Equipment) > 0 {
		t.Fatal("vault leaked across saves")
	}
}

func TestStorageTiers(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Gold = 1000
	f.warp(f.place("camp").point)
	tier := f.economy.Storage.Tiers[0]
	for _, id := range []string{"alden:" + tier.ID, "bad:" + tier.ID, "alden:bad"} {
		f.commerce("bag:buy:" + id)
	}
	if len(f.BagTiers) != 0 || f.Gold != 1000 {
		t.Fatal("remote purchase")
	}
	f.warp(f.place("market").point)
	v := pulse(f, fieldCommand{Fitting: "alden"})
	b := v.Storage.Packs["alden"]
	if b.Next == nil || !b.Next.CanBuy || b.Next.CanMake || b.Next.Capacity != b.Capacity+tier.Extra {
		t.Fatal("bad upgrade quote", b)
	}
	for _, cmd := range []string{"bag:buy:alden:" + tier.ID, "bag:buy:alden:" + tier.ID, "bag:buy:company:bad", "bag:buy:bad:" + tier.ID} {
		f.commerce(cmd)
	}
	if f.BagTiers["alden"] != 1 || f.Gold != 1000-tier.Price || f.BagTiers[companyBag] != 0 {
		t.Fatal("purchase or replay", f.BagTiers, f.Gold)
	}
	f.warp(f.place("bench").point)
	for id, n := range tier.Needs {
		f.setCount(id, n)
	}
	f.Studies = map[string]heroStudy{}
	f.commerce("bag:craft:company:" + tier.ID)
	if f.BagTiers[companyBag] != 0 || !f.stocked(fieldRecipe{Needs: tier.Needs}) {
		t.Fatal("untrained craft")
	}
	f.Studies[f.Lineup[f.Leader]] = heroStudy{Primaries: []string{tier.Profession}}
	v = pulse(f, fieldCommand{Fitting: "alden"})
	if !v.Storage.Packs[companyBag].Next.CanMake {
		t.Fatal(v.Storage.Packs[companyBag].Next.CraftHint)
	}
	before := f.Trades[tier.Profession]
	f.commerce("bag:craft:company:" + tier.ID)
	f.commerce("bag:craft:company:" + tier.ID)
	if f.Trades[tier.Profession] <= before || f.BagTiers[companyBag] != 1 || f.Gold != 1000-tier.Price {
		t.Fatal("failed craft", f.Progress.Message)
	}
	for id := range tier.Needs {
		if f.count(id) != 0 {
			t.Fatal("spent incorrectly", id)
		}
	}
	path := filepath.Join(t.TempDir(), "capacity.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BagTiers[companyBag] != 1 || loaded.BagTiers["alden"] != 1 || loaded.BagTiers["brin"] != 0 {
		t.Fatal("lost bag tiers")
	}
}

func TestStorageOverflow(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("inn").point)
	for range f.economy.Storage.Company + 2 {
		f.rollGear("weirguard_head", 1)
	}
	packs := f.frame(false).Storage.Packs
	if packs[companyBag].Used != packs[companyBag].Capacity+1 || packs["alden"].Used != 1 {
		t.Fatal("new loot failed safe placement", packs)
	}
	g := f.Equipment[f.economy.Storage.Company]
	f.commerce("unpack:alden:" + g.ID)
	if f.Equipment[f.economy.Storage.Company] != g {
		t.Fatal("overfilled loose bag")
	}
	f.commerce("vault:deposit:" + f.Equipment[0].ID)
	f.commerce("vault:withdraw:" + f.Vault[0].ID)
	if len(f.Vault) != 1 {
		t.Fatal("overfilled from vault")
	}
	for i := 0; i < f.economy.Storage.Personal; i++ {
		f.commerce("pack:alden:" + f.Equipment[i].ID)
	}
	if f.frame(false).Storage.Packs["alden"].Used != f.economy.Storage.Personal {
		t.Fatal("overfilled pack")
	}
	f.commerce("equip:" + f.Equipment[6].ID)
	f.commerce("outfit:alden:stow:" + f.Equipment[6].ID)
	if !f.Equipment[6].Equipped {
		t.Fatal("stow bypassed capacity")
	}
	for range 6 {
		f.rollGear("weirguard_head", 1)
	}
	original := slices.Clone(f.Equipment)
	path := filepath.Join(t.TempDir(), "overflow.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(loaded.Equipment, original) || len(loaded.Vault) != 1 || !loaded.bagFull(companyBag) {
		t.Fatal("lost overflow")
	}
	if err := json.Unmarshal([]byte(`{"bag_tiers":{"company":-1}}`), &loaded.fieldBank); err != nil || loaded.checkStorage() == nil {
		t.Fatal("accepted invalid bag")
	}
}

func TestStorageSmartPack(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for _, slot := range []string{"head", "head", "feet", "hands"} {
		f.rollGear("weirguard_"+slot, 1)
	}
	f.Equipment[0].Value = 1
	f.Equipment[1].Value = 100
	f.Equipment[3].Locked = true
	f.commerce("bag:sort")
	if f.Equipment[0].PackID != "" || f.Equipment[1].PackID != "alden" || f.Equipment[2].PackID != "alden" || f.Equipment[3].PackID != "" {
		t.Fatal("bad automatic slot fit")
	}
	before := slices.Clone(f.Equipment)
	f.commerce("bag:sort")
	if !slices.Equal(before, f.Equipment) {
		t.Fatal("sorting changed existing assignments")
	}
}

func TestStorageRouteLoot(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.commerce("bag:route:on")
	f.commerce("bag:route:on")
	path := filepath.Join(t.TempDir(), "route.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Foes = nil
	loaded.rollGear("weirguard_head", 1)
	loaded.rollGear("weirguard_head", 1)
	loaded.commerce("bag:route:off")
	loaded.rollGear("weirguard_feet", 1)
	if loaded.Equipment[0].PackID != "alden" || loaded.Equipment[1].PackID != "" || loaded.Equipment[2].PackID != "" || loaded.RouteLoot {
		t.Fatal("wrong loot routing after reload, duplicate or disable")
	}
}

// Derive the expected destination from the visible capacity and current
// spares before a class-fitted order is placed.
func expectedDelivery(f *fieldSession, owner, slot string) string {
	var view fieldFrame
	f.storageFrame(&view, true)
	pack := view.Storage.Packs[owner]
	if pack.Used >= pack.Capacity {
		return ""
	}
	for _, g := range f.Equipment {
		if g.PackID == owner && g.Slot == slot {
			return ""
		}
	}
	return owner
}

func TestStorageBagOrder(t *testing.T) {
	f := fresh(t)
	for _, order := range []string{"newest", "name", "value", "stacks", "auto", "rarity"} {
		f.commerce("bag-order:" + order)
		if f.BagOrder != order {
			t.Fatal(order)
		}
	}
	f.commerce("bag-order:unknown")
	f.commerce("bag-order:rarity:extra")
	path := filepath.Join(t.TempDir(), "order.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BagOrder != "rarity" || loaded.RouteLoot {
		t.Fatal("bag order lost or routing changed")
	}
}

func TestStorageMaterialShelves(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.setCount("mint", 5)
	f.setCount("flax", 0)
	first := pulse(f, fieldCommand{Action: "bag-shelf:mint:Alchemy"})
	if first.Storage.Shelves["mint"] != "Alchemy" {
		t.Fatal("missing preference", first.Storage)
	}
	for _, bad := range []string{"mint", "mint:", "mint:auto:extra", "mint:Weaving:x", ":Alchemy", "fake:Alchemy", "mint:Blacksmithing", "flax:Weaving"} {
		pulse(f, fieldCommand{Action: "bag-shelf:" + bad})
		if len(f.Shelves) != 1 || f.Shelves["mint"] != "Alchemy" {
			t.Fatalf("accepted invalid preference %q: %v", bad, f.Shelves)
		}
	}
	pulse(f, fieldCommand{Action: "bag-shelf:mint:Weaving"})
	if f.count("mint") != 5 || f.Shelves["mint"] != "Weaving" || first.Storage.Shelves["mint"] != "Alchemy" {
		t.Fatal("changing the shelf changed a quantity or prior snapshot")
	}
	f.setCount("mint", 0)
	path := filepath.Join(t.TempDir(), "shelves.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	loaded.setCount("mint", 3)
	if loaded.frame(false).Storage.Shelves["mint"] != "Weaving" {
		t.Fatal("shelf lost on depletion or reload")
	}
	loaded.commerce("bag-shelf:mint:auto")
	if len(loaded.frame(false).Storage.Shelves) != 0 || loaded.count("mint") != 3 {
		t.Fatal("reset failed")
	}
}

func TestStorageTownMail(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("camp").point)
	f.rollGear("weirguard_head", 1)
	f.Equipment[0].Locked = true
	original := f.Equipment[0]
	cmd := "outfit:brin:mail:" + original.ID
	f.commerce("vault:deposit:" + original.ID)
	f.commerce(cmd)
	if len(f.Vault) != 0 || len(f.Equipment) != 1 || f.Equipment[0] != original {
		t.Fatal("camp unexpectedly provided vault or mail")
	}
	f.warp(f.place("market").point)
	for _, id := range []string{"brin", "alden", "company", "missing"} {
		f.commerce("outfit:" + id + ":mail:" + original.ID)
	}
	if f.Equipment[0] != original {
		t.Fatal("delivered to ineligible hero")
	}
	f.unlock("brin")
	f.warp(f.place("bench").point)
	f.commerce(cmd)
	if f.Equipment[0] != original {
		t.Fatal("remote delivery")
	}
	f.warp(f.place("market").point)
	v := pulse(f, fieldCommand{Fitting: "alden"})
	if !v.Storage.Mailbox || v.Storage.Accessible || !slices.Contains(v.Storage.Mail[original.ID], "brin") {
		t.Fatal("missing reserve delivery", v.Storage)
	}
	pulse(f, fieldCommand{Action: cmd})
	f.commerce(cmd)
	original.PackID = "brin"
	if len(f.Equipment) != 1 || f.Equipment[0] != original {
		t.Fatal("delivery changed gear or replayed", f.Equipment)
	}
	path := filepath.Join(t.TempDir(), "mail.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Equipment) != 1 || loaded.Equipment[0] != original {
		t.Fatal("mail lost on resume")
	}
	for f.freeSpaces("brin") > 0 {
		f.rollGear("weirguard_head", 1)
		f.commerce("outfit:brin:mail:" + f.Equipment[len(f.Equipment)-1].ID)
		if len(f.Equipment) > 10 {
			t.Fatal("delivery failed")
		}
	}
	f.rollGear("weirguard_head", 1)
	id := f.Equipment[len(f.Equipment)-1].ID
	f.commerce("outfit:brin:mail:" + id)
	if f.Equipment[len(f.Equipment)-1].PackID != "" || slices.Contains(pulse(f, fieldCommand{Fitting: "alden"}).Storage.Mail[id], "brin") {
		t.Fatal("delivery into full pack")
	}
}
