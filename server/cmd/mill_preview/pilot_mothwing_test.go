package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMothwing(t *testing.T) {
	source := os.Getenv("KITHLANDS_MOTHWING_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_MOTHWING_REPLAY to the earned ingredients save from TestGlasswingExpedition")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"plain", "joint"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "pendant.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, collectNearby: true}
			p := &pilgrimage{campaign: c, path: path, prepared: true, previous: f.Elapsed}
			proof := func(label string) {
				t.Helper()
				if dest := os.Getenv("KITHLANDS_MOTHWING_PROOF"); dest != "" {
					if err := p.f.save(filepath.Join(dest, mode+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			neck := func() fieldItem { return p.f.rewardLoadout(p.f.hero("mira")).worn["neck"] }
			start, gold := p.f.Elapsed, p.f.Gold
			previous := neck()
			t.Logf("Mira L%d %s L%d %v", p.f.heroLevel("mira"), previous.Name, previous.Level, p.f.gearBonus("mira"))
			joint := mode == "joint"
			if joint {
				pin := p.project("Alchemy", false)
				p.turn("equip:" + pin)
				p.route("apiary", "moss", "distillery", "make:guild_deepamber")
			}
			t.Logf("%s %.1fs stock %v", mode, p.f.Elapsed-start, p.f.Goods)
			ready := false
			for _, trade := range p.v.Professions {
				if trade.Name == "Herbalism" {
					t.Log("suggestion", trade.Suggested)
					ready = trade.Suggested == p.f.economy.Projects["Herbalism"].Recipe.ID
				}
			}
			if !ready {
				t.Fatal("no Mothwing suggestion")
			}
			proof("offer")
			id := p.project("Herbalism", joint)
			item := reviewedGear(t, p.f, id)
			t.Logf("%s %s cost %dg L%d %s delta %+v", mode, item.Name, gold-p.f.Gold, item.Level, item.Rarity, item.Change)
			proof("review")
			p.turn("equip:" + id)
			p.checkpoint("New pendant")
			if neck().ID != id {
				t.Fatal("lost pendant")
			}
			equipped := p.f.Elapsed
			t.Logf("Mira %v fitted in %.1fs net %+d gold", p.f.gearBonus("mira"), equipped-start, p.f.Gold-gold)
			oil := p.f.count("blueoil")
			for _, site := range []string{"marsh", "mint", "fern", "well", "redcap", "moss"} {
				if p.f.count("blueoil") > oil {
					break
				}
				if p.f.Refill[site] <= p.f.Elapsed {
					p.visit(site)
				}
			}
			if p.f.count("blueoil") <= oil {
				p.fail("no blue oil")
			}
			proof("perk")
			lead := tank
			p.input(fieldCommand{Leader: &lead})
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
			p.pressure = &partyPressure{}
			proof("hunt")
			pilotSaltSound(p, true, 2, 4)
			pilotMintCollar(p, 1, true, func() {
				if neck().ID != id {
					t.Fatal("unexpected replacement")
				}
				lead = healer
				p.input(fieldCommand{Leader: &lead})
				q := p.f.secondToll.mint.Jobs[3].Quest
				p.visit(q.NPC)
				t.Logf("Collar worn %.1fs, new terms %+v", p.f.Elapsed-equipped, p.f.keepsakeChoices(q))
				proof("choice")
			})
			q := p.f.secondToll.mint.Jobs[3].Quest
			receipt := p.f.PaidQuests[q.ID]
			if receipt.GearHeroID != "mira" {
				t.Fatal("wrong collar recipient", receipt)
			}
			t.Logf("L%d kept %s new reward %s, Mira %v", p.f.level(), neck().Name, receipt.Loot, p.f.gearBonus("mira"))
			proof("end")
		})
	}
}
