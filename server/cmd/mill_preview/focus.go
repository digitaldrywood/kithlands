package main

import "strconv"

// Report only the selected foe. Do not reveal other creatures to the map.
type focusReadout struct {
	Elite    bool    `json:"elite,omitempty"`
	Pursued  string  `json:"pursued,omitempty"`
	Distance float64 `json:"distance"`
	Reach    float64 `json:"reach"`
	Clear    bool    `json:"clear"`
	Closing  bool    `json:"closing"`
}

func (f *fieldSession) attackReach(i int) float64 {
	switch f.roleOrder(f.Company[i].Role) {
	case striker:
		if f.meleeDPS(i) {
			return 2.55
		}
		return 8
	case healer:
		return 7
	default:
		return 2.3
	}
}

func (f *fieldSession) focusReadout() *focusReadout {
	e := f.foe(f.Target)
	if e == nil {
		return nil
	}
	here := f.anchor()
	view := &focusReadout{
		Elite:    f.elite(e),
		Distance: e.dist(here), Reach: f.attackReach(f.Leader),
		Clear: f.mesh.clear(e.point, here), Closing: f.engaging == e.ID,
	}
	// Ground casts have committed to a position. A current threat target
	// would point to the wrong party member after a dodge or taunt.
	if e.Chasing && e.Remaining <= 0 && e.Stun <= 0 {
		sample := *e
		view.Pursued = strconv.Itoa(f.threatTarget(&sample, 0))
	}
	return view
}
