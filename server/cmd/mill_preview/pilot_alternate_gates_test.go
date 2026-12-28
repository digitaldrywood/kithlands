package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAlternateGates(t *testing.T) {
	if os.Getenv("KITHLANDS_GATE_PROBE") != "1" {
		t.Skip("set KITHLANDS_GATE_PROBE=1 for two fresh, isolated XP curves")
	}
	live := fresh(t).rules.Levels
	for _, scenario := range []struct {
		name                 string
		start, percent, gate int
		bridge, next         string
	}{
		{"rime", 7, 110, 9, "winter_handrail", "load_dose"},
		{"salt", 10, 105, 12, "salt_cradle", "salt_verdict"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			levels := stageJourneyLevels(t, live, scenario.start, scenario.percent)
			for _, flag := range []string{"HOUSE", "NIGHT", "DIVE", "SALT", "FREIGHT", "REED", "HANDLINE"} {
				t.Setenv("KITHLANDS_"+flag, "")
			}
			if scenario.name == "rime" {
				t.Setenv("KITHLANDS_HANDLINE", "1")
			} else {
				for _, flag := range []string{"REED", "FREIGHT", "SALT", "DIVE"} {
					t.Setenv("KITHLANDS_"+flag, "1")
				}
			}
			p := pilotWinterLoads(pilotFounder(t, "cleave"), "1")
			f := p.f
			if !slices.Equal(f.rules.Levels, levels) || !f.done(scenario.bridge) || !f.done(scenario.next) || p.wipes != 0 || f.PaidQuests[scenario.bridge].XP <= 0 {
				p.fail("alternative gate did not settle")
			}
			t.Logf("%s from L%d at %d%% · L%d needs %d XP · %s +%d XP · %s completed after %.1fs, %d XP, training %d/%d/%d", scenario.name, scenario.start, scenario.percent, scenario.gate, levels[scenario.gate-1], scenario.bridge, f.PaidQuests[scenario.bridge].XP, scenario.next, f.Elapsed, f.Progress.XP, f.Masteries["alden"].Training, f.Masteries["rook"].Training, f.Masteries["mira"].Training)
		})
	}
}

func stageJourneyLevels(t *testing.T, live []int, start, percent int) []int {
	t.Helper()
	levels := slices.Clone(live)
	for i := start - 1; i < len(levels); i++ {
		levels[i] = (levels[i]*percent + 50) / 100
	}
	root := t.TempDir()
	if err := os.Symlink(stagedReliefRules(t, levels), filepath.Join(root, "shared")); err != nil {
		t.Fatal(err)
	}
	wd := filepath.Join(root, "server", "cmd", "mill_preview")
	if err := os.MkdirAll(wd, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(wd)
	return levels
}
