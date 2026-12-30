package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBasinComb(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	f.questItem("done:wood_sills", 1)
	f.questItem("done:basin_tow", 1)
	f.questItem(basinFirst, 2)
	f.warpInFormation(f.place("basin_doss").point)
	pilotComb(t, f, dir, 3)
}

func TestEarnedComb(t *testing.T) {
	src := os.Getenv("KITHLANDS_TOW_SAVES")
	if src == "" {
		t.Skip("set KITHLANDS_TOW_SAVES to Pole Reach results")
	}
	dir := trialBandDir(t)
	for i := range 3 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, filepath.Join(src, fmt.Sprintf("tow%dresult.json", i)))
			if err != nil {
				t.Fatal(err)
			}
			if !f.done("basin_tow") || f.done(combQuest) {
				t.Fatal("expected final Pole Reach handoff")
			}
			pilotComb(t, f, dir, i)
		})
	}
}

func pilotComb(t *testing.T, f *fieldSession, dir string, mode int) *campaign {
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "comb.json"), trialDir: dir}
	pilotCombRun(p, dir, mode)
	return c
}

func pilotCombRun(p *pilgrimage, dir string, mode int) {
	c := p.campaign
	t, f, kills := c.t, c.f, c.kills
	d := &f.secondToll.basin
	j := d.Jobs[basinComb]
	q := j.Quest
	save := func(name string, site string) {
		at := c.f.place(site).point
		at.Z += 3
		yardFixture(c, fmt.Sprintf("comb%d%s", mode, name), at)
	}
	start, xp := c.f.Elapsed, c.f.Progress.XP
	for _, id := range d.Comb.Guards {
		if f.foe(id) != nil {
			c.fail("fish ladder active before warning")
		}
	}
	c.acceptQuest(q.ID)
	mintGuide(p, q.ID, combBench, true)
	save("bell", combBench)
	verb, want := ":lure", 2
	if mode == 1 {
		verb, want = ":ring", 4
	}
	pierChoice(c, combBench, verb)
	trialCheckpoint(p, dir)
	if (c.f.foe(d.Comb.Partner) != nil) != (mode == 1) {
		c.fail("mesh pair lost on reload")
	}
	order := [][]int{{2, 3, 1}, {3, 2, 1}, {3, 1, 2}, {1, 2, 3}}[mode]
	for n, index := range order {
		s := j.Steps[index]
		id := d.Comb.Guards[index-1]
		quiet := want == 2 && c.f.combHouse().Skip == index
		if (c.f.foe(id) == nil) != quiet {
			c.fail("wrong diversion " + id)
		}
		if n == 0 {
			save("guard", s.Site)
		}
		if mode == 1 && index == 2 {
			save("pair", s.Site)
		}
		c.visit(s.Site)
		if c.wipes > 0 || c.f.foe(id) != nil || !c.f.combCleared(index) {
			c.fail("lost screen " + id)
		}
		trialCheckpoint(p, dir)
		token := fmt.Sprintf(":lift:%d", index)
		pierChoice(c, s.Site, token)
		c.turn("reply:toll:" + s.Site + token)
		if c.f.progress(q) != n+2 || c.f.Marks[combTeeth]&(1<<index) == 0 {
			c.fail("bad tooth count")
		}
		t.Logf("screen %d %.1fs low %d kills %d", index, c.f.Elapsed-start, c.low, c.kills)
	}
	if c.kills-kills != want {
		c.fail("unearned teeth")
	}
	fork := j.Steps[4].Site
	mintGuide(p, q.ID, fork, true)
	save("fork", fork)
	cut := f.shoalIndex(basinFirst)
	pierChoice(c, fork, []string{":fish", ":reed"}[cut])
	trialCheckpoint(p, dir)
	if c.v.Basin.Refuge != 0 || c.f.Marks[combCut] != cut+1 || c.f.progress(q) != 5 {
		c.fail("opened before turn-in")
	}
	c.visit(q.NPC)
	gold := c.f.Gold
	c.claim(q.ID)
	trialCheckpoint(p, dir)
	if c.v.Basin.Refuge != cut+1 || c.f.Gold-gold != q.Gold || c.f.PaidQuests[q.ID].Gold != q.Gold || c.f.PaidQuests[q.ID].XP != q.XP {
		c.fail(fmt.Sprintf("ladder refuge %d, cut %d, gold gain %d, receipt %+v", c.v.Basin.Refuge, cut+1, c.f.Gold-gold, c.f.PaidQuests[q.ID]))
	}
	save("refuge", fork)
	offer := d.Comb.Offers[cut]
	before := c.f.count(offer.Gift)
	pierChoice(c, combBench, ":sample")
	trialCheckpoint(p, dir)
	c.turn("reply:toll:" + combBench + ":sample")
	if c.f.count(offer.Gift) != before+1 {
		c.fail("free sample duplicated or lost")
	}
	if mode == 1 || mode == 2 {
		c.visit(combBench)
		amount := c.f.count(offer.Item)
		spare := amount - c.f.ingredientClaims().needed(offer.Item)
		token := fmt.Sprintf(":barter:%s:%d", offer.Item, spare)
		pierChoice(c, combBench, token)
		c.turn("reply:toll:" + combBench + token)
		if c.f.count(offer.Item) != amount-d.Comb.Rates[cut] || c.f.count(offer.Gift) != before+2 {
			c.fail("bad barter receipt")
		}
	}
	for _, id := range d.Comb.Guards {
		if c.f.foe(id) != nil {
			c.fail("cleared screen repopulated")
		}
	}
	if root := os.Getenv("KITHLANDS_WOOD_SAVES"); root != "" {
		path := filepath.Join(root, fmt.Sprintf("comb%dresult.json", mode))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("expected unused path", path)
		}
		if err := c.f.save(path); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("comb %d %.1fs XP %d kills %d low %d%% %s", mode, c.f.Elapsed-start, c.f.Progress.XP-xp, c.kills-kills, c.low, offer.Gift)
}

func TestCombFullBags(t *testing.T) {
	dir := trialBandDir(t)
	for cut := 1; cut <= 2; cut++ {
		t.Run(fmt.Sprint(cut), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			f.questItem("done:wood_sills", 1)
			f.questItem("done:basin_tow", 1)
			f.questItem("done:"+combQuest, 1)
			f.questItem(basinFirst, cut)
			f.questItem(combCut, cut)
			f.warpInFormation(f.place(combBench).point)
			for i := 0; i < 100 && !f.bagFull(companyBag); i++ {
				f.rollGear("", 1)
			}
			gear := len(f.Equipment)
			a := &f.secondToll.basin.Comb
			offer, rate := a.Offers[cut-1], a.Rates[cut-1]
			f.setCount(offer.Item, 2*rate)
			f.setCount(offer.Gift, 0)
			check := func(input, output int) {
				t.Helper()
				if f.freeSpaces(companyBag) != 0 || len(f.Equipment) != gear || f.count(offer.Item) != input || f.count(offer.Gift) != output {
					t.Fatalf("got %d slots free, %d gear, %d %s, %d %s, want 0, %d, %d, %d", f.freeSpaces(companyBag), len(f.Equipment), f.count(offer.Item), offer.Item, f.count(offer.Gift), offer.Gift, gear, input, output)
				}
			}
			pick := func(verb string) {
				f.detourHost = combBench
				f.pierReply("reply:toll:" + combBench + ":" + verb)
			}
			barter := func(spare int) { pick(fmt.Sprintf("barter:%s:%d", offer.Item, spare)) }
			check(2*rate, 0)
			pick("sample")
			check(2*rate, 1)
			pick("sample")
			check(2*rate, 1)
			barter(2 * rate)
			check(rate, 2)
			barter(2 * rate)
			check(rate, 2)
			f.setCount(offer.Gift, 0)
			barter(rate)
			check(0, 1)
			barter(rate)
			check(0, 1)
			f.setCount(offer.Item, rate)
			f.memories = append(f.memories, questDef{ID: "test_reserved", Item: offer.Item, Goal: 1})
			f.questItem("accepted:test_reserved", 1)
			barter(rate)
			f.shelfBarter(combBench)
			check(rate, 1)
		})
	}
}

func TestCombPairOrder(t *testing.T) {
	dir := trialBandDir(t)
	for _, partnerFirst := range []bool{false, true} {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.questItem(combBell, 4)
		r := f.secondToll.basin.Comb
		a, b := r.Guards[1], r.Partner
		if !f.combDormant(b) || f.combDormant(a) {
			t.Fatal("existing single-guard save changed")
		}
		if partnerFirst {
			a, b = b, a
		}
		f.Marks[combPair] = 1
		f.combKill(a)
		f.combReply(f.secondToll.basin.Jobs[basinComb].Steps[2].Site, "lift:2", 1)
		if f.Marks[combTeeth] != 0 || f.combCleared(2) || !f.combDormant(a) || f.combDormant(b) {
			t.Fatal("first kill must leave the survivor guarding the mesh")
		}
		f.combKill(b)
		if !f.combCleared(2) || !f.combDormant(a) || !f.combDormant(b) {
			t.Fatal("both predators defeated but mesh still guarded")
		}
	}
}
