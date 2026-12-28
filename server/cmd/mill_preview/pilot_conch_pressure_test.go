package main

import (
	"path/filepath"
	"testing"
	"time"
)

func pilotSnapclaws(p *homelandPilot, note int, recoverBetween bool) bool {
	c := p.c
	c.t.Helper()
	wipes := c.wipes
	manualDodge := c.ignoreCounters && c.dodgeWarnings
	if manualDodge {
		c.dodgeWarnings = false
		defer func() { c.dodgeWarnings = true }()
	}
	for i, enemy := range []string{"conch_crab_1", "conch_crab_2"} {
		if recoverBetween {
			p.recover()
		}
		p.say("shell", note)
		action := "engage:" + enemy
		if !c.v.Conch.Sounded || p.row("conch_crabs").Action != action {
			c.fail("wrong snapclaw")
		}
		for range 300 {
			if c.wipes != wipes {
				return false
			}
			if c.v.Conch == nil {
				c.fail("left Tideglass during snapclaw fight")
			}
			if c.v.Combat {
				if exit := c.v.Party[0].DodgeExit; manualDodge && exit != nil {
					if len(c.f.path) == 0 {
						c.input(fieldCommand{Go: true, point: *exit})
					} else {
						c.tick("")
					}
				} else {
					c.fight()
				}
				continue
			}
			if c.v.Conch.Cleared == i+1 {
				break
			}
			c.turn(action)
		}
		if c.v.Conch.Cleared != i+1 {
			c.fail("could not clear " + enemy)
		}
	}
	return true
}

func TestConchPressure(t *testing.T) {
	for _, job := range []string{"barrier", "spring", "frost", "anchor", "song"} {
		t.Run(job, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "shell.json")
			load := func(t *testing.T) *campaign {
				t.Helper()
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				return &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, collectNearby: true, dodgeWarnings: true, low: 100}
			}
			start := load(t)
			if !start.v.Creating {
				t.Fatal("expected blank roster")
			}
			start.tick("create:fenn:" + job + ":Dara")
			checkFounderInventory(t, start.v)
			_, note := pilotConchStart(start, true)
			base := start.f
			if start.v.Level != 3 || base.soloID() != "fenn" || base.hero("fenn").ClassID != job || start.wipes != 0 {
				start.fail("expected level three solo founder at the shell")
			}
			t.Logf("SNAP starting stock ration=%d water=%d", base.count("ration"), base.count("water"))
			if err := base.save(path); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []struct {
				name           string
				dodge, recover bool
			}{{"stand", false, false}, {"recover", false, true}, {"dodge", true, false}, {"both", true, true}, {"counter", true, true}} {
				t.Run(mode.name, func(t *testing.T) {
					c := load(t)
					f := c.f
					if f.Progress.HP != base.Progress.HP || f.Mana != base.Mana || f.Elapsed != base.Elapsed || f.anchor() != base.anchor() || c.v.Conch == nil || c.v.Conch.Cleared != 0 {
						t.Fatal("unequal start at the shell")
					}
					c.dodgeWarnings, c.ignoreCounters = mode.dodge, mode.name != "counter"
					c.patrolCasts, c.patrolImpacts = map[string]int{}, map[string]int{}
					p := newHomelandPilot(c, "B06", "fenn", "conch_", "board", true)
					win := pilotSnapclaws(p, note, mode.recover)
					t.Logf("SNAP %s %s victory=%t elapsed=%.1fs low=%d%% damage=%d hp=%d→%d mana=%.1f→%.1f ration=%d water=%d moved=%.2f counters=%d casts=%v impacts=%v", job, mode.name, win, f.Elapsed-base.Elapsed, c.low, c.tankHits, base.Progress.HP[0], f.Progress.HP[0], base.Mana[0], f.Mana[0], base.count("ration")-f.count("ration"), base.count("water")-f.count("water"), c.walked, c.counters, c.patrolCasts, c.patrolImpacts)
					if c.ignoreCounters && c.counters != 0 {
						t.Error("counter used during an isolated movement trial")
					}
					if !mode.recover && (base.count("ration") > f.count("ration") || base.count("water") > f.count("water")) {
						t.Error("supplies used during no-recovery trial")
					}
					if mode.dodge && mode.recover && (!win || c.downs != 0) {
						t.Error("prepared solo founder should survive both snapclaws")
					}
				})
			}
		})
	}
}
