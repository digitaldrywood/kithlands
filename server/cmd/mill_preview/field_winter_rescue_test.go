package main

import "fmt"

func pilotRescue(p *pilgrimage, nurse bool) {
	c := p.campaign
	start, xp := c.f.Elapsed, c.f.Progress.XP
	berth, bank := c.f.winterBerth(), c.f.rescueBank()
	pierChoice(c, berth, ":winter")
	c.acceptQuest("winter_rescue")
	first := 2
	if !nurse {
		first = 3
	}
	for trip := 0; trip < 2; trip++ {
		single := first ^ trip
		safe := c.f.Marks[safeKey]
		seat := fmt.Sprintf(":seat:%d:0:%d", safe, single)
		pierChoice(c, bank, seat)
		mask := 1 << single
		if trip == 0 {
			c.turn("reply:toll:" + bank + ":seat:0:0:0")
			c.turn("reply:toll:" + bank + fmt.Sprintf(":seat:0:%d:%d", mask, single^1))
			if c.f.Marks[aboardKey] != mask {
				c.fail("duplicate boarding or stranded pair")
			}
			pierChoice(c, bank, fmt.Sprintf(":clear:%d", mask))
			pierChoice(c, bank, seat)
			p.checkpoint("One aboard")
		}
		pierChoice(c, bank, fmt.Sprintf(":seat:%d:%d:%d", safe, mask, trip))
		mask |= 1 << trip
		pierChoice(c, bank, fmt.Sprintf(":cross:%d", mask))
		if !c.f.near(c.f.place(ternBow)) || c.f.Marks[safeKey] != safe {
			c.fail("credit before passenger check")
		}
		p.checkpoint("On the quay")
		pierChoice(c, rescueTent, fmt.Sprintf(":check:%d", mask))
		c.turn("reply:toll:" + rescueTent + fmt.Sprintf(":check:%d", mask))
		if c.f.progress(c.f.secondToll.rescue.Jobs[0]) != 3*(trip+1) {
			c.fail("rescue tally")
		}
	}
	c.visit("winter_pilot")
	c.claim("winter_rescue")
	c.acceptQuest("winter_bell")
	if c.utilityRow("winter_bell").Action != "use:"+ternBow {
		c.fail("missing outbound boat guide")
	}
	pierChoice(c, ternBow, ":winter")
	locker, _ := c.f.rescueTarget(1)
	c.visit(locker)
	line := c.f.secondToll.rescue.Purser
	if nurse {
		line = c.f.secondToll.rescue.Nurse
	}
	if c.v.Council == nil || c.v.Council.Question != line {
		c.fail("passenger history lost")
	}
	pierChoice(c, locker, ":take")
	if c.utilityRow("winter_bell").Action != "use:"+berth {
		c.fail("missing return boat guide")
	}
	pierChoice(c, berth, ":winter")
	pierChoice(c, rescueTent, ":four")
	if c.f.progress(c.f.secondToll.rescue.Jobs[1]) != 1 {
		c.fail("wrong bell count")
	}
	pierChoice(c, rescueTent, ":six")
	c.visit("winter_pilot")
	c.claim("winter_bell")
	p.checkpoint("Six strokes")
	pierChoice(c, ternBow, ":rescue")
	if !c.f.near(c.f.place(bank)) {
		c.fail("wrong dark landing")
	}
	pierChoice(c, bank, ":return")
	if !c.f.near(c.f.place(ternBow)) {
		c.fail("wrong return")
	}
	c.t.Logf("Tern rescue %s %.1fs XP %d to %d downs %d", bank, c.f.Elapsed-start, xp, c.f.Progress.XP, c.downs)
}
