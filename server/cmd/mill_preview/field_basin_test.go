package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBasinFlow(t *testing.T) {
	live := fresh(t)
	if live.place(basinBack).ID != "" || live.basinState() != nil || live.basinAccess() {
		t.Fatal("basin leaked into public save")
	}
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.basin
	if f.basinAccess() || f.basinPass(shelfBack, "punt") != "" || f.basinPass(woodHome, "punt") != "" {
		t.Fatal("early crossing")
	}
	f.Marks = make(map[string]int)
	for pin := 0; pin <= 2; pin++ {
		f.Marks[basinPin] = pin
		if pin > 0 {
			f.Marks[basinRun] = 1
		}
		var wet [2]bool
		for step := range 8 * d.Pulse {
			f.Elapsed = float64(step) / 4
			v := f.basinFlow()
			if v.Mill+v.Marsh+v.Bypass != d.Inflow || min(v.Mill, v.Marsh, v.Bypass) < 0 || v.Fraction < 0 || v.Fraction > 1 || v.Seconds <= 0 || v.Seconds > float64(d.Pulse) || len(d.Basin.Channels[v.School]) < 2 {
				t.Fatal("bad flow", v)
			}
			if pin == 0 {
				wet[v.Pulse] = true
			}
			if pin == 1 && v.Bypass < d.Minimum || pin == 2 && v.Marsh < d.Minimum {
				t.Fatal("stranded shoal")
			}
		}
		if pin == 0 && (!wet[0] || !wet[1]) {
			t.Fatal("missed pulse")
		}
	}
	for pin := 1; pin <= 2; pin++ {
		f.Marks[basinPin] = pin
		for drive := 1; drive <= 2; drive++ {
			f.Marks[basinDrive] = drive
			f.Elapsed = 0
			a := f.basinFlow()
			f.Elapsed = float64(d.Pulse)
			b := f.basinFlow()
			for _, v := range []*basinView{a, b} {
				if v.Mill+v.Bypass+v.Marsh != d.Inflow || v.Nursery != pin || v.Drive != drive || pin == 1 && v.Bypass < d.Minimum || pin == 2 && v.Marsh < d.Minimum {
					t.Fatal("drive flooded nursery", v)
				}
			}
			if drive == 1 && (a.Marsh != b.Marsh || a.Mill != 0) || drive == 2 && (a.Marsh >= b.Marsh || a.Mill <= b.Mill) {
				t.Fatal("drive did not alter tidal flats", a, b)
			}
		}
	}
}

func TestWhiteReedBasin(t *testing.T) { testBasin(t, false) }
func TestEarnedBasin(t *testing.T)    { testBasin(t, true) }
func testBasin(t *testing.T, earned bool) {
	dir := trialBandDir(t)
	for shore, key := range []string{"KITHLANDS_WHALE_WOOD", "KITHLANDS_WHALE_SHELF"} {
		t.Run(fmt.Sprint(shore), func(t *testing.T) {
			g := testGame(t)
			src := ""
			if earned {
				src = os.Getenv(key)
				if src == "" {
					t.Skip("set " + key + " to a private save after the house cart return or watch handoff")
				}
				g.chooseFounder = true
			}
			f, err := g.newField(dir, src)
			if err != nil {
				t.Fatal(err)
			}
			landing := []string{woodHome, shelfBack}[shore]
			if !earned {
				f.openSchool()
				f.awardXP(f.rules.Levels[19])
				f.rest(&f.Progress)
				f.warpInFormation(f.place(landing).point)
				f.questItem("done:"+[]string{"wood_sills", shelfWatch}[shore], 1)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "basin.json"), trialDir: dir}
			if earned && shore == 0 {
				pierChoice(c, woodCart, ":cross")
			}
			mintGuide(p, "basin_fry", landing, false)
			pierChoice(c, landing, ":punt")
			trialCheckpoint(p, dir)
			if c.v.Basin == nil || !c.f.near(c.f.place(basinBack)) || c.f.Marks[basinFrom] != shore+1 {
				c.fail("missing punt")
			}
			fight := shore
			if earned {
				fight = 1 - shore
			}
			pilotBasin(p, dir, fmt.Sprintf("basin%d%d", shore, fight), shore, fight, earned)
			pierChoice(c, basinBack, ":return")
			if !c.f.near(c.f.place(landing)) || c.v.Basin != nil {
				c.fail("missed punt home")
			}
		})
	}
}

func pilotBasin(p *pilgrimage, dir, label string, side, fight int, earned bool) {
	pilotBasinUntil(p, dir, label, side, fight, earned, basinTow)
}
func pilotBasinUntil(p *pilgrimage, dir, label string, side, fight int, earned bool, stop int) {
	pilotBasinLeg(p, dir, label, side, fight, earned, 0, stop)
}

func pilotBasinLeg(p *pilgrimage, dir, label string, side, fight int, earned bool, first, stop int) {
	c := p.campaign
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	save := func(tag, site string) {
		at := c.f.place(site).point
		at.Z += 3
		yardFixture(c, label+tag, at)
	}
	if first == 0 {
		save("arrival", "basin_lute")
	}
	for i := first; i < stop; i++ {
		j := c.f.secondToll.basin.Jobs[i]
		q := j.Quest
		if i == basinBounty && !earned {
			if c.f.foe(basinWeirjaw) != nil || c.f.Marks[basinTrap] != 0 {
				c.fail("uninvited Weirjaw")
			}
			continue
		}
		if i == basinGrist {
			save("orven", q.NPC)
		}
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			if i == basinWrap && n == 1 && c.f.progress(q) == 2 {
				continue
			}
			s := c.f.basinStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			if i == 0 && n == 1 && side == 1 {
				s = j.Reverse[0]
			}
			press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", i, n, k)) }
			switch {
			case i == basinWrap && n == 0:
				save("vaska", q.NPC)
				if !earned && side == 1 {
					c.f.saveTraining("First Aid", tradeTraining{Skill: 25, Cap: 75})
				}
				if c.f.secondarySkill("First Aid") >= c.f.secondToll.basin.Boat.Skill {
					pierChoice(c, s.Site, ":liner")
					trialCheckpoint(p, dir)
					if c.f.progress(q) != 2 {
						c.fail("failed First Aid shortcut")
					}
					continue
				}
				c.visit(s.Site)
				c.turn("reply:toll:" + s.Site + ":liner")
				if c.f.progress(q) != 0 {
					c.fail("untrained shortcut")
				}
				press(0)
			case i == basinBoat || i == basinRelief:
				pilotBoat(p, dir, label, i, n, side, s, press)
			case i == basinGrist && n == 0:
				save("weigh", s.Site)
				if m := c.v.Party[c.f.Leader]; len(c.v.Party) == 1 && m.HP*10 < m.MaxHP*9 {
					c.visit("basin_hut")
					if !c.f.near(c.f.place("basin_hut")) || c.v.Party[c.f.Leader].HP <= m.HP {
						c.fail("failed to prepare at the Dressing hut")
					}
				}
				c.visit(s.Site)
				if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
					if err := c.f.writeSave(filepath.Join(dest, label+"-grain.json"), os.Link); err != nil {
						c.t.Fatal(err)
					}
				}
				press(0)
				trialCheckpoint(p, dir)
			case i == basinGrist && n == 1:
				c.visit(s.Site)
				if c.f.Marks[grainWatch] != 0 {
					c.fail("uncleared gate")
				}
				s = c.f.basinStep(i, n)
				mintGuide(p, q.ID, s.Site, true)
				press(1 - s.Correct)
				if c.f.progress(q) != n {
					c.fail("wrong grind")
				}
				press(s.Correct)
			case i == basinTide && n == 0:
				press(1 - side)
			case i == basinTide && n == 1:
				press(0)
				trialCheckpoint(p, dir)
				if c.v.Basin.Drive != 2-side {
					c.fail("lost trial")
				}
			case i == basinTide && n == 2:
				save("trial", s.Site)
				pierChoice(c, s.Site, ":switch")
				trialCheckpoint(p, dir)
				if c.f.progress(q) != 1 || c.v.Basin.Drive != 2-side {
					c.fail("lost trial on switching")
				}
				alt := c.f.basinStep(i, 1)
				mintGuide(p, q.ID, alt.Site, true)
				pierChoice(c, alt.Site, ":4:1:0")
				trialCheckpoint(p, dir)
				if c.v.Basin.Drive != 1+side {
					c.fail("lost replacement")
				}
				save("drive", alt.Site)
				save("bed", s.Site)
				press(0)
				c.turn("reply:toll:" + s.Site + ":switch")
				if c.v.Basin.Drive != 1+side {
					c.fail("stale trial")
				}
			case i == basinBounty && n == 0:
				press(0)
				trialCheckpoint(p, dir)
				save("jaw", s.Site)
			case i == basinBounty && n == 1:
				pilotWeirjaw(p, dir)
				trialCheckpoint(p, dir)
				if c.f.foe(basinWeirjaw) != nil || c.f.Marks[basinTrap] != 2 {
					c.fail("Weirjaw returned")
				}
				press(0)
			case i == 0 && n == 0:
				save("wheel", s.Site)
				press(0)
			case i == 0 && n == 1:
				c.visit(s.Site)
				for range 110 {
					if !c.f.basinWet(s.Site) {
						break
					}
					c.tick("")
				}
				c.turn("reply:toll:" + s.Site + ":release")
				if c.f.progress(q) != 1 {
					c.fail("released on dry stones")
				}
				trialCheckpoint(p, dir)
				waitBasin(p, s.Site, ":release")
				if c.f.Marks[basinPool] != side+1 {
					c.fail("wrong release")
				}
			case i == 1 && n == 0:
				press(1)
				if fight == 0 {
					pierChoice(c, s.Site, ":help")
					trialCheckpoint(p, dir)
				}
			case i == 1 && n == 1 && fight == 0:
				press(1)
				if c.f.progress(q) != 1 || c.v.Basin.DogSafe {
					c.fail("wrong dressing")
				}
				press(0)
				trialCheckpoint(p, dir)
				if !c.v.Basin.DogSafe {
					c.fail("lost whistle")
				}
			case i == 1 && n == 1:
				save("dog", s.Site)
				c.visit(s.Site)
				trialCheckpoint(p, dir)
				if c.f.basinGuarded() || c.f.Marks[basinFelled] != 1 || c.f.foe(basinDog) != nil || c.f.basinStep(1, 0).Line != c.f.secondToll.basin.Unopposed.Line {
					c.fail("lost Tow outcome")
				}
				press(0)
			case i == 2 && n == 0:
				c.visit(s.Site)
				if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" && earned {
					if err := c.f.writeSave(filepath.Join(dest, label+"-fork.json"), os.Link); err != nil {
						c.t.Fatal(err)
					}
				}
				if c.v.Council == nil || len(c.v.Council.Replies) < 3 {
					c.fail("missing Net Walk warning")
				}
				if earned && side == 1 {
					replyPier(c, s.Site, ":rush")
				} else {
					replyPier(c, s.Site, fmt.Sprintf(":2:0:%d", side))
				}
			case i == 2 && n == 1:
				before := c.kills
				begin := c.f.Elapsed
				c.visit(s.Site)
				if c.f.Marks[netWatch] == netScreen {
					if c.kills-before != 1 {
						c.fail("screen failed")
					}
					pilotLowerScreen(p, s.Site)
					c.visit(s.Site)
				}
				if c.f.Marks[netWatch] != 0 || c.kills-before != side+1 {
					c.fail("guards lost at Net Walk")
				}
				c.t.Logf("Net Walk %d %.1fs kills %d low %d%%", side, c.f.Elapsed-begin, c.kills-before, c.low)
				replyPier(c, s.Site, ":2:1:0")
				trialCheckpoint(p, dir)
				if c.v.Basin.Nursery != side+1 {
					c.fail("lost school")
				}
				save("flow", s.Site)
			case i == 2 && n == 2:
				waitBasin(p, s.Site, ":2:2:0")
				save("pool", s.Site)
			default:
				press(0)
			}
			if c.f.progress(q) != n+1 || c.wipes != wipes {
				c.fail("stalled " + s.Site)
			}
			if grave, ok := c.f.graveyard(c.f.anchor()); !ok || grave != c.f.place("basin_hut").point {
				c.fail("lost basin grave")
			}
		}
		mintGuide(p, q.ID, q.NPC, true)
		c.visit(q.NPC)
		if i == basinBounty {
			save("gloves", q.NPC)
			c.tick("talk:" + q.ID)
			card := c.v.Council
			if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
				c.fail("missing line gloves")
			}
			claim := "reply:complete:" + q.ID + ":" + card.Errand.Choices[side].ID
			before := len(c.f.Equipment)
			gold, total := c.f.Gold, c.f.Progress.XP
			c.turn(claim)
			trialCheckpoint(p, dir)
			c.turn(claim)
			receipt := c.f.PaidQuests[q.ID]
			if !c.f.done(q.ID) || len(c.f.Equipment) != before+1 || receipt.GearID == "" || c.f.Equipment[before].ID != receipt.GearID || c.f.Equipment[before].Slot != c.f.secondToll.basin.Mill.Slot || c.f.Gold-gold != receipt.Gold || c.f.Progress.XP-total != receipt.XP {
				c.fail("missing or duplicate bounty")
			}
		} else {
			c.claim(q.ID)
			trialCheckpoint(p, dir)
		}
		c.t.Logf("%s %s %.1fs XP %d kills %d low %d%%", label, q.ID, c.f.Elapsed-start, c.f.Progress.XP-xp, c.kills-kills, c.low)
	}
	want := 0
	if first == 0 {
		want = fight + side + 1
	}
	if stop > basinGrist {
		want++
	}
	if earned && stop > basinBounty {
		want++
	}
	if c.kills-kills != want || stop > basinTide && c.v.Basin.Drive != side+1 || c.v.Basin.DogSafe != (fight == 0) || c.v.Basin.Nursery != side+1 {
		c.fail("bad migration")
	}
}

func waitBasin(p *pilgrimage, site, verb string) {
	c := p.campaign
	c.visit(site)
	for range 210 {
		if c.v.Council != nil {
			for _, r := range c.v.Council.Replies {
				if r.ID == "toll:"+site+verb {
					c.turn("reply:" + r.ID)
					return
				}
			}
		}
		c.tick("")
	}
	c.fail("missed water cycle " + site)
}

func pilotWeirjaw(p *pilgrimage, dir string) {
	c := p.campaign
	g := testGame(c.t)
	g.talentBand = c.f.talentBand
	g.chooseFounder = true
	f, err := g.newField(dir, p.path)
	if err != nil {
		c.t.Fatal(err)
	}
	idle := &campaign{t: c.t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
	idle.input(fieldCommand{Formation: "spread"})
	idle.turn("engage:" + basinWeirjaw)
	for k := 0; k < 900 && idle.f.Marks[basinTrap] == 1 && idle.wipes == 0; k++ {
		idle.turn("")
	}
	c.t.Logf("Weirjaw unattended leader low %d%% downs %d wipes %d win %t", idle.low, idle.downs, idle.wipes, idle.f.Marks[basinTrap] == 2)

	e := c.f.foe(basinWeirjaw)
	if e == nil || c.f.Marks[basinTrap] != 1 {
		c.fail("lost Weirjaw")
	}
	m := c.f.secondToll.basin.Mill
	t0, wipes, stock := c.f.Elapsed, c.wipes, c.f.count(m.Gift)
	c.input(fieldCommand{Formation: "spread"})
	c.turn("engage:" + basinWeirjaw)
	seen := map[string]bool{}
	for k := 0; k < 900 && c.f.Marks[basinTrap] == 1 && c.wipes == wipes; k++ {
		if e.Remaining > 0 {
			seen[e.Cast] = true
		}
		c.haulTurn()
	}
	c.t.Logf("Weirjaw %.1fs party %v low %d%% downs %d remaining %d tells %v", c.f.Elapsed-t0, c.f.Progress.HP, c.low, c.downs, e.HP, seen)
	if c.f.Marks[basinTrap] != 2 || e.LootID == "" || stock != c.f.count(m.Gift) {
		c.fail("Weirjaw survived or loot given without a click")
	}
	for _, phase := range m.Phases {
		if !seen[phase.Name] {
			c.fail("unseen tell " + phase.Name)
		}
	}
	c.turn("approach-loot:" + e.LootID)
	for k := 0; k < 80 && c.f.lootWalk != nil; k++ {
		c.turn("")
	}
	c.turn("loot:" + e.LootID + ":all")
	if c.f.count(m.Gift) < stock+2 {
		c.fail("missed Weirjaw reward")
	}
}
