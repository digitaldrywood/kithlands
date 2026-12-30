package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMintWagonOffer(t *testing.T) {
	p := mintPilot(t, true)
	trialCheckpoint(p, trialBandDir(t))
	f := p.f
	d := &f.secondToll.mint.Order
	f.warpInFormation(f.place(coalTram).point)
	f.Gold = d.Price
	f.setCount(d.Item, 1)
	f.detourHost = coalTram
	wagon := "reply:toll:" + coalTram + ":"
	f.reply(wagon + tramOrder)
	if f.secondToll.mint.Board.page != "" {
		t.Fatal("early order")
	}
	f.questItem("done:salt_wages", 1)
	f.detourHost = coalTram
	original := f.tollCard()
	if original == nil || len(original.Replies) < 2 || !strings.HasSuffix(original.Replies[0].ID, ":out") {
		t.Fatal("lost wagon", original)
	}
	f.reply(wagon + tramOrder)
	quote := f.tollCard()
	if quote == nil || len(quote.Replies) != 3 || quote.Replies[0].Preview == "" {
		t.Fatal("expected two finishes and back", quote)
	}
	ticket := "reply:" + quote.Replies[0].ID
	f.reply(wagon + "wagon-back")
	if card := f.tollCard(); card == nil || card.Clue != original.Clue || !slices.Equal(card.Replies, original.Replies) {
		t.Fatal("lost original conversation", card)
	}
	f.reply(ticket)
	if !f.mintOrderOpen() {
		t.Fatal("accepted stale quote after decline")
	}
	f.reply(wagon + tramOrder)
	f.memories = append(f.memories, questDef{ID: "wagon_ore", Item: d.Item, Goal: 1})
	f.questItem("accepted:wagon_ore", 1)
	f.reply(ticket)
	if f.Gold != d.Price || f.count(d.Item) != 1 || len(f.tollCard().Replies) != 1 {
		t.Fatal("spent reserved iron")
	}
	f.questItem("done:wagon_ore", 1)
	f.Gold--
	f.reply(ticket)
	if f.Gold != d.Price-1 || f.count(d.Item) != 1 {
		t.Fatal("stale price")
	}
	f.Gold++
	f.reply(ticket)
	f.detourHost = coalTram
	f.reply(ticket)
	if f.Gold != 0 || f.count(d.Item) != 0 || f.mintOrderOpen() || len(f.tollCard().Replies) != 1 {
		t.Fatal("expected one order")
	}
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	if card := f.tollCard(); card != nil && card.Quest == d.Name {
		t.Fatal("duplicated at pan")
	}
}

func TestEarnedWagonFounders(t *testing.T) {
	root := os.Getenv("KITHLANDS_WAGON_MATRIX")
	if root == "" {
		t.Skip("requires founder Mint handoffs")
	}
	dir := trialBandDir(t)
	files, err := filepath.Glob(filepath.Join(root, "*-mint.json"))
	if err != nil || len(files) == 0 {
		t.Fatal("no handoffs", err)
	}
	g := trialGame20(t)
	var implicit, bare, poor, reserved, offered int
	for _, path := range files {
		f, err := g.newField(dir, restSaveCopy(t, path))
		if err != nil {
			t.Fatal(path, err)
		}
		h := f.hero(f.Lineup[f.Leader])
		d := &f.secondToll.mint.Order
		gear := f.rewardLoadout(h).worn[d.Slot]
		if gear.ID == "" {
			m := f.member(f.Progress, f.Leader)
			if m.BareHandDamage > 0 {
				bare++
			} else if f.weapon(f.Progress) != "" && m.WeaponPower > 0 {
				implicit++
			} else {
				t.Fatalf("%s no starter weapon", path)
			}
		}
		if f.count(d.Item) <= f.ingredientClaims().needed(d.Item) {
			reserved++
		}
		if f.Gold < d.Price {
			poor++
		}
		if !f.mintOrderOpen() || f.coalPass() < 0 {
			t.Fatalf("%s not eligible", path)
		}
		f.detourHost = coalTram
		f.secondToll.mint.Board.page = tramOrder
		if c := f.pierCard(f.place(coalTram)); c != nil && len(c.Replies) == 3 {
			offered++
		}
	}
	t.Logf("Mint handoffs %d, implicit weapons %d, bare hands %d, insufficient money %d, ore limited %d, two finishes %d", len(files), implicit, bare, poor, reserved, offered)
	if offered == 0 {
		t.Fatal("no offers")
	}
}

func TestEarnedMintWagon(t *testing.T) {
	root := os.Getenv("KITHLANDS_WAGON_MATRIX")
	if root == "" {
		t.Skip("requires founder Mint handoffs")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"alden-cleave", "rook-flame"} {
		for _, buy := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-%t", name, buy), func(t *testing.T) {
				p := soloMintRoad(t, filepath.Join(root, name+"-mint.json"), dir)
				c := p.campaign
				p.continuous = true
				if !c.f.wild.Reach.inside(c.f.anchor()) {
					p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
				}
				c.visit(coalTram)
				f := c.f
				d := &f.secondToll.mint.Order
				gold, ore := f.Gold, f.count(d.Item)
				save := func(tag string) {
					if out := os.Getenv("KITHLANDS_WAGON_PROOF"); out != "" && buy {
						if err := f.writeSave(filepath.Join(out, name+"-"+tag+".json"), os.Link); err != nil {
							t.Fatal(err)
						}
					}
				}
				save("tram")
				replyPier(c, coalTram, ":"+tramOrder)
				before, _, _ := f.bonus(f.Leader)
				if buy {
					replyPier(c, coalTram, ":"+f.mintTicket(d.affixes[0]))
					g := f.Equipment[len(f.Equipment)-1]
					if g.Equipped || f.mintOrderOpen() || f.Gold != gold-d.Price || f.count(d.Item) != ore-1 {
						p.fail("wrong receipt")
					}
					c.turn("equip:" + g.ID)
					if f.rewardLoadout(f.hero(f.Founder)).worn[d.Slot].ID != g.ID {
						p.fail("no explicit fit")
					}
					save("fitted")
				} else {
					replyPier(c, coalTram, ":wagon-back")
					if f.Gold != gold || f.count(d.Item) != ore || !f.mintOrderOpen() {
						p.fail("charged on decline")
					}
				}
				after, _, _ := f.bonus(f.Leader)
				if buy && after <= before || !buy && after != before {
					p.fail("unexpected active power change")
				}
				start, xp, kills, ticks := f.Elapsed, f.Progress.XP, c.kills, c.combat
				c.low = 100
				pilotCoal(p, true, 1, 2)
				if c.kills == kills || c.wipes != 0 {
					p.fail("clock hunt")
				}
				t.Logf("Wagon %s paid=%t hit bonus %d→%d, %.1fs combat, %.1fs route, kills %d, low %d%%, XP +%d, gold Δ%d", name, buy, before, after, float64(c.combat-ticks)*fieldPulse.Seconds(), f.Elapsed-start, c.kills-kills, c.low, f.Progress.XP-xp, f.Gold-gold)
				p.continuous = false
				trialCheckpoint(p, dir)
				if p.f.mintOrderOpen() == buy {
					t.Fatal("lost order on reload")
				}
			})
		}
	}
}
