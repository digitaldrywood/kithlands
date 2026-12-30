package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuildRing(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.warp(f.place(mintReturn).point)
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.questItem("done:"+diveFinal, 1)
	f.questItem("done:salt_wages", 1)
	d := &f.secondToll.mint.Order
	f.Gold = 3 * d.Price
	f.setCount(d.Item, 2)
	n := len(f.Equipment)
	a := d.affixes[0]
	ticket := f.ringTicket(a)
	f.mintReply(mintReturn, ticket)
	f.mintReply(mintReturn, "compare:guild")
	f.questItem(mintOrdered, 1)
	f.mintReply(mintReturn, ticket)
	delete(f.Marks, mintOrdered)
	f.memories = append(f.memories, questDef{ID: "promised", Item: d.Item, Goal: 2})
	f.questItem("accepted:promised", 1)
	f.mintReply(mintReturn, ticket)
	if len(f.Equipment) != n || f.Gold != 3*d.Price || f.count(d.Item) != 2 {
		t.Fatal("invalid order charged")
	}
	delete(f.Marks, "accepted:promised")
	f.mintReply(mintReturn, ticket)
	f.mintReply(mintReturn, f.ringTicket(a))
	f.placeMintOrder(f.mintTicket(a), "")
	if len(f.Equipment) != n+1 || f.mintOrderOpen() || f.Gold != 2*d.Price || f.count(d.Item) != 1 {
		t.Fatal("invalid billet", f.Gold, f.Progress.Message)
	}
	f.commerce("equip:" + rescueRingID)
	g := &f.Equipment[n]
	if !g.Equipped || !g.Locked || g.OwnerID != f.Lineup[0] {
		t.Fatal("ring ownership", g)
	}
	before := g.powerRating() + g.armorRating()
	g.Gem = "amber"
	f.Marks[craneAttack] = 1
	f.Marks[craneOutcome] = 1
	f.finishCraneGuard(1)
	if g.Rarity != "rare" || f.Marks[rescueSeal] != 0 {
		t.Fatal("single hand earned seal")
	}
	f.Marks[craneAttack] = 3
	f.Marks[craneOutcome] = 3
	f.abandonCrane()
	if g.Rarity != "rare" || f.Marks[rescueSeal] != 0 {
		t.Fatal("retreat earned seal")
	}
	f.Marks[craneAttack] = 3
	f.Marks[craneOutcome] = 3
	f.finishCraneGuard(1)
	if g.Rarity != "rare" {
		t.Fatal("first guard earned seal")
	}
	f.finishCraneGuard(2)
	f.stampGuildRing(grateParcel)
	if g.Rarity != "epic" || f.Marks[rescueSeal] != craneParcel || g.Upgrade != 1 || g.Gem != "amber" || !g.Equipped || g.powerRating()+g.armorRating() != before+2 {
		t.Fatal("wrong seal", g)
	}
	f.questItem("done:shoal_hold", 1)
	if !strings.Contains(f.craneHome(), f.secondToll.mint.Board.Guild.Coast) {
		t.Fatal("lost quay story")
	}
}

func TestGuildRingStorage(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("inn").point)
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.questItem(rescueBillet, 1)
	g := f.guildRing(f.secondToll.mint.Order.affixes[0])
	g.Locked = true
	f.storeGear(g)
	f.commerce("vault:deposit:" + g.ID + ":company")
	if len(f.Vault) != 1 || len(f.Equipment) != 0 {
		t.Fatal("failed to deposit", f.Progress.Message)
	}
	f.stampGuildRing(grateParcel)
	path := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Foes = nil
	loaded.warp(loaded.place("inn").point)
	loaded.commerce("vault:withdraw:" + g.ID)
	loaded.stampGuildRing(craneParcel)
	if len(loaded.Equipment) != 1 || len(loaded.Vault) != 0 || loaded.Equipment[0].Rarity != "epic" || !loaded.Equipment[0].Locked || loaded.Equipment[0].Upgrade != 1 || loaded.Marks[rescueSeal] != grateParcel {
		t.Fatal("lost seal on storage", loaded.Progress.Message)
	}
	if other := fresh(t); len(other.Equipment)+len(other.Vault) != 0 || other.Marks[rescueSeal] != 0 {
		t.Fatal("crossed company saves")
	}
}

func TestGuildRingCareers(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.ClassChoices = map[string]string{}
	count := 0
	for _, h := range f.heroes {
		for _, path := range h.Paths {
			f.Lineup[0], f.ClassChoices[h.ID], f.Masteries[h.ID] = h.ID, path, f.Masteries["alden"]
			for _, a := range f.secondToll.mint.Order.affixes {
				g := f.guildRing(a)
				if g.TemplateID == "" || g.Slot != "ring_1" || f.requirement(g) != "" || f.wearer(g) != h.ID {
					t.Fatal("wrong ring", h.ID, path, g)
				}
				f.Equipment = []fieldItem{g}
				f.commerce("equip:" + g.ID)
				if f.rewardLoadout(f.hero(h.ID)).worn[g.Slot].ID != g.ID {
					t.Fatal("cannot wear", h.ID, path, g)
				}
				f.Equipment = nil
			}
			count++
		}
	}
	if count < 38 {
		t.Fatal("missing careers", count)
	}
}

func pilotGuildRing(p *pilgrimage, road, mode, dir string, home bool) {
	f := p.f
	d := &f.secondToll.mint.Order
	route := grateParcel
	if road == "islands" {
		route = craneParcel
	}
	save := func(label string) string {
		path := filepath.Join(os.Getenv("KITHLANDS_MATCHED_GUILD"), road+"-"+mode+"-"+label+".json")
		if err := f.writeSave(path, os.Link); err != nil {
			p.t.Fatal(err)
		}
		return path
	}
	if !home {
		if route == craneParcel {
			p.t.Setenv("KITHLANDS_CRANE", "feed")
		} else {
			p.t.Setenv("KITHLANDS_GRATE", "wedge")
		}
		if !f.wild.Reach.inside(f.anchor()) {
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
		}
		pierChoice(p.campaign, mintLift, ":descend")
		p.visit(mintReturn)
		save("offer")
		replyPier(p.campaign, mintReturn, ":compare")
		replyPier(p.campaign, mintReturn, ":compare:guild")
		gold, iron := f.Gold, f.count(d.Item)
		replyPier(p.campaign, mintReturn, ":"+f.ringTicket(d.affixes[1]))
		p.turn("equip:" + rescueRingID)
		if f.Gold != gold-d.Price || f.count(d.Item) != iron-1 || f.mintOrderOpen() || f.Marks[rescueBillet] != 1 {
			p.fail("ring purchase")
		}
		pierChoice(p.campaign, mintReturn, ":ascend")
		return
	}
	loaded, err := trialGame20(p.t).newField(dir, save("home"))
	if err != nil {
		p.t.Fatal(err)
	}
	for _, g := range loaded.Equipment {
		if g.ID == rescueRingID && g.Rarity == "epic" && g.Upgrade == 1 && g.Equipped && loaded.Marks[rescueSeal] == route && !loaded.mintOrderOpen() {
			p.t.Logf("%s %s returned wearing %s · %s +%d %dg", road, mode, g.Name, g.Rarity, g.Upgrade, loaded.Gold)
			return
		}
	}
	p.fail("missing equipped rescue ring after return")
}
