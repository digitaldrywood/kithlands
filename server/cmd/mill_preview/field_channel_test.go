package main

import (
	"math"
	"testing"
)

func TestSparkImpactOrder(t *testing.T) {
	for _, flow := range []string{"leader", "handoff"} {
		for _, tc := range []struct {
			name        string
			remaining   float64
			hit, lethal bool
		}{
			{"early", .01, false, false},
			{"tie", .025, false, false},
			{"late", .04, true, false},
			{"fatal", .04, true, true},
		} {
			t.Run(flow+"/"+tc.name, func(t *testing.T) {
				f := marchingTrio(t)
				f.unlock("vara")
				f.swap("vara")
				f, e := startProfileFight(t, f)
				f.handoff(striker)
				f.Members[striker] = e.point.add(point{X: 2})
				f.markCast(e, "Rockfall", .025, 1, f.Members[striker])
				f.cast("spark")
				if f.CastID != "spark" || !f.signatures() {
					t.Fatal(f.Lineup, f.Progress.Message)
				}
				f.Casting.Remaining = tc.remaining
				if flow == "handoff" {
					f.handoff(healer)
				}
				if tc.lethal {
					f.Progress.HP[striker] = 1
				}
				hp := f.Progress.HP[striker]
				f.fight(combatStep)
				if (f.Progress.HP[striker] < hp) != tc.hit || (f.Progress.HP[striker] == 0) != tc.lethal || (e.Stun <= 0) != tc.lethal || liveBlast(e) || f.channeling(striker) {
					t.Fatalf("health %d -> %d, stun %.3f, events %+v", hp, f.Progress.HP[striker], e.Stun, f.events)
				}
			})
		}
	}
}

func TestSparkReachAtImpact(t *testing.T) {
	for _, tc := range []struct {
		name            string
		ranged, handoff bool
		gap             float64
		wantHit         bool
	}{
		{"manual withdrawal", false, false, 4.4, false},
		{"handoff withdrawal", false, true, 4.4, false},
		{"within reach", false, false, 2.5, true},
		{"handoff within reach", false, true, 2.5, true},
		{"ranged", true, true, 4.4, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			if !tc.ranged {
				f.unlock("vara")
				f.swap("vara")
			}
			f, e := startProfileFight(t, f)
			f.handoff(striker)
			f.Members[striker] = e.point.add(point{X: 2})
			f.markCast(e, "Rockfall", 6, 2, e.point)
			f.cast("spark")
			if !f.signatures() || f.CastID != "spark" || f.meleeDPS(striker) == tc.ranged {
				t.Fatal(f.Lineup, f.level(), f.Progress.Message)
			}
			hp := e.HP
			if tc.handoff {
				f.handoff(healer)
			}
			f.Members[striker] = e.point.add(point{X: tc.gap})
			if !f.mesh.clear(f.Members[striker], e.point) {
				t.Fatal("blocked test lane")
			}
			if tc.handoff {
				if f.Support[striker].ID != "spark" {
					t.Fatal("lost channel")
				}
				f.assist(2, nil)
			} else {
				f.finishCast()
			}
			frozen := tc.wantHit && !tc.ranged
			if (e.HP < hp) != tc.wantHit || (e.Stun > 0) != frozen || (e.Remaining <= 0) != frozen {
				t.Fatal(e.HP, e.Stun, e.Remaining)
			}
		})
	}
}

// The paid action and its owner must stay the same when a channel changes
// queues or the player takes over a different member.
func TestSparkChannelOwnership(t *testing.T) {
	for _, mode := range []string{"manual", "takeover", "handoff", "auto", "other-owner"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			f.Attack[striker] = 0
			f.Cooldowns["slash"] = 8 // The former leader may resume Auto after handoff.
			switch mode {
			case "auto":
				f.cyclePlan(striker)
				f.assist(.1, e)
			case "other-owner":
				f.Progress.HP[tank]--
				f.cast("mend")
			default:
				f.cast("spark")
				if mode == "handoff" {
					f.handoff(healer)
				} else if mode == "takeover" {
					f.handoff(striker)
				}
			}
			if f.Casting.Remaining <= .1 && f.Support[striker].Remaining <= .1 {
				t.Fatal("missing channel", f.CastID, f.Support)
			}
			want := f.Lineup[striker]
			switch mode {
			case "handoff", "auto":
				want = ""
			case "other-owner":
				want = f.Lineup[healer]
			}
			if got := f.frame(false).Caster; got != want {
				t.Fatalf("manual caster %q, want %q", got, want)
			}
			paid, hp := f.Mana[striker], e.HP
			f.fight(.1)
			if mode == "other-owner" {
				if e.HP >= hp || f.Attack[striker] <= 0 {
					t.Fatal("Mend suppressed an independent attack")
				}
				return
			}
			if e.HP != hp || f.Attack[striker] > 0 || f.Mana[striker] < paid {
				t.Fatalf("basic during Spark: HP %d -> %d, mana %.1f -> %.1f", hp, e.HP, paid, f.Mana[striker])
			}
			for range 14 {
				f.fight(.1)
			}
			if e.HP >= hp || f.Attack[striker] <= 0 || f.frame(false).Caster != "" {
				t.Fatal("attack did not resume after casting")
			}
		})
	}
}

func TestChannelMovementOwnership(t *testing.T) {
	for _, mode := range []string{"follow", "post", "evade", "takeover", "handoff", "auto", "auto-takeover"} {
		t.Run(mode, func(t *testing.T) {
			f, e := profileParty(t)
			f.mesh = makeMesh([]fieldRect{{W: 100, D: 100}}, nil)
			f.Members = [3]point{{0, 0}, {-3, 2}, {0, -2}}
			f.direction = point{X: 1}
			e.point = point{1, 0}
			if mode == "auto" || mode == "auto-takeover" {
				f.cyclePlan(striker)
				f.assist(.1, e)
			} else {
				f.cast("spark")
			}
			switch mode {
			case "post":
				f.posts = map[string]point{f.Lineup[striker]: {3, 2}}
			case "evade":
				p := f.profilePair(striker).Normal
				p.Evade = true
				setProfile(t, f, striker, "normal", p)
				f.markCast(e, "danger", 1, 2, f.Members[striker])
			case "takeover", "auto-takeover":
				f.handoff(striker)
			case "handoff":
				f.handoff(healer)
			}
			if f.Casting.Remaining <= .1 && f.Support[striker].Remaining <= .1 {
				t.Fatal("missing Spark")
			}
			before := f.Members
			f.move(.1)
			if d := before[striker].dist(f.Members[striker]); d <= 0 || d > .220001 {
				t.Errorf("caster moved %.3f m in 100 ms", d)
			}
			if d := before[f.Leader].dist(f.anchor()); f.Leader != striker && math.Abs(d-.46) > 1e-6 {
				t.Errorf("non-casting leader moved %.3f m in 100 ms", d)
			}
		})
	}
}
