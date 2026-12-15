package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMountFixture(t *testing.T) {
	target := os.Getenv("KITHLANDS_MOUNT_FIXTURE")
	if target == "" {
		t.Skip("set KITHLANDS_MOUNT_FIXTURE")
	}
	rider := os.Getenv("KITHLANDS_RIDER")
	if rider == "" {
		rider = "alden"
	}
	roster := fresh(t)
	offer, ok := roster.economy.Mounts[rider]
	if !ok {
		t.Fatal("missing mount", rider)
	}
	team := [3]string{"alden", "rook", "mira"}
	slot := roster.roleOrder(roster.hero(rider).Role)
	team[slot] = rider
	f, path := pilgrimWorld(t, 42, team[0])
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}, path: path}
	p.turn("guide:seen")
	p.origins(team)
	f = p.f
	f.Gold = offer.Cost
	f.Leader = slot
	vendor := f.place(offer.Vendor)
	f.warp(vendor.point)
	f.Progress.Message = "Visit " + vendor.Name + "."
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if m := pulse(g, fieldCommand{}).Mount; m == nil || m.Hero != rider || m.BuyBlocked != "" || !m.AtVendor {
		t.Fatal("invalid fixture", m)
	}
	dir, err := os.MkdirTemp(filepath.Dir(target), ".mount-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "fixture.json")
	if err := g.save(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(file, target); err != nil {
		t.Fatal(err)
	}
}

func mountCompany(t *testing.T) *fieldSession {
	t.Helper()
	f := marchingTrio(t)
	f.warp(f.place("market").point)
	f.questItem("completed_origin:alden", 1)
	f.awardXP(f.rules.Levels[3])
	f.Gold = 220
	return f
}

func TestMountPurchaseRules(t *testing.T) {
	for _, tc := range []string{"origin", "level", "gold", "away", "combat", "other", "bad price", "no ownership"} {
		t.Run(tc, func(t *testing.T) {
			f := mountCompany(t)
			action := "mount:buy:alden"
			switch tc {
			case "origin":
				delete(f.Marks, "completed_origin:alden")
			case "level":
				f.Progress.XP--
			case "gold":
				f.Gold = 99
			case "away":
				f.warp(f.place("camp").point)
			case "combat":
				f.Foes[0].Chasing = true
			case "other":
				action = "mount:buy:rook"
			case "bad price":
				action = "mount:buy:alden:1"
			case "no ownership":
				action = "mount:ride:alden"
			}
			gold := f.Gold
			view := f.step(fieldCommand{Action: action}, f.last)
			if view.Mount == nil || view.Mount.Riding || view.Mount.Owned || view.Gold != gold {
				t.Fatal(tc, view.Mount, view.Message)
			}
		})
	}
}

func TestMountStable(t *testing.T) {
	f := mountCompany(t)
	path := filepath.Join(t.TempDir(), "expedition.json")
	reload := func() {
		t.Helper()
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
	}
	reload()
	buy := fieldCommand{Action: "mount:buy:alden"}
	v := pulse(f, buy)
	if v.Mount == nil || !v.Mount.Owned || v.Mount.Riding || v.Mount.Model != "bay" || v.Mount.Cost != 100 || v.Mount.Level != 4 || !v.Mount.AtVendor || v.Mount.VendorName != "Bram's Provisions" || v.Gold != 120 {
		t.Fatal(v.Message, v.Mount)
	}
	if v = pulse(f, buy); v.Gold != 120 || f.Marks["mount:alden"] != 1 {
		t.Fatal("repeat charge")
	}
	ride := fieldCommand{Action: "mount:ride:alden"}
	if v = pulse(f, ride); !v.Mount.Riding {
		t.Fatal(v.Message)
	}
	reload()
	if v = pulse(f, buy); v.Gold != 120 || v.Mount.Riding || !v.Mount.Owned {
		t.Fatal("reload", v.Mount)
	}
	f.warp(f.place("camp").point)
	pathID := f.hero("alden").Paths[1]
	v = pulse(f, fieldCommand{Action: "class:alden:" + pathID})
	if f.hero("alden").ClassID != pathID || v.Mount == nil || !v.Mount.Owned || !pulse(f, ride).Mount.Riding {
		t.Fatal("lost ownership on career change", v.Message, v.Mount)
	}
}

func TestMountOwnershipFollowsRider(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	f.warp(f.place("camp").point)
	f.unlock("brin")
	f.questItem("completed_origin:brin", 1)
	f.changeClass("alden:chain")
	f.warp(f.place("market").point)
	brin, alden := 0, 1
	v := pulse(f, fieldCommand{Leader: &brin})
	if v.Mount == nil || v.Mount.Model != "ram" || v.Mount.Owned || v.Mount.BuyBlocked != "" {
		t.Fatal("expected a separate ram purchase", v.Mount)
	}
	if v = pulse(f, fieldCommand{Action: "mount:ride:alden"}); v.Mount.Riding {
		t.Fatal("wrong rider")
	}
	if v = pulse(f, fieldCommand{Action: "mount:buy:brin"}); !v.Mount.Owned || v.Gold != 20 {
		t.Fatal("missing ram", v.Mount, v.Gold)
	}
	if !pulse(f, fieldCommand{Action: "mount:ride:brin"}).Mount.Riding {
		t.Fatal("could not ride ram")
	}
	v = pulse(f, fieldCommand{Leader: &alden})
	if v.Mount == nil || v.Mount.Model != "bay" || !v.Mount.Owned || v.Mount.Riding {
		t.Fatal("wrong mount after handoff", v.Mount)
	}
}

func TestMountMovement(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	ride := fieldCommand{Action: "mount:ride:alden"}
	walk := []float64{f.moveSpeed(0), f.moveSpeed(1), f.moveSpeed(2)}
	if !pulse(f, ride).Mount.Riding {
		t.Fatal("ride")
	}
	for i, speed := range walk {
		if math.Abs(f.moveSpeed(i)-1.45*speed) > 1e-8 {
			t.Fatal("pace", i)
		}
	}
	start := f.anchor()
	pulse(f, fieldCommand{DZ: 1})
	if math.Abs(start.dist(f.anchor())-.1*1.45*walk[0]) > 1e-6 {
		t.Fatal("mounted travel", start, f.anchor())
	}
	if pulse(f, fieldCommand{Action: "mount:off"}).Mount.Riding || f.moveSpeed(0) != walk[0] {
		t.Fatal("manual dismount")
	}
	pulse(f, ride)
	other := 1
	if m := pulse(f, fieldCommand{Leader: &other}).Mount; m != nil || f.rider != "" || f.moveSpeed(1) != walk[0] {
		t.Fatal("handoff", m)
	}
	if m := pulse(f, ride).Mount; m != nil || f.rider != "" {
		t.Fatal("unsupported rider", m)
	}
}

func TestMountDismount(t *testing.T) {
	for _, tc := range []string{"aggro", "attack", "merchant", "gather", "fall", "warp", "loot"} {
		t.Run(tc, func(t *testing.T) {
			f := mountCompany(t)
			pulse(f, fieldCommand{Action: "mount:buy:alden"})
			if tc == "gather" {
				f.Foes = nil
				f.warp(f.place("iron").point)
			} else if tc == "aggro" {
				f.warp(f.foe("mill_bat").point)
			}
			ride := fieldCommand{Action: "mount:ride:alden"}
			if v := f.step(ride, f.last); !v.Mount.Riding {
				t.Fatal(v.Message)
			}
			switch tc {
			case "aggro":
				if !pulse(f, fieldCommand{}).Combat {
					t.Fatal("no aggro")
				}
			case "attack":
				f.hit(f.foe("mill_bat"), 0, 1, "link")
			case "merchant":
				pulse(f, fieldCommand{Action: "use:market"})
			case "gather":
				if pulse(f, fieldCommand{Action: "use:iron"}).Gathering != "iron" {
					t.Fatal("no gathering")
				}
			case "fall":
				f.graveyards = true
				if !f.fall() {
					t.Fatal("fall")
				}
			case "warp":
				f.warp(f.story("alden").Start)
			case "loot":
				f.AutoLoot = true
				f.drop(lootPile{point: f.anchor(), Gold: 1})
				f.sweepLoot()
			}
			if f.rider != "" {
				t.Fatal("still riding", f.Progress.Message)
			}
			if tc == "aggro" || tc == "attack" || tc == "fall" || tc == "warp" || tc == "gather" {
				if v := f.step(ride, f.last); v.Mount != nil && v.Mount.Riding {
					t.Fatal("mounted while blocked", v.Mount)
				}
			}
		})
	}
}
