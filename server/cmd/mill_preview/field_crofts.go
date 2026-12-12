package main

import "math"

// The optional farm can be beside either of a homeland's two gathering lanes.
func (d *storyDef) croft() (site, name, seed string) {
	h := d.Detour.Hollow
	if h.Branch.Seed != "" {
		return branchNode(d.ID), h.Branch.Name, h.Branch.Seed
	}
	return hollowNode(d.ID), h.Name, h.Seed
}

func (f *fieldSession) seedSource(id string) string {
	best := -1
	hint := "Buy at market. Compost returns a seed at harvest."
	for i := range f.storyDefs {
		d := &f.storyDefs[i]
		site, lane, seed := d.croft()
		if seed != id || f.Marks["croft:"+site] != 0 {
			continue
		}
		rank := 0
		if f.errandID() == d.ID {
			rank = 2
		} else if f.visitReady(d.ID) {
			rank = 1
		}
		if rank > best {
			best = rank
			hint = "First harvest at " + lane + " (" + f.hero(d.ID).Homeland + ") or buy at market."
		}
	}
	return hint
}

func (f *fieldSession) localBeds() []fieldSite {
	if f.homelandID() != "" || len(f.services.cell) != len(f.mesh) {
		return nil
	}
	_, i := f.mesh.project(f.anchor())
	if i < 0 {
		return nil
	}
	return f.services.plots[f.services.cell[i]]
}

func (f *fieldSession) bedGuide(combat bool) (string, bool) {
	if combat || f.Casting.Remaining > 0 || f.gathering != "" {
		return "Finish your current action before gardening.", false
	}
	beds := f.localBeds()
	if len(beds) == 0 {
		return "Return to the valley to plant.", false
	}
	for _, bed := range beds {
		if _, taken := f.Beds[bed.ID]; !taken {
			return "Walk there, then choose a seed in Garden.", true
		}
	}
	return "All local plots planted. Check Crops.", false
}

// Only run pathfinding on request. Travel is a plain move with no pending
// site interaction, so arrival never plants a default or tends a changed bed.
func (f *fieldSession) walkToBed() (point, bool) {
	combat := false
	for _, e := range f.Foes {
		combat = combat || e.Chasing
	}
	if hint, ok := f.bedGuide(combat); !ok {
		f.Progress.Message = hint
		return point{}, false
	}
	best := math.Inf(1)
	var target fieldSite
	for _, bed := range f.localBeds() {
		if _, taken := f.Beds[bed.ID]; taken {
			continue
		}
		at := f.anchor()
		distance := 0.0
		for _, next := range f.mesh.route(at, bed.point) {
			if !f.mesh.clear(at, next) || !f.safeGardenLeg(at, next) {
				distance = math.Inf(1)
				break
			}
			distance += at.dist(next)
			at = next
		}
		if distance < best && at.dist(bed.point) <= bedReach && f.mesh.clear(at, bed.point) {
			best, target = distance, bed
		}
	}
	if target.ID == "" {
		f.Progress.Message = "No clear path to an open plot. Try from closer by."
		return point{}, false
	}
	f.Progress.Message = target.Name + " • Choose a seed in Garden when you arrive."
	return target.point, true
}

// Refuse routes through visible patrol reach at dispatch. Moving patrols
// can still intercept later, just as on an ordinary click-to-move route.
func (f *fieldSession) safeGardenLeg(a, b point) bool {
	line := b.sub(a)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP <= 0 {
			continue
		}
		reach := f.rules.Foes[e.Kind].Aggro
		if f.Target == e.ID {
			reach = max(reach, f.attackReach(f.Leader))
		}
		near := a
		if d := line.X*line.X + line.Z*line.Z; d > 0 {
			v := e.point.sub(a)
			near = a.add(line.mul(min(1, max(0, (v.X*line.X+v.Z*line.Z)/d))))
		}
		if near.dist(e.point) <= reach && f.mesh.clear(near, e.point) {
			return false
		}
	}
	return true
}
