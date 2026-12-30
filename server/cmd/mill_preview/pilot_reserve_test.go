package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func reservePilot(t *testing.T, source, dir string) (*pilgrimage, bandReserve) {
	t.Helper()
	save, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		after, err := os.ReadFile(source)
		if err != nil || !bytes.Equal(save, after) {
			t.Error("source save changed", err)
		}
	})
	work := t.TempDir()
	path := filepath.Join(work, "copy.json")
	if err = os.WriteFile(path, save, 0600); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	folder, report, err := convertTrial20(t, source, work, dir)
	if err != nil {
		t.Fatal(err)
	}
	ledger := filepath.Join(folder, "reserve.json")
	raw, err := os.ReadFile(ledger)
	if err != nil {
		t.Fatal(err)
	}
	var entry trialXPRecord
	if err := json.Unmarshal(raw, &entry); err != nil {
		t.Fatal(err)
	}
	hold := entry.Reserve
	trial := filepath.Join(folder, "trial.json")
	projected, err := g.newField(dir, trial)
	if err != nil {
		t.Fatal(err)
	}
	if report.Company.Earned != f.Progress.XP {
		t.Fatal("conversion lost earned XP")
	}
	c := &campaign{t: t, f: projected, low: 100, walkQuests: true, dodgeWarnings: true, budget: &journeyBudget{}}
	p := &pilgrimage{campaign: c, path: trial, trialDir: dir}
	trialCheckpoint(p, dir)
	a := p.f
	if a.level() != f.level() || a.Progress.XP+hold.Company != f.Progress.XP || a.XPCredit+hold.Credit != f.XPCredit || a.nextLevelXP() <= a.Progress.XP {
		t.Fatal("XP changed at handoff")
	}
	for id, old := range f.Masteries {
		track := a.Masteries[id]
		track.Training += hold.Heroes[id]
		if track != old || a.heroLevel(id) != f.heroLevel(id) {
			t.Fatal("changed hero", id)
		}
	}
	t.Cleanup(func() {
		b, err := os.ReadFile(ledger)
		if err != nil || !bytes.Equal(b, raw) {
			t.Error("reserve changed during play", err)
			return
		}
		balance, err := p.f.trialXPBalance(b)
		if err != nil || balance.Company.Held != hold.Company || balance.Company.Earned != p.f.Progress.XP+hold.Company {
			t.Error("could not reconcile trial progress", err)
		}
	})
	if os.Getenv("KITHLANDS_PRESSURE") == "1" {
		c.pressure = &partyPressure{}
	}
	c.measureGearWear()
	t.Logf("Handoff L%d XP %d credit %d held %+v next %d", a.level(), a.Progress.XP, a.XPCredit, hold, a.nextLevelXP()-a.Progress.XP)
	return p, hold
}

func reserveGear(p *pilgrimage, hold bandReserve) {
	f := p.f
	for _, id := range f.Lineup[:f.Progress.Size] {
		worn, ready := 0, 0
		for _, g := range f.Equipment {
			if f.wearer(g) != id {
				continue
			}
			if f.requirement(g) == "" {
				ready++
			}
			if g.Equipped {
				if g.OwnerID != id || f.requirement(g) != "" {
					p.t.Fatal("wore ineligible gear", id, g.ID)
				}
				worn++
			}
		}
		p.t.Logf("Fit %s L%d lifetime training %d worn %d eligible %d", id, f.heroLevel(id), f.Masteries[id].Training+hold.Heroes[id], worn, ready)
	}
}

func TestReserveIslands(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the solo183.json and trio183.json directory")
	}
	dir := trialBandDir(t)
	routes := []string{"solo", "trio"}
	if os.Getenv("KITHLANDS_ISLAND_RECOVERY") == "1" {
		routes = append(routes, "rations", "trio-packed")
	}
	for _, name := range routes {
		t.Run(name, func(t *testing.T) {
			source, side := "solo183.json", 0
			if name == "trio" || name == "trio-packed" {
				source, side = "trio183.json", 1
			}
			p, hold := reservePilot(t, filepath.Join(root, source), dir)
			p.skipBunks = name == "rations" || name == "trio-packed"
			p.provisioned = p.skipBunks
			if p.f.Progress.Size != 1+2*side || !p.f.done("salt_wages") || p.f.done("shoal_writ") {
				t.Fatal("expected post-Mint founder")
			}
			start, xp := p.f.Elapsed, p.f.Progress.XP
			reserveGear(p, hold)
			pilotShoals(p, dir, side)
			reserveGear(p, hold)
			pilotLightship(p, dir, side)
			trialCheckpoint(p, dir)
			reserveGear(p, hold)
			if p.v.Level != 20 || p.wipes != 0 || p.f.Progress.XP+p.f.XPCredit < p.f.rules.Levels[19] {
				p.fail("missed level 20")
			}
			b := p.budget
			if p.skipBunks && (b.rests != 0 || (side == 0 && b.food == 0) || b.mealsSpent != b.food) {
				p.fail("did not recover from packed meals")
			}
			if name == "solo" && (b.rests == 0 || b.food != 0) {
				p.fail("expected bunk recovery")
			}
			p.t.Logf("Recovery %s fights %d combat %.1fs low %d%% bunk stops %d restored %d HP meals %d water %d bandages %d", name, p.encounters, float64(p.combat)*fieldPulse.Seconds(), p.low, b.rests, b.hp, b.food, b.water, b.aid)
			p.t.Logf("Return %.1fs earned %d lifetime %d credit %d downs %d", p.f.Elapsed-start, p.f.Progress.XP-xp, p.f.Progress.XP+hold.Company, p.f.XPCredit+hold.Credit, p.downs)
		})
	}
}

func TestReserveCrew(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the trio183.json directory")
	}
	dir := trialBandDir(t)
	p, hold := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
	if p.f.Progress.Size != 3 || p.f.Leader != 0 || p.f.done("shoal_writ") {
		t.Fatal("expected fresh trio at the Tidemarks")
	}
	start, xp, count := p.f.Elapsed, p.f.Progress.XP, len(p.f.Equipment)
	prior := maps.Clone(p.f.PaidQuests)
	pilotShoalLeads(p, dir, 1, map[string]int{"shoal_chain": 1, "shoal_reef": 2})
	reserveGear(p, hold)
	pilotLightship(p, dir, 1)
	trialCheckpoint(p, dir)
	reserveGear(p, hold)
	for id, receipt := range p.f.PaidQuests {
		if receipt.GearID != "" && prior[id].GearID == "" {
			count++
		}
	}
	if p.v.Level != 20 || p.wipes != 0 || p.f.Leader != 0 || len(p.f.Equipment) != count {
		p.fail("wrong return after switching leaders")
	}
	for lead, id := range []string{"shoal_master", "shoal_chain", "shoal_reef"} {
		gear := p.f.PaidQuests[id].GearID
		hero := p.f.Lineup[lead]
		found := false
		for _, g := range p.f.Equipment {
			if g.ID != gear {
				continue
			}
			found = true
			wear := p.wear.items[g.ID]
			if !g.Equipped || g.OwnerID != hero || g.Level < 15 || wear == nil || wear.worn <= 0 || wear.source != "quest" {
				t.Fatal("missing earned companion upgrade", id, hero, g.ID)
			}
			t.Logf("Hand-in %s L%d %s %s %.1fs worn", hero, g.Level, id, g.Name, wear.worn)
		}
		if !found {
			t.Fatal("missing payout", id)
		}
	}
	t.Logf("Crew return %.1fs earned %d lifetime %d low HP %d%% downs %d", p.f.Elapsed-start, p.f.Progress.XP-xp, p.f.Progress.XP+hold.Company, p.low, p.downs)
}

func TestEarnedPatrolCircuit(t *testing.T) {
	root := os.Getenv("KITHLANDS_CIRCUIT_DIR")
	if root == "" {
		t.Skip("requires earned solo183.json and trio183.json at the Mint")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		for _, route := range []struct {
			until string
			foes  []string
		}{
			{"shoal_snag", []string{"shoal_snare", "shoal_brute"}},
			{"shoal_salt", []string{"shoal_slug", "shoal_hound", "shoal_sour"}},
		} {
			t.Run(name+"/"+route.until, func(t *testing.T) {
				p := trialMintRoad(t, filepath.Join(root, name+"183.json"), dir, 1+2*side)
				p.continuous, p.skipBunks = true, true
				pilotShoalRoute(p, dir, side, nil, "", route.until)
				f, c := p.f, p.campaign
				start, xp, gold := f.Elapsed, f.Progress.XP, f.Gold
				bag, kills, food, water, deaths := c.pilesTaken, c.kills, f.count("ration"), f.count("water"), c.downs
				routePoints := make([]point, 0, len(route.foes))
				for _, id := range route.foes {
					i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
					if i < 0 {
						t.Fatal("missing patrol", id)
					}
					routePoints = append(routePoints, f.Foes[i].point)
				}
				walked, claims := c.walked, len(f.PaidQuests)
				for lap := 1; lap <= 3; lap++ {
					for _, dest := range routePoints {
						walkShore(c, []point{dest})
						for _, pile := range slices.Clone(c.v.Loot) {
							if pile.point.dist(dest) > 14 {
								continue
							}
							walkShore(c, []point{pile.point})
							c.turn("")
						}
					}
					if c.wipes > 0 || len(f.PaidQuests) != claims || c.f != f {
						c.fail("patrol interrupted or rewarded by a quest")
					}
					seconds := f.Elapsed - start
					t.Logf("Circuit %s %s lap %d seconds %.1f metres %.1f kills %d xp %d xp/min %.1f coins %+d piles %d food %d water %d downs %d", name, route.until, lap, seconds, c.walked-walked, c.kills-kills, f.Progress.XP-xp, 60*float64(f.Progress.XP-xp)/seconds, f.Gold-gold, c.pilesTaken-bag, food-f.count("ration"), water-f.count("water"), c.downs-deaths)
				}
				if c.kills <= kills || c.walked <= walked || f.Elapsed <= start {
					c.fail("no moving patrol sample")
				}
			})
		}
	}
}

func TestPatrolReturns(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the earned island saves")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"solo", "trio"} {
		for _, id := range []string{"shoal_snare", "shoal_brute", "shoal_slug"} {
			t.Run(name+"/"+id, func(t *testing.T) {
				p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
				c := p.campaign
				f := c.f
				e := f.foe(id)
				if e == nil || e.HP <= 0 {
					t.Fatal("missing patrol", id)
				}
				f.warpInFormation(e.point.add(point{Z: -9}))
				c.v = f.frame(false)
				c.collectNearby = true
				c.provisioned = true
				start, xp, gold, stock := f.Elapsed, f.Progress.XP, f.Gold, f.count("ration")
				var times []float64
				down := false
				for c.ticks < 2100 && f.Elapsed-start < 180 && c.wipes == 0 {
					if !down && e.HP == 0 {
						times = append(times, f.Elapsed-start)
					}
					down = e.HP == 0
					switch {
					case c.v.Combat:
						c.fight()
					case down || f.engaging != "":
						c.turn("")
					default:
						c.turn("engage:" + id)
					}
				}
				elapsed := f.Elapsed - start
				if elapsed <= 0 || c.ticks >= 2100 || len(times) < 2 && c.wipes == 0 {
					t.Fatal("did not reach patrol", id)
				}
				gain := f.Progress.XP - xp
				t.Logf("Patrol %s %s L%d at %.1f in %.1fs XP %d (%.1f/min) gold %+d piles %d rations %d low %d%% wipes %d", name, id, e.Level, times, elapsed, gain, 60*float64(gain)/elapsed, f.Gold-gold, c.pilesTaken, stock-f.count("ration"), c.low, c.wipes)
			})
		}
	}
}

func (p *pilgrimage) bunk(id string) {
	if !p.skipBunks {
		p.visit(id)
	}
}

func TestDirectTrio(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires an earned post-Mint trio183.json")
	}
	dir := trialBandDir(t)
	for _, road := range []string{"orchard", "islands"} {
		t.Run(road, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
			p.continuous, p.skipBunks = true, true
			f := p.f
			if f.Progress.Size != 3 || p.v.Level != 15 || !f.done("salt_wages") || f.done(shoalPass) || f.done("coal_wind") {
				t.Fatal("expected post-Mint trio")
			}
			start := f.Elapsed
			if road == "islands" {
				pilotShoals(p, dir, 1)
				pilotLightship(p, dir, 1)
			} else {
				orchardPassage(p, dir, 1, hold, true)
			}
			if p.f != f || p.v.Level != 20 || p.wipes != 0 {
				p.fail("incomplete direct route")
			}
			t.Logf("Direct %s %.1fs combat=%.1fs encounters=%d kills=%d low=%d%% downs=%d wipes=%d rests=%d HP restored=%d", road, f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.encounters, p.kills, p.low, p.downs, p.wipes, p.budget.rests, p.budget.hp)
			p.continuous = false
			p.checkpoint("Direct final reload")
		})
	}
}

func TestReserveOrchard(t *testing.T)    { reserveOrchard(t, false, true) }
func TestContinuousOrchard(t *testing.T) { reserveOrchard(t, true, true) }
func TestMainOrchard(t *testing.T)       { reserveOrchard(t, true, false) }
func reserveOrchard(t *testing.T, continuous, meadow bool) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the solo183.json and trio183.json directory")
	}
	dir := trialBandDir(t)
	routes := []string{"solo", "trio"}
	if continuous && os.Getenv("KITHLANDS_ORCHARD_RECOVERY") == "1" {
		routes = append(routes, "packed", "restock")
	}
	for _, name := range routes {
		t.Run(name, func(t *testing.T) {
			side, source := 0, "solo"
			if name == "trio" {
				side, source = 1, "trio"
			}
			p, hold := reservePilot(t, filepath.Join(root, source+"183.json"), dir)
			p.shopAtShift = name == "restock"
			p.provisioned = name == "packed" || p.shopAtShift
			p.skipBunks = p.provisioned
			p.continuous = continuous
			if continuous {
				auditCap(p, "coal_roof")
			}
			initial := p.f
			if p.f.Progress.Size != 1+side*2 || !p.f.done("salt_wages") || p.f.done("coal_wind") || p.v.Level > 15 {
				t.Fatal("expected post-Mint founder before Orchard")
			}
			start, xp := p.f.Elapsed, p.f.Progress.XP
			orchardPassage(p, dir, side, hold, meadow)
			if p.v.Level != 20 || p.wipes != 0 || p.f.Progress.XP+p.f.XPCredit < p.f.rules.Levels[19] {
				p.fail("missed trial Orchard return")
			}
			for _, id := range []string{"coal_lift", "coal_draft"} {
				gear := p.f.PaidQuests[id].GearID
				w := p.wear.items[gear]
				if w == nil || w.worn <= 0 || w.source != "quest" {
					t.Fatal("unworn trial gear", id, gear)
				}
			}
			if continuous {
				if p.f != initial {
					p.fail("replaced Orchard session")
				}
				t.Logf("Continuous Orchard %s %.1fs combat=%.1fs encounters=%d kills=%d low=%d%% downs=%d wipes=%d rests=%d HP restored=%d", name, p.f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.encounters, p.kills, p.low, p.downs, p.wipes, p.budget.rests, p.budget.hp)
				p.continuous = false
				p.checkpoint("Orchard final reload")
			}
			t.Logf("Orchard return %.1fs earned %d lifetime %d credit %d low HP %d%% downs %d", p.f.Elapsed-start, p.f.Progress.XP-xp, p.f.Progress.XP+hold.Company, p.f.XPCredit+hold.Credit, p.low, p.downs)
		})
	}
}

func orchardPassage(p *pilgrimage, dir string, side int, hold bandReserve, meadow bool) {
	orchardToReach(p, dir, side, hold, meadow)
	p.route("salt_back", "sun_back", "camp")
	if !p.keepingMintKit() {
		p.campFit()
	}
	p.checkpoint("Orchard return")
	reserveGear(p, hold)
}

func orchardToReach(p *pilgrimage, dir string, side int, hold bandReserve, meadow bool) {
	party := side == 1
	var before journeyBudget
	if p.skipBunks && p.provisioned {
		before = *p.budget
	}
	orchardApproach(p, side, 2-side, meadow)
	if p.roadStories {
		pilotSliceDelivery(p, side+1)
	}
	reserveGear(p, hold)
	pilotYardRoute(p, dir, false, 4, false, nil, p.continuous)
	hunt := party && p.directCoal == ""
	pilotSounding(p, dir, hunt)
	reserveGear(p, hold)
	pilotKilnChoir(p, dir, side+1, hunt)
	if p.skipBunks && p.provisioned {
		b := *p.budget
		b.food -= before.food
		b.water -= before.water
		b.aid -= before.aid
		b.mealsSpent -= before.mealsSpent
		b.rests -= before.rests
		left, _ := p.f.recoveryStock()
		p.t.Logf("Packed Orchard meals=%d water=%d aid=%d charged=%d left=%d stops=%d", b.food, b.water, b.aid, b.mealsSpent, left, b.rests)
		if b.rests != 0 || !party && b.food == 0 || b.mealsSpent != b.food {
			p.fail("expected recovery from carried meals")
		}
	}
	pierChoice(p.campaign, coalHome, ":back")
}

func approachYard(p *pilgrimage, side int) { orchardApproach(p, side, 2-side, true) }
func orchardApproach(p *pilgrimage, side, water int, meadow bool) {
	party := side == 1 && p.directCoal == ""
	p.previous = p.f.Elapsed
	p.prepared = true
	p.refit()
	if !p.f.wild.Reach.inside(p.f.anchor()) {
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	}
	pilotCoal(p, party, side+1, 2)
	if meadow {
		pilotMeadow(p, party)
	}
	pilotCoal(p, party, side+1, 3)
	pilotSpill(p, side+1, water)
	p.checkpoint("Orchard before yard")
}
