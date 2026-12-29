package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEarnedHeirloom(t *testing.T) {
	if os.Getenv("KITHLANDS_HEIRLOOM_ISLANDS") == "" && os.Getenv("KITHLANDS_HEIRLOOM_ORCHARD") == "" {
		t.Skip("requires four fresh Mint arrivals")
	}
	dir := trialBandDir(t)
	for _, islands := range []bool{true, false} {
		road, end, source := "orchard", "coal_roof", os.Getenv("KITHLANDS_HEIRLOOM_ORCHARD")
		if islands {
			road, end, source = "islands", "shoal_light", os.Getenv("KITHLANDS_HEIRLOOM_ISLANDS")
		}
		if source == "" {
			continue
		}
		for side, team := range []string{"solo", "trio"} {
			name := team + "-" + road
			t.Run(name, func(t *testing.T) {
				path := restSaveCopy(t, filepath.Join(source, team+"183.json"))
				f, err := trialGame20(t).newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				if f.TrialReserveID != "" || f.activeLevel() != 15 || !f.mintOrderOpen() || f.Progress.Size != 1+2*side {
					t.Fatal("expected fresh Mint departure")
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, budget: &journeyBudget{}, collectNearby: true, provisioned: side == 0 || islands}
				c.measureGearWear()
				p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true, skipBunks: true}
				if team == "trio" {
					p.roadOrders("auto")
					p.fittings = &trialFittings{compare: true, wearers: roadWearers(islands)}
				}
				start, gold := f.Elapsed, f.Gold
				p.visit("market")
				m := p.v.Mount
				if m == nil || m.BuyBlocked != "" || m.Owned {
					t.Fatal("mount unavailable", m)
				}
				purse := f.Gold
				p.turn("mount:buy:" + m.Hero)
				if !p.v.Mount.Owned || f.Gold != purse-m.Cost {
					t.Fatal("mount bill")
				}
				p.rideRoad = true
				p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
				pierChoice(c, mintLift, ":descend")
				d := &f.secondToll.mint
				p.visit(d.Order.Site)
				card := p.v.Council
				if card == nil || len(card.Replies) != 3 {
					t.Fatal("no order", card)
				}
				purse = f.Gold
				p.turn("reply:" + card.Replies[side].ID)
				p.turn("equip:" + mintWeaponID)
				if f.rewardLoadout(f.hero("alden")).worn[d.Order.Slot].ID != mintWeaponID || f.Gold != purse-d.Order.Price {
					t.Fatal("no Mint order")
				}
				worn := map[string]float64{}
				for i := 0; i < f.Progress.Size; i++ {
					if f.Leader != i {
						p.input(fieldCommand{Leader: &i})
					}
					p.visit(d.Jobs[0].Steps[1].Site)
					card = p.v.Council
					id := f.Lineup[i]
					if card == nil || len(card.Replies) != 3 {
						t.Fatalf("%s lv %d shop %+v", id, f.heroLevel(id), card)
					}
					a := f.heirloomQuote(true)
					g := *a.piece
					t.Logf("%s %s %s %s / %s", name, id, card.Question, card.Replies[0].Preview, card.Replies[1].Preview)
					p.saveMintGuide(name + "-" + id)
					if !g.Equipped || os.Getenv("KITHLANDS_HEIRLOOM_CONTROL") == "1" {
						p.turn("reply:" + card.Replies[2].ID)
						continue
					}
					before, coin, n := f.gearBonus(id), f.Gold, f.count(a.cut.Item)
					answer := card.Replies[i%2]
					if !strings.Contains(answer.ID, ":restore:") {
						t.Fatal("no offer")
					}
					p.turn("reply:" + answer.ID)
					after := f.gearBonus(id)
					if a.piece.Level != 15 || !a.piece.Equipped || f.Gold != coin-a.price || f.count(a.cut.Item) != n-1 || after == before {
						t.Fatalf("restoration %s %s %+v -> %+v", id, f.Progress.Message, before, after)
					}
					worn[g.ID] = p.wear.items[g.ID].worn
					t.Logf("%s %s %dg %+v -> %+v", name, id, a.price, before, after)
				}
				if f.Leader != 0 {
					leader := 0
					p.input(fieldCommand{Leader: &leader})
				}
				if len(worn) == 0 && os.Getenv("KITHLANDS_HEIRLOOM_CONTROL") != "1" {
					t.Fatal("nothing restored")
				}
				p.saveMintGuide(name + "-restored")
				departure := f.Gold
				pierChoice(c, mintReturn, ":ascend")
				if islands {
					pilotShoals(p, dir, side)
					pilotLightship(p, dir, side)
				} else {
					orchardPassage(p, dir, side, bandReserve{}, true)
				}
				if p.f != f || p.v.Level != 20 || !f.done(end) || p.wipes != 0 || p.v.Combat {
					p.fail("incomplete journey")
				}
				for uid, at := range worn {
					life := p.wear.items[uid].worn - at
					if life <= 0 {
						t.Fatal("unused heirloom", uid)
					}
					t.Logf("%s %s worn %.1fs", name, uid, life)
				}
				t.Logf("%s total %.1fs combat %.1fs low %d%% downs %d gold %d to %d to %d %s", name, f.Elapsed-start, float64(c.combat)/10, c.low, c.downs, gold, departure, f.Gold, p.wear.spendDetail())
				p.saveMintGuide(name + "-home")
			})
		}
	}
}

func TestEarnedCustomsBalance(t *testing.T) {
	src := os.Getenv("KITHLANDS_HEIRLOOM_FREIGHT")
	if src == "" {
		t.Skip("requires a level 10 freight crew at Saffron Quay")
	}
	path := restSaveCopy(t, src)
	c := ferryCheckpoint(t, path)
	p := &pilgrimage{campaign: c, path: path, continuous: true}
	f := p.f
	d := &f.secondToll.freight
	if !f.done(passBill) || f.Progress.Size != 3 || f.activeLevel() != d.Restoration.Quay.Level {
		t.Fatal("expected a freight crew")
	}
	for i, id := range f.Lineup[:f.Progress.Size] {
		if f.Leader != i {
			p.input(fieldCommand{Leader: &i})
		}
		p.visit(d.Jobs[2].Steps[0].Site)
		card := p.v.Council
		if card == nil || len(card.Replies) != 3 {
			t.Fatalf("%s offer %+v", id, card)
		}
		p.saveMintGuide("quay-" + id)
		a := f.heirloomQuote(false)
		old, gold, n := *a.piece, f.Gold, f.count(a.cut.Item)
		choice := card.Replies[i%2]
		p.turn("reply:" + choice.ID)
		kit := f.rewardLoadout(f.hero(id))
		if got := kit.worn[old.Slot]; got.ID != old.ID || got.Level != a.cut.Level || f.Gold != gold-a.price || f.count(a.cut.Item) != n-1 {
			t.Fatalf("%s changed item or wrong charge", id)
		}
		t.Logf("%s %s %dg to %dg", id, choice.Preview, gold, f.Gold)
	}
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g := ferryCheckpoint(t, path).f
	for _, id := range g.Lineup[:g.Progress.Size] {
		saved := false
		for _, item := range g.rewardLoadout(g.hero(id)).worn {
			if item.Heirloom == id && item.Level == d.Restoration.Quay.Level {
				saved = true
			}
		}
		if !saved {
			t.Fatal("lost on reload", id)
		}
	}
}
