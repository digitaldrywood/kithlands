package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func (c *campaign) rescue() {
	c.t.Helper()
	c.visit("camp")
	c.startFrontier("frontier:accept:rescue", "frontier:go")
	if !c.v.Frontier.Active {
		c.fail("Confluence start")
	}
	c.rescueRoute(false)
}

func (c *campaign) startFrontier(offer, departure string) {
	c.t.Helper()
	if c.v.Frontier.Action != offer {
		c.fail("missing frontier offer " + offer)
	}
	at := c.f.anchor()
	c.input(fieldCommand{Action: offer})
	if c.f.Rescue.Active || c.f.anchor() != at || c.v.Frontier.Action != departure {
		c.fail("acceptance should unlock departure at camp")
	}
	c.turn(c.v.Frontier.Action)
}

func (c *campaign) followFrontier() {
	c.t.Helper()
	if !c.f.Rescue.Ready {
		if c.walkQuests && c.f.remoteQuestAction(c.v.Frontier.Action) {
			site := c.f.place(c.f.frontierStage().ID)
			if c.v.Frontier.Action != "use:"+site.ID {
				c.fail("unexpected frontier destination")
			}
			if len(c.f.path) == 0 {
				c.approaches++
				c.input(fieldCommand{Go: true, point: site.point})
			} else {
				c.turn("")
			}
			return
		}
		c.turn(c.v.Frontier.Action)
		return
	}
	site := c.f.frontierStage().ID
	if c.v.Frontier.Action != "use:"+site {
		c.fail("missing voyage turn-in site")
	}
	if c.v.Council == nil {
		c.turn(c.v.Frontier.Action)
	}
	if !c.f.near(c.f.place(site)) || c.v.Council == nil || len(c.v.Council.Replies) == 0 {
		c.fail("missing voyage reward dialogue")
	}
	reply := c.v.Council.Replies[0].ID
	expected := "frontier:claim"
	if c.f.Rescue.Reckoning {
		prizes := c.f.rescue.Return.Rewards
		expected += ":" + prizes[c.f.Rescue.Clears%len(prizes)].Base
	}
	if reply != expected {
		c.fail("unexpected voyage reward reply")
	}
	reward := c.v.Council.Errand
	gold, xp := c.f.Gold, c.f.Progress.XP
	c.turn("reply:" + reply)
	if reward == nil || c.f.Gold != gold+reward.Gold || c.f.Progress.XP != xp+reward.XP {
		c.fail("voyage payout did not match the offer")
	}
	if c.f.Rescue.Active || c.f.Rescue.Ready || c.f.anchor() != c.f.rules.Spawn {
		c.fail("voyage claim did not return the party to camp")
	}
}

func (c *campaign) recoverParty(route string) {
	c.f = reloadOrders(c.t, c.f)
	if route == "reclaim" {
		c.tick("recovery:release")
		c.f = reloadOrders(c.t, c.f)
		c.tick("recovery:walk")
		for range 60 {
			if c.f.canReclaim() {
				break
			}
			c.turn("")
		}
	}
	c.tick("recovery:" + route)
	if c.f.departed() {
		c.fail("failed to recover party")
	}
	c.f = reloadOrders(c.t, c.f)
	leader := tank
	c.input(fieldCommand{Leader: &leader})
}

func (c *campaign) recoverArchivist(route string) {
	c.recoverParty(route)
	if !c.f.Rescue.Active || c.f.frontierStage().Patrol != "cf_boss" {
		c.fail("lost the Archivist encounter")
	}
}

func (c *campaign) rescueRoute(stopAtBoss bool) {
	uncountered := c.skipCounters && c.f.graveyards
	checkRecovery := (c.companionsOnly || c.relaxed || uncountered) && c.f.graveyards
	initialWipes := c.wipes
	bossCounters, bossSkipped := -1, 0

	for range 750 {
		if uncountered && bossCounters < 0 && c.v.Combat && c.f.Target == "cf_boss" {
			bossCounters, bossSkipped = c.counters, c.skippedCounters
		}
		if checkRecovery && c.f.departed() {
			if c.wipes != initialWipes+1 || c.f.frontierStage().Patrol != "cf_boss" {
				c.fail("unexpected defeat before the Archivist")
			}
			if uncountered {
				if c.counters != bossCounters || c.skippedCounters <= bossSkipped {
					c.fail("expected missed counters in the first Archivist fight")
				}
				c.skipCounters = false
			}
			c.recoverArchivist("reclaim")
			c.companionsOnly = false
			c.f.graveyards = true
			if c.relaxed {
				road := pilgrimage{campaign: c, prepared: true}
				road.refit()
			}
			c.report("Reclaimed at the Archivist")
			continue
		}
		if stopAtBoss && c.v.Combat && c.f.Target == "cf_boss" && c.f.frontierWard() == "" {
			return
		}
		switch {
		case !c.v.Frontier.Active:
			if !c.v.Frontier.Done || len(c.v.Frontier.Rescued) != 3 || len(c.v.Frontier.Repaired) != 3 {
				c.fail("incomplete rescue")
			}
			if c.f.count(c.f.rescue.Reward.ID) != 1 {
				c.fail("no compass")
			}
			if uncountered && c.counters <= bossCounters {
				c.fail("expected a successful counter on the Archivist retry")
			}
			return
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0 || c.f.engaging != "":
			c.turn("")
		default:
			c.followFrontier()
		}
	}
	c.fail("Confluence timeout")
}
func TestCrownwaterRequiresBelfryQueen(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(1100)
	defeat := func(kind string) {
		t.Helper()
		i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.Kind == kind })
		if i < 0 {
			t.Fatal("missing boss", kind)
		}
		f.hit(&f.Foes[i], tank, 100000, "attack")
		if f.Marks["kill:"+kind] == 0 {
			t.Fatal("missing victory", kind)
		}
	}
	defeat("warden_hound")
	if f.Progress.BossWins != 1 {
		t.Fatal("expected Vesper to count as a boss")
	}
	for _, action := range []string{"", "frontier:accept:rescue", "frontier:go"} {
		view := pulse(f, fieldCommand{Action: action}).Frontier
		if view.Available || view.Accepted || view.Active || view.Action != "" {
			t.Fatal("Vesper unlocked Crownwater", action, view.Action)
		}
	}
	defeat("boss")
	if view := pulse(f, fieldCommand{}).Frontier; !view.Available || view.Action != "frontier:accept:rescue" {
		t.Fatal("missing offer after the Queen", view)
	}
}

func TestCrownwaterLegacyVesperBooking(t *testing.T) {
	f := tideParty(t)
	delete(f.Marks, "kill:boss")
	f.questItem("kill:warden_hound", 1)
	f.take(f.rescue.Reward.ID, 1)
	f.Rescue = rescueState{Booked: true}
	f = reloadOrders(t, f)
	if !f.Rescue.Booked || !f.frontierAvailable() {
		t.Fatal("lost existing Vesper booking")
	}
	f.frontierAction("frontier:go")
	if !f.Rescue.Active {
		t.Fatal("could not depart with existing booking")
	}
	f.exitFrontier()
	f = reloadOrders(t, f)
	if !f.frontierAvailable() || f.unstartedTrip() != "" || f.defeatedQueen() {
		t.Fatal("lost first checkpoint or invented a Queen victory", f.Rescue)
	}
}

func TestFieldConfluenceGate(t *testing.T) {
	f := fresh(t)
	pulse(f, fieldCommand{Action: "frontier:go"})
	if f.Rescue.Active {
		t.Fatal("gate unlocked too soon")
	}
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Battles = 1
	f.Progress.Wins = 1
	f.Progress.BossWins = 1
	f.questItem("kill:boss", 1)
	f.awardXP(1100)
	offer := pulse(f, fieldCommand{Action: "frontier:go"})
	if f.Rescue.Active || offer.Frontier.Action != "frontier:accept:rescue" {
		t.Fatal("entered rescue without accepting")
	}
	accepted := pulse(f, fieldCommand{Action: offer.Frontier.Action})
	if f.Rescue.Active || accepted.Frontier.Action != "frontier:go" {
		t.Fatal("rescue acceptance should leave party at camp")
	}
	v := pulse(f, fieldCommand{Action: accepted.Frontier.Action})
	if !v.Frontier.Active || v.Story.ID != "confluence" || !slices.Contains(v.Available, "cf00") {
		t.Fatal(v.Frontier)
	}
	c := campaign{t: t, f: f, v: v, low: 100}
	for range 300 {
		if f.Rescue.Index >= 5 {
			break
		}
		if c.v.Combat {
			c.fight()
		} else if f.pending != "" || c.v.Remaining > 0 {
			c.turn("")
		} else {
			c.followFrontier()
		}
	}
	if f.Rescue.Index != 5 || c.v.Frontier.Checkpoint != "cf05" {
		c.fail("field station")
	}
	tmp := filepath.Join(t.TempDir(), "expedition.json")
	if err := f.save(tmp); err != nil {
		t.Fatal(err)
	}
	b, err := f.newField(fieldShared, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Rescue.Active || b.Rescue.Index != 5 || !b.Rescue.Secured["cf_pat03"] {
		t.Fatal("lost checkpoint")
	}
	b.frontierAction("frontier:leave")
	b.frontierAction("frontier:go")
	if b.anchor() != b.place("cf05").point || b.frontierStage().ID != "cf06" {
		t.Fatal("wrong resume point")
	}
}

func TestFieldArchiveWard(t *testing.T) {
	f := fresh(t)
	f.Rescue = rescueState{Index: 15, Active: true, Secured: map[string]bool{}}
	f.deployFrontier()
	e := f.foe("cf_boss")
	f.hit(e, 0, 100, "attack")
	if e.HP != e.MaxHP {
		t.Fatal("bypassed wardens")
	}
	for i, id := range f.frontierStage().Wardens {
		want := []string{"Defeat the Ink Warden and Echo Warden", "Defeat the Echo Warden"}[i]
		var frame fieldFrame
		f.frontierFrame(&frame)
		option, ok := f.siteAction(f.place("cf16"))
		if !ok || option.Label != want || frame.Objective != want || frame.Story.Objective != want {
			t.Fatalf("warden target: %+v", frame.Story)
		}
		f.hit(f.foe(id), 0, 5000, "attack")
	}
	f.hit(e, 0, 100, "attack")
	if e.HP >= e.MaxHP {
		t.Fatal("ward failed to drop")
	}
	e.Phase = 2
	hp := e.HP
	f.hurt(e, 0, 5, true)
	if e.HP <= hp {
		t.Fatal("missing memory drain")
	}
	found := 0
	for _, event := range f.events {
		if event.DrainedFrom != "" {
			found++
			if event.DrainedFrom != "0" || event.Actor != e.ID || event.Target != e.ID || event.Kind != "mend" || event.Amount != hp-e.HP {
				t.Fatal("incorrect drain source or amount", event)
			}
		}
	}
	if found != 1 {
		t.Fatal("expected a single drain", found)
	}
	f.events = nil
	e.HP = e.MaxHP
	f.hurt(e, 0, 5, true)
	for _, event := range f.events {
		if event.DrainedFrom != "" {
			t.Fatal("full health drain", event)
		}
	}
}

func TestFieldEngineerFixture(t *testing.T) {
	fixture := os.Getenv("KITHLANDS_ENGINEER_FIXTURE")
	if fixture == "" {
		t.Skip("browser escort fixture")
	}
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins, f.Progress.Battles, f.Progress.BossWins = 1, 1, 1
	f.questItem("kill:boss", 1)
	f.awardXP(f.rules.Levels[9])
	f.Rescue = rescueState{Index: 6, Active: true, Secured: map[string]bool{}}
	for _, stage := range f.rescue.Stages[:8] {
		f.Rescue.Secured[stage.Patrol] = true
	}
	f.deployFrontier()
	f.warp(f.place("cf07").point)
	path := filepath.Join(t.TempDir(), "engineer.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, fixture); err != nil {
		t.Fatal(err)
	}
}

func TestFieldArchiveAftermath(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Wins, f.Progress.Battles, f.Progress.BossWins = 1, 1, 1
	f.questItem("kill:boss", 1)
	f.Rescue = rescueState{Index: 15, Active: true, Secured: map[string]bool{}}
	f.deployFrontier()
	s := f.frontierStage()
	f.warp(f.place(s.ID).point)
	for _, id := range s.Wardens {
		f.hit(f.foe(id), 0, 5000, "attack")
	}
	check := func(site string, visible bool) {
		t.Helper()
		r := f.frame(false).Frontier
		if r.NextSite != site || r.Aftermath != visible || visible && (r.Description != s.Aftermath || r.Objective != s.FollowUp) {
			t.Fatalf("expected site %q with aftermath %t, got %+v", site, visible, r)
		}
	}
	check("cf16", false)
	f.hit(f.foe(s.Patrol), 0, 5000, "attack")
	check("cf16", true)
	f = reloadOrders(t, f)
	check("cf16", true)
	if fixture := os.Getenv("KITHLANDS_REEFGLASS_FIXTURE"); fixture != "" {
		path := filepath.Join(t.TempDir(), "reefglass.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(path, fixture); err != nil {
			t.Fatal(err)
		}
	}
	f.frontierAction("frontier:leave")
	check("", false)
	f = reloadOrders(t, f)
	f.frontierAction("frontier:go")
	check("cf16", true)
	f.warp(f.place(s.ID).point)
	pulse(f, fieldCommand{Action: "use:" + s.ID})
	check("cf17", false)
	f = reloadOrders(t, f)
	check("cf17", false)
}

func TestFieldConfluenceResumeEveryStation(t *testing.T) {
	if testing.Short() {
		t.Skip("full rescue replay")
	}
	t.Run("proactive", func(t *testing.T) { resumeStations(t, true, "") })
	t.Run("manual", func(t *testing.T) { resumeStations(t, false, "") })
	t.Run("recover", func(t *testing.T) { resumeStations(t, false, "camp") })
	for _, route := range []string{"reclaim", "revive"} {
		t.Run(route, func(t *testing.T) { resumeStations(t, false, route) })
	}
}

func (c *campaign) enableCompanionAuto() {
	for _, slot := range []int{striker, healer} {
		c.v = pulse(c.f, fieldCommand{Order: &fieldOrder{Mode: "switch", Hero: c.f.Lineup[slot], Switch: "auto"}})
		if c.v.Party[slot].Tactic.Switch != "auto" {
			c.fail("companion order rejected")
		}
	}
}

func resumeStations(t *testing.T, proactive bool, route string) {
	recovery := route != ""
	live := route == "reclaim" || route == "revive"
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Progress.Battles = 2
	f.Progress.Wins = 2
	f.Progress.BossWins = 1
	f.questItem("kill:boss", 1)
	f.awardXP(f.rules.Levels[9])
	worldSeed := f.Seed
	const manaNecklaceSeed = 2
	f.Seed = manaNecklaceSeed
	equipTrialNecklaces(t, f)
	f.Seed = worldSeed
	pulse(f, fieldCommand{Action: "frontier:accept:rescue"})
	v := pulse(f, fieldCommand{Action: "frontier:go", Formation: "spread"})
	c := campaign{t: t, f: f, v: v, low: 100, walkQuests: live}

	if proactive {
		c.enableCompanionAuto()
	}
	path := filepath.Join(t.TempDir(), "checkpoints.json")
	saved := map[string]bool{}
	retried := false
	for range 800 {
		c.f.graveyards = live
		if c.f.departed() {
			if !live || retried || c.wipes != 1 || c.f.frontierStage().Patrol != "cf_boss" || c.f.count("reefglass") != 0 {
				c.fail("unexpected defeat")
			}
			c.recoverArchivist(route)
			c.enableCompanionAuto()
			retried = true
			continue
		}
		if !c.v.Frontier.Active {
			if live || c.v.Frontier.Done || !recovery || retried || c.wipes != 1 {
				break
			}
			// Save after defeat and recover once through real camp orders.
			cp := c.f.frontierCheckpoint()
			step := c.f.frontierStage()
			if step.Patrol != "cf_boss" || !saved[cp] || c.f.count("reefglass") != 0 {
				c.fail("unexpected defeat or early reward")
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
			c.turn("frontier:go")
			if !c.v.Frontier.Active || c.v.Frontier.Checkpoint != cp || c.f.frontierStage().ID != step.ID || !c.f.near(c.f.place(cp)) {
				c.fail("wrong station after defeat")
			}
			retried = true
			continue
		}
		if c.v.Combat {
			// Keep the manual rotation as its own route. Only the recovery
			// run withholds player specials at the first Archivist attempt.
			c.companionsOnly = recovery && !retried && c.f.Target == "cf_boss"
			c.fight()
			continue
		}
		if c.f.pending != "" || c.v.Remaining > 0 {
			c.turn("")
			continue
		}
		cp := c.v.Frontier.Checkpoint
		if !saved[cp] {
			before := c.v.Frontier
			if err := c.f.save(path); err != nil {
				t.Fatal(err)
			}
			var err error
			c.f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			c.turn("frontier:leave")
			c.turn("frontier:go")
			for _, slot := range []int{striker, healer} {
				if (proactive || retried) && c.v.Party[slot].Tactic.Switch != "auto" {
					c.fail("lost companion order on resume")
				}
			}
			if c.v.Formation != "spread" || c.v.Frontier.NextSite != before.NextSite || c.v.Frontier.Checkpoint != cp || !c.f.near(c.f.place(cp)) {
				c.fail("checkpoint did not resume")
			}
			if c.f.frontierSite(c.f.place("cf18")); c.v.Frontier.NextSite != "cf18" && c.f.Rescue.Index != before.Stage-1 {
				c.fail("skipped directly to reward")
			}
			saved[cp] = true
		}
		c.followFrontier()
	}
	if recovery != retried || (!recovery && c.wipes != 0) {
		c.fail("expected a checkpoint recovery against the Archivist")
	}
	if !c.v.Frontier.Done || len(saved) != 5 || c.f.count("reefglass") != 1 {
		c.fail("checkpoint playthrough")
	}
	before, xp := c.f.Gold, c.f.Progress.XP
	c.f = reloadOrders(t, c.f)
	c.turn("reply:frontier:claim")
	c.turn("frontier:go")
	if c.f.Rescue.Active || c.f.Gold != before || c.f.Progress.XP != xp || c.f.count("reefglass") != 1 {
		t.Fatal("reward replay")
	}
}
