package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pilotSaltDive(p *pilgrimage, branch, ruling int) {
	pilotSaltHearing(p, branch, ruling, nil)
}

func pilotSaltHearing(p *pilgrimage, branch, ruling int, seal func(*pilgrimage, diveStep) int) {
	c := p.campaign
	d := c.f.secondToll.dive
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	fills := 0
	for _, j := range d.Jobs {
		q := j.Quest
		if q.ID == diveFinal && os.Getenv("KITHLANDS_HOUSE") == "1" && c.f.done("salt_type") && !c.f.done("salt_berth") {
			pilotHouse(p)
		}
		if q.ID == diveFinal && c.v.Level < q.Level && !c.f.done(cradleQuest) {
			pilotCradle(p, branch-1)
		}
		if c.v.Level < q.Level {
			c.fail(fmt.Sprintf("dive %s needs L%d at XP %d", q.ID, q.Level, c.f.Progress.XP))
		}
		if q.ID != d.Jobs[0].Quest.ID {
			p.visit("salt_camp")
		}
		c.acceptQuest(q.ID)
		if q.ID == "salt_type" {
			if os.Getenv("KITHLANDS_LARDER") == "1" {
				pilotCourtLarder(p)
			} else if p.continuous && c.provisioned && len(c.v.Party) == 1 {
				b := d.Larder.Bundles[0]
				if start := c.f.count(b.Item); start < b.Count {
					gold := c.f.Gold
					pierChoice(c, courtLarder, ":"+b.action(gold))
					if c.f.Gold != gold-b.Price || c.f.count(b.Item) != start+b.Count {
						c.fail("failed to provision for Lanternhook")
					}
					c.t.Logf("Larder %s %d → %d for %d gold", b.Item, start, c.f.count(b.Item), b.Price)
				}
			}
		}
		for trial := 0; c.f.progress(q) < q.Goal; trial++ {
			if trial > 10 {
				c.fail("lost dive trail " + q.ID)
			}
			n := c.f.progress(q)
			s := c.f.diveStep(j, n)
			if s.Enemy != "" && c.v.Party[0].HP*4 < c.v.Party[0].MaxHP*3 {
				p.visit("salt_camp")
			}
			if s.Cost > c.f.Marks[diveAir] {
				stop, _ := c.f.diveDestination(s)
				p.saltDirection(q.ID, stop, true, false)
				pierChoice(c, stop, ":air")
				if c.f.Marks[diveAir] != c.f.diveCapacity() {
					c.fail("bad flask fill")
				}
				fills++
			}
			p.saltDirection(q.ID, s.Site, true, false)
			before := c.f.Marks[diveAir]
			choice := s.Correct
			if s.Branch {
				choice = branch - 1
			}
			if q.ID == diveFinal && n == 2 && s.Site == diveDesk && seal != nil {
				choice = seal(p, s)
			}
			if s.Verdict {
				choice = ruling - 1
			}
			if s.Enemy != "" {
				c.visit(s.Site)
				if e := c.f.foe(s.Enemy); e != nil && e.HP > 0 && c.f.Marks["cleared:"+s.Enemy] == 0 {
					c.turn("reply:toll:" + s.Site + ":leave")
					c.turn("engage:" + s.Enemy)
					for k := 0; k < 180 && e.HP > 0 && c.wipes == wipes; k++ {
						c.fight()
					}
				}
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, choice))
			if c.wipes != wipes || s.Cost > 0 && before-c.f.Marks[diveAir] != s.Cost {
				c.fail("lost breath " + s.Site)
			}
			if s.Verdict {
				p.checkpoint("Before sealing")
				if c.f.Marks[diveRuling] != 0 {
					c.fail("premature verdict")
				}
			}
		}
		p.saltDirection(q.ID, q.NPC, true, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		p.checkpoint(q.Name)
	}
	if c.f.Marks[diveRuling] != ruling || c.f.Marks[diveBranch] != branch || (c.f.Marks[diveBoth] != 0) != (branch != ruling) {
		c.fail("wrong case or missing proof")
	}
	c.t.Logf("Salt dive branch %d ruling %d %.1fs XP %d to %d refills %d kills %d downs %d min %d%%", branch, ruling, c.f.Elapsed-start, xp, c.f.Progress.XP, fills, c.kills-kills, c.downs, c.low)
	if ruling == 2 {
		pierChoice(c, diveDesk, ":raise")
		if !c.f.near(c.f.place(diveBell)) {
			c.fail("no lift to bell")
		}
		pierChoice(c, diveBell, ":lower")
		if !c.f.near(c.f.place(diveDesk)) {
			c.fail("no return to desk")
		}
	}
}

func TestSaltDive(t *testing.T) {
	for _, r := range []struct {
		branch, ruling int
		team           bool
	}{{1, 1, false}, {2, 2, true}, {1, 2, true}, {2, 1, false}} {
		t.Run(fmt.Sprintf("%d-%d", r.branch, r.ruling), func(t *testing.T) {
			makeField := fresh
			if r.team {
				makeField = marchingTrio
			}
			f := makeField(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[11] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("salt_clerk").point)
			f.questItem("done:"+saltBell, 1)
			f.questItem(saltWeight, r.branch)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "cage.json")}
			pilotSaltDive(p, r.branch, r.ruling)
		})
	}
}

func TestSaltDiveAir(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	f.rest(&f.Progress)
	j := f.secondToll.dive.Jobs[0]
	q := j.Quest
	f.warp(f.place(q.NPC).point)
	if f.questAction("quest:accept:" + q.ID) {
		t.Fatal("dive before bell test")
	}
	f.questItem("done:"+saltBell, 1)
	f.questItem(saltWeight, 1)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("inactive bell")
	}
	at := func(id string, choice int) {
		t.Helper()
		f.warp(f.place(id).point)
		use(t, f, id)
		card := f.tollCard()
		if card == nil || choice >= len(card.Replies) {
			t.Fatal("missing reply", id)
		}
		f.reply("reply:" + card.Replies[choice].ID)
	}
	at(diveBell, 0)
	at(j.Steps[1].Site, 0)
	if f.progress(q) != 1 || f.Marks[diveAir] != 1 {
		t.Fatal("failed pull did not consume air")
	}
	f = reloadOrders(t, f)
	at(j.Steps[1].Site, 0)
	if f.progress(q) != 1 || f.Marks[diveAir] != 1 {
		t.Fatal("advanced without air")
	}
	stop, _ := f.diveDestination(j.Steps[1])
	at(stop, 0)
	at(j.Steps[1].Site, 1)
	at(j.Steps[2].Site, 0)
	if f.progress(q) != q.Goal || f.Marks[diveAir] != 0 {
		t.Fatal("iron rig failed to save a breath")
	}
}

func TestSaltDivePublicWork(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := f.secondToll.dive
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.rest(&f.Progress)
	f.questItem("done:"+diveFinal, 1)
	f.questItem(diveRuling, 1)
	b := d.Bounty
	f.warp(f.place(diveDesk).point)
	use(t, f, diveDesk)
	action := "reply:toll:" + diveDesk + ":redeem"
	before := f.count(b.Item)
	f.reply(action)
	if f.count(b.Item) != before || f.diveCard(f.place(diveBell), &councilCard{}, func(string, string) {}) != nil {
		t.Fatal("unearned payment or amnesty lift")
	}
	for _, id := range []string{"dive_bailiff", "dive_watch", "dive_spill"} {
		e := f.foe(id)
		if e == nil {
			t.Fatal("missing bill carrier", id)
		}
		f.warp(e.point)
		f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
	}
	f = reloadOrders(t, f)
	if f.Marks[diveBills] != b.Needed {
		t.Fatal("bill recovery lost")
	}
	f.warp(f.place(diveDesk).point)
	use(t, f, diveDesk)
	f.reply(action)
	f.reply(action)
	if f.count(b.Item) != before+b.Count || f.Marks[diveBills] != 0 {
		t.Fatal("lost or duplicated bill payment")
	}
}

func TestSaltDiveReconsider(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.dive
	q := d.Jobs[4].Quest
	f.questItem("done:"+saltBell, 1)
	for _, j := range d.Jobs[:4] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem(diveBranch, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.warp(f.place(diveDesk).point)
	choose := func(index int) {
		t.Helper()
		use(t, f, diveDesk)
		card := f.tollCard()
		if card == nil || index >= len(card.Replies) {
			t.Fatal("missing court choice")
		}
		f.reply("reply:" + card.Replies[index].ID)
	}
	choose(0)
	choose(1)
	if f.Marks[diveRuling] != 0 || f.progress(q) != 1 {
		t.Fatal("could not withdraw the unsigned case")
	}
	choose(1)
	f = reloadOrders(t, f)
	_, _, s := f.currentDive()
	if !f.diveAlternative() || s.Site != d.Jobs[2].Testimony[0].Site || f.tollCard() != nil || f.Marks[diveRuling] != 0 {
		t.Fatal("missing witness requirement")
	}
}

func TestSealCutterApproach(t *testing.T) {
	for _, action := range []string{"approach", "sidestep", "interrupt"} {
		t.Run(action, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[10] - f.Progress.XP)
			f.rest(&f.Progress)
			e := f.foe("dive_bailiff")
			f.orderFormation("spread")
			f.warpInFormation(e.add(point{X: -7}))
			pulse(f, fieldCommand{Action: "engage:" + e.ID})
			waitFor(t, f, func() bool { return liveBlast(e) })
			at := point{e.AOEX, e.AOEZ}
			hp := f.Progress.HP[tank]
			for range 5 {
				pulse(f, fieldCommand{})
			}
			switch action {
			case "sidestep":
				exit := f.frame(false).Party[tank].DodgeExit
				if exit == nil {
					t.Fatal("no safe exit")
				}
				pulse(f, fieldCommand{Go: true, point: *exit})
			case "interrupt":
				pulse(f, fieldCommand{Action: "interrupt"})
				if liveBlast(e) || e.Stun <= 0 {
					t.Fatal("throw not interrupted")
				}
			}
			for liveBlast(e) {
				if (point{e.AOEX, e.AOEZ}) != at {
					t.Fatal("throw followed the player")
				}
				pulse(f, fieldCommand{})
			}
			if hit := f.Progress.HP[tank] < hp; hit != (action == "approach") {
				t.Fatalf("HP %d to %d at %.2fm from mark", hp, f.Progress.HP[tank], at.dist(f.anchor()))
			}
		})
	}
}

func TestEarnedDeputyStamp(t *testing.T) {
	source := os.Getenv("KITHLANDS_DEPUTY_STAMP")
	if source == "" {
		t.Skip("set KITHLANDS_DEPUTY_STAMP to a trio save with a stamp on the striker")
	}
	g, dir := trialGame20(t), trialBandDir(t)
	for _, action := range []string{"wait", "interrupt"} {
		t.Run(action, func(t *testing.T) {
			f, err := g.newField(dir, restSaveCopy(t, source))
			if err != nil {
				t.Fatal(err)
			}
			f.step(fieldCommand{Init: true}, time.Unix(1, 0))
			i, e := f.liveFoe("dive_notary")
			if e == nil || e.Cast != f.currentPatrol(i).Trap.FollowUp.Name || e.Marked&(1<<striker) == 0 {
				t.Fatal("expected a stamp on the striker")
			}
			start, hp := f.Elapsed, f.Progress.HP
			if action == "interrupt" {
				pulse(f, fieldCommand{Action: action})
				if liveBlast(e) || e.Stun <= 0 {
					t.Fatal("stamp was not interrupted", f.Progress.Message)
				}
			}
			for n := 0; n < 30 && liveBlast(e); n++ {
				pulse(f, fieldCommand{})
			}
			t.Logf("Stamp %s %.1fs %v to %v deputy HP %d", action, f.Elapsed-start, hp, f.Progress.HP, e.HP)
			if liveBlast(e) || (f.Progress.HP[striker] < hp[striker]) != (action == "wait") {
				t.Fatal("unexpected outcome")
			}
		})
	}
}

func TestDeputyBackLine(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.XP = f.rules.Levels[11]
	f.rest(&f.Progress)
	i, e := f.liveFoe("dive_notary")
	if e == nil {
		t.Fatal("missing deputy")
	}
	trap := f.currentPatrol(i).Trap
	f.warp(e.add(point{X: -2}))
	f.Target = e.ID
	f.advanceFoe(i, .05)
	f.stopCast(e)
	e.Stun = 0
	e.HP = e.MaxHP / 2
	f.Members[striker] = e.add(point{X: -6})
	f.Members[healer] = e.add(point{X: -8})
	e.Threat[tank], e.Threat[striker], e.Threat[healer] = 90, 15, 0
	at := f.Members[striker]
	if f.counterCenter(e, trap, f.anchor()) != at {
		t.Fatal("the deputy ignored the farthest attacker", f.Progress.Size, f.Progress.HP, trap.RearReach, f.mesh.clear(e.point, at))
	}
	e.Threat[healer] = 5
	if f.counterCenter(e, trap, f.anchor()) != f.Members[healer] {
		t.Fatal("a healer with threat should draw the stamp")
	}
	f.Members[healer] = e.add(point{X: -trap.RearReach - 1})
	f.advanceFoe(i, .05)
	if e.Cast != trap.FollowUp.Name || (point{e.AOEX, e.AOEZ}) != at {
		t.Fatal("wrong counter", e.fieldCast, e.AOEX, e.AOEZ, at)
	}
	f = reloadOrders(t, f)
	e = &f.Foes[i]
	f.Members[striker] = f.Members[tank]
	before := f.Progress.HP
	f.advanceFoe(i, e.Remaining+.01)
	if f.Progress.HP != before || !e.BraceSpent {
		t.Fatal("stamp followed its target across reload", before, f.Progress.HP)
	}
}

func TestSaltDeputyCounter(t *testing.T) {
	for _, path := range []string{"interrupt", "dodge", "hit"} {
		t.Run(path, func(t *testing.T) {
			f, i := patrolWindup(t, "dive_notary")
			f.Progress.XP = f.rules.Levels[11]
			f.rest(&f.Progress)
			trap := f.currentPatrol(i).Trap
			e := &f.Foes[i]
			if path == "interrupt" {
				f.stopCast(e)
			} else {
				if path == "dodge" {
					f.Members[0] = point{e.AOEX - 4, e.AOEZ}
				}
				f.advanceFoe(i, e.Remaining+.01)
			}
			if path != "hit" {
				if e.BraceSpent || liveBlast(e) {
					t.Fatal("counter fired before threshold", e.fieldCast)
				}
				e.HP = e.MaxHP / 2
				f.advanceFoe(i, .05)
			}
			if !e.BraceSpent || e.Cast != trap.FollowUp.Name || e.Remaining < 2 {
				t.Fatal("expected one telegraphed counter", e.fieldCast, e.HP)
			}
			warning := f.frame(false).Enemies[i].CastWarning
			wantBrace := path != "hit"
			if trap.braced(e) != wantBrace || strings.Contains(warning, "Braced") != wantBrace {
				t.Fatal("brace and warning disagree", warning, e.HP)
			}
			if path == "hit" {
				e.BraceSpent = false
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if !e.BraceSpent || e.Cast != trap.FollowUp.Name {
				t.Fatal("lost counter on reload")
			}
			e.HP = e.MaxHP / 2
			if path == "dodge" {
				hp := f.Progress.HP[0]
				f.Members[0] = point{e.AOEX - 4, e.AOEZ}
				f.advanceFoe(i, e.Remaining+.01)
				if f.Progress.HP[0] != hp {
					t.Fatal("hit outside stamp")
				}
			} else {
				f.stopCast(e)
			}
			f.advanceFoe(i, .05)
			if e.Cast == trap.FollowUp.Name || trap.braced(e) {
				t.Fatal("counter repeated or brace persisted")
			}
			if path == "interrupt" {
				f.Members[0] = f.place("salt_camp").point
				f.advanceFoe(i, .05)
				if e.Chasing || !e.Returning || e.BraceSpent || e.HP != e.MaxHP {
					t.Fatal("leash retained the counter")
				}
				return
			}
			f.hitFrom(e, 0, e.MaxHP*3, "attack", "")
			if e.HP != 0 || e.Chasing || liveBlast(e) {
				t.Fatal("defeat left an active counter")
			}
			f.advanceFoe(i, e.Respawn+.1)
			if e.BraceSpent || e.HP != e.MaxHP {
				t.Fatal("respawn did not restore the counter")
			}
		})
	}
}

func TestInkCloudSpread(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Levels[10] - f.Progress.XP)
	f.rest(&f.Progress)
	i, e := f.liveFoe("dive_spill")
	if e == nil {
		t.Fatal("missing living ink")
	}
	f.warp(e.add(point{Z: -3}))
	f.Target = e.ID
	f.advanceFoe(i, combatStep)
	opening := f.currentPatrol(i).Opener
	if !liveBlast(e) || e.Cast != opening.Name || opening.CrowdDrain <= 0 {
		t.Fatal("missing ink opener")
	}
	mark := point{e.AOEX, e.AOEZ}
	f.Members = [3]point{mark, mark, mark}
	f.Mana = [3]float64{100, 100, 10}
	for _, mode := range []string{"order", "repeat", "hold", "cancel", "late order"} {
		t.Run(mode, func(t *testing.T) {
			b := reloadOrders(t, f)
			if mode == "repeat" {
				b.Formation = "spread"
			}
			if mode == "hold" {
				b.command(fieldOrder{Hero: b.Lineup[striker], Mode: "hold"})
			}
			if mode == "late order" {
				b.Foes[i].Remaining = combatStep
			}
			pulse(b, fieldCommand{Formation: "spread"})
			if mode == "cancel" {
				pulse(b, fieldCommand{Formation: "wedge"})
			}
			if mode == "order" {
				b = reloadOrders(t, b)
			}
			a := &b.Foes[i]
			for liveBlast(a) {
				b.move(combatStep)
				b.tickCooldowns(combatStep)
				b.advanceFoe(i, combatStep)
			}
			want := 1
			switch mode {
			case "cancel", "late order":
				want = 3
			case "hold":
				want = 2
			}
			if count := b.impactCount(mark, e.Radius); count != want || b.anchor() != mark || b.Cooldowns["spread"] > 1e-6 {
				t.Fatal(mode, count, want, b.Members, b.Cooldowns["spread"])
			}
		})
	}
	outside := mark.add(point{X: e.Radius + 1})
	for _, mode := range []string{"stack", "spread", "guard", "interrupt", "late"} {
		t.Run(mode, func(t *testing.T) {
			b := reloadOrders(t, f)
			a := &b.Foes[i]
			warning := func() string { return b.frame(false).Enemies[i].CastWarning }
			if !strings.Contains(warning(), "Spread or interrupt") || !strings.Contains(warning(), fmt.Sprintf("−%d mana", opening.CrowdDrain)) {
				t.Fatal("missing spread warning", warning())
			}
			want := b.Mana
			switch mode {
			case "spread", "late":
				b.Members[striker], b.Members[healer] = outside, outside
				if warning() != opening.Warning {
					t.Fatal("stale overlap", warning())
				}
				if mode == "late" {
					b.Members[striker] = mark
				}
			case "guard":
				b.Shield = a.Remaining + 1
			case "interrupt":
				b.stopCast(a)
			}
			if mode != "interrupt" && mode != "spread" {
				for j := range b.Progress.Size {
					if b.Members[j] == mark && !b.guarded(j) {
						want[j] = max(0, want[j]-float64(opening.CrowdDrain))
					}
				}
			}
			b.advanceFoe(i, a.Remaining+combatStep)
			if b.Mana != want {
				t.Fatalf("%s applied %v want %v", mode, b.Mana, want)
			}
		})
	}
}

func earnedInkCast(t *testing.T) (*fieldSession, *foeState) {
	t.Helper()
	path := os.Getenv("KITHLANDS_INK_CAST")
	if path == "" {
		t.Skip("set KITHLANDS_INK_CAST to an earned trio save mid-warning with passive companions")
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, restSaveCopy(t, path))
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	e := f.foe("dive_spill")
	if e == nil || !liveBlast(e) || f.Progress.Size != 3 {
		t.Fatal("expected a live Ink cloud on a trio")
	}
	return f, e
}

func TestEarnedInkSteering(t *testing.T) {
	f, e := earnedInkCast(t)
	const interval = 64 * time.Millisecond
	inputs := 0
	for ; inputs < 210 && e.HP > 0; inputs++ {
		lead := inputs % 3
		cmd := fieldCommand{Target: [3]string{"next", "clear", e.ID}[lead], DX: [4]float64{1, 1, -1, -1}[inputs%4]}
		if lead != tank {
			cmd.Leader = &lead
		}
		if inputs == 0 {
			cmd.Action = "interrupt"
		}
		before := f.Members
		f.step(cmd, f.last.Add(interval))
		if f.Facing.X*cmd.DX < .995 || f.anchor().dist(before[f.Leader]) < .125 {
			t.Fatal("lost steering", inputs, f.Leader, f.Facing)
		}
	}
	if e.HP > 0 || f.inBattle() || f.Cooldowns["spark"] <= 0 {
		t.Fatal("expected a paid channel in the final pull", e.HP, f.Cooldowns)
	}
	lead := striker
	before := f.Members[lead]
	v := f.step(fieldCommand{Leader: &lead, DX: -1}, f.last.Add(interval))
	distance := before.dist(f.anchor())
	t.Logf("%d inputs, first post-combat step %.3f m", inputs, distance)
	if f.Leader != lead || distance < .29 || v.Party[lead].Tactic.Channel != nil || f.channeling(lead) {
		t.Fatal("still slowed after victory", distance, f.Casting, f.Support)
	}
}

func TestEarnedInkOrder(t *testing.T) {
	for _, shape := range []string{"column", "spread"} {
		t.Run(shape, func(t *testing.T) {
			f, e := earnedInkCast(t)
			mark, radius := point{e.AOEX, e.AOEZ}, e.Radius
			if f.impactCount(mark, radius) != 3 {
				t.Fatal("expected all three heroes inside the cloud")
			}
			waitFor(t, f, func() bool { return e.Remaining <= .8 })
			pulse(f, fieldCommand{Formation: shape})
			waitFor(t, f, func() bool { return !liveBlast(e) })
			caught := f.impactCount(mark, radius)
			t.Logf("%s hit %d HP %v mana %.1f", shape, caught, f.Progress.HP, f.Mana)
			if (shape == "spread" && caught != 1) || (shape == "column" && caught != 3) {
				t.Fatal("unexpected exposure", f.Members)
			}
		})
	}
}
