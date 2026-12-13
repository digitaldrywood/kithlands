package main

import (
	"math"
	"testing"
)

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
