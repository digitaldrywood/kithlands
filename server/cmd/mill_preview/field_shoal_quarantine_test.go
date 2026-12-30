package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func pilotQuarantine(p *pilgrimage, brake bool) {
	runFlagWatch(p, brake, false, "journey")
}

func runFlagWatch(p *pilgrimage, brake, idle bool, mode string) {
	c := p.campaign
	f := c.f
	d := &f.secondToll.shoals.Flag
	c.visit("shoal_bunk")
	c.acceptQuest(flagQuest)
	action := ":flag:fight"
	if brake {
		if f.done(holdRescue) {
			action = ":flag:ida"
		} else {
			pierChoice(c, d.Site, ":flag:rig")
			pierChoice(c, d.Mirror, ":flag:set")
			action = ":flag:brake"
		}
	}
	c.visit(d.Site)
	yardProof(c.t, f, mode+"-winch.json")
	xp, gold, wipes, downs, start := f.Progress.XP, f.Gold, c.wipes, c.downs, f.Elapsed
	replyPier(c, d.Site, action)
	if f.Marks[flagActive] != 3 || !c.v.Combat || f.Target != flagGunner {
		c.fail("watch failed to muster")
	}
	saved := false
	for n := 0; n < 1200 && c.v.Combat && c.wipes == wipes; n++ {
		if !saved {
			if e := f.foe(flagGunner); e != nil && e.Remaining > 0 {
				yardProof(c.t, f, mode+"-curse.json")
				saved = true
			}
		}
		if idle {
			c.tick("")
		} else {
			c.fight()
		}
	}
	c.t.Logf("FLAG %s brake=%t rescue=%t %.1fs downs=%d wipes=%d hp=%v mana=%v casts=%v hits=%v stops=%v", mode, brake, f.done(holdRescue), f.Elapsed-start, c.downs-downs, c.wipes-wipes, f.Progress.HP, f.Mana, c.patrolCasts, c.patrolImpacts, c.patrolStops)
	if c.pressure != nil {
		c.t.Logf("FLAG dmg=%d heal=%d low=%d", c.pressure.damage, c.pressure.heal, c.pressure.low)
	}
	if f.Progress.XP != xp || f.Gold != gold {
		c.fail("watch farmed")
	}
	if idle && c.wipes > wipes {
		return
	}
	if f.progress(d.Quest) != 1 || f.Marks[flagActive] != 0 || c.wipes != wipes {
		c.fail("watch failed")
	}
	c.visit(d.Quest.NPC)
	pick := 0
	if brake {
		pick = 1
	}
	yardProof(c.t, f, mode+"-turn.json")
	p.turnInFitting(d.Quest, pick)
	if f.Progress.XP != xp || f.Gold != gold {
		c.fail("paid twice")
	}
}

func TestEarnedQuarantine(t *testing.T) {
	root := os.Getenv("KITHLANDS_NAMES")
	if root == "" {
		t.Skip("Set KITHLANDS_NAMES to earned Lightship saves")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo", "preset", "auto", "idle", "ida", "rescue"} {
		t.Run(mode, func(t *testing.T) {
			who := "auto"
			if mode == "solo" || mode == "ida" {
				who = "solo"
			}
			source := filepath.Join(root, who+"-boat.json")
			helped := mode == "ida" || mode == "rescue"
			if helped {
				proof := os.Getenv("KITHLANDS_BELOW")
				if proof == "" {
					t.Skip("Set KITHLANDS_BELOW to paid-ready saves from TestEarnedNames")
				}
				source = filepath.Join(proof, who+"-dry-paid-ready.json")
			}
			path := restSaveCopy(t, source)
			g := trialGame20(t)
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, provisioned: true, pressure: &partyPressure{}, low: 100}
			c.patrolCasts, c.patrolImpacts, c.patrolStops = map[string]int{}, map[string]int{}, map[string]int{}
			p := &pilgrimage{campaign: c, path: path}
			if helped {
				c.visit(f.secondToll.shoals.Names.Quest.NPC)
				p.turnInFitting(f.secondToll.shoals.Names.Quest, 0)
			}
			if who == "auto" {
				plan := "preset"
				if mode == "auto" || mode == "rescue" {
					plan = "auto"
				}
				p.roadOrders(plan)
			}
			runFlagWatch(p, mode == "solo" || helped, mode == "idle", mode)
			if c.wipes > 0 {
				return
			}
			d := f.secondToll.shoals.Flag
			paid := f.PaidQuests[flagQuest]
			c.equipFitting(d.Quest)
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			loaded, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			worn := loaded.rewardLoadout(loaded.hero(paid.GearHeroID)).worn[d.Slot]
			if worn.ID != paid.GearID || !loaded.done(flagQuest) || loaded.foe(flagCommander) != nil || loaded.foe(flagGunner) != nil {
				t.Fatal("lost claim", worn.Name)
			}
			t.Logf("FLAG fitted %s", worn.Name)
		})
	}
}

func TestQuarantine(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "flag.json")}
	trialCheckpoint(p, dir)
	f = p.f
	d := &f.secondToll.shoals.Flag
	f.questItem("done:"+d.Quest.After, 1)
	if len(f.flagBook(nil)) != 0 {
		t.Fatal("offered below 20")
	}
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	winch := f.place(d.Site).point
	f.warpInFormation(winch)
	f.shoalReply(d.Site, "flag:fight")
	if len(f.flagBook(nil)) != 1 || f.foe(flagCommander) != nil {
		t.Fatal("premature watch")
	}
	f.questItem("accepted:"+flagQuest, 1)
	f.shoalReply(d.Site, "flag:ida")
	f.shoalReply(d.Site, "flag:brake")
	if f.Marks[flagActive] != 0 {
		t.Fatal("unearned help")
	}
	f.shoalReply(d.Site, "flag:rig")
	f.shoalReply(d.Mirror, "flag:set")
	if f.Marks[flagBrake] != 1 || f.flagBook(nil)[0].To != d.Mirror {
		t.Fatal("missed mirror")
	}
	f.warpInFormation(f.place(d.Mirror).point)
	f.shoalReply(d.Mirror, "flag:set")
	f.warpInFormation(winch)
	f.shoalReply(d.Site, "flag:brake")
	if e := f.foe(flagCommander); e == nil || e.Stun != d.Seconds {
		t.Fatal("no brake")
	}
	f.Members[healer] = winch.add(point{X: 4})
	j, e := f.liveFoe(flagGunner)
	f.advanceFoe(j, .1)
	if e.Marked != 1<<healer || !f.frame(false).Enemies[j].PriorityWarning {
		t.Fatal("not aimed at the separated healer", e.Marked)
	}
	trialCheckpoint(p, dir)
	f = p.f
	j, e = f.liveFoe(flagGunner)
	if e == nil || e.Marked != 1<<healer || e.Remaining <= 0 || f.foe(flagCommander).Stun <= 0 {
		t.Fatal("lost brake or curse target")
	}
	f.advanceFoe(j, e.Remaining)
	key := "curse:" + f.Lineup[healer]
	if f.Cooldowns[key] == 0 {
		t.Fatal("curse missing", f.Cooldowns)
	}
	profile := f.profilePair(healer).Boss
	profile.Dispel, profile.Cooldowns, profile.Heal, profile.Mana = true, "ready", 30, 20
	setProfile(t, f, healer, "boss", profile)
	f.tickCooldowns(1.1)
	if target, _, why := f.plannedDispel(healer); target != healer {
		t.Fatal("expected curse response", why, f.Progress.HP, f.Mana, f.Lineup)
	}
	f.autoDispel()
	if f.Cooldowns[key] != 0 || f.Cooldowns["dispel:"+f.Lineup[healer]] <= 0 {
		t.Fatal("unable to dispel", f.Cooldowns)
	}
	xp, gold, piles := f.Progress.XP, f.Gold, len(f.Drops)
	f.hit(e, tank, e.HP+1, "link")
	if f.Marks[flagActive] != 1 || f.progress(d.Quest) != 0 {
		t.Fatal("claimed after first opponent")
	}
	f.Members[f.Leader].X += 13
	f.fight(.1)
	if f.Marks[flagActive] != 0 || f.foe(flagCommander) != nil || f.Marks[flagBrake] != 2 {
		t.Fatal("watch stuck on retreat")
	}
	f.warpInFormation(winch)
	f.shoalReply(d.Site, "flag:brake")
	for _, id := range []string{flagCommander, flagGunner} {
		e = f.foe(id)
		if e == nil || e.HP != e.MaxHP {
			t.Fatal("retry failed", id)
		}
		f.hit(e, tank, e.HP+1, "link")
	}
	f.shoalReply(d.Site, "flag:brake")
	f.shoalReply(d.Site, "flag:fight")
	if f.Marks[flagActive] != 0 || f.Marks[d.Quest.Event] != 1 || f.Progress.XP != xp || f.Gold != gold || len(f.Drops) != piles {
		t.Fatal("repeatable victory")
	}
}
