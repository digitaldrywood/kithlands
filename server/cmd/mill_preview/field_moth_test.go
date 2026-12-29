package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEarnedMoth(t *testing.T) {
	dir := os.Getenv("KITHLANDS_SOUND_DIR")
	if dir == "" {
		t.Skip("requires saved solo and trio after Moon Gate")
	}
	for k, key := range []string{"boot38150", "bootteam38150"} {
		t.Run(key, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, key+".json"), "moth-"+key)
			c := p.campaign
			if c.f.Progress.Size != 1+2*k || !c.f.done("salt_gate") || c.f.done("salt_moth") || len(c.f.PaidQuests) < 20 || c.v.Level < 13 {
				c.fail("expected earned Saltglass save")
			}
			start := c.f.Elapsed
			c.acceptQuest("salt_moth")
			accepted := c.f.Elapsed
			save("offer")
			d := &c.f.secondToll.sound
			j := d.Jobs[1]
			pierChoice(c, j.Steps[0].Site, ":0:0")
			pierChoice(c, j.Safe.Site, ":1:1")
			if c.f.Marks[mothFlight] != 0 {
				c.fail("wrong shutter")
			}
			pierChoice(c, j.Safe.Site, ":1:0")
			pilotMothFlight(p, k+1, save)
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			t.Logf("From acceptance at Linn to handoff (includes wrong shutter, attempted shortcut and route change) %.1fs", c.f.Elapsed-accepted)
			p.checkpoint("Moth paid")
			if c.f.Marks[mothPerch] != k+1 || c.f.PaidQuests["salt_moth"].XP != j.Quest.XP || c.f.PaidQuests["salt_moth"].Gold != j.Quest.Gold {
				c.fail("lost refuge or wrong payment")
			}
			save("paid")
			t.Logf("Moth %s %.1fs path %.1fm combat %d gold %d", key, c.f.Elapsed-start, c.walked, c.kills, c.f.Gold)
			pilotSaltSound(p, false, k+1, 3)
		})
	}
}

func pilotMothFlight(p *pilgrimage, route int, save func(string)) {
	c := p.campaign
	d := &c.f.secondToll.sound
	l := &d.Flight
	q := d.Jobs[1].Quest
	stock, xp, gold := c.f.count(d.Bait), c.f.Progress.XP, c.f.Gold
	if save != nil {
		save("gate")
		c.visit(l.Fork.Site)
		if c.v.Moth == nil || c.v.Moth.Stage != 1 || c.f.progress(q) != 1 {
			c.fail("skipped the pools")
		}
		c.turn("reply:toll:" + l.Fork.Site + ":moth:look")
	}
	for i, s := range l.Shades {
		row := p.saltDirection(q.ID, l.Fork.Site, true, false)
		if c.v.Moth == nil || c.v.Moth.Stage != i+1 || c.v.Moth.Goal != s.point || row.Beacon == nil || row.Beacon.point != s.point {
			c.fail(fmt.Sprintf("lost shade %d %+v", i, c.v.Moth))
		}
		for range 155 {
			if c.f.Marks[mothFlight] > i+1 {
				break
			}
			eliteWalk(c, s.point)
		}
		if c.f.Marks[mothFlight] != i+2 {
			c.fail("missed " + s.Name)
		}
		if save != nil && i == 1 {
			p.checkpoint("Moth in shade")
			save("shade")
		}
	}
	if save != nil {
		pierChoice(c, l.Fork.Site, fmt.Sprintf(":moth:route:%d", 3-route))
		save("change")
	}
	pierChoice(c, l.Fork.Site, fmt.Sprintf(":moth:route:%d", route))
	dest := l.Perches[route-1].Site
	p.saltDirection(q.ID, dest, true, false)
	if save != nil {
		save("fork")
	}
	pierChoice(c, dest, ":moth:hang")
	c.turn("reply:toll:" + dest + ":moth:hang")
	if save != nil {
		p.checkpoint("Perched")
		save("perch")
	}
	if route == 1 {
		stock++
	}
	if c.f.Marks[mothPerch] != route || c.f.Marks[mothFlight] != 0 || c.v.Moth == nil || c.v.Moth.Perch != route || c.f.count(d.Bait) != stock || c.f.Gold != gold || c.f.Progress.XP != xp || c.f.progress(q) != q.Goal {
		c.fail("wrong perch or duplicate reward")
	}
}

func TestMothAtMast(t *testing.T) {
	f := mountCompany(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.sound
	q := d.Jobs[1].Quest
	s := d.Jobs[1].Steps[0]
	f.questItem("done:salt_gate", 1)
	f.questItem("accepted:"+q.ID, 1)
	site := f.place(s.Site)
	f.warpInFormation(site.point)
	f.Progress.HP[healer] = 1
	card := f.pierCard(site)
	if card == nil || card.Clue != s.Line || len(card.Replies) != 2 {
		t.Fatal("healthy leader lost the route choice")
	}
	f.Leader = healer
	f = reloadOrders(t, f)
	hp, stock := f.Progress.HP, f.count(d.Provisions[0])
	warning := f.pierCard(site)
	if warning == nil || warning.Clue != d.Flight.Hurt || !slices.Equal(warning.Replies, card.Replies) || hp != f.Progress.HP || stock != f.count(d.Provisions[0]) {
		t.Fatal("mast warning changed the offer or supplies")
	}
	f.soundReply(site.ID, "0:1")
	back := f.pierCard(site)
	if f.progress(q) != 1 || back == nil || back.Clue != s.Line || len(back.Replies) != 1 {
		t.Fatal("lost the option to return inland")
	}
}

func TestMothFlight(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.sound
	q := d.Jobs[1].Quest
	f.questItem("done:salt_gate", 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(soundBait, 1)
	f.questItem(q.Event, 1)
	f.warp(f.place(d.Jobs[1].Safe.Site).point)
	f = reloadOrders(t, f)
	if f.mothState() != nil || f.soundStep(1, 1).Site != d.Jobs[1].Safe.Site {
		t.Fatal("lost prior bait save")
	}
	use(t, f, d.Jobs[1].Safe.Site)
	f.reply("reply:toll:" + d.Jobs[1].Safe.Site + ":1:0")
	if f.Marks[mothFlight] != 1 {
		t.Fatal("old bait could not start")
	}
	l := &d.Flight
	f.warp(f.place(l.Fork.Site).point)
	f.soundReply(l.Fork.Site, "moth:route:1")
	if f.Marks[mothRoute] != 0 {
		t.Fatal("skipped shade")
	}
	for _, s := range l.Shades {
		f.warp(s.point)
		f.walkMoth()
	}
	f.warp(f.place(l.Fork.Site).point)
	f.soundReply(l.Fork.Site, "moth:route:2")
	f.warp(f.place(l.Perches[1].Site).point)
	f.soundReply(l.Perches[1].Site, "moth:hang")
	if f.Marks[mothPerch] != 2 {
		t.Fatal("missing roost")
	}
	_, pirate := f.liveFoe(soundTax)
	for i, phases := range [][]fieldPhase{d.Phases, d.slowed, d.grounded} {
		f.Marks[soundRig] = i
		for range 3 {
			got := f.combatSpec(pirate.fieldEnemy).Phases
			if got[0].Windup != phases[0].Windup+l.Warning || got[1].Windup != phases[1].Windup || got[0].Levy.Aim != phases[0].Levy.Aim {
				t.Fatalf("warning or target changed for rig %d", i)
			}
		}
	}
	delete(f.Marks, mothPerch)
	f = reloadOrders(t, f)
	if f.progress(q) != 2 || f.mothState() != nil || f.soundBook(nil)[1].To != q.NPC {
		t.Fatal("old handoff blocked")
	}
}
