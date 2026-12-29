package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPilotHayloft(t *testing.T) {
	path := os.Getenv("KITHLANDS_HAYLOFT_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_HAYLOFT_REPLAY to a level 20 First Aid 6 graduate at Kingfisher Camp")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "rounds.json")
	if err := os.WriteFile(dst, b, 0600); err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	game := testGame(t)
	game.chooseFounder = true
	f, err := game.newField(dir, dst)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
	p := &pilgrimage{campaign: c, path: dst, prepared: true}
	proof := func(label string) {
		t.Helper()
		if root := os.Getenv("KITHLANDS_HAYLOFT_PROOF"); root != "" {
			if err := c.f.save(filepath.Join(root, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	hero := f.Lineup[f.Leader]
	started := f.Elapsed
	batch := func(name string, n int) {
		c.visit("bench")
		for range n {
			c.turn("make:" + name)
		}
		t.Logf("%s %.1fs First Aid %d goods %v", name, c.f.Elapsed-started, c.f.secondarySkill("First Aid"), c.f.Goods)
	}
	choose := func(site string, index int) {
		t.Helper()
		c.visit(site)
		if c.v.Council == nil || len(c.v.Council.Replies) <= index {
			c.fail("no reply at " + site)
		}
		c.tick("reply:" + c.v.Council.Replies[index].ID)
	}
	honey := func(label string) {
		t.Helper()
		pilotReliefCrop(c, "apple", 24)
		p.supply("honey", 1)
		source := c.f.studiesB.aid.Source
		refill := c.f.Refill[source]
		site := c.f.studiesB.aid.Extra[1]
		c.visit(site)
		proof(label)
		for range 3 {
			choose(site, 0)
		}
		if c.f.count("honey") < 10 || c.f.Refill[source] != refill {
			c.fail("winter stores disturbed the comb")
		}
	}
	p.supply("flax", 19)
	honey("stores")
	batch("bandage", 4)
	batch("honey_wrap", 5)
	c.turn("trade:train:First Aid:150:" + hero)
	batch("padded_wrap", 5)
	l := f.studiesB.aid
	q := l.forHero(hero)
	c.acceptQuest(q.ID)
	finish := func() {
		t.Helper()
		if !c.f.supply.patient {
			c.fail("missing patient")
		}
		for range 65 {
			if !c.f.supply.patient {
				return
			}
			c.tick("")
		}
		c.fail("dressing stalled")
	}
	choose(l.Post, 1)
	choose(l.Extra[0], 0)
	choose(l.Post, 0)
	finish()
	for range 190 {
		patient := c.f.place(l.Post)
		dest := c.f.place(l.Extra[1])
		if patient.dist(dest.point) < 1.4 {
			break
		}
		cmd := fieldCommand{}
		if c.f.anchor().dist(dest.point) > 1 && c.f.anchor().Z > patient.Z-2 {
			cmd.DZ = -1
		}
		c.input(cmd)
	}
	choose(l.Extra[1], 0)
	c.visit(q.NPC)
	c.questReply(q.ID, "complete")
	order := l.rounds()
	rounds := order.forHero(hero)
	proof("offer")
	c.acceptQuest(rounds.ID)
	for i, a := range l.Clinic.Cases {
		c.visit(order.Post)
		proof(a.Item)
		choose(order.Post, a.Right)
		if i == 0 {
			for range 16 {
				c.tick("")
			}
			proof("treatment")
			trialCheckpoint(p, dir)
		}
		finish()
		if c.f.Marks[rounds.Event] != i+1 {
			c.fail("missing patient credit")
		}
	}
	proof("book")
	c.visit(rounds.NPC)
	c.questReply(rounds.ID, "complete")
	if c.f.count("aid_manual") != 1 || !c.f.done(rounds.ID) {
		c.fail("manual missing")
	}
	t.Logf("rounds %.1fs", c.f.Elapsed-started)
	p.supply("flax", 15)
	p.supply("sage", 10)
	honey("winter")
	batch("sage_wrap", 5)
	batch("heavy_sage_wrap", 5)
	proof("expert")
	c.turn("trade:train:First Aid:225:" + hero)
	trialCheckpoint(p, dir)
	if c.f.training("First Aid").Cap != 225 || c.f.count("aid_manual") != 0 || c.wipes > 0 {
		c.fail("Expert training")
	}
	t.Logf("Expert %.1fs", c.f.Elapsed-started)
}
