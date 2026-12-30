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
