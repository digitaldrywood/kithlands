package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTowpathFits(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	hero := f.Lineup[0]
	f.Studies[hero] = heroStudy{Primaries: []string{"Leatherworking"}, Practice: map[string]int{"Leatherworking": 3}}
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	l := workshopAssignment(t, f, "bind_haul")
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("skipped boots")
	}
	f.questItem("done:"+l.Discovery.Prior+"_"+hero, 1)
	q, ok := f.workshopQuest(l)
	if !ok || !f.hasProfession("Logging") || !f.hasProfession("Herbalism") || f.tradeLevel("Leatherworking") != 1 {
		t.Fatal("lost entry or supplier")
	}
	f.Studies[hero].Practice["Leatherworking"] = 5
	f.warp(f.place(q.To).point)
	for id, n := range l.unlock.Needs {
		f.setCount(id, n)
	}
	f.commerce("make:" + l.unlock.ID)
	if !f.stocked(l.unlock) || len(f.Equipment) > 0 {
		t.Fatal("early fitting")
	}
	f.questItem("done:"+q.ID, 1)
	f.setCount("pitch", 0)
	f.commerce("make:" + l.unlock.ID)
	if f.count("riverhide") != 1 || f.count("deadfall") != 1 || len(f.Equipment) > 0 {
		t.Fatal("wasted hide without pitch")
	}
	count := 0
	for _, origin := range f.heroes {
		for _, job := range origin.Paths {
			f.Lineup[0] = origin.ID
			f.ClassChoices = map[string]string{origin.ID: job}
			r := l.unlock
			f.smithFit(&r)
			h := f.hero(origin.ID)
			if r.fittedOutput == nil || r.fittedOutput.Slot != "shoulders" || f.proficiency(h, *r.fittedOutput) != "" || !strings.Contains(r.Description, h.Title) || f.knowsPattern(r) != (origin.ID == hero) {
				t.Fatal("incorrect fit or owner", origin.ID, job)
			}
			count++
		}
	}
	t.Logf("Towpath %d class fittings", count)
}

func TestPilotTowpath(t *testing.T) {
	source := os.Getenv("KITHLANDS_HAUL_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_HAUL_REPLAY to an earned solo L10 Sunwash arrival without Leatherworking")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	c.dodgeWarnings, c.walkQuests, c.provisioned = true, true, true
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	proof := func(label string) {
		p.checkpoint(label)
		saveTowpath(t, p.f, label)
	}
	start, gold := p.f.Elapsed, p.f.Gold
	p.route("sun_back", "camp")
	pilotLeather(c)
	proof("boots")
	boots := p.f.Elapsed
	l, q := pilotDiscovery(t, p, "guild_riverhide", 0, proof)
	if p.f.count("riverhide") == 0 || p.f.count("deadfall") == 0 {
		p.fail("missing timber or spare hide")
	}
	if p.f.count("iron") == 0 {
		p.route("market", "buy:iron")
	}
	p.route(q.To, "make:sawstrip", "prepare:Logging:pack")
	if !p.f.Prepared["Logging"] {
		p.fail("cannot pack saw")
	}
	proof("packed")
	p.visit("apple")
	if p.f.Prepared["Logging"] || p.f.count("pitch") != 1 {
		p.fail("saw did not yield pitch")
	}
	if p.f.tradeLevel("Logging") < 2 {
		p.visit("moss")
	}
	p.visit(q.To)
	proof("choice")
	if !p.f.stocked(l.unlock) || p.f.tradeLevel("Logging") < 2 || len(p.f.Studies[p.f.Lineup[0]].Primaries) != 1 {
		p.fail("missing craft choice")
	}
	t.Logf("Towpath %.1fs (%.1fs from boots) %d→%d gold Leatherworking %d Logging %d", p.f.Elapsed-start, p.f.Elapsed-boots, gold, p.f.Gold, p.f.tradeLevel("Leatherworking"), p.f.tradeLevel("Logging"))
	for _, plan := range []string{"plain", "resin", "harness"} {
		t.Run(plan, func(t *testing.T) {
			runPath := restSaveCopy(t, path)
			run := restReplay(t, runPath)
			run.dodgeWarnings, run.provisioned = true, true
			trip := &pilgrimage{campaign: run, path: runPath, prepared: true}
			f := run.f
			hero := f.Lineup[0]
			before, old := f.gearBonus(hero), len(f.Equipment)
			wood, hide := f.count("deadfall"), f.count("riverhide")
			switch plan {
			case "plain":
				run.turn("")
				run.turn("")
			case "resin":
				run.turn("make:coat_plank")
				run.turn("")
			case "harness":
				run.turn("make:" + l.unlock.ID)
				if len(f.Equipment) != old+1 || f.Equipment[old].Slot != "shoulders" {
					run.fail("no harness")
				}
				run.turn("equip:" + f.Equipment[old].ID)
			}
			trip.checkpoint(plan)
			f = trip.f
			saveTowpath(t, f, plan)
			if plan != "plain" && (f.count("pitch") != 0 || f.count("deadfall") != wood-1) {
				run.fail("wrong pitch cost")
			}
			if (f.Buffs["Resin coat"] > f.Elapsed) != (plan == "resin") {
				run.fail("coating lost")
			}
			if plan == "harness" {
				if f.Equipment[old].OwnerID != hero || f.count("riverhide") != hide-1 || f.gearBonus(hero) == before {
					run.fail("lost fitted harness")
				}
				t.Logf("Harness %s %s L%d %+v → %+v", f.Equipment[old].Name, f.Equipment[old].Rarity, f.Equipment[old].Level, before, f.gearBonus(hero))
			} else if f.count("riverhide") != hide {
				run.fail("lost hide")
			}
			salt := restReplay(t, restSaveCopy(t, runPath))
			salt.dodgeWarnings, salt.provisioned = true, true
			road := &pilgrimage{campaign: salt, prepared: true}
			road.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
			pull := salt.f.Elapsed
			full := salt.f.Progress.HP[0]
			restPull(salt, "dive_bailiff")
			t.Logf("Towpath %s L10 Seal cutter %d→%d HP %.1fs mana %.1f", plan, full, salt.f.Progress.HP[0], salt.f.Elapsed-pull, salt.f.Mana[0])
			if plan == "resin" && salt.f.Buffs["Resin coat"] <= salt.f.Elapsed {
				salt.fail("coating expired on Salt road")
			}
			trip.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
			entered := f.Elapsed
			hp := f.Progress.HP[0]
			restPull(run, "rime_pack0")
			middle := f.Progress.HP[0]
			restPull(run, "rime_pack1")
			t.Logf("Towpath %s L8 East stair and Floe %d→%d→%d HP %.1fs mana %.1f", plan, hp, middle, f.Progress.HP[0], f.Elapsed-entered, f.Mana[0])
			if plan == "resin" && f.Buffs["Resin coat"] <= f.Elapsed {
				run.fail("coating expired during comparison")
			}
		})
	}
}

func saveTowpath(t *testing.T, f *fieldSession, label string) {
	t.Helper()
	if out := os.Getenv("KITHLANDS_HAUL_PROOF"); out != "" {
		if err := f.save(filepath.Join(out, label+".json")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTowpathCoating(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[9] - f.Progress.XP)
	hero := f.Lineup[0]
	f.Studies[hero] = heroStudy{Primaries: []string{"Leatherworking"}, Practice: map[string]int{"Leatherworking": 5, "Logging": 5}}
	l := workshopAssignment(t, f, "bind_haul")
	f.questItem("done:"+l.Quest.ID+"_"+hero, 1)
	f.warp(f.place(l.Quest.To).point)
	for id, n := range l.unlock.Needs {
		f.setCount(id, n)
	}
	var armor [3]int
	for i := range f.Progress.Size {
		_, armor[i], _ = f.bonus(i)
	}
	f.commerce("make:coat_plank")
	f = reloadOrders(t, f)
	due := f.Buffs["Resin coat"]
	if due <= f.Elapsed || f.count("riverhide") != 1 || f.stocked(l.unlock) {
		t.Fatal("missing tradeoff")
	}
	for i := range f.Progress.Size {
		_, now, _ := f.bonus(i)
		if now != armor[i]+3 {
			t.Fatal("missing party protection", i)
		}
	}
	f.Elapsed = due
	for i := range f.Progress.Size {
		_, now, _ := f.bonus(i)
		if now != armor[i] {
			t.Fatal("lingering coating", i)
		}
	}
}
