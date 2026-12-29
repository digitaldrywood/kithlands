package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type trialFittings struct {
	wearers    map[string]string
	switchLead bool
	proofs     string
}

func (p *pilgrimage) turnInFitting(q questDef, pick int) {
	c := p.campaign
	prior := c.f.Leader
	hero := ""
	if p.fittings != nil {
		hero = p.fittings.wearers[q.ID]
		if path := p.fittings.proofs; path != "" {
			if err := p.f.save(filepath.Join(path, q.ID+".json")); err != nil {
				p.t.Fatal(err)
			}
		}
		if hero != "" && p.fittings.switchLead {
			recipient := slices.Index(c.f.Lineup[:c.f.Progress.Size], hero)
			if recipient < 0 {
				c.fail("missing hero " + hero)
			}
			c.input(fieldCommand{Leader: &recipient})
			if c.f.Leader != recipient {
				c.fail("failed to lead for " + q.ID)
			}
			c.visit(q.NPC)
		}
	}
	c.tick("talk:" + q.ID)
	if hero != "" && !p.fittings.switchLead {
		c.tick("reply:fit:" + q.ID + ":" + hero)
	}
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		c.fail("no fittings for " + q.ID)
	}
	c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[pick].ID)
	paid := c.f.PaidQuests[q.ID]
	if !c.f.done(q.ID) || paid.GearID == "" || hero != "" && paid.GearHeroID != hero {
		c.fail("wrong recipient for " + q.ID + " wanted " + hero + " got " + paid.GearHeroID)
	}
	if c.f.Leader != prior {
		c.input(fieldCommand{Leader: &prior})
		if c.f.Leader != prior {
			c.fail("leader changed after " + q.ID)
		}
	}
}

func TestBandFittingRoutes(t *testing.T) {
	root := os.Getenv("KITHLANDS_FITTING_DIR")
	if root == "" {
		t.Skip("requires the earned post-Mint trio183.json save")
	}
	dir := trialBandDir(t)
	for _, route := range []string{"coal", "islands"} {
		for _, mode := range []string{"counter", "switch"} {
			t.Run(route+"/"+mode, func(t *testing.T) {
				p, _ := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
				start := p.f.Elapsed
				plan := &trialFittings{switchLead: mode == "switch"}
				if route == "coal" {
					plan.wearers = map[string]string{"coal_catch": "mira", "coal_lift": "rook", "coal_orr": "mira"}
				} else {
					plan.wearers = map[string]string{"shoal_chain": "mira", "shoal_reef": "rook"}
				}
				if root := os.Getenv("KITHLANDS_FITTING_PROOF"); root != "" {
					plan.proofs = filepath.Join(root, route, mode)
				}
				p.fittings = plan
				if route == "coal" {
					approachYard(p, 1)
					pilotYard(p, dir, false, 4)
					pilotSounding(p, dir, true)
					pilotKilnChoir(p, dir, 2, true)
				} else {
					pilotShoals(p, dir, 1)
					pilotLightship(p, dir, 1)
				}
				trialCheckpoint(p, dir)
				if p.f.Leader != 0 || p.wipes != 0 || p.v.Level != 20 {
					p.fail("unexpected end of trial")
				}
				for quest, id := range plan.wearers {
					gear := p.f.PaidQuests[quest].GearID
					if !slices.ContainsFunc(p.wear.upgrades, func(u bandUpgrade) bool {
						return u.id == gear && u.hero == id && u.source == "quest" && p.wear.items[u.id].worn > 0
					}) {
						t.Fatalf("%s did not wear an upgrade from %s", id, quest)
					}
				}
				for _, u := range p.wear.upgrades {
					if w := p.wear.items[u.id]; w.worn > 0 {
						t.Logf("FIT %s %s +%.1fs %s %s %s worn %.1fs", route, mode, u.at, u.hero, u.slot, rewardComparison(&u.change), w.worn)
					}
				}
				t.Logf("FINISH %s %s %.1fs downs %d min %d%%", route, mode, p.f.Elapsed-start, p.downs, p.low)
			})
		}
	}
}
