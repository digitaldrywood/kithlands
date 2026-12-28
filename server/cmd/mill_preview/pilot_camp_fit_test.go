package main

import (
	"slices"
	"testing"
)

func (p *pilgrimage) campScore(g fieldItem) int {
	for _, member := range p.v.Party {
		if member.Role == g.Role {
			return campUpgrade(g, member.Armor)
		}
	}
	return 0
}

func campUpgrade(g fieldItem, armor int) int {
	if g.GearDetails == nil || g.Change == nil || g.Requirement != "" || g.Equipped || g.OwnerID != "" {
		return 0
	}
	d := g.Change
	tankMitigation := g.Role == "Tank" && d.Power == -1 && normalAbsorb(armor+d.Armor) > normalAbsorb(armor) && d.Ward > 0
	if d.Loss != "" || min(d.Armor, d.Mana, d.Haste, d.Ward) < 0 || (d.Power < 0 && !tankMitigation) {
		return 0
	}
	score := d.Power + d.Armor + d.Mana + d.Haste + d.Ward
	if d.Gain != "" {
		score++
	}
	return score
}

func (p *pilgrimage) campPrize(q questDef, offers []errandChoice) string {
	p.t.Helper()
	hero := p.f.hero(p.f.Lineup[p.f.Leader])
	kit := p.f.rewardLoadout(hero)
	pick, score := offers[0].ID, 0
	for _, offer := range offers {
		g := p.f.keepsakeGear(q, offer.ID)
		g.GearDetails = &GearDetails{}
		p.f.compareGear(&g, &kit)
		if g.Change == nil {
			continue
		}
		if rewardComparison(g.Change) != offer.Comparison {
			p.fail("inconsistent reward comparison " + q.ID)
		}
		if n := p.campScore(g); n > score {
			pick, score = offer.ID, n
		}
	}
	return pick
}

func (p *pilgrimage) campFit() {
	p.t.Helper()
	if p.v.Combat {
		p.fail("combat at fitting")
	}
	for range len(p.v.Inventory) + 1 {
		var best fieldItem
		for _, g := range p.v.Inventory {
			if p.campScore(g) > p.campScore(best) {
				best = g
			}
		}
		if best.ID == "" {
			return
		}
		hero := p.f.wearer(best)
		before := p.f.gearLoadout(hero)
		p.turn("equip:" + best.ID)
		if !slices.ContainsFunc(p.v.Inventory, func(g fieldItem) bool { return g.ID == best.ID && g.Equipped && g.OwnerID == hero }) {
			p.fail("camp fit refused " + best.ID)
		}
		after := p.f.gearLoadout(hero)
		a, b := p.f.loadoutBonus(before), p.f.loadoutBonus(after)
		d := best.Change
		if b.Power-a.Power != d.Power || b.Armor-a.Armor != d.Armor || b.Mana-a.Mana != d.Mana || after.haste-before.haste != d.Haste || after.ward-before.ward != d.Ward {
			p.t.Fatalf("unexpected change for %s: preview %+v, actual %v to %v", best.Name, d, a, b)
		}
		p.t.Logf("Camp fit L%d XP%d %.1fs %s %s %s %+v", p.v.Level, p.f.Progress.XP, p.f.Elapsed, hero, best.Slot, best.Name, d)
	}
	p.fail("camp fitting loop")
}

func TestCampFitSelection(t *testing.T) {
	ring := fieldItem{Role: "Tank", GearDetails: &GearDetails{Change: &gearChange{Power: -1, Armor: armorPerAbsorb, Ward: 1}}}
	if campUpgrade(ring, 0) == 0 {
		t.Fatal("missed tank mitigation")
	}
	ring.Role = "DPS"
	if campUpgrade(ring, 0) != 0 {
		t.Fatal("traded damage on DPS")
	}
	ring.Role = "Tank"
	ring.Change.Armor--
	if campUpgrade(ring, 0) != 0 {
		t.Fatal("traded damage below mitigation threshold")
	}
	if campUpgrade(ring, 1) == 0 {
		t.Fatal("ignored worn armor at mitigation threshold")
	}
	for _, tc := range []struct {
		d    gearChange
		want int
	}{
		{gearChange{Power: 3, Armor: -1}, 0},
		{gearChange{Ward: 1, Haste: 1}, 2},
		{gearChange{Power: 2, Loss: "2pc"}, 0},
		{gearChange{Gain: "On dodge"}, 1},
		{gearChange{}, 0},
	} {
		g := fieldItem{GearDetails: &GearDetails{Change: &tc.d}}
		if campUpgrade(g, 0) != tc.want {
			t.Fatal(tc.d)
		}
		g.Requirement = "Requires level 17"
		if campUpgrade(g, 0) != 0 {
			t.Fatal("ignored level gate")
		}
	}
}

func TestCampFitAtTrainingThresholds(t *testing.T) {
	p := mintPilot(t, true)
	dir := trialBandDir(t)
	p.f.warpInFormation(p.f.place("camp").point)
	trialCheckpoint(p, dir)
	f := p.f
	wearer := f.hero(f.Lineup[f.Leader])
	base := f.classPiece(wearer, "neck")
	for _, level := range []int{20, 18, 15} {
		g := f.rollLimitedItem(base.ID, 0, 0, level)
		f.assignAttributes(&g, base.Power > 0, false)
		f.storeGear(g)
	}
	for _, stage := range []struct{ xp, worn int }{
		{f.rules.Levels[14], 15},
		{f.rules.Levels[16] - 1, 15},
		{f.rules.Levels[16], 18},
		{f.rules.Levels[19] - 1, 18},
		{f.rules.Levels[19], 20},
	} {
		f.awardXP(stage.xp - f.Progress.XP)
		p.turn("")
		p.campFit()
		trialCheckpoint(p, dir)
		f = p.f
		for _, g := range f.Equipment {
			if g.Slot == base.Slot && (g.Equipped != (g.Level == stage.worn) || g.Equipped && g.OwnerID != wearer.ID) {
				t.Fatalf("XP %d: equipped %d %t for %s, want %d", stage.xp, g.Level, g.Equipped, g.OwnerID, stage.worn)
			}
		}
	}
}

func TestCampPrizePreservesRecovery(t *testing.T) {
	p := mintPilot(t, true)
	f := p.f
	q := f.secondToll.sound.Jobs[3].Quest
	heron := q.Keepsake.Affixes[1]
	prior := q
	prior.Level, prior.Quality = 3, 1
	old := f.keepsakeGear(prior, heron)
	f.Serial++
	f.storeGear(old)
	p.turn("equip:" + old.ID)
	choices := f.keepsakeChoices(q)
	if id := p.campPrize(q, choices); id != heron {
		t.Fatal("discarded mana regeneration", id, choices)
	}
	received := f.keepsakeGear(q, heron)
	f.Serial++
	f.storeGear(received)
	p.turn("")
	p.campFit()
	if !f.Equipment[len(f.Equipment)-1].Equipped {
		t.Fatal("ring left in pack")
	}
}
