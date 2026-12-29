package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFernwickParty(t *testing.T) {
	for _, class := range []string{"oath", "bloom"} {
		t.Run(class, func(t *testing.T) {
			f := marchingTrio(t)
			if class == "oath" {
				equipMixedParty(t, f)
			} else {
				f.ClassChoices = map[string]string{"mira": "bloom"}
				if err := f.loadRoster(&f.fieldRoster, 3); err != nil {
					t.Fatal(err)
				}
			}
			startProfileFight(t, f)
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			p := f.profilePair(healer).Normal
			p.Dispel, p.Cooldowns, p.Mana = true, "ready", 20
			setProfile(t, f, healer, "normal", p)
			const pad = "fern_pad"
			key := "poison:" + f.Lineup[striker]
			f.Members[striker], f.Members[healer] = f.Members[tank], f.Members[tank]
			f.give(pad, 2)
			f.Mana[healer] = 28
			f.Cooldowns[key] = 10
			f.autoDispel()
			f.startSupply(pad)
			if f.Cooldowns[key] != 0 || f.Mana[healer] != 20 || f.count(pad) != 2 {
				t.Fatal("class cure should save both pads", f.Progress.Message)
			}
			f.tickCooldowns(6)
			f.Cooldowns[key] = 10
			other := "curse:" + f.Lineup[striker]
			f.Cooldowns[other] = 5
			f.autoDispel()
			if f.Cooldowns[key] != 10 {
				t.Fatal("ignored mana reserve")
			}
			before := f.Progress.HP[striker]
			f.startSupply(pad)
			f.startSupply(pad)
			f.tickCooldowns(3)
			if f.Cooldowns[key] != 0 || f.Cooldowns[other] != 2 || f.count(pad) != 1 || f.Progress.HP[striker] != before || f.Mana[healer] != 20 {
				t.Fatal("failed to spare poisoned ally", f.Progress.Message)
			}
			f.Cooldowns[key] = 10
			f.Members[striker].X += formationTether + 1
			f.startSupply(pad)
			f.tickCooldowns(3)
			if f.count(pad) != 1 || f.Progress.HP[striker] >= before {
				t.Fatal("treated outside reach")
			}
		})
	}
}

func TestPilotFernwick(t *testing.T) {
	source := os.Getenv("KITHLANDS_FERN_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_FERN_REPLAY to an earned solo L10 Sunwash save without Tailoring")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	c.dodgeWarnings, c.walkQuests, c.provisioned = true, true, true
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	proof := func(label string) {
		p.checkpoint(label)
		if out := os.Getenv("KITHLANDS_FERN_PROOF"); out != "" {
			if err := p.f.save(filepath.Join(out, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	start, gold := p.f.Elapsed, p.f.Gold
	p.route("sun_back", "camp")
	pilotTailoring(c)
	proof("cuffs")
	cuffs := p.f.Elapsed
	l, q := pilotDiscovery(t, p, "fold_fern", 0, proof)
	p.visit(q.To)
	proof("bench")
	r := l.unlock
	roll, leaf := p.f.count(l.pattern.Output), p.f.count("fern")
	p.turn("make:" + r.ID)
	p.turn("consume:" + r.Output)
	if p.f.count(r.Output) != 1 || p.f.count(l.pattern.Output) != roll-1 || p.f.count("fern") != leaf-1 {
		p.fail("wrong cost or premature use")
	}
	proof("pad")
	t.Logf("Fernwick %.1fs (%.1fs from cuffs) %d→%d gold", p.f.Elapsed-start, p.f.Elapsed-cuffs, gold, p.f.Gold)
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
	proof("ready")
	compareFernwick(t, path, "rime_pack1", r.Output)
	p.route("sun_road", "salt_out", "salt_camp")
	proof("spill")
	compareFernwick(t, path, "dive_spill", r.Output)
}

func compareFernwick(t *testing.T, path, enemy, pad string) {
	t.Helper()
	var control int
	for _, use := range []bool{false, true} {
		run := restReplay(t, restSaveCopy(t, path))
		f := run.f
		run.dodgeWarnings, run.provisioned = true, true
		key := "poison:" + f.Lineup[0]
		var left float64
		restPullWith(run, enemy, func() {
			if left > 0 || f.Target != enemy {
				run.fight()
				return
			}
			if f.Cooldowns[key] <= 0 || f.channeling(0) {
				run.turn("")
				return
			}
			left = f.Cooldowns[key]
			if use {
				run.tick("consume:" + pad)
				if f.count(pad) != 0 || f.Cooldowns[key] != 0 {
					run.fail("failed in combat")
				}
			} else {
				run.tick("")
			}
		})
		if left <= 0 {
			run.fail("no poison observed")
		}
		for range 130 {
			run.tick("")
		}
		hp := f.Progress.HP[0]
		t.Logf("%s use=%v %.1fs poison %d HP mana %.1f", enemy, use, left, hp, f.Mana[0])
		if use {
			if hp <= control {
				run.fail("no avoided damage")
			}
			if out := os.Getenv("KITHLANDS_FERN_PROOF"); out != "" {
				if err := f.save(filepath.Join(out, enemy+"-spent.json")); err != nil {
					t.Fatal(err)
				}
			}
		} else {
			control = hp
		}
	}
}

func TestFernwickReplacement(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	hero := f.Lineup[0]
	f.Studies[hero] = heroStudy{Primaries: []string{"Tailoring"}, Practice: map[string]int{"Tailoring": 5}}
	l := workshopAssignment(t, f, "fold_fern")
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("skipped Jory’s cuffs")
	}
	f.questItem("done:"+l.Discovery.Prior+"_"+hero, 1)
	q, ok := f.workshopQuest(l)
	f.warp(f.place(q.NPC).point)
	if !ok || !f.questAction("quest:accept:"+q.ID) {
		t.Fatal("missing coat order")
	}
	f.warp(f.place(q.To).point)
	f.setCount("flax", 2)
	f.setCount("mint", 2)
	f.setCount("flaxlinen", 0)
	pulse(f, fieldCommand{Action: "make:" + l.Recipe})
	if f.workshopReady(l) || f.ingredientClaims().needed("flaxlinen") != 1 {
		t.Fatal("lost first roll")
	}
	f = reloadOrders(t, f)
	pulse(f, fieldCommand{Action: "make:" + l.Recipe})
	if !f.workshopReady(l) || f.progress(q) != 1 || f.ingredientClaims().needed("flaxlinen") != 2 {
		t.Fatal("both rolls should be protected")
	}
	if _, warning := f.supplyRisk("", map[string]int{"flaxlinen": 1}); warning == "" {
		t.Fatal("missing linen warning")
	}
	f.warp(f.place(l.Post).point)
	use(t, f, l.Post)
	card := f.conversation()
	if card == nil || len(card.Replies) != 2 {
		t.Fatal("missing coat")
	}
	reply := "reply:" + card.Replies[0].ID
	f.reply(reply)
	f.reply(reply)
	if f.count("flaxlinen") != 1 || f.progress(q) != 2 || f.knowsPattern(l.unlock) {
		t.Fatal("lost spare or premature handoff")
	}
}
