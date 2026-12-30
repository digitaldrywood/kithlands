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
