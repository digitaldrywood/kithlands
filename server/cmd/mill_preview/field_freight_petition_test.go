package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedFreightPetition(t *testing.T) {
	root := os.Getenv("KITHLANDS_PETITION_REPLAY")
	if root == "" {
		t.Skip("earned balance saves for solo and trio")
	}
	for _, size := range []int{1, 3} {
		for first := range 2 {
			t.Run(fmt.Sprintf("group%d-claim%d", size, first), func(t *testing.T) {
				source := filepath.Join(root, fmt.Sprintf("%d-%s", size, []string{"sign", "protect"}[first]), "balance.json")
				p, _ := earnedDrillFrom(t, "../../../shared", source, "petition")
				c, f := p.campaign, p.f
				c.provisioned = true
				if f.Progress.Size != size || !f.done(passCart) || f.done(passBill) || f.Marks["accepted:"+passBill] == 0 || f.done(saltNames) {
					t.Fatal("expected a fresh arrival at the freight balance")
				}
				save := func(stage string) {
					if out := os.Getenv("KITHLANDS_PETITION_PROOF"); out != "" {
						if err := f.writeSave(filepath.Join(out, filepath.Base(t.Name())+"-"+stage+".json"), os.Link); err != nil {
							t.Fatal(err)
						}
					}
				}
				start := f.Elapsed
				d := f.secondToll.freight
				j := d.Jobs[2]
				sample := d.Stock[1-first].Goods[1].ID
				initial := f.count(sample)
				beforeSecond := 0
				desk := j.Steps[1].Site
				pierChoice(c, j.Steps[0].Site, fmt.Sprintf(":%d", first))
				for n, idx := range []int{first, 1 - first} {
					item := d.Stock[idx]
					cargo := item.Cargo
					c.visit(cargo.Site)
					if f.foe(item.Enemy) != nil {
						replyPier(c, cargo.Site, ":wait")
						c.turn("engage:" + item.Enemy)
						for k := 0; k < 220 && f.foe(item.Enemy) != nil && c.wipes == 0; k++ {
							c.fight()
						}
					}
					if f.Marks["cleared:"+item.Enemy] == 0 {
						c.fail("uncleared freight")
					}
					pierChoice(c, cargo.Site, fmt.Sprintf(":%d", cargo.Correct))
					c.visit(desk)
					if n == 0 {
						beforeSecond = f.Progress.XP
					}
					save([]string{"offer", "both"}[n])
					replyPier(c, desk, []string{":carry:", ":confirm:"}[n]+cargo.Site)
				}
				if f.Marks[passCounter] != first+1 || f.Marks[petitionStage] != petitionAboard || f.progress(j.Quest) != j.Quest.Goal {
					c.fail("missing signature")
				}
				if f.Marks[passWitness] != first+1 || f.count(sample) != initial+first || f.witnessCredit() != (1-first)*d.Witness.Credit || f.Progress.XP != beforeSecond {
					c.fail("lost Edro outcome or extra XP")
				}
				c.visit(j.Quest.NPC)
				c.claim(passBill)
				c.visit("salt_out")
				c.acceptQuest(saltNames)
				names := f.secondToll.salt.Jobs[0]
				staff := names.Steps[0].Site
				pierChoice(c, staff, ":0:0")
				pierChoice(c, names.Steps[1].Site, fmt.Sprintf(":1:%d", f.saltDepth()))
				if f.progress(names.Quest) != 1 || f.saltStep(names, 1).Site != staff {
					c.fail("no petition lead")
				}
				c.visit(staff)
				save("defend")
				xp, gold, at := f.Progress.XP, f.Gold, f.Elapsed
				plan := ":guard"
				if size == 1 {
					plan = ":split"
				}
				replyPier(c, staff, plan)
				save("fight")
				if f.Marks[petitionWatch] == 0 {
					c.fail("no defense")
				}
				for k := 0; k < 850 && f.Marks[petitionWatch] != 0 && c.wipes == 0; k++ {
					c.fight()
				}
				t.Logf("Petition %s %.1fs fight %.1fs low %d%% downs %d", plan, f.Elapsed-start, f.Elapsed-at, c.low, c.downs)
				if f.Marks[petitionStage] != petitionEscorted || c.wipes != 0 || f.Progress.XP != xp || f.Gold != gold || f.progress(names.Quest) != 2 {
					c.fail("missing petition or duplicate reward")
				}
				c.visit(names.Quest.NPC)
				c.claim(saltNames)
				c.visit(staff)
				save("stall")
				shop := d.Stock[1-first]
				goods := shop.Goods[0]
				selection := 0
				if size == 1 {
					goods = f.petitionFamily().Alternative
					selection = 1
				}
				before, gold := f.count(goods.ID), f.Gold
				if c.v.Council == nil || len(c.v.Council.Replies) != 2+size/3 {
					c.fail("wrong stock")
				}
				ticket := "reply:" + c.v.Council.Replies[selection].ID
				c.turn(ticket)
				c.turn(ticket)
				if f.count(goods.ID) != before+1 || f.Gold != gold-goods.Price || f.freightShop().Name != d.Stock[first].Name {
					c.fail("wrong receipt")
				}
				if lots := f.petitionGoods(); len(lots) != size/3 {
					c.fail("sold both forms of a lot")
				}
				c.acceptQuest(saltWrit)
				if f.Marks["accepted:"+saltWrit] == 0 {
					c.fail("blocked next job")
				}
			})
		}
	}
}

func TestFreightPetition(t *testing.T) {
	for _, mode := range []string{"cancel", "withdraw", "retreat", "split", "clear"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.freight
			j := d.Jobs[2]
			balance, desk := j.Steps[0].Site, j.Steps[1].Site
			f.questItem("done:"+passCart, 1)
			f.questItem("accepted:"+passBill, 1)
			f.questItem(j.Quest.Event, 1)
			f.Marks[passCargo] = 1
			f.Marks["proved:"+d.Stock[0].Cargo.Site] = 1
			f.warpInFormation(f.place(desk).point)
			f.freightReply(desk, "carry:"+d.Stock[0].Cargo.Site)
			f.freightReply(desk, "confirm:"+d.Stock[1].Cargo.Site)
			if f.Marks[passCounter] != 0 || f.Marks[petitionSeal] != 1 || f.Marks[passCargo] != 2 {
				t.Fatal("signed early")
			}
			if mode == "cancel" {
				f.warpInFormation(f.place(balance).point)
				f.freightReply(balance, "cancel")
				if f.Marks[petitionSeal] != 0 || f.Marks[passCargo] != 1 || f.freightStep(j, 1).Site != desk {
					t.Fatal("could not withdraw")
				}
				return
			}
			f.Marks["proved:"+d.Stock[1].Cargo.Site] = 1
			f.freightReply(desk, "confirm:"+d.Stock[1].Cargo.Site)
			f.questItem("done:"+passBill, 1)
			names := f.secondToll.salt.Jobs[0]
			f.questItem("accepted:"+saltNames, 1)
			f.questItem(names.Quest.Event, 1)
			staff, slab := names.Steps[0].Site, names.Steps[1].Site
			f.warpInFormation(f.place(slab).point)
			f.saltReply(slab, fmt.Sprintf("1:%d", f.saltDepth()))
			f.saltReply(staff, "guard")
			if f.Marks[petitionWatch] != 0 || f.Marks[petitionStage] != petitionWaiting {
				t.Fatal("remote start")
			}
			f.warpInFormation(f.place(staff).point)
			win := false
			switch mode {
			case "withdraw":
				f.saltReply(staff, "retire")
			case "retreat":
				f.saltReply(staff, "guard")
				f.warpInFormation(f.place("salt_clerk").point)
				for range 5 {
					pulse(f, fieldCommand{})
				}
			case "split", "clear":
				win = true
				if mode == "split" {
					f.saltReply(staff, "split")
					if f.Marks[petitionWatch] != 1 || f.foe(petitionSling) != nil {
						t.Fatal("collector not delayed")
					}
					f.Cooldowns[petitionLate] = 0
					f.checkPetitionWatch()
				} else {
					f.saltReply(staff, "guard")
				}
				if f.Marks[petitionWatch] != 3 {
					t.Fatal("missing guards")
				}
				f.closePetition(true)
			}
			f.saltReply(staff, "guard")
			if f.progress(names.Quest) != 2 || f.Marks[petitionWatch] != 0 || win != (f.Marks[petitionStage] == petitionEscorted) {
				t.Fatal("blocked, replayed or false victory", f.Marks[petitionStage], f.Marks[petitionWatch], f.progress(names.Quest))
			}
			path := filepath.Join(t.TempDir(), "petition.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			p, _ := earnedDrillFrom(t, "../../../shared", path, mode)
			if p.f.Marks[petitionStage] != f.Marks[petitionStage] || len(p.f.petitionGoods()) != len(f.petitionGoods()) {
				t.Fatal("lost state on reload")
			}
		})
	}
}
