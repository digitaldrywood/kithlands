package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedUpperShelf(t *testing.T) {
	root := os.Getenv("KITHLANDS_UPPER_SHELF")
	if root == "" {
		t.Skip("requires solo-level24.json and active-level24.json earned at the house cart")
	}
	dir := frontierBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			g, _ := frontierGame(t, dir)
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-level24.json"), "upper-"+name)
			c := p.campaign
			if c.f.Progress.Size != 1+2*side {
				c.fail("expected first Basin transfer")
			}
			p.continuous = true
			pilotUpperShelfRun(p, dir, side, save)
			p.continuous = false
			trialCheckpoint(p, dir)
			if c.f.level() < 26 || !c.f.done(shelfPost) || !c.f.done(shelfBell) || !c.f.done(tallowFinished) {
				c.fail("lost upper Shelf results")
			}
		})
	}
}

func pilotUpperShelf(p *pilgrimage, dir string, side int) {
	p.t.Helper()
	pilotUpperShelfRun(p, dir, side, func(string) {})
}

func pilotUpperShelfRun(p *pilgrimage, dir string, side int, save func(string)) {
	p.t.Helper()
	f, c := p.f, p.campaign
	if !p.continuous || f.level() < 24 || !f.near(f.place(woodHome)) || !f.done("shelf_stays") || f.done("basin_fry") || f.done("shelf_reply") {
		c.fail("expected uninterrupted first Basin transfer")
	}
	name := []string{"solo", "active"}[side]
	walk, combat, pulls, kills, downs, wipes := c.travel, c.combat, c.encounters, c.kills, c.downs, c.wipes
	previous := c.collectNearby
	defer func() { c.collectNearby = previous }()
	c.collectNearby = true
	start, xp := f.Elapsed, f.Progress.XP
	old := make(map[string]bool)
	for id := range f.PaidQuests {
		old[id] = true
	}
	report := func(stop string) {
		jobs, paid := 0, 0
		for id, r := range f.PaidQuests {
			if !old[id] {
				jobs++
				paid += r.XP
			}
		}
		c.t.Logf("%s L%d XP %d (+%d from %d jobs, +%d other), next %d, %.1fs elapsed, %.1fs walking, %.1fs combat, %d fights, %d kills, %d downs, low %d%%", stop, f.level(), f.Progress.XP, paid, jobs, f.Progress.XP-xp-paid, f.nextLevelXP()-f.Progress.XP, f.Elapsed-start, float64(c.travel-walk)*fieldPulse.Seconds(), float64(c.combat-combat)*fieldPulse.Seconds(), c.encounters-pulls, c.kills-kills, c.downs-downs, c.low)
	}
	if !f.done("wood_spout") {
		q := f.secondToll.wood.Jobs[10].Quest
		c.acceptQuest(q.ID)
		for n := range q.Goal {
			s := f.woodStep(10, n)
			mintGuide(p, q.ID, s.Site, true)
			k := s.Correct
			if n == 1 {
				k = side
			}
			pierChoice(c, s.Site, ":"+f.woodToken(10, n, k))
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	report("spout")
	pierChoice(c, woodHome, ":punt")
	c.turn("pin:auto")
	pilotBasinUntil(p, dir, name, side, 0, false, basinGrist)
	report("march")
	pierChoice(c, basinBack, ":return")
	pierChoice(c, woodHome, ":cross")
	pierChoice(c, shelfSail, ":cross")
	c.visit("shelf_inn")
	save("quay")
	pilotDecoyCharts(p, dir, side, save)
	report("decoy")
	pilotWhale(p, dir, 1, side, "")
	upperShelfJob(p, 6, side)
	report("reply")
	save("reply")
	if f.level() < 25 {
		c.fail("not ready for the bell")
	}
	c.visit("shelf_hut")
	upperShelfJob(p, 7, side)
	save("bell")
	pilotPostLetters(p, dir, side, save, func() { upperShelfJob(p, yardStall, side) })
	report("yard")
	save("yard")
	pierChoice(c, shelfBack, ":punt")
	next := pilotBasinRescue(p, dir, name, side, save)
	if next == basinRelief {
		c.visit(basinBack)
		if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, f.secondToll.wood.Jobs[15].Quest.Name) {
			c.fail("missing transfer to Orren")
		}
		save("transfer")
		replyPier(c, basinBack, ":return")
		pierChoice(c, shelfBack, ":cross")
		pierChoice(c, woodCart, ":cross")
		pilotGarthBatch(p, side)
		pierChoice(c, woodHome, ":punt")
		if f.level() >= 26 {
			pilotBasinCrossing(p, dir, name, side, basinRelief)
			next = basinTow
		}
	}
	report("rescue")
	if next != basinTow || f.level() < 26 || !f.done("basin_relief") || f.done("basin_jaw") || c.wipes > wipes || f != c.f {
		c.fail("failed to reach 26 on two shores")
	}
	save("level26")
}

func upperShelfJob(p *pilgrimage, i, side int) {
	c, f := p.campaign, p.f
	q := f.secondToll.shelf.Jobs[i].Quest
	c.acceptQuest(q.ID)
	for n := range q.Goal {
		s := f.shelfStep(i, n)
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, ":"+f.shelfToken(i, n)+fmt.Sprint(k)) }
		switch {
		case i == 6 && n == 0:
			call := f.shelfCall()
			for a := range call {
				press(call[len(call)-1-a])
			}
		case i == 6 && n == 1:
			c.visit(s.Site)
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, f.secondToll.shelf.Errands.Dam) {
				c.fail("missing dam lead")
			}
			replyPier(c, s.Site, ":"+f.shelfToken(i, n)+fmt.Sprint(s.Correct))
		case i == 7 && n == 1 || i == yardStall && n == 0:
			press(side)
		default:
			press(s.Correct)
		}
		if f.progress(q) != n+1 {
			c.fail("lost step " + s.Site)
		}
	}
	if i == 6 {
		upperShelfJob(p, mereRace-1, side)
	}
	c.visit(q.NPC)
	if q.ID == shelfBell {
		c.tick("talk:" + q.ID)
		card := c.v.Council
		if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
			c.fail("no bell choice")
		}
		c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[side].ID)
		uid := f.PaidQuests[q.ID].GearID
		if uid == "" {
			c.fail("missing bell pendant")
		}
		c.turn("equip:" + uid)
	} else {
		c.claim(q.ID)
	}
	if !f.done(q.ID) || f.PaidQuests[q.ID].XP != q.XP {
		c.fail("lost payment " + q.ID)
	}
}
