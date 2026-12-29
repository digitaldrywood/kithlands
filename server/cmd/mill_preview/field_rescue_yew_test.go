package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRescueYew(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.step(fieldCommand{}, time.Unix(1, 0))
	f.unlock("rook")
	f.unlock("mira")
	f.openSchool()
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.rest(&f.Progress)
	y := f.secondToll.shoals.Yew
	f.warpInFormation(f.place(y.Site).point)
	if f.pierCard(f.place(y.Site)) != nil {
		t.Fatal("available before rescue")
	}
	f.questItem("done:shoal_tow", 1)
	f.setCount(y.Ore, 1)
	f.setCount(y.Cord, 1)
	use(t, f, y.Site)
	c := f.tollCard()
	if c == nil || len(c.Replies) != 3 || c.Replies[0].Preview == "" || c.Replies[1].Preview == "" || !strings.Contains(c.Replies[0].ID, ":rook:") || !strings.Contains(c.Replies[1].ID, ":mira:") {
		t.Fatal("expected two companion choices", c)
	}
	before := len(f.Equipment)
	claim := "reply:" + c.Replies[1].ID
	f.reply("reply:" + c.Replies[2].ID)
	if f.Marks[yewSpent] != 0 || f.count(y.Cord) != 1 || f.count(y.Ore) != 1 {
		t.Fatal("decline consumed stock")
	}
	use(t, f, y.Site)
	f.take(y.Cord, 1)
	f.reply(claim)
	if f.Marks[yewSpent] != 0 || len(f.Equipment) != before || f.count(y.Ore) != 1 {
		t.Fatal("accepted stale claim")
	}
	f.give(y.Cord, 1)
	reserve := "accepted:" + f.smithLesson.forHero("rook").ID
	f.Marks[reserve] = 1
	f.reply(claim)
	if f.Marks[yewSpent] != 0 || f.count(y.Cord) != 1 || f.count(y.Ore) != 1 {
		t.Fatal("spent ore reserved for smith lesson")
	}
	delete(f.Marks, reserve)
	for _, owner := range []string{companyBag, "rook", "mira", "alden"} {
		for range f.freeSpaces(owner) {
			g := f.yewPiece("rook")
			if owner != companyBag {
				g.PackID = owner
			}
			f.Equipment = append(f.Equipment, g)
		}
	}
	f.reply(claim)
	if f.Marks[yewSpent] != 0 || f.count(y.Cord) != 1 || f.count(y.Ore) != 1 {
		t.Fatal("full bags consumed stock")
	}
	f.Equipment = f.Equipment[:before]
	f.reply(claim)
	if f.Marks[yewSpent] != 1 || len(f.Equipment) != before+1 || f.count(y.Cord) != 0 || f.count(y.Ore) != 0 || f.Equipment[before].Equipped || f.wearer(f.Equipment[before]) != "mira" || f.tradeXP(y.Trade) != 0 {
		t.Fatal("untrained craft failed", f.Progress.Message)
	}
	path := filepath.Join(t.TempDir(), "progress.json")
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = testGame(t).newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	f.give(y.Cord, 1)
	f.give(y.Ore, 1)
	f.visitToll(f.place(y.Site))
	f.reply(claim)
	if f.Marks[yewSpent] != 1 || len(f.Equipment) != before+1 || f.count(y.Cord) != 1 || f.pierCard(f.place(y.Site)) != nil {
		t.Fatal("duplicate after reload")
	}
}

func pilotYew(p *pilgrimage, dir, id string) {
	c := p.campaign
	y := c.f.secondToll.shoals.Yew
	before, lead, xp := len(c.f.Equipment), c.f.Leader, c.f.tradeXP(y.Trade)
	c.visit(y.Site)
	card := c.v.Council
	if card == nil {
		c.fail("missing yew at cradle")
	}
	i := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.Contains(a.ID, ":bind:"+id+":") })
	if i < 0 {
		c.fail("no yew available for " + id + " " + card.Question)
	}
	ore, cord, gold := c.f.count(y.Ore), c.f.count(y.Cord), c.f.Gold
	a := card.Replies[i]
	c.turn("reply:" + a.ID)
	if len(c.f.Equipment) != before+1 || c.f.count(y.Ore) != ore-1 || c.f.count(y.Cord) != cord-1 || c.f.Gold != gold || c.f.Marks[yewSpent] != 1 || c.f.Leader != lead || c.f.tradeXP(y.Trade) <= xp {
		c.fail("bad yew cost")
	}
	g := c.f.Equipment[before]
	for _, shown := range c.v.Inventory {
		if shown.ID != g.ID {
			continue
		}
		if g.Equipped || shown.GearDetails == nil || !bandImprovement(shown.Change) || rewardComparison(shown.Change) != a.Preview || shown.Form != c.f.hero(id).StarterProp || c.f.wearer(g) != id || c.wear.items[g.ID].source != "craft" {
			c.fail("wrong yew preview")
		}
		c.turn("equip:" + g.ID)
		trialCheckpoint(p, dir)
		if c.f.rewardLoadout(c.f.hero(id)).worn["main_hand"].ID != g.ID || c.f.Marks[yewSpent] != 1 {
			c.fail("lost yew on reload")
		}
		c.t.Logf("Crafted %s for %s at %.1fs %s", shown.Name, id, c.wear.elapsed, a.Preview)
		return
	}
	c.fail("no yew in bag")
}

func TestEarnedYew(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the trio183.json directory")
	}
	dir := trialBandDir(t)
	p, hold := reservePilot(t, filepath.Join(root, "trio183.json"), dir)
	id := p.f.Lineup[1]
	pilotShoalCrew(p, dir, 1, map[string]int{"shoal_chain": 1, "shoal_reef": 2}, id)
	pilotLightship(p, dir, 0)
	trialCheckpoint(p, dir)
	reserveGear(p, hold)
	g := p.f.rewardLoadout(p.f.hero(id)).worn["main_hand"]
	if p.v.Level != 20 || p.wipes > 0 || p.f.done("shoal_master") || g.ID == "" || p.wear.items[g.ID].source != "craft" || p.wear.items[g.ID].worn < 60 {
		p.fail("missing earned yew")
	}
	t.Logf("Yew %.1fs worn of %.1fs, XP %d, HP min %d%%, downs %d", p.wear.items[g.ID].worn, p.wear.elapsed, p.f.Progress.XP, p.low, p.downs)
}

func TestRescueYewFits(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.Progress.Size = 2
	paths := 0
	for _, origin := range f.heroes {
		for _, class := range origin.Paths {
			f.ClassChoices = map[string]string{origin.ID: class}
			h := f.hero(origin.ID)
			founder := slices.IndexFunc(f.heroes, func(other fieldHero) bool { return origin.ID != other.ID && f.hero(other.ID).Role != h.Role })
			if founder < 0 {
				t.Fatal("missing partner for", class)
			}
			f.Founder = f.heroes[founder].ID
			f.Lineup = [3]string{f.Founder, h.ID}
			m := f.Masteries[h.ID]
			m.Training = f.Progress.XP
			f.Masteries[h.ID] = m
			g := f.yewPiece(h.ID)
			if f.yewPiece(f.Founder).ID != "" || g.ID == "" || g.Form != h.StarterProp || g.Regalia != f.regalia(h).ClassID || g.Slot != "main_hand" || g.Level != 17 || g.Rarity != "uncommon" || g.Equipped || f.requirement(g) != "" {
				t.Fatal("bad rescue fitting", class, g.Name, f.requirement(g))
			}
			paths++
		}
	}
	t.Logf("Fitted %d paths", paths)
}
