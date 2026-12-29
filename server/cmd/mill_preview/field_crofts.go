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
	if l := &f.studiesB.sow.Rotation; id == l.Seed && f.knowsPattern(l.pattern) {
		hint += " " + l.Source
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

func (f *fieldSession) plotDirections(site fieldSite) (string, string) {
	for _, bed := range f.localBeds() {
		if site.ID == bed.ID {
			guide := f.economy.PlotGuides[bed.ID]
			return guide.Hint, guide.Landmark
		}
	}
	return "Return to the valley to tend this crop.", ""
}

func (f *fieldSession) bedGuide(combat bool) (string, string) {
	if combat || f.Casting.Remaining > 0 || f.gathering != "" {
		return "Finish your current action before gardening.", ""
	}
	beds := f.localBeds()
	if len(beds) == 0 {
		return "Return to the valley to plant.", ""
	}
	best := math.Inf(1)
	var target fieldSite
	hint := "All local plots planted. Check Crops."
	for _, bed := range beds {
		if _, taken := f.Beds[bed.ID]; taken {
			continue
		}
		if f.guardedBed(bed) {
			hint = "Patrols are near the open plots."
			continue
		}
		if distance := f.anchor().dist(bed.point); distance < best {
			best, target = distance, bed
		}
	}
	if target.ID == "" {
		return hint, ""
	}
	return f.plotDirections(target)
}

func (f *fieldSession) guardedBed(bed fieldSite) bool {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP > 0 && e.dist(bed.point) <= f.rules.Foes[e.Kind].Aggro && f.mesh.clear(e.point, bed.point) {
			return true
		}
	}
	return false
}
