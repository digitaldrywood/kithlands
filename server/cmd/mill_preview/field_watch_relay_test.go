package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFreshChangingWatch(t *testing.T) {
	root := os.Getenv("KITHLANDS_RELAY_SAVES")
	if root == "" {
		t.Skip("set KITHLANDS_RELAY_SAVES to an empty proof directory")
	}
	for _, ally := range []string{"rook", "mira"} {
		t.Run(ally, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "watch.json")}
			snap := func(stage string) {
				path := filepath.Join(root, ally+"-"+stage+".json")
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal(path)
				}
				if err := c.f.save(path); err != nil {
					t.Fatal(err)
				}
				t.Logf("%.1fs %s %v", c.f.Elapsed, stage, c.v.Relay)
			}
			freshCable(c, 0)
			c.turn("reply:homecoming:alden")
			if c.v.Relay == nil || c.v.Relay.Phase != "recruit" || !slices.ContainsFunc(c.v.RecruitOptions, func(o recruitOption) bool { return o.Hero == ally }) {
				c.fail(fmt.Sprintf("missing invitation %v %v %v", c.v.Relay, c.v.RecruitOptions, c.f.NewRecruit))
			}
			snap("town")
			p.visit("camp")
			p.recruit(ally)
			if c.v.Relay == nil || c.v.Relay.Phase != "pair" {
				c.fail(fmt.Sprintf("missing Elin %v %v", c.v.Relay, c.f.NewRecruit))
			}
			snap("pair")
			c.tick("guide:recruit:" + ally)
			q := f.rules.Watch.Quest
			p.visit(q.NPC)
			p.questReply(q.ID, "accept")
			snap("ready")
			if f.Marks["accepted:"+q.ID] == 0 {
				c.fail("watch not accepted")
			}
			playWatchRelay(c, snap)
			p.checkpoint("Watch changed")
			if c.f.Marks[watchRelayed] != 1 || c.f.watchQuest(nil)[0].ReadyLine != f.rules.Watch.Relay.Recognition {
				c.fail("lost Elin’s recognition")
			}
			if c.f.progress(q) != q.Goal {
				c.fail("missing ordinary combo")
			}
			c.visit(q.NPC)
			c.tick("talk:" + q.ID)
			if c.v.Council == nil || c.v.Council.Clue != f.rules.Watch.Relay.Recognition {
				c.fail("wrong council recognition")
			}
			snap("report")
			c.claim(q.ID)
			if !c.f.done(q.ID) || c.v.Relay != nil || c.wipes > 0 {
				c.fail("watch hand-in")
			}
		})
	}
}

func playWatchRelay(c *campaign, snap func(string)) {
	f := c.f
	w := f.rules.Watch
	wolf := f.foe(w.Patrol)

	start := f.Elapsed
	seen := map[string]bool{}
	var last string
	for range 480 {
		r := c.v.Relay
		cmd := fieldCommand{}
		if r != nil && !seen[r.Phase] {
			if r.Phase == "back" && !f.allAutomatic() {
				c.fail("new pair lost Auto")
			}
			snap(r.Phase)
			seen[r.Phase] = true
			if r.Phase != "done" && r.Phase != "cover" {
				for range 4 {
					c.tick("")
				}
				continue
			}
		}
		switch {
		case r != nil && r.Phase == "back":
			cmd.Leader = &r.Slot
		case wolf.HP <= 0:
			if f.Marks[watchRelayed] == 0 {
				c.fail(fmt.Sprintf("wolf down before handback %v", f.WatchRelay))
			}
			c.t.Logf("Wolf lesson %.1fs, %d downs, %d XP", f.Elapsed-start, c.downs, f.Progress.XP)
			return
		case !wolf.Chasing && c.v.Combat:
			c.fight()
			continue
		case !wolf.Chasing:
			if wolf.dist(f.anchor()) > 10 {
				cmd = fieldCommand{Go: true, point: f.place(w.Quest.To).point}
			} else {
				cmd.Action = "engage:" + wolf.ID
			}
		case r != nil && r.Phase == "switch":
			cmd.Leader = &r.Slot
		case r != nil && (r.Phase == "act" || r.Phase == "open"):
			for _, s := range c.v.Skills {
				if s.ID == r.Skill && s.Reason == "" && s.Remaining == 0 && (s.ID != "mend" || f.visiblePatient(s.Owner, 0) >= 0) {
					cmd.Action = s.ID
				}
			}
		}
		if r != nil && r.Phase != last {
			last = r.Phase
			c.t.Logf("%.1f %s HP %v wolf %d, cooldowns %v", f.Elapsed, last, f.Progress.HP, wolf.HP, f.Cooldowns)
		}
		c.input(cmd)
	}
	c.fail("wolf pull stalled")
}

func TestWatchRelayControls(t *testing.T) {
	f, wolf := pairFight(t, "Breach")
	f.updateProfile(0, fieldOrder{Mode: "switch", Switch: "boss"})
	move := func(next int) fieldFrame { return pulse(f, fieldCommand{Leader: &next}) }
	if v := move(1); v.Relay != nil || f.WatchRelay != nil {
		t.Fatal("uninvited watch")
	}
	move(0)
	q := f.rules.Watch.Quest
	f.Marks = map[string]int{"accepted:" + q.ID: 1}
	if v := move(1); v.Relay == nil || v.Relay.Phase != "act" || v.Relay.Skill != "spark" || f.profilePair(0).Switch != "boss" {
		t.Fatal("missing field handover or changed orders", v.Relay)
	}
	wolf.Chasing = false
	f.checkWatchRelay()
	if f.WatchRelay != nil {
		t.Fatal("relay survived disengage")
	}
	switchOnly := func(next int) { f.passWatch(next); f.handoff(next) }
	switchOnly(0)
	wolf.Chasing = true
	switchOnly(1)
	switchOnly(0)
	if f.Marks[watchRelayed] > 0 {
		t.Fatal("portrait toggles claimed relay")
	}
	f.resolveOrderedCast("spark", wolf, false, "")
	if f.WatchRelay == nil || f.WatchRelay.Covered || f.WatchRelay.Acted {
		t.Fatal("directing a companion counted as cover")
	}
	f.resolveOrderedCast("guard", wolf, false, "")
	f.resolveOrderedCast("spark", wolf, true, "")
	if f.WatchRelay == nil || !f.WatchRelay.Acted || !f.WatchRelay.Covered {
		t.Fatal("missing direct and automatic actions", f.WatchRelay)
	}
	xp, gold := f.Progress.XP, f.Gold
	move(1)
	if f.Marks[watchRelayed] != 1 || f.Progress.XP != xp || f.Gold != gold || f.WatchRelay != nil {
		t.Fatal("unexpected watch rewards")
	}
}
