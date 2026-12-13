package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Walk every fork from the real solo spawn with no grants, teleportation
// or immunity. A rushed delivery must also be recoverable after a reload.
func TestFellowshipRoutes(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		for index, path := range d.Fellow.Paths {
			t.Run(fmt.Sprintf("%s/%d", d.ID, index), func(t *testing.T) {
				c := campaign{t: t, f: fresh(t), low: 100}
				c.turn("story:" + d.ID)
				if c.v.Fellow == nil || c.v.Fellow.Active {
					t.Fatal("unexpected mission")
				}
				c.turn("use:" + c.v.Fellow.Visit)
				for range 15 {
					if c.v.Council != nil {
						break
					}
					c.turn("")
				}
				if c.v.Council == nil || len(c.v.Council.Replies) != 2 {
					c.fail("missing conversation")
				}
				if c.v.Council.Replies[index].Preview != path.Stops[0].Action {
					c.fail("guide preview does not match the first stop")
				}
				reply := "reply:" + c.v.Council.Replies[index].ID
				c.turn(reply)
				if c.v.Fellow == nil || !c.v.Fellow.Active {
					c.fail("guide did not join")
				}
				c.turn("story:pause")
				if !c.v.Fellow.Paused || strings.HasPrefix(c.v.Story.Action, "use:aid_") {
					c.fail("lost campaign")
				}
				c.turn("story:resume")
				start := c.f.count(path.Gift)
				file := filepath.Join(t.TempDir(), "checkpoint.json")
				reload := func() {
					if err := c.f.save(file); err != nil {
						t.Fatal(err)
					}
					b, err := testGame(t).newField(fieldShared, file)
					if err != nil {
						t.Fatal(err)
					}
					if *c.f.Fellows[d.ID] != *b.Fellows[d.ID] {
						c.fail("reload changed checkpoint")
					}
					c.f = b
					c.tick("")
				}
				checkpoint := false
				for range 390 {
					if c.v.Fellow == nil {
						c.fail("left the homeland")
					}
					if c.v.Fellow.Result != "" {
						break
					}
					if c.v.Combat {
						c.fight()
						continue
					}
					if !checkpoint && c.v.Fellow.Mode == "rush" {
						checkpoint = true
						if d.ID == "mira" && index == 0 {
							c.turn("story:pause")
							c.turn("story:resume")
							if c.v.Fellow.Mode != "retry" {
								c.fail("paused parcel retained")
							}
						}
						if d.ID == "alden" && index == 1 {
							for range 60 {
								if c.v.Fellow.Mode == "retry" {
									break
								}
								c.turn("")
							}
							if c.v.Fellow.Mode != "retry" {
								c.fail("no retry")
							}
						}
						reload()
					}
					if c.f.pending != "" || c.v.Remaining > 0 {
						c.turn("")
						continue
					}
					if !strings.HasPrefix(c.v.Story.Action, "use:aid_") {
						c.fail("wrong objective")
					}
					c.turn(c.v.Story.Action)
				}
				if !checkpoint || c.v.Fellow.Result != path.Outcome || c.f.fellowGift(d.ID) != path.Gift || c.f.count(path.Gift) < start+3 {
					c.fail("missing outcome")
				}
				reload()
				balance := c.f.count(path.Gift)
				c.turn(reply)
				if c.f.count(path.Gift) != balance || c.f.Chapters[d.ID] != 0 {
					c.fail("duplicate reward or skipped chapter")
				}
				c.turn("story:leave")
				if c.v.Fellow != nil || c.f.fellowGift(d.ID) != path.Gift {
					c.fail("lost consequence")
				}
				for _, contract := range c.v.Contracts {
					if contract.ID == d.ID && !strings.Contains(contract.Reward, c.f.material(path.Gift).Name) {
						c.fail("missing contract supply")
					}
				}
				t.Logf("%s / %.1fs / %.1fm / %d encounters / %d actions", path.Label, c.f.Elapsed, c.walked, c.encounters, c.actions)
			})
		}
	}
}

func TestFellowshipContractSupply(t *testing.T) {
	const id = "alden"
	f := contractParty(t, id)
	d := f.story(id)
	for i, path := range d.Fellow.Paths {
		f.Fellows = map[string]*fellowshipRun{id: {Path: i, Stage: len(path.Stops)}}
		before := f.count(path.Gift)
		other := d.Fellow.Paths[1-i].Gift
		reserve := f.count(other)
		f.contractAction(id)
		if f.Contract == nil {
			t.Fatal("missing contract")
		}
		f.leaveContract(false)
		if f.count(path.Gift) != before {
			t.Fatal("abandon paid supplies")
		}
		f.contractAction(id)
		f.leaveContract(true)
		if f.count(path.Gift) != before+1 || f.count(other) != reserve {
			t.Fatal("contract paid wrong branch")
		}
	}
}

func TestFellowshipSaveValidation(t *testing.T) {
	f := fresh(t)
	if err := f.validateFellows(&f.expedition); err != nil {
		t.Fatal("legacy save rejected", err)
	}
	for _, run := range []*fellowshipRun{nil, {Stage: -1}, {Path: 2}, {Stage: 99}, {Guide: f.rules.Spawn}} {
		f.Fellows = map[string]*fellowshipRun{"mira": run}
		if f.validateFellows(&f.expedition) == nil {
			t.Fatal("invalid checkpoint accepted", run)
		}
	}
}
