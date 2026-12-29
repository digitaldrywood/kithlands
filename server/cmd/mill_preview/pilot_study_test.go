package main

import (
	"maps"
	"os"
	"path/filepath"
	"strconv"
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

func (c *campaign) healPilot(id string) {
	c.t.Helper()
	f := c.f
	lead := f.roleIndex(healer)
	if lead < 0 || lead >= f.Progress.Size || f.Lineup[lead] != "mira" || f.Leader == lead {
		c.fail("Mira must start as a companion")
	}
	start, counters := f.Elapsed, c.counters
	c.input(fieldCommand{Leader: &lead})
	if f.Leader != lead || c.v.Leader != lead {
		c.fail("could not take control of Mira")
	}
	c.t.Log("Take over Mira. Leave the other heroes in Spread. Cast Springwell when anyone drops below 65% health. Use Moonwell when Mira falls below 55 mana.")
	c.tick("")
	c.tick("")
	healing, casts, wells := 0, 0, 0
	for f.Elapsed-start < 180 && c.v.Combat && f.foe(id) != nil {
		if c.v.Leader != lead || c.downs != 0 {
			c.fail("lost a hero during the handoff")
		}
		lowest := 100
		for _, m := range c.v.Party {
			lowest = min(lowest, 100*m.HP/m.MaxHP)
		}
		action := ""
		for _, s := range c.v.Skills {
			if s.Owner != lead || s.Locked || s.Reason != "" {
				continue
			}
			if s.ID == "moonwell" && c.v.Party[lead].Mana < 55 {
				action = s.ID
				break
			}
			if s.ID == "mend" && lowest < 65 {
				action = s.ID
			}
		}
		for range 9 {
			before := f.Mana[lead]
			releasing := f.CastID == "mend"
			c.tick(action)
			switch action {
			case "mend":
				if f.CastID != action {
					c.fail("Springwell did not begin")
				}
				casts++
				c.t.Logf("+%.1fs  Springwell with the weakest ally at %d%% health", f.Elapsed-start, lowest)
			case "moonwell":
				if f.Cooldowns[action] <= 0 || f.Mana[lead] <= before {
					c.fail("Moonwell did not restore mana")
				}
				wells++
				c.t.Logf("+%.1fs  Moonwell raised Mira from %.0f to %.0f mana", f.Elapsed-start, before, f.Mana[lead])
			}
			if releasing && f.CastID != "mend" {
				for _, ev := range c.v.Events {
					if ev.Kind == "mend" && !ev.Passive && ev.Actor == strconv.Itoa(lead) {
						healing -= ev.Amount
					}
				}
			}
			action = ""
			if !c.v.Combat {
				break
			}
		}
	}
	if !f.Rescue.Secured[id] || f.Leader != lead || c.downs != 0 || casts == 0 || healing <= 0 || wells == 0 {
		c.fail("Mira did not clear the Pilot with both healing skills")
	}
	c.t.Logf("Pilot defeated in %.1fs. Springwell restored %d HP across %d casts. Moonwell casts %d. Companions countered %d times.", f.Elapsed-start, healing, casts, wells, c.counters-counters)
}
