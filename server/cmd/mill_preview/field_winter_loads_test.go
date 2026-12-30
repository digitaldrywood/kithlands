package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWinterLoads(t *testing.T) {
	for _, team := range []bool{false, true} {
		for i := 0; i < 4; i++ {
			t.Run(fmt.Sprintf("level%d/party%t", 6+i, team), func(t *testing.T) {
				makeField := fresh
				if team {
					makeField = marchingTrio
				}
				f := makeField(t)
				f.openSchool()
				j := f.secondToll.cargo.Jobs[i]
				q := j.Quest
				f.awardXP(f.rules.Levels[q.Level-2] - f.Progress.XP)
				f.warp(f.place(q.NPC).point)
				for _, prev := range f.secondToll.cargo.Jobs[:i] {
					f.questItem("done:"+prev.Quest.ID, 1)
				}
				if f.questAction("quest:accept:" + q.ID) {
					t.Fatal("offered early")
				}
				f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
				f.rest(&f.Progress)
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "haul.json")}
				pilotLoad(p, i, team)
			})
		}
	}
}

func (p *pilgrimage) packWinterMeals(host string) {
	c := p.campaign
	stock := c.f.secondToll.cargo.Provisions
	if p.continuous && c.f.Progress.Size == 1 && c.f.count(stock.Food) < stock.Meals {
		shop := stock.Stops[host] + "_trade"
		c.visit(shop)
		for range stock.Meals - c.f.count(stock.Food) {
			c.turn("buy:" + stock.Food)
		}
		if c.f.count(stock.Food) < stock.Meals {
			p.fail("could not stock up at " + shop)
		}
		c.t.Logf("Restocked at %s, %d meals and %d gold", shop, c.f.count(stock.Food), c.f.Gold)
	}
}

func pilotLoad(p *pilgrimage, i int, team bool) {
	c := p.campaign
	j := c.f.secondToll.cargo.Jobs[i]
	q := j.Quest
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	if !team && (i == 0 || i == 2) {
		p.packWinterMeals(q.NPC)
	}
	c.acceptQuest(q.ID)
	if row := c.utilityRow(q.ID); !row.Local || row.Action != "use:"+j.Step.Site {
		c.fail("misdirected cargo " + row.Action)
	}
	choice := 0
	if team {
		choice = 1
	}
	for _, id := range j.Foes {
		if c.f.foe(id) != nil {
			c.fail("premature cargo ambush")
		}
	}
	c.visit(j.Step.Site)
	if c.v.Council == nil || len(c.v.Council.Replies) <= choice || c.v.Council.Replies[choice].ID != fmt.Sprintf("toll:%s:0:%d", j.Step.Site, choice) {
		c.fail("missing winter load choice")
	}
	if j.ExtraXP > 0 {
		bonus := c.f.questXP(q.Level, q.XP+j.ExtraXP) - c.f.questXP(q.Level, q.XP)
		if len(c.v.Council.Replies) < 2 || !strings.Contains(c.v.Council.Replies[1].Label, fmt.Sprintf("+%d XP", bonus)) {
			c.fail("missing full load bonus")
		}
	}
	clock, combat, meals := c.f.Elapsed, c.combat, c.meals
	c.turn("reply:" + c.v.Council.Replies[choice].ID)
	for n, id := range j.Foes {
		e := c.f.foe(id)
		if n <= choice && (e == nil || e.Level != q.Level || !e.Chasing) || n > choice && e != nil {
			c.fail("bad defender " + id)
		}
	}
	for tick := 0; tick < 420 && c.f.Marks[cargoDefense] != 0 && c.wipes == 0; tick++ {
		c.fight()
	}
	c.t.Logf("Load %s L%d party %d combat %.1fs total with recovery %.1fs meals %d HP %v route minHP %d%% downs %d", q.ID, c.v.Level, c.f.Progress.Size, float64(c.combat-combat)*fieldPulse.Seconds(), c.f.Elapsed-clock, c.meals-meals, c.f.Progress.HP, c.low, c.downs)
	if c.f.progress(q) != 1 || c.f.Marks[cargoDefense] != 0 {
		c.fail("load lost " + q.ID)
	}
	p.checkpoint("Cargo recovered")
	pierChoice(c, j.Step.Site, fmt.Sprintf(":1:%d", 1-j.Finish.Correct))
	if c.f.progress(q) != 1 {
		c.fail("accepted damaged load")
	}
	pierChoice(c, j.Step.Site, fmt.Sprintf(":1:%d", j.Finish.Correct))
	c.visit(q.NPC)
	before := c.f.count(j.Item)
	want := c.f.questXP(q.Level, q.XP+choice*j.ExtraXP)
	if !strings.HasPrefix(c.utilityRow(q.ID).Reward, fmt.Sprintf("%d ", want)) {
		c.fail("wrong delivery preview")
	}
	c.claim(q.ID)
	p.checkpoint("Winter delivery")
	if c.f.PaidQuests[q.ID].XP != want {
		c.fail("wrong cargo bonus")
	}
	if c.f.count(j.Item) != before+choice+1 || !c.f.done(q.ID) || c.f.questAction("quest:"+q.ID) {
		c.fail("wrong delivery")
	}
	c.t.Logf("Load receipt %s %.1fs XP %d to %d kills %d %s x%d", q.ID, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, j.Item, choice+1)
}

func TestPilotWinterLoads(t *testing.T) {
	mode := os.Getenv("KITHLANDS_LOAD")
	if mode != "1" && mode != "solo" {
		t.Skip("set KITHLANDS_LOAD=1 or solo for the fresh winter supply route")
	}
	c := pilotFounder(t, "cleave")
	c.provisioned = mode == "solo"
	pilotWinterLoads(c, mode)
}

func (p *pilgrimage) practiceForCargo(r wildRegion, q questDef) {
	c := p.campaign
	start := c.f.Progress.XP
	for range 500 {
		if c.v.Combat {
			c.fight()
			continue
		}
		if c.v.Level >= q.Level {
			c.t.Logf("Qualified for %s from %d to %d XP with ordinary patrols", q.ID, start, c.f.Progress.XP)
			p.visit(r.ID + "_camp")
			return
		}
		if len(c.f.path) > 0 || c.f.engaging != "" {
			c.turn("")
			continue
		}
		site, lead := c.f.winterPractice()
		if lead == "" || !strings.HasSuffix(site.ID, "_ground") {
			c.fail("missing patrol advice for " + q.ID)
		}
		if !c.f.near(site) {
			c.input(fieldCommand{Go: true, point: site.point})
			continue
		}
		id := strings.TrimSuffix(site.ID, "_ground")
		if e := c.f.foe(id); e != nil && e.HP > 0 {
			c.turn("engage:" + id)
		} else {
			c.turn("")
		}
	}
	c.fail("could not reach " + q.ID)
}

func pilotWinterDeliveries(p *pilgrimage, first int, party bool) {
	c := p.campaign
	for i := first; i < 4; i++ {
		if i == 2 {
			if branch := os.Getenv("KITHLANDS_FUEL_BRANCH"); branch != "" {
				pilotFuel(p, branch)
			} else if local := c.f.wild.Regions[2]; c.v.Level < 8 && !c.f.done(local.Hunt.Host) {
				p.visit(local.Hunt.Host)
				p.turn("reply:accept:" + local.Hunt.Host)
				p.completeDistrictHunt(local)
				p.visit(local.ID + "_camp")
			}
			p.visit("clinker_down")
		}
		r := c.f.wild.Regions[2+i/2]
		p.visit(r.ID + "_camp")
		if i == 3 && os.Getenv("KITHLANDS_RIDGE_BRANCH") != "" {
			pilotRidgeBranch(p, party)
		} else if c.v.Level < 6+i && !c.f.done(r.Hunt.Host) {
			p.visit(r.Hunt.Host)
			p.turn("reply:accept:" + r.Hunt.Host)
			p.completeDistrictHunt(r)
			p.visit(r.ID + "_camp")
		}
		p.campFit()
		p.checkpoint("Supply departure")
		if c.v.Level < c.f.secondToll.cargo.Jobs[i].Quest.Level {
			p.practiceForCargo(r, c.f.secondToll.cargo.Jobs[i].Quest)
		}
		if i == 3 && os.Getenv("KITHLANDS_DRAY_SLED") == "1" {
			pilotMedicineSled(p)
			continue
		}
		pilotLoad(p, i, party)
		if i == 1 && os.Getenv("KITHLANDS_FIT_SMITH") == "1" {
			pilotSmithOrder(p)
		}
		if mode := os.Getenv("KITHLANDS_WATER_SHARE"); i == 1 && (mode == "equal" || mode == "ward") {
			pilotQuench(c, mode, true)
			p.checkpoint("First quench")
		}
		if i == 2 && os.Getenv("KITHLANDS_HANDLINE") == "1" {
			pilotHandline(p, 2)
		}
	}
}

func pilotWinterLoads(c *campaign, mode string) *pilgrimage {
	return pilotWinterRoute(c, mode, false)
}
func pilotWinterRoute(c *campaign, mode string, stopAtReeds bool) *pilgrimage {
	return pilotWinterRules(c, mode, stopAtReeds, "")
}

func pilotWinterRules(c *campaign, mode string, stopAtReeds bool, rules string) *pilgrimage {
	if c.f.hero(c.f.Lineup[c.f.Leader]).ClassID != "oath" {
		pilotLesson(c)
	}
	pilotSupply(c)
	return pilotWinterDeparture(c, mode, stopAtReeds, rules)
}

func pilotWinterDeparture(c *campaign, mode string, stopAtReeds bool, rules string) *pilgrimage {
	t := c.t
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "winter-loads.json"), bonds: 1, trialDir: rules, continuous: rules != ""}
	if mode != "solo" {
		for _, id := range []string{"rook", "mira"} {
			p.visit("camp")
			p.recruit(id)
		}
		p.orders()
	} else {
		p.prepared = true
		p.collectNearby = true
		p.patrolQuests("letter")
		p.patrolQuests("watch")
		p.refit()
		p.route("market", "buy:potion", "buy:potion")
	}
	if c.fullStories && os.Getenv("KITHLANDS_APPRENTICE_ROUTE") != "" {
		pilotAcross(c, true, mode != "solo", func(string) {})
	}
	reed := os.Getenv("KITHLANDS_REED") == "1"
	if reed && mode != "solo" {
		p.route("camp", "trade:learn:Weaving", "market", "buy:flax")
		if !c.f.canWeaveNet() {
			c.fail("missing net supplies")
		}
	}
	if choice := os.Getenv("KITHLANDS_VALE_FERRY"); choice != "" && mode == "solo" && reed {
		pilotValeFloodJourney(p, choice)
		return p.winterAfterReeds(mode, stopAtReeds, reed, true)
	}
	p.visit("roads")
	pilotTern(c, ternWest, false)
	if c.fullStories {
		pilotValeLine(c, mode, func(string) {})
		if os.Getenv("KITHLANDS_APPRENTICE_ROUTE") != "" {
			pilotDoor(c, mode != "solo", func(string) {})
		}
	}
	if os.Getenv("KITHLANDS_COAT") == "1" {
		playBellCoat(c, tank, func(string) {})
	}
	p.visit("brine_down")
	pilotHind(p, false)
	if mode == "solo" {
		r := c.f.wild.Regions[1]
		p.visit(r.Hunt.Host)
		p.turn("reply:accept:" + r.Hunt.Host)
		if os.Getenv("KITHLANDS_BEE_LINE") == "1" {
			pilotBeeLine(c, nil, nil)
		} else {
			p.completeDistrictHunt(r)
		}
		p.refit()
	}
	p.checkpoint("Ready for Sootscar")
	p.visit("rowan_down")
	pilotWinterDeliveries(p, 0, mode != "solo")
	if reed {
		p.visit("rime_camp")
		pilotReedBait(p, mode != "solo", mode != "solo", os.Getenv("KITHLANDS_CROWN_BAIT"))
	}
	return p.winterAfterReeds(mode, stopAtReeds, reed, false)
}
func (p *pilgrimage) winterAfterReeds(mode string, stopAtReeds, reed, vale bool) *pilgrimage {
	t, c := p.t, p.campaign
	if stopAtReeds {
		return p
	}
	if reed && os.Getenv("KITHLANDS_FREIGHT") == "1" {
		p.visit("rime_camp")
		p.campFit()
		dive := os.Getenv("KITHLANDS_DIVE") == "1" && os.Getenv("KITHLANDS_SALT") == "1"
		hunt := dive && !vale && mode == "solo" && os.Getenv("KITHLANDS_HOUSE") != "1"
		if hunt {
			r := c.f.wild.Regions[3]
			if !c.f.done(r.Hunt.Host) {
				p.visit(r.Hunt.Host)
				p.turn("reply:accept:" + r.Hunt.Host)
				p.completeDistrictHunt(r)
				p.visit("rime_camp")
			}
		}
		pilotFreight(p, mode != "solo" || hunt || vale)
		if os.Getenv("KITHLANDS_SALT") == "1" {
			route := 3
			if mode == "solo" && !hunt && !vale {
				route = 1
			}
			if vale {
				p.arriveWithLine(route, p.claimSaltFitting, func(bool) { pilotPuntLine(p, func(string) {}) })
			} else {
				pilotSaltArrival(p, route)
			}
			if dive {
				path := 1
				if mode == "solo" {
					path = 2
				}
				pilotSaltDive(p, path, path)
				if os.Getenv("KITHLANDS_NIGHT") == "1" {
					p.visit("salt_camp")
					p.campFit()
					pilotNight(p, 4, path)
					pump := os.Getenv("KITHLANDS_PUMP_ROAD") == "1" && os.Getenv("KITHLANDS_WEST_ROAD") == ""
					if west := os.Getenv("KITHLANDS_WEST_ROAD"); west != "" {
						pilotNight(p, 5, path)
						pilotWestRoad(p, path, west)
					} else {
						p.sharesRecovery()
						pilotSaltWorks(p, false, 3)
						if mode == "solo" {
							if p.continuous {
								p.packForLinn()
							}
							p.sharesRecovery()
						}
						pilotSaltSound(p, false, path, 1)
						pilotNight(p, 5, path)
						pilotSaltWorks(p, false, 4)
						if mode == "solo" {
							p.sharesRecovery()
						}
						if pump {
							pilotPumpEvidence(p, path)
						} else {
							pilotSaltSound(p, false, path, 3)
						}
					}
					if !pump && mode != "solo" && c.v.Level >= 14 {
						switch trial := os.Getenv("KITHLANDS_PRESS"); trial {
						case "active", "signal", baitBuy, baitPack:
							pilotPress(p, trial)
						default:
							pilotSaltSound(p, true, path, 4)
						}
					}
					if os.Getenv("KITHLANDS_MINT") == "1" {
						if os.Getenv("KITHLANDS_WRIT") == "trace" {
							pilotMintShift(p, path, mode != "solo", nil, pilotTraceSale)
							if p.f.Marks[householdCase] != saleStopped || !p.f.done("salt_payroll") {
								p.fail("lost household stay")
							}
						} else {
							pilotMint(p, path, mode != "solo")
						}
						if pump {
							pilotPayWindow(p, path)
						}
						p.checkpoint("Paid shift")
						if os.Getenv("KITHLANDS_VENDOR_FORK") == "1" && p.v.Level < 15 {
							if p.v.Pinned != storeQuest {
								p.fail("lost Maud at cage")
							}
							pilotLandingOrder(p, p.f.Marks[houseShift], true, false, func(label string) { p.saveMintGuide("order-" + label) })
						}
						if os.Getenv("KITHLANDS_COAL") == "1" {
							if os.Getenv("KITHLANDS_MEADOW") == "1" {
								pilotCoal(p, mode != "solo", 3-path, 2)
								pilotMeadow(p, mode != "solo")
							}
							pilotCoal(p, mode != "solo", 3-path, 3)
							pilotSpill(p, 3-path, path)
							p.checkpoint("Orchard return")
							if os.Getenv("KITHLANDS_HOIST") == "1" {
								pilotYard(p, fieldShared, false, 1)
								p.checkpoint("Glass reclaimed")
								if os.Getenv("KITHLANDS_TRIAL_BAND") == "1" {
									t.Run("trial", func(t *testing.T) { pilotKilnReturn(t, p, mode != "solo") })
								}
							}
						}
					}
				}
			}
			p.visit("salt_back")
			p.checkpoint("Customs return")
		}
		p.visit("sun_back")
	} else {
		p.visit("rime_back")
	}
	p.checkpoint("Loads home")
	return p
}

func pilotKilnReturn(t *testing.T, p *pilgrimage, party bool) {
	t.Helper()
	trial := *p
	trial.path = filepath.Join(t.TempDir(), "copy.json")
	branch := *p.campaign
	branch.t = t
	branch.wear = nil
	branch.gearReceived = maps.Clone(p.gearReceived)
	branch.gearEquipped = maps.Clone(p.gearEquipped)
	branch.upgradeSources = maps.Clone(p.upgradeSources)
	branch.techniqueHits = maps.Clone(p.techniqueHits)
	branch.patrolCasts = maps.Clone(p.patrolCasts)
	branch.patrolStops = maps.Clone(p.patrolStops)
	branch.patrolImpacts = maps.Clone(p.patrolImpacts)
	trial.campaign = &branch
	dir := trialBandDir(t)
	trialCheckpoint(&trial, dir)
	branch.measureGearWear()
	trial.report("Copied at cap")
	pilotYard(&trial, dir, false, 4)
	if os.Getenv("KITHLANDS_SOUNDING") != "1" {
		return
	}
	pilotSounding(&trial, dir, party)
	if os.Getenv("KITHLANDS_CHOIR") != "1" {
		return
	}
	valve := 1
	if party {
		valve = 2
	}
	pilotKilnChoir(&trial, dir, valve, party)
	trial.report("Kiln return")
	pierChoice(&branch, coalHome, ":back")
	trial.visit("salt_back")
	trial.visit("sun_back")
	trialCheckpoint(&trial, dir)
	if party && os.Getenv("KITHLANDS_GANGPLANK") == "1" {
		trial.visit("camp")
		pilotGangplank(&branch)
		trialCheckpoint(&trial, dir)
		if choice := trial.f.learnedDrill(trial.f.Lineup[trial.f.Leader]); choice == nil || !choice.Chosen {
			trial.fail("lost Warden stance after the return")
		}
	}
	trial.report("Trial home")
}

func TestPilotVendorRoad(t *testing.T) {
	if os.Getenv("KITHLANDS_VENDOR_ROAD") != "1" {
		t.Skip("set KITHLANDS_VENDOR_ROAD=1 to test solo supplies through the Sound")
	}
	for _, flag := range []string{"REED", "FREIGHT", "SALT", "DIVE", "HOUSE", "NIGHT"} {
		t.Setenv("KITHLANDS_"+flag, "1")
	}
	if os.Getenv("KITHLANDS_VENDOR_FORK") == "1" {
		testVendorFork(t)
		return
	}
	c := pilotFounder(t, "oath")
	c.provisioned = true
	p := pilotWinterLoads(c, "solo")
	if p.f.Progress.Size != 1 || len(p.f.Studies["alden"].Primaries) != 0 || p.f.secondarySkill("Cooking") != 0 || p.f.secondarySkill("First Aid") != 0 || !p.f.done("salt_cove") {
		p.fail("vendor route missed the Sound or required a craft")
	}
	p.checkpoint("Untrained at home")
}

func TestCargoWithdrawal(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	j := f.secondToll.cargo.Jobs[0]
	q := j.Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing coke recovery")
	}
	start := func(size int) {
		t.Helper()
		f.warp(f.place(j.Step.Site).point)
		use(t, f, j.Step.Site)
		card := f.tollCard()
		if card == nil || len(card.Replies) != 2 {
			t.Fatal("missing loading options")
		}
		pulse(f, fieldCommand{Action: "reply:" + card.Replies[size-1].ID})
	}
	start(2)
	if !f.cargoEngaged() {
		t.Fatal("not defending")
	}
	f = reloadOrders(t, f)
	f.checkCargoDefense()
	if !f.cargoEngaged() || f.Marks[cargoDefense] != 1 {
		t.Fatal("lost defenders")
	}
	xp := f.Progress.XP
	e := f.foe(j.Foes[0])
	f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
	if e.HP > 0 || f.progress(q) != 0 || f.Progress.XP != xp || f.foe(j.Foes[1]) == nil {
		t.Fatal("early payout or early finish")
	}
	f.warp(f.place(q.NPC).point)
	f.checkCargoDefense()
	if f.cargoEngaged() || f.Marks[cargoDefense] != 0 || f.progress(q) != 0 {
		t.Fatal("retreat failed to reset load")
	}
	for i := range f.Foes {
		if f.Foes[i].ID == j.Foes[0] || f.Foes[i].ID == j.Foes[1] {
			f.advanceFoe(i, 500)
			if f.Foes[i].HP > 0 {
				t.Fatal("defender spawned on the road")
			}
		}
	}
	start(1)
	if f.foe(j.Foes[1]) != nil || f.foe(j.Foes[0]) == nil || f.Marks["haul:"+q.ID] != 1 {
		t.Fatal("retry kept larger load")
	}
}

func TestDrayCounter(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	jobs := f.secondToll.cargo.Jobs
	j := jobs[3]
	f.awardXP(f.rules.Levels[j.Quest.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(j.Quest.NPC).point)
	for _, prior := range jobs[:3] {
		f.questItem("done:"+prior.Quest.ID, 1)
	}
	if !f.questAction("quest:accept:" + j.Quest.ID) {
		t.Fatal("missing medicine job")
	}
	f.warp(f.place(j.Step.Site).point)
	f.cargoReply(j.Step.Site, "0:1")
	i, hound := f.liveFoe(j.Foes[1])
	if hound == nil || hound.Timer != 4 || f.foe(j.Foes[0]).Timer != 0 {
		t.Fatal("missing staggered guards")
	}
	trap := f.currentPatrol(i).Trap
	f.advanceFoe(i, 3.85)
	if liveBlast(hound) {
		t.Fatal("hound opened early")
	}
	f.advanceFoe(i, .16)
	if hound.Cast != trap.Opener.Name || hound.Remaining < 2 {
		t.Fatal("missing first warning", hound.fieldCast)
	}
	hound.Threat = [3]float64{20, 10, 0}
	hound.HP = hound.MaxHP / 2
	interrupted := copyCareer(t, f)
	dog := &interrupted.Foes[i]
	interrupted.stopCast(dog)
	interrupted.advanceFoe(i, .05)
	if !dog.BraceSpent || dog.Cast == trap.FollowUp.Name {
		t.Fatal("interrupted crack still triggered a slab")
	}
	for slot := range f.Progress.Size {
		f.Members[slot] = point{X: hound.AOEX + 4, Z: hound.AOEZ}
	}
	f.advanceFoe(i, hound.Remaining+.01)
	f.advanceFoe(i, .05)
	if !hound.BraceSpent || hound.Cast != trap.FollowUp.Name || !trap.braced(hound) {
		t.Fatal("missed crack did not trigger the delayed fall", hound.fieldCast)
	}
	f = reloadOrders(t, f)
	hound = &f.Foes[i]
	f.stopCast(hound)
	f.advanceFoe(i, .05)
	if !hound.BraceSpent || hound.Cast == trap.FollowUp.Name || trap.braced(hound) {
		t.Fatal("fall repeated after interrupt and reload")
	}
}

func TestPilotPumpOrder(t *testing.T) {
	src := os.Getenv("KITHLANDS_PUMP_REPLAY")
	if src == "" {
		t.Skip("requires an earned L7 solo save after the pump delivery")
	}
	for index, mode := range []string{"Fox", "Oak", "keep"} {
		t.Run(mode, func(t *testing.T) {
			path := restSaveCopy(t, src)
			c := restReplay(t, path)
			c.walkQuests, c.dodgeWarnings, c.provisioned, c.collectNearby = true, true, true, true
			c.measureGearWear()
			p := &pilgrimage{campaign: c, path: path, prepared: true}
			d := &c.f.secondToll.cargo
			site := d.Jobs[0].Step.Site
			ore := d.Jobs[0].Item
			start, gold, held := c.f.Elapsed, c.f.Gold, c.f.count(ore)
			c.visit(site)
			card := c.v.Council
			if card == nil || len(card.Replies) != 3 || card.Replies[0].Preview == "" || card.Replies[0].Preview == card.Replies[1].Preview {
				c.fail("no pump smith comparison")
			}
			t.Logf("Offer %.1fs after delivery · %s · %s · %v", c.f.Elapsed-start, card.Question, card.Clue, card.Replies)
			if out := os.Getenv("KITHLANDS_PUMP_PROOF"); out != "" {
				if err := c.f.save(filepath.Join(out, mode+"-pump.json")); err != nil {
					t.Fatal(err)
				}
			}
			action := "reply:" + card.Replies[index].ID
			c.turn(action)
			if mode != "keep" {
				c.turn(action)
				g := c.f.cargoWeapon(d.Forge.affixes[index])
				c.turn("equip:" + g.ID)
				gold -= d.Forge.Price
				held--
			}
			p.checkpoint("Pump fitting")
			if c.f.Gold != gold || c.f.count(ore) != held || c.f.cargoForgeOpen(site) != (mode == "keep") {
				c.fail("pump receipt")
			}
			if mode != "keep" && c.f.rewardLoadout(c.f.hero("alden")).worn[d.Forge.Slot].Affix != mode {
				c.fail("lost weapon")
			}
			pilotWinterDeliveries(p, 2, false)
			p.checkpoint("Wick and dose")
			if c.downs != 0 || c.v.Level < 9 {
				c.fail("winter deliveries")
			}
		})
	}
}

func TestPumpSmith(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.cargo
	q := d.Jobs[1].Quest
	site := f.place(d.Jobs[0].Step.Site)
	f.warp(site.point)
	f.detourHost = site.ID
	if f.cargoForgeOpen(site.ID) {
		t.Fatal("opened before repair")
	}
	f.questItem("done:"+q.ID, 1)
	f.Gold = d.Forge.Price
	f.give(d.Jobs[0].Item, 1)
	if card := f.tollCard(); card == nil || len(card.Replies) != 1 {
		t.Fatal("offered to novice", card)
	}
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	n := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Leader, f.Progress.Size = 0, 1
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			h := f.hero(origin.ID)
			card := f.tollCard()
			if card == nil || len(card.Replies) != 3 || card.Replies[0].Preview == card.Replies[1].Preview {
				t.Fatal("missing weapon offers", origin.ID, class, card)
			}
			for _, a := range d.Forge.affixes {
				g := f.cargoWeapon(a)
				if g.Slot != "main_hand" || g.Level != q.Level || g.Value >= d.Forge.Price || f.requirement(g) != "" || g.Role != h.Role || f.fitted(g).Name != f.regalia(h).Main+" of the "+a.Name {
					t.Fatal("wrong weapon", origin.ID, class, g)
				}
				f.Equipment = []fieldItem{g}
				f.commerce("equip:" + g.ID)
				if f.rewardLoadout(h).worn[g.Slot].ID != g.ID {
					t.Fatal("cannot equip", class, g)
				}
				f.Equipment = nil
			}
			n++
		}
	}
	t.Logf("%d careers × 2 finishes", n)
}

func TestPumpDirections(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.cargo
	q := d.Jobs[1].Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(q.NPC).point)
	at := f.anchor()
	f.journalAction("pin:" + pumpRoute)
	if f.Pinned == pumpRoute || f.canTrackSmith() {
		t.Fatal("early order")
	}
	f.questItem("done:"+d.Jobs[0].Quest.ID, 1)
	f.questItem("done:"+q.ID, 1)
	f.Gold = d.Forge.Price
	f.setCount(d.Jobs[0].Item, 1)
	if !f.canTrackSmith() || f.frame(false).Guidance == pumpRoute {
		t.Fatal("unexpected automatic smith directions")
	}
	f.journalAction("pin:" + pumpRoute)
	f = reloadOrders(t, f)
	v := f.frame(false)
	if v.Pinned != pumpRoute || v.Guidance != pumpRoute || at != f.anchor() {
		t.Fatal("lost optional smith directions", v.Pinned, v.Guidance)
	}
	yardProof(t, f, "pump-pin.json")
	for _, row := range v.Quests {
		if row.ID != pumpRoute {
			continue
		}
		if !row.Offer || row.Action != "use:"+d.Jobs[0].Step.Site || !strings.Contains(row.Objective, "1/1") || !strings.Contains(row.Reward, f.regalia(f.hero(f.Lineup[f.Leader])).Main) {
			t.Fatal("wrong pump order", row)
		}
		f.journalAction("pin:auto")
		if f.Pinned == pumpRoute || f.Gold != d.Forge.Price || f.count(d.Jobs[0].Item) != 1 {
			t.Fatal("unpin charged the order")
		}
		return
	}
	t.Fatal("missing smith")
}

func TestPumpReceipt(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	d := &f.secondToll.cargo
	q := d.Jobs[1].Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	for _, id := range f.Lineup {
		m := f.Masteries[id]
		m.Training = f.Progress.XP
		f.Masteries[id] = m
	}
	f.questItem("done:"+q.ID, 1)
	site := f.place(d.Jobs[0].Step.Site)
	ore := d.Jobs[0].Item
	f.warp(site.point)
	f.detourHost = site.ID
	f.Gold = d.Forge.Price
	f.setCount(ore, 1)
	card := f.tollCard()
	if card == nil || len(card.Replies) != 3 {
		t.Fatal("missing offer", card)
	}
	buy := "reply:" + card.Replies[0].ID
	f.journalAction("pin:" + pumpRoute)
	before, serial := len(f.Equipment), f.Serial
	f.memories = append(f.memories, questDef{ID: "reserved_ore", Item: ore, Goal: 1})
	f.Marks["accepted:reserved_ore"] = 1
	f.pierReply(buy)
	delete(f.Marks, "accepted:reserved_ore")
	f.memories = f.memories[:len(f.memories)-1]
	f.Gold--
	f.pierReply(buy)
	f.Gold++
	f.setCount(ore, 0)
	f.pierReply(buy)
	f.setCount(ore, 1)
	f.Leader = 1
	f.pierReply(buy)
	f.Leader = 0
	if !f.cargoForgeOpen(site.ID) || len(f.Equipment) != before || f.count(ore) != 1 || f.Gold != d.Forge.Price {
		t.Fatal("invalid order accepted")
	}
	f.pierReply(buy)
	f.pierReply(buy)
	if f.canTrackSmith() || f.Pinned == pumpRoute || f.cargoForgeOpen(site.ID) || len(f.Equipment) != before+1 || f.Gold != 0 || f.count(ore) != 0 || f.Serial != serial {
		t.Fatal("wrong price, quantity or serial")
	}
	f = reloadOrders(t, f)
	if f.cargoForgeOpen(site.ID) || len(f.Equipment) != before+1 {
		t.Fatal("lost receipt")
	}
}

func TestWickSling(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	j := f.secondToll.cargo.Jobs[2]
	q := j.Quest
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(q.NPC).point)
	for _, prev := range f.secondToll.cargo.Jobs[:2] {
		f.questItem("done:"+prev.Quest.ID, 1)
	}
	f.questItem("done:winter_rig", 1)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing wick job")
	}
	f.warp(f.place(j.Step.Site).point)
	use(t, f, j.Step.Site)
	if j.ExtraXP != 12 {
		t.Fatal("missing full bolt terms")
	}
	xp := f.Progress.XP
	pulse(f, fieldCommand{Action: "reply:toll:" + j.Step.Site + ":0:2"})
	for n, id := range j.Foes {
		e := f.foe(id)
		if e == nil || f.cargoBook(nil)[2].XP != q.XP {
			t.Fatal("premature bolt credit", n)
		}
		f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
		f = reloadOrders(t, f)
		if f.Progress.XP != xp {
			t.Fatal("paid before turn-in")
		}
	}
	if got := f.cargoBook(nil)[2]; got.XP != 59 || got.Benefit != j.FullBenefit {
		t.Fatal("missing earned bonus", got.XP, got.Benefit)
	}
	use(t, f, j.Step.Site)
	pulse(f, fieldCommand{Action: fmt.Sprintf("reply:toll:%s:1:%d", j.Step.Site, j.Finish.Correct)})
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || f.PaidQuests[q.ID].XP != 36 {
		t.Fatal("level 15 hand-in", f.PaidQuests[q.ID], f.Progress.Message)
	}
	f = reloadOrders(t, f)
	xp = f.Progress.XP
	if f.questAction("quest:"+q.ID) || f.Progress.XP != xp || f.PaidQuests[q.ID].XP != 36 {
		t.Fatal("paid twice")
	}
}

func pilotSmithOrder(p *pilgrimage) {
	c, f := p.campaign, p.f
	d := &f.secondToll.cargo
	site := d.Jobs[0].Step.Site
	start := f.anchor()
	gold := f.Gold
	price := f.fuelPrice()
	ore := f.count(d.Jobs[0].Item)
	if c.v.Guidance == pumpRoute {
		c.fail("weapon offer overrode guidance")
	}
	c.turn("pin:" + pumpRoute)
	yardProof(c.t, f, fmt.Sprintf("order-%d.json", f.Progress.Size))
	if c.v.Pinned != pumpRoute || c.v.Guidance != pumpRoute || start != f.anchor() {
		c.fail("smith track changed location or failed")
	}
	for _, row := range c.v.Quests {
		if row.ID == pumpRoute && row.Action != "use:"+site {
			c.fail("wrong smith lead " + row.Action)
		}
	}
	c.visit(site)
	card := c.v.Council
	if card == nil || len(card.Replies) != 3 || card.Replies[0].Preview == "" {
		c.fail("missing smith choice")
	}
	g := f.cargoWeapon(d.Forge.affixes[0])
	c.turn("reply:" + card.Replies[0].ID)
	if c.v.Pinned == pumpRoute || f.Gold != gold-price || f.count(d.Jobs[0].Item) != ore-1 || f.canTrackSmith() {
		c.fail("wrong smith receipt")
	}
	c.turn("equip:" + g.ID)
	if f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[d.Forge.Slot].ID != g.ID {
		c.fail("weapon not equipped")
	}
	p.checkpoint("Sootscar smith")
}
