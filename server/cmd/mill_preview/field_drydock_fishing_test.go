package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDrydockLesson(t *testing.T) {
	f := fresh(t)
	if f.secondToll.shoals.Lightship.fishing != nil || f.place(drydockPrefix+"line").ID != "" {
		t.Fatal("drydock lesson leaked into live play")
	}
	g := testGame(t)
	f, err := g.newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := f.secondToll.shoals.Lightship.fishing
	q := d.Quest
	f.detourHost = d.Smokehouse
	f.warp(f.place(d.Smokehouse).point)
	if _, ok := f.tollOption(f.place(d.Smokehouse)); ok {
		t.Fatal("opened before unloading the cargo")
	}
	f.questItem("accepted:"+q.ID, 1)
	for n, b := range d.Banks {
		before := f.tradeXP(d.Trade)
		read := fmt.Sprintf("read:%d", b.Correct)
		f.drydockReply(b.Site, fmt.Sprintf("read:%d", 1-b.Correct))
		if f.tradeXP(d.Trade) != before || f.progress(q) != n {
			t.Fatal("practice on failed read")
		}
		f.drydockReply(b.Site, read)
		f.drydockReply(b.Site, read)
		if f.tradeXP(d.Trade) != before+d.Practice || f.progress(q) != n+1 {
			t.Fatal("duplicate lesson", b.Site)
		}
	}
	if f.tradeLevel(d.Trade) < d.Rank {
		t.Fatal("rank shortfall")
	}
	f.drydockReply(d.Line, "cast:1")
	b := d.Banks[1]
	before := f.count(b.Item)
	f.drydockReply(b.Site, fmt.Sprintf("pull:0:%d", 1-f.drydockTension()))
	f.drydockReply(b.Drop, "deliver")
	if f.count(b.Item) != before || f.drydockQuest().To != d.Line || f.progress(q) != 3 {
		t.Fatal("failed cast paid")
	}
	f.drydockReply(d.Line, "retie")
	for n := range 3 {
		f.drydockReply(b.Site, fmt.Sprintf("pull:%d:%d", n, f.drydockTension()))
	}
	f.drydockReply(d.Banks[0].Drop, "deliver")
	if f.count(b.Item) != before || f.progress(q) != 4 {
		t.Fatal("wrong destination")
	}
	f.drydockReply(b.Drop, "deliver")
	f.drydockReply(b.Drop, "deliver")
	if f.count(b.Item) != before+1 || f.progress(q) != q.Goal {
		t.Fatal("duplicate catch")
	}
}

func TestDrydockFishing(t *testing.T) {
	src := os.Getenv("KITHLANDS_DRYDOCK")
	if src == "" {
		t.Skip("requires earned drydock save after shoal_hold")
	}
	dir := trialBandDir(t)
	for side := range 2 {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			path := restSaveCopy(t, src)
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: path, trialDir: dir, prepared: true}
			trialCheckpoint(p, dir)
			d := c.f.secondToll.shoals.Lightship.fishing
			q := d.Quest
			bank, other := d.Banks[side], d.Banks[1-side]
			start, xp, before, spare := c.f.Elapsed, c.f.tradeXP(d.Trade), c.f.count(bank.Item), c.f.count(other.Item)
			proof := func(stage string) {
				if out := os.Getenv("KITHLANDS_DRYDOCK_PROOF"); out != "" {
					if err := c.f.save(filepath.Join(out, bank.Item+"-"+stage+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			c.acceptQuest(q.ID)
			for i, b := range d.Banks {
				mintGuide(p, q.ID, b.Site, true)
				if i == 0 {
					pierChoice(c, b.Site, fmt.Sprintf(":read:%d", 1-b.Correct))
				}
				pierChoice(c, b.Site, fmt.Sprintf(":read:%d", b.Correct))
				trialCheckpoint(p, dir)
				if c.f.tradeXP(d.Trade) != xp+(i+1)*d.Practice {
					c.fail("lost float practice")
				}
			}
			mintGuide(p, q.ID, d.Line, true)
			proof("choice")
			pierChoice(c, d.Line, fmt.Sprintf(":cast:%d", side))
			if side == 1 {
				pierChoice(c, bank.Site, fmt.Sprintf(":pull:0:%d", 1-c.f.drydockTension()))
				trialCheckpoint(p, dir)
				if c.f.count(bank.Item) != before || c.f.progress(q) != 3 {
					c.fail("failed cast paid")
				}
				mintGuide(p, q.ID, d.Line, true)
				pierChoice(c, d.Line, ":retie")
			}
			mintGuide(p, q.ID, bank.Site, true)
			for n := range 3 {
				if n != 1 {
					c.visit(bank.Site)
				}
				card := c.v.Council
				if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Clue, fmt.Sprintf("%d of 3", n+1)) {
					c.fail("missing line tension")
				}
				if n == 0 {
					proof("pull")
				}
				cmd := "reply:" + card.Replies[c.f.drydockTension()].ID
				c.tick(cmd)
				if n == 0 {
					c.tick(cmd)
				}
				if n == 1 {
					trialCheckpoint(p, dir)
				}
			}
			mintGuide(p, q.ID, bank.Drop, true)
			pierChoice(c, bank.Drop, ":deliver")
			c.tick("reply:toll:" + bank.Drop + ":deliver")
			trialCheckpoint(p, dir)
			proof("paid")
			mintGuide(p, q.ID, q.NPC, true)
			p.claim(q.ID)
			trialCheckpoint(p, dir)
			if !c.f.done(q.ID) || c.f.count(bank.Item) != before+1 || c.f.count(other.Item) != spare || c.downs > 0 {
				c.fail("lost drydock catch")
			}
			t.Logf("Drydock fishing %s +1, %.1fs, practice %d→%d, rank %d, kills %d, low %d%%", bank.Item, c.f.Elapsed-start, xp, c.f.tradeXP(d.Trade), c.f.tradeLevel(d.Trade), c.kills, c.low)
			gold, food, water := c.f.Gold, c.f.count("ration"), c.f.count("water")
			c.visit(d.Smokehouse)
			card := c.v.Council
			want := d.Smoking.Start
			if side == 1 {
				want = d.Smoking.Short
			}
			if card == nil || len(card.Replies) != 3 || card.Clue != want {
				c.fail("no drydock provisions after delivery")
			}
			buy := "reply:" + card.Replies[0].ID
			c.tick(buy)
			c.visit(d.Smokehouse)
			c.tick(buy)
			if c.f.Gold != gold-6 || c.f.count("ration") != food+4 {
				c.fail("replayed a stale smokehouse purchase")
			}
			c.visit(d.Smokehouse)
			c.turn("reply:" + c.v.Council.Replies[2].ID)
			trialCheckpoint(p, dir)
			if c.f.Gold != gold-9 || c.f.count("water") != water+2 || c.f.count("ration") != food+4 {
				c.fail("lost drydock provisions on reload")
			}
		})
	}
}

func TestDrydockSupply(t *testing.T) {
	root := os.Getenv("KITHLANDS_WEAPON_REPLAY")
	if root == "" {
		t.Skip("requires earned TestBandFittingRoutes checkpoints")
	}
	dir := trialBandDir(t)
	for _, leg := range []string{"islands", "coal"} {
		files, err := filepath.Glob(filepath.Join(root, leg, "counter", "*.json"))
		if err != nil || len(files) == 0 {
			t.Fatal("missing route", leg, err)
		}
		for _, src := range files {
			path := restSaveCopy(t, src)
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			var goods, kit []string
			for _, r := range f.economy.Recipes {
				if !f.canMake(r, r.Station) {
					continue
				}
				if r.fittedOutput != nil {
					kit = append(kit, r.ID)
				} else {
					goods = append(goods, r.ID)
				}
			}
			t.Logf("%s L%d potential at matching stations, goods %v, gear %v, pike %d, river pearls %d, rank %d Fishing / %d Weaving", filepath.Base(src), f.activeLevel(), goods, kit, f.count("pike"), f.count("riverpearl"), f.tradeLevel("Fishing"), f.tradeLevel("Weaving"))
		}
	}
}
