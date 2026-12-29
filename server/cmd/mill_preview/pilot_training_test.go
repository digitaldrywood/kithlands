package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type founderTraining struct {
	dir               string
	earned, ready     float64
	xp, level, points int
	hint              string
}

func (m *founderTraining) observe(c *campaign, v fieldFrame) {
	if m.ready > 0 {
		return
	}
	for _, h := range v.Roster {
		if h.ID != c.f.Founder || h.Talents == nil || h.Talents.Available == 0 {
			continue
		}
		book := h.Talents
		if !book.AtCamp && c.f.Home != nil {
			origin := c.f.story(h.ID)
			if !strings.Contains(book.TrainingHint, origin.chapterTitle(c.f.Chapters[h.ID])) || book.Choices[0].Action != "" {
				c.t.Fatal("opening story must identify training delay", book.TrainingHint)
			}
		}
		if m.earned == 0 {
			m.earned, m.xp, m.level, m.hint = c.f.Elapsed, book.XP, v.Level, book.TrainingHint
			if err := c.f.save(filepath.Join(m.dir, "earned.json")); err != nil {
				c.t.Fatal(err)
			}
		}
		if book.AtCamp && book.Choices[0].Action != "" {
			m.ready, m.points = c.f.Elapsed, book.Available
			if err := c.f.save(filepath.Join(m.dir, "camp.json")); err != nil {
				c.t.Fatal(err)
			}
		}
		return
	}
}

func TestFounderTraining(t *testing.T) {
	dir := os.Getenv("KITHLANDS_ORIGIN_TRAINING")
	if dir == "" {
		t.Skip("set KITHLANDS_ORIGIN_TRAINING to an empty proof directory")
	}
	for _, h := range fresh(t).heroes {
		for _, route := range []string{"story", "errand"} {
			t.Run(h.ID+"/"+route, func(t *testing.T) {
				m := &founderTraining{dir: filepath.Join(dir, h.ID, route)}
				if err := os.MkdirAll(m.dir, 0700); err != nil {
					t.Fatal(err)
				}
				f, path := pilgrimWorld(t, 101, h.ID)
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, training: m}
				p := &pilgrimage{campaign: c, path: path}
				if route == "errand" {
					trainingErrand(c, h.ID)
				}
				p.recruit(h.ID)
				t.Logf("FIRST %s %s L%d %dXP earned %.1fs ready %.1fs points %d gap %.1fs combat %.1fs downs %d %s", h.ID, route, m.level, m.xp, m.earned, m.ready, m.points, m.ready-m.earned, float64(c.combat)/10, c.downs, m.hint)
				if m.earned <= 0 || m.ready < m.earned || m.points < 1 || c.downs != 0 || !c.v.CanSwap || m.earned < m.ready && m.hint == "" {
					c.fail("no training handoff")
				}
				choice := f.talentFrame(h.ID).Choices[0]
				if choice.Requirement != "" {
					choice = f.talentFrame(h.ID).Choices[1]
				}
				c.turn(choice.Action)
				if v := f.talentFrame(h.ID); v.Spent != 1 || v.Available != m.points-1 {
					c.fail("first point not spent")
				}
				p.checkpoint("First talent")
				if p.f.talentFrame(h.ID).Spent != 1 {
					p.fail("first talent lost on reload")
				}
			})
		}
	}
}

func trainingErrand(c *campaign, id string) {
	d := c.f.story(id)
	for range 280 {
		v := c.v
		if v.Detour == nil {
			c.fail("lost errand")
		}
		if v.Detour.Complete {
			return
		}
		card := v.Council
		switch {
		case v.Combat:
			c.fight()
		case len(c.f.path) > 0 || c.f.pending != "" || v.Remaining > 0:
			c.turn("")
		case card != nil && card.Quest == d.Detour.Name && len(card.Replies) > 0 && !strings.HasSuffix(card.Replies[0].ID, ":hint"):
			c.turn("reply:" + card.Replies[0].ID)
		case card != nil && card.Brush:
			c.turn(brushReply(c.t, d, c.f.trail(d).next, card))
		default:
			site := c.f.place(puzzleStation(c.t, d, v))
			if c.f.near(site) {
				c.turn("use:" + site.ID)
			} else {
				c.input(fieldCommand{Go: true, point: site.point})
			}
		}
	}
	c.fail("errand stalled")
}
