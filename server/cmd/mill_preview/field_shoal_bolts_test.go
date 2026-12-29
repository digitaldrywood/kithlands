package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestShoalBolts(t *testing.T) {
	if f := fresh(t); f.secondToll.shoals.bolts != nil || f.place("shoal_olin").ID != "" {
		t.Fatal("public linen job")
	}
	dir := trialBandDir(t)
	for i, skill := range []int{1, 300, 0} {
		t.Run(fmt.Sprint(skill), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[16] - f.Progress.XP)
			f.rest(&f.Progress)
			d := f.secondToll.shoals.bolts
			if d == nil || len(f.boltBook(nil)) != 0 {
				t.Fatal("early bolt order")
			}
			if skill != 0 {
				f.saveTraining(d.wrap.Profession, tradeTraining{Skill: skill, Cap: ((skill + 74) / 75) * 75})
			}
			f.questItem("done:"+d.Quest.After, 1)
			f.Gold = 80
			f.warpInFormation(f.place(d.Quest.NPC).point)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.frame(false), low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "bolts.json"), trialDir: dir}
			pilotBolts(p, i%2, "")
			if want := []int{6, 300, 0}[i]; p.f.secondarySkill(d.wrap.Profession) != want {
				t.Fatalf("unexpected training %v", p.f.training(d.wrap.Profession))
			}
			tier := p.f.economy.Storage.Tiers[0]
			p.f.warpInFormation(p.f.place(d.Orders[1-i%2].Site).point)
			p.f.commerce("bag:buy:company:" + tier.ID)
			if p.f.BagTiers[companyBag] != 0 {
				t.Fatal("inactive contract sold bags")
			}
			p.f.warpInFormation(p.f.place(d.Board).point)
			p.f.Studies[p.f.Lineup[p.f.Leader]] = heroStudy{Primaries: []string{tier.Profession}}
			for id, n := range tier.Needs {
				p.f.setCount(id, n)
			}
			p.f.commerce("bag:craft:company:" + tier.ID)
			if p.f.BagTiers[companyBag] != 1 {
				t.Fatal("sail loft weave", p.f.Progress.Message)
			}
			p.f.Gold = 0
			old := p.f.count(d.Orders[i%2].Item)
			pierChoice(p.campaign, d.Orders[i%2].Site, ":buy:"+d.Orders[i%2].Item)
			if p.f.Gold != 0 || p.f.count(d.Orders[i%2].Item) != old {
				t.Fatal("unfunded purchase")
			}
		})
	}
}

func TestEarnedShoalBolts(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned post-Mint solo183 and trio183")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			p.continuous = true
			pilotShoalRoute(p, dir, i, nil, "", "shoal_reef")
			if !p.f.done("shoal_tow") || p.f.done("shoal_reef") {
				p.fail("expected rescued deckhands")
			}
			pilotBolts(p, i, name)
			f := p.f
			tier := f.economy.Storage.Tiers[0]
			p.input(fieldCommand{Fitting: f.Lineup[f.Leader]})
			bag := p.v.Storage.Packs[companyBag]
			if p.v.Vendor || p.v.Storage.Mailbox || bag.Next == nil || !bag.Next.CanBuy || bag.Next.ID != tier.ID || bag.Next.StationName != f.place(f.secondToll.shoals.bolts.Board).Name {
				p.fail("wrong bag service")
			}
			before := f.Gold
			p.tick("bag:buy:company:" + tier.ID)
			p.tick("bag:buy:company:" + tier.ID)
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.Gold != before-tier.Price || p.f.BagTiers[companyBag] != 1 || p.v.Storage.Packs[companyBag].Capacity != bag.Capacity+tier.Extra {
				p.fail("lost sail loft bag purchase")
			}
			p.approachQuest("use:" + f.secondToll.shoals.bolts.Board)
			if p.v.Station != tier.Station {
				p.fail("loft not open")
			}
		})
	}
}

func pilotBolts(p *pilgrimage, idx int, name string) {
	c := p.campaign
	d := c.f.secondToll.shoals.bolts
	q, b := d.Quest, d.Orders[idx]
	start, xp, gold := c.f.Elapsed, c.f.Progress.XP, c.f.Gold
	oldGear := len(c.f.Equipment)
	items, food := c.f.count(b.Item), c.f.count(b.Provision)
	save := func(tag string) {
		if dir := os.Getenv("KITHLANDS_BOLT_SAVES"); dir != "" && name != "" {
			path := filepath.Join(dir, name+"-"+tag+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal("existing proof", path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	visit := func(site string) {
		c.approachQuest("use:" + site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != site {
			c.fail(fmt.Sprintf("wrong prompt %s %v", site, c.v.Nearby))
		}
		c.turn("use:" + site)
		if c.v.Council == nil {
			c.fail("no card " + site)
		}
	}
	choose := func(label string) string {
		if c.v.Council == nil {
			c.fail("no ticket " + label)
		}
		for _, v := range c.v.Council.Replies {
			if strings.HasSuffix(v.ID, ":"+label) {
				action := "reply:" + v.ID
				c.turn(action)
				return action
			}
		}
		c.fail("missing " + label)
		return ""
	}
	c.acceptQuest(q.ID)
	save("olin")
	mintGuide(p, q.ID, d.Board, true)
	visit(d.Board)
	save("counter")
	for i, order := range d.Orders {
		if !strings.Contains(c.v.Council.Replies[i].Label, fmt.Sprintf("First Aid %d", c.f.bandageRequirement(order.Item))) {
			c.fail("missing dressing skill")
		}
	}
	choose(fmt.Sprintf("plan:%d", 1-idx))
	choose("undo")
	choose(fmt.Sprintf("plan:%d", idx))
	stale := choose("cut:1")
	if c.f.progress(q) != 1 || c.f.Marks[boltRetry] == 0 {
		c.fail("joined wet lengths")
	}
	save("retry")
	p.continuous = false
	trialCheckpoint(p, p.trialDir)
	c.visit(d.Board)
	c.tick(stale)
	if c.f.progress(q) != 1 || c.f.Marks[boltRetry] == 0 {
		c.fail("stale chalk")
	}
	choose(fmt.Sprintf("cut:%d", idx*2))
	if c.f.progress(q) != 2 {
		c.fail("order not cut")
	}
	mintGuide(p, q.ID, b.Site, true)
	visit(b.Site)
	save("pack")
	bind := "help"
	if c.f.secondarySkill(d.wrap.Profession) > 0 {
		bind = "bind:" + c.f.Lineup[c.f.Leader]
	}
	repeated := choose(bind)
	c.tick(repeated)
	if c.f.count(b.Item) != items+1 || c.f.count(b.Provision) != food+1 || c.f.progress(q) != 3 || c.f.pierCard(c.f.place(b.Site)) != nil {
		c.fail("bad sample or early stock")
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	trialCheckpoint(p, p.trialDir)
	if !c.f.done(q.ID) || c.f.shoalIndex(boltChoice) != idx || c.f.pierCard(c.f.place(d.Orders[1-idx].Site)) != nil {
		c.fail("wrong counter")
	}
	visit(b.Site)
	save("shop")
	stale = choose("buy:" + b.Item)
	c.visit(b.Site)
	c.tick(stale)
	choose("buy:" + b.Provision)
	if c.f.Progress.XP != xp || len(c.f.Equipment) != oldGear || c.f.count(b.Item) != items+2 || c.f.count(b.Provision) != food+2 || c.f.Gold != gold-b.Price-b.Cost {
		c.fail("bad sale")
	}
	if !slices.ContainsFunc(c.f.openBook(), func(row questDef) bool { return row.ID == q.ID && row.Coda == b.Ending }) {
		c.fail("lost the ending")
	}
	c.t.Logf("Bolts %s %.1fs spent=%d skill=%d active=%s", b.Item, c.f.Elapsed-start, gold-c.f.Gold, c.f.secondarySkill(d.wrap.Profession), b.Site)
}
