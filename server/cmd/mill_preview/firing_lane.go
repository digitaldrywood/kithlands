package main

// Mobile ranged companions keep their normal wing when they can fight from it.
// Otherwise seek a clear firing lane near the leader. Never chase a patrol
// around a corner, through a hazard or outside the formation's leash.
func (f *fieldSession) firingLane(i int, slot, wing point) point {
	lead, at := f.anchor(), f.Members[i]
	e := f.priorityTarget(i, f.foe(f.Target))
	if e == nil || !e.Chasing || e.Returning || e.HP <= 0 || !f.mesh.clear(lead, e.point) {
		return slot
	}
	reach := f.attackReach(i) - .15
	if slot.dist(e.point) < reach && f.mesh.clear(slot, e.point) {
		return slot
	}
	distance := lead.dist(e.point)
	if distance < .1 || distance > reach+3.25 || at.dist(lead) > 4 {
		return slot
	}
	forward := e.sub(lead).mul(1 / distance)
	side := point{-forward.Z, forward.X}
	if along(side, wing) < 0 {
		side = side.mul(-1)
	}
	best, cost := slot, 1e9
	for _, lateral := range []float64{1.1, 2.1, .55, -1.1, -2.1} {
		for _, depth := range []float64{-1, 0, 1, 2, 3} {
			p := lead.add(forward.mul(depth)).add(side.mul(lateral))
			if p.dist(lead) > 3.25 || p.dist(lead) < .9 || p.dist(e.point) >= reach || p.dist(e.point) < 2.4 {
				continue
			}
			score := p.dist(slot) + .45*p.dist(at)
			if lateral < 0 {
				score += 1
			}
			if score >= cost || !f.mesh.clear(lead, p) || !f.mesh.clear(at, p) || !f.mesh.clear(p, e.point) || f.blastAt(p) != nil {
				continue
			}
			// In a trio the slot indices sum to 0 + 1 + 2. Leave the other wing clear.
			if f.Progress.Size == 3 && p.dist(f.Members[3-i-f.Leader]) < .8 {
				continue
			}
			best, cost = p, score
		}
	}
	return best
}
