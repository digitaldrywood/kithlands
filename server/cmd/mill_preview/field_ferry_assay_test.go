package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFerryAssay(t *testing.T) {
	f := fresh(t)
	d := f.story("fenn")
	pendingHomecoming(t, f, d)
	home := d.stepID(homecoming)
	use(t, f, home)
	f.reply("reply:manifest:assay")
	f.reply("reply:homecoming:fenn")
	f = reloadOrders(t, f)
	a := f.story(d.ID).Chronicle.Manifest.Assay
	if s := f.ferryAssayStep(); s == nil || s.Site != a.Sample.Site || f.Marks[ferryService] != 0 {
		t.Fatal("lost homecoming decision")
	}
	if hosts := f.questHosts(); hosts[home] == "ready" || hosts[a.Sample.Site] != "active" {
		t.Fatal("wrong marker after reloading assay")
	}
	use(t, f, home)
	f.reply("reply:manifest:cancel")
	if len(f.conversation().Replies) != 3 || f.ferryAssayStep() != nil {
		t.Fatal("cannot switch shipment")
	}
	f.reply("reply:manifest:assay")
	use(t, f, a.Sample.Site)
	f.reply("reply:" + f.conversation().Replies[a.Sample.Correct].ID)
	use(t, f, a.Vent.Site)
	action := "reply:" + f.conversation().Replies[1].ID
	f.reply(action)
	f.reply(action)
	if f.Marks[ferryAssayVolume] != 2 {
		t.Fatal("stale pipe accepted")
	}
	f = reloadOrders(t, f)
	use(t, f, a.Vent.Site)
	if !strings.Contains(f.conversation().Question, a.Scale[2]) {
		t.Fatal("lost partial dose")
	}
	f.reply("reply:" + f.conversation().Replies[0].ID)
	use(t, f, a.Patient.Site)
	f.reply("reply:" + f.conversation().Replies[a.Patient.Correct].ID)
	if f.Marks[ferryService] != ferryAssaySeal || f.completedOrigin(d.ID) || f.questHosts()[home] != "ready" {
		t.Fatal("missing return leg")
	}
	f = reloadOrders(t, f)
	use(t, f, home)
	f.reply("reply:homecoming:fenn")
	f = reloadOrders(t, f)
	if !f.completedOrigin(d.ID) || f.ferryDelivery(d.Chronicle.Manifest.Shop) != nil || !strings.Contains(f.finishedNotes(d)[homecoming].Text, a.Benefit) {
		t.Fatal("lost seal or duplicated service")
	}
}

func TestFerryAssayParty(t *testing.T) {
	for _, mode := range []string{"sealed", "absent", "down", "before", "water", "galley"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.unlock("rook")
			if mode == "absent" {
				f.unlock("mira")
			} else {
				f.unlock("fenn")
			}
			if f.Progress.Size != 3 {
				t.Fatal(f.Lineup)
			}
			f.questItem(ferryService, ferryAssaySeal)
			if mode == "water" {
				f.Marks[ferryService] = 1
			}
			if mode == "galley" {
				f.Marks[ferryService] = 2
			}
			if mode != "before" {
				f.Marks["completed_origin:fenn"] = 1
			}
			if mode == "down" {
				f.Progress.HP[slices.Index(f.Lineup[:], "fenn")] = 0
			}
			f.Progress.HP[1] = 1
			f.Progress.Potions = 2
			key := "poison:" + f.Lineup[1]
			other := "poison:" + f.Lineup[0]
			curse := "curse:" + f.Lineup[1]
			for _, k := range []string{key, other, curse} {
				f.Cooldowns[k] = 8
			}
			f.cast("potion")
			if (f.Cooldowns[key] == 0) != (mode == "sealed") || f.Cooldowns[other] != 8 || f.Cooldowns[curse] != 8 || f.Progress.Potions != 1 || f.Progress.HP[1] <= 1 {
				t.Fatal(f.Progress.Message, f.Lineup, f.Progress.HP, f.Cooldowns)
			}
			f.cast("potion")
			if f.Progress.Potions != 1 {
				t.Fatal("second dose ignored cooldown")
			}
		})
	}
}

func TestFreshFerryAssay(t *testing.T) {
	if os.Getenv("KITHLANDS_FERRY_MANIFEST") != "1" {
		t.Skip("set KITHLANDS_FERRY_MANIFEST=1 for fresh Fenn expeditions")
	}
	for _, job := range fresh(t).hero("fenn").Paths {
		t.Run(job, func(t *testing.T) {
			c := ferryCheckpoint(t, filepath.Join(t.TempDir(), job+".json"))
			c.tick("create:fenn:" + job)
			f := c.f
			a := f.story("fenn").Chronicle.Manifest.Assay
			save := func(name string) {
				if dir := os.Getenv("KITHLANDS_DRILL_SAVES"); dir != "" {
					path := filepath.Join(dir, job+"-iva-"+name+".json")
					if _, err := os.Lstat(path); !os.IsNotExist(err) {
						t.Fatal(path)
					}
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			for range 480 {
				switch {
				case c.v.Combat:
					c.fight()
				case f.pending != "" || c.v.Remaining > 0:
					c.turn("")
				case c.v.Trial != nil:
					v := c.v.Trial
					route := v.solution(v.Board)
					if route == "" || v.Guided {
						c.fail("no independent solution")
					}
					c.turn(v.Serial + route[:1])
				case c.v.Council != nil && len(c.v.Council.Replies) > 0 && c.v.Council.Replies[0].ID == "homecoming:fenn":
					card := c.v.Council
					if f.Marks[ferryService] == 0 {
						if len(card.Replies) != 3 || card.Replies[2].Preview != a.Benefit {
							c.fail("missing seal preview")
						}
						save("offer")
						c.tick("reply:manifest:assay")
						continue
					}
					if len(card.Replies) != 1 || !strings.Contains(card.Clue, a.Result) {
						c.fail("no receipt")
					}
					save("home")
					c.tick("reply:homecoming:fenn")
					if !f.completedOrigin("fenn") || f.Marks[ferryService] != ferryAssaySeal || c.downs != 0 {
						c.fail("lost seal")
					}
					save("camp")
					t.Logf("Fenn %s %.1fs %d encounters, low %d%%, level %d", job, f.Elapsed, c.kills, c.low, c.v.Level)
					if job == "barrier" {
						pilotIvaSeal(c, save)
					}
					return
				case f.ferryAssayStep() != nil && c.v.Council != nil:
					s := f.ferryAssayStep()
					if c.v.Council.Quest != a.Title {
						c.fail("lost patient")
					}
					press := func(i int) { c.tick("reply:" + c.v.Council.Replies[i].ID) }
					save(s.Site)
					if s.Site == a.Vent.Site {
						press(1)
						press(1)
						if !strings.Contains(c.v.Council.Question, a.Vent.Hint) {
							c.fail("no overflow feedback")
						}
						save("overflow")
						press(0)
						press(1)
					} else {
						press(1 - s.Correct)
						if c.v.Council.Question != s.Hint {
							c.fail("no retry")
						}
						press(s.Correct)
					}
				default:
					c.turn(c.storyCommand())
				}
			}
			c.fail("no homecoming")
		})
	}
}

func pilotIvaSeal(c *campaign, save func(string)) {
	f := c.f
	c.turn("")
	c.visit("market")
	c.turn("buy:potion")
	if f.Progress.Potions == 0 {
		c.fail("could not buy potion")
	}
	for _, goal := range []point{{0, -52}, {26, -54}} {
		for range 620 {
			if f.Cooldowns["poison:fenn"] > 0 {
				before := f.Progress.HP[0]
				stock := f.Progress.Potions
				save("poison")
				c.tick("potion")
				if f.Cooldowns["poison:fenn"] > 0 || f.Progress.Potions != stock-1 || f.Progress.HP[0] <= before || !strings.Contains(f.Progress.Message, "Iva") {
					c.fail("poison persisted or no cure feedback")
				}
				save("treated")
				c.t.Logf("Seal %.1fs vs %s: %d to %d HP, %d to %d potions", f.Elapsed, f.Target, before, f.Progress.HP[0], stock, f.Progress.Potions)
				return
			}
			if c.v.Combat {
				if f.Target == "saddle" {
					c.tick("")
				} else {
					c.fight()
				}
			} else if e := f.foe("saddle"); e != nil && e.dist(f.anchor()) < 12 {
				if f.Target != "saddle" {
					c.tick("engage:saddle")
				} else {
					c.tick("")
				}
			} else if f.anchor().dist(goal) < 1.2 {
				break
			} else if len(f.path) == 0 {
				c.input(fieldCommand{Go: true, point: goal})
			} else {
				c.tick("")
			}
		}
	}
	c.fail("did not receive a venomous hit")
}
