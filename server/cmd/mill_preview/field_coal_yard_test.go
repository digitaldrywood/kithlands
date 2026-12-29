package main

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func trialCheckpoint(p *pilgrimage, dir string) {
	c := p.campaign
	c.t.Helper()
	if err := c.f.save(p.path); err != nil {
		c.t.Fatal(err)
	}
	if p.continuous {
		return
	}
	g := testGame(c.t)
	g.chooseFounder = true
	loaded, err := g.newField(dir, p.path)
	if err != nil {
		c.t.Fatal(err)
	}
	if c.f.Members != loaded.Members || c.f.Progress.XP != loaded.Progress.XP || c.f.Gold != loaded.Gold || !maps.Equal(c.f.Marks, loaded.Marks) || !maps.Equal(c.f.Masteries, loaded.Masteries) || !maps.Equal(c.f.Goods, loaded.Goods) || !slices.Equal(c.f.Equipment, loaded.Equipment) {
		c.fail("lost band progress")
	}
	c.f = loaded
	c.v = c.f.step(fieldCommand{Init: true}, time.Unix(1, 0))
}

func pilotYard(p *pilgrimage, dir string, skilled bool, limit int) {
	pilotYardLeg(p, dir, skilled, limit, false)
}

func pilotYardLeg(p *pilgrimage, dir string, skilled bool, limit int, stopBeforeKite bool) {
	pilotYardReturns(p, dir, skilled, limit, stopBeforeKite, nil)
}

func pilotYardReturns(p *pilgrimage, dir string, skilled bool, limit int, stopBeforeKite bool, beforeReturn func(questDef)) {
	c := p.campaign
	d := c.f.secondToll.coal.Yard
	start, xp, kills, wipes := c.f.Elapsed, c.f.Progress.XP, c.kills, c.wipes
	if !c.f.inCoal(c.f.anchor()) {
		pierChoice(c, coalTram, ":out")
	}
	for i := range d.Jobs[:limit] {
		j := &d.Jobs[i]
		q := j.Quest
		if c.f.done(q.ID) {
			continue
		}
		if c.v.Level < q.Level {
			c.fail(fmt.Sprintf("underlevel %s with %d XP", q.ID, c.f.Progress.XP))
		}
		p.bunk("coal_bay")
		c.acceptQuest(q.ID)
		for n := range j.Steps {
			if n < c.f.progress(q) {
				continue
			}
			s := c.f.hoistStep(j, n)
			coalGuide(p, q, s.Site, true)
			if n == 0 && i < 3 && skilled {
				node := c.f.economy.Nodes[j.Resource]
				before := c.f.count(node.Item)
				c.visit(j.Resource)
				after := c.f.count(node.Item)
				if after <= before || c.f.Refill[j.Resource] <= c.f.Elapsed {
					c.fail("empty " + j.Resource)
				}
				exp := c.f.tradeXP(node.Profession)
				trialCheckpoint(p, dir)
				pierChoice(c, s.Site, ":supply")
				c.turn("reply:toll:" + s.Site + ":supply")
				if c.f.progress(q) != 2 || c.f.count(node.Item) != after-1 || c.f.tradeXP(node.Profession) != exp+d.Practice {
					c.fail("wrong feed " + j.Resource)
				}
				continue
			}
			if i == 3 && n == 2 && c.v.Party[0].HP*2 < c.v.Party[0].MaxHP && c.f.count(d.Pay[0]) > 0 {
				pilotConsume(c, d.Pay[0])
			} else if i == 3 && n > 0 && n < 3 || i == 2 && n == 2 && c.v.Party[0].HP*2 < c.v.Party[0].MaxHP {
				p.bunk("coal_dorm")
			}
			if stopBeforeKite && i == 3 && n == 2 {
				return
			}
			if !p.continuous && len(s.Choices) == 2 {
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, 1-s.Correct))
				if c.f.progress(q) != n {
					c.fail("unsafe load advanced")
				}
			}
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
			if c.f.progress(q) != n+1 || c.wipes != wipes {
				c.fail("lost rigging at " + s.Site)
			}
			if n == 1 {
				trialCheckpoint(p, dir)
			}
		}
		if i >= 2 && beforeReturn != nil {
			beforeReturn(q)
		}
		leader := c.v.Party[0]
		injuredSolo := len(c.v.Party) == 1 && leader.HP < leader.MaxHP
		if i >= 2 && (injuredSolo || leader.HP*2 < leader.MaxHP) {
			p.bunk("coal_dorm")
		}
		coalGuide(p, q, q.NPC, true)
		c.visit(q.NPC)
		if q.Keepsake == nil {
			c.claim(q.ID)
		} else {
			pick := 0
			if skilled {
				pick = 1
			}
			p.turnInFitting(q, pick)
			uid := c.f.PaidQuests[q.ID].GearID
			if !c.f.done(q.ID) || uid == "" {
				c.fail("lost yard fitting")
			}
			c.equipFitting(q)
			trialCheckpoint(p, dir)
			if !slices.ContainsFunc(c.f.Equipment, func(g fieldItem) bool {
				return g.ID == uid && g.Slot == c.f.economy.Drops.QuestSlots[q.ID] && g.Equipped
			}) {
				c.fail("cannot wear yard fitting")
			}
		}
		trialCheckpoint(p, dir)
		c.t.Logf("Yard %s XP %d level %d", q.ID, c.f.Progress.XP, c.v.Level)
	}
	pierChoice(c, coalHome, ":back")
	c.t.Logf("Hoist skilled %t %.1fs XP %d to %d kills %d min HP %d%% downs %d", skilled, c.f.Elapsed-start, xp, c.f.Progress.XP, c.kills-kills, c.low, c.downs)
}

func TestHoistOrders(t *testing.T) {
	dir := trialBandDir(t)
	for i, mk := range []func(*testing.T) *fieldSession{fresh, marchingTrio} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := mk(t)
			f.openSchool()
			f.awardXP(6240 - f.Progress.XP)
			f.rest(&f.Progress)
			if i != 0 {
				for _, name := range []string{"Herbalism", "Mining"} {
					pulse(f, fieldCommand{Action: "trade:learn:" + name})
					if !f.hasProfession(name) {
						t.Fatal(name, f.Progress.Message)
					}
				}
			}
			f.warpInFormation(f.place("salt_clerk").point)
			for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_water"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem(coalWater, i+1)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "rigging.json")}
			pilotYard(p, fieldShared, i != 0, 1)
			if c.f.level() != 15 || c.f.foe("yard_jaw") != nil || c.f.foe("yard_cowl") != nil || slices.ContainsFunc(c.f.openBook(), func(q questDef) bool { return q.ID == "coal_catch" }) {
				c.fail("live cap leak")
			}
			trialCheckpoint(p, dir)
			pilotYard(p, dir, i != 0, 4)
			if c.v.Level != 17 || c.f.heroLevel(c.f.Lineup[c.f.Leader]) != 17 {
				c.fail("missing training")
			}
		})
	}
}

func TestYardLooseChain(t *testing.T) {
	dir := trialBandDir(t)
	for _, response := range []string{"bunched", "spread", "fallen", "dodge", "interrupt"} {
		t.Run(response, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.unlock("rook")
			f.unlock("mira")
			f.openSchool()
			f.awardXP(f.rules.Levels[15] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe(yardChewer)
			if e == nil || f.Progress.Size != 3 {
				t.Fatal("missing chain chewer or crew")
			}
			mark := e.add(point{Z: -4})
			f.warp(mark)
			f.Members[striker] = mark.add(point{Z: -3.5})
			f.Members[healer] = mark.add(point{Z: -5})
			f.advanceFoe(i, .1)
			chain := f.currentPatrol(i)
			if !liveBlast(e) || e.Cast != chain.Opener.Name || !chain.Opener.FollowOnBlock || f.world.Patrols[i].Opener.FollowOnBlock {
				t.Fatal("missing conditional chain lash")
			}
			preview := *e
			hint, _, _, _ := f.openingWarning(i, &preview, 1)
			if hint != f.secondToll.coal.Yard.LooseChain || !preview.PriorityWarning {
				t.Fatal("missing spread cue", hint)
			}
			switch response {
			case "spread":
				f.Members[striker] = f.Members[healer]
			case "fallen":
				f.Progress.HP[striker] = 0
			case "dodge":
				f.Members[tank] = f.Members[healer]
			case "interrupt":
				f.resolveCast("interrupt", e)
				if liveBlast(e) {
					t.Fatal("interrupt left the lunge armed")
				}
				return
			}
			if response != "dodge" {
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response != "bunched" {
				if liveBlast(e) || response == "dodge" && e.Stun <= 0 {
					t.Fatal("counter failed", e.Cast)
				}
				return
			}
			if e.Cast != chain.FollowUp.Name || e.Remaining < 2 || f.impactCount(mark, e.Radius) != 2 {
				t.Fatal("expected a wider second swing", e.Cast, e.Remaining)
			}
			hp := f.Progress.HP
			f.Members[tank], f.Members[striker] = f.Members[healer], f.Members[healer]
			f.advanceFoe(i, e.Remaining+.01)
			if hp != f.Progress.HP || liveBlast(e) {
				t.Fatal("late escape failed", hp, f.Progress.HP)
			}
		})
	}
}

func TestYardChainChewer(t *testing.T) {
	dir := trialBandDir(t)
	for _, response := range []string{"dodge", "guard", "escape", "stand"} {
		t.Run(response, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[15] - f.Progress.XP)
			f.rest(&f.Progress)
			i, e := f.liveFoe("yard_jaw")
			if e == nil {
				t.Fatal("missing chain chewer")
			}
			mark := e.add(point{Z: -4})
			f.warp(mark)
			f.advanceFoe(i, .1)
			p := f.currentPatrol(i)
			if !liveBlast(e) || e.Cast != p.Opener.Name || p.FollowUp == nil {
				t.Fatal("missing lunge")
			}
			initial := f.Progress.HP[tank]
			switch response {
			case "dodge":
				f.Members[tank] = mark.add(point{Z: -5})
			case "guard":
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if e.dist(mark) < landingClearance || e.dist(mark) > foeMeleeReach {
				t.Fatal("lunge missed its mark", e.point, mark)
			}
			hp := f.Progress.HP[tank]
			switch response {
			case "dodge":
				if hp != initial || liveBlast(e) || e.Stun < 2 {
					t.Fatal("clean dodge lost its opening")
				}
			case "guard":
				if hp*4 < initial*3 || liveBlast(e) || f.frame(false).Party[tank].Wound > 0 {
					t.Fatal("guard failed to stop the chain")
				}
			default:
				if hp >= initial || f.frame(false).Party[tank].Wound > 0 || e.Cast != p.FollowUp.Name || e.Remaining < 2 || e.Radius <= p.Opener.Radius {
					t.Fatal("expected an avoidable second swing")
				}
				if response == "escape" {
					f.Members[tank] = mark.add(point{Z: -5})
				}
				f.advanceFoe(i, e.Remaining+.01)
				wounded := f.frame(false).Party[tank].Wound > 0
				if wounded != (response == "stand") || wounded != (hp > f.Progress.HP[tank]) || f.Progress.HP[tank] == 0 {
					t.Fatal("chain wound applied incorrectly", hp, f.Progress.HP, wounded)
				}
			}
		})
	}
}

func TestHoistKeepsSage(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	j := &f.secondToll.coal.Yard.Jobs[0]
	f.questItem("done:coal_water", 1)
	f.questItem("accepted:"+j.Quest.ID, 1)
	f.questItem("accepted:brew", 1)
	f.setCount("sage", 1)
	pulse(f, fieldCommand{Action: "trade:learn:Herbalism"})
	if !f.hasProfession("Herbalism") || f.ingredientClaims().needed("sage") != 1 {
		t.Fatal("missing sage order")
	}
	site := j.Steps[0].Site
	f.warp(f.place(site).point)
	use(t, f, site)
	verb := "reply:toll:" + site + ":supply"
	f.reply(verb)
	if f.count("sage") != 1 || f.progress(j.Quest) != 0 {
		t.Fatal("lost reserved sage")
	}
	f.give("sage", 1)
	f.reply(verb)
	if f.count("sage") != 1 || f.progress(j.Quest) != 2 {
		t.Fatal("spare sage rejected")
	}
}
