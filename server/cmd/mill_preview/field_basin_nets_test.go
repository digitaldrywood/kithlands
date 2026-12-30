package main

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestNetWalk(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"old", "west", "screen", "rush"} {
		t.Run(mode, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "rush" {
				f.unlock("rook")
				f.unlock("mira")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:basin_snag", 1)
			q := f.secondToll.basin.Jobs[2].Quest
			a := f.secondToll.basin.Nets
			f.questItem("accepted:"+q.ID, 1)
			f.warpInFormation(f.place(q.To).point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "pins.json"), trialDir: dir}
			if f.foe(netBypass) != nil || f.foe(netArcher) != nil || f.foe(netCutter) != nil {
				c.fail("patrol before commitment")
			}
			switch mode {
			case "old":
				f.questItem(q.Event, 1)
				f.questItem(basinPin, 2)
			case "west":
				pierChoice(c, q.To, ":2:0:0")
			case "screen":
				pierChoice(c, q.To, ":2:0:1")
			case "rush":
				pierChoice(c, q.To, ":rush")
			}
			trialCheckpoint(p, dir)
			s := c.f.basinStep(2, 1)
			mintGuide(p, q.ID, s.Site, true)
			if mode == "old" {
				if c.f.Marks[netWatch] != 0 || c.f.foe(netArcher) != nil {
					c.fail("attacked an existing migration")
				}
				pierChoice(c, s.Site, ":2:1:0")
				if c.f.progress(q) != 2 {
					c.fail("legacy pin locked")
				}
				return
			}
			want := netWest
			if mode == "screen" {
				want = netScreen | netBow
			}
			if mode == "rush" {
				want = netEast | netBow | netRush
			}
			if c.f.Marks[netWatch] != want {
				c.fail("lost danger")
			}
			if mode == "rush" && c.f.Progress.Size != 3 {
				c.fail("incomplete group")
			}
			c.visit(s.Site)
			if mode == "screen" {
				if c.f.Marks[netWatch] != netScreen || c.f.foe(netCutter) != nil || c.kills != 1 {
					c.fail("screen failed")
				}
				c.turn("reply:toll:" + s.Site + ":2:1:0")
				if c.f.progress(q) != 1 {
					c.fail("skipped cutter")
				}
				trialCheckpoint(p, dir)
				pilotLowerScreen(p, s.Site)
				c.visit(s.Site)
			}
			if c.wipes > 0 || c.f.Marks[netWatch] != 0 || c.kills != c.f.Marks[basinPin] {
				c.fail("could not clear pin")
			}
			var id string
			amber := 0
			for _, pile := range c.f.Drops {
				for _, item := range pile.Items {
					if item.ID == a.Prize {
						amber += item.Quantity
					}
				}
				if slices.ContainsFunc(pile.Items, func(i fieldItem) bool { return i.ID == a.Line }) {
					id = pile.ID
				}
			}
			if mode == "rush" && amber < 1 {
				c.fail("missing amber")
			}
			if id == "" {
				c.fail("missing night reed")
			}
			before := c.f.count(a.Line)
			c.turn("approach-loot:" + id)
			for n := 0; n < 80 && c.f.lootWalk != nil; n++ {
				c.turn("")
			}
			c.turn("loot:" + id + ":all")
			if c.f.count(a.Line) <= before {
				c.fail("lost reed")
			}
			pierChoice(c, s.Site, ":2:1:0")
			if c.f.progress(q) != 2 {
				c.fail("pin jam")
			}
			trialCheckpoint(p, dir)
			if c.f.foe(netBypass) != nil || c.f.foe(netArcher) != nil || c.f.foe(netCutter) != nil {
				c.fail("cleared patrol returned")
			}
			t.Logf("%s party %d low %d%% downs %d", mode, c.f.Progress.Size, c.low, c.downs)
		})
	}
}

func pilotLowerScreen(p *pilgrimage, pin string) {
	c := p.campaign
	m := c.v.Party[c.f.Leader]
	if m.HP*5 < m.MaxHP*4 {
		c.t.Logf("Dressing hut after the archer at %d/%d HP", m.HP, m.MaxHP)
		p.visit("basin_hut")
		if !c.f.near(c.f.place("basin_hut")) || c.v.Party[c.f.Leader].HP <= m.HP {
			c.fail("Dressing hut did not help")
		}
	}
	pierChoice(c, pin, ":lower")
}
