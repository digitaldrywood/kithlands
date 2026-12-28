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
	duration := f.rules.Traits["barrier"].Aid.Window + f.talent(i, "veil")
	if d := f.stance(i, "mend"); d != nil && d.Class == "barrier" {
		duration = max(.1, duration-d.Seconds)
	}
	return duration
}

func (f *fieldSession) reserveBloom(e *foeState, cooldown float64) bool {
	spec := f.combatSpec(e.fieldEnemy)
	if e.Phase < 1 || e.Phase > len(spec.Phases) || e.Remaining > 0 {
		return false
	}
	phase, _ := f.attackTiming(spec.Phases[e.Phase-1], f.resonant(e, spec))
	ordinary := (1 - e.Hits%phase.Frequency + phase.Frequency) % phase.Frequency
	impact := max(0, e.Stun) + max(0, e.Timer) + float64(ordinary)*phase.Interval + phase.Windup
	return impact <= cooldown
}

func (f *fieldSession) anticipatoryAid(i int, p tacticProfile, s fieldSkill) string {
	if s.ID != "mend" || !s.Upgraded || s.Owner != i || !f.signatures() {
		return ""
	}
	trait := f.hero(f.Lineup[i]).Trait
	r := f.rules.Traits[trait].Aid
	switch trait {
	case "barrier":
		if f.hero(f.Lineup[i]).ClassID == "oath" {
			if f.exposedAlly(i, s.Duration) >= 0 {
				return f.hero(f.Lineup[i]).Signature
			}
			return ""
		}
		// The veil has to finish before impact and still be up at impact.
		// Enemy impacts resolve before companion casts within a tick.
		ready := s.Duration
		if ready > 0 {
			ready += combatStep
		}
		for j := range f.Foes {
			e := &f.Foes[j]
			if e.Remaining > ready && !f.shieldCoversImpact(e) && coversImpact(s.Duration+f.veilDuration(i), e.Remaining) && f.threatensParty(e) {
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
			hp := f.Progress.HP[j]
			if hp <= 0 || needsHealing(hp, f.member(f.Progress, j).MaxHP, p.Heal) {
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
			if p.Heal > 0 && e.Chasing && !e.Returning && e.HP > 0 && f.reserveBloom(e, s.Cooldown) {
				return ""
			}
			if f.bloomTarget(i, e) {
				count++
				elite = elite || f.elite(e)
			}
		}
		if (elite || count >= r.Targets) && f.safeBloomAfter(i, p, s.Duration) {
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
	return f.safeBloomAfter(i, p, 0)
}

func (f *fieldSession) safeBloomAfter(i int, p tacticProfile, delay float64) bool {
	if !p.Damage {
		return false
	}
	if !p.Avoid {
		return true
	}
	power := bloomPower(f.heroLevel(f.Lineup[i]))
	balance := f.talentBalance(i)
	for j := range f.Foes {
		e := &f.Foes[j]
		if !f.bloomTarget(i, e) {
			continue
		}
		preview := *e
		preview.forecastThreat(delay)
		if !f.threatSafeWithBalance(i, p, &preview, power, "bloom", &balance, delay) {
			return false
		}
	}
	return true
}
