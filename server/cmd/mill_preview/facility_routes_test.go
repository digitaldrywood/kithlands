package main

import "testing"

func TestServiceRoutes(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{})
	merchant := v.Services["merchant"]
	if merchant.ID == "" || v.Vendor {
		t.Fatalf("opening services %v", v.Services)
	}
	for kind, s := range v.Services {
		if len(f.mesh.route(f.anchor(), s.point)) == 0 {
			t.Errorf("no route for %s: %s", kind, s.ID)
		}
	}
	use(t, f, merchant.ID)
	atShop := pulse(f, fieldCommand{})
	if !atShop.Vendor {
		t.Fatal("shop did not open after walking")
	}
	if len(v.Shop) != 0 || len(v.MerchantPrices) == 0 || len(v.MerchantPrices) != len(atShop.Shop) {
		t.Fatalf("remote quotes %v, remote stock %v, actual stock %v", v.MerchantPrices, v.Shop, atShop.Shop)
	}
	for _, item := range atShop.Shop {
		if v.MerchantPrices[item.ID] != item.Value {
			t.Errorf("%s quoted %d, shop asks %d", item.ID, v.MerchantPrices[item.ID], item.Value)
		}
	}
}

func TestServiceRoutesAcrossGap(t *testing.T) {
	f := fresh(t)
	f.mesh = makeMesh([]fieldRect{{point{0, 0}, 20, 10}, {point{0, 11}, 20, 10}}, nil)
	f.world.Sites = []fieldSite{
		{point: point{0, 7}, ID: "brine_trade", Name: "Across", Kind: "merchant"},
		{point: point{9, 0}, ID: "market", Name: "Same", Kind: "merchant"},
	}
	f.indexServices()
	f.Members[f.Leader] = point{0, 4}
	if got := f.serviceRoutes()["merchant"].ID; got != "market" {
		t.Fatal(got)
	}
	if prices := f.merchantPrices(f.serviceRoutes()); prices["flax"] != f.economy.Vendor["flax"] {
		t.Fatal("quoted the unreachable market", prices)
	}
	f.Members[f.Leader] = point{0, 9}
	if got := f.serviceRoutes()["merchant"].ID; got != "brine_trade" {
		t.Fatal(got)
	}
	if prices := f.merchantPrices(f.serviceRoutes()); prices["flax"] != f.economy.Exchange.Markets["brine_trade"].Ask["flax"] || prices["mint"] != f.economy.Vendor["mint"] {
		t.Fatal("missing regional or default price", prices)
	}
	f.world.Sites = f.world.Sites[1:]
	f.indexServices()
	if prices := f.merchantPrices(f.serviceRoutes()); prices != nil {
		t.Fatal("no merchant on this island", prices)
	}
}

func TestServiceRoutesStarterPrices(t *testing.T) {
	f := fresh(t)
	v := pulse(f, fieldCommand{Action: "story:" + f.storyDefs[0].ID})
	if v.Workshop == nil || len(v.Workshop.Prices) == 0 || v.MerchantPrices != nil {
		t.Fatal("starter prices belong to the workshop", v.Workshop, v.MerchantPrices)
	}
}
