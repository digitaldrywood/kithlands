package main

import (
	"fmt"
	"testing"
)

func TestWoodMender(t *testing.T) { woodBranchRuns(t, "lodging", pilotWoodMender) }

func pilotWoodMender(p *pilgrimage, dir string, homes, room int) {
	c := p.campaign
	start, kills, xp, wipes := c.f.Elapsed, c.kills, c.f.Progress.XP, c.wipes
	label := fmt.Sprintf("%d%d", homes, room)
	save := func(name, site string) {
		at := c.f.place(site).point
		at.Z += 3
		yardFixture(c, name+label, at)
	}
	if c.f.done("wood_axle") || !c.f.done("wood_sills") {
		c.fail("wrong starting point")
	}
	for i := woodRegister; i <= woodLodgingJob; i++ {
		j := c.f.secondToll.wood.Jobs[i]
		q := j.Quest
		if i == woodRegister {
			if q.After != "wood_sills" || q.XP != 235 {
				c.fail("bad register access")
			}
			save("salka", q.NPC)
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := c.f.woodStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.woodToken(i, n, k)) }
			switch {
			case i == woodRegister && n == 0:
				save("bed", s.Site)
				press(0)
				trialCheckpoint(p, dir)
			case i == woodRegister && n == 1:
				press(1 - homes)
				if c.f.progress(q) != 1 || c.f.Marks["retry:"+s.Site] != 1 {
					c.fail("wrong bed accepted")
				}
				press(homes)
			case i == woodThimble && n == 1:
				save("den", s.Site)
				card := c.f.pierCard(c.f.place(s.Site))
				if card == nil || len(card.Replies) != 1 || card.Replies[0].ID != "toll:"+s.Site+":leave" || c.f.menderWork(i, n, 0, s) {
					c.fail("searched guarded den")
				}
				press(0)
			case i == woodLodgingJob && n == 0:
				save("lease", s.Site)
				press(room)
				trialCheckpoint(p, dir)
				if c.v.Wood.Lodging != 0 || c.f.Marks[menderLease] != room+1 {
					c.fail("premature lodging")
				}
			default:
				press(0)
			}
			if c.f.progress(q) != n+1 || c.wipes > wipes {
				c.fail("lost mender step " + s.Site)
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		c.claim(q.ID)
		trialCheckpoint(p, dir)
		if i == woodRegister && (c.kills != kills || c.f.Progress.XP-xp != 235) {
			c.fail("unsafe register")
		}
		if i == woodThimble && c.kills != kills+1 {
			c.fail("missing spool thief")
		}
		c.t.Logf("Mender %s %s %.1fs XP %d kills %d low %d%%", label, q.ID, c.f.Elapsed-start, c.f.Progress.XP-xp, c.kills-kills, c.low)
	}
	stall, other := woodPrefix+"clinic", woodPrefix+"pantry"
	if room == 1 {
		stall, other = other, stall
	}
	save("stall", stall)
	if c.v.Wood.Lodging != room+1 || len(c.f.menderGoods(other)) > 0 {
		c.fail("wrong room")
	}
	goods := c.f.menderGoods(stall)
	if len(goods) != room+1 {
		c.fail("missing supplies")
	}
	for _, g := range goods {
		before, cash := c.f.count(g.ID), c.f.Gold
		verb := fmt.Sprintf(":buy:%s:%d:%d", g.ID, g.Price, cash)
		pierChoice(c, stall, verb)
		c.turn("reply:toll:" + stall + verb)
		trialCheckpoint(p, dir)
		if c.f.Gold != cash-g.Price || c.f.count(g.ID) != before+1 {
			c.fail("wrong charge " + g.ID)
		}
	}
}
