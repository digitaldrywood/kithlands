package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestKiteClamps(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "booth.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	f = c.f
	f.warpInFormation(f.place(shoalBooth).point)
	f.questItem("done:shoal_chain", 1)
	f.questItem(amberTaken, 1)
	f.setCount("iron", 0)
	f.setCount("amber", 1)
	if f.clampOffer() != "" {
		t.Fatal("untrained offer")
	}
	c.visit("shoal_kite_cot")
	c.tick("trade:learn:Blacksmithing")
	ticket := f.clampOffer()
	if ticket == "" {
		t.Fatal("missing offer")
	}
	f.liftAmber(ticket)
	f.warpInFormation(f.place(shoalBooth).point)
	for _, m := range []int{settleClaim, settleClaim + 1} {
		f.Marks[disputeStage] = m
		f.liftAmber(ticket)
		if f.clampOffer() != "" {
			t.Fatal("competed with Imrie")
		}
	}
	delete(f.Marks, disputeStage)
	f.memories = append(f.memories, questDef{ID: "amber_order", Name: "Amber order", Item: "amber", Goal: 1})
	f.Marks["accepted:amber_order"] = 1
	f.liftAmber(ticket)
	if f.count("amber") != 1 || f.clampOffer() != "" {
		t.Fatal("spent promised amber")
	}
	delete(f.Marks, "accepted:amber_order")
	f.memories = f.memories[:len(f.memories)-1]
	f.setCount("amber", 2)
	f.liftAmber(ticket)
	if f.count("amber") != 2 || f.Marks[clampsTaken] != 0 {
		t.Fatal("accepted stale amber stock")
	}
	f.setCount("amber", 1)
	f.setCount("iron", 1)
	f.liftAmber(ticket)
	if f.count("amber") != 1 || f.count("iron") != 1 || f.Marks[clampsTaken] != 0 {
		t.Fatal("remote, diverted or stale exchange")
	}
	f.setCount("iron", 2)
	if f.clampOffer() != "" {
		t.Fatal("no shortage")
	}
	f.setCount("iron", 0)
	f.liftAmber(ticket)
	f.setCount("amber", 1)
	f.setCount("iron", 0)
	trialCheckpoint(p, dir)
	f = c.f
	f.liftAmber(ticket)
	if f.Marks[clampsTaken] != 1 || f.count("amber") != 1 || f.count("iron") != 0 || f.clampOffer() != "" {
		t.Fatal("replayed trade")
	}
}

func pilotKiteClamps(c *campaign) {
	c.t.Helper()
	f := c.f
	d := f.secondToll.shoals.Anvil
	amber, iron, gold := f.count(d.Material), f.count(d.Lining.Ore), f.Gold
	offer := f.clampOffer()
	card := c.v.Council
	if offer == "" || card == nil || card.Clue != d.Clamps.Terms || len(card.Replies) < 2 || card.Replies[0].Label != d.Clamps.Offer {
		c.fail("missing amber barter")
	}
	replyPier(c, shoalBooth, ":"+offer)
	if f.count(d.Material) != amber-1 || f.count(d.Lining.Ore) != iron+2 || f.Marks[clampsTaken] != 1 || f.Gold != gold || f.clampOffer() != "" {
		c.fail("invalid press trade")
	}
}

func TestEarnedKiteClamps(t *testing.T) {
	root := os.Getenv("KITHLANDS_KITE_CLAMPS")
	if root == "" {
		t.Skip("set KITHLANDS_KITE_CLAMPS to pre-barter booth saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p := trialMintRoad(t, filepath.Join(root, name+"-kite-post.json"), dir, 1+side*2)
			f := p.f
			amber, iron := f.count("amber"), f.count("iron")
			pierChoice(p.campaign, shoalBooth, ":leave")
			if f.count("amber") != amber || f.count("iron") != iron || f.Marks[clampsTaken] != 0 {
				p.fail("charged on decline")
			}
			p.visit(shoalBooth)
			pilotKiteClamps(p.campaign)
			trialCheckpoint(p, dir)
			if p.f.count("iron") != iron+2 || p.f.count("amber") != amber-1 || p.f.Marks[clampsTaken] != 1 {
				t.Fatal("lost trade on reload")
			}
		})
	}
}

func TestKiteSmithVoyage(t *testing.T) {
	root := os.Getenv("KITHLANDS_SMITH_MINT")
	if root == "" {
		t.Skip("set KITHLANDS_SMITH_MINT to earned Mint solo183 and trio183 saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p := trialMintRoad(t, filepath.Join(root, name+"183.json"), dir, 1+2*side)
			p.continuous = true
			if side == 1 {
				p.fittings = roadFittings(true)
			}
			c, f := p.campaign, p.f
			save := func(tag string) {
				if out := os.Getenv("KITHLANDS_KITE_KIT_PROOF"); out != "" {
					if err := f.writeSave(filepath.Join(out, name+"-"+tag+".json"), os.Link); err != nil {
						t.Fatal(err)
					}
				}
			}
			var uid string
			pilotShoalPassage(p, dir, side, nil, "", "", false, func() {
				c.visit("shoal_kite_cot")
				c.tick("trade:learn:Blacksmithing")
				pierChoice(c, shoalBooth, fmt.Sprintf(":pin:%d", f.shoalIndex(shoalEvidence)))
				save("offer")
				pilotKiteClamps(c)
				c.visit(shoalForge)
				const recipe = "bind_weirguard_legs"
				r := hollowRecipe(t, f, recipe)
				if !r.CanMake {
					c.fail("unavailable leg guards")
				}
				command := "make:" + recipe
				if r.BatchReview != nil {
					command = r.BatchReview.Command
				}
				before := f.rewardLoadout(f.hero("alden"))
				n := len(f.Equipment)
				c.tick(command)
				if len(f.Equipment) != n+1 {
					c.fail("did not craft")
				}
				piece := f.Equipment[n]
				change := f.comparison(piece, &before)
				uid = piece.ID
				c.tick("equip:" + uid)
				if !bandImprovement(change) || f.rewardLoadout(f.hero("alden")).worn[piece.Slot].ID != uid {
					c.fail("failed to equip " + rewardComparison(change))
				}
				save("worn")
				t.Logf("Crafted %s L%d %s", piece.Name, piece.Level, rewardComparison(change))
			})
			pilotLightship(p, dir, side)
			w := p.wear.items[uid]
			if w == nil || w.worn <= 0 || p.f != f || p.v.Level != 20 || p.wipes != 0 || !f.done("shoal_tiller") {
				p.fail("incomplete voyage")
			}
			t.Logf("Leg guards worn %.1fs, low HP %d%%, downs %d", w.worn, p.low, p.downs)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.rewardLoadout(p.f.hero("alden")).worn["legs"].ID != uid {
				t.Fatal("leg guards no longer worn")
			}
		})
	}
}
