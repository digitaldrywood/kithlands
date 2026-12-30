package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func driverKeys(h heritageHouse) (keys []int) {
	switch h.Mode {
	case "sequence":
		return h.Pattern[:]
	case "dials":
		for i, n := range h.Pattern {
			for range n {
				keys = append(keys, i)
			}
		}
	case "links":
		v := h.Pattern
		for i := range v {
			if v[i] == 0 {
				keys = append(keys, i)
				if i < 2 {
					v[i+1] ^= 1
				}
			}
		}
	}
	return keys
}

func TestDriverLetters(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[4] - f.Progress.XP)
	if len(f.driverBook(nil)) != 0 {
		t.Fatal("pre-oar offer")
	}
	q := f.secondToll.hind.Driver.Jobs[0].Quest
	f.questItem("done:winter_oar", 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.warp(f.place(driverCase).point)
	f.driverReply(driverCase, "driver:key:0:000")
	if f.progress(q) != 1 {
		t.Fatal("guard ignored")
	}
	f.foe("rowan_pack2").HP = 0
	for _, hero := range f.heroes {
		f.Founder = hero.ID
		home := f.driverOrigin()
		h := home.Heritage
		f.Marks[q.Event] = 1
		for i := range 3 {
			delete(f.Marks, fmt.Sprintf("driver:clasp:%d", i))
		}
		for _, i := range driverKeys(h) {
			card := &councilCard{}
			var actions []string
			if !f.driverCard(f.place(driverCase), card, func(key, label string) { actions = append(actions, key) }) || !strings.Contains(card.Clue, h.Hint) {
				t.Fatal("no letter", hero.ID, card)
			}
			f.driverReply(driverCase, actions[i])
		}
		if f.progress(q) != 2 {
			t.Fatal("locked", hero.ID)
		}
		src, dst, fee := f.driverTrade(home, 0)
		if src == dst || src == "" || dst == "" || fee <= f.material(dst).Value-f.material(src).Value {
			t.Fatal("bad terms", hero.ID, src, dst, fee)
		}
	}
}

func TestDriverRoute(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[4] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place("hind_counter").point)
	f.questItem("done:winter_oar", 1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "driver.json")}
	pilotDriver(p, driverStay, func(string) {})
}

func pilotDriver(p *pilgrimage, ending int, save func(string)) {
	c := p.campaign
	start, xp, kills := c.f.Elapsed, c.f.Progress.XP, c.kills
	for _, j := range c.f.secondToll.hind.Driver.Jobs {
		q := j.Quest
		c.acceptQuest(q.ID)
		for n, s := range j.Steps {
			if row := c.utilityRow(q.ID); !row.Local || row.Action != "use:"+s.Site {
				c.fail("wrong destination " + row.Action)
			}
			c.visit(s.Site)
			if s.Enemy != "" && c.f.foe(s.Enemy) != nil {
				c.turn("engage:" + s.Enemy)
				for k := 0; k < 120 && c.f.foe(s.Enemy) != nil; k++ {
					if c.v.Combat {
						c.fight()
					} else {
						c.turn("")
					}
				}
				c.visit(s.Site)
			}
			save(fmt.Sprintf("%s-%d", q.ID, n))
			if s.Site == driverCase {
				h := c.f.driverOrigin().Heritage
				for k, i := range driverKeys(h) {
					card := c.v.Council
					if card == nil || !strings.Contains(card.Clue, h.Hint) || len(card.Replies) < 3 {
						c.fail("missing workshop letter")
					}
					c.turn("reply:" + card.Replies[i].ID)
					if k == 0 && c.f.progress(q) == n && !p.continuous {
						p.checkpoint("First clasp")
						c.visit(s.Site)
					}
				}
			} else {
				suffix := fmt.Sprintf(":driver:%s:%d:", q.ID, n)
				choice := s.Correct
				if n == 3 {
					choice = ending - 1
				} else if len(s.Choices) > 1 {
					replyPier(c, s.Site, fmt.Sprintf("%s%d", suffix, 1-choice))
					if c.f.progress(q) != n {
						c.fail("wrong answer advanced")
					}
					c.visit(s.Site)
				}
				replyPier(c, s.Site, fmt.Sprintf("%s%d", suffix, choice))
			}
			if c.f.progress(q) != n+1 {
				c.fail("no progress " + s.Site)
			}
		}
		c.visit(q.NPC)
		save(q.ID + "-claim")
		if q.ID == driverEnd && ending == driverStay {
			p.claimSaltFitting(q)
		} else {
			c.claim(q.ID)
		}
	}
	p.checkpoint("Mara's cart")
	if c.f.Marks[driverFate] != ending || !c.f.done(driverEnd) || (c.f.PaidQuests[driverEnd].GearID != "") != (ending == driverStay) {
		c.fail("wrong fate")
	}
	save("receipt")
	c.t.Logf("DRIVER %s %.1fs +%d XP, %d kills, level %d XP %d", c.f.Founder, c.f.Elapsed-start, c.f.Progress.XP-xp, c.kills-kills, c.v.Level, c.f.Progress.XP)
	if ending == driverHome {
		c.visit(driverWain)
		save("swap")
		for i := range 2 {
			src, dst, fee := c.f.driverTrade(c.f.driverOrigin(), i)
			qty, before, gold := c.f.count(src), c.f.count(dst), c.f.Gold
			if qty <= c.f.ingredientClaims().needed(src) {
				continue
			}
			c.turn("reply:" + c.v.Council.Replies[i].ID)
			if c.f.count(src) != qty-1 || c.f.count(dst) != before+1 || c.f.Gold != gold-fee {
				c.fail("bad trade")
			}
			return
		}
		c.fail("no workshop supplies")
	}
}

func TestEarnedDriver(t *testing.T) {
	if os.Getenv("KITHLANDS_DRIVER") != "1" {
		t.Skip("set KITHLANDS_DRIVER=1 for the Hartwood wagon")
	}
	for _, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			c := pilotFounder(t, "cleave")
			pilotLesson(c)
			pilotSupply(c)
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "driver.json"), continuous: true, bonds: 1}
			team := mode == "trio"
			if team {
				for _, id := range []string{"rook", "mira"} {
					p.visit("camp")
					p.recruit(id)
				}
				p.orders()
			} else {
				p.prepared = true
				p.collectNearby = true
				p.patrolQuests("letter")
				p.patrolQuests("watch")
				p.refit()
				p.route("market", "buy:potion", "buy:potion", "buy:flax")
			}
			c.visit("roads")
			pilotTern(c, ternWest, false)
			p.visit("brine_down")
			save := func(stage string) {
				if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
					path := filepath.Join(dir, mode+"-"+stage+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			save("start")
			ending := driverHome
			if team {
				ending = driverStay
			}
			pilotDriver(p, ending, save)
			if !team {
				r := c.f.wild.Regions[1]
				p.visit(r.Hunt.Host)
				p.turn("reply:accept:" + r.Hunt.Host)
				p.completeDistrictHunt(r)
				p.refit()
			}
			p.visit("rowan_down")
			p.visit("clinker_camp")
			t.Logf("CLINKER %s level %d XP %d", mode, p.v.Level, p.f.Progress.XP)
			pilotLoad(p, 0, team)
			p.continuous = false
			p.checkpoint("After first delivery")
		})
	}
}

func TestDriverCensusControl(t *testing.T) {
	dir := os.Getenv("KITHLANDS_DRIVER_INPUT")
	if dir == "" {
		t.Skip("supply the arrival saves from TestEarnedDriver")
	}
	for _, mode := range []string{"solo", "trio"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, fieldShared, filepath.Join(dir, mode+"-start.json"), mode)
			p.continuous = true
			p.prepared = mode == "solo"
			p.collectNearby = p.prepared
			pilotHind(p, false)
			level := p.v.Level
			pilotDriver(p, driverStay, func(string) {})
			if p.v.Level > level+1 || p.v.Level >= 8 {
				p.fail("overleveled for Sootscar")
			}
		})
	}
}
