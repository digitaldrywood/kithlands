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
	return e != nil && e.Chasing && !e.Returning && e.HP > 0 &&
		e.dist(f.anchor()) <= max(8, f.attackReach(f.Leader)) && f.mesh.clear(f.anchor(), e.point)
}

// A move order brings the company along, even when retreating from a fight.
// Inspecting an idle enemy does not cause the party to abandon an attacker.
func (f *fieldSession) formationTarget() *foeState {
	if f.Progress.Size < 2 || f.direction != (point{}) || len(f.path) > 0 && f.engaging == "" {
		return nil
	}
	if focus := f.foe(f.Target); f.canIntercept(focus) {
		return focus
	}
	var closest *foeState
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.canIntercept(e) && (closest == nil || e.dist(f.anchor()) < closest.dist(f.anchor())) {
			closest = e
		}
	}
	return closest
}

// Positioning is independent of the profile's permission to dodge. A held
// companion or a directly controlled hero never passes through this method.
func (f *fieldSession) mobileStep(i, rank int, wing point, step float64, focus *foeState, dodge bool) point {
	at := f.Members[i]
	var goal, next point
	if focus != nil {
		e := f.priorityInReach(i, focus, true)
		// Keep a non-evading profile committed to its attack during a tell.
		if !dodge && liveBlast(e) && at.dist(e.point) < f.attackReach(i) && f.mesh.clear(at, e.point) {
			return at
		}
		goal = f.combatPosition(i, e, wing)
		next = f.mesh.approach(at, goal, step)
	} else {
		goal = f.formationGoal(rank, wing)
		next = f.followStep(at, goal, wing, step)
	}
	if dodge {
		return f.evade(at, next, goal, step)
	}
	return next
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
