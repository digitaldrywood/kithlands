package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestShortOar(t *testing.T) {
	dir := trialBandDir(t)
	for side := range 2 {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if f.oarBook(nil) != nil {
				t.Fatal("night freight before lamps")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:basin_lights", 1)
			f.questItem(basinNight, side+1)
			f.questItem("done:"+oarCut, 1)
			f.questItem("accepted:"+oarHook, 1)
			d := &f.secondToll.basin.Oar
			site := d.Chain[1-side]
			f.warpInFormation(f.place(site).point)
			c := &campaign{t: t, f: f, low: 100, walkQuests: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "oar.json")}
			trialCheckpoint(p, dir)
			pierChoice(c, site, ":oar:pull")
			if !c.v.Combat {
				c.fail("missing wheelwright")
			}
			c.input(fieldCommand{Go: true, point: c.f.place(d.Pool[1-side]).point})
			for k := 0; k < 80 && c.v.Combat; k++ {
				c.tick("")
			}
			if c.f.Marks[oarWatch] != 0 || c.f.Marks[oarBaskets] != 0 || c.f.progress(d.Jobs[1]) != 0 {
				c.fail("incomplete retreat")
			}
			trialCheckpoint(p, dir)
			pierChoice(c, site, ":oar:pull")
			for k := 0; k < 80 && c.f.Marks[oarWatch] == 1; k++ {
				c.tick("")
			}
			if c.f.Marks[oarWatch] != 2 {
				c.fail("unanswered haul kept all three baskets")
			}
		})
	}
}

func TestEarnedShortOar(t *testing.T) {
	src := os.Getenv("KITHLANDS_OAR_ROUNDS")
	if src == "" {
		t.Skip("requires the earned Pella handoff")
	}
	g := testGame(t)
	g.chooseFounder = true
	pilotShortOar(t, g, trialBandDir(t), src, "", "barge", "ring", "late", "direct")
}

func pilotShortOar(t *testing.T, g *game, dir, src, prefix string, modes ...string) {
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			f, err := g.newField(dir, src)
			if err != nil {
				t.Fatal(err)
			}
			if !f.done(roundsQuest) || f.done("basin_lights") || !f.done(combQuest) || !f.done("basin_fry") || !f.basinAccess() || f.activeLevel() != 20 {
				t.Fatal("need full rescued household route through Pella before the night lights")
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, pressure: &partyPressure{}}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "freight.json"), trialDir: dir}
			save := func(label string) {
				if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
					if err := c.f.writeSave(filepath.Join(dest, prefix+mode+"-"+label+".json"), os.Link); err != nil {
						t.Fatal(err)
					}
				}
			}
			side := 0
			if mode == "ring" {
				side = 1
			}
			lamp := f.secondToll.basin.Jobs[basinLights].Quest
			c.acceptQuest(lamp.ID)
			for n := range lamp.Goal {
				s := f.basinStep(basinLights, n)
				k := s.Correct
				if n == 0 {
					k = side
				}
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", basinLights, n, k))
			}
			c.visit(lamp.NPC)
			c.claim(lamp.ID)
			if f.Marks[basinNight] != side+1 {
				c.fail("lost previous choice")
			}
			start, xp, gold := f.Elapsed, f.Progress.XP, f.Gold
			defer func() {
				t.Logf("Oar %s %.1fs low %d%% downs %d wipes %d load %d XP %d gold %d", mode, c.f.Elapsed-start, c.low, c.downs, c.wipes, c.f.Marks[oarBaskets], c.f.Progress.XP-xp, c.f.Gold-gold)
			}()
			if mode != "direct" {
				if c.v.Guidance != oarCut && c.v.Pinned == "" && !c.v.HideObjective {
					t.Errorf("missing Short oar lead, showing %s", c.v.Guidance)
				}
				save("offer")
				d := &f.secondToll.basin.Oar
				c.acceptQuest(oarCut)
				mintGuide(p, oarCut, d.Pool[side], true)
				c.visit(d.Pool[side])
				if c.v.Council == nil || c.v.Council.Question != d.Lit[side] {
					c.fail("night landing did not follow lamps")
				}
				save("landing")
				replyPier(c, d.Pool[side], ":oar:trace")
				other := 1 - side
				mintGuide(p, oarCut, d.Pool[other], true)
				c.visit(d.Pool[other])
				cuts := [2]string{":oar:west", ":oar:east"}
				replyPier(c, d.Pool[other], cuts[side])
				if c.v.Council == nil || f.progress(d.Jobs[0]) != 1 {
					c.fail("wrong tow line advanced")
				}
				replyPier(c, d.Pool[other], cuts[other])
				c.visit(d.Jobs[0].NPC)
				c.claim(oarCut)
				c.acceptQuest(oarHook)
				mintGuide(p, oarHook, d.Chain[other], true)
				c.visit(d.Chain[other])
				save("chain")
				replyPier(c, d.Chain[other], ":oar:pull")
				if !c.v.Combat {
					c.fail("Perek absent")
				}
				for k := 0; k < 600 && c.v.Combat; k++ {
					if mode == "late" && f.Marks[oarWatch] == 1 {
						c.tick("")
					} else {
						c.fight()
					}
				}
				if c.wipes != 0 || f.progress(d.Jobs[1]) != 1 || f.Marks[oarBaskets] < 2 {
					c.fail("missing recovered cargo")
				}
				c.visit(d.Jobs[1].NPC)
				c.claim(oarHook)
				c.acceptQuest(oarBalance)
				mintGuide(p, oarBalance, d.Fork, true)
				pierChoice(c, d.Fork, ":oar:hang")
				mintGuide(p, oarBalance, d.Arm[other], true)
				c.visit(d.Arm[side])
				if c.v.Council == nil || c.v.Council.Clue != d.Reverse {
					c.fail("wrong arm unmarked")
				}
				c.visit(d.Arm[other])
				save("scale")
				pegs := [2]string{":oar:four", ":oar:six"}
				replyPier(c, d.Arm[other], pegs[1-f.oarFull()])
				if f.progress(d.Jobs[2]) != 1 || c.v.Council == nil {
					c.fail("wrong weight advanced")
				}
				replyPier(c, d.Arm[other], pegs[f.oarFull()])
				c.visit(d.Fork)
				save("choice")
				ring := mode == "ring"
				if ring {
					replyPier(c, d.Fork, ":oar:ring")
				} else {
					replyPier(c, d.Fork, ":oar:barge")
				}
				f.oarReply(d.Fork, "oar:ring")
				f.oarReply(d.Fork, "oar:barge")
				q := f.oarJob(2)
				c.visit(q.NPC)
				if ring {
					p.turnInFitting(q, 1)
					c.equipFitting(q)
				} else {
					c.claim(q.ID)
				}
				save("paid")
				trialCheckpoint(p, dir)
				f = c.f
				gear := f.PaidQuests[q.ID].GearID
				if !f.done(q.ID) || f.Progress.XP != xp || f.Gold != gold || ring != (gear != "") {
					c.fail("wrong tally")
				}
				if ring {
					if !slices.ContainsFunc(f.Equipment, func(piece fieldItem) bool {
						return piece.ID == gear && piece.Slot == "ring_2" && piece.Equipped && piece.Rarity == f.economy.Rarities[2+f.oarFull()]
					}) || f.oarPassage(basinBack, "oar:marsh") != "" {
						c.fail("lost fitted ring")
					}
				} else {
					for k, verb := range []string{"oar:mill", "oar:marsh"} {
						if f.oarFull() == 0 && k != side {
							if f.oarPassage(basinBack, verb) != "" {
								c.fail("unearned extra port")
							}
							continue
						}
						pierChoice(c, basinBack, ":"+verb)
						if !f.near(f.place(d.Pool[k])) {
							c.fail("missed pool")
						}
						pierChoice(c, d.Pool[k], ":oar:home")
						if !f.near(f.place(basinBack)) {
							c.fail("lost freight return")
						}
					}
				}
			}
			dest := c.f.basinPass(basinBack, "return")
			pierChoice(c, basinBack, ":return")
			if !c.f.near(c.f.place(dest)) {
				c.fail("lost normal return")
			}
			reportPassage(t, "Night and Oar", c)
		})
	}
}
