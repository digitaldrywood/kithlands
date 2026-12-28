package main

import (
	"path/filepath"
	"testing"
	"time"
)

func pilotLocalClasses(t *testing.T, home string, jobs []string, route func(*campaign, bool)) {
	t.Helper()
	for _, job := range jobs {
		t.Run(job, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), home+".json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating {
				t.Fatal("expected a new founder")
			}
			c.tick("create:" + home + ":" + job + ":Dara")
			checkFounderInventory(t, c.v)
			if f.hero(home).ClassID != job || c.v.Level != 1 || f.soloID() != home {
				c.fail("wrong starting state for " + home)
			}
			route(c, true)
			if c.v.Visiting == home {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin(home) {
				p := pilgrimage{campaign: c, path: path}
				p.recruit(home)
			}
			c.visit("camp")
			if !c.f.completedOrigin(home) || c.wipes != 0 || c.downs != 0 {
				c.fail("failed early origin run for " + home)
			}
			c.report(home + " local jobs · " + job)
			p := &pilgrimage{campaign: c, path: path}
			p.checkpoint("Homecoming")
			switch home {
			case "sol":
				if job == "leech" {
					pilotDuskKnight(c)
				}
				if c.v.Level < 4 {
					p.patrolQuests("letter")
				}
				p.visit("camp")
				pilotAlchemy(c)
				p.visit("camp")
				p.checkpoint("Miller supplied")
			case "oren":
				if job == "song" {
					pilotSkald(c)
				}
				if c.v.Level < 4 {
					p.patrolQuests("letter")
				}
				p.visit("camp")
				pilotLogging(c)
				p.visit("camp")
				p.checkpoint("Ramp restored")
			case "vara":
				if job == "frost" {
					pilotFrostblade(c)
				}
				if job == "song" || job == "frost" {
					p.visit("camp")
					p.recruit("brin")
					p.visit("camp")
					p.route("market", "buy:mint", "millrace")
					p.vale()
					pilotToll(c, tollCrew)
					p.visit("camp")
					pilotMining(c)
					p.visit("camp")
					if c.v.Level < 7 {
						c.turn("story:visit:vara:hearing_tube_test")
						pilotHearing(c, 1)
						c.turn("story:leave")
						p.visit("camp")
					}
					p.checkpoint("Before ferry repair")
					p.study("Enchanting", "Blacksmithing")
					choice := 1
					if job == "song" {
						choice = 2
					}
					pilotEnchant(c, choice)
					p.visit("camp")
					p.checkpoint("Restored ferry")
				}
			}
		})
	}
}
func (p *homelandPilot) battle(id, enemy string, cleared func() bool) {
	c := p.c
	c.t.Helper()
	action := "engage:" + p.prefix + enemy
	if p.row(id).Action != action {
		c.fail("missing combat objective for " + enemy)
	}
	for range 300 {
		if c.f.errandID() != p.home {
			c.fail("left homeland during " + enemy)
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		if cleared() {
			return
		}
		c.turn(action)
	}
	c.fail("could not clear " + enemy)
}

func (j homelandJobs) checkLocalPaths(t *testing.T, enemies ...string) {
	t.Helper()
	f := j.f
	for _, q := range j.quests {
		if q.Item != "" && f.material(q.Item).Name == "" {
			t.Fatal("missing material", q.Item)
		}
	}
	for _, id := range enemies {
		if f.foe(id) != nil {
			t.Fatal("enemy appeared before quest", id)
		}
	}
	for _, s := range f.world.Sites {
		if s.Kind != j.kind {
			continue
		}
		if _, ok := j.option(s); ok {
			t.Fatal("site visible from another homeland", s.ID)
		}
		from := f.story(j.home).Start
		for _, pt := range f.mesh.route(from, s.point) {
			if !f.mesh.clear(from, pt) {
				t.Errorf("blocked route to %s at %v", s.ID, from)
			}
			from = pt
		}
		if from.dist(s.point) > .01 {
			t.Errorf("unreachable site %s at %v", s.ID, s.point)
		}
	}
}

func localResponder(t *testing.T, session **fieldSession, prefix string) func(string, int) string {
	t.Helper()
	return func(site string, index int) string {
		t.Helper()
		f := *session
		s := f.place(prefix + site)
		f.warp(s.point)
		f.useSite(s.ID)
		f.interact()
		card := f.conversation()
		if card == nil || index >= len(card.Replies) || f.detourHost != s.ID {
			t.Fatalf("missing response %d at %s: %+v", index, site, card)
		}
		cmd := "reply:" + card.Replies[index].ID
		f.reply(cmd)
		return cmd
	}
}
