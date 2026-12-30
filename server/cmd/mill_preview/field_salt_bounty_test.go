package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBountyFittings(t *testing.T) {
	f := fresh(t)
	checkSaltFitting(t, f, f.secondToll.house.bounty.Quest, "shoulders")
}

func TestBountyHide(t *testing.T) {
	f := fresh(t)
	d := f.secondToll.house.bounty
	f.openSchool()
	f.awardXP(f.rules.Levels[d.Quest.Level-1])
	f.rest(&f.Progress)
	f.warp(f.place(d.Quest.NPC).point)
	if f.questAction("quest:accept:" + bountyQuest) {
		t.Fatal("offered before the bowl")
	}
	f.questItem("done:salt_berth", 1)
	if !f.questAction("quest:accept:" + bountyQuest) {
		t.Fatal("missing Maud")
	}
	f.warp(f.place(bountyBucket).point)
	f.setCount(d.Food, 0)
	f.bountyReply(bountyBucket, "writ:bait")
	if f.foe(bountyHound) != nil || f.Marks[bountyTrail] != 0 {
		t.Fatal("unpaid bait")
	}
	f.setCount(d.Food, 2)
	f.bountyReply(bountyBucket, "writ:bait")
	f.bountyReply(bountyBucket, "writ:bait")
	if f.count(d.Food) != 1 || f.foe(bountyHound) == nil || f.foe(bountyDriver) != nil || f.foe(bountyMaster) != nil {
		t.Fatal("did not split")
	}
	e := f.foe(bountyHound)
	f.hit(e, 0, 2*e.HP, "attack")
	if f.foe(bountyDriver) == nil || f.foe(bountyMaster) != nil || f.Marks[d.Quest.Event] != 1 {
		t.Fatal("wrong second wave")
	}
	f.bountyReply(bountyBucket, "writ:rest")
	f = reloadOrders(t, f)
	if f.foe(bountyHound) != nil || f.foe(bountyDriver) != nil || f.foe(bountyMaster) != nil {
		t.Fatal("blocked the normal route")
	}
	f.bountyReply(bountyBucket, "writ:resume")
	if f.foe(bountyDriver) == nil || f.foe(bountyHound) != nil || f.count(d.Food) != 1 {
		t.Fatal("lost progress")
	}
	e = f.foe(bountyDriver)
	f.hit(e, 0, 2*e.HP, "attack")
	f = reloadOrders(t, f)
	if f.foe(bountyDriver) != nil || f.foe(bountyMaster) == nil || f.Marks[d.Quest.Event] != 2 {
		t.Fatal("lost warrant")
	}
	e = f.foe(bountyMaster)
	f.hit(e, 0, 2*e.HP, "attack")
	f = reloadOrders(t, f)
	f.bountyReply(bountyBucket, "writ:pack")
	if f.foe(bountyMaster) != nil || f.foe(bountyDriver) != nil || f.foe(bountyHound) != nil || f.Marks[d.Quest.Event] != 3 {
		t.Fatal("reopened hunt")
	}
}

func TestEarnedBounty(t *testing.T) {
	root := os.Getenv("KITHLANDS_BOUNTY")
	if root == "" {
		t.Skip("set KITHLANDS_BOUNTY to 1-maud.json and 3-maud.json after A bowl gone cold")
	}
	for _, size := range []int{1, 3} {
		for _, mode := range []string{"split", "pack", "basic", "idle"} {
			t.Run(fmt.Sprintf("%d-%s", size, mode), func(t *testing.T) {
				c := ferryCheckpoint(t, restSaveCopy(t, filepath.Join(root, fmt.Sprintf("%d-maud.json", size))))
				p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "maud.json")}
				f := c.f
				d := f.secondToll.house.bounty
				c.pressure = &partyPressure{}
				c.dodgeWarnings = mode == "split" || mode == "pack"
				c.soloBasics = !c.dodgeWarnings
				c.patrolCasts = map[string]int{}
				c.patrolStops = map[string]int{}
				start, stock := f.Elapsed, f.count(d.Food)
				peak := 0
				shot := func(label string) {
					if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
						if err := f.save(filepath.Join(out, fmt.Sprintf("%d-%s-%s.json", size, mode, label))); err != nil {
							t.Fatal(err)
						}
					}
				}
				defer func() {
					t.Logf("BOUNTY %d %s time %.1f combat %.1f low %d HP %v peak %d kills %d downs %d wipes %d rations %d→%d meals %d casts %v stops %v", size, mode, f.Elapsed-start, float64(c.combat)/10, c.low, f.Progress.HP, peak, c.kills, c.downs, c.wipes, stock, f.count(d.Food), c.meals, c.patrolCasts, c.patrolStops)
				}()
				c.acceptQuest(bountyQuest)
				if mode == "split" && !(huntBait{Food: d.Food}).available(f) {
					b := f.secondToll.dive.Larder.Bundles[0]
					gold := f.Gold
					pierChoice(c, courtLarder, ":"+b.action(gold))
					if f.Gold != gold-b.Price || f.count(d.Food) != stock+b.Count {
						c.fail("failed provisioning")
					}
				}
				c.visit(bountyBucket)
				shot("offer")
				verb := "pack"
				if mode == "split" {
					verb = "bait"
				}
				replyPier(c, bountyBucket, ":writ:"+verb)
				driver, master := false, false
				for range 1400 {
					if c.v.Afterlife != nil || c.wipes > 0 || f.Marks[d.Quest.Event] == 3 {
						break
					}
					engaged := 0
					for _, id := range []string{bountyHound, bountyDriver, bountyMaster} {
						if e := f.foe(id); e != nil && e.Chasing {
							engaged++
							if e.Remaining > 0 && id == bountyDriver && !driver {
								shot("bolt")
								driver = true
							}
							if e.Remaining > 0 && id == bountyMaster && !master {
								shot("boss")
								master = true
							}
						}
					}
					peak = max(peak, engaged)
					switch {
					case c.v.Combat:
						if mode == "idle" {
							c.tick("")
						} else {
							c.fight()
						}
					case len(f.path) > 0:
						c.tick("")
					default:
						if mode == "split" && size == 1 && f.Marks[d.Quest.Event] > 0 {
							(&homelandPilot{c: c}).recover()
						}
						c.input(fieldCommand{Go: true, point: f.place(bountyCradle).point})
					}
				}
				if c.wipes > 0 || c.v.Afterlife != nil {
					if mode == "split" || mode == "pack" && size == 3 {
						c.fail("active crew wiped")
					}
					return
				}
				if f.Marks[d.Quest.Event] != 3 || mode == "split" && peak != 1 || mode == "pack" && peak != 2 {
					c.fail("lost pursuit")
				}
				c.visit(d.Quest.NPC)
				shot("return")
				p.claimSaltFitting(d.Quest)
				if f.rewardLoadout(f.hero(f.Lineup[f.Leader])).worn[d.Slot].ID != f.PaidQuests[bountyQuest].GearID {
					c.fail("missed fitting")
				}
				g := reloadOrders(t, f)
				if !g.done(bountyQuest) || g.PaidQuests[bountyQuest].GearID == "" || g.questAction("quest:"+bountyQuest) {
					t.Fatal("lost or repeated fitting")
				}
			})
		}
	}
}
