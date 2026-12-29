package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func linePilot(t *testing.T, team bool) *pilgrimage {
	mk := fresh
	if team {
		mk = marchingTrio
	}
	f := mk(t)
	f.openSchool()
	d := f.secondToll.line
	f.awardXP(f.rules.Levels[7] - 1 - f.Progress.XP)
	f.warpInFormation(f.place(d.Quest.NPC).point)
	if len(f.lineBook(nil)) != 0 {
		t.Fatal("early offer")
	}
	f.questItem("done:"+d.Quest.After, 1)
	if len(f.lineBook(nil)) != 0 {
		t.Fatal("early level")
	}
	f.awardXP(1)
	f.rest(&f.Progress)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	return &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "line.json")}
}

func pilotHandline(p *pilgrimage, route int) {
	c := p.campaign
	d := c.f.secondToll.line
	q := d.Quest
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	c.acceptQuest(q.ID)
	pierChoice(c, q.To, fmt.Sprintf(":%d", route))
	for n := 1; n < q.Goal; n++ {
		s := d.post(route, n)
		row := c.utilityRow(q.ID)
		if row.Action != "use:"+s.ID || !strings.Contains(row.Objective, s.Name) || c.v.Handline == nil || c.v.Handline.Left <= 0 || c.v.Handline.Tied != n-1 {
			c.fail("lost handline " + row.Objective)
		}
		if n == 2 {
			p.checkpoint("First knot")
		}
		c.visit(s.ID)
		if c.f.Marks[rimeSlack] == 0 {
			pierChoice(c, d.post(route, n-1).ID, ":rewind")
			c.visit(s.ID)
		}
		if c.v.Council == nil || len(c.v.Council.Replies) != 1 || c.v.Handline.Left <= 0 {
			c.fail("cannot tie at " + s.Name)
		}
		c.t.Logf("Span %s %.1fm left", s.Name, c.v.Handline.Left)
		c.turn("reply:" + c.v.Council.Replies[0].ID)
	}
	if c.f.progress(q) != q.Goal || c.v.Handline.Left != 0 || c.v.Handline.Tied != 3 {
		c.fail("unsecured line")
	}
	c.visit(q.NPC)
	road := d.Routes[route-1]
	held := c.f.count(road.Gift)
	before := c.f.Progress.XP
	c.claim(q.ID)
	if c.f.Progress.XP-before != q.XP || c.f.count(road.Gift) != held+2 || c.f.questAction("quest:"+q.ID) || c.wipes != wipes {
		c.fail("wrong handline payout")
	}
	p.checkpoint("Hospice road")
	if !strings.Contains(c.f.PaidQuests[q.ID].Loot, c.f.material(road.Gift).Name) {
		c.fail("wrong line receipt")
	}
	if c.v.Handline == nil || !c.v.Handline.Paid || c.v.Handline.Route != route || c.f.count(road.Gift) != held+2 {
		c.fail("lost road")
	}
	c.t.Logf("Handline route%d team%d %.1fs XP%d→%d kills%d", route, c.f.Progress.Size, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills)
}

func TestRimeLine(t *testing.T) {
	for _, r := range []int{1, 2} {
		for _, team := range []bool{false, true} {
			t.Run(fmt.Sprint(r, team), func(t *testing.T) { pilotHandline(linePilot(t, team), r) })
		}
	}
}

func TestRimeLineRecovery(t *testing.T) {
	p := linePilot(t, false)
	c := p.campaign
	d := c.f.secondToll.line
	q := d.Quest
	c.acceptQuest(q.ID)
	pierChoice(c, q.To, ":2")
	c.input(fieldCommand{DX: -1})
	c.input(fieldCommand{})
	left := c.v.Handline.Left
	if left <= 0 || left >= float64(d.Routes[1].Lengths[0]) {
		t.Fatal("no rope spent", left)
	}
	p.checkpoint("Loose rope")
	if c.v.Handline.Left != left {
		t.Fatal("rope reset")
	}
	pin := d.post(2, 1)
	pierChoice(c, pin.ID, ":tie")
	c.visit(q.To)
	if c.f.Marks[rimeSlack] > 0 {
		c.visit(q.NPC)
		c.visit(q.To)
	}
	row := c.utilityRow(q.ID)
	if row.Action != "use:"+pin.ID || !strings.Contains(row.Objective, "Rewind") || c.v.Handline.Left != 0 {
		t.Fatal("no retry", row.Objective, c.v.Handline)
	}
	pierChoice(c, pin.ID, ":rewind")
	if c.v.Handline.Tied != 1 || c.v.Handline.Left <= 0 {
		t.Fatal("lost first pin")
	}
	f := c.f
	f.graveyards = true
	f.hurt(f.foe("rime_pack2"), 0, 5000, true)
	if !f.departed() || f.Marks[rimeSlack] != 0 {
		t.Fatal("failed to drop line", f.anchor(), f.Progress.HP, f.Progress.Message, f.Marks[rimeSlack])
	}
	f = reloadOrders(t, f)
	f.graveyards = true
	if !f.departed() || f.progress(q) != 2 || f.Marks[rimeRoute] != 2 {
		t.Fatal("lost trail")
	}
	pulse(f, fieldCommand{Action: "recovery:revive"})
	if f.anchor().dist(f.place("rime_camp").point) > 1 {
		t.Fatal("wrong hospice", f.anchor())
	}
	use(t, f, pin.ID)
	f.reply("reply:toll:" + pin.ID + ":rewind")
	if f.Marks[rimeSlack] <= 0 || f.Marks[q.Event] != 2 {
		t.Fatal("cannot resume", f.Progress.Message)
	}
}

func TestRimeLineProgress(t *testing.T) {
	f := fresh(t)
	d := f.secondToll.line
	for _, m := range []map[string]int{
		{rimeRoute: 3, d.Quest.Event: 2},
		{rimeRoute: 1, d.Quest.Event: 5},
		{rimeRoute: 1, d.Quest.Event: 4, rimeSlack: 1},
		{rimeRoute: 2, d.Quest.Event: 1, rimeSlack: 999999},
		{rimeSlack: 1},
	} {
		if d.validateMarks(m) == nil {
			t.Fatal("accepted invalid line", m)
		}
	}
	f.Marks = map[string]int{rimeRoute: 1, d.Quest.Event: 1, rimeSlack: 5000}
	f.setHandPosition()
	f.Marks[rimeHandX] += 1000
	f.dirty = false
	f.walkLine()
	if f.dirty || f.Marks[rimeSlack] != 4000 {
		t.Fatal("walking should use regular autosave", f.Marks[rimeSlack])
	}
}

func TestRimeLineSplice(t *testing.T) {
	p := linePilot(t, false)
	d := p.f.secondToll.line
	q := d.Quest
	p.f.Marks["haul:"+q.After] = 2
	wick := p.f.secondToll.cargo.Jobs[2].Quest
	p.f.questReceipt(wick.ID, wick.Name, 47, wick.Gold, "Two wild sage", "", "")
	xp := p.f.Progress.XP
	p.checkpoint("Original full bolt receipt")
	if p.f.PaidQuests[wick.ID].XP != 47 || p.f.questAction("quest:"+wick.ID) || p.f.Progress.XP != xp {
		t.Fatal("changed prior hand-in")
	}
	p.acceptQuest(q.ID)
	pierChoice(p.campaign, q.To, ":1")
	p.checkpoint("Saved linen")
	if p.v.Handline == nil || p.v.Handline.Left != 26 {
		t.Fatal("missing spare linen", p.v.Handline)
	}
	p.input(fieldCommand{DX: -1})
	p.input(fieldCommand{})
	pierChoice(p.campaign, q.To, ":rewind")
	if p.v.Handline.Left != 26 {
		t.Fatal("wrong rewind length", p.v.Handline)
	}
	delete(p.f.Marks, "haul:"+q.After)
	if d.validateMarks(p.f.Marks) == nil {
		t.Fatal("extra linen without full bolt")
	}
}
