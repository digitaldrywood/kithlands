package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTestimonyEarly(t *testing.T) {
	pilotLocalClasses(t, "vara", []string{"frost", "leech", "barrier", "song"}, pilotTestimonyRoute)
}
func pilotTestimony(c *campaign) { pilotTestimonyRoute(c, false) }
func pilotPrepareMirror(c *campaign, early bool) *homelandPilot {
	c.t.Helper()
	p := newHomelandPilot(c, "B07", "vara", "testimony_", "board", early)
	job := c.f.hero("vara").ClassID
	p.offer("testimony_watch", 1)
	if job == "song" {
		p.say("steps", 0)
		p.say("arch", 0)
	} else {
		p.say("arch", 0)
		p.say("steps", 0)
	}
	p.say("mirror", 0)
	if c.v.Testimony == nil || c.v.Testimony.Delay <= 0 || c.v.Testimony.Heard {
		c.fail("mirror did not delay its answer")
	}
	for range 45 {
		if c.v.Testimony.Heard {
			break
		}
		c.tick("")
	}
	p.say("mirror", 1)
	p.finish("testimony_watch")
	p.offer("testimony_frost", 2)
	p.say("mirror", 0)
	if job == "leech" || c.f.Lineup[c.f.Leader] != "vara" {
		p.say("loom", 1)
	} else {
		p.say("mirror", 0)
	}
	if !c.v.Testimony.Fixed {
		c.fail("lost frost print")
	}
	p.say("cell", 1)
	p.say("dais", 0)
	p.finish("testimony_frost")
	p.offer("testimony_mouth", 3)
	p.recover()
	p.say("mirror", 0)
	if c.v.Testimony.Angle != 1 || c.v.Testimony.Exposed {
		c.fail("wrong mirror angle")
	}
	return p
}

func pilotTestimonyRoute(c *campaign, early bool) {
	p := pilotPrepareMirror(c, early)
	p.say("mirror", 2)
	p.battle("testimony_mouth", "echo", func() bool { return c.v.Testimony.Quiet })
	p.say("cell", 0)
	p.finish("testimony_mouth")
	if !c.v.Testimony.Freed || c.v.QuestHosts["testimony_board"] != "" {
		c.fail("missing voice or stale offer")
	}
}

func TestTestimonyWrap(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, filepath.Join(t.TempDir(), "vara.json"))
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
	c.tick("create:vara:frost:Dara")
	p := pilotPrepareMirror(c, true)
	card := p.open("mirror")
	item := f.testimony.Quests[1].Item
	count := f.count(item)
	if count == 0 || len(card.Replies) != 4 || !strings.Contains(card.Replies[3].Label, "1 "+f.material(item).Name) {
		t.Fatal("missing priced binding")
	}
	wrap := "reply:" + card.Replies[3].ID
	free := "reply:" + card.Replies[2].ID
	stale := copyCareer(t, f)
	stale.setCount(item, 0)
	stale.reply(wrap)
	if stale.echoActive() || stale.Marks[testimonyWrap] != 0 {
		t.Fatal("spent missing material")
	}
	stale.reply(free)
	if !stale.echoActive() || stale.Marks[testimonyWrap] != 0 {
		t.Fatal("locked out without flax")
	}
	turn := copyCareer(t, f)
	turn.reply("reply:" + card.Replies[0].ID)
	turn.reply(wrap)
	if turn.echoActive() || turn.count(item) != count {
		t.Fatal("stale direction spent flax")
	}
	c.tick(wrap)
	f.reply(wrap)
	f = reloadOrders(t, f)
	f.graveyards = true
	i, e := f.liveFoe(f.testimony.Enemy)
	if e == nil || f.currentPatrol(i).FollowUp != nil || f.count(item) != count-1 || f.Marks[testimonyWrap] != 1 {
		t.Fatal("reload lost the paid wrap")
	}
	waitFor(t, f, func() bool { return liveBlast(e) })
	if f.frame(false).Enemies[i].CastWarning != f.testimony.Wrap.Warning {
		t.Fatal("missing bound warning")
	}
	for range 300 {
		pulse(f, fieldCommand{})
		if f.departed() {
			break
		}
		if e.Cast == f.world.Patrols[i].FollowUp.Name {
			t.Fatal("bound rim scattered shards")
		}
	}
	if !f.departed() {
		t.Fatal("binding should not prevent defeat")
	}
	pulse(f, fieldCommand{Action: "recovery:release"})
	pulse(f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, f, f.canReclaim)
	pulse(f, fieldCommand{Action: "recovery:reclaim"})
	if f.departed() || f.count(item) != count-1 || f.currentPatrol(i).FollowUp != nil {
		t.Fatal("retry changed binding")
	}
	c.f, c.v = f, f.frame(false)
	p.battle("testimony_mouth", "echo", func() bool { return c.v.Testimony.Quiet })
	p.say("cell", 0)
	p.finish("testimony_mouth")
	if f.count(item) != count-1 || !f.testimonyState().Freed {
		t.Fatal("lost Tor or duplicate payment")
	}
}
