package main

import (
	"math"
	"slices"
	"sort"
)

type patrolZone struct {
	point
	radius float64
}

func (f *fieldSession) nearbyPatrol(zones []patrolZone, i int, center point, distance float64) []patrolZone {
	e := &f.Foes[i]
	if e.ID == f.engaging || e.dist(center) > distance+max(e.Aggro, patrolAssistRange, f.world.Patrols[i].AssistRange, f.reprise.GuardReach)+.15 {
		return zones
	}
	radius := f.detectionRange(e.ID, f.world.Patrols[i], e.Aggro)
	if radius > 0 && e.dist(center) <= distance+radius+.15 && !f.wardedPatrol(e) {
		return append(zones, patrolZone{e.point, radius + .15})
	}
	return zones
}

func (f *fieldSession) patrolRisk(at, end point, zones []patrolZone) int {
	risk := 0
	for _, zone := range zones {
		if f.patrolExposed(at, end, zone) {
			risk++
		}
	}
	return risk
}

func (f *fieldSession) patrolExposed(at, end point, zone patrolZone) bool {
	if zone.dist(end) <= zone.radius && f.mesh.clear(zone.point, end) {
		return true
	}
	nearest := closestOnSegment(at, end, zone.point)
	if zone.dist(nearest) > zone.radius {
		return false
	}
	if f.mesh.clear(zone.point, nearest) {
		return nearest != at
	}
	return f.mesh.visibleInterval(zone, at, end)
}

func (m navMesh) visibleInterval(zone patrolZone, at, end point) bool {
	length := at.dist(end)
	if length == 0 {
		return false
	}
	axis := end.sub(at).mul(1 / length)
	normal := point{-axis.Z, axis.X}
	center := along(axis, zone.sub(at))
	offset := along(normal, zone.sub(at))
	extent := math.Sqrt(max(0, zone.radius*zone.radius-offset*offset))
	lo, hi := max(0, center-extent), min(length, center+extent)
	if lo >= hi || offset == 0 {
		return false
	}
	start, finish := at.add(axis.mul(lo)), at.add(axis.mul(hi))
	xmin, xmax := min(zone.X, start.X, finish.X), max(zone.X, start.X, finish.X)
	zmin, zmax := min(zone.Z, start.Z, finish.Z), max(zone.Z, start.Z, finish.Z)
	cuts := []float64{lo, hi}
	first := sort.Search(len(m), func(i int) bool { return m[i].hi.X >= xmin })
	for _, cell := range m[first:] {
		if cell.lo.X > xmax {
			break
		}
		if cell.hi.Z < zmin || cell.lo.Z > zmax {
			continue
		}
		for _, corner := range [...]point{cell.lo, cell.hi, {cell.lo.X, cell.hi.Z}, {cell.hi.X, cell.lo.Z}} {
			ray := corner.sub(zone.point)
			fraction := -along(normal, ray) / offset
			if fraction <= 0 || fraction > 1 {
				continue
			}
			distance := center + along(axis, ray)/fraction
			if distance > lo && distance < hi {
				cuts = append(cuts, distance)
			}
		}
	}
	slices.Sort(cuts)
	for i, right := range cuts[1:] {
		left := cuts[i]
		if right-left > 1e-8 && m.clear(zone.point, at.add(axis.mul((left+right)/2))) {
			return true
		}
	}
	return false
}

func (f *fieldSession) safePatrolStep(at, end point, zones []patrolZone) bool {
	for _, zone := range zones {
		if !f.patrolExposed(at, end, zone) {
			continue
		}
		if zone.dist(at) > zone.radius || along(end.sub(at), at.sub(zone.point)) < 0 || end == at || !f.mesh.clear(at, zone.point) {
			return false
		}
	}
	return true
}

type combatLine struct {
	members [3]point
	shape   string
	target  string
	enemy   point
}

// Measure combat slots from the enemy, independent of the leader's last
// movement direction. Near a wall try the flanks before shortening the lane.
func (f *fieldSession) combatPosition(i int, e *foeState, wing point) point {
	return f.firingPosition(i, &e.fieldEnemy, wing, nil, false)
}

func (f *fieldSession) firingPosition(i int, e *fieldEnemy, wing point, threats []point, dodge bool) point {
	lead := f.anchor()
	back := f.Facing.mul(-1)
	if d := e.dist(lead); d > .1 {
		back = lead.sub(e.point).mul(1 / d)
	} else if back == (point{}) {
		back = point{X: -1}
	}
	side := point{-back.Z, back.X}
	if dot := along(side, wing); dot < -.001 || dot <= .001 && along(back, wing) < 0 {
		side = side.mul(-1)
	}
	reach := f.attackReach(i)
	at := f.Members[i]
	keep := e.ID != "" && f.handoffLine != nil && f.handoffLine.target == e.ID && f.handoffLine.members[i] == at
	if reach <= 3 {
		front := f.frontliner()
		const meleeGap = 1.1
		crowded := func(p point) bool {
			return p.dist(lead) < meleeGap || front >= 0 && i != front && p.dist(f.Members[front]) < meleeGap
		}
		if keep && !crowded(at) && e.dist(at) >= .8 && e.dist(at) < reach-.1 && f.mesh.clear(at, e.point) {
			return at
		}
		// A second melee fighter attacks from the flank, leaving the
		// shortest position to the tank or the designated substitute.
		type lane struct{ depth, lateral float64 }
		depth := reach * .55
		lanes := [...]lane{{depth, .55}, {depth, -.55}, {depth, 0}, {.8, 1.2}, {.8, -1.2}}
		if i != front {
			depth = reach * .7
			offset := reach * .63
			lanes = [...]lane{{depth, 1.05}, {depth, -1.05}, {depth, offset}, {depth, -offset}, {depth, 0}}
		}
		var idle []patrolZone
		approach := max(reach, e.dist(at))
		for j := range f.Foes {
			other := &f.Foes[j]
			if other.HP > 0 && !other.Chasing && !other.Returning && other.ID != e.ID {
				idle = f.nearbyPatrol(idle, j, e.point, approach)
			}
		}
		best := e.toward(lead, depth)
		lowest := 2 * (len(idle) + 1)
		for _, slot := range lanes {
			p := e.add(back.mul(slot.depth)).add(side.mul(slot.lateral))
			if !f.mesh.clear(e.point, p) || !f.mesh.clear(lead, p) || p.dist(lead) <= .7 {
				continue
			}
			risk := 2 * f.patrolRisk(at, p, idle)
			if crowded(p) {
				risk++
			}
			if risk == 0 {
				return p
			}
			if risk < lowest {
				best, lowest = p, risk
			}
		}
		return best
	}

	width, gap := 1.35, 1.35
	switch f.Formation {
	case "column":
		// Keep the file when it already provides a clear back line.
		width, gap = 0, .8
	case "spread":
		width, gap = 2.55, f.rules.Resonance.Radius+.1
	}
	depth := reach * .73
	healing := f.roleOrder(f.Company[i].Role) == healer
	if healing {
		depth = reach * .87
	}
	front := f.frontliner()
	const spacing = foeMeleeReach + .55
	var warnings []patrolZone
	var idle []patrolZone
	for j := range f.Foes {
		other := &f.Foes[j]
		if dodge && liveBlast(other) {
			center := point{other.AOEX, other.AOEZ}
			if center.dist(lead) <= formationTether+other.Radius+.22 {
				warnings = append(warnings, patrolZone{center, other.Radius + .22})
			}
		}
		if other.HP <= 0 || other.Returning || other.ID == e.ID {
			continue
		}
		if !other.Chasing {
			idle = f.nearbyPatrol(idle, j, lead, formationTether)
			continue
		}
		if other.dist(lead) <= formationTether+spacing && f.basicSpec(other.fieldEnemy).Reach == 0 {
			threats = append(threats, other.point)
		}
	}
	pressed := len(warnings) > 0 && e.dist(at) < 4.5
	if len(warnings) > 0 && !pressed && e.dist(at) < reach && f.mesh.clear(at, e.point) {
		warnings = nil
	}
	patient := -1
	if healing && f.Progress.Size == 3 {
		other := 3 - i - f.Leader
		if other != front && f.Progress.HP[other] > 0 {
			patient = other
		}
	}
	var fallback, covered, exposed, blocked point
	haveBlocked := false
	haveFallback, haveCovered, haveExposed := false, false, false
	clear := func(p point) bool {
		if d := p.dist(lead); d < gap || d > formationTether || p.dist(e.point) >= reach-.1 {
			return false
		}
		if f.Progress.Size == 3 {
			other := 3 - i - f.Leader
			if f.Progress.HP[other] > 0 && p.dist(f.Members[other]) < gap {
				return false
			}
		}
		if !f.mesh.clear(lead, p) || !f.mesh.clear(p, e.point) ||
			(healing && front >= 0 && !f.mesh.clear(p, f.Members[front])) {
			return false
		}
		for _, threat := range threats {
			if p.dist(threat) < spacing && f.mesh.clear(threat, p) {
				if !haveFallback {
					fallback, haveFallback = p, true
				}
				return false
			}
		}
		if f.patrolRisk(at, p, idle) > 0 {
			if !haveExposed {
				exposed, haveExposed = p, true
			}
			return false
		}
		for _, warning := range warnings {
			crossing := pressed && guideClearance(at, p, warning.point) < min(warning.radius, at.dist(warning.point))
			if (crossing || p.dist(warning.point) <= warning.radius) && f.mesh.clear(warning.point, p) {
				if !haveBlocked {
					blocked, haveBlocked = p, true
				}
				return false
			}
		}
		if patient >= 0 && !f.mesh.clear(p, f.Members[patient]) {
			if !haveCovered {
				if !f.needsHealingLane(i, patient) {
					return true
				}
				covered, haveCovered = p, true
			}
			return false
		}
		return true
	}
	if keep && e.dist(at) >= 4.5 && clear(at) {
		return at
	}
	row := func(d float64) (point, bool) {
		center := e.add(back.mul(d))
		for _, lateral := range [...]float64{width, width + .9, .8, -width, -.8, 0} {
			p := center.add(side.mul(lateral))
			if clear(p) {
				return p, true
			}
		}
		return point{}, false
	}
	for _, d := range [...]float64{depth, depth - .8} {
		if p, ok := row(d); ok {
			return p
		}
	}
	// If a wall cuts off both rows, fan out on the leader's side of
	// the foe before settling for a shorter shot. Each pair is a unit
	// direction (back, side), so both wings keep the same attack radius.
	for {
		for _, radius := range [...]float64{depth, 4.5} {
			for _, arc := range [...]point{{.8, .6}, {.6, .8}, {.28, .96}, {0, 1}} {
				center := e.add(back.mul(radius * arc.X))
				offset := side.mul(radius * arc.Z)
				for _, p := range [...]point{center.add(offset), center.sub(offset)} {
					if clear(p) {
						return p
					}
				}
			}
		}
		if haveCovered && e.ID == "" {
			return covered
		}
		if gap <= 1.35 {
			break
		}
		gap = 1.35
	}
	if e.ID == "" {
		patient = -1
	}
	if e.ID != "" && !haveCovered && along(at.sub(e.point), back) <= 0 {
		if e.dist(at) >= 4.5 && clear(at) {
			return at
		}
		if keep && at.dist(lead) > formationTether && e.dist(at) > 4.5 {
			p := lead.toward(at, formationTether-.1)
			if f.mesh.clear(at, p) && f.safePassage(at, p) && clear(p) {
				return p
			}
		}
		savedGap := gap
		gap = .8
		for _, axis := range [...]point{back.mul(-1), {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if along(axis, back) > -.5 {
				continue
			}
			for _, d := range [...]float64{depth, depth - .8, 4.5} {
				center := e.add(axis.mul(d))
				for _, offset := range [...]float64{0, .9, -.9} {
					p := center.add(point{-axis.Z, axis.X}.mul(offset))
					if p.dist(lead) > formationTether || !f.mesh.clear(at, p) || f.patrolRisk(at, p, idle) != 0 {
						continue
					}
					if guideClearance(at, p, e.point) < min(meleeBuffer, at.dist(e.point)) || f.crossesMelee(at, p, threats) != 0 {
						continue
					}
					if f.Progress.Size == 3 {
						other := 3 - i - f.Leader
						ally := f.Members[other]
						if f.Progress.HP[other] > 0 && guideClearance(at, p, ally) < min(gap, at.dist(ally)) {
							continue
						}
					}
					if f.safePassage(at, p) && clear(p) {
						return p
					}
				}
			}
		}
		gap = savedGap
	}
	for _, d := range [...]float64{depth - 1.8, 3.5, 2.65} {
		if p, ok := row(d); ok {
			return p
		}
	}
	// In a short tunnel, fold the wings into a single file. Sample
	// between the usual rows before conceding the tank's own position.
	gap = .8
	for d := depth; d >= spacing; d -= .2 {
		p := e.add(back.mul(d))
		if clear(p) {
			return p
		}
	}
	if healing && e.ID != "" && f.Progress.Size == 3 {
		other := 3 - i - f.Leader
		if f.needsHealingLane(i, other) {
			if p, ok := f.healingCorner(at, f.Members[other], e, threats, idle, spacing); ok {
				return p
			}
		}
	}
	if haveCovered {
		return covered
	}
	if haveBlocked {
		return blocked
	}
	if haveExposed {
		return exposed
	}
	// Surrounded: preserve sight and formation over an impossible escape.
	if haveFallback {
		return fallback
	}
	// The leader has a clear shot. Their lane remains usable in a narrow
	// passage even when neither flank is walkable.
	return e.toward(lead, depth)
}

func (f *fieldSession) safePassage(at, end point) bool {
	for i := range f.Foes {
		e := &f.Foes[i]
		if !liveBlast(e) {
			continue
		}
		center := point{e.AOEX, e.AOEZ}
		if end.dist(center) <= e.Radius || guideClearance(at, end, center) < min(e.Radius, at.dist(center)) {
			return false
		}
	}
	return true
}

func (f *fieldSession) healingCorner(at, patient point, enemy *fieldEnemy, threats []point, idle []patrolZone, spacing float64) (point, bool) {
	lead := f.anchor()
	span := patient.sub(lead)
	d := patient.dist(lead)
	if d < .1 {
		return point{}, false
	}
	side := point{-span.Z / d, span.X / d}
	for _, fraction := range [...]float64{.5, .625, .375, .75, .25} {
		center := lead.add(span.mul(fraction))
		for _, offset := range [...]float64{0, .7, -.7, 1.4, -1.4} {
			p := center.add(side.mul(offset))
			if p.dist(lead) > formationTether || p.dist(lead) < 1.35 || p.dist(patient) < 1.35 || enemy.dist(p) < spacing {
				continue
			}
			if !f.mesh.clear(lead, p) || !f.mesh.clear(patient, p) || f.blastAt(p) != nil || f.patrolRisk(at, p, idle) > 0 {
				continue
			}
			safe := true
			for _, threat := range threats {
				if p.dist(threat) < spacing && f.mesh.clear(threat, p) {
					safe = false
					break
				}
			}
			if safe {
				return p, true
			}
		}
	}
	return point{}, false
}

func (f *fieldSession) needsHealingLane(source, patient int) bool {
	hp := f.Progress.HP[patient]
	if hp <= 0 {
		return false
	}
	capacity := f.member(f.Progress, patient).MaxHP
	if hp >= capacity {
		return false
	}
	profile, active := f.activeProfile(source)
	return !active || hp*100 <= profile.Heal*capacity
}

func (f *fieldSession) dodgeLaneCost(member int, end point, focus *foeState, reach float64) float64 {
	cost := 0.0
	distance := focus.dist(end)
	if distance >= reach-.45 || !f.mesh.clear(end, focus.point) {
		cost += 4
	}
	if f.roleOrder(f.Company[member].Role) == healer {
		front := f.frontliner()
		for i := range f.Progress.Size {
			if i != member && !f.mesh.clear(end, f.Members[i]) && (i == front || f.needsHealingLane(member, i)) {
				cost += 6
			}
		}
	}
	for i := range f.Progress.Size {
		if i != member && f.Progress.HP[i] > 0 && end.dist(f.Members[i]) < 1.35 {
			cost += 2
		}
	}
	return cost + 2*max(0, 4.85-distance)
}

const meleeBuffer = foeMeleeReach + .3

// A clear shot at the destination doesn't make the walk there safe.
// Leave room for one normal movement tick and let an ally already
// caught in melee move out. Deliberate orders bypass this check.
func (f *fieldSession) skirtMelee(at, next, goal point) point {
	// Only consider a threat if this step would bring us closer.
	block := f.meleeAt(at, next, nil)
	if block == nil {
		return next
	}
	step := at.dist(next)
	if block.dist(at) <= foeMeleeReach && block.dist(goal) >= meleeBuffer {
		if escape := f.safeOutwardStep(at, block.point, meleeBuffer, step); escape != at {
			return escape
		}
	}
	idle := f.detourPatrols(block.point, max(meleeBuffer+.15, at.dist(block.point)+step))
	return f.skirtCircle(at, goal, block.point, meleeBuffer, step, func(p point) bool {
		return f.meleeAt(at, p, block) == nil && f.safePatrolStep(at, p, idle)
	})
}

func (f *fieldSession) meleeAt(at, p point, exclude *foeState) *foeState {
	for j := range f.Foes {
		e := &f.Foes[j]
		if e != exclude && e.Chasing && !e.Returning && e.HP > 0 && e.dist(p) < meleeBuffer && e.dist(p) < e.dist(at) &&
			f.basicSpec(e.fieldEnemy).Reach == 0 && f.mesh.clear(e.point, p) {
			return e
		}
	}
	return nil
}
