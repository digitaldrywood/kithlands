package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func saveBowl(t *testing.T, p *pilgrimage, tag string) {
	t.Helper()
	if dir := os.Getenv("KITHLANDS_BOWL_SAVES"); dir != "" {
		path := filepath.Join(dir, fmt.Sprintf("%d-%s.json", p.f.Progress.Size, tag))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("existing proof", path)
		}
		if err := p.f.save(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEarnedSupperRun(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned Mint saves")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			p.continuous = true
			before := p.f
			p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
			for j := range 2 {
				if i == j {
					pilotShoalRoute(p, dir, i, nil, "", "shoal_call")
					pierChoice(p.campaign, shoalPrefix+"kite", ":cross")
					pierChoice(p.campaign, shoalReturn, ":cross")
				} else {
					pilotCoal(p, i == 1, i+1, 3)
					pilotSpill(p, i+1, 1+i)
				}
				if j == 0 && len(p.f.bowlBook(nil)) != 0 {
					p.fail("early crossing")
				}
			}
			if p.f != before || p.wipes != 0 || !p.f.done("shoal_shelter") || !p.f.done("coal_water") {
				p.fail("unfinished approaches")
			}
			saveBowl(t, p, "arrival")
			pilotSupperRun(p, i, dir)
		})
	}
}

func pilotSupperRun(p *pilgrimage, i int, dir string) {
	t, c := p.t, p.campaign
	d := c.f.secondToll.shoals.bowl
	start, wipes := c.f.Elapsed, c.wipes
	p.continuous = false
	clues := c.f.bowlClues()
	offer := mintGuideEntry(t, c.v, bowlQuest)
	if !offer.Offer || c.f.Marks["accepted:"+bowlQuest] != 0 {
		c.fail("missing optional offer")
	}
	customs := func(tag string) {
		host := d.Quest.NPC
		entry := mintGuideEntry(t, c.v, bowlQuest)
		if c.v.Pinned != bowlQuest || entry.Action != "use:"+host {
			c.fail("missing customs direction " + entry.Action)
		}
		c.approachQuest(entry.Action)
		saveBowl(t, p, tag)
		trialCheckpoint(p, dir)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != host || c.v.Pinned != bowlQuest || mintGuideEntry(t, c.v, bowlQuest).Speaker != host {
			c.fail(fmt.Sprintf("incorrect customs prompt: %v", c.v.Nearby))
		}
		c.turn("use:" + c.v.Nearby[0].ID)
		card := c.v.Council
		if card == nil || (card.Selected != bowlQuest && !slices.ContainsFunc(card.Topics, func(topic questTopic) bool { return topic.ID == bowlQuest })) {
			c.fail("missing bowl conversation at customs")
		}
	}
	c.turn("pin:" + bowlQuest)
	customs("offer")
	c.acceptQuest(bowlQuest)
	check := func(site string) {
		row := mintGuideEntry(t, c.v, bowlQuest)
		if row.Action != "use:"+site || c.v.Pinned != bowlQuest {
			c.fail("wanted " + site + " got " + row.Action)
		}
	}
	dock := func(site, suffix string) {
		pierChoice(c, site, suffix)
		for j, at := range c.f.Members[:c.f.Progress.Size] {
			if !c.f.mesh.clear(c.f.anchor(), at) || c.f.anchor().dist(at) > 6 {
				c.fail("stranded on " + site)
			}
			for _, other := range c.f.Members[:j] {
				if other.dist(at) < .65 {
					c.fail("overlap on " + site)
				}
			}
		}
	}
	journey := func(k int) {
		if k == 0 {
			dock(coalTram, ":out")
		} else {
			dock(shoalFerry, ":cross")
			dock(shoalPrefix+"shale", ":cross")
		}
	}
	back := func(k int) {
		if k == 0 {
			dock(coalHome, ":back")
		} else {
			dock(shoalPrefix+"kite", ":cross")
			dock(shoalReturn, ":cross")
		}
	}
	visit := func(site, proof string) {
		c.approachQuest("use:" + site)
		if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != site {
			c.fail(fmt.Sprintf("wrong prompt at %s %v", site, c.v.Nearby))
		}
		saveBowl(t, p, proof)
	}
	for j, k := range []int{i, 1 - i} {
		journey(k)
		site := clues[k].Site
		check(site)
		visit(site, fmt.Sprintf("trace%d", k))
		pierChoice(c, site, ":bowl:trace")
		c.turn("reply:toll:" + site + ":bowl:trace")
		if c.f.progress(d.Quest) != j+1 {
			c.fail("lost rubbing")
		}
		trialCheckpoint(p, dir)
		if k == 0 {
			check(coalHome)
		} else {
			check(shoalPrefix + "kite")
		}
		back(k)
	}
	check(d.Board)
	visit(d.Board, "match")
	match := 2*c.f.shoalIndex(coalWater) + c.f.shoalIndex(shoalFreight)
	pierChoice(c, d.Board, fmt.Sprintf(":bowl:match:%d", 3-match))
	trialCheckpoint(p, dir)
	if c.f.progress(d.Quest) != 2 || c.f.Marks[bowlRetry] != 1 {
		c.fail("lost retry")
	}
	pierChoice(c, d.Board, fmt.Sprintf(":bowl:match:%d", match))
	if c.f.progress(d.Quest) != 3 {
		c.fail("lost fit")
	}
	saveBowl(t, p, "choice")
	pierChoice(c, d.Board, ":bowl:leave")
	pierChoice(c, d.Board, fmt.Sprintf(":bowl:run:%d", i+1))
	oldXP, gold := c.f.Progress.XP, c.f.Gold
	customs("turnin")
	c.claim(bowlQuest)
	trialCheckpoint(p, dir)
	if c.f.Progress.XP != oldXP || c.f.Gold != gold || !c.f.done(bowlQuest) || c.f.Marks[bowlRun] != i+1 {
		c.fail("wrong contract after reload")
	}
	journey(1 - i)
	o := d.Orders[i]
	visit(o.Site, "service")
	held := map[string]int{}
	for id := range o.Goods {
		held[id] = c.f.count(id)
	}
	suffix := fmt.Sprintf(":bowl:buy:%d", c.f.Gold)
	gold = c.f.Gold
	pierChoice(c, o.Site, suffix)
	c.turn("reply:toll:" + o.Site + suffix)
	for id, n := range o.Goods {
		if c.f.count(id) != held[id]+n {
			c.fail("wrong batch")
		}
	}
	if c.f.Gold != gold-o.Price || c.wipes != wipes {
		c.fail("wrong fare or wipe")
	}
	back(1 - i)
	journey(i)
	other := d.Orders[1-i].Site
	visit(other, "waiting")
	c.visit(other)
	if c.v.Council == nil || c.v.Council.Clue != o.Ending || len(c.v.Council.Replies) != 1 {
		c.fail("crew forgot the agreement")
	}
	t.Logf("Bowl %d: %.1fs including return verification and both suppliers, cost %d gold", i, c.f.Elapsed-start, o.Price)
}

func TestSupperChoices(t *testing.T) {
	if f := fresh(t); f.secondToll.shoals.bowl != nil || f.place(shoalPrefix+"bowl").ID != "" {
		t.Fatal("public supper run")
	}
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[15] - f.Progress.XP)
	d := f.secondToll.shoals.bowl
	f.questItem("done:coal_water", 1)
	if len(f.bowlBook(nil)) != 0 || f.supperLead(true) != " "+d.CoalLead {
		t.Fatal("early contract or no Orchard lead")
	}
	f.questItem("done:"+d.Quest.After, 1)
	for w := 1; w <= 2; w++ {
		for freight := 1; freight <= 2; freight++ {
			f.Marks[coalWater], f.Marks[shoalFreight] = w, freight
			f.Marks["accepted:"+bowlQuest] = 1
			f.Marks[d.Quest.Event] = 0
			delete(f.Marks, "done:"+bowlQuest)
			delete(f.Marks, bowlRun)
			for _, cl := range f.bowlClues() {
				delete(f.Marks, "bowl:"+cl.Site)
				f.warpInFormation(f.place(cl.Site).point)
				if card := f.pierCard(f.place(cl.Site)); card == nil || card.Clue != cl.Scene {
					t.Fatal("wrong clue", cl.Site)
				}
				f.bowlReply(cl.Site, "bowl:trace")
			}
			f.bowlReply(d.Board, fmt.Sprintf("bowl:match:%d", 2*(w-1)+freight-1))
			if f.progress(d.Quest) != 3 {
				t.Fatal("missing matched pair", w, freight)
			}
			for k, o := range d.Orders {
				f.Marks[d.Quest.Event] = 3
				delete(f.Marks, "done:"+bowlQuest)
				f.bowlReply(d.Board, fmt.Sprintf("bowl:run:%d", k+1))
				if f.pierCard(f.place(o.Site)) != nil {
					t.Fatal("supply before turn-in")
				}
				f.questItem("done:"+bowlQuest, 1)
				f.Gold = o.Price - 1
				f.bowlReply(o.Site, fmt.Sprintf("bowl:buy:%d", f.Gold))
				if f.Gold != o.Price-1 {
					t.Fatal("overdraft")
				}
				f.Gold = o.Price
				f.bowlReply(d.Orders[1-k].Site, fmt.Sprintf("bowl:buy:%d", o.Price))
				if f.Gold != o.Price {
					t.Fatal("sale at the waiting crew")
				}
				f.bowlReply(o.Site, fmt.Sprintf("bowl:buy:%d", o.Price))
				if f.Gold != 0 || f.Marks[coalWater] != w || f.Marks[shoalFreight] != freight {
					t.Fatal("contract altered prior outcomes")
				}
			}
		}
	}
}
