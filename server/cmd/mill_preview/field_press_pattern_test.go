package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedPressPatterns(t *testing.T) {
	root := os.Getenv("KITHLANDS_PRESS_PATTERNS")
	if root == "" {
		t.Skip("requires claim.json at Imrie’s hearing and plain.json before claiming undisputed Back pay")
	}
	dir := trialBandDir(t)
	for k, name := range []string{"roll", "number", "plain"} {
		t.Run(name, func(t *testing.T) {
			input := "claim.json"
			if k == 2 {
				input = "plain.json"
			}
			p := soloMintRoad(t, filepath.Join(root, input), dir)
			c := p.campaign
			p.continuous = true
			save := func(what string) {
				if dst := os.Getenv("KITHLANDS_DRILL_SAVES"); dst != "" {
					path := filepath.Join(dst, name+"-"+what+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			d := c.f.secondToll.mint
			j := d.Jobs[4]
			patterns := c.f.secondToll.shoals.Anvil.Patterns
			start := c.f.Elapsed
			if k != 2 {
				if c.f.Marks[disputeStage] != hearClaim || c.f.progress(j.Quest) != 1 {
					c.fail("not at the hearing")
				}
				pierChoice(c, d.Dispute.Hearing.Site, fmt.Sprintf(":dispute:2:0:%d", k))
				r := d.Dispute.Routes[k]
				c.visit(r.Proof.Site)
				save("sign")
				if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, patterns[k].Promise) {
					c.fail("no forecast")
				}
				replyPier(c, r.Proof.Site, fmt.Sprintf(":dispute:%d:0:%d", checkClaim+k, r.Proof.Correct))
				pierChoice(c, j.Steps[1].Site, ":1:0")
			}
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			if !c.f.done(j.Quest.ID) {
				c.fail("wages incomplete")
			}
			pierChoice(c, mintReturn, ":ascend")
			pilotShoalPassage(p, dir, 0, nil, "", "shoal_salt", false, func() {
				f := c.f
				iron, crystal, amber := f.count("iron"), f.count("crystal"), f.count("amber")
				if !f.hasProfession("Blacksmithing") {
					c.visit(shoalBooth)
					if c.v.Council == nil || c.v.Council.Clue != f.secondToll.shoals.Anvil.Learn {
						c.fail("missing training lead")
					}
					c.visit("shoal_kite_cot")
					c.tick("trade:learn:Blacksmithing")
				}
				if !f.hasProfession("Blacksmithing") {
					c.fail("need earned smith")
				}
				pierChoice(c, shoalBooth, fmt.Sprintf(":pin:%d", f.shoalIndex(shoalEvidence)))
				if f.count("amber") != amber+1 {
					c.fail("missing amber")
				}
				xp, practice, gold := f.Progress.XP, f.tradeXP("Blacksmithing"), f.Gold
				c.visit(shoalBooth)
				if k != 2 {
					replyPier(c, shoalBooth, ":pin:pattern")
					save("work")
					if c.v.Council == nil || c.v.Council.Clue != patterns[k].Note {
						c.fail("missing pattern")
					}
					choice := f.shoalIndex(shoalEvidence)
					replyPier(c, shoalBooth, fmt.Sprintf(":pin:cut:%d", 1-choice))
					if c.v.Council == nil || c.v.Council.Clue != patterns[k].Retry || f.count("iron") != iron || f.count("crystal") != crystal {
						c.fail("failed cut paid")
					}
					p.continuous = false
					p.checkpoint("Jammed press")
					p.continuous = true
					f = c.f
					pierChoice(c, shoalBooth, ":pin:reset")
					replyPier(c, shoalBooth, fmt.Sprintf(":pin:cut:%d", choice))
					if k == 0 {
						iron += 2
					} else {
						crystal++
					}
					if f.Marks[patternStep] != patternTaken {
						c.fail("missing cut")
					}
					save("taken")
				}
				p.continuous = false
				p.checkpoint("Press cleared")
				p.continuous = true
				f = c.f
				c.visit(shoalBooth)
				c.tick("reply:toll:" + shoalBooth + ":pin:pattern")
				c.tick("reply:toll:" + shoalBooth + ":pin:cut:0")
				if f.pressPattern() != nil || f.count("iron") != iron || f.count("crystal") != crystal || f.count("amber") != amber+1 || f.Progress.XP != xp || f.tradeXP("Blacksmithing") != practice || f.Gold != gold {
					c.fail("duplicated pattern or lost materials")
				}
				c.visit(shoalForge)
				recipe := "oreblade"
				if k == 1 {
					recipe = "bind_weirguard_cloak"
				}
				r := hollowRecipe(t, f, recipe)
				if !r.CanMake {
					c.fail("cannot smith " + recipe)
				}
				n := len(f.Equipment)
				command := "make:" + recipe
				if r.BatchReview != nil {
					command = r.BatchReview.Command
				}
				c.tick(command)
				if len(f.Equipment) != n+1 || f.count("iron") != iron-2 || f.count("crystal") != crystal-r.Needs["crystal"] {
					c.fail("missing forged item " + recipe)
				}
				save("made")
				t.Logf("%s %.1fs L%d after %d kills with %d iron, %d crystal, %d amber, %dg, forged %s", name, f.Elapsed-start, c.v.Level, c.kills, iron, crystal, amber+1, gold, f.Equipment[n].Name)
			})
			if !c.f.done("shoal_chain") || c.wipes != 0 {
				c.fail("failed to reach Shale")
			}
		})
	}
}

func TestPressPattern(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.questItem(disputeStage, settleClaim)
	f.questItem("done:salt_wages", 1)
	if f.pressPattern() != nil {
		t.Fatal("offered an island pattern in the public band")
	}
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "press.json"), trialDir: dir}
	trialCheckpoint(p, dir)
	f = c.f
	f.warpInFormation(f.place(shoalBooth).point)
	f.questItem(shoalEvidence, 2)
	f.questItem("done:shoal_chain", 1)
	f.liftAmber("pin:pattern")
	if f.Marks[patternStep] != 0 {
		t.Fatal("opened pattern without training")
	}
	c.visit("shoal_kite_cot")
	c.tick("trade:learn:Blacksmithing")
	c.visit(shoalBooth)
	f.liftAmber("pin:pattern")
	if f.Marks[patternStep] != 0 {
		t.Fatal("opened pattern before amber")
	}
	replyPier(c, shoalBooth, ":pin:1")
	trialCheckpoint(p, dir)
	f = c.f
	iron := f.count("iron")
	pierChoice(c, shoalBooth, ":pin:pattern")
	replyPier(c, shoalBooth, ":pin:back")
	if f.Marks[patternStep] != 0 || f.count("iron") != iron {
		t.Fatal("leaving took the shank")
	}
	replyPier(c, shoalBooth, ":pin:pattern")
	replyPier(c, shoalBooth, ":pin:cut:0")
	replyPier(c, shoalBooth, ":leave")
	if f.Marks[patternStep] != patternStuck {
		t.Fatal("leaving undid a jam")
	}
	pierChoice(c, shoalBooth, ":pin:reset")
	replyPier(c, shoalBooth, ":pin:cut:1")
	if f.count("iron") != iron+2 || f.pressPattern() != nil {
		t.Fatal("wrong shank")
	}
}
