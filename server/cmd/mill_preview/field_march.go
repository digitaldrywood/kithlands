package main

import "math"

// A different leader starts from a different point. Reuse the destination
// instead of following a stale first segment through the nearest wall.
func (f *fieldSession) resumeMarch() {
	if f.pending != "" {
		f.gathering = ""
		f.gatherCast = fieldCast{}
		f.path = f.mesh.route(f.anchor(), f.place(f.pending).point)
	} else if len(f.path) > 0 {
		f.path = f.mesh.route(f.anchor(), f.path[len(f.path)-1])
	}
}

func (f *fieldSession) canIntercept(e *foeState) bool {
	return e != nil && e.Chasing && !e.Returning && e.HP > 0 && e.dist(f.anchor()) < 5.1 && f.mesh.clear(f.anchor(), e.point)
}

// Mobile companions respect player orders first (the caller has already
// handled guard posts). Approach only enemies already engaged by this party.
func (f *fieldSession) mobileStep(i, rank int, wing point, step float64) point {
	at := f.Members[i]
	if f.roleOrder(f.Company[i].Role) == tank || f.meleeDPS(i) {
		focus := f.foe(f.Target)
		// Selecting an idle foe must not stop a companion defending the
		// group. Match fight's fallback without changing the HUD selection.
		if focus == nil || !focus.Chasing {
			focus = nil
			for n := range f.Foes {
				active := &f.Foes[n]
				if f.canIntercept(active) && (focus == nil || active.dist(f.anchor()) < focus.dist(f.anchor())) {
					focus = active
				}
			}
		}
		e := f.priorityInReach(i, focus, true)
		if f.canIntercept(e) && f.mesh.clear(at, e.point) {
			goal := e.toward(f.anchor(), 1.25)
			offset := goal.add(wing.mul(.58))
			if offset.dist(f.anchor()) <= 4 && f.mesh.clear(at, offset) && f.mesh.clear(offset, e.point) {
				goal = offset
			}
			return f.evade(at, f.mesh.approach(at, goal, step), goal, step)
		}
	}
	goal := f.formationGoal(rank, wing)
	if f.attackReach(i) > 3 {
		goal = f.firingLane(i, goal, wing)
	}
	next := f.followStep(at, goal, wing, step)
	return f.evade(at, next, goal, step)
}

func liveBlast(e *foeState) bool {
	return e.Chasing && e.HP > 0 && e.Remaining > 0 && e.Radius > 0 && e.Stun <= 0
}
func (f *fieldSession) blastAt(p point) *foeState {
	var soonest *foeState
	for k := range f.Foes {
		e := &f.Foes[k]
		if !liveBlast(e) || soonest != nil && soonest.Remaining <= e.Remaining {
			continue
		}
		center := point{e.AOEX, e.AOEZ}
		if center.dist(p) <= e.Radius && f.mesh.clear(center, p) {
			soonest = e
		}
	}
	return soonest
}

// Sample landing points on the earliest blast rim. Stay on the mesh and
// within the normal walking budget. Pass around a warning only for a safe goal.
func (f *fieldSession) evade(at, next, goal point, step float64) point {
	e := f.blastAt(at)
	if e == nil {
		if block := f.blastAt(next); block != nil {
			return f.skirtBlast(at, goal, block, step)
		}
		return next
	}
	best := f.escapeRim(at, next, e)
	// One circle may lie entirely inside another. Try the outer rim
	// only if the first one offers no exit.
	if best == at {
		for j := range f.Foes {
			other := &f.Foes[j]
			if other == e || !liveBlast(other) || at.dist(point{other.AOEX, other.AOEZ}) > other.Radius {
				continue
			}
			if best = f.escapeRim(at, next, other); best != at {
				break
			}
		}
	}
	return at.toward(best, step)
}

func (f *fieldSession) escapeRim(at, next point, e *foeState) point {
	center := point{e.AOEX, e.AOEZ}
	best, cost := at, math.Inf(1)
	for k := range 24 {
		s, c := math.Sincos(float64(k) * math.Pi / 12)
		end := center.add(point{c, s}.mul(e.Radius + .22))
		score := at.dist(end) + .12*next.dist(end) + .06*f.anchor().dist(end)
		if score >= cost || end.dist(f.anchor()) > 6.8 || !f.mesh.clear(at, end) || f.blastAt(end) != nil {
			continue
		}
		best, cost = end, score
	}
	return best
}

// Move tangentially rather than cutting across the warning. The nearer
// side remains preferred on later ticks, including after a handoff.
// Leave navigation around walls to the normal route planner.
func (f *fieldSession) skirtBlast(at, goal point, block *foeState, step float64) point {
	if f.blastAt(goal) != nil || !f.mesh.clear(at, goal) {
		return at
	}
	center := point{block.AOEX, block.AOEZ}
	out := at.sub(center)
	r := at.dist(center)
	if step <= 0 || r <= block.Radius || along(out, goal.sub(at)) >= 0 {
		return at
	}
	side := point{-out.Z, out.X}.mul(1 / r)
	if along(side, goal.sub(at)) < 0 {
		side = side.mul(-1)
	}
	// Check the middle of the arc before committing. A short legal
	// step can otherwise lead into a wall or another warning, causing
	// the companion to reverse direction on every following tick.
	for _, direction := range [...]point{side, side.mul(-1)} {
		flank := center.add(direction.mul(block.Radius + .15))
		if !f.mesh.clear(at, flank) || f.blastAt(flank) != nil {
			continue
		}
		candidate := at.add(direction.mul(step))
		if candidate.dist(f.anchor()) <= 6.8 && f.mesh.clear(at, candidate) && f.blastAt(candidate) == nil {
			return candidate
		}
	}
	return at
}
