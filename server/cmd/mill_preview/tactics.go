package main

import (
	"fmt"
	"slices"
)

// Roles use authored decision lists. The leader always has direct control.
// A companion consumes exactly the mana and cooldown shown on the action bar.
type tacticPlan struct {
	Critical int          `json:"critical,omitempty"`
	Evade    bool         `json:"evade,omitempty"`
	Label    string       `json:"label"`
	Detail   string       `json:"detail"`
	Moves    []tacticMove `json:"moves,omitempty"`
}
type tacticMove struct {
	Skill     string
	Trigger   string
	Threshold int
	Reserve   int
}
type supportCast struct {
	Manual bool `json:",omitempty"`
	fieldCast
	Owner, ID, Target string
}
type threatReading struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Percent int    `json:"percent"`
}
type tacticCard struct {
	Threats        []threatReading `json:"threats,omitempty"`
	OrderTarget    string          `json:"order_target,omitempty"`
	OrderName      string          `json:"order_name,omitempty"`
	CastTarget     string          `json:"cast_target,omitempty"`
	TargetOverride string          `json:"target_override,omitempty"`
	Options        []string        `json:"options"`
	profilePair
	Active  string     `json:"active"`
	Reason  string     `json:"reason"`
	Threat  *int       `json:"threat,omitempty"`
	Mode    int        `json:"mode"`
	Label   string     `json:"label"`
	Detail  string     `json:"detail"`
	Channel *fieldCast `json:"channel,omitempty"`
}

func (f *fieldSession) checkTactics() error {
	veil, bloom := f.rules.Traits["barrier"].Aid, f.rules.Traits["bloom"].Aid
	if veil.Window <= 0 || veil.Reason == "" || bloom.Radius <= 0 || bloom.Targets < 2 || bloom.Reason == "" {
		return fmt.Errorf("invalid companion support rules")
	}
	for role, h := range f.heroes[:enemyID] {
		plans := f.rules.Tactics[h.Role]
		defaults := f.rules.Profiles[h.Role]
		if !f.validProfile(h.Role, defaults.Normal) || !f.validProfile(h.Role, defaults.Boss) {
			return fmt.Errorf("invalid tactical profiles for %s", h.Role)
		}
		if len(plans) < 2 || len(plans[0].Moves) > 0 || plans[0].Evade {
			return fmt.Errorf("invalid manual tactics for %s", h.Role)
		}
		for j, plan := range plans {
			if plan.Critical < 0 || plan.Critical > 100 || plan.Critical > 0 && (role != healer || j == 0) {
				return fmt.Errorf("invalid triage threshold for %s", h.Role)
			}
			if plan.Label == "" || plan.Detail == "" || (j > 0 && len(plan.Moves) == 0) {
				return fmt.Errorf("empty tactic for %s", h.Role)
			}
			for _, move := range plan.Moves {
				raw := f.tacticSkill(move.Skill)
				if raw.ID == "" || raw.Owner != role || move.Reserve < 0 || move.Reserve > 100 || move.Threshold < 0 || move.Threshold > 100 {
					return fmt.Errorf("invalid move %s", move.Skill)
				}
				switch move.Trigger {
				case "injury", "windup", "threat", "strike":
				default:
					return fmt.Errorf("unknown trigger %s", move.Trigger)
				}
			}
		}
	}
	return nil
}
func (f *fieldSession) tacticSkill(id string) fieldSkill {
	for _, raw := range f.rules.Skills {
		if raw.ID == id {
			return raw
		}
	}
	return fieldSkill{}
}
func (f *fieldSession) plan(i int) (int, tacticPlan) {
	plans := f.rules.Tactics[f.Company[i].Role]
	if p, ok := f.activeProfile(i); ok {
		return p.Base, f.compileProfile(f.Company[i].Role, p)
	}
	mode := f.Doctrine[f.Lineup[i]]
	if mode < 0 || mode >= len(plans) {
		mode = 0
	}
	return mode, plans[mode]
}

// Only the labels and explanations belong in the initial client snapshot.
// The actual thresholds, spell costs and decisions stay on the server.
type planSummary struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Evade  bool   `json:"evade"`
}

func (f *fieldSession) planGuide() map[string][]planSummary {
	guide := make(map[string][]planSummary, len(f.rules.Tactics))
	for role, plans := range f.rules.Tactics {
		for _, p := range plans {
			guide[role] = append(guide[role], planSummary{Label: p.Label, Detail: p.Detail, Evade: p.Evade})
		}
	}
	return guide
}

func (f *fieldSession) assignPlan(i, mode int) {
	if mode < 0 || mode >= len(f.rules.Tactics[f.Company[i].Role]) {
		return
	}
	if f.Doctrine == nil {
		f.Doctrine = map[string]int{}
	}
	id := f.Lineup[i]
	f.Doctrine[id] = mode
	if old, ok := f.Profiles[id]; ok {
		old.Switch = "preset"
		f.Profiles[id] = old
	}
	f.dirty = true
}

func (f *fieldSession) cyclePlan(i int) {
	mode, _ := f.plan(i)
	f.assignPlan(i, (mode+1)%len(f.rules.Tactics[f.Company[i].Role]))
}

func (f *fieldSession) tacticCard(i int) tacticCard {
	mode, plan := f.plan(i)
	pair := f.profilePair(i)
	c := tacticCard{Options: f.moveOptions(f.Company[i].Role), Mode: mode, Label: plan.Label, Detail: plan.Detail, profilePair: pair, Active: f.selected(pair.Switch), Reason: f.decision(i)}
	if pair.Normal.Dispel || pair.Boss.Dispel {
		switch f.decisions[i] {
		case "", "Support only", "Saving cooldowns", "Saving mana":
			if _, _, reason := f.plannedDispel(i); reason != "" {
				c.Reason = reason
			}
		}
	}
	c.TargetOverride = f.Priorities[f.Lineup[i]]
	focus := f.foe(f.Target)
	aim := f.priorityTarget(i, focus)
	var skill, target string
	var manual bool
	if cast := f.Support[i]; cast.Remaining > 0 && cast.Owner == f.Lineup[i] {
		c.Channel = &cast.fieldCast
		skill, target, manual = cast.ID, cast.Target, cast.Manual
	} else if f.Casting.Remaining > 0 && f.gathering == "" && f.manualCaster() == i {
		skill, target, manual = f.CastID, f.CastTarget, true
	}
	if target != "" && f.Progress.HP[i] > 0 && f.tacticSkill(skill).Range > 0 {
		if e := f.foe(target); e != nil && (manual || e.Chasing) && f.mesh.clear(f.Members[i], e.point) {
			c.CastTarget = e.ID
			aim = e
		}
	} else if skill == "" && i != f.Leader && f.Progress.HP[i] > 0 && f.targetPriority(i) != "focus" {
		_, held := f.posts[f.Lineup[i]]
		if !held && f.formationTarget() != nil {
			aim = f.priorityInReach(i, focus, true)
		}
		if aim != nil && aim != focus && aim.Chasing && (!held || aim.dist(f.Members[i]) < f.attackReach(i)) && f.mesh.clear(f.anchor(), aim.point) {
			c.OrderTarget, c.OrderName = aim.ID, aim.Name
		}
	}
	if aim != nil {
		c.Threat = f.liveThreat(i, aim)
		if c.Threat != nil {
			c.Threats = append(c.Threats, threatReading{aim.ID, aim.Name, *c.Threat})
		}
	}
	if f.Progress.Size > 1 && f.Progress.HP[i] > 0 {
		var other threatReading
		for j := range f.Foes {
			e := &f.Foes[j]
			if !e.Chasing || e == aim {
				continue
			}
			if pct := f.liveThreat(i, e); pct != nil && (other.ID == "" || *pct > other.Percent) {
				other = threatReading{e.ID, e.Name, *pct}
			}
		}
		if other.ID != "" {
			c.Threats = append(c.Threats, other)
		}
	}
	return c
}

// A cast that has already been dodged should not consume the next
// interrupt or shield. Older saves may have a cast without a ground mark.
func (f *fieldSession) threatensParty(e *foeState) bool {
	if e.Remaining <= 0 || !e.Chasing || e.Returning || e.Stun > 0 || e.HP <= 0 {
		return false
	}
	if e.Radius <= 0 {
		return true
	}
	for j := range f.Progress.Size {
		if f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
			return true
		}
	}
	return false
}

// Shields tick down before damage. The final step can be up to
// combatStep long, even if the cast has only a fraction of it left.
func coversImpact(expires, impact float64) bool {
	return expires >= impact+combatStep
}

func (f *fieldSession) shieldCoversImpact(e *foeState) bool {
	return coversImpact(f.Shield, e.Remaining)
}

// Call after threatensParty. A tank who stepped out of a warning can
// protect the allies still inside only after learning party-wide guard.
func (f *fieldSession) guardCoversCast(s fieldSkill, e *foeState) bool {
	if !coversImpact(f.guardDuration(s.Owner), e.Remaining) {
		return false
	}
	return s.AOE || e.Radius <= 0 || f.insideImpact(s.Owner, point{e.AOEX, e.AOEZ}, e.Radius)
}

func needsHealing(hp, capacity, threshold int) bool {
	return hp > 0 && hp < capacity && hp*100 <= threshold*capacity
}

func (f *fieldSession) shouldAssist(move tacticMove, skill fieldSkill, enemy *foeState, custom bool) bool {
	injured := func(i int) bool {
		return needsHealing(f.Progress.HP[i], f.member(f.Progress, i).MaxHP, move.Threshold)
	}
	switch move.Trigger {
	case "injury":
		for i := range f.Progress.Size {
			if injured(i) && (f.aidVisible(skill.Owner, i) || skill.ID == "mend" && f.mendLane(skill.Owner, i)) {
				return true
			}
		}
	case "threat":
		if f.Shield <= 0 && injured(tank) {
			return true
		}
		for i := range f.Foes {
			e := &f.Foes[i]
			if f.guardNeeded(e, skill) && (e.Radius <= 0 || f.forecastGuard(e, f.guardDuration(skill.Owner), 0).survivors > 0) {
				return true
			}
			if !custom || !f.inChallengeReach(e, skill.Owner) || f.tauntLeft(e) > 0 {
				continue
			}
			victim := f.pursuitVictim(e)
			if victim < 0 || victim == skill.Owner || !injured(victim) {
				continue
			}
			challenged := *e
			challenged.applyChallenge(skill.Owner)
			if f.threatCandidate(&challenged, skill.Owner) {
				return true
			}
		}
	case "windup":
		return f.threatensParty(enemy)
	case "strike":
		return true
	}
	return false
}

func (f *fieldSession) announcedPower(e *foeState) int {
	return f.blastPower(e, f.impactCount(point{e.AOEX, e.AOEZ}, e.Radius))
}

func (f *fieldSession) blastPower(e *foeState, count int) int {
	return f.blastEffects(e, count).power
}

type blastEffects struct {
	power     int
	wounds    bool
	deepSlots uint8
}

func (f *fieldSession) blastEffects(e *foeState, count int) blastEffects {
	var effects blastEffects
	spec := f.combatSpec(e.fieldEnemy)
	p := f.blastPatrol(e)
	extra := 0
	if e.Aftershock {
		extra = f.rules.Resonance.Power
	} else {
		if spec.RepeatWound {
			effects.deepSlots = e.ExposedLast
		}
		effects.wounds = f.resonant(e, spec) || p.patrolStrike(e.Cast).WoundOnHit
		for _, phase := range spec.Phases {
			if phase.Name == e.Cast {
				effects.wounds = effects.wounds || phase.ResonateOnHit || phase.WoundOnHit
				extra = phase.Power + phase.Impact
				break
			}
			extra = max(extra, phase.Power+phase.Impact)
		}
	}
	if f.tempestActive() {
		extra += f.rules.Tempest.Power
	}
	effects.power = spec.Power + e.Level + extra + f.strikeBonus(p, e.Cast, count)
	return effects
}

func (f *fieldSession) blastPatrol(e *foeState) patrol {
	if i, live := f.liveFoe(e.ID); live != nil && i < len(f.world.Patrols) && f.world.Patrols[i].ID == e.ID {
		return f.currentPatrol(i)
	}
	return patrol{}
}

// An interrupt can protect a party member from a second attacker without
// moving, changing the attack order or pulling a neutral patrol.
func (f *fieldSession) interruptTarget(i int, focus *foeState, skill fieldSkill, guardFirst bool) *foeState {
	const (
		clear = iota
		covered
		exposed
		lethal
	)
	var best *foeState
	bestPriority := clear
	at := f.Members[i]
	for k := range f.Foes {
		e := &f.Foes[k]
		if !liveBlast(e) || e.Returning || at.dist(e.point) > skill.Range || !f.mesh.clear(at, e.point) {
			continue
		}
		center := point{e.AOEX, e.AOEZ}
		priority := clear
		for j := range f.Progress.Size {
			if !f.insideImpact(j, center, e.Radius) {
				continue
			}
			guarded := f.guarded(j) && f.shieldCoversImpact(e)
			if !f.survivesWarnings(j, nil) {
				if f.survivesWarnings(j, e) {
					priority = max(priority, lethal) + 1
					continue
				}
				if f.lethalImpact(j, e.Remaining) {
					priority = max(priority, lethal)
					continue
				}
			}
			if !guarded {
				priority = max(priority, exposed)
			} else {
				priority = max(priority, covered)
			}
		}
		if priority < lethal && f.reservedDrillCast(e) {
			if focus == e {
				focus = nil
			}
			continue
		}
		if priority > bestPriority || priority == bestPriority && best != nil && e.Remaining < best.Remaining {
			best, bestPriority = e, priority
		}
	}
	if guardFirst && bestPriority == covered {
		return nil
	}
	if best != nil {
		return best
	}
	return focus
}

func (f *fieldSession) nextImpactLosses(shield float64, interrupted *foeState) int {
	lost := 0
	var party impactParty
	impacts := party.window(f, f.orderedBlasts(), 0, combatStep+impactTolerance, interrupted, shield)
	for j := range f.Progress.Size {
		if hp := f.Progress.HP[j]; hp > 0 {
			hits := impacts[j]
			if f.predictedDamage(j, hits.firstAt, hits) >= hp {
				lost++
			}
		}
	}
	return lost
}

func (f *fieldSession) emergencyCounter(i int, later []tacticMove) (*foeState, fieldSkill) {
	index := slices.IndexFunc(later, func(m tacticMove) bool { return m.Skill == "interrupt" })
	if index < 0 || f.Cooldowns["interrupt"] > 0 {
		return nil, fieldSkill{}
	}
	fewest := f.nextImpactLosses(max(f.Shield, f.guardDuration(i)), nil)
	if fewest == 0 {
		return nil, fieldSkill{}
	}
	ability := f.ability(f.tacticSkill("interrupt"))
	var target *foeState
	var counter fieldSkill
	for k := range f.Foes {
		e := &f.Foes[k]
		if !liveBlast(e) || e.Returning || e.Remaining > combatStep+impactTolerance {
			continue
		}
		skill := f.readinessAt(ability, e, true)
		if skill.Owner != i || skill.Reason != "" || skill.Duration > 0 || float64(skill.Cost+later[index].Reserve) > f.Mana[i] {
			continue
		}
		if lost := f.nextImpactLosses(f.Shield, e); lost < fewest {
			target, counter, fewest = e, skill, lost
			if lost == 0 {
				break
			}
		}
	}
	return target, counter
}

func (f *fieldSession) waitForInterrupt(e *foeState) bool {
	if !liveBlast(e) || e.Remaining <= 1+impactTolerance || e.Duration-e.Remaining >= .4-impactTolerance {
		return false
	}
	for i := range f.Foes {
		other := &f.Foes[i]
		if other != e && other.Remaining <= 1+impactTolerance && f.threatensParty(other) {
			return false
		}
	}
	return true
}

func (f *fieldSession) advanceSupport(i int, dt float64) {
	queued := &f.Support[i]
	if i >= f.Progress.Size || f.Progress.HP[i] <= 0 || queued.Owner != f.Lineup[i] {
		*queued = supportCast{}
		return
	}
	queued.Remaining -= dt
	if queued.Remaining > impactTolerance {
		return
	}
	e := f.foe(queued.Target)
	if e != nil && (e.Chasing || queued.Manual) || f.tacticSkill(queued.ID).Range == 0 {
		patient := spellPatient(queued.Target)
		f.resolveOrderedCast(queued.ID, e, !queued.Manual, patient)
	}
	*queued = supportCast{}
}

// Candidates are restricted to active enemies by priorityTarget. Resolve
// their actions independently without changing the player's target or cast.
func (f *fieldSession) assist(dt float64, focus *foeState) {
	f.assistAfterOrders(dt, focus, [enemyID]bool{})
}

func (f *fieldSession) assistAfterOrders(dt float64, focus *foeState, ordered [enemyID]bool) {
	for i := range enemyID {
		queued := &f.Support[i]
		if i >= f.Progress.Size || f.Progress.HP[i] <= 0 {
			*queued = supportCast{}
			continue
		}
		if ordered[i] {
			continue
		}
		if queued.Remaining > 0 {
			f.advanceSupport(i, dt)
			continue
		}
		// A paid cast belongs to the hero, even across a change of leader or plan.
		_, plan := f.plan(i)
		if i == f.Leader || len(plan.Moves) == 0 || f.Progress.Size < 2 || focus == nil {
			continue
		}
		if !focus.Chasing {
			focus = f.closestPursuer()
		}
		if focus == nil {
			continue
		}
		target := f.priorityTarget(i, focus)
		if target == nil || target.Returning || !target.Chasing || target.HP <= 0 {
			continue
		}
		profile, custom := f.activeProfile(i)
		guardFirst := false
		for n, m := range plan.Moves {
			if m.Skill == "guard" {
				guardFirst = true
			}
			if f.Cooldowns[m.Skill] > 0 {
				continue
			}
			ability := f.ability(f.tacticSkill(m.Skill))
			recipient := target
			if m.Trigger == "windup" {
				recipient = f.interruptTarget(i, target, ability, guardFirst)
				if recipient == nil {
					continue
				}
			}
			primary := f.shouldAssist(m, ability, recipient, custom)
			if !primary && (!custom || m.Skill != "mend" || !ability.Upgraded) {
				continue
			}
			skill := f.readinessAt(ability, recipient, true)
			if custom && !f.allowSkill(i, profile, m, skill) {
				continue
			}
			if skill.Owner != i || skill.Reason != "" || float64(skill.Cost+m.Reserve) > f.Mana[i] {
				continue
			}
			if m.Skill == "guard" {
				if caster, counter := f.emergencyCounter(i, plan.Moves[n+1:]); caster != nil {
					m.Skill, recipient, skill = counter.ID, caster, counter
				}
			}
			if m.Skill == "mend" && skill.Duration > 0 && f.Mana[i] >= basicHealMana {
				threshold := 100
				if custom {
					threshold = profile.Heal
				}
				inTime := func(impact float64) (float64, bool) {
					if impact >= skill.Duration+combatStep {
						return 0, false
					}
					return f.recoveryDelay(i, f.Attack[i], dt, impact)
				}
				if f.healRescue(i, f.heroLevel(f.Lineup[i]), threshold, true, inTime) >= 0 {
					break
				}
			}
			if custom && m.Skill == "spark" && !skill.AOE && f.Attack[i] <= 0 && recipient.dist(f.Members[i]) < f.attackReach(i) {
				if f.finishingHit(i, recipient, f.strikerBasic(i)) && f.basicTarget(i, focus, profile, true) == recipient {
					break
				}
			}
			if custom && m.Trigger == "strike" && profile.Avoid && i == f.roleIndex(striker) {
				recipient = f.safeStrikeTarget(i, profile, ability, recipient, focus)
				if recipient == nil {
					continue
				}
			}
			reason := skill.Name
			if !primary {
				reason = f.anticipatoryAid(i, profile, skill)
				if reason == "" {
					continue
				}
			}
			if f.collateralRisk(i, skill) {
				f.decisions[i] = "Avoiding a pull"
				continue
			}
			if m.Skill == "interrupt" && f.waitForInterrupt(recipient) {
				break
			}
			f.decisions[i] = reason
			f.spendMana(i, float64(skill.Cost))
			f.startCooldown(skill)
			f.dirty = true
			if skill.Duration > 0 {
				*queued = supportCast{fieldCast: fieldCast{reason, skill.Duration, skill.Duration}, Owner: f.Lineup[i], ID: m.Skill, Target: recipient.ID}
			} else {
				f.resolveOrderedCast(m.Skill, recipient, true, "")
			}
			break
		}
	}
}

// A healing lane uses the same walls as a ranged attack. A hero can
// always tend their own wounds, including on a portal edge.
func (f *fieldSession) aidVisible(source, target int) bool {
	return source == target || f.mesh.clear(f.Members[source], f.Members[target])
}

// Leave potions and self recovery independent of the healer's position.
// Critical profiles prefer lowest health fraction, then largest deficit.
func (f *fieldSession) triage(i int) int {
	return f.triageBelow(i, 100)
}

func (f *fieldSession) triageBelow(i, threshold int) int {
	critical := 0
	if i != f.Leader {
		_, plan := f.plan(i)
		critical = plan.Critical
	}
	return f.patientBelow(i, critical, threshold)
}

func (f *fieldSession) rescuePatient(i int, canSave func(int, rescueWindow) bool) int {
	warnings := f.orderedBlasts()
	var sequence impactParty
	var pending [3]impactDamage
	var deadline float64
	for index, e := range warnings {
		if deadline > 0 && e.Remaining <= deadline+impactTolerance {
			continue
		}
		deadline = impactTick(e.Remaining)
		nextHits := sequence.window(f, warnings[index:], deadline-impactTolerance, deadline+impactTolerance, nil, f.Shield)
		for j := range f.Progress.Size {
			hits := &pending[j]
			hp := f.Progress.HP[j]
			if f.predictedDamage(j, hits.firstAt, *hits) >= hp {
				continue
			}
			next := nextHits[j]
			if next.total == 0 {
				continue
			}
			if hits.total == 0 {
				hits.first, hits.firstAt = next.first, next.firstAt
			}
			hits.total += next.total
			hits.recovered += next.recovered
			if hits.total-hits.recovered >= hp && f.aidVisible(i, j) && canSave(j, rescueWindow{warnings: warnings, at: e.Remaining, hits: *hits}) {
				return j
			}
		}
	}
	return -1
}

func (f *fieldSession) healthAfterMend(i, j, amount int) int {
	after := f.Progress
	f.applyHealing(&after, i, j, f.healingAmount(i, j, amount))
	return after.HP[j]
}

func basicHealAmount(level int) int {
	return 7 + level
}

func (f *fieldSession) basicHealPatient(i, level, threshold int) int {
	a := &f.supply
	recovering := a.Remaining > 0 && !a.patient && (a.use == "Eat" || a.use == "Bandage") && f.rules.Supplies[a.id].Percent > 0
	if recovering && i != f.Leader && a.hero == f.Lineup[f.Leader] && !f.inBattle() {
		health := f.Progress.HP
		for j, hero := range f.Lineup[:f.Progress.Size] {
			if hero == a.beneficiary() {
				health[j] = 0
			}
		}
		_, plan := f.plan(i)
		return f.patientAtHP(i, plan.Critical, threshold, health)
	}
	patient := f.triageBelow(i, threshold)
	if patient < 0 || f.Progress.Size == 1 {
		return patient
	}
	if i == f.Leader {
		missing := f.member(f.Progress, patient).MaxHP - f.Progress.HP[patient]
		if missing*2 >= f.healingAmount(i, patient, basicHealAmount(level)) || f.closestPursuer() == nil {
			return patient
		}
		patient = -1
	}
	var inTime func(float64) (float64, bool)
	if f.Attack[i] > 0 {
		inTime = func(impact float64) (float64, bool) {
			return f.recoveryDelay(i, f.Attack[i], 0, impact)
		}
	}
	if rescue := f.healRescue(i, level, threshold, true, inTime); rescue >= 0 {
		return rescue
	}
	return patient
}

func (f *fieldSession) basicReadyBeforeImpact(i int, dt, impact float64) bool {
	return f.recoveredBeforeImpact(i, f.Attack[i], dt, impact)
}

func (f *fieldSession) recoveredBeforeImpact(i int, remaining, dt, impact float64) bool {
	_, ready := f.recoveryDelay(i, remaining, dt, impact)
	return ready
}

func (f *fieldSession) recoveryDelay(i int, remaining, dt, impact float64) (float64, bool) {
	if remaining <= 0 {
		return 0, true
	}
	_, _, _, haste, _ := f.memberBonuses(i)
	remaining -= dt * f.speedAt(i, haste, 0)
	elapsed := 0.
	for remaining > 0 && elapsed+combatStep+impactTolerance < impact {
		elapsed += combatStep
		remaining -= combatStep * f.speedAt(i, haste, elapsed)
	}
	return elapsed, remaining <= 0
}

func (f *fieldSession) healRescue(i, level, threshold int, basic bool, inTime func(float64) (float64, bool)) int {
	return f.rescuePatient(i, func(j int, w rescueWindow) bool {
		caster := f
		if inTime != nil {
			delay, ready := inTime(w.at)
			if !ready {
				return false
			}
			caster = f.mendPreview(delay)
		}
		hp, maxHP := f.Progress.HP[j], f.member(f.Progress, j).MaxHP
		if hp >= maxHP || hp*100 > threshold*maxHP {
			return false
		}
		if f.predictedDamage(j, w.hits.firstAt, w.hits) < hp {
			return false
		}
		var intercede float64
		amount := basicHealAmount(level)
		if !basic {
			amount = f.singleMend(i, level, j)
			if level >= f.rules.ApprenticeLevel && f.hero(f.Lineup[i]).ClassID == "oath" {
				intercede = f.rules.Apprentice["oath"].Seconds
			}
		}
		return w.survives(f, j, caster.healthAfterMend(i, j, amount), intercede)
	})
}

func (f *fieldSession) mendPatient(i, level int, automatic bool) int {
	if automatic && i != f.Leader {
		_, plan := f.plan(i)
		for _, move := range plan.Moves {
			if move.Skill == "mend" && move.Trigger == "injury" {
				if j := f.healRescue(i, level, move.Threshold, false, nil); j >= 0 {
					return j
				}
				if j := f.patientBelow(i, plan.Critical, move.Threshold); j >= 0 {
					return j
				}
			}
		}
	}
	return f.triage(i)
}

func (f *fieldSession) visiblePatient(i, critical int) int {
	return f.patientBelow(i, critical, 100)
}

func (f *fieldSession) patientBelow(i, critical, threshold int) int {
	return f.patientAtHP(i, critical, threshold, f.Progress.HP)
}

func (f *fieldSession) patientAtHP(i, critical, threshold int, health [enemyID]int) int {
	stats := f.stats(f.Progress)
	worst, remaining, capacity := -1, critical, 100
	target, missing := -1, 0
	for n := range f.Progress.Size {
		hp := health[n]
		if hp <= 0 {
			continue
		}
		maxHP := f.game.member(stats, n).MaxHP
		if hp >= maxHP || hp*100 > threshold*maxHP || !f.aidVisible(i, n) {
			continue
		}
		if hp*capacity < remaining*maxHP {
			worst, remaining, capacity = n, hp, maxHP
		}
		if maxHP-hp > missing {
			target, missing = n, maxHP-hp
		}
	}
	if worst >= 0 {
		return worst
	}
	return target
}

// Barrier and Bloom also have a shield or an offensive purpose. A full
// health Springwell can prime Ripple before damage arrives.
func (f *fieldSession) mendReadiness(s *fieldSkill) {
	if f.lessonPatientInReach(s.Owner) {
		return
	}
	if !s.Basic && f.hero(f.Lineup[s.Owner]).Trait != "spring" {
		return
	}
	if f.visiblePatient(s.Owner, 0) >= 0 {
		return
	}
	if ally := f.injured(f.Progress); ally >= 0 {
		if f.stance(s.Owner, "mend") != nil {
			for j, hp := range f.Progress.HP[:f.Progress.Size] {
				if hp > 0 && hp < f.member(f.Progress, j).MaxHP && f.mendLane(s.Owner, j) {
					return
				}
			}
		}
		s.Approach = "Blocked"
		s.Reason = f.Company[s.Owner].Name + " needs a clear line to " + f.Company[ally].Name + "."
	} else if s.Basic {
		s.Reason = "Everyone is healthy."
	}
}
