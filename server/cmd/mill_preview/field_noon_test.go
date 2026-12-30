package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNoonBoat(t *testing.T) {
	for i, role := range []string{"school", "crew"} {
		t.Run(role, func(t *testing.T) {
			f := marchingTrio(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[8] - f.Progress.XP)
			f.rest(&f.Progress)
			h := f.secondToll.hearing
			f.questItem("done:"+h.After, 1)
			for _, j := range h.Jobs {
				f.questItem("done:"+j.Quest.ID, 1)
			}
			f.questItem("toll:ruling", i+1)
			f.questItem("toll:cut", i)
			f.warp(f.place("vale_reeve").point)
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "river.json")}
			for j := range h.Noon.Jobs {
				pilotNoon(p, i, j, i == 1, "")
			}
		})
	}
}

func pilotNoon(p *pilgrimage, route, i int, linked bool, root string) {
	c := p.campaign
	d := p.f.secondToll.hearing.Noon
	q := d.Jobs[i]
	start, kills := c.f.Elapsed, c.kills
	save := func(label string) {
		if root != "" {
			path := filepath.Join(root, fmt.Sprintf("%d-%s.json", route, label))
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				p.t.Fatal(path)
			}
			if err := c.f.save(path); err != nil {
				p.t.Fatal(err)
			}
		}
	}
	c.acceptQuest(q.ID)
	save(q.ID)
	say := func(site string, n, choice int) {
		pierChoice(c, site, fmt.Sprintf(":noon:%d:%d:%d", i, n, choice))
	}
	fight := func(n int) {
		for range 450 {
			if c.f.progress(q) > n {
				return
			}
			if c.wipes > 0 {
				break
			}
			c.fight()
		}
		c.fail("lost " + q.ID)
	}
	bank := 1 - route
	switch i {
	case 0:
		say(d.Log.Site, 0, 0)
		say(d.Caches[route].Site, 1, 0)
		say(d.Admit.Site, 2, 0)
		if c.f.progress(q) != 2 || c.v.Council == nil || c.v.Council.Question != d.Admit.Retry {
			c.fail("guess accepted")
		}
		say(d.Admit.Site, 2, d.Admit.Correct)
	case 1:
		say(d.Pick.Site, 0, route)
		path := d.Paths[route]
		for n, m := range path.Marks {
			var beacon *fieldSite
			for _, row := range c.v.Quests {
				if row.ID == q.ID {
					beacon = row.Beacon
					break
				}
			}
			if beacon == nil || beacon.point != m || beacon.Name != path.Titles[n] {
				c.fail(fmt.Sprintf("wrong marker at %d: %+v", n, beacon))
			}
			valeWalk(c, beacon.point, "")
			if c.f.Marks[noonTrack] != n+1 {
				c.fail(fmt.Sprintf("missed %d %v", n, m))
			}
			if n == 1 {
				save("boards")
				p.checkpoint("Halfway along the boards")
			}
		}
		say(path.Finish.Site, 2, 0)
	case 2:
		say(d.Roll.Site, 0, bank)
		c.visit(d.Plans[bank].Site)
		if c.provisioned {
			(&homelandPilot{c: c}).recover()
			c.visit(d.Plans[bank].Site)
		}
		save("guard")
		replyPier(c, d.Plans[bank].Site, ":noon:2:1:0")
		fight(2)
		say(d.Plans[bank].Site, 3, 0)
	case 3:
		c.visit(d.Plans[route].Site)
		if c.provisioned {
			(&homelandPilot{c: c}).recover()
			c.visit(d.Plans[route].Site)
		}
		save("harl")
		if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
			c.fail("missing counter")
		}
		idx := 0
		if linked {
			idx = 1
		}
		replyPier(c, d.Plans[route].Site, fmt.Sprintf(":noon:3:0:%d", idx))
		save("battle")
		fight(1)
		say(d.Charter.Site, 2, route)
	}
	c.visit(q.NPC)
	c.claim(q.ID)
	p.checkpoint(q.Name)
	c.t.Logf("%s %.1fs %d kills", q.ID, c.f.Elapsed-start, c.kills-kills)
	if i == 3 {
		if !c.f.done(q.ID) || c.f.Marks[noonCharter] != route+1 {
			c.fail("missing charter")
		}
		save("done")
		pierChoice(c, d.Charter.Site, ":noon:out")
		if !c.f.near(c.f.place(d.Plans[bank].Site)) || c.f.anchor() != d.Landings[bank] {
			c.fail("incorrect landing")
		}
		pierChoice(c, d.Plans[bank].Site, ":noon:back")
		if !c.f.near(c.f.place(d.Charter.Site)) || c.f.anchor() != d.Mill {
			c.fail("incorrect return")
		}
	}
}

func TestPilotNoon(t *testing.T) {
	root := os.Getenv("KITHLANDS_NOON_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_NOON_SAVES to an empty directory")
	}
	for i, name := range []string{"register", "crossing"} {
		t.Run(name, func(t *testing.T) {
			c := pilotFounder(t, "cleave")
			pilotLesson(c)
			pilotSupply(c)
			c.visit("camp")
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "river.json"), bonds: 1}
			pilotValeCharter(p, i, i == 1, root)
		})
	}
}

func TestNoonRecovery(t *testing.T) {
	for route := range 2 {
		f := marchingTrio(t)
		f.openSchool()
		f.awardXP(f.rules.Levels[8] - f.Progress.XP)
		f.rest(&f.Progress)
		h := f.secondToll.hearing
		d := h.Noon
		f.Marks = map[string]int{"done:" + h.After: 1, "toll:ruling": route + 1}
		for _, j := range h.Jobs {
			f.Marks["done:"+j.Quest.ID] = 1
		}
		for _, id := range append(noonGuards[:], noonForemen[:]...) {
			if f.foe(id) != nil {
				t.Fatal("premature fight", id)
			}
		}
		burden := d.Jobs[1]
		f.Marks["done:"+d.Jobs[0].ID] = 1
		f.Marks["accepted:"+burden.ID] = 1
		f.Marks[burden.Event] = 1
		f.Marks[noonCargo] = route + 1
		path := d.Paths[route]
		for _, m := range path.Marks[:2] {
			f.warp(m)
			f.walkNoon()
		}
		f.warp(f.place(d.Log.Site).point)
		f.walkNoon()
		f.walkNoon()
		if f.noonMarker() != 1 || f.Marks[noonReturn] != 1 || f.progress(burden) != 1 {
			t.Fatal("lost checkpoint")
		}
		f = reloadOrders(t, f)
		f.warp(path.Marks[1])
		f.rider = f.Lineup[0]
		f.walkNoon()
		if f.noonMarker() != 1 || f.Marks[noonReturn] != 1 {
			t.Fatal("mounted advance")
		}
		f.rider = ""
		f.walkNoon()
		if f.noonMarker() != 2 || f.Marks[noonReturn] != 0 {
			t.Fatal("could not resume")
		}
		f.Marks["done:"+burden.ID] = 1
		f.Marks[burden.Event] = burden.Goal
		f.Marks["done:"+d.Jobs[2].ID] = 1
		f.Marks["accepted:"+d.Jobs[3].ID] = 1
		f.Marks[noonSecured] = 2 - route
		f.Marks[noonCargo] = 2 - route
		site := d.Plans[route].Site
		f.warp(f.place(site).point)
		if card := f.tollHearingCard(f.place(site)); card == nil || len(card.Replies) != 1 || card.Replies[0].Label != d.Paired[route] {
			t.Fatal("wrong cargo unlocked helper")
		}
		f.Marks["done:river_vote"] = 1
		use(t, f, site)
		card := f.tollCard()
		if card == nil || len(card.Replies) != 2 || card.Replies[0].Label != d.Extra[route] {
			t.Fatal("missing help under prior vote")
		}
		cmd := fieldCommand{Action: "reply:" + card.Replies[0].ID}
		pulse(f, cmd)
		pulse(f, cmd)
		if f.Marks[noonGuardActive] != 0 || f.Marks[noonHarlActive] != route+1 || f.progress(d.Jobs[3]) != 1 {
			t.Fatal("invalid relief")
		}
		f = reloadOrders(t, f)
		if f.foe(noonGuards[route]) != nil || f.foe(noonForemen[route]) == nil {
			t.Fatal("wrong fighters after reload")
		}
	}
}

func pilotValeCharter(p *pilgrimage, i int, recruit bool, root string) {
	c := p.campaign
	p.checkpoint("First supplies")
	pilotToll(c, i+1)
	p.checkpoint("Die delivered")
	h, d := c.f.secondToll.hearing, c.f.secondToll.pier.barge
	for _, j := range []riverJob{d.Jobs[0], d.Jobs[1], h.Jobs[0], h.Jobs[1], d.Jobs[2], d.Jobs[3], h.Jobs[2], h.Jobs[3]} {
		pilotRiverJob(p, j, i)
	}
	pilotNoon(p, i, 0, false, root)
	pilotRiverJob(p, d.Jobs[4], i)
	pilotRiverJob(p, h.Jobs[4], i)
	pilotNoon(p, i, 1, false, root)
	pilotRiverJob(p, d.Jobs[5], i)
	pilotRiverJob(p, h.Petitions[i], i)
	p.prepared, c.provisioned = true, true
	p.refit()
	pilotNoon(p, i, 2, false, root)
	if recruit {
		for _, id := range []string{"rook", "mira"} {
			p.visit("camp")
			p.recruit(id)
		}
		p.orders()
	}
	if p.v.Level < 9 {
		pilotPier(c)
	}
	p.refit()
	if p.v.Level < 9 {
		pilotWinchCaller(c)
	}
	if p.v.Level < 9 {
		p.patrolQuests("letter")
		p.patrolQuests("watch")
	}
	p.refit()
	pilotNoon(p, i, 3, recruit, root)
}
