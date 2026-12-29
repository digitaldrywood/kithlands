package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBellCoat(t *testing.T) {
	for role, name := range []string{"guard", "spark", "mend", "spare"} {
		t.Run(name, func(t *testing.T) {
			f := marchingTrio(t)
			if role == healer {
				f.Progress.Size = 1
				f.Lineup = [3]string{"mira"}
				if err := f.loadRoster(&f.fieldRoster, 1); err != nil {
					t.Fatal(err)
				}
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[4] - f.Progress.XP)
			f.rest(&f.Progress)
			f.Marks = map[string]int{"done:winter_light": 1, ternBank: 1 + role%2}
			f.warp(f.place("winter_pilot").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true}
			if role < f.Progress.Size {
				c.input(fieldCommand{Leader: &role})
			}
			playBellCoat(c, role, func(string) {})
		})
	}
}

func playBellCoat(c *campaign, role int, save func(string)) {
	f := c.f
	d := &f.secondToll.tern.Bell
	q := d.Quest
	bank, id := f.ternLanding(), f.bellPatrol()
	start := f.Elapsed
	c.acceptQuest(q.ID)
	save("offer")
	pierChoice(c, ternBow, ":sail")
	c.visit(bank)
	if f.foe(id) != nil {
		c.fail("premature ambush")
	}
	bellChoice := func(verb string) {
		if card := c.v.Council; card == nil || len(card.Replies) < 2 || !strings.HasSuffix(card.Replies[0].ID, verb) || !strings.HasSuffix(card.Replies[1].ID, ":sail") {
			c.fail("quest hidden by crossing " + verb)
		}
		replyPier(c, bank, verb)
	}
	bellChoice(":clasp:inspect")
	save("inspect")
	bellChoice(":clasp:ring")
	before := f.Elapsed
	warn := false
	for range 300 {
		e := f.foe(id)
		if f.Marks[bellEvent] >= 3 {
			break
		}
		if e == nil {
			c.fail("no thief")
		}
		if e.Cast == d.Mark && !warn {
			warn = true
			save("windup")
		}
		action := ""
		switch {
		case role == tank && e.Cast == d.Mark && e.Remaining < 1.5 && f.Shield <= 0:
			action = "guard"
		case role == striker && e.Cast == d.Mark && e.Remaining < 2:
			action = "spark"
		case role == healer && f.Marks[bellWound] != 0 && f.Marks[bellClasp] == 0:
			action = "mend"
		case !warn || e.Cast == d.Mark:
		case role == 3:
		case role != healer || f.Marks[bellClasp] > 0:
			c.fight()
			continue
		}
		c.tick(action)
	}
	c.t.Logf("Thief %s %.1fs HP %v clasp %d wound %d", id, f.Elapsed-before, f.Progress.HP, f.Marks[bellClasp], f.Marks[bellWound])
	if !warn || f.Marks[bellEvent] != 3 || c.wipes != 0 {
		c.fail("lost bell coat")
	}
	if role == 3 {
		if f.Marks[bellClasp] != 0 {
			c.fail("unearned clasp")
		}
		pierChoice(c, d.SpareSite, ":clasp:spare")
	} else if f.Marks[bellClasp] != role+1 {
		c.fail("missed class response")
	}
	c.visit(bank)
	bellChoice(":clasp:stitch")
	if f.progress(q) != q.Goal {
		c.fail("missing stitch")
	}
	save("stitched")
	pierChoice(c, bank, ":sail")
	c.visit(q.NPC)
	save("ready")
	xp := f.Progress.XP
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Selected != q.ID || card.Errand == nil || len(card.Errand.Choices) != 2 {
		c.fail(fmt.Sprintf("no coat choice %+v", card))
	}
	cmd := ""
	for _, r := range card.Replies {
		if strings.HasPrefix(r.ID, "complete:"+q.ID+":"+card.Errand.Choices[role%2].ID) {
			cmd = "reply:" + r.ID
			break
		}
	}
	if cmd == "" {
		c.fail(fmt.Sprintf("missing choice %v", card.Replies))
	}
	count, gold := len(f.Equipment), f.Gold
	c.tick(cmd)
	if !f.done(q.ID) || len(f.Equipment) != count+1 || gold != f.Gold {
		c.fail("missing coat")
	}
	c.tick(cmd)
	if len(f.Equipment) != count+1 || gold != f.Gold {
		c.fail("repeat coat")
	}

	gear := f.Equipment[len(f.Equipment)-1]
	if f.Progress.XP != xp || gear.ID != f.PaidQuests[q.ID].GearID || gear.Slot != "cloak" || f.requirement(gear) != "" {
		c.fail(fmt.Sprintf("bad reward %+v", gear))
	}
	c.t.Logf("Bell coat at %.1fs (+%.1fs), %s", f.Elapsed, f.Elapsed-start, gear.Name)
	save("paid")
	wearer := f.wearer(gear)
	kit := f.rewardLoadout(f.hero(wearer))
	change := f.comparison(gear, &kit)
	if !bandImprovement(change) {
		c.fail("not an upgrade " + rewardComparison(change))
	}
	c.turn("equip:" + gear.ID)
	if f.rewardLoadout(f.hero(wearer)).worn[gear.Slot].ID != gear.ID {
		c.fail("could not wear coat")
	}
	c.t.Logf("Cloak for %s %s", wearer, rewardComparison(change))
	save("worn")
}

func TestPilotBellCoat(t *testing.T) {
	root := os.Getenv("KITHLANDS_BRIDA_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_BRIDA_SAVES to an empty directory")
	}
	c := pilotFounder(t, "cleave")
	pilotLesson(c)
	pilotSupply(c)
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "coat.json")}
	p.prepared = true
	p.collectNearby = true
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	p.refit()
	p.visit("roads")
	pilotTern(c, ternWest, false)
	playBellCoat(c, tank, func(s string) {
		path := filepath.Join(root, s+".json")
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal(path)
		}
		if err := c.f.save(path); err != nil {
			t.Fatal(err)
		}
	})
	p.checkpoint("Bell coat")
}

func TestPilotBellHealer(t *testing.T) {
	if os.Getenv("KITHLANDS_BRIDA_SAVES") == "" {
		t.Skip("set KITHLANDS_BRIDA_SAVES and KITHLANDS_SIDE=1")
	}
	p := sideFounder(t, "mira", "spring", pilotApiaryRoute)
	p.refit()
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	p.visit("roads")
	pilotTern(p.campaign, ternEast, false)
	playBellCoat(p.campaign, healer, func(string) {})
	p.checkpoint("East bell coat")
}

func TestBellCoatFits(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	d := f.secondToll.tern.Bell
	q := d.Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.Progress.Size, f.Leader = 1, 0
	classes := map[string]bool{}
	paths := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			f.Lineup = [3]string{origin.ID}
			m := f.Masteries[origin.ID]
			m.Training = f.Progress.XP
			f.Masteries[origin.ID] = m
			hero := f.hero(origin.ID)
			f.Company[0].Role = hero.Role
			if hero.ClassID != class || strings.Contains(f.bellTactic(), "%!") {
				t.Fatal(origin.ID, class)
			}
			base := f.buildGear(f.classPiece(hero, d.Slot), "previous", 0, q.Level-1, itemAffix{}, false)
			kit := gearLoadout{worn: map[string]fieldItem{d.Slot: base}}
			kit.add(base)
			for _, affix := range q.Keepsake.Affixes {
				coat := f.keepsakeGear(q, affix)
				delta := f.comparison(coat, &kit)
				if coat.Level != q.Level || coat.Slot != d.Slot || f.requirement(coat) != "" || !bandImprovement(delta) {
					t.Fatal(origin.ID, class, coat.Name, f.requirement(coat), rewardComparison(delta))
				}
			}
			classes[class] = true
			paths++
		}
	}
	if len(classes) != 12 {
		t.Fatal(classes)
	}
	t.Logf("Cloak choices improved level 4 common gear on %d paths across %d classes", paths, len(classes))
}
