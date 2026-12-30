package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedCanvasRoof(t *testing.T) {
	root := os.Getenv("KITHLANDS_CANVAS_ROOF")
	if root == "" {
		t.Skip("set KITHLANDS_CANVAS_ROOF to earned pre-coal_roof saves")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo", "preset", "auto", "idle", "covered"} {
		t.Run(mode, func(t *testing.T) {
			source := mode
			if mode == "idle" {
				source = "preset"
			}
			if mode == "covered" {
				source = "solo"
			}
			g := testGame(t)
			if source == "solo" {
				g = trialGame20(t)
			}
			p, _ := earnedDrillWithGame(t, g, dir, filepath.Join(root, "base-"+source+"-pre-coal_roof.json"), mode)
			p.continuous = true
			p.provisioned = true
			c := p.campaign
			f := c.f
			roof := f.secondToll.coal.Choir.Jobs[4]
			c.visit("choir_bunk")
			c.acceptQuest(roof.Quest.ID)
			pierChoice(c, roof.Steps[0].Site, fmt.Sprintf(":0:%d", f.choirSupply()))
			pilotSlate(p, dir, roof.Quest, false)
			pierChoice(c, roof.Steps[1].Site, ":1:0")
			c.visit(roof.Quest.NPC)
			c.claim(roof.Quest.ID)
			d := &f.secondToll.coal.Choir.Shelter
			if !f.done("coal_roof") || c.v.Level != 20 || f.done("coal_orr") {
				t.Fatal("roof control invalid", c.v.Level)
			}
			c.visit("choir_bunk")
			c.acceptQuest(shelterQuest)
			c.visit(d.Site)
			yardProof(t, f, mode+"-sheet.json")
			c.pressure = &partyPressure{}
			c.patrolCasts, c.patrolImpacts, c.patrolStops = map[string]int{}, map[string]int{}, map[string]int{}
			start, xp, gold := f.Elapsed, f.Progress.XP, f.Gold
			action := ":canvas:save"
			if mode == "covered" {
				action = ":canvas:use"
			}
			replyPier(c, d.Site, action)
			if f.Marks[shelterWatch] == 0 || !c.v.Combat {
				t.Fatal("wing missing", c.v.Message)
			}
			wagon := f.place(d.Site).point
			bait := wagon.add(point{X: 6})
			saved := false
			for n := 0; n < 1200 && c.v.Combat && c.wipes == 0; n++ {
				e := f.foe(shelterWing)
				if e == nil {
					e = f.foe(shelterMate)
				}
				if e == nil {
					break
				}
				if e.Remaining > 0 && !saved {
					yardProof(t, f, mode+"-dive.json")
					saved = true
				}
				switch {
				case mode == "idle" || mode == "covered" && f.Marks[shelterBurns] == 0:
					c.tick("")
				case e.Remaining <= 0 && f.anchor().dist(wagon) < 4:
					if len(f.path) == 0 {
						c.input(fieldCommand{Go: true, point: bait})
					} else {
						c.tick("")
					}
				default:
					c.fight()
				}
			}
			t.Logf("CANVAS %s supply=%d roof=%d %.1fs low=%d damage=%d healed=%d downs=%d wipes=%d casts=%v hits=%v stops=%v message=%s", mode, f.choirSupply(), f.Marks[choirRoof], f.Elapsed-start, c.pressure.low, c.pressure.damage, c.pressure.heal, c.downs, c.wipes, c.patrolCasts, c.patrolImpacts, c.patrolStops, f.Progress.Message)
			if f.Progress.XP != xp || f.Gold != gold || c.wipes != 0 {
				t.Fatal("unexpected reward or wipe")
			}
			if mode == "idle" {
				if f.progress(d.Quest) != 0 || f.Marks[shelterWatch] != 0 {
					t.Fatal("idle bypass")
				}
				return
			}
			if f.progress(d.Quest) != 1 || f.Marks[shelterWatch] != 0 {
				t.Fatal("lost shelter")
			}
			item := d.Item[f.choirSupply()]
			bonus := 0
			for _, pile := range f.Drops {
				for _, drop := range pile.Items {
					if drop.ID == item {
						bonus += drop.Quantity
					}
				}
			}
			if mode == "covered" && bonus > 0 || mode != "covered" && bonus != 2 {
				t.Fatal("wrong extra supplies", bonus)
			}
			c.visit(d.Quest.NPC)
			yardProof(t, f, mode+"-safe.json")
			p.turnInFitting(d.Quest, f.choirSupply())
			c.equipFitting(d.Quest)
			if err := f.save(p.path); err != nil {
				t.Fatal(err)
			}
			loaded, err := g.newField(dir, p.path)
			if err != nil {
				t.Fatal(err)
			}
			paid := loaded.PaidQuests[d.Quest.ID]
			if !loaded.done(d.Quest.ID) || loaded.foe(shelterWing) != nil || loaded.Progress.XP != xp || paid.GearID == "" || loaded.rewardLoadout(loaded.hero(paid.GearHeroID)).worn[d.Slot].ID != paid.GearID {
				t.Fatal("lost helm")
			}
		})
	}
}

func TestCanvasRoof(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	f := p.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.coal.Choir.Shelter
	wagon := f.place(d.Site).point
	f.warpInFormation(wagon)
	f.kilnChoirReply(d.Site, "canvas:save")
	if len(f.shelterBook(nil)) > 0 || f.foe(shelterWing) != nil || f.foe(shelterMate) != nil {
		t.Fatal("early wing")
	}
	f.questItem("done:coal_roof", 1)
	f.questItem(choirRoof, 1)
	f.questItem("accepted:"+shelterQuest, 1)
	f.kilnChoirReply(d.Site, "canvas:use")
	i, e := f.liveFoe(shelterWing)
	if e == nil {
		t.Fatal("missing dive")
	}
	f.advanceFoe(i, d.Prep+.1)
	f.advanceFoe(i, .1)
	if e.Remaining <= 0 || f.frame(false).Enemies[i].CastWarning != d.Warning {
		t.Fatal("missing wagon warning", e.Cast, f.frame(false).Enemies[i].CastWarning)
	}
	for i := range f.Progress.Size {
		f.Members[i] = wagon.add(point{X: 5})
	}
	f.advanceFoe(i, e.Remaining)
	if f.Marks[shelterBurns] != 1 {
		t.Fatal("dodging saved the sheet")
	}
	trialCheckpoint(p, dir)
	f = p.f
	if f.Marks[shelterBurns] != 1 || !f.coalwingImpact(wagon, 3) || f.foe(shelterWing) != nil || f.progress(d.Quest) != 0 {
		t.Fatal("lost fire on reload")
	}
	f.warpInFormation(wagon)
	f.questItem(kitchenRoute, 1)
	f.kilnChoirReply(d.Site, "canvas:save")
	if f.coalwingImpact(wagon, 3) {
		t.Fatal("runner missed the fire")
	}
	e = f.foe(shelterWing)
	f.hit(e, 0, e.HP*2/3, "link")
	if f.foe(shelterMate) == nil {
		t.Fatal("no second wing")
	}
	trialCheckpoint(p, dir)
	f = p.f
	if f.Marks[shelterFlock] != 3 || f.foe(shelterMate) == nil {
		t.Fatal("lost second wing")
	}
	f.Members[f.Leader].X += 13
	f.fight(.1)
	if f.foe(shelterWing) != nil || f.foe(shelterMate) != nil || f.Marks[shelterWatch] != 0 || f.Marks[shelterBurns] != 0 {
		t.Fatal("retreat failed")
	}
	f.warpInFormation(wagon)
	f.kilnChoirReply(d.Site, "canvas:save")
	for _, id := range []string{shelterWing, shelterMate} {
		e = f.foe(id)
		if e == nil || e.HP != e.MaxHP {
			t.Fatal("missing wing on retry", id)
		}
		f.hit(e, 0, e.HP+300, "link")
	}
	f.kilnChoirReply(d.Site, "canvas:save")
	if f.progress(d.Quest) != 1 || f.Marks[shelterWatch] != 0 || f.foe(shelterWing) != nil || len(f.Drops) != 1 {
		t.Fatal("repeatable pay", f.Marks[shelterWatch], len(f.Drops))
	}
}
