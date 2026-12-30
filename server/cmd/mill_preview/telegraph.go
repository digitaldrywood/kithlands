package main

import (
	"cmp"
	"math"
	"slices"
)

// Keep visual danger prompts consistent with damage even at wall edges.
func (f *fieldSession) insideImpact(i int, center point, radius float64) bool {
	return f.Progress.HP[i] > 0 && f.Members[i].dist(center) <= radius && f.mesh.clear(center, f.Members[i])
}

func impactTick(remaining float64) float64 {
	return max(1., math.Ceil((remaining-impactTolerance)/combatStep)) * combatStep
}

type impactDamage struct {
	total     int
	recovered int
	first     int
	firstAt   float64
}

func (f *fieldSession) survivesWarnings(j int, interrupted *foeState) bool {
	hits := f.impactWindow(j, 0, math.Inf(1), interrupted, f.Shield)
	return f.predictedDamage(j, hits.firstAt, hits) < f.Progress.HP[j]
}

type guardForecast struct {
	survivors, casualties int
}

func (f *fieldSession) forecastGuard(e *foeState, duration float64, tideHeal int) guardForecast {
	var outcome guardForecast
	var party impactParty
	var balance talentFractions
	if tideHeal > 0 {
		balance = f.talentBalance(f.Leader)
		for j := range f.Progress.Size {
			if hp := f.Progress.HP[j]; hp > 0 {
				party[j].healing = min(f.member(f.Progress, j).MaxHP-hp, f.healValue(f.Leader, j, tideHeal, &balance))
			}
		}
	}
	next := 1.
	for _, warning := range f.orderedBlasts() {
		deadline := impactTick(warning.Remaining)
		if deadline > impactTick(e.Remaining)+impactTolerance {
			break
		}
		for tideHeal > 0 && next <= duration && next <= deadline+impactTolerance {
			for j := range f.Progress.Size {
				hp := f.Progress.HP[j] + party[j].healing - party[j].netLoss()
				amount := f.tideHealing(f.Leader, j, hp, next-combatStep, &balance)
				party[j].healing += min(amount, f.member(f.Progress, j).MaxHP-hp)
			}
			next++
		}
		party.blast(f, warning, max(f.Shield, duration))
	}
	for j := range f.Progress.Size {
		if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			continue
		}
		if party[j].netLoss() >= f.Progress.HP[j]+party[j].healing {
			outcome.casualties++
		} else if j == tank || f.signatures() {
			outcome.survivors++
		}
	}
	return outcome
}

func (f *fieldSession) impactWindow(j int, start, end float64, interrupted *foeState, shield float64) impactDamage {
	var party impactParty
	return party.window(f, f.orderedBlasts(), start, end, interrupted, shield)[j]
}

func (f *fieldSession) orderedBlasts() []*foeState {
	var warnings []*foeState
	for k := range f.Foes {
		e := &f.Foes[k]
		if liveBlast(e) && !e.Returning {
			warnings = append(warnings, e)
		}
	}
	slices.SortStableFunc(warnings, func(a, b *foeState) int {
		return cmp.Compare(a.Remaining, b.Remaining)
	})
	return warnings
}

type impactSequence struct {
	started      bool
	balance      talentFractions
	loss         int
	recovered    int
	healing      int
	intercede    float64
	rippleSpent  bool
	duskSpent    bool
	greenSpent   int
	woundUntil   float64
	deepUntil    float64
	diseaseUntil float64
	curseUntil   float64
	salveSpent   bool
}

func (seq impactSequence) netLoss() int {
	return seq.loss - seq.recovered
}

func (seq *impactSequence) add(f *fieldSession, j int, e *foeState, power int, guarded bool) int {
	if !seq.started {
		seq.started = true
		seq.balance = f.talentBalance(j)
		if seq.intercede == 0 {
			seq.intercede = f.Cooldowns["intercede:"+f.Lineup[j]]
		}
	}
	hp := f.Progress.HP[j] + seq.healing - seq.netLoss()
	elapsed := impactTick(e.Remaining)
	id := f.Lineup[j]
	cursed := max(seq.curseUntil, f.Cooldowns["curse:"+id]) > elapsed
	damage := f.hitAt(e, j, hp, power, true, guarded, cursed, &seq.balance, elapsed)
	before := seq.loss
	if seq.loss == 0 && coversImpact(seq.intercede, e.Remaining) {
		seq.loss = f.intercedeDamage(damage)
	} else {
		seq.loss += damage
	}
	if dealt := seq.loss - before; dealt > 0 && dealt < hp && max(seq.woundUntil, seq.deepUntil, f.Cooldowns["wound:"+id]) <= elapsed {
		switch f.inflictedBy(e, guarded) {
		case "disease":
			if max(seq.diseaseUntil, f.Cooldowns["disease:"+id]) <= elapsed {
				seq.diseaseUntil = elapsed + afflictionDuration
			}
		case "curse":
			if !cursed {
				if !seq.salveSpent && f.Cooldowns[salveKey+id] > elapsed {
					seq.salveSpent = true
				} else {
					seq.curseUntil = elapsed + afflictionDuration
				}
			}
		}
	}
	return damage
}

type rescueWindow struct {
	warnings []*foeState
	at       float64
	hits     impactDamage
}

func (w rescueWindow) survives(f *fieldSession, j, hp int, intercede float64) bool {
	var party impactParty
	party[j] = impactSequence{healing: hp - f.Progress.HP[j], intercede: intercede}
	party.window(f, w.warnings, 0, impactTick(w.at)+impactTolerance, nil, f.Shield)
	return party[j].netLoss() < hp
}

type impactParty [enemyID]impactSequence

func (seq *impactSequence) afterWound(f *fieldSession, j, amount int, elapsed float64) int {
	id := f.Lineup[j]
	if max(seq.diseaseUntil, f.Cooldowns["disease:"+id]) > elapsed {
		amount = woundHealing(amount, 30)
	}
	if max(seq.deepUntil, f.Cooldowns["deep:"+id]) > elapsed {
		return woundHealing(amount, f.rules.Resonance.RepeatPercent)
	}
	if max(seq.woundUntil, f.Cooldowns["wound:"+id]) > elapsed {
		return woundHealing(amount, f.rules.Resonance.WoundPercent)
	}
	return amount
}

func (party *impactParty) previewRipple(f *fieldSession, j int, elapsed float64) {
	if party[healer].rippleSpent || !f.signatures() || f.hero(f.Lineup[healer]).Trait != "spring" {
		return
	}
	if f.Cooldowns[f.rhythmKey(healer)] <= elapsed || party[healer].netLoss() >= f.Progress.HP[healer]+party[healer].healing {
		return
	}
	hp := f.Progress.HP[j] + party[j].healing - party[j].netLoss()
	if hp <= 0 || !f.aidVisible(healer, j) {
		return
	}
	balance := f.talentBalance(healer)
	amount := party[j].afterWound(f, j, f.rippleBase(&balance), elapsed)
	amount = f.healingImpactAt(healer, j, hp, amount, &balance)
	amount = min(amount, max(0, f.member(f.Progress, j).MaxHP-hp))
	party[j].recovered += amount
	party[healer].rippleSpent = amount > 0
}

func (party *impactParty) previewTrinkets(f *fieldSession, dodged, blocked uint8, elapsed float64) {
	hp := f.Progress.HP
	for j := range f.Progress.Size {
		hp[j] += party[j].healing - party[j].netLoss()
	}
	for i := range f.Progress.Size {
		if (dodged|blocked)&(1<<i) == 0 || hp[i] <= 0 {
			continue
		}
		mend := f.triggeredTrinket(i, dodged, blocked).Mend
		if mend <= 0 {
			continue
		}
		j := f.patientAtHP(i, 0, 100, hp)
		if j < 0 {
			continue
		}
		amount := min(party[j].afterWound(f, j, mend, elapsed), f.member(f.Progress, j).MaxHP-hp[j])
		hp[j] += amount
		party[j].recovered += amount
	}
}

func (party *impactParty) blast(f *fieldSession, e *foeState, shield float64) (damage [enemyID]int) {
	var exposed [enemyID]bool
	dodged, blocked := e.Marked, uint8(0)
	elapsed := impactTick(e.Remaining)
	if f.Dusk != nil {
		party.previewDusk(f, elapsed)
	}
	if f.drills != nil {
		party.previewGreen(f, elapsed)
	}
	count := 0
	for j := range f.Progress.Size {
		if party[j].netLoss() < f.Progress.HP[j]+party[j].healing && f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			if e.ID == stingingFry && coversImpact(shield, e.Remaining) && (j == tank || f.signatures()) && f.schoolCover(e, j) {
				return damage
			}
			exposed[j] = true
			dodged &^= 1 << j
			count++
		}
	}
	if count == 0 {
		if dodged != 0 {
			party.previewTrinkets(f, dodged, blocked, elapsed)
		}
		return damage
	}
	effects := f.blastEffects(e, count)
	for j, hit := range exposed {
		if hit {
			guarded := coversImpact(shield, e.Remaining) && (j == tank || f.signatures())
			if guarded {
				blocked |= 1 << j
			} else if effects.deepSlots&(1<<j) != 0 {
				party[j].deepUntil = elapsed + f.rules.Resonance.RepeatSeconds
			} else if effects.wounds && !f.braidGuards(e.ID, f.Lineup[j]) {
				party[j].woundUntil = elapsed + f.rules.Resonance.WoundSeconds
			}
			damage[j] = party[j].add(f, j, e, effects.power, guarded)
			if damage[j] > 0 {
				party.previewRipple(f, j, elapsed)
			}
		}
	}
	if dodged|blocked != 0 {
		party.previewTrinkets(f, dodged, blocked, elapsed)
	}
	return damage
}

func (party *impactParty) window(f *fieldSession, warnings []*foeState, start, end float64, interrupted *foeState, shield float64) (hits [enemyID]impactDamage) {
	for j := range party {
		hits[j].recovered = -party[j].recovered
	}
	for _, e := range warnings {
		deadline := impactTick(e.Remaining)
		if deadline > end {
			break
		}
		if e == interrupted || deadline < start {
			continue
		}
		for j, damage := range party.blast(f, e, shield) {
			if damage == 0 {
				continue
			}
			if hits[j].total == 0 {
				hits[j].first = damage
				hits[j].firstAt = e.Remaining
			}
			hits[j].total += damage
		}
	}
	for j := range party {
		hits[j].recovered += party[j].recovered
	}
	return hits
}

func (f *fieldSession) protectedDamage(hits impactDamage) int {
	return hits.total - hits.recovered - hits.first + f.intercedeDamage(hits.first)
}

func (f *fieldSession) predictedDamage(j int, at float64, hits impactDamage) int {
	if hits.total > 0 && coversImpact(f.Cooldowns["intercede:"+f.Lineup[j]], at) {
		return f.protectedDamage(hits)
	}
	return hits.total - hits.recovered
}

func (f *fieldSession) impactLosses(j int, at float64) (before, after int) {
	deadline := impactTick(at)
	var party impactParty
	for _, e := range f.orderedBlasts() {
		if e.Remaining > deadline+impactTolerance {
			break
		}
		party.blast(f, e, f.Shield)
		if impactTick(e.Remaining) < deadline-impactTolerance {
			before = party[j].netLoss()
		}
	}
	return before, party[j].netLoss()
}

func (f *fieldSession) impactLoss(j int, at float64) int {
	before, after := f.impactLosses(j, at)
	return after - before
}

func (f *fieldSession) lethalImpact(j int, at float64) bool {
	before, after := f.impactLosses(j, at)
	return before < f.Progress.HP[j] && after >= f.Progress.HP[j]
}

func (next impactNotice) precedes(current impactNotice, slot int, selected bool) bool {
	if current.ExposedSlots == 0 {
		return true
	}
	leader := 1 << slot
	if next.ExposedSlots&leader != current.ExposedSlots&leader {
		return next.ExposedSlots&leader != 0
	}
	if next.Remaining != current.Remaining {
		return next.Remaining < current.Remaining
	}
	return selected
}

func (f *fieldSession) forecast(frame *fieldFrame) {

	var sequence impactParty
	var mustEvade bool
	for _, e := range f.orderedBlasts() {
		deadline := impactTick(e.Remaining)
		for j, damage := range sequence.blast(f, e, f.Shield) {
			if damage == 0 {
				continue
			}
			guarded := f.guarded(j) && f.shieldCoversImpact(e)
			m := &frame.Party[j]
			if m.lethalAt == 0 && sequence[j].netLoss() >= f.Progress.HP[j] {
				m.lethalAt = deadline
			}
			if m.Impact == 0 {
				m.Impact = e.Remaining
				m.ImpactDuration = e.Duration
				if j == f.Leader {
					mustEvade = f.kiteSnare(e) || f.rescuing(e) || f.bellCrew(e) != 0
				}
				m.ImpactGuarded = guarded
			}
			if deadline <= impactTick(m.Impact)+impactTolerance {
				m.ImpactDamage = max(0, sequence[j].netLoss())
				m.ImpactGuarded = m.ImpactGuarded && guarded
			}
		}
	}
	for j := range frame.Party {
		m := &frame.Party[j]
		if m.Impact == 0 {
			continue
		}
		total := sequence[j].netLoss()
		m.ImpactLethal = m.ImpactDamage >= f.Progress.HP[j]
		if total > m.ImpactDamage {
			m.ImpactTotal = total
			m.ChainLethal = !m.ImpactLethal && m.ImpactTotal >= f.Progress.HP[j]
		}
		if j == f.Leader && (!m.ImpactGuarded || m.ImpactLethal || m.ChainLethal || mustEvade) {
			m.DodgeExit = f.dodgeExit(m.Impact)
		}
	}
}
