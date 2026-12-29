package main

const stingingFry = "shoal_darter"

type shoalSchool struct {
	Recovery float64
	Shielded string
}

func (f *fieldSession) schoolRush(e *foeState, trap *patrolTrap, fallback point) {
	target, far := fallback, 0.
	for i := range f.Progress.Size {
		ally := f.Members[i]
		if gap := e.dist(ally); e.Threat[i] > 0 && f.Progress.HP[i] > 0 && gap > far && gap <= engageRange && f.mesh.clear(e.point, ally) {
			target, far = ally, gap
		}
	}
	s := trap.FollowUp
	e.BraceSpent = true
	f.markCast(e, s.Name, s.Windup, s.Radius, target)
}

func (f *fieldSession) schoolCover(e *foeState, i int) bool {
	trap := f.bracedTraps[e.ID]
	return trap != nil && e.Cast == trap.FollowUp.Name && e.Marked != 0 && e.Marked&(1<<i) == 0
}

func (f *fieldSession) stopSchoolRush(e *foeState) bool {
	center := point{e.AOEX, e.AOEZ}
	for i := range f.Progress.Size {
		if f.guarded(i) && f.schoolCover(e, i) && f.insideImpact(i, center, e.Radius) {
			e.endWindup()
			e.Status = "Attacking"
			f.Progress.Message = f.secondToll.shoals.Lightship.School.Shielded
			return true
		}
	}
	return false
}
