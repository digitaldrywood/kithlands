package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMintTally(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.mint.Tally
	trade := f.economy.Artificer
	f.Gold = 300
	f.warp(f.place(mintAssay).point)
	f.setCount(d.ink, 1)
	for _, row := range d.Choices {
		f.setCount(row.Stone, 2)
	}
	check := func(count int) []tallyOffer {
		t.Helper()
		offers, line := f.mintTallyOffers()
		if len(offers) != count {
			t.Fatalf("got %d wanted %d: %s", len(offers), count, line)
		}
		return offers
	}
	check(0)
	f.questItem("done:salt_wages", 1)
	check(0)
	f.schoolAction("learn:" + trade)
	check(0)
	f.gainTrade(trade, 2)
	offer := check(4)[1]
	f.warp(f.place(mintReturn).point)
	f.mintTallyReply(offer.id)
	f.warp(f.place(mintAssay).point)
	f.Gold = offer.charge - 1
	f.mintTallyReply(offer.id)
	if f.Marks[mintTallyMade] != 0 || f.count(d.ink) != 1 {
		t.Fatal("free or remote tally")
	}
	sockets := f.economy.Artifice.Socket
	f.economy.Artifice.Socket = maps.Clone(sockets)
	station := d.Choices[0].Station
	expensive := sockets[station]
	expensive.Gold += 20
	f.economy.Artifice.Socket[station] = expensive
	f.Gold = offer.charge
	card := f.pierCard(f.place(mintAssay))
	if card == nil || len(card.Replies) != 3 || !strings.Contains(card.Replies[0].Preview, f.material(d.Choices[1].Stone).Name) || !strings.Contains(card.Replies[1].Preview, f.material(d.Choices[1].Stone).Name) {
		t.Fatalf("affordable setting hidden %+v", card)
	}
	f.economy.Artifice.Socket = sockets
	f.Gold = 300
	f.mintTallyReply(offer.id)
	f.mintTallyReply(offer.id)
	if f.Gold != 300-offer.charge || f.count(d.ink) != 0 || f.count(offer.stone) != 1 || f.Marks[mintTallyMade] != f.Serial {
		t.Fatal("wrong bill")
	}
	check(0)
	f.questItem("done:coal_orr", 1)
	check(0)
	pulse(f, fieldCommand{Action: "equip:" + offer.item.ID})
	old := f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[d.Slot]
	if old.ID != offer.item.ID {
		t.Fatal("could not wear tally")
	}
	next := check(3)[2]
	maker := f.Lineup[f.Leader]
	other := slices.IndexFunc(f.heroes, func(h fieldHero) bool { return h.ID != maker && h.Role == old.Role })
	if other < 0 {
		t.Fatal("need another compatible hero")
	}
	guest := f.heroes[other].ID
	f.Lineup[f.Leader] = guest
	next.old.OwnerID = guest
	f.Studies[guest] = f.Studies[maker]
	if _, line := f.mintTallyOffers(); line != d.Maker || f.wearer(*next.old) != guest || !f.hasProfession(trade) {
		t.Fatal("another trained wearer could reset the tally", line)
	}
	f.mintTallyReply(next.id)
	f.Lineup[f.Leader] = maker
	next.old.OwnerID = maker
	next.old.Locked = true
	f.mintTallyReply(next.id)
	if f.Marks[mintTallyReset] != 0 {
		t.Fatal("changed locked tally")
	}
	next.old.Locked = false
	f.mintTallyReply(next.id)
	f.mintTallyReply(next.id)
	check(0)
	before, first := f.trinketPair(old)
	after, second := f.trinketPair(*next.old)
	if first.Recharge <= 0 || second.Mend <= 0 || before.Trigger != "dodge" || after.Trigger != before.Trigger || next.old.Power != old.Power-first.Power+second.Power || next.old.Mana != old.Mana-first.Mana+second.Mana || next.old.Armor != old.Armor-first.Armor+second.Armor {
		t.Fatal("old setting stacked or new setting missing")
	}
	if f.Gold != 300-offer.charge-next.charge || f.count(next.stone) != 1 || *next.old != next.item || next.item.ID != old.ID || f.Marks[mintTallyReset] != 1 {
		t.Fatal("lost original tally")
	}
}

func saveMintTally(p *pilgrimage, tag string) {
	f := p.f
	if root := os.Getenv("KITHLANDS_TALLY_PROOF"); root != "" {
		file := filepath.Join(root, strings.ReplaceAll(p.t.Name(), "/", "-")+"-"+tag+".json")
		if err := f.writeSave(file, os.Link); err != nil {
			p.t.Fatal(err)
		}
	}
}
func pilotTally(p *pilgrimage, mode string, side int) {
	c, f := p.campaign, p.f
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	pierChoice(c, mintLift, ":descend")
	gold, iron := f.Gold, f.count("iron")
	switch mode {
	case "craft":
		p.visit(mintAssay)
		saveMintTally(p, "die")
		d := f.secondToll.mint.Tally
		if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, d.Learn) {
			c.fail("missing ink instructions")
		}
		c.tick("trade:learn:" + f.economy.Artificer)
		p.visit(mintInkBench)
		if c.v.Station != "craft" || c.v.StationName != f.place(mintInkBench).Name || f.serviceRoutes()["craft"].ID != mintInkBench {
			c.fail("missing local workbench")
		}
		r := hollowRecipe(c.t, f, d.Recipe)
		if !r.CanMake || r.BatchReview != nil {
			c.fail("cannot grind a spare batch of ink")
		}
		c.tick("make:" + d.Recipe)
		if f.count(d.ink) != 1 || f.count("iron") != iron-1 {
			c.fail("ink not kept")
		}
		p.visit(mintAssay)
		saveMintTally(p, "choice")
		stone := "crystal"
		if side == 1 {
			stone = "amber"
		}
		before, practice := f.count(stone), f.tradeXP(f.economy.Artificer)
		offers, _ := f.mintTallyOffers()
		i := slices.IndexFunc(offers, func(o tallyOffer) bool {
			return o.stone == stone && strings.Contains(f.charmEffect(o.item), "on dodge")
		})
		if i < 0 || c.v.Council == nil || !strings.Contains(c.v.Council.Replies[i].Preview, f.charmEffect(offers[i].item)) {
			c.fail("missing Dodge setting")
		}
		o := offers[i]
		replyPier(c, mintAssay, ":"+o.id)
		c.tick("equip:" + o.item.ID)
		if f.Gold != gold-o.charge || f.count(d.ink) != 0 || f.count(stone) != before-1 || f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[d.Slot].ID != o.item.ID || f.tradeXP(f.economy.Artificer) <= practice {
			c.fail("wrong setting")
		}
		saveMintTally(p, "worn")
		p.t.Logf("Tally cost %dg · %s · %s", gold-f.Gold, f.charmEffect(o.item), o.item.Name)
	case "order":
		d := &f.secondToll.mint.Order
		p.visit(d.Site)
		c.turn("reply:" + p.v.Council.Replies[0].ID)
		c.tick("equip:" + mintWeaponID)
		if f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[d.Slot].ID != mintWeaponID || f.Gold != gold-d.Price || f.count("iron") != iron-1 {
			c.fail("missing paid weapon")
		}
	case "skip":
		pierChoice(c, mintAssay, ":leave")
	}
	pierChoice(c, mintReturn, ":ascend")
}

func pilotResetTally(p *pilgrimage, road string) {
	f := p.f
	saveMintTally(p, "finished")
	stone := "amber"
	if road == "islands" {
		p.route("salt_out", "salt_camp")
	} else {
		p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
		stone = "crystal"
	}
	pierChoice(p.campaign, mintLift, ":descend")
	p.visit(mintAssay)
	saveMintTally(p, "return")
	offers, line := f.mintTallyOffers()
	idx := slices.IndexFunc(offers, func(o tallyOffer) bool { return o.stone == stone && o.old != nil })
	if idx < 0 {
		p.fail("missing " + stone + " return offer: " + line)
	}
	o := offers[idx]
	gold, n, id := f.Gold, f.count(stone), o.old.ID
	replyPier(p.campaign, mintAssay, ":"+o.id)
	if f.Gold != gold-o.charge || f.count(stone) != n-1 || *o.old != o.item || o.old.ID != id || f.Marks[mintTallyReset] != 1 {
		p.fail("failed to turn tally")
	}
	saveMintTally(p, "turned")
	p.t.Logf("Turned for %dg %s", o.charge, f.charmEffect(o.item))
}

func TestEarnedMintTally(t *testing.T) {
	root := os.Getenv("KITHLANDS_TALLY_MINT")
	if root == "" {
		t.Skip("needs fresh post-wages founders")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		for _, road := range []string{"islands", "orchard"} {
			for _, mode := range []string{"craft", "skip", "order"} {
				t.Run(name+"/"+road+"/"+mode, func(t *testing.T) {
					p := trialMintRoad(t, filepath.Join(root, name+"183.json"), dir, 1+side*2)
					p.continuous, p.skipBunks = true, true
					p.pressure = &partyPressure{}
					j := roadJourney{}
					p.roles = &roadRoles{matched: &j}
					if side == 1 {
						p.roadOrders("auto")
						p.fittings = roadFittings(road == "islands")
					}
					f := p.f
					start := f.Elapsed
					pilotTally(p, mode, side)
					if road == "islands" {
						pilotShoals(p, dir, side)
						pilotLightship(p, dir, side)
					} else {
						orchardPassage(p, dir, side, bandReserve{}, true)
					}
					if f != p.f || p.v.Level != 20 || p.wipes != 0 {
						p.fail("incomplete tally trip")
					}
					t.Logf("TALLY %s %.1fs %d fights %.1fs combat min %d%% hits %d gold %d", t.Name(), f.Elapsed-start, j.route.count, j.route.seconds, j.route.low, j.route.damage, f.Gold)
					if side == 1 && mode == "craft" {
						pilotResetTally(p, road)
					}
					p.continuous = false
					trialCheckpoint(p, dir)
				})
			}
		}
	}
}
