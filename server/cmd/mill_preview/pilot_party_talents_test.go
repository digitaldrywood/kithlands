package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestPilotPartyTalents(t *testing.T) {
	if os.Getenv("KITHLANDS_PARTY_TALENTS") != "1" {
		t.Skip("set KITHLANDS_PARTY_TALENTS=1 for the earned party talent comparison")
	}
	f, path := pilgrimWorld(t, 2048, "alden")
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100}
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	p.turn("guide:seen")
	p.origins([3]string{"alden", "rook", "mira"})
	p.vale()
	p.vaults()
	p.farRoads()
	p.visit("camp")
	for _, h := range p.f.heroes[:3] {
		p.turn("swap:" + h.ID)
	}
	p.orders()
	p.refit()
	p.rescue()
	p.checkpoint("Confluence")
	p.returnVoyage(0)
	p.compareTalentVoyage(1)
	p.returnVoyage(1)
	for round := 1; round <= 3 && p.v.Level < 15; round++ {
		p.contracts(round)
	}
	p.returnVoyage(2)
	p.compareTalentVoyage(2)
}

func (p *pilgrimage) compareTalentVoyage(tier int) {
	p.t.Helper()
	p.visit("camp")
	p.refit()
	level := p.f.rescue.Return.Tiers[tier].Level
	p.checkpoint(p.f.rescue.Return.TierNames[tier] + " camp")
	p.t.Logf("party route level %d XP %d personal %v training %d/%d/%d travel %.1fs combat %.1fs", p.v.Level, p.v.XP, p.f.heroLevels(p.f.Lineup, p.f.Masteries), p.f.Masteries["alden"].Training, p.f.Masteries["rook"].Training, p.f.Masteries["mira"].Training, float64(p.travel)/10, float64(p.combat)/10)
	if p.v.Level != level || p.f.tideIndex(p.f.Rescue) != tier || p.f.heroLevels(p.f.Lineup, p.f.Masteries) != [3]int{level, level, level} || p.f.Lineup != [3]string{"alden", "rook", "mira"} {
		p.fail("wrong company or expedition tier")
	}
	for _, schedule := range []string{"live", "prototype", "early"} {
		p.t.Run(p.f.rescue.Return.TierNames[tier]+"/"+schedule, func(t *testing.T) {
			c := earnedTalentCamp(t, p.path, schedule)
			c.techniqueHits = map[string]int{}
			for i, id := range c.f.Lineup {
				earnedTalentBuild(c, id, 0)
				_, rank := c.f.activeTechnique(i)
				want := 0
				if schedule == "early" && level >= 14 {
					want = 1
				}
				if schedule == "live" && rank == 0 || schedule != "live" && (rank != want || c.f.talentFrame(id).Spent != level-9) {
					c.fail("unexpected active party technique for " + id)
				}
			}
			c.measureTalentVoyage(tier)
		})
	}
}

func (c *campaign) measureTalentVoyage(tier int) {
	level := c.f.rescue.Return.Tiers[tier].Level
	start := c.f.Elapsed
	prior := c.f.Rescue.Clears
	pots := c.f.count("potion")
	c.startFrontier("frontier:accept:voyage", "frontier:reckoning")
	matched, last := 0, 0
	equalCombat, equalHits, equalLow := 0, 0, 100
	group := [3]int{level, level, level}
	for steps := 0; steps < 1300 && c.f.Rescue.Active; steps++ {
		switch {
		case c.v.Combat:
			sameLevel := c.v.Level == level && c.f.heroLevels(c.f.Lineup, c.f.Masteries) == group
			if last != c.encounters && sameLevel {
				for _, e := range c.f.Foes {
					if e.Chasing && e.Level == level && strings.HasPrefix(e.ID, "cf_tide_") && e.HP > 0 {
						matched++
						last = c.encounters
						break
					}
				}
			}
			sameFight := sameLevel && last == c.encounters
			c.fight()
			if sameFight {
				equalCombat, equalHits, equalLow = c.combat, c.tankHits, c.low
			}
		case c.v.Remaining > 0 || c.f.pending != "" || c.f.engaging != "":
			c.turn("")
		default:
			c.followFrontier()
		}
	}
	c.t.Logf("opening level %d matched %d encounters through %.1fs of combat, tank damage taken %d minimum HP %d%%", level, matched, float64(equalCombat)/10, equalHits, equalLow)
	c.t.Logf("Tide %d start level %d end %d matched %d/%d elapsed %.1fs combat %.1fs travel %.1fs tank damage taken %d healing %d minimum HP %d%% potions %d downs %d techniques %v", tier, level, c.v.Level, matched, c.encounters, c.f.Elapsed-start, float64(c.combat)/10, float64(c.travel)/10, c.tankHits, c.tankHeals, c.low, pots-c.f.count("potion"), c.downs, c.techniqueHits)
	if matched == 0 || equalCombat == 0 || c.f.Rescue.Clears != prior+1 || c.f.Rescue.Active {
		c.fail("unfinished matched voyage")
	}
}
