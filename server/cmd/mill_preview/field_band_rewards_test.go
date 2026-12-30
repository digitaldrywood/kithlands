package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type bandUpgrade struct {
	id, hero, slot, source string
	at                     float64
	change                 gearChange
}

func bandImprovement(d *gearChange) bool {
	return d != nil && min(d.Power, d.Armor, d.Mana, d.Ward, d.Haste) >= 0 && d.Loss == "" && max(d.Power, d.Armor, d.Mana, d.Ward, d.Haste) > 0
}

func (log *gearWearLog) recordBandUpgrade(c *campaign, item fieldItem, source string) {
	if item.Level < 15 || slices.ContainsFunc(log.upgrades, func(u bandUpgrade) bool { return u.id == item.ID }) {
		return
	}
	for _, shown := range c.v.Inventory {
		if shown.ID == item.ID && shown.GearDetails != nil && bandImprovement(shown.Change) {
			log.upgrades = append(log.upgrades, bandUpgrade{item.ID, item.OwnerID, item.Slot, source, log.elapsed, *shown.Change})
			return
		}
	}
}

func (c *campaign) fitBandWeapon(q questDef) {
	c.t.Helper()
	prize := c.f.PaidQuests[q.ID]
	for _, shown := range c.v.Inventory {
		if shown.ID != prize.GearID {
			continue
		}
		hero := c.f.hero(prize.GearHeroID)
		if shown.GearDetails == nil || shown.Slot != "main_hand" || shown.Form != hero.StarterProp || shown.Regalia != c.f.regalia(hero).ClassID || shown.Change == nil || shown.Level != q.Level {
			c.fail(fmt.Sprintf("unusable %s reward %s for %s: %s", q.ID, shown.ID, hero.ClassID, shown.Requirement))
		}
		if !bandImprovement(shown.Change) {
			c.t.Logf("Kept current %s over %s, %s", shown.Slot, shown.Name, rewardComparison(shown.Change))
			return
		}
		before := c.f.gearBonus(hero.ID)
		c.equipFitting(q)
		if c.keepingMintKit() {
			return
		}
		if c.f.rewardLoadout(hero).worn[shown.Slot].ID != shown.ID || c.f.gearBonus(hero.ID).Power-before.Power != shown.Change.Power {
			c.fail("weapon preview disagrees with equipped power for " + q.ID)
		}
		return
	}
	c.fail("missing weapon receipt for " + q.ID)
}

func TestBandQuestFits(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	d := &f.secondToll
	rewards := []questDef{
		d.coal.Yard.Jobs[1].Quest, d.coal.Yard.Tread.Quest, d.coal.Yard.Jobs[3].Quest, d.coal.Sounding.Jobs[2].Quest,
		d.shoals.Jobs[2].Quest, d.shoals.Jobs[5].Quest, d.shoals.Jobs[8].Quest,
		d.shoals.Jobs[13].Quest, d.shoals.Jobs[16].Quest,
	}
	classes := map[string]bool{}
	paths := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			paths++
			classes[class] = true
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			f.Progress.Size = 1
			f.Leader = 0
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			hero := f.hero(origin.ID)
			if hero.ClassID != class {
				t.Fatal("wrong class", origin.ID, class)
			}
			belt := d.shoals.Jobs[16].Quest
			oak, heron := f.keepsakeGear(belt, "Oak"), f.keepsakeGear(belt, "Heron")
			if belt.ID != "shoal_master" || oak.Slot != "waist" || heron.Slot != "waist" || oak.Ward != 1 || oak.Haste != 0 || heron.Ward != 0 || heron.Haste != 1 || f.requirement(oak) != "" || f.requirement(heron) != "" {
				t.Fatal("wrong storm belt finishes", origin.ID, class, oak, heron)
			}
			key := d.coal.Choir.Jobs[3].Quest
			oak, heron = f.keepsakeGear(key, "Oak"), f.keepsakeGear(key, "Heron")
			if oak.Slot != "neck" || heron.Slot != "neck" || oak.Ward != 1 || oak.Haste != 0 || heron.Ward != 0 || heron.Haste != 1 || f.requirement(oak) != "" || f.requirement(heron) != "" {
				t.Fatal("wrong key finishes", class, oak, heron)
			}
			for _, q := range rewards {
				slot := f.economy.Drops.QuestSlots[q.ID]
				base := f.classPiece(hero, slot)
				starter := f.buildGear(base, "prior", 0, 15, itemAffix{}, false)
				kit := gearLoadout{worn: map[string]fieldItem{slot: starter}}
				kit.add(starter)
				check := func(item fieldItem) {
					t.Helper()
					if item.ID == "" || item.Slot != slot || item.Level != q.Level || item.Value <= starter.Value || f.requirement(item) != "" || item.Minimum > q.Level {
						t.Fatal("unusable reward", class, q.ID, item.Name, f.requirement(item))
					}
					delta := f.comparison(item, &kit)
					if slot == "body" && (item.ArmorType != hero.StarterArmor || item.Rarity != "uncommon") {
						t.Fatal("wrong rescue harness", class, item.ArmorType, item.Rarity)
					}
					if slot == "main_hand" {
						if item.Regalia != f.regalia(hero).ClassID || item.Name != f.regalia(hero).Main+" of the "+item.Affix || item.Form != hero.StarterProp || delta.Power <= 0 {
							t.Fatal("wrong weapon", class, q.ID, item.Name, delta)
						}
					} else if item.ArmorType == "" || delta.Power+delta.Armor <= 0 {
						t.Fatal("wrong armor", class, q.ID, item.Name, delta)
					}
				}
				if q.Keepsake != nil {
					for _, affix := range q.Keepsake.Affixes {
						check(f.keepsakeGear(q, affix))
					}
					if alt := q.Keepsake.Alternate; alt != nil {
						if extra := f.alternateFitting(q, hero, &gearLoadout{}); extra.ID != "" {
							t.Fatal("spare when regular slot empty", class, q.ID)
						}
						if extra := f.alternateFitting(q, hero, &kit); extra.ID != "" {
							t.Fatal("spare despite clear starter upgrade", class, q.ID)
						}
						if alt.Keep != "" {
							f.recordPayout(alt.Keep, questPayout{GearID: starter.ID, GearHeroID: hero.ID})
							extra := f.alternateFitting(q, hero, &kit)
							if extra.Slot != "head" || extra.ArmorType == "" || f.requirement(extra) != "" || !bandImprovement(f.comparison(extra, &kit)) {
								t.Fatal("missing earned choice", class, q.ID, extra.Name)
							}
							f.recordPayout(alt.Keep, questPayout{GearID: "swapped", GearHeroID: hero.ID})
							if f.alternateFitting(q, hero, &kit).ID != "" {
								t.Fatal("stale retained gear", class, q.ID)
							}
							delete(f.PaidQuests, alt.Keep)
						}
						prior := f.keepsakeGear(q, q.Keepsake.Affixes[0])
						prior.ID, prior.Equipped, prior.OwnerID = "worn", true, hero.ID
						previous := f.Equipment
						f.Equipment = []fieldItem{prior}
						worn := f.rewardLoadout(hero)
						extra := f.alternateFitting(q, hero, &worn)
						if extra.Slot != alt.Slot || extra.Affix != alt.Affix || !bandImprovement(f.comparison(extra, &worn)) || f.requirement(extra) != "" || !f.validAttributes(extra, f.classPiece(hero, alt.Slot)) {
							t.Fatal("unusable spare fitting", class, q.ID, extra.Name)
						}
						f.Equipment = append(f.Equipment, extra)
						if g, _ := f.fitKeepsake(q, "alternate"); g.ID != "" {
							t.Fatal("duplicate spare already in bag", q.ID)
						}
						f.Equipment = previous
					}
				} else {
					if slot != "main_hand" || q.Quality <= 0 {
						t.Fatal("missing weapon", q.ID)
					}
					for _, affix := range f.economy.Affixes {
						check(f.fitted(f.buildGear(base, "test", q.Quality, q.Level, affix, false)))
					}
				}
			}
		}
	}
	if len(classes) != 12 {
		t.Fatal("missing career", classes)
	}
	t.Logf("Tested %d paths over %d classes against level 15 common gear", paths, len(classes))
}

func TestBandRewardRoute(t *testing.T) {
	path := os.Getenv("KITHLANDS_GEAR_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_GEAR_REPLAY to a post-Mint founder back at camp")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(t.TempDir(), "progress.json")
	if err = os.WriteFile(copyPath, b, 0600); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, copyPath)
	if err != nil {
		t.Fatal(err)
	}
	if !f.done(diveFinal) || f.done("shoal_writ") || f.done("coal_wind") || f.anchor().dist(f.place("camp").point) > 15 {
		t.Fatal("need an earned camp checkpoint before Coal or Tidemarks")
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	c.measureGearWear()
	p := &pilgrimage{campaign: c, path: copyPath, prepared: true}
	c.visit("market")
	for _, item := range []string{"ration", "water"} {
		before, gold := f.count(item), f.Gold
		c.turn("buy:" + item)
		if f.count(item) != before+1 || f.Gold >= gold {
			c.fail("failed to buy " + item)
		}
	}
	party := f.Progress.Size > 1
	side := 0
	if party {
		side = 1
	}
	dir := trialBandDir(t)
	armor, weapon := "shoal_reef", "shoal_tiller"
	if os.Getenv("KITHLANDS_GEAR_COAL") == "1" {
		armor, weapon = "coal_lift", "coal_draft"
		p.refit()
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
		pilotCoal(p, party, side+1, 2)
		pilotFlock(p, party, c.f.Lineup[c.f.Progress.Size-1])
		pilotCoal(p, party, side+1, 3)
		pilotSpill(p, side+1, 2-side)
		pilotYard(p, fieldShared, false, 1)
		trialCheckpoint(p, dir)
		pilotYard(p, dir, false, 4)
		pilotSounding(p, dir, party)
		pilotKilnChoir(p, dir, side+1, party)
	} else {
		trialCheckpoint(p, dir)
		pilotShoals(p, dir, side)
		pilotLightship(p, dir, side)
	}
	trialCheckpoint(p, dir)
	log := c.wear
	previous, longest := 0., 0.
	for _, u := range log.upgrades {
		wear := log.items[u.id].worn
		t.Logf("Band +%.1fs %s %s %s %s gap %.1fs worn %.1fs", u.at, u.hero, u.source, u.slot, rewardComparison(&u.change), u.at-previous, wear)
		longest = max(longest, u.at-previous)
		previous = u.at
	}
	t.Logf("Band longest gap %.1fs including end of route, %d purchases in gold, net %+d gold", max(longest, log.elapsed-previous), log.bought, log.gold-log.startGold)
	for _, id := range []string{armor, weapon} {
		paid := c.f.PaidQuests[id]
		if !slices.ContainsFunc(log.upgrades, func(u bandUpgrade) bool {
			return u.id == paid.GearID && u.source == "quest" && u.hero == paid.GearHeroID && log.items[u.id].worn > 0
		}) {
			c.fail("no useful equipped upgrade from " + id)
		}
	}
	if c.v.Level != 20 || log.bought == 0 || log.earned < log.bought || c.wipes > 0 {
		c.fail("cannot sustain band")
	}
}

func TestEarnedAnsweringKey(t *testing.T) {
	source := os.Getenv("KITHLANDS_ORR_FITTING")
	if source == "" {
		t.Skip("set KITHLANDS_ORR_FITTING to the suggested coal_orr.json from TestBandFittingRoutes")
	}
	checkEarnedFinishes(t, source, "coal_orr", "neck", func(f *fieldSession) questDef { return f.secondToll.coal.Choir.Jobs[3].Quest })
}

func TestEarnedStormBelt(t *testing.T) {
	source := os.Getenv("KITHLANDS_BELT_FITTING")
	if source == "" {
		t.Skip("requires a suggested shoal_master.json from TestBandFittingRoutes")
	}
	checkEarnedFinishes(t, source, "shoal_master", "waist", func(f *fieldSession) questDef { return f.secondToll.shoals.Jobs[16].Quest })
}

func checkEarnedFinishes(t *testing.T, source, questID, slot string, job func(*fieldSession) questDef) {
	dir := trialBandDir(t)
	for _, mode := range []string{"old-selected", "old-bag", "old-worn", "leader", "rook-oak", "rook-heron"} {
		t.Run(mode, func(t *testing.T) {
			p := trialMintRoad(t, source, dir, 3)
			c := p.campaign
			q := job(c.f)
			original := c.f.rewardLoadout(c.f.hero("alden")).worn[slot]
			if q.ID != questID || c.f.done(q.ID) || c.f.progress(q) != q.Goal {
				t.Fatal("expected a ready hand-in", questID)
			}
			if slot == "neck" && (original.Level != 15 || original.Ward != 1 || original.ID != c.f.PaidQuests["salt_coiner"].GearID) {
				t.Fatal("expected Orr hand-in with Vell's necklace")
			}
			count, gold := len(c.f.Equipment), c.f.Gold
			if strings.HasPrefix(mode, "old-") {
				q.Keepsake.Haste = ""
			}
			if mode == "old-selected" {
				c.tick("talk:" + q.ID)
				c.tick("reply:fit:" + q.ID + ":rook")
				if c.v.Council == nil || c.f.meeting.fitHero != "rook" {
					t.Fatal("lost selection")
				}
				trialCheckpoint(p, dir)
				c.tick("reply:complete:" + q.ID + ":fit:rook:Heron")
				if c.f.done(q.ID) || c.f.Gold != gold || len(c.f.Equipment) != count {
					t.Fatal("paid a stale selection")
				}
				q = job(c.f)
			}
			id, pick := "rook", 1
			if mode == "leader" {
				id = "alden"
			}
			if mode == "rook-oak" {
				pick = 0
			}
			q.Companion = id
			hero := c.f.hero(id)
			kit := c.f.rewardLoadout(hero)
			expected := c.f.keepsakeGear(q, q.Keepsake.Affixes[pick])
			delta := c.f.comparison(expected, &kit)
			if id == "rook" && (delta.Gain == "" || slot == "neck" && delta.Power <= 0 || slot == "waist" && delta.Armor <= 0) {
				t.Fatal("lost the set bonus", delta)
			}
			if id == "alden" && (delta.Haste != 1 || delta.Ward != -original.Ward) {
				t.Fatal("expected ward for haste", delta)
			}
			q.Companion = ""
			if id == "rook" {
				p.fittings = &trialFittings{compare: true, wearers: map[string]string{q.ID: id}}
			}
			p.turnInFitting(q, pick)
			paid := c.f.PaidQuests[q.ID]
			if len(c.f.Equipment) != count+1 || paid.GearHeroID != id || c.f.Gold != gold+q.Gold {
				t.Fatal("wrong receipt", paid)
			}
			g := c.f.Equipment[count]
			if g.ID != paid.GearID || g.itemAttributes != expected.itemAttributes || g.Name != expected.Name {
				t.Fatal("wrong finish", g)
			}
			if mode != "old-bag" {
				c.equipFitting(q)
			}
			trialCheckpoint(p, dir)
			c.tick("reply:complete:" + q.ID + ":Heron")
			if c.f.PaidQuests[q.ID] != paid || len(c.f.Equipment) != count+1 || c.f.Gold != gold+q.Gold {
				t.Fatal("duplicate fitted reward")
			}
			saved := c.f.Equipment[count]
			old := mode == "old-bag" || mode == "old-worn" || mode == "rook-oak"
			if saved.Ward+saved.Haste != 1 || (saved.Ward == 1) != old || saved.Equipped != (mode != "old-bag") || id != "alden" && c.f.rewardLoadout(c.f.hero("alden")).worn[slot] != original {
				t.Fatal("lost finish or changed leader gear", saved)
			}
			t.Logf("%s %s %s", id, saved.Name, rewardComparison(delta))
		})
	}
}

func TestEarnedDeckBoots(t *testing.T) {
	source := os.Getenv("KITHLANDS_DECK_BOOTS")
	if source == "" {
		t.Skip("requires a solo shoal_chain hand-in with the fitted deck boots")
	}
	dir := trialBandDir(t)
	for pick, warning := range []string{"Downgrade", "Same stats"} {
		t.Run(warning, func(t *testing.T) {
			p := soloMintRoad(t, source, dir)
			c := p.campaign
			q := c.f.secondToll.shoals.Jobs[2].Quest
			hero := c.f.hero(c.f.Founder)
			before := c.f.rewardLoadout(hero).worn["feet"]
			if q.ID != "shoal_chain" || before.ID == "" {
				t.Fatal(q.ID, before.Name)
			}
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) < 2 {
				t.Fatal("missing hand-in")
			}
			c.turn("reply:complete:" + q.ID + ":" + card.Errand.Choices[pick].ID)
			paid := c.f.PaidQuests[q.ID]
			command := "wear_reward:" + q.ID + ":" + hero.ID + ":" + paid.GearID
			if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Batch, func(a answer) bool { return a.ID == command && strings.HasSuffix(a.Label, warning) }) {
				t.Fatal("missing warning for " + before.Name)
			}
			if c.equipRoadFitting(q) || c.f.rewardLoadout(hero).worn["feet"].ID != before.ID {
				t.Fatal("lost deck boots")
			}
			c.equipFitting(q)
			if c.f.rewardLoadout(hero).worn["feet"].ID != paid.GearID {
				t.Fatal("manual swap should remain possible")
			}
		})
	}
}

func TestEarnedRoadFittings(t *testing.T) {
	root := os.Getenv("KITHLANDS_FIELD_FITTINGS_DIR")
	if root == "" {
		t.Skip("requires solo shoal_chain and coal_catch hand-ins with fitted deck boots and a Fox belt")
	}
	dir := trialBandDir(t)
	for _, id := range []string{"shoal_chain", "coal_catch"} {
		t.Run(id, func(t *testing.T) {
			p := soloMintRoad(t, filepath.Join(root, id+".json"), dir)
			c := p.campaign
			q := c.f.secondToll.shoals.Jobs[2].Quest
			if id == "coal_catch" {
				q = c.f.secondToll.coal.Yard.Jobs[1].Quest
			}
			hero := c.f.hero(c.f.Founder)
			kit := c.f.rewardLoadout(hero)
			slot := c.f.rewardSlot(id, hero)
			gold, count := c.f.Gold, len(c.f.Equipment)
			c.tick("talk:" + id)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 3 || len(card.Replies) != 3 || c.f.done(id) {
				t.Fatal("no alternative on earned hand-in", id)
			}
			offer := card.Errand.Choices[2]
			claim := "reply:" + card.Replies[2].ID
			c.turn(claim)
			paid := c.f.PaidQuests[id]
			if paid.GearHeroID != hero.ID || c.f.Gold != gold+q.Gold || len(c.f.Equipment) != count+1 {
				t.Fatal("wrong fitting cost, count or owner", paid)
			}
			item := c.f.Equipment[count]
			change := c.f.comparison(item, &kit)
			if paid.GearID != item.ID || item.Slot != q.Keepsake.Alternate.Slot || item.Slot != offer.Slot || item.Name != offer.Name || item.Level != q.Level || !bandImprovement(change) || rewardComparison(change) != offer.Comparison || item.Equipped {
				t.Fatal("bad claim", offer, item.Name, change)
			}
			c.t.Log(id, offer.Name, offer.Comparison)
			c.equipFitting(q)
			trialCheckpoint(p, dir)
			c.tick(claim)
			after := c.f.rewardLoadout(hero)
			if c.f.Gold != gold+q.Gold || len(c.f.Equipment) != count+1 || after.worn[slot].ID != kit.worn[slot].ID || after.worn[offer.Slot].ID != paid.GearID {
				t.Fatal("lost either piece or paid twice", id)
			}
		})
	}
}

func TestEarnedCrewFittingSwitch(t *testing.T) {
	source := os.Getenv("KITHLANDS_CREW_BOOT")
	if source == "" {
		t.Skip("requires a trio shoal_chain turn-in with fitted deck boots")
	}
	dir := trialBandDir(t)
	p := trialMintRoad(t, source, dir, 3)
	c := p.campaign
	q := c.f.secondToll.shoals.Jobs[2].Quest
	count, gold := len(c.f.Equipment), c.f.Gold
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 3 || card.Errand.Choices[2].ID != "alternate" {
		t.Fatal("missing founder ring")
	}
	claim := "reply:" + card.Replies[2].ID
	c.tick("reply:fit:" + q.ID + ":rook")
	card = c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 || card.Errand.Choices[0].Slot != "feet" {
		t.Fatal("expected two ordinary boot choices for Rook")
	}
	c.tick(claim)
	c.tick("reply:complete:" + q.ID + ":fit:rook:alternate")
	if c.f.done(q.ID) || len(c.f.Equipment) != count || c.f.Gold != gold {
		t.Fatal("paid for stale or unavailable alternative")
	}
	c.tick("reply:fit:" + q.ID + ":" + c.f.Founder)
	card = c.v.Council
	if card == nil || len(card.Replies) != 3 {
		t.Fatal("missing leader offer after refit")
	}
	c.tick("reply:" + card.Replies[2].ID)
	c.equipFitting(q)
	trialCheckpoint(p, dir)
	if c.f.PaidQuests[q.ID].GearHeroID != c.f.Founder || len(c.f.Equipment) != count+1 || c.f.Equipment[count].Slot != "ring_2" || c.f.Equipment[count].OwnerID != c.f.Founder || c.f.Gold != gold+q.Gold {
		t.Fatal("incorrect ring recipient")
	}
}

func TestEarnedRetainedKit(t *testing.T) {
	root := os.Getenv("KITHLANDS_RETAINED_KIT")
	if root == "" {
		t.Skip("requires solo183.json after Saltglass gloves and coat.json at Edda after fitting her coat")
	}
	dir := trialBandDir(t)
	for _, r := range []struct{ save, quest, prior, slot, end string }{
		{"solo183", "coal_lift", saltBell, "hands", "coal_roof"},
		{"coat", "shoal_call", backPayQuest, "body", "shoal_light"},
	} {
		t.Run(r.quest, func(t *testing.T) {
			p := soloMintRoad(t, filepath.Join(root, r.save+".json"), dir)
			f := p.f
			hero := f.hero(f.Founder)
			prior := f.PaidQuests[r.prior].GearID
			if prior == "" || f.rewardLoadout(hero).worn[r.slot].ID != prior || f.wearablePiece(hero, "head", f.Equipment) {
				t.Fatal("need earned equipment", r.prior)
			}
			out := t.TempDir()
			if dest := os.Getenv("KITHLANDS_RETAINED_PROOF"); dest != "" {
				var err error
				out, err = os.MkdirTemp(dest, r.quest+"-")
				if err != nil {
					t.Fatal(err)
				}
				t.Log(out)
			}
			p.fittings = &trialFittings{proofs: out, suggest: true, wearers: map[string]string{}}
			p.continuous, p.skipBunks = true, true
			start := f.Elapsed
			if f.inMint(f.anchor()) {
				pierChoice(p.campaign, mintReturn, ":quay")
				p.visit("salt_out")
			}
			if r.quest == "shoal_call" {
				pilotShoals(p, dir, 0)
				pilotLightship(p, dir, 0)
			} else {
				orchardPassage(p, dir, 0, bandReserve{}, true)
			}
			gear := f.PaidQuests[r.quest].GearID
			wear := p.wear.items[gear]
			if p.f != f || p.v.Level != 20 || !f.done(r.end) || p.wipes != 0 || wear == nil || wear.worn <= 0 {
				t.Fatal("incomplete journey", p.v.Level, p.wipes, gear)
			}
			t.Logf("%s %.1fs %.1fs combat %d encounters %d%% low, wore %s %.1fs", r.end, f.Elapsed-start, float64(p.combat)/10, p.encounters, p.low, wear.name, wear.worn)
			p.continuous = false
			trialCheckpoint(p, dir)
			kit := p.f.rewardLoadout(hero)
			receipt := p.f.PaidQuests[r.quest].Loot
			if !strings.Contains(receipt, wear.name) || strings.Contains(receipt, "no headgear") {
				t.Fatal("expected the selected item without the offer", receipt)
			}
			if kit.worn[r.slot].ID != prior || kit.worn["head"].ID != gear {
				t.Fatal("lost either equipped piece after reload", kit.worn[r.slot].Name, kit.worn["head"].Name)
			}
		})
	}
}
