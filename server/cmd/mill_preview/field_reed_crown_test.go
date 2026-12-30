package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func reedDirection(t *testing.T, v fieldFrame, q questDef, target string, local, ready bool) {
	t.Helper()
	for _, row := range v.Quests {
		if row.ID == q.ID {
			if row.Action != "use:"+target || row.Local != local || row.Region != "Cloudbreak" || row.Ready != ready {
				t.Fatalf("reed journal %s expected %s local %t ready %t, got %s in %q local %t ready %t", q.ID, target, local, ready, row.Action, row.Region, row.Local, row.Ready)
			}
			return
		}
	}
	t.Fatalf("missing reed journal %s", q.ID)
}

func pilotReed(p *pilgrimage, team, weave bool) {
	pilotReedBait(p, team, weave, "")
}

func pilotReedBait(p *pilgrimage, team, weave bool, bait string) {
	c := p.campaign
	d := c.f.secondToll.reeds
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	for i, j := range d.Jobs {
		q := j.Quest
		if c.f.foe(rushCrown) != nil {
			c.fail("premature Crown patrol")
		}
		if i == 3 && !team {
			break
		}
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			if i == 2 && n == 1 && weave {
				continue
			}
			reedDirection(c.t, c.v, q, s.Site, true, false)
			if i == 3 && n == 1 {
				p.checkpoint("Crown horn")
				e := c.f.foe(rushCrown)
				if e == nil || e.Level != 10 {
					c.fail("no Crown after calling")
				}
				c.input(fieldCommand{Formation: "spread"})
				clock, wipes := c.f.Elapsed, c.wipes
				c.turn("engage:" + rushCrown)
				for tick := 0; tick < 600 && c.f.Marks[rushCalled] != 0 && c.wipes == wipes; tick++ {
					if e := c.f.foe(rushCrown); e == nil || tick > 12 && !e.Chasing {
						c.fail("Crown slipped the leash")
					} else if c.v.Party[c.f.Leader].DodgeExit != nil && e.Remaining > 0 && len(c.f.path) == 0 {
						z := e.AOEZ + e.Radius + .4
						if e.AOEZ > c.f.place(s.Site).Z {
							z = e.AOEZ - e.Radius - .4
						}
						c.input(fieldCommand{Go: true, point: point{c.f.anchor().X, z}})
						continue
					}
					c.fight()
				}
				c.t.Logf("Reed Crown fight %.1fs L%d HP %v min %d%% downs %d", c.f.Elapsed-clock, c.v.Level, c.f.Progress.HP, c.low, c.downs)
				if c.f.Marks[rushCalled] != 0 {
					c.fail("Crown survived")
				}
				break
			}
			k := s.Correct
			if i == 2 && ((n == 0 && weave) || (n == 2 && team)) {
				k = 1
			}
			thread, skill := c.f.count(d.Thread), c.f.tradeXP("Weaving")
			if i == 3 && n == 0 && bait != "" {
				pilotBait(c, s.Site, rushCrown, d.Bait, bait)
			} else {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", i, n, k))
			}
			if i == 1 {
				before := c.f.Elapsed
				for range 10 {
					c.tick("")
				}
				if c.f.progress(q) != 0 || c.f.Marks[rushDrive] == 0 {
					c.fail("stationary flare cleared the wolf")
				}
				turned := false
				for tick := 0; tick < 450 && c.f.progress(q) == 0; tick++ {
					r := c.utilityRow(q.ID)
					if r.Beacon == nil || r.Beacon.ID != "rush_drive" || c.v.Combat {
						c.fail(fmt.Sprintf("lost bell thief beacon %v %s", r.Beacon, r.Objective))
					}
					if !turned && r.Objective == d.Drive.East {
						p.checkpoint("Turn the wolf east")
						turned = true
					}
					eliteWalk(c, r.Beacon.point)
				}
				if !turned || c.f.Marks[rushFlare] == 0 || c.f.foe(rushThief) != nil || c.f.Marks[rushDrive] != 0 {
					c.fail("wolf never escaped")
				}
				c.t.Logf("Guided bell thief %.1fs", c.f.Elapsed-before)
			}
			if i == 2 && n == 0 {
				if weave && (c.f.count(d.Thread) != thread-1 || c.f.tradeXP("Weaving") <= skill) || !weave && (c.f.count(d.Thread) != thread || c.f.tradeXP("Weaving") != skill) {
					c.fail("incorrect weaving cost or skill")
				}
				p.checkpoint("Net started")
			}
		}
		reedDirection(c.t, c.v, q, q.NPC, true, true)
		c.visit(q.NPC)
		if i < 3 {
			c.claim(q.ID)
		} else {
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("missing chime choice")
			}
			if !c.choosePartyKit() {
				c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[0].ID)
			}
			if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID == "" {
				c.fail("missing chime receipt")
			}
		}
		p.checkpoint(q.Name)
	}
	c.t.Logf("Reed Crown party %d weaving %t %.1fs XP %d to %d kills %d", c.f.Progress.Size, weave, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills)
}

func TestReedCrown(t *testing.T) {
	for _, team := range []bool{false, true} {
		t.Run(fmt.Sprintf("party%t", team), func(t *testing.T) {
			makeField := fresh
			if team {
				makeField = marchingTrio
			}
			f := makeField(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("rush_guide").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "reed.json")}
			pilotReed(p, team, false)
		})
	}
}

func TestReedCrownTravel(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	f.rest(&f.Progress)
	for _, j := range f.secondToll.reeds.Jobs {
		q := j.Quest
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:accept:" + q.ID) {
			t.Fatal("missing quest", q.ID)
		}
		for _, ready := range []bool{false, true} {
			if ready {
				f.questItem(q.Event, q.Goal)
			}
			for _, pair := range [][2]string{{"camp", "roads"}, {"clinker_camp", "clinker_down"}} {
				f.warp(f.place(pair[0]).point)
				reedDirection(t, f.frame(false), q, pair[1], false, ready)
			}
		}
		f.questItem("done:"+q.ID, 1)
	}
}

func TestReedCrownNet(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	f.rest(&f.Progress)
	pulse(f, fieldCommand{Action: "trade:learn:Weaving"})
	l := workshopAssignment(t, f, "pattern_towrope")
	q, eligible := f.workshopQuest(l)
	f.warp(f.place(q.NPC).point)
	if !eligible || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("no weaving lesson")
	}
	f.warp(f.place(l.Recovery.Site).point)
	use(t, f, l.Recovery.Site)
	card := f.conversation()
	f.reply("reply:" + card.Replies[0].ID)
	d := f.secondToll.reeds
	f.setCount(d.Thread, 2)
	if f.ingredientClaims().needed(d.Thread) != 2 {
		t.Fatal("no flax reserved")
	}
	for _, j := range d.Jobs[:2] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	j := d.Jobs[2]
	f.warp(f.place(j.Quest.NPC).point)
	if !f.questAction("quest:accept:" + j.Quest.ID) {
		t.Fatal("no net")
	}
	site := j.Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	if len(f.tollCard().Replies) != 1 {
		t.Fatal("offered reserved flax")
	}
	action := "reply:toll:" + site + ":2:0:1"
	f.reply(action)
	if f.count(d.Thread) != 2 || f.progress(j.Quest) != 0 {
		t.Fatal("spent reserved flax")
	}
	f.give(d.Thread, 1)
	use(t, f, site)
	f.reply(action)
	f.reply(action)
	if f.count(d.Thread) != 2 || f.progress(j.Quest) != 2 {
		t.Fatal("bad net cost or progress")
	}
}

func TestReedCrownRewards(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	f.rest(&f.Progress)
	jobs := f.secondToll.reeds.Jobs
	fight := func(id string, n int) {
		t.Helper()
		e := f.foe(id)
		if e == nil {
			t.Fatal("missing patrol", id)
		}
		f.warp(e.point)
		item := f.secondToll.reeds.Item
		before := f.count(item)
		f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
		if e.LootID == "" || f.count(item) != before {
			t.Fatal("expected uncollected reeds")
		}
		pulse(f, fieldCommand{Action: "loot:" + e.LootID + ":all"})
		if f.count(item) < before+n {
			t.Fatal("lost reeds", id)
		}
	}
	f.questItem("done:"+jobs[0].Quest.ID, 1)
	q := jobs[1].Quest
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no thief quest")
	}
	fight(rushThief, 1)
	if f.progress(q) != 1 || f.Marks[rushFlare] != 0 {
		t.Fatal("ignored hunt")
	}
	f.questItem("done:"+q.ID, 1)
	f.questItem("done:"+jobs[2].Quest.ID, 1)
	f.questItem(rushNet, 1)
	q = jobs[3].Quest
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no challenge")
	}
	horn := jobs[3].Steps[0].Site
	ring := func() {
		t.Helper()
		f.warp(f.place(horn).point)
		use(t, f, horn)
		card := f.tollCard()
		if card == nil || len(card.Replies) == 0 || strings.Contains(card.Replies[0].ID, "bait_") {
			t.Fatal("missing free horn")
		}
		f.reply("reply:" + card.Replies[0].ID)
	}
	ring()
	if f.foe(rushCrown) == nil {
		t.Fatal("missing Crown")
	}
	e := f.foe(rushCrown).fieldEnemy
	wide := f.combatSpec(e).Phases[1]
	f.Marks[rushNet] = 2
	tight := f.combatSpec(e).Phases[1]
	if !wide.WoundOnHit || tight.WoundOnHit || tight.Windup >= wide.Windup {
		t.Fatal("net did not affect the hunt")
	}
	fight(rushCrown, 2)
	f.warp(f.place(q.NPC).point)
	if !f.questChoice("quest:"+q.ID, q.Keepsake.Affixes[0]) {
		t.Fatal("missing first prize")
	}
	paid := f.PaidQuests[q.ID]
	if paid.GearID == "" {
		t.Fatal("missing chime receipt")
	}
	f = reloadOrders(t, f)
	ring()
	if f.foe(rushCrown) != nil {
		t.Fatal("no repeat cooldown")
	}
	f.Elapsed += float64(f.secondToll.reeds.Cooldown) + 1
	ring()
	before := len(f.Equipment)
	f.economy.Drops.Elite.Gear = 10000
	fight(rushCrown, 2)
	if len(f.Equipment) != before+1 {
		t.Fatal("missing repeat patrol loot")
	}
	f.warp(f.place(q.NPC).point)
	xp, gold := f.Progress.XP, f.Gold
	if f.questChoice("quest:"+q.ID, q.Keepsake.Affixes[1]) || f.PaidQuests[q.ID] != paid || f.progress(q) != q.Goal || f.Progress.XP != xp || f.Gold != gold {
		t.Fatal("duplicate quest payment")
	}
	chimes := 0
	for _, item := range f.Equipment {
		if strings.HasPrefix(item.Name, q.Keepsake.Name) {
			if item.ID != paid.GearID {
				t.Fatal("unexpected chime", item.ID)
			}
			chimes++
		}
	}
	if chimes != 1 {
		t.Fatal("duplicate chime")
	}
}

func TestReedCrownFlare(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[8] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.reeds
	j := d.Jobs[1]
	site := j.Steps[0].Site
	f.questItem("done:"+j.Quest.After, 1)
	f.warp(f.place(j.Quest.NPC).point)
	if !f.questAction("quest:accept:" + j.Quest.ID) {
		t.Fatal("missing thief quest")
	}
	f.warp(f.place(site).point)
	choose := func(verb string) {
		t.Helper()
		use(t, f, site)
		f.reply("reply:toll:" + site + ":" + verb)
	}
	choose("1:0:0")
	choose("stop")
	if f.Marks[rushDrive] != 0 || f.progress(j.Quest) != 0 {
		t.Fatal("stopping the drive gave credit or left the wolf passive")
	}
	choose("1:0:0")
	e := f.foe(rushThief)
	at := e.point
	f.warp(at.add(point{Z: -2}))
	pulse(f, fieldCommand{})
	if e.point != at || e.Chasing || f.progress(j.Quest) != 0 {
		t.Fatal("wolf moved with player blocking its path")
	}
	f.warp(at.add(point{Z: 3}))
	pulse(f, fieldCommand{})
	if e.Z >= at.Z || e.Chasing {
		t.Fatal("wolf did not move away from flare")
	}
	f.hitFrom(e, 0, e.MaxHP*2, "attack", "")
	if f.Marks[rushDrive] != 0 || f.Marks[rushFlare] != 0 || f.progress(j.Quest) != 1 || e.LootID == "" {
		t.Fatal("switching to the hunt lost the cache or paid twice")
	}
}
