package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLunchBelt(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[6]
	f.rest(&f.Progress)
	pulse(f, fieldCommand{Action: "trade:learn:Leatherworking"})
	if _, ok := f.slingQuest(); ok {
		t.Fatal("offered before boots")
	}
	q, _ := f.leatherQuest()
	f.questItem("done:"+q.ID, 1)
	s := &f.leatherLesson.Sling
	q, ok := f.slingQuest()
	if !ok {
		t.Fatal("missing lunch run")
	}
	f.warp(f.place(q.NPC).point)
	f.questAction("quest:accept:" + q.ID)
	f.warp(f.place(s.Post).point)
	if f.slingCard() != nil {
		t.Fatal("offered without hide")
	}
	f.give("riverhide", 1)
	f.give("water", 1)
	f.visitWorkshop(f.place(s.Post))
	card := f.conversation()
	if card == nil || len(card.Replies) != 1 || card.Question == "" {
		t.Fatal("missing supply guidance", card)
	}
	f.reply("reply:" + q.Event + ":ration")
	if f.count("riverhide") == 0 {
		t.Fatal("missing food consumed hide")
	}
	f.reply("reply:" + card.Replies[0].ID)
	if f.count("riverhide") > 0 || f.count("water") > 0 || f.progress(q) != 1 {
		t.Fatal("repair failed")
	}
	f.slingFind(s.Routes[0].Source)
	if f.progress(q) != 1 {
		t.Fatal("wrong crew")
	}
	f.slingFind(s.Routes[1].Source)
	f.slingFind(s.Routes[1].Source)
	if f.progress(q) != 2 {
		t.Fatal("second delivery")
	}
	f.warp(f.place(s.Miller).point)
	f.visitWorkshop(f.place(s.Miller))
	card = f.conversation()
	if card == nil {
		t.Fatal("missing miller")
	}
	f.reply("reply:" + card.Replies[1-s.Correct].ID)
	if f.progress(q) != 2 || f.conversation().Question != s.Retry {
		t.Fatal("wrong repair advanced")
	}
	f.reply("reply:" + card.Replies[s.Correct].ID)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("return")
	}
	f.warp(f.place("bench").point)
	f.practice("Leatherworking", 5)
	f.give("riverhide", 2)
	f.give("reed", 1)
	f.commerce("make:" + s.Recipe)
	i := slices.IndexFunc(f.Equipment, func(g fieldItem) bool { return g.Source == s.Quest.ID })
	if i < 0 {
		t.Fatal("missing belt", f.Progress.Message)
	}
	f.give("water", 4)
	f.give("ration", 2)
	f.Mana[0] = 0
	f.startSupply("water")
	if f.supply.Duration != 10 {
		t.Fatal("spare belt active")
	}
	f.stopSupply()
	f.commerce("equip:" + f.Equipment[i].ID)
	f.startSupply("water")
	if f.supply.Duration != 7 {
		t.Fatal("wrong drink duration", f.Progress.Message)
	}
	f.advanceSupply(2.4)
	f = reloadOrders(t, f)
	if f.supply.Duration != 7 || f.supply.ticks != 2 {
		t.Fatal("replayed drink", f.supply)
	}
	f.advanceSupply(5)
	if f.Mana[0] != 70 || f.supply.Cast != "" {
		t.Fatal("water total", f.Mana[0])
	}
	f.Progress.HP[0] = 1
	f.startSupply("ration")
	if f.supply.Duration != 7 {
		t.Fatal("wrong meal duration")
	}
	f.advanceSupply(7)
	if f.Progress.HP[0] != 1+(f.member(f.Progress, 0).MaxHP*60+50)/100 {
		t.Fatal("ration total")
	}
	f.startSupply("ration")
	pulse(f, fieldCommand{DX: 1})
	if f.supply.Cast != "" {
		t.Fatal("ignored movement")
	}
}

func TestEarnedLunchBelt(t *testing.T) {
	root := os.Getenv("KITHLANDS_BELT_REPLAY")
	if root == "" {
		t.Skip("requires solo and trio Sootscar saves")
	}
	for i, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, name+".json"), name)
			p.route("clinker_back", "camp")
			pilotLeather(p.campaign)
			start, gold := p.f.Elapsed, p.f.Gold
			s := &p.f.leatherLesson.Sling
			q, ok := p.f.slingQuest()
			if !ok {
				p.fail("no supply run")
			}
			p.acceptQuest(q.ID)
			r := s.Routes[i]
			for _, id := range []string{"water", "ration", "sage", "trout"} {
				p.supply(id, 1)
			}
			p.route("bench", "make:guild_riverhide", s.Post)
			if p.v.Council == nil || len(p.v.Council.Replies) != 2 {
				p.fail("no shipment")
			}
			save("shipment")
			action := "reply:" + p.v.Council.Replies[i].ID
			p.turn(action)
			p.turn(action)
			if p.f.progress(q) != 1 {
				p.fail("no dispatch")
			}
			guide := func(site string) {
				t.Helper()
				for _, row := range p.v.Quests {
					if row.ID == q.ID {
						if row.Action != "use:"+site {
							t.Fatal("expected", site, "got", row.Action, row.Objective)
						}
						return
					}
				}
				t.Fatal("lost quest")
			}
			guide("roads")
			p.visit("roads")
			if i == 1 {
				guide("brine_down")
				p.visit("brine_down")
			}
			guide(r.Source)
			p.checkpoint("Supply road")
			p.visit(r.Source)
			if p.f.progress(q) != 2 {
				p.fail("missing load")
			}
			exit := []string{"brine_back", "rowan_back"}[i]
			guide(exit)
			p.visit(exit)
			guide(s.Miller)
			p.visit(s.Miller)
			if p.v.Council == nil {
				p.fail("no buckle")
			}
			save("buckle")
			p.turn("reply:" + p.v.Council.Replies[s.Correct].ID)
			p.visit(q.NPC)
			p.claim(q.ID)
			p.checkpoint("Lunch run")
			p.supply("sage", 2)
			p.supply("trout", 2)
			p.visit("marsh")
			p.route("bench", "make:guild_riverhide", "make:guild_riverhide")
			save("pattern")
			p.turn("make:" + s.Recipe)
			k := slices.IndexFunc(p.f.Equipment, func(g fieldItem) bool { return g.Source == s.Quest.ID })
			if k < 0 {
				t.Fatal(p.f.Goods, p.f.tradeXP("Leatherworking"), p.f.Progress.Message)
			}
			p.turn("equip:" + p.f.Equipment[k].ID)
			p.checkpoint("Lunch belt")
			save("worn")
			if !p.f.wearingSling() || p.wipes != 0 || !slices.Contains([]string{"rare", "epic"}, p.f.Equipment[k].Rarity) {
				p.fail("unusable belt")
			}
			for _, m := range p.v.Inventory {
				if (m.ID == "ration" || m.ID == "water") && !strings.Contains(m.Description, "7 seconds") {
					t.Fatal("wrong duration", m)
				}
			}
			t.Logf("Lunch belt %s %.1fs net %+dg, Leatherworking %d, %d fights, %d%% min", name, p.f.Elapsed-start, p.f.Gold-gold, p.f.tradeXP("Leatherworking"), p.encounters, p.low)
			if i == 0 {
				p.supply("ration", 1)
				p.route("roads", "brine_down", "rowan_down", "clinker_hint")
				p.checkpoint("After the crossing")
				if p.v.Combat || p.f.Progress.HP[0] >= p.f.member(p.f.Progress, 0).MaxHP {
					p.fail("expected a wounded solo traveler")
				}
				save("wounded")
				for _, worn := range []bool{false, true} {
					run, _ := earnedDrillFrom(t, fieldShared, p.path, "after")
					if !worn {
						run.tick("equip:" + run.f.Equipment[k].ID)
					} else {
						run.tick("")
					}
					start, hp, stock := run.f.Elapsed, run.f.Progress.HP[0], run.f.count("ration")
					run.tick("consume:ration")
					span := run.f.supply.Duration
					for n := 0; n < 105 && run.f.supply.Cast != ""; n++ {
						run.tick("")
					}
					if span != 10 && !worn || span != 7 && worn || run.f.Progress.HP[0] <= hp || run.f.count("ration") != stock-1 {
						run.fail("no field meal")
					}
					t.Logf("Worn=%t recovered %d to %d HP in %.1fs", worn, hp, run.f.Progress.HP[0], run.f.Elapsed-start)
				}
			}
		})
	}
}
