package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEarnedBasinNavigation(t *testing.T) {
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, name := range []string{"LIGHT-arrival", "solo-level24", "active-level24"} {
		t.Run(name, func(t *testing.T) {
			root := os.Getenv("KITHLANDS_BASIN_TIERS")
			wood := name != "LIGHT-arrival"
			if wood {
				root = os.Getenv("KITHLANDS_BASIN_WOOD")
			}
			if root == "" {
				t.Skip("requires an earned Basin entry from the Shelf or Wood")
			}
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+".json"), name)
			c, f := p.campaign, p.f
			p.continuous = true
			c.collectNearby = true
			c.pressure = &partyPressure{}
			side := 1
			if name == "solo-level24" {
				side = 0
			}
			if f.Progress.Size != 1+2*side || !f.basinAccess() || f.done("basin_fry") || f.Marks["accepted:basin_fry"] != 0 {
				t.Fatal("need a first Basin visit")
			}
			if wood {
				if f.level() != 24 || !f.done("wood_line") || !f.near(f.place(woodHome)) {
					t.Fatal("expected level 24 at the Wood punt")
				}
				pierChoice(c, woodHome, ":punt")
			} else if f.level() != 25 || !f.done(shelfWatch) || f.TrialReserveID != "" {
				t.Fatal("expected a native level 25 team")
			}
			if !f.inBasin(f.anchor()) {
				t.Fatal("missed Basin landing")
			}
			start := f.Progress.XP
			c.turn("pin:auto")
			pilotBasinUntil(p, dir, name, side, 0, false, basinGrist)
			next := basinGrist
			if f.level() >= 25 {
				next = pilotBasinRescue(p, dir, name, side, save)
			}
			if c.wipes != 0 || c.f != f || f.done("basin_jaw") || f.Marks[basinTrap] != 0 || f.foe(basinWeirjaw) != nil {
				c.fail("lost non-elite path")
			}
			credited := 0
			for i, j := range f.secondToll.basin.Jobs[:next] {
				if i == basinBounty {
					continue
				}
				if !f.done(j.Quest.ID) {
					c.fail("missing credit " + j.Quest.ID)
				}
				credited += f.PaidQuests[j.Quest.ID].XP
			}
			if credited <= 0 || f.Progress.XP-start < credited {
				c.fail("inconsistent XP")
			}
			q := f.secondToll.basin.Jobs[next].Quest
			unlocked := slices.ContainsFunc(f.basinBook(nil), func(v questDef) bool { return v.ID == q.ID })
			if unlocked != (f.level() >= q.Level) {
				c.fail("incorrect eligibility " + q.ID)
			}
			t.Logf("L%d XP %d to %d, hand-ins %d, other %d, next %s L%d gap %d", f.level(), start, f.Progress.XP, credited, f.Progress.XP-start-credited, q.ID, q.Level, max(0, f.rules.Levels[q.Level-1]-f.Progress.XP))
			reportPassage(t, "Basin route", c)
			save("stop")
			p.continuous = false
			trialCheckpoint(p, dir)
			c.visit(basinBack)
			if c.v.Council == nil {
				c.fail("missing return boat")
			}
			line := c.v.Council.Clue
			if !unlocked && (next == basinGrist || next == basinRelief) && !strings.Contains(line, fmt.Sprint(q.Level)) {
				c.fail("missing return level " + line)
			}
			save("lead")
			replyPier(c, basinBack, ":return")
			if c.f.inBasin(c.f.anchor()) {
				c.fail("no ride back")
			}
			if !wood && next == basinRelief {
				d := &c.f.secondToll.basin
				j := c.f.secondToll.shelf.Jobs[netBowls]
				if !strings.Contains(line, j.Quest.Name) || !strings.Contains(line, d.Boat.Sheltered[side]) || c.f.Marks[basinRescued] != side+1 {
					c.fail("lost rescue lead " + line)
				}
				p.continuous = true
				c.acceptQuest(j.Quest.ID)
				for n := range j.Steps {
					s := c.f.shelfStep(netBowls, n)
					mintGuide(p, j.Quest.ID, s.Site, true)
					pierChoice(c, s.Site, ":"+c.f.shelfToken(netBowls, n)+fmt.Sprint(s.Correct))
				}
				c.visit(j.Quest.NPC)
				c.claim(j.Quest.ID)
				if c.f.level() < q.Level {
					c.fail("insufficient shore work")
				}
				pierChoice(c, shelfBack, ":punt")
				if c.f.Marks[basinRescued] != side+1 || c.f.basinShoreLead(basinRelief) != "" {
					c.fail("lost patient or stale advice")
				}
				pilotBasinCrossing(p, dir, name, side, basinRelief)
				if !c.f.done(q.ID) || c.f.Marks[basinRescued] != 3 || c.f.done("basin_jaw") || c.wipes != 0 {
					c.fail("lost second crossing")
				}
				save("relief")
				reportPassage(t, "Both families after shore lead", c)
				p.continuous = false
				trialCheckpoint(p, dir)
				pierChoice(c, basinBack, ":return")
			}
		})
	}
}

func pilotBasinRescue(p *pilgrimage, dir, name string, side int, save func(string)) int {
	pilotBasinLeg(p, dir, name, side, 0, false, basinGrist, basinBounty)
	c := p.campaign
	for _, i := range []int{basinWrap, basinBoat, basinRelief} {
		j := c.f.secondToll.basin.Jobs[i]
		q := j.Quest
		if c.f.level() < q.Level {
			return i
		}
		pilotBasinCrossing(p, dir, name, side, i)
		if save != nil {
			save(q.ID)
		}
	}
	return basinTow
}

func pilotBasinCrossing(p *pilgrimage, dir, name string, side, i int) {
	c := p.campaign
	j := c.f.secondToll.basin.Jobs[i]
	q := j.Quest
	c.acceptQuest(q.ID)
	for n := range j.Steps {
		s := c.f.basinStep(i, n)
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", i, n, k)) }
		if i == basinWrap {
			press(s.Correct)
		} else {
			pilotBoat(p, dir, name, i, n, side, s, press)
		}
		if c.f.progress(q) != n+1 {
			c.fail("lost rescue step " + s.Site)
		}
	}
	mintGuide(p, q.ID, q.NPC, true)
	c.visit(q.NPC)
	c.claim(q.ID)
}
