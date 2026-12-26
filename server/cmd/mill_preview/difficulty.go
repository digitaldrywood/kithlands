package main

import (
	"errors"
	"fmt"
)

type tempestOpening struct {
	Name, Warning           string
	Tier                    int
	Windup, Stagger, Radius float64
}

type tempestRules struct {
	Opening                                         tempestOpening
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
	o := r.Opening
	if o.Name == "" || o.Warning == "" || o.Tier < 2 || o.Tier > 3 || o.Windup < 1.5 || o.Windup > 4 || o.Stagger < .5 || o.Stagger >= o.Windup || o.Radius <= 0 || o.Radius > 4 {
		return errors.New("invalid tempest contract opening")
	}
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
	if f.companionCasting() {
		return "Wait for your companions to finish casting."
	}
	if f.Rescue.Active || !f.canSwap() || f.engaging != "" || f.pending != "" || len(f.path) > 0 {
		return "Regroup at camp or an inn outside combat."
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
		Risk:      fmt.Sprintf("+%.0f%% attack speed, +%d power, more casts. Blasts gain %d power per extra hero hit. Tier %d contract patrols open with %s. Spread out or interrupt.", 100*(r.Haste-1), r.Power, r.Overlap, r.Opening.Tier, r.Opening.Name),
		Incentive: fmt.Sprintf("+%d%% kill and contract gold. Better drops from bosses and contracts. Bosses add %d %s.", r.Gold, r.Amount, f.material(r.Material).Name)}
}

func (f *fieldSession) tempestGold(base int) int {
	return base + base*f.rules.Tempest.Gold/100
}

// Count once at impact, before any member falls or a wipe returns the party
// home. The warning and actual hit share the same line-of-sight check.
func (f *fieldSession) impactCount(center point, radius float64) int {
	count := 0
	for i := range f.Progress.Size {
		if f.insideImpact(i, center, radius) {
			count++
		}
	}
	return count
}

func (f *fieldSession) strikeBonus(p patrol, cast string, count int) int {
	return p.strikeImpact(cast) + f.overlapBonus(count, p.crowdPower(cast))
}

func (f *fieldSession) overlapBonus(count, perHero int) int {
	if f.tempestActive() {
		perHero = f.rules.Tempest.Overlap
	}
	return max(0, count-1) * perHero
}

// Pin the first strike on the rear rank and the second on the most
// separated ally. Lock both positions before anyone moves. These are
// ordinary interrupts, dodges and guards, including across a mid-cast save.
func (f *fieldSession) tempestOpening() {
	r := f.rules.Tempest.Opening
	if !f.tempestActive() || f.Contract.Tier < r.Tier {
		return
	}
	origin := f.contractGoal().point
	for i, e := range f.contractEnemies() {
		if e.HP <= 0 {
			continue
		}
		target := -1
		for j := range f.Progress.Size {
			if f.Progress.HP[j] <= 0 || !f.mesh.clear(e.point, f.Members[j]) {
				continue
			}
			if target < 0 || origin.dist(f.Members[j]) > origin.dist(f.Members[target]) {
				target = j
			}
		}
		if target >= 0 {
			origin = f.Members[target]
			f.markCast(e, r.Name, r.Windup+float64(i)*r.Stagger, r.Radius, origin)
			f.Progress.Message = r.Warning
		}
	}
}
