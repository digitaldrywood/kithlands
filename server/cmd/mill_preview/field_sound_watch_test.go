package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func pressFixture(t *testing.T, team bool) *pilgrimage {
	mk := fresh
	if team {
		mk = marchingTrio
	}
	f := mk(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	f.rest(&f.Progress)
	for _, j := range f.secondToll.sound.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.warp(f.place("salt_linn").point)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, pressure: &partyPressure{}}
	return &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "press.json")}
}

func pilotPress(p *pilgrimage, trial string) {
	c := p.campaign
	d := c.f.secondToll.sound.Press
	q := d.Quest
	start, xp, wipes := c.f.Elapsed, c.f.Progress.XP, c.wipes
	c.acceptQuest(q.ID)
	p.saltDirection(q.ID, d.Fork.Site, true, false)
	bait := trial
	if trial == "basic_pack" {
		bait = baitPack
	}
	if bait == baitBuy || bait == baitPack {
		pilotBait(c, d.Fork.Site, pressHound, d.Bait, bait)
	} else {
		pierChoice(c, d.Fork.Site, ":press:0:1")
	}
	path := 1
	if trial == "signal" {
		path = 0
		pierChoice(c, d.Fork.Site, ":press:1:0")
	}
	p.checkpoint("Press plan")
	if path == 1 {
		if c.pressure == nil {
			c.pressure = &partyPressure{}
			defer func() { c.pressure = nil }()
		}
		active := trial != "basic" && trial != "basic_pack"
		c.companionsOnly = !active
		if active {
			c.input(fieldCommand{Formation: "spread"})
		}
		dest := d.Routes[1].Steps[0].Site
		p.saltDirection(q.ID, dest, true, false)
		c.input(fieldCommand{Go: true, point: c.f.place(dest).point})
		linked := false
		for n := 0; n < 700 && c.wipes == wipes && !c.f.pressClear(); n++ {
			a, b := c.f.foe(pressHound), c.f.foe(pressScribe)
			if a != nil && b != nil && a.Chasing && b.Chasing {
				linked = true
			}
			if active && b != nil && c.v.Target != pressScribe && b.dist(c.f.anchor()) < 10 {
				c.turn("engage:" + pressScribe)
				continue
			}
			if c.v.Combat {
				c.fight()
				continue
			}
			c.turn("")
		}
		c.t.Logf("Watch %s linked=%t %.1fs low=%d downs=%d wipes=%d healer low=%.1f after=%v HP=%v", trial, linked, c.f.Elapsed-start, c.low, c.downs, c.wipes, c.pressure.mana, c.f.Mana, c.f.Progress.HP)
		if !linked {
			c.fail("no linked patrol")
		}
		if !active || trial == "solo" {
			if c.wipes == wipes || c.f.progress(q) != 1 {
				c.fail("unprepared approach did not wipe with plan intact")
			}
			p.checkpoint("Withdraw from the yard")
			if c.f.pressIndex() != 1 || c.f.progress(q) != 1 {
				c.fail("lost press plan")
			}
			return
		}
		if c.wipes != wipes || !c.f.pressClear() {
			c.fail("watch held")
		}
		for range 80 {
			c.tick("")
		}
		c.t.Logf("Eight seconds after watch mana=%v HP=%v combat=%t", c.f.Mana, c.f.Progress.HP, c.v.Combat)
	}
	for i, s := range d.Routes[path].Steps {
		p.saltDirection(q.ID, s.Site, true, false)
		if path == 0 {
			pierChoice(c, s.Site, []string{":press:1:1", ":press:2:0"}[i])
			if c.f.progress(q) != i+1 {
				c.fail("wrong signal accepted")
			}
		}
		verb := ":press:1:0"
		if i == 1 {
			verb = []string{":press:2:1", ":press:2:0"}[path]
		}
		pierChoice(c, s.Site, verb)
	}
	p.saltDirection(q.ID, q.NPC, true, true)
	c.visit(q.NPC)
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2*path {
		c.fail("wrong press reward preview")
	}
	choice := ""
	if path == 1 {
		choice = ":" + p.campPrize(q, card.Errand.Choices)
	}
	c.turn("reply:complete:" + q.ID + choice)
	if !c.f.done(q.ID) || (c.f.PaidQuests[q.ID].GearID != "") != (path == 1) {
		c.fail("invalid press payment")
	}
	p.checkpoint("Seven free")
	c.t.Logf("Press %s %.1fs XP %d to %d", trial, c.f.Elapsed-start, xp, c.f.Progress.XP)
	if c.f.PaidQuests[q.ID].XP != q.XP || c.f.pressIndex() != path || c.f.done("salt_tax") || c.wipes != wipes {
		c.fail("incorrect press reward")
	}
}

func TestSoundWatch(t *testing.T) {
	for _, trial := range []string{"signal", "active", "basic", "solo"} {
		t.Run(trial, func(t *testing.T) {
			p := pressFixture(t, trial == "active" || trial == "basic")
			pilotPress(p, trial)
			if p.f.done("salt_press") {
				d := p.f.secondToll.sound.Press
				p.visit(d.Fork.Site)
				if p.v.Council == nil || p.v.Council.Clue != d.Routes[p.f.pressIndex()].Posted {
					p.fail("lost press notice")
				}
				xp, gold := p.f.Progress.XP, p.f.Gold
				portions := p.f.count(d.Relief.Food)
				if trial == "signal" {
					portions += d.Relief.Portions
				}
				p.turn("reply:toll:" + d.Fork.Site + ":press:meal")
				if p.f.count(d.Relief.Food) != portions {
					p.fail("wrong galley order")
				}
				p.checkpoint("Galley")
				p.visit(d.Fork.Site)
				p.turn("reply:toll:" + d.Fork.Site + ":press:meal")
				if p.f.count(d.Relief.Food) != portions {
					p.fail("repeated galley order")
				}
				p.turn("reply:toll:" + d.Fork.Site + ":press:0:0")
				p.turn("reply:complete:salt_press")
				if p.f.Progress.XP != xp || p.f.Gold != gold {
					p.fail("duplicate press payment")
				}
			}
			if trial == "signal" && p.encounters != 0 {
				p.fail("unsafe solo option")
			}
		})
	}
}

func TestPressGate(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	for _, j := range f.secondToll.sound.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	if len(f.pressBook(nil)) != 0 {
		t.Fatal("early press offer")
	}
	f.awardXP(f.rules.Levels[13] - f.Progress.XP)
	if len(f.pressBook(nil)) != 1 {
		t.Fatal("missing press offer")
	}
	delete(f.Marks, "done:salt_cove")
	if len(f.pressBook(nil)) != 0 {
		t.Fatal("skipped the capstan")
	}
}

func TestPressSash(t *testing.T) {
	f := fresh(t)
	checkSaltFitting(t, f, f.secondToll.sound.Press.Quest, "waist")
}

func TestPressPaidBeforeSash(t *testing.T) {
	p := pressFixture(t, true)
	f := p.f
	q := f.secondToll.sound.Press.Quest
	f.questItem(q.Event, q.Goal)
	f.questItem("done:"+q.ID, 1)
	f.questItem(pressRoute, 2)
	receipt := questPayout{Name: q.Name, Gold: q.Gold, XP: q.XP}
	f.PaidQuests = map[string]questPayout{q.ID: receipt}
	g := reloadOrders(t, f)
	book := g.pressBook(nil)
	if len(book) != 1 || book[0].Quality != 0 || book[0].Keepsake != nil || g.PaidQuests[q.ID] != receipt {
		t.Fatal("old claim gained an unpaid belt")
	}
	before := len(g.Equipment)
	pulse(g, fieldCommand{Action: "reply:complete:" + q.ID + ":" + q.Keepsake.Affixes[0]})
	if len(g.Equipment) != before || g.PaidQuests[q.ID] != receipt {
		t.Fatal("old claim paid again")
	}
}

func TestPressWatchRange(t *testing.T) {
	f := pressFixture(t, true).f
	i, e := f.liveFoe(pressScribe)
	if e == nil {
		t.Fatal("missing Inktooth")
	}
	at := e.point
	f.warp(at.add(point{Z: -7}))
	f.Members[healer].X += 2
	f.Mana = [3]float64{40, 60, 95}
	e.Chasing, e.Timer = true, 0
	f.advanceFoe(i, .01)
	ink := f.secondToll.sound.Press.Scribe[0]
	if !liveBlast(e) || e.Cast != ink.Name || e.point != at || e.Remaining < 2 || (point{e.AOEX, e.AOEZ}) != f.Members[healer] {
		t.Fatal("Inktooth should mark the high mana healer from the rear", e.Cast, e.Remaining, e.point)
	}
}

func TestPressReplacesWatchBelt(t *testing.T) {
	f := pressFixture(t, true).f
	q := f.secondToll.sound.Press.Quest
	for _, shift := range f.watchShift.Quests {
		if shift.ID != "shift_key" {
			continue
		}
		_, id, ok := f.watchPayout(&shift, 0)
		if !ok || id == "" {
			t.Fatal("missing prior belt")
		}
		f.commerce("equip:" + id)
		old := f.Equipment[len(f.Equipment)-1]
		if !old.Equipped || old.Slot != "waist" {
			t.Fatal("prior belt not worn", old.Name)
		}
		kit := f.rewardLoadout(f.hero(f.Lineup[f.Leader]))
		for _, affix := range q.Keepsake.Affixes {
			belt := f.keepsakeGear(q, affix)
			diff := f.comparison(belt, &kit)
			if diff.Power+diff.Armor+diff.Mana+diff.Ward <= 0 || belt.Minimum > q.Level {
				t.Fatal("sash does not improve the watch belt", belt.Name, diff)
			}
			t.Logf("%s vs %s power %+d armor %+d mana %+d ward %+d", belt.Name, old.Name, diff.Power, diff.Armor, diff.Mana, diff.Ward)
		}
		return
	}
	t.Fatal("missing watch shift")
}

func TestPressCharge(t *testing.T) {
	for _, mode := range []string{"stacked", "evade", "spread", "daze", "taunt", "single", "busy", "rooted", "solo"} {
		t.Run(mode, func(t *testing.T) {
			f := pressFixture(t, mode != "solo").f
			i, hound := f.liveFoe(pressHound)
			ink := f.foe(pressScribe)
			if hound == nil || ink == nil {
				t.Fatal("missing press watch")
			}
			start := hound.point
			mark := start.add(point{X: 4})
			f.warp(mark)
			f.Members = [3]point{mark, mark, mark}
			f.Target = hound.ID
			hound.Chasing, ink.Chasing, ink.HP = true, true, 1
			if mode != "single" && mode != "solo" {
				ink.Threat[striker] = 10
			}
			d := &f.secondToll.sound.Press
			s := d.Charge
			switch mode {
			case "daze":
				ink.Threat[striker] = 500
				mark = mark.add(point{Z: 1})
				f.Members[striker] = mark
			case "taunt":
				f.cast("guard")
				if f.tauntLeft(hound) <= 0 {
					t.Fatal("guard missed")
				}
			case "busy":
				f.markLevy(hound, d.Hound[0], tank)
			case "rooted":
				hound.Bind = 1
			}
			f.hit(ink, tank, 75, "attack")
			if ink.HP > 0 {
				t.Fatal("Inktooth survived")
			}
			switch mode {
			case "taunt", "single", "solo", "busy", "rooted":
				if hound.Cast == s.Name || mode == "busy" && hound.Cast != d.Hound[0].Name {
					t.Fatal("unexpected retaliation", hound.Cast)
				}
				return
			}
			if hound.Cast != s.Name || hound.Remaining != s.Windup || (point{hound.AOEX, hound.AOEZ}) != mark {
				t.Fatal("missing charge", hound.Cast, hound.Remaining)
			}
			if mode == "daze" {
				f.cast("interrupt")
				if liveBlast(hound) || hound.Stun <= 0 {
					t.Fatal("Daze did not stop the charge")
				}
				return
			}
			f = reloadOrders(t, f)
			hound = &f.Foes[i]
			if mode == "spread" {
				f.orderFormation("spread")
			} else if mode == "evade" {
				for j := range f.Progress.Size {
					f.Members[j] = mark.add(point{Z: s.Radius + 1})
				}
			}
			v := f.frame(false)
			if !liveBlast(hound) || v.Enemies[i].CastWarning == "" || v.Enemies[i].OpenerTravel != s.Travel {
				t.Fatal("lost warning on reload", hound.Cast, v.Enemies[i].CastWarning)
			}
			before := f.Progress.HP
			for liveBlast(hound) {
				if mode == "spread" {
					f.move(combatStep)
				}
				f.advanceFoe(i, combatStep)
			}
			if hound.dist(mark) >= start.dist(mark) || f.currentPatrol(i).Opener != nil {
				t.Fatal("charge did not settle", hound.point)
			}
			for j := range f.Progress.Size {
				damage := before[j] - f.Progress.HP[j]
				switch mode {
				case "stacked":
					if damage <= 0 || damage != v.Party[j].ImpactDamage {
						t.Fatal("wrong forecast", j, damage, v.Party[j].ImpactDamage)
					}
				case "evade":
					if damage != 0 || hound.Stun <= 0 {
						t.Fatal("missed lunge should stun Cairn", damage, hound.Stun)
					}
				case "spread":
					if (damage > 0) != (j == tank) {
						t.Fatal("only the stationary leader should take damage", j, damage)
					}
				}
			}
		})
	}
}

func TestEarnedPressCharge(t *testing.T) {
	path := os.Getenv("KITHLANDS_PRESS_CHARGE")
	if path == "" {
		t.Skip("set KITHLANDS_PRESS_CHARGE to a trio save as Cairn starts his charge")
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, restSaveCopy(t, path))
	if err != nil {
		t.Fatal(err)
	}
	v := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	h := f.foe(pressHound)
	if h == nil || h.Cast != f.secondToll.sound.Press.Charge.Name || f.impactCount(point{h.AOEX, h.AOEZ}, h.Radius) != 1 {
		t.Fatal("expected the charge to mark one hero")
	}
	exit := v.Party[f.Leader].DodgeExit
	if exit == nil {
		t.Fatal("missing safe exit")
	}
	pulse(f, fieldCommand{Formation: "spread", Go: true, point: *exit})
	waitFor(t, f, func() bool { return !liveBlast(h) })
	if h.Stun <= 0 {
		t.Fatal("failed to lure Cairn off the party", f.Members, h.Cast, h.Stun)
	}
}
