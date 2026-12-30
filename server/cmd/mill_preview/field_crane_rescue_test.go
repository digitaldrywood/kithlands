package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func saveCrane(c *campaign, name string) {
	if dir := os.Getenv("KITHLANDS_CRANE_SAVES"); dir != "" {
		path := filepath.Join(dir, name+".json")
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			c.t.Fatal("existing proof", path)
		}
		if err := c.f.save(path); err != nil {
			c.t.Fatal(err)
		}
	}
}

func TestEarnedCrane(t *testing.T) {
	root := os.Getenv("KITHLANDS_CRANE_REPLAY")
	if root == "" {
		t.Skip("needs earned Mint arrivals at the Crane house")
	}
	dir := trialBandDir(t)
	for _, name := range []string{"auto", "solo"} {
		for _, mode := range []string{"cook", "water", "dry", "supplied", "idle"} {
			if name == "solo" && mode == "idle" {
				continue
			}
			t.Run(name+"-"+mode, func(t *testing.T) {
				path := filepath.Join(root, name+"-offer.json")
				var p *pilgrimage
				if name == "solo" {
					p = soloMintRoad(t, path, dir)
				} else {
					p, _ = earnedDrillFrom(t, dir, path, mode)
				}
				c := p.campaign
				f := c.f
				q := f.secondToll.shoals.Jobs[11].Quest
				if !f.near(f.craneHouse()) || f.progress(q) != 2 || f.Marks[craneOutcome] != 0 {
					t.Fatal("expected a waiting crane crew")
				}
				c.pressure = &partyPressure{}
				c.provisioned = false
				c.companionsOnly = mode == "idle"
				k := map[string]int{"cook": 0, "water": 1, "dry": 2, "supplied": 3, "idle": 2}[mode]
				item := f.secondToll.shoals.Canvas.Item
				supply, xp, gold := f.count(item), f.Progress.XP, f.Gold
				if k == 3 {
					supply--
				}
				start := f.Elapsed
				s := f.shoalStep(11, 2)
				pierChoice(c, s.Site, ":"+f.shoalAnswer(11, 2, k, s))
				if !c.v.Combat || f.count(item) != supply || f.progress(q) != 3 {
					c.fail("failed rescue start")
				}
				saveCrane(c, name+"-"+mode+"-attack")
				for n := 0; n < 660 && c.v.Combat && c.wipes == 0; n++ {
					c.fight()
				}
				t.Logf("Crane %s %s %.1fs damage %d min HP %d%% mana %.1f downs %d wipes %d saved %d", name, mode, f.Elapsed-start, c.pressure.damage, c.pressure.low, c.pressure.mana, c.downs, c.wipes, f.Marks[craneOutcome])
				if f.Marks[craneAttack] != 0 || f.count(item) != supply || f.Progress.XP != xp || f.Gold != gold {
					c.fail("unresolved rescue or unearned drops")
				}
				if mode == "idle" || name == "solo" && mode == "dry" && f.Marks[craneOutcome] == 4 {
					return
				}
				if f.Marks[craneOutcome] != min(k+1, 3) || c.wipes != 0 {
					c.fail("lost the crew")
				}
				c.visit(q.NPC)
				c.claim(q.ID)
				if !f.done(q.ID) {
					c.fail("blocked landing")
				}
				d := f.secondToll.shoals.Lightship.fishing
				c.visit(d.Smokehouse)
				saveCrane(c, name+"-"+mode+"-share")
				replyPier(c, d.Smokehouse, ":crane")
				if f.Marks[craneServed] != 1 || k >= 2 && f.PackedMeal != d.Smoking.Meals[0] {
					c.fail("missing crew share")
				}
			})
		}
	}
}

func TestCraneRescue(t *testing.T) {
	f := fresh(t)
	for _, p := range f.world.Patrols {
		if craneBit(p.ID) != 0 {
			t.Fatal("trial sentry in regular game")
		}
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"retreat", "wipe", "promised", "old", "staggered", "paired", "parcel", "hook"} {
		t.Run(mode, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "crane.json")}
			trialCheckpoint(p, dir)
			f = p.f
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			d := &f.secondToll.shoals
			q := d.Jobs[11].Quest
			site := f.craneHouse()
			f.questItem("done:"+diveFinal, 1)
			for _, j := range d.Jobs[:10] {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(provingReceipt, 1)
			f.questItem(q.Event, 2)
			f.warpInFormation(site.point)
			f.setCount(d.Canvas.Item, 1)
			if f.foe(craneGuard) != nil || f.foe(craneArcher) != nil {
				t.Fatal("sentries appeared before committing")
			}
			if mode == "hook" {
				if !strings.Contains(f.shoalStep(11, 2).Line, d.Crane.Hook) {
					t.Fatal("missing crew warning")
				}
				f.shoalReply(site.ID, "2:0:0")
				idx, e := f.liveFoe(craneGuard)
				if e == nil {
					t.Fatal("no hookman")
				}
				patrol := f.currentPatrol(idx)
				r := patrol.FollowUp
				e.Threat = [3]float64{}
				e.Threat[tank] = 5
				if f.returnCraneHook(e, r) {
					t.Fatal("lone attacker drew a counter")
				}
				f.Members[tank] = site.point
				f.Members[healer] = point{X: site.X + 2, Z: site.Z}
				e.Threat[healer] = 1
				f.Marks[craneOutcome] = 3
				if f.returnCraneHook(e, r) {
					t.Fatal("extra counter in double rescue")
				}
				f.Marks[craneOutcome] = 1
				if !f.returnCraneHook(e, r) || e.AOEX != f.Members[healer].X || e.Remaining != r.Windup || f.stopCast(e) != r.Name || e.Remaining > 0 {
					t.Fatal("rear hook could not be read or interrupted")
				}
				for _, shield := range []float64{5, 0} {
					f.Shield = shield
					f.markCast(e, patrol.Opener.Name, patrol.Opener.Windup, patrol.Opener.Radius, point{X: site.X - 6, Z: site.Z})
					e.Remaining = .05
					f.advanceFoe(idx, .1)
					if e.Cast != r.Name || e.AOEX != f.Members[healer].X || e.Remaining != r.Windup {
						t.Fatal("missed sweep did not turn on rear", e.Cast, e.Status)
					}
					f.Members[tank] = point{X: site.X - 2, Z: site.Z}
					e.Remaining = .05
					f.advanceFoe(idx, .1)
					if f.Cooldowns["wound:"+f.Lineup[tank]] > 0 || (f.Cooldowns["wound:"+f.Lineup[healer]] > 0) != (shield == 0) {
						t.Fatal("sidestep, guard or wound failed", shield, f.Cooldowns)
					}
					f.Members[tank] = site.point
				}
				return
			}
			if mode == "promised" {
				f.memories = append(f.memories, questDef{ID: "pending_ration", Item: d.Canvas.Item, Goal: 1})
				f.questItem("accepted:pending_ration", 1)
				f.shoalReply(site.ID, "2:3:0")
				if f.count(d.Canvas.Item) != 1 || f.progress(q) != 2 || f.Marks[craneAttack] != 0 || len(f.shoalStep(11, 2).Choices) != 3 {
					t.Fatal("spent promised ration")
				}
				return
			}
			if mode == "old" {
				f.questItem(q.Event, 1)
				trialCheckpoint(p, dir)
				f = p.f
				f.shoalReply(site.ID, "2:2:0")
				if f.Marks[craneAttack] != 0 || f.craneReport() != "" {
					t.Fatal("reopened delivered shipment")
				}
				p.visit(q.NPC)
				p.claim(q.ID)
				return
			}
			if mode == "parcel" {
				f.Marks[mintParcel] = craneParcel
				f.setCount(d.Canvas.Item, 0)
				trialCheckpoint(p, dir)
				f = p.f
				if got := f.shoalStep(11, 2).Choices; len(got) != 4 || got[3] != f.secondToll.mint.Board.Use[0] {
					t.Fatal("delivery missing", got)
				}
			}
			paid := mode == "parcel" || mode == "staggered" || mode == "retreat"
			action := "2:2:0"
			mask, stock := 3, 1
			if paid {
				action = "2:3:0"
				mask, stock = 5, 0
			}
			f.shoalReply(site.ID, action)
			f.shoalReply(site.ID, action)
			trialCheckpoint(p, dir)
			f = p.f
			if mode == "parcel" && f.Marks[mintParcel] != spentParcel {
				t.Fatal("unspent delivery")
			}
			if !p.v.Combat || f.Marks[craneAttack] != mask || f.count(d.Canvas.Item) != stock || f.progress(q) != 3 || f.foe(craneGuard) == nil || (f.foe(craneArcher) == nil) != paid {
				t.Fatal("bad crane reload", f.craneReport(), p.v.Combat)
			}
			if mode == "wipe" {
				f.graveyards = true
				e := f.foe(craneGuard)
				for range f.Progress.Size {
					f.hurt(e, f.Leader, 5000, true)
				}
				if !f.departed() {
					t.Fatal("expected party wipe")
				}
				p.tick("recovery:release")
				p.tick("recovery:revive")
			} else if mode == "retreat" {
				for n := 0; n < 48 && f.Marks[craneAttack] != 0; n++ {
					p.input(fieldCommand{DX: -1})
				}
				p.tick("")
			} else {
				for n := 0; n < 680 && p.v.Combat; n++ {
					p.fight()
				}
			}
			want := 3
			if mode == "retreat" || mode == "wipe" {
				want = 4
			}
			if f.Marks[craneOutcome] != want || f.Marks[craneAttack] != 0 || f.foe(craneGuard) != nil || f.foe(craneArcher) != nil || f.count(d.Canvas.Item) != stock {
				t.Fatal("bad rescue result", f.anchor(), f.Marks[craneOutcome], f.Marks[craneAttack], p.v.Message)
			}
			trialCheckpoint(p, dir)
			f = p.f
			p.visit(q.NPC)
			p.claim(q.ID)
			f.shoalReply(site.ID, action)
			if !f.done(q.ID) || f.Marks[craneAttack] != 0 || f.Marks[craneOutcome] != want || f.craneReport() != d.Crane.Results[want-1] {
				t.Fatal("lost or repeated rescue")
			}
			counter := f.secondToll.shoals.Lightship.fishing
			f.warpInFormation(f.place(counter.Smokehouse).point)
			if want == 4 {
				f.serveCrane(counter)
				if f.PackedMeal != "" || f.Marks[craneServed] != 0 {
					t.Fatal("reward after abandoning crew")
				}
				return
			}
			f.PackedMeal = counter.Smoking.Meals[1]
			f.serveCrane(counter)
			if f.PackedMeal != counter.Smoking.Meals[1] || f.Marks[craneServed] != 0 {
				t.Fatal("overwrote packed meal")
			}
			f.serveMeal(f.PackedMeal)
			f.serveCrane(counter)
			if f.PackedMeal != counter.Smoking.Meals[0] || f.Marks[craneServed] != 1 {
				t.Fatal("missing crew supper")
			}
			f.serveMeal(f.PackedMeal)
			trialCheckpoint(p, dir)
			f = p.f
			f.serveCrane(f.secondToll.shoals.Lightship.fishing)
			if f.PackedMeal != "" || f.Marks[craneServed] != 1 {
				t.Fatal("duplicate meal")
			}
		})
	}
}
