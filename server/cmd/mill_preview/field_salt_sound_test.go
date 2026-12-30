package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func pilotSaltSound(p *pilgrimage, hunt bool, rig, limit int) {
	c := p.campaign
	d := c.f.secondToll.sound
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	for i, j := range d.Jobs[:limit] {
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail("underlevel " + q.ID)
		}
		if i == 3 {
			p.visit("salt_camp")
		}
		c.acceptQuest(q.ID)
		for n := 0; n < 2; n++ {
			s := c.f.soundStep(i, n)
			p.saltDirection(q.ID, s.Site, true, false)
			if i == 0 && n == 1 && c.f.Marks[bearingStage] > 0 {
				pilotBearings(p, nil)
				continue
			}
			if n == 1 && (i == 3 || i == 1 && hunt) {
				enemy, material := soundMoth, d.Bait
				if i == 3 {
					enemy, material = soundTax, d.Prize
				}
				e := c.f.foe(enemy)
				if e == nil {
					c.fail("no patrol " + enemy)
				}
				if i == 3 {
					c.input(fieldCommand{Formation: "spread"})
				}
				begin, stock := c.f.Elapsed, c.f.count(material)
				pickup := c.collectNearby
				c.collectNearby = false
				c.input(fieldCommand{Go: true, point: c.f.place(s.Site).point})
				for tick := 0; tick < 90 && !c.v.Combat && e.dist(c.f.anchor()) > 12; tick++ {
					c.turn("")
				}
				c.turn("engage:" + enemy)
				for tick := 0; tick < 600 && c.f.progress(q) < q.Goal && c.wipes == wipes; tick++ {
					if !c.v.Combat && tick > 20 && len(c.f.path) == 0 {
						c.fail("lost patrol " + enemy)
					}
					c.fight()
				}
				c.t.Logf("Sound fight %s rig %d %.1fs HP %v downs %d", enemy, rig, c.f.Elapsed-begin, c.f.Progress.HP, c.downs)
				if c.f.progress(q) != q.Goal || c.wipes != wipes || e.LootID == "" || c.f.count(material) != stock {
					c.fail("unearned or missing loot " + enemy)
				}
				c.turn("approach-loot:" + e.LootID)
				for k := 0; k < 75 && c.f.lootWalk != nil; k++ {
					c.turn("")
				}
				c.turn("loot:" + e.LootID + ":all")
				if c.f.count(material) <= stock {
					c.fail("missed " + material)
				}
				c.collectNearby = pickup
				break
			}
			choice := s.Correct
			if i == 1 && n == 0 {
				choice = 1
			} else if i == 2 && n == 1 {
				choice = rig - 1
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			if i == 2 && n == 0 && c.f.Marks[coveStage] > 0 {
				pilotCoveTow(p, rig, nil)
			}
			if i == 1 && n == 1 && !hunt {
				pilotMothFlight(p, rig, nil)
			}
			if i == 1 && n == 0 && !hunt {
				p.checkpoint("Reconsider the reef")
				pierChoice(c, s.Site, ":1:0")
			}
			if n == 0 {
				p.checkpoint("Pilot crossing")
			}
		}
		p.saltDirection(q.ID, q.NPC, true, true)
		c.visit(q.NPC)
		if i < 3 {
			c.claim(q.ID)
		} else {
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("missing pilot reward")
			}
			if !c.choosePartyKit() {
				c.turn("reply:complete:" + q.ID + ":" + p.campPrize(q, card.Errand.Choices))
			}
			if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
				c.fail("no ring")
			}
		}
		p.checkpoint(q.Name)
	}
	c.t.Logf("Sound route %d hunt %t rig %d %.1fs XP %d to %d kills %d min HP %d%% downs %d", limit, hunt, rig, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}
func TestSaltSound(t *testing.T) {
	for _, run := range []struct {
		hunt       bool
		rig, limit int
	}{{false, 1, 3}, {true, 1, 4}, {false, 2, 4}} {
		t.Run(fmt.Sprintf("%d-%d", run.limit, run.rig), func(t *testing.T) {
			mk := fresh
			if run.limit == 4 {
				mk = marchingTrio
			}
			f := mk(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[9+run.limit] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place(diveDesk).point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sound.json")}
			pilotSaltSound(p, run.hunt, run.rig, run.limit)
			if c.f.Marks[soundRig] != run.rig || run.limit == 3 && (c.kills > 0 || c.encounters > 0 || c.f.done("salt_tax")) {
				t.Fatal("unsafe crossing or missing rig")
			}
		})
	}
}

func TestSaltSoundRepeat(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.sound
	q := d.Jobs[3].Quest
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no patrol offer")
	}
	i, e := f.liveFoe(soundTax)
	if e == nil {
		t.Fatal("no pirate")
	}
	f.Marks[soundRig] = 1
	slow := f.combatSpec(e.fieldEnemy).Phases
	f.Marks[soundRig] = 2
	grounded := f.combatSpec(e.fieldEnemy).Phases
	if slow[0].Levy.Aim != "mana" || grounded[0].Levy.Aim != "threat" || slow[1].Windup <= grounded[1].Windup || !grounded[1].WoundOnHit {
		t.Fatal("rig had no effect")
	}
	site := d.Jobs[3].Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	f.reply("reply:toll:" + site + ":0:0")
	for k := 0; k < 2; k++ {
		stock := f.count(d.Prize)
		f.warp(e.point)
		f.hitFrom(e, 0, 3*e.MaxHP, "attack", "")
		if e.LootID == "" || e.Respawn != d.Respawn || f.count(d.Prize) != stock {
			t.Fatal("patrol reward bypassed corpse")
		}
		pulse(f, fieldCommand{Action: "loot:" + e.LootID + ":all"})
		if f.count(d.Prize) <= stock {
			t.Fatal("missing renewable crystal")
		}
		f.warp(f.place(q.NPC).point)
		if f.questChoice("quest:"+q.ID, q.Keepsake.Affixes[k]) != (k == 0) {
			t.Fatal("wrong first hunt reward")
		}
		if k == 0 {
			f = reloadOrders(t, f)
			if f.foe(soundTax) != nil {
				t.Fatal("respawn on reload")
			}
			f.advanceFoe(i, d.Respawn+1)
			f.advanceFoe(i, .2)
			e = f.foe(soundTax)
			if e == nil {
				t.Fatal("no repeat hunt")
			}
		}
	}
}

func TestSaltSoundPursuit(t *testing.T) {
	f := marchingTrio(t)
	i, e := f.liveFoe(soundTax)
	f.warpInFormation(e.add(point{X: -7}))
	f.Members[healer] = f.anchor().add(point{Z: 2})
	f.Mana = [3]float64{25, 60, 95}
	for rig := 1; rig <= 2; rig++ {
		f.questItem(soundRig, 1)
		e.Chasing = true
		e.Timer = 0
		f.advanceFoe(i, .05)
		want := f.Members[healer]
		if rig == 2 {
			want = f.Members[tank]
		}
		if !liveBlast(e) || (point{e.AOEX, e.AOEZ}) != want || e.Marked == 0 {
			t.Fatal("wrong ranged anchor target", rig, e.fieldCast, e.AOEX, e.AOEZ, want)
		}
		f.stopCast(e)
	}
	e.HP = e.MaxHP / 2
	e.Timer = 0
	for range 60 {
		f.advanceFoe(i, .05)
		if liveBlast(e) {
			break
		}
	}
	if !liveBlast(e) || e.Cast != "Chain sweep" || (point{e.AOEX, e.AOEZ}) != e.point || e.Marked == 0 {
		t.Fatal("pirate swept empty ground or moved the circle off himself", e.point, e.fieldCast, e.AOEX, e.AOEZ, e.Marked)
	}
}
