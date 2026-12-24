package main

import (
	"cmp"
	"math"
	"slices"
)

// Keep visual danger prompts consistent with damage even at wall edges.
func (f *fieldSession) insideImpact(i int, center point, radius float64) bool {
	return f.Progress.HP[i] > 0 && f.Members[i].dist(center) <= radius && f.mesh.clear(center, f.Members[i])
}

type impactDamage struct {
	total   int
	first   int
	firstAt float64
}

func (f *fieldSession) simultaneousDamage(j int, at float64) impactDamage {
	deadline := max(combatStep, at)
	return f.impactWindow(j, deadline-impactTolerance, deadline+impactTolerance, nil, f.Shield)
}

func (f *fieldSession) survivesWarnings(j int, interrupted *foeState) bool {
	hits := f.impactWindow(j, 0, math.Inf(1), interrupted, f.Shield)
	return f.predictedDamage(j, hits.firstAt, hits) < f.Progress.HP[j]
}

type guardForecast struct {
	survivors, casualties int
}

func (f *fieldSession) forecastGuard(e *foeState, duration float64, tideHeal int) guardForecast {
	if tideHeal <= 0 {
		return f.guardOutcome(e, duration)
	}
	projected := *f
	var amounts [enemyID]int
	for j := range f.Progress.Size {
		amounts[j] = tideHeal
	}
	projected.Progress = f.projectHealing(f.Leader, amounts, 0)
	return projected.guardOutcome(e, duration)
}

func (f *fieldSession) guardOutcome(e *foeState, duration float64) guardForecast {
	var outcome guardForecast
	for j := range f.Progress.Size {
		if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		hits := f.impactWindow(j, 0, max(combatStep, e.Remaining)+impactTolerance, nil, max(f.Shield, duration))
		damage := f.predictedDamage(j, hits.firstAt, hits)
		if damage >= f.Progress.HP[j] {
			outcome.casualties++
		} else if j == tank || f.signatures() {
			outcome.survivors++
		}
	}
	return outcome
}

func (f *fieldSession) impactWindow(j int, start, end float64, interrupted *foeState, shield float64) impactDamage {
	var sequence impactSequence
	return sequence.window(f, j, f.orderedBlasts(), start, end, interrupted, shield)
}

func (f *fieldSession) orderedBlasts() []*foeState {
	var warnings []*foeState
	for k := range f.Foes {
		e := &f.Foes[k]
		if liveBlast(e) && !e.Returning {
			warnings = append(warnings, e)
		}
	}
	slices.SortStableFunc(warnings, func(a, b *foeState) int {
		return cmp.Compare(a.Remaining, b.Remaining)
	})
	return warnings
}

type impactSequence struct {
	balance   talentFractions
	loss      int
	healing   int
	intercede float64
}

func (seq *impactSequence) add(f *fieldSession, j int, e *foeState, guarded bool) int {
	if seq.loss == 0 {
		seq.balance = f.talentBalance(j)
		if seq.intercede == 0 {
			seq.intercede = f.Cooldowns["intercede:"+f.Lineup[j]]
		}
	}
	hp := f.Progress.HP[j] + seq.healing - seq.loss
	damage := f.hitValue(e, j, hp, f.announcedPower(e), true, guarded, &seq.balance)
	if seq.loss == 0 && coversImpact(seq.intercede, e.Remaining) {
		seq.loss = f.intercedeDamage(damage)
	} else {
		seq.loss += damage
	}
	return damage
}

type rescueWindow struct {
	warnings []*foeState
	at       float64
	hits     impactDamage
}

func (w rescueWindow) survives(f *fieldSession, j, hp int, intercede float64) bool {
	seq := impactSequence{healing: hp - f.Progress.HP[j], intercede: intercede}
	seq.window(f, j, w.warnings, 0, max(combatStep, w.at)+impactTolerance, nil, f.Shield)
	return seq.loss < hp
}

func (seq *impactSequence) window(f *fieldSession, j int, warnings []*foeState, start, end float64, interrupted *foeState, shield float64) impactDamage {
	var hits impactDamage
	for _, e := range warnings {
		deadline := max(combatStep, e.Remaining)
		if deadline > end {
			break
		}
		if e == interrupted || deadline < start || !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		guarded := coversImpact(shield, e.Remaining) && (j == tank || f.signatures())
		damage := seq.add(f, j, e, guarded)
		if hits.total == 0 {
			hits.first = damage
			hits.firstAt = e.Remaining
		}
		hits.total += damage
	}
	return hits
}

func (f *fieldSession) protectedDamage(hits impactDamage) int {
	return hits.total - hits.first + f.intercedeDamage(hits.first)
}

func (f *fieldSession) predictedDamage(j int, at float64, hits impactDamage) int {
	if hits.total > 0 && coversImpact(f.Cooldowns["intercede:"+f.Lineup[j]], at) {
		return f.protectedDamage(hits)
	}
	return hits.total
}

func (f *fieldSession) impactLoss(j int, at float64) int {
	hits := f.simultaneousDamage(j, at)
	return f.predictedDamage(j, hits.firstAt, hits)
}

func (f *fieldSession) lethalImpact(j int, at float64) bool {
	return f.impactLoss(j, at) >= f.Progress.HP[j]
}

func (next impactNotice) precedes(current impactNotice, slot int, selected bool) bool {
	if current.ExposedSlots == 0 {
		return true
	}
	leader := 1 << slot
	if next.ExposedSlots&leader != current.ExposedSlots&leader {
		return next.ExposedSlots&leader != 0
	}
	if next.Remaining != current.Remaining {
		return next.Remaining < current.Remaining
	}
	return selected
}

func (f *fieldSession) forecast(frame *fieldFrame) {

	var sequence [len(f.Members)]impactSequence
	for _, e := range f.orderedBlasts() {
		deadline := max(combatStep, e.Remaining)
		for j := range frame.Party {
			if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				continue
			}
			guarded := f.guarded(j) && f.shieldCoversImpact(e)
			sequence[j].add(f, j, e, guarded)
			m := &frame.Party[j]
			if m.Impact == 0 {
				m.Impact = e.Remaining
				m.ImpactDuration = e.Duration
				m.ImpactGuarded = guarded
			}
			if deadline <= max(combatStep, m.Impact)+impactTolerance {
				m.ImpactDamage = sequence[j].loss
				m.ImpactGuarded = m.ImpactGuarded && guarded
			}
		}
	}
	for j := range frame.Party {
		m := &frame.Party[j]
		if m.Impact == 0 {
			continue
		}
		total := sequence[j].loss
		m.ImpactLethal = m.ImpactDamage >= f.Progress.HP[j]
		if total > m.ImpactDamage {
			m.ImpactTotal = total
			m.ChainLethal = !m.ImpactLethal && m.ImpactTotal >= f.Progress.HP[j]
		}
		if j == f.Leader && (!m.ImpactGuarded || m.ImpactLethal || m.ChainLethal) {
			m.DodgeExit = f.dodgeExit(m.Impact)
		}
	}
}
