package main

// Keep visual danger prompts consistent with damage even at wall edges.
func (f *fieldSession) insideImpact(i int, center point, radius float64) bool {
	return f.Progress.HP[i] > 0 && f.Members[i].dist(center) <= radius && f.mesh.clear(center, f.Members[i])
}

func (f *fieldSession) forecast(frame *fieldFrame) {
	for i := range f.Foes {
		e := &f.Foes[i]
		if !liveBlast(e) {
			continue
		}
		for j := range frame.Party {
			m := &frame.Party[j]
			if (m.Impact == 0 || e.Remaining < m.Impact) && f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				m.Impact = e.Remaining
				m.ImpactGuarded = f.guarded(j) && f.shieldCoversImpact(e)
			}
		}
	}
}
