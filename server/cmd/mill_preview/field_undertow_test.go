package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUndertowAlarm(t *testing.T) {
	for supply := 0; supply <= 2; supply++ {
		f := marchingTrio(t)
		d := &f.secondToll.works.undertow
		if f.foe(underBoss) != nil || len(f.undertowBook(nil)) > 0 {
			t.Fatal("premature access")
		}
		f.openSchool()
		f.awardXP(f.rules.Levels[12] - f.Progress.XP)
		f.rest(&f.Progress)
		f.questItem("accepted:"+underJob, 1)
		f.questItem(d.Quest.Event, 8)
		f.Marks[underSupply] = supply
		f.Marks[underExit] = 1
		bell := d.Stops[9].Site
		f.undertowReply(bell, "pump:8:0")
		if f.foe(underBoss) != nil {
			t.Fatal("remote pull")
		}
		f.warp(f.place(bell).point)
		f.undertowReply(bell, "pump:8:0")
		e := f.foe(underBoss)
		if e == nil || !f.bossEncounter(e) || f.combatSpec(e.fieldEnemy).Phases[0].Windup <= d.Phases[0].Windup {
			t.Fatal("no foreman or lookout")
		}
		before := e.HP
		f.markCast(e, d.Phases[0].Name, d.Phases[0].Windup, d.Phases[0].Radius, e.point)
		if f.stopCast(e) == "" || e.HP != before-e.MaxHP*d.Backlash/100 {
			t.Fatal("interrupt failed to catch the brake")
		}
		for i, id := range []string{"undertow_hook", "undertow_wing"} {
			before = e.HP
			f.undertowImpact(d.Phases[i].Name, 0)
			if f.foe(id) != nil || e.HP >= before {
				t.Fatal("clean dodge still called", id)
			}
			f.undertowImpact(d.Phases[i].Name, 1)
			if (f.foe(id) != nil) == (supply == i+1) {
				t.Fatal("wrong crew", id, supply)
			}
			if a := f.foe(id); a != nil {
				a.HP--
				hp := a.HP
				f.undertowImpact(d.Phases[i].Name, 2)
				if a.HP != hp {
					t.Fatal("repeated summon")
				}
			}
		}
	}
}

func TestUndertowStations(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("salt_ren").point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sump.json")}
	f.give("bandage", 1)
	pilotUndertow(p, 0, 2, 0, func(string) {})
}

func TestEarnedUndertow(t *testing.T) {
	for _, run := range []struct {
		name, env              string
		first, supply, outcome int
	}{
		{"solo", "KITHLANDS_PUMP_SOLO", 1, 1, 1},
		{"trio", "KITHLANDS_PUMP_TRIO", 0, 0, 1},
		{"clinic", "KITHLANDS_PUMP_TRIO", 1, 2, 0},
		{"net", "KITHLANDS_PUMP_TRIO", 1, 1, 0},
	} {
		t.Run(run.name, func(t *testing.T) {
			path := os.Getenv(run.env)
			if path == "" {
				t.Skip("requires public Saltglass arrival save")
			}
			p, save := earnedDrillFrom(t, fieldShared, path, run.name)
			p.continuous = true
			p.collectNearby = true
			p.provisioned = true
			p.previous = p.f.Elapsed
			if run.name == "solo" {
				b := p.f.provisionBundles(courtLarder)[0]
				pierChoice(p.campaign, courtLarder, ":"+b.action(p.f.Gold))
			}
			if (p.f.Progress.Size == 1) != (run.name == "solo") || p.f.level() < 13 || p.f.done(underJob) {
				t.Fatal("unexpected expedition input")
			}
			pilotUndertow(p, run.first, run.supply, run.outcome, save)
		})
	}
}

func pilotUndertow(p *pilgrimage, order, supply, exit int, save func(string)) {
	pilotPumpRoll(p, order, supply, exit, save, false)
}
func pilotPumpRoll(p *pilgrimage, order, supply, exit int, save func(string), onward bool) {
	c := p.campaign
	q := c.f.secondToll.works.undertow.Quest
	c.visit(q.NPC)
	save("offer")
	start, xp, kills, walk, combat := c.f.Elapsed, c.f.Progress.XP, c.kills, p.walked, c.combat
	c.acceptQuest(q.ID)
	for n := 0; n < q.Goal; n++ {
		room := c.f.underRoom(n)
		if qrow := c.utilityRow(q.ID); !qrow.Local || qrow.Action != "use:"+room.Site {
			c.fail("lost trail " + qrow.Action)
		}
		if n == 9 {
			if !p.continuous {
				p.checkpoint("Drum pull")
			}
			save("pull")
			before := c.f.Elapsed
			for k := 0; k < 700 && c.v.Combat; k++ {
				c.fight()
			}
			if c.f.Marks["down:"+underBoss] == 0 {
				c.fail(fmt.Sprintf("foreman escaped hook=%d gull=%d", c.f.Marks[underAlarm+":undertow_hook"], c.f.Marks[underAlarm+":undertow_wing"]))
			}
			c.t.Logf("DRUM %.1fs, HP %v, hook %d gull %d", c.f.Elapsed-before, c.f.Progress.HP, c.f.Marks[underAlarm+":undertow_hook"], c.f.Marks[underAlarm+":undertow_wing"])
		}
		room = c.f.underRoom(n)
		if onward && n == 8 && c.f.Progress.Size > 1 {
			c.input(fieldCommand{Formation: "spread"})
		}
		c.visit(room.Site)
		if e := c.f.foe(room.Enemy); room.Enemy != "" && e != nil {
			c.turn("engage:" + room.Enemy)
			for k := 0; k < 200 && c.f.foe(room.Enemy) != nil; k++ {
				if c.v.Combat {
					c.fight()
				} else {
					c.turn("")
				}
			}
			c.visit(room.Site)
		}
		if card := c.v.Council; card == nil || !strings.Contains(card.Clue, room.Line) {
			c.fail(fmt.Sprintf("wrong room %s enemy %s card %v", room.Site, room.Enemy, card))
		}
		save(fmt.Sprintf("stage-%d", n))
		i := room.Correct
		key := fmt.Sprintf(":pump:%d:", n)
		switch n {
		case 0:
			i = order
		case 5:
			i = supply
		case 6:
			i = exit
		default:
			if len(room.Choices) > 1 {
				replyPier(c, room.Site, fmt.Sprintf("%s%d", key, 1-i))
				if c.f.progress(q) != n {
					c.fail("bad answer")
				}
				c.visit(room.Site)
			}
		}
		bandages, rations := c.f.count("bandage"), c.f.count("ration")
		replyPier(c, room.Site, fmt.Sprintf("%s%d", key, i))
		if c.f.progress(q) != n+1 {
			c.fail("no progress after " + room.Site)
		}
		if n == 5 {
			c.f.undertowReply(room.Site, fmt.Sprintf("pump:5:%d", i))
			if supply == 0 {
				bandages--
			} else if supply == 1 {
				rations--
			}
			if c.f.count("bandage") != bandages || c.f.count("ration") != rations {
				c.fail("wrong provision")
			}
		}
		if n == 2 || n == 4 || n == 7 {
			p.checkpoint(room.Site)
		}
	}
	c.visit(q.NPC)
	save("claim")
	c.claim(q.ID)
	if !onward {
		p.continuous = false
	}
	p.checkpoint("Foreman's pay roll")
	svc := c.f.underService()
	if svc == nil || !c.f.done(q.ID) || c.f.Marks[underExit] != exit+1 || c.wipes != 0 || c.f.foe(underBoss) != nil {
		c.fail("lost resolution")
	}
	c.t.Logf("UNDERTOW order=%d supply=%d rescue=%d %.1fs %.0fm XP+%d %d kills %.1fs combat %d%% minimum HP %d downs", order, supply, exit, c.f.Elapsed-start, p.walked-walk, c.f.Progress.XP-xp, c.kills-kills, float64(c.combat-combat)*fieldPulse.Seconds(), c.low, c.downs)
	if onward {
		return
	}
	site := underPrefix + "board"
	c.visit(site)
	save("service")
	gold, qty, before := c.f.Gold, c.f.count(svc.Supply), c.f.count(svc.Reward)
	replyPier(c, site, fmt.Sprintf(":pump:trade:%d", gold))
	c.f.undertowReply(site, fmt.Sprintf("pump:trade:%d", gold))
	if c.f.Gold != gold-svc.Fee || c.f.count(svc.Reward) != before+1 || c.f.count(svc.Supply) != qty-1 {
		c.fail("wrong post-rescue delivery")
	}
	p.checkpoint("Intake receipt")
}

func TestPumpworksBounds(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	for _, r := range f.secondToll.works.undertow.Stops {
		p := f.place(r.Site).point
		f.warp(p)
		if f.inSurveyVault() || f.beyondGateway(p) || !f.tollAvailable() || !f.wild.Reach.inside(p) {
			t.Fatal("wrong territory", r.Site)
		}
	}
	f.warp(f.place("vault_exit").point)
	if !f.inSurveyVault() || !f.beyondGateway(f.anchor()) || f.tollAvailable() {
		t.Fatal("lost vault")
	}
	for _, pair := range [][2]string{{"board", "drum"}, {"board", "ferry"}, {"cot", "bell"}, {"key", "rope"}} {
		a, b := f.place(underPrefix+pair[0]).point, f.place(underPrefix+pair[1]).point
		if f.mesh.clear(a, b) != (pair[0] == "key") || len(f.mesh.route(a, b)) == 0 {
			t.Fatal("wrong gallery path", pair)
		}
	}
}
