package main

// Keep visual danger prompts consistent with damage even at wall edges.
func (f *fieldSession) insideImpact(i int, center point, radius float64) bool {
	return f.Progress.HP[i] > 0 && f.Members[i].dist(center) <= radius && f.mesh.clear(center, f.Members[i])
}

type impactDamage struct {
	total   int
	first   int
	firstAt float64
}

func (f *fieldSession) simultaneousDamage(j int, at float64, interrupted *foeState) impactDamage {
	var hits impactDamage
	for k := range f.Foes {
		e := &f.Foes[k]
		if e == interrupted || !liveBlast(e) || e.Returning || e.Remaining < at-impactTolerance || e.Remaining > at+impactTolerance {
			continue
		}
		if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		guarded := f.guarded(j) && f.shieldCoversImpact(e)
		damage := f.incomingDamage(e, j, f.announcedPower(e), true, guarded)
		if hits.total == 0 {
			hits.first = damage
		}
		hits.total += damage
	}
	return hits
}

func (f *fieldSession) protectedDamage(hits impactDamage) int {
	return hits.total - hits.first + f.intercedeDamage(hits.first)
}

func (f *fieldSession) predictedDamage(j int, at float64, hits impactDamage) int {
	if hits.total > 0 && f.Cooldowns["intercede:"+f.Lineup[j]] >= at+combatStep {
		return f.protectedDamage(hits)
	}
	return hits.total
}

func (f *fieldSession) lethalImpact(j int, at float64) bool {
	hits := f.simultaneousDamage(j, at, nil)
	return f.predictedDamage(j, at, hits) >= f.Progress.HP[j]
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
				m.ImpactGuarded = f.guarded(j) && f.shieldCoversImpact(e)
				m.ImpactLethal = f.lethalImpact(j, e.Remaining)
			}
		}
	}
}
