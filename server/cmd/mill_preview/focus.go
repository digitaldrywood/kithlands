package main

import "strconv"

// Report only the selected foe. Do not reveal other creatures to the map.
type focusReadout struct {
	Quest     *focusQuest `json:"quest,omitempty"`
	ShotReach float64     `json:"shot_reach,omitempty"`
	Elite     bool        `json:"elite,omitempty"`
	Pursued   string      `json:"pursued,omitempty"`
	Distance  float64     `json:"distance"`
	Reach     float64     `json:"reach"`
	Clear     bool        `json:"clear"`
	Closing   bool        `json:"closing"`
}

type focusQuest struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Goal  int    `json:"goal"`
}

func (f *fieldSession) focusCredit(e *foeState) *focusQuest {
	if f.HideObjective {
		return nil
	}
	var match *focusQuest
	for _, book := range [][]questDef{f.questBook, f.memories} {
		for _, q := range book {
			if len(q.Patrols) == 0 && q.Event != "kill:"+e.Kind {
				continue
			}
			if q.Companion != "" {
				if !f.memoryActive(q) {
					continue
				}
			} else if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
				continue
			}
			count, goal := f.progress(q), q.Goal
			if len(q.Patrols) > 0 {
				count, goal = f.patrolQuota(q, e.ID)
			}
			if count < goal {
				match = &focusQuest{q.Name, count, goal}
				if f.Pinned == q.ID {
					return match
				}
			}
		}
	}
	if q, item := f.salvageReward(e); item.ID != "" && (match == nil || f.Pinned == q.ID) {
		return &focusQuest{"Loot · " + f.material(item.ID).Name, f.deliveryCount(q), q.Goal}
	}
	for _, r := range f.wild.Regions {
		if step := f.supplyTarget(r, e); step != nil && (match == nil || f.Pinned == r.ID) {
			match = &focusQuest{"Recover · " + f.material(step.Item).Name, f.Marks["recovery:"+step.Site], step.Recovery}
			if f.Pinned == r.ID {
				return match
			}
		}
		if count, goal := f.huntQuota(r, e); count < goal && (match == nil || f.Pinned == r.Hunt.Host) {
			return &focusQuest{r.Hunt.Title, count, goal}
		}
	}
	return match
}

func (f *fieldSession) attackReach(i int) float64 {
	switch f.roleOrder(f.Company[i].Role) {
	case striker:
		if f.meleeDPS(i) {
			return 2.55
		}
		return 8
	case healer:
		if f.Progress.Size > 1 && f.frontliner() == i {
			return 2.3
		}
		return 7
	default:
		return 2.3
	}
}

func (f *fieldSession) enemyVictim(e foeState) string {
	if !e.Chasing || e.HP <= 0 || e.Returning || e.Remaining > 0 || e.Stun > 0 {
		return ""
	}
	i := f.threatTarget(&e, 0)
	if i < 0 || i >= f.Progress.Size || f.Progress.HP[i] <= 0 {
		return ""
	}
	return strconv.Itoa(i)
}

func (f *fieldSession) focusReadout() *focusReadout {
	e := f.foe(f.Target)
	if e == nil {
		return nil
	}
	here := f.anchor()
	view := &focusReadout{
		Quest:     f.focusCredit(e),
		ShotReach: f.basicSpec(e.fieldEnemy).Reach, Elite: f.elite(e),
		Distance: e.dist(here), Reach: f.attackReach(f.Leader),
		Clear: f.mesh.clear(e.point, here), Closing: f.engaging == e.ID,
	}
	// Ground casts have committed to a position. A current threat target
	// would point to the wrong party member after a dodge or taunt.
	view.Pursued = f.enemyVictim(*e)
	return view
}

// A standing tank takes point. A melee striker can hold the line in a
// smaller group, then a plate healer. A party of casters has no front.
func (f *fieldSession) frontliner() int {
	for i := range f.Progress.Size {
		if f.Progress.HP[i] <= 0 {
			continue
		}
		switch f.roleOrder(f.Company[i].Role) {
		case tank:
			return i
		case striker:
			if f.meleeDPS(i) {
				return i
			}
		case healer:
			if f.Progress.Size > 1 && f.hero(f.Lineup[i]).ClassID == "oath" {
				return i
			}
		}
	}
	return -1
}

// Projectile cues describe resolved attacks. They never cause a second hit.
func (f *fieldSession) shotStyle(i int, kind string) string {
	if (kind != "attack" && kind != "spark") || f.attackReach(i) <= 3 {
		return ""
	}
	h := f.hero(f.Lineup[i])
	if h.Trait == "chain" {
		return "arrow"
	}
	if h.Role == f.heroes[healer].Role {
		return "leaf"
	}
	return "ember"
}
