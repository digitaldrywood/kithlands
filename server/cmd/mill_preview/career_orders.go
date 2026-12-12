package main

// Only inactive careers need an archive. Active orders stay in the original
// hero maps so old saves retain their settings. A deliberate Manual preset
// (zero) differs from never having picked a preset on a new career.
type careerOrders struct {
	Preset *int         `json:"preset,omitempty"`
	Pair   *profilePair `json:"pair,omitempty"`
}

func (f *fieldSession) orderArchive(id string) map[string]careerOrders {
	if f.CareerOrders == nil {
		f.CareerOrders = make(map[string]map[string]careerOrders)
	}
	if f.CareerOrders[id] == nil {
		f.CareerOrders[id] = make(map[string]careerOrders)
	}
	return f.CareerOrders[id]
}

// Before career archives, a class change could leave the former job's
// profile on the hero. Keep it even if they edit the new job first. There
// is no saved previous class ID, so return it on the first compatible job.
const legacyCareer = ""

func (f *fieldSession) preserveLegacyOrders() {
	for id, pair := range f.Profiles {
		h := f.hero(id)
		if h.ID == "" || f.validPair(h.Role, pair) || f.CareerOrders[id][legacyCareer].Pair != nil {
			continue
		}
		f.orderArchive(id)[legacyCareer] = careerOrders{Pair: &pair}
		delete(f.Profiles, id)
		f.dirty = true
	}
}

func (f *fieldSession) switchCareerOrders(h fieldHero, path string) {
	id := h.ID
	var old careerOrders
	if mode, ok := f.Doctrine[id]; ok {
		old.Preset = &mode
		delete(f.Doctrine, id)
	}
	if pair, ok := f.Profiles[id]; ok {
		old.Pair = &pair
		delete(f.Profiles, id)
	}
	if old != (careerOrders{}) {
		f.orderArchive(id)[h.ClassID] = old
	}
	archive := f.CareerOrders[id]
	next := archive[path]
	delete(archive, path)
	if legacy := archive[legacyCareer].Pair; next.Pair == nil && legacy != nil && f.validPair(f.specialize(h, path).Role, *legacy) {
		next.Pair = legacy
		delete(archive, legacyCareer)
	}
	if len(archive) == 0 {
		delete(f.CareerOrders, id)
	}
	if next.Preset != nil {
		if f.Doctrine == nil {
			f.Doctrine = make(map[string]int)
		}
		f.Doctrine[id] = *next.Preset
	}
	if next.Pair != nil {
		if f.Profiles == nil {
			f.Profiles = make(map[string]profilePair)
		}
		f.Profiles[id] = *next.Pair
	}
}
