package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEarnedLoftWeaver(t *testing.T) {
	input := os.Getenv("KITHLANDS_LOFT_WEAVER")
	if input == "" {
		t.Skip("set an earned fresh Weirguard save after the chair rescue")
	}
	dir := trialBandDir(t)
	path := restSaveCopy(t, input)
	g := trialGame20(t)
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
	p := &pilgrimage{campaign: c, trialDir: dir, path: path, continuous: true, prepared: true}
	pilotLoftWeaver(p)
}

func (p *pilgrimage) saveLoftProof(stage string) {
	if dir := os.Getenv("KITHLANDS_LOFT_PROOF"); dir != "" {
		if err := p.f.writeSave(filepath.Join(dir, stage+".json"), os.Link); err != nil {
			p.t.Fatal(err)
		}
	}
}

func pilotLoftDelivery(p *pilgrimage, prefix string) {
	c, f := p.campaign, p.f
	d := f.secondToll.shoals.bolts
	b, hero := d.Orders[0], f.Lineup[f.Leader]
	save := func(stage string) { p.saveLoftProof(prefix + stage) }
	choose := func(suffix string) string {
		if c.v.Council != nil {
			for _, a := range c.v.Council.Replies {
				if strings.HasSuffix(a.ID, ":"+suffix) {
					cmd := "reply:" + a.ID
					c.turn(cmd)
					return cmd
				}
			}
		}
		c.fail("missing sail loft option " + suffix)
		return ""
	}
	c.acceptQuest(d.Quest.ID)
	c.visit(d.Board)
	choose("plan:0")
	choose("cut:0")
	c.visit(b.Site)
	if c.v.Council == nil {
		c.fail("no delivery")
	}
	if !f.hasProfession(d.Salvage.Trade) {
		for _, a := range c.v.Council.Replies {
			if strings.Contains(a.ID, ":unpick:") {
				c.fail("untrained weaver")
			}
		}
		c.turn("trade:learn:" + d.Salvage.Trade)
		c.visit(b.Site)
	}
	if !f.hasProfession(d.Salvage.Trade) || f.count("flax") != 0 || f.count("iron") == 0 {
		c.fail("expected a trained weaver short of flax")
	}
	dressing, food, xp, gold := f.count(b.Item), f.count(b.Provision), f.Progress.XP, f.Gold
	save("parcel")
	choose("unpick:" + hero)
	save("choice")
	stale := choose("pull:" + hero + ":1")
	if f.count("flax") != 0 || c.v.Council == nil || c.v.Council.Clue != d.Salvage.Retry {
		c.fail("wrong end")
	}
	save("retry")
	if err := f.save(p.path); err != nil {
		c.t.Fatal(err)
	}
	loaded, err := trialGame20(c.t).newField(p.trialDir, p.path)
	if err != nil {
		c.t.Fatal(err)
	}
	f, c.f = loaded, loaded
	c.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	c.visit(b.Site)
	c.tick(stale)
	choose("keep")
	choose("unpick:" + hero)
	again := choose("pull:" + hero + ":2")
	c.tick(again)
	if f.count("flax") != 2 || f.count(b.Item) != dressing || f.count(b.Provision) != food+1 || f.Gold != gold || f.Progress.XP != xp {
		c.fail("wrong bundle")
	}
	c.visit(d.Quest.NPC)
	c.claim(d.Quest.ID)
}

func pilotLoftWeaver(p *pilgrimage) string {
	pilotLoftDelivery(p, "")
	c, f := p.campaign, p.f
	d := f.secondToll.shoals.bolts
	hero := f.Lineup[f.Leader]
	c.approachQuest("use:" + d.Board)
	p.saveLoftProof("bench")
	r := hollowRecipe(c.t, f, "makeweircuff")
	if !r.CanMake || r.NoUpgrade {
		c.fail(fmt.Sprintf("blocked %s %s", r.Description, r.Replacement))
	}
	before := f.rewardLoadout(f.hero(hero))
	n, iron := len(f.Equipment), f.count("iron")
	cmd := "make:" + r.ID
	if r.BatchReview != nil {
		cmd = r.BatchReview.Command
	}
	c.tick(cmd)
	if len(f.Equipment) != n+1 || f.count("flax") != 1 || f.count("iron") != iron-1 {
		c.fail("no wrist guards")
	}
	item := f.Equipment[n]
	change := f.comparison(item, &before)
	c.tick("equip:" + item.ID)
	if !bandImprovement(change) || f.rewardLoadout(f.hero(hero)).worn[item.Slot].ID != item.ID {
		c.fail("ineffective craft " + rewardComparison(change))
	}
	p.saveLoftProof("worn")
	c.t.Logf("Loft L%d %s %s %s flax %d", item.Level, item.ID, item.Name, rewardComparison(change), f.count("flax"))
	return item.ID
}

func TestLoftSalvage(t *testing.T) {
	dir := trialBandDir(t)
	for i := range 2 {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		d := f.secondToll.shoals.bolts
		b := d.Orders[i]
		f.questItem("accepted:"+d.Quest.ID, 1)
		act := func(site, action string) { f.boltReply(site, fmt.Sprintf("bolt:%d:%s", f.Marks[boltRevision], action)) }
		act(d.Board, fmt.Sprintf("plan:%d", i))
		act(d.Board, "cut:2")
		hero := f.Lineup[f.Leader]
		study := heroStudy{Primaries: []string{d.Salvage.Trade}}
		flax, parcel, provision := f.count(d.Salvage.Item), f.count(b.Item), f.count(b.Provision)
		if f.canUnpick(d) || f.Marks[boltTie] != 3 {
			t.Fatal("untrained salvage or missing cut")
		}
		f.Studies[hero] = study
		delete(f.Marks, boltTie)
		if f.canUnpick(d) {
			t.Fatal("legacy cut with no tie")
		}
		f.Marks[boltTie] = 3
		act(b.Site, "unpick:"+hero)
		if f.Marks[boltPicking] != 1 {
			t.Fatal("missing choice")
		}
		pull := fmt.Sprintf("pull:%s:%d", hero, i)
		delete(f.Studies, hero)
		act(b.Site, pull)
		if f.progress(d.Quest) != 2 || f.count(d.Salvage.Item) != flax {
			t.Fatal("lost profession gave salvage")
		}
		f.Studies[hero] = study
		if i == 0 {
			act(b.Site, "keep")
			act(b.Site, "help")
			parcel++
		} else {
			act(b.Site, pull)
			flax += d.Salvage.Count
		}
		act(b.Site, pull)
		if f.progress(d.Quest) != 3 || f.Marks[boltPicking] != 0 || f.Marks[boltTie] != 0 || f.count(d.Salvage.Item) != flax || f.count(b.Item) != parcel || f.count(b.Provision) != provision+1 {
			t.Fatalf("order %d double grant or missing parcel", i)
		}
	}
}
