package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHelmWatch(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "watch.json")}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	q := f.secondToll.shoals.Jobs[16].Quest
	wheel := f.place(f.shoalStep(16, 1).Site).point
	f.questItem("accepted:"+q.ID, 1)
	start := func() {
		f.warpInFormation(wheel)
		f.questItem(q.Event, 1)
		f.questItem(lightActive, haulCrew)
		f.questItem(helmWatch, watchCalled)
		f.revivePatrol(lightCaptain)
		f.foe(lightCaptain).Chasing = true
		f.advanceHelmWatch()
	}
	start()
	xp, gold, wins, loot := f.Progress.XP, f.Gold, f.Progress.Wins, f.LootSerial
	for _, id := range []string{westMastiff, eastSlinger} {
		trialCheckpoint(p, dir)
		f = c.f
		guard, haul := f.foe(id), f.foe(lightCaptain)
		if guard == nil || !guard.Chasing || f.helmGuard() != id || haul == nil {
			t.Fatal("missing active watch", id)
		}
		if v := f.frame(false); f.watchHint() == "" || f.shoalStep(16, 1).Task != f.watchHint() {
			t.Fatal("lost tracker")
		} else {
			found := 0
			for _, foe := range v.Enemies {
				if foe.ID == id || foe.ID == lightCaptain {
					if foe.DrillHint != f.watchHint() {
						t.Fatal("lost watch instruction", foe.ID, foe.DrillHint)
					}
					found++
				}
			}
			if found != 2 {
				t.Fatal("missing visible watch", id)
			}
		}
		before := haul.HP
		f.hit(haul, tank, 9999, "attack")
		if haul.HP != before {
			t.Fatal("guard bypass")
		}
		f.hit(guard, tank, 9999, "attack")
		if guard.HP != 0 || guard.LootID != "" || xp != f.Progress.XP || gold != f.Gold || wins != f.Progress.Wins || loot != f.LootSerial {
			t.Fatal("guard paid", id)
		}
		if id == westMastiff {
			f.hit(haul, tank, 9999, "attack")
			f.advanceHelmWatch()
		}
	}
	f.recall()
	if f.Marks[helmWatch] != 0 || f.Marks[lightActive] != 0 || f.progress(q) != 0 || f.foe(lightCaptain) != nil || f.foe(eastSlinger) != nil {
		t.Fatal("recall left a partial battle")
	}
	start()
	f.foe(lightCaptain).disengage()
	f.advanceHelmWatch()
	if f.progress(q) != 0 || f.foe(westMastiff) != nil || f.Marks[helmWatch] != 0 {
		t.Fatal("leash left an orphan")
	}
}

func TestEarnedHelmWatch(t *testing.T) {
	src := os.Getenv("KITHLANDS_HELM_WATCH")
	if src == "" {
		t.Skip("requires a level 20 crew after lighting the ship")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"active", "ignore", "idle", "reload"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, mode)
			pilotHelmWatch(p, dir, mode, save)
		})
	}
}

func pilotHelmWatch(p *pilgrimage, dir, mode string, save func(string)) {
	c := p.campaign
	t := c.t
	f := c.f
	f.graveyards = true
	wasCollecting := c.collectNearby
	c.collectNearby = false
	defer func() { c.collectNearby = wasCollecting }()
	start := c.combat
	q := f.secondToll.shoals.Jobs[16].Quest
	if c.v.Level != 20 || f.Progress.Size != 3 || !f.done("shoal_light") || f.done(q.ID) {
		t.Fatal("expected a lightship crew before Haul")
	}
	if f.Marks["accepted:"+q.ID] == 0 {
		c.acceptQuest(q.ID)
	}
	s := f.shoalStep(16, 0)
	c.visit(s.Site)
	save("latch")
	replyPier(c, s.Site, ":"+f.shoalAnswer(16, 0, 1, s))
	if f.Marks[helmWatch] != watchCalled {
		c.fail("no call")
	}
	if c.pressure == nil {
		c.pressure = &partyPressure{}
	}
	c.input(fieldCommand{Formation: "spread"})
	wheel := f.place(f.shoalStep(16, 1).Site).point
	e := f.foe(lightCaptain)
	approach := wheel
	if mode == "ignore" {
		approach.X += 6
	}
	c.input(fieldCommand{Go: true, point: approach})
	for k := 0; k < 60 && e.dist(f.anchor()) > 12 && !c.v.Combat; k++ {
		c.turn("")
	}
	c.turn("engage:" + lightCaptain)
	seen := map[string]bool{}
	d := &f.secondToll.shoals.Lightship
	chains, waves := 0, 0
	prior := ""
	share := os.Getenv("KITHLANDS_TWIN_ROOTS") == "1" && f.done(rootQuest)
	for k := 0; k < 1300 && e.HP > 0 && c.wipes == 0; k++ {
		if prior != e.Cast {
			prior = e.Cast
			if prior == d.Phases[0].Name || prior == d.Winch.Strike {
				if prior == d.Phases[0].Name {
					chains++
					if chains == 1 && mode == "ignore" {
						save("chain")
					}
				} else {
					waves++
					if waves == 1 && mode == "ignore" {
						save("tow")
					}
				}
				i := slices.IndexFunc(c.v.Enemies, func(v fieldEnemy) bool { return v.ID == lightCaptain })
				if i < 0 {
					c.fail("watch threat absent from the deck")
				}
				v := c.v.Enemies[i]
				if v.Cast != prior || !v.PriorityWarning || v.CastWarning == "" || v.Remaining <= 0 {
					c.fail("unannounced watch threat " + prior)
				}
				t.Logf("watch cue %s %.1fs %s, %q HP %v mana %.0f", mode, v.Remaining, v.Cast, v.CastWarning, f.Progress.HP, f.Mana[healer])
			}
		}
		guard := f.helmGuard()
		if guard != "" && !seen[guard] {
			save(guard)
			seen[guard] = true
			if mode == "reload" {
				trialCheckpoint(p, dir)
				f = c.f
				e = f.foe(lightCaptain)
				if e == nil || f.foe(guard) == nil || f.helmGuard() != guard || !c.v.Combat {
					c.fail("lost watch on reload")
				}
			}
		}
		if mode == "idle" {
			c.tick("")
			continue
		}
		target := guard
		if target == "" {
			target = lightCaptain
		}
		if c.v.Target != target && c.v.Combat {
			c.tick("engage:" + target)
			continue
		}
		if mode != "ignore" && guard == "" && !e.HelmCut && e.Remaining <= 0 && f.anchor().dist(wheel) > 1 && e.HP*100 <= e.MaxHP*89 {
			if len(f.path) == 0 {
				c.input(fieldCommand{Go: true, point: wheel})
			} else {
				c.tick("")
			}
			continue
		}
		if share && c.v.Combat && f.cordialMana(f.material(rootRecipe), false) >= 36 && slices.ContainsFunc(c.v.Inventory, func(m fieldItem) bool { return m.ID == rootRecipe && m.UseBlock == "" }) {
			save("share")
			before, stock := f.Mana, f.count(rootRecipe)
			c.tick("consume:" + rootRecipe)
			if f.count(rootRecipe) != stock-1 || f.Cooldowns[f.tacticSkill("potion").ID] <= 0 {
				c.fail("missing cordial")
			}
			t.Logf("Haul cordial %.1fs %v → %v", f.Elapsed, before, f.Mana)
			share = false
			continue
		}
		if mode == "ignore" && (e.Cast == d.Phases[0].Name || e.Cast == d.Winch.Strike) {
			c.ignoreCounters = true
			c.dodgeWarnings = false
			c.fight()
			c.ignoreCounters = false
			c.dodgeWarnings = true
		} else {
			c.haulTurn()
		}
	}
	t.Logf("watch %s combat %.1fs guards %d cut %t damage %d healed %d mana %.1f min %d%% downs %d wipes %d", mode, float64(c.combat-start)*fieldPulse.Seconds(), len(seen), e.HelmCut, c.pressure.damage, c.pressure.heal, c.pressure.mana, c.pressure.low, c.downs, c.wipes)
	t.Logf("watch %s chains %d waves %d", mode, chains, waves)
	if mode == "ignore" && waves == 0 {
		t.Fatal("unanswered chain never provoked Vesk")
	}
	if mode == "idle" || mode == "ignore" && c.wipes > 0 {
		if c.wipes == 0 || f.Marks[helmWatch] != 0 || f.progress(q) != 0 || f.Marks[watchWon] != 0 || f.foe(westMastiff) != nil || f.foe(eastSlinger) != nil {
			t.Fatal("expected clean wipe with no payout")
		}
		if !f.departed() {
			c.fail("expected graveyard")
		}
		c.turn("recovery:revive")
		c.visit(s.Site)
		save("retry")
		replyPier(c, s.Site, ":"+f.shoalAnswer(16, 0, 0, s))
		if f.Marks[helmWatch] != 0 || f.Marks[lightActive] != haulCrew || f.progress(q) != 1 || f.foe(lightCaptain) == nil {
			c.fail("cannot change to a standard duel")
		}
		return
	}
	if len(seen) != 2 || f.Marks[watchWon] != 1 || e.LootID == "" || f.Marks[helmWatch] != 0 || c.wipes != 0 || f.progress(q) != 2 {
		c.fail("watch held")
	}
	prize := f.secondToll.shoals.Lightship.Prize
	stock := f.count(prize)
	loot := e.LootID
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	c.tick("loot:" + loot + ":all")
	if f.count(prize) != stock+2 {
		t.Fatal("wrong amber claim")
	}
	c.visit(q.NPC)
	c.tick("talk:" + q.ID)
	save("payout")
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		c.fail("lost belt choices")
	}
	if p.fittings != nil && p.fittings.suggest {
		for _, offer := range card.Batch {
			if strings.HasPrefix(offer.ID, "fit:") && !offer.Active && offer.Task != "" {
				c.tick("reply:" + offer.ID)
				card = c.v.Council
				break
			}
		}
	}
	action := "reply:complete:" + q.ID + ":" + card.Errand.Choices[0].ID
	c.turn(action)
	if p.fittings != nil && p.fittings.suggest {
		c.equipFitting(q)
	}
	uid := f.PaidQuests[q.ID].GearID
	if uid == "" || !f.done(q.ID) {
		c.fail("lost reward")
	}
	trialCheckpoint(p, dir)
	gold, xp, count := c.f.Gold, c.f.Progress.XP, len(c.f.Equipment)
	c.turn(action)
	if xp != c.f.Progress.XP || gold != c.f.Gold || count != len(c.f.Equipment) || c.f.PaidQuests[q.ID].GearID != uid || c.f.Marks[watchWon] != 1 {
		t.Fatal("duplicate reward")
	}
	save("paid")
}
func TestReserveHelmWatch(t *testing.T) {
	source := os.Getenv("KITHLANDS_HELM_MINT")
	if source == "" {
		t.Skip("requires an earned Mint trio")
	}
	dir := trialBandDir(t)
	p, _ := reservePilot(t, source, dir)
	f := p.f
	if p.v.Level != 15 || !f.done("salt_wages") || f.done(shoalPass) || f.Progress.Size != 3 {
		t.Fatal("expected Mint crew")
	}
	p.continuous, p.skipBunks = true, true
	p.pressure = &partyPressure{}
	p.roles = &roadRoles{}
	p.roadOrders("preset")
	p.roadAid = &roadRecovery{packed: true}
	p.fittings = &trialFittings{compare: true, wearers: roadWearers(true)}
	start := f.Elapsed
	pilotShoals(p, dir, 1)
	pilotLightshipEnd(p, dir, 1, func() {
		pilotHelmWatch(p, dir, "mint", func(stage string) {
			if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
				path := filepath.Join(dest, "mint-"+stage+".json")
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal(path)
				}
				if err := p.f.save(path); err != nil {
					t.Fatal(err)
				}
			}
		})
	})
	if p.f != f || p.wipes > 0 || f.Marks[watchWon] != 1 || !f.done("shoal_master") || p.budget.rests > 0 {
		t.Fatal("incomplete voyage")
	}
	t.Logf("Mint to both watches and return %.1fs, %d fights, %d downs, %d food, %d water", f.Elapsed-start, p.encounters, p.downs, p.budget.food, p.budget.water)
}
