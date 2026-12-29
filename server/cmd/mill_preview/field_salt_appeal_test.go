package main

import (
	"os"
	"slices"
	"testing"
)

func pilotAppeal(p *pilgrimage, save func(string), mode string) {
	c := p.campaign
	q := c.f.secondToll.dive.Appeal.Quest
	start := c.f.Elapsed
	if c.f.foe(appealDog) != nil || c.f.foe(appealFactor) != nil {
		c.fail("uninvited collectors")
	}
	c.acceptQuest(q.ID)
	p.saltDirection(q.ID, appealBell, true, false)
	pierChoice(c, appealBell, ":leave")
	if c.f.appealActive() || c.f.foe(appealDog) != nil || c.f.foe(appealFactor) != nil {
		c.fail("peeking called collectors")
	}
	save("offer")
	pierChoice(c, appealBell, ":appeal:ring")
	p.saltDirection(q.ID, appealBench, true, false)
	if c.v.Combat || c.f.foe(appealFactor) == nil || c.f.foe(appealDog) == nil {
		c.fail("unsafe or empty bell")
	}
	if mode == "pass" {
		pierChoice(c, appealBell, ":appeal:stand")
		p.checkpoint("Dismissed collectors")
		c.visit(appealBench)
		if c.f.appealActive() || c.f.foe(appealDog) != nil || c.f.foe(appealFactor) != nil || c.encounters > 0 {
			c.fail("dismissed appeal still hostile")
		}
		return
	}
	p.checkpoint("Summoned collectors")
	save("bell")
	c.f.graveyards = true
	c.pressure = &partyPressure{}
	c.companionsOnly = mode == "basic"
	if !c.companionsOnly {
		c.input(fieldCommand{Formation: "spread"})
	}
	at := c.f.Elapsed
	c.input(fieldCommand{Go: true, point: c.f.place(appealBench).point})
	linked := false
	for n := 0; n < 400 && c.wipes == 0 && c.f.progress(q) < 2; n++ {
		a, b := c.f.foe(appealFactor), c.f.foe(appealDog)
		if a != nil && b != nil && a.Chasing && b.Chasing && !linked {
			linked = true
			save("linked")
			if mode == "withdraw" {
				c.input(fieldCommand{Go: true, point: c.f.place(q.NPC).point})
				for k := 0; k < 90 && c.v.Combat; k++ {
					c.tick("")
				}
				if c.v.Combat || c.wipes > 0 || c.kills > 0 {
					c.fail("could not escape east")
				}
				pierChoice(c, appealBell, ":appeal:stand")
				p.checkpoint("Left the bench")
				if c.f.appealActive() {
					c.fail("lost stand down")
				}
				return
			}
		}
		if !c.companionsOnly && a != nil && c.v.Target != a.ID && a.dist(c.f.anchor()) < 10 {
			c.turn("engage:" + a.ID)
		} else if c.v.Combat {
			c.fight()
		} else if linked && len(c.f.path) == 0 {
			c.input(fieldCommand{Go: true, point: c.f.place(appealBench).point})
		} else {
			c.turn("")
		}
	}
	c.t.Logf("Appeal %s linked=%t %.1fs health low %d%% downs=%d wipes=%d kills=%d HP=%v mana=%v", mode, linked, c.f.Elapsed-at, c.low, c.downs, c.wipes, c.kills, c.f.Progress.HP, c.f.Mana)
	if !linked {
		c.fail("no linked attack")
	}
	if c.wipes > 0 {
		if mode == "active" {
			c.fail("prepared party wiped")
		}
		n := c.f.progress(q)
		if c.f.Afterlife == nil {
			c.fail("no graveyard")
		}
		c.recoverParty("reclaim")
		pierChoice(c, appealBell, ":appeal:stand")
		p.checkpoint("Retreat after defeat")
		if c.f.appealActive() || c.f.progress(q) != n {
			c.fail("lost appeal after wipe")
		}
		pierChoice(c, appealBell, ":appeal:ring")
		if c.f.foe(appealDog) == nil && c.f.foe(appealFactor) == nil {
			c.fail("cannot restart after wipe")
		}
		return
	}
	if c.f.progress(q) != 2 || c.f.appealActive() {
		c.fail("missing writ")
	}
	p.checkpoint("Collectors routed")
	pierChoice(c, appealBench, ":appeal:take")
	save("bench")
	p.saltDirection(q.ID, q.NPC, true, true)
	c.visit(q.NPC)
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		c.fail("missing boot choice")
	}
	choice := p.campPrize(q, card.Errand.Choices)
	c.t.Logf("Boot options %v", card.Errand.Choices)
	c.turn("reply:complete:" + q.ID + ":" + choice)
	p.checkpoint("Boot fitting")
	save("paid")
	prize := c.f.PaidQuests[q.ID]
	if !c.f.done(q.ID) || prize.GearID == "" || prize.XP != 0 || prize.Gold != 0 || !slices.ContainsFunc(c.f.Equipment, func(g fieldItem) bool { return g.ID == prize.GearID && g.Slot == "feet" }) {
		c.fail("incorrect boot payment")
	}
	count := len(c.f.Equipment)
	c.tick("talk:" + q.ID)
	c.tick("reply:complete:" + q.ID + ":" + choice)
	if len(c.f.Equipment) != count || c.f.appealActive() {
		c.fail("duplicate boots")
	}
	c.t.Logf("Appeal %s total %.1fs XP %d", mode, c.f.Elapsed-start, c.f.Progress.XP)
}

func TestSaltAppealBoots(t *testing.T) {
	f := fresh(t)
	checkSaltFitting(t, f, f.secondToll.dive.Appeal.Quest, "feet")
}

func TestSaltAppealPartial(t *testing.T) {
	p := cradlePilot(t, 1)
	c := p.campaign
	q := c.f.secondToll.dive.Appeal.Quest
	c.acceptQuest(q.ID)
	pierChoice(c, appealBell, ":appeal:ring")
	c.f.diveKill(appealFactor)
	c.f.diveKill(appealFactor)
	c.f.appealReply(appealBench, "appeal:take")
	if c.f.progress(q) != 1 {
		t.Fatal("duplicate death or premature writ")
	}
	pierChoice(c, appealBell, ":appeal:stand")
	p.checkpoint("One collector dismissed")
	pierChoice(c, appealBell, ":appeal:ring")
	p.checkpoint("One collector recalled")
	if c.f.progress(q) != 1 || c.f.foe(appealFactor) != nil || c.f.foe(appealDog) == nil {
		t.Fatal("dismissal lost credit or revived Lusk")
	}
}

func TestSaltAppeal(t *testing.T) {
	for _, mode := range []string{"pass", "withdraw", "active", "basic"} {
		t.Run(mode, func(t *testing.T) {
			side := 1
			if mode == "pass" {
				side = 0
			}
			pilotAppeal(cradlePilot(t, side), func(string) {}, mode)
		})
	}
}

func TestPilotSaltAppeal(t *testing.T) {
	path := os.Getenv("KITHLANDS_APPEAL_REPLAY")
	if path == "" {
		t.Skip("requires an earned Saltglass save after salt_oath")
	}
	for _, mode := range []string{"pass", "withdraw", "active", "basic"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, path, "appeal-"+mode)
			if p.f.Progress.Size == 1 && mode == "basic" {
				t.Skip("party only")
			}
			p.visit("salt_camp")
			if p.f.Progress.Size == 3 {
				p.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: p.f.Lineup[p.f.Leader], Switch: "auto"}})
			} else if mode == "active" {
				mode = "solo"
			}
			pilotAppeal(p, save, mode)
		})
	}
}
