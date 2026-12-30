package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMintCrewStamp(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{}, time.Unix(1, 0))
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.questItem("done:salt_cove", 1)
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.mint.Order
	r := d.Recut
	for _, k := range []string{"done:salt_wages", "done:shoal_light", mintOrdered, mintRecut, r.Watch[0].Mark, r.Watch[1].Mark} {
		f.questItem(k, 1)
	}
	g := f.mintWeapon(d.affixes[0])
	base, _ := f.equipmentTemplate(g)
	g = f.recutWeapon(g, base)
	for range f.economy.Artifice.Upgrades {
		f.stampUpgrade(&g)
	}
	f.storeGear(g)
	f.commerce("equip:" + g.ID)
	q := f.secondToll.shoals.Jobs[16].Quest
	q.Companion = "mira"
	piece := f.keepsakeGear(q, q.Keepsake.Affixes[0])
	f.storeGear(piece)
	f.commerce("equip:" + piece.ID)
	f.questReceiptFor(q.ID, q.Name, 0, 0, piece.Name, "", piece.ID, q.Companion)
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	ally := &f.Equipment[len(f.Equipment)-1]
	if f.mintOriginal() == nil || !f.mintOriginal().Equipped || !ally.Equipped {
		t.Fatal("missing gear", *ally)
	}
	find := func() string {
		t.Helper()
		card := f.tollCard()
		if card == nil {
			t.Fatal("no pan")
		}
		for _, a := range card.Replies {
			if strings.Contains(a.ID, ":"+piece.ID+":") {
				return "reply:" + a.ID
			}
		}
		return ""
	}
	if !strings.Contains(f.tollCard().Replies[0].Label, "Fully upgraded") {
		t.Fatal("hidden cap")
	}
	action := find()
	if action == "" {
		t.Fatal("missing crew option", f.tollCard())
	}
	ally.Locked = true
	if find() != "" {
		t.Fatal("locked item shown")
	}
	f.reply(action)
	if ally.Upgrade != 0 || f.Marks[r.Watch[0].receipt()] != 0 {
		t.Fatal("stale lock spent mark")
	}
	ally.Locked = false
	f.detourHost = d.Site
	original := *f.mintOriginal()
	before := f.gearBonus("mira")
	gold := f.Gold
	for i, w := range r.Watch {
		f.detourHost = d.Site
		ticket := find()
		if ticket == "" {
			t.Fatal("stamp unavailable", w)
		}
		f.reply(ticket)
		f.detourHost = d.Site
		f.reply(ticket)
		if f.Marks[w.receipt()] != 1 || ally.Upgrade != i+1 || f.mintOriginal().Upgrade != original.Upgrade || f.Gold != gold {
			t.Fatal("wrong amount", *ally)
		}
	}
	after := f.gearBonus("mira")
	if f.mintStampOpen() || !f.twinWeapon(*f.mintOriginal()) || f.mintOriginal().Ward != r.TwinBonus || after.Armor <= before.Armor || after.Power <= before.Power {
		t.Fatal("lost upgrade", before, after)
	}
}

func TestEarnedCrewStamp(t *testing.T) {
	path := os.Getenv("KITHLANDS_CREW_STAMP")
	if path == "" {
		t.Skip("requires earned Haul victory with a fitted companion")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, path, "crew")
	f := p.f
	d := f.secondToll.mint.Order
	w := d.Recut.Watch[0]
	if !f.done("shoal_light") || f.Marks[w.Mark] == 0 || f.Marks[w.receipt()] != 0 {
		t.Fatal("missing hard clear")
	}
	start := f.Elapsed
	pierChoice(p.campaign, lightReturn, ":cross")
	p.route("salt_out", "salt_camp")
	pierChoice(p.campaign, mintLift, ":descend")
	slot := striker
	p.input(fieldCommand{Leader: &slot})
	for _, mark := range []string{mintOrdered, mintRecut} {
		p.visit(d.Site)
		if p.v.Council == nil || len(p.v.Council.Replies) < 2 {
			t.Fatal("missing purchase")
		}
		p.turn("reply:" + p.v.Council.Replies[0].ID)
		if f.Marks[mark] == 0 {
			t.Fatal("failed order", mark)
		}
	}
	p.turn("equip:" + mintWeaponID)
	p.visit(d.Site)
	save("offer")
	card := p.v.Council
	if card == nil {
		t.Fatal("missing stamp desk")
	}
	chosen := slices.IndexFunc(card.Replies, func(a answer) bool {
		return strings.Contains(a.Label, f.hero("mira").Name) && strings.Contains(a.Label, w.Name)
	})
	if chosen < 0 || !strings.Contains(card.Replies[chosen].Preview, "+") {
		t.Fatal("no usable gift", card)
	}
	original := *f.mintOriginal()
	old := f.gearBonus("mira")
	gold := f.Gold
	ticket := "reply:" + card.Replies[chosen].ID
	p.turn(ticket)
	if p.v.Message != f.hero("mira").Name+" · "+card.Replies[chosen].Preview {
		t.Fatal("wrong gift receipt", p.v.Message)
	}
	p.turn(ticket)
	p.turn("reply:" + card.Replies[0].ID)
	if f.Gold != gold || f.Marks[w.receipt()] != 1 || f.mintStampOpen() || f.gearBonus("mira").Armor <= old.Armor || *f.mintOriginal() != original {
		t.Fatal("wrong gift or replay")
	}
	t.Logf("Gift %s %s · %.1f s · %dg · %+v to %+v", card.Replies[chosen].Label, card.Replies[chosen].Preview, f.Elapsed-start, gold, old, f.gearBonus("mira"))
	save("paid")
	trialCheckpoint(p, dir)
	if p.f.mintStampOpen() || p.f.mintStampName() != w.Name || p.f.gearBonus("mira").Armor <= old.Armor {
		t.Fatal("lost gift")
	}
}

func TestMintCrewWard(t *testing.T) {
	f := mintPilot(t, true).f
	d := f.secondToll.mint
	q := d.Jobs[3].Quest
	q.Companion = "mira"
	g := f.keepsakeGear(q, q.Keepsake.Affixes[0])
	g.Armor = f.economy.Artifice.ArmorKnee - g.Fortitude
	f.storeGear(g)
	f.commerce("equip:" + g.ID)
	f.questReceiptFor(q.ID, q.Name, 0, 0, g.Name, "", g.ID, q.Companion)
	offer, ok := f.crewStamp(q.Companion, d.Order.Recut.Watch[0])
	if !ok || offer.item.WatchWard != 1 || offer.item.Ward != g.Ward+1 || offer.item.Upgrade != 1 || offer.item.Armor != g.Armor {
		t.Fatal("expected one Ward in place of ineffective armor", offer)
	}
	e := &foeState{}
	e.ID, e.Level = "test", 20
	_, _, _, _, before := f.memberBonuses(healer)
	_, _, _, _, tankBefore := f.memberBonuses(tank)
	normal := f.incomingDamage(e, healer, 54, false, false)
	heavy := f.incomingDamage(e, healer, 54, true, false)
	*offer.ally = offer.item
	_, _, _, _, after := f.memberBonuses(healer)
	_, _, _, _, tankAfter := f.memberBonuses(tank)
	guarded := f.incomingDamage(e, healer, 54, true, false)
	if tankAfter != tankBefore || after != before+1 || guarded >= heavy || f.incomingDamage(e, healer, 54, false, false) != normal {
		t.Fatal("ward failed on heavy hit", before, after, heavy, guarded)
	}
	t.Logf("Ward %d→%d, heavy %d→%d, basic %d", before, after, heavy, guarded, normal)
	base, ok := f.equipmentTemplate(offer.item)
	if !ok || !f.validAttributes(offer.item, base) {
		t.Fatal("ward failed to load")
	}
	for _, count := range []int{-1, 0, 2, 3} {
		invalid := offer.item
		invalid.WatchWard = count
		if f.validAttributes(invalid, base) {
			t.Fatal("malformed ward", count)
		}
	}
}

func TestEarnedCrewWard(t *testing.T) {
	path := os.Getenv("KITHLANDS_CREW_WARD")
	if path == "" {
		t.Skip("requires a post-Orr party with ineffective Reinforce at the pan")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillWithGame(t, trialGame20(t), dir, path, "ward")
	f := p.f
	if f.mintOriginal() == nil || f.mintOriginal().Equipped || !f.mintStampOpen() {
		t.Fatal("not ready for upgrade")
	}
	p.visit(f.secondToll.mint.Order.Site)
	card := p.v.Council
	if card == nil {
		t.Fatal("missing offer")
	}
	recipient := f.hero(f.Lineup[tank])
	i := slices.IndexFunc(card.Replies, func(a answer) bool {
		return strings.Contains(a.Label, recipient.Name) && strings.Contains(a.Preview, "+1% Ward")
	})
	if i < 0 {
		t.Fatal("no ward option", card.Replies)
	}
	_, _, _, _, prior := f.memberBonuses(tank)
	action := "reply:" + card.Replies[i].ID
	p.turn(action)
	if p.v.Message != recipient.Name+" · "+card.Replies[i].Preview {
		t.Fatal("wrong receipt", p.v.Message)
	}
	t.Log("Receipt", p.v.Message)
	p.turn(action)
	trialCheckpoint(p, dir)
	_, _, _, _, after := p.f.memberBonuses(tank)
	if after != prior+1 || p.f.mintStampOpen() || p.f.mintOriginal().Equipped || p.f.mintOriginal().Upgrade != 0 {
		t.Fatal("reload or replay", prior, after)
	}
	save("reloaded")
}
