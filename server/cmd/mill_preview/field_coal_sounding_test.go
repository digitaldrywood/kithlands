package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func pilotSounding(p *pilgrimage, dir string, boss bool) {
	pilotLeaf(p, dir, boss, 0)
}
func pilotLeaf(p *pilgrimage, dir string, boss bool, leaf int) {
	c := p.campaign
	d := c.f.secondToll.coal.Sounding
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	if !c.f.inCoal(c.f.anchor()) {
		pierChoice(c, coalTram, ":out")
	}
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail(fmt.Sprintf("underlevel %s at %d XP", q.ID, c.f.Progress.XP))
		}
		p.bunk("sow_camp")
		if c.f.Marks["accepted:"+q.ID] == 0 {
			c.acceptQuest(q.ID)
		}
		for n := range j.Steps {
			if n < c.f.progress(q) {
				continue
			}
			if q.ID == coilQuest && n == 2 && c.f.Marks[relayProgress] == relayCall {
				pilotCoilRelay(p, q, "voyage")
			}
			s := c.f.sowStep(j, n)
			coalGuide(p, q, s.Site, true)
			if i == 2 && n == 0 && c.roles != nil && c.roles.matched != nil && os.Getenv("KITHLANDS_LOOM") == "hire" {
				pilotLoomShelter(c, s.Site)
			}
			if i == 2 && n == 1 {
				pilotPressure(p, dir, q, s.Site, boss)
				continue
			}
			if i == 3 && n == 3 && c.f.Marks[pigletWire] == pigletTrapped {
				pilotWindfall(p, s, os.Getenv("KITHLANDS_WINDFALL") == "fight")
				trialCheckpoint(p, dir)
				s = c.f.sowStep(j, n)
				coalGuide(p, q, s.Site, true)
			}
			if i == 3 && n == 2 && boss {
				pilotSowFight(p)
				continue
			}
			if q.ID == coilQuest && n == 3 && c.f.Marks[coilTrail] > 0 && c.f.Marks[coilClue] == 0 {
				pierChoice(c, s.Site, fmt.Sprintf(":3:%d", s.Correct))
				if c.f.progress(q) != 3 || c.f.Marks[coilClue] != 1 {
					c.fail("missing track evidence")
				}
				trialCheckpoint(p, dir)
				s = c.f.sowStep(j, n)
				coalGuide(p, q, s.Site, true)
			}
			k := s.Correct
			if leaf > 0 {
				k = pilotLeafChoice(p, i, n, s, k, leaf)
			}
			if q.ID == coilQuest && n == 2 && !boss {
				k = 1
			}
			if i == 3 && n == 0 && (boss || !p.continuous) {
				k = 1
			}
			if i == 2 && n == 3 && p.wantAwning() {
				pilotAwning(p, q, s.Site)
			} else {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, k))
			}
			if i == 2 && n == 0 && c.v.EmberCloth != nil {
				saveFerra(c, "loom-vent")
			}
			if i == 3 && n == 0 && !boss && !p.continuous {
				pierChoice(c, j.Reverse[0].Site, ":1:0")
				trialCheckpoint(p, dir)
				if c.f.foe(sowBoss) == nil {
					c.fail("sow withdrawn after reload")
				}
				pierChoice(c, s.Site, ":2:0")
				trialCheckpoint(p, dir)
				if c.f.foe(sowBoss) != nil {
					c.fail("sow remains")
				}
				p.bunk("sow_camp")
			}
			if c.f.progress(q) != n+1 {
				c.fail("station " + s.Site)
			}
			if c.wipes != wipes {
				if !c.walkBackFromGrave {
					c.fail("station " + s.Site)
				}
				c.t.Errorf("station %s required recovery after defeat", s.Site)
				wipes = c.wipes
			}
			if n == 1 {
				trialCheckpoint(p, dir)
			}
		}
		coalGuide(p, q, q.NPC, true)
		c.visit(q.NPC)
		if q.ID == "coal_draft" {
			p.turnInFitting(q, 1)
			c.fitBandWeapon(q)
		} else {
			c.claim(q.ID)
		}
		trialCheckpoint(p, dir)
		c.t.Logf("Listening %s reached %d XP", q.ID, c.f.Progress.XP)
		pilotLoom(p, q.ID)
	}
	k := 1
	if boss {
		k = 2
	}
	if !c.f.done(sowFinish) || c.f.Marks[sowRoute] != k {
		c.fail("side lost")
	}
	id := d.Stock[k-1]
	stock := c.f.count(id)
	pierChoice(c, sowDoor, ":collect")
	if !p.continuous {
		c.turn("reply:toll:" + sowDoor + ":collect")
	}
	trialCheckpoint(p, dir)
	pierChoice(c, sowDoor, ":leave")
	if c.f.count(id) != stock+1 || c.f.Marks[sowShift] <= int(c.f.Elapsed) {
		c.fail("missing cellar quota")
	}
	c.t.Logf("Listening boss %t %.1fs XP %d to %d kills %d min HP %d%% downs %d", boss, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}
func TestSounding(t *testing.T) {
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.awardXP(8456 - f.Progress.XP)
			f.rest(&f.Progress)
			f.warpInFormation(f.place("salt_clerk").point)
			for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_water", "coal_lift"} {
				f.questItem("done:"+id, 1)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sounding.json")}
			if f.place("coal_beryl").ID != "" || f.foe(sowBoss) != nil {
				c.fail("live quest leak")
			}
			trialCheckpoint(p, dir)
			pilotSounding(p, dir, i == 1)
		})
	}
}
func pilotSowFight(p *pilgrimage) {
	c := p.campaign
	d := c.f.secondToll.coal.Sounding
	e := c.f.foe(sowBoss)
	if e == nil {
		c.fail("no sow")
	}
	c.input(fieldCommand{Formation: "spread"})
	start, stock, wipes := c.f.Elapsed, c.f.count(d.Bonus), c.wipes
	pickup := c.collectNearby
	c.collectNearby = false
	c.input(fieldCommand{Go: true, point: c.f.place(sowPost).point})
	for k := 0; k < 60 && c.f.anchor().dist(c.f.place(sowPost).point) > 1.35 && !c.v.Combat; k++ {
		c.turn("")
	}
	c.turn("engage:" + sowBoss)
	for k := 0; k < 750 && c.f.Marks[sowActive] != 0 && c.wipes == wipes; k++ {
		if k > 20 && !c.v.Combat && len(c.f.path) == 0 {
			c.fail("lost Ember Sow")
		}
		c.fight()
	}
	c.t.Logf("Sow fight %d staggers %.1fs HP %v min %d%% downs %d", c.f.Marks[sowCrack], c.f.Elapsed-start, c.f.Progress.HP, c.low, c.downs)
	if c.f.Marks[sowActive] != 0 || e.LootID == "" || stock != c.f.count(d.Bonus) {
		c.fail("Ember Sow survived or automatic loot")
	}
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(d.Bonus) < stock+2 {
		c.fail("missing amber")
	}
	c.collectNearby = pickup
}

func TestSoundingBurst(t *testing.T) {
	checkBracedBurst(t, trialBandDir(t), "sow_vent", 18)
}

func checkBracedBurst(t *testing.T, dir, id string, level int) {
	t.Helper()
	for _, response := range []string{"interrupt", "dodge", "late"} {
		t.Run(response, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe(id)
			if e == nil {
				t.Fatal("missing patrol", id)
			}
			f.warp(e.add(point{Z: -4}))
			f.advanceFoe(i, .1)
			trap := f.currentPatrol(i).Trap
			if trap == nil || e.Cast != trap.Opener.Name {
				t.Fatal("missing opening warning", id)
			}
			if response != "late" {
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response != "late" {
				if e.BraceSpent || liveBlast(e) {
					t.Fatal("guard triggered an early burst")
				}
				e.HP = e.MaxHP / 2
				f.advanceFoe(i, .1)
			}
			if !e.BraceSpent || e.Cast != trap.FollowUp.Name || e.Remaining < 2 || trap.braced(e) != (response != "late") {
				t.Fatal("wrong burst timing", e.fieldCast, e.HP)
			}
			frame := f.frame(false).Enemies[i]
			if frame.SpillOrigin != trap.Opener.Radius || frame.Radius <= frame.SpillOrigin || frame.CastWarning == "" {
				t.Fatal("missing outer ring warning", frame.CastWarning, frame.SpillOrigin, frame.Radius)
			}
			hp := f.Progress.HP[tank]
			if response == "interrupt" {
				covered := f.strikeAmount(e, tank, 100, "attack", false)
				f.resolveCast("interrupt", e)
				if liveBlast(e) || covered >= f.strikeAmount(e, tank, 100, "attack", false) {
					t.Fatal("interrupt did not break the shell")
				}
			} else {
				f.Members[tank] = point{e.AOEX, e.AOEZ - e.Radius - 1}
				f.advanceFoe(i, e.Remaining+.01)
			}
			e.HP = e.MaxHP / 2
			f.advanceFoe(i, .1)
			if f.Progress.HP[tank] != hp || e.Cast == trap.FollowUp.Name || trap.braced(e) {
				t.Fatal("repeat burst or damage after counter")
			}
		})
	}
}

func TestSoundingPost(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(trialBandDir(t), filepath.Join(t.TempDir(), "post.json"))
	if err != nil {
		t.Fatal(err)
	}
	d := f.secondToll.coal.Sounding
	f.questItem(sowActive, 1)
	f.revivePatrol(sowBoss)
	e := f.foe(sowBoss)
	if e == nil {
		t.Fatal("sow dormant")
	}
	post := f.place(sowPost).point
	before := e.HP
	f.sowImpact(e, d.Phases[0].Name, post, 1)
	f.sowImpact(e, d.Phases[0].Name, f.place(sowDoor).point, 0)
	f.sowImpact(e, d.Phases[1].Name, post, 0)
	f.sowImpact(e, f.rules.Resonance.Name, post, 0)
	if e.HP != before || e.Stun != 0 {
		t.Fatal("false strike")
	}
	f.sowImpact(e, d.Phases[0].Name, post, 0)
	if e.HP != before-e.MaxHP*d.Fracture/100 || e.Stun != d.Stun || f.Marks[sowCrack] != 1 {
		t.Fatal("strike failed")
	}
}

func TestSoundingTuskWarnings(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	c := &campaign{t: t, f: f}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "post.json")}
	trialCheckpoint(p, dir)
	f = c.f
	d := &f.secondToll.coal.Sounding
	f.questItem(sowActive, 1)
	f.revivePatrol(sowBoss)
	i, e := f.liveFoe(sowBoss)
	if e == nil {
		t.Fatal("missing sow")
	}
	post := f.place(sowPost).point
	f.warpInFormation(post)
	f.Members[tank], f.Members[striker], f.Members[healer] = post, post.add(point{X: -4}), post.add(point{X: -7})
	f.Target, e.Chasing = e.ID, true
	for k, phase := range d.Phases {
		f.markCast(e, phase.Name, phase.Windup, phase.Radius, post)
		cue := f.frame(false).Enemies[i]
		want := phase.Levy.Warning
		if k == 2 {
			want = fmt.Sprintf(d.Broken, f.impactName(healer))
			if cue.ReboundTarget != f.impactName(healer) {
				t.Fatal("missing farthest ally", cue.ReboundTarget)
			}
		}
		if !cue.PriorityWarning || cue.CastWarning != want {
			t.Fatal("lost sow cue", phase.Name, cue.CastWarning)
		}
	}
	f.advanceFoe(i, e.Remaining+.01)
	if !e.Aftershock || e.Cast != f.rules.Resonance.Name || e.AOEX != f.Members[healer].X || f.frame(false).Enemies[i].PriorityWarning {
		t.Fatal("one unguarded hit should mark the farthest ally", e.Cast, e.AOEX)
	}
}

func TestCoilRetreat(t *testing.T) {
	dir := trialBandDir(t)
	g := testGame(t)
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	i, e := f.liveFoe(sowWire)
	if e == nil {
		t.Fatal("missing coil robber")
	}
	p := f.currentPatrol(i)
	s := f.secondToll.coal.Sounding.Sling
	at := e.add(point{Z: -2})
	f.warp(at)
	f.advanceFoe(i, .1)
	if e.Cast != p.Opener.Name {
		t.Fatal("missing copper snare")
	}
	f.resolveCast("interrupt", e)
	e.Stun = 0
	path := filepath.Join(t.TempDir(), "coil.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	for _, response := range []string{"slow", "bind", "taunt", "daze", "dodge", "hit", "retreat", "handoff"} {
		t.Run(response, func(t *testing.T) {
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			e := &f.Foes[i]
			if response != "slow" {
				e.HP = e.MaxHP / 2
			}
			if response == "bind" {
				e.Bind = 1
			}
			if response == "taunt" {
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, .1)
			switch response {
			case "slow", "bind", "taunt":
				if liveBlast(e) {
					t.Fatal("unexpected retreat", e.Cast)
				}
				return
			}
			start := e.point
			if e.Cast != s.Name || f.frame(false).Enemies[i].CastWarning == "" {
				t.Fatal("missing shot", e.Cast)
			}
			f.advanceFoe(i, .2)
			if e.dist(at) <= start.dist(at) || !f.mesh.clear(start, e.point) {
				t.Fatal("no retreat", start, e.point)
			}
			if response == "daze" {
				f.resolveCast("interrupt", e)
				f.advanceFoe(i, .1)
				if liveBlast(e) {
					t.Fatal("shot repeated")
				}
				return
			}
			if response == "retreat" {
				f.warp(at.add(point{Z: -pursuitRange}))
				f.advanceFoe(i, .1)
				if e.Hits != 0 || e.Chasing || liveBlast(e) || e.HP != e.MaxHP {
					t.Fatal("failed reset")
				}
				return
			}
			if response == "handoff" {
				f.warp(e.add(point{Z: -pursuitRange + .05}))
				here := e.point
				f.advanceFoe(i, .1)
				f.advanceFoe(i, .1)
				if !e.Chasing || e.point != here {
					t.Fatal("retreat exceeded pursuit range")
				}
				return
			}
			if response == "dodge" {
				f.warp(at.add(point{Z: -s.Radius - .2}))
			}
			before := f.Progress.HP[0]
			for liveBlast(e) {
				f.advanceFoe(i, combatStep)
			}
			if response == "dodge" && (before != f.Progress.HP[0] || e.Stun <= 0) || response == "hit" && before <= f.Progress.HP[0] {
				t.Fatal("wrong shot outcome", before, f.Progress.HP[0], e.Stun)
			}
			if f.currentPatrol(i).Opener.Name != p.Opener.Name {
				t.Fatal("stale shot")
			}
		})
	}
}

func TestNestWhistle(t *testing.T) {
	dir := trialBandDir(t)
	for route := range 3 {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[16] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.coal.Sounding
			j := &d.Jobs[1]
			q := j.Quest
			f.questItem("done:"+d.Jobs[0].Quest.After, 1)
			f.questItem("done:"+q.After, 1)
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("quest locked")
			}
			f.questItem(q.Event, 2)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "coil.json"), trialDir: dir}
			choose := func(site, verb string) {
				t.Helper()
				c.f.warp(c.f.place(site).point)
				c.tick("use:" + site)
				if c.v.Council == nil {
					c.fail("missing " + site)
				}
				c.tick("reply:toll:" + site + ":" + verb)
			}
			box := j.Steps[3].Site
			if route == 0 {
				f.questItem(q.Event, 1)
				trialCheckpoint(p, dir)
				coalGuide(p, q, box, true)
				choose(box, "3:0")
				if c.f.progress(q) != q.Goal || c.f.Marks[coilClue] != 0 {
					t.Fatal("legacy progress changed")
				}
				c.f.questItem("done:"+q.ID, 1)
				if c.f.pierCard(c.f.place(box)) != nil {
					t.Fatal("legacy reward changed")
				}
				return
			}
			choose(j.Steps[2].Site, fmt.Sprintf("2:%d", route-1))
			trialCheckpoint(p, dir)
			trail := d.Whistle.Trails[route-1]
			if c.f.Marks[coilTrail] != route || c.f.pierCard(c.f.place(box)) != nil {
				t.Fatal("bypassed trail")
			}
			for _, s := range []riverStep{trail, d.Whistle.Settings[route-1]} {
				coalGuide(p, q, s.Site, true)
				choose(s.Site, fmt.Sprintf("3:%d", 1-s.Correct))
				if c.f.progress(q) != 3 || c.f.pierCard(c.f.place(s.Site)).Question != s.Retry {
					t.Fatal("failed to explain mismatch", s.Site)
				}
				choose(s.Site, fmt.Sprintf("3:%d", s.Correct))
				trialCheckpoint(p, dir)
			}
			if c.f.progress(q) != q.Goal || c.f.pierCard(c.f.place(box)) != nil {
				t.Fatal("premature delivery")
			}
			c.f.warp(c.f.place(q.NPC).point)
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			item := d.Stock[route-1]
			n := c.f.count(item)
			choose(box, "collect")
			expiry := c.f.Marks[sowShift]
			if c.f.count(item) != n+1 || expiry <= int(c.f.Elapsed) {
				t.Fatal("no whistle delivery")
			}
			trialCheckpoint(p, dir)
			choose(box, "collect")
			if c.f.count(item) != n+1 || c.f.Marks[sowShift] != expiry {
				t.Fatal("second delivery after reload")
			}
			c.f.questItem("done:"+sowFinish, 1)
			c.f.Marks[sowRoute] = 3 - route
			if c.f.pierCard(c.f.place(box)) != nil {
				t.Fatal("nest box stayed open")
			}
			other := d.Stock[2-route]
			before := c.f.count(other)
			choose(sowDoor, "collect")
			if c.f.count(other) != before || c.f.Marks[sowShift] != expiry {
				t.Fatal("separate timer at door")
			}
			c.f.Elapsed = float64(expiry)
			choose(sowDoor, "whistle")
			choose(sowDoor, "collect")
			if c.f.count(item) != n+2 || c.f.count(other) != before {
				t.Fatal("shared delivery not enforced")
			}
			c.f.Elapsed = float64(c.f.Marks[sowShift])
			c.f.Marks[sowRoute] = route
			if len(c.f.pierCard(c.f.place(sowDoor)).Replies) != 2 {
				t.Fatal("duplicate route on board")
			}
		})
	}
}

func TestOrchardTurns(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(8456 - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place("salt_clerk").point)
	for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_water", "coal_lift"} {
		f.questItem("done:"+id, 1)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sounding.json")}
	trialCheckpoint(p, trialBandDir(t))
	f = p.f
	f.Pinned = "coal_pitch"
	site := f.place("coal_beryl")
	for _, start := range []point{{94, 1112}, {73, 1125}, {47, 1124}, {54, 1133}} {
		f.warpInFormation(start)
		for i := 0; i < 500 && !f.near(site); i++ {
			goal := site.point
			if turn := f.frame(false).GuideTurn; turn != nil {
				goal = turn.point
			}
			at := f.anchor()
			if !f.mesh.clear(at, goal) || at.dist(goal) < .01 {
				t.Error("blocked", at, goal)
				break
			}
			f.direction = goal.sub(at).mul(1 / at.dist(goal))
			f.walkLeader(.1)
			if at == f.anchor() {
				t.Error("stuck", at)
				break
			}
		}
		if !f.near(site) {
			t.Error("miss", f.anchor())
		}
	}
}
