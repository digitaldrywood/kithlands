package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (p *pilgrimage) saltDirection(id, site string, local, ready bool) journalEntry {
	p.t.Helper()
	for _, r := range p.v.Quests {
		if r.ID == id {
			if r.Region != "Saltglass Reach" || r.Local != local || r.Ready != ready || r.Action != "use:"+site {
				p.t.Fatalf("wrong %s destination %s local %t ready %t region %q, expected %s local %t ready %t", id, r.Action, r.Local, r.Ready, r.Region, site, local, ready)
			}
			return r
		}
	}
	p.t.Fatal("missing arrival quest", id)
	return journalEntry{}
}

func pilotSaltArrival(p *pilgrimage, route int) {
	p.saltArrival(route, p.claimSaltFitting)
}

func (p *pilgrimage) saltArrival(route int, fit func(questDef)) {
	p.arriveWithLine(route, fit, p.saltSafetyLine)
}

func (p *pilgrimage) arriveWithLine(route int, fit func(questDef), line func(bool)) {
	c := p.campaign
	d := c.f.secondToll.salt
	start, xp, kills, gold := c.f.Elapsed, c.f.Progress.XP, c.kills, c.f.Gold
	p.saltDirection(saltNames, "salt_out", false, false)
	c.visit("salt_out")
	row := 0
	rig := route % 2
	for _, j := range d.Jobs {
		q := j.Quest
		c.acceptQuest(q.ID)
		if q.ID == saltBell {
			line(route == 3)
		}
		for n, s := range j.Steps {
			if route == 3 && q.ID == saltWrit && n == 1 {
				continue
			}
			p.saltDirection(q.ID, s.Site, true, false)
			key := func(k int) string { return fmt.Sprintf(":%d:%d", n, k) }
			switch q.ID {
			case saltNames:
				if n == 0 {
					pierChoice(c, s.Site, key(1))
					if c.f.progress(q) != 0 {
						c.fail("accepted float reading")
					}
					pierChoice(c, s.Site, key(0))
					note := p.saltDirection(q.ID, j.Steps[1].Site, true, false)
					if strings.Contains(note.Objective, d.Depths[1].Reach) {
						row = 1
					}
					if !strings.Contains(note.Objective, d.Depths[row].Reach) {
						c.fail("missing sounding")
					}
					p.checkpoint("Sounding recorded")
				} else {
					pierChoice(c, s.Site, key(1-row))
					if c.f.progress(q) != 1 {
						c.fail("wrong register row")
					}
					pierChoice(c, s.Site, key(row))
				}
			case saltWrit:
				if n == 1 {
					pierChoice(c, s.Site, key(0))
					break
				}
				note := p.saltDirection(q.ID, s.Site, true, false)
				if !strings.Contains(note.Description, d.Depths[row].House) || !strings.Contains(note.Description, d.Depths[row].Reach) {
					c.fail("journal missing evidence")
				}
				funds := c.f.Gold
				switch route {
				case 1:
					pierChoice(c, s.Site, key(1-row))
					if c.f.Marks[saltSettlement] != 0 || c.f.foe(saltRunner) == nil {
						c.fail("wrong surname admitted")
					}
					p.saltDirection(q.ID, d.Rubbing.Site, true, false)
					p.checkpoint("Proof demanded")
					c.visit(s.Site)
					c.turn("reply:toll:" + s.Site + key(row))
					if c.f.progress(q) != 0 {
						c.fail("accepted a second guess")
					}
					pierChoice(c, d.Rubbing.Site, key(1-row))
					if c.f.Marks[saltSettlement] != 0 || c.f.progress(q) != 0 {
						c.fail("blank rubbing admitted")
					}
					pierChoice(c, d.Rubbing.Site, key(row))
				case 2:
					pierChoice(c, s.Site, key(1-row))
					pierChoice(c, s.Site, ":pay")
					c.turn("reply:toll:" + s.Site + ":pay")
					funds -= d.Fee
				case 3:
					cache := j.Steps[1].Site
					pierChoice(c, s.Site, key(1-row))
					wipes := c.wipes
					c.turn("engage:" + saltRunner)
					for tick := 0; tick < 220 && c.f.foe(saltRunner) != nil && c.wipes == wipes; tick++ {
						c.fight()
					}
					if c.f.foe(saltRunner) != nil {
						c.fail("runner escaped")
					}
					p.saltDirection(q.ID, cache, true, false)
					pierChoice(c, cache, key(0))
				}
				if c.f.Marks[saltSettlement] != route || c.f.foe(saltRunner) != nil || route != 3 && c.f.Gold != funds {
					c.fail("wrong settlement")
				}
				p.checkpoint("Writ settlement")
			case saltBell:
				if n == 0 {
					pierChoice(c, s.Site, key(1-rig))
				} else if n == 1 {
					pierChoice(c, s.Site, key(rig))
					if c.f.progress(q) != 1 {
						c.fail("mismatched chain")
					}
					pierChoice(c, s.Site, key(1-rig))
				} else {
					pierChoice(c, s.Site, key(1))
					if c.f.Marks[saltWeight] != 0 || c.f.progress(q) != 0 {
						c.fail("failed to change rig")
					}
					p.saltDirection(q.ID, j.Steps[0].Site, true, false)
					pierChoice(c, j.Steps[0].Site, fmt.Sprintf(":0:%d", rig))
					pierChoice(c, j.Steps[1].Site, fmt.Sprintf(":1:%d", rig))
					p.checkpoint("Before riveting")
					pierChoice(c, s.Site, key(0))
					c.turn("reply:toll:" + s.Site + ":2:1")
				}
			}
		}
		p.saltDirection(q.ID, q.NPC, true, true)
		c.visit(q.NPC)
		if q.ID == saltBell {
			fit(q)
		} else {
			c.claim(q.ID)
		}
		p.checkpoint(q.Name)
	}
	if c.f.Marks[saltWeight] != rig+1 || !c.f.done(saltBell) || c.f.foe(saltRunner) != nil || (route == 3) != (c.kills > kills) {
		c.fail("lost arrival consequence")
	}
	c.t.Logf("Saltglass route %d %.1fs XP %d to %d gold %d to %d kills %d HP %d%%", route, c.f.Elapsed-start, xp, c.f.Progress.XP, gold, c.f.Gold, c.kills-kills, c.low)
}

func (p *pilgrimage) saltSafetyLine(fight bool) {
	p.t.Helper()
	c := p.campaign
	d := c.f.secondToll.salt
	q := d.Jobs[2].Quest
	r := d.Cable
	start, kills, wipes := c.f.Elapsed, c.kills, c.wipes
	choose := func(s riverStep, i int) {
		p.saltDirection(q.ID, s.Site, true, false)
		pierChoice(c, s.Site, fmt.Sprintf(":cable:%d:%d", c.f.Marks[saltCable], i))
	}
	if fight {
		choose(r.Pick, 1)
		p.checkpoint("Dry line")
		p.saltDirection(q.ID, r.Spool.Site, true, false)
		c.turn("engage:" + saltCutter)
		for tick := 0; tick < 240 && c.f.saltGuardAlive(saltCutter) && c.wipes == wipes; tick++ {
			c.fight()
		}
		if c.f.saltGuardAlive(saltCutter) || c.wipes != wipes {
			c.fail("dry coil still guarded")
		}
		choose(r.Spool, 0)
		if c.f.Marks[saltCable] != cableDry || c.kills <= kills {
			c.fail("failed to recover dry line")
		}
	} else {
		choose(r.Pick, 0)
		row := c.f.saltDepth()
		choose(r.Winch, 1-row)
		if c.f.Marks[saltCable] != cableWinch || c.f.Marks[saltSnag] == 0 {
			c.fail("unsafe turn accepted")
		}
		choose(r.Winch, row)
		p.checkpoint("Line under tension")
		p.saltDirection(q.ID, r.Pin.Site, true, false)
		c.visit(r.Pin.Site)
		if c.v.Council == nil || strings.Contains(c.v.Council.Clue, r.Mark[row]) != (c.f.Marks[saltSettlement] != 3) {
			c.fail("missing runner’s mark or gave it after a fight")
		}
		choose(r.Pin, 1-row)
		if c.f.Marks[saltCable] != cablePin || c.f.Marks[saltSnag] == 0 {
			c.fail("gate line released")
		}
		choose(r.Pin, row)
		if c.f.Marks[saltCable] != cableSalvaged || c.kills != kills || c.wipes != wipes {
			c.fail("unsafe sluice crossing")
		}
	}
	if c.f.progress(q) != 0 || c.f.Marks[saltWeight] != 0 {
		c.fail("cable counted as a fitting")
	}
	p.saltDirection(q.ID, r.Pick.Site, true, false)
	p.checkpoint("Lifeline secured")
	c.t.Logf("cable fight=%t in %.1fs, kills %d", fight, c.f.Elapsed-start, c.kills-kills)
}

func TestSaltCableGuard(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("salt_clerk").point)
	f.questItem("done:"+saltNames, 1)
	f.questItem("done:"+saltWrit, 1)
	if !f.questAction("quest:accept:" + saltBell) {
		t.Fatal("bell not available")
	}
	d := &f.secondToll.salt
	q := d.Jobs[2].Quest
	r := d.Cable
	respond := func(s riverStep, v string) {
		f.warp(f.place(s.Site).point)
		f.detourHost = s.Site
		f.pierReply("reply:toll:" + s.Site + ":" + v)
	}
	respond(r.Pick, "0:0")
	if f.progress(q) != 0 || f.Marks[saltRig] != 0 {
		t.Fatal("old reply skipped the cable")
	}
	respond(r.Pick, "cable:0:1")
	respond(r.Spool, "cable:3:0")
	if f.Marks[saltCable] != cableFight {
		t.Fatal("stolen guarded coil")
	}
	respond(r.Pick, "cable:3:0")
	if f.Marks[saltCable] != cableWinch {
		t.Fatal("no peaceful exit")
	}
	respond(r.Winch, "rerig")
	if f.Marks[saltCable] != cableChoose {
		t.Fatal("could not reconsider")
	}
	for i := 1; i <= 2; i++ {
		f.Marks[saltRig] = i
		f.Marks[q.Event] = 1
		delete(f.Marks, saltCable)
		f = reloadOrders(t, f)
		chain := d.Jobs[2].Steps[1]
		respond(chain, fmt.Sprintf("1:%d", i-1))
		if f.progress(q) != 2 || f.Marks[saltRig] != i {
			t.Fatal("old rig lost")
		}
		respond(chain, "2:1")
		if f.progress(q) != 0 || f.Marks[saltCable] != cableSalvaged {
			t.Fatal("old refit required another line")
		}
	}
}

func TestSaltArrival(t *testing.T) {
	for _, test := range []struct {
		route int
		team  bool
	}{{1, false}, {2, false}, {3, false}, {3, true}} {
		route := test.route
		t.Run(fmt.Sprintf("route%d/party%t", route, test.team), func(t *testing.T) {
			makeField := fresh
			if test.team {
				makeField = marchingTrio
			}
			f := makeField(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.warp(f.place("salt_clerk").point)
			if f.questAction("quest:accept:" + saltNames) {
				t.Fatal("early arrival")
			}
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("sun_home").point)
			f.Seed = int64(100 + route)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "salt.json")}
			pilotSaltArrival(p, route)
		})
	}
}

func TestSaltArrivalPoorTraveller(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := f.secondToll.salt
	q := d.Jobs[1].Quest
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+saltNames, 1)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("missing writ")
	}
	f.Gold = d.Fee - 1
	f.warp(f.place(q.To).point)
	use(t, f, q.To)
	card := f.tollCard()
	if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, fmt.Sprintf(d.Short, d.Fee)) {
		t.Fatal("poor traveler not shown free alternatives")
	}
	if strings.Contains(card.Clue, d.Depths[f.saltDepth()].House) {
		t.Fatal("runner revealed the answer")
	}
	f.reply("reply:toll:" + q.To + ":pay")
	if f.progress(q) != 0 || f.Gold != d.Fee-1 || f.foe(saltRunner) == nil {
		t.Fatal("paid without funds")
	}
	f.reply("reply:" + card.Replies[f.saltDepth()].ID)
	if f.progress(q) != 1 || f.Marks[saltSettlement] != 1 || f.Gold != d.Fee-1 {
		t.Fatal("free parley failed")
	}
}

func checkSaltLanding(t *testing.T, v fieldFrame) {
	t.Helper()
	if len(v.Nearby) < 2 || v.Nearby[0].ID != "salt_clerk" || v.Nearby[1].ID != "salt_back" || !v.Nearby[1].Travel {
		t.Fatal("landing should offer Tamsin first and return skiff second", v.Nearby)
	}
}

func TestSaltReachRecovery(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.graveyards = true
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("sun_home").point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100}
	gold := f.Gold
	c.visit("salt_out")
	checkSaltLanding(t, c.v)
	if !f.near(f.place("salt_back")) || f.skyReport().Place != "reach" {
		t.Fatal("lost arrival chart")
	}
	c.visit("salt_back")
	if !f.near(f.place("salt_out")) || f.skyReport().Place != "delta" {
		t.Fatal("launch did not return to Saffron Quay")
	}
	c.visit("salt_out")
	checkSaltLanding(t, c.v)
	c.turn("use:" + c.v.Nearby[0].ID)
	if c.v.Council == nil || !f.near(f.place("salt_clerk")) || f.Gold != gold {
		t.Fatal("arrival interaction should open customs without another crossing or fare")
	}
	c.input(fieldCommand{Go: true, point: f.place("salt_back").point})
	c.turn("")
	if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "salt_back" {
		t.Fatal("walking back to the launch should restore return priority", c.v.Nearby)
	}
	runner := f.foe(saltRunner)
	f.warp(runner.point)
	if !f.hurt(runner, 0, 5000, false) || !f.departed() {
		t.Fatal("no recovery after defeat")
	}
	path := filepath.Join(t.TempDir(), "fallen.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	next, err := f.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	next.graveyards = true
	pulse(next, fieldCommand{Action: "recovery:release"})
	if next.anchor() != next.place("reach_camp").point {
		t.Fatal("wrong graveyard", next.anchor())
	}
	pulse(next, fieldCommand{Action: "recovery:walk"})
	waitFor(t, next, next.canReclaim)
	pulse(next, fieldCommand{Action: "recovery:reclaim"})
	if next.departed() || next.ReturningGrace <= 0 {
		t.Fatal("unprotected return to Saltglass")
	}
}

func TestSaltRunnerGlass(t *testing.T) {
	for _, mode := range []string{"dodge", "block", "hit"} {
		t.Run(mode, func(t *testing.T) {
			f, i := patrolWindup(t, saltRunner)
			f.Progress.XP = f.rules.Levels[9]
			f.rest(&f.Progress)
			e := &f.Foes[i]
			if mode == "dodge" {
				f.Members[tank] = point{e.AOEX, e.AOEZ - 4}
			} else if mode == "block" {
				f.Shield = 4
			}
			hp := f.Progress.HP[tank]
			f.advanceFoe(i, e.Remaining+.01)
			if mode == "dodge" {
				if liveBlast(e) || e.Stun <= 0 || f.Progress.HP[tank] != hp {
					t.Fatal("clean dodge did not cancel the spray")
				}
				return
			}
			if e.Cast != "Glass spray" || e.Remaining < 2 || f.frame(false).Enemies[i].CastWarning == "" {
				t.Fatal("missing spray warning", e.fieldCast)
			}
			if mode == "block" {
				f.Members[tank] = point{e.AOEX, e.AOEZ - 4}
			}
			hp = f.Progress.HP[tank]
			f.advanceFoe(i, e.Remaining+.01)
			if (mode == "hit") != (f.Progress.HP[tank] < hp) {
				t.Fatal("glass hit outside warning or missed stationary target")
			}
		})
	}
}

func (p *pilgrimage) claimSaltFitting(q questDef) {
	p.t.Helper()
	c := p.campaign
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		c.fail("missing fittings for " + q.ID)
	}
	if !c.choosePartyKit() {
		c.turn("reply:complete:" + q.ID + ":" + p.campPrize(q, card.Errand.Choices))
	}
	if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
		c.fail("missing fitting receipt for " + q.ID)
	}
	p.campFit()
}

func TestSaltBellGloves(t *testing.T) {
	f := fresh(t)
	checkSaltFitting(t, f, f.secondToll.salt.Jobs[2].Quest, "hands")
}

func TestSaltNightBoots(t *testing.T) {
	f := fresh(t)
	checkSaltFitting(t, f, f.secondToll.house.Jobs[4].Quest, "feet")
}

func checkSaltFitting(t *testing.T, f *fieldSession, q questDef, slot string) {
	t.Helper()
	paths := 0
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Progress.Size, f.Leader = 1, 0
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			hero := f.hero(origin.ID)
			paths++
			starter := q
			starter.Level = 1
			prior := f.keepsakeGear(starter, q.Keepsake.Affixes[0])
			prior.ID = "prior"
			prior.OwnerID, prior.Equipped = origin.ID, true
			for _, affix := range q.Keepsake.Affixes {
				g := f.keepsakeGear(q, affix)
				f.Equipment = []fieldItem{prior, g}
				kit := f.rewardLoadout(hero)
				if hero.ClassID != class || g.Slot != slot || g.Level != q.Level || g.ArmorType != hero.StarterArmor || f.requirement(g) != "" {
					t.Fatal("wrong fitting", origin.ID, class, g.Name, g.ArmorType, f.requirement(g))
				}
				diff := f.comparison(g, &kit)
				if slot == "hands" && ((g.Haste > 0) != (affix == "Kingfisher") || (g.Ward > 0) != (affix == "Heron")) {
					t.Fatal("wrong glove specialty", origin.ID, class, affix)
				}
				if diff.Power+diff.Armor+diff.Mana+diff.Ward+diff.Haste <= 0 {
					t.Fatal("no improvement", origin.ID, class, g.Name, diff)
				}
				f.commerce("equip:" + g.ID)
				if f.Equipment[0].Equipped || f.Equipment[0].OwnerID != "" || f.rewardLoadout(hero).worn[slot].ID != g.ID {
					t.Fatal("failed to swap gear", origin.ID, class, g.Name, f.Progress.Message)
				}
			}
		}
	}
	t.Logf("%s fitted %d paths, %d finishes each", q.ID, paths, len(q.Keepsake.Affixes))
}
