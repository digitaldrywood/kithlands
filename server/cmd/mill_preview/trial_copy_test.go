package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func trialOutputParent(root, requested string) (string, error) {
	if requested == "" {
		return "", errors.New("choose a private trial directory")
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	out, err := filepath.Abs(requested)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, out)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return "", errors.New("trial output must be under this worktree's client/tmp")
	}
	info, err := os.Stat(out)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(out)
	if err != nil || !info.IsDir() || resolved != out {
		return "", errors.New("use an existing directory without symlinks")
	}
	return out, nil
}

func publishTrial(parent string, write func(string) error) (string, error) {
	stage, err := os.MkdirTemp(parent, ".trial20-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	if err = write(stage); err != nil {
		return "", err
	}
	out := filepath.Join(parent, strings.TrimPrefix(filepath.Base(stage), "."))
	if _, err = os.Lstat(out); !os.IsNotExist(err) {
		return "", errors.New("trial output already exists")
	}
	if err = os.Rename(stage, out); err != nil {
		return "", err
	}
	return out, nil
}

func trialSource(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("use a regular expedition save file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var header struct {
		Version        int
		TrialReserveID string      `json:"trial_reserve_id"`
		TalentPlan     *talentPlan `json:"talent_plan"`
		Foes           []struct{ Level int }
	}
	if err = json.Unmarshal(raw, &header); err != nil {
		return nil, err
	}
	if (header.Version != 1 && header.Version != 2) || header.TrialReserveID != "" || header.TalentPlan != nil || slices.ContainsFunc(header.Foes, func(e struct{ Level int }) bool { return e.Level > 15 }) {
		return nil, errors.New("expected an original level 15 rules save")
	}
	return raw, nil
}

func convertTrial20(t *testing.T, source, parent, dir string) (string, trialXPReport, error) {
	t.Helper()
	var report trialXPReport
	raw, err := trialSource(source)
	if err != nil {
		return "", report, err
	}
	work := filepath.Join(t.TempDir(), "source.json")
	if err = os.WriteFile(work, raw, 0600); err != nil {
		return "", report, err
	}
	g := testGame(t)
	g.chooseFounder = true
	live, err := g.newField(fieldShared, work)
	if err != nil {
		return "", report, err
	}
	if live.creating || live.TrialReserveID != "" || len(live.rules.Levels) != 15 || live.CurveVersion != 1 {
		return "", report, errors.New("no validated expedition under level 15 rules")
	}
	candidate, held := separateReserve(t, live)
	ledger, err := trialRecord(candidate, held)
	if err != nil {
		return "", report, err
	}
	candidate.TrialReserveID = trialReserveID(ledger)
	out, err := publishTrial(parent, func(stage string) error {
		record := filepath.Join(stage, "reserve.json")
		if err := os.WriteFile(record, ledger, 0600); err != nil {
			return err
		}
		check, err := os.ReadFile(record)
		if err != nil {
			return err
		}
		copyPath := filepath.Join(stage, "trial.json")
		state := candidate
		for range 2 {
			if err = state.save(copyPath); err != nil {
				return err
			}
			state, err = g.newField(dir, copyPath)
			if err != nil {
				return err
			}
			if delta := archiveDelta(candidate, state); delta != "" {
				return fmt.Errorf("trial changed %s", delta)
			}
			if state.RestedAt != candidate.RestedAt || state.XPCredit != candidate.XPCredit || !reflect.DeepEqual(state.Studies, candidate.Studies) || state.level() != live.level() || state.nextLevelXP() <= state.Progress.XP {
				return errors.New("trial changed levels, rest, credit or studies")
			}
			report, err = state.trialXPBalance(check)
			if err != nil {
				return err
			}
			if report.Company.Earned != live.Progress.XP || report.Credit.Earned != live.XPCredit {
				return errors.New("trial lost earned XP or legacy credit")
			}
			for id, old := range live.Masteries {
				if report.Heroes[id].Earned != old.Training || state.heroLevel(id) != live.heroLevel(id) {
					return fmt.Errorf("training changed for %s", id)
				}
			}
		}
		unchanged, err := os.ReadFile(source)
		if err != nil || !bytes.Equal(raw, unchanged) {
			return errors.New("source changed during copy")
		}
		return nil
	})
	return out, report, err
}

func TestCopyTrial20(t *testing.T) {
	source := os.Getenv("KITHLANDS_TRIAL_SOURCE")
	out := os.Getenv("KITHLANDS_TRIAL_OUT")
	if source == "" && out == "" {
		t.Skip("set KITHLANDS_TRIAL_SOURCE and KITHLANDS_TRIAL_OUT to copy a live save")
	}
	parent, err := trialOutputParent("../../../client/tmp", out)
	if err != nil {
		t.Fatal(err)
	}
	location, b, err := convertTrial20(t, source, parent, trialBandDir(t))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Private trial %s balances %s", location, encoded)
}

func TestTrialCopyPublication(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "isolated")
	if err := os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(out, link); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", root, filepath.Dir(root), link, filepath.Join(root, "absent")} {
		if _, err := trialOutputParent(root, bad); err == nil {
			t.Fatal("accepted output", bad)
		}
	}
	parent, err := trialOutputParent(root, out)
	if err != nil {
		t.Fatal(err)
	}
	stopped := errors.New("interrupted")
	if _, err = publishTrial(parent, func(stage string) error {
		if err := os.WriteFile(filepath.Join(stage, "reserve.json"), nil, 0600); err != nil {
			return err
		}
		return stopped
	}); !errors.Is(err, stopped) {
		t.Fatal("wrong interruption", err)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatal("published partial conversion", entries, err)
	}
}

func TestTrialCopyLegacy(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.Progress.XP = 216
	f.fieldGrowth = fieldGrowth{}
	if err := f.migrateLevels(&f.expedition); err != nil || f.XPCredit <= 0 {
		t.Fatal("missing legacy credit", err)
	}
	for _, id := range f.Lineup {
		m := f.Masteries[id]
		m.Training = 216
		m.Rested = 23*restUnit + 93
		f.Masteries[id] = m
	}
	f.awardXP(8605 - f.Progress.XP)
	source := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(source); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	path, b, err := convertTrial20(t, source, root, dir)
	if err != nil {
		t.Fatal(err)
	}
	if b.Credit.Held != f.XPCredit || b.Company.Active != 5020 || b.Company.Earned != 8605 || b.Heroes["mira"].Earned != 8605 {
		t.Fatal("wrong projection", b)
	}
	if _, err := trialSource(filepath.Join(path, "trial.json")); err == nil {
		t.Fatal("converted an existing trial")
	}
	if _, err := trialSource(filepath.Join(path, "reserve.json")); err == nil {
		t.Fatal("treated ledger as a save")
	}
	save := filepath.Join(path, "trial.json")
	g := testGame(t)
	g.chooseFounder = true
	active, err := g.newField(dir, save)
	if err != nil {
		t.Fatal(err)
	}
	gain := active.nextLevelXP() - active.Progress.XP
	active.awardXP(gain - 1)
	if active.level() != 15 {
		t.Fatal("premature promotion")
	}
	if err = active.save(save); err != nil {
		t.Fatal(err)
	}
	active, err = g.newField(dir, save)
	if err != nil {
		t.Fatal(err)
	}
	active.awardXP(1)
	raw, err := os.ReadFile(filepath.Join(path, "reserve.json"))
	if err != nil {
		t.Fatal(err)
	}
	after, err := active.trialXPBalance(raw)
	if err != nil || active.level() != 16 || after.Credit != b.Credit || after.Company.Earned != b.Company.Earned+gain || after.Company.Held != b.Company.Held || after.Heroes["mira"].Earned != b.Heroes["mira"].Earned+gain {
		t.Fatal("lost reserve after earned promotion", after, err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
		t.Fatal("duplicate copy", err)
	}
}
