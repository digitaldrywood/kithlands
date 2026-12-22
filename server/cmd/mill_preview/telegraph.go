package main

import "math"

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
	var outcome guardForecast
	for j := range f.Progress.Size {
		if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		hits := f.impactWindow(j, 0, max(combatStep, e.Remaining)+impactTolerance, nil, max(f.Shield, duration))
		damage := f.predictedDamage(j, hits.firstAt, hits)
		hp := f.Progress.HP[j]
		if damage >= hp && tideHeal > 0 {
			forecast := f.Progress
			f.aid(&forecast, f.Leader, j, f.healingAmount(f.Leader, j, tideHeal))
			hp = forecast.HP[j]
		}
		if damage >= hp {
			outcome.casualties++
		} else if j == tank || f.signatures() {
			outcome.survivors++
		}
	}
	return outcome
}

func (f *fieldSession) impactWindow(j int, start, end float64, interrupted *foeState, shield float64) impactDamage {
	var hits impactDamage
	for k := range f.Foes {
		e := &f.Foes[k]
		deadline := max(combatStep, e.Remaining)
		if e == interrupted || !liveBlast(e) || e.Returning || deadline < start || deadline > end {
			continue
		}
		if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		guarded := coversImpact(shield, e.Remaining) && (j == tank || f.signatures())
		damage := f.incomingDamage(e, j, f.announcedPower(e), true, guarded)
		if hits.total == 0 || deadline < max(combatStep, hits.firstAt)-impactTolerance {
			hits.first = damage
		}
		if hits.total == 0 || e.Remaining < hits.firstAt {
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
	var imminent [len(f.Members)]impactDamage
	var totals [len(f.Members)]int
	for i := range f.Foes {
		e := &f.Foes[i]
		if !liveBlast(e) || e.Returning {
			continue
		}
		deadline := max(combatStep, e.Remaining)
		for j := range frame.Party {
			if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				continue
			}
			guarded := f.guarded(j) && f.shieldCoversImpact(e)
			damage := f.incomingDamage(e, j, f.announcedPower(e), true, guarded)
			totals[j] += damage
			m, next := &frame.Party[j], &imminent[j]
			if next.total == 0 || deadline < next.firstAt-impactTolerance {
				*next = impactDamage{first: damage, firstAt: deadline}
				m.ImpactGuarded = guarded
			}
			if deadline <= next.firstAt+impactTolerance {
				next.total += damage
				m.ImpactGuarded = m.ImpactGuarded && guarded
			}
			if m.Impact == 0 || e.Remaining < m.Impact {
				m.Impact = e.Remaining
				m.ImpactDuration = e.Duration
			}
		}
	}
	for j := range frame.Party {
		m := &frame.Party[j]
		if m.Impact == 0 {
			continue
		}
		next, total := imminent[j], totals[j]
		m.ImpactDamage = f.predictedDamage(j, m.Impact, next)
		m.ImpactLethal = m.ImpactDamage >= f.Progress.HP[j]
		if total > next.total {
			m.ImpactTotal = m.ImpactDamage + total - next.total
			m.ChainLethal = !m.ImpactLethal && m.ImpactTotal >= f.Progress.HP[j]
		}
		if j == f.Leader && (!m.ImpactGuarded || m.ImpactLethal || m.ChainLethal) {
			m.DodgeExit = f.dodgeExit(m.Impact)
		}
	}
}
