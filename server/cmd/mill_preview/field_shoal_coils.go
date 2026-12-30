package main

func coilWatch(id string) (int, int) {
	switch id {
	case wreckHound:
		return 7, 1
	case "shoal_raider":
		return 8, 1
	case "shoal_eel":
		return 9, 0
	}
	return 0, 0
}

func (f *fieldSession) catchCoils(e *foeState) bool {
	job, stop := coilWatch(e.ID)
	if job == 0 || e.BraceSpent {
		return false
	}
	d := &f.secondToll.shoals
	j := &d.Jobs[job]
	if f.Marks["accepted:"+j.Quest.ID] == 0 || f.done(j.Quest.ID) || f.progress(j.Quest) != stop {
		return false
	}
	h := &d.Hawser
	post := f.place(j.Steps[stop].Site).point
	var center point
	caught := false
	closest := h.Snap.Radius
	for i := range f.Progress.Size {
		if !f.insideImpact(i, post, h.Reach) {
			continue
		}
		a := f.Members[i]
		for j := i + 1; j < f.Progress.Size; j++ {
			b := f.Members[j]
			if gap := a.dist(b); gap <= closest && f.insideImpact(j, post, h.Reach) && f.mesh.clear(a, b) {
				closest, center, caught = gap, a.add(b).mul(.5), true
			}
		}
	}
	if !caught {
		return false
	}
	e.BraceSpent = true
	f.markCast(e, h.Snap.Name, h.Snap.Windup, h.Snap.Radius, center)
	return true
}
