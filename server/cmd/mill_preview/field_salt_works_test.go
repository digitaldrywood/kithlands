package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func pilotSaltWorks(p *pilgrimage, skilled bool, limit int) {
	c := p.campaign
	start, xp, kills, downs := c.f.Elapsed, c.f.Progress.XP, c.kills, c.downs
	d := c.f.secondToll.works
	for i, j := range d.Jobs[:limit] {
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail("underlevel for " + q.ID)
		}
		if i > 0 {
			p.visit("salt_camp")
		}
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			if n < c.f.progress(q) {
				continue
			}
			p.saltDirection(q.ID, s.Site, true, false)
			if skilled && n == 0 && j.Resource != "" {
				node := c.f.economy.Nodes[j.Resource]
				before := c.f.count(node.Item)
				c.visit(j.Resource)
				stock := c.f.count(node.Item)
				if stock <= before || c.f.Refill[j.Resource] <= c.f.Elapsed {
					c.fail("missing renewable " + j.Resource)
				}
				p.checkpoint("Harvested " + node.Item)
				pierChoice(c, s.Site, ":supply")
				c.turn("reply:toll:" + s.Site + ":supply")
				if c.f.count(node.Item) != stock-1 || c.f.progress(q) != 2 {
					c.fail("incorrect delivery " + node.Item)
				}
				continue
			}
			if n == 0 {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, 1-s.Correct))
				if c.f.progress(q) != 0 {
					c.fail("wrong instruction advanced " + q.ID)
				}
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
		}
		p.saltDirection(q.ID, q.NPC, true, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		p.checkpoint(q.Name)
	}
	if c.downs > downs {
		c.fail("worker down")
	}
	c.t.Logf("Shares skilled %t %.1fs XP %d to %d kills %d min HP %d%%", skilled, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low)
}

func TestSaltWorks(t *testing.T) {
	for _, skilled := range []bool{true, false} {
		t.Run(fmt.Sprint(skilled), func(t *testing.T) {
			mk := fresh
			if skilled {
				mk = marchingTrio
			}
			f := mk(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			if skilled {
				for _, name := range []string{"Herbalism", "Mining"} {
					pulse(f, fieldCommand{Action: "trade:learn:" + name})
					if !f.hasProfession(name) {
						t.Fatal("missing", name, f.Progress.Message)
					}
				}
			}
			f.warp(f.place("salt_clerk").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "pans.json")}
			pilotSaltWorks(p, skilled, 4)
			if skilled {
				p.visit("salt_pike")
			}
			share := c.f.secondToll.works.Shares[0]
			gold, item, meal := c.f.Gold, c.f.count(share.Item), c.f.count(share.Reward)
			action := "pay0"
			if skilled {
				action = "swap0"
				item--
			} else {
				gold -= share.Price
			}
			pierChoice(c, worksTable, ":"+action)
			c.turn("reply:toll:" + worksTable + ":" + action)
			p.checkpoint("Parcel receipt")
			if c.f.Gold != gold || c.f.count(share.Item) != item || c.f.count(share.Reward) != meal+1 {
				c.fail("wrong meal price")
			}
		})
	}
}

func TestSaltWorksTerms(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[12] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.works
	j := d.Jobs[1]
	f.questItem("done:"+d.Jobs[0].Quest.ID, 1)
	f.questItem("accepted:"+j.Quest.ID, 1)
	node := f.economy.Nodes[j.Resource]
	f.give(node.Item, 1)
	stock := f.count(node.Item)
	site := j.Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	f.reply("reply:toll:" + site + ":supply")
	if f.count(node.Item) != stock || f.progress(j.Quest) != 0 {
		t.Fatal("unlicensed worker consumed stock")
	}
	for _, job := range d.Jobs[1:] {
		f.questItem("done:"+job.Quest.ID, 1)
	}
	f.Gold = 0
	f.warp(f.place(worksTable).point)
	use(t, f, worksTable)
	a := d.Shares[1]
	before := f.count(a.Reward)
	f.reply("reply:toll:" + worksTable + ":pay1")
	if f.count(a.Reward) != before || f.Gold != 0 {
		t.Fatal("unpaid compress")
	}
	use(t, f, worksTable)
	f.reply("reply:toll:" + worksTable + ":swap1")
	if f.count(a.Reward) != before+1 || f.count(node.Item) != stock-1 {
		t.Fatal("wrong reed exchange")
	}
}

func TestSaltWorksAppeal(t *testing.T) {
	for i := range 2 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[12] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.works
			for _, j := range d.Jobs[:3] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.warp(f.place("salt_ren").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "appeal.json")}
			j, a := d.Jobs[3], d.Accounts[i]
			c.acceptQuest(worksEnd)
			pierChoice(c, j.Steps[0].Site, ":0:0")
			pierChoice(c, worksTable, fmt.Sprintf(":appeal%d", i))
			p.checkpoint("One bill under appeal")
			p.saltDirection(worksEnd, a.Step.Site, true, false)
			pierChoice(c, a.Step.Site, fmt.Sprintf(":1:%d", 1-a.Step.Correct))
			if c.f.Marks[worksProven] != 0 || c.f.progress(j.Quest) != 1 {
				c.fail("unproven price change")
			}
			pierChoice(c, a.Step.Site, fmt.Sprintf(":1:%d", a.Step.Correct))
			p.checkpoint("Evidence for the crew")
			p.saltDirection(worksEnd, worksTable, true, false)
			pierChoice(c, worksTable, ":1:0")
			c.visit(j.Quest.NPC)
			c.claim(worksEnd)
			p.checkpoint("Price agreed")
			gold := c.f.Gold
			item := d.Shares[i].Reward
			before := c.f.count(item)
			pierChoice(c, worksTable, fmt.Sprintf(":pay%d", i))
			if c.f.Gold != gold-a.Price || c.f.count(item) != before+1 || c.f.tablePrice(1-i) != d.Shares[1-i].Price {
				c.fail("incorrect crew price")
			}
		})
	}
}

func TestShutterReflection(t *testing.T) {
	for _, move := range []string{"solo", "guard", "sidestep", "interrupt", "caught", "evade", "reload"} {
		t.Run(move, func(t *testing.T) {
			mk := marchingTrio
			if move == "solo" {
				mk = fresh
			}
			f := mk(t)
			f.awardXP(f.rules.Levels[11] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe(worksCrawler)
			if e == nil {
				t.Fatal("missing glass crawler")
			}
			p := f.currentPatrol(i)
			f.warp(e.add(point{Z: -3}))
			f.Members[striker] = e.add(point{X: 2, Z: -7})
			f.Members[healer] = e.add(point{X: -2, Z: -9})
			rear := f.Members[healer]
			f.Target = e.ID
			f.advanceFoe(i, .05)
			if !liveBlast(e) || e.Cast != p.Opener.Name || f.frame(false).Enemies[i].CastWarning != p.Opener.Warning {
				t.Fatal("missing flash warning", e.fieldCast)
			}
			switch move {
			case "guard":
				f.resolveCast("guard", e)
			case "sidestep":
				f.Members[tank].X += e.Radius + .5
			case "interrupt":
				f.stopCast(e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if move != "caught" && move != "evade" && move != "reload" {
				if liveBlast(e) {
					t.Fatal("unexpected reflection", e.fieldCast)
				}
				return
			}
			if move == "reload" {
				f = reloadOrders(t, f)
				e = &f.Foes[i]
			}
			if !liveBlast(e) || e.Cast != p.FollowUp.Name || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning || (point{e.AOEX, e.AOEZ}).dist(rear) > .01 {
				t.Fatal("missing reflected mark on healer", e.fieldCast, e.AOEX, e.AOEZ, rear)
			}
			hp := f.Progress.HP[healer]
			if move == "evade" {
				f.Members[healer].Z -= e.Radius + .5
			}
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || (f.Progress.HP[healer] < hp) != (move != "evade") {
				t.Fatal("reflection should hit its mark once", e.fieldCast, f.Progress.HP, hp)
			}
		})
	}
}
