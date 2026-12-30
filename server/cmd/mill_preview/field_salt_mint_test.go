package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func mintPilot(t *testing.T, team bool) *pilgrimage {
	mk := fresh
	if team {
		mk = marchingTrio
	}
	f := mk(t)
	f.openSchool()
	level := 14
	if team {
		level = 15
	}
	f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("salt_linn").point)
	f.questItem("done:salt_cove", 1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	return &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "mint.json")}
}

func mintGuide(p *pilgrimage, id, site string, local bool) {
	p.t.Helper()
	for _, r := range p.v.Quests {
		if r.ID != id {
			continue
		}
		if r.Action != "use:"+site || r.Local != local {
			p.t.Fatalf("wrong direction %s %s %t expected %s %t", id, r.Action, r.Local, site, local)
		}
		return
	}
	p.fail("no Mint journal " + id)
}

func pilotMint(p *pilgrimage, valve int, boss bool) {
	pilotMintCollar(p, valve, boss, nil)
}

func pilotMintCollar(p *pilgrimage, valve int, boss bool, beforeCollar func()) {
	pilotMintShift(p, valve, boss, beforeCollar, nil)
}

func pilotMintShift(p *pilgrimage, valve int, boss bool, beforeCollar func(), trace func(*pilgrimage, questDef)) {
	c := p.campaign
	d := c.f.secondToll.mint
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	for _, i := range []int{0, 1, 2, 4, 3} {
		j := d.Jobs[i]
		q := j.Quest
		if c.f.done(q.ID) || i == 3 && !boss {
			continue
		}
		if c.v.Level < q.Level {
			c.fail("underlevel " + q.ID)
		}
		if i != 0 && !c.f.inMint(c.f.anchor()) {
			pierChoice(c, mintLift, ":descend")
		}
		if i > 0 && !p.skipBunks {
			p.visit("mint_camp")
			p.campFit()
		}
		c.acceptQuest(q.ID)
		if i == 0 {
			mintGuide(p, q.ID, mintLift, false)
			pierChoice(c, mintLift, ":descend")
			p.checkpoint("Cage down")
		}
		for n := range j.Steps {
			s := c.f.mintStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			if i == 3 && n == 1 {
				pilotMintWarden(p, s.Site)
				break
			}
			choice := s.Correct
			if i == 1 && n == 0 || i == 4 && n == 0 {
				choice = valve - 1
			}
			if i == 2 && n == 0 {
				c.visit(s.Site)
				if c.f.saltGuardAlive(mintSeizer) && c.f.Marks["mint:roll"] == 0 {
					c.turn("reply:toll:" + s.Site + ":leave")
					for k := 0; k < 240 && c.f.Marks["mint:roll"] == 0 && c.wipes == wipes; k++ {
						switch {
						case c.v.Combat:
							c.fight()
						case c.f.foe(mintSeizer) == nil || c.f.engaging != "":
							c.tick("")
						default:
							c.turn("engage:" + mintSeizer)
						}
					}
					if c.f.Marks["mint:roll"] == 0 {
						c.fail("pay seizer still holds the roll")
					}
				}
			}
			if i == 0 && n == 0 {
				pierChoice(c, s.Site, ":0:1")
				if c.f.progress(q) != 0 {
					c.fail("wrong weight accepted")
				}
			}
			if trace != nil && i == 2 && n == 0 {
				trace(p, q)
				continue
			}
			if c.v.Party[0].HP*2 < c.v.Party[0].MaxHP && i != 3 && !p.skipBunks {
				p.visit("mint_camp")
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			if c.wipes != wipes || c.f.progress(q) != n+1 {
				c.fail("Mint step " + s.Site)
			}
			if n == 0 {
				p.checkpoint("Mint work")
			}
		}
		if i == 0 {
			mintGuide(p, q.ID, mintReturn, false)
			pierChoice(c, mintReturn, ":ascend")
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		if i == 4 && os.Getenv("KITHLANDS_VENDOR_FORK") == "1" {
			p.saveMintGuide("before-pay")
		}
		if i == 3 {
			if beforeCollar != nil {
				beforeCollar()
			}
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("missing honest weight")
			}
			if !c.choosePartyKit() {
				c.turn("reply:complete:" + q.ID + ":" + p.campPrize(q, card.Errand.Choices))
			}
			if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
				c.fail("no collar")
			}
			p.visit("mint_camp")
			p.campFit()
		} else {
			c.claim(q.ID)
		}
		if i == 4 && os.Getenv("KITHLANDS_VENDOR_FORK") == "1" && p.v.Level < 15 {
			p.followMaud()
		}
		p.checkpoint(q.Name)
	}
	if c.f.Marks[mintValve] != valve || c.f.Marks[mintWages] != valve || c.f.foe(mintWarden) != nil {
		c.fail("lost Mint terms")
	}
	pierChoice(c, mintReturn, ":ascend")
	if !c.f.near(c.f.place(mintLift)) {
		c.fail("no way out")
	}
	c.t.Logf("Mint valve %d boss %t %.1fs XP %d to %d kills %d min %d%% downs %d", valve, boss, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func pilotMintWarden(p *pilgrimage, site string) {
	c := p.campaign
	d := c.f.secondToll.mint
	e := c.f.foe(mintWarden)
	if e == nil {
		c.fail("no warden")
	}
	leader := c.f.Lineup[c.f.Leader]
	c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: leader, Switch: "auto"}})
	c.input(fieldCommand{Formation: "spread"})
	start, stock, wipes := c.f.Elapsed, c.f.count(d.Crystal), c.wipes
	pickup := c.collectNearby
	c.collectNearby = false
	c.input(fieldCommand{Go: true, point: c.f.place(site).point})
	for k := 0; k < 60 && e.dist(c.f.anchor()) > 12 && !c.v.Combat; k++ {
		c.turn("")
	}
	c.turn("engage:" + mintWarden)
	for k := 0; k < 750 && c.f.Marks[mintCalled] != 0 && c.wipes == wipes; k++ {
		if k > 20 && !c.v.Combat && len(c.f.path) == 0 {
			c.fail("lost Vell")
		}
		counter := ""
		for _, skill := range c.v.Skills {
			if skill.Counter && (skill.ID == "interrupt" || c.v.Party[c.f.Leader].DodgeExit == nil) {
				counter = skill.ID
				break
			}
		}
		if counter != "" {
			c.turn(counter)
		} else {
			c.fight()
		}
	}
	c.t.Logf("Warden fight %.1fs HP %v min %d%% downs %d", c.f.Elapsed-start, c.f.Progress.HP, c.low, c.downs)
	if c.f.Marks[mintCalled] != 0 || e.LootID == "" || stock != c.f.count(d.Crystal) {
		c.fail("Vell survived or automatic loot")
	}
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(d.Crystal) < stock+2 {
		c.fail("missing crystals")
	}
	c.collectNearby = pickup
}

func TestSaltMint(t *testing.T) {
	for _, r := range []struct {
		valve int
		team  bool
	}{{1, false}, {1, true}, {2, true}} {
		t.Run(fmt.Sprintf("%d-%t", r.valve, r.team), func(t *testing.T) {
			p := mintPilot(t, r.team)
			pilotMint(p, r.valve, r.team)
		})
	}
}

func TestSaltMintAccess(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.warp(f.place(mintLift).point)
	lift := func() {
		use(t, f, mintLift)
		f.reply("reply:toll:" + mintLift + ":descend")
	}
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:salt_cove", 1)
	lift()
	if f.mintAccess() || f.inMint(f.anchor()) {
		t.Fatal("underlevel cage access")
	}
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	delete(f.Marks, "done:salt_cove")
	lift()
	if f.mintAccess() || f.inMint(f.anchor()) {
		t.Fatal("bypassed safe path")
	}
	f.questItem("done:salt_cove", 1)
	lift()
	if f.mintAccess() || f.inMint(f.anchor()) {
		t.Fatal("missing assignment")
	}
	f.questItem("accepted:"+mintStart, 1)
	lift()
	if !f.inMint(f.anchor()) || f.foe(mintWarden) != nil {
		t.Fatal("cage or dormant guard")
	}
	use(t, f, mintReturn)
	f.reply("reply:toll:" + mintReturn + ":ascend")
	if f.inMint(f.anchor()) {
		t.Fatal("trapped before weighing")
	}
}

func TestSaltMintWipe(t *testing.T) {
	for _, walk := range []bool{false, true} {
		t.Run(fmt.Sprint(walk), func(t *testing.T) {
			p := mintPilot(t, true)
			f := p.f
			f.graveyards = true
			d := f.secondToll.mint
			for _, j := range d.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			q := d.Jobs[3].Quest
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			f.questItem(mintValve, 2)
			f.mintCall()
			e := f.foe(mintWarden)
			if e == nil {
				t.Fatal("boss absent")
			}
			f.warpInFormation(e.point)
			e.Chasing = true
			e.HP /= 2
			for k := 0; k < 3; k++ {
				f.hurt(e, f.Leader, 5000, true)
			}
			if !f.departed() || e.Chasing || e.HP != e.MaxHP {
				t.Fatal("failed reset after wipe")
			}
			f = reloadOrders(t, f)
			f.graveyards = true
			if !f.departed() || f.foe(mintWarden) == nil || f.progress(q) != 1 {
				t.Fatal("lost encounter on reload")
			}
			if walk {
				pulse(f, fieldCommand{Action: "recovery:release"})
				if f.anchor() != f.place(mintReturn).point {
					t.Fatal("outside Mint after release")
				}
				pulse(f, fieldCommand{Action: "recovery:walk"})
				waitFor(t, f, f.canReclaim)
				pulse(f, fieldCommand{Action: "recovery:reclaim"})
				if f.departed() || f.ReturningGrace <= 0 {
					t.Fatal("cannot reclaim")
				}
			} else {
				pulse(f, fieldCommand{Action: "recovery:revive"})
				if f.Afterlife == nil || f.Afterlife.Stage != "weak" || f.anchor() != f.place(mintReturn).point {
					t.Fatal("wrong revival")
				}
				use(t, f, mintReturn)
				f.reply("reply:toll:" + mintReturn + ":ascend")
				if f.inMint(f.anchor()) {
					t.Fatal("trapped after wipe")
				}
			}
		})
	}
}

func TestSaltMintStamp(t *testing.T) {
	p := mintPilot(t, true)
	f := p.f
	f.mintCall()
	e := f.foe(mintWarden)
	d := f.secondToll.mint
	e.HP /= 2
	initial := e.HP
	f.Marks[mintValve] = 1
	f.mintImpact(e, d.Phases[0].Name, 1)
	if e.HP != initial {
		t.Fatal("settling valve failed")
	}
	f.Marks[mintValve] = 2
	f.mintImpact(e, d.Phases[0].Name, 1)
	if e.HP <= initial || f.combatSpec(e.fieldEnemy).Phases[2].Radius >= d.Phases[2].Radius {
		t.Fatal("wrong vent pressure")
	}
	f.mintImpact(e, d.Phases[1].Name, 0)
	if e.HP >= initial {
		t.Fatal("no refund for clean dodge")
	}
	e.HP = 1
	f.mintImpact(e, d.Phases[1].Name, 0)
	if e.HP != 1 || f.Marks[mintCalled] != 1 {
		t.Fatal("refund bypassed final hit")
	}
}

func TestSaltMintClosingStrike(t *testing.T) {
	for _, valve := range []int{1, 2} {
		for _, response := range []string{"stand", "leave", "guard", "interrupt"} {
			t.Run(fmt.Sprintf("%d/%s", valve, response), func(t *testing.T) {
				f := mintPilot(t, true).f
				f.Marks[mintValve] = valve
				f.mintCall()
				i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == mintWarden })
				if i < 0 {
					t.Fatal("Vell did not answer the chain")
				}
				e := &f.Foes[i]
				f.warp(e.point)
				e.HP, e.Phase, e.Hits, e.Timer, e.Chasing = e.MaxHP/4, 3, 1, 0, true
				full := f.Progress.HP
				start := full[tank]
				f.advanceFoe(i, .01)
				press := f.combatSpec(e.fieldEnemy).Phases[2]
				if !liveBlast(e) || e.Cast != press.Name || e.Remaining < 2 || f.Progress.Message != press.Levy.Warning {
					t.Fatalf("missing warning %q for %q in %.1fs", f.Progress.Message, e.Cast, e.Remaining)
				}
				duration := e.Remaining
				switch response {
				case "leave":
					f.Members[tank] = e.add(point{press.Radius + 1, 0})
				case "guard", "interrupt":
					f.resolveCast(response, e)
				}
				f.advanceFoe(i, duration)
				loss := start - f.Progress.HP[tank]
				wound := f.frame(false).Party[tank].HealLoss
				switch response {
				case "stand":
					if slices.Contains(f.Progress.HP[:], 0) {
						t.Fatalf("one strike dropped a healthy party member, %v to %v", full, f.Progress.HP)
					}
					if loss*4 < start*3 || loss >= start || wound == 0 {
						t.Fatalf("expected a survivable blow that wounds and costs at least three quarters of health, lost %d/%d healing penalty %d", loss, start, wound)
					}
				case "guard":
					if loss*2 >= start || wound != 0 {
						t.Fatalf("guard failed, lost %d/%d healing penalty %d", loss, start, wound)
					}
				default:
					if loss != 0 || wound != 0 {
						t.Fatalf("avoidance failed, lost %d/%d healing penalty %d", loss, start, wound)
					}
				}
			})
		}
	}
}

func TestSaltMintAtBowTax(t *testing.T) {
	for _, valve := range []int{1, 2} {
		t.Run(fmt.Sprint(valve), func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(4595 - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_linn").point)
			f.questItem("done:salt_cove", 1)
			f.questItem("done:salt_tax", 1)
			f.questItem(diveRuling, valve)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "pilot.json")}
			if c.v.Level != 14 {
				t.Fatal("wrong incoming level", c.v.Level)
			}
			pilotMint(p, valve, true)
			if c.v.Level != 15 {
				t.Fatal("missing advancement", c.v.Level)
			}
			pierChoice(c, mintLift, ":descend")
			pierChoice(c, mintReturn, ":quay")
			p.checkpoint("Mint passage")
			if !c.f.near(c.f.place("salt_out")) {
				t.Fatal("lost crew passage")
			}
		})
	}
}

func TestSaltMintReturningSeizer(t *testing.T) {
	f := mintPilot(t, false).f
	jobs := f.secondToll.mint.Jobs
	for _, j := range jobs[:2] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	q, site := jobs[2].Quest, jobs[2].Steps[0].Site
	f.questItem("accepted:"+q.ID, 1)
	f.warp(f.place(site).point)
	guard := f.foe(mintSeizer)
	guard.disengage()
	guard.X += 10
	use(t, f, site)
	reply := "reply:toll:" + site + ":0:0"
	f.reply(reply)
	if !guard.Returning || f.progress(q) != 0 || f.Marks["mint:roll"] != 0 {
		t.Fatal("lifted the wax before defeating the returning seizer")
	}
	guard.Returning = false
	f.hit(guard, tank, guard.MaxHP, "link")
	if f.Marks["mint:roll"] == 0 {
		t.Fatal("defeating the seizer did not award the roll")
	}
	f.revivePatrol(mintSeizer)
	f.foe(mintSeizer).disengage()
	f.reply(reply)
	if f.progress(q) != 1 {
		t.Fatal("returning seizer blocked a previously earned roll")
	}
}

func TestSaltMintRake(t *testing.T) {
	f := mintPilot(t, true).f
	i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == mintSeizer })
	if i < 0 {
		t.Fatal("missing pay seizer")
	}
	e := &f.Foes[i]
	f.warp(e.point)
	e.HP, e.Hits, e.Timer, e.Chasing = e.MaxHP/2, 2, 0, true
	trap := f.bracedTraps[e.ID]
	e.Threat[tank] = 100
	if trap.counterReady(e, f.Progress.HP) {
		t.Fatal("unengaged companions triggered a return")
	}
	e.Threat[healer] = 8
	down := f.Progress.HP
	down[healer] = 0
	if trap.counterReady(e, down) {
		t.Fatal("fallen healer triggered a return")
	}
	f.advanceFoe(i, .01)
	want := fmt.Sprintf("Braced · Blocks %d%% · %s", trap.BracePercent, trap.FollowUp.Warning)
	if warning := f.frame(false).Enemies[i].CastWarning; !e.BraceSpent || !trap.braced(e) || e.Remaining < 2 || warning != want {
		t.Fatalf("missing return warning %q, cast %q", warning, e.Cast)
	}
	f.resolveCast("interrupt", e)
	if liveBlast(e) || trap.counterReady(e, f.Progress.HP) {
		t.Fatal("interrupted return remained armed")
	}
	e.disengage()
	if e.BraceSpent || e.Threat != [3]float64{} {
		t.Fatal("retreat failed to reset the rake")
	}
}
