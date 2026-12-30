package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedPaleLoad(t *testing.T) {
	root := os.Getenv("KITHLANDS_PALE_SOURCES")
	if root == "" {
		t.Skip("set KITHLANDS_PALE_SOURCES to four completed fish ladder saves")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, road := range []string{"Lightship", "Orchard"} {
		for side, party := range []string{"solo", "trio"} {
			name := road + "-" + party
			t.Run(name, func(t *testing.T) {
				p, save := earnedDrillWithGame(t, g, dir, filepath.Join(root, name+"-return.json"), name)
				c, f := p.campaign, p.f
				if !f.done(combQuest) || f.level() != 28 || f.Progress.Size != 1+side*2 {
					t.Fatal("expected fish ladder receipt")
				}
				p.continuous = true
				c.provisioned = true
				c.collectNearby = true
				c.pressure = &partyPressure{}
				pilotPaleLoad(p, dir, side, save)
				p.continuous = false
				trialCheckpoint(p, dir)
				if !p.f.done(paleCase) || p.f.level() < 29 || p.f.Progress.XP != f.Progress.XP || p.f.Marks[palePip] != f.Marks[palePip] || p.f.Marks[paleFruit] != f.Marks[paleFruit] {
					t.Fatal("lost shipment")
				}
				save("crossing")
				before := c.f.count(c.f.roundsRecipe().Output)
				c.acceptQuest(roundsQuest)
				for n := range 6 {
					s := c.f.basinStep(basinRounds, n)
					cmd := fmt.Sprintf(":%d:%d:%d", basinRounds, n, s.Correct)
					if n == 0 {
						cmd = ":advise"
					}
					if n == 3 {
						c.approachQuest("use:" + s.Site)
						save("sample")
						cmd = ":sample"
					}
					pierChoice(c, s.Site, cmd)
				}
				c.visit(c.f.secondToll.basin.Jobs[basinRounds].Quest.NPC)
				c.claim(roundsQuest)
				trialCheckpoint(p, dir)
				if c.f.count(c.f.roundsRecipe().Output) != before+1 || !c.f.done(roundsQuest) || c.f.Marks[paleCare] != 1 {
					c.fail("missing swatch")
				}
			})
		}
	}
}

func pilotPaleLoad(p *pilgrimage, dir string, side int, save func(string)) {
	c, f := p.campaign, p.f
	xp, start, kills := f.Progress.XP, f.Elapsed, c.kills
	receipts := func() int {
		total := 0
		for _, id := range []string{"shelf_whistle", "shelf_trim", "wood_basket", "wood_dew", "shelf_pale", "wood_pale", paleCase} {
			total += f.PaidQuests[id].XP
		}
		return total
	}
	prior := receipts()
	pierChoice(c, basinBack, ":return")
	if f.inWood(f.anchor()) {
		pierChoice(c, woodHome, ":cross")
		pierChoice(c, shelfSail, ":cross")
	}
	for _, i := range []int{19, havenTrim} {
		q := f.secondToll.shelf.Jobs[i].Quest
		if f.done(q.ID) {
			continue
		}
		c.acceptQuest(q.ID)
		for n := range q.Goal {
			s := f.shelfStep(i, n)
			k := s.Correct
			if i == havenTrim && n == 0 {
				for tries := 0; tries < 4 && f.progress(q) == 0; tries++ {
					k = 0
					if f.launchTrim() > 3 {
						k = 1
					}
					pierChoice(c, s.Site, ":"+f.shelfToken(i, n)+fmt.Sprint(k))
				}
			} else {
				pierChoice(c, s.Site, ":"+f.shelfToken(i, n)+fmt.Sprint(k))
			}
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	pilotPaleStop(p, 0, 2, save)
	pierChoice(c, shelfBack, ":cross")
	pierChoice(c, woodCart, ":cross")
	for _, i := range []int{16, woodDewJob} {
		q := f.secondToll.wood.Jobs[i].Quest
		if f.done(q.ID) {
			continue
		}
		if i == woodDewJob {
			f.dewDetails(&q)
		}
		c.acceptQuest(q.ID)
		for n := range q.Goal {
			s := f.woodStep(i, n)
			k := s.Correct
			if i == 16 && n == 1 {
				k = 2 - f.Marks[woodBatch]
			}
			pierChoice(c, s.Site, ":"+f.woodToken(i, n, k))
		}
		c.visit(q.NPC)
		c.claim(q.ID)
	}
	rings := f.secondToll.basin.Pale.Rings
	count := f.count(rings)
	pilotPaleStop(p, 1, 2-side, save)
	if f.count(rings) != count+2 {
		c.fail("missing preserved fruit")
	}
	pierChoice(c, woodHome, ":punt")
	pilotPaleStop(p, 2, 1-side, save)
	if f.count(rings) != count+1+side {
		c.fail("wrong bat bait cost")
	}
	c.t.Logf("Shipment %.1fs XP %d gain %d receipts %d margin %d kills %d low %d", f.Elapsed-start, f.Progress.XP, f.Progress.XP-xp, receipts()-prior, f.Progress.XP-f.rules.Levels[28], c.kills-kills, c.low)
	if c.f != f || f.level() < 29 || !f.done(paleCase) || c.wipes > 0 || f.Marks["pale:"+paleGlass] != 2 || f.Marks["pale:"+paleMate] != 2*side || f.Marks["pale:"+paleRush] != 2*side || c.kills-kills > 2+2*side || xp+receipts()-prior < f.rules.Levels[28] {
		c.fail("lost pale shipment")
	}
}

func pilotPaleStop(p *pilgrimage, i, choice int, save func(string)) {
	c, f := p.campaign, p.f
	j := f.secondToll.basin.Pale.Jobs[i]
	q := j.Quest
	c.acceptQuest(q.ID)
	for n, s := range j.Steps {
		mintGuide(p, q.ID, s.Site, true)
		if n == 2 || i == 2 && n == 1 {
			if i == 2 {
				save(fmt.Sprintf("fight%d", n))
			}
			c.approachQuest("use:" + s.Site)
			save(fmt.Sprintf("stage%d-%d", i, n))
		}
		c.visit(s.Site)
		k := s.Correct
		if i < 2 && n == 2 || i == 2 && n == 1 {
			k = choice
		}
		if s.Retry != "" {
			replyPier(c, s.Site, fmt.Sprintf(":pale:%d:%d:%d", i, n, 1-k))
			if f.progress(q) != n {
				c.fail("credited wrong pale clue")
			}
		}
		action := fmt.Sprintf(":pale:%d:%d:%d", i, n, k)
		replyPier(c, s.Site, action)
		c.turn("reply:toll:" + s.Site + action)
		if f.progress(q) != n+1 {
			c.fail("lost shipment at " + s.Site)
		}
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	c.t.Logf("Pale %s at %d XP", q.ID, f.Progress.XP)
}

func TestPaleShipmentGates(t *testing.T) {
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	base, err := g.newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(base.secondToll.basin.Pale.Jobs) != 0 || base.foe(paleMate) != nil {
		t.Fatal("shipment in the level 20 trial")
	}
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.basin.Pale
	for i, id := range []string{"shelf_pale", "wood_pale"} {
		q := d.Jobs[i].Quest
		site := d.Jobs[i].Steps[2].Site
		f.questItem("accepted:"+id, 1)
		f.Marks[q.Event] = 2
		if j, _, _ := f.paleStep(site); j != -1 {
			t.Fatal("skipped prior hand-in")
		}
		f.Marks["done:"+q.After] = 1
		action := fmt.Sprintf("pale:%d:2:", i)
		f.paleReply(site, action+"2")
		if f.progress(q) != 2 {
			t.Fatal("unearned support")
		}
		for _, lead := range [][]string{{"shelf_whistle", "shelf_trim"}, {"wood_basket", "wood_dew", "wood_lamp"}}[i] {
			f.Marks["done:"+lead] = 1
			_, _, s := f.paleStep(site)
			if len(s.Choices) != 3 {
				t.Fatal("no aid from " + lead)
			}
			delete(f.Marks, "done:"+lead)
		}
		f.paleReply(site, action+"0")
		if f.progress(q) != 3 {
			t.Fatal("base path locked")
		}
	}
	if f.paleRisk() || f.Marks[palePip] != 1 || f.Marks[paleFruit] != 1 {
		t.Fatal("unsafe dark passage")
	}
	f.Marks[palePip] = 2
	if !f.paleRisk() {
		t.Fatal("missing cost of recovering file")
	}
	f.Marks["done:wood_pale"] = 1
	f.Marks["accepted:"+paleCase] = 1
	f.Marks[d.Jobs[2].Quest.Event] = 1
	f.setCount(d.Rings, 0)
	trough := d.Jobs[2].Steps[1].Site
	f.paleReply(trough, "pale:2:1:1")
	if f.progress(d.Jobs[2].Quest) != 1 || !f.paleDormant(paleMate) {
		t.Fatal("diverted without bait")
	}
	f.paleReply(trough, "pale:2:1:0")
	if f.paleDormant(paleGlass) || f.paleDormant(paleMate) {
		t.Fatal("no pair")
	}
	f.Marks["pale:"+paleGlass] = 2
	f.paleReply(d.Jobs[2].Steps[2].Site, "pale:2:2:0")
	if f.progress(d.Jobs[2].Quest) != 2 {
		t.Fatal("skipped mate")
	}
}
