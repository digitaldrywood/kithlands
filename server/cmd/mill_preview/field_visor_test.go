package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestReedshadeFits(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[7] - f.Progress.XP)
	hero := f.Lineup[0]
	l := workshopAssignment(t, f, "field_blotter")
	r := l.unlock
	f.Studies[hero] = heroStudy{Primaries: []string{"Weaving"}, Practice: map[string]int{"Weaving": 3}}
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("skipped lifeline")
	}
	f.questItem("done:"+l.Discovery.Prior+"_"+hero, 1)
	f.Progress.XP = f.rules.Levels[6] - f.XPCredit
	if _, ok := f.workshopQuest(l); ok {
		t.Fatal("early visor")
	}
	f.Progress.XP = f.rules.Levels[7] - f.XPCredit
	q, ok := f.workshopQuest(l)
	if !ok || f.tradeLevel("Weaving") != 1 {
		t.Fatal("cannot train through order")
	}
	f.Studies[hero].Practice["Weaving"] = 5
	f.warp(f.place(q.To).point)
	f.setCount("weircloth", 1)
	f.setCount("reed", 1)
	f.commerce("make:" + r.ID)
	if len(f.Equipment) > 0 || !f.stocked(r) {
		t.Fatal("early fitting")
	}
	f.questItem("done:"+q.ID, 1)
	f.setCount("reed", 0)
	f.commerce("make:" + r.ID)
	if len(f.Equipment) > 0 || f.count("weircloth") != 1 {
		t.Fatal("wasted brocade")
	}
	count := 0
	for _, origin := range f.heroes {
		for _, job := range origin.Paths {
			f.Lineup[0] = origin.ID
			f.ClassChoices = map[string]string{origin.ID: job}
			fitted := r
			f.smithFit(&fitted)
			h := f.hero(origin.ID)
			if fitted.fittedOutput == nil || fitted.fittedOutput.Slot != "head" || f.proficiency(h, *fitted.fittedOutput) != "" || !strings.Contains(fitted.Description, h.Title) || f.knowsPattern(r) != (origin.ID == hero) {
				t.Fatal("wrong role or owner", origin.ID, job)
			}
			count++
		}
	}
	t.Logf("Reedshade %d class fittings", count)
}

func TestPilotReedshade(t *testing.T) {
	source := os.Getenv("KITHLANDS_VISOR_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_VISOR_REPLAY to a solo arrival at Rime or Sunwash without Weaving")
	}
	path := restSaveCopy(t, source)
	c := restReplay(t, path)
	c.dodgeWarnings, c.walkQuests, c.provisioned = true, true, true
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	proof := func(label string) {
		p.checkpoint(label)
		if out := os.Getenv("KITHLANDS_VISOR_PROOF"); out != "" {
			if err := p.f.save(filepath.Join(out, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	start, gold := p.f.Elapsed, p.f.Gold
	hero := p.f.Lineup[p.f.Leader]
	if p.f.anchor().dist(p.f.place("rime_back").point) < p.f.anchor().dist(p.f.place("sun_back").point) {
		p.route("rime_back", "camp")
	} else {
		p.route("sun_back", "camp")
	}
	pilotWeaving(c)
	proof("knot")
	knot := p.f.Elapsed
	c.approachQuest("use:plot")
	c.turn("seed:flax")
	for range 11 {
		if len(c.v.Channels) == 0 {
			c.fail("no irrigation")
		}
		a := c.v.Channels[0]
		if !a.Board {
			c.turn(a.Command + "b")
			break
		}
		c.turn(a.Command + strconv.Itoa(plotChoice(a.Wet)))
	}
	l, q := pilotDiscovery(t, p, "field_blotter", 0, proof)
	if p.f.tradeLevel("Weaving") < l.unlock.Level {
		p.fail("insufficient practice")
	}
	p.visit("millrace")
	w := p.f.economy.Husbandry.Waters["millrace"]
	for range len(w.Pulls) + 1 {
		if len(p.v.Angling) == 0 {
			p.fail("no fishing")
		}
		a := p.v.Angling[0]
		p.turn(a.Command + lineChoice(p.f.Lines[a.ID], w))
	}
	p.visit("plot")
	if p.f.count("rootgold") == 0 || p.f.count("opalscale") == 0 {
		p.fail("missing brocade ingredients")
	}
	p.route(q.To, "make:weircloth")
	proof("bench")
	old := len(p.f.Equipment)
	before := p.f.gearBonus(hero)
	cloth, reed := p.f.count("weircloth"), p.f.count("reed")
	p.turn("make:" + l.unlock.ID)
	if len(p.f.Equipment) != old+1 || p.f.count("weircloth") != cloth-1 || p.f.count("reed") != reed-1 {
		p.fail("wrong fitting cost")
	}
	visor := p.f.Equipment[old]
	if visor.Slot != "head" || !strings.HasPrefix(visor.Name, l.unlock.Name) {
		p.fail("wrong fit")
	}
	proof("crafted")
	plain := restSaveCopy(t, path)
	p.turn("equip:" + visor.ID)
	proof("fitted")
	if p.f.Equipment[old].OwnerID != hero || p.f.gearBonus(hero) == before {
		p.fail("missing fitted visor")
	}
	t.Logf("Reedshade %.1fs (%.1fs from knot) %d→%d gold %s %s L%d %+v → %+v", p.f.Elapsed-start, p.f.Elapsed-knot, gold, p.f.Gold, visor.Name, visor.Rarity, visor.Level, before, p.f.gearBonus(hero))

	for _, equipped := range []bool{false, true} {
		run := restReplay(t, restSaveCopy(t, plain))
		if equipped {
			run.turn("equip:" + visor.ID)
		} else {
			run.turn("")
		}
		if (run.f.Equipment[old].OwnerID == hero) != equipped {
			run.fail("unexpected visor state")
		}
		run.dodgeWarnings, run.provisioned = true, true
		trip := &pilgrimage{campaign: run}
		trip.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
		entered := run.f.Elapsed
		hp := run.f.Progress.HP[0]
		restPull(run, "rime_pack0")
		t.Logf("East stair L8 fitted=%v %d→%d HP %.1fs", equipped, hp, run.f.Progress.HP[0], run.f.Elapsed-entered)
	}
}
