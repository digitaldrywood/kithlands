package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestEarnedWalkingWood(t *testing.T) {
	source := os.Getenv("KITHLANDS_WOOD_ROAD")
	if source == "" {
		t.Skip("requires earned active Lightship homecoming")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, source, "wood")
	c := p.campaign
	if !c.f.done(diveFinal) || c.f.done("wood_rings") || c.f.Progress.Size != 3 || c.v.Level != 20 {
		c.fail("expected earned Lightship trio")
	}
	p.continuous = true
	start, xp, coins := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
	p.route("salt_out")
	pilotWood(p, dir, 1, c.f.woodIndex())
	pierChoice(c, woodCart, ":cross")
	pilotWoodWatch(p, dir, 1, func(string) {})
	save("lamp")
	pilotWoodMender(p, dir, 1, 0)
	pierChoice(c, woodHome, ":cross")
	pilotWoodYard(p, dir, 1, 1)
	pierChoice(c, woodCart, ":cross")
	save("yard")
	pilotWrenhook(p, dir, 1, 0)
	pilotGarth(p, dir, 1, 1)
	pilotWhale(p, dir, 0, 0, "")
	c.visit("wood_cot")
	save("bell")
	pilotWestBell(p, dir, 1, 0)
	pierChoice(c, c.f.woodCradle(false), ":cross")
	pierChoice(c, c.f.woodWatchStand(), ":watch")
	save("well")
	runRootboundWell(p, dir, 1, 1)
	pierChoice(c, c.f.woodCradle(true), ":cross")
	pilotDew(p, dir, "night", 0)
	pilotBellPull(p, dir, func(string) {}, false)
	p.continuous = false
	trialCheckpoint(p, dir)
	for _, j := range c.f.secondToll.wood.Jobs {
		if !c.f.done(j.Quest.ID) {
			c.fail("unfinished " + j.Quest.ID)
		}
	}
	save("complete")
	t.Logf("Complete Walking Wood %d jobs %.1fs travel %.1fs combat %.1fs kills %d downs %d wipes %d XP %d gold %d", len(c.f.secondToll.wood.Jobs), c.f.Elapsed-start, float64(c.travel)/10, float64(c.combat)/10, c.kills, c.downs, c.wipes, c.f.Progress.XP-xp, c.f.Gold-coins)
}

func TestEarnedSchoolRoad(t *testing.T) {
	schoolRoad(t, false)
}

func TestEarnedWoodFrontier(t *testing.T) {
	schoolRoad(t, true)
}

func schoolRoad(t *testing.T, frontier bool) {
	root := os.Getenv("KITHLANDS_LAMP_SAVES")
	if root == "" {
		t.Skip("requires solo and active Lightship returns")
	}
	rules := trialBandDir
	level := 20
	if frontier {
		rules, level = frontierBandDir, 21
	}
	dir := rules(t)
	bands := frontierBands(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			label := name
			if frontier {
				label += "-frontier"
			}
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-home.json"), label)
			c, f := p.campaign, p.f
			if !f.done(diveFinal) || f.done("wood_rings") || f.done("shelf_parallax") || c.v.Level != 20 || f.Progress.Size != 1+2*side {
				c.fail("expected untouched shore jobs")
			}
			p.continuous = true
			start, baseline := f.Elapsed, f.Progress.XP
			p.route("salt_out")
			pilotWood(p, dir, side, f.woodIndex())
			first := f.Progress.XP
			visible := func(id string) bool {
				return slices.ContainsFunc(f.woodBook(nil), func(q questDef) bool { return q.ID == id })
			}
			if visible("wood_burr") == frontier || !visible("wood_tokens") {
				c.fail("wrong level 20 options")
			}
			pilotWoodSchool(p)
			extra := f.Progress.XP - first

			save("school")
			before := f.Progress.XP
			pilotShelf(p, dir, side)
			if f != c.f || c.wipes != 0 || f.activeLevel() != level {
				c.fail("lost the party or exceeded trial")
			}
			xp, handed := 0, 0
			for _, b := range bands[:2] {
				for i, q := range b.jobs {
					r, ok := f.PaidQuests[q.ID]
					if !ok {
						continue
					}
					if b.levels[i] != 20 || r.XP != q.XP {
						c.fail("not a first-level award " + q.ID)
					}
					xp += r.XP
					handed++
				}
			}
			levels := f.rules.Levels
			cost := 2*(levels[19]-levels[18]) - (levels[18] - levels[17])
			earned := f.Progress.XP - baseline
			if handed != 9 || xp != 2220 || earned < xp || xp < cost {
				c.fail("school road requires repeat credit")
			}
			t.Logf("School road %d jobs %.1fs travel %.1fs combat %.1fs kills %d downs %d wipes %d wood %d side jobs %d shelf %d net XP %d, quest XP %d vs projected cost %d", handed, f.Elapsed-start, float64(c.travel)/10, float64(c.combat)/10, c.kills, c.downs, c.wipes, first-baseline, extra, f.Progress.XP-before, earned, xp, cost)
			save("school-return")
			if frontier {
				if !visible("wood_burr") || !visible("wood_skids") || visible("wood_thimble") {
					c.fail("wrong level 21 options")
				}
				start, baseline, kills := f.Elapsed, f.Progress.XP, c.kills
				pilotWoodYardUntil(p, dir, side, side, 4)
				if f.activeLevel() != 21 || f.Marks[woodIron] != side+1 || f.Progress.XP-baseline < 525 || visible("wood_axle") || c.kills-kills != side || c.wipes > 0 {
					c.fail("lost barrel choice or wrong gear gate")
				}
				t.Logf("Arrived L%d with %d XP. Barrel road %.1fs, %d kills, %d XP, %d downs", level, baseline, f.Elapsed-start, c.kills-kills, f.Progress.XP-baseline, c.downs)
				save("barrel")
			}
			p.continuous = false
			trialCheckpoint(p, dir)
			if frontier && (p.f.activeLevel() != 21 || !p.f.done("wood_hoop") || p.f.Marks[woodIron] != side+1) {
				p.fail("lost barrel upon reload")
			}
		})
	}
}

func TestWoodFrontierLevels(t *testing.T) {
	forecast := frontierBands(t)[0]
	for _, frontier := range []bool{false, true} {
		dir := trialBandDir
		if frontier {
			dir = frontierBandDir
		}
		f, err := testGame(t).newField(dir(t), "")
		if err != nil {
			t.Fatal(err)
		}
		d := &f.secondToll.wood
		if len(d.Jobs) != len(forecast.jobs) || len(d.Frontier.Quests) != len(forecast.jobs) || len(d.Frontier.Patrols) != 12 {
			t.Fatal("incomplete Walking Wood levels")
		}
		for i, j := range d.Jobs {
			want := 20
			if frontier {
				want = forecast.levels[i]
			}
			if j.Quest.ID != forecast.jobs[i].ID || j.Quest.Level != want {
				t.Fatalf("%s got L%d want L%d", j.Quest.ID, j.Quest.Level, want)
			}
		}
		for id, lv := range d.Frontier.Patrols {
			if !frontier {
				lv = 20
			}
			i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
			if i < 0 || !f.inWood(f.world.Patrols[i].point) || f.world.Patrols[i].Level != lv || f.Foes[i].ID != id || f.Foes[i].Level != lv {
				t.Fatalf("expected %s at L%d", id, lv)
			}
		}
	}
}

func TestEarnedBarrelRoad(t *testing.T) {
	root := os.Getenv("KITHLANDS_BARREL_SAVES")
	if root == "" {
		t.Skip("requires earned solo and active frontier barrel returns")
	}
	dir := frontierBandDir(t)
	for side, name := range []string{"solo", "active"} {
		t.Run(name, func(t *testing.T) {
			g, _ := frontierGame(t, dir)
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-frontier-barrel.json"), name)
			f := p.f
			if f.activeLevel() != 21 || f.Progress.Size != 1+side*2 || !f.done("wood_hoop") || f.done("wood_register") || !f.done(shelfWatch) || f.done("shelf_trace") {
				p.fail("expected first visit to Itta at L21")
			}
			p.continuous = true
			orders := os.Getenv("KITHLANDS_WOOD_ORDERS") == "1"
			pilotBarrelRoad(p, side, save, orders)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.activeLevel() != 24 || p.f.TalentPlan.OpenThrough != 30 {
				p.fail("lost frontier progress")
			}
		})
	}
}

func pilotFrontierToBasin(p *pilgrimage, dir string, side int) {
	p.t.Helper()
	pilotBarrelRoad(p, side, func(string) {}, os.Getenv("KITHLANDS_WOOD_ORDERS") == "1")
	trialCheckpoint(p, dir)
}

func pilotBarrelJob(p *pilgrimage, side, i int) questDef {
	c, f := p.campaign, p.f
	j := f.secondToll.wood.Jobs[i]
	q := j.Quest
	c.acceptQuest(q.ID)
	for n := range j.Steps {
		s := f.woodStep(i, n)
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, ":"+f.woodToken(i, n, k)) }
		switch {
		case i == woodLodgingJob && n == 0 || i == 5 && n == 2:
			press(side)
		case i == 7 && n == 1:
			press(2 - f.Marks[woodShaft])
		case i == 6 && n == 1:
			press(0)
			c.turn("reply:toll:" + s.Site + ":" + f.woodToken(i, n, 1))
			c.turn("reply:toll:" + s.Site + ":" + f.woodToken(i, n, side))
		default:
			press(s.Correct)
		}
		if f.progress(q) != n+1 {
			c.fail("lost wood step " + s.Site)
		}
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	return q
}

func pilotBarrelRoad(p *pilgrimage, side int, save func(string), orders bool) {
	c, f := p.campaign, p.f
	downs, wipes := c.downs, c.wipes
	piles, serial := f.LootSerial, f.Serial
	start, xp, paid, kills, combat, walk := f.Elapsed, f.Progress.XP, len(f.PaidQuests), c.kills, c.combat, c.travel
	report := func(q questDef) {
		if !f.done(q.ID) || f.PaidQuests[q.ID].XP != q.XP || c.wipes > wipes || f != p.f {
			c.fail("lost or discounted " + q.ID)
		}
		c.t.Logf("Barrel road %s L%d XP %d (+%d) elapsed %.1fs kills %d combat %.1fs travel %.1fs downs %d", q.ID, f.level(), f.Progress.XP, f.Progress.XP-xp, f.Elapsed-start, c.kills-kills, float64(c.combat-combat)*fieldPulse.Seconds(), float64(c.travel-walk)*fieldPulse.Seconds(), c.downs-downs)
	}
	wood := func(i int) { report(pilotBarrelJob(p, side, i)) }
	shelf := func(i int) {
		j := f.secondToll.shelf.Jobs[i]
		q := j.Quest
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			s := f.shelfStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+f.shelfToken(i, n)+strconv.Itoa(k)) }
			switch {
			case i == yardScreen && n == 0:
				press(0)
				if f.Marks[shelfNight] == 2 {
					press(1)
				}
				press(2)
			case (i == yardTar || i == 5 || i == netShares) && n == 0:
				press(side)
			default:
				press(s.Correct)
			}
			if f.progress(q) != n+1 {
				c.fail("lost shelf step " + s.Site)
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
		report(q)
	}
	pierChoice(c, f.woodCradle(true), ":cross")
	wood(9)
	wood(14)
	wood(woodRegister)
	c.visit("wood_cot")
	wood(woodSkids)
	pierChoice(c, woodHome, ":cross")
	pierChoice(c, shelfSail, ":cross")
	if f.Progress.XP+f.secondToll.shelf.Jobs[yardFirst].Quest.XP+f.secondToll.shelf.Jobs[yardPrint].Quest.XP < f.nextLevelXP() {
		c.visit("shelf_hut")
		shelf(3)
	}
	save("tallow")
	c.visit("shelf_tallow")
	shelf(yardFirst)
	shelf(yardPrint)
	shelf(yardScreen)
	save("bell")
	c.visit("shelf_hut")
	if !f.done("shelf_trace") {
		shelf(3)
	}
	shelf(4)
	c.visit("shelf_lodge")
	shelf(mereFirst)
	shelf(mereSort)
	c.visit("shelf_inn")
	shelf(netBowls)
	shelf(netCreel)
	if f.level() < 23 {
		pierChoice(c, shelfBack, ":cross")
		pierChoice(c, woodCart, ":cross")
		c.visit("wood_cot")
		wood(woodThimble)
		if orders {
			pilotWoodOrder(c, 0, save)
		}
		wood(10)
		pierChoice(c, woodHome, ":cross")
		pierChoice(c, shelfSail, ":cross")
	}
	shelf(netShares)
	save("stays")
	c.visit("shelf_hut")
	shelf(5)
	c.visit("shelf_tallow")
	shelf(yardTar)
	pierChoice(c, shelfBack, ":cross")
	pierChoice(c, woodCart, ":cross")
	c.visit("wood_cot")
	if !f.done("wood_thimble") {
		wood(woodThimble)
		if orders {
			pilotWoodOrder(c, 0, save)
		}
	}
	wood(woodLodgingJob)
	save("yard")
	pierChoice(c, f.woodCradle(false), ":cross")
	for i := 5; i <= 7 && (f.level() < 24 || orders && i <= 6); i++ {
		wood(i)
	}
	if orders {
		pilotWoodOrder(c, 1, save)
	}
	pierChoice(c, f.woodCradle(true), ":cross")
	c.visit(woodHome)
	if f.basinPass(woodHome, "punt") != basinBack || f.level() != 24 || c.kills-kills < 4 || !f.done("wood_lodging") || !f.done("shelf_tar") || c.wipes != wipes {
		c.fail("did not reach 24 through both shores")
	}
	c.t.Logf("Basin transfer L%d XP %d (+%d) %d jobs elapsed %.1fs kills %d combat %.1fs travel %.1fs downs %d", f.level(), f.Progress.XP, f.Progress.XP-xp, len(f.PaidQuests)-paid, f.Elapsed-start, c.kills-kills, float64(c.combat-combat)*fieldPulse.Seconds(), float64(c.travel-walk)*fieldPulse.Seconds(), c.downs-downs)
	c.t.Logf("Wood loot %d new piles, %d new pieces, %d equipped", f.LootSerial-piles, f.Serial-serial, len(slices.DeleteFunc(slices.Clone(f.Equipment), func(g fieldItem) bool { return !g.Equipped })))
	save("level24")
}

func TestEarnedPressSalvage(t *testing.T) {
	root := os.Getenv("KITHLANDS_WOOD_SALVAGE")
	if root == "" {
		t.Skip("requires both level 24 returns from TestEarnedBarrelRoad")
	}
	dir := frontierBandDir(t)
	for i, run := range []struct{ name, bench, pattern, hero string }{
		{"solo", "coals", "bind_weirguard_shoulders", "alden"},
		{"active", "spool", "bind_moondrop_cloak", "mira"},
	} {
		t.Run(run.name, func(t *testing.T) {
			g, _ := frontierGame(t, dir)
			p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, run.name+"-level24.json"), run.name)
			c, f := p.campaign, p.f
			s := f.secondToll.wood.Mender.Salvage
			if f.level() != 24 || !f.done("wood_thimble") || !f.done("wood_pawl") || !f.woodSalvageOpen(s.Site) {
				c.fail("expected level 24 Wood return")
			}
			begin := f.Elapsed
			c.visit(s.Site)
			if c.v.Council == nil || len(c.v.Council.Replies) != 3 {
				c.fail("no salvage offer")
			}
			save("salvage")
			b := s.Shares[i]
			stock, trim := f.count(b.Stock), f.count(b.Trim)
			pick := "reply:" + c.v.Council.Replies[i].ID
			other := "reply:" + c.v.Council.Replies[1-i].ID
			c.turn("reply:" + c.v.Council.Replies[2].ID)
			if f.Marks[woodShare] != 0 || f.count(b.Stock) != stock || f.count(b.Trim) != trim {
				c.fail("took salvage on decline")
			}
			c.visit(s.Site)
			c.turn(pick)
			c.turn(pick)
			c.turn(other)
			if f.Marks[woodShare] != i+1 || f.count(b.Stock) != stock+2 || f.count(b.Trim) != trim+1 {
				c.fail("wrong salvage")
			}
			trialCheckpoint(p, dir)
			f = c.f
			if f.woodSalvageOpen(s.Site) {
				c.fail("duplicate salvage")
			}
			if i == 0 && !f.hasProfession("Blacksmithing") {
				c.turn("trade:learn:Blacksmithing")
			}
			site := f.place(woodPrefix + run.bench)
			c.visit(site.ID)
			r := hollowRecipe(t, f, run.pattern)
			if !r.CanMake || c.v.StationName != site.Name || r.StationName != site.Name {
				t.Fatalf("unavailable %s %s %s %s %v", r.ID, r.StationName, c.v.StationName, c.v.Message, r.Needs)
			}
			save("workshop")
			before := f.rewardLoadout(f.hero(run.hero))
			n := len(f.Equipment)
			c.tick("make:" + r.ID)
			if len(f.Equipment) != n+1 || f.count(b.Stock) != stock+2-r.Needs[b.Stock] || f.count(b.Trim) != trim {
				c.fail("wrong salvage consumption")
			}
			item := f.Equipment[n]
			diff := f.comparison(item, &before)
			c.tick("equip:" + item.ID)
			trialCheckpoint(p, dir)
			got := c.f.rewardLoadout(c.f.hero(run.hero)).worn[item.Slot]
			if got.ID != item.ID || got.Level != 24 || got.OwnerID != run.hero || max(diff.Power, diff.Armor, diff.Mana, diff.Haste, diff.Ward) <= 0 {
				t.Fatal("did not equip a real upgrade", got, diff)
			}
			t.Logf("Salvage %.1fs %s crafted %s level %d for %s %s", c.f.Elapsed-begin, site.Name, r.Name, got.Level, run.hero, rewardComparison(diff))
			save("worn")
		})
	}
}
