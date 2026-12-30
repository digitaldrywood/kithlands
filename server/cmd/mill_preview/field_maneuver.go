package main

import "strconv"

const (
	maneuverLevel   = 8
	maneuverMastery = 12
)

type classManeuver struct {
	fieldSkill
	Seconds float64
	class   string
	patient int
}

func (f *fieldSession) maneuver(i int, h fieldHero, mastered bool) classManeuver {
	m := f.rules.Maneuvers[h.ClassID]
	m.class, m.Owner = h.ClassID, i
	m.ID = "art_" + h.ClassID + "_" + h.ID
	m.Unlock, m.MinParty = maneuverLevel, 1
	m.Upgraded = mastered
	if mastered {
		m.Name += " II"
		m.Description += " " + m.UpgradeDescription
	} else {
		m.NextRank = "Lv " + strconv.Itoa(maneuverMastery) + " · " + m.UpgradeDescription
	}
	return m
}

func (f *fieldSession) readyManeuver() classManeuver {
	i := f.Leader
	id := f.Lineup[i]
	level := f.heroLevel(id)
	m := f.maneuver(i, f.hero(id), level >= maneuverMastery)
	m.fieldSkill = f.readiness(m.fieldSkill)
	if level < m.Unlock {
		m.Learned, m.Locked, m.Reason = false, true, "Unlocks at level "+strconv.Itoa(m.Unlock)+"."
	}
	if m.Reason != "" {
		return m
	}
	if m.Range > 0 {
		e := f.foe(f.Target)
		switch {
		case e == nil || !e.Chasing || f.wardedPatrol(e) || e.Trial != nil && e.Trial.Open <= 0:
			m.Reason = "Select a foe already in the fight."
		case m.class == "chain" && e.dist(f.anchor()) < 6:
			m.Reason = "Step back to at least 6 m."
		case m.class == "anchor" && !liveBlast(e):
			m.Reason = "Wait for the enemy to cast."
		}
	} else if !f.inBattle() {
		m.Reason = "Use during combat."
	} else if m.class == "ward" && f.Shield >= m.Seconds || m.class == "song" && f.Haste >= m.Seconds {
		m.Reason = "Already active."
	}
	if m.Reason == "" && f.roleIndex(healer) == i {
		m.patient = f.triage(i)
		if m.patient < 0 && m.Range == 0 {
			m.Reason = "No wounded ally in sight."
		}
	}
	return m
}

func (f *fieldSession) useManeuver(id string) {
	m := f.readyManeuver()
	if id != m.ID {
		f.Progress.Message = "Use the current hero’s action."
		return
	}
	if m.Reason != "" {
		f.Progress.Message = m.Reason
		return
	}
	i := m.Owner
	if f.Marks[tidePilotKey] == pilotLaunched && f.pilotWindow(m) {
		f.Marks[tidePilotKey] = pilotCovered
	}
	f.spendMana(i, float64(m.Cost))
	f.startCooldown(m.fieldSkill)
	f.dirty = true
	f.Progress.Message = m.Name
	level := f.heroLevel(f.Lineup[i])
	actor := strconv.Itoa(i)
	e := f.foe(f.Target)
	switch m.class {
	case "ward":
		f.Shield = m.Seconds
		if m.Upgraded {
			f.Cooldowns["guard"] = max(0, f.Cooldowns["guard"]-4)
		}
		f.events = append(f.events, fieldEvent{Kind: "guard", Actor: actor, Target: actor, Duration: m.Seconds})
	case "song":
		f.Haste = m.Seconds
		if m.Upgraded {
			f.Attack[i] = 0
		}
		f.events = append(f.events, fieldEvent{Kind: "rally", Actor: actor, Target: actor, X: f.anchor().X, Z: f.anchor().Z, Radius: 3, Duration: m.Seconds})
	case "spring", "bloom", "oath":
		j := m.patient
		amount := level + 4
		switch m.class {
		case "spring":
			if f.Progress.HP[j]*2 < f.member(f.Progress, j).MaxHP {
				amount *= 2
				if m.Upgraded {
					delete(f.Cooldowns, "mend")
				}
			}
		case "oath":
			key := "intercede:" + f.Lineup[j]
			f.Cooldowns[key] = max(m.Seconds, f.Cooldowns[key])
			if m.Upgraded {
				f.Attack[j] = 0
			}
		case "bloom":
			f.Attack[j] = 0
			if m.Upgraded {
				f.Haste = max(f.Haste, m.Seconds)
			}
		}
		f.directHeal(i, j, amount)
	default:
		amount := level/2 + 3
		before := e.HP
		switch m.class {
		case "cleave":
			if f.guarded(i) {
				amount *= 2
				if m.Upgraded {
					f.Attack[i] = 0
				}
			}
		case "anchor", "chain":
			e.Bind = max(e.Bind, m.Seconds)
			if m.class == "anchor" && m.Upgraded {
				e.applyChallenge(i)
			}
		case "flame":
			if e.HP*2 < e.MaxHP {
				amount *= 2
			}
		case "frost":
			if e.Bind > 0 || e.Stun > 0 {
				amount *= 2
				if m.Upgraded {
					e.Bind = max(e.Stun, e.Bind) + m.Seconds
				}
			}
		case "barrier":
			if m.Upgraded && liveBlast(e) {
				f.Mana[i] += 10
			}
			if m.patient >= 0 {
				f.directHeal(i, m.patient, amount)
			}
		}
		injured := 2*f.Progress.HP[i] < f.member(f.Progress, i).MaxHP
		f.resolveStrike(e, i, amount, fieldEvent{Kind: "attack"}, m.class == "anchor")
		switch m.class {
		case "chain":
			if m.Upgraded {
				e.Threat[i] *= .5
			}
		case "flame":
			if m.Upgraded && e.HP <= 0 {
				f.Mana[i] = min(100, f.Mana[i]+float64(m.Cost))
			}
		case "leech":
			drain := before - e.HP
			if !m.Upgraded || !injured {
				drain = (drain + 1) / 2
			}
			if drain > 0 {
				f.directHeal(i, i, drain)
			}
		}
	}
}
