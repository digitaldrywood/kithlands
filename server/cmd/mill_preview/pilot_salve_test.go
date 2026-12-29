package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPilotSalve(t *testing.T) {
	src := os.Getenv("KITHLANDS_SALVE_REPLAY")
	if src == "" {
		t.Skip("requires an earned solo save at camp")
	}
	path := restSaveCopy(t, src)
	c := restReplay(t, path)
	c.dodgeWarnings = true
	p := &pilgrimage{campaign: c, path: path}
	proof := func(label string) {
		if dir := os.Getenv("KITHLANDS_SALVE_PROOF"); dir != "" {
			if err := c.f.save(filepath.Join(dir, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	pilotHerbs(c)
	l := p.f.herbLesson.Salve
	r := l.pattern
	if c.f.tradeLevel(r.Profession) < l.Rank {
		p.visit("well")
	}
	q, ok := p.f.tradeOrderQuest(&l.tradeOrder)
	if !ok || p.f.knowsPattern(r) {
		t.Fatal("missing salve challenge", p.f.tradeXP(r.Profession))
	}
	start, gold := c.f.Elapsed, c.f.Gold
	c.acceptQuest(q.ID)
	proof("accepted")
	for _, id := range []string{"moss", "fern"} {
		before := c.f.count(id)
		c.visit(id)
		if c.f.count(id) <= before || c.f.Marks[q.Event+":"+id] != 1 {
			c.fail("failed to gather " + id)
		}
		p.checkpoint("Collected " + id)
		proof(id)
	}
	p.visit(q.To)
	proof("trial")
	if c.f.progress(q) != 1 {
		c.fail("miscounted samples")
	}
	rows := c.f.salveRecipes(c.f.place(q.To))
	if len(rows) != 2 {
		c.fail("no trial")
	}
	c.turn("make:" + rows[0].ID)
	if c.f.progress(q) != 1 {
		c.fail("wrong stain accepted")
	}
	c.turn("make:" + rows[1].ID)
	c.turn("make:" + rows[1].ID)
	if c.f.progress(q) != q.Goal || p.f.knowsPattern(r) {
		c.fail("lost proof or premature unlock")
	}
	p.visit(q.NPC)
	proof("ready")
	c.claim(q.ID)
	p.checkpoint("Salve learned")
	if !c.f.knowsPattern(r) {
		c.fail("lesson lost")
	}
	p.visit(q.To)
	proof("bench")
	a, b, n := c.f.count("moss"), c.f.count("fern"), c.f.count(r.Output)
	p.turn("make:" + r.ID)
	if c.f.count(r.Output) != n+1 || c.f.count("moss") != a-1 || c.f.count("fern") != b-1 {
		c.fail("wrong cost")
	}
	t.Logf("Salve L%d %.1fs %d→%d gold Herbalism %d", p.v.Level, p.f.Elapsed-start, gold, p.f.Gold, p.f.tradeXP(r.Profession))
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	p.checkpoint("Ready to coat")
	proof("packed")
	var impactTime float64
	var impactHP, damage int
	for _, choice := range []string{"bare", "coated"} {
		t.Run(choice, func(t *testing.T) {
			save := restSaveCopy(t, path)
			c := restReplay(t, save)
			c.dodgeWarnings = true
			p := &pilgrimage{campaign: c, path: save}
			id := c.f.Lineup[0]
			key := salveKey + id
			if choice == "coated" {
				c.turn("consume:" + r.Output)
				if c.f.Cooldowns[key] <= 0 || c.f.count(r.Output) != n {
					c.fail("no coating")
				}
			} else {
				c.turn("")
			}
			p.checkpoint("Enter the press")
			if dir := os.Getenv("KITHLANDS_SALVE_PROOF"); dir != "" {
				if err := c.f.save(filepath.Join(dir, choice+".json")); err != nil {
					t.Fatal(err)
				}
			}
			hit := false
			restPullWith(c, "dive_bailiff", func() {
				if hit || p.v.Target != "dive_bailiff" {
					p.fight()
					return
				}
				p.tick("")
				if c.f.Cooldowns["curse:"+id] > 0 || choice == "coated" && c.f.Cooldowns[key] <= 0 {
					hit = true
					if choice == "bare" {
						impactTime, impactHP = c.f.Elapsed, c.f.Progress.HP[0]
					} else if c.f.Cooldowns["curse:"+id] > 0 || c.f.Cooldowns[key] > 0 || impactTime > 0 && (impactTime != c.f.Elapsed || impactHP != c.f.Progress.HP[0]) {
						c.fail("coating changed the hit or failed to block the curse")
					}
					t.Logf("%s impact %.1fs curse %.1fs %d HP", choice, c.f.Elapsed, c.f.Cooldowns["curse:"+id], c.f.Progress.HP[0])
				}
			})
			t.Logf("Salve %s %.1fs combat %d%% minimum HP %d damage taken %d kills %d downs", choice, float64(c.combat)/10, c.low, c.tankHits, c.kills, c.downs)
			if choice == "bare" {
				damage = c.tankHits
			} else if damage > 0 && c.tankHits >= damage {
				c.fail("coating did not save health")
			}
			if !hit || c.downs != 0 {
				c.fail("no safe test of curse")
			}
		})
	}
}
