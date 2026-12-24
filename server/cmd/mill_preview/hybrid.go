package main

import (
	"strconv"
	"strings"
)

// Send a single cue per cast. Ongoing visuals come from the saved effect
// timers, so reconnecting or switching heroes never replays that cue.
func (f *fieldSession) signatureEvent(i int, target string) {
	pos := f.Members[i]
	f.events = append(f.events, fieldEvent{
		Kind: "signature", Label: f.hero(f.Lineup[i]).ClassID,
		Actor: strconv.Itoa(i), Target: target, X: pos.X, Z: pos.Z,
	})
}

// Haste and Bind have other sources. Track the contribution of each
// signature separately so a longer unrelated buff cannot extend its cue.
func (f *fieldSession) quickstep(seconds float64) {
	f.Haste = max(f.Haste, seconds)
	f.Cooldowns["quickstep"] = max(f.Cooldowns["quickstep"], seconds)
}

func (e *foeState) pin(seconds float64) {
	e.Bind = max(e.Bind, seconds)
	e.Lockdown = max(e.Lockdown, seconds)
}

// Choose before the group heal changes the health order. At full health,
// cover the first living ally in formation exposed to an incoming cast.
func (f *fieldSession) protectTarget(i int) int {
	if j := f.visiblePatient(i, 100); j >= 0 {
		return j
	}
	fallback := -1
	for j := range f.Progress.Size {
		if f.Progress.HP[j] <= 0 || !f.aidVisible(i, j) {
			continue
		}
		if fallback < 0 {
			fallback = j
		}
		for k := range f.Foes {
			e := &f.Foes[k]
			if e.Radius > 0 && f.threatensParty(e) && f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				return j
			}
		}
	}
	return fallback
}

func (f *fieldSession) clearIntercede() {
	for key := range f.Cooldowns {
		if strings.HasPrefix(key, "intercede:") {
			delete(f.Cooldowns, key)
		}
	}
}
func (f *fieldSession) exposedAlly(i int, duration float64) int {
	ready := duration
	if duration > 0 {
		ready += combatStep
	}
	expires := duration + f.veilDuration(i)
	target, deadline := -1, expires
	for k := range f.Foes {
		e := &f.Foes[k]
		if e.Remaining <= ready || e.Remaining >= deadline || !coversImpact(expires, e.Remaining) || f.shieldCoversImpact(e) || !f.threatensParty(e) {
			continue
		}
		for j := range f.Progress.Size {
			if f.Progress.HP[j] <= 0 || !f.aidVisible(i, j) || coversImpact(f.Cooldowns["intercede:"+f.Lineup[j]], e.Remaining) {
				continue
			}
			if e.Radius <= 0 || f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				target, deadline = j, e.Remaining
				break
			}
		}
	}
	return target
}

func (f *fieldSession) intercede(i int, automatic bool) {
	j := f.protectTarget(i)
	f.clearIntercede()
	if automatic {
		amounts := f.mendAmounts(i, f.heroLevel(f.Lineup[i]), true, true)
		projected := *f
		projected.Progress = f.projectHealing(i, amounts, 0)
		rescue := projected.rescuePatient(i, func(j int, w rescueWindow) bool {
			hp := projected.Progress.HP[j]
			duration := f.veilDuration(i)
			return coversImpact(duration, w.hits.firstAt) && w.survives(&projected, j, hp, duration)
		})
		if rescue >= 0 {
			j = rescue
		} else if p, ok := f.activeProfile(i); ok && f.patientBelow(i, 100, p.Heal) < 0 {
			if exposed := f.exposedAlly(i, 0); exposed >= 0 {
				j = exposed
			}
		}
	}
	if j >= 0 {
		f.Cooldowns["intercede:"+f.Lineup[j]] = f.veilDuration(i)
		f.signatureEvent(i, strconv.Itoa(j))
	}
}
func (f *fieldSession) absorbIntercede(j, amount int) int {
	key := "intercede:" + f.Lineup[j]
	if amount <= 0 || f.Cooldowns[key] <= 0 {
		return amount
	}
	delete(f.Cooldowns, key)
	return f.intercedeDamage(amount)
}

func (f *fieldSession) intercedeDamage(amount int) int {
	effect := f.classEffect(f.roleIndex(healer))
	if amount <= 0 || effect.Prevent == 0 {
		return amount
	}
	prevent := max(effect.Prevent, (amount*effect.PreventPercent+50)/100)
	if !f.signatures() {
		prevent = f.rules.Apprentice["oath"].bonus(amount)
	}
	return max(1, amount-prevent)
}

func (f *fieldSession) lockdown(target *foeState) {
	if target.HP <= 0 || target.Returning || f.wardedPatrol(target) {
		return
	}
	f.signatureEvent(tank, target.ID)
	effect := f.classEffect(tank)
	duration := effect.Seconds + f.talent(tank, "brace")
	pos := f.Members[tank]
	for j := range f.Foes {
		e := &f.Foes[j]
		if e.HP > 0 && !e.Returning && (e == target || e.Chasing) && e.dist(pos) <= effect.Radius && f.mesh.clear(pos, e.point) {
			e.pin(duration)
		}
	}
}
