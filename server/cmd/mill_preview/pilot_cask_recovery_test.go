package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEarnedCaskRecovery(t *testing.T) {
	root := os.Getenv("KITHLANDS_CASK_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_CASK_REPLAY to a folder with the earned solo183.json Mint save")
	}
	dir := trialBandDir(t)
	p, _ := reservePilot(t, filepath.Join(root, "solo183.json"), dir)
	p.continuous = true
	p.f.graveyards = true
	pilotShoalRoute(p, dir, 0, nil, "", "shoal_salt")
	f := p.f
	if p.v.Level != 16 || len(p.v.Party) != 1 || p.wipes != 0 {
		p.fail("expected a clean solo journey to Shale Bank")
	}
	cask := f.place(shoalPrefix + "cask")
	safe := cask.add(point{X: 12, Z: -2})
	walkShore(p.campaign, []point{safe})
	p.input(fieldCommand{Target: "scout:shoal_slug"})
	for k := 0; k < 300 && p.v.Focus != nil && !p.v.Focus.ApproachRisk; k++ {
		p.tick("")
	}
	if p.v.Focus == nil || !p.v.Focus.ApproachRisk || !slices.Contains(p.v.Focus.AssistIDs, "shoal_hound") {
		p.fail("no linked pull warning")
	}
	xp, gold, bags, gear := f.Progress.XP, f.Gold, maps.Clone(f.Goods), slices.Clone(f.Equipment)
	save := func(stage string) {
		if out := os.Getenv("KITHLANDS_CASK_PROOF"); out != "" {
			if err := p.f.writeSave(filepath.Join(out, stage+".json"), os.Link); err != nil {
				t.Fatal(err)
			}
		}
	}
	check := func() {
		if p.f.Progress.XP != xp || p.f.Gold != gold || !maps.Equal(p.f.Goods, bags) || !slices.Equal(p.f.Equipment, gear) || p.f.Marks["accepted:shoal_salt"] != 1 || p.f.done("shoal_salt") {
			p.fail("lost progress or inventory")
		}
	}
	save("risk")
	p.input(fieldCommand{Go: true, point: cask.point})
	linked := false
	for range 450 {
		if f.departed() {
			break
		}
		slug, hound := f.foe("shoal_slug"), f.foe("shoal_hound")
		if slug != nil && hound != nil && slug.Chasing && hound.Chasing {
			linked = true
		}
		p.tick("")
	}
	if !linked || p.wipes != 1 || p.v.Afterlife == nil || p.v.Afterlife.Stage != "fallen" || len(p.v.Afterlife.Hits) == 0 {
		p.fail(fmt.Sprintf("missing linked defeat linked=%v wipes=%d", linked, p.wipes))
	}
	check()
	save("fallen")
	body := f.anchor()
	grave := f.shoalGrave(body)
	t.Logf("Fallen at %.1fs %v XP=%d gold=%d", f.Elapsed, body, xp, gold)
	for _, hit := range p.v.Afterlife.Hits {
		t.Logf("%s · %s · %d damage", hit.Enemy, hit.Cast, hit.Damage)
	}
	trialCheckpoint(p, dir)
	t.Run("graveyard", func(t *testing.T) {
		revival, _ := earnedDrillFrom(t, dir, p.path, "graveyard")
		revival.f.graveyards = true
		revival.tick("recovery:revive")
		a := revival.v.Afterlife
		if a == nil || a.Stage != "weak" || a.Remaining != weaknessDuration || revival.f.anchor() != grave.point || revival.v.Combat || revival.f.Gold != gold || revival.f.Progress.XP != xp || !maps.Equal(revival.f.Goods, bags) || !slices.Equal(revival.f.Equipment, gear) {
			revival.fail("invalid graveyard revival")
		}
		t.Log(revival.v.Message)
	})
	p.tick("recovery:release")
	r := p.v.Afterlife
	if r == nil || r.Stage != "spirit" || f.anchor() != grave.point || r.Next == nil || len(r.Route) == 0 || r.Route[len(r.Route)-1].dist(body) > .01 {
		p.fail("missing route to body")
	}
	t.Logf("Spirit at %s %.1fm to body via %d markers · %s", grave.Name, r.Distance, len(r.Route), p.v.Message)
	save("spirit")
	p.continuous = false
	trialCheckpoint(p, dir)
	p.f.graveyards = true
	f = p.f
	p.tick("recovery:walk")
	for range 500 {
		if f.canReclaim() {
			break
		}
		if p.v.Combat {
			p.fail("spirit pulled a patrol")
		}
		p.tick("")
	}
	if !f.canReclaim() || !p.v.Afterlife.CanReclaim {
		p.fail("no reclaim prompt")
	}
	save("body")
	p.continuous = true
	trialCheckpoint(p, dir)
	for _, move := range []string{"stay", "follow"} {
		t.Run(move, func(t *testing.T) {
			retry, _ := earnedDrillFrom(t, dir, p.path, move)
			retry.f.graveyards = true
			slug := retry.f.foe("shoal_slug")
			if slug == nil {
				retry.fail("missing patrol at the body")
			}
			near := body.toward(slug.point, reclaimReach-.6)
			retry.input(fieldCommand{Go: true, point: near})
			for k := 0; k < 40 && retry.f.anchor().dist(near) > .1; k++ {
				retry.tick("")
			}
			if !retry.f.canReclaim() || !retry.f.inPatrolRange(retry.f.anchor()) {
				retry.fail("missed the dangerous side of the body")
			}
			retry.tick("recovery:reclaim")
			if retry.v.Escape == nil || retry.f.ReturningGrace <= 0 {
				retry.fail("missing escape arrow")
			}
			if out := os.Getenv("KITHLANDS_CASK_PROOF"); move == "follow" && out != "" {
				if err := retry.f.writeSave(filepath.Join(out, "arrow.json"), os.Link); err != nil {
					t.Fatal(err)
				}
			}
			start := retry.f.Elapsed
			t.Logf("%s from %v toward %v", move, retry.f.anchor(), *retry.v.Escape)
			for range 80 {
				if retry.v.Combat {
					break
				}
				input := fieldCommand{}
				if move == "follow" && retry.f.Elapsed-start >= 1 && retry.v.Escape != nil {
					delta := retry.v.Escape.sub(retry.f.anchor())
					input.DX, input.DZ = delta.X, delta.Z
				}
				retry.input(input)
			}
			t.Logf("%s after %.1fs at %v combat=%t", move, retry.f.Elapsed-start, retry.f.anchor(), retry.v.Combat)
			if retry.f.ReturningGrace > 0 || retry.v.Combat != (move == "stay") || retry.f.Elapsed-start < reclaimProtection-.01 {
				retry.fail("unexpected second pull after reclaim")
			}
		})
	}
	p.tick("recovery:reclaim")
	check()
	if p.v.Afterlife != nil || f.ReturningGrace <= 0 || p.v.Party[0].HP != p.v.Party[0].MaxHP || p.v.Combat {
		p.fail("unsafe reclaim")
	}
	t.Logf("Reclaimed %.1fs at %v · %s", f.Elapsed, f.anchor(), p.v.Message)
	save("grace")
	for range 10 {
		p.tick("")
	}
	p.input(fieldCommand{Go: true, point: safe})
	for range 100 {
		if p.v.Combat {
			p.fail("second pull while backing away from corpse")
		}
		if f.ReturningGrace == 0 && f.anchor().dist(safe) < .2 {
			break
		}
		p.tick("")
	}
	if f.anchor().dist(safe) > .2 || f.ReturningGrace > 0 {
		p.fail("could not leave the cask")
	}
	save("safe")
	p.input(fieldCommand{Target: "scout:shoal_slug"})
	for k := 0; k < 250 && p.v.Focus != nil && p.v.Focus.ApproachRisk; k++ {
		p.tick("")
	}
	if p.v.Focus == nil || p.v.Focus.ApproachRisk {
		p.fail("no safe retry")
	}
	p.continuous = true
	pilotCaskToLoft(p)
	pilotBolts(p, 0, "")
	if p.wipes != 1 || !p.f.done(p.f.secondToll.shoals.bolts.Quest.ID) {
		p.fail("could not reach Olin after reclaim")
	}
	save("olin")
	t.Logf("Olin %.1fs L%d XP=%d gold=%d wipes=%d kills=%d", p.f.Elapsed, p.v.Level, p.f.Progress.XP, p.f.Gold, p.wipes, p.kills)
}

func pilotCaskToLoft(p *pilgrimage) {
	c := p.campaign
	for i := 3; i <= 7; i++ {
		j := c.f.secondToll.shoals.Jobs[i]
		q := j.Quest
		if i == 6 {
			pierChoice(c, shoalPrefix+"cod", ":cross")
		}
		if i > 3 {
			p.visit(c.f.shoalGrave(c.f.anchor()).ID)
			c.acceptQuest(q.ID)
		}
		for n := range j.Steps {
			s := c.f.shoalStep(i, n)
			mintGuide(p, q.ID, s.Site, true)
			press := func(k int) { pierChoice(c, s.Site, ":"+c.f.shoalAnswer(i, n, k, s)) }
			if i == 3 && n == 1 {
				pilotQuietBoards(c)
				press(s.Correct)
			} else if i == 5 && n == 1 {
				tone := int(c.f.Seed & 1)
				press(tone)
				press(1 - tone)
				press(tone)
			} else {
				press(s.Correct)
			}
			if c.wipes != 1 || c.f.progress(q) != n+1 {
				c.fail("unable to resume at " + s.Site)
			}
			if c.v.Party[0].HP*2 < c.v.Party[0].MaxHP && c.f.shoalTime() == 0 {
				p.visit(c.f.shoalGrave(c.f.anchor()).ID)
			}
		}
		c.visit(q.NPC)
		if c.f.secondToll.shoals.Slots[q.ID] != "" {
			p.turnInFitting(q, 0)
			c.equipFitting(q)
		} else {
			c.claim(q.ID)
		}
		if !c.f.done(q.ID) {
			p.fail("missing hand-in " + q.ID)
		}
	}
}
