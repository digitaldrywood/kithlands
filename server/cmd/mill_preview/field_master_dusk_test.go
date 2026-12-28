package main

import (
	"path/filepath"
	"testing"
)

func TestMasterDuskRoute(t *testing.T) {
	masterRoutes(t, "leech", []string{"rook", "vara", "sol"}, pilotDusk)
}

func pilotDusk(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "third_whistle_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	approach := point{-8, 36}
	c.input(fieldCommand{Go: true, point: approach})
	for range 700 {
		if f.anchor().dist(approach) < .5 {
			break
		}
		if c.v.Combat {
			c.fight()
			if !c.v.Combat {
				c.input(fieldCommand{Go: true, point: approach})
			}
		} else {
			c.tick("")
		}
	}
	for n, target := range []string{"glass_whistle", "glass_echo"} {
		c.t.Log("approach", target, f.anchor(), f.Progress.HP[0], f.Mana[0], c.v.Message)
		c.turn("engage:" + target)
		for range 140 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[0] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id {
				c.fight()
				continue
			}
			if liveBlast(e) && n == 0 {
				if f.anchor().dist(point{X: .4, Z: 36}) > .4 && len(f.path) == 0 {
					c.input(fieldCommand{Go: true, point: point{X: .4, Z: 36}})
				} else {
					c.tick("")
				}
			} else if n == 1 && liveBlast(e) && f.Shield == 0 {
				c.turn("guard")
			} else if len(f.path) == 0 && e.dist(f.anchor()) > 2.3 {
				c.tick("engage:" + target)
			} else {
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned voice " + target)
		}
	}
	c.visit("warden")
	c.claim(id)
	c.visit("camp")
	v := f.masteryView(home).Talents.Stance
	if v == nil || v.Switch == "" || v.Chosen {
		c.fail("no alternate stance")
	}
	c.tick(v.Switch)
	c.t.Logf("CL03.3 %s elapsed=%.1f encounters=%d low=%d", home, f.Elapsed-start, c.encounters, c.low)
}

func TestMasterDuskHeal(t *testing.T) {
	g := testGame(t)
	dir := trialBandDir(t)
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rook", "mira", "sol"} {
		f.unlock(id)
	}
	f.openSchool()
	f.changeClass("sol:leech")
	f.swap("sol")
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	d, q := f.masterDrill("sol")
	if d == nil || d.Class != "leech" || f.Lineup[0] != "sol" {
		t.Fatal("missing Dusk Knight", f.Lineup, f.Progress.Message)
	}
	f.questItem("done:"+q.ID, 1)
	v := f.learnedDrill("sol")
	if v == nil || v.Switch == "" {
		t.Fatal("missing stance")
	}
	e := &f.Foes[0]
	initial, _ := f.projectAttack(tank, e, f.eclipsePower(), "slash")
	f.chooseMastery(v.Switch[len("mastery:"):])
	damage, _ := f.projectAttack(tank, e, f.eclipsePower(), "slash")
	if damage != (initial*75+50)/100 {
		t.Fatal("no damage trade", initial, damage)
	}
	f.Progress.HP[0] = 20
	e.point = f.anchor()
	e.HP, e.MaxHP = 400, 400
	f.castSlash(e)
	if e.HP != 400-damage || f.Dusk == nil || f.Dusk.Left != 2 || f.Dusk.Amount != (damage+1)/3 {
		t.Fatal("wrong eclipse", damage, e.HP, f.Dusk)
	}
	f.duskTick(.75)
	path := filepath.Join(t.TempDir(), "dusk.json")
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Dusk == nil || f.Dusk.Left != 1.25 {
		t.Fatal("lost timer", f.Dusk)
	}
	f.Cooldowns["disease:sol"] = 4
	hp := f.Progress.HP[0]
	want := f.afterWound(tank, f.Dusk.Amount)
	var party impactParty
	party.previewDusk(f, 1)
	if party[0].recovered != 0 {
		t.Fatal("early forecast")
	}
	party.previewDusk(f, 1.3)
	party.previewDusk(f, 3)
	if party[0].recovered != want {
		t.Fatal("wrong forecast", party[0].recovered, want)
	}
	f.duskTick(1)
	if f.Progress.HP[0] != hp {
		t.Fatal("early heal")
	}
	f.duskTick(.25)
	if f.Dusk != nil || f.Progress.HP[0] != hp+want || f.healingPause() > 0 {
		t.Fatal("wrong delayed drain", f.Dusk, hp, f.Progress.HP[0], want)
	}
	f.Dusk = &duskHeal{Hero: "alden", Left: .1, Amount: 10}
	f.duskTick(.1)
	if f.Dusk != nil || f.Progress.HP[0] != hp+want {
		t.Fatal("transferred to different hero")
	}
}

func TestMasterDrillTrio(t *testing.T) {
	dir := trialBandDir(t)
	for _, trial := range []struct {
		id, class string
		run       func(*campaign)
	}{
		{"alden", "cleave", pilotGangplank}, {"brin", "ward", pilotTwins}, {"sol", "leech", pilotDusk}, {"kest", "anchor", pilotBreakout},
		{"rook", "flame", pilotAsh}, {"kest", "chain", pilotScouts}, {"vara", "frost", pilotSkate}, {"brin", "song", pilotSong},
		{"mira", "spring", pilotDivers}, {"fenn", "barrier", pilotAxle}, {"oren", "bloom", pilotSled}, {"sol", "oath", pilotWitness},
	} {
		t.Run(trial.class, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"rook", "mira", trial.id} {
				f.unlock(id)
			}
			f.openSchool()
			f.changeClass(trial.id + ":" + trial.class)
			f.swap(trial.id)
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			if f.hero(trial.id).Role == f.heroes[healer].Role {
				f.handoff(f.roleIndex(healer))
			} else if f.hero(trial.id).Role == f.heroes[striker].Role {
				f.handoff(f.roleIndex(striker))
			}
			if f.Lineup[f.Leader] != trial.id || !f.signatures() {
				t.Fatal("missing party", f.Lineup)
			}
			c := &campaign{f: f, t: t, v: f.frame(false), walkQuests: true, dodgeWarnings: true, low: 100}
			trial.run(c)
		})
	}
}
