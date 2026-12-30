package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadedTow(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{})
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.shoals
	j := d.Jobs[2]
	q := j.Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	box := j.Steps[0].Site
	f.warp(f.place(box).point)
	f.loadedReply(box, "tow:offer", 0)
	f.loadedReply(box, "tow:back", 0)
	if f.progress(q) != 0 || f.Marks[shoalEvidence] != 0 || f.Marks[takePlan] != 0 {
		t.Fatal("preview chose an exhibit")
	}
	f.loadedReply(box, "tow:offer", 0)
	f.loadedReply(box, "tow:seal", 0)
	site := j.Steps[2].Site
	f.warp(f.place(site).point)
	f.loadedReply(site, "tow:short", 1)
	if f.foe(takeHook) == nil || f.foe(takeRivet) == nil {
		t.Fatal("missed pair")
	}
	f.loadedReply(site, "tow:cut", 1)
	if f.Marks[takePlan] != takeLive {
		t.Fatal("escaped with stale answer")
	}
	xp := f.Progress.XP
	hook := f.foe(takeHook)
	f.hit(hook, 0, 10000, "attack")
	f.hit(f.foe(takeRivet), 0, 10000, "attack")
	f.loadedDown(hook, 2)
	if f.progress(q) != 2 || f.Progress.XP != xp || f.Marks[takeClear] != takeWon {
		t.Fatal("duplicate iron or bonus XP")
	}
	q.Companion = f.Lineup[0]
	hero := f.hero(q.Companion)
	prior := f.keepsakeGear(q, "Oak")
	prior.ID, prior.Equipped, prior.OwnerID = "previous", true, hero.ID
	prior.Armor--
	f.Equipment = []fieldItem{prior}
	kit := f.rewardLoadout(hero)
	if f.alternateFitting(q, hero, &kit).ID != "" {
		t.Fatal("expected direct upgrade")
	}
	prior.Armor--
	prior.Power++
	f.Equipment[0] = prior
	kit = f.rewardLoadout(hero)
	if f.alternateFitting(q, hero, &kit).ID == "" {
		t.Fatal("missing original ring")
	}
	f.loadedOffer(&q)
	if len(d.Jobs[2].Quest.Keepsake.Affixes) != 2 || len(q.Keepsake.Affixes) != 3 || f.alternateFitting(q, hero, &kit).ID == "" {
		t.Fatal("changed original offer")
	}
}

func TestEarnedLoadedTow(t *testing.T) {
	root := os.Getenv("KITHLANDS_LOAD_TOW")
	if root == "" {
		t.Skip("Use earned shoal_chain starts")
	}
	dir := trialBandDir(t)
	g := trialGame20(t)
	for _, size := range []string{"solo", "trio"} {
		for _, mode := range []string{"papers", "seal", "rush", "cut", "plain", "idle"} {
			t.Run(size+"/"+mode, func(t *testing.T) {
				p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, size+".json"), size+"-"+mode)
				c := p.campaign
				j := c.f.secondToll.shoals.Jobs[2]
				q := j.Quest
				var journey roadJourney
				c.roles = &roadRoles{matched: &journey}
				c.pressure = &partyPressure{}
				if size == "trio" {
					p.roadOrders("preset")
				}
				start, xp := c.f.Elapsed, c.f.Progress.XP
				defer func() {
					t.Logf("TOW %s %s %.1fs combat=%.1fs hp=%d downs=%d wipes=%d xp=%d mask=%d", size, mode, c.f.Elapsed-start, float64(c.combat)*fieldPulse.Seconds(), c.low, c.downs, c.wipes, c.f.Progress.XP-xp, c.f.Marks[takeClear])
				}()
				box := j.Steps[0].Site
				press := func(n, k int) { pierChoice(c, j.Steps[n].Site, fmt.Sprintf(":%d:%d:%d", n, k, c.f.Marks[shoalClicks])) }
				if mode == "plain" {
					press(0, 0)
				} else {
					c.visit(box)
					save("box")
					replyPier(c, box, ":tow:offer")
					route, brake, first := "papers", "short", 1
					if mode == "seal" {
						route, brake, first = "seal", "long", 2
					}
					if mode == "rush" || mode == "idle" || mode == "cut" {
						brake = "long"
					}
					replyPier(c, box, ":tow:"+route)
					for stage := 0; stage < 2; stage++ {
						site := j.Steps[first].Site
						mintGuide(p, q.ID, site, true)
						c.visit(site)
						save(fmt.Sprintf("post%d", stage))
						if stage == 0 && (c.v.Council == nil || !strings.Contains(c.v.Council.Clue, "teeth")) {
							c.fail("missing brake clue")
						}
						c.f.graveyards = true
						replyPier(c, site, ":tow:"+brake)
						if !c.v.Combat {
							c.tick("")
						}
						if !c.v.Combat {
							c.fail("missing battle")
						}
						if mode == "cut" {
							c.input(fieldCommand{Go: true, point: c.f.place(box).point})
							for n := 0; n < 120 && c.v.Combat; n++ {
								c.tick("")
							}
							if c.v.Combat || c.f.Marks[takeClear] != 0 {
								c.fail("did not escape")
							}
							trialCheckpoint(p, dir)
							pierChoice(c, site, ":tow:cut")
							break
						}
						if mode == "rush" {
							trialCheckpoint(p, dir)
						}
						captured := false
						for n := 0; n < 650 && c.v.Combat; n++ {
							if !captured && slices.ContainsFunc(c.f.Foes, func(e foeState) bool { return takeBit(e.ID) != 0 && e.Cast != "" }) {
								captured = true
								save(fmt.Sprintf("cast%d", stage))
							}
							if mode == "idle" {
								c.tick("")
							} else {
								c.haulTurn()
							}
						}
						if mode == "idle" && c.v.Afterlife != nil {
							c.tick("recovery:release")
							c.tick("recovery:revive")
							trialCheckpoint(p, dir)
							pierChoice(c, c.f.shoalStep(2, 1).Site, ":tow:cut")
							break
						}
						if c.v.Combat || c.wipes != 0 || c.f.Marks[takeClear]&first == 0 {
							c.fail("lost guard")
						}
						if c.f.Marks[takeClear] == takeWon {
							break
						}
						if mode == "rush" {
							c.fail("missing second guard")
						}
						trialCheckpoint(p, dir)
						first = 3 - first
						brake = "last"
					}
				}
				if journey.route.count != 0 || journey.optional.count != c.encounters {
					c.fail("tow mixed with required fights")
				}
				if c.f.Progress.XP != xp {
					c.fail("unearned kill XP")
				}
				pick := 2
				if mode == "plain" || mode == "cut" || mode == "idle" && c.f.Marks[takeClear] != takeWon {
					pick = 0
					for _, k := range []int{0, 1, 1} {
						press(1, k)
					}
				}
				if c.f.progress(q) != 2 {
					c.fail("missing active load")
				}
				press(2, 0)
				c.visit(q.NPC)
				save("reward")
				c.tick("talk:" + q.ID)
				card := c.v.Council
				if card == nil || card.Errand == nil || len(card.Errand.Choices) <= pick {
					c.fail("missing reward")
				}
				if (pick == 2) != slices.ContainsFunc(card.Errand.Choices, func(choice errandChoice) bool { return choice.ID == c.f.secondToll.shoals.Takeup.Finish }) {
					c.fail("wrong fitting")
				}
				reply := "reply:complete:" + q.ID + ":" + card.Errand.Choices[pick].ID
				c.turn(reply)
				paid := c.f.PaidQuests[q.ID]
				if paid.GearID == "" || c.f.Progress.XP-xp != q.XP {
					c.fail("wrong payout")
				}
				trialCheckpoint(p, dir)
				c.tick(reply)
				if c.f.PaidQuests[q.ID].GearID != paid.GearID || c.f.Progress.XP != xp+q.XP {
					c.fail("duplicate claim")
				}
				pierChoice(c, shoalPrefix+"shale", ":cross")
			})
		}
	}
}

func pilotLoadedTow(p *pilgrimage, mode string) {
	c := p.campaign
	if mode != "split" && mode != "rush" {
		c.fail("expected KITHLANDS_TOW=split or rush")
	}
	d := &c.f.secondToll.shoals
	q := d.Jobs[2].Quest
	start, xp, wipes := c.f.Elapsed, c.f.Progress.XP, c.wipes
	first := c.f.takeIndex()
	brake := d.Takeup.Posts[first].Brake
	if mode == "rush" {
		brake = 1 - brake
	}
	verb := []string{":tow:short", ":tow:long"}[brake]
	for range 2 {
		site := c.f.shoalStep(2, 1).Site
		mintGuide(p, q.ID, site, true)
		pierChoice(c, site, verb)
		for n := 0; n < 650 && c.v.Combat; n++ {
			c.haulTurn()
		}
		if c.wipes != wipes || c.v.Combat {
			c.fail("loaded tow lost")
		}
		if c.f.Marks[takeClear] == takeWon {
			break
		}
		if mode == "rush" || c.f.Marks[takeClear] != first+1 {
			c.fail("wrong guard aboard")
		}
		verb = ":tow:last"
	}
	if c.f.Marks[takeClear] != takeWon || c.f.Progress.XP != xp {
		c.fail("wrong tow outcome")
	}
	c.t.Logf("Loaded tow %s from %s %.1fs, iron shoe recovered", mode, d.Takeup.Posts[first].Target, c.f.Elapsed-start)
}
