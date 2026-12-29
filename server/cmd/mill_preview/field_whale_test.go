package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCarvedWhale(t *testing.T) {
	dir := trialBandDir(t)
	for first := range 2 {
		t.Run(fmt.Sprint(first), func(t *testing.T) {
			g := testGame(t)
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.warpInFormation(f.place(woodCart).point)
			f.questItem("done:"+diveFinal, 1)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:"+shelfWatch, 1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "whale.json")}
			if c.v.WhaleView != nil {
				c.fail("whale outside home regions")
			}
			for _, side := range []int{first, 1 - first} {
				pierChoice(c, []string{woodCart, shelfSail}[side], ":cross")
				pilotWhale(p, dir, side, first, "")
				if side == first {
					pierChoice(c, []string{woodHome, shelfBack}[side], ":cross")
					if c.v.WhaleView != nil {
						c.fail("whale on coast")
					}
				}
			}
			whaleReunion(p, dir, 1-first, first, "")
		})
	}
}

func TestEarnedWhale(t *testing.T) {
	dir := trialBandDir(t)
	for first, key := range []string{"KITHLANDS_WHALE_WOOD", "KITHLANDS_WHALE_SHELF"} {
		t.Run(key, func(t *testing.T) {
			src := os.Getenv(key)
			if src == "" {
				t.Skip("set " + key + " to a trial save after the house cart return or the watch handoff")
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, src)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, budget: &journeyBudget{}}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "whale.json"), trialDir: dir}
			start, xp := c.f.Elapsed, c.f.Progress.XP
			label := fmt.Sprint(first)
			if first == 0 {
				pierChoice(c, woodCart, ":cross")
			}
			pilotWhale(p, dir, first, first, label)
			if first == 0 {
				pierChoice(c, woodHome, ":cross")
				pilotShelf(p, dir, 1)
				pierChoice(c, shelfSail, ":cross")
			} else {
				pierChoice(c, shelfBack, ":cross")
				pilotWood(p, dir, 0, c.f.woodIndex())
				pierChoice(c, woodCart, ":cross")
			}
			pilotWhale(p, dir, 1-first, first, label)
			whaleReunion(p, dir, 1-first, first, label)
			t.Logf("Joined %d %.1fs XP %d to %d kills %d wipes %d", first, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills, c.wipes)
		})
	}
}

func pilotWhale(p *pilgrimage, dir string, side, opening int, label string) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	j := []coalJob{c.f.secondToll.wood.Jobs[whaleIndex], c.f.secondToll.shelf.Jobs[whaleIndex]}[side]
	q := j.Quest
	host := j.Steps[0].Site
	mark := []string{woodWhaleMark, shelfWhaleMark}[side]
	if c.f.done(q.ID) || c.f.Marks[mark] != 0 {
		c.fail("duplicate whale")
	}
	c.acceptQuest(q.ID)
	for n := range j.Steps {
		mintGuide(p, q.ID, host, true)
		if n == 0 {
			if label != "" {
				at := c.f.place(host).point
				at.Z += 3
				yardFixture(c, host+label, at)
			}
			c.visit(host)
		}
		card := c.v.Council
		s := c.f.whaleStep(j, n)
		if card == nil || card.Clue != s.Line || len(card.Replies) != len(s.Choices) {
			c.fail("no interview " + host)
		}
		k := 0
		if n == 0 {
			k = opening
		}
		verb := "reply:" + card.Replies[k].ID
		c.turn(verb)
		c.turn(verb)
		if c.f.progress(q) != n+1 {
			c.fail("replayed question")
		}
		if n == 0 {
			trialCheckpoint(p, dir)
			c.visit(host)
		}
	}
	trialCheckpoint(p, dir)
	if c.f.Marks[mark] != 1 || c.v.WhaleView == nil || c.v.WhaleHome != 0 || side == 0 && !c.v.WhaleHead || side == 1 && !c.v.WhaleTail {
		c.fail("lost carving")
	}
	mintGuide(p, q.ID, q.NPC, true)
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if c.f.Progress.XP != xp+q.XP || c.kills != kills {
		c.fail("whale reward")
	}
	c.t.Logf("Message %s %.1fs XP %d", q.ID, c.f.Elapsed-start, c.f.Progress.XP-xp)
}

func whaleReunion(p *pilgrimage, dir string, side, home int, label string) {
	c := p.campaign
	host := []string{woodCarver, shelfCarver}[side]
	xp, gold := c.f.Progress.XP, c.f.Gold
	c.visit(host)
	if card := c.v.Council; card == nil || len(card.Replies) != 2 || !c.v.WhaleHead || !c.v.WhaleTail {
		c.fail("missing invitation")
	}
	c.turn("reply:" + c.v.Council.Dismiss)
	if c.f.Marks[whaleAddress] != 0 {
		c.fail("forced reunion")
	}
	trialCheckpoint(p, dir)
	c.visit(host)
	if label != "" {
		yardFixture(c, "join"+label, c.f.anchor())
	}
	choices := c.v.Council.Replies
	c.turn("reply:" + choices[home].ID)
	c.turn("reply:" + choices[1-home].ID)
	trialCheckpoint(p, dir)
	if c.v.WhaleHome != home+1 || c.f.Progress.XP != xp || c.f.Gold != gold {
		c.fail("repeated whale reward")
	}
	pierChoice(c, []string{woodHome, shelfBack}[side], ":cross")
	pierChoice(c, []string{woodCart, shelfSail}[1-side], ":cross")
	trialCheckpoint(p, dir)
	other := []string{woodCarver, shelfCarver}[1-side]
	c.visit(other)
	if c.v.WhaleHome != home+1 || c.v.Council == nil || len(c.v.Council.Replies) != 1 {
		c.fail("missing reunion")
	}
	if label != "" {
		at := c.f.place(other).point
		at.Z += 3
		yardFixture(c, "reunion"+label, at)
	}
}
