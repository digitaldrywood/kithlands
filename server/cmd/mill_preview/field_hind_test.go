package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPilotHind(t *testing.T) {
	if os.Getenv("KITHLANDS_HIND") != "1" {
		t.Skip("set KITHLANDS_HIND=1 for the Hartwood census")
	}
	c := pilotFounder(t, "cleave")
	pilotLesson(c)
	pilotSupply(c)
	c.visit("camp")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "hind.json")}
	p.checkpoint("Provisioned")
	c.visit("roads")
	pilotTern(c, ternWest, false)
	p.checkpoint("Tern rescue")
	c.visit("brine_down")
	pilotHind(p, false)
	if os.Getenv("KITHLANDS_CLAIMS") == "1" {
		c.provisioned = true
		brought := c.f.count("ration")
		pilotClaims(p, ternForge, false)
		if os.Getenv("KITHLANDS_RESCUE") == "1" {
			pilotRescue(p, false)
		}
		c.t.Logf("Rations brought %d, remaining %d", brought, c.f.count("ration"))
		p.checkpoint("Solo at the forge")
	}
}

func TestHind(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[4] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("hind_counter").point)
	if f.questAction("quest:accept:hind_tracks") {
		t.Fatal("available before the oar")
	}
	f.questItem("done:winter_oar", 1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "census.json")}
	pilotHind(p, true)
}

func pilotHind(p *pilgrimage, stall bool) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	for i, j := range c.f.secondToll.hind.Jobs {
		q := j.Quest
		c.t.Logf("start %s %.1fs XP %d level %d", q.ID, c.f.Elapsed, c.f.Progress.XP, c.v.Level)
		c.acceptQuest(q.ID)
		if row := c.utilityRow(q.ID); !row.Local || row.Action != "use:"+j.Steps[0].Site {
			c.fail("misdirected census " + row.Action)
		}
		switch i {
		case 0:
			pierChoice(c, hindRail, ":hind_tracks:0:0")
			pierChoice(c, hindSalt, ":hind_tracks:1:1")
		case 1:
			pierChoice(c, hindPrefix+"bend", ":hind_count:0:0")
			pierChoice(c, hindPrefix+"ford", ":hind_count:1:2")
			if c.f.progress(q) != 1 {
				c.fail("counted the same doe twice")
			}
			p.checkpoint("Recount")
			pierChoice(c, hindPrefix+"ford", ":hind_count:1:1")
		case 2:
			pierChoice(c, hindPrefix+"wire", ":hind_net:0:1")
			pierChoice(c, hindPrefix+"horn", ":hind_net:1:0")
		case 3:
			pierChoice(c, hindPrefix+"horn", ":hind_fog:0:0")
			if stall {
				for k := 0; k < 600 && int(c.f.Elapsed) <= c.f.Marks[hindLimit]; k++ {
					c.tick("")
				}
				if q, _, _ := c.f.hindActivity(hindSalt); q.ID != "" {
					c.fail("expired herd gate")
				}
			}
			if retries := pilotFogGate(c, q); stall && retries == 0 {
				c.fail("missed fog restart")
			}
		case 4:
			if stall {
				pierChoice(c, hindHut, ":hind_pact:0:1")
			} else {
				pierChoice(c, hindHut, ":hind_pact:0:0")
			}
			p.checkpoint("Planks assigned")
			if c.f.hindDestination(hindRail) != "" {
				c.fail("premature route")
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	p.checkpoint("Drover pact")
	if stall {
		if c.f.hindDestination(hindRail) != "" {
			c.fail("received both benefits")
		}
		coins, fish := c.f.Gold, c.f.count("brook")
		c.visit(hindHut)
		if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
			c.fail("no pantry")
		}
		c.turn("reply:" + c.v.Council.Replies[1].ID)
		if c.f.count("brook") != fish+1 || c.f.Gold != coins-5 {
			c.fail("bad pantry exchange")
		}
	} else {
		pierChoice(c, hindRail, ":guide")
		if !c.f.near(c.f.place(hindSalt)) {
			c.fail("no east guide")
		}
		pierChoice(c, hindSalt, ":guide")
		if !c.f.near(c.f.place(hindRail)) {
			c.fail("no return guide")
		}
	}
	p.checkpoint("Herd counted")
	c.t.Logf("Hind census %.1fs, XP %d to %d, %d kills, %d downs, minHP %d%%", c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.downs, c.low)
}

func pilotFogGate(c *campaign, q questDef) int {
	c.t.Helper()
	horn := hindPrefix + "horn"
	for attempt := 0; attempt < 3; attempt++ {
		if c.f.progress(q) != 1 {
			c.fail("missing herd call")
		}
		deadline := c.f.Marks[hindLimit]
		if int(c.f.Elapsed) < deadline {
			c.visit(hindSalt)
			if int(c.f.Elapsed) < deadline {
				card := c.v.Council
				if card == nil || len(card.Replies) != 1 || card.Replies[0].ID != "toll:"+hindSalt+":hind_fog:1:0" {
					c.fail("missing live salt gate reply")
				}
				c.turn("reply:" + card.Replies[0].ID)
				if c.f.progress(q) == q.Goal && c.utilityRow(q.ID).Ready {
					return attempt
				}
			}
		}
		if int(c.f.Elapsed) < deadline || c.f.progress(q) != 1 || c.utilityRow(q.ID).Action != "use:"+horn {
			c.fail("missing direction to restart expired gate")
		}
		if live, _, _ := c.f.hindActivity(hindSalt); live.ID != "" {
			c.fail("salt gate stayed open after expiry")
		}
		if attempt == 2 {
			break
		}
		c.t.Logf("Fog expired at %ds, returning to horn at %.1fs after %d meals", deadline, c.f.Elapsed, c.meals)
		pierChoice(c, horn, ":hind_fog:1:0")
		if c.f.Marks[hindLimit] <= deadline || c.f.progress(q) != 1 || c.utilityRow(q.ID).Action != "use:"+hindSalt {
			c.fail("horn did not renew the crossing")
		}
	}
	c.fail("salt gate missed three crossings")
	return 0
}

func TestFogReattempt(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[5] - f.Progress.XP)
	f.rest(&f.Progress)
	for _, id := range []string{"winter_oar", "hind_tracks", "hind_count", "hind_net"} {
		f.questItem("done:"+id, 1)
	}
	q := f.secondToll.hind.Jobs[3].Quest
	f.warpInFormation(f.place(q.NPC).point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	c.acceptQuest(q.ID)
	pierChoice(c, hindPrefix+"horn", ":hind_fog:0:0")
	deadline := f.Marks[hindLimit]
	for range 600 {
		if int(f.Elapsed) >= deadline-2 {
			break
		}
		c.tick("")
	}
	if int(f.Elapsed) >= deadline || c.utilityRow(q.ID).Action != "use:"+hindSalt {
		t.Fatal("expected live crossing at departure")
	}
	if retries := pilotFogGate(c, q); retries != 1 || f.Marks[hindLimit] <= deadline || f.Marks[q.Event] != q.Goal {
		t.Fatal("missed or repeated recovery", retries)
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	if !f.done(q.ID) {
		t.Fatal("no census handoff")
	}
}

func TestHindHunter(t *testing.T) {
	f := fresh(t)
	f.unlock("kest")
	f.openSchool()
	f.awardXP(f.rules.Levels[3] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:winter_oar", 1)
	f.warp(f.place("hind_counter").point)
	if !f.questAction("quest:accept:hind_tracks") {
		t.Fatal("missing census")
	}
	f.warp(f.place(hindRail).point)
	use(t, f, hindRail)
	fake := "reply:toll:" + hindRail + ":track"
	pulse(f, fieldCommand{Action: fake})
	if f.Marks["hind:hind_tracks"] != 0 {
		t.Fatal("non-hunter bypassed census")
	}
	for i, id := range f.Lineup {
		if id == "kest" {
			pulse(f, fieldCommand{Leader: &i})
			break
		}
	}
	f.warp(f.place(hindRail).point)
	use(t, f, hindRail)
	if card := f.tollCard(); card == nil || len(card.Replies) != 2 || "reply:"+card.Replies[1].ID != fake {
		t.Fatal("hunter shortcut absent")
	}
	pulse(f, fieldCommand{Action: fake})
	if f.Marks["hind:hind_tracks"] != 2 {
		t.Fatal("hunter shortcut failed")
	}
}

func TestHindHiveCrossing(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[3] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("hind_counter").point)
	wire, horn := f.place(hindPrefix+"wire"), f.place(hindPrefix+"horn")
	south := point{X: wire.X, Z: 255}
	for _, target := range []point{south, wire.point, south, {X: horn.X, Z: south.Z}, horn.point} {
		pulse(f, fieldCommand{Go: true, point: target})
		waitFor(t, f, func() bool { return f.inBattle() || f.anchor().dist(target) < .5 })
		if f.inBattle() {
			t.Fatal("south path pulled a patrol", f.anchor(), f.Target)
		}
	}
	pulse(f, fieldCommand{Go: true, point: wire.point})
	waitFor(t, f, func() bool {
		return f.foe("rowan_pack2").Chasing && f.foe("western_lookout").Cast == "Wax drop"
	})
	lookout := f.foe("western_lookout")
	if lookout.Level != 4 || lookout.Remaining < 2 || lookout.Radius != 3 {
		t.Fatal("missing warning window", lookout.fieldEnemy)
	}
}

func TestEastHiveVolley(t *testing.T) {
	for _, response := range []string{"close", "interrupt", "spread", "stay", "solo"} {
		t.Run(response, func(t *testing.T) {
			f := fresh(t)
			if response != "solo" {
				f.unlock("rook")
				f.unlock("mira")
			}
			f.awardXP(f.rules.Levels[3] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe("rowan_pack0")
			if e == nil || e.Level != 4 {
				t.Fatal("expected eastern raider")
			}
			p := f.currentPatrol(i)
			f.warp(e.add(point{X: -4}))
			f.Members[1] = e.add(point{X: -5})
			f.Members[2] = e.add(point{X: -6.25})
			f.Target = e.ID
			f.advanceFoe(i, .05)
			if !liveBlast(e) || e.Cast != p.Opener.Name || e.Remaining < 2 || p.FollowUp == nil {
				t.Fatal("missing advance warning")
			}
			before := f.Progress.HP
			switch response {
			case "close", "solo":
				f.Members[0] = e.add(point{X: -f.approachReach()})
			case "interrupt":
				f.stopCast(e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response != "stay" && response != "spread" {
				if liveBlast(e) || before[0] != f.Progress.HP[0] {
					t.Fatal("raider failed to lose the shot", e.fieldCast)
				}
				return
			}
			if e.Cast != p.FollowUp.Name || f.Members[2].dist(point{e.AOEX, e.AOEZ}) > .01 {
				t.Fatal("no warning at farthest ally", e.fieldCast)
			}
			if response == "spread" {
				f.Members[2] = f.Members[2].add(point{Z: e.Radius + 0.5})
			}
			hp := f.Progress.HP[2]
			f.advanceFoe(i, e.Remaining+.01)
			if (f.Progress.HP[2] < hp) != (response == "stay") {
				t.Fatal("swarm ignored movement", hp, f.Progress.HP[2])
			}
		})
	}
}
