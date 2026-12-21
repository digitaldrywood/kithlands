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
	return f.impactWindow(j, at-impactTolerance, at+impactTolerance, nil)
}

func (f *fieldSession) survivesWarnings(j int, interrupted *foeState) bool {
	hits := f.impactWindow(j, 0, math.Inf(1), interrupted)
	return f.predictedDamage(j, hits.firstAt, hits) < f.Progress.HP[j]
}

func (f *fieldSession) impactWindow(j int, start, end float64, interrupted *foeState) impactDamage {
	var hits impactDamage
	for k := range f.Foes {
		e := &f.Foes[k]
		if e == interrupted || !liveBlast(e) || e.Returning || e.Remaining < start || e.Remaining > end {
			continue
		}
		if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		guarded := f.guarded(j) && f.shieldCoversImpact(e)
		damage := f.incomingDamage(e, j, f.announcedPower(e), true, guarded)
		if hits.total == 0 || e.Remaining < hits.firstAt-impactTolerance {
			hits.first, hits.firstAt = damage, e.Remaining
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
	return f.predictedDamage(j, at, f.simultaneousDamage(j, at))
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
	for i := range f.Foes {
		e := &f.Foes[i]
		if !liveBlast(e) || e.Returning {
			continue
		}
		for j := range frame.Party {
			m := &frame.Party[j]
			if (m.Impact == 0 || e.Remaining < m.Impact) && f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				m.Impact = e.Remaining
				m.ImpactDuration = e.Duration
				m.ImpactGuarded = f.guarded(j) && f.shieldCoversImpact(e)
			}
		}
	}
	for j := range frame.Party {
		m := &frame.Party[j]
		if m.Impact > 0 {
			m.ImpactDamage = f.impactLoss(j, m.Impact)
			m.ImpactLethal = m.ImpactDamage >= f.Progress.HP[j]
		}
	}
}
