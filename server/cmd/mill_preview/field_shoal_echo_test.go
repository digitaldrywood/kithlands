package main

import (
	"os"
	"path/filepath"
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
