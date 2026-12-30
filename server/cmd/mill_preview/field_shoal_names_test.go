package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNamesBelow(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "hold.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.shoals.Names
	f.warp(f.place(d.Site).point)
	if len(f.namesBook(nil)) != 0 || f.foe(namesBar) != nil || f.foe(namesFlame) != nil {
		t.Fatal("premature rescue")
	}
	f.questItem("done:shoal_tiller", 1)
	f.shoalReply(d.Site, "names:bar")
	if f.foe(namesBar) != nil || len(f.namesBook(nil)) != 1 {
		t.Fatal("started before acceptance")
	}
	f.questItem("accepted:"+holdRescue, 1)
	f.shoalReply(d.Site, "names:run")
	if f.foe(namesFlame) != nil {
		t.Fatal("skipped first guard")
	}
	f.shoalReply(d.Site, "names:bar")
	trialCheckpoint(p, dir)
	f = p.f
	i, e := f.liveFoe(namesBar)
	if e == nil || !e.Chasing || e.Muster != d.Site {
		t.Fatal("lost the first guard")
	}
	f.Members[0].X += 13
	f.fight(.1)
	if f.foe(namesBar) != nil || f.Marks[namesWatch] != 0 || f.progress(d.Quest) != 0 {
		t.Fatal("retreat failed")
	}
	f.warp(f.place(d.Site).point)
	f.shoalReply(d.Site, "names:bar")
	e = &f.Foes[i]
	f.hit(e, 0, e.HP+100, "link")
	if f.progress(d.Quest) != 1 {
		t.Fatal("first kill")
	}
	f.shoalReply(d.Site, "names:water")
	f.shoalReply(d.Site, "names:run")
	if f.foe(namesFlame) != nil || f.namesBook(nil)[0].To != d.Water {
		t.Fatal("missed water stop")
	}
	f.warp(f.place(d.Water).point)
	f.shoalReply(d.Water, "names:soak")
	f.warp(f.place(d.Site).point)
	f.shoalReply(d.Site, "names:ladder")
	j, torch := f.liveFoe(namesFlame)
	if torch == nil || f.currentPatrol(j).FollowUp != nil {
		t.Fatal("cover failed")
	}
	f.advanceFoe(j, .1)
	if f.frame(false).Enemies[j].CastWarning != d.WetWarning {
		t.Fatal("no prep feedback", torch.Cast, f.frame(false).Enemies[j].CastWarning)
	}
	f.resetHoldThreat()
	if f.foe(namesFlame) != nil || f.progress(d.Quest) != 1 {
		t.Fatal("lost checkpoint")
	}
	f.shoalReply(d.Site, "names:ladder")
	f.hit(f.foe(namesFlame), 0, torch.HP+100, "link")
	f.shoalReply(d.Site, "names:out")
	f.shoalReply(d.Site, "names:out")
	if f.Marks[d.Quest.Event] != 3 || f.Marks[namesWatch] != 0 {
		t.Fatal("release failed")
	}
}

func TestEarnedNames(t *testing.T) {
	root := os.Getenv("KITHLANDS_NAMES")
	if root == "" {
		t.Skip("Set KITHLANDS_NAMES to earned solo-boat.json and auto-boat.json")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"solo-wet", "solo-dry", "auto-dry", "auto-wet", "auto-idle", "solo-sling", "auto-sling"} {
		t.Run(mode, func(t *testing.T) {
			who, plan, _ := strings.Cut(mode, "-")
			path := restSaveCopy(t, filepath.Join(root, who+"-boat.json"))
			g := trialGame20(t)
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, provisioned: true, pressure: &partyPressure{}, low: 100}
			c.patrolCasts, c.patrolStops, c.patrolImpacts = map[string]int{}, map[string]int{}, map[string]int{}
			p := &pilgrimage{campaign: c, path: path}
			if !pilotNamesBelow(p, mode, plan) {
				return
			}
			d := &f.secondToll.shoals.Names
			paid := f.PaidQuests[holdRescue]
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			c.f, err = g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if plan == "sling" && (c.f.Marks[linenBound] != 1 || !c.f.knowsPattern(c.f.secondToll.shoals.linen.Recipe)) {
				t.Fatal("lost cold sling")
			}
			worn := c.f.rewardLoadout(c.f.hero(paid.GearHeroID)).worn[d.Slot]
			if worn.ID != paid.GearID {
				t.Fatal("cuffs not equipped", paid.GearHeroID, worn.Name)
			}
			t.Logf("FITTED %s %s %s", mode, paid.GearHeroID, worn.Name)
			if !c.f.done(holdRescue) || c.f.foe(namesBar) != nil || c.f.foe(namesFlame) != nil || c.f.PaidQuests[holdRescue].GearID != paid.GearID {
				t.Fatal("lost claim")
			}
		})
	}
}

func pilotNamesBelow(p *pilgrimage, mode, plan string) bool {
	c, t, f := p.campaign, p.t, p.f
	start := f.Elapsed
	savedFittings := p.fittings
	defer func() { p.fittings = savedFittings }()
	if c.pressure == nil {
		c.pressure = &partyPressure{}
	}
	d := &f.secondToll.shoals.Names
	c.visit("shoal_bunk")
	c.acceptQuest(holdRescue)
	var torchBearer string
	for stage, id := range []string{namesBar, namesFlame} {
		if stage == 1 && plan == "sling" {
			pilotLinen(c, mode)
		}
		if stage == 1 && plan == "wet" {
			pierChoice(c, d.Site, ":names:water")
			pierChoice(c, d.Water, ":names:soak")
			c.visit("shoal_bunk")
		}
		c.visit(d.Site)
		yardProof(t, f, mode+"-"+id+".json")
		action := ":names:bar"
		if stage == 1 {
			action = ":names:run"
			if plan == "wet" {
				action = ":names:ladder"
			}
		}
		replyPier(c, d.Site, action)
		if !c.v.Combat {
			t.Fatal("missing hold challenge", id)
		}
		if id == namesFlame {
			torchBearer = f.foe(id).Name
		}
		start := f.Elapsed
		saved := false
		for n := 0; n < 900 && c.v.Combat && c.wipes == 0; n++ {
			if e := f.foe(id); e != nil && e.Remaining > 0 && !saved {
				yardProof(t, f, mode+"-"+id+"-cast.json")
				saved = true
			}
			if plan == "idle" {
				c.tick("")
			} else {
				c.fight()
			}
		}
		t.Logf("NAMES %s %s %.1fs dmg=%d low=%d heal=%d downs=%d wipe=%d casts=%v hits=%v stops=%v", mode, id, f.Elapsed-start, c.pressure.damage, c.pressure.low, c.pressure.heal, c.downs, c.wipes, c.patrolCasts, c.patrolImpacts, c.patrolStops)
		if plan == "idle" && c.wipes > 0 {
			return false
		}
		if f.progress(d.Quest) != stage+1 || c.wipes > 0 {
			c.fail("hold stage failed " + id)
		}
	}
	amount := 0
	for _, pile := range f.Drops {
		if pile.Name != torchBearer {
			continue
		}
		for _, m := range pile.Items {
			if m.ID == d.Cargo[f.shoalIndex(shoalFirst)] {
				amount += m.Quantity
			}
		}
	}
	if (plan == "wet" && amount != 0) || (plan != "wet" && amount < 2) {
		t.Fatal("cargo mismatch", amount)
	}
	pierChoice(c, d.Site, ":names:out")
	c.visit(d.Quest.NPC)
	if f.Progress.Size > 1 {
		p.fittings = &trialFittings{wearers: map[string]string{holdRescue: f.Lineup[healer]}}
	}
	yardProof(t, f, mode+"-paid-ready.json")
	p.turnInFitting(d.Quest, f.shoalIndex(shoalFirst))
	paid := f.PaidQuests[holdRescue]
	if !f.done(holdRescue) || paid.GearID == "" {
		t.Fatal("missing cuffs")
	}
	c.equipFitting(d.Quest)

	t.Logf("Passengers %s %.1fs", mode, f.Elapsed-start)
	return true
}
