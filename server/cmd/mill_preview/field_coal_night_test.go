package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNightCar(t *testing.T) {
	if f := fresh(t); f.secondToll.coal.Night != nil || f.foe("night_rivet") != nil {
		t.Fatal("public car leak")
	}
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place(sowDoor).point)
	d := f.secondToll.coal.Night
	for _, s := range d.Stages {
		for _, id := range s.Foes {
			if f.foe(id) != nil {
				t.Fatal("uninvited guard", id)
			}
		}
	}
	if len(f.nightBook(nil)) != 0 {
		t.Fatal("early contract")
	}
	for _, s := range f.secondToll.coal.ShiftLine.Stops {
		f.questItem("done:"+s.After, 1)
	}
	f.questItem("done:coal_roof", 1)
	if len(f.nightBook(nil)) != 0 {
		t.Fatal("unfunded car")
	}
	f.questItem(shiftPaid, 1)
	f.questItem("accepted:"+nightQuest, 1)
	f.setCount(d.Iron, 1)
	press := func(id string) { f.reply("reply:toll:" + sowDoor + ":night:" + id) }
	f.visitToll(f.place(sowDoor))
	press("open")
	f.memories = append(f.memories, questDef{ID: "reserved_shoe", Item: d.Iron, Goal: 1})
	f.questItem("accepted:reserved_shoe", 1)
	press("iron")
	if f.nightRolling() || f.count(d.Iron) != 1 {
		t.Fatal("spent pledged iron")
	}
	f.rider = f.Lineup[0]
	press("aid")
	if f.rider != "" || !f.nightRolling() || f.shiftHold() != d.Busy || f.nightView() == nil {
		t.Fatal("missing car")
	}
	f.Progress.HP[0]--
	current := f.Progress.HP[0]
	f.restAtBench()
	if f.Progress.HP[0] != current {
		t.Fatal("bench during escort")
	}
	press("away")
	if f.nightRolling() || f.nightView() != nil || f.shiftHold() != "" {
		t.Fatal("stuck after retreat")
	}
	f.visitToll(f.place(sowDoor))
	press("open")
	press("aid")
	press("kit")
	if !f.inBattle() || f.Marks[nightWave] != 3 {
		t.Fatal("no linked pack")
	}
	f.warpInFormation(f.place(coalHome).point)
	f.last = time.Unix(1, 0)
	f.step(fieldCommand{}, time.Unix(2, 0))
	if f.nightRolling() || f.inBattle() || f.Marks[nightQueue] != 0 {
		t.Fatal("retreat left attackers")
	}
	f.warpInFormation(f.place(coalScales).point)
	f.questItem("done:"+nightQuest, 1)
	f.questItem(nightEnd, 2)
	for !f.bagFull(companyBag) {
		f.Equipment = append(f.Equipment, fieldItem{ID: fmt.Sprint(len(f.Equipment))})
	}
	f.Gold = d.Ore.Price
	iron, silver := f.count(d.Iron), f.count(d.Ore.Silver)
	f.visitToll(f.place(coalScales))
	f.reply("reply:toll:" + coalScales + ":night:ore")
	if f.Gold != 0 || f.count(d.Iron) != iron+d.Ore.Units || f.count(d.Ore.Silver) != silver+1 || !f.bagFull(companyBag) {
		t.Fatal("lost separate materials with a full gear bag")
	}
}

func TestEarnedNightCar(t *testing.T) {
	root := os.Getenv("KITHLANDS_NIGHT_DIR")
	if root == "" {
		t.Skip("requires earned passenger-line returns")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo", "trio"} {
		for _, plan := range []string{"prepared", "hands-off", "unattended"} {
			t.Run(mode+"-"+plan, func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				if mode == "solo" {
					g = trialGame20(t)
				}
				path := restSaveCopy(t, filepath.Join(root, mode+"-wagon.json"))
				f, err := g.newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				active := plan == "prepared"
				equipped := plan != "unattended"
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: active, low: 100, pressure: &partyPressure{}, provisioned: active}
				p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true}
				checkPosition := func(stage string) {
					t.Helper()
					if f.nightRolling() {
						view := f.nightView()
						if view == nil {
							t.Fatal("missing car", stage)
						}
						for _, member := range f.Members[:f.Progress.Size] {
							if view.dist(member) < 1.8 {
								t.Fatal("car intersects party", stage, member, view)
							}
						}
					}
				}
				reload := func() {
					t.Helper()
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					loaded, err := g.newField(dir, path)
					if err != nil {
						t.Fatal(err)
					}
					if f.Progress.XP != loaded.Progress.XP || f.Gold != loaded.Gold || f.Marks[nightWave] != loaded.Marks[nightWave] || f.Marks[nightEvent] != loaded.Marks[nightEvent] || f.Marks[nightEnd] != loaded.Marks[nightEnd] {
						t.Fatal("lost car")
					}
					f = loaded
					c.f = f
					c.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
					checkPosition("reload")
				}
				save := func(stage string) {
					t.Helper()
					checkPosition(stage)
					if active {
						p.saveMintGuide(mode + "-night-" + stage)
					}
				}
				d := f.secondToll.coal.Night
				q := d.Quest
				if !f.done("coal_roof") || f.done(nightQuest) || c.v.Level != 20 || !f.near(f.place(coalHome)) || len(c.v.ShiftLine) != 5 {
					t.Fatal("need a completed Orchard before the night shift")
				}
				start, gold, xp := f.Elapsed, f.Gold, f.Progress.XP
				pierChoice(c, coalHome, ":line:open")
				replyPier(c, coalHome, ":line:ride:"+coalScales)
				c.acceptQuest(nightQuest)
				if equipped {
					for _, b := range f.provisionBundles(coalStall) {
						if f.count(b.Item) < 2 {
							pierChoice(c, coalStall, ":"+b.action(f.Gold))
						}
					}
				}
				pierChoice(c, coalScales, ":line:open")
				replyPier(c, coalScales, ":line:ride:"+sowDoor)
				save("start")
				pierChoice(c, sowDoor, ":night:open")
				choice := "aid"
				if equipped && mode == "solo" {
					choice = "iron"
				}
				replyPier(c, sowDoor, ":night:"+choice)
				if c.v.NightCrew == nil {
					c.fail("no passenger car")
				}
				if equipped && mode == "trio" {
					c.input(fieldCommand{Formation: "spread"})
				}
				paid := f.Gold
				for i, s := range d.Stages {
					if i > 0 {
						if equipped {
							for k, hp := range f.Progress.HP[:f.Progress.Size] {
								if hp > 0 && hp*4 < f.member(f.Progress, k).MaxHP*3 && f.count("ration") > 0 {
									c.packedBreak(k, "ration")
								}
								if hp > 0 && f.Mana[k] < 50 && f.count("water") > 0 {
									c.packedBreak(k, "water")
								}
							}
						}
						pierChoice(c, s.Site, ":night:open")
					}
					act := "pack"
					if equipped {
						act = "kit"
						if mode == "solo" {
							act = "split"
						}
						if i == 0 {
							act = "lure"
						}
					}
					if c.v.Council == nil || !slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":night:"+act) }) {
						t.Fatalf("bad choice at %s: %+v", s.Site, c.v.Council)
					}
					stamp := f.Elapsed
					kills := c.kills
					replyPier(c, s.Site, ":night:"+act)
					if !c.v.Combat || f.Marks[nightWave] == 0 {
						c.fail("missing fight")
					}
					save(fmt.Sprintf("fight%d", i))
					if active && mode == "trio" && i == 1 {
						reload()
					}
					for turn := 0; turn < 1600 && c.wipes == 0; turn++ {
						if !c.v.Combat {
							if f.Marks[nightQueue] == 0 {
								break
							}
							if i == 1 && f.Marks[nightQueue] == 6 {
								save("wedged")
								reload()
							}
							if f.Marks[nightQueue] == 4 && f.nightSpare(s.Item) {
								pierChoice(c, s.Site, ":night:open")
								replyPier(c, s.Site, ":night:divert")
								break
							}
							if f.Progress.HP[0]*4 < f.member(f.Progress, 0).MaxHP*3 && f.count("ration") > 0 {
								c.packedBreak(0, "ration")
							}
							pierChoice(c, s.Site, ":night:open")
							replyPier(c, s.Site, ":night:release")
							continue
						}
						if active {
							c.fight()
						} else {
							c.tick("")
						}
					}
					t.Logf("Night %s %s %s %.1fs health=%v mana=%v min=%d downs=%d wipes=%d stage=%d", mode, s.Site, act, f.Elapsed-stamp, f.Progress.HP, f.Mana, c.low, c.downs, c.wipes, f.Marks[nightEvent])
					if f.Gold != paid || f.Progress.XP != xp || c.kills != kills {
						c.fail("night fight paid repeatable rewards")
					}
					if c.wipes > 0 || f.Marks[nightEvent] == 0 {
						if active || f.nightRolling() || f.Marks[nightWave] != 0 || f.Marks[nightQueue] != 0 || f.Marks[nightTools] != 0 || f.Marks[nightAid] != 0 || f.progress(q) != 0 || f.done(q.ID) {
							c.fail("night run broken")
						}
						return
					}
					if f.Marks[nightEvent] != i+2 || f.Marks[nightWave] != 0 {
						c.fail("stalled car")
					}
					if i == 0 {
						save("crossing")
						if active && mode == "solo" {
							reload()
						}
					}
				}
				pierChoice(c, coalScales, ":night:open")
				save("home")
				k := 1
				if mode == "trio" {
					k = 2
				}
				replyPier(c, coalScales, fmt.Sprintf(":night:end%d", k))
				if f.nightRolling() || f.Marks[nightEnd] != k || f.progress(q) != q.Goal {
					c.fail("missing settlement")
				}
				c.visit(q.NPC)
				p.turnInFitting(q, k-1)
				gear := f.PaidQuests[q.ID].GearID
				if !slices.ContainsFunc(f.Equipment, func(item fieldItem) bool { return item.ID == gear && item.Slot == d.Slot && item.Level == 20 }) {
					c.fail("no wrist fitting")
				}
				reload()
				save("paid")
				if !f.done(nightQuest) || f.PaidQuests[q.ID].GearID != gear {
					t.Fatal("lost night fitting")
				}
				if k == 1 {
					pierChoice(c, coalScales, ":night:rest")
					if f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP || f.Mana[0] != fieldMaxMana {
						t.Fatal("bunk car closed")
					}
				} else {
					stock, silver, purse := f.count(d.Iron), f.count(d.Ore.Silver), f.Gold
					pierChoice(c, coalScales, ":night:ore")
					c.tick("reply:toll:" + coalScales + ":night:ore")
					if f.Gold != purse-d.Ore.Price || f.count(d.Iron) != stock+d.Ore.Units || f.count(d.Ore.Silver) != silver+1 {
						t.Fatal("incorrect ore sale")
					}
				}
				t.Logf("Night %s %s %.1fs encounters=%d combat=%.1fs spent=%d min=%d downs=%d wipes=%d", mode, plan, f.Elapsed-start, c.encounters, float64(c.combat)*fieldPulse.Seconds(), gold-paid, c.low, c.downs, c.wipes)
			})
		}
	}
}
