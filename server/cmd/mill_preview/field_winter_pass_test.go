package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func (p *pilgrimage) freightDirection(id, target string, delta, local, ready bool) {
	p.t.Helper()
	region := "Cloudbreak"
	if delta {
		region = p.f.almanac.Places["delta"].Name
	}
	for _, row := range p.v.Quests {
		if row.ID != id {
			continue
		}
		if row.Action != "use:"+target || row.Ready != ready || row.Local != local || row.Region != region {
			p.t.Fatalf("%s expected %s region %q local %t ready %t, got %s region %q local %t ready %t", id, target, region, local, ready, row.Action, row.Region, row.Local, row.Ready)
		}
		return
	}
	p.t.Fatal("missing freight order", id)
}

func pilotFreight(p *pilgrimage, elite bool) {
	c := p.campaign
	d := c.f.secondToll.freight
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	choice := 0
	if elite {
		choice = 1
	}
	for _, j := range d.Jobs {
		q := j.Quest
		if !elite && q.ID == passKit {
			continue
		}
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			p.freightDirection(q.ID, s.Site, q.ID == passBill, true, false)
			if n == 0 {
				pierChoice(c, s.Site, fmt.Sprintf(":%d", 1-s.Correct))
				if c.f.progress(q) != 0 {
					c.fail("accepted wrong freight bill")
				}
				pierChoice(c, s.Site, fmt.Sprintf(":%d", s.Correct))
			} else {
				pierChoice(c, s.Site, fmt.Sprintf(":%d", choice))
			}
		}
		host := q.NPC
		if q.ID == passCart {
			host = d.Jobs[2].Quest.NPC
			p.checkpoint("Southbound cart")
			p.freightDirection(q.ID, "sun_road", true, false, true)
			p.visit("sun_road")
		}
		p.freightDirection(q.ID, host, q.ID != passKit, true, true)
		c.visit(host)
		c.claim(q.ID)
		p.checkpoint(q.Name)
	}
	j := d.Jobs[2]
	desk := j.Steps[1].Site
	p.visit(desk)
	card := p.v.Council
	if card == nil || len(card.Replies) != 2 || card.Question != d.Stock[choice].Name {
		p.fail("missing freight counter")
	}
	g := d.Stock[choice].Goods[0]
	price := g.Price
	if elite {
		price--
	}
	gold, held, spent := p.f.Gold, p.f.count(g.ID), p.wear.bought
	action := "reply:" + card.Replies[0].ID
	p.turn(action)
	p.turn(action)
	p.checkpoint("Freight receipt")
	if p.wear.bought != spent+price || p.f.Gold != gold-price || p.f.count(g.ID) != held+1 || p.f.Marks[passCounter] != choice+1 {
		p.fail("incorrect freight bill or lost choice")
	}
	p.t.Logf("Freight elite %t %.1fs XP %d to %d kills %d %s %dg", elite, p.f.Elapsed-start, xp, p.f.Progress.XP, p.kills-kills, g.ID, price)
}

func TestFreightRoad(t *testing.T) {
	for _, elite := range []bool{false, true} {
		t.Run(fmt.Sprintf("elite%t", elite), func(t *testing.T) {
			makeField := fresh
			if elite {
				makeField = marchingTrio
			}
			f := makeField(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			f.warp(f.place("rime_home").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "freight.json")}
			pilotFreight(p, elite)
		})
	}
}

func TestFreightGuards(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[7] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.freight
	f.warp(f.place(d.Jobs[0].Quest.NPC).point)
	if f.questAction("quest:accept:"+passCart) || !f.questAction("quest:accept:"+passKit) {
		t.Fatal("bad freight level gate")
	}
	site := f.place(d.Jobs[0].Quest.To)
	f.warp(site.point)
	use(t, f, site.ID)
	f.reply("reply:toll:" + site.ID + ":1")
	if f.progress(d.Jobs[0].Quest) != 0 || f.foe(d.Guardian) == nil {
		t.Fatal("stole the roll before defeating White Howl")
	}
	f.warp(f.place("camp").point)
	if f.place("load_steward").dist(f.place("sun_road").point) < 4 {
		t.Fatal("steward obscures arch")
	}
}
