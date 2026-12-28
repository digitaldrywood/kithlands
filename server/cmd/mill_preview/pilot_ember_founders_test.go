package main

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestPilotEmberFounders(t *testing.T) {
	for _, id := range []string{"brin", "sol"} {
		t.Run(id, func(t *testing.T) {
			p := lessonFounder(t, id, "flame")
			p.report(id + " before Ember")
			pilotEmber(p.campaign)
			verifyLessonReturn(p, id, "hands")
		})
	}
}

func lessonFounder(t *testing.T, id, job string) *pilgrimage {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "lesson.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	start := f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	if !start.Creating || len(start.Party) != 0 {
		t.Fatal("expected blank roster")
	}
	c := &campaign{t: t, f: f, v: start, low: 100, walkQuests: true, dodgeWarnings: true}
	c.tick("create:" + id + ":" + job + ":Rowan")
	checkFounderInventory(t, c.v)
	if c.v.Level != 1 || f.hero(id).ClassID != job || f.currentClassLesson() != nil {
		c.fail("wrong starting class, level or lesson")
	}
	p := &pilgrimage{campaign: c, path: path}
	d := f.story(id)
	for range 160 {
		if c.v.Detour == nil {
			c.fail("missing errand " + id)
		}
		if c.v.Detour.Complete {
			break
		}
		switch {
		case c.v.Combat:
			c.fight()
		case f.pending != "" || f.gathering != "" || c.v.Remaining > 0:
			c.turn("")
		case c.v.Council != nil && c.v.Council.Brush:
			c.turn(brushReply(t, d, f.trail(d).next, c.v.Council))
		case c.v.Council != nil && c.v.Council.Quest == d.Detour.Name && len(c.v.Council.Replies) > 0:
			c.turn("reply:" + c.v.Council.Replies[0].ID)
		default:
			c.visit(puzzleStation(t, d, c.v))
		}
	}
	if !c.v.Detour.Complete {
		c.fail("unfinished errand " + id)
	}
	p.recruit(id)
	for _, quest := range []string{"letter", "watch"} {
		if c.v.Level >= 3 {
			break
		}
		c.patrolQuests(quest)
	}

	return p
}

func verifyLessonReturn(p *pilgrimage, id, slot string) {
	p.t.Helper()
	c := p.campaign
	q := c.f.currentClassLesson().Quest
	gear := c.f.PaidQuests[q.ID].GearID
	p.visit("camp")
	p.checkpoint(id + " after " + q.Name)
	if c.wipes != 0 || c.downs != 0 || len(c.v.Party) != 1 || !c.f.done(q.ID) || !slices.ContainsFunc(c.v.Inventory, func(g fieldItem) bool {
		return g.ID == gear && g.Equipped && g.OwnerID == id && g.Slot == slot
	}) {
		c.fail("unsafe return or lost " + slot)
	}
}
