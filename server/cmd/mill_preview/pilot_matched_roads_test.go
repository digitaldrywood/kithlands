package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

type roadJourney struct {
	keepMint, rescues bool
	mintKit           []string
	route, optional   roadFights
	gap               roadGap
}

type roadFights struct {
	count, low, damage, mending, helped int
	seconds, mana                       float64
}

func (c *campaign) keepingMintKit() bool {
	return c.roles != nil && c.roles.matched != nil && c.roles.matched.keepMint
}

func (c *campaign) wornKit() []string {
	var kit []string
	for _, g := range c.f.Equipment {
		if g.Equipped {
			kit = append(kit, g.ID)
		}
	}
	slices.Sort(kit)
	return kit
}

func (j *roadJourney) checkKit(c *campaign, stage string) {
	if j.mintKit == nil {
		return
	}
	hero := c.v.Party[0]
	c.t.Logf("Road kit %s armor %d absorb %d power %d HP %d", stage, hero.Armor, normalAbsorb(hero.Armor), hero.Power, hero.MaxHP)
	if j.keepMint && !slices.Equal(j.mintKit, c.wornKit()) {
		c.fail("changed departure equipment at " + stage)
	}
}

func (j *roadJourney) record(c *campaign, r *roadRoles) {
	j.checkKit(c, c.pressure.id)
	e := c.pressure
	b := &j.route
	if slices.Contains(breachCrew[:], e.id) || slices.Contains(c.f.secondToll.shoals.Echo.Cell.Guards, e.id) || saltWatchBit(e.id) != 0 || strikerBit(e.id) != 0 || grateBit(e.id) != 0 || e.id == coalHound && c.f.Marks[coalPicker] != 0 {
		b = &j.optional
	}
	switch e.id {
	case lampRunner, lampKeeper, takeRivet, takeHook, lightThief, canvasTorch, canvasDog, lightCaptain, coalClock, cartThief, flockWolf, cinderback, pitchLarva, pitchStoker, sowBoss, choirKeeper, lampLeech, inletCaller, inletRunner, inletHound:
		b = &j.optional
	}
	if b.count == 0 {
		b.low, b.mana = 100, 100
	}
	b.count++
	b.low = min(b.low, e.low)
	b.mana = min(b.mana, e.mana)
	b.seconds += c.f.Elapsed - e.start
	b.damage += e.damage
	b.mending += r.heal
	if r.heal > 0 {
		b.helped++
	}
}

func (b roadFights) fields(solo bool) []string {
	if b.count == 0 {
		return []string{"0", "0.0", "", "", "0", "", ""}
	}
	if solo {
		return []string{strconv.Itoa(b.count), fmt.Sprintf("%.1f", b.seconds), strconv.Itoa(b.low), "", strconv.Itoa(b.damage), "", ""}
	}
	return []string{strconv.Itoa(b.count), fmt.Sprintf("%.1f", b.seconds), strconv.Itoa(b.low), fmt.Sprintf("%.1f", b.mana), strconv.Itoa(b.damage), strconv.Itoa(b.mending), strconv.Itoa(b.helped)}
}

func TestMatchedMintRoads(t *testing.T) {
	out := os.Getenv("KITHLANDS_MATCHED_CSV")
	if out == "" {
		t.Skip("set KITHLANDS_MATCHED_CSV and KITHLANDS_MATCHED_TRIO or KITHLANDS_RESERVE_DIR for the earned Mint trio")
	}
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	solo := os.Getenv("KITHLANDS_MATCHED_SOLO")
	var modes []string
	if root != "" || os.Getenv("KITHLANDS_MATCHED_TRIO") != "" {
		modes = append(modes, "preset", "party-auto", "auto", "handoffs")
	}
	if solo != "" {
		if os.Getenv("KITHLANDS_MATCHED_KIT") == "1" {
			modes = append(modes, "mint")
		}
		modes = append(modes, "solo")
	}
	if len(modes) == 0 {
		t.Fatal("missing KITHLANDS_RESERVE_DIR or KITHLANDS_MATCHED_SOLO")
	}
	file, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()
	w := csv.NewWriter(file)
	header := []string{"road", "order", "journey_sim_s", "downs", "auto_handbacks", "rests", "food", "water", "aid", "potions_looted"}
	for _, scope := range []string{"route", "optional"} {
		for _, metric := range []string{"fights", "combat_sim_s", "min_hp_pct", "min_healer_mana", "hit_damage", "healer_mend_hp", "healed_fights"} {
			header = append(header, scope+"_"+metric)
		}
	}
	if err := w.Write(header); err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	for _, road := range []string{"islands", "orchard"} {
		for _, mode := range modes {
			t.Run(road+"/"+mode, func(t *testing.T) {
				record := matchedMintRoad(t, root, solo, dir, road, mode)
				if err := w.Write(record); err != nil {
					t.Fatal(err)
				}
				w.Flush()
				if err := w.Error(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func soloMintRoad(t *testing.T, source, dir string) *pilgrimage {
	return trialMintRoad(t, source, dir, 1)
}

func trioMintRoad(t *testing.T, root, dir string) (*pilgrimage, bandReserve) {
	if source := os.Getenv("KITHLANDS_MATCHED_TRIO"); source != "" {
		return trialMintRoad(t, source, dir, 3), bandReserve{}
	}
	return reservePilot(t, filepath.Join(root, "trio183.json"), dir)
}

func trialMintRoad(t *testing.T, source, dir string, size int) *pilgrimage {
	t.Helper()
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if after, err := os.ReadFile(source); err != nil || !bytes.Equal(after, raw) {
			t.Error("changed Mint source", err)
		}
	})
	path := filepath.Join(t.TempDir(), "trial-mint.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := trialGame20(t).newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.TrialReserveID != "" || f.Progress.Size != size || f.Founder == "" || f.Lineup[tank] != f.Founder {
		t.Fatal("expected an earned trial founder at the Mint")
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, provisioned: true, collectNearby: true}
	c.measureGearWear()
	return &pilgrimage{campaign: c, path: path, trialDir: dir}
}

func matchedMintRoad(t *testing.T, root, source, dir, road, mode string) []string {
	var p *pilgrimage
	var hold bandReserve
	solo := mode == "solo" || mode == "mint"
	side := 1
	if solo {
		side = 0
		p = soloMintRoad(t, source, dir)
		p.planSoloHealer()
	} else {
		p, hold = trioMintRoad(t, root, dir)
		if p.f.Progress.Size != 3 || p.f.Lineup != [3]string{"alden", "rook", "mira"} {
			t.Fatal("expected Alden, Rook and Mira")
		}
	}

	f := p.f
	if p.v.Level != 15 || f.Leader != tank || !f.done("salt_wages") || f.done("coal_wind") || f.done(shoalPass) {
		t.Fatal("expected an earned level 15 Mint departure")
	}
	p.continuous, p.skipBunks = true, true
	p.relaxedCombat = os.Getenv("KITHLANDS_MATCHED_RELAXED") == "1"
	if p.relaxedCombat {
		defer func() {
			t.Logf("Combat decisions %d delayed turns, %d skipped interrupts", p.slowTurns, p.skippedInterrupts)
		}()
	}
	var j roadJourney
	j.rescues = road == "islands" && !solo && os.Getenv("KITHLANDS_MATCHED_RESCUES") == "1"
	if solo && os.Getenv("KITHLANDS_MATCHED_KIT") == "1" {
		j.keepMint = mode == "mint"
		j.mintKit = p.wornKit()
		if len(j.mintKit) == 0 {
			t.Fatal("missing departure gear")
		}
		j.checkKit(p.campaign, "departure")
	}
	p.pressure = &partyPressure{}
	p.roles = &roadRoles{matched: &j}
	profile := mode
	if mode == "handoffs" {
		profile = "auto"
		hand := &trialHandoffs{}
		hand.swaps[striker].skill = "spark"
		hand.swaps[healer].skill = "mend"
		p.handoffs = hand
	}
	if !solo {
		if mode == "party-auto" {
			var expected [3]profilePair
			for i := range f.Progress.Size {
				expected[i] = f.profilePair(i)
				expected[i].Switch = "auto"
			}
			p.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"}})
			for i := range f.Progress.Size {
				if !reflect.DeepEqual(f.profilePair(i), expected[i]) {
					p.fail("party auto changed the saved plan for " + f.Lineup[i])
				}
			}
		} else {
			p.roadOrders(profile)
		}
		if os.Getenv("KITHLANDS_MATCHED_RECOVERY") == "1" {
			p.roadAid = &roadRecovery{packed: true}
		}
		p.fittings = roadFittings(road == "islands")
	}
	var plans [3]profilePair
	for i := range f.Progress.Size {
		plans[i] = f.profilePair(i)
		plans[i].Normal.Moves = slices.Clone(plans[i].Normal.Moves)
		plans[i].Boss.Moves = slices.Clone(plans[i].Boss.Moves)
	}
	if !solo {
		p.logRoadKit("before")
	}
	start := f.Elapsed
	parcel := os.Getenv("KITHLANDS_MATCHED_PARCEL") == "1"
	if os.Getenv("KITHLANDS_MATCHED_GUILD") != "" {
		pilotGuildRing(p, road, mode, dir, false)
	}
	if parcel {
		dest, item, mark := "grate", f.secondToll.coal.Choir.Grate.Item, grateParcel
		if road == "islands" {
			dest, item, mark = "crane", f.secondToll.shoals.Canvas.Item, craneParcel
			t.Setenv("KITHLANDS_CRANE", "feed")
		} else {
			t.Setenv("KITHLANDS_GRATE", "wedge")
		}
		stock := f.count(item)
		p.visit(mintReturn)
		for _, verb := range []string{":compare", ":compare:parcel", ":send:" + dest} {
			replyPier(p.campaign, mintReturn, verb)
		}
		if f.Marks[mintParcel] != mark || f.count(item) != stock-1 {
			p.fail("missing Mint delivery for " + dest)
		}
		replyPier(p.campaign, mintReturn, ":compare:back")
		replyPier(p.campaign, mintReturn, ":quay")
		p.visit("salt_out")
	}
	if os.Getenv("KITHLANDS_MATCHED_RIDE") == "1" {
		p.visit("market")
		m := p.v.Mount
		if m == nil || m.Owned || m.BuyBlocked != "" {
			t.Fatal("mount unavailable at market", m)
		}
		gold := f.Gold
		p.turn("mount:buy:" + m.Hero)
		if !p.v.Mount.Owned || f.Gold != gold-m.Cost {
			t.Fatal("incorrect mount charge")
		}
		p.rideRoad = true
	}
	end := "shoal_light"
	if road == "islands" {
		pilotShoals(p, dir, side)
		pilotLightship(p, dir, side)
		if j.rescues && (f.Marks[openCell] != 1 || !f.done(breachQuest) || f.PaidQuests[breachQuest].GearID == "") {
			p.fail("lost rescue on return")
		}

		if os.Getenv("KITHLANDS_MATCHED_CANVAS") == "1" && (f.Marks[canvasWon] != 1 || f.Marks[unloadAid] != f.Marks[shoalFirst]) {
			p.fail("lost earned deckhand")
		}
	} else {
		end = "coal_roof"
		orchardPassage(p, dir, side, hold, true)
	}
	if parcel && f.Marks[mintParcel] != spentParcel {
		p.fail("unused Mint parcel")
	}
	if p.f != f || p.v.Level != 20 || !f.done(end) || p.wipes != 0 || p.v.Combat || f.Leader != tank {
		p.fail("incomplete matched journey")
	}
	if os.Getenv("KITHLANDS_MATCHED_GUILD") != "" {
		pilotGuildRing(p, road, mode, dir, true)
	}
	lowest := j.route.low
	if j.optional.count > 0 {
		lowest = min(lowest, j.optional.low)
	}
	if j.route.count == 0 || (!solo && j.optional.count == 0) || j.route.count+j.optional.count != p.encounters || lowest != p.low || math.Abs(j.route.seconds+j.optional.seconds-float64(p.combat)*fieldPulse.Seconds()) > 0.001 {
		t.Fatalf("incomplete pressure data %+v encounters %d low %d ticks %d", j, p.encounters, p.low, p.combat)
	}
	if !solo {
		for q, id := range p.fittings.wearers {
			paid := f.PaidQuests[q]
			if worn := p.wear.items[paid.GearID]; paid.GearHeroID != id || worn == nil || worn.worn <= 0 {
				t.Fatalf("%s did not wear %s", id, q)
			}
		}
	}
	handbacks := 0
	if hand := p.handoffs; hand != nil {
		for _, slot := range []int{striker, healer} {
			if !hand.swaps[slot].resumed {
				t.Fatalf("missing handback for %s", f.Lineup[slot])
			}
			handbacks++
		}
	}
	if !solo {
		p.logRoadKit("after")
	}
	p.continuous = false
	if solo || f.talentBand != nil {
		p.checkpoint(mode + " return")
		j.checkKit(p.campaign, "return")
		if j.mintKit != nil && !j.keepMint && slices.Equal(p.wornKit(), j.mintKit) {
			t.Fatal("no upgrades worn")
		}
	} else {
		trialCheckpoint(p, dir)
	}
	for i, id := range f.Lineup[:f.Progress.Size] {
		if p.f.Lineup[i] != id || p.f.Leader != tank || !reflect.DeepEqual(plans[i], p.f.profilePair(i)) {
			t.Fatalf("lost %s profile after reload", id)
		}
	}
	if p.rideRoad {
		if p.mountedMetres == 0 || p.f.Marks["mount:"+f.Lineup[tank]] == 0 {
			t.Fatal("lost mount on journey")
		}
		t.Logf("Riding %s %s %.1fs %.1fm mounted of %.1fm across %d calls", road, mode, f.Elapsed-start, p.mountedMetres, p.walked, p.mountCalls)
	}
	j.gap.log(p.campaign, "finish")
	b := p.budget
	if p.relaxedCombat {
		if p.slowTurns == 0 {
			t.Fatal("expected delayed combat decisions")
		}
		mode += "-relaxed"
	}
	record := []string{road, mode, fmt.Sprintf("%.1f", f.Elapsed-start), strconv.Itoa(p.downs), strconv.Itoa(handbacks), strconv.Itoa(b.rests), strconv.Itoa(b.food), strconv.Itoa(b.water), strconv.Itoa(b.aid), strconv.Itoa(p.potionsTaken)}
	record = append(record, j.route.fields(solo)...)
	record = append(record, j.optional.fields(solo)...)
	return record
}

func (c *campaign) matchingRescues() bool {
	return c.roles != nil && c.roles.matched != nil && c.roles.matched.rescues
}
