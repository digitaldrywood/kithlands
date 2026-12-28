package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sideFounder(t *testing.T, home, job string, early func(*campaign, bool)) *pilgrimage {
	t.Helper()
	if os.Getenv("KITHLANDS_SIDE") != "1" {
		t.Skip("set KITHLANDS_SIDE=1 for fresh side journeys")
	}
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), home+".json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	f.Seed = 2048
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
	if !c.v.Creating || len(c.v.Party) > 0 {
		c.fail("expected blank save")
	}
	c.tick("create:" + home + ":" + job + ":Dara")
	checkFounderInventory(t, c.v)
	if c.v.Level != 1 || f.soloID() != home || f.hero(home).ClassID != job {
		c.fail("unexpected founder")
	}
	p := &pilgrimage{campaign: c, path: path, prepared: true}
	early(c, true)
	if c.v.Visiting == home {
		c.turn("story:leave")
	}
	if !c.f.completedOrigin(home) {
		p.recruit(home)
	}
	p.visit("camp")
	p.checkpoint("Side invitation")
	return p
}

func sideVale(p *pilgrimage, home, job string) {
	p.t.Helper()
	p.turn("story:leave")
	p.checkpoint("Before the Vale")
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
	if p.v.Level < 5 {
		p.fail("level five expected")
	}
	p.checkpoint("Back from the Vale")
	p.turn("story:visit:" + home + ":" + job)
}

func sideReceipt(p *pilgrimage, home, first, last, form string) {
	p.t.Helper()
	p.turn("story:leave")
	p.checkpoint("Both side jobs")
	id := p.f.PaidQuests[last].GearID
	if len(p.f.sideInvitations(home)) != 0 || p.f.PaidQuests[first].Loot == "" || p.f.PaidQuests[last].Loot == "" || p.downs != 0 {
		p.fail("missing side receipt or unsafe journey")
	}
	p.t.Logf("SIDE %s level=%d xp=%d total=%.1fs minimum=%d%% downs=%d", home, p.v.Level, p.f.Progress.XP, p.f.Elapsed, p.low, p.downs)
	if form == "" {
		return
	}
	for _, item := range p.f.Equipment {
		if id != "" && item.ID == id && item.Form == form && p.f.proficiency(p.f.hero(home), item) == "" {
			return
		}
	}
	p.fail("lost fitted side reward")
}

func sidePaths(t *testing.T, home, first, second string) {
	t.Helper()
	f := fresh(t)
	for _, site := range f.world.Sites {
		if !strings.HasPrefix(site.ID, first) && !strings.HasPrefix(site.ID, second) {
			continue
		}
		p := f.story(home).Start
		for _, next := range f.mesh.route(p, site.point) {
			if !f.mesh.clear(p, next) {
				t.Errorf("blocked %s at %v", site.ID, next)
			}
			p = next
		}
		if p.dist(site.point) > .01 {
			t.Errorf("unreachable %s got %v", site.ID, p)
		}
	}
}
