package main

// Targeting stays with the hero, even while benched. Orders to stand on a
// particular patch of ground expire on travel, death, or crossing the leash.
type fieldOrder struct {
	Slot    string         `json:"slot,omitempty"`
	Switch  string         `json:"switch,omitempty"`
	Profile *tacticProfile `json:"profile,omitempty"`
	Hero    string         `json:"hero"`
	Mode    string         `json:"mode"`
	Plan    *int           `json:"plan,omitempty"`
	point
}

func (f *fieldSession) command(o fieldOrder) {
	if o.Mode == "party_profiles" {
		if f.Progress.Size < 2 || o.Hero != f.Lineup[f.Leader] {
			return
		}
		switch o.Switch {
		case "auto", "normal", "boss":
			// Include the leader's standby mode for the next handoff.
			for i := range f.Progress.Size {
				f.updateProfile(i, fieldOrder{Mode: "switch", Switch: o.Switch})
			}
			switch o.Switch {
			case "auto":
				f.Progress.Message = "Party orders • Auto for all"
			case "normal":
				f.Progress.Message = "Party orders • Normal pinned"
			case "boss":
				f.Progress.Message = "Party orders • Boss pinned"
			}
		}
		return
	}
	if o.Mode == "rally" {
		f.posts = nil
		f.Progress.Message = "Regroup on the leader"
		return
	}
	for i := range f.Progress.Size {
		if f.Lineup[i] != o.Hero || f.Progress.HP[i] <= 0 {
			continue
		}
		switch o.Mode {
		case "profile", "switch":
			f.updateProfile(i, o)
		case "plan":
			if o.Plan != nil && i != f.Leader {
				f.assignPlan(i, *o.Plan)
			}
		case "tactics":
			f.cyclePlan(i)
		case "use_profile":
			delete(f.Priorities, o.Hero)
			f.dirty = true
		case "focus", "nearest", "wounded", "caster", "protect":
			if f.Priorities == nil {
				f.Priorities = map[string]string{}
			}
			f.Priorities[o.Hero] = o.Mode
			f.dirty = true
		case "follow":
			delete(f.posts, o.Hero)
		case "guard", "hold":
			if i == f.Leader {
				return
			}
			goal := f.Members[i]
			if o.Mode == "guard" {
				goal, _ = f.mesh.project(o.point)
			}
			if goal.dist(f.anchor()) > 10 || (goal.dist(f.Members[i]) > .1 && len(f.mesh.route(f.Members[i], goal)) == 0) {
				f.Progress.Message = "Choose reachable ground within 10 m"
				return
			}
			if f.posts == nil {
				f.posts = map[string]point{}
			}
			f.posts[o.Hero] = goal
		}
		return
	}
}

// Resolve once for each new decision. An explicit order (including Focus)
// survives role and profile changes but is suspended during direct control.
// Never rewrite the player's selection, a paid cast or a held position.
func (f *fieldSession) targetPriority(i int) string {
	if i == f.Leader {
		return "focus"
	}
	if order := f.Priorities[f.Lineup[i]]; order != "" {
		return order
	}
	if p, active := f.activeProfile(i); active && p.Target != "" {
		return p.Target
	}
	return "focus"
}

func (f *fieldSession) priorityTarget(i int, focus *foeState) *foeState {
	return f.priorityInReach(i, focus, false)
}

func (f *fieldSession) priorityInReach(i int, focus *foeState, advance bool) *foeState {
	return f.rankTarget(i, focus, advance, nil)
}

// A basic attack can have a shorter reach than a skill. Rank only enemies
// the companion can hit now without violating the current profile. Focus
// orders and direct control still bypass ranking entirely.
func (f *fieldSession) basicTarget(i int, focus *foeState, p tacticProfile, custom bool) *foeState {
	reach := f.attackReach(i)
	here := f.Members[i]
	allowed := func(e *foeState) bool {
		return here.dist(e.point) < reach && (!custom || f.allowBasic(i, e, p)) && (e.Drill == "" || !f.awaitSongAnswer(e))
	}
	best := f.rankTarget(i, nil, false, allowed)
	if best != nil {
		if custom && i != f.roleIndex(tank) {
			f.decisions[i] = "Attacking"
		}
		return best
	}
	if focus != nil && focus.HP > 0 && focus.Chasing && !focus.Returning && f.mesh.clear(here, focus.point) && allowed(focus) {
		return focus
	}
	return nil
}

func (f *fieldSession) rankTarget(i int, focus *foeState, advance bool, allowed func(*foeState) bool) *foeState {
	mode := f.targetPriority(i)
	if mode != "nearest" && mode != "caster" && mode != "wounded" && mode != "protect" {
		return focus
	}
	here := f.Members[i]
	radius := 8.0
	if !advance && i == f.roleIndex(striker) && !f.meleeDPS(i) {
		radius = f.sparkReach(i)
	}
	if advance && mode == "protect" && i == f.frontliner() {
		radius = pursuitRange
	}
	var best *foeState
	score := 1e9
	for j := range f.Foes {
		e := &f.Foes[j]
		if !e.Chasing || e.Returning || e.HP <= 0 {
			continue
		}
		d := here.dist(e.point)
		if d > radius || !f.mesh.clear(here, e.point) {
			continue
		}
		if advance {
			if !f.canIntercept(e) {
				continue
			}
		} else if (f.roleOrder(f.Company[i].Role) == tank || f.meleeDPS(i)) && d > 2.55 {
			continue
		}
		cost := d
		switch mode {
		case "protect":
			victim := f.leadingThreat(e, false)
			front := f.frontliner()
			if victim == front && i == front && e.Threat[i] == 0 && e != focus {
				victim = f.Leader
			}
			if victim == i || victim == front {
				continue
			}
			if f.roleOrder(f.Company[victim].Role) == healer {
				cost -= radius
			}
		case "caster":
			if e.Remaining <= 0 {
				continue
			}
		case "wounded":
			cost = 100 * float64(e.HP) / float64(max(1, e.MaxHP))
		}
		if cost < score && (allowed == nil || allowed(e)) {
			best, score = e, cost
		}
	}
	if best == nil {
		return focus
	}
	return best
}
