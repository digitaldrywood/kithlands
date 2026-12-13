package main

// A signature can serve a second purpose without taking a fourth slot.
// These decisions use an enabled heal in the selected saved profile, so a
// handoff, a manual preset or an empty spell list never grants a free cast.
type aidRule struct {
	Reason         string
	Window, Radius float64
	Targets        int
}

func (f *fieldSession) veilDuration(i int) float64 {
	if effect := f.classEffect(i); effect.Prevent > 0 {
		return effect.Seconds + f.talent(i, "veil")
	}
	return f.rules.Traits["barrier"].Aid.Window + f.talent(i, "veil")
}

func (f *fieldSession) anticipatoryAid(i int, p tacticProfile, s fieldSkill) string {
	if s.ID != "mend" || !s.Upgraded || s.Owner != i || !f.signatures() {
		return ""
	}
	trait := f.hero(f.Lineup[i]).Trait
	r := f.rules.Traits[trait].Aid
	switch trait {
	case "barrier":
		// The veil has to finish before impact and still be up at impact.
		// Enemy impacts resolve before companion casts within a tick.
		ready := s.Duration
		if ready > 0 {
			ready += combatStep
		}
		for j := range f.Foes {
			e := &f.Foes[j]
			if e.Remaining > ready && !f.shieldCoversImpact(e) && e.Remaining < s.Duration+f.veilDuration(i) && f.threatensParty(e) {
				if f.hero(f.Lineup[i]).ClassID == "oath" {
					if target := f.protectTarget(i); target >= 0 && f.Cooldowns["intercede:"+f.Lineup[target]] < e.Remaining && (e.Radius <= 0 || f.insideImpact(target, point{e.AOEX, e.AOEZ}, e.Radius)) {
						return f.hero(f.Lineup[i]).Signature
					}
					continue
				}
				return r.Reason
			}
		}
	case "bloom":
		// An unneeded heal used for damage counts as offensive spending.
		if p.Cooldowns == "burst" && !f.bossEngaged() {
			return ""
		}
		// Keep a complete emergency heal in addition to obeying the
		// selected reserve. Avoid committing before an incoming impact.
		if !p.Damage || f.Mana[i] < float64(s.Cost+max(p.Mana, s.Cost)) {
			return ""
		}
		for j := range f.Progress.Size {
			if f.Progress.HP[j] <= 0 {
				return ""
			}
		}
		count := 0
		elite := false
		for j := range f.Foes {
			e := &f.Foes[j]
			if f.threatensParty(e) {
				return ""
			}
			if f.bloomTarget(i, e) {
				count++
				elite = elite || f.elite(e)
			}
		}
		if (elite || count >= r.Targets) && f.safeBloom(i, p) {
			return r.Reason
		}
	}
	return ""
}

func (f *fieldSession) bloomTarget(i int, e *foeState) bool {
	return e.Chasing && !e.Returning && e.HP > 0 && e.dist(f.Members[i]) <= f.rules.Traits["bloom"].Aid.Radius && f.mesh.clear(e.point, f.Members[i])
}

func bloomPower(level int) int { return 10 + 2*level }

// Recheck every affected enemy on impact. An add may have joined during
// the cast. Visible allies still receive healing when damage is unsafe.
func (f *fieldSession) safeBloom(i int, p tacticProfile) bool {
	if !p.Damage {
		return false
	}
	if !p.Avoid {
		return true
	}
	power := bloomPower(f.heroLevel(f.Lineup[i]))
	for j := range f.Foes {
		e := &f.Foes[j]
		if f.bloomTarget(i, e) && !f.threatSafe(i, p, e, power, "bloom") {
			return false
		}
	}
	return true
}
