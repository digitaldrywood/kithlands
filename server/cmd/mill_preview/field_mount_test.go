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
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}, path: path}
	p.turn("guide:seen")
	p.origins(team)
	f = p.f
	if f.level() < offer.Level {
		f.awardXP(f.rules.Levels[offer.Level-1] - f.Progress.XP)
	}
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

func TestMountHouseClearance(t *testing.T) {
	f := mountCompany(t)
	f.Foes = nil
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	ride := fieldCommand{Action: "mount:ride:alden"}
	off := fieldCommand{Action: "mount:off"}
	f.warp(point{-36.9, 7.32})
	wall := point{-38.983, 7.32}
	f.path = f.groundRoute(wall)
	if len(f.path) == 0 || f.path[len(f.path)-1] != wall {
		t.Fatal("walking approach blocked", f.path)
	}
	if !pulse(f, ride).Mount.Riding {
		t.Fatal("cannot mount on approach")
	}
	for range 10 {
		pulse(f, fieldCommand{})
	}
	if math.Abs(f.anchor().X-(-37.035)) > 1e-6 {
		t.Fatal("mounted route did not stop at the lodge boundary", f.anchor())
	}
	pulse(f, off)
	if !pulse(f, ride).Mount.Riding {
		t.Fatal("cannot remount on the boundary")
	}
	pulse(f, fieldCommand{DX: -1})
	if f.anchor().X < -37.035-1e-6 {
		t.Fatal("stepped through wall clearance", f.anchor())
	}
	pulse(f, off)
	f.warp(wall)
	if m := pulse(f, ride).Mount; m.Riding || m.RideBlocked == "" {
		t.Fatal("mounted against the lodge", m)
	}
}

func TestMountStableApproach(t *testing.T) {
	f := mountCompany(t)
	f.Foes = nil
	stable := f.place("market")
	for _, from := range []string{"herbbed", "camp", "orchard", "abbey"} {
		for _, mounted := range []bool{false, true} {
			f.warpInFormation(f.place(from).point)
			if mounted {
				if m := pulse(f, fieldCommand{Action: "mount:ride:alden"}).Mount; !m.Riding {
					t.Fatalf("ride from %s: %s", from, m.RideBlocked)
				}
			}
			use(t, f, stable.ID)
			if !f.near(stable) || f.rider != "" {
				t.Fatal("missed market", from, mounted, f.anchor())
			}
			if f.Marks["mount:alden"] == 0 {
				pulse(f, fieldCommand{Action: "mount:buy:alden"})
			}
			if m := pulse(f, fieldCommand{Action: "mount:ride:alden"}).Mount; !m.Riding || !m.AtVendor {
				t.Fatalf("cannot depart after %s (mounted %t) at %v: %s", from, mounted, f.anchor(), m.RideBlocked)
			}
			pulse(f, fieldCommand{Action: "mount:off"})
		}
	}
	f.warpInFormation(stable.add(point{-1.3, -1}))
	ride := fieldCommand{Action: "mount:ride:alden"}
	if !f.near(stable) || pulse(f, ride).Mount.Riding {
		t.Fatal("old arrival should still be inside the shop clearance")
	}
	use(t, f, stable.ID)
	if m := pulse(f, ride).Mount; !m.AtVendor || !m.Riding {
		t.Fatal("could not leave from saved approach", f.anchor(), m.RideBlocked)
	}
}

func TestMountVillageRoutes(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	if !pulse(f, fieldCommand{Action: "mount:ride:alden"}).Mount.Riding {
		t.Fatal("mount at market")
	}
	if len(f.rideWalls) != 10 {
		t.Fatal("unexpected building count", len(f.rideWalls))
	}
	lane := point{-36.6, -8.5}
	foot, _ := f.mesh.project(lane)
	mounted, _ := f.travelMesh().project(lane)
	if foot != lane || mounted == lane {
		t.Fatal("inn lane should only fit a pedestrian", foot, mounted)
	}
	for _, id := range []string{"inn", "smith", "distillery", "hearth", "apple", "farm", "farmer", "herbbed", "orchard"} {
		site := f.place(id)
		at := f.anchor()
		for _, next := range f.siteRoute(site) {
			if !f.travelMesh().clear(at, next) {
				t.Fatalf("%s crosses a wall from %v to %v", id, at, next)
			}
			at = next
		}
		if at.dist(site.point) > 1.9 || !f.mesh.clear(at, site.point) {
			t.Errorf("%s unreachable at %v, distance %.3f", id, at, at.dist(site.point))
		}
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
	if m := pulse(f, fieldCommand{Leader: &other}).Mount; f.rider != "" || f.moveSpeed(other) != walk[0] || m != nil && (m.Hero != f.Lineup[other] || m.Riding || m.Owned) {
		t.Fatal("handoff", m)
	}
	if m := pulse(f, ride).Mount; f.rider != "" || m != nil && m.Riding {
		t.Fatal("stale ride command accepted", m)
	}
}

func mountedVisitor(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.questItem("mount:"+f.Lineup[f.Leader], 1)
	f.warp(f.place("warden").add(point{-1.62, .73}))
	return f
}

func TestMountConversation(t *testing.T) {
	f := mountedVisitor(t)
	start := f.anchor()
	for _, action := range []string{"mount:ride:" + f.Lineup[f.Leader], "use:warden", "reply:topic:soup", "talk:letter", "reply:accept:letter"} {
		v := pulse(f, fieldCommand{Action: action})
		if v.Mount == nil || !v.Mount.Riding || f.anchor() != start {
			t.Fatalf("%s moved or dismounted visitor at %v: %+v", action, f.anchor(), v.Mount)
		}
		if action == "use:warden" && (v.Council == nil || v.Council.Selected != "letter") {
			t.Fatal("missing mounted offer", v.Message)
		}
		if action == "reply:topic:soup" && (v.Council == nil || v.Council.Selected != "soup") {
			t.Fatal("cannot switch topics")
		}
	}
	if f.Marks["accepted:letter"] == 0 {
		t.Fatal("missing accepted quest")
	}
	f.questKill(f.foe("barley"))
	f.questKill(f.foe("bank"))
	for _, action := range []string{"use:warden", "reply:complete:letter", "reply:track:watch"} {
		if v := pulse(f, fieldCommand{Action: action}); !v.Mount.Riding || f.anchor() != start {
			t.Fatal("dismounted at turn-in", action, v.Message)
		}
	}
	if !f.done("letter") || f.Pinned != "watch" {
		t.Fatal("missing reward or follow-up")
	}
}

func TestMountRoadReading(t *testing.T) {
	for _, road := range []string{"islands", "orchard"} {
		t.Run(road, func(t *testing.T) {
			f, err := testGame(t).newField(trialBandDir(t), "")
			if err != nil {
				t.Fatal(err)
			}
			f.step(fieldCommand{}, time.Unix(1, 0))
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			f.questItem("done:"+diveFinal, 1)
			f.questItem(diveRuling, 1)
			f.questItem("mount:"+f.Lineup[f.Leader], 1)
			f.Foes = nil
			q := f.secondToll.coal.Jobs[0].Quest
			step := func(n int) riverStep { return f.coalStep(0, n) }
			if road == "islands" {
				q = f.secondToll.shoals.Jobs[0].Quest
				step = func(n int) riverStep { return f.shoalStep(0, n) }
			}
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			for n := range 2 {
				s := step(n)
				f.warp(f.place(s.Site).point)
				v := pulse(f, fieldCommand{Action: "mount:ride:" + f.Lineup[f.Leader]})
				if !v.Mount.Riding {
					t.Fatal("could not mount at", s.Site, v.Message)
				}
				v = pulse(f, fieldCommand{Action: "use:" + s.Site})
				if !v.Mount.Riding || v.Council == nil || len(v.Council.Replies) == 0 || f.progress(q) != n {
					t.Fatal("reading a station changed rider or progress", s.Site, v.Message)
				}
				action := "reply:" + v.Council.Replies[s.Correct].ID
				v = pulse(f, fieldCommand{Action: action})
				if f.progress(q) != n+1 || v.Mount.Riding != (n == 0) {
					t.Fatal("reading should stay mounted, work should dismount", action, f.progress(q), v.Mount.Riding)
				}
			}
			if pulse(f, fieldCommand{}).Mount.Riding {
				t.Fatal("mounted after working without a request")
			}
		})
	}
}

func TestMountHuntHosts(t *testing.T) {
	f := mountedVisitor(t)
	for _, district := range f.wild.Regions {
		host := district.Hunt.Host
		f.warp(f.place(host).point)
		for _, action := range []string{"mount:ride:" + f.Lineup[f.Leader], "use:" + host, "reply:accept:" + host} {
			v := pulse(f, fieldCommand{Action: action})
			if !v.Mount.Riding {
				t.Fatal(host, action, v.Message)
			}
		}
		if f.Marks[host] == 0 {
			t.Fatal("missing hunt", host)
		}
	}
}

func TestMountDismount(t *testing.T) {
	for _, tc := range []string{"aggro", "attack", "merchant", "gather", "fall", "warp", "loot"} {
		t.Run(tc, func(t *testing.T) {
			f := mountCompany(t)
			pulse(f, fieldCommand{Action: "mount:buy:alden"})
			switch tc {
			case "gather":
				f.Foes = nil
				f.warp(f.place("iron").point)
			case "aggro":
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
				id := f.drop(lootPile{point: f.anchor(), Gold: 1})
				if id == "" || f.rider == "" {
					t.Fatal("nearby loot dismounted rider before interaction")
				}
				pulse(f, fieldCommand{Action: "loot:" + id + ":all"})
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

func TestMountTrail(t *testing.T) {
	for _, route := range []struct{ from, to, formation string }{
		{"market", "gateway", "wedge"},
		{"brine_1", "rime_3", "column"},
		{"sun_red", "sun_bones", "spread"},
	} {
		t.Run(route.from, func(t *testing.T) {
			f := mountCompany(t)
			pulse(f, fieldCommand{Action: "mount:buy:alden"})
			f.Foes = nil
			f.warp(f.place(route.from).point)
			goal := f.place(route.to).point
			f.step(fieldCommand{Action: "mount:ride:alden", Go: true, point: goal, Formation: route.formation}, f.last)
			if len(f.path) < 2 || f.rider == "" || f.mesh.clear(f.anchor(), goal) {
				t.Fatal("expected route around obstacles", f.path, f.anchor(), goal)
			}
			distance, peak := 0., 0.
			steps := 0
			for ; len(f.path) > 0 && steps < 3000; steps++ {
				before := f.Members
				f.move(combatStep)
				distance += before[0].dist(f.anchor())
				if f.rider == "" {
					t.Fatal("unexpected dismount", f.anchor())
				}
				for i, at := range f.Members {
					if at.dist(before[i]) > combatStep*f.moveSpeed(i)+1e-7 || at != before[i] && !f.mesh.clear(before[i], at) {
						t.Fatal("invalid movement", i, before[i], at)
					}
					peak = max(peak, at.dist(f.anchor()))
				}
			}
			t.Logf("%.1fm in %.1fs, peak follower gap %.2fm", distance, float64(steps)*combatStep, peak)
			if f.anchor() != goal || len(f.path) > 0 || peak > 6 || distance < .95*float64(steps)*combatStep*f.moveSpeed(f.Leader) {
				t.Fatal("unexpected finish", f.Members, goal)
			}
		})
	}
}

func TestMountInventoryControls(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	pulse(f, fieldCommand{Action: "mount:ride:alden"})
	f.rollGear("stonecut", 1)
	for _, action := range []string{"tracking:off", "loot-auto:on", "bag-order:rarity", "bag-shelf:mint:auto", "bag:route:on", "bag:filter:alden:manual", "bag:sort", "lock:" + f.Equipment[0].ID + ":1"} {
		if !pulse(f, fieldCommand{Action: action}).Mount.Riding {
			t.Fatal("dismounted on", action)
		}
	}
	if f.BagOrder != "rarity" || !f.RouteLoot || f.packFilter("alden") != "manual" || !f.Equipment[0].Locked {
		t.Fatal("bag settings ignored")
	}
}

func TestMountVaultEntry(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	f.Foes = nil
	f.warp(f.place("iron").point)
	ride := fieldCommand{Action: "mount:ride:alden"}
	pulse(f, ride)
	if !pulse(f, fieldCommand{Action: "use:gateway"}).Mount.Riding {
		t.Fatal("dismounted before reaching the gate")
	}
	waitFor(t, f, func() bool { return f.pending == "" })
	if f.rider != "" || f.anchor().dist(f.place("vault_exit").point) > 5 || pulse(f, ride).Mount.Riding {
		t.Fatal("vault entry", f.anchor(), f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "use:vault_exit"})
	waitFor(t, f, func() bool { return f.pending == "" })
	if f.anchor() != f.quarryLanding.point || !pulse(f, ride).Mount.Riding {
		t.Fatal("cannot remount after exit", f.Progress.Message)
	}
}

func TestMountWildernessBoundary(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	f.Foes = nil
	f.warp(f.place("sun_pearl").point)
	outside := f.anchor().add(point{45, 0})
	edge, _ := f.mesh.project(outside)
	if outside == edge || !f.wild.Wilderness.inside(edge) {
		t.Fatal("invalid boundary", outside, edge)
	}
	pulse(f, fieldCommand{Go: true, point: outside, Action: "mount:ride:alden"})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	if f.anchor() != edge || f.rider == "" {
		t.Fatal("incorrect edge stop", f.anchor(), edge)
	}
	pulse(f, fieldCommand{DX: 1})
	if f.anchor() != edge || f.rider == "" {
		t.Fatal("crossed edge", f.anchor())
	}
	pulse(f, fieldCommand{DX: -1})
	if f.anchor() == edge || f.rider == "" {
		t.Fatal("stuck at boundary")
	}
}

func TestMountPatrolIntercept(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	f.warp(f.place("camp").point)
	start := f.anchor()
	bat := f.foe("mill_bat")
	v := pulse(f, fieldCommand{Action: "mount:ride:alden", Go: true, point: bat.point})
	if !v.Mount.Riding || len(f.path) == 0 {
		t.Fatal("did not start riding", v.Message)
	}
	waitFor(t, f, func() bool { return bat.Chasing })
	if f.anchor().dist(start) < 1 || f.rider != "" || len(f.path) > 0 || f.moveSpeed(f.Leader) != 4.6 {
		t.Fatal("bad intercept", f.anchor(), f.rider, f.path)
	}
}

func TestMountSavings(t *testing.T) {
	f, path := pilgrimWorld(t, 42, "alden")
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}, path: path}
	p.turn("guide:seen")
	p.origins([3]string{"alden", "rook", "mira"})
	start := p.f.Gold
	price := p.f.economy.Mounts["alden"].Cost
	t.Log("after recruitment", p.f.level(), start)
	p.vale()
	for _, id := range []string{"abbey", "cache"} {
		if p.f.Refill[id] == 0 {
			t.Fatal("missed Vale chest", id, p.v.Message)
		}
	}
	p.visit("market")
	purse := p.f.Gold
	t.Log("after Vale trades", p.f.level(), purse)
	if start >= price || purse < price {
		t.Fatalf("mount costs %d, earned %d before trades, %d with trades", price, start, purse)
	}
	p.turn("mount:buy:alden")
	if p.f.Gold != purse-price || !p.v.Mount.Owned {
		t.Fatal("mount purchase failed", p.v.Message)
	}
	p.checkpoint("Saved for a mount")
	if p.f.Marks["mount:alden"] != 1 || p.f.Gold != purse-price {
		t.Fatal("mount purchase lost on reload")
	}
}

func TestMountCatalog(t *testing.T) {
	roster := fresh(t)
	models := make(map[string]string)
	for _, hero := range roster.heroes {
		id := hero.ID
		offer, ok := roster.economy.Mounts[id]
		if !ok {
			t.Fatalf("missing mount for %s", id)
		}
		if other, exists := models[offer.Model]; exists {
			t.Fatalf("%s and %s share mount %s", id, other, offer.Model)
		}
		models[offer.Model] = id
		t.Run(id, func(t *testing.T) {
			game := testGame(t)
			game.chooseFounder = true
			f, err := game.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{Action: "create:" + id + ":" + f.hero(id).Trait})
			d := f.story(id)
			for i := range d.Steps {
				playChapter(t, f, d, i)
			}
			f.awardXP(f.rules.Levels[offer.Level-1] - f.Progress.XP)
			f.Gold = offer.Cost
			f.warp(f.place(offer.Vendor).point)
			if v := pulse(f, fieldCommand{Action: "mount:buy:" + id}); v.Mount == nil || !v.Mount.Owned || v.Gold != 0 {
				t.Fatal("purchase", v.Mount, v.Message)
			}
			if v := pulse(f, fieldCommand{Action: "mount:ride:" + id}); !v.Mount.Riding || v.Mount.Model != offer.Model || v.Mount.Hero != id {
				t.Fatal("incorrect mount", v.Mount)
			}
			if !pulse(f, fieldCommand{Action: "use:inn"}).Mount.Riding {
				t.Fatal("dismounted before reaching the inn")
			}
			waitFor(t, f, func() bool { return f.pending == "" })
			if f.rider != "" || !f.near(f.place("inn")) {
				t.Fatal("failed to ride to the inn", f.anchor(), f.Progress.Message)
			}
		})
	}
}

func TestMountLootInNarrowLane(t *testing.T) {
	f := mountCompany(t)
	f.Foes = nil
	f.AutoLoot = true
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	pulse(f, fieldCommand{Action: "mount:ride:alden"})
	lane := point{-36.6, -8.5}
	id := f.drop(lootPile{point: lane, Gold: 7})
	gold := f.Gold
	if !pulse(f, fieldCommand{}).Mount.Riding || f.Gold != gold {
		t.Fatal("unrequested loot or dismount")
	}
	pulse(f, fieldCommand{Action: "approach-loot:" + id})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	if f.rider != "" || !f.inReach(lane) || f.Gold != gold {
		t.Fatal("failed to approach the pile on foot", f.anchor(), f.rider)
	}
	v := pulse(f, fieldCommand{Action: "loot:" + id + ":all"})
	if f.Gold != gold+7 || len(v.LootReceipt) == 0 {
		t.Fatal("missing payout or receipt")
	}
}

func TestMountLootApproach(t *testing.T) {
	for _, mode := range []string{"manual", "auto"} {
		t.Run(mode, func(t *testing.T) {
			f := mountCompany(t)
			pulse(f, fieldCommand{Action: "mount:buy:alden"})
			f.warp(f.place("camp").point)
			at := f.foe("mill_bat").point
			f.Foes = nil
			f.AutoLoot = mode == "auto"
			gold := f.Gold
			id := f.drop(lootPile{point: at, Gold: 7})
			pulse(f, fieldCommand{Action: "mount:ride:alden"})
			for _, target := range []string{"loot:" + id + ":all", "approach-loot:gone", "approach-loot:" + id} {
				v := pulse(f, fieldCommand{Action: target})
				if !v.Mount.Riding || f.inReach(at) || f.Gold != gold {
					t.Fatal("dismounted or looted from afar", target, v.Mount, f.Gold)
				}
			}
			waitFor(t, f, func() bool { return f.inReach(at) })
			pulse(f, fieldCommand{Action: "loot:" + id + ":gone"})
			if f.rider != "alden" || f.Gold != gold || len(f.Drops) != 1 {
				t.Fatal("approaching the pile should allow riding away")
			}
			pulse(f, fieldCommand{Action: "loot:" + id + ":all"})
			if f.rider != "" || len(f.Drops) != 0 || f.Gold != gold+7 {
				t.Fatal("expected dismount and payout on collection", f.rider, f.Gold)
			}
		})
	}
}

func TestMountGatherApproach(t *testing.T) {
	f := mountCompany(t)
	pulse(f, fieldCommand{Action: "mount:buy:alden"})
	f.Foes = nil
	f.warp(f.place("gateway").point)
	pulse(f, fieldCommand{Action: "mount:ride:alden"})
	if !pulse(f, fieldCommand{Action: "use:iron"}).Mount.Riding {
		t.Fatal("dismounted on the way to the ore")
	}
	waitFor(t, f, func() bool { return f.gathering == "iron" })
	if f.rider != "" || !f.near(f.place("iron")) {
		t.Fatal("expected dismount at the ore")
	}
}

func TestMountPumpStable(t *testing.T) {
	f := fresh(t)
	d := &f.secondToll.cargo
	q := d.Jobs[1].Quest
	f.awardXP(f.rules.Levels[q.Level-1])
	f.warp(f.place(d.Stable).point)
	f.Gold = f.economy.Mounts["alden"].Cost
	if v := pulse(f, fieldCommand{Action: "mount:buy:alden"}); v.Mount.AtVendor || v.Mount.Owned || v.Gold == 0 {
		t.Fatal("sold before the troughs filled")
	}
	f.questItem("done:"+q.ID, 1)
	for _, hero := range f.heroes {
		t.Run(hero.ID, func(t *testing.T) {
			id := hero.ID
			f.unlock(id)
			f.Lineup = [3]string{id}
			f.Progress.Size, f.Leader = 1, 0
			f.rest(&f.Progress)
			f.warp(f.place(q.NPC).point)
			use(t, f, d.Stable)
			offer := f.economy.Mounts[id]
			f.Gold = offer.Cost
			action := fieldCommand{Action: "mount:buy:" + id}
			if !f.completedOrigin(id) {
				if v := pulse(f, action); !v.Mount.AtVendor || v.Mount.Owned || v.Gold != offer.Cost {
					t.Fatal("sold before origin")
				}
				f.questItem("completed_origin:"+id, 1)
			}
			f.Gold--
			if v := pulse(f, action); v.Gold != offer.Cost-1 || v.Mount.Owned {
				t.Fatal("underpaid mount")
			}
			f.Gold++
			if v := pulse(f, action); !v.Mount.AtVendor || !v.Mount.Owned || v.Mount.Vendor != d.Stable || v.Mount.VendorName != f.place(d.Stable).Name || v.Gold != 0 || v.Mount.Cost != offer.Cost {
				t.Fatal("pump mount", v.Mount, v.Message)
			}
			if v := pulse(f, fieldCommand{Action: "mount:ride:" + id}); !v.Mount.Riding || v.Mount.Model != offer.Model {
				t.Fatal("failed departure", v.Mount, v.Message)
			}
			use(t, f, q.NPC)
			if !f.near(f.place(q.NPC)) {
				t.Fatal("missed carter")
			}
			pulse(f, fieldCommand{Action: "mount:off"})
			f.warp(f.place(offer.Vendor).point)
			f.Gold = offer.Cost
			if v := pulse(f, action); !v.Mount.AtVendor || !v.Mount.Owned || v.Gold != offer.Cost || f.Marks["mount:"+id] != 1 {
				t.Fatal("repeat purchase at original stable")
			}
		})
	}
}

func TestPilotPumpStable(t *testing.T) {
	path := os.Getenv("KITHLANDS_PUMP_REPLAY")
	if path == "" {
		t.Skip("requires an earned L7 solo save after the pump delivery")
	}
	for _, mode := range []string{"vale", "pump"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, path, "stable-"+mode)
			c := p.campaign
			c.provisioned, c.collectNearby = true, true
			p.prepared = true
			d := &c.f.secondToll.cargo
			site := d.Stable
			id := c.f.Lineup[c.f.Leader]
			offer := c.f.economy.Mounts[id]
			start, gold := c.f.Elapsed, c.f.Gold
			if !c.f.done(d.Jobs[1].Quest.ID) || gold < offer.Cost || c.f.Marks["mount:"+id] != 0 {
				c.fail("expected an unmounted company after the pump")
			}
			if mode == "vale" {
				p.visit("clinker_back")
				site = offer.Vendor
			}
			p.visit(site)
			if c.v.Mount == nil || !c.v.Mount.AtVendor || c.v.Mount.BuyBlocked != "" {
				c.fail("no stable offer")
			}
			save("offer")
			c.turn("mount:buy:" + id)
			p.checkpoint("First mount")
			if c.f.Gold != gold-offer.Cost || c.f.Marks["mount:"+id] != 1 {
				c.fail("lost first mount")
			}
			c.turn("mount:ride:" + id)
			if c.f.rider != id {
				c.fail("ground blocked at stable")
			}
			if mode == "vale" {
				p.route("roads", "brine_down", "rowan_down")
			}
			p.visit(d.Jobs[1].Quest.NPC)
			c.t.Logf("Stable %s round trip %.1fs · gold %d to %d", mode, c.f.Elapsed-start, gold, c.f.Gold)
			if !c.f.near(c.f.place(d.Jobs[1].Quest.NPC)) || !c.f.cargoForgeOpen(d.Jobs[0].Step.Site) {
				c.fail("lost pump smith")
			}
			p.visit(d.Stable)
			c.turn("mount:buy:" + id)
			if !c.v.Mount.Owned || c.f.Gold != gold-offer.Cost || c.f.Marks["mount:"+id] != 1 {
				c.fail("charged again")
			}
			save("owned")
			c.turn("mount:ride:" + id)
			pilotWinterDeliveries(p, 2, false)
			p.checkpoint("Mounted winter return")
			if c.downs != 0 || c.v.Level < 9 || !c.f.done("load_dose") || c.f.Marks["mount:"+id] != 1 {
				c.fail("lost winter supplies or mount")
			}
		})
	}
}
