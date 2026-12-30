package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedVaneRoad(t *testing.T) {
	root := os.Getenv("KITHLANDS_VANE")
	if root == "" {
		t.Skip("requires trio.json before Ren")
	}
	p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, "trio.json"), "bird")
	c := p.campaign
	p.previous = c.f.Elapsed
	if c.f.hasProfession("Logging") || c.v.Level < 13 {
		c.fail("expected the untrained Saltglass party")
	}
	p.route("salt_back", "sun_back", "camp", "trade:learn:Leatherworking")
	if !c.f.hasProfession("Logging") || !c.f.hasProfession("Leatherworking") {
		c.fail("missing woodcutting")
	}
	start := c.f.Elapsed
	pilotLogging(c)
	save("ramp")
	l, q := pilotDiscovery(t, p, "sawstrip", 0, func(stage string) { p.checkpoint(stage) })
	for _, id := range []string{"apple", "redcap", "moss_east"} {
		if c.f.stocked(l.unlock) {
			break
		}
		if c.f.Refill[id] <= c.f.Elapsed {
			p.visit(id)
		}
	}
	p.visit(q.To)
	j := len(c.f.Equipment)
	c.turn("make:" + l.unlock.ID)
	if len(c.f.Equipment) != j+1 {
		c.fail("no keelbird")
	}
	bird := c.f.Equipment[j]
	c.turn("equip:" + bird.ID)
	if !c.f.Equipment[j].Equipped {
		c.fail("unworn keelbird")
	}
	save("keelbird")
	t.Logf("Vale trade %.1fs, %s, Logging practice %d plank %d heartwood %d", c.f.Elapsed-start, bird.Name, c.f.tradeXP("Logging"), c.f.count("plank"), c.f.count("heartwood"))
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	pilotSaltWorks(p, false, 4)
	p.sharesRecovery()
	pilotSaltSound(p, false, 2, 3)
	pilotMint(p, 2, false)
	p.checkpoint("Keelbird at the Mint")
	if !c.f.done("salt_wages") || c.v.Level != 15 || c.wipes > 0 {
		c.fail("failed to reach Mint")
	}
	save("mint")
}

func TestEarnedVane(t *testing.T) {
	source := os.Getenv("KITHLANDS_VANE_MINT")
	if source == "" {
		t.Skip("requires the Keelbird Mint save from TestEarnedVaneRoad")
	}
	dir := trialBandDir(t)
	p, _ := reservePilot(t, source, dir)
	if p.v.Level != 15 || !p.f.done("salt_wages") || !p.f.hasProfession("Logging") || p.f.done(shoalPass) {
		t.Fatal("expected a Logging crew at the Mint")
	}
	p.continuous = true
	p.pressure = &partyPressure{}
	p.roles = &roadRoles{}
	p.roadOrders("preset")
	p.roadAid = &roadRecovery{packed: true}
	p.fittings = &trialFittings{compare: true}
	save := func(stage string) {
		if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
			path := filepath.Join(dest, "bird-"+stage+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal(path)
			}
			if err := p.f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	pilotShoals(p, dir, 1)
	save("islands")
	pilotLightshipEnd(p, dir, 1, func() {
		save("dock")
		pilotVane(p, dir, save)
		pilotHelmWatch(p, dir, "mint", save)
	})
	if p.wipes != 0 || !p.f.done("shoal_master") || p.f.Marks[watchWon] != 1 {
		t.Fatal("incomplete voyage")
	}
}

func TestVaneAccess(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	if f.secondToll.shoals.vane != nil {
		t.Fatal("commission on normal cap")
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "direct.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.shoals.vane
	f.questItem("done:"+d.Quest.After, 1)
	if len(f.vaneBook(nil)) != 0 {
		t.Fatal("untrained access")
	}
	f.schoolAction("learn:Logging")
	if !f.hasProfession(d.Trade) || len(f.vaneBook(nil)) != 0 {
		t.Fatal("skipped the Vale carving")
	}
	f.practice(d.Trade, 5)
	f.questItem("done:"+d.Lesson+"_"+f.Lineup[f.Leader], 1)
	if len(f.vaneBook(nil)) != 1 {
		t.Fatal("direct Logging")
	}
	f.questItem("accepted:"+vaneQuest, 1)
	f.Leader = 1
	f.vaneCut(d.Cuts[0].Site)
	if f.progress(d.Quest) != 0 {
		t.Fatal("credited an untrained companion")
	}
	f.Leader = 0
	for _, s := range d.Cuts {
		f.vaneCut(s.Site)
		f.vaneCut(s.Site)
	}
	if q := f.vaneBook(nil)[0]; q.To != d.Bench || q.lessonRecipe != d.Recipe || f.progress(q) != 2 {
		t.Fatal("missing replacement recipe or doubled harvest")
	}
	f.setCount(d.Plank, 1)
	f.setCount(d.Core, 1)
	if f.vaneWood(d) != d.Core {
		t.Fatal("Logging-only heartwood substitution")
	}
	f.Equipment = append(f.Equipment, fieldItem{Slot: "neck", Name: d.bird})
	f.questItem(d.Quest.Event, 1)
	if _, options := f.vaneOptions(d); len(options) != 2 {
		t.Fatal("expected helm and sawyers")
	}
	boss := f.secondToll.shoals.Jobs[16].Quest
	f.questItem("accepted:"+boss.ID, 1)
	f.questItem(boss.Event, 2)
	if _, options := f.vaneOptions(d); len(options) != 1 || options["vane:0:yard:"+d.Core] == "" {
		t.Fatal("offered helm after captain defeated")
	}
	f.questItem(lightActive, haulCrew)
	l := f.secondToll.shoals.Lightship
	wheel := f.place(f.shoalStep(16, 1).Site).point
	check := func(want float64) {
		t.Helper()
		var e foeState
		if !f.winchPull(&e, l.Phases[0].Name, wheel, 1, 1, true) || e.HelmCut || e.Stun != 0 {
			t.Fatal("stagger without a clean dodge")
		}
		if !f.winchPull(&e, l.Phases[0].Name, wheel, 1, 0, false) || !e.HelmCut || e.Stun != want {
			t.Fatal("wheel stagger", e.Stun, want)
		}
	}
	f.questItem(vaneRoute, 1)
	check(l.Winch.Stagger)
	f.questItem("done:"+vaneQuest, 1)
	check(l.Winch.Stagger + d.Seconds)
	f.questItem(vaneRoute, 1)
	check(l.Winch.Stagger)
}

func TestEarnedVaneDock(t *testing.T) {
	source := os.Getenv("KITHLANDS_VANE_DOCK")
	if source == "" {
		t.Skip("requires bird-dock from the earned Keelbird voyage")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, source, "fitting")
	pilotVane(p, dir, save)
}

func pilotVane(p *pilgrimage, dir string, save func(string)) {
	c := p.campaign
	f := c.f
	d := f.secondToll.shoals.vane
	if !f.done(d.Quest.After) || !f.vaneCarver(d) || !f.vanePendant(d) || f.done("shoal_master") {
		c.fail("missing pendant or drydock route")
	}
	start, encounters := f.Elapsed, c.encounters
	c.t.Logf("Start %.1fs %d deadfall %d planks %d pitch %d heartwood %d iron", start, f.count("deadfall"), f.count(d.Plank), f.count(d.Pitch), f.count(d.Core), f.count("iron"))
	c.acceptQuest(vaneQuest)
	save("offer")
	if !f.Prepared[d.Trade] && f.count("sawstrip") == 0 && f.count("iron") > 0 {
		if f.count("deadfall") == 0 {
			c.visit(d.Apple)
		}
		c.visit(d.Bench)
		c.turn("make:sawstrip")
	}
	if !f.Prepared[d.Trade] && f.count("sawstrip") > 0 {
		c.turn("prepare:Logging:pack")
	}
	for i, s := range d.Cuts {
		c.visit(s.Site)
		if f.progress(d.Quest) != i+1 {
			c.fail("harvest " + s.Site)
		}
	}
	if f.count(d.Pitch)+f.count(d.Core) == 0 || f.count("deadfall") < 4 {
		if f.Refill[d.Apple] <= f.Elapsed {
			c.visit(d.Apple)
		}
	}
	c.visit(d.Bench)
	for range 2 {
		if f.count(d.Plank) >= 2 {
			break
		}
		c.turn("make:split_plank")
	}
	wood := f.vaneWood(d)
	if wood == "" || f.count(d.Plank) < 2 {
		c.fail("missing fitting or service supplies")
	}
	pierChoice(c, d.Mast, ":east")
	if f.Marks[vaneTurn] != 1 || f.progress(d.Quest) != 2 {
		c.fail("failed direction was accepted")
	}
	pierChoice(c, d.Mast, ":west")
	save("choice")
	path := filepath.Join(c.t.TempDir(), "choice.json")
	if err := f.save(path); err != nil {
		c.t.Fatal(err)
	}
	c.t.Logf("Vane %.1fs to choice %d encounters, %s, planks %d", f.Elapsed-start, c.encounters-encounters, wood, f.count(d.Plank))
	yard, saveYard := earnedDrillFrom(c.t, dir, path, "yard")
	commission := func(run *pilgrimage, option string, mark int) {
		hero := run.f
		before, stock := hero.count(d.Plank), hero.count(wood)
		pierChoice(run.campaign, d.Mast, ":"+option+":"+wood)
		if hero.Marks[vaneRoute] != mark || hero.count(d.Plank) != before-1 || hero.count(wood) != stock-1 || !hero.vanePendant(d) {
			run.fail("bad vane charge " + option)
		}
		run.visit(d.Quest.NPC)
		run.campaign.claim(vaneQuest)
	}
	commission(yard, "yard", 2)
	trialCheckpoint(yard, dir)
	y := yard.f
	before := y.count(d.Plank)
	if !y.done(vaneQuest) || y.Marks[vaneRoute] != 2 {
		c.fail("lost sawyers")
	}
	pierChoice(yard.campaign, d.Mast, ":coat")
	if y.Buffs[d.Coat] <= y.Elapsed || y.count(d.Plank) != before-1 {
		yard.fail("no coating")
	}
	y.vaneReply(d.Mast, "vane:3:coat")
	if y.count(d.Plank) != before-1 {
		yard.fail("duplicate service")
	}
	saveYard("coated")
	commission(p, "helm", 1)
	save("helm")
}
