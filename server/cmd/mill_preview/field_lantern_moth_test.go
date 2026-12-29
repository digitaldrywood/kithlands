package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLanternMoth(t *testing.T) {
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			c := eliteFixture(t, "mira", "side_pear", 9, true)
			c.f.openSchool()
			c.f.questItem("done:swarm_common", 1)
			c.f.questItem("swarm_route", route)
			c.f.questItem("side_pear_bud", 3-route)
			pilotLantern(c, route, false)
		})
	}
}

func TestEarnedLanternMoth(t *testing.T) {
	src := os.Getenv("KITHLANDS_PEAR_SAVES")
	if src == "" && os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 to earn both flights or KITHLANDS_PEAR_SAVES to the two pear saves")
	}
	for route := 1; route <= 2; route++ {
		t.Run(fmt.Sprint(route), func(t *testing.T) {
			if src == "" {
				p := pilotGardenHarvest(t, route)
				pilotLantern(p.campaign, route, true)
				return
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, filepath.Join(src, fmt.Sprintf("pear%d.json", route)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("side_pear") || !f.done("swarm_common") || f.done(mothQuest) || f.Marks["swarm_route"] != route || f.Marks["side_pear_bud"] != route {
				t.Fatal("expected both prior choices in fresh save")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			pilotLantern(c, route, true)
		})
	}
}

func pilotLantern(c *campaign, route int, earned bool) {
	c.t.Helper()
	const prefix = mothQuest + "_"
	p := &pilgrimage{campaign: c, path: filepath.Join(c.t.TempDir(), "moth.json")}
	c.turn("story:visit:mira:" + mothQuest)
	s := newHomelandPilot(c, "H03", "mira", prefix, "nivi", false)
	v := func() mothView { return c.v.Side[mothQuest].(mothView) }
	save := func(label string) {
		if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
			path := filepath.Join(root, fmt.Sprintf("moth%d%t%s.json", route, earned, label))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("expected unused path", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	reach := func(site string) {
		c.approachQuest("use:" + prefix + site)
		for range 15 {
			if v().Lost {
				c.fail("lost moth approaching " + site)
			}
			if v().dist(c.f.place(prefix+site).point) <= c.f.swarm.moth.Land {
				return
			}
			c.tick("")
		}
		c.fail("moth would not land at " + site)
	}
	school := (route == 2) == earned
	r := [][]string{{"arch", "bell", "cup", "meadow"}, {"roof", "star", "shade", "meadow"}}[route-1]
	s.offer(mothQuest, 9)
	if v().Route != route || v().School != school || v().Whistle != school || v().Flying || v().Ready {
		c.fail("wrong moth lineage")
	}
	if school && (v().Limit != 8) || !school && (v().Limit != 11) {
		c.fail("wrong moth tether")
	}
	s.say(r[0], 0)
	if !v().Flying || v().Stage != 1 {
		c.fail("no moth at the pear")
	}
	save("flight")
	if !earned {
		c.approachQuest("use:" + prefix + "nivi")
		if !v().Lost || v().Flying || v().dist(c.f.place(prefix+r[0]).point) > .01 {
			c.fail("lost moth did not go home")
		}
		p.checkpoint("Lost moth")
		if !v().Lost {
			c.fail("reload gave a free rescue")
		}
		if school {
			s.say(r[1], 0)
			if v().Whistle || v().Lost {
				c.fail("failed whistle")
			}
			p.checkpoint("Whistle spent")
			if v().Whistle {
				c.fail("reload restored whistle")
			}
		} else {
			s.say(r[0], 0)
		}
	}
	for i := 1; i <= 3; i++ {
		site := r[i]
		if s.row(mothQuest).Action != "use:"+prefix+site {
			c.fail("wrong landing " + site)
		}
		reach(site)
		save(site)
		card := s.open(site)
		if strings.Contains(card.Clue, "Slow down") {
			c.fail("not ready to settle")
		}
		token := "reply:" + card.Replies[0].ID
		c.turn(token)
		if v().Stage != i+1 || v().Lost {
			c.fail("failed landing " + site)
		}
		c.turn(token)
		if v().Stage != i+1 {
			c.fail("stale landing at " + site)
		}
		p.checkpoint("Landed at " + site)
		if v().Stage != i+1 || v().Lost {
			c.fail("lost shelter on reload")
		}
	}
	if v().Flying || v().Ready || v().Brood != 0 {
		c.fail("early harvest")
	}
	brood := route
	if !earned {
		brood = 3 - route
	}
	s.say("meadow", brood-1)
	if v().Brood != brood || v().Ready {
		c.fail("empty meadow served harvest")
	}
	s.finish(mothQuest)
	if !v().Done || !v().Ready {
		c.fail("unopened meadow")
	}
	c.turn("story:leave")
	p.checkpoint("First moth brood")
	c.turn("story:visit:mira")
	if !v().Ready || v().Brood != brood {
		c.fail("lost colony on travel")
	}
	act := "use:" + prefix + "meadow"
	c.approachQuest(act)
	save("brood")
	item := []string{"honey", "apple"}[brood-1]
	count := c.f.count(item)
	pearCount := c.f.count("red_pear")
	c.tick(act)
	c.tick(act)
	p.checkpoint("Today's harvest")
	c.tick(act)
	if v().Ready || c.f.count(item) != count+brood || c.f.count("red_pear") != pearCount {
		c.fail("daily harvest lost or repeated")
	}
	if !earned {
		c.f.RestMinutes += 1440
		c.tick(act)
		if c.f.count(item) != count+2*brood {
			c.fail("next harvest missing")
		}
	}
	c.t.Logf("route %d earned %t brood %d school %t XP %d", route, earned, brood, school, c.f.PaidQuests[mothQuest].XP)
}
