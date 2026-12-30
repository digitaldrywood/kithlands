package main

import (
	"cmp"
	"math"
	"strings"
)

const formationTether = 6.8
const interceptionRange = 8

// A different leader starts from a different point. Reuse the destination
// instead of following a stale first segment through the nearest wall.
func (f *fieldSession) resumeMarch() {
	if f.pending != "" {
		f.gathering = ""
		f.gatherCast = fieldCast{}
		f.path = f.siteRoute(f.place(f.pending))
	} else if len(f.path) > 0 {
		f.path = f.travelMesh().route(f.anchor(), f.path[len(f.path)-1])
	}
}

const hostRadius = 1.2
const conversationDistance = 1.65

func (site fieldSite) routeEndsHere(path []point) bool {
	if len(path) == 0 {
		return false
	}
	distance := site.dist(path[len(path)-1])
	return distance < .1 || site.storyHost() && math.Abs(distance-conversationDistance) < .001
}

func (site fieldSite) storyHost() bool {
	if site.Kind == "wage" || site.Kind == "assay" || site.Kind == "work_order" && site.ID != "order_post_deck" {
		return true
	}
	if site.Kind == "plumb" {
		switch site.ID {
		case "plumb_table", "plumb_joint", "plumb_sill", "plumb_foot":
			return false
		}
		return true
	}
	if site.Kind == "reedway" && (site.ID == "reedway_board" || site.ID == "reedway_hoop" || site.ID == "reedway_trap") || site.Kind == "testimony" {
		return true
	}
	if site.Kind == "conch" && site.ID != "conch_plume" && site.ID != "conch_eddy" && site.ID != "conch_grate" || site.Kind == "roost" || site.Kind == "apiary" || site.Kind == "nursery" && site.Prop == "tray" {
		return true
	}
	return site.Prop == "npc" && (site.Kind == "side" || site.Kind == "flue" || site.Kind == "swarm" || site.Kind == "quorum" || site.Kind == "lift" || site.Kind == "choir" || site.Kind == "story" || site.Kind == "detour" || site.Kind == "shift" || site.Kind == "toll")
}

func (f *fieldSession) hostAt(p point) fieldSite {
	for i := range f.storyHosts {
		host := &f.storyHosts[i]
		if host.dist(p) < hostRadius {
			return *host
		}
	}
	return fieldSite{}
}

func (f *fieldSession) walkPastHost(start, next point) point {
	host := f.hostAt(next)
	if host.ID == "" {
		return next
	}
	distance := next.dist(host.point)
	radius := min(hostRadius, start.dist(host.point))
	if distance >= radius {
		return next
	}
	if distance < .001 {
		return start
	}
	edge := host.add(next.sub(host.point).mul(radius / distance))
	if step := start.dist(next); edge.dist(start) > step {
		from := start.dist(host.point)
		normal := start.sub(host.point).mul(1 / from)
		side := point{-normal.Z, normal.X}
		radial := (from*from + radius*radius - step*step) / (2 * from)
		lateral := math.Sqrt(max(0, radius*radius-radial*radial))
		edge = host.add(normal.mul(radial)).add(side.mul(math.Copysign(lateral, along(side, next.sub(start)))))
	}
	if edge.dist(start) < .0001 || !f.travelMesh().clear(start, edge) {
		return start
	}
	return edge
}

func (f *fieldSession) groundRoute(destination point) []point {
	for i := range f.consoles {
		site := &f.consoles[i]
		if destination.dist(*site.Handle) <= .45 && f.mesh.clear(f.anchor(), site.point) {
			return f.travelMesh().route(f.anchor(), site.point)
		}
	}
	if host := f.hostAt(destination); host.ID != "" {
		return f.siteRoute(host)
	}
	if id := f.errandID(); id != "" {
		guide := f.place(fellowID(id, 0))
		if guide.ID != "" && destination.dist(guide.point) < .8 {
			if run, _ := f.activeFellow(); run == nil {
				return f.siteRoute(guide)
			}
		}
	}
	return f.travelMesh().route(f.anchor(), destination)
}

type guideTurn struct {
	Site string `json:"site"`
	point
}

type turnCache struct {
	from, goal point
	ride       string
	turn       *guideTurn
	site       string
}

func (f *fieldSession) nextTurn(v *fieldFrame) *guideTurn {
	if v.Guidance == "" || v.HideObjective || v.Combat || f.departed() || f.Progress.Size == 0 {
		return nil
	}
	at := f.anchor()
	if v.Guidance == "@mill" && v.MillGuide != nil {
		if id, ok := strings.CutPrefix(v.MillGuide.Action, "use:"); ok {
			return f.nextSiteTurn(at, f.place(id))
		}
	}
	if !f.inCoal(at) && !f.inShoals(at) {
		return nil
	}
	for i := range v.Quests {
		q := &v.Quests[i]
		if q.ID != v.Guidance {
			continue
		}
		if q.Done || q.SearchNearby || q.Beacon != nil || q.TrophySite != nil {
			return nil
		}
		id, ok := strings.CutPrefix(q.Action, "use:")
		if !ok {
			id = q.NextSite
		}
		if id == "" {
			return nil
		}
		site := f.place(id)
		if site.Kind != "toll" && site.Kind != "npc" && site.Kind != "rest" {
			return nil
		}
		if f.inCoal(at) != f.inCoal(site.point) || f.shoalIsland(at) != f.shoalIsland(site.point) {
			return nil
		}
		return f.nextSiteTurn(at, site)
	}
	return nil
}

func (f *fieldSession) nextSiteTurn(at point, site fieldSite) *guideTurn {
	id := site.ID
	if id == "" || f.near(site) {
		return nil
	}
	mesh := f.travelMesh()
	cache := &f.directions
	if cache.site == id && cache.goal == site.point && cache.ride == f.rider {
		if cache.turn != nil && at.dist(cache.turn.point) > .8 && closestOnSegment(cache.from, cache.turn.point, at).dist(at) < .6 && mesh.clear(at, cache.turn.point) {
			return cache.turn
		}
		if cache.turn == nil && cache.from == at {
			return nil
		}
	}
	*cache = turnCache{site: id, from: at, goal: site.point, ride: f.rider}
	if mesh.clear(at, site.point) {
		return nil
	}
	if f.shoalIsland(at) == 4 {
		center := point{f.place(lightReturn).X, f.place(shoalPrefix + "porthead").Z}
		for _, bend := range []point{{site.X, center.Z}, {center.X, site.Z}, {center.X, at.Z}, {at.X, center.Z}, center} {
			if at.dist(bend) <= .8 || !mesh.clear(at, bend) {
				continue
			}
			if mesh.clear(bend, site.point) || bend.dist(center) < at.dist(center) && mesh.clear(bend, center) {
				cache.turn = &guideTurn{Site: id, point: bend}
				return cache.turn
			}
		}
	}
	for _, bend := range [2]point{{at.X, site.Z}, {site.X, at.Z}} {
		if at.dist(bend)+site.dist(bend) <= 1.2*at.dist(site.point) && mesh.clear(at, bend) && mesh.clear(bend, site.point) {
			cache.turn = &guideTurn{Site: id, point: bend}
			return cache.turn
		}
	}
	route := mesh.route(at, site.point)
	if len(route) > 1 && route[len(route)-1].dist(site.point) <= interactionReach && mesh.clear(at, route[0]) {
		turn := route[0]
		if at.dist(turn) < 2 {
			for _, lead := range [...]float64{4, 2, 1, .5} {
				ahead := turn.toward(route[1], lead)
				if distance := at.dist(turn); distance > 0 && distance < .8 {
					past := ahead.add(turn.sub(at).mul(.8 / distance))
					if mesh.clear(at, past) && mesh.clear(past, route[1]) {
						turn = past
						break
					}
				}
				if at.dist(ahead) > at.dist(turn) && mesh.clear(at, ahead) {
					turn = ahead
					break
				}
			}
		}
		cache.turn = &guideTurn{Site: id, point: turn}
	}
	return cache.turn
}

func (f *fieldSession) siteRoute(site fieldSite) []point {
	if (site.questSite() || site.Kind == "merchant" || site.Kind == "chest" || f.investigationAt(site.ID) != nil) && f.near(site) && !f.blockedAtStable(site, f.anchor()) {
		return nil
	}
	start := f.anchor()
	path := f.travelMesh().route(start, site.point)
	guide := site.Kind == "aid" && site.ID == fellowID(f.errandID(), 0)
	if !guide && site.Kind != "npc" && site.Kind != "merchant" && !site.storyHost() {
		return path
	}
	last := len(path) - 1
	if last < 0 || path[last] != site.point {
		return path
	}
	if last > 0 {
		start = path[last-1]
	}
	path[last] = site.toward(start, conversationDistance)
	if f.blockedAtStable(site, path[last]) {
		return f.travelMesh().route(f.anchor(), f.stableArrival(site, path[last]))
	}
	return path
}

func (f *fieldSession) canIntercept(e *foeState) bool {
	return e != nil && e.Chasing && !e.Returning && e.HP > 0 &&
		e.dist(f.anchor()) <= max(interceptionRange, f.attackReach(f.Leader)) && f.mesh.clear(f.anchor(), e.point) && !f.drawingHound(e)
}

// A move order brings the company along, even when retreating from a fight.
// Inspecting an idle enemy does not cause the party to abandon an attacker.
func (f *fieldSession) formationTarget() *foeState {
	if f.Progress.Size < 2 {
		return nil
	}
	if focus := f.foe(f.Target); f.canIntercept(focus) || f.holdingFront(focus) {
		return f.marchingTarget(focus)
	}
	var closest *foeState
	for i := range f.Foes {
		e := &f.Foes[i]
		if (f.canIntercept(e) || f.holdingFront(e)) && (closest == nil || e.dist(f.anchor()) < closest.dist(f.anchor())) {
			closest = e
		}
	}
	return f.marchingTarget(closest)
}

func (f *fieldSession) marchingTarget(e *foeState) *foeState {
	if e == nil || f.engaging != "" || f.direction == (point{}) && len(f.path) == 0 {
		return e
	}
	reach := f.attackReach(f.Leader)
	distance := e.dist(f.anchor())
	limit := max(reach, 4.5)
	if reach > 3 && reach < interceptionRange && f.frontInContact(e) {
		limit = interceptionRange
	}
	if distance > limit {
		return nil
	}
	motion := f.direction
	if len(f.path) > 0 {
		end := f.path[len(f.path)-1]
		if e.dist(end) > limit {
			return nil
		}
		if e.dist(end) > reach {
			motion = end.sub(f.anchor())
		}
	}
	retreatCosine := .5
	if reach <= 3 {
		if distance <= reach {
			return e
		}
		retreatCosine = .8
	}
	if along(motion, e.sub(f.anchor())) < -retreatCosine*distance*motion.dist(point{}) {
		return nil
	}
	return e
}

// Positioning is independent of the profile's permission to dodge. A held
// companion or a directly controlled hero never passes through this method.
func (f *fieldSession) mobileStep(i, rank int, wing point, step float64, focus *foeState, dodge bool) point {
	at := f.Members[i]
	var goal, next point
	if focus != nil {
		focus = f.priorityInReach(i, focus, true)
		// Keep a non-evading profile committed to its attack during a tell.
		reach := f.attackReach(i)
		if !dodge && liveBlast(focus) && at.dist(focus.point) < reach && f.mesh.clear(at, focus.point) {
			return at
		}
		if dodge && reach > 3 {
			goal = f.firingPosition(i, &focus.fieldEnemy, wing, nil, true)
		} else {
			goal = f.combatPosition(i, focus, wing)
		}
		next = f.mesh.approach(at, goal, step)
	} else {
		goal = f.formationGoal(rank, wing)
		next = f.followStep(at, goal, wing, step)
		if center, busy := f.residentNear(next); busy && next.dist(center) < at.dist(center) && !f.inBattle() {
			next = f.passResident(at, next, goal, center, step)
		}
	}
	if next != at && f.attackReach(i) > 3 {
		detour := f.skirtMelee(at, next, goal)
		if focus != nil || detour != at || at.dist(f.anchor()) <= formationTether {
			next = detour
		}
		if !dodge && (focus != nil || f.Target != "") && at.dist(f.anchor()) <= pursuitRange {
			if danger := f.blastAt(next); danger != nil && danger.dist(at) < f.attackReach(i) && f.mesh.clear(at, danger.point) && f.blastAt(at) == nil {
				return at
			}
		}
	}
	if dodge {
		return f.evade(i, at, next, goal, step, focus)
	}
	return next
}

func (f *fieldSession) passResident(at, next, goal, center point, step float64) point {
	if distance := next.dist(center); distance > .001 {
		edge := center.add(next.sub(center).mul(residentRoom / distance))
		if edge.dist(goal) < at.dist(goal)-.05*step && edge.dist(f.anchor()) >= .7 && f.mesh.clear(at, edge) {
			return at.toward(edge, step)
		}
	}
	side := f.skirtCircle(at, goal, center, residentRoom, step, func(p point) bool {
		return p.dist(at) > step+.001 || p.dist(f.anchor()) >= .7
	})
	leaderMoving := f.direction != (point{}) || len(f.path) > 0
	if side != at || leaderMoving && next.dist(goal) >= at.dist(goal) {
		return side
	}
	return next
}

func (f *fieldSession) holdingFront(e *foeState) bool {
	if e == nil || !e.Chasing || e.Returning || e.HP <= 0 || f.direction != (point{}) || len(f.path) != 0 || f.engaging != "" {
		return false
	}
	return f.frontInContact(e) && !f.drawingHound(e)
}

func (f *fieldSession) frontInContact(e *foeState) bool {
	i := f.frontliner()
	if i < 0 || i == f.Leader {
		return false
	}
	at := f.Members[i]
	reach := f.attackReach(i)
	if e.Threat[i] > 0 && e.dist(f.anchor()) <= pursuitRange && at.dist(f.anchor()) <= formationTether {
		reach += foeMeleeReach
	}
	return at.dist(f.anchor()) <= 12 && e.dist(at) <= reach && f.mesh.clear(at, e.point)
}

func liveBlast(e *foeState) bool {
	return e.Chasing && e.HP > 0 && e.Remaining > 0 && e.Radius > 0 && e.Stun <= 0
}
func (f *fieldSession) blastAt(p point) *foeState {
	return f.nearBlast(p, 0)
}

func (f *fieldSession) nearBlast(p point, margin float64) *foeState {
	var soonest *foeState
	for k := range f.Foes {
		e := &f.Foes[k]
		if !liveBlast(e) || soonest != nil && soonest.Remaining <= e.Remaining {
			continue
		}
		center := point{e.AOEX, e.AOEZ}
		if center.dist(p) <= e.Radius+margin && f.mesh.clear(center, p) {
			soonest = e
		}
	}
	return soonest
}

// Sample landing points on the earliest blast rim. Stay on the mesh and
// within the normal walking budget. Pass around a warning only for a safe goal.
func (f *fieldSession) evade(member int, at, next, goal point, step float64, focus *foeState) point {
	reach := f.attackReach(member)
	e := f.blastAt(at)
	if e == nil {
		const clearance = .55
		if block := f.nearBlast(next, clearance); block != nil {
			center := point{block.AOEX, block.AOEZ}
			if block == focus && f.isNewtPulse(block) && next.dist(center) <= at.dist(center) {
				return f.safeOutwardStep(at, center, block.Radius+clearance, step)
			}
			if reach > 3 && goal.dist(center) <= block.Radius && f.mesh.clear(center, goal) {
				return f.safeOutwardStep(at, center, block.Radius+clearance, step)
			}
			if danger := f.blastAt(next); danger != nil {
				if focus != nil && reach > 3 && focus.dist(at) >= reach {
					if flank := f.skirtBlast(at, f.anchor(), danger, step, true); flank != at {
						return flank
					}
				}
				return f.skirtBlast(at, goal, danger, step, reach > 3)
			}
		}
		if radius := f.pendingPulse(focus); radius > 0 && focus.dist(next) <= radius+clearance && f.mesh.clear(focus.point, next) {
			if focus.dist(next) > focus.dist(at) {
				return next
			}
			return f.safeOutwardStep(at, focus.point, radius+clearance, step)
		}
		return next
	}
	pulse := f.pendingPulse(e)
	speed := f.moveSpeed(member)
	backline := reach > 3
	var threats []point
	var idle []patrolZone
	limit := max(formationTether, at.dist(f.anchor()))
	warnings := make([]*foeState, 1, 4)
	warnings[0] = e
	for i := range f.Foes {
		other := &f.Foes[i]
		if !other.Chasing && !other.Returning && other.HP > 0 {
			idle = f.nearbyPatrol(idle, i, f.anchor(), limit)
		}
		if backline && other.Chasing && !other.Returning && other.HP > 0 && f.basicSpec(other.fieldEnemy).Reach == 0 {
			threats = append(threats, other.point)
		}
		if other != e && liveBlast(other) {
			warnings = append(warnings, other)
		}
	}
	best, cost, hits, outside, exposed, pulls := at, math.Inf(1), math.MaxInt, 0, 0, 0
	for _, warning := range warnings {
		center := point{warning.AOEX, warning.AOEZ}
		if at.dist(center) > warning.Radius || !f.mesh.clear(center, at) {
			continue
		}
		for k := range 24 {
			s, c := math.Sincos(float64(k) * math.Pi / 12)
			end := center.add(point{c, s}.mul(warning.Radius + .22))
			lead := end.dist(f.anchor())
			score := at.dist(end) + .12*next.dist(end) + .06*lead
			if pulse > 0 && e.dist(end) <= pulse+.22 && f.mesh.clear(e.point, end) {
				score += pulse + .22 - e.dist(end)
			}
			if hits == 0 && outside == 0 && (lead > limit || exposed == 0 && pulls == 0 && score >= cost) {
				continue
			}
			if backline && focus != nil {
				score += f.dodgeLaneCost(member, end, focus, reach)
			}
			risk := f.escapeRisk(at, end, speed, warnings)
			beyond := 0
			if lead > limit {
				beyond = 1
			}
			danger := f.crossesMelee(at, end, threats)
			packs := f.patrolRisk(at, end, idle)
			if risk < 0 || cmp.Or(cmp.Compare(risk, hits), cmp.Compare(beyond, outside), cmp.Compare(danger, exposed), cmp.Compare(packs, pulls), cmp.Compare(score, cost)) >= 0 || !f.mesh.clear(at, end) {
				continue
			}
			best, cost, hits, outside, exposed, pulls = end, score, risk, beyond, danger, packs
		}
		if hits == 0 && outside == 0 && exposed == 0 && pulls == 0 {
			break
		}
	}
	if hits > 0 && len(warnings) > 1 {
		if turn, ok := f.stagedEscape(at, speed, limit, warnings, threats, idle); ok {
			best = turn
		}
	}
	return at.toward(best, step)
}

func (f *fieldSession) stagedEscape(at point, speed, limit float64, warnings []*foeState, threats []point, idle []patrolZone) (point, bool) {
	first := warnings[0]
	center := point{first.AOEX, first.AOEZ}
	safe := func(from, to point) bool {
		return to.dist(f.anchor()) <= limit && f.mesh.clear(from, to) && f.patrolRisk(from, to, idle) == 0
	}
	var best point
	cost := math.Inf(1)
	for _, late := range warnings[1:] {
		budget := speed * (late.Remaining - first.Remaining)
		later := point{late.AOEX, late.AOEZ}
		if budget <= 0 || later.dist(at) > late.Radius || !f.mesh.clear(later, at) {
			continue
		}
		for k := range 24 {
			s, c := math.Sincos(float64(k) * math.Pi / 12)
			turn := at.toward(center.add(point{c, s}.mul(first.Radius+.22)), speed*first.Remaining)
			if turn.dist(center) <= first.Radius || !safe(at, turn) {
				continue
			}
			for j := range 24 {
				s, c := math.Sincos(float64(j) * math.Pi / 12)
				end := later.add(point{c, s}.mul(late.Radius + .22))
				distance := turn.dist(end)
				if distance > budget {
					continue
				}
				exposure := f.crossesMelee(at, turn, threats) + f.crossesMelee(turn, end, threats)
				score := at.dist(turn) + distance + float64(exposure)*formationTether
				if score >= cost || !safe(turn, end) {
					continue
				}
				clear := true
				for _, warning := range warnings {
					p := at.toward(turn, speed*warning.Remaining)
					if warning.Remaining > first.Remaining {
						p = turn.toward(end, speed*(warning.Remaining-first.Remaining))
					}
					origin := point{warning.AOEX, warning.AOEZ}
					if p.dist(origin) <= warning.Radius && f.mesh.clear(origin, p) {
						clear = false
						break
					}
				}
				if clear {
					best, cost = turn, score
				}
			}
		}
	}
	return best, !math.IsInf(cost, 1)
}

func (f *fieldSession) safeOutwardStep(at, center point, radius, step float64) point {
	distance := at.dist(center)
	if distance >= radius || distance == 0 {
		return at
	}
	p := at.add(at.sub(center).mul(min(step, radius-distance) / distance))
	if p.dist(f.anchor()) > formationTether || !f.mesh.clear(at, p) || f.blastAt(p) != nil || f.meleeAt(at, p, nil) != nil {
		return at
	}
	for i := range f.Foes {
		other := &f.Foes[i]
		if !other.Chasing && !other.Returning && other.HP > 0 && other.dist(p) < other.dist(at) {
			if f.patrolRisk(at, p, f.nearbyPatrol(nil, i, at, step)) > 0 {
				return at
			}
		}
	}
	return p
}

func (f *fieldSession) crossesMelee(at, end point, threats []point) int {
	for _, threat := range threats {
		if guideClearance(at, end, threat) < min(meleeBuffer, at.dist(threat)) && f.mesh.clear(at, threat) {
			return 1
		}
	}
	return 0
}

func (f *fieldSession) escapeRisk(at, end point, speed float64, warnings []*foeState) int {
	risk := 0
	for i, e := range warnings {
		center := point{e.AOEX, e.AOEZ}
		if end.dist(center) <= e.Radius && f.mesh.clear(center, end) {
			return -1
		}
		position := at.toward(end, speed*e.Remaining)
		if position.dist(center) <= e.Radius && f.mesh.clear(center, position) {
			risk += 2
			if i == 0 {
				risk++
			}
		}
	}
	return risk
}

func (f *fieldSession) dodgeExit(deadline float64) *point {
	at := f.anchor()
	speed := f.moveSpeed(f.Leader)
	budget := speed * (deadline - combatStep)
	if budget <= 0 {
		return nil
	}
	var warnings []*foeState
	var first *foeState
	firstIndex := -1
	for i := range f.Foes {
		e := &f.Foes[i]
		if !liveBlast(e) || e.Returning {
			continue
		}
		warnings = append(warnings, e)
		if at.dist(point{e.AOEX, e.AOEZ}) <= e.Radius+.28 {
			budget = max(budget, speed*(e.Remaining-combatStep))
		}
		if e.Remaining == deadline && f.insideImpact(f.Leader, point{e.AOEX, e.AOEZ}, e.Radius) {
			first, firstIndex = e, i
		}
	}
	if first == nil {
		return nil
	}
	away := at.sub(point{first.AOEX, first.AOEZ})
	if math.Hypot(away.X, away.Z) < .15 {
		away = at.sub(first.point)
	}
	bearing := math.Atan2(away.Z, away.X)
	var exit point
	preferExit := false
	if f.Progress.Size == 1 && first.Chasing {
		if other := f.campPartner(first); other != nil && other.Chasing {
			exit, preferExit = f.campExit(), true
		}
	}
	var boundary patrol
	var attackRange float64
	if !preferExit && firstIndex < len(f.world.Patrols) && f.world.Patrols[firstIndex].ID == first.ID && (f.bossEncounter(first) || first.ID == mintSeizer && f.mintVent() != nil) {
		boundary = f.currentPatrol(firstIndex)
		if f.Progress.Size == 1 {
			attackRange = f.attackReach(f.Leader)
		}
	}
	var focus *foeState
	if f.Progress.Size > 1 {
		if reach := f.attackReach(f.Leader); reach > 3 {
			if target := f.foe(f.Target); target != nil && target.HP > 0 && !target.Returning && target.dist(at) <= reach && f.mesh.clear(at, target.point) {
				focus, attackRange = target, reach
			}
		}
	}
	var muster point
	if first.Muster != "" {
		muster = f.place(first.Muster).point
	}
	idle := f.detourPatrols(at, budget)
	best, cost := at, math.Inf(1)
bearings:
	for k := range 24 {
		s, c := math.Sincos(bearing + float64(k)*math.Pi/12)
		direction := point{c, s}
		distance := 0.
		for _, e := range warnings {
			offset := point{e.AOEX, e.AOEZ}.sub(at)
			radius := e.Radius + .28
			if math.Hypot(offset.X, offset.Z) <= radius {
				along := direction.X*offset.X + direction.Z*offset.Z
				across := direction.X*offset.Z - direction.Z*offset.X
				exit := along + math.Sqrt(max(0, radius*radius-across*across))
				if exit > speed*(e.Remaining-combatStep) {
					continue bearings
				}
				distance = max(distance, exit)
			}
		}
		end := at.add(direction.mul(distance))
		if first.Muster != "" && end.dist(muster) > musterRadius {
			continue
		}
		score := distance + .02*float64(min(k, 24-k))
		if preferExit {
			score += 2 * max(0, end.dist(exit)-at.dist(exit))
		}
		if boundary.ID != "" {
			if boundary.beyondLeash(end) {
				score += 1
			}
			if first.dist(end) > pursuitRange {
				score += 2
			}
		}
		if focus != nil {
			score += min(1, .15*f.dodgeLaneCost(f.Leader, end, focus, attackRange))
		} else if attackRange > 0 {
			gap := first.dist(end)
			if attackRange > 3 {
				score += min(.8, .2*max(0, gap-attackRange))
			} else if first.ID == f.secondToll.freight.Guardian && first.ID == f.Target && gap > attackRange-.1 {
				score += min(.8, .25*(gap-attackRange+.1))
			}
		}
		if score >= cost || f.hostAt(end).ID != "" {
			continue
		}
		if !f.travelMesh().clear(at, end) || f.patrolRisk(at, end, idle) > 0 {
			continue
		}
		clear := true
		for _, e := range warnings {
			center := point{e.AOEX, e.AOEZ}
			if center.dist(at) > e.Radius+.28 && guideClearance(at, end, center) < e.Radius+.28 {
				clear = false
				break
			}
			if pulse := f.pendingPulse(e); pulse > 0 && e.dist(end) <= pulse+.28 {
				clear = false
				break
			}
		}
		if clear {
			best, cost = end, score
		}
	}
	if best == at {
		return nil
	}
	return &best
}

func (f *fieldSession) detourPatrols(center point, radius float64) []patrolZone {
	var idle []patrolZone
	for j := range f.Foes {
		e := &f.Foes[j]
		if e.HP > 0 && !e.Chasing && !e.Returning {
			idle = f.nearbyPatrol(idle, j, center, radius)
		}
	}
	return idle
}

// Move tangentially rather than cutting across the warning. The nearer
// side remains preferred on later ticks, including after a handoff.
// Leave navigation around walls to the normal route planner.
func (f *fieldSession) skirtBlast(at, goal point, block *foeState, step float64, ranged bool) point {
	center := point{block.AOEX, block.AOEZ}
	if at.dist(center) <= block.Radius || f.blastAt(goal) != nil || !f.mesh.clear(at, goal) {
		return at
	}
	idle := f.detourPatrols(center, at.dist(center)+max(.15, step))
	return f.skirtCircle(at, goal, center, block.Radius, step, func(p point) bool {
		return f.blastAt(p) == nil && (!ranged || f.meleeAt(at, p, nil) == nil) && f.safePatrolStep(at, p, idle)
	})
}

func (f *fieldSession) skirtCircle(at, goal, center point, radius, step float64, safe func(point) bool) point {
	out := at.sub(center)
	r := at.dist(center)
	if step <= 0 || r == 0 || goal == center || along(out, goal.sub(at)) >= 0 {
		return at
	}
	side := point{-out.Z, out.X}.mul(1 / r)
	turn := 1.
	if along(side, goal.sub(at)) < 0 {
		turn = -1
	}
	// The midpoint stays fixed as we turn. The radial direction
	// at the destination is opposite the one at the start of the arc.
	axis := goal.sub(center)
	mid := point{axis.Z, -axis.X}.mul((radius + .15) / goal.dist(center))
	// Check the middle of the arc before committing. A short legal
	// step can otherwise lead into a wall or another warning, causing
	// the companion to reverse direction on every following tick.
	for _, sign := range [...]float64{turn, -turn} {
		flank := center.add(mid.mul(sign))
		if !f.mesh.clear(at, flank) || !safe(flank) {
			continue
		}
		candidate := at.add(side.mul(sign * step))
		// A scattered ally outside the tether may still move closer.
		if candidate.dist(f.anchor()) <= max(formationTether, at.dist(f.anchor())) && f.mesh.clear(at, candidate) && safe(candidate) {
			return candidate
		}
	}
	return at
}
