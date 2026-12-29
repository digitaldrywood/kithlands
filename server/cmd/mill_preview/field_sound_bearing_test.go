package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedBearing(t *testing.T) {
	dir := os.Getenv("KITHLANDS_SOUND_DIR")
	if dir == "" {
		t.Skip("requires solo and trio Red Impression saves")
	}
	for _, size := range []int{1, 3} {
		key := fmt.Sprintf("red-impression-%d35750", size)
		t.Run(key, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(dir, key+".json"), fmt.Sprintf("bearing-%d", size))
			c := p.campaign
			j := c.f.secondToll.sound.Jobs[0]
			if c.f.Progress.Size != size || c.f.done(j.Quest.ID) || len(c.f.PaidQuests) < 24 || c.v.Level < 12 {
				c.fail("expected earned Saltglass route before Moon Gate")
			}
			c.acceptQuest(j.Quest.ID)
			start := c.f.Elapsed
			pierChoice(c, j.Steps[0].Site, ":0:0")
			if c.f.progress(j.Quest) != 0 || c.v.Bearing != nil {
				c.fail("bent horn accepted")
			}
			pierChoice(c, j.Steps[0].Site, ":0:1")
			pilotBearings(p, save)
			p.saltDirection(j.Quest.ID, j.Quest.NPC, true, true)
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			p.checkpoint("Boat signalled")
			save("paid")
			paid := c.f.PaidQuests[j.Quest.ID]
			if paid.Gold != j.Quest.Gold || paid.XP != j.Quest.XP || !c.f.done("salt_gate") || c.f.Marks[bearingLane] != c.f.Marks[diveBranch] {
				c.fail("wrong route or payment")
			}
			t.Logf("Moon gate %d %.1fs %dm lane %d", size, c.f.Elapsed-start, int(c.walked), c.f.Marks[bearingLane])
		})
	}
}

func pilotBearings(p *pilgrimage, save func(string)) {
	c := p.campaign
	d := &c.f.secondToll.sound
	q := d.Jobs[0].Quest
	b := &d.Bearing
	lane := -1
	first := point{}
	move := func(dest point) {
		for range 130 {
			if c.f.anchor().dist(dest) < .1 {
				return
			}
			eliteWalk(c, dest)
		}
		c.fail(fmt.Sprintf("missed bench at %v", dest))
	}
	for i, r := range b.Ranges {
		row := p.saltDirection(q.ID, r.Site, true, false)
		if row.Objective != r.Task || c.v.Bearing == nil || c.v.Bearing.Stage != i+1 {
			c.fail("lost south camera cue " + row.Objective)
		}
		move(c.v.Bearing.Bench)
		v := c.v.Bearing
		if v == nil || v.Aligned || math.Abs(v.Offset) < b.Tolerance {
			c.fail("unexpected initial bearing")
		}
		direction := b.Left
		if v.Offset > 0 {
			direction = b.Right
		}
		if v.Hint != fmt.Sprintf(direction, math.Abs(v.Offset)) {
			c.fail("no text direction for bench")
		}
		if save != nil {
			save(fmt.Sprintf("off-%d", i))
			pierChoice(c, r.Site, ":bearing:adjust")
			c.turn("reply:toll:" + r.Site + ":bearing:record")
			if c.f.Marks[bearingStage] != i+1 {
				c.fail("recorded invalid alignment")
			}
		}
		move(c.f.anchor().add(point{X: v.Offset}))
		v = c.v.Bearing
		if !v.Aligned || v.Hint != b.Aligned || len(c.v.Nearby) == 0 || c.v.Nearby[0].ID != r.Site {
			c.fail(fmt.Sprintf("missing alignment %+v", v))
		}
		if save != nil {
			save(fmt.Sprintf("aim-%d", i))
		}
		if i == 0 {
			first = v.Round
			for k, post := range b.Ranges {
				if v.Round == post.Far {
					lane = k
				}
			}
			if lane < 0 || v.Twin != b.Ranges[1-lane].Far {
				c.fail("west observation")
			}
		} else if v.Round != first || v.Twin.dist(b.Drift) > b.Tolerance {
			c.fail("missing drift")
		}
		pierChoice(c, r.Site, ":bearing:record")
		if save != nil {
			p.checkpoint("Pilot reading")
			save(fmt.Sprintf("note-%d", i))
		}
	}
	eye := d.Jobs[0].Steps[1].Site
	row := p.saltDirection(q.ID, eye, true, false)
	course := b.Courses[lane]
	if !strings.Contains(row.Description, course.West) || !strings.Contains(row.Description, course.East) {
		c.fail("readings unavailable as text")
	}
	if save != nil {
		pierChoice(c, eye, fmt.Sprintf(":bearing:signal:%d", 1-lane))
		p.checkpoint("Recheck signal")
		if c.f.progress(q) != 1 || c.f.Marks[bearingRetry] != 1 || c.v.Bearing.Stage != 3 {
			c.fail("bad signal altered bearings")
		}
		save("retry")
	}
	pierChoice(c, eye, fmt.Sprintf(":bearing:signal:%d", lane))
	c.turn("reply:toll:" + eye + fmt.Sprintf(":bearing:signal:%d", lane))
	if c.f.Marks[q.Event] != q.Goal || c.v.Bearing != nil {
		c.fail("lost pilot signal")
	}
}

func TestSoundBearing(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.sound
	q := d.Jobs[0].Quest
	eye := d.Jobs[0].Steps[1].Site
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 1)
	f.warp(f.place(eye).point)
	f = reloadOrders(t, f)
	prev := f.soundBook(nil)[0]
	if prev.To != eye || prev.Benefit != d.Bearing.Legacy || f.bearingState() != nil {
		t.Fatal("legacy bearing changed")
	}
	use(t, f, eye)
	f.reply("reply:toll:" + eye + ":1:0")
	f = reloadOrders(t, f)
	if f.progress(q) != 2 || f.soundBook(nil)[0].To != q.NPC || f.bearingState() != nil {
		t.Fatal("legacy handoff lost")
	}
	f.questItem("done:"+q.ID, 1)
	f = reloadOrders(t, f)
	if f.bearingState() != nil || f.soundBook(nil)[0].Coda != "" {
		t.Fatal("legacy completion invented a course")
	}
}
