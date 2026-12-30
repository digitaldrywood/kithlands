package main

import (
	"fmt"
	"strings"
	"testing"
)

func pilotDispute(p *pilgrimage, index int, rethink bool) {
	c := p.campaign
	j := c.f.secondToll.mint.Jobs[4]
	d := c.f.secondToll.mint.Dispute
	q := j.Quest
	pan := j.Steps[1].Site
	wheel := d.Wheel.Site
	start := c.f.Elapsed
	pierChoice(c, pan, ":dispute:open")
	mintGuide(p, q.ID, wheel, true)
	pierChoice(c, wheel, ":dispute:1:0:0")
	c.turn("reply:toll:" + wheel + ":dispute:1:0:0")
	if c.f.Marks[disputeTooth] != 3 {
		c.fail("stale wheel movement")
	}
	p.checkpoint("Half tally")
	pierChoice(c, wheel, ":dispute:1:3:0")
	pierChoice(c, wheel, ":dispute:1:6:1")
	if c.f.Marks[disputeStage] != hearClaim || c.v.Council == nil || c.v.Council.Clue != d.Hearing.Line {
		c.fail("missing testimony")
	}
	p.checkpoint("Imrie at the wheel")
	if rethink {
		pierChoice(c, wheel, fmt.Sprintf(":dispute:2:0:%d", 1-index))
		pierChoice(c, d.Routes[1-index].Proof.Site, ":dispute:back")
		mintGuide(p, q.ID, wheel, true)
	}
	r := d.Routes[index]
	pierChoice(c, wheel, fmt.Sprintf(":dispute:2:0:%d", index))
	mintGuide(p, q.ID, r.Proof.Site, true)
	wrong := fmt.Sprintf(":dispute:%d:0:%d", checkClaim+index, 1-r.Proof.Correct)
	pierChoice(c, r.Proof.Site, wrong)
	if c.f.disputeOutcome() != nil || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, r.Proof.Retry) {
		c.fail("no proof retry")
	}
	gold, xp := c.f.Gold, c.f.Progress.XP
	pierChoice(c, r.Proof.Site, fmt.Sprintf(":dispute:%d:0:%d", checkClaim+index, r.Proof.Correct))
	p.checkpoint("Signed proof")
	mintGuide(p, q.ID, pan, true)
	if c.f.disputeOutcome() == nil || c.f.disputeOutcome().Ride != r.Ride || c.f.progress(q) != 1 || c.f.Gold != gold || c.f.Progress.XP != xp {
		c.fail("incorrect, paid or lost settlement")
	}
	c.t.Logf("Tally route %d %.1fs XP %d gold %d", index, c.f.Elapsed-start, xp, gold)
}

func TestBackPayDispute(t *testing.T) {
	for index := 0; index < 2; index++ {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			p := mintPilot(t, index == 1)
			c := p.campaign
			d := c.f.secondToll.mint
			j := d.Jobs[4]
			q := j.Quest
			f := c.f
			for _, a := range d.Jobs[:3] {
				f.questItem("done:"+a.Quest.ID, 1)
			}
			f.questItem("mint:wheel", 1)
			f.prepareMint()
			f.warpInFormation(f.place(q.NPC).point)
			c.tick("")
			c.acceptQuest(q.ID)
			pierChoice(c, j.Steps[0].Site, fmt.Sprintf(":0:%d", index))
			p.checkpoint("Pay window")
			pilotDispute(p, index, index == 1)
			c.visit(j.Steps[1].Site)
			gold, xp, gift := c.f.Gold, c.f.Progress.XP, c.f.count(d.Salvage[index])
			pan := j.Steps[1].Site
			pierChoice(c, pan, ":1:0")
			c.turn("reply:toll:" + pan + ":1:0")
			c.visit(q.NPC)
			c.claim(q.ID)
			p.checkpoint("Paid in full")
			if !c.f.done(q.ID) || c.f.Gold != gold+q.Gold || c.f.Progress.XP != xp+q.XP || c.f.count(d.Salvage[index]) != gift+1 {
				c.fail("changed outcome or duplicate payment")
			}
			r := d.Dispute.Routes[index]
			p.visit(mintReturn)
			notice := r.Receipt + " " + fmt.Sprintf(d.Order.Lead, d.Order.Price, c.f.material(d.Order.Item).Name)
			if c.v.Council == nil || c.v.Council.Clue != notice {
				c.fail("missing cage notice")
			}
			pierChoice(c, j.Steps[0].Site, ":dispute:ride")
			if !c.f.near(c.f.place(r.Destination)) {
				c.fail("missing ride")
			}
		})
	}
}
