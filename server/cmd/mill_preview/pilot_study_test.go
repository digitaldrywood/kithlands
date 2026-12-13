package main

import (
	"maps"
	"os"
	"path/filepath"
	"time"
)

// Run the final guardian repeatedly from the same live combat save. Never
// alter the original campaign. Compare companion orders and tank responses.
func (c *campaign) studyPilot(id string) {
	t := c.t
	path := filepath.Join(t.TempDir(), "pilot.json")
	if err := c.f.save(path); err != nil {
		t.Fatal(err)
	}
	if dst := os.Getenv("KITHLANDS_PILOT_SAVE"); dst != "" {
		tmp, err := os.MkdirTemp(filepath.Dir(dst), ".pilot-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(tmp)
		file := filepath.Join(tmp, "copy.json")
		if err := c.f.save(file); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(file, dst); err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("KITHLANDS_PILOT_STUDY") != "1" {
		return
	}
	t.Logf("PILOT start id=%s hp=%v mana=%v level=%d positions=%v boss=%+v", id, c.f.Progress.HP, c.f.Mana, c.f.level(), c.f.Members, c.f.foe(id).fieldEnemy)
	for _, mode := range []string{"manual", "auto", "no-dodge", "only-mira", "only-rook", "rook-dodge", "mira-dodge"} {
		for _, rotation := range []string{"regular", "react", "no-counter", "basic"} {
			f, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			if f.Progress.HP != c.f.Progress.HP || f.Mana != c.f.Mana || f.Members != c.f.Members || f.Elapsed != c.f.Elapsed || !maps.Equal(f.Cooldowns, c.f.Cooldowns) || f.foe(id) == nil || f.foe(id).HP != c.f.foe(id).HP {
				t.Fatal("pilot save mismatch")
			}
			for _, slot := range []int{striker, healer} {
				if mode == "manual" || mode == "only-mira" && slot == striker || mode == "only-rook" && slot == healer {
					continue
				}
				p := f.profilePair(slot).Boss
				if mode == "no-dodge" || mode == "rook-dodge" && slot == healer || mode == "mira-dodge" && slot == striker {
					p.Evade = false
				}
				f.updateProfile(slot, fieldOrder{Mode: "profile", Slot: "boss", Profile: &p, Switch: "auto"})
				if active, ok := f.activeProfile(slot); !ok || active.Evade != p.Evade {
					t.Fatal("profile did not activate")
				}
			}
			r := campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, skipCounters: rotation == "no-counter", companionsOnly: rotation == "basic"}
			for r.ticks < 3600 && r.wipes == 0 && f.foe(id) != nil {
				// Same 900 ms decision interval. Use a previously idle turn
				// only if a counter is lit during a party member's channel.
				if rotation == "react" && r.v.Remaining > 0 {
					counter := ""
					for _, s := range r.v.Skills {
						if s.Counter {
							counter = s.ID
							break
						}
					}
					r.turn(counter)
					continue
				}
				r.fight()
			}
			won := r.wipes == 0 && f.Rescue.Secured[id]
			t.Logf("PILOT %s,%s,%t,%d,%d,%d,%d,%d,%d,%d,%d,%d,%.1f", mode, rotation, won, r.low, r.downs, r.wipes, r.counters, r.aftershocks, r.echoHits, r.guardianDamage, r.tankHits, r.tankHeals, f.Elapsed-c.f.Elapsed)
			if !won && r.wipes == 0 {
				r.fail("no result for " + mode + " " + rotation)
			}
		}
	}
}
