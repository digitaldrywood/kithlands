package main

import (
	"os"
	"testing"
	"time"
)

func onWatch(t *testing.T, id string) *fieldSession {
	t.Helper()
	f := marchingTrio(t)
	e := f.foe(id)
	f.awardXP(f.rules.Levels[e.Level-1])
	f.warpInFormation(e.point)
	pulse(f, fieldCommand{})
	if !e.Chasing {
		t.Fatal(id, "fresh arrival did not draw aggro")
	}
	f.hit(e, 0, e.HP, "link")
	f.Elapsed += e.Respawn
	e.Respawn = combatStep
	pulse(f, fieldCommand{})
	pulse(f, fieldCommand{})
	if e.Status != patrolWatch || e.Chasing || e.HP != e.MaxHP {
		t.Fatal(id, e.Status, e.HP)
	}
	return f
}

func TestRepeatPatrolWatch(t *testing.T) {
	for _, id := range []string{"shadeleaf", "ruin", "cove", "quarry", "saddle", "briar"} {
		f := onWatch(t, id)
		f = reloadOrders(t, f)
		pulse(f, fieldCommand{Init: true})
		pulse(f, fieldCommand{Target: "scout:" + id})
		e := f.foe(id)
		if e == nil || e.Status != patrolWatch || e.Chasing {
			t.Fatal("reload or inspection pulled", id)
		}
		before := f.Progress.XP
		pulse(f, fieldCommand{Action: "engage:" + id})
		if !e.Chasing {
			t.Fatal("explicit repeat pull failed", id)
		}
		f.hit(e, 0, e.HP, "link")
		if f.Progress.XP-before != before-f.rules.Levels[e.Level-1] {
			t.Fatal(id, "repeat award", before, f.Progress.XP)
		}
	}
	for _, input := range []fieldCommand{{DX: 1}, {Order: &fieldOrder{Mode: "rally"}}, {Formation: "spread"}, {Target: "ruin"}} {
		f := onWatch(t, "ruin")
		pulse(f, input)
		if !f.foe("ruin").Chasing {
			t.Fatalf("no response to %+v", input)
		}
	}
}

func TestPatrolWatchExceptions(t *testing.T) {
	f := onWatch(t, "shadeleaf")
	e := f.foe("ruin")
	e.point = f.anchor().add(point{-2, 0})
	pulse(f, fieldCommand{})
	if !e.Chasing || !f.foe("shadeleaf").Chasing {
		t.Fatal("returning patrol ignored combat")
	}
	f = marchingTrio(t)
	f.Marks = map[string]int{"accepted:waterline": 1}
	f.HideObjective = true
	e = f.foe("bank")
	f.warpInFormation(e.point)
	f.hit(e, 0, e.HP, "link")
	f.Elapsed += f.rules.Foes[e.Kind].Respawn
	e.Respawn = combatStep
	pulse(f, fieldCommand{})
	pulse(f, fieldCommand{})
	if !e.Chasing {
		t.Fatal("active quest patrol waited", e.Status)
	}
}

func TestEarnedPatrolWatch(t *testing.T) {
	if os.Getenv("KITHLANDS_WATCH_CAMP") == "" {
		t.Skip("Set KITHLANDS_WATCH_CAMP for a fresh trio comparison")
	}
	for _, seed := range []int64{2048, 2049} {
		f, path := pilgrimWorld(t, seed, "alden")
		p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true}, path: path, prepared: true}
		p.turn("guide:seen")
		p.origins([3]string{"alden", "rook", "mira"})
		p.refit()
		p.visit("warden")
		p.checkpoint("Party at Elin")
		for _, id := range []string{"shadeleaf", "ruin", "night_ferry"} {
			c := ferryCheckpoint(t, path)
			f := c.f
			start, xp, wins := f.Elapsed, f.Progress.XP, f.Progress.Wins
			c.dodgeWarnings = true
			if id == "night_ferry" {
				c.patrolQuests(id)
			} else {
				i, e := f.liveFoe(id)
				camp := f.currentPatrol(i).point
				for range 1300 {
					if c.v.Combat {
						c.fight()
					} else if f.anchor().dist(camp) < .3 {
						break
					} else if len(f.path) == 0 {
						c.input(fieldCommand{Go: true, point: camp})
					} else {
						c.tick("")
					}
				}
				if f.anchor().dist(camp) > .3 || c.v.Combat {
					c.fail("missed camp " + id)
				}
				t.Logf("seed=%d approach=%s Lv%d sec=%.1f xp=%d wins=%d downs=%d low=%d", seed, id, f.level(), f.Elapsed-start, f.Progress.XP-xp, f.Progress.Wins-wins, c.downs, c.low)
				start, xp, wins = f.Elapsed, f.Progress.XP, f.Progress.Wins
				c.low = 100
				allowed := 0
				if e.HP > 0 {
					allowed++
				}
				for range 900 {
					f.step(fieldCommand{}, f.last.Add(200*time.Millisecond))
					for i, h := range f.Progress.HP {
						c.low = min(c.low, 100*h/f.member(f.Progress, i).MaxHP)
					}
				}
				if e.Status != patrolWatch || f.Progress.Wins-wins != allowed {
					t.Errorf("seed=%d %s status=%s idle wins=%d expected=%d", seed, id, e.Status, f.Progress.Wins-wins, allowed)
				}
			}
			t.Logf("seed=%d route=%s Lv%d sec=%.1f XP=%d wins=%d low=%d", seed, id, f.level(), f.Elapsed-start, f.Progress.XP-xp, f.Progress.Wins-wins, c.low)
		}
	}
}
