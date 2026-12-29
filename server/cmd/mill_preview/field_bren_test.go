package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func pilotBren(p *pilgrimage, side int) {
	c := p.campaign
	guide := fellowID("alden", 0)
	c.visit("camp")
	c.turn("story:visit:alden:" + guide)
	c.visit(guide)
	if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
		c.fail("missing cargo choice")
	}
	c.turn("reply:" + c.v.Council.Replies[side].ID)
	for range 390 {
		if c.f.guideReady("alden") {
			break
		}
		switch {
		case c.v.Combat:
			c.fight()
		case len(c.f.path) > 0 || c.f.pending != "" || c.v.Remaining > 0:
			c.turn("")
		case strings.HasPrefix(c.v.Story.Action, "use:aid_alden_"):
			c.turn(c.v.Story.Action)
		default:
			c.fail("missing escort target")
		}
	}
	if !c.f.guideReady("alden") || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, c.f.secondToll.pier.barge.Bren.Invite) {
		c.fail("no lead to Ruth")
	}
	c.turn("reply:aid:claim:alden")
	c.turn("story:leave")
	p.checkpoint("Bren's letter")
}

func pilotSalvage(p *pilgrimage, side, lease int) {
	c := p.campaign
	d := &c.f.secondToll.pier.barge.Bren
	q := d.Quest
	start := c.f.Elapsed
	c.acceptQuest(q.ID)
	choose := func(k int) {
		n := c.f.progress(q)
		s := c.f.brenStep(n)
		mintGuide(p, q.ID, s.Site, false)
		pierChoice(c, s.Site, fmt.Sprintf(":bren:%d:%d:%d:%d", n, c.f.Marks[brenSling], c.f.Marks[brenLease], k))
	}
	for i, s := range d.Routes[side].Steps {
		choose(1 - s.Correct)
		if c.v.Council == nil || c.v.Council.Question != s.Retry || c.f.progress(q) != i {
			c.fail("missed hint " + s.Site)
		}
		choose(s.Correct)
		if i == 0 {
			choose(0)
			c.turn("reply:toll:" + s.Site + ":bren:0:1:0:0")
			if c.f.Marks[brenSling] != 2 {
				c.fail("stale load")
			}
			p.checkpoint("Sling counterweight")
			choose(0)
			choose(1)
			choose(2 - 2*side)
		}
		if c.f.progress(q) != i+1 {
			c.fail("lost claim " + s.Site)
		}
	}
	choose(1 - lease)
	p.checkpoint("Unsigned lease")
	if c.v.Willowbank != "" {
		c.fail("lease appeared before signing")
	}
	choose(1)
	if c.f.brenPlan() != lease || c.f.progress(q) != q.Goal-1 {
		c.fail("cannot reconsider")
	}
	choose(0)
	c.visit(q.NPC)
	xp, gold := c.f.Progress.XP, c.f.Gold
	c.claim(q.ID)
	c.turn("reply:complete:" + q.ID)
	if c.f.Progress.XP != xp+q.XP || c.f.Gold != gold+q.Gold {
		c.fail("duplicate or missing payment")
	}
	p.checkpoint("Signed lease")
	plan := d.Plans[lease]
	if c.f.frame(false).Willowbank != plan.Sign.Site {
		c.fail("lost the Willowbank improvements")
	}
	c.visit(d.Offer.Site)
	if c.v.Council == nil || c.v.Council.Clue != plan.News {
		c.fail("Jory ignored the lease")
	}
	if lease == 0 {
		id, out := d.Exchange[side], d.Exchange[1-side]
		before, after := c.f.count(id), c.f.count(out)
		cmd := fmt.Sprintf(":bren:swap:%d:%d", side, before)
		pierChoice(c, plan.Service, cmd)
		c.turn("reply:toll:" + plan.Service + cmd)
		if c.f.count(id) != before-d.Cost || c.f.count(out) != after+1 {
			c.fail("bad exchange")
		}
	} else {
		pierChoice(c, d.Offer.Site, ":bren:leave")
		pierChoice(c, plan.Service, ":bren:rest")
		if c.v.Party[0].HP != c.v.Party[0].MaxHP || c.f.Mana[0] != 100 || c.v.Message != d.Hearth {
			c.fail("no shelter")
		}
	}
	c.visit("camp")
	c.turn("story:visit:alden")
	c.visit(fellowID("alden", 0))
	if c.v.Council == nil || c.v.Council.Question != plan.Reunion {
		c.fail("Bren forgot Ottie")
	}
	c.t.Logf("Cargo %d lease %d in %.1fs, %d XP %d gold", side, lease, c.f.Elapsed-start, q.XP, q.Gold)
	c.turn("story:leave")
}

func TestBrenReturn(t *testing.T) {
	for side := range 2 {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			c := pilotFounder(t, "cleave")
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "bren.json"), prepared: true}
			if len(c.f.appendBren(nil)) != 0 {
				c.fail("unearned letter")
			}
			pilotBren(p, side)
			pilotSalvage(p, side, side)
			if c.wipes != 0 || c.downs != 0 || c.f.Visiting != "" {
				c.fail("unsafe return")
			}
		})
	}
}

func TestBrenOverlap(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Foes = nil
	d := &f.secondToll.pier.barge
	b := &d.Bren
	v := f.story("alden").Fellow
	f.Fellows = map[string]*fellowshipRun{"alden": {Guide: v.home, Stage: len(v.Paths[0].Stops)}}
	f.Progress.XP = f.rules.Levels[1]
	if len(f.appendBren(nil)) > 0 {
		t.Fatal("offered below level")
	}
	f.Progress.XP = f.rules.Levels[5]
	f.questItem("done:"+d.After, 1)
	for _, j := range d.Jobs[:4] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.questItem("accepted:"+d.Jobs[4].Quest.ID, 1)
	f.questItem("accepted:"+b.Quest.ID, 1)
	f.questItem(b.Quest.Event, 3)
	id := b.Offer.Site
	f.warp(f.place(id).point)
	use(t, f, id)
	send := func(key string) { t.Helper(); pulse(f, fieldCommand{Action: "reply:toll:" + id + ":" + key}) }
	send("bren:open")
	if card := f.tollCard(); card == nil || card.Quest != b.Quest.Name {
		t.Fatal("missing salvage topic")
	}
	send("bren:back")
	if card := f.tollCard(); card == nil || card.Quest != d.Jobs[4].Quest.Name {
		t.Fatal("lost barge topic")
	}
	send("bren:3:0:0:1")
	if f.progress(b.Quest) != 3 {
		t.Fatal("accepted an answer from another topic")
	}
	send("bren:open")
	send("bren:3:0:0:1")
	if f.progress(b.Quest) != 4 || f.progress(d.Jobs[4].Quest) != 0 {
		t.Fatal("crossed quest progress")
	}
}

func TestBrenServiceClearance(t *testing.T) {
	f := fresh(t)
	for _, plan := range f.secondToll.pier.barge.Bren.Plans {
		site := f.place(plan.Service)
		for _, p := range f.world.Patrols {
			gap := guideClearance(p.point, point{p.ToX, p.ToZ}, site.point) - interactionReach
			if gap <= f.rules.Foes[p.Kind].Aggro {
				t.Fatalf("%s inside %s patrol at %.1fm", site.ID, p.ID, gap)
			}
		}
	}
}

func TestBrenRingClearance(t *testing.T) {
	f := fresh(t)
	d := f.story("alden")
	for _, index := range []int{1, 3, 6} {
		site := f.place(fellowID(d.ID, index))
		if at, _ := f.mesh.project(site.point); at.dist(site.point) > .01 {
			t.Fatalf("inaccessible %s", site.ID)
		}
		for _, p := range f.world.Patrols {
			gap := guideClearance(p.point, point{p.ToX, p.ToZ}, site.point) - interactionReach
			if gap <= f.rules.Foes[p.Kind].Aggro {
				t.Errorf("%s inside %s patrol at %.1fm", site.ID, p.ID, gap)
			}
		}
		for _, other := range f.world.Sites {
			if site.ID != other.ID && site.dist(other.point) < 2.2 {
				t.Errorf("%s overlaps %s", site.ID, other.ID)
			}
		}
	}
}
