package main

import (
	"reflect"
	"strings"
	"testing"
)

func pilotWoodOrder(c *campaign, index int, save func(string)) {
	f := c.f
	o := &f.secondToll.wood.Mender.Orders[index]
	lead := f.Leader
	switchTo := func(i int) {
		if f.Leader != i {
			c.input(fieldCommand{Leader: &i})
		}
		if f.Leader != i {
			c.fail("cannot hand off for fitting")
		}
	}
	for i, id := range f.Lineup[:f.Progress.Size] {
		switchTo(i)
		h := f.hero(id)
		c.visit(o.Site)
		save(o.Slot + "-" + id)
		card := c.v.Council
		if card == nil || len(card.Replies) != 3 {
			c.fail("no work order for " + id)
		}
		kit := f.rewardLoadout(h)
		k := 0
		if i > 0 || index == 1 {
			k = 1
		}
		g, verb, _ := f.woodOffer(o, h, o.affixes[k])
		change := f.comparison(g, &kit)
		option := card.Replies[k]
		oak, _, _ := f.woodOffer(o, h, o.affixes[0])
		absorb := protectionPreview(c.v.Party[f.Leader].Armor, f.comparison(oak, &kit).Armor)
		if !strings.Contains(card.Clue, absorb) {
			c.fail("absorb forecast missing for " + id)
		}
		if !strings.HasSuffix(option.ID, ":"+verb) || option.Preview != rewardComparison(change) {
			c.fail("unstable terms " + id)
		}
		before, cost, items := f.gearBonus(id), f.Gold, len(f.Equipment)
		ticket := "reply:" + option.ID
		c.turn(ticket)
		c.turn(ticket)
		if f.Gold != cost-o.Price || len(f.Equipment) != items+1 || !reflect.DeepEqual(f.Equipment[items], g) {
			c.fail("wrong piece or charged twice")
		}
		if c.upgradeSources[g.ID] != "purchase" {
			c.fail("missing workshop purchase " + id)
		}
		worn := c.gearEquipped["purchase"]
		c.turn("equip:" + g.ID)
		if c.gearEquipped["purchase"] != worn+1 {
			c.fail("missing equipped purchase " + id)
		}
		after := f.gearBonus(id)
		if got := f.rewardLoadout(h).worn[g.Slot]; got.ID != g.ID || !got.Equipped || after.Power-before.Power != change.Power || after.Armor-before.Armor != change.Armor || after.Mana-before.Mana != change.Mana || got.Haste-kit.worn[g.Slot].Haste != change.Haste || got.Ward-kit.worn[g.Slot].Ward != change.Ward {
			c.fail("wrong power after equipping " + id)
		}
		c.t.Logf("Work order %s %s %s L%d to %d %s paid %dg", id, h.ClassID, g.Slot, kit.worn[g.Slot].Level, g.Level, option.Preview, o.Price)
	}
	switchTo(lead)
	save(o.Slot + "-worn")
}

func TestWoodOrders(t *testing.T) {
	control, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"wood_thimble", "wood_pawl"} {
		control.questItem("done:"+id, 1)
	}
	for _, o := range control.secondToll.wood.Mender.Orders {
		if control.woodOrderAt(o.Site) != nil {
			t.Fatal("future order available in level 20 game")
		}
	}
	dir := frontierBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[23] - f.Progress.XP)
	f.ClassChoices = map[string]string{}
	for n, o := range f.secondToll.wood.Mender.Orders {
		f.warp(f.place(o.Site).point)
		f.detourHost = o.Site
		if f.woodOrderAt(o.Site) != nil {
			t.Fatal("premature work order")
		}
		f.questItem("done:"+[]string{"wood_thimble", "wood_pawl"}[n], 1)
		f.Gold = o.Price
		count := 0
		for _, h := range f.heroes {
			for _, career := range h.Paths {
				f.Lineup[0] = h.ID
				f.ClassChoices[h.ID] = career
				f.Masteries[h.ID] = f.Masteries["alden"]
				card := f.tollCard()
				if card == nil || len(card.Replies) != 3 || card.Replies[0].Preview == card.Replies[1].Preview {
					t.Fatal("no comparison", h.ID, career, card)
				}
				for i, a := range o.affixes {
					item, offer, reason := f.woodOffer(&o, f.hero(h.ID), a)
					if offer == "" || !strings.HasSuffix(card.Replies[i].ID, ":"+offer) || item.Minimum != o.Level || item.Slot != o.Slot || item.Affix != a.Name || f.requirement(item) != "" {
						t.Fatal("wrong fit", h.ID, career, reason)
					}
				}
				count++
			}
		}
		if count != 38 {
			t.Fatal("incomplete roster", count)
		}
	}
	o := f.secondToll.wood.Mender.Orders[1]
	card := f.tollCard()
	ticket := "reply:" + card.Replies[0].ID
	f.reply("reply:" + card.Replies[2].ID)
	if len(f.Equipment) != 0 || f.Gold != o.Price {
		t.Fatal("charged for leaving")
	}
	f.Gold--
	f.detourHost = o.Site
	f.reply(ticket)
	if len(f.Equipment) != 0 || f.Gold != o.Price-1 || len(f.tollCard().Replies) != 1 {
		t.Fatal("charged beyond available funds")
	}
	f.Gold++
	for i := 0; i < 120 && !f.bagFull(companyBag); i++ {
		f.rollGear("", 1)
	}
	h := f.hero(f.Lineup[0])
	for i := 0; i < 120 && !f.bagFull(h.ID); i++ {
		f.rollGear("", 1)
		f.Equipment[len(f.Equipment)-1].PackID = h.ID
	}
	if !f.bagFull(companyBag) || !f.bagFull(h.ID) {
		t.Fatal("expected packed bags")
	}
	f.detourHost = o.Site
	if card = f.tollCard(); card == nil || len(card.Replies) != 1 || !strings.Contains(card.Clue, "Bags") {
		t.Fatal("missing bag warning", card)
	}
}

func TestWoodWorkshopNames(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ site, quest, kind string }{
		{"coals", "wood_pawl", "forge"}, {"spool", "wood_thimble", "craft"},
	} {
		s := f.place(woodPrefix + test.site)
		f.warp(s.point)
		if f.workshopSite(s).Kind != "toll" {
			t.Fatal("early workshop", s.ID)
		}
		f.questItem("done:"+test.quest, 1)
		v := f.frame(true)
		if v.Station != test.kind || v.StationName != s.Name || s.Name == "" {
			t.Fatal("wrong workshop", s.ID, v.Station, v.StationName)
		}
		n := 0
		for _, r := range v.Recipes {
			if r.Station == test.kind {
				n++
				if r.StationName != s.Name {
					t.Fatal("wrong local recipe directions", r.ID, r.StationName, s.Name)
				}
			}
		}
		if n == 0 {
			t.Fatal("no local recipes", s.ID)
		}
	}
	if f.woodSalvageOpen(woodPrefix + "weight") {
		t.Fatal("future salvage at 20")
	}
}

func TestWoodCompanionFit(t *testing.T) {
	f, err := testGame(t).newField(frontierBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.unlock("rook")
	f.awardXP(f.rules.Levels[23] - f.Progress.XP)
	f.Masteries["rook"] = f.Masteries["alden"]
	o := &f.secondToll.wood.Mender.Orders[0]
	f.questItem("done:wood_thimble", 1)
	f.warpInFormation(f.place(o.Site).point)
	f.detourHost = o.Site
	f.Gold = o.Price
	h := f.hero("rook")
	kit := f.classPiece(h, "ring_1")
	ring := f.rollLimitedItem(kit.ID, 0, 0, 20)
	f.storeGear(ring)
	f.commerce("equip:" + ring.ID)
	mark := "Lead with " + h.Name + " for " + kit.SetName + " 2pc."
	if card := f.tollCard(); card == nil || !strings.Contains(card.Clue, mark) {
		t.Fatal("no set advice", mark, card)
	}
	f.Gold--
	if strings.Contains(f.tollCard().Clue, mark) {
		t.Fatal("unaffordable suggestion")
	}
	f.Gold++
	f.questItem(o.mark(h.ID), 1)
	if strings.Contains(f.tollCard().Clue, mark) {
		t.Fatal("repeated fit")
	}
}
