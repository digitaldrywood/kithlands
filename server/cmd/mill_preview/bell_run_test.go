package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

func diverCrew(t *testing.T) *fieldSession {
	f := marchingTrio(t)
	f.awardXP(2400)
	f.rest(&f.Progress)
	f.questSite(f.place("dawn"))
	f.questSite(f.place("dusk"))
	f.questItem("kill:boss", 1)
	f.warp(f.reprise.Chart.point)
	return f
}

// Use normal navigation and combat after setting up a post-Queen company.
func TestBellReturn(t *testing.T) {
	f := diverCrew(t)
	f.Pinned = "bells"
	c := campaign{t: t, f: f, low: 100}
	c.tick("")
	for turn := range 2 {
		p := &f.reprise
		c.visit(p.Chart.ID)
		if c.v.Council == nil || c.v.Council.Backdrop != "vault" || len(c.v.Council.Replies) != 2 {
			t.Fatal("ledger unavailable", c.v.Message)
		}
		c.turn("reply:" + c.v.Council.Replies[turn].ID)
		r := f.Replay
		if r == nil || r.Route != turn || c.v.Pinned != bellQuest {
			t.Fatal("contract not active", r, c.v.Message)
		}
		w := p.Routes[turn]
		c.visit(p.Verses[r.Verse].Site)
		if !r.Found[r.Verse] {
			t.Fatal("first verse missing", c.v.Message)
		}
		if turn == 1 {
			c.visit(p.Verses[1-r.Verse].Site)
		}
		c.visit(w.Bell)
		if c.v.Council == nil || len(c.v.Council.Replies) != 3 {
			t.Fatal("missing puzzle", r, c.v.Message, f.anchor(), f.foe(w.Watch))
		}
		solution := p.Riddles[r.Riddle].Answer
		if turn == 0 {
			c.turn("reply:" + c.v.Council.Replies[(solution+1)%3].ID)
			if r.Tuned {
				t.Fatal("wrong note accepted")
			}
			c.visit(w.Bell)
			if c.v.Council == nil {
				t.Fatal("no second try")
			}
		}
		c.turn("reply:" + c.v.Council.Replies[solution].ID)
		if !r.Tuned {
			t.Fatal("not tuned", c.v.Message)
		}
		c.visit("vault_seal")
		for range 100 {
			if f.Replay == nil {
				break
			}
			if c.v.Combat {
				c.fight()
			} else {
				c.turn("engage:" + p.Boss)
			}
		}
		if f.Replay != nil || f.Replays != turn+1 || f.Marks["bells"] != 2 || c.v.Pinned != "bells" {
			t.Fatal("lost replay or overwrote pin", f.Replay, c.v.Pinned)
		}
		if f.Recent[0].Gold != p.Gold+turn*p.Bonus || f.Recent[0].Loot != f.bellReward(w) {
			t.Fatal("wrong payout", f.Recent[0])
		}
		c.visit(p.Lift.ID)
		if !f.near(p.Chart) {
			t.Fatal("shortcut unavailable")
		}
		c.report(w.Name)
	}
}

func TestBellSaveAndAttack(t *testing.T) {
	f := diverCrew(t)
	p := &f.reprise
	for route, w := range p.Routes {
		next := f.nextBell(route)
		f.Replay = &next
		next.Found[next.Verse] = true
		next.Quiet = true
		f.warp(f.place(w.Bell).point)
		file := filepath.Join(t.TempDir(), "puzzle.json")
		if err := f.save(file); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, file)
		if err != nil {
			t.Fatal(err)
		}
		if g.Replay == nil || *g.Replay != next || g.conversation().Clue != p.Riddles[next.Riddle].Clue {
			t.Fatal("puzzle reset")
		}
		g.reply(fmt.Sprintf("reply:bell:0:note:%d", p.Riddles[next.Riddle].Answer))
		e := g.foe(p.Boss)
		g.warp(e.point)
		g.Members[1].X -= 3
		if !g.bellAttack(e) || e.Cast != w.Cast || e.Remaining != w.Windup {
			t.Fatal("missing peal", e)
		}
		want := e.point
		if w.Aim == "far" {
			want = g.Members[1]
		}
		if want != (point{e.AOEX, e.AOEZ}) {
			t.Fatal("wrong strike", w.Name)
		}
		g.bellKill(p.Boss)
		gold := g.Gold
		g.bellKill(p.Boss)
		if g.Gold != gold || g.Replays != 1 {
			t.Fatal("duplicate payout")
		}
		if again := g.nextBell(route); again.Verse == next.Verse || again.Riddle == next.Riddle {
			t.Fatal("same room twice")
		}
	}
}

func TestBellGate(t *testing.T) {
	f := fresh(t)
	f.warp(f.reprise.Chart.point)
	f.reply("reply:bell:0:route:0")
	if f.Replay != nil || f.bellCard() != nil {
		t.Fatal("premature replay")
	}
	f = diverCrew(t)
	f.warp(f.rules.Spawn)
	f.reply("reply:bell:0:route:0")
	if f.Replay != nil {
		t.Fatal("remote replay")
	}
	f.warp(f.reprise.Chart.point)
	f.reply("reply:bell:0:route:0")
	f.reply("reply:bell:0:route:1")
	if f.Replay == nil || f.Replay.Route != 0 {
		t.Fatal("double booking")
	}
	f.questSite(f.place("vault_exit"))
	if !f.near(f.place("gateway")) || f.bellTask().Action != "use:gateway" {
		t.Fatal("lost return route")
	}
	f.Replay.Verse = 10
	if f.validBells(&f.expedition) {
		t.Fatal("invalid room accepted")
	}
}
