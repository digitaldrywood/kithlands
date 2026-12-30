package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func shelfListed(f *fieldSession, id string) bool {
	return slices.ContainsFunc(f.shelfBook(nil), func(q questDef) bool { return q.ID == id })
}

func TestShelfLevels(t *testing.T) {
	for _, dir := range []string{fieldShared, trialBandDir(t), frontierBandDir(t)} {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		d := &f.secondToll.shelf
		limit := len(f.rules.Levels)
		if limit < 20 {
			if len(d.Jobs) != 0 || len(f.shelfBook(nil)) != 0 {
				t.Fatal("early Shelf access")
			}
			continue
		}
		levels := frontierBands(t)[1].levels
		for i, j := range d.Jobs {
			q := j.Quest
			if q.Level != min(limit, levels[i]) {
				t.Fatal(q.ID, q.Level)
			}
		}
		if d.Pump.Quest.Level != 20 || d.Tow.Quest.Level != min(limit, 23) {
			t.Fatal("trade levels")
		}
		guards := 0
		for i, p := range f.world.Patrols {
			if !f.inShelf(p.point) {
				continue
			}
			guards++
			if f.Foes[i].Level != p.Level || p.Level != min(limit, d.Frontier.Patrols[p.ID]) {
				t.Fatal(p.ID, p.Level)
			}
		}
		if guards != 18 {
			t.Fatal("guard count", guards)
		}
		f.Marks = map[string]int{"done:" + shelfWatch: 1}
		f.Progress.XP = f.rules.Levels[19]
		if !shelfListed(f, "shelf_wick") || !shelfListed(f, shelfPump) || shelfListed(f, "shelf_trace") != (limit == 20) {
			t.Fatal("wrong opening", limit)
		}
		if limit == 20 {
			continue
		}
		f.Marks["accepted:shelf_trace"] = 1
		if !shelfListed(f, "shelf_trace") || shelfListed(f, "shelf_weir") {
			t.Fatal("lost legacy order or leaked new offer")
		}
		for _, r := range []struct {
			id    string
			level int
		}{{"shelf_weir", 21}, {"shelf_bowls", 22}, {shelfWhale, 23}, {shelfKnock, 23}} {
			f.Progress.XP = f.rules.Levels[r.level-1] - 1
			if shelfListed(f, r.id) {
				t.Fatal("early", r.id)
			}
			f.Progress.XP++
			if !shelfListed(f, r.id) {
				t.Fatal("late", r.id)
			}
		}
	}
}

func TestEarnedShelfLevels(t *testing.T) {
	root := os.Getenv("KITHLANDS_SHELF_CAMPAIGN")
	if root == "" {
		t.Skip("requires earned solo-home.json and active-home.json Lightship returns")
	}
	dir := frontierBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-home.json"), "levels-"+name)
			c := p.campaign
			f := c.f
			if !f.done("shoal_light") || f.done("shelf_parallax") || c.v.Level != 20 || f.Progress.Size != 1+side*2 {
				c.fail("expected earned Lightship return")
			}
			start, xp := f.Elapsed, f.Progress.XP
			p.continuous = true
			p.route("salt_out")
			pilotShelf(p, dir, side)
			if !shelfListed(f, shelfPump) || !shelfListed(f, "shelf_wick") || shelfListed(f, "shelf_trace") != (f.activeLevel() >= 21) {
				c.fail("wrong trade opening")
			}
			pierChoice(c, shelfSail, ":cross")
			j := f.secondToll.shelf.Jobs[yardFirst]
			q := j.Quest
			p.visit(q.NPC)
			c.acceptQuest(q.ID)
			for n := range j.Steps {
				s := f.shelfStep(yardFirst, n)
				mintGuide(p, q.ID, s.Site, true)
				pierChoice(c, s.Site, ":"+f.shelfToken(yardFirst, n)+fmt.Sprint(s.Correct))
			}
			c.visit(q.NPC)
			c.claim(q.ID)
			if c.f != f || c.wipes != 0 || !f.done(q.ID) || f.PaidQuests[q.ID].XP != q.XP {
				c.fail("lost first trade payment")
			}
			t.Logf("Shelf %s %.1fs, %d kills, %d downs, low %d%%, XP %d to %d, level %d, next threshold %d", name, f.Elapsed-start, c.kills, c.downs, c.low, xp, f.Progress.XP, f.level(), f.nextLevelXP())
			save("wick")
			p.continuous = false
			trialCheckpoint(p, dir)
			if !c.f.done(shelfWatch) || !c.f.done(q.ID) || shelfListed(c.f, "shelf_print") != (c.f.activeLevel() >= 21) {
				c.fail("wrong trade resumption")
			}
		})
	}
}
