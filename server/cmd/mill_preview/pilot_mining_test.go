package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func pilotMining(c *campaign) {
	c.t.Helper()
	start := c.f.Elapsed
	if !c.f.hasProfession("Mining") {
		c.turn("trade:learn:Mining")
	}
	q, ok := c.f.miningQuest()
	if !ok {
		c.fail("no level 3 miner")
	}
	skill := c.f.tradeXP("Mining")
	c.acceptQuest(q.ID)
	for step := 0; step < 2; step++ {
		var site string
		for _, row := range c.v.Quests {
			if row.ID == q.ID {
				site, _ = strings.CutPrefix(row.Action, "use:")
				break
			}
		}
		if site == "" {
			c.fail("no mining directions")
		}
		c.visit(site)
		if c.f.progress(q) != step+1 {
			c.fail("no reading at " + site)
		}
	}
	card := c.v.Council
	if card == nil || !strings.Contains(card.Clue, "Long threads") {
		c.fail("no hinge clue")
	}
	for _, reply := range card.Replies {
		if strings.Contains(reply.Label, "quarry") {
			c.turn("reply:" + reply.ID)
			break
		}
	}
	if c.f.progress(q) != q.Goal {
		c.fail("no survey credit")
	}
	c.visit(q.NPC)
	ore, wedge := c.f.count("iron"), c.f.count("wedge")
	c.claim(q.ID)
	if c.f.count("iron") != ore+2 || c.f.count("wedge") != wedge+1 {
		c.fail("missing cart shipment")
	}
	glass := c.f.count("riftglass")
	if !c.f.Prepared["Mining"] {
		c.turn("prepare:Mining:pack")
	}
	for _, id := range []string{"mill_iron", "ridge_iron", "iron"} {
		if c.f.Refill[id] <= c.f.Elapsed {
			c.visit(id)
			break
		}
	}
	if c.f.count("riftglass") <= glass || c.f.Prepared["Mining"] || c.f.count("iron") <= ore+2 {
		c.fail("wedge failed to recover glass")
	}
	paid := c.f.PaidQuests[q.ID]
	c.t.Logf("Hinge %s · %.1fs, Mining %d → %d, earned %d XP and %d gold, +%d ore and +%d rift glass", c.f.Lineup[c.f.Leader], c.f.Elapsed-start, skill, c.f.tradeXP("Mining"), paid.XP, paid.Gold, c.f.count("iron")-ore, c.f.count("riftglass")-glass)
	c.visit("camp")
}

func TestPilotFilings(t *testing.T) {
	src := os.Getenv("KITHLANDS_FILINGS_REPLAY")
	if src == "" {
		t.Skip("requires an earned post-Mint solo save at camp")
	}
	for _, route := range []struct{ name, site, trade string }{
		{"crystal", "crystal", "Enchanting"},
		{"barrow", "barrow", "Enchanting"},
		{"reinforce", "crystal", "Mining"},
	} {
		t.Run(route.name, func(t *testing.T) {
			site := route.site
			path := restSaveCopy(t, src)
			c := restReplay(t, path)
			c.dodgeWarnings = true
			p := &pilgrimage{campaign: c, path: path}
			proof := func(label string) {
				if dir := os.Getenv("KITHLANDS_FILINGS_PROOF"); dir != "" {
					if err := p.f.save(filepath.Join(dir, route.name+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			p.route("camp", "trade:learn:"+route.trade)
			pilotMining(c)
			l := &c.f.miningLesson.Filings
			r := l.pattern
			for _, id := range []string{"ridge_iron", "mill_iron", "silver"} {
				if c.f.tradeLevel(r.Profession) >= r.Level {
					break
				}
				if c.f.Refill[id] <= c.f.Elapsed {
					c.visit(id)
				}
			}
			q, ok := c.f.tradeOrderQuest(&l.tradeOrder)
			if !ok || c.f.knowsPattern(r) {
				c.fail("no file lesson")
			}
			start, skill, gold := c.f.Elapsed, c.f.tradeXP(r.Profession), c.f.Gold
			c.acceptQuest(q.ID)
			proof("accepted")
			cut := func(id string, survey bool) {
				t.Helper()
				c.visit(id)
				for range 40 {
					if c.v.Combat {
						c.fight()
					} else if c.f.gathering != "" {
						c.tick("")
					} else {
						break
					}
				}
				b := c.f.economy.Husbandry.Prospecting
				w := b.Deposits[id]
				grade, strain, action := 0, b.Rich, "a"
				if survey {
					grade, strain, action = w.Grade, c.f.seamLimit(), "b"
				}
				cmd := func() string {
					for range 180 {
						if c.v.Combat {
							c.fight()
							continue
						}
						for _, row := range c.v.Seams {
							if row.ID == id && row.Command != "" {
								return row.Command
							}
						}
						if c.f.Prospecting.Open[id].Turn == 0 {
							break
						}
						if len(c.f.path) == 0 {
							c.input(fieldCommand{Go: true, point: c.f.place(id).point})
						} else {
							c.turn("")
						}
					}
					c.fail("no vein at " + id)
					return ""
				}
				tiles := seamPath(t, w, c.f.Prospecting.Open[id].Pattern, grade, strain)
				for k, slot := range tiles {
					c.turn(cmd() + strconv.Itoa(slot))
					if k == 1 {
						p.checkpoint("Trace")
					}
				}
				proof(id)
				c.turn(cmd() + action)
			}
			if site == l.Veins[0] {
				cut(l.Iron, false)
				cut(site, true)
			} else {
				cut(site, true)
				cut(l.Iron, false)
			}
			if c.f.progress(q) != q.Goal || c.f.knowsPattern(r) {
				c.fail("invalid file turn-in")
			}
			c.visit(q.NPC)
			proof("ready")
			c.claim(q.ID)
			p.checkpoint("New pattern")
			if !c.f.knowsPattern(r) {
				c.fail("lost file pattern")
			}
			p.visit("smith")
			proof("forge")
			before, ore, glass := c.f.count(r.Output), c.f.count("iron"), c.f.count("riftglass")
			c.turn("make:" + r.ID)
			if c.f.count(r.Output) != before+1 || c.f.count("iron") != ore-1 || c.f.count("riftglass") != glass-1 {
				c.fail("no filings")
			}
			if site == l.Veins[1] {
				p.visit("bench")
			}
			worn := func() fieldItem { return c.f.rewardLoadout(c.f.hero("alden")).worn["wrists"] }
			g := worn()
			action, token := "socket", c.v.Station
			if route.trade == "Mining" {
				action, token = "upgrade", strconv.Itoa(g.Upgrade)
			}
			plan, blocked := c.f.gearPlan(g, action, c.v.Station)
			if blocked != "" || g.ID == "" || plan.Name == "" {
				c.fail("no improvement")
			}
			price, items := c.f.Gold, len(c.f.Equipment)
			proof(action)
			do := action + ":" + g.ID + ":" + token
			c.turn(do)
			c.turn(do)
			p.checkpoint("Fitted")
			applied := func() bool {
				if action == "socket" {
					return worn().Gem == plan.Name
				}
				return worn().Upgrade == g.Upgrade+1 && worn().Gem == ""
			}
			if !applied() || c.f.count(r.Output) != before || price-c.f.Gold != plan.Gold || len(c.f.Equipment) != items {
				c.fail("improvement not preserved")
			}
			proof("worn")
			t.Logf("Filings %s %.1fs, Mining %d→%d gold %d→%d, %d cost, power %d→%d armor %d→%d", plan.Name, c.f.Elapsed-start, skill, c.f.tradeXP(r.Profession), gold, c.f.Gold, plan.Gold, g.powerRating(), worn().powerRating(), g.armorRating(), worn().armorRating())
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
			start, combat := c.f.Elapsed, c.combat
			c.low = 100
			restPull(c, "dive_snuffer")
			if c.downs > 0 || !applied() {
				c.fail("lost improvement")
			}
			t.Logf("Encounter %s %.1fs, %.1fs combat, minimum HP %d%%", plan.Name, c.f.Elapsed-start, float64(c.combat-combat)/10, c.low)
			proof("after")
		})
	}
}
