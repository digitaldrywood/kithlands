package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShoalCrossings(t *testing.T) {
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			if f.place(shoalFerry).ID != "" || f.inShoals(f.anchor()) {
				t.Fatal("live ferry leak")
			}
			f.openSchool()
			f.awardXP(4919 - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			f.questItem("done:"+diveFinal, 1)
			f.questItem(diveRuling, i+1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, provisioned: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "tidal.json")}
			trialCheckpoint(p, dir)
			for _, id := range []string{shoalReturn, shoalPrefix + "kite", shoalPrefix + "bank"} {
				point := c.f.place(id).point
				grave, ok := c.f.graveyard(point)
				if !ok || grave != c.f.shoalGrave(point).point || !c.f.wild.Wilderness.inside(point) {
					t.Fatalf("isolated %s", id)
				}
			}
			pilotShoals(p, dir, i)
		})
	}
}

func (p *pilgrimage) islandBunk(id string) {
	if p.skipBunks {
		return
	}
	if p.continuous && p.provisioned {
		near := p.f.near(p.f.place(id))
		needed := false
		for _, m := range p.v.Party {
			if m.HP*2 < m.MaxHP || near && (m.HP < m.MaxHP || m.Mana < m.MaxMana) {
				needed = true
				break
			}
		}
		if !needed {
			return
		}
	}
	p.visit(id)
}

func TestIslandBunkStops(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.restAtBench()
	p := &pilgrimage{campaign: &campaign{t: t, f: f, provisioned: true, low: 100}, continuous: true}
	camp := f.place("camp")
	start := camp.add(point{X: 5})
	f.warpInFormation(start)
	f.Progress.HP[healer]--
	p.v = f.frame(false)
	p.islandBunk(camp.ID)
	if p.ticks != 0 || f.near(camp) {
		t.Fatal("left the road for a scratch")
	}
	f.warpInFormation(camp.point)
	p.v = f.frame(false)
	p.islandBunk(camp.ID)
	if p.walked > 0 || f.Progress.HP[healer] != f.member(f.Progress, healer).MaxHP {
		t.Fatal("missed a nearby rest")
	}
	ticks := p.ticks
	p.islandBunk(camp.ID)
	if p.ticks != ticks {
		t.Fatal("repeated a full rest")
	}
	f.warpInFormation(start)
	f.Progress.HP[healer] = 1
	p.v = f.frame(false)
	p.skipBunks = true
	p.islandBunk(camp.ID)
	if p.ticks != ticks {
		t.Fatal("lost no-bunk control")
	}
	p.skipBunks = false
	p.islandBunk(camp.ID)
	if !f.near(camp) || p.walked <= 0 || f.Progress.HP[healer] != f.member(f.Progress, healer).MaxHP {
		t.Fatal("no detour for a wounded companion")
	}
}

func pilotShoals(p *pilgrimage, dir string, side int) {
	pilotShoalLeads(p, dir, side, nil)
}

func pilotShoalLeads(p *pilgrimage, dir string, side int, leads map[string]int) {
	pilotShoalCrew(p, dir, side, leads, "")
}
func pilotShoalCrew(p *pilgrimage, dir string, side int, leads map[string]int, yew string) {
	pilotShoalRoute(p, dir, side, leads, yew, "")
}

func pilotShoalRoute(p *pilgrimage, dir string, side int, leads map[string]int, yew, until string) {
	pilotShoalPassage(p, dir, side, leads, yew, until, false, nil)
}

func bellCardCapture(c *campaign) func(string) {
	return func(site string) {
		if dir := os.Getenv("KITHLANDS_BELL_CARDS"); dir != "" {
			path := filepath.Join(dir, fmt.Sprintf("%d-%s.json", len(c.v.Party), site))
			if err := c.f.writeSave(path, os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
}

func pilotWatchWell(c *campaign, site, watch string) {
	c.t.Helper()
	kills, wipes, start := c.kills, c.wipes, c.f.Elapsed
	walk := fieldCommand{Go: true, point: c.f.place(site).point}
	c.input(walk)
	linked := false
	for i := 0; i < 860 && c.f.Marks[saltWatch] > 0 && c.wipes == wipes; i++ {
		if dog, guard := c.f.foe("shoal_barker"), c.f.foe("shoal_decoy"); !linked && dog != nil && guard != nil && dog.Chasing && guard.Chasing {
			linked = true
		}
		if c.v.Combat && !linked && c.f.foe("shoal_decoy") != nil {
			c.tick("engage:shoal_decoy")
		} else if c.v.Combat {
			c.fight()
		} else if len(c.f.path) == 0 {
			c.input(walk)
		} else {
			c.tick("")
		}
	}
	if !linked || c.kills != kills+2 || c.wipes != wipes || !c.f.wellOpen() {
		c.fail(fmt.Sprintf("salt watch linked=%v kills=%d wipes=%d mask=%d", linked, c.kills-kills, c.wipes-wipes, c.f.Marks[saltWatch]))
	}
	c.visit(site)
	capture := bellCardCapture(c)
	capture("well-" + watch + "-before")
	drink := c.f.secondToll.dive.Supper.Drink
	water := c.f.count(drink)
	want := wellWire
	if watch == "water" {
		want = wellWater
		water += c.f.secondToll.shoals.Crossing.Well.Bottles
	}
	replyPier(c, site, ":well:"+watch)
	if c.f.Marks[wellChoice] != want || c.f.count(drink) != water || want == wellWire && c.f.Marks[bellCharge] != 0 {
		c.fail("salt watch missed well choice " + watch)
	}
	capture("well-" + watch + "-after")
	c.t.Logf("Salt watch: linked pair to %s in %.1fs, %d drinks packed", watch, c.f.Elapsed-start, water)
}

func pilotShoalPassage(p *pilgrimage, dir string, side int, leads map[string]int, yew, until string, packet bool, afterChain func()) {
	c := p.campaign
	watch := ""
	if c.roles != nil && c.roles.matched != nil {
		watch = os.Getenv("KITHLANDS_MATCHED_WATCH")
		if watch != "" && watch != "water" && watch != "wire" {
			c.fail("expected KITHLANDS_MATCHED_WATCH=water or wire")
		}
	}
	d := c.f.secondToll.shoals
	if len(d.Jobs) == 0 {
		c.fail("no offer")
	}
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	p.prepared = true
	p.refit()
	if !c.f.wild.Reach.inside(c.f.anchor()) {
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	}
	if p.skipBunks && (side == 0 || os.Getenv("KITHLANDS_MATCHED_TIV") == "1") && c.f.count("ration") < 5 && c.f.done("salt_wages") {
		for _, bundle := range c.f.provisionBundles(courtLarder) {
			if bundle.Item != "ration" || bundle.Count < 10 || c.f.Gold < bundle.Price {
				continue
			}
			gold, stock := c.f.Gold, c.f.count(bundle.Item)
			pierChoice(c, courtLarder, ":"+bundle.action(gold))
			if c.f.Gold != gold-bundle.Price || c.f.count(bundle.Item) != stock+bundle.Count {
				c.fail("short stores for the crossing")
			}
			c.t.Logf("Packed %d trail rations for %d gold at the court larder", bundle.Count, bundle.Price)
			break
		}
	}
	if os.Getenv("KITHLANDS_MATCHED_TIV") == "1" && c.roles != nil && c.roles.matched != nil && c.f.Progress.Size == 1 && c.f.count("water") < 4 {
		for _, b := range c.f.provisionBundles(courtLarder) {
			if b.Item == "water" && c.f.Gold >= b.Price {
				gold, stock := c.f.Gold, c.f.count(b.Item)
				pierChoice(c, courtLarder, ":"+b.action(gold))
				if c.f.count(b.Item) != stock+b.Count || c.f.Gold != gold-b.Price {
					c.fail("missed ferry water")
				}
				break
			}
		}
	}
	pierChoice(c, shoalFerry, ":leave")
	for _, i := range []int{10, 17, 18, 19, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9} {
		j := d.Jobs[i]
		q := j.Quest
		if c.f.done(q.ID) || (i == 10 || i >= 17) && c.v.Level >= 15 {
			continue
		}
		if c.v.Level < q.Level {
			c.fail(fmt.Sprintf("gap %s at %d XP", q.ID, c.f.Progress.XP))
		}
		switch i {
		case 1:
			pierChoice(c, shoalFerry, ":cross")
		case 3:
			pierChoice(c, shoalPrefix+"shale", ":cross")
			if os.Getenv("KITHLANDS_TWIN_ROOTS") == "1" && c.f.Marks["accepted:"+rootQuest] != 0 {
				pilotGardenStop(c, 1, func(stage string) {
					if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
						if err := c.f.writeSave(filepath.Join(dest, stage+".json"), os.Link); err != nil {
							c.t.Fatal(err)
						}
					}
				})
			}
		case 6:
			pierChoice(c, shoalPrefix+"cod", ":cross")
		}
		p.islandBunk(c.f.shoalGrave(c.f.anchor()).ID)
		c.acceptQuest(q.ID)
		if q.ID == until {
			return
		}
		if i == 0 {
			mintGuide(p, q.ID, shoalFerry, false)
			if finish := os.Getenv("KITHLANDS_PACKET_ORDER"); finish != "" {
				pilotPacketOrder(p, finish)
			}
			if wearer := os.Getenv("KITHLANDS_PACKET_COAT"); wearer != "" {
				pilotPacketCoat(c, wearer)
			}
			pierChoice(c, shoalFerry, ":cross")
		}
		for n := range j.Steps {
			s := c.f.shoalStep(i, n)
			if out := os.Getenv("KITHLANDS_SURETY_PROOF"); out != "" && i < 2 {
				if err := c.f.writeSave(filepath.Join(out, fmt.Sprintf("%d-%d-%d.json", c.f.Progress.Size, i, n)), os.Link); err != nil {
					c.t.Fatal(err)
				}
			}
			if len(c.v.Party) == 1 {
				switch s.Site {
				case "toll_pier_shoal_cask":
					scoutShoal(c, s.Site, "shoal_slug", "shoal_hound", point{X: 12, Z: -2})
				case "toll_pier_shoal_rock":
					scoutShoal(c, s.Site, "shoal_raider", "shoal_crab", point{X: 11})
				}
			}
			mintGuide(p, q.ID, s.Site, true)
			if i == 8 && n == 1 && (os.Getenv("KITHLANDS_LAMP") == "flash" || os.Getenv("KITHLANDS_LAMP_PROOF") != "") {
				pilotLamp(p, s.Site)
			}
			if i == 9 && n == 0 && c.f.Marks[lampRoad] == lampEast && len(c.v.Party) == 1 {
				walkShore(c, []point{c.f.place(s.Site).point.add(point{X: -14})})
			}
			if lane := c.f.shelterGuard(i, n); lane != nil {
				if lane.Guard == "shoal_hound" && len(c.v.Party) == 1 {
					scoutLoft(c, s.Site, lane.Guard)
				}
				c.visit(s.Site)
				if c.f.shelterGuard(i, n) != nil {
					replyPier(c, s.Site, ":defend:"+lane.Guard)
					for k := 0; k < 350 && c.f.shelterGuard(i, n) != nil && c.wipes == wipes; k++ {
						if c.v.Combat {
							c.fight()
						} else {
							c.tick("")
						}
					}
				}
				if c.f.shelterGuard(i, n) != nil || c.wipes != wipes {
					c.fail("shelter still unsafe")
				}
			}
			press := func(k int) {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", n, k, c.f.Marks[shoalClicks]+c.f.Marks[shoalSignal]))
			}
			switch {
			case i == 9 && n == 0 && os.Getenv("KITHLANDS_MATCHED_TIV") == "1" && c.roles != nil && c.roles.matched != nil:
				c.visit(s.Site)
				pilotTiv(p, s.Site)
			case i == 9 && n == 0 && os.Getenv("KITHLANDS_MATCHED_CANVAS") == "1" && c.roles != nil && c.roles.matched != nil:
				c.visit(s.Site)
				pilotCanvas(p, s.Site)
			case i == 9 && n == 2 && c.f.Marks[provingRun] != 0:
				pilotLaunch(p, nil)
			case packet && i == 7 && n == 2:
				press(1)
			case packet && i == 7 && n == 3:
				for _, pull := range []string{":chair:1:6:0", ":chair:1:3:1", ":chair:2:6:1", ":chair:2:4:0", ":chair:2:2:0"} {
					pierChoice(c, s.Site, pull)
				}
			case packet && i == 0 && n == 0:
				press(side)
			case i == 0 && n == 0 && (os.Getenv("KITHLANDS_SURETY") == "ink" || side == 0 && os.Getenv("KITHLANDS_SURETY") != "stamp"):
				press(1)
			case packet && i == 6 && n == 0:
				press(1)
			case packet && i == 6:
				press(s.Correct)
			case i == 3 && n == 0 && watch != "":
				pierChoice(c, s.Site, ":alarm")
				if c.f.Marks[saltWatch] != 3 {
					c.fail("salt watch did not deploy")
				}
			case i == 3 && n == 1:
				if watch != "" {
					pilotWatchWell(c, s.Site, watch)
				} else {
					pilotQuietBoards(c)
				}
				press(s.Correct)
			case i == 2 && n == 0 && os.Getenv("KITHLANDS_TOW") != "":
				pierChoice(c, s.Site, ":tow:offer")
				replyPier(c, s.Site, []string{":tow:papers", ":tow:seal"}[side])
			case i == 2 && n == 1 && c.f.Marks[takePlan] == takeLive:
				pilotLoadedTow(p, os.Getenv("KITHLANDS_TOW"))
			case i == 2 && n == 1:
				if !p.continuous {
					for _, k := range []int{1, 1, 1} {
						press(k)
					}
					if c.f.Marks[shoalClicks] != 0 || c.f.progress(q) != n {
						c.fail("unsafe gear")
					}
				}
				press(0)
				trialCheckpoint(p, dir)
				press(1)
				press(1)
			case i == 5 && n == 0:
				start := c.f.Elapsed
				capture := bellCardCapture(c)
				if os.Getenv("KITHLANDS_BELL_CARDS") != "" {
					c.visit(s.Site)
					capture("signal")
				}
				price := c.f.secondToll.shoals.Echo.Price
				coins := c.f.Gold
				hired := side == 0 && coins >= price
				if hired {
					press(1)
				} else {
					press(0)
				}
				if hired && coins-c.f.Gold != price || !hired && c.f.Gold != coins {
					c.fail("signal wages")
				}
				for index := range 3 {
					s = c.f.shoalStep(i, n)
					mintGuide(p, q.ID, s.Site, true)
					if len(c.v.Party) == 1 && index < 2 {
						direction := 1.
						if index == 0 {
							direction = -1
						}
						bell := c.f.place(shoalPrefix + "cod").point
						walkShore(c, []point{bell.add(point{X: direction * 44})})
						if c.v.Party[0].HP*4 < c.v.Party[0].MaxHP*3 && !p.skipBunks {
							walkShore(c, []point{bell})
							p.visit("shoal_shale_cot")
							walkShore(c, []point{bell})
						}
					}
					c.visit(s.Site)
					capture(fmt.Sprintf("stop%d", index))
					if index == 1 && c.matchingRescues() {
						pilotRainCell(c, s.Site, p.saveMintGuide)
					}
					if len(c.f.shoalStep(i, n).Choices) == 0 {
						c.fail("silent post " + s.Site)
					}
					press(0)
					if c.v.Party[0].HP*2 < c.v.Party[0].MaxHP {
						p.islandBunk(c.f.shoalGrave(c.f.anchor()).ID)
					}
				}
				c.t.Logf("Signal walk %.1fs paid=%t", c.f.Elapsed-start, hired)
			case i == 5 && n == 2 && os.Getenv("KITHLANDS_ROLY") != "":
				pilotRolyLitter(c, s)
			case i == 6 && n == 0 && os.Getenv("KITHLANDS_ROLY") != "":
				c.visit(s.Site)
				saveRoly(c, "boots")
				replyPier(c, s.Site, ":roly")
				if c.f.Marks[rolyMark] != rolyBoots {
					c.fail("lost Roly’s boots")
				}
				replyPier(c, s.Site, ":"+c.f.shoalAnswer(i, n, s.Correct, s))
			case i == 5 && n == 1:
				tone := int(c.f.Seed & 1)
				if !p.continuous {
					press(1 - tone)
				}
				press(tone)
				trialCheckpoint(p, dir)
				press(1 - tone)
				press(tone)
			case i == 6 && n == 2:
				if !p.continuous && side == 0 {
					for k := 0; k < 500 && c.f.shoalTime() > 0; k++ {
						c.turn("")
					}
					c.turn("")
					s = c.f.shoalStep(i, n)
					if s.Site != j.Steps[1].Site {
						c.fail("pitch stayed hot")
					}
					press(0)
					s = c.f.shoalStep(i, n)
				}
				press(0)
			case i == 2 && (n == 0 || n == 2) || i == 9 && n == 1 || i == 19 && n == 0:
				press(side)
			default:
				press(s.Correct)
			}
			if i == 9 && n == 0 && c.f.Marks[lampRoad] != lampSaved && c.f.Marks[lampRoad] != lampCleared {
				c.fail("flag taken with a runner still on the quay")
			}
			if c.wipes != wipes || c.f.progress(q) != n+1 {
				c.fail("lost island step " + s.Site)
			}
			if c.v.Party[0].HP*2 < c.v.Party[0].MaxHP && c.f.shoalTime() == 0 {
				p.islandBunk(c.f.shoalGrave(c.f.anchor()).ID)
			}
		}
		if i == 0 {
			mintGuide(p, q.ID, shoalReturn, false)
			pierChoice(c, shoalReturn, ":cross")
		}
		mintGuide(p, q.ID, q.NPC, true)
		prior := c.f.Leader
		recipient, switchLead := leads[q.ID]
		if switchLead {
			c.input(fieldCommand{Leader: &recipient})
			if c.f.Leader != recipient {
				c.fail("cannot lead for " + q.ID)
			}
		}
		c.visit(q.NPC)
		if d.Slots[q.ID] == "" {
			gold := c.f.Gold
			c.claim(q.ID)
			if i == 1 {
				reward := q.Gold
				if c.f.Marks[suretyTrail] == suretyBook {
					reward += d.Surety.Bonus
				}
				c.t.Logf("Nerik verdict %d gold %d", c.f.Marks[suretyTrail], c.f.Gold-gold)
				if c.f.Gold != gold+reward {
					c.fail("incorrect collection book payment")
				}
			}
		} else {
			p.turnInFitting(q, side)
			c.equipRoadFitting(q)
		}
		if switchLead {
			c.input(fieldCommand{Leader: &prior})
			if c.f.Leader != prior {
				c.fail("lost prior leader after " + q.ID)
			}
		}
		if i == 9 && c.matchingRescues() {
			twin := d.breach.Quest
			p.turnInFitting(twin, 1)
			c.equipRoadFitting(twin)
		}
		if !c.f.done(q.ID) {
			c.fail("not paid")
		}
		trialCheckpoint(p, dir)
		if q.ID == "shoal_post" && until == breachQuest {
			saveBreach(c, "post")
		}
		if q.ID == "shoal_chain" && afterChain != nil {
			afterChain()
		}
		if q.ID == "shoal_tow" && yew != "" {
			pilotYew(p, dir, yew)
		}
		c.t.Logf("Tidal %s XP %d L%d at %.1fs", q.ID, c.f.Progress.XP, c.v.Level, c.f.Elapsed)
	}
	pierChoice(c, shoalCoast, ":cross")
	trialCheckpoint(p, dir)
	if !c.f.near(c.f.place("salt_out")) || c.f.Marks[shoalFirst] != side+1 || c.f.Marks[shoalFreight] != side+1 {
		c.fail("wrong coast")
	}
	c.t.Logf("Tidal route %.1fs XP %d to %d, kills %d, min HP %d%% downs %d", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func TestShoalLitter(t *testing.T) {
	dir := trialBandDir(t)
	for _, route := range []string{"east", "west", "decline", "return"} {
		t.Run(route, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[15])
			f.rest(&f.Progress)
			d := &f.secondToll.shoals
			q := d.Jobs[5].Quest
			rack := d.Jobs[5].Steps[2].Site
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 2)
			side := 0
			if route == "west" {
				side = 1
			}
			f.questItem(shoalFreight, side+1)
			lane := d.Litter.Routes[side]
			f.warp(f.place(rack).point)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}, path: filepath.Join(t.TempDir(), "sickbay.json")}
			trialCheckpoint(p, dir)
			stock := p.f.count(d.Litter.Prize)
			if route == "decline" {
				pierChoice(p.campaign, rack, ":2:0:0")
			} else {
				pierChoice(p.campaign, rack, ":2:1:0")
				trialCheckpoint(p, dir)
				if p.f.shoalStep(5, 2).Site != lane.Site || p.f.progress(q) != 2 || !p.f.litterPending(rack) {
					t.Fatal("lost rescue", p.f.Marks[shoalLitter])
				}
				p.f.shoalReply(lane.Site, "2:0:0")
				if p.f.progress(q) != 2 || p.f.count(d.Litter.Prize) != stock {
					t.Fatal("bypassed guard")
				}
				if route == "return" {
					pierChoice(p.campaign, rack, ":release")
				} else {
					e := p.f.foe(lane.Guard)
					if e == nil {
						t.Fatal("guard missing")
					}
					if p.f.shoalStep(5, 2).Task != lane.Task {
						t.Fatal("missing warning about the guard")
					}
					e.HP, e.Respawn = 0, 45
					if p.f.shoalStep(5, 2).Task != d.Litter.Secured {
						t.Fatal("guard warning remained after the fight")
					}
					p.f.warp(p.f.place(lane.Site).point)
					pierChoice(p.campaign, lane.Site, ":2:0:0")
				}
			}
			trialCheckpoint(p, dir)
			p.f.shoalReply(lane.Site, "2:0:0")
			p.f.shoalReply(rack, "release")
			extra := route == "east" || route == "west"
			if extra {
				stock++
			}
			if p.f.progress(q) != 3 || p.f.count(d.Litter.Prize) != stock || (p.f.Marks[shoalLitter] == 2) != extra {
				t.Fatalf("manifest progress %d, mark %d, prize %d", p.f.progress(q), p.f.Marks[shoalLitter], p.f.count(d.Litter.Prize))
			}
			for _, entry := range p.f.shoalBook(nil) {
				if entry.ID == q.ID && (entry.Coda == d.Litter.Aboard) != extra {
					t.Fatal("wrong manifest", entry)
				}
			}
		})
	}
}

func TestShelterDefense(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		f.awardXP(f.rules.Levels[15] - f.Progress.XP)
		q := f.secondToll.shoals.Jobs[4].Quest
		f.questItem("done:"+q.After, 1)
		f.questItem("accepted:"+q.ID, 1)
		f.questItem(shoalFreight, i+1)
		f.questItem(q.Event, 1)
		s := f.shoalStep(4, 1)
		lane := f.shelterGuard(4, 1)
		if lane == nil || lane.Site != s.Site || !f.shoalRecovery(lane.Guard) {
			t.Fatal("missing shelter patrol", i)
		}
		f.warp(f.place(s.Site).point)
		card := f.pierCard(f.place(s.Site))
		if card == nil || card.Clue != lane.Threat || len(card.Replies) != 2 {
			t.Fatal("missing patrol warning", card)
		}
		old := f.shoalAnswer(4, 1, s.Correct, s)
		f.shoalReply(s.Site, old)
		if f.progress(q) != 1 {
			t.Fatal("accepted repair with a live patrol")
		}
		e := f.foe(lane.Guard)
		e.Returning = true
		f.shoalReply(s.Site, old)
		if f.progress(q) != 1 {
			t.Fatal("retreat bypassed patrol")
		}
		e.Returning = false
		f.shoalReply(s.Site, "defend:"+lane.Guard)
		if f.Target != lane.Guard {
			t.Fatal("wrong patrol", f.Target)
		}
		e.HP = 0
		f.shoalReply(s.Site, old)
		if f.progress(q) != 2 || f.shelterGuard(4, 1) != nil {
			t.Fatal("could not repair cleared shelter")
		}
	}
}

func scoutShoal(c *campaign, site, target, patrol string, offset point) {
	c.t.Helper()
	dest := c.f.place(site).point
	walkShore(c, []point{dest.add(offset)})
	previous := 0.0
	for k := 0; k < 390 && !c.v.Combat; k++ {
		if c.v.Focus == nil {
			c.input(fieldCommand{Target: "scout:" + target})
		} else {
			c.tick("")
		}
		for _, e := range c.v.Enemies {
			if e.ID != patrol {
				continue
			}
			gap := e.dist(dest)
			retreating := previous > 0 && gap > previous && gap >= 16
			aim := c.v.Focus
			if (e.HP <= 0 || retreating) && aim != nil && !aim.ApproachRisk && len(aim.AssistIDs) == 0 {
				return
			}
			previous = gap
		}
	}
	c.fail("no safe opening at " + site)
}

func scoutLoft(c *campaign, site, guard string) {
	c.t.Helper()
	dest := c.f.place(site).point
	walkShore(c, []point{c.f.place(shoalPrefix + "cod").point, dest.add(point{X: 13})})
	previous := 0.
	for range 390 {
		if c.v.Combat {
			return
		}
		for _, e := range c.v.Enemies {
			if e.ID != guard {
				continue
			}
			gap := e.dist(dest)
			if e.HP <= 0 || gap < 7 && gap < previous {
				return
			}
			previous = gap
		}
		c.tick("")
	}
	c.fail("hound never returned to the loft")
}
