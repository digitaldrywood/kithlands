package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContinuousIslands(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the earned solo183 and trio183 directory")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		for _, route := range []string{"bind_weirguard_off_hand", "none", "oreblade", "packet"} {
			packet := route == "packet"
			recipe := route
			if packet {
				recipe = "none"
			}
			t.Run(name+"-"+route, func(t *testing.T) {
				p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
				p.continuous = true
				auditCap(p, "shoal_light")
				f := p.f
				if f.Progress.Size != 1+2*side || f.activeLevel() > 15 || f.done(shoalPass) || !f.done("salt_wages") {
					t.Fatal("expected earned pre-Kite party")
				}
				start, xp := f.Elapsed, f.Progress.XP
				var uid string
				pilotShoalPassage(p, dir, side, nil, "", "", packet, func() {
					if recipe != "none" {
						uid = pilotKiteForge(p, dir, recipe)
					}
				})
				if packet && (f.Marks[shoalPatch] != side+1 || f.Marks[warrantRoute] != side+1) {
					p.fail("lost packet or warrant choice")
				}
				pilotLightship(p, dir, side)
				if f != p.f || p.v.Level != 20 || p.wipes != 0 || !f.done(diveFinal) || !f.done("shoal_tiller") {
					p.fail("incomplete continuous voyage")
				}
				if uid != "" {
					w := p.wear.items[uid]
					if w == nil || w.worn <= 0 {
						t.Fatal("unused tool", uid)
					}
					t.Logf("On the road %s worn %.1fs", recipe, w.worn)
				}
				reserveGear(p, hold)
				t.Logf("Continuous %s %s %.1fs earned=%d combat=%.1fs encounters=%d kills=%d low=%d%% downs=%d wipes=%d rests=%d HP restored=%d", name, route, f.Elapsed-start, f.Progress.XP-xp, float64(p.combat)*fieldPulse.Seconds(), p.encounters, p.kills, p.low, p.downs, p.wipes, p.budget.rests, p.budget.hp)
				p.continuous = false
				trialCheckpoint(p, dir)
			})
		}
	}
}

func pilotKiteForge(p *pilgrimage, dir, recipe string) string {
	c, f := p.campaign, p.f
	start := f.Elapsed
	save := func(tag string) {
		if folder := os.Getenv("KITHLANDS_KITE_PROOF"); folder != "" {
			file := filepath.Join(folder, fmt.Sprintf("%d-%s-%s.json", f.Progress.Size, recipe, tag))
			if _, err := os.Lstat(file); !os.IsNotExist(err) {
				c.t.Fatal("existing proof", file)
			}
			if err := f.save(file); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	if !f.done("shoal_chain") || f.Marks[amberTaken] != 0 {
		c.fail("unexpected salvage")
	}
	p.visit("shoal_kite_cot")
	if !f.hasProfession("Blacksmithing") {
		c.tick("trade:learn:Blacksmithing")
	}
	if !f.hasProfession("Blacksmithing") {
		c.fail("no smith training")
	}
	amber, iron, practice := f.count("amber"), f.count("iron"), f.tradeXP("Blacksmithing")
	c.visit(shoalBooth)
	save("press")
	pierChoice(c, shoalBooth, fmt.Sprintf(":pin:%d", f.shoalIndex(shoalEvidence)))
	if f.Marks[amberTaken] != 1 || f.count("amber") != amber+1 || f.tradeXP("Blacksmithing") < practice+2 {
		c.fail("no salvage")
	}
	if recipe == "bind_weirguard_head" || recipe == "bind_weirguard_cloak" {
		card := c.v.Council
		l := f.secondToll.shoals.Anvil.Lining
		if card == nil || !strings.Contains(card.Clue, "Weirguard Watch helm") || !strings.Contains(card.Clue, "Weirguard Tide cloak") || len(card.Replies) != 2 || !strings.Contains(card.Replies[0].Label, fmt.Sprintf("%dg", l.Price)) {
			c.fail("missing forge comparison")
		}
		save("lining")
		gold, fern := f.Gold, f.count(l.Item)
		if recipe == "bind_weirguard_head" {
			c.turn("reply:" + card.Replies[0].ID)
			gold -= l.Price
			fern++
		} else {
			c.turn("reply:" + card.Replies[1].ID)
		}
		if f.Gold != gold || f.count(l.Item) != fern || f.count("iron") != iron {
			c.fail("incorrect salvage price")
		}
	}
	trialCheckpoint(p, dir)
	c.visit(shoalForge)
	if c.v.Station != "forge" || f.serviceRoutes()["forge"].ID != shoalForge {
		c.fail("missing forge")
	}
	save("forge")
	before := f.rewardLoadout(f.hero("alden"))
	n := len(f.Equipment)
	r := hollowRecipe(c.t, f, recipe)
	if !r.CanMake {
		c.fail(fmt.Sprintf("unavailable %s at rank %d with %d iron", recipe, f.tradeLevel("Blacksmithing"), iron))
	}
	command := "make:" + recipe
	if r.BatchReview != nil {
		command = r.BatchReview.Command
	}
	c.tick(command)
	if len(f.Equipment) != n+1 || f.count("iron") != iron-2 || f.count("amber") != amber+1-r.Needs["amber"] {
		c.fail("craft did not consume materials correctly")
	}
	piece := f.Equipment[n]
	change := f.comparison(piece, &before)
	c.tick("equip:" + piece.ID)
	if !bandImprovement(change) || f.rewardLoadout(f.hero("alden")).worn[piece.Slot].ID != piece.ID {
		c.fail("failed to equip upgrade")
	}
	trialCheckpoint(p, dir)
	save("worn")
	c.t.Logf("Kite %s %.1fs level=%d %s practice=%d→%d", recipe, f.Elapsed-start, piece.Level, rewardComparison(change), practice, f.tradeXP("Blacksmithing"))
	return piece.ID
}

func TestEarnedKiteLining(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires an earned solo183 save")
	}
	dir := trialBandDir(t)
	for _, recipe := range []string{"bind_weirguard_head", "bind_weirguard_cloak"} {
		t.Run(recipe, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, "solo183.json"), dir)
			p.continuous = true
			var uid string
			pilotShoalPassage(p, dir, 0, nil, "", "shoal_salt", false, func() {
				f := p.f
				if f.count("iron") != 2 || f.count("crystal") < 1 || f.count("fern") != 0 {
					p.fail("expected only one pair of ore and no fern")
				}
				uid = pilotKiteForge(p, dir, recipe)
			})
			p.continuous = false
			trialCheckpoint(p, dir)
			f := p.f
			slot, taken := "cloak", 0
			if recipe == "bind_weirguard_head" {
				slot, taken = "head", 1
			}
			if uid == "" || f.rewardLoadout(f.hero("alden")).worn[slot].ID != uid || f.Marks[liningTaken] != taken || f.count("iron") != 0 || f.count("fern") != 0 || f.count("crystal") != taken {
				p.fail("lost fitted item or wrong materials after reload")
			}
		})
	}
}

func TestChainForgeDirections(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.shoals
	q := d.Jobs[2].Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("done:"+q.ID, 1)
	for _, entry := range f.shoalBook(nil) {
		if entry.ID == q.ID {
			if strings.Count(entry.ReadyLine, d.Anvil.Lead) != 1 || !strings.Contains(entry.Coda, d.Anvil.Lead) {
				t.Fatal("Cairn must give the directions once and keep them in the journal")
			}
			return
		}
	}
	t.Fatal("missing chain crossing")
}

func TestKiteForge(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "kite.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	f = c.f
	f.warpInFormation(f.place(shoalBooth).point)
	f.questItem(shoalEvidence, 2)
	f.liftAmber("pin:1")
	if f.Marks[amberTaken] != 0 || f.workshopSite(f.place(shoalForge)).Kind != "toll" {
		t.Fatal("early seal")
	}
	f.questItem("done:shoal_chain", 1)
	f.liftAmber("pin:1")
	if f.Marks[amberTaken] != 0 || f.hasProfession("Blacksmithing") {
		t.Fatal("untrained salvage")
	}
	c.visit("shoal_kite_cot")
	c.tick("trade:learn:Blacksmithing")
	if !f.hasProfession("Blacksmithing") {
		c.fail("cannot learn at the bunk")
	}
	f.liftAmber("pin:1")
	if f.Marks[amberTaken] != 0 {
		t.Fatal("remote salvage")
	}
	item, xp := f.count("amber"), f.tradeXP("Blacksmithing")
	pierChoice(c, shoalBooth, ":pin:0")
	if f.Marks[amberRetry] == 0 || f.Marks[amberTaken] != 0 || f.tradeXP("Blacksmithing") != xp || f.count("amber") != item {
		c.fail("forced out the wrong end")
	}
	trialCheckpoint(p, dir)
	pierChoice(c, shoalBooth, ":pin:1")
	trialCheckpoint(p, dir)
	f = c.f
	if f.Marks[amberTaken] != 1 || f.Marks[amberRetry] != 0 || f.count("amber") != item+1 || f.tradeXP("Blacksmithing") < xp+2 {
		c.fail("amber or practice lost")
	}
	learned := f.tradeXP("Blacksmithing")
	f.liftAmber("pin:1")
	c.tick("reply:toll:" + shoalBooth + ":pin:1")
	if f.Marks[amberTaken] != 1 || f.count("amber") != item+1 || f.tradeXP("Blacksmithing") != learned {
		c.fail("duplicate amber or practice")
	}
	l := f.secondToll.shoals.Anvil.Lining
	action, _ := f.liningChoices()
	if action == "" {
		t.Fatal("missing salvage on old save")
	}
	fern := f.count(l.Item)
	f.Gold = l.Price - 1
	f.liftAmber(action)
	if f.count(l.Item) != fern || f.Gold != l.Price-1 || f.Marks[liningTaken] != 0 {
		t.Fatal("unfunded salvage")
	}
	f.Gold = 2 * l.Price
	f.liftAmber(action + ":stale")
	f.liftAmber(action)
	f.liftAmber(action)
	trialCheckpoint(p, dir)
	f = c.f
	f.liftAmber(action)
	if f.count(l.Item) != fern+1 || f.Gold != l.Price || f.Marks[liningTaken] != 1 || f.tradeXP("Blacksmithing") != learned {
		t.Fatal("duplicate or lost lining")
	}
	c.visit(shoalForge)
	if c.v.Station != "forge" || f.serviceRoutes()["forge"].ID != shoalForge {
		c.fail("old save has no forge")
	}
}
