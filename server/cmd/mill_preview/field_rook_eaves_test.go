package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEaveRoad(t *testing.T) {
	source := os.Getenv("KITHLANDS_EAVE_MINT")
	if source == "" {
		t.Skip("requires solo Rook at Mint")
	}
	dir := trialBandDir(t)
	p := soloMintRoad(t, source, dir)
	if p.f.Founder != "rook" || p.v.Level != 15 || !p.f.done("salt_wages") || p.f.done("coal_wind") {
		t.Fatal("requires solo Rook before Orchard")
	}
	p.continuous = true
	start := p.f.Elapsed
	orchardPassage(p, dir, 0, bandReserve{}, true)
	if p.v.Level != 20 || !p.f.done("coal_roof") || p.wipes > 0 {
		p.fail("lost roof")
	}
	if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
		if err := p.f.writeSave(filepath.Join(out, "roof.json"), os.Link); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("Orchard %.1f s %d kills %d downs %d wipes roof %d", p.f.Elapsed-start, p.kills, p.downs, p.wipes, p.f.Marks[choirRoof])
}

func TestEarnedEaves(t *testing.T) {
	source := os.Getenv("KITHLANDS_EAVE_ROOF")
	if source == "" {
		t.Skip("requires solo Rook after Orchard")
	}
	dir := trialBandDir(t)
	for choice, name := range []string{"beds", "stall"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillWithGame(t, trialGame20(t), dir, source, name)
			c := p.campaign
			if p.f.Founder != "rook" || p.f.Progress.Size != 1 || p.v.Level != 20 || !p.f.done("coal_roof") {
				t.Fatal("unexpected crew")
			}
			var invite journalEntry
			for _, h := range c.v.Roster {
				for _, r := range h.PendingSide {
					if r.ID == eaveID {
						invite = r
					}
				}
			}
			if invite.Action != "story:visit:rook:"+eaveID {
				t.Fatal("missing invitation", invite)
			}
			save("home")
			c.turn(invite.Action)
			h := newHomelandPilot(c, "H02", "rook", eaveID+"_", "hegg", false)
			save("arrival")
			approach := func(site string) {
				c.approachQuest("use:side_eaves_" + site)
				if len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != "side_eaves_"+site {
					t.Fatal("competing interaction", site, c.v.Nearby)
				}
			}
			approach("hegg")
			h.offer(eaveID, 20)
			approach("west")
			h.say("west", 1)
			for i := range 2 {
				trialCheckpoint(p, dir)
				v := c.v.Side[eaveID].(eaveView)
				row := h.row(eaveID)
				if v.Turn == nil || v.Leg != i+1 || row.Beacon == nil || row.Beacon.point != *v.Turn {
					t.Fatal("unmarked turn", v)
				}
				save([]string{"west", "east"}[i])
				c.input(fieldCommand{Go: true, point: *v.Turn})
				for range 150 {
					if len(c.f.path) == 0 {
						break
					}
					c.tick("")
				}
				if c.f.Marks[aheadEaves(i+1)] == 0 {
					c.fail("missed turn")
				}
				if i == 0 {
					approach("rack")
					h.say("rack", c.f.shoalIndex(choirRoof))
				} else {
					approach("east")
					h.say("east", 0)
				}
			}
			approach("shed")
			save("choice")
			h.say("shed", choice)
			d := c.f.flue.eaves.Outcomes[choice]
			old := c.f.count(d.Stock)
			xp := c.f.Progress.XP
			h.finish(eaveID)
			trialCheckpoint(p, dir)
			if c.f.Progress.XP != xp || c.f.count(d.Stock) != old+d.Units || c.v.Side[eaveID].(eaveView).Roof != choice+1 {
				t.Fatal("lost outcome")
			}
			approach("shed")
			save("trade")
			g, n := c.f.Gold, c.f.count(d.Take)
			c.turn("use:side_eaves_shed")
			if c.f.Gold != g-d.Cost || c.f.count(d.Take) != n-1 || c.f.count(d.Stock) != old+2*d.Units {
				t.Fatal("trade", c.v.Message)
			}
			c.turn("story:leave")
			trialCheckpoint(p, dir)
			c.turn("story:visit:rook")
			approach("hegg")
			c.turn("use:side_eaves_hegg")
			if c.v.Message != d.Visit {
				t.Fatal("missing visit", c.v.Message)
			}
			save("return")
		})
	}
}

func TestEaveRecovery(t *testing.T) {
	dir := trialBandDir(t)
	p := choirPilot(t, dir, true)
	c := p.campaign
	f := p.f
	f.Chapters = map[string]int{"rook": len(f.story("rook").Steps)}
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place("camp").point)
	if f.localInvitation("rook", eaveID) != nil {
		t.Fatal("offered before Pell")
	}
	f.questItem("done:coal_roof", 1)
	f.questItem(choirRoof, 2)
	c.turn("story:visit:rook:" + eaveID)
	h := newHomelandPilot(c, "H02", "rook", eaveID+"_", "hegg", false)
	h.offer(eaveID, 20)
	h.say("west", 0)
	if f.Marks[eaveCarry] != 0 {
		t.Fatal("unbalanced tray")
	}
	h.say("west", 1)
	to := f.flue.eaves.turn(f, 1)
	i := 1
	c.input(fieldCommand{Leader: &i})
	if f.Leader != i || h.row(eaveID).Beacon.point != to.point {
		t.Fatal("handoff")
	}
	c.approachQuest("use:side_eaves_rack")
	if f.Marks[eaveCarry] != 0 || f.Marks[eaveRest] != 1 {
		t.Fatal("missed outside turn", f.Progress.Message)
	}
	trialCheckpoint(p, dir)
	if h.row(eaveID).Action != "use:side_eaves_west" {
		t.Fatal("no recovery")
	}
	h.say("west", 0)
	c.turn("story:leave")
	trialCheckpoint(p, dir)
	c.turn("story:visit:rook:" + eaveID)
	row := h.row(eaveID)
	if row.Beacon == nil || row.Beacon.point != to.point {
		t.Fatal("lost turn on re-entry", row.Objective)
	}
	for range 480 {
		if c.f.Marks[aheadEaves(1)] != 0 || c.f.Marks[eaveCarry] != 1 {
			break
		}
		if c.v.Combat {
			c.fight()
		} else {
			eliteWalk(c, to.point)
		}
	}
	if c.f.Marks[aheadEaves(1)] != 1 {
		t.Fatal("no second chance", c.f.anchor(), to, c.f.Marks[eaveRest], c.f.Marks[eaveCarry], c.v.Message, len(c.f.path))
	}
	h.say("rack", 0)
	if c.f.Marks[eaveCarry] != 0 {
		t.Fatal("wrong shim")
	}
	h.say("rack", 1)
	if c.f.Marks[eaveCarry] != 2 {
		t.Fatal("wrong direction")
	}
}
