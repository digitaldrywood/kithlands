package main

func along(axis, offset point) float64 {
	return axis.X*offset.X + axis.Z*offset.Z
}

// Choose the nearer wings after a change of heading. The assignment depends only
// on current positions, so a reload midway through a reversal needs no new state.
func (f *fieldSession) wingAxis() point {
	return f.wings(f.Facing)
}

func (f *fieldSession) wings(forward point) point {
	side := point{-forward.Z, forward.X}
	if f.Progress.Size < 2 || f.Formation == "column" {
		return side
	}
	a := f.Members[(f.Leader+1)%f.Progress.Size]
	b := f.Members[(f.Leader+2)%f.Progress.Size]
	if along(side, a.sub(b)) > .001 {
		return side.mul(-1)
	}
	return side
}

func (f *fieldSession) formationGoal(rank int, wing point) point {
	goal := f.formationSlot(rank, wing)
	if rank != 2 || f.Progress.Size < 3 {
		return goal
	}
	first := f.formationSlot(1, wing.mul(-1))
	if goal.dist(first) >= .7 {
		return goal
	}
	lead := f.anchor()
	for _, offset := range []point{first.sub(lead).mul(2), f.Facing.mul(-1.25), wing, wing.mul(-1), f.Facing, f.Facing.add(wing), f.Facing.sub(wing)} {
		if p := lead.add(offset); p.dist(first) >= .7 && p.dist(lead) >= .7 && f.mesh.clear(lead, p) {
			if _, busy := f.residentNear(p); busy {
				continue
			}
			return p
		}
	}
	return goal
}

const residentRoom = .94
const wildernessResidentOffsetZ = -.87

func (f *fieldSession) residentNear(at point) (point, bool) {
	if watch := f.wage.watch; watch != nil {
		center := watch.start
		if f.Marks[lifelineQuest] != 0 {
			center = f.lifelinePosition()
		}
		diff := at.sub(center)
		if along(diff, diff) < residentRoom*residentRoom {
			return center, true
		}
	}
	for _, center := range f.residents {
		diff := at.sub(center)
		if along(diff, diff) < residentRoom*residentRoom {
			return center, true
		}
	}
	return point{}, false
}

func (f *fieldSession) formationSlot(rank int, wing point) point {
	goal := f.travelSlot(rank, wing)
	center, crowded := f.residentNear(goal)
	if !crowded {
		return goal
	}
	lead := f.anchor()
	preferred := min(residentRoom, lead.dist(center))
	best, clearance := goal, -1.
	for _, direction := range [...]point{wing, f.Facing.mul(-1), wing.mul(-1), f.Facing} {
		p := goal.add(direction.mul(1.15))
		if _, busy := f.residentNear(p); busy || p.dist(lead) < .85 || !f.mesh.clear(lead, p) {
			continue
		}
		gap := guideClearance(lead, p, center)
		if gap >= preferred {
			return p
		}
		if gap > clearance {
			best, clearance = p, gap
		}
	}
	return best
}

func (f *fieldSession) travelSlot(rank int, wing point) point {
	lead := f.anchor()
	offset := f.Facing.mul(-1.25 * float64(rank))
	switch f.Formation {
	case "spread":
		offset = f.Facing.mul(-1.8).add(wing.mul(2.7))
	case "wedge":
		offset = f.Facing.mul(-1.18).add(wing.mul(.94))
	}
	if f.rider != "" {
		rear := f.Facing.mul(-1.25 * float64(rank+1))
		flank := wing.mul(2.35)
		if f.Formation != "column" {
			mounted := offset
			if f.Formation == "wedge" {
				mounted = f.Facing.mul(-1.95).add(wing.mul(1.55))
			}
			if p := lead.add(mounted); f.mesh.clear(lead, p) {
				return p
			}
		}
		columnEnd := lead.add(f.Facing.mul(-1.25 * float64(f.Progress.Size)))
		if f.mesh.clear(lead, columnEnd) {
			return lead.add(rear)
		}
		for _, slot := range []point{flank, flank.add(f.Facing.mul(.85))} {
			if p := lead.add(slot); f.mesh.clear(lead, p) {
				return p
			}
		}
		offset = f.Facing.mul(-1.25 * float64(rank))
	}
	goal, _ := f.mesh.project(lead.add(offset))
	space := .7
	if f.Formation == "column" && rank == 2 {
		space = 1.96
	}
	if goal.dist(lead) >= space && f.mesh.clear(lead, goal) {
		return goal
	}
	// Fold a wing behind its leader through a doorway, or fan out along
	// the wall when the leader has turned back against a dead end.
	for _, slot := range []point{f.Facing.mul(-1.08 * float64(rank)), wing.mul(.87), wing.mul(-.87)} {
		if p := lead.add(slot); f.mesh.clear(lead, p) {
			return p
		}
	}
	return lead
}

func (f *fieldSession) warpInFormation(landing point) {
	f.warp(landing)
	side := f.wingAxis()
	for rank := 1; rank < f.Progress.Size; rank++ {
		i := (f.Leader + rank) % f.Progress.Size
		f.Members[i] = f.formationGoal(rank, side.mul(float64(2*rank-3)))
	}
}

func (f *fieldSession) followStep(at, goal, wing point, step float64) point {
	lead := f.anchor()
	relative := at.sub(lead)
	// When the leader doubles back in a column, make a passing lane.
	// Preserve the step budget and give tight passages precedence.
	if at.dist(lead) < 2.35 && along(f.Facing, relative) > -.22 && along(f.Facing, goal.sub(lead)) < -.4 {
		if along(wing, relative) < -.12 {
			wing = wing.mul(-1)
		}
		if along(wing, relative) < .88 {
			pass := at.add(wing.mul(.94 - along(wing, relative)))
			if f.mesh.clear(at, pass) {
				return at.toward(pass, step)
			}
		}
	}
	// Stay beside the column until past the preceding rank. Cutting
	// diagonally back to the rear slot would clip the closer follower.
	if f.Formation == "column" && along(f.Facing, at.sub(goal)) > .57 {
		if along(wing, relative) < 0 {
			wing = wing.mul(-1)
		}
		if lane := goal.add(wing.mul(.94)); f.mesh.clear(at, lane) {
			return at.toward(lane, step)
		}
	}
	return f.mesh.approach(at, goal, step)
}
