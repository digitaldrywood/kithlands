package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestEarnedMuster(t *testing.T) {
	root := os.Getenv("KITHLANDS_CIRCUIT_DIR")
	if root == "" {
		t.Skip("Set KITHLANDS_CIRCUIT_DIR to earned Yard and Drydock checkpoints")
	}
	dir := trialBandDir(t)
	for _, area := range []string{"yard", "ship"} {
		for _, mode := range []string{"default", "ordered", "manual", "passive", "healer", "ranged"} {
			t.Run(area+"-"+mode, func(t *testing.T) {
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(dir, filepath.Join(root, area+"-trio.json"))
				if err != nil {
					t.Fatal(err)
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true}
				d := f.secondToll.coal.Yard.Muster
				if area == "ship" {
					d = f.secondToll.shoals.Muster
				}
				for range 3 {
					c.visit(d.Site)
					if c.v.Council == nil {
						c.fail("missing muster")
					}
					if slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return a.ID == "toll:"+d.Site+":muster" }) {
						break
					}
					t.Log(c.v.Council.Clue)
					for range 250 {
						if c.v.Combat {
							c.fight()
						} else {
							c.tick("")
						}
					}
				}
				handoff := mode == "healer" || mode == "ranged"
				formation := "wedge"
				if mode == "ordered" || mode == "manual" || handoff {
					formation = "spread"
				}
				c.input(fieldCommand{Formation: formation})
				c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[0], Switch: "auto"}})
				for _, i := range []int{1, 2} {
					c.input(fieldCommand{Order: &fieldOrder{Mode: "use_profile", Hero: f.Lineup[i]}})
					if mode == "ordered" || mode == "manual" || handoff {
						prof := f.profilePair(i).Normal
						prof.Evade = true
						c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[i], Slot: "normal", Profile: &prof}})
					}
				}
				c.companionsOnly = mode == "passive"
				c.dodgeWarnings = mode == "manual" || handoff
				c.low = 100
				c.patrolCasts, c.patrolStops, c.patrolImpacts = map[string]int{}, map[string]int{}, map[string]int{}
				if mode == "manual" {
					yardProof(t, f, "pair-"+area+".json")
				}
				start, hp, kills, downs, xp := f.Elapsed, f.Progress.HP, c.kills, c.downs, f.Progress.XP
				pierChoice(c, d.Site, ":muster")
				if !c.v.Combat {
					c.fail("did not draw patrol")
				}
				for tick := range 1100 {
					if !c.v.Combat || c.wipes > 0 {
						break
					}
					if handoff && tick == 14 {
						leader := healer
						if mode == "ranged" {
							leader = 1
						}
						c.input(fieldCommand{Leader: &leader})
						if f.Leader != leader {
							c.fail("handoff refused")
						}
					}
					c.fight()
				}
				t.Logf("MUSTER %s %s %.1fs %d wins +%d XP hp %v→%v low %d%% mana %.1f downs %d wipes %d casts %v stopped %v hits %v", area, mode, f.Elapsed-start, c.kills-kills, f.Progress.XP-xp, hp, f.Progress.HP, c.low, f.Mana[2], c.downs-downs, c.wipes, c.patrolCasts, c.patrolStops, c.patrolImpacts)
				if c.v.Combat || len(c.patrolCasts) < 2 {
					c.fail("unresolved or missing calls")
				}
				if mode == "passive" {
					if c.downs == downs && c.wipes == 0 {
						c.fail("ignored both warnings without consequence")
					}
					return
				}
				if c.kills-kills != 2 || c.downs != downs || c.wipes != 0 || f.Marks["muster:"+d.Site] != 1 {
					c.fail("pair not cleared intact")
				}
				if mode == "manual" {
					p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "cleared.json")}
					trialCheckpoint(p, dir)
					if c.f.musterAt(d.Site) != nil {
						c.fail("challenge paid twice")
					}
					takeMusterPrize(c, d)
				}
			})
		}
	}
}

func takeMusterPrize(c *campaign, d patrolMuster) {
	c.t.Helper()
	start := c.f.count(d.Prize)
	for _, pile := range c.f.Drops {
		if !slices.ContainsFunc(pile.Items, func(m fieldItem) bool { return m.ID == d.Prize && m.Quantity == 2 }) {
			continue
		}
		c.turn("approach-loot:" + pile.ID)
		for range 100 {
			if c.f.lootWalk == nil {
				break
			}
			c.tick("")
		}
		c.turn("loot:" + pile.ID + ":all")
		c.turn("loot:" + pile.ID + ":all")
		if c.f.count(d.Prize) != start+2 {
			c.fail("lost or repeated supplies " + d.Prize)
		}
		return
	}
	c.fail("no paired reward")
}

func TestMusterBoundaries(t *testing.T) {
	dir := trialBandDir(t)
	for _, yard := range []bool{true, false} {
		g := testGame(t)
		f, err := g.newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		d := f.secondToll.shoals.Muster
		if yard {
			d = f.secondToll.coal.Yard.Muster
		}
		f.awardXP(f.rules.Levels[d.Level-1])
		f.questItem("done:"+d.After, 1)
		f.warpInFormation(f.place(d.Site).point)
		site := f.place(d.Site)
		if f.pierCard(site) != nil {
			t.Fatal("solo ambush")
		}
		f.unlock("rook")
		if f.pierCard(site) != nil {
			t.Fatal("duo ambush")
		}
		f.unlock("mira")
		f.warpInFormation(site.point)
		f.rest(&f.Progress)
		f.step(fieldCommand{Init: true}, time.Unix(1, 0))
		if f.pierCard(site) == nil {
			t.Fatal("trio missing challenge")
		}
		f.visitToll(site)
		f.pierReply("reply:toll:" + d.Site + ":muster-later")
		if f.inBattle() {
			t.Fatal("declining started fight")
		}
		f.visitToll(site)
		f.pierReply("reply:toll:" + d.Site + ":muster")
		if !f.inBattle() {
			t.Fatal("no pull", f.detourHost, f.tollAvailable(), f.pierCard(site))
		}
		c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100}
		p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "challenge.json")}
		trialCheckpoint(p, dir)
		f = c.f
		for _, id := range d.Foes {
			if e := f.foe(id); e == nil || e.Muster != d.Site || !e.Chasing {
				t.Fatal("missing enemy after reload", id)
			}
		}
		if yard {
			i, e := f.liveFoe(d.Foes[1])
			if d.SecondDelay < 2 || e.Timer < 1 || !f.delayedMusterPatrol(e) {
				t.Fatal("lost second approach on reload")
			}
			initial := e.point
			f.advanceFoe(i, .5)
			if e.point != initial || e.Cast != "" {
				t.Fatal("second bird joined the first dive")
			}
			for range 110 {
				f.advanceFoe(i, .1)
				if liveBlast(e) {
					break
				}
			}
			if !liveBlast(e) || e.Cast != f.currentPatrol(i).Opener.Name {
				t.Fatal("missing delayed dive")
			}
		}
		f.hit(f.foe(d.Foes[0]), 0, 9999, "link")
		if f.Marks["muster:"+d.Site] != 0 {
			t.Fatal("first kill paid")
		}
		f.warpInFormation(site.add(point{Z: 11}))
		pulse(f, fieldCommand{})
		if f.inBattle() || f.Marks["muster:"+d.Site] != 0 {
			t.Fatal("retreat did not cancel")
		}
		if e := f.foe(d.Foes[1]); e != nil && e.Muster != "" {
			t.Fatal("escaped enemy still pays")
		}
	}
}

func TestFlourPenVolley(t *testing.T) {
	dir := trialBandDir(t)
	for _, dodge := range []bool{false, true} {
		g := testGame(t)
		f, err := g.newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		d := f.secondToll.shoals.Muster
		f.awardXP(f.rules.Levels[d.Level-1])
		f.questItem("done:"+d.After, 1)
		f.unlock("rook")
		f.unlock("mira")
		f.Leader = healer
		site := f.place(d.Site).point
		f.warpInFormation(site)
		f.rest(&f.Progress)
		f.step(fieldCommand{Init: true}, time.Unix(1, 0))
		i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == "shoal_gang" })
		if i < 0 {
			t.Fatal("missing shooter")
		}
		base := f.currentPatrol(i)
		if base.Opener.MusterVolley == "" || base.Opener.FollowOnBlock {
			t.Fatal("ordinary shot must be blockable")
		}
		f.beginMuster(d.Site)
		e := &f.Foes[i]
		f.Members[tank] = site.add(point{X: 4})
		f.Shield = 10
		for range 80 {
			f.advanceFoe(i, .1)
			if e.Remaining > 0 {
				break
			}
		}
		warning, _, _, _ := f.openingWarning(i, e, 1)
		if e.Cast != base.Opener.Name || warning != base.Opener.MusterVolley || e.AOEX != f.anchor().X || e.AOEZ != f.anchor().Z {
			t.Fatalf("expected leader warning, got %q at %v,%v for %v", warning, e.AOEX, e.AOEZ, f.anchor())
		}
		if dodge {
			f.warpInFormation(site.add(point{X: -7}))
		}
		f.advanceFoe(i, e.Remaining)
		if dodge && e.Stun <= 0 || !dodge && e.Cast != base.FollowUp.Name {
			t.Fatalf("dodge=%v cast=%q stun=%v", dodge, e.Cast, e.Stun)
		}
		e.disengage()
		if f.currentPatrol(i).Opener != base.Opener || base.Opener.FollowOnBlock {
			t.Fatal("muster changed ordinary patrol")
		}
	}
}
