package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type homelandJourney struct {
	home, job, first, later string
	early                   func(*campaign, bool)
	visit                   func(*campaign, int)
}

func homelandJourneys() []homelandJourney {
	return []homelandJourney{
		{"rook", "flame", "nursery_", "flue_", pilotNurseryRoute, pilotFlue},
		{"mira", "spring", "apiary_", "swarm_", pilotApiaryRoute, pilotSwarm},
		{"brin", "ward", "plumb_", "quorum_", pilotPlumbRoute, pilotQuorum},
		{"kest", "chain", "roost_", "lift_", pilotRoostRoute, pilotLift},
		{"fenn", "barrier", "conch_", "choir_", pilotConchRoute, pilotChoir},
		{"vara", "frost", "testimony_", "hearing_", pilotTestimonyRoute, pilotHearing},
		{"oren", "cleave", "reedway_", "grovewalk_", pilotReedwayRoute, pilotGrovewalk},
		{"sol", "oath", "assay_", "wage_", pilotAssayRoute, pilotWage},
	}
}

func TestPilotHomecoming(t *testing.T) {
	if os.Getenv("KITHLANDS_HOMECOMING") != "1" {
		t.Skip("set KITHLANDS_HOMECOMING=1 for eight founder journeys")
	}
	for i, plan := range homelandJourneys() {
		compare := plan.job == "chain" || plan.job == "frost" || plan.job == "cleave"
		run := func(t *testing.T, party bool) {
			g := testGame(t)
			g.chooseFounder = true
			path := filepath.Join(t.TempDir(), plan.home+".json")
			f, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f.Seed = 2048
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			if !c.v.Creating || len(c.v.Party) != 0 {
				t.Fatal("expected blank adventure")
			}
			c.tick("create:" + plan.home + ":" + plan.job + ":Dara")
			checkFounderInventory(t, c.v)
			if c.v.Level != 1 || f.soloID() != plan.home || f.hero(plan.home).ClassID != plan.job {
				c.fail("wrong founder")
			}
			p := &pilgrimage{campaign: c, path: path, prepared: true}
			plan.early(c, true)
			early := homecomingPayouts(c, plan.first)
			if c.v.Visiting == plan.home {
				c.turn("story:leave")
			}
			if !c.f.completedOrigin(plan.home) {
				p.recruit(plan.home)
			}
			p.visit("camp")
			p.checkpoint("Three hometown jobs")
			firstDone := c.f.Elapsed
			if c.downs != 0 {
				c.fail("unexpected starter death")
			}
			homecomingVale(p, party)
			if c.f.departed() || c.downs != c.wipes || c.wipes > 1 || c.wipes > 0 && (!compare || party) {
				c.fail("unsafe Vale route")
			}
			downs := c.downs
			p.checkpoint("Return invitation")
			index := slices.IndexFunc(c.v.Roster, func(hero fieldHero) bool { return hero.ID == plan.home })
			if index < 0 {
				c.fail("missing founder")
			}
			invite := c.v.Roster[index].PendingWatch
			if invite == nil || !invite.Offer || invite.Level != 4 || !strings.HasPrefix(invite.ID, plan.later) || invite.Action != "story:visit:"+plan.home+":"+invite.ID {
				c.fail("missing fourth quest invitation")
			}
			c.turn(invite.Action)
			if c.v.Visiting != plan.home || c.v.Pinned != invite.ID || len(c.f.path) > 0 || !maps.Equal(early, homecomingPayouts(c, plan.first)) {
				c.fail("return lost progress or pinned a walking route")
			}
			returned := c.f.Elapsed
			plan.visit(c, i%2+1)
			paid := homecomingPayouts(c, plan.later)
			xp, gold := c.f.Progress.XP, c.f.Gold
			c.turn("story:leave")
			if c.f.errandID() != "" || c.f.pendingWatch(plan.home) != nil {
				c.fail("stale hometown job")
			}
			p.checkpoint("Six hometown jobs")
			c.turn("story:visit:" + plan.home)
			if c.v.Visiting != plan.home || !maps.Equal(early, homecomingPayouts(c, plan.first)) || !maps.Equal(paid, homecomingPayouts(c, plan.later)) || c.f.Progress.XP != xp || c.f.Gold != gold {
				c.fail("payout changed on revisit")
			}
			c.turn("story:leave")
			if c.f.errandID() != "" || c.f.departed() || c.downs != downs {
				c.fail("unsafe homecoming")
			}
			t.Logf("HOMECOMING %s %s level=%d xp=%d total=%.1f first=%.1f vale=%.1f second=%.1f low=%d%% downs=%d party=%t", plan.home, plan.job, c.v.Level, xp, c.f.Elapsed, firstDone, returned-firstDone, c.f.Elapsed-returned, c.low, c.downs, party)
		}
		t.Run(plan.home, func(t *testing.T) { run(t, false) })
		if compare {
			t.Run(plan.home+"-party", func(t *testing.T) { run(t, true) })
		}
	}
}

func homecomingPayouts(c *campaign, prefix string) map[string]questPayout {
	c.t.Helper()
	paid := map[string]questPayout{}
	for _, row := range c.v.Quests {
		if !strings.HasPrefix(row.ID, prefix) {
			continue
		}
		receipt := c.f.PaidQuests[row.ID]
		if !row.Done || row.Offer || row.Ready || !c.f.done(row.ID) || receipt.Name != row.Name || receipt.Loot == "" {
			c.fail("unsettled journal entry " + row.ID)
		}
		paid[row.ID] = receipt
	}
	if len(paid) != 3 {
		c.fail("missing journal history for " + prefix)
	}
	return paid
}

func homecomingVale(p *pilgrimage, party bool) {
	p.t.Helper()
	p.refit()
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	pilotToll(p.campaign, tollClerk)
	if p.v.Level < 5 {
		p.route("market", "buy:mint", "buy:brook")
		p.acceptQuest("soup")
		p.visit("hearth")
		p.learnSecondary("Cooking")
		p.route("make:broth", "warden", "quest:soup")
	}
	p.visit("camp")
	if party {
		partner := "brin"
		if p.f.Company[0].Role == p.f.hero(partner).Role {
			partner = "kest"
		}
		p.recruit(partner)
		p.visit("camp")
		p.recruit("mira")
		p.visit("camp")
		if len(p.v.Party) != 3 {
			p.fail("missing quarry team")
		}
		p.orders()
		p.refit()
	}
	pilotSmith(p.campaign)
	p.refit()
	if p.v.Level < 6 || party {
		p.patrolQuests("mine")
	}
	p.visit("camp")
	if p.v.Level < 6 {
		p.fail("Vale jobs short of level six")
	}
}
