package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func pilotDrum(c *campaign, site string) {
	c.visit(site)
	if c.f.drumBait() {
		replyPier(c, site, ":lure")
	} else {
		replyPier(c, site, ":0:0")
	}
}

func TestPayDrum(t *testing.T) {
	dir := trialBandDir(t)
	initial := marchingTrio(t)
	initial.openSchool()
	initial.awardXP(initial.rules.Levels[14] - initial.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: initial, low: 100}, path: filepath.Join(t.TempDir(), "drum.json")}
	trialCheckpoint(p, dir)
	f := p.f
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.coal.Yard
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	j := d.Jobs[3]
	f.questItem("accepted:"+j.Quest.ID, 1)
	site := j.Steps[0].Site
	f.warpInFormation(f.place(site).point)
	item := d.Pay[0]
	f.setCount(item, 1)
	f.hoistReply(site, "lure")
	if f.inBattle() || f.count(item) != 1 || f.progress(j.Quest) != 0 || f.hoistStep(&j, 0).Task != j.Steps[0].Task {
		t.Fatal("changed old order")
	}
	f.Marks[yardShift] = drumCalled
	f.Marks["alarm:"+j.Quest.ID] = 1
	if f.drumReady() || f.hoistStep(&j, 1).Task != d.Signal.Warning {
		t.Fatal("second alarm on the signal route")
	}
	delete(f.Marks, "alarm:"+j.Quest.ID)
	f.setCount(item, 0)
	f.hoistReply(site, "lure")
	if f.inBattle() || f.progress(j.Quest) != 0 {
		t.Fatal("free lure")
	}
	f.Gold = d.Drum.Price - 1
	f.hoistReply(site, "buy-lure")
	if f.inBattle() || f.Gold != d.Drum.Price-1 || f.progress(j.Quest) != 0 {
		t.Fatal("charged for unaffordable bait")
	}
	f.Gold = d.Drum.Price
	f.setCount(item, 1)
	f.hoistReply(site, "buy-lure")
	if f.inBattle() || f.Gold != d.Drum.Price || f.count(item) != 1 || f.progress(j.Quest) != 0 {
		t.Fatal("replaced the original supper with a purchase")
	}
	f.hoistReply(site, "lure")
	f.hoistReply(site, "lure")
	if f.count(item) != 0 || f.progress(j.Quest) != 1 || f.Marks[yardShift] != drumBaited || !f.foe(yardWick).Chasing {
		t.Fatal("failed to divert the chewer")
	}
	trialCheckpoint(p, dir)
	f = p.f
	if !f.inBattle() || f.Marks[yardShift] != drumBaited || f.count(item) != 0 || f.foe(yardWick).Muster != site {
		t.Fatal("lost the drum on reload")
	}
	water := d.Cage.Water
	for _, b := range f.provisionBundles(site) {
		if b.Item != water {
			continue
		}
		f.Gold = b.Price
		gold, stock := f.Gold, f.count(water)
		order := b.action(gold)
		f.hoistReply(site, order)
		if f.Gold != gold || f.count(water) != stock {
			t.Fatal("resupply during attack")
		}
		f.warpInFormation(f.place("coal_dorm").point)
		f.fight(.1)
		if f.inBattle() || f.Marks[drumWick] != 0 || f.patrolReach(yardWick, 4) == 0 {
			t.Fatal("retreat did not restore the thief")
		}
		trialCheckpoint(p, dir)
		f = p.f
		if f.inBattle() || f.Marks[drumWick] != 0 || f.Marks[yardShift] != drumBaited || f.count(item) != 0 {
			t.Fatal("retreat lost on reload")
		}
		f.hoistReply(site, order)
		if f.Gold != gold {
			t.Fatal("remote purchase")
		}
		f.warpInFormation(f.place(site).point)
		f.hoistReply(site, order)
		f.hoistReply(site, order)
		if f.Gold != gold-b.Price || f.count(water) != stock+b.Count || f.progress(j.Quest) != 1 {
			t.Fatal("invalid resupply", f.Gold, gold, f.count(water), stock, f.Progress.Message)
		}
		f.questItem(j.Quest.Event, 1)
		if f.drumStock(site) {
			t.Fatal("stock still available after lifting")
		}
		return
	}
	t.Fatal("missing water offer")
}

func TestEarnedDrumkeeper(t *testing.T) {
	source := os.Getenv("KITHLANDS_DRUMKEEPER")
	if source == "" {
		t.Skip("set KITHLANDS_DRUMKEEPER to a solo founder reaching the drum after eating the supper")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"buy-lure", "0:0"} {
		t.Run(mode, func(t *testing.T) {
			p := soloMintRoad(t, source, dir)
			c := p.campaign
			d := &c.f.secondToll.coal.Yard
			j := d.Jobs[3]
			site := j.Steps[0].Site
			c.visit(site)
			if c.v.Council == nil || len(c.v.Council.Replies) != 2 || c.f.drumBait() || c.f.count(d.Pay[0]) != 0 {
				t.Fatal("missing earned bait choice")
			}
			gold := c.f.Gold
			paid := mode == "buy-lure"
			price := 0
			if paid {
				price = d.Drum.Price
			}
			replyPier(c, site, ":"+mode)
			chewer, wick := c.f.foe(yardChewer), c.f.foe(yardWick)
			if !c.v.Combat || c.f.Gold != gold-price || c.f.progress(j.Quest) != 1 || (chewer != nil && chewer.Chasing) == paid || wick == nil || !wick.Chasing {
				t.Fatal("wrong guard or charge", c.v.Message)
			}
			trialCheckpoint(p, dir)
			c.turn("reply:toll:" + site + ":buy-lure")
			if c.f.Gold != gold-price || c.f.count(d.Pay[0]) != 0 || (c.f.Marks[yardShift] == drumBaited) != paid {
				t.Fatal("changed pay drum after reload")
			}
			if paid {
				for n := 0; c.v.Combat && n < 120; n++ {
					c.fight()
				}
				if c.v.Combat || c.wipes != 0 || c.f.progress(j.Quest) != 1 || c.kills != 1 || c.f.Marks[drumWick] == 0 {
					t.Fatal("failed to isolate the thief")
				}
				t.Logf("bought bait for %dg, %d HP left", price, c.v.Party[0].HP)
			}
		})
	}
}

func TestEarnedPayDrum(t *testing.T) {
	root := os.Getenv("KITHLANDS_DRUM_REPLAY")
	if root == "" {
		t.Skip("requires fresh L17 and L18 pay drum arrivals")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"auto", "idle", "preset", "solo", "lure", "handoff"} {
		t.Run(mode, func(t *testing.T) {
			name := mode
			if mode == "idle" || mode == "handoff" {
				name = "auto"
			}
			if mode == "lure" {
				name = "solo"
			}
			f, err := trialGame20(t).newField(dir, restSaveCopy(t, filepath.Join(root, name+"-before.json")))
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, pressure: &partyPressure{}, dodgeWarnings: true}
			d := &f.secondToll.coal.Yard
			j := d.Jobs[3]
			site := j.Steps[0].Site
			if !f.near(f.place(site)) || !f.drumReady() || f.progress(j.Quest) != 0 {
				t.Fatal("expected a quiet drum")
			}
			c.visit(site)
			verb := ":0:0"
			left := f.count(d.Pay[0])
			if mode == "lure" {
				verb = ":lure"
				left--
			}
			start := f.Elapsed
			replyPier(c, site, verb)
			if !c.v.Combat || f.count(d.Pay[0]) != left || f.progress(j.Quest) != 1 || !f.foe(yardWick).Chasing || (mode != "lure" && !f.foe(yardChewer).Chasing) {
				c.fail("missing the rush")
			}
			yardProof(t, f, mode+"-alarm.json")
			var plan profilePair
			handed := false
			if mode == "handoff" {
				plan = f.profilePair(healer)
				plan.Normal.Moves = slices.Clone(plan.Normal.Moves)
				plan.Boss.Moves = slices.Clone(plan.Boss.Moves)
				h := healer
				c.input(fieldCommand{Leader: &h})
				if f.Leader != healer {
					t.Fatal("healer unavailable")
				}
			}
			for k := 0; k < 800 && c.v.Combat && c.wipes == 0; k++ {
				switch {
				case mode == "idle":
					c.tick("")
				case mode == "handoff" && !handed && f.injured(f.Progress) >= 0 && c.v.Skills[3].ID == "mend" && !c.v.Skills[3].Locked && c.v.Skills[3].Reason == "":
					cost := f.Mana[healer]
					c.tick("mend")
					handed = f.Leader == healer && f.CastID == "mend" && f.manualCaster() == healer && f.Mana[healer] < cost
					if !handed {
						c.fail("manual Mend failed")
					}
					lead := tank
					c.input(fieldCommand{Leader: &lead})
					if f.Leader != tank || !f.allAutomatic() || !reflect.DeepEqual(plan, f.profilePair(healer)) || !f.Support[healer].Manual {
						c.fail("missing Mend or plan after handoff")
					}
				case mode == "handoff" && !handed:
					c.tick("")
				default:
					c.fight()
				}
			}
			t.Logf("DRUM %s %.1fs hits %d damage %d healed %d minimum HP %d%% minimum healer mana %.1f downs %d wipes %d handoff %t", mode, f.Elapsed-start, c.pressure.hits, c.pressure.damage, c.pressure.heal, c.pressure.low, c.pressure.mana, c.downs, c.wipes, handed)
			if mode == "idle" {
				if c.downs == 0 && c.pressure.mana > 50 {
					c.fail("ignored both patrols for free")
				}
				return
			}
			if c.v.Combat || c.downs > 0 || mode == "handoff" && !handed {
				c.fail("lost the drum")
			}
			if f.Marks[drumWick] == 0 || f.patrolReach(yardWick, 4) > 0 {
				c.fail("wick thief still hunts the crew")
			}
			c.visit(site)
			yardProof(t, f, mode+"-restock.json")
			for _, b := range f.provisionBundles(site) {
				if b.Item != d.Cage.Water {
					continue
				}
				gold, stock := f.Gold, f.count(b.Item)
				replyPier(c, site, ":"+b.action(gold))
				if f.count(b.Item) != stock+b.Count || f.Gold != gold-b.Price || f.progress(j.Quest) != 1 {
					c.fail("missing order")
				}
				return
			}
			c.fail("missing water")
		})
	}
}
