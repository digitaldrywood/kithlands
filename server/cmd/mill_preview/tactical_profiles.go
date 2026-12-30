package main

import (
	"math"
	"slices"
)

// An absent profile retains legacy Doctrine behavior. Settings belong to the
// hero, never the position in the company or the current controller.
type profilePair struct {
	Switch string        `json:"switch"`
	Normal tacticProfile `json:"normal"`
	Boss   tacticProfile `json:"boss"`
}

type tacticProfile struct {
	Target    string   `json:"target,omitempty"`
	Base      int      `json:"base"`
	Mana      int      `json:"mana"`
	Heal      int      `json:"heal"`
	Threat    int      `json:"threat"`
	Cooldowns string   `json:"cooldowns"`
	Evade     bool     `json:"evade"`
	Avoid     bool     `json:"avoid"`
	Damage    bool     `json:"damage"`
	Rebuff    bool     `json:"rebuff"`
	Dispel    bool     `json:"dispel"`
	Moves     []string `json:"moves"`
}

func (f *fieldSession) elite(e *foeState) bool {
	spec := f.rules.Foes[e.Kind]
	return e.ID == rushCrown || shelterBit(e.ID) != 0 || flagBit(e.ID) != 0 || e.ID == namesFlame || e.ID == loftCollector || f.homelandElites[e.ID] != nil || f.Hunting[e.ID] > 0 || spec.Boss || len(spec.Phases) > 0 ||
		(f.Rescue.Active && f.frontierStage().Elite && f.frontierStage().Patrol == e.ID) ||
		(f.Contract.owns(e.ID) && f.contractStage().Elite != "")
}

func (f *fieldSession) bossEncounter(e *foeState) bool {
	return f.elite(e) || len(f.combatSpec(e.fieldEnemy).Phases) != 0
}

func (f *fieldSession) bossEngaged() bool {
	for k := range f.Foes {
		e := &f.Foes[k]
		if e.Chasing && e.HP > 0 && !e.Returning && f.bossEncounter(e) {
			return true
		}
	}
	return false
}

func (f *fieldSession) selected(mode string) string {
	switch mode {
	case "auto":
		if f.bossEngaged() {
			return "boss"
		}
		return "normal"
	case "normal", "boss":
		return mode
	}
	return "preset"
}

func (f *fieldSession) profilePair(i int) profilePair {
	return f.ordersFor(f.Lineup[i], f.Company[i].Role)
}

func (f *fieldSession) ordersFor(id, role string) profilePair {
	p, ok := f.Profiles[id]
	if !ok || !f.validPair(role, p) {
		p = f.rules.Profiles[role]
		p.Switch = "preset"
	}
	return p
}

func (f *fieldSession) validPair(role string, p profilePair) bool {
	return f.validProfile(role, p.Normal) && f.validProfile(role, p.Boss)
}

func (f *fieldSession) activeProfile(i int) (tacticProfile, bool) {
	if p, ok := f.Profiles[f.Lineup[i]]; ok && f.validPair(f.Company[i].Role, p) {
		switch f.selected(p.Switch) {
		case "normal":
			return p.Normal, true
		case "boss":
			return p.Boss, true
		}
	}
	return tacticProfile{}, false
}

func (f *fieldSession) moveOptions(role string) []string {
	var options []string
	for _, plan := range f.rules.Tactics[role] {
		for _, m := range plan.Moves {
			if !slices.Contains(options, m.Skill) {
				options = append(options, m.Skill)
			}
		}
	}
	return options
}

// The client can reorder the role's authored moves, never provide costs,
// trigger expressions or a different role's skill.
func (f *fieldSession) profileMove(role string, base int, id string) (tacticMove, bool) {
	plans := f.rules.Tactics[role]
	for _, m := range plans[base].Moves {
		if m.Skill == id {
			return m, true
		}
	}
	for _, p := range plans {
		for _, m := range p.Moves {
			if m.Skill == id {
				return m, true
			}
		}
	}
	return tacticMove{}, false
}

func (f *fieldSession) validProfile(role string, p tacticProfile) bool {
	if p.Base < 0 || p.Base >= len(f.rules.Tactics[role]) || min(p.Mana, p.Heal, p.Threat) < 0 || max(p.Mana, p.Heal, p.Threat) > 100 || p.Moves == nil || len(p.Moves) > len(f.rules.Skills) {
		return false
	}
	switch p.Target {
	case "", "focus", "nearest", "wounded", "caster", "protect":
	default:
		return false
	}
	switch p.Cooldowns {
	case "ready", "boss", "hold", "burst":
	default:
		return false
	}
	for j, id := range p.Moves {
		if _, ok := f.profileMove(role, p.Base, id); !ok || slices.Contains(p.Moves[:j], id) {
			return false
		}
	}
	return true
}

func (f *fieldSession) compileProfile(role string, p tacticProfile) tacticPlan {
	base := f.rules.Tactics[role][p.Base]
	base.Evade = p.Evade
	if role == f.heroes[healer].Role {
		// Select the lowest percentage first, including an ally exactly on
		// the user's threshold. A larger absolute deficit on a healthy tank
		// must not mask a critical ally.
		base.Critical = min(100, p.Heal+1)
	}
	base.Moves = make([]tacticMove, 0, len(p.Moves))
	for _, id := range p.Moves {
		move, _ := f.profileMove(role, p.Base, id)
		if move.Trigger == "injury" || move.Trigger == "threat" {
			move.Threshold = p.Heal
		}
		// Reserve applies to offense. A healer may always dip into emergency mana.
		move.Reserve = 0
		if move.Trigger == "strike" {
			move.Reserve = p.Mana
		}
		base.Moves = append(base.Moves, move)
	}
	return base
}

func (f *fieldSession) updateProfile(i int, o fieldOrder) {
	role := f.Company[i].Role
	pair := f.profilePair(i)
	switch o.Switch {
	case "preset", "normal", "boss", "auto":
		pair.Switch = o.Switch
	case "":
		if o.Mode == "switch" {
			return
		}
	default:
		return
	}
	if o.Mode == "profile" {
		var p tacticProfile
		switch o.Slot {
		case "normal":
			p = f.rules.Profiles[role].Normal
		case "boss":
			p = f.rules.Profiles[role].Boss
		default:
			return
		}
		if o.Profile != nil && o.Plan == nil {
			p = *o.Profile
			if !f.validProfile(role, p) {
				return
			}
			p.Moves = slices.Clone(p.Moves)
		} else if o.Plan != nil && o.Profile == nil {
			if *o.Plan < 0 || *o.Plan >= len(f.rules.Tactics[role]) {
				return
			}
			p.Base = *o.Plan
			base := f.rules.Tactics[role][p.Base]
			p.Evade = base.Evade
			p.Moves = make([]string, 0, len(base.Moves))
			for _, m := range base.Moves {
				p.Moves = append(p.Moves, m.Skill)
				if m.Threshold > 0 {
					p.Heal = m.Threshold
				}
				if m.Trigger == "strike" {
					p.Mana = m.Reserve
				}
			}
		} else {
			return
		}
		if o.Slot == "normal" {
			pair.Normal = p
		} else {
			pair.Boss = p
		}
	}
	if f.Profiles == nil {
		f.Profiles = map[string]profilePair{}
	}
	f.Profiles[f.Lineup[i]] = pair
	f.decisions[i] = ""
	f.dirty = true
}

func (f *fieldSession) transferCast(next int) {
	// Transfer the paid cast to its owner, freeing the new leader's action
	// bar. Never spend the cost again or allow a second cast by the same hero.
	if f.Casting.Remaining > 0 {
		s := f.ability(f.tacticSkill(f.CastID))
		// The action bar also lets a leader order a third hero's spell.
		if s.ID != "" && s.Owner != next && s.Owner < f.Progress.Size && f.Support[s.Owner].Remaining <= 0 {
			f.Support[s.Owner] = supportCast{Manual: true, fieldCast: f.Casting, Owner: f.Lineup[s.Owner], ID: f.CastID, Target: f.CastTarget}
			f.Casting = fieldCast{}
			f.CastID, f.CastTarget = "", ""
		}
	}
}

func (f *fieldSession) restingFormation() bool {
	if f.rider != "" || len(f.posts) > 0 || f.direction != (point{}) || len(f.path) > 0 || f.pending != "" || f.engaging != "" || f.inBattle() {
		return false
	}
	if line := f.handoffLine; line != nil {
		return line.target == "" && line.members == f.Members && line.shape == f.Formation
	}
	side := f.wingAxis()
	for rank := 1; rank < f.Progress.Size; rank++ {
		i := (f.Leader + rank) % f.Progress.Size
		wing := side.mul(float64(2*rank - 3))
		if f.Members[i].dist(f.formationGoal(rank, wing)) > .1 {
			return false
		}
	}
	return true
}

func (f *fieldSession) handoff(next int) {
	resting := f.restingFormation()
	f.transferCast(next)
	f.transferLeadership(next)
	if e := f.formationTarget(); e != nil {
		f.handoffLine = &combatLine{f.Members, f.Formation, e.ID, e.point}
	} else if resting {
		f.handoffLine = &combatLine{members: f.Members, shape: f.Formation}
	}
}

func (f *fieldSession) allAutomatic() bool {
	if f.Progress.Size < 2 {
		return false
	}
	for i := range f.Progress.Size {
		if f.profilePair(i).Switch != "auto" {
			return false
		}
	}
	return true
}

func (f *fieldSession) unconfigured(id string) bool {
	_, preset := f.Doctrine[id]
	_, profile := f.Profiles[id]
	return !preset && !profile
}

func (f *fieldSession) defaultAuto(i int) {
	if f.unconfigured(f.Lineup[i]) {
		f.updateProfile(i, fieldOrder{Mode: "switch", Switch: "auto"})
	}
}

func (f *fieldSession) transferLeadership(next int) {
	f.cancelHelp()
	pursuing := f.engaging == f.Target && f.Progress.HP[f.Leader] > 0
	f.rider = ""
	f.defaultAuto(f.Leader)
	f.Leader = next
	if focus := f.foe(f.Target); focus != nil && !focus.Chasing && !pursuing {
		if f.inBattle() {
			f.Target = ""
			f.selectTarget("next")
		} else {
			f.Scouting = f.Target
		}
	}
	delete(f.posts, f.Lineup[next])
	f.handoffLine = nil
	f.dirty = true
}

func (f *fieldSession) decision(i int) string {
	switch {
	case f.Progress.HP[i] <= 0:
		return "Down"
	case f.Support[i].Remaining > 0:
		return f.Support[i].Cast
	case i == f.Leader:
		return "Direct control"
	case f.decisions[i] != "":
		return f.decisions[i]
	case f.foe(f.Target) == nil:
		return "Following"
	}
	return "Ready"
}

// Compare against the tank's durable threat. A temporary taunt bonus must
// never trick an ally into overtaking the tank when the shield expires.
func (f *fieldSession) threatPercent(i int, e *foeState, extra float64) int {
	best := 0.
	for j := range f.Progress.Size {
		if j == i || !f.threatCandidate(e, j) {
			continue
		}
		score := e.Threat[j]
		if j == f.frontliner() {
			score += tankThreat
		}
		best = max(score, best)
	}
	if best == 0 {
		if e.Threat[i]+extra > 0 {
			return 100
		}
		return 0
	}
	return min(100, int(math.Ceil(100*(e.Threat[i]+extra)/best)))
}

// Project one attack on a copy. This includes equipment, threat talents,
// opening bonuses and target state without drawing aggro or spending mana.
func (f *fieldSession) threatSafe(i int, p tacticProfile, e *foeState, base int, kind string) bool {
	balance := f.talentBalance(i)
	return f.threatSafeWithBalance(i, p, e, base, kind, &balance, 0)
}

func (f *fieldSession) threatSafeWithBalance(i int, p tacticProfile, e *foeState, base int, kind string, balance *talentFractions, delay float64) bool {
	front := f.frontliner()
	if !p.Avoid || i == front {
		return true
	}
	if front < 0 && i == f.roleIndex(striker) && e.Chasing {
		if e.ID == f.Target {
			return true
		}
		if selected := f.foe(f.Target); selected != nil && !selected.Chasing {
			if focus := f.closestPursuer(); focus != nil && focus.ID == e.ID {
				return true
			}
		}
	}
	if guard := f.roleIndex(tank); guard >= 0 && f.Progress.HP[guard] > 0 && e.Threat[guard] <= 0 {
		f.decisions[i] = "Waiting for tank"
		return false
	}
	companions := false
	for j := range f.Progress.Size {
		if j != i && f.Progress.HP[j] > 0 {
			companions = true
			break
		}
	}
	if !companions {
		return true
	}
	_, threat := f.projectWithBalance(i, e, base, kind, balance, delay)
	if f.threatPercent(i, e, threat) > min(p.Threat, 99) {
		f.decisions[i] = "Holding for threat"
		return false
	}
	return true
}

func (f *fieldSession) followUpProfile(i int) *tacticProfile {
	if p, active := f.activeProfile(i); active {
		return &p
	}
	return nil
}

func (f *fieldSession) allowFollowUp(i int, profile *tacticProfile, e *foeState, amount int) bool {
	if profile == nil {
		return true
	}
	decision := f.decisions[i]
	safe := profile.Damage && f.threatSafe(i, *profile, e, amount, "link")
	f.decisions[i] = decision
	return safe
}

func (f *fieldSession) projectAttack(i int, e *foeState, base int, kind string) (int, float64) {
	balance := f.talentBalance(i)
	return f.projectWithBalance(i, e, base, kind, &balance, 0)
}

func (f *fieldSession) projectWithBalance(i int, e *foeState, base int, kind string, balance *talentFractions, delay float64) (int, float64) {
	if kind != "link" {
		power, _, _ := f.bonus(i)
		base += power
		if relic := f.activeHuntRelic(e, i); relic != nil {
			base += relic.Power
		}
	}
	damage := f.strikeWithBalance(e, i, base, kind, balance, delay)
	return damage, f.strikeThreat(i, damage, kind)
}

type basicStrike struct {
	damage, cost int
	kind         string
	interval     float64
}

func (f *fieldSession) strikerBasic(i int) basicStrike {
	level := f.heroLevel(f.Lineup[i])
	if f.meleeDPS(i) {
		return basicStrike{6 + level, 0, "attack", 1.18}
	}
	return basicStrike{7 + 2*level, 4, "spark", 1.85}
}

func (f *fieldSession) finishingHit(i int, e *foeState, strike basicStrike) bool {
	if !e.Chasing || e.Returning || e.HP <= 0 || f.wardedPatrol(e) {
		return false
	}
	damage, _ := f.projectAttack(i, e, strike.damage, strike.kind)
	return damage >= e.HP
}

func (f *fieldSession) holdingCooldowns(p tacticProfile, offense bool) bool {
	return p.Cooldowns == "hold" || (p.Cooldowns == "boss" || offense && p.Cooldowns == "burst") && !f.bossEngaged()
}

func (f *fieldSession) allowSkill(i int, p tacticProfile, m tacticMove, s fieldSkill) bool {
	offense := m.Trigger == "strike"
	if f.holdingCooldowns(p, offense) {
		f.decisions[i] = "Saving cooldowns"
		return false
	}
	if !offense {
		return true
	}
	if !p.Damage {
		f.decisions[i] = "Support only"
		return false
	}
	if f.Mana[i] < float64(s.Cost+p.Mana) {
		f.decisions[i] = "Saving mana"
		return false
	}
	return true
}

func (f *fieldSession) safeStrikeTarget(i int, p tacticProfile, ability fieldSkill, preferred, focus *foeState) *foeState {
	level := f.heroLevel(f.Lineup[i])
	chain := f.signatures() && f.hero(f.Lineup[i]).ClassID == "chain"
	duration := f.trainedValues(ability).Duration
	safe := func(e *foeState) bool {
		preview := *e
		preview.forecastThreat(duration)
		f.applySparkControl(&preview, i, level)
		balance := f.talentBalance(i)
		if !f.threatSafeWithBalance(i, p, &preview, f.sparkPower(i, level), "spark", &balance, duration) {
			return false
		}
		if chain {
			_, blocked := f.chainTarget(e, i, 15+level*2, &p, balance, duration)
			return !blocked
		}
		return true
	}
	if safe(preferred) {
		return preferred
	}
	allowed := func(e *foeState) bool {
		return e != preferred && f.readinessAt(ability, e, true).Reason == "" && safe(e)
	}
	if best := f.rankTarget(i, nil, false, allowed); best != nil {
		return best
	}
	if focus.HP > 0 && !focus.Returning && allowed(focus) {
		return focus
	}
	return nil
}

func (f *fieldSession) allowBasic(i int, e *foeState, p tacticProfile) bool {
	if !p.Damage {
		f.decisions[i] = "Support only"
		return false
	}
	if i == f.roleIndex(tank) {
		return true
	}
	var strike basicStrike
	if i == f.roleIndex(healer) {
		strike = basicStrike{damage: f.healerStrike(i), kind: "attack"}
		if p.Heal > 0 {
			for j := range f.Progress.Size {
				hp := f.Progress.HP[j]
				if hp <= 0 {
					continue
				}
				limit := f.member(f.Progress, j).MaxHP
				blast := f.blastAt(f.Members[j])
				if needsHealing(hp, limit, p.Heal) || blast != nil && !f.recoveredBeforeImpact(i, healerAttackInterval, 0, blast.Remaining) {
					f.decisions[i] = "Ready to heal"
					if !f.aidVisible(i, j) {
						f.decisions[i] = "Heal blocked"
					}
					return false
				}
			}
		}
	} else {
		strike = f.strikerBasic(i)
	}
	if f.Mana[i] < float64(p.Mana+strike.cost) {
		f.decisions[i] = "Saving mana"
		return false
	}
	if !f.threatSafe(i, p, e, strike.damage, strike.kind) {
		guard := f.roleIndex(tank)
		if guard < 0 || f.Progress.HP[guard] <= 0 || e.Threat[guard] <= 0 || !f.finishingHit(i, e, strike) {
			return false
		}
	}
	f.decisions[i] = "Attacking"
	return true
}

// Most area abilities already filter for engaged enemies. The tank's sweep
// deliberately hits everyone in reach when the player orders it. Wait for
// safe spacing on automatic use, without changing a player-directed cast.
func (f *fieldSession) collateralRisk(i int, skill fieldSkill) bool {
	if skill.ID != "slash" || !skill.AOE || f.hero(f.Lineup[i]).Trait != "cleave" {
		return false
	}
	at := f.Members[i]
	for j := range f.Foes {
		e := &f.Foes[j]
		if e.HP > 0 && !e.Chasing && !e.Returning && e.dist(at) <= skill.Range && f.mesh.clear(at, e.point) {
			return true
		}
	}
	return false
}
