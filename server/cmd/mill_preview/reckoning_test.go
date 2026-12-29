package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVeteranRanks(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 2
	f.Progress.Battles = 2
	f.awardXP(f.rules.Levels[9])
	before := f.member(f.Progress, 1).MaxHP
	f.unlock("kest")
	f.swap("kest")
	f.awardXP(f.rules.Levels[10] - f.rules.Levels[9])
	if f.level() != 11 || f.heroLevel("alden") != 11 || f.heroLevel("kest") != 10 || f.heroLevel("rook") != 10 {
		t.Fatal("reserve gained veteran XP")
	}
	f.swap("rook")
	if f.member(f.Progress, 1).MaxHP != before {
		t.Fatal("inactive hero gained health")
	}
	f.awardXP(f.rules.Levels[10] - f.rules.Levels[9])
	if f.member(f.Progress, 1).MaxHP != before+hpPerLevel {
		t.Fatal("no veteran health")
	}
	f.awardXP(9000)
	f.rest(&f.Progress)
	path := filepath.Join(t.TempDir(), "veteran.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if g.level() != 15 || g.nextLevelXP() != 0 || g.Progress.HP != f.Progress.HP {
		t.Fatal("veteran save failed")
	}
	if g.heroLevel("kest") != f.rules.Mastery.Mentoring.Ceiling || g.Masteries["kest"] != f.Masteries["kest"] {
		t.Fatal("reserve mentoring changed on reload")
	}
	if g.Progress.level() != 10 {
		t.Fatal("legacy level cap changed")
	}
}

func tideParty(t *testing.T) *fieldSession {
	t.Helper()
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins = 3
	f.Progress.Battles = 3
	f.Progress.BossWins = 1
	f.questItem("kill:boss", 1)
	f.awardXP(1510)
	f.Progress.Weave = 2
	f.rest(&f.Progress)
	f.Rescue = rescueState{Index: f.rescue.Boundary, Secured: map[string]bool{}}
	f.give(f.rescue.Reward.ID, 1)
	return f
}

func TestExpeditionResumeObjective(t *testing.T) {
	f := tideParty(t)
	f.Rescue.Active, f.Rescue.Reckoning = true, true
	f.Rescue.Index = len(f.rescue.Stages) - 2
	f.Rescue.Clears = 2
	s := f.frontierStage()
	check := func(want, action string) {
		t.Helper()
		f.frontierAction("frontier:leave")
		f = reloadOrders(t, f)
		r := f.frame(false).Frontier
		if r.Active || r.Action != action || !strings.Contains(r.Objective, want) || r.NextSite != "" {
			t.Fatal("wrong camp guidance", r.Action, r.Objective, r.NextSite, want)
		}
		f.warp(f.place("roads").point)
		r = f.frame(false).Frontier
		if r.Action != "use:camp" || !strings.Contains(r.Objective, "camp") || !strings.Contains(r.Description, want) {
			t.Fatal("missing return route", r.Action, r.Objective, r.Description)
		}
		f.warp(f.rules.Spawn)
		f.frontierAction(action)
		r = f.frame(false).Frontier
		if !r.Active || !strings.Contains(r.Objective, want) || r.NextSite != f.frontierStage().ID {
			t.Fatal("lost progress on departure", r.Objective, want)
		}
	}
	f.Rescue.Secured[s.Wardens[0]] = true
	check("Break ward 1/2", "frontier:reckoning")
	f.Rescue.Secured[s.Wardens[1]], f.Rescue.Secured[s.Patrol] = true, true
	check(s.FollowUp, "frontier:reckoning")
	f.Rescue.Index++
	f.Rescue.Ready = true
	check(f.landingObjective(), "frontier:reckoning")
	f.Rescue = rescueState{Active: true, Index: f.rescue.Boundary - 1, Ready: true, Secured: map[string]bool{}}
	check(f.landingObjective(), "frontier:go")
}

func TestTideWardAndFollowUp(t *testing.T) {
	f := tideParty(t)
	f.Rescue.Active, f.Rescue.Reckoning = true, true
	f.Rescue.Index = len(f.rescue.Stages) - 2
	f.Rescue.Clears = 2
	f.deployFrontier()
	s := f.frontierStage()
	f.warp(f.place(s.ID).point)
	check := func(prefix string) {
		t.Helper()
		v := f.frame(false)
		if !strings.HasPrefix(v.Frontier.Objective, prefix) || v.Story.Objective != v.Frontier.Objective {
			t.Fatal(prefix, v.Frontier.Objective, v.Story.Objective)
		}
		for _, option := range v.Nearby {
			if option.ID == s.ID && option.Label == v.Frontier.Objective {
				return
			}
		}
		t.Fatal("interaction disagrees with tracker", v.Nearby)
	}
	check("Break ward 0/2")
	if f.frame(false).Frontier.Pilot != nil {
		t.Fatal("pilot ashore before the ward broke")
	}
	f.foe(s.Wardens[0]).Returning = true
	check("Break ward 0/2")
	f.Rescue.Secured[s.Wardens[0]] = true
	f.deployFrontier()
	check("Break ward 1/2")
	f.Rescue.Secured[s.Wardens[1]] = true
	f.deployFrontier()
	check(s.Objective)
	f.Rescue.Secured[s.Patrol] = true
	f.deployFrontier()
	f = reloadOrders(t, f)
	if s.FollowUp == "" || s.FollowUp == s.Objective {
		t.Fatal("missing follow-up")
	}
	check(s.FollowUp)
	pilot := f.frame(false).Frontier.Pilot
	if pilot == nil || pilot.dist(f.anchor()) > 3 {
		t.Fatal("missing pilot at shore")
	}
	pulse(f, fieldCommand{Action: "use:" + s.ID})
	if f.Rescue.Index != len(f.rescue.Stages)-1 || f.Rescue.Ready {
		t.Fatal("wrong stage after assisting the Pilot")
	}
	bell := f.place(f.frontierStage().ID)
	pulse(f, fieldCommand{Go: true, point: bell.point})
	for range 60 {
		pulse(f, fieldCommand{})
	}
	walker := f.Rescue.Follower
	f = reloadOrders(t, f)
	if walker != f.Rescue.Follower || walker.dist(*pilot) < 5 || !f.frame(false).Frontier.Bell {
		t.Fatal("pilot lost on the road", walker)
	}
	pulse(f, fieldCommand{Go: true, point: bell.point})
	waitFor(t, f, func() bool { return len(f.path) == 0 && f.near(bell) && f.Rescue.Follower.dist(bell.point) < 5 })
	pulse(f, fieldCommand{Action: "use:" + bell.ID})
	rings := 0
	for range 40 {
		v := pulse(f, fieldCommand{})
		for _, event := range v.Events {
			if event.Kind == "gather" && event.Target == bell.ID && v.Frontier.Bell {
				rings++
			}
		}
	}
	if rings != 1 || !f.Rescue.Ready {
		t.Fatal("missing or repeated final bell", rings)
	}
}

func TestTideChapters(t *testing.T) {
	f := tideParty(t)
	b := f.rescue.Return
	for clears := 0; clears <= len(b.Tiers); clears++ {
		f.Rescue.Clears = clears
		offer := f.frame(false).Frontier
		replay := clears == len(b.Tiers)
		expected := []int{10, 12, 15}[min(clears, 2)]
		if offer.Level != expected || f.tideRing(b.Rewards[0]).Level != expected {
			t.Fatal("wrong voyage or reward level", clears, offer.Level)
		}
		intro := b.Intro
		if replay {
			intro = b.ReplayIntro
		} else if clears > 0 {
			intro = b.Tiers[clears].Intro
		}
		if !offer.Offer || offer.Replay != replay || !strings.HasPrefix(offer.Description, intro) || strings.Contains(offer.Label, "replay") != replay {
			t.Fatal("wrong voyage offered", clears, offer)
		}
		f.frontierAction(offer.Action)
		f = reloadOrders(t, f)
		f.frontierAction(f.frame(false).Frontier.Action)
		if !f.Rescue.Active || !f.Rescue.Reckoning {
			t.Fatal("could not depart", clears)
		}
		for i, base := range b.Stages {
			f.Rescue.Index = f.rescue.Boundary + i
			s := f.frontierStage()
			if s.ID != base.ID || s.Patrol != base.Patrol || s.Seconds != base.Seconds || s.Checkpoint != base.Checkpoint {
				t.Fatal("chapter changed encounter", clears, i)
			}
			if clears > 0 && s.Text == base.Text {
				t.Fatal("repeated story", clears, i)
			}
			if i > 0 {
				var v fieldFrame
				f.frontierFrame(&v)
				if v.Frontier.Aftermath || v.Frontier.Description != f.voyageStep(i-1).Text {
					t.Fatal("lost previous discovery", clears, i)
				}
			}
			if s.FollowUp != "" {
				if s.Aftermath == "" || s.Patrol == "" || s.Aftermath == s.Text {
					t.Fatal("missing aftermath", clears, i)
				}
				f.Rescue.Secured[s.Patrol] = true
				for _, id := range s.Wardens {
					f.Rescue.Secured[id] = true
				}
				var v fieldFrame
				f.frontierFrame(&v)
				if !v.Frontier.Aftermath || v.Frontier.Description != s.Aftermath || v.Frontier.Objective != s.FollowUp {
					t.Fatal("stale battle advice", clears, i, v.Frontier)
				}
			}
		}
		f.Rescue.Ready = true
		f.deployFrontier()
		f.warp(f.place(f.frontierStage().ID).point)
		f = reloadOrders(t, f)
		f.openLanding()
		card := f.landingCard()
		if card == nil || card.Clue != f.frontierStage().Text || card.Quest != b.TierNames[f.tideIndex(f.Rescue)] {
			t.Fatal("lost chapter ending", clears)
		}
		pulse(f, fieldCommand{Action: "reply:" + card.Replies[0].ID})
		if f.Rescue.Clears != clears+1 || f.Rescue.Active {
			t.Fatal("failed to unlock next chapter", clears)
		}
	}
}

func TestReturnVoyage(t *testing.T) {
	if testing.Short() {
		t.Skip("three tiers across five campaign runs")
	}
	// Reward affixes change the final fight. Keep an unaided clear and
	// replay the same difficult roll with early and late companion orders.
	t.Run("spread", func(t *testing.T) { returnVoyage(t, 7331, false, "") })
	t.Run("healer", func(t *testing.T) {
		if os.Getenv("KITHLANDS_PILOT_HEALER") != "1" {
			t.Skip("set KITHLANDS_PILOT_HEALER=1 to take over Mira in Black Flood")
		}
		returnVoyage(t, 7331, false, "healer")
	})
	t.Run("auto", func(t *testing.T) { returnVoyage(t, 30, true, "") })
	t.Run("recover", func(t *testing.T) { returnVoyage(t, 30, false, "camp") })
	for _, route := range []string{"reclaim", "revive"} {
		t.Run(route, func(t *testing.T) { returnVoyage(t, 30, false, route) })
	}
}

func returnVoyage(t *testing.T, seed int64, proactive bool, route string) {
	manual := route == "healer"
	recoverPilot := route != "" && !manual
	live := route == "reclaim" || route == "revive"
	f := tideParty(t)
	f.Seed = seed
	equipTrialNecklaces(t, f)
	// Thinly equipped at level ten. Isolate the marked hero on the wings
	// rather than soaking consecutive guardian blasts with the whole party.
	c := campaign{t: t, f: f, v: pulse(f, fieldCommand{Formation: "spread"}), low: 100, walkQuests: live}

	c.dodgeWarnings = !proactive && !recoverPilot
	if proactive {
		c.enableCompanionAuto()
	}
	retried := false
	study := route == "camp" && (os.Getenv("KITHLANDS_PILOT_STUDY") == "1" || os.Getenv("KITHLANDS_PILOT_SAVE") != "")
	ready := false
	path := filepath.Join(t.TempDir(), "voyage.json")
	for tier := range f.rescue.Return.Tiers {
		if !c.v.Frontier.Done || !c.v.Frontier.NextExpedition {
			c.fail("no return voyage")
		}
		prize := f.rescue.Return.Rewards[tier]
		c.startFrontier("frontier:accept:voyage", "frontier:reckoning")
		if !c.f.Rescue.Active || !c.f.Rescue.Reckoning || c.v.Frontier.Stage != 1 {
			c.fail("did not set out")
		}
		resumed := false
		for tick := 0; tick < 1200 && c.f.Rescue.Active; tick++ {
			c.f.graveyards = live
			if c.v.Combat {
				if !resumed && c.f.frontierStage().ID == "cf13" {
					if err := c.f.save(path); err != nil {
						t.Fatal(err)
					}
					g, err := testGame(t).newField(fieldShared, path)
					if err != nil {
						t.Fatal(err)
					}
					id := c.f.frontierStage().Patrol
					if g.foe(id) == nil || g.foe(id).Level != f.rescue.Return.Tiers[tier].Level || g.foe(id).HP != c.f.foe(id).HP || g.foe(id).MaxHP != c.f.foe(id).MaxHP || !g.Rescue.Reckoning {
						t.Fatal("changed boss on reload")
					}
					c.f = g
					c.f.graveyards = live
					resumed = true
				}
				if recoverPilot && !ready && tier == len(c.f.rescue.Return.Tiers)-1 && c.f.frontierStage().Patrol != "" && c.f.frontierWard() == "" {
					if e := c.f.foe(c.f.frontierStage().Patrol); e != nil && e.Kind == "wake_lord" && e.Chasing {
						ready = true
						// Save the normal approach for the playable drill. Only the
						// first recovery attempt stacks everyone in the Pilot's
						// shared blasts and ignores interrupts and guard prompts.
						if study {
							c.studyPilot(e.ID)
						}
						c.skipCounters = true
						post := c.f.anchor()
						for _, slot := range []int{striker, healer} {
							c.v = pulse(c.f, fieldCommand{Order: &fieldOrder{Hero: c.f.Lineup[slot], Mode: "guard", point: post}})
							if c.v.Party[slot].Post == nil {
								c.fail("could not set the shared post")
							}
						}
					}
				}
				if manual && tier == len(f.rescue.Return.Tiers)-1 {
					if e := c.f.foe(c.f.frontierStage().Patrol); e != nil && e.Kind == "wake_lord" && e.Chasing {
						c.healPilot(e.ID)
						ready = true
						continue
					}
				}
				if !proactive && route == "" {
					c.haulTurn()
				} else {
					c.fight()
				}
				if recoverPilot && !retried && c.wipes == 1 {
					if !ready || c.skippedCounters == 0 {
						c.fail("lost the party before ignoring a Pilot warning")
					}
					c.skipCounters = false
					if live {
						c.retryPilot(t, tier, route)
					} else {
						c.resumePilot(t, path, tier)
					}
					retried = true
				}
			} else if c.v.Remaining > 0 || c.f.pending != "" || c.f.engaging != "" {
				c.turn("")
			} else {
				c.followFrontier()
			}
		}
		if !resumed || c.f.Rescue.Clears != tier+1 || c.f.Rescue.Active || c.f.Rescue.Reckoning || c.f.count("reefglass") != 1 {
			c.fail("unfinished return voyage")
		}
		item := c.f.Equipment[len(c.f.Equipment)-1]
		if !strings.HasPrefix(item.Name, prize.Name) || item.TemplateID != prize.Base {
			t.Fatal("wrong return prize", item)
		}
		copies := 0
		for _, g := range c.f.Equipment {
			if strings.HasPrefix(g.Name, prize.Name) {
				copies++
			}
		}
		if copies != 1 {
			c.fail("duplicate return prize")
		}
		c.turn("equip:" + item.ID)
		c.report(c.f.rescue.Return.TierNames[tier])
	}
	if (study || manual) && !ready {
		c.fail("no final Pilot checkpoint")
	}
	if retried != recoverPilot || c.wipes > 1 || (!recoverPilot && c.wipes != 0) {
		c.fail("unexpected voyage recovery count")
	}
}

func (c *campaign) retryPilot(t *testing.T, tier int, route string) {
	t.Helper()
	stages := c.f.rescue.Return.Stages
	pilot := stages[len(stages)-2]
	if !c.f.departed() || c.f.frontierStage().ID != pilot.ID || c.f.Rescue.Clears != tier {
		c.fail("lost the Pilot encounter on defeat")
	}
	gold, xp, gear := c.f.Gold, c.f.Progress.XP, len(c.f.Equipment)
	c.f = reloadOrders(t, c.f)
	if route == "reclaim" {
		c.tick("recovery:release")
		c.f = reloadOrders(t, c.f)
		c.tick("recovery:walk")
		for range 60 {
			if c.f.canReclaim() {
				break
			}
			c.turn("")
		}
	}
	c.tick("recovery:" + route)
	c.f = reloadOrders(t, c.f)
	if c.f.departed() || !c.f.Rescue.Active || !c.f.Rescue.Reckoning || c.f.frontierStage().ID != pilot.ID || c.f.Rescue.Clears != tier || c.f.frontierWard() != "" {
		c.fail("lost voyage progress after Pilot recovery")
	}
	if c.f.Gold != gold || c.f.Progress.XP != xp || len(c.f.Equipment) != gear {
		c.fail("voyage rewards changed on recovery")
	}
	if route == "reclaim" && c.f.ReturningGrace <= 0 || route == "revive" && (c.f.Afterlife == nil || c.f.Afterlife.Stage != "weak") {
		c.fail("missing recovery effect")
	}
	leader := tank
	c.input(fieldCommand{Leader: &leader})
	c.enableCompanionAuto()
	c.dodgeWarnings = true
}

// Resume the failed attempt from the camp save, keeping the loss and
// the rewards from both previous voyages.
func (c *campaign) resumePilot(t *testing.T, path string, tier int) {
	t.Helper()
	stages := c.f.rescue.Return.Stages
	pilot := stages[len(stages)-2] // Final fight before returning the compass.
	step, cp := c.f.frontierStage(), c.f.frontierCheckpoint()
	if tier != len(c.f.rescue.Return.Tiers)-1 || step.ID != pilot.ID || c.f.Rescue.Active || !c.f.Rescue.Reckoning || c.f.Rescue.Clears != tier {
		c.fail("unexpected wipe or early voyage credit")
	}
	if err := c.f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	c.f = loaded
	leader := tank
	c.v = pulse(loaded, fieldCommand{Leader: &leader})
	c.enableCompanionAuto()
	if c.v.Frontier.Action != "frontier:reckoning" {
		c.fail("missing return voyage at camp")
	}
	c.turn(c.v.Frontier.Action)
	if !c.f.Rescue.Active || c.f.frontierStage().ID != step.ID || c.f.frontierCheckpoint() != cp || !c.f.near(c.f.place(cp)) {
		c.fail("lost return voyage checkpoint")
	}
}

func TestTideTactics(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "frontier:reckoning"})
	if f.Rescue.Active {
		t.Fatal("early voyage")
	}
	f = tideParty(t)
	f.frontierAction("frontier:reckoning")
	if f.Rescue.Active || f.Rescue.Reckoning {
		t.Fatal("entered voyage without accepting")
	}
	f.frontierAction("frontier:accept:voyage")
	f.frontierAction("frontier:reckoning")
	f.Rescue.Index += 3
	f.deployFrontier()
	e := f.foe(f.frontierStage().Patrol)
	f.warp(e.point)
	f.Members[2].X += 2
	if f.windupPoint(e, "Hollow note", e.point) != f.Members[2] {
		t.Fatal("did not target farthest")
	}
	f.tideImpact(e, "Hollow note", 2, 5)
	if f.Mana[2] != 72 {
		t.Fatal("no mana drain")
	}
	f.Shield = 1
	f.tideImpact(e, "Hollow note", 2, 5)
	if f.Mana[2] != 72 {
		t.Fatal("guard failed")
	}
	f.Shield = 0
	e.HP -= 20
	f.tideImpact(e, "Ebb of years", 1, 5)
	if e.HP != e.MaxHP-5 {
		t.Fatal("missing life steal")
	}
	f.tideImpact(e, "Rivet quake", 0, 10)
	if f.Attack[0] < 1 {
		t.Fatal("missing quake delay")
	}
	f.frontierAction("frontier:leave")
	if f.Rescue.Active || !f.Rescue.Reckoning {
		t.Fatal("lost return checkpoint")
	}
	f.frontierAction("frontier:reckoning")
	if !f.Rescue.Active || f.frontierStage().ID != "cf13" || !f.near(f.place("cf17")) {
		t.Fatal("wrong checkpoint")
	}
}

func TestBlackFloodPractice(t *testing.T) {
	f := tideParty(t)
	f.Rescue.Clears = len(f.rescue.Return.Tiers) - 1
	f.awardXP(f.rules.Levels[14])
	f.rest(&f.Progress)
	f.frontierAction("frontier:accept:voyage")
	f.frontierAction("frontier:reckoning")
	if !f.Rescue.Active || !f.Rescue.Reckoning || f.frame(false).Frontier.Level != 15 {
		t.Fatal("could not start Black Flood")
	}
	path := filepath.Join(t.TempDir(), "flood.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Rescue.Active || g.frame(false).Frontier.Level != 15 {
		t.Fatal("lost voyage")
	}
	for _, id := range g.Lineup[:g.Progress.Size] {
		if g.heroLevel(id) != 15 {
			t.Fatal("unexpected practice level", id, g.heroLevel(id))
		}
	}
	if target := os.Getenv("FIELD_FLOOD_PRACTICE"); target != "" {
		if err := os.Link(path, target); err != nil {
			t.Fatal(err)
		}
	}
}
