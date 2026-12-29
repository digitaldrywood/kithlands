package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPilotClassCoat(t *testing.T) {
	dir := os.Getenv("KITHLANDS_CLASS_FRESH")
	if dir == "" {
		t.Skip("requires an empty directory for the class route")
	}
	t.Setenv("KITHLANDS_REED", "1")
	t.Setenv("KITHLANDS_FREIGHT", "1")
	t.Setenv("KITHLANDS_SALT", "")
	for _, job := range []string{"spring", "chain"} {
		t.Run(job, func(t *testing.T) {
			c := pilotFounder(t, job)
			c.provisioned = job == "chain"
			p := pilotWinterLoads(c, "solo")
			if c.downs != 0 || len(p.f.freightCoats()) != 2 || p.v.Level != 10 {
				p.fail("no safe freight arrival")
			}
			if err := p.f.save(filepath.Join(dir, job+".json")); err != nil {
				t.Fatal(err)
			}
			kit := p.f.rewardLoadout(p.f.hero("alden"))
			for _, g := range p.f.freightCoats() {
				t.Logf("%s %s %s %s", job, g.Name, g.ArmorType, rewardComparison(p.f.comparison(g, &kit)))
			}
		})
	}
}

type classFitting struct {
	name   string
	coat   int
	gloves string
}

func TestPilotClassFittings(t *testing.T) {
	dir := os.Getenv("KITHLANDS_CLASS_COAT")
	if dir == "" {
		t.Skip("requires TestPilotClassCoat solo saves")
	}
	for _, job := range []string{"spring", "chain"} {
		t.Run(job, func(t *testing.T) {
			var start float64
			var kills int
			for _, mode := range []classFitting{
				{"keep", -1, ""},
				{"Kingfisher", -1, "Kingfisher"},
				{"Heron", -1, "Heron"},
				{"quick", 0, "Kingfisher"},
				{"guarded", 1, "Heron"},
			} {
				t.Run(mode.name, func(t *testing.T) {
					at, count := mode.run(t, dir, job)
					if start != 0 && (at != start || count != kills) {
						t.Fatal("unmatched encounter", at, count, start, kills)
					}
					start, kills = at, count
				})
			}
		})
	}
}

func (mode classFitting) run(t *testing.T, dir, job string) (float64, int) {
	path := restSaveCopy(t, filepath.Join(dir, job+".json"))
	c := restReplay(t, path)
	c.walkQuests, c.dodgeWarnings, c.provisioned = true, true, true
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	proof := func(stage string) {
		if err := p.f.save(filepath.Join(dir, job+"-"+mode.name+"-"+stage+".json")); err != nil {
			t.Fatal(err)
		}
	}
	hero := p.f.hero("alden")
	if hero.ClassID != job {
		p.fail("wrong class")
	}
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road")
	p.visit(p.f.secondToll.freight.Jobs[2].Steps[1].Site)
	coats := p.f.freightCoats()
	if len(coats) != 2 || p.v.Council == nil || len(p.v.Council.Replies) != 4 {
		p.fail("no linings")
	}
	if mode.coat >= 0 {
		proof("counter")
		coat := coats[mode.coat]
		p.turn("reply:" + p.v.Council.Replies[mode.coat+2].ID)
		p.turn("equip:" + coat.ID)
	} else {
		p.turn("")
		p.turn("")
	}
	p.saltArrival(1, func(q questDef) {
		proof("ready")
		c.tick("talk:" + q.ID)
		card := c.v.Council
		if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
			c.fail("missing gloves")
		}
		chosen := mode.gloves
		if chosen == "" {
			chosen = card.Errand.Choices[0].ID
		}
		kit := c.f.rewardLoadout(hero)
		prize := c.f.keepsakeGear(q, chosen)
		diff := c.f.comparison(prize, &kit)
		t.Logf("Offer %s %s %s %s %s", job, mode.name, hero.StarterArmor, kit.worn[prize.Slot].Name, rewardComparison(diff))
		c.turn("reply:complete:" + q.ID + ":" + chosen)
		if mode.gloves != "" {
			c.turn("equip:" + prize.ID)
		} else {
			c.turn("")
		}
		if !c.f.done(q.ID) || c.f.PaidQuests[q.ID].GearID != prize.ID {
			c.fail("lost receipt")
		}
	})
	kit := p.f.rewardLoadout(hero)
	if mode.coat >= 0 && kit.worn["body"].Affix != coats[mode.coat].Affix || (kit.worn["hands"].ID == p.f.PaidQuests[saltBell].GearID) != (mode.gloves != "") {
		p.fail("lost fitting")
	}
	proof("worn")
	p.visit("salt_camp")
	start, combat := c.f.Elapsed, c.combat
	power, armor, regen, haste, ward := c.f.memberBonuses(0)
	c.low = 100
	mana := c.f.Mana[0]
	restPullWith(c, "dive_snuffer", func() { c.fight(); mana = min(mana, c.f.Mana[0]) })
	t.Logf("Pull %s %s P%d A%d M%d H%d W%d at %.1fs %.1fs combat %d%% min HP %.1f min mana %d damage taken %d healing %d kills %d downs", job, mode.name, power, armor, regen, haste, ward, start, float64(c.combat-combat)/10, c.low, mana, c.tankHits, c.tankHeals, c.kills, c.downs)
	if c.downs > 0 || c.kills < 1 {
		c.fail("lost fight")
	}
	return start, c.kills
}
