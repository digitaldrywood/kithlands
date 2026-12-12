package main

import (
	"errors"
	"fmt"
)

type tempestRules struct {
	Name, Material                                  string
	Power, Overlap, Frequency, Gold, Rarity, Amount int
	Haste                                           float64
}

type difficultyCard struct {
	Tempest   bool   `json:"tempest"`
	Name      string `json:"name"`
	Risk      string `json:"risk"`
	Incentive string `json:"incentive"`
	Blocked   string `json:"blocked,omitempty"`
}

func (f *fieldSession) checkTempest() error {
	r := f.rules.Tempest
	if r.Name == "" || r.Haste <= 1 || r.Haste > 2 || r.Power < 1 || r.Frequency < 2 || r.Overlap <= 0 || r.Gold <= 0 || r.Gold > 100 || r.Rarity < 1 || r.Rarity >= len(f.economy.Rarities) || r.Amount < 1 || f.material(r.Material).ID == "" {
		return errors.New("invalid tempest difficulty")
	}
	return nil
}

func (f *fieldSession) tempestActive() bool {
	return f.Tempest && f.Home == nil && f.Progress.Size == enemyID
}
func (f *fieldSession) difficultyBlock() string {
	if !f.Tempest && f.Progress.Size != enemyID {
		return "Recruit a full party of three."
	}
	if f.Rescue.Active || !f.canSwap() || f.engaging != "" || f.pending != "" || len(f.path) > 0 {
		return "Regroup at camp or an inn outside combat."
	}
	for _, c := range f.Support {
		if c.Remaining > 0 {
			return "Wait for your companions to finish casting."
		}
	}
	return ""
}

func (f *fieldSession) setDifficulty(mode string) {
	if mode != "tempest" && mode != "normal" {
		return
	}
	if why := f.difficultyBlock(); why != "" {
		f.Progress.Message = why
		return
	}
	f.Tempest = mode == "tempest"
	f.Progress.Message = "Normal difficulty"
	if f.Tempest {
		f.Progress.Message = f.rules.Tempest.Name + " difficulty • Spread out to avoid shared damage."
	}
	f.dirty = true
}

func (f *fieldSession) difficultyCard() difficultyCard {
	r := f.rules.Tempest
	return difficultyCard{Tempest: f.Tempest, Name: r.Name, Blocked: f.difficultyBlock(),
		Risk:      fmt.Sprintf("Enemies attack %.0f%% faster with +%d power and cast more often. Each extra hero caught in a blast adds %d power to every hit.", 100*(r.Haste-1), r.Power, r.Overlap),
		Incentive: fmt.Sprintf("+%d%% kill and contract gold. Better drops from bosses and contracts. Bosses add %d %s.", r.Gold, r.Amount, f.material(r.Material).Name)}
}

func (f *fieldSession) tempestGold(base int) int {
	return base + base*f.rules.Tempest.Gold/100
}

// Count once at impact, before any member falls or a wipe returns the party
// home. The warning and actual hit share the same line-of-sight check.
func (f *fieldSession) overlapPower(center point, radius float64) int {
	if !f.tempestActive() {
		return 0
	}
	count := 0
	for i := range f.Progress.Size {
		if f.insideImpact(i, center, radius) {
			count++
		}
	}
	return max(0, count-1) * f.rules.Tempest.Overlap
}
