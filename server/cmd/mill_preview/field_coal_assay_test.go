package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCoalAssay(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.warpInFormation(f.place(coalScales).point)
	if f.workshopSite(f.place(coalForge)).Kind != "toll" {
		t.Fatal("early forge")
	}
	f.coalAssayReply("assay:0")
	f.questItem("done:coal_water", 1)
	f.questItem(coalWater, 1)
	f.coalAssayReply("assay:0")
	if f.Marks[coalAssay] != 0 {
		t.Fatal("untrained assay")
	}
	d := f.secondToll.coal.Spill.Assay
	id := f.Lineup[f.Leader]
	f.Studies[id] = heroStudy{Primaries: []string{d.Trade}}
	f.coalAssayReply("assay:0")
	if f.Marks[coalAssay] != 2 {
		t.Fatal("wrong order")
	}
	f.Gold = d.Price - 1
	held := f.count(d.Item)
	f.coalAssayReply("assay:buy:" + id)
	if f.Gold != d.Price-1 || f.count(d.Item) != held {
		t.Fatal("unfunded lot")
	}
	f.Gold = 2 * d.Price
	f.coalAssayReply("assay:buy:other")
	if f.Gold != 2*d.Price {
		t.Fatal("stale quote")
	}
	f.coalAssayReply("assay:buy:" + id)
	f.coalAssayReply("assay:buy:" + id)
	if f.Gold != d.Price || f.count(d.Item) != held+1 {
		t.Fatal("wrong lot size or duplicate sale")
	}
}

func TestEarnedCoalAssay(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned solo183.json")
	}
	source := filepath.Join(root, "solo183.json")
	t.Run("public", func(t *testing.T) {
		path := restSaveCopy(t, source)
		g := testGame(t)
		g.chooseFounder = true
		f, err := g.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true, budget: &journeyBudget{}}
		p := &pilgrimage{campaign: c, path: path}
		trialCheckpoint(p, fieldShared)
		p.continuous = true
		orchardApproach(p, 0, 1, false)
		id := pilotCoalAssay(p, false)
		p.continuous = false
		trialCheckpoint(p, fieldShared)
		f = p.f
		if p.v.Level != 15 || f.rewardLoadout(f.hero("alden")).worn["cloak"].ID != id || f.Marks[coalAssay] != 2 {
			p.fail("lost public cloak or unbought lot")
		}
	})
	t.Run("trial", func(t *testing.T) {
		dir := trialBandDir(t)
		p, _ := reservePilot(t, source, dir)
		p.provisioned = true
		p.continuous = true
		orchardApproach(p, 0, 2, false)
		id := pilotCoalAssay(p, true)
		worn := p.f.Elapsed
		pilotYard(p, dir, false, 4)
		pilotSounding(p, dir, false)
		pilotKilnChoir(p, dir, 1, false)
		p.continuous = false
		trialCheckpoint(p, dir)
		f := p.f
		if p.v.Level != 20 || p.wipes != 0 || !f.done("coal_roof") || f.rewardLoadout(f.hero("alden")).worn["shoulders"].ID != id || f.Marks[coalAssay] != 3 {
			p.fail("lost shoulder guards or failed trial")
		}
		t.Logf("End L%d retained %s after %.1fs, kills %d wipes %d", p.v.Level, id, f.Elapsed-worn, p.kills, p.wipes)
	})
}

func pilotCoalAssay(p *pilgrimage, buy bool) string {
	c, f := p.campaign, p.f
	d := f.secondToll.coal.Spill.Assay
	slot := "cloak"
	if buy {
		slot = "shoulders"
	}
	save := func(tag string) {
		if dir := os.Getenv("KITHLANDS_COAL_ASSAY_PROOF"); dir != "" {
			if err := f.writeSave(filepath.Join(dir, slot+"-"+tag+".json"), os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	pierChoice(c, coalTram, ":out")
	c.visit("coal_bunks")
	c.tick("trade:learn:" + d.Trade)
	gold, iron, crystal := f.Gold, f.count("iron"), f.count("crystal")
	if !f.hasProfession(d.Trade) || iron < 2 || crystal == 0 || f.count(d.Item) != 0 {
		c.fail("missing profession or unexpected stock")
	}
	index := f.Marks[coalWater] - 1
	c.visit(coalScales)
	save("scales")
	pierChoice(c, coalScales, fmt.Sprintf(":assay:%d", 1-index))
	if c.v.Council == nil || c.v.Council.Question != d.Retry || f.Gold != gold || f.count(d.Item) != 0 {
		c.fail("bad tray charged")
	}
	pierChoice(c, coalScales, fmt.Sprintf(":assay:%d", index))
	card := c.v.Council
	offer := ":assay:buy:" + f.Lineup[f.Leader]
	if card == nil || !strings.Contains(card.Clue, "Weirguard Mantle guards") || !strings.Contains(card.Clue, "Weirguard Tide cloak") {
		c.fail("missing weighing terms")
	}
	i := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, offer) })
	if i < 0 || !strings.Contains(card.Replies[i].Label, fmt.Sprintf("%dg", d.Price)) || !slices.ContainsFunc(card.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":leave") }) {
		c.fail("missing silver price or exit")
	}
	save("choice")
	if buy {
		cmd := "reply:" + card.Replies[i].ID
		c.turn(cmd)
		c.tick(cmd)
		gold -= d.Price
	} else {
		replyPier(c, coalScales, ":leave")
		crystal--
	}
	c.visit(coalForge)
	if c.v.Station != "forge" || f.serviceRoutes()["forge"].ID != coalForge {
		c.fail("forge closed")
	}
	save("forge")
	before := f.rewardLoadout(f.hero("alden"))
	n := len(f.Equipment)
	r := hollowRecipe(c.t, f, "bind_weirguard_"+slot)
	if !r.CanMake || r.NoUpgrade {
		c.fail("blocked " + r.Name)
	}
	cmd := "make:" + r.ID
	if r.BatchReview != nil {
		cmd = r.BatchReview.Command
	}
	c.tick(cmd)
	if len(f.Equipment) != n+1 || f.Gold != gold || f.count("crystal") != crystal || f.count("iron") != iron-2 || f.count(d.Item) != 0 {
		c.fail("wrong price or stock")
	}
	item := f.Equipment[n]
	delta := f.comparison(item, &before)
	c.tick("equip:" + item.ID)
	if !bandImprovement(delta) || f.rewardLoadout(f.hero("alden")).worn[slot].ID != item.ID {
		c.fail("poor fit " + rewardComparison(delta))
	}
	save("worn")
	c.t.Logf("Assay L%d %s %s %s %dg", p.v.Level, item.ID, item.Name, rewardComparison(delta), gold)
	return item.ID
}
