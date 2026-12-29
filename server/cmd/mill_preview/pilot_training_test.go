package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type founderTraining struct {
	dir               string
	preview, camp     fieldHero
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
			m.preview = h
			m.capture(c, "earned")
		}
		if book.AtCamp && book.Choices[0].Action != "" {
			m.ready, m.points = c.f.Elapsed, book.Available
			m.camp = h
			m.capture(c, "camp")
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

func (m *founderTraining) capture(c *campaign, label string) {
	if m.dir != "" {
		if err := c.f.save(filepath.Join(m.dir, label+".json")); err != nil {
			c.t.Fatal(err)
		}
	}
}

func (m *founderTraining) trainCareer(t *testing.T, g *game, f *fieldSession, file string) {
	t.Helper()
	id := f.Founder
	class := f.hero(id).ClassID
	if m.earned <= 0 || m.ready <= m.earned || m.preview.ID != id || m.camp.ID != id || m.preview.ClassID != class || m.camp.ClassID != class || m.preview.Talents.AtCamp || m.preview.Talents.Spent != 0 || m.hint == "" || m.points == 0 {
		t.Fatal("missing first training opportunity", id, class, m.earned, m.ready, m.hint)
	}
	for _, c := range m.preview.Talents.Choices {
		if c.Action != "" {
			t.Fatal("purchase available during preview", c.Name)
		}
	}
	camp := m.camp.Talents
	index := 0
	if camp.Choices[index].Requirement != "" {
		index++
	}
	choice := camp.Choices[index]
	if choice.Action == "" || choice.Requirement != "" || choice.Detail != m.preview.Talents.Choices[index].Detail || choice.Detail == "" || choice.Name != m.preview.Talents.Choices[index].Name || choice.Name == "" {
		t.Fatal("no usable first rank", choice)
	}
	pulse(f, fieldCommand{Action: choice.Action})
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	back, err := g.newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range back.frame(false).Roster {
		if h.ID != id {
			continue
		}
		v := h.Talents
		if h.ClassID != class || v == nil || v.Spent != 1 || v.Available != m.points-1 || v.Choices[index].Rank != 1 || !v.Choices[index].Learned || v.Choices[index].Name != choice.Name || v.Choices[index].Kind != choice.Kind {
			t.Fatal("first investment lost", choice.Name, f.Progress.Message)
		}
		t.Logf("FIRST %s %s %.1fs to %.1fs, %d points, %s", id, class, m.earned, m.ready, m.points, choice.Name)
		if dir := os.Getenv("KITHLANDS_TRAINING_FRAMES"); dir != "" {
			payload, err := json.Marshal(map[string]any{"preview": m.preview, "camp": m.camp, "trained": h, "index": index})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, id+"_"+class+".json"), payload, 0600); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	t.Fatal("lost founder after training")
}
