package main

import (
	"fmt"
	"os"

	"strings"
	"testing"
)

func TestOrchardBottles(t *testing.T) {
	dir := trialBandDir(t)
	for crew := range 3 {
		t.Run(fmt.Sprint(crew), func(t *testing.T) {
			p := choirPilot(t, dir, crew == 2)
			f := p.f
			job := &f.secondToll.coal.Yard.Jobs[3]
			q := job.Quest
			delete(f.Marks, "done:"+q.ID)
			for _, id := range []string{"coal_smoke", "coal_catch", "coal_reflector"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 2)
			b := f.secondToll.coal.Yard.Bottles
			if crew == 0 {
				f.questItem(q.Event, 1)
				if s := f.hoistStep(job, 3); s.Line != job.Steps[3].Line {
					t.Fatal("old crate relabeled")
				}
			} else {
				site := job.Steps[2].Site
				f.warpInFormation(f.place(site).point)
				p.visit(site)
				card := p.v.Council
				if card == nil || len(card.Replies) < 2 || !strings.Contains(card.Clue, b.Water[f.shoalIndex(coalWater)]) || card.Replies[crew-1].Label != b.Crews[crew-1].Lower {
					t.Fatal("lost water consequence", card)
				}
				replyPier(p.campaign, site, fmt.Sprintf(":2:%d", crew-1))
				if f.Marks[bottleCrew] != crew || f.progress(q) != 3 {
					t.Fatal("lost dispatch")
				}
				f.hoistReply(site, fmt.Sprintf("2:%d", 2-crew))
				trialCheckpoint(p, dir)
				f = p.f
				if f.Marks[bottleCrew] != crew {
					t.Fatal("reassigned crate")
				}
				site = job.Steps[3].Site
				f.warpInFormation(f.place(site).point)
				pierChoice(p.campaign, site, fmt.Sprintf(":3:%d", 2-crew))
				if f.progress(q) != 3 {
					t.Fatal("wrong label")
				}
			}
			site := job.Steps[3].Site
			f.warpInFormation(f.place(site).point)
			pierChoice(p.campaign, site, fmt.Sprintf(":3:%d", max(crew-1, 0)))
			if f.progress(q) != 4 {
				t.Fatal("missing load")
			}
			f.questItem("done:"+q.ID, 1)
			f.warpInFormation(f.place(coalHome).point)
			for roof := 1; roof <= 2; roof++ {
				f.Marks[choirRoof] = roof
				f.packBottles()
				if f.Marks[bottlePaid] != 0 {
					t.Fatal("early payout")
				}
				if crew > 0 && f.choirStep(4, 0).Line != b.Crews[crew-1].Roof {
					t.Fatal("roof decision lost crate")
				}
				f.questItem("done:coal_roof", 1)
				oldFood, oldOre := f.count("barley_supper"), f.count("silver")
				f.packBottles()
				f.packBottles()
				if crew == 0 {
					if f.Marks[bottlePaid] != 0 || f.count("barley_supper") != oldFood || f.count("silver") != oldOre {
						t.Fatal("retroactive grant")
					}
				} else if f.count("barley_supper")-oldFood != 2*(4-crew-roof) || f.count("silver")-oldOre != crew+roof-2 || f.Marks[bottlePaid] != 1 {
					t.Fatal("wrong or repeated parcel", crew, roof)
				}
				delete(f.Marks, "done:coal_roof")
				delete(f.Marks, bottlePaid)
			}
		})
	}
}

func TestEarnedOrchardParcel(t *testing.T) {
	source := os.Getenv("KITHLANDS_ORCHARD_PARCEL")
	if source == "" {
		t.Skip("set KITHLANDS_ORCHARD_PARCEL to the earned post-roof Tip Yard save")
	}
	dir := trialBandDir(t)
	p := soloMintRoad(t, source, dir)
	f := p.f
	if !f.done("coal_roof") || f.done("coal_orr") || f.Marks[bottlePaid] != 0 || !f.near(f.place(coalHome)) {
		t.Fatal("expected solo return before parcel")
	}
	oldFood, oldOre := f.count("barley_supper"), f.count("silver")
	pierChoice(p.campaign, coalHome, ":back")
	p.checkpoint("Leave parcel")
	pierChoice(p.campaign, coalTram, ":out")

	p.visit(coalHome)
	if p.v.Council == nil || len(p.v.Council.Replies) == 0 {
		t.Fatal("no wagon")
	}
	if !p.f.bottlesSent() {
		if len(p.v.Council.Replies) != 1 {
			t.Fatal("legacy parcel")
		}
		replyPier(p.campaign, coalHome, ":back")
		return
	}
	replyPier(p.campaign, coalHome, ":parcel")
	p.checkpoint("Claim parcel")
	p.turn("reply:toll:" + coalHome + ":parcel")
	if p.f.Marks[bottlePaid] != 1 || p.f.count("barley_supper")-oldFood+2*(p.f.count("silver")-oldOre) != 4 || p.f.Gold != f.Gold {
		t.Fatal("wrong or repeated goods")
	}
	pierChoice(p.campaign, coalHome, ":back")
	if !p.f.near(p.f.place(coalTram)) {
		t.Fatal("trapped in Orchard")
	}
}

func pilotCageShipment(p *pilgrimage, dir string) {
	c := p.campaign
	mode := os.Getenv("KITHLANDS_CAGE_PARCEL")
	if mode != "fill" && mode != "keep" && mode != "fitters" {
		c.t.Fatal("choose fill, keep or fitters")
	}
	c.visit(choirReturn)
	saveFerra(c, "cage")
	replyPier(c, choirReturn, ":parcel:open")
	kit := c.f.fitterDelivery()
	stock := c.f.count(kit.Item)
	if mode == "fitters" {
		saveFerra(c, "trade")
		if kit.Count == 0 || c.v.Council == nil || len(c.v.Council.Replies) < 4 || !strings.Contains(c.v.Council.Replies[2].Label, c.f.material(kit.Item).Name) {
			c.fail("missing fitters")
		}
	}
	food, ore, water := c.f.count("barley_supper"), c.f.count("silver"), c.f.count("water")
	trade := c.f.Marks[choirRoof]
	crew := c.f.Marks[bottleCrew]
	felt := 0
	if c.f.extraFelt() {
		felt = 1
	}
	foodLots, oreLots := 2-crew, crew-1
	if mode == "keep" {
		foodLots += 2 - trade
		oreLots += trade - 1
	}
	foodLots += felt * (trade - 1)
	oreLots += felt * (2 - trade)
	bottles := 0
	if mode == "fill" {
		bottles = c.f.secondToll.coal.Yard.Bottles.Cage.Count
	}
	replyPier(c, choirReturn, ":parcel:"+mode)
	trialCheckpoint(p, dir)
	c.tick("reply:toll:" + choirReturn + ":parcel:" + mode)
	if c.f.Marks[bottlePaid] != 1 || c.f.count("barley_supper") != food+2*foodLots || c.f.count("silver") != ore+oreLots || c.f.count("water") != water+bottles {
		c.fail("wrong early shipment")
	}
	if mode == "fitters" {
		if c.f.count(kit.Item) != stock+kit.Count {
			c.fail("wrong fitters’ trade")
		}
		saveFerra(c, "paid")
		c.t.Logf("Fitters at %.1fs: %s ×%d, %s", c.f.Elapsed, kit.Item, kit.Count, c.f.fitterReport())
	}
	c.t.Logf("Cage %s at %.1fs, +%d suppers, +%d ore, water %d→%d, mana %v", mode, c.f.Elapsed, 2*foodLots, oreLots, water, c.f.count("water"), c.f.Mana)
	if mode == "fill" {
		slot := 0
		for i := range c.f.Progress.Size {
			if c.f.Mana[i] < c.f.Mana[slot] {
				slot = i
			}
		}
		if c.f.Mana[slot] < 80 {
			c.packedBreak(slot, "water")
		}
	}
}

func TestSootCageParcel(t *testing.T) {
	dir := trialBandDir(t)
	for roof := 1; roof <= 2; roof++ {
		p := choirPilot(t, dir, false)
		f := p.f
		f.awardXP(f.rules.Levels[18] - f.Progress.XP)
		f.warpInFormation(f.place(choirReturn).point)
		f.questItem(choirRoof, roof)
		f.questItem(bottleCrew, roof)
		f.kilnChoirReply(choirReturn, "parcel:open")
		if f.secondToll.coal.Yard.Bottles.open {
			t.Fatal("premature shipment")
		}
		f.questItem("done:coal_roof", 1)
		for !f.bagFull(companyBag) {
			f.Equipment = append(f.Equipment, fieldItem{ID: fmt.Sprint(len(f.Equipment))})
		}
		c := p.campaign
		c.tick("")
		pierChoice(c, choirReturn, ":parcel:open")
		replyPier(c, choirReturn, ":parcel:back")
		if !f.cageShipment() || f.secondToll.coal.Yard.Bottles.open {
			t.Fatal("declining spent the parcel")
		}
		replyPier(c, choirReturn, ":parcel:open")
		item := f.secondToll.coal.Yard.Bottles.Crews[roof-1]
		stock, water, gold := f.count(item.Item), f.count("water"), f.Gold
		replyPier(c, choirReturn, ":parcel:fill")
		pierChoice(c, choirReturn, ":home")
		f.packBottles()
		if f.count("water") != water+3 || f.count(item.Item) != stock+item.Units || f.Gold != gold || !f.bagFull(companyBag) || f.Marks[bottlePaid] != 1 {
			t.Fatal("cross-site delivery lost or repeated goods")
		}
	}
}

func TestFitterTrade(t *testing.T) {
	dir := trialBandDir(t)
	for route := 0; route <= 2; route++ {
		p := choirPilot(t, dir, false)
		f := p.f
		f.awardXP(f.rules.Levels[18] - f.Progress.XP)
		f.warpInFormation(f.place(choirReturn).point)
		for _, id := range []string{"coal_breath", "coal_draw", "coal_interval", "coal_roof"} {
			f.questItem("done:"+id, 1)
		}
		f.questItem(choirRoof, 1)
		f.questItem(bottleCrew, 2)
		f.questItem(ferraCaught, 1)
		if route > 0 {
			f.questItem(grateResult, route)
		}
		p.tick("")
		pierChoice(p.campaign, choirReturn, ":parcel:open")
		c := p.v.Council
		if route == 0 {
			if f.fitterReport() != "" || len(c.Replies) != 3 {
				t.Fatal("retroactive rescue")
			}
			f.kilnChoirReply(choirReturn, "parcel:fitters")
			if !f.cageShipment() {
				t.Fatal("legacy parcel spent")
			}
			continue
		}
		kit := f.fitterDelivery()
		if len(c.Replies) != 4 || !strings.Contains(c.Replies[2].Label, f.material(kit.Item).Name) {
			t.Fatal("no trade", c)
		}
		if strings.Contains(c.Replies[2].Label, "First Aid") != (route == grateCrawl) {
			t.Fatal("incorrect skill warning", c.Replies[2])
		}
		if route == grateCrawl {
			skill := f.bandageRequirement(kit.Item)
			f.saveTraining("First Aid", tradeTraining{Skill: skill, Cap: 225})
			pierChoice(p.campaign, choirReturn, ":parcel:open")
			if strings.Contains(p.v.Council.Replies[2].Label, "First Aid") {
				t.Fatal("trained leader warned")
			}
		}
		for _, q := range f.choirBook(nil) {
			if (q.ID == "coal_draw" || q.ID == "coal_roof") && !strings.Contains(q.Coda, kit.Report[0]) {
				t.Fatal("missing closure", q.ID, q.Coda)
			}
		}
		before, ore, food, water := f.count(kit.Item), f.count("silver"), f.count("barley_supper"), f.count("water")
		replyPier(p.campaign, choirReturn, ":parcel:fitters")
		trialCheckpoint(p, dir)
		f = p.f
		f.kilnChoirReply(choirReturn, "parcel:fill")
		f.kilnChoirReply(choirReturn, "parcel:fitters")
		pierChoice(p.campaign, choirReturn, ":home")
		f.packBottles()
		if f.count(kit.Item) != before+kit.Count || f.count("water") != water || f.count("silver") != ore+2 || f.count("barley_supper") != food || f.Marks[bottlePaid] != 1 || f.cageShipment() {
			t.Fatal("wrong or repeated shipment", f.Goods)
		}
	}
}
