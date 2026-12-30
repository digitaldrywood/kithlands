package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	basicHealMana     = 7
	soloHealingPause  = "solo:healing-pause"
	partyHealingKey   = "healing-pause:"
	patrolAssistRange = 8
	engageRange       = 26
	scoutRange        = 14.0
)

func (p patrol) beyondLeash(at point) bool {
	return at.dist(p.point) > 14 && at.dist(point{p.ToX, p.ToZ}) > 14
}

func (f *fieldSession) patrolAssistIDs(i int) ([]string, bool) {
	e := &f.Foes[i]
	group := f.world.Patrols[i].Group
	here := f.anchor()
	if group == "" || e.HP <= 0 || e.Returning || e.Chasing || f.wardedPatrol(e) || !f.mesh.clear(e.point, here) {
		return nil, false
	}
	approach := e.toward(here, f.approachReach())
	var risk bool
	var ids []string
	for j := range f.Foes {
		if i == j || f.world.Patrols[j].Group != group {
			continue
		}
		ally := &f.Foes[j]
		if ally.HP <= 0 || ally.Returning || ally.Chasing || f.wardedPatrol(ally) {
			continue
		}
		if !f.mesh.clear(ally.point, here) {
			continue
		}
		detection := f.detectionRange(ally.ID, f.world.Patrols[j], f.combatSpec(ally.fieldEnemy).Aggro)
		linked := max(patrolAssistRange, f.world.Patrols[j].AssistRange, detection)
		if ally.dist(here) > linked {
			intercept := f.patrolExposed(here, approach, patrolZone{ally.point, detection})
			if !intercept && (ally.dist(approach) > linked || !f.mesh.clear(ally.point, approach)) {
				continue
			}
			risk = true
		}
		ids = append(ids, ally.ID)
	}
	return ids, risk
}

func (f *fieldSession) foe(id string) *foeState {
	_, e := f.liveFoe(id)
	return e
}

func (f *fieldSession) liveFoe(id string) (int, *foeState) {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == id && e.HP > 0 && !e.Returning {
			return i, e
		}
	}
	return -1, nil
}

var scoutRangeNotice = fmt.Sprintf("No enemies within %.0f m • Move closer to select one", scoutRange)

func (f *fieldSession) nextAttacker(victim string) string {
	slot, err := strconv.Atoi(victim)
	if err != nil || slot < 0 || slot >= f.Progress.Size || f.Progress.HP[slot] <= 0 {
		return ""
	}
	var first, urgent, caster *foeState
	after := false
	for i := range f.Foes {
		e := &f.Foes[i]
		if !e.Chasing || e.Returning || e.dist(f.anchor()) > engageRange {
			continue
		}
		casting := liveBlast(e) && f.insideImpact(slot, point{e.AOEX, e.AOEZ}, e.Radius)
		if !casting && f.enemyVictim(*e) != victim {
			continue
		}
		if after {
			return e.ID
		}
		if first == nil {
			first = e
		}
		after = e.ID == f.Target
		if casting {
			if caster == nil || e.Remaining < caster.Remaining {
				caster = e
			}
			continue
		}
		if after || urgent != nil && e.Timer >= urgent.Timer {
			continue
		}
		reach := max(foeMeleeReach, f.basicSpec(e.fieldEnemy).Reach)
		if e.dist(f.Members[slot]) <= reach && f.mesh.clear(e.point, f.Members[slot]) {
			urgent = e
		}
	}
	if !after && caster != nil {
		return caster.ID
	}
	if !after && urgent != nil {
		return urgent.ID
	}
	if first != nil {
		return first.ID
	}
	return ""
}

func (f *fieldSession) cycleCandidate(e *foeState, battle bool) bool {
	if e.HP <= 0 || e.Returning {
		return false
	}
	if battle {
		return e.Chasing && e.dist(f.anchor()) < engageRange
	}
	return e.dist(f.anchor()) < scoutRange
}

func (f *fieldSession) selectTarget(id string) {
	if preview, ok := strings.CutPrefix(id, "scout:"); ok {
		e := f.foe(preview)
		if f.Target != "" || e == nil || !f.cycleCandidate(e, f.inBattle()) {
			return
		}
		f.Target, f.Scouting = e.ID, e.ID
		if f.Progress.Message == scoutRangeNotice {
			f.Progress.Message = ""
		}
		return
	}
	switch id {
	case "":
		return
	case "clear":
		f.Scouting = ""
		f.Target = ""
	case "next":
		inBattle := f.inBattle()
		var choices []*foeState
		for i := range f.Foes {
			e := &f.Foes[i]
			if f.cycleCandidate(e, inBattle) {
				choices = append(choices, e)
			}
		}
		slices.SortStableFunc(choices, func(a, b *foeState) int { return cmp.Compare(a.dist(f.anchor()), b.dist(f.anchor())) })
		if len(choices) > 0 {
			index := slices.Index(choices, f.foe(f.Target))
			f.Target = choices[(index+1)%len(choices)].ID
			f.Scouting = f.Target
		} else if !inBattle && f.Target == "" {
			f.Progress.Message = scoutRangeNotice
		}
	default:
		if e := f.foe(id); e != nil && e.dist(f.anchor()) <= engageRange {
			f.Scouting = ""
			f.Target = e.ID
		}
	}
	if f.Target != "" && f.Progress.Message == scoutRangeNotice {
		f.Progress.Message = ""
	}
}

// Keep target and cooldown hints separate from hard locks. The player can
// still cycle to a new target while an ability is waiting for one.
func (f *fieldSession) readiness(s fieldSkill) fieldSkill {
	return f.readinessAt(s, f.foe(f.Target), false)
}

// The key follows the hero through handoffs and roster changes. Defensive
// reactions and items omit Recovery so they remain immediately available.
func (f *fieldSession) tickCooldowns(dt float64) {
	for i, id := range f.Lineup[:f.Progress.Size] {
		if left := f.Cooldowns["poison:"+id]; left > 0 && f.Progress.HP[i] > 1 {
			ticks := int(math.Ceil(left/3)) - int(math.Ceil(max(0, left-dt)/3))
			if ticks > 0 {
				damage := max(1, (f.member(f.Progress, i).MaxHP+25)/50)
				f.Progress.HP[i] = max(1, f.Progress.HP[i]-ticks*damage)
			}
		}
	}
	for id, t := range f.Cooldowns {
		f.Cooldowns[id] = max(0, t-dt)
	}
}

func (f *fieldSession) spendMana(i int, cost float64) {
	if cost > 0 {
		f.Mana[i] -= cost
		f.Cooldowns["mana:"+f.Lineup[i]] = f.rules.ManaRecovery.Seconds
	}
}

func (f *fieldSession) manaDelay(i int, needed float64, bonus int) float64 {
	rule := f.rules.ManaRecovery
	slow := rule.Casting + float64(bonus)
	if needed <= 0 {
		return 0
	}
	if f.onUpperRoad() {
		needed = f.rules.RoadRecovery.manaNeeded(f.Mana[i], needed)
	}
	full := rule.Full + float64(bonus)
	pause := f.partyHealingPause(i)
	if pause > 0 {
		earned := pause * float64(bonus)
		if earned >= needed {
			return needed / float64(bonus)
		}
		needed -= earned
	}
	if !f.inBattle() {
		return pause + needed/full
	}
	pause += f.healingPause()
	restricted := max(0, f.Cooldowns["mana:"+f.Lineup[i]]-pause)
	wait := min(needed/slow, restricted)
	return pause + wait + max(0, needed-wait*slow)/full
}

func (f *fieldSession) startCooldown(s fieldSkill) {
	if s.baseCost > 0 {
		f.talentDelta(s.Owner, manaSavings, s.baseCost, f.talent(s.Owner, "cost"), true)
	}
	f.Cooldowns[s.ID] = s.Cooldown
	if s.Recovery > 0 {
		f.Cooldowns["recovery:"+f.Lineup[s.Owner]] = s.Recovery
	}
}

// The party bar can order another hero's spell. A handoff can put that
// same paid cast in Support instead. Both channels occupy only their owner.
func (f *fieldSession) manualCaster() int {
	if f.Casting.Remaining <= 0 {
		return -1
	}
	return f.ability(f.tacticSkill(f.CastID)).Owner
}

func (f *fieldSession) channeling(i int) bool {
	return f.Support[i].Remaining > 0 || f.manualCaster() == i || (f.supply.Cast != "" && (f.Lineup[i] == f.supply.hero || f.Lineup[i] == f.supply.recipient))
}

func (s fieldSkill) duringCompanionCast() bool {
	switch s.ID {
	case "mend":
		return true
	case "guard", "interrupt", "potion":
		return s.Duration == 0
	}
	return false
}

func (f *fieldSession) readinessAt(s fieldSkill, target *foeState, assistant bool) fieldSkill {
	s.Approach = ""
	s.ManaIn = 0
	s.MinParty = max(s.MinParty, 1)
	s.Remaining = f.Cooldowns[s.ID]
	if s.ShortName == "" {
		s.ShortName = s.Name
	}
	if s.Owner < f.Progress.Size {
		s.Role = f.Company[s.Owner].Role
		s = f.trainedSkill(s)
		if wait := f.Cooldowns["recovery:"+f.Lineup[s.Owner]]; s.Recovery > 0 && wait > s.Remaining {
			s.Remaining = wait
			s.Recovering = true
		}
	}
	s.SoloLocked = f.Home != nil && s.Owner >= f.Progress.Size
	switch {
	case s.SoloLocked:
		s.Reason = "Finish this solo story to rejoin your party."
	case s.Owner >= f.Progress.Size:
		s.Reason = "Recruit a " + s.Role + " hero."
	case s.Unlock > f.activeLevel():
		s.Reason = "Unlocks at level " + strconv.Itoa(s.Unlock) + "."
	case s.MinParty > f.Progress.Size:
		s.Reason = "Requires a full party."
	}
	s.Learned = s.Reason == ""
	switch {
	case !s.Learned:
	case f.Progress.HP[s.Owner] <= 0:
		s.Reason = f.Company[s.Owner].Name + " is down."
	case s.ID == "retreat" && f.Contract != nil && f.Contract.Ready:
		s.Reason = f.contractReturnHint()
	case s.ID == "potion" && f.Progress.Potions <= 0:
		s.Reason = "No potions left."
	case f.Mana[s.Owner] < float64(s.Cost):
		s.Reason = "Not enough mana."
		_, _, bonus := f.bonus(s.Owner)
		s.ManaIn = f.manaDelay(s.Owner, float64(s.Cost)-f.Mana[s.Owner], bonus)
	}
	s.Locked = s.Reason != ""
	if !s.Locked {
		switch {
		case s.Recovering:
			s.Reason = f.Company[s.Owner].Name + " is recovering."
		case s.Remaining > 0:
			s.Reason = s.Name + " is recharging."
		case f.channeling(s.Owner):
			s.Reason = "Finish casting first."
		case !assistant && f.Casting.Remaining > 0 && !s.duringCompanionCast():
			s.Reason = "Finish casting first."
		case s.ID == "mend":
			f.mendReadiness(&s)
		case s.Range > 0 && target == nil:
			s.Reason = "Select an enemy first."
		case s.Range > 0:
			at := f.Members[s.Owner]
			owner := f.Company[s.Owner].Name
			switch {
			case !f.mesh.clear(at, target.point):
				s.Approach = "Blocked"
				s.Reason = owner + " needs a clear line of sight."
			case at.dist(target.point) > s.Range:
				gap := math.Ceil((at.dist(target.point)-s.Range)*10) / 10
				s.Approach = fmt.Sprintf("%.1f m", gap)
				s.Reason = fmt.Sprintf("Move %s %s closer.", owner, s.Approach)
			}
		}
	}
	return s
}

const impactTolerance = 1e-9

func (f *fieldSession) expiredCounter(id string, dt float64) bool {
	switch id {
	case "art_anchor_" + f.Lineup[f.Leader], "interrupt":
		e := f.foe(f.Target)
		return e != nil && liveBlast(e) && e.Remaining <= dt+impactTolerance
	case "guard":
		for i := range f.Foes {
			e := &f.Foes[i]
			if e.Remaining > 0 && e.Remaining <= dt+impactTolerance && f.threatensParty(e) {
				return true
			}
		}
	default:
		if id != "" && id == f.rules.Ancestry[f.Lineup[f.Leader]].ID {
			e := f.foe(f.Target)
			if e != nil && e.Remaining <= dt+impactTolerance && f.threatensParty(e) {
				s := f.ancestralAbility()
				return s.Reason == "" && f.heritageCounter(s, e, false)
			}
		}
	}
	return false
}

func (f *fieldSession) guardNeeded(e *foeState, guard fieldSkill) bool {
	return e != nil && f.threatensParty(e) && !f.shieldCoversImpact(e) && f.guardCoversCast(guard, e)
}

func (f *fieldSession) pendingGuardTargets(dt float64) []string {
	guard := f.readiness(f.ability(f.tacticSkill("guard")))
	if guard.Reason != "" {
		return nil
	}
	var targets []string
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Remaining > dt+impactTolerance && f.guardNeeded(e, guard) {
			targets = append(targets, e.ID)
		}
	}
	return targets
}

func (f *fieldSession) cast(id string) {
	if id == "retreat" && f.Contract != nil && !f.Contract.Ready && !f.inBattle() {
		if skill := f.readiness(f.ability(f.tacticSkill(id))); skill.Reason == "" {
			f.reviewContractExit()
			f.meeting.contractRecall = true
			return
		}
	}
	f.castFor(id, "")
}

func (f *fieldSession) patientReason(skill fieldSkill, slot int) string {
	switch {
	case skill.Reason != "":
		return skill.Reason
	case slot < 0 || f.Progress.HP[slot] <= 0:
		return "Choose a living party member."
	case f.Progress.HP[slot] >= f.member(f.Progress, slot).MaxHP:
		return f.Company[slot].Name + " is healthy."
	case !f.mendLane(skill.Owner, slot):
		return f.Company[skill.Owner].Name + " needs a clear line to " + f.Company[slot].Name + "."
	}
	return ""
}

func (f *fieldSession) castFor(id, patient string) {
	if strings.HasPrefix(id, "art_") {
		f.useManeuver(id)
		return
	}
	if s := f.ancestralAbility(); s.ID == id {
		f.useHeritage(s)
		return
	}
	for _, skill := range f.rules.Skills {
		if skill.ID != id {
			continue
		}
		skill = f.readiness(f.ability(skill))
		if patient != "" {
			skill.Reason = f.patientReason(skill, slices.Index(f.Lineup[:f.Progress.Size], patient))
		}
		switch {
		case skill.Reason != "":
			f.Progress.Message = skill.Reason
		case id == "potion" && f.injured(f.Progress) < 0:
			f.Progress.Message = "Everyone is healthy."
		default:
			f.spendMana(skill.Owner, float64(skill.Cost))
			f.startCooldown(skill)
			f.Progress.Message = skill.Name
			f.dirty = true
			if skill.Duration == 0 {
				// Keep any other caster's deadline and original target intact.
				f.resolveOrderedCast(id, f.foe(f.Target), false, patient)
				return
			}
			target := f.Target
			if patient != "" {
				target = "ally:" + patient
			}
			cast := fieldCast{skill.Name, skill.Duration, skill.Duration}
			if f.Casting.Remaining > 0 {
				f.Support[skill.Owner] = supportCast{Manual: true, fieldCast: cast, Owner: f.Lineup[skill.Owner], ID: id, Target: target}
				return
			}
			f.CastID, f.CastTarget, f.Casting = id, target, cast
		}
		return
	}
}

func spellPatient(target string) string {
	if patient, ok := strings.CutPrefix(target, "ally:"); ok {
		return patient
	}
	return ""
}

func (f *fieldSession) finishCast() {
	id, target := f.CastID, f.foe(f.CastTarget)
	patient := spellPatient(f.CastTarget)
	f.Casting = fieldCast{}
	f.CastID, f.CastTarget = "", ""
	f.resolveOrderedCast(id, target, false, patient)
}
func (f *fieldSession) resolveCast(id string, target *foeState) {
	f.resolveOrderedCast(id, target, false, "")
}

func (f *fieldSession) dazeRecovery(e *foeState, stun float64) float64 {
	const ordinary = 1.5
	if e.Level < 3 {
		return ordinary
	}
	if f.elite(e) || e.ID == choirKeeper || e.ID == sowBoss || e.ID == drawroot {
		return 0
	}
	if !liveBlast(e) {
		return ordinary
	}
	i, live := f.liveFoe(e.ID)
	if live != e || i >= len(f.world.Patrols) || f.world.Patrols[i].ID != e.ID {
		return ordinary
	}
	p := f.currentPatrol(i)
	followUp := p.FollowUp != nil && e.Cast == p.FollowUp.Name
	if p.Opener != nil && p.Opener.NextAttack > 0 && (e.Cast == p.Opener.Name || followUp) {
		return max(0, p.Opener.NextAttack-stun)
	}
	return ordinary
}

func (f *fieldSession) resolveOrderedCast(id string, target *foeState, automatic bool, patient string) {
	first := len(f.events)
	technique := f.startTechnique(id, target, automatic)
	if automatic && f.signatures() {
		technique.profile = f.followUpProfile(f.tacticSkill(id).Owner)
	}
	before := 0
	if target != nil {
		before = target.HP
	}
	level := f.heroLevel(f.Lineup[tank])
	switch id {
	case "guard":
		f.Shield = max(f.guardDuration(tank), f.Shield)
		f.challenge()
		if !automatic {
			f.guardLesson()
			if f.drills != nil {
				f.markDuskGuard()
			}
		}
		f.events = append(f.events, fieldEvent{Actor: "0", Target: "0", Kind: "guard"})
	case "potion":
		if i := f.injured(f.Progress); i >= 0 {
			hp := f.Progress.HP[i]
			f.Progress.Potions--
			f.restoreHealth(i, i, f.data.ConsumableByID(f.Potion).Value, true, "")
			cure := f.ferryAssayCure(i)
			if !automatic || cure != "" {
				supply := fmt.Sprintf("%d left", f.Progress.Potions)
				if f.Progress.Potions == 0 {
					supply = "Last potion used"
				}
				f.Progress.Message = fmt.Sprintf("%s +%d HP • %s", f.impactName(i), f.Progress.HP[i]-hp, supply)
				if cure != "" {
					f.Progress.Message += " · " + cure
				}
			}
		}
	case "retreat":
		if f.Contract != nil && f.Contract.Ready {
			delete(f.Cooldowns, id)
			f.Progress.Message = f.contractReturnHint()
			return
		}
		f.recall()
	case "mend":
		if i := f.roleIndex(healer); i >= 0 {
			f.castMendFor(f.heroLevel(f.Lineup[i]), automatic, patient)
			if !automatic && i == f.Leader && f.Marks[bellWound] != 0 {
				f.bellMend(f.events[first:])
			}
		}
	case "spark":
		if i := f.roleIndex(striker); i >= 0 {
			snap := !automatic && i == f.Leader && target != nil && bellThief(target.ID) && target.Cast == f.secondToll.tern.Bell.Mark
			f.castSpark(target, f.heroLevel(f.Lineup[i]), automatic)
			if snap && target.HP < before {
				f.bellStrike(target)
			}
		}
	case "slash":
		if !automatic && f.drills != nil {
			f.practiceStrike(id, target)
		}
		f.castSlash(target)
		if !automatic && target != nil && before > target.HP {
			f.lessonSkillHit(target, tank)
		}
	case "interrupt":
		if target != nil {
			if !automatic && f.drills != nil {
				f.practiceStrike(id, target)
			}
			stun := max(target.Stun, f.dazeDuration(tank, target.Phase > 1))
			target.Timer = f.dazeRecovery(target, stun)
			target.Stun = stun
			f.resolveHit(target, tank, 4+level, id, "", true)
		}
	case "rush":
		if target != nil {
			if f.Leader == tank {
				f.path = nil
			}
			f.Members[tank] = f.Members[tank].toward(target.point, max(0, target.dist(f.Members[tank])-1.1))
			f.hit(target, tank, f.power()+8, id)
		}
	}
	if f.Marks[mintValve] != 0 && (target != nil && target.ID == mintSeizer || (id == "guard" || id == "mend") && f.inMint(f.anchor())) {
		f.catchRake(id, target, before, f.events[first:])
	}
	if f.WatchRelay != nil {
		f.relaySkill(id, target, before, first, automatic)
	}
	if !automatic {
		f.escortCast(id, target, before, f.events[first:])
	}
	f.startRhythm(id, first)
	impacts := f.events[first:]
	f.finishTechnique(technique)
	f.triggerFinisher(id, impacts, target, technique.profile)
	if !f.signatures() {
		f.resolveDuet(id, target, before, first, automatic)
	} else {
		f.resolveLinks(id, target, before, technique.profile)
	}
}

func (f *fieldSession) recall() {
	f.holdLaunch()
	f.resetHoldThreat()
	f.oarReset()
	f.resetBreach()
	f.resetFlag()
	f.resetGraft()
	f.resetShelter(false)
	f.resetHelmWatch()
	f.releaseLoft()
	f.holdPump()
	f.interrupted = ""
	f.resetActions()
	for _, l := range f.rules.Links {
		delete(f.Cooldowns, "link:"+l.Start)
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing {
			e.disengage()
		}
	}
	f.Recovery = 0
	f.rest(&f.Progress)
	for i := range f.Members {
		f.Members[i] = f.rules.Spawn
		f.Mana[i] = 100
	}
	f.Progress.Message = "The company regrouped at camp."
	f.storyDefeat()
	if f.Rescue.Active {
		f.exitFrontier()
	}
	if f.Contract != nil {
		f.leaveContract(false)
	}
	f.dirty = true
}

func (f *fieldSession) power() int {
	m := f.member(f.Progress, tank)
	return 2 + f.heroLevel(f.Lineup[tank]) + m.STR/6 + m.WeaponPower/3
}

func (f *fieldSession) wardedPatrol(e *foeState) bool {
	return e.ID == f.frontierStage().Patrol && f.frontierWard() != ""
}

func (f *fieldSession) hit(e *foeState, actor, amount int, kind string) {
	f.hitFrom(e, actor, amount, kind, "")
}

func expiresBeforeImpact(remaining, delay float64) bool {
	for delay > impactTolerance {
		remaining -= combatStep
		if remaining <= 0 {
			return true
		}
		delay -= combatStep
	}
	return false
}

func (f *fieldSession) damageAfterWeakness(amount int, delay float64) int {
	if f.Afterlife != nil && f.Afterlife.Stage == "weak" && amount > 0 && !expiresBeforeImpact(f.Afterlife.Remaining, delay) {
		return max(1, (amount*4+2)/5)
	}
	return amount
}

func (f *fieldSession) hitFrom(e *foeState, actor, amount int, kind, bounceFrom string) {
	f.resolveHit(e, actor, amount, kind, bounceFrom, false)
}

func (f *fieldSession) resolveHit(e *foeState, actor, amount int, kind, bounceFrom string, interrupt bool) {
	f.resolveStrike(e, actor, amount, fieldEvent{Kind: kind, BounceFrom: bounceFrom}, interrupt)
}

func (f *fieldSession) resolveStrike(e *foeState, actor, amount int, event fieldEvent, interrupt bool) {
	kind := event.Kind
	if e.HP <= 0 || e.Returning {
		return
	}
	if e.Trial != nil && e.Trial.Open <= 0 {
		return
	}
	if f.wardedPatrol(e) {
		f.Target = f.frontierWard()
		f.Progress.Message = "Defeat the guardians first."
		return
	}
	f.rider = ""
	wasChasing := e.Chasing
	e.Chasing = true
	if kind != "link" {
		power, _, _ := f.bonus(actor)
		amount += power + f.huntImpact(e, actor)
	}
	shotKind := kind
	groundPulse := kind == "caldera"
	if groundPulse {
		amount = f.rules.Ancestry[f.Pool.Hero].emberDamage(amount, f.Pool.Ticks)
		kind = "attack"
	}
	amount = f.attackImpact(e, actor, amount, kind)
	if interrupt {
		event.StoppedCast = f.stopCast(e)
		if event.StoppedCast != "" {
			f.triggerGrip(gripCatch, 1<<actor)
			if lightGuardBit(e.ID) != 0 {
				f.catchCraneLine(e)
			}
		}
	}
	if e.ID == lightCaptain {
		amount = f.helmDamage(e, amount)
	}
	amount = min(e.HP, amount)
	trailNotice := ""
	if amount > 0 && f.TrailHunt != nil {
		trailNotice = f.trailStrike(e, actor, !groundPulse && event.BounceFrom == "" && (kind == "attack" || kind == "spark" || kind == "slash"))
	}
	if amount > 0 && !groundPulse && event.BounceFrom == "" {
		f.lessonHit(e, actor, kind, amount)
	}
	e.HP -= amount
	if e.ID == shelterWing {
		f.callSootwing(e)
	}
	if amount > 0 && (kind == "slash" || kind == "rush") {
		f.Attack[actor] = max(f.Attack[actor], f.tacticSkill(kind).Recovery)
	}
	if event.BounceFrom != "" {
		shotKind = "spark"
	}
	event.Actor, event.Target, event.Amount, event.Kind = strconv.Itoa(actor), e.ID, amount, kind
	event.Projectile, event.Passive = f.shotStyle(actor, shotKind), groundPulse
	f.events = append(f.events, event)
	if e.HP > 0 {
		return
	}
	spec := f.rules.Foes[e.Kind]
	e.LootID = ""
	e.Lockdown = 0
	e.ExposedLast = 0
	if wasChasing {
		f.markPatrolPartner(e)
		if e.ID == shaleSlug || e.ID == loftHound {
			f.markPannier(e)
		}
	}
	if e.ID == sowWire {
		f.noteCopper(copperSaved)
	}
	if e.ID == pressScribe {
		f.pressCharge(e)
	}
	e.Status = "Defeated"
	e.Respawn = spec.Respawn
	e.Chasing = false
	e.TauntUntil = 0
	e.endWindup()
	if f.Target == e.ID {
		f.Target = ""
	}
	if bit := graftBit(e.ID); bit != 0 {
		f.graftDefeat(e, bit)
		return
	}
	if shelterBit(e.ID) != 0 {
		f.finishShelter(e)
		return
	}
	if e.ID == oarHauler {
		f.oarDown(e)
		return
	}
	if e.ID == lightThief {
		f.seamDown(e)
		return
	}
	if bit := takeBit(e.ID); bit != 0 {
		f.loadedDown(e, bit)
		return
	}
	if f.collectorDown(e.ID) {
		return
	}
	if bit := breachBit(e.ID); bit != 0 {
		f.breachDown(e, bit)
		return
	}
	if bit := flagBit(e.ID); bit != 0 {
		f.flagDown(e, bit)
		return
	}
	if strings.HasPrefix(e.ID, "mess_") {
		if f.sittingGuard(e.ID) {
			f.questItem(sittingClear, 1)
		}
		return
	}
	if strings.HasPrefix(e.ID, "night_") {
		f.nightDefeat(e.ID)
		return
	}
	if bit := strikerBit(e.ID); bit != 0 {
		f.scavengerDown(bit)
		return
	}
	if bit := grateBit(e.ID); bit != 0 {
		f.grateDefeat(bit)
		return
	}
	if key := relayEnemy(e.ID); key != 0 {
		if f.Marks[relayGuard] == key {
			delete(f.Marks, relayGuard)
			f.dirty = true
			if s, ok := f.coilRelayStop(); ok {
				f.Progress.Message = s.Task
			}
		}
		return
	}
	if bit := pitchWingBit(e.ID); bit != 0 {
		f.Marks[leatBrood] &^= bit
		f.dirty = true
		return
	}
	if bit := leatBit(e.ID); bit != 0 {
		f.Marks[leatPack] &^= bit
		f.dirty = true
		if f.rescuingLeni() {
			f.Progress.Message = f.leatStop().Task
		}
		return
	}
	if inletBit(e.ID) != 0 {
		f.clearInlet(e.ID)
		return
	}
	if bit := craneBit(e.ID); bit != 0 {
		f.finishCraneGuard(bit)
		return
	}
	if f.Marks[petitionSeal] != 0 && (e.ID == passWolf || e.ID == passBat) {
		f.freightKill(e.ID)
		return
	}
	if bit := petitionBit(e.ID); bit != 0 {
		if f.Marks[petitionWatch]&bit != 0 {
			f.Marks[petitionWatch] &^= bit
			f.checkPetitionWatch()
		}
		return
	}
	if bit := lampRunnerBit(e.ID); bit != 0 {
		f.lampDown(bit)
		return
	}
	if bit := canvasBit(e.ID); bit != 0 {
		f.takeCanvas(bit)
		return
	}
	if f.lighterDrop(e.ID) {
		return
	}
	if f.dropHelmGuard(e) {
		return
	}
	if f.drills != nil && f.drillDefeat(e) {
		return
	}
	if strings.HasPrefix(e.ID, "load_") && !strings.HasPrefix(e.ID, ridgeGuard) {
		f.cargoDefeat()
		return
	}
	if strings.HasPrefix(e.ID, "ropewalk_") {
		f.ropeDefeat()
		return
	}
	if f.clearBellRetry(e.ID) {
		return
	}
	if f.Rescue.Active && strings.HasPrefix(e.ID, "cf_") {
		f.Rescue.Secured[e.ID] = true
		e.Respawn = 0
	}
	xp, bonus := f.distributeXP(f.companyKillXP(e, spec.XP), spec.XP, e.Level, true)
	s := &f.Progress
	s.Message = e.Name + " defeated • +" + strconv.Itoa(xp+bonus) + " XP"
	if bonus > 0 {
		s.Message += " • Includes " + strconv.Itoa(bonus) + " rested XP"
	}
	if xp > 0 && !f.Contract.owns(e.ID) {
		f.payRoadXP(e.ID)
	}
	if f.Contract.owns(e.ID) {
		elite := f.contractStage().Elite != ""
		for _, other := range f.contractEnemies() {
			if other != nil && other.HP > 0 {
				elite = false
			}
		}
		if elite {
			p := lootPile{point: e.point, Name: e.Name}
			f.huntLoot(e, true, &p)
			e.LootID = f.enemyDrop(p)
		}
		f.contractKill(e)
		return
	}
	s.Wins++
	s.Battles++
	if spec.Boss {
		s.BossWins++
	}
	s.Picked = false
	if s.Growth > 0 {
		s.Growth = ripe
	}
	if f.Hunting[e.ID] > 0 {
		if target := f.economy.Hunts.bySite[e.ID]; target != nil && target.Gold > 0 {
			spec.Gold = target.Gold
		}
	}
	repeat := spec.Boss && !f.fullBossReward(e)
	if repeat {
		spec.Gold = spec.Gold * f.economy.Drops.RepeatBoss.GoldPercent / 100
	}
	if f.tempestActive() {
		spec.Gold = f.tempestGold(spec.Gold)
	}
	p := lootPile{point: e.point, Name: e.Name, Gold: f.corpseGold(e, spec)}
	if spec.Boss {
		bonus := 0
		if f.tempestActive() {
			r := f.rules.Tempest
			bonus = r.Rarity
			p.Items = append(p.Items, f.lootMaterial(r.Material, r.Amount))
		}
		if repeat {
			f.rollCorpseTable(e, &p, f.economy.Drops.RepeatBoss.corpseOdds, bonus)
		} else {
			p.Items = append(p.Items, f.bossGear(e, spec, bonus))
		}
	} else {
		f.rollCorpse(e, &p)
		f.rollCookingCut(e, &p)
	}
	stage := f.frontierStage()
	showSupply := f.recoverSupply(e, &p)
	if (e.ID == chainHound || e.ID == chainSlinger) && !f.collarDormant(e.ID) {
		trailNotice = f.collarDefeat(e.ID)
	}
	if e.ID == nettleBell && f.nettleLoose() {
		q := f.secondToll.nets.Jobs[1].Quest
		f.questItem(q.Event, 1)
		trailNotice = q.ReturnNote
	}
	f.reedDrop(e.ID, &p)
	f.roostDrop(e.ID, &p)
	f.wellDrop(e.ID)
	if bountyPatrol(e.ID) {
		trailNotice = f.bountyDrop(e.ID)
	}
	if ternGuard(e.ID) || wickBank(e.ID) != 0 {
		f.questItem("cleared:"+e.ID, 1)
	}
	if bellThief(e.ID) && f.Marks[bellEvent] == 2 {
		delete(f.Marks, bellWound)
		delete(f.Cooldowns, bellWound)
		f.questItem(bellEvent, 1)
	}
	if strings.HasPrefix(e.ID, "noon_") {
		f.noonDefeat(e.ID)
	}
	f.soundDrop(e, &p)
	if h := f.secondToll.hunts.byFoe[e.ID]; h != nil {
		trailNotice = f.roadHuntDrop(h, e.ID)
	}
	f.coalDrop(e, &p)
	if e.ID == lampLeech && f.Marks[lampPhase] == lampDefend {
		f.finishLamps(crewBelow)
	}
	if e.ID == stitchWolf || e.ID == stitchWing {
		f.stitchDrop(e.ID)
	}
	f.broodDrop(e.ID, &p)
	f.mintDrop(e, &p)
	if strings.HasPrefix(e.ID, "undertow_") || strings.HasPrefix(e.ID, "echoquay_") {
		f.questItem("down:"+e.ID, 1)
	}
	f.lightshipDrop(e, &p)
	if e.ID == eastSlinger && f.Marks[flashStage] > 0 {
		f.releaseFlashHound()
	}
	if e.PairedQuest == lostPannier {
		f.pannierDrop(e, &p)
	}
	if e.Muster != "" {
		f.musterDrop(e, &p)
	}
	f.kiteDrop(e, &p)
	f.basinWeirDrop(e, &p)
	f.salvageQuest(e, &p)
	f.evidenceDrop(e, &p)
	f.huntLoot(e, spec.Boss || (f.Rescue.Active && stage.Elite && stage.Patrol == e.ID), &p)
	if success := f.trailLoot(e, &p); success != "" {
		trailNotice = success
	}
	if d := f.homelandElites[e.ID]; d != nil {
		f.questItem(d.Enemy, 1)
		p.Gold = max(p.Gold, 1)
		e.Trial = nil
	}
	e.LootID = f.enemyDrop(p)
	if trailNotice != "" {
		s.Message += " • " + trailNotice
	}
	f.questKill(e)
	e.PairedQuest = ""
	if notice := f.wildHuntKill(e); notice != "" && !showSupply {
		s.Message += " • " + notice
	}
	f.dirty = true
}

func (f *fieldSession) healingPause() float64 {
	if f.Progress.Size != 1 {
		return 0
	}
	return f.Cooldowns[soloHealingPause]
}

func (f *fieldSession) partyHealingPause(i int) float64 {
	if f.Progress.Size < 2 {
		return 0
	}
	return f.Cooldowns[partyHealingKey+f.Lineup[i]]
}

func (f *fieldSession) directHeal(source, target, amount int) {
	before := f.Progress.HP[target]
	f.heal(source, target, amount)
	if f.Progress.HP[target] <= before {
		return
	}
	if f.Progress.Size == 1 {
		if f.inBattle() {
			f.Cooldowns[soloHealingPause] = f.rules.ManaRecovery.Seconds
		}
	} else if f.roleOrder(f.Company[source].Role) == healer {
		f.Cooldowns[partyHealingKey+f.Lineup[source]] = f.rules.ManaRecovery.Seconds
	}
}

func (f *fieldSession) heal(source, target, amount int) {
	f.restoreHealth(source, target, amount, false, "")
}

// Recovery and life drain still show the healing amount. They don't
// represent a second action by the actor.
func (f *fieldSession) restoreHealth(source, target, amount int, passive bool, drainedFrom string) {
	if f.Progress.HP[target] <= 0 {
		return
	}
	if !passive || drainedFrom != "" {
		amount = f.healValue(source, target, amount, nil)
	} else {
		amount = f.afterWound(target, amount)
	}
	if !passive && amount > 0 {
		f.lessonHeal(source, target)
	}
	event := f.applyHealing(&f.Progress, source, target, amount)
	if !passive {
		f.healingThreat(source, -event.Amount)
		if event.Amount < 0 && f.Marks[choirCall] == choirRescue {
			if crew := f.foe(choirKeeper); crew != nil && crew.CrewPatient == target+1 {
				crew.CrewPatient = 0
			}
		}
	}
	if event.Amount != 0 {
		f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(source), Target: strconv.Itoa(target), Amount: event.Amount, Kind: "mend", Passive: passive, DrainedFrom: drainedFrom})
	}
}

func (f *fieldSession) healingAmount(source, target, amount int) int {
	balance := f.talentBalance(source)
	return f.healValue(source, target, amount, &balance)
}

func (f *fieldSession) baseHealing(source, amount int) int {
	amount += f.hero(f.Lineup[source]).Passive.Healing
	if source == f.roleIndex(healer) {
		p, _, _ := f.bonus(source)
		amount += p / 2
	}
	return amount
}

func (f *fieldSession) healValue(source, target, amount int, balance *talentFractions) int {
	amount = f.baseHealing(source, amount)
	if amount > 2 && source == f.roleIndex(healer) {
		if f.Progress.HP[target] >= f.member(f.Progress, target).MaxHP {
			return 0
		}
		return f.healingImpact(source, target, f.afterWound(target, amount), balance)
	}
	return f.afterWound(target, amount)
}

func (e *foeState) disengage() {
	e.TauntUntil = 0
	e.BraceSpent = false
	e.RingHeard = false
	e.HelmCut = false
	e.DrumCracked = false
	e.PostStruck = false
	e.CrewBeat, e.CrewPatient = 0, 0
	e.Muster = ""
	e.Trial = nil
	e.Drill = ""
	e.LessonDuel = ""
	e.PairedQuest = ""
	e.LootID = ""
	e.Chasing = false
	e.Returning = true
	e.Threat = [3]float64{}
	e.HP = e.MaxHP
	e.Status = "Returning"
	e.endWindup()
	e.Stun = 0
	e.Bind, e.Lockdown = 0, 0
	e.Hits = 0
	e.ExposedLast = 0
	e.Phase = 1
	e.Timer = 0
}

func (f *fieldSession) basicSpec(e fieldEnemy) foeSpec {
	spec := f.rules.Foes[e.Kind]
	// Local species reuse a patrol kind for rewards but have their own
	// surge or vent opener. Don't inherit the replaced model's projectiles.
	if f.natives[e.ID] != nil {
		spec.Reach, spec.Projectile = 0, ""
	}
	return spec
}

// A contract guardian can use the same creature as an ordinary patrol.
// Resolve its current phases for both the combat clock and warnings.
func (f *fieldSession) combatSpec(e fieldEnemy) foeSpec {
	spec := f.basicSpec(e)
	f.soundSpec(e, &spec)
	f.sowSpec(e.ID, &spec)
	f.mintSpec(e.ID, &spec)
	if e.ID == underBoss {
		spec.Phases = f.underPhases()
	}
	f.lightshipSpec(e.ID, &spec)
	f.kiteSpec(e.ID, &spec)
	if e.ID == basinWeirjaw {
		spec.Phases = f.secondToll.basin.Mill.Phases
	}
	f.roostSpec(e.ID, &spec)
	f.wellSpec(e.ID, &spec)
	if e.Kind == f.court.Throne.Enemy && e.Cast == f.court.Collar.Name {
		spec.Phases = f.court.thornPhases
	}
	if e.ID == rushCrown {
		spec.Phases = f.secondToll.reeds.wide
		if f.Marks[rushNet] == 2 {
			spec.Phases = f.secondToll.reeds.tight
		}
	}
	if e.ID == winchKeeper {
		spec.Phases = f.secondToll.survey.Door.Phases
	}
	if e.ID == captainMinn {
		spec.Phases = f.lineSwings()
	}
	if e.ID == surveyGuardian {
		spec.Power += f.secondToll.survey.Power
		spec.Phases = f.secondToll.survey.Phases
	}
	if f.Hunting[e.ID] > 0 {
		t := f.economy.Hunts.bySite[e.ID]
		spec.Phases = t.Phases
		spec.Power += t.Power
	}
	if f.Rescue.Active && strings.HasPrefix(e.ID, "cf_") {
		if f.Rescue.Reckoning {
			spec.Power += f.rescue.Return.Tiers[f.tideIndex(f.Rescue)].Power
		}
		if f.frontierStage().Elite {
			spec.Phases = f.rescue.elitePhases
		}
	}
	if f.Contract.owns(e.ID) {
		spec.Aggro = e.Aggro
		if f.contractStage().Elite != "" {
			d := f.contract(f.Contract.ID)
			spec.Phases = d.Guardian.Phases
			if signal := d.signal(f.Contract.Pledge); signal != nil {
				spec.Phases = signal.phases
			}
			spec.Power += 2
		}
	}
	return spec
}

const foeMeleeReach = 1.55

func (f *fieldSession) patrolReach(id string, base float64) float64 {
	if f.screenWolf(id) {
		return 0
	}
	if (id == yardChewer && f.Marks[yardShift] != 0 || id == yardWick && f.Marks[drumWick] != 0) && !f.done("coal_lift") {
		return 0
	}
	if f.bellGuard(id) {
		return max(base, f.reprise.GuardReach)
	}
	return base
}

func (p patrol) openingTarget(attacker, target point) point {
	if p.AimInside == 0 {
		return target
	}
	return target.toward(attacker, min(p.AimInside, max(0, attacker.dist(target)-3)))
}

func (f *fieldSession) detectionRange(id string, p patrol, base float64) float64 {
	if f.Marks[dockRigPlan] == dockRigRun && f.dockRigPinned(id) {
		return 0
	}
	reach := f.patrolReach(id, base)
	assist := max(patrolAssistRange, p.AssistRange)
	if (id == stitchWing || id == stitchWolf) && !f.stitchDormant(id) && f.near(f.place(f.secondToll.works.rescue.Lookout)) {
		return max(reach, assist)
	}
	if p.Group != "" && reach < assist {
		for j := range f.Foes {
			if f.Foes[j].Chasing && f.world.Patrols[j].Group == p.Group {
				return assist
			}
		}
	}
	return reach
}

func (f *fieldSession) attackTiming(phase fieldPhase, resonant bool) (fieldPhase, int) {
	if resonant {
		// Keep the full warning window. Close only the gaps between attacks
		// so Daze cannot suppress every late guardian cast by itself.
		phase.Interval = min(phase.Interval, f.rules.Resonance.Interval)
		phase.Frequency = min(phase.Frequency, 2)
	}
	if f.Rescue.Reckoning && f.Rescue.Active {
		haste := f.rescue.Return.Tiers[f.tideIndex(f.Rescue)].Haste
		phase.Interval /= haste
		phase.Windup /= haste
	}
	bonusPower := 0
	if f.tempestActive() {
		rule := f.rules.Tempest
		phase.Interval /= rule.Haste
		phase.Frequency = min(phase.Frequency, rule.Frequency)
		bonusPower = rule.Power
	}
	return phase, bonusPower
}

const patrolWatch = "On watch"

func (f *fieldSession) holdRepeatPatrol(e *foeState, spec foeSpec) bool {
	return f.Elapsed-f.lastPatrolInput >= spec.Respawn/2 && e.dist(f.anchor()) <= spec.Aggro &&
		f.valePatrols[e.ID] && !f.Contract.owns(e.ID) && !f.elite(e) && !f.inBattle()
}

func (f *fieldSession) volleyTarget(e *foeState, s *storyStrike) int {
	if (e.ID == lightThief || e.ID == eastSlinger && f.sailGuard(e.ID)) && f.Marks[sailCut] == 1 {
		return -1
	}
	target, farthest := -1, s.VolleyBeyond
	for i := range f.Progress.Size {
		if !f.insideImpact(i, e.point, s.Reach) {
			continue
		}
		distance := e.dist(f.Members[i])
		if e.ID == loftCollector && f.Marks[secondCut] == 1 && distance <= f.secondToll.shoals.Lightship.Cutter.Harness && f.clothWearer() == i {
			return -1
		}
		if distance <= s.VolleyBeyond {
			return -1
		}
		if distance > farthest {
			target, farthest = i, distance
		}
	}
	return target
}

func (f *fieldSession) encounterDormant(id string) bool {
	if id == stitchWolf || id == stitchWing {
		return f.stitchDormant(id)
	}
	if id == nettleBell {
		return !f.nettleLoose()
	}
	return strings.HasPrefix(id, "echoquay_") && f.echoDormant(id) || f.undertowDormant(id) || f.mintDormant(id) || f.lightshipDormant(id) || f.kiteDormant(id) || f.sowDormant(id) || f.collarDormant(id) || f.reedDormant(id) || f.roostDormant(id) || f.wellDormant(id)
}

const musterRadius = 10

func (f *fieldSession) advanceFoe(i int, dt float64) {
	e := &f.Foes[i]
	if e.HP == 0 && strings.HasPrefix(e.ID, "warrant_") {
		return
	}
	if f.drills != nil && f.holdDrill(e) {
		return
	}
	if f.saltCeasefire(e.ID) || f.wickQuiet(e.ID) || (takeBit(e.ID) != 0 || e.ID == lightThief) && !e.Chasing {
		e.HP, e.Chasing = 0, false
		return
	}
	if e.HP == 0 && (ternGuard(e.ID) || bountyPatrol(e.ID)) || f.encounterDormant(e.ID) {
		return
	}
	if e.HP == 0 && strings.HasPrefix(e.ID, "load_") {
		return
	}
	if e.HP == 0 && (strings.HasPrefix(e.ID, "ropewalk_") || strings.HasPrefix(e.ID, freightGuard)) {
		return
	}
	if d := f.homelandElites[e.ID]; d != nil && d.hold(f, e) {
		return
	}
	if f.holdSnapclaw(e) || f.holdEcho(e) || f.holdMudfish(e) || f.holdScavenger(e) || f.holdKite(e) || f.holdGrateThief(e) || f.holdStoneMite(e) || f.holdSilkHunter(e) {
		return
	}
	if e.ID == surveyGuardian && !f.surveyKeeperActive() || e.ID == captainMinn && !f.minnActive() || e.ID == winchKeeper && !f.baleActive() {
		e.HP = 0
		e.Chasing = false
		return
	}
	if e.ID == "toll_lookout" && !f.tollGuardActive() {
		e.HP = 0
		e.Chasing = false
		return
	}
	if strings.HasPrefix(e.ID, "shift_bat_") && !f.watchBatActive(e.ID) {
		e.HP = 0
		e.Chasing = false
		return
	}
	if strings.HasPrefix(e.ID, "origin_") && f.chapterEncounter(e) {
		return
	}
	if e.HP == 0 && (strings.HasPrefix(e.ID, rarePrefix) || strings.HasPrefix(e.ID, lockGuard) || strings.HasPrefix(e.ID, "cf_") || e.ID == f.wild.Crossing.Guardian) {
		return
	}
	p := f.currentPatrol(i)
	if f.Rescue.Active && strings.HasPrefix(e.ID, "cf_") && f.wardedPatrol(e) {
		e.Status = "Warded"
		e.Chasing = false
		return
	}
	if e.HP == 0 && (f.Contract.owns(e.ID) || f.questGuardianHeld(e.ID) || f.shoalRecovery(e.ID)) {
		return
	}
	spec := f.combatSpec(e.fieldEnemy)
	if e.HP == 0 {
		e.Respawn = max(0, e.Respawn-dt)
		if e.Respawn <= 0 {
			e.disengage()
			e.point = p.point
			if f.holdRepeatPatrol(e, spec) && f.mesh.clear(e.point, f.anchor()) && f.objectiveCredit(e, nil) == nil {
				e.Status = patrolWatch
			}
		}
		return
	}
	if e.Returning {
		e.point = f.mesh.approach(e.point, p.point, dt*5)
		if e.dist(p.point) < 0.05 {
			e.Returning = false
		}
		return
	}
	if e.ID == rushThief && f.guideBellThief(e, dt) {
		return
	}
	if !e.Chasing {
		if e.Status == patrolWatch {
			if f.holdRepeatPatrol(e, spec) {
				return
			}
			e.Status = "Patrol"
		}
		spec.Aggro = f.detectionRange(e.ID, p, spec.Aggro)
		// Ranged leaders can open on the selected foe from outside its
		// normal detection radius. Other patrols keep their usual behavior.
		if e.ID == f.Target && e.ID != f.Scouting && e.dist(f.anchor()) < f.attackReach(f.Leader) {
			spec.Aggro = max(spec.Aggro, f.attackReach(f.Leader))
		}
		if spec.Aggro == 0 || e.dist(f.anchor()) > spec.Aggro || !f.mesh.clear(e.point, f.anchor()) {
			f.patrol(i, dt)
			return
		}
		f.rider = ""
		joining := f.inBattle()
		crossing := joining && len(f.path) > 0 && f.pending == "" && f.engaging == "" && f.lootWalk == nil && f.helping == ""
		e.Chasing = true
		if e.ID == "toll_lookout" {
			f.tollAlarm()
		}
		e.Timer = 1.25
		// Hold the choice through a second pull. Never start travel on the player's behalf.
		if f.pending != "" {
			f.interrupted = f.pending
		}
		// Keep closing on the requested target, which may be rooted or
		// channeling. An unrelated patrol still interrupts the approach.
		// A solo melee hero following a quest route can be pinned outside
		// reach when a stationary shooter intercepts them. Approach only
		// on that automatic route or when the shooter is the requested foe.
		// Inspecting a target, steering or heading to open ground stays manual.
		reach := f.attackReach(f.Leader)
		soloRoute := f.Progress.Size == 1 && reach <= 3 && f.pending != "" && len(f.path) > 0 && f.direction == (point{})
		if (f.pending == e.ID || soloRoute) && spec.Projectile != "" && e.dist(f.anchor()) > reach {
			f.engage(e.ID)
		} else if f.engaging != e.ID && !crossing {
			f.path = nil
			f.engaging = ""
		}
		f.pending = ""
		f.Progress.Message = e.Name + " spotted you!"
		if e.ID == yardWick {
			f.silverAlarm()
		}
		if joining && f.sharedPatrolXP(e.ID) && !f.elite(e) {
			f.Progress.Message = e.Name + " joined • Run or click open ground to break away."
		}
	}
	if e.Muster == "" {
		f.signalAlarm(e)
		if f.Marks[dockRigPlan] == dockRigRun {
			f.dockRigAlarm(e)
		}
	}
	if e.Muster != "" {
		if f.anchor().dist(f.place(e.Muster).point) > musterRadius {
			e.disengage()
			return
		}
	} else if !f.canPursueParty(e) || p.beyondLeash(e.point) {
		e.disengage()
		return
	}
	if e.Trial != nil && f.homelandElites[e.ID].update(f, e, dt) {
		return
	}
	phase := fieldPhase{Name: spec.Cast, Radius: 2.35, Windup: 1.6, Frequency: 3, Interval: spec.Interval}
	native := f.natives[e.ID]
	if native != nil {
		if f.Contract.owns(e.ID) {
			native = nil
		} else {
			phase.Name, phase.Windup, phase.Radius = native.Cast, native.Windup, native.Radius
		}
	}
	for index, p := range spec.Phases {
		keepDraining := e.Kind == "archivist" && e.Phase == index+1
		if keepDraining || 100*float64(e.HP) <= p.Threshold*float64(e.MaxHP) {
			phase = p
			if e.Phase < index+1 {
				e.Phase = index + 1
				if e.Phase > 1 {
					e.Hits = 1
					e.Timer = min(e.Timer, .5)
					if e.Remaining <= 0 {
						f.Progress.Message = e.Name + " • " + phase.Name
					}
				}
			}
		}
	}
	if f.rescuing(e) {
		phase = f.secondToll.coal.Choir.Phases[e.CrewBeat]
	}
	if e.ID == pressHound || e.ID == rushCrown && e.Phase == 2 && e.Remaining <= 0 {
		f.springBait(e)
	}
	resonant := f.resonant(e, spec)
	phase, bonusPower := f.attackTiming(phase, resonant)
	e.Bind = max(0, e.Bind-dt)
	e.Lockdown = max(0, e.Lockdown-dt)
	if e.Stun > 0 {
		e.Stun -= dt
		e.Status = "Stunned"
		return
	}
	victim := f.threatTarget(e, dt)
	pos := f.Members[victim]
	if f.drills != nil && f.breakout(e, dt) {
		return
	}
	if e.Hits == 0 && e.Remaining <= 0 && f.runAlarm(e, dt) {
		return
	}
	heavy := e.Remaining > 0
	if heavy {
		if e.ID == eastSlinger && f.breakGlassShield(e, p) {
			return
		}
		if e.ID == sowWire && p.Opener != nil && e.Cast == f.secondToll.coal.Sounding.Sling.Name {
			if (e.Bind > 0 || f.tauntLeft(e) > 0) && f.savingCopper() {
				e.endWindup()
				e.Status = "Attacking"
				e.Timer = phase.Interval
				f.Progress.Message = f.secondToll.coal.Sounding.Copper.Pinned
				return
			}
			f.retreatFromCoil(e, p, spec.Speed*dt)
		}
		if f.thorns(e) && f.impactCount(point{e.AOEX, e.AOEZ}, e.Radius) == 0 {
			e.endWindup()
			e.Status = "Attacking"
			e.Timer = phase.Interval
			f.Progress.Message = f.court.Collar.Clear
			return
		}
		if native != nil && native.habitat.Motion == "surge" && e.Cast == native.Cast {
			f.approachMark(e, native.habitat.Travel, dt, landingClearance)
		} else if s := p.Opener; s != nil && s.Travel > 0 && e.Cast == s.Name {
			f.approachMark(e, s.Travel, dt, max(landingClearance, s.Landing))
		}
		e.Remaining -= dt
		if e.Remaining > impactTolerance {
			return
		}
		e.Timer = phase.Interval
		if e.ID == stingingFry && f.stopSchoolRush(e) {
			return
		}
		if e.ID == cisternBoss && f.resolveReverse(e) {
			return
		}
		center := point{e.AOEX, e.AOEZ}
		radius := e.Radius
		cast := e.Cast
		echo := e.Aftershock
		if echo {
			// Crossing an HP phase must not alter the follow-up's strength.
			phase.Power = f.rules.Resonance.Power
		}
		inside := f.impactCount(center, radius)
		bonusPower += f.strikeBonus(p, cast, inside)
		if e.Trial != nil {
			bonusPower += f.homelandElites[e.ID].Power
		}
		// Release the expired mark once, even on a clean dodge. A vent or
		// aftershock can replace it with a new warning on the same tick.
		release := p.strikeCue(cast, spec.Release)
		opening := p.Opener != nil && cast == p.Opener.Name
		if opening && f.ropeStrike(e, center, radius) {
			return
		}
		followUp := p.Opener != nil && p.FollowUp != nil && cast == p.FollowUp.Name
		if (opening || followUp) && p.Opener.NextAttack > 0 {
			e.Timer = min(e.Timer, p.Opener.NextAttack)
		}
		if opening && p.Opener.Release != "" {
			release = p.Opener.Release
		}
		trapStrike := p.Trap != nil && (cast == p.Trap.Opener.Name || cast == p.Trap.FollowUp.Name)
		feed := f.rigFeed(e.ID)
		feeding := feed != nil && cast == feed.Name
		if release != "" && cast != spec.Cast && !opening && !trapStrike && !followUp && !feeding && len(f.rules.Foes[e.Kind].Phases) == 0 {
			release = ""
		}
		// Resolve the announced cast even if damage crossed a health
		// threshold mid-windup. Follow-ups keep the encounter default.
		var levy levyRule
		crowdDrain := opening && inside > 1 && p.Opener.CrowdDrain > 0
		if crowdDrain {
			levy.Mana = p.Opener.CrowdDrain
		}
		rebound := false
		resonateOnHit := false
		wounding := resonant || p.patrolStrike(cast).WoundOnHit
		for _, announced := range spec.Phases {
			if !echo && announced.Name == cast {
				levy = announced.Levy
				rebound = announced.Rebound != ""
				resonateOnHit = announced.ResonateOnHit
				wounding = wounding || resonateOnHit || announced.WoundOnHit
				phase.Power = announced.Power + announced.Impact
				if announced.Release != "" {
					release = announced.Release
				}
				break
			}
		}
		if echo && f.Contract.owns(e.ID) && f.contractStage().Elite != "" {
			release = spec.Phases[1].Release
		}
		if native != nil {
			release = native.castCue(cast)
		}
		if release != "" {
			f.events = append(f.events, fieldEvent{
				Actor: e.ID, Kind: "rupture", Label: release,
				X: center.X, Z: center.Z, Radius: radius,
			})
		}
		var previous uint8
		if spec.RepeatWound && !echo {
			previous, e.ExposedLast = e.ExposedLast, 0
		}
		snare := f.kiteSnare(e)
		parcel := 0
		if e.ID == soundTax && !echo {
			if k := f.parcelReady(); k > 0 && k <= 2 && cast == f.secondToll.sound.Phases[k-1].Name {
				parcel = k
			}
		}
		usedParcel := false
		cuffWearer := -1
		caught, exposed, damage := 0, 0, 0
		var drained float64
		dodged, blocked := e.Marked, uint8(0)
		emptyDrum := e.ID == choirKeeper && e.DrumCracked && e.Marked == 0 && rebound
		towHero := e.TowHero
		lessonGuard := e.LessonGuard
		e.endWindup()
		e.Status = "Attacking"
		for j := range f.Progress.Size {
			if f.insideImpact(j, center, radius) {
				caught++
				dodged &^= 1 << j
				if f.guarded(j) {
					blocked |= 1 << j
				} else {
					exposed++
				}
				if !echo && blocked&(1<<j) == 0 {
					id := f.Lineup[j]
					if spec.RepeatWound {
						e.ExposedLast |= 1 << j
					}
					if previous&(1<<j) != 0 {
						f.Cooldowns["deep:"+id] = f.rules.Resonance.RepeatSeconds
						f.Cooldowns["wound:"+id] = f.rules.Resonance.RepeatSeconds
					} else if wounding && parcel == 2 {
						usedParcel = true
					} else if wounding && f.braidGuards(e.ID, id) {
						cuffWearer = j
						f.questItem(braidCaught, 1)
					} else if wounding {
						f.Cooldowns["wound:"+id] = max(f.Cooldowns["deep:"+id], f.rules.Resonance.WoundSeconds)
					}
				}
				hp := f.Progress.HP[j]
				depth := radius - f.Members[j].dist(center)
				defeated := f.applyHit(e, j, spec.Power+e.Level+phase.Power+bonusPower, true, cast, depth)
				if opening && e.ID == leatMatron && f.pitchAtRisk() && (defeated || hp > f.Progress.HP[j]) {
					f.Marks[leatSmoke] = 1
					f.dirty = true
					if !defeated {
						f.Progress.Message = fmt.Sprintf(f.secondToll.coal.Spill.Rescue.Trail.Hit, f.impactName(j))
					}
				}
				if defeated {
					if opening && f.coolingLine(e.ID) {
						f.Marks[coalHeader] = 3
						f.dirty = true
					}
					if usedParcel {
						f.questItem(parcelSpent, 1)
					}
					return
				}
				if opening && bellThief(e.ID) {
					f.bellCatch(j, blocked&(1<<j) != 0, hp > f.Progress.HP[j])
				}
				if levy.Mana > 0 && (snare || blocked&(1<<j) == 0 && hp > f.Progress.HP[j]) {
					if e.ID == pressScribe && f.Marks[inkWash] != 0 {
						delete(f.Marks, inkWash)
						f.dirty = true
						levy.Mana = 0
						f.Progress.Message = f.secondToll.sound.Press.Bait.Washed
					}
					if parcel == 1 && f.Mana[j] > 0 {
						usedParcel = true
						levy.Mana = 0
					}
					loss := min(float64(levy.Mana), f.Mana[j])
					f.Mana[j] -= loss
					drained += loss
				}
				loss := hp - f.Progress.HP[j]
				damage += loss
				f.tideImpact(e, cast, j, loss)
			}
		}
		if cuffWearer >= 0 {
			f.Progress.Message = fmt.Sprintf(f.secondToll.coal.Meadow.Braid.Caught, f.hero(f.Lineup[cuffWearer]).Name)
		}
		if usedParcel {
			f.triggerParcel(parcel)
		}
		f.lessonImpact(e, cast, lessonGuard, blocked, dodged)
		if f.drills != nil {
			f.duskImpact(e, dodged, blocked)
			f.rescueImpact(e, dodged)
		}
		if e.Trial != nil {
			f.homelandElites[e.ID].impact(f, e, center)
			return
		}
		if crowdDrain || levy.Warning != "" && strings.HasSuffix(f.Progress.Message, levy.Warning) {
			switch {
			case caught == 0:
				f.Progress.Message = cast + " • Party clear"
			case drained > 0:
				f.Progress.Message = fmt.Sprintf("%s • %.0f mana lost", cast, drained)
			case levy.Mana > 0 && blocked != 0 && !snare:
				f.Progress.Message = cast + " • Drain blocked"
			default:
				f.Progress.Message = fmt.Sprintf("%s • %d hit", cast, caught)
			}
		}
		if e.ID == f.reprise.Boss {
			for _, w := range f.reprise.Routes {
				if strings.HasSuffix(f.Progress.Message, w.Warning) {
					f.Progress.Message = cast + " • Party clear"
					if caught > 0 {
						f.Progress.Message = fmt.Sprintf("%s • %d hit", cast, caught)
					}
					break
				}
			}
		}
		if followUp && e.ID == choirThief {
			f.resolveThiefLens(nil)
		}
		if opening && e.ID == mintCutter && exposed > 0 && f.Progress.Size > 1 && f.Marks[mintSnag] == 0 {
			f.questItem(mintSnag, 1)
			f.Progress.Message = f.secondToll.mint.Jam.Caught
		}
		f.mintImpact(e, cast, exposed)
		if e.ID == underBoss {
			f.undertowImpact(cast, exposed)
		}
		f.sowImpact(e, cast, center, caught)
		if e.ID == choirKeeper && f.rescueNote(e, cast, center, radius, caught) {
			return
		}
		f.wellImpact(e, cast, caught)
		if e.ID == oarHauler && opening {
			f.oarImpact(e, caught == 0 && center.dist(f.place(e.Muster).point) <= radius)
		}
		if caught == 0 && dodged != 0 {
			for j := range f.Progress.Size {
				if dodged&(1<<j) != 0 && f.Progress.HP[j] > 0 {
					f.carvingOpening(e, cast, "dodge")
					f.answerGuardian(e, cast, "dodge")
					f.courtObjection(e, cast)
					break
				}
			}
		}
		f.triggerTrinkets(dodged, blocked)
		f.triggerGrip(gripSlip, dodged)
		if e.ID == pitchStoker && followUp {
			f.fallingCoals(center, radius, exposed)
		}
		if e.ID == boilerLouse && f.Marks[pressureGrate] == grateHot && p.Trap != nil && cast == p.Trap.Opener.Name {
			f.flashSteam(e, p.Trap, pos, exposed)
			return
		}
		if wireStop(e.ID) != 0 && f.wireImpact(e, p, cast, caught) {
			return
		}
		if feeding {
			f.finishRigFeed(e, p, feed, center, exposed)
			return
		}
		if e.ID == mintSeizer && p.Trap != nil && cast == p.Trap.FollowUp.Name && f.ventMint(e) {
			return
		}
		if shelterBit(e.ID) != 0 && opening && f.coalwingImpact(center, radius) {
			return
		}
		if e.ID == stingingFry && p.Trap != nil && cast == p.Trap.Opener.Name {
			if caught > 0 || p.Trap.counterReady(e, f.Progress.HP) {
				f.schoolRush(e, p.Trap, center)
			} else if dodged != 0 {
				e.Stun = f.secondToll.shoals.Lightship.School.Recovery
				e.Status = "Stunned"
			}
			return
		}
		if opening && (e.ID == cutterID || e.ID == cageID || e.ID == inkID) && f.pressSpill(e, exposed) {
			return
		}
		if opening && e.ID == sowWire && f.crossfireShot(e) {
			return
		}
		if opening && e.ID == wreckHound && !e.BraceSpent {
			s := &f.secondToll.shoals.Hawser.Snap
			if f.impactCount(center, s.Radius) > 1 {
				e.BraceSpent = true
				f.markCast(e, s.Name, s.Windup, s.Radius, center)
				return
			}
		}
		if opening && f.coolingLine(e.ID) && (caught != 0 || dodged == 0) {
			f.dischargeTank(false)
		}
		if opening && e.ID == craneGuard && f.returnCraneHook(e, p.FollowUp) {
			return
		}
		if opening && e.ID == yardKiteID && p.FollowUp != nil {
			if j := f.kilnLimeTarget(e); j >= 0 {
				s := p.FollowUp
				f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[j])
				return
			}
		}
		if opening && e.ID == shaleSlug && p.FollowUp != nil {
			if j, _ := f.pannierTarget(e, p.Opener); j >= 0 {
				s := p.FollowUp
				f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[j])
				return
			}
		}
		if followUp && f.eastWatch(e) && !e.BraceSpent {
			e.BraceSpent = true
			s := p.Opener
			f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[f.threatTarget(e, 0)])
			return
		}
		ranged := opening && p.Opener.VolleyBeyond > 0
		if ranged && !(e.BraceSpent && f.eastWatch(e)) {
			if e.ID == pitchStoker && exposed > 0 {
				s := p.FollowUp
				f.markCast(e, s.Name, s.Windup, s.Radius, f.steamAim(e, pos))
				return
			}
			if j := f.volleyTarget(e, p.Opener); j >= 0 {
				s := p.FollowUp
				f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[j])
				return
			}
		}
		if opening && e.ID == chainHound && f.catchChain(e, center, caught, blocked, dodged) {
			return
		}
		closeSling := opening && e.ID == eastSlinger && f.craneSide(e.ID) != 0 && f.impactCount(e.point, p.Opener.VolleyBeyond) > 0
		if opening && caught == 0 && dodged != 0 {
			e.Stun = p.Opener.Recovery
			if d := f.drillTargets[e.ID]; d != nil && d.Class == "frost" && d.Steps[1].ID == e.ID {
				if q, i := f.drillQuest(d); i >= 0 && i == f.Leader {
					e.Drill = "slip:" + q.ID
					f.Cooldowns[q.Event+":slip"] = e.Stun
				}
			}
			if p.Opener.NextAttack > 0 {
				e.Timer = max(0, e.Timer-e.Stun)
			}
			e.Status = "Stunned"
			f.Progress.Message = cast + " dodged • Strike back!"
			if (e.ID == shaleSlug || e.ID == bankOoze) && f.Marks[bellCharge] == wireStop(e.ID) {
				f.Progress.Message = f.secondToll.shoals.Echo.Wire.Live
			}
			if e.ID == choirKeeper {
				f.catchBell(e)
			}
			if e.ID == yardClinker {
				f.dropBallast(e, p.FollowUp, center, radius, true)
			}
			if f.coolingLine(e.ID) {
				f.dischargeTank(true)
			}
			if e.ID == westMastiff || closeSling {
				f.catchCraneLine(e)
			}
		} else if closeSling {
			f.catchCraneLine(e)
		} else if opening && e.ID == yardClinker {
			if exposed > 0 {
				f.dropBallast(e, p.FollowUp, center, radius, false)
			}
		} else if s := p.nextStrike(cast, exposed); s != nil && !ranged && (exposed > 0 || opening && p.Opener.FollowOnBlock && blocked != 0) {
			if p.Trap != nil && p.Trap.CounterOnBrace {
				center = f.counterCenter(e, p.Trap, center)
				e.BraceSpent = true
			}
			if e.ID == worksCrawler {
				f.reflectShutter(e, center, radius, s)
			} else {
				f.markCast(e, s.Name, s.Windup, s.Radius, center)
			}
		} else if native != nil {
			f.finishNative(e, native, cast, caught, damage)
		} else if e.ID == lightCaptain && echo && towHero != "" && cast == f.secondToll.shoals.Lightship.Winch.Strike {
			f.finishWheelBrace(e, towHero, exposed)
		} else if e.ID == lightCaptain && rebound && f.winchPull(e, cast, center, radius, exposed, false) {
			return
		} else if rebound && (exposed > 0 || emptyDrum) {
			f.aftershock(e, center)
			if e.ID == choirKeeper {
				e.Cast = f.secondToll.coal.Choir.Phases[2].Rebound
				f.Progress.Message = f.secondToll.coal.Choir.Striker.Slate
			}
		} else if !echo && ((resonant && caught >= 2) || (resonateOnHit && exposed >= 2)) {
			if e.ID == choirKeeper && f.Marks[choirCall] == pipeDamped && cast == f.secondToll.coal.Choir.Phases[1].Name {
				return
			}
			f.aftershock(e, e.point)
			if usedParcel {
				f.Progress.Message += " · " + f.secondToll.works.Parcel.Spent[parcel-1]
			}
			if drained > 0 {
				f.Progress.Message += fmt.Sprintf(" • %.0f mana lost", drained)
			}
		} else if !echo && caught > 0 && e.Kind == f.court.Throne.Enemy && cast == f.court.Collar.Trigger {
			c := f.court.Collar
			f.markCast(e, c.Name, c.Windup, radius, center)
			f.Progress.Message = c.Warning
		}
		return
	} else {
		if e.ID == sowWire && f.slingShot(e, pos) {
			return
		}
		e.Timer -= dt
		if e.Hits == 0 && e.Timer > 0 && (strings.HasPrefix(e.ID, "load_") || f.delayedMusterPatrol(e)) {
			e.Status = "Aiming"
			return
		}
		if e.Hits == 0 && (e.ID == "ropewalk_left" || e.ID == "ropewalk_right") {
			if e.Timer > 0 {
				e.Status = "Aiming"
				return
			}
			pos = f.anchor()
		}
		if f.bellAttack(e) {
			return
		}
		if f.rescuing(e) && e.Timer <= 0 && f.mesh.clear(e.point, pos) {
			e.Hits = 2
			phase.Levy.Warning = f.rescueWarning(e)
			f.markLevy(e, phase, victim)
			return
		}
		if e.ID == lightCaptain && e.Phase > 1 && e.Hits == 1 && e.Timer <= 0 && f.mesh.clear(e.point, pos) {
			e.Hits = phase.Frequency + 1
			f.markLevy(e, spec.Phases[0], victim)
			return
		}
		if e.ID == cisternBoss && e.Hits == 0 && e.Timer <= 0 && e.dist(pos) <= phase.Pursuit && f.mesh.clear(e.point, pos) {
			e.Hits = 2
			f.markLevy(e, phase, victim)
			return
		}
		if shelterBit(e.ID) != 0 && e.Timer <= 0 && e.Hits != 2 && p.Opener != nil {
			s := p.Opener
			e.Hits = 2
			f.markCast(e, s.Name, s.Windup, s.Radius, f.anchor())
			return
		}
		if e.ID == flagGunner && f.fireFlagShot(e, p) {
			return
		}
		if e.ID == namesFlame && f.lastTorch(e, p) {
			return
		}
		if e.ID == loftCollector && f.collectorAim(e, p) {
			return
		}
		if e.Hits == 0 && f.lessonSparks(e, pos) {
			return
		}
		if e.Hits == 0 && e.Muster != "" && p.Opener != nil && p.Opener.MusterVolley != "" {
			pos = f.anchor()
		}
		if s := p.Opener; s != nil && e.Hits == 0 && e.dist(pos) <= s.Reach && f.mesh.clear(e.point, pos) {
			if f.Progress.Size > 1 && f.catchCoils(e) {
				return
			}
			e.Hits = 2
			if (e.ID == westMastiff || e.ID == eastSlinger) && f.catchSightWedge(e, s) {
				return
			}
			if wireStop(e.ID) > 1 && f.startWire(e) {
				return
			}
			aim := p.openingTarget(e.point, pos)
			if e.ID == lightThief || e.ID == westMastiff {
				aim = f.sailAim(e, aim)
			}
			f.markOpeningCast(e, s.Name, s.Windup, s.Radius, aim)
			return
		}
		if e.Hits == 0 && p.Trap != nil && f.Hunting[e.ID] == 0 && f.mesh.clear(e.point, pos) {
			e.Hits = 2
			s := p.Trap.Opener
			aim := p.openingTarget(e.point, pos)
			if e.ID == boilerLouse && f.Marks[pressureGrate] == grateHot {
				aim = f.steamAim(e, pos)
			}
			f.markCast(e, s.Name, s.Windup, s.Radius, aim)
			return
		}
		if !e.BraceSpent && e.Hits > 0 && p.FollowUp != nil && f.startRigFeed(e, p, pos) {
			return
		}
		if trap := p.Trap; (trap.counterReady(e, f.Progress.HP) || e.ID == mintSeizer && f.pressureReturn(e, trap)) && f.Hunting[e.ID] == 0 && f.mesh.clear(e.point, pos) {
			if e.ID == stingingFry {
				f.schoolRush(e, trap, pos)
				return
			}
			e.BraceSpent = true
			s := trap.FollowUp
			f.markCast(e, s.Name, s.Windup, s.Radius, f.counterCenter(e, trap, pos))
			return
		}
		if e.Hits == 0 && (native != nil || p.storyGuardian && f.Home != nil) {
			reach, warning := spec.Aggro, e.Name+" • "+f.rules.Origin.Warning
			if native != nil {
				reach, warning = native.Reach, native.habitat.Warning
			}
			if e.dist(pos) <= reach && f.mesh.clear(e.point, pos) {
				e.Hits = 2
				f.markOpeningCast(e, phase.Name, phase.Windup, phase.Radius, pos)
				f.Progress.Message = warning
				return
			}
		}
		// A shooter holds its ground once it has a clear shot. A melee
		// party member can still close and pin it in place.
		reach := max(foeMeleeReach, spec.Reach)
		if phase.Pursuit > 0 && phase.Levy.Aim == "self" && (e.Hits-1)%phase.Frequency == 0 {
			reach = min(reach, phase.Radius)
		}
		distance := e.dist(pos)
		visible := f.mesh.clear(e.point, pos)
		if distance > reach || !visible {
			if visible && phase.Levy.Aim != "self" && distance <= phase.Pursuit && e.Timer <= 0 && e.Bind <= 0 {
				e.Hits = 2
				if phase.Levy.Aim != "" {
					f.markLevy(e, phase, victim)
					return
				}
				f.markCast(e, phase.Name, phase.Windup, phase.Radius, f.windupPoint(e, phase.Name, pos))
				return
			}
			if e.Bind > 0 {
				e.Status = "Rooted"
				return
			}
			e.Status = "Pursuing"
			if visible && spec.Projectile != "" {
				// Stop just inside range to avoid rounding at the boundary.
				e.point = e.toward(pos, min(spec.Speed*dt, distance-reach+.01))
			} else {
				e.point = f.mesh.approach(e.point, pos, spec.Speed*dt)
			}
			return
		}
		e.Status = "Attacking"
		if e.Timer > 0 {
			return
		}
		e.Hits++
		if (e.Hits-2)%phase.Frequency == 0 {
			if phase.Levy.Aim != "" {
				f.markLevy(e, phase, victim)
				return
			}
			if phase.Bell != "" && e.ID == f.reprise.Boss {
				for _, w := range f.reprise.Routes {
					if w.Bell == phase.Bell {
						f.markPeal(e, w, phase.Name, phase.Windup, phase.Radius)
						return
					}
				}
			}
			if resonant {
				f.Progress.Message = f.rules.Resonance.Warning
			}
			f.markCast(e, phase.Name, phase.Windup, phase.Radius, f.windupPoint(e, phase.Name, pos))
			return
		}
	}
	e.Timer = phase.Interval
	f.hurt(e, victim, spec.Power+e.Level+phase.Power+bonusPower, false)
}

// Record who was in the original warning. Swapping control never changes
// the wearer's party slot. Interrupts cancel the mark with the cast.
func (f *fieldSession) counterCenter(e *foeState, trap *patrolTrap, original point) point {
	if trap.RearReach == 0 || f.Progress.Size < 2 {
		return original
	}
	center, distance := original, trap.FollowUp.Radius
	for i := range f.Progress.Size {
		if e.Threat[i] <= 0 || !f.insideImpact(i, e.point, trap.RearReach) {
			continue
		}
		if d := e.dist(f.Members[i]); d > distance {
			center, distance = f.Members[i], d
		}
	}
	return center
}

func (f *fieldSession) markCast(e *foeState, name string, duration, radius float64, center point) {
	e.Marked = 0
	for i := range f.Progress.Size {
		if f.insideImpact(i, center, radius) {
			e.Marked |= 1 << i
		}
	}
	e.fieldCast = fieldCast{name, duration, duration}
	e.AOEX, e.AOEZ, e.Radius = center.X, center.Z, radius
	e.Status = "Casting"
}

func (f *fieldSession) stopCast(e *foeState) string {
	var stopped string
	if e.Remaining > 0 {
		stopped = e.Cast
		if wireStop(e.ID) > 0 && stopped == f.secondToll.shoals.Echo.Wire.Strike.Name {
			f.groundWire()
		}
		if e.ID == mintSeizer {
			f.rakeStopped(e)
		}
		if f.coolingLine(e.ID) {
			if i, live := f.liveFoe(e.ID); live == e {
				if op := f.currentPatrol(i).Opener; op != nil && stopped == op.Name {
					f.dischargeTank(true)
				}
			}
		}
		f.tollInterrupt(e)
		if e.ID == oarHauler {
			f.oarImpact(e, true)
		}
		if e.ID == underBoss {
			f.underBrake(e)
		}
		if f.rescuing(e) && stopped == f.secondToll.coal.Choir.Phases[e.CrewBeat].Name {
			e.CrewPatient = 0
			e.CrewBeat++
			if e.CrewBeat == 3 {
				f.Progress.Message = f.secondToll.coal.Choir.Rescue.Clear
			}
		}
		if e.ID == lightCaptain {
			f.winchPull(e, stopped, point{e.AOEX, e.AOEZ}, e.Radius, 0, true)
		}
		if trap := f.bracedTraps[e.ID]; trap != nil && stopped == trap.Opener.Name && strings.HasPrefix(e.ID, "load_") {
			e.BraceSpent = true
		}
		for _, phase := range f.combatSpec(e.fieldEnemy).Phases {
			warning := phase.Levy.Warning
			if phase.Name == stopped && warning != "" && (f.Progress.Message == warning || strings.HasSuffix(f.Progress.Message, " • "+warning)) {
				f.Progress.Message = "Interrupted • " + stopped
				break
			}
		}
		if !e.Aftershock {
			e.ExposedLast = 0
		}
		f.carvingOpening(e, e.Cast, "interrupt")
		f.answerGuardian(e, e.Cast, "interrupt")
		f.courtObjection(e, e.Cast)
	}
	e.endWindup()
	return stopped
}

func (e *foeState) endWindup() {
	e.TowHero = ""
	e.LessonGuard = ""
	e.Aftershock = false
	e.Marked = 0
	e.fieldCast = fieldCast{}
	e.AOEX, e.AOEZ, e.Radius = 0, 0, 0
}

// hurt returns true on party defeat so an area strike cannot hit the
// newly restored company after a recall.
func (f *fieldSession) hurt(e *foeState, victim, power int, heavy bool) bool {
	return f.hurtBy(e, victim, power, heavy, "")
}

func (f *fieldSession) hurtBy(e *foeState, victim, power int, heavy bool, cast string) bool {
	return f.applyHit(e, victim, power, heavy, cast, -1)
}

const armorPerAbsorb = 3

func normalAbsorb(armor int) int {
	return armor / armorPerAbsorb
}

func (f *fieldSession) incomingDamage(e *foeState, victim, power int, heavy, guarded bool) int {
	balance := f.talentBalance(victim)
	return f.hitValue(e, victim, f.Progress.HP[victim], power, heavy, guarded, f.Cooldowns["curse:"+f.Lineup[victim]] > 0, &balance)
}

func (f *fieldSession) hitValue(e *foeState, victim, hp, power int, heavy, guarded, cursed bool, balance *talentFractions) int {
	return f.hitAt(e, victim, hp, power, heavy, guarded, cursed, balance, 0)
}
func (f *fieldSession) hitAt(e *foeState, victim, hp, power int, heavy, guarded, cursed bool, balance *talentFractions, elapsed float64) int {
	m := f.member(f.Progress, victim)
	_, armor, _, _, ward := f.memberBonuses(victim)
	if f.Visiting == "" && strings.HasPrefix(e.ID, "origin_") && !f.Contract.owns(e.ID) && f.Hunting[e.ID] == 0 {
		power = max(f.rules.Origin.MinimumPower[e.Level-1], int(float64(power)*f.rules.Origin.Damage[e.Level-1]))
	}
	absorb := normalAbsorb(m.ArmorAbsorb + armor)
	cover := f.crewCover(e, victim)
	if heavy && e.ID == loftCollector && f.Marks[secondCut] == 2 && f.clothWearer() == victim {
		cover += f.secondToll.shoals.Lightship.Cutter.Cover
	}
	amount := max(1, power-absorb-cover)
	if heavy {
		amount *= 2
		if e.Level >= 3 && !guarded {
			amount = max(2, 2*(power-cover)-absorb)
		}
		amount -= (amount*ward + 50) / 100
	}
	if guarded {
		amount = max(1, amount/4)
		if left := f.Cooldowns[cutGlass]; left > elapsed+impactTolerance {
			if d := f.drills["barrier"]; d != nil {
				amount = max(1, (amount*(100-d.Percent)+50)/100)
			}
		}
	}
	if cursed {
		amount += (amount + 2) / 5
	}
	return f.mitigate(victim, hp, amount, heavy, guarded, balance)
}

const afflictionDuration = 12

func (f *fieldSession) inflictedBy(e *foeState, guarded bool) string {
	if e.Level < 4 || guarded || f.Contract.owns(e.ID) {
		return ""
	}
	return f.afflictions[e.Kind]
}

func (f *fieldSession) stopAffliction(kind string, e *foeState, cast string, victim int) bool {
	switch kind {
	case "curse":
		return f.stopCurse(victim)
	case "poison":
		return f.stopCondense(e.ID, cast, victim)
	}
	return false
}

func (f *fieldSession) applyHit(e *foeState, victim, power int, heavy bool, cast string, depth float64) bool {
	incoming := f.hitValue(e, victim, f.Progress.HP[victim], power, heavy, f.guarded(victim), f.Cooldowns["curse:"+f.Lineup[victim]] > 0, nil)
	amount := f.absorbIntercede(victim, incoming)
	absorbed := incoming - amount
	if amount > 0 && f.Marks[loomQuality] > 0 && len(f.rules.Levels) >= 20 {
		amount = f.clothHit(e, victim, amount)
	}
	if incoming == 0 {
		absorbed = 1
	}
	amount = min(amount, f.Progress.HP[victim])
	f.Progress.HP[victim] -= amount
	if victim == tank && f.Progress.HP[victim] == 0 {
		f.Dusk = nil
	}
	if heavy && amount > 0 && f.Progress.HP[victim] > 0 && f.Cooldowns["wound:"+f.Lineup[victim]] <= 0 {
		if kind := f.inflictedBy(e, f.guarded(victim)); kind != "" {
			key := kind + ":" + f.Lineup[victim]
			if f.Cooldowns[key] <= 0 && !f.stopAffliction(kind, e, cast, victim) {
				f.Cooldowns[key] = afflictionDuration
			}
		}
	}
	if amount > 0 && f.supply.Cast != "" && (f.supply.hero == f.Lineup[victim] || f.supply.recipient == f.Lineup[victim]) {
		f.stopSupply()
	}
	if f.rallying && victim == f.Leader && heavy && amount > 0 && !f.guarded(victim) {
		f.cancelHelp()
		f.Progress.Message = "Heavy hit interrupted Rally."
	}
	if f.graveyards && amount > 0 {
		copy(f.recentHits[:], f.recentHits[1:])
		hit := recoveryHit{
			EnemyHP: e.HP, EnemyMaxHP: e.MaxHP,
			at: f.Elapsed, source: e.ID, Enemy: e.Name, Hero: f.hero(f.Lineup[victim]).Name, Cast: cast, Damage: amount,
		}
		if depth >= 0 {
			hit.Impact = &recoveryImpact{Inside: depth, Guarded: f.guarded(victim)}
		}
		f.recentHits[len(f.recentHits)-1] = hit
	}
	if f.Progress.HP[victim] == 0 {
		delete(f.Cooldowns, duetWindow)
		f.clearWound(f.Lineup[victim])
		for i := range f.Foes {
			f.Foes[i].ExposedLast &^= 1 << victim
		}
		delete(f.Cooldowns, f.rhythmKey(victim))
		f.Support[victim] = supportCast{}
		if f.manualCaster() == victim {
			f.Casting = fieldCast{}
			f.CastID, f.CastTarget = "", ""
		}
	}
	if e.Kind == "archivist" && e.Phase >= 2 && heavy && cast != f.rules.Foes[e.Kind].Cast {
		drained := min(amount, e.MaxHP-e.HP)
		e.HP += drained
		if drained > 0 {
			f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Amount: -drained, Kind: "mend", DrainedFrom: strconv.Itoa(victim)})
		}
	}
	impact := fieldEvent{Actor: e.ID, Target: strconv.Itoa(victim), Amount: amount, Absorbed: absorbed, Kind: "hit"}
	if !heavy {
		impact.Projectile = f.basicSpec(e.fieldEnemy).Projectile
		impact.Melee = impact.Projectile == ""
		if !impact.Melee && amount > 0 && e.Chasing && f.Progress.HP[victim] > 0 && victim == f.roleIndex(tank) && e.dist(f.Members[victim]) > f.attackReach(victim) {
			e.Threat[victim] += float64(power)
		}
	}
	f.events = append(f.events, impact)
	if amount > 0 {
		f.ripple(victim)
	}
	if f.Progress.HP[f.Leader] > 0 {
		return false
	}
	for j := range f.Progress.Size {
		if f.Progress.HP[j] > 0 {
			f.transferLeadership(j)
			f.path = nil
			f.pending = ""
			f.engaging = ""
			return false
		}
	}
	if f.Marks[flashStage] > 0 {
		f.breakFlash()
	}
	if f.nightRolling() {
		f.abortNight()
	}
	if f.fall() {
		return true
	}
	f.recall()
	f.Progress.Message = "Defeated • Recovered at camp."
	return true
}

const healerAttackInterval = 1.4

func (f *fieldSession) attackSpeed(i, haste int, boosted bool) float64 {
	speed := 1.0
	if boosted {
		speed = 1.6
	}
	return speed + (f.talent(i, "tempo") + float64(haste)/100)
}

func healThreshold(profile tacticProfile, useProfile bool) int {
	if useProfile {
		return profile.Heal
	}
	return 100
}

func (f *fieldSession) automaticPatient(i int, target *foeState, threshold int) int {
	if f.Mana[i] < basicHealMana || !f.prioritizeHeal(i, target, target != nil) {
		return -1
	}
	return f.basicHealPatient(i, f.heroLevel(f.Lineup[i]), threshold)
}

func (f *fieldSession) closestPursuer() *foeState {
	var closest *foeState
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing && (closest == nil || e.dist(f.anchor()) < closest.dist(f.anchor())) {
			closest = e
		}
	}
	return closest
}

func (f *fieldSession) releaseLostCasts() {
	if f.Casting.Remaining > 0 && f.tacticSkill(f.CastID).Range > 0 {
		if owner := f.manualCaster(); owner < 0 || owner >= f.Progress.Size || f.foe(f.CastTarget) == nil {
			f.Casting = fieldCast{}
			f.CastID, f.CastTarget = "", ""
			f.dirty = true
		}
	}
	for i := range f.Support {
		cast := &f.Support[i]
		if cast.Remaining <= 0 || f.tacticSkill(cast.ID).Range <= 0 {
			continue
		}
		if i >= f.Progress.Size || cast.Owner != f.Lineup[i] || f.foe(cast.Target) == nil {
			*cast = supportCast{}
			f.decisions[i] = ""
			f.dirty = true
		}
	}
}

func (f *fieldSession) advanceManualCasts(dt float64) {
	if f.Casting.Remaining > 0 {
		f.Casting.Remaining -= dt
		if f.Casting.Remaining <= impactTolerance {
			f.finishCast()
		}
	}
	for i, cast := range f.Support {
		if cast.Manual && cast.Remaining > 0 {
			f.advanceSupport(i, dt)
		}
	}
}

func (f *fieldSession) fight(dt float64) {
	f.checkCargoDefense()
	f.checkRopeDefense()
	if f.departed() {
		return
	}
	if r := f.Afterlife; r != nil {
		r.Remaining -= dt
		if r.Remaining <= 0 {
			f.Afterlife = nil
			if f.Progress.Message == weaknessMessage {
				f.Progress.Message = "Graveyard weakness has faded."
			}
			f.dirty = true
		}
	}
	if f.detourHost != "" && f.readingGrovewalkLift() {
		f.Refill[f.grovewalk.Pin.Site] += dt
	}
	if f.detourHost != "" && f.readingCoalBrake() {
		f.Marks[coalEmber] += int(math.Round((f.Elapsed+dt)*1000)) - int(math.Round(f.Elapsed*1000))
	}
	f.Elapsed += dt
	f.advanceMartens()
	f.tickChoir()
	f.Haste -= dt
	if f.Haste <= impactTolerance {
		f.Haste = 0
	}
	f.emberTick(dt)
	f.tideTick(dt)
	if f.Progress.Picked && f.Refill["mint"] > 0 && f.Elapsed >= f.Refill["mint"] {
		f.Progress.Picked = false
	}
	f.Shield = max(0, f.Shield-dt)
	paused := min(dt, f.healingPause())
	var restricted, basePause [enemyID]float64
	for i := range f.Progress.Size {
		basePause[i] = min(dt, f.partyHealingPause(i))
		restricted[i] = min(dt, f.Cooldowns["mana:"+f.Lineup[i]])
	}
	f.tickCooldowns(dt)
	if f.drills != nil {
		f.greenTick(dt)
	}
	if f.Dusk != nil {
		f.duskTick(dt)
	}
	if f.ReturningGrace > 0 {
		f.ReturningGrace -= dt
		if f.ReturningGrace <= 1e-9 {
			f.endGrace()
		}
		return
	}
	var ordered [enemyID]bool
	for i, cast := range f.Support {
		ordered[i] = cast.Manual && cast.Remaining > 0
	}
	previousLeader := f.Leader
	var slots []int
	for i := range f.Foes {
		e := &f.Foes[i]
		if liveBlast(e) && !e.Returning && e.Remaining <= dt+impactTolerance {
			slots = append(slots, i)
		}
	}
	order := slots
	if len(slots) > 1 {
		order = slices.Clone(slots)
		slices.SortStableFunc(order, func(a, b int) int {
			return cmp.Compare(f.Foes[a].Remaining, f.Foes[b].Remaining)
		})
	}
	advanced := 0.
	advanceUntilImpact := func() {
		until := dt
		if len(order) > 0 {
			until = min(dt, f.Foes[order[0]].Remaining)
		}
		if until > advanced {
			f.advanceManualCasts(until - advanced)
			advanced = until
		}
	}
	advanceUntilImpact()
	for i := range f.Foes {
		impact := len(order) > 0 && i == slots[0]
		if impact {
			i = order[0]
			slots, order = slots[1:], order[1:]
		}
		before := f.Foes[i].point
		f.advanceFoe(i, dt)
		f.Foes[i].Moved = before != f.Foes[i].point
		if f.departed() {
			return
		}
		if impact {
			advanceUntilImpact()
		}
	}
	if f.Marks[nightEvent] != 0 {
		f.advanceNight()
	}
	if f.Marks[petitionWatch] != 0 {
		f.checkPetitionWatch()
	}
	if f.Marks[wickWatch]&3 != 0 || f.Marks[lampRoad] == lampEast && f.Marks[wickWatch] == 0 {
		f.checkLampWatch()
	}
	if f.Marks[canvasBait] != 0 || f.Marks[canvasWatch] != 0 {
		f.chaseFlag()
	}
	if f.Marks[craneAttack] != 0 {
		f.checkCraneLine()
	}
	if f.Marks[lighterMark]&lighterBoth != 0 {
		f.checkLighterLine()
	}
	if f.Marks[strikerWave] != 0 {
		f.checkScavengers()
	}
	f.advanceHelmWatch()
	if f.Marks[graftPack] != 0 {
		f.watchGraft()
	}
	if f.Marks[shelterWatch] != 0 {
		f.checkShelterWatch()
	}
	if f.Marks[breachWatch] != 0 {
		f.checkBreachWatch()
	}
	if f.Marks[oarWatch] != 0 {
		if e := f.foe(oarHauler); e == nil || !e.Chasing {
			f.oarReset()
		}
	}
	if f.Marks[flagActive] != 0 {
		f.checkFlagWatch()
	}
	if f.Marks[namesWatch] != 0 {
		if e := f.foe(f.holdThreat()); e == nil || !e.Chasing {
			f.resetHoldThreat()
		}
	}
	if f.Marks[loftRun] == loftReady {
		if e := f.foe(loftCollector); e == nil || !e.Chasing {
			f.releaseLoft()
		}
	}
	if f.Marks[flashStage] > 0 {
		f.advanceFlash()
	}
	f.checkTrail()
	closest := f.closestPursuer()
	target := f.foe(f.Target)
	if target == nil || (target.dist(f.anchor()) > engageRange && f.engaging != f.Target) {
		f.Target = ""
		if closest != nil {
			f.Target = closest.ID
		}
		target = closest
	}
	if target == nil || target.Chasing || target.ID != f.Scouting {
		f.Scouting = ""
	}
	if target != nil && !target.Chasing && closest != nil {
		target = closest
	}
	f.decisions = [3]string{}
	f.assistAfterOrders(dt, target, ordered)
	if previousLeader != f.Leader {
		f.transferCast(f.Leader)
	}
	if f.Recovery >= 3 {
		f.Recovery += dt / 4
	} else {
		f.Recovery += dt
	}
	if closest == nil {
		delete(f.Cooldowns, duetWindow)
	}
	if closest != nil {
		f.Recovery = 0
	} else if f.recentHits[2].Damage > 0 {
		f.recentHits = [3]recoveryHit{}
	}
	upperRoad := f.onUpperRoad()
	for i := range f.Progress.Size {
		_, _, regen, haste, _ := f.memberBonuses(i)
		rule := f.rules.ManaRecovery
		gain := dt*(rule.Full+float64(regen)) - basePause[i]*rule.Full
		if closest != nil {
			gain -= paused*(rule.Full+float64(regen)) + max(0, restricted[i]-paused-basePause[i])*(rule.Full-rule.Casting)
		}
		if upperRoad {
			gain = f.rules.RoadRecovery.manaGain(f.Mana[i], gain)
		}
		f.Mana[i] = min(fieldMaxMana, f.Mana[i]+gain)
		speed := f.speedAt(i, haste, 0)
		carry := 0.
		if f.Attack[i] > 0 {
			remaining := f.Attack[i] - dt*speed
			f.Attack[i] = max(0, remaining)
			carry = max(0, -remaining)
		}
		if f.Progress.HP[i] <= 0 || f.Attack[i] > 0 || f.channeling(i) || (i == f.Leader && f.rallying) {
			continue
		}
		role := f.roleOrder(f.Company[i].Role)
		profile, configured := f.activeProfile(i)
		custom := configured && i != f.Leader
		target := f.basicTarget(i, target, profile, custom)
		if role == healer {
			betweenPulls := configured && f.Progress.Size > 1 && (closest == nil || !closest.Chasing && !f.inBattle())
			threshold := healThreshold(profile, custom || betweenPulls)
			if ally := f.automaticPatient(i, target, threshold); ally >= 0 {
				if betweenPulls && f.Mana[i] < float64(profile.Mana+basicHealMana) {
					f.decisions[i] = "Saving mana"
					continue
				}
				level := f.heroLevel(f.Lineup[i])
				f.decisions[i] = "Healing"
				f.directHeal(i, ally, basicHealAmount(level))
				if f.WatchRelay != nil && closest != nil {
					f.relayCover(i)
				}
				f.Attack[i] = 3.2 - carry
				f.spendMana(i, basicHealMana)
				if f.lastStanding(i) {
					f.Cooldowns["solo-mend"] = f.Attack[i] + 1
				}
				f.releaseRhythm(i, nil, ally)
				continue
			}
		}
		if target == nil {
			continue
		}
		hp := target.HP
		switch role {
		case tank:
			f.hit(target, i, f.power(), "attack")
			f.Attack[i] = 1.45
			if cadence := f.rules.Traits[f.hero(f.Lineup[i]).Trait].Interval; cadence > 0 {
				f.Attack[i] = cadence
			}
		case striker:
			strike := f.strikerBasic(i)
			if f.Mana[i] < float64(strike.cost) {
				continue
			}
			f.hit(target, i, strike.damage, strike.kind)
			f.spendMana(i, float64(strike.cost))
			f.Attack[i] = strike.interval
		case healer:
			f.hit(target, i, f.healerStrike(i), "attack")
			f.Attack[i] = healerAttackInterval
			if f.lastStanding(i) && target.HP < hp {
				delete(f.Cooldowns, "solo-mend")
			}
		}
		f.Attack[i] = max(0, f.Attack[i]-carry)
		if target.HP < hp {
			if f.WatchRelay != nil {
				f.relayCover(i)
			}
			f.releaseRhythm(i, target, -1)
		}
	}
	if f.Recovery > 4 {
		f.recoverBetweenFights()
		f.Recovery = 3
	}
}

func (f *fieldSession) awardXP(n int) {
	f.grantXP(n, 0)
}

func personalQuestXP(company, gap, hero, level, base int) int {
	return min(company+gap, questRewardXP(hero, level, base))
}

func (f *fieldSession) questTraining(level, base int) string {
	return f.questTrainingFor(f.questXP(level, base), level, base)
}

func (f *fieldSession) questTrainingFor(company, level, base int) string {
	return f.trainingPreview(f.Lineup[:f.Progress.Size], company, level, base)
}

func (f *fieldSession) trainingPreview(heroes []string, company, level, base int) string {
	if company == base {
		return ""
	}
	var entries []string
	for _, id := range heroes {
		gap := max(0, f.Progress.XP-f.Masteries[id].Training)
		personal := personalQuestXP(company, gap, f.heroLevel(id), level, base)
		if personal != company {
			entries = append(entries, fmt.Sprintf("%s %d XP", f.hero(id).Name, personal))
		}
	}
	return strings.Join(entries, " · ")
}

func (f *fieldSession) awardQuestXP(level, base int) (int, string) {
	training := f.questTraining(level, base)
	n := f.questXP(level, base)
	f.distributeXP(n, base, level, false)
	return n, training
}

func (f *fieldSession) grantXP(base, enemyLevel int) (int, int) {
	n := base
	if enemyLevel > 0 {
		n = killXP(f.activeLevel(), enemyLevel, base)
	}
	return f.distributeXP(n, base, enemyLevel, enemyLevel > 0)
}

func (f *fieldSession) killTraining(id string, hero, level, base, company int) (int, int, int64) {
	gap := max(0, f.Progress.XP-f.Masteries[id].Training)
	personal := min(company+gap, killXP(hero, level, base))
	bonus, remaining := f.restAfterKill(id, personal, 2*company+gap-personal)
	return personal, bonus, remaining
}

func (f *fieldSession) distributeXP(n, base, level int, kill bool) (int, int) {
	if base <= 0 {
		return 0, 0
	}
	s := &f.Progress
	levels := f.heroLevels(f.Lineup, f.Masteries)
	var homeLevels [3]int
	if f.Home != nil {
		homeLevels = f.heroLevels(f.Home.Lineup, f.Masteries)
	}
	reserveLevels := make(map[string]int, len(f.ReserveVitals))
	for id := range f.ReserveVitals {
		reserveLevels[id] = f.heroLevel(id)
	}
	// Spend each hero's own reserve. The shared track receives the largest
	// bonus once, keeping personal training <= lifetime company XP.
	best, earned, rested := 0, 0, 0
	for i, id := range f.Lineup[:s.Size] {
		personal, bonus := n, 0
		if kill {
			track := f.Masteries[id]
			personal, bonus, track.Rested = f.killTraining(id, levels[i], level, base, n)
			f.Masteries[id] = track
			best = max(best, min(n, bonus))
		} else if level > 0 {
			gap := max(0, s.XP-f.Masteries[id].Training)
			personal = personalQuestXP(n, gap, levels[i], level, base)
		}
		if personal == 0 {
			continue
		}
		if i == f.Leader {
			earned, rested = personal, bonus
		}
		f.gainMastery(id, personal+bonus)
		f.trainHero(id, personal+bonus)
	}
	if kill && f.Initiate != "" {
		s.XP = max(s.XP, f.Masteries[f.Initiate].Training)
	} else {
		s.XP += n + best
	}
	f.restedBonus += best
	f.mentorReserves(n)
	for id, previous := range reserveLevels {
		vitals := f.ReserveVitals[id]
		if gained := f.heroLevel(id) - previous; gained > 0 && vitals.HP > 0 {
			vitals.HP += hpPerLevel * gained
			f.ReserveVitals[id] = vitals
		}
	}
	if f.Home != nil {
		for i, hp := range f.Home.HP {
			if hp > 0 {
				f.Home.HP[i] += hpPerLevel * (f.heroLevel(f.Home.Lineup[i]) - homeLevels[i])
			}
		}
	}
	for i := range s.Size {
		if s.HP[i] > 0 {
			s.HP[i] += hpPerLevel * (f.heroLevel(f.Lineup[i]) - levels[i])
		}
	}
	f.dirty = true
	return earned, rested
}

// counterHint decorates a freshly built snapshot. Never change the order
// queue or suggest spending mana after everyone has left the impact area.
func (f *fieldSession) counterHint(skills []fieldSkill) {
	index, e := f.liveFoe(f.Target)
	if e == nil || !f.threatensParty(e) {
		return
	}
	if signal := f.guardianSignal(e, e.Cast); signal != nil && signal.Counter == "dodge" && e.Marked != 0 {
		return
	}
	if f.guardLessonCounter(e, skills) {
		return
	}
	avoidBlock := false
	if index < len(f.world.Patrols) && f.world.Patrols[index].ID == e.ID {
		opener := f.currentPatrol(index).Opener
		avoidBlock = opener != nil && opener.FollowOnBlock && e.Cast == opener.Name
	}
	avoidBlock = avoidBlock || f.rescuing(e)
	freeze, fallback := -1, -1
	heritage := f.rules.Ancestry[f.Lineup[f.Leader]]
	for i, s := range skills {
		if !s.Learned || s.Locked || s.Reason != "" || s.Remaining > 0 {
			continue
		}
		switch s.ID {
		case "spark":
			if s.Upgraded && f.hero(f.Lineup[s.Owner]).Trait == "frost" && e.Remaining > s.Duration+combatStep {
				freeze = i
			}
		case "interrupt":
			skills[i].Counter = true
			return
		case "guard":
			if !avoidBlock && f.guardNeeded(e, s) && f.forecastGuard(e, f.guardDuration(s.Owner), 0).casualties == 0 {
				fallback = i
			}
		case heritage.ID:
			if fallback < 0 && f.heritageCounter(heritage, e, true) {
				if s.ID == "bedrock" || s.ID == "tide" {
					if avoidBlock {
						continue
					}
					heal := 0
					if s.ID == "tide" {
						heal = f.tideBurst(heritage, f.Leader)
					}
					if f.forecastGuard(e, heritage.Seconds, heal).casualties > 0 {
						continue
					}
				}
				fallback = i
			}
		}
	}
	if freeze >= 0 {
		skills[freeze].Counter = true
	} else if fallback >= 0 {
		skills[fallback].Counter = true
	}
}
