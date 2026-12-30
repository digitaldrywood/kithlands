package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedBellCrossing(t *testing.T) {
	root := os.Getenv("KITHLANDS_BELL_MINT")
	if root == "" {
		t.Skip("needs solo and trio Mint saves")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := earnedDrillWithGame(t, trialGame20(t), dir, filepath.Join(root, name+"183.json"), name)
			p.continuous, p.provisioned, p.budget = true, true, &journeyBudget{}
			pilotShoalRoute(p, dir, i, nil, "", "shoal_pitch")
			if !p.f.done("shoal_call") || p.wipes != 0 || p.f.Marks[falseBell] != 4 || p.f.Marks[bellHand] != 1-i {
				p.fail("failed signal crossing")
			}
			if g, err := trialGame20(t).newField(dir, p.path); err != nil || !g.done("shoal_call") {
				t.Fatal("signal save", err)
			}
		})
	}
}

func TestEchoChoices(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"short", "hire", "fight", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[15])
			f.rest(&f.Progress)
			d := &f.secondToll.shoals
			q := d.Jobs[5].Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			if mode == "legacy" {
				f.questItem(q.Event, 1)
				f.questItem(shoalSignal, 1)
				if f.shoalStep(5, 1).Site != d.Jobs[5].Steps[1].Site || !f.echoDormant("echoquay_pull") {
					t.Fatal("old ferry blocked")
				}
				return
			}
			beacon := f.shoalStep(5, 0).Site
			f.Gold = d.Echo.Price
			f.shoalReply(beacon, "0:1:0")
			if f.Gold != d.Echo.Price || f.Marks[falseBell] != 0 {
				t.Fatal("remote hiring")
			}
			f.warp(f.place(beacon).point)
			if mode == "short" {
				f.Gold--
				f.shoalReply(beacon, "0:1:0")
				if f.Gold != d.Echo.Price-1 || f.Marks[falseBell] != 0 {
					t.Fatal("overdrawn")
				}
			}
			choice := "0:0:0"
			if mode == "hire" {
				choice = "0:1:0"
			}
			f.shoalReply(beacon, choice)
			f.shoalReply(beacon, choice)
			if f.Marks[falseBell] != 1 || (f.Gold == 0) != (mode == "hire") {
				t.Fatal("wages", f.Gold, f.Marks[falseBell])
			}
			for _, s := range d.Echo.Stops {
				f.warp(f.place(s.Site).point)
				f.shoalReply(s.Site, "0:0:0")
				if f.bellStop() == nil || f.bellStop().Site != s.Site {
					t.Fatal("passed live guards")
				}
				for _, id := range s.Enemies {
					e := f.foe(id)
					if id == "echoquay_dog" && mode == "hire" {
						if e != nil && e.HP > 0 {
							t.Fatal("mastiff on the pier")
						}
						continue
					}
					if e == nil || e.HP <= 0 {
						t.Fatal("missing enemy", id)
					}
					f.hit(e, tank, e.HP, "link")
				}
				f.shoalReply(s.Site, "0:0:0")
			}
			if f.progress(q) != 1 || f.bellStop() != nil {
				t.Fatal("bell still blocked", f.progress(q))
			}
		})
	}
}

func TestBellWire(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[15])
	f.rest(&f.Progress)
	d := &f.secondToll.shoals
	q := d.Jobs[5].Quest
	f.questItem("accepted:shoal_salt", 1)
	j, slug := f.liveFoe(shaleSlug)
	p := f.currentPatrol(j)
	f.warp(slug.add(point{X: 1}))
	f.wireImpact(slug, p, p.Opener.Name, 1)
	if f.Marks[bellCharge] != 0 {
		t.Fatal("pin did not protect the wire")
	}
	f.warp(slug.add(point{X: 5}))
	f.wireImpact(slug, p, p.Opener.Name, 0)
	if !f.wireLive(bankOoze) || f.wireLive(shaleSlug) {
		t.Fatal("uncontained brine did not carry forward")
	}
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	beacon := f.shoalStep(5, 0)
	if !strings.Contains(beacon.Line, d.Echo.Wire.Next) {
		t.Fatal("wire warning missing before commitment", beacon.Line)
	}
	f.warp(f.place(beacon.Site).point)
	f.shoalReply(beacon.Site, "0:0:0")
	i, e := f.liveFoe(wirePuller)
	f.warp(e.add(point{X: 2}))
	e.Chasing = true
	e.Hits = 2
	f.Target = e.ID
	if !f.startWire(e) {
		t.Fatal("live wire ignored")
	}
	path := filepath.Join(t.TempDir(), "charge.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"interrupt", "dodge", "stand"} {
		t.Run(action, func(t *testing.T) {
			f, err := testGame(t).newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			e := &f.Foes[i]
			v := f.frame(false)
			w := d.Echo.Wire
			hint := v.Enemies[i]
			loss := v.Party[tank].ImpactDamage
			if loss <= 0 || !hint.PriorityWarning || !strings.Contains(hint.CastWarning, f.impactName(tank)) || e.Cast != w.Strike.Name {
				t.Fatal("lost shock on reload", hint.CastWarning, e.Cast, loss)
			}
			hp := f.Progress.HP[tank]
			if action == "interrupt" {
				f.stopCast(e)
			} else {
				if action == "dodge" {
					f.Members[tank].X += 4
				}
				f.advanceFoe(i, e.Remaining+.01)
			}
			if action != "stand" {
				if f.Progress.HP[tank] != hp || f.Marks[bellCharge] != 0 {
					t.Fatal("counter failed", f.Progress.HP[tank], f.Marks[bellCharge])
				}
				return
			}
			if hp-f.Progress.HP[tank] != loss || e.Cast != f.currentPatrol(i).Opener.Name || !f.wireLive(hookWatch) {
				t.Fatal("forecast or follow-up mismatch", hp-f.Progress.HP[tank], loss, e.Cast)
			}
			f.hit(e, tank, e.HP, "link")
			s := f.shoalStep(5, 0)
			f.warp(f.place(s.Site).point)
			if len(s.Choices) != 2 || s.Choices[0] != w.Risk {
				t.Fatal("no grounding choice", s.Choices)
			}
			key := f.shoalAnswer(5, 0, 1, s)
			f.Gold = w.Cost - 1
			f.shoalReply(s.Site, key)
			if f.Gold != w.Cost-1 || f.Progress.Message != w.Short || f.Marks[falseBell] != 1 {
				t.Fatal("short payment", f.Progress.Message)
			}
			f.Gold = w.Cost * 2
			f.shoalReply(s.Site, key)
			f.shoalReply(s.Site, key)
			if f.Gold != w.Cost || f.Marks[bellCharge] != 0 || f.Marks[bellHand] != 0 || f.Marks[falseBell] != 2 {
				t.Fatal("grounding fee or progression", f.Gold, f.Marks[falseBell])
			}
		})
	}
}

func TestEarnedNetty(t *testing.T) {
	root := os.Getenv("KITHLANDS_NETTY")
	if root == "" {
		t.Skip("set KITHLANDS_NETTY to the solo lantern, loft and well saves")
	}
	dir := trialBandDir(t)
	for i, name := range []string{"offer", "loft", "well"} {
		t.Run(name, func(t *testing.T) {
			p := soloMintRoad(t, filepath.Join(root, name+".json"), dir)
			c := p.campaign
			d := &c.f.secondToll.shoals
			if i == 0 {
				c.visit(d.Jobs[5].Steps[0].Site)
				a := c.v.Council
				if a == nil || len(a.Replies) != 2 || !strings.Contains(a.Clue, "loft hound") || !strings.Contains(a.Clue, "east scales") || !strings.Contains(a.Replies[1].Label, "Voss") {
					t.Fatal("unclear hire", a)
				}
				before := c.f.Gold
				c.turn("reply:" + a.Replies[1].ID)
				if c.f.Gold != before-d.Echo.Price || c.f.Marks[bellHand] != 1 {
					t.Fatal("wrong fee")
				}
				return
			}
			step := d.Echo.Stops[i-1]
			c.visit(step.Site)
			bunk := c.f.shoalGrave(c.f.anchor())
			if a := c.v.Council; a == nil || !strings.Contains(a.Clue, bunk.Name) || bunk.ID != "shoal_shale_cot" || c.f.Marks[bellHand] != 1 {
				t.Fatal("missing field advice", a)
			}
			if i == 1 {
				c.visit(bunk.ID)
				if c.v.Party[0].HP != c.v.Party[0].MaxHP {
					t.Fatal("bunk failed")
				}
			} else {
				c.turn("consume:midsummer_pike")
				for range 9 {
					c.turn("")
				}
			}
			c.visit(step.Site)
			a := c.v.Council
			if a == nil || len(a.Replies) == 0 || strings.Contains(a.Clue, bunk.Name) {
				t.Fatal("stale recovery advice", a)
			}
			c.turn("reply:" + a.Replies[0].ID)
			next := d.Echo.Stops[i]
			c.visit(next.Site)
			if c.wipes != 0 || c.f.Marks["down:"+next.Enemies[0]] == 0 || !c.f.echoDormant("echoquay_dog") {
				t.Fatal("guards", c.v.Message)
			}
			t.Logf("%s recovered, %d HP after fight", name, c.v.Party[0].HP)
		})
	}
}

func TestRainCell(t *testing.T) {
	dir := trialBandDir(t)
	c := &campaign{t: t, f: marchingTrio(t), low: 100}
	c.f.openSchool()
	c.f.awardXP(c.f.rules.Levels[14] - c.f.Progress.XP)
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "cell.json")}
	trialCheckpoint(p, dir)
	f := c.f
	f.awardXP(f.rules.Levels[15] - f.Progress.XP)
	f.rest(&f.Progress)
	q := f.secondToll.shoals.Jobs[5].Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(falseBell, 2)
	r := f.secondToll.shoals.Echo.Cell
	site := f.bellStop().Site
	f.warpInFormation(f.place(site).point)
	f.shoalReply(site, "grate")
	if f.Marks[openCell] != 0 {
		t.Fatal("bypassed lookout")
	}
	f.questItem("down:"+hookWatch, 1)
	f.questItem(bellCharge, 4)
	f.warpInFormation(f.place(f.secondToll.shoals.Echo.Stops[0].Site).point)
	f.shoalReply(site, "grate")
	if f.Marks[openCell] != 0 {
		t.Fatal("opened remotely")
	}
	f.warpInFormation(f.place(site).point)
	f.shoalReply(site, "grate")
	if f.Marks[openCell] != 1 || f.Marks[bellCharge] != 0 {
		t.Fatal("grate did not ground the wire")
	}
	for _, id := range r.Guards {
		trialCheckpoint(p, dir)
		f = c.f
		f.shoalReply(site, "0:0:0")
		if f.Marks[falseBell] != 2 || f.shoalStep(5, 0).Task != r.Alarm {
			t.Fatal("walked past guards")
		}
		e := f.foe(id)
		if e == nil {
			t.Fatal("missing guard", id)
		}
		f.hit(e, tank, e.HP, "link")
		f.shoalReply(site, "grate")
		if f.Marks[openCell] != 1 || !f.echoDormant(id) {
			t.Fatal("repeat rescue", id)
		}
	}
	f.shoalReply(site, "0:0:0")
	trialCheckpoint(p, dir)
	f = c.f
	i, e := f.liveFoe(ferryman)
	if e == nil || f.Marks[falseBell] != 3 {
		t.Fatal("missing ferryman")
	}
	a := f.currentPatrol(i).Opener
	b := f.world.Patrols[i].Opener
	if a.WoundOnHit || a.Impact != r.Impact || a.Warning != r.Warning || !b.WoundOnHit || b.Impact <= a.Impact {
		t.Fatal("mallet unchanged or leaked", a, b)
	}
	f.questItem(q.Event, q.Goal)
	for _, entry := range f.shoalBook(nil) {
		if entry.ID == q.ID && strings.Contains(entry.ReadyLine, r.Home) && strings.Contains(entry.Coda, r.Record) {
			return
		}
	}
	t.Fatal("Den forgot the rescue")
}

func TestEarnedRainCell(t *testing.T) {
	root := os.Getenv("KITHLANDS_WELL_SAVES")
	if root == "" {
		t.Skip("requires earned solo and party rain well saves")
	}
	dir := trialBandDir(t)
	for _, size := range []string{"1", "3"} {
		for _, route := range []string{"direct", "rescue"} {
			t.Run(size+route, func(t *testing.T) {
				p, save := earnedDrillWithGame(t, trialGame20(t), dir, filepath.Join(root, size+"-stop1.json"), size+route)
				c := p.campaign
				site := c.f.bellStop().Site
				start := c.f.Elapsed
				if route == "rescue" {
					pilotRainCell(c, site, save)
				}
				pierChoice(c, site, ":0:0:0")
				if c.f.Marks[falseBell] != 3 {
					c.fail("no scales")
				}
				c.visit(c.f.bellStop().Site)
				if c.wipes != 0 || c.f.Marks["down:"+ferryman] == 0 {
					c.fail("lost to Voss")
				}
				t.Logf("Well to scales %.1fs, %d kills, %d%% low HP", c.f.Elapsed-start, c.kills, c.low)
				replyPier(c, c.f.bellStop().Site, ":0:0:0")
				tone := int(c.f.Seed & 1)
				for beat := range 3 {
					s := c.f.shoalStep(5, 1)
					pierChoice(c, s.Site, ":"+c.f.shoalAnswer(5, 1, tone^(beat%2), s))
				}
				s := c.f.shoalStep(5, 2)
				pierChoice(c, s.Site, ":"+c.f.shoalAnswer(5, 2, s.Correct, s))
				q := c.f.secondToll.shoals.Jobs[5].Quest
				c.visit(q.NPC)
				save("home")
				p.turnInFitting(q, 0)
				trialCheckpoint(p, dir)
				if !p.f.done(q.ID) || (p.f.Marks[openCell] > 0) != (route == "rescue") || p.wipes != 0 {
					c.fail("lost Den's outcome")
				}

			})
		}
	}
}

func pilotRainCell(c *campaign, site string, save func(string)) {
	pierChoice(c, site, ":grate")
	save("alarm")
	for range 300 {
		if c.f.shoalStep(5, 0).Task == c.f.secondToll.shoals.Echo.Cell.Clear {
			break
		}
		c.fight()
	}
	if c.f.Marks[openCell] != 1 || c.f.shoalStep(5, 0).Task != c.f.secondToll.shoals.Echo.Cell.Clear {
		c.fail("grate blocked")
	}
	save("free")
}
