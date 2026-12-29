package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func pilotWatch(c *campaign) {
	c.t.Helper()
	pilotWatchRoute(c, nil)
}

func pilotWatchRoute(c *campaign, onRescue func()) {
	c.t.Helper()
	if c.f.errandID() != "alden" {
		c.fail("watch requires Kingfisher Weir")
	}
	off := c.v.HideObjective || c.f.hero("alden").ClassID == "oath"
	if off && !c.v.HideObjective {
		c.turn("tracking:off")
		defer c.turn("tracking:on")
	}
	for _, id := range []string{"shift_knots", "shift_green", "shift_signal"} {
		if c.f.done(id) {
			continue
		}
		start, wins, xp := c.f.Elapsed, c.kills, c.f.Progress.XP
		for attempt := 0; !c.f.done(id); attempt++ {
			if attempt >= 90 {
				c.fail("stalled at " + id)
			}
			if c.v.Combat {
				if onRescue != nil && c.f.watchBatActive("shift_bat_1") {
					onRescue()
					onRescue = nil
					continue
				}
				c.fight()
				continue
			}
			i := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == id })
			if i < 0 {
				c.fail("missing journal entry " + id)
			}
			q := c.v.Quests[i]
			if q.Offer && c.f.activeLevel() < q.Level {
				c.t.Logf("Watch %s requires level %d at %.1fs, XP %d", id, q.Level, c.f.Elapsed, c.f.Progress.XP)
				return
			}
			if !off && !q.Offer && c.v.Pinned != id {
				c.turn("pin:" + id)
				if c.v.Guidance != id {
					c.fail("watch guidance lost for " + id)
				}
			}
			if off && !c.v.HideObjective {
				c.fail("watch enabled tracking without permission")
			}
			if strings.HasPrefix(q.Label, "Drive off") {
				for _, enemy := range c.v.Enemies {
					if enemy.HP > 0 && strings.HasPrefix(enemy.ID, "shift_bat_") {
						c.turn("engage:" + enemy.ID)
						break
					}
				}
				continue
			}
			if c.v.Council == nil {
				c.approachQuest(q.Action)
				c.turn(q.Action)
			}
			card := c.v.Council
			if card == nil || card.Quest != q.Name || len(card.Replies) == 0 {
				c.fail("missing watch dialogue " + q.Action + " " + q.Label)
			}
			choice := 0
			if len(card.Replies) > 1 {
				choice = slices.IndexFunc(card.Replies, func(a answer) bool {
					if id == "shift_green" {
						return a.Label == "Last loop tied today" || a.Label == "How did fresh grain get inside?" || a.Label == "Dawn · green barley"
					}
					switch card.Question {
					case "Read the first cord at the Ropewalk":
						return a.Label == "Reed"
					case "Match the second cord":
						return a.Label == "Bell"
					case "Find the repeated knot":
						return a.Label == "Two Reed loops"
					case "Cover Fen at the dry pier":
						return a.Label == "Brace the upstream rail"
					case "Move the screen to cover Fen again":
						return a.Label == "Shield the downstream steps"
					}
					return false
				})
				if choice < 0 {
					c.fail("unexpected watch choices at " + card.Question)
				}
			}
			c.turn("reply:" + card.Replies[choice].ID)
		}
		if c.f.Marks["done:"+id] != 1 || id == "shift_signal" && c.kills-wins < 2 {
			c.fail("incomplete watch assignment " + id)
		}
		c.t.Logf("Watch %s at %.1fs, duration %.1fs, tracking=%t, kills=%d, XP %d→%d, HP %d, mana %.1f, rations %d, flax %d, gold %d", id, c.f.Elapsed, c.f.Elapsed-start, !c.v.HideObjective, c.kills-wins, xp, c.f.Progress.XP, c.f.Progress.HP[c.f.Leader], c.f.Mana[c.f.Leader], c.f.count("ration"), c.f.count("flax"), c.f.Gold)
	}
}

func TestFirstWeirNotes(t *testing.T) {
	dir := os.Getenv("KITHLANDS_WEIR_SAVES")
	if dir == "" {
		t.Skip("set KITHLANDS_WEIR_SAVES to an empty proof directory")
	}
	for _, team := range []string{"solo", "trio"} {
		t.Run(team, func(t *testing.T) {
			f, _ := pilgrimWorld(t, 101, "alden")
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, soloBasics: true}
			p := &pilgrimage{campaign: c, prepared: true}
			check := func(label, note string) {
				t.Helper()
				p.path = filepath.Join(dir, team+"-"+label+".json")
				if _, err := os.Lstat(p.path); !os.IsNotExist(err) {
					t.Fatalf("expected unused save path %q", p.path)
				}
				p.checkpoint(label)
				q, _ := p.f.watchCurrent()
				if q == nil || !p.v.HideObjective {
					p.fail("lost watch assignment or hidden tracker")
				}
				for _, row := range p.v.Quests {
					if row.ID == q.ID {
						t.Logf("notes %s L%d at %.1fs: %s", label, p.v.Level, p.f.Elapsed, row.Description)
						if !strings.Contains(row.Description, note) {
							t.Errorf("missing %q in untracked %s", note, row.Description)
						}
						return
					}
				}
				p.fail("missing watch journal")
			}
			pilotBakery(c)
			p.recruit("alden")
			if team == "trio" {
				p.soloBasics = false
				for _, id := range []string{"rook", "mira"} {
					p.visit("camp")
					p.recruit(id)
				}
				p.soloBasics = true
			}
			p.visit("camp")
			p.turn("story:visit:alden")
			p.turn("tracking:off")
			watchReturnReply(c, "shift_ivo", 0)
			check("cord", "Reed")
			pilotWatch(c)
			p.turn("story:leave")
			p.refit()
			p.patrolQuests("letter")
			p.patrolQuests("watch")
			if p.v.Level < 5 {
				pilotToll(c, tollClerk)
			}
			p.visit("camp")
			p.turn("story:visit:alden:shift_signs")
			p.turn("tracking:off")
			watchReturnReply(c, "shift_ivo", 0)
			watchReturnReply(c, "shift_lantern", 0)
			if team == "trio" {
				lead := 1
				p.input(fieldCommand{Leader: &lead})
				if p.f.Leader != lead {
					p.fail("handoff")
				}
			}
			check("palm", "palm")
			watchReturnReply(c, "shift_neta", 0)
			watchReturnReply(c, "shift_netb", 1)
			watchReturnReply(c, "shift_netb", 0)
			check("shutters", "fists")
			watchReturnReply(c, "shift_signpost", 1)
			watchReturnReply(c, "shift_ivo", 0)
			if !p.f.done("shift_signs") || p.v.Level < 5 || !p.v.HideObjective {
				p.fail("watch signs")
			}
			watchReturnReply(c, "shift_ivo", 0)
			watchReturnReply(c, "shift_apprentice", 0)
			watchReturnReply(c, "shift_locker", 0)
			check("lime", "lime")
			watchReturnReply(c, "shift_locker", 1)
			watchReturnReply(c, "shift_chalk", 0)
			check("track", "green cap")
			watchReturnReply(c, "shift_trail", 1)
			watchReturnReply(c, "shift_buyer", 0)
			watchReturnReply(c, "shift_ivo", 1)
			if !p.f.done("shift_key") || !p.v.HideObjective {
				p.fail("forged roll")
			}
		})
	}
}
