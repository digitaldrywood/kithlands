package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShelfMending(t *testing.T) {
	f := fresh(t)
	dir := trialBandDir(t)
	g := testGame(t)
	trial, err := g.newField(dir, filepath.Join(t.TempDir(), "workers.json"))
	if err != nil {
		t.Fatal(err)
	}
	d := trial.secondToll.shelf.Tow
	if f.place(d.Rack).ID != "" || d.Mend.Trade != "Leatherworking" {
		t.Fatal("wrong shelf or lesson")
	}
	for i, p := range d.Mend.Patterns {
		if err := d.checkMending(); err != nil {
			t.Fatal(err)
		}
		for stage := 0; stage <= 3; stage++ {
			goods := d.mendingGoods(i, stage)
			if goods[0] != d.Trades[i].pierGood || stage < 3 && len(goods) != 1 || stage == 3 && (len(goods) != 2 || goods[1].ID != d.Trades[1-i].ID || goods[1].Price != p.Price) {
				t.Fatalf("unexpected stock %+v", goods)
			}
		}
		if !strings.Contains(p.Offer, fmt.Sprintf("%dg", p.Price)) {
			t.Fatal("missing offer price")
		}
	}
	d.Mend.Patterns[0].Price = d.Trades[1].Price
	if d.checkMending() == nil {
		t.Fatal("lost ordinary price advantage")
	}
}

func TestEarnedShelfMending(t *testing.T) {
	root := os.Getenv("KITHLANDS_MEND_ROOT")
	if root == "" {
		t.Skip("requires Net Row return saves")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"solo-plain", "active-splice"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, name+"-return.json"), name)
			c := p.campaign
			d := &c.f.secondToll.shelf.Tow
			m := d.Mend
			fit := m.Patterns[i]
			original, added := d.Trades[i], d.Trades[1-i]
			xp, gold, stock := c.f.Progress.XP, c.f.Gold, c.f.count(original.ID)
			if !c.f.done(d.Quest.ID) || c.f.Marks[towShop] != i+1 || c.f.hasProfession(m.Trade) {
				p.fail("need earned family shop and a new apprentice")
			}
			c.visit(d.Rack)
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, m.Learn) {
				p.fail("no training clue")
			}
			c.f.keelReply(d.Rack, "tow:pattern")
			c.f.keelReply(d.Rack, fmt.Sprintf("tow:buy:%s:%d:%d", added.ID, fit.Price, gold))
			if c.f.Marks[shelfMended] != 0 || c.f.Gold != gold {
				p.fail("untrained pattern or premature purchase")
			}
			c.visit("shelf_inn")
			p.turn("trade:learn:" + m.Trade)
			c.visit(d.Rack)
			if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, fit.Offer) {
				p.fail("missing price or cost")
			}
			save("offer")
			replyPier(c, d.Rack, ":tow:pattern")
			pierChoice(c, d.Posts[i], fmt.Sprintf(":tow:test:%d", 1-fit.Correct))
			if c.f.Marks[shelfMended] != 1 || c.f.count(original.ID) != stock || c.f.Gold != gold {
				p.fail("wrong test spent stock")
			}
			save("test")
			pierChoice(c, d.Posts[i], fmt.Sprintf(":tow:test:%d", fit.Correct))
			c.f.keelReply(d.Rack, "tow:fit")
			trialCheckpoint(p, dir)
			if c.f.Marks[shelfMended] != 2 {
				p.fail("lost pattern or remote fit")
			}
			pierChoice(c, d.Rack, fmt.Sprintf(":tow:buy:%s:%d:%d", original.ID, original.Price, gold))
			save("ready")
			pierChoice(c, d.Rack, ":tow:fit")
			c.f.keelReply(d.Rack, "tow:fit")
			trialCheckpoint(p, dir)
			if c.f.Marks[shelfMended] != 3 || c.f.count(original.ID) != stock || c.f.Gold != gold-original.Price || c.f.Marks[towShop] != i+1 {
				p.fail("incorrect fitting cost")
			}
			save("both")
			cost := gold - original.Price
			before := c.f.count(added.ID)
			token := fmt.Sprintf("tow:buy:%s:%d:%d", added.ID, fit.Price, cost)
			c.f.keelReply(d.Rack, fmt.Sprintf("tow:buy:%s:%d:%d", added.ID, added.Price, cost))
			pierChoice(c, d.Rack, ":"+token)
			c.f.keelReply(d.Rack, token)
			trialCheckpoint(p, dir)
			if c.f.Gold != cost-fit.Price || c.f.count(added.ID) != before+1 || c.f.Progress.XP != xp {
				p.fail("wrong second order or extra XP")
			}
			t.Logf("%s fitted with one %s for %dg, earned %s at %dg; %d XP unchanged", fit.Name, original.ID, original.Price, added.ID, fit.Price, xp)
		})
	}
}
