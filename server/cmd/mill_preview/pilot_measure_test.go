package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPilotMeasure(t *testing.T) {
	path := os.Getenv("KITHLANDS_MEASURE_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_MEASURE_REPLAY to a trio that earned Vell’s collar and reached the Choir approach")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	dest := filepath.Join(t.TempDir(), "measure.json")
	if err = os.WriteFile(dest, b, 0600); err != nil {
		t.Fatal(err)
	}
	game := testGame(t)
	game.chooseFounder = true
	f, err := game.newField(dir, dest)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: dest, prepared: true}
	proof := func(label string) {
		t.Helper()
		trialCheckpoint(p, dir)
		if root := os.Getenv("KITHLANDS_MEASURE_PROOF"); root != "" {
			if err := c.f.save(filepath.Join(root, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !c.f.done("coal_orr") {
		if !c.f.done("coal_choir") {
			pilotSounding(p, dir, true)
		}
		pilotKilnChoir(p, dir, 2, true)
		pierChoice(c, coalHome, ":back")
		p.route("salt_back", "sun_back", "camp")
		proof("home")
	}
	if !c.f.measureGate() {
		c.fail("missing payroll or roof")
	}
	start, gold := c.f.Elapsed, c.f.Gold
	if !c.f.done(c.f.kiln.forHero(c.f.Lineup[c.f.Leader]).ID) {
		p.study("Weaving", "Blacksmithing")
		pilotSmith(c)
		pilotKiln(c)
		proof("tongs")
	}
	if c.f.tradeLevel("Blacksmithing") < 3 {
		p.route("market", "buy:iron", "buy:iron", "smith", "make:oreblade")
	}
	if !c.f.measureSmith() {
		t.Fatal("not a trained smith", c.f.tradeXP("Blacksmithing"), c.f.Progress.Message)
	}
	d := c.f.kiln.Measure
	q := d.Quest
	if c.f.Marks["accepted:"+q.ID] == 0 {
		c.visit(q.NPC)
		proof("offer")
		c.acceptQuest(q.ID)
		c.visit(c.f.kiln.Post)
		proof("assay")
		c.visit(c.f.kiln.Post)
		card := c.v.Council
		if card == nil || len(card.Replies) != 2 {
			c.fail("no assay")
		}
		c.turn("reply:" + card.Replies[c.f.Marks[mintWages]-1].ID)
		proof("weighed")
	}
	for range 16 {
		var row journalEntry
		for _, r := range c.v.Quests {
			if r.ID == q.ID {
				row = r
				break
			}
		}
		t.Logf("Scale lead %s %s %s", row.Action, row.Objective, row.Recipe)
		if row.Action == "use:"+c.f.kiln.Post {
			break
		}
		site, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || site == "" {
			c.fail("missing source")
		}
		c.visit(site)
		if row.Supply != "" {
			c.turn("buy:" + row.Supply)
		}
		if row.Recipe != "" {
			c.turn("make:" + row.Recipe)
		}
	}
	c.visit(c.f.kiln.Post)
	proof("seal")
	c.visit(c.f.kiln.Post)
	card := c.v.Council
	if card == nil || len(card.Replies) != 1 {
		c.fail("incomplete beam")
	}
	c.turn("reply:" + card.Replies[0].ID)
	c.visit(q.NPC)
	proof("ready")
	c.tick("talk:" + q.ID)
	c.tick("reply:fit:" + q.ID + ":mira")
	card = c.v.Council
	if card == nil || len(card.Replies) != 2 {
		c.fail("missing finish")
	}
	c.turn("reply:" + card.Replies[1].ID)
	paid := c.f.PaidQuests[q.ID]
	if paid.GearID == "" || paid.GearHeroID != "mira" {
		c.fail("no weight")
	}
	c.turn("equip:" + paid.GearID)
	proof("worn")
	reward := c.f.rewardLoadout(c.f.hero("mira")).worn[d.Slot]
	if reward.ID != paid.GearID {
		c.fail("did not equip fitting")
	}
	t.Logf("Scales %.1fs net %+d gold %d Blacksmithing XP, %s for Mira", c.f.Elapsed-start, c.f.Gold-gold, c.f.tradeXP("Blacksmithing"), reward.Name)
}
