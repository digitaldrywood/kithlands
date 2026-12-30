package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

const reclaimProtection = 5
const reclaimReach = 3
const retreatLookahead = 4
const graceMessage = "Protected for 5 seconds • Move to safety. Targeting, skills or interaction end protection."
const weaknessDuration = 60
const weaknessMessage = "Graveyard weakness • Deal 20% less damage for 60 seconds."

const rescueCooldown = "party:rally"

type rallyRules struct {
	Level                          int
	Mana, Reach, Seconds, Cooldown float64
}

type fieldAid struct {
	State     string  `json:"state"`
	Detail    string  `json:"detail"`
	Healer    int     `json:"healer,omitempty"`
	Remaining float64 `json:"remaining,omitempty"`
	Duration  float64 `json:"duration,omitempty"`
	reason    string
}

const helpReach = 2.5
const helpDuration = 4.0

func (f *fieldSession) aidOptions(i int) fieldAid {
	if i < 0 || i >= f.Progress.Size || f.Progress.HP[i] > 0 || f.Progress.HP[f.Leader] <= 0 || f.departed() {
		return fieldAid{State: "down", reason: "Choose a fallen ally."}
	}
	name := f.Company[i].Name
	battle := f.inBattle() || f.rallying
	if battle {
		h, r := f.roleIndex(healer), f.rules.Rally
		switch {
		case f.helping != "" && !f.rallying:
			return fieldAid{State: "down", Detail: "After combat", reason: "Finish the fight first."}
		case h < 0 || f.Progress.HP[h] <= 0:
			return fieldAid{State: "down", Detail: "After combat", reason: "No healer standing · Finish the fight first."}
		case f.heroLevel(f.Lineup[h]) < r.Level:
			return fieldAid{State: "locked", Detail: fmt.Sprintf("Healer Lv %d", r.Level), reason: fmt.Sprintf("Rally unlocks at healer level %d.", r.Level)}
		case f.Cooldowns[rescueCooldown] > 0:
			left := f.Cooldowns[rescueCooldown]
			return fieldAid{State: "cooldown", Remaining: left, Duration: r.Cooldown, reason: fmt.Sprintf("Rally ready in %.0fs.", math.Ceil(left))}
		case f.Mana[h] < r.Mana:
			return fieldAid{State: "mana", Detail: fmt.Sprintf("%d / %g mana", int(f.Mana[h]), r.Mana), reason: fmt.Sprintf("Rally needs %g mana.", r.Mana)}
		case h != f.Leader:
			medic := f.Company[h].Name
			cue := fieldAid{State: "switch", Detail: medic, Healer: h + 1, reason: "Control " + medic + " to Rally."}
			if f.Members[h].dist(f.Members[i]) > r.Reach {
				cue.Detail += " · too far"
				cue.reason = fmt.Sprintf("Move %s within %g m of %s to Rally.", medic, r.Reach, name)
			} else if !f.aidVisible(h, i) {
				cue.Detail += " · blocked"
				cue.reason = "Move " + medic + " into sight of " + name + " to Rally."
			}
			return cue
		case f.anchor().dist(f.Members[i]) > r.Reach:
			return fieldAid{State: "range", Detail: fmt.Sprintf("Within %g m", r.Reach), reason: fmt.Sprintf("Move within %g m of %s.", r.Reach, name)}
		case !f.aidVisible(h, i):
			return fieldAid{State: "sight", Detail: "Find clear sight", reason: "Move into sight of " + name + "."}
		}
	}
	if f.direction != (point{}) || f.pending != "" || f.engaging != "" {
		return fieldAid{State: "moving", Detail: "Stand still", reason: "Stand still to help " + name + "."}
	}
	if f.Casting.Remaining > 0 || f.channeling(f.Leader) {
		return fieldAid{State: "busy", Detail: "Finish cast", reason: "Finish casting first."}
	}
	if battle {
		r := f.rules.Rally
		return fieldAid{State: "rally", Detail: fmt.Sprintf("%g mana · %gs", r.Mana, r.Seconds)}
	}
	if !f.canHelpFrom(f.anchor(), i) {
		return fieldAid{State: "walk", Detail: "Walk to ally"}
	}
	return fieldAid{State: "help", Detail: "Hold still · 4s"}
}

func revivedHP(maxHP int) int {
	return (maxHP + 3) / 4
}

func (f *fieldSession) describeAid(i int, m *fieldMember) {
	a := f.aidOptions(i)
	m.Aid = &a
	m.HelpUp = a.reason
	if m.HelpUp != "" {
		return
	}
	switch a.State {
	case "rally":
		r := f.rules.Rally
		m.HelpUp = fmt.Sprintf("Rally · %g mana · %gs cast · %gs cooldown", r.Mana, r.Seconds, r.Cooldown)
	case "walk":
		m.HelpUp = fmt.Sprintf("Walk to %s, then stand still for %gs", m.Name, helpDuration)
	default:
		m.HelpUp = fmt.Sprintf("Stand still for %gs", helpDuration)
	}
	m.HelpUp += fmt.Sprintf("\nRevives with %d / %d HP", revivedHP(m.MaxHP), m.MaxHP)
	if a.State == "walk" {
		m.HelpUp += "\nRest at camp to regroup at full health"
	}
	if f.helping == f.Lineup[i] {
		if f.helpCast.Duration > 0 {
			a.State = "casting"
			a.Duration, a.Remaining = f.helpCast.Duration, f.helpCast.Remaining
			a.Detail = f.Company[f.Leader].Name
		} else {
			a.State = "approach"
			a.Detail = "On the way"
		}
	}
}

func (f *fieldSession) canHelpFrom(at point, i int) bool {
	reach := float64(helpReach)
	if f.rallying {
		reach = f.rules.Rally.Reach
	}
	return at.dist(f.Members[i]) <= reach && f.mesh.clear(at, f.Members[i])
}

func (f *fieldSession) cancelHelp() {
	if f.helping != "" && f.helpCast.Duration == 0 {
		f.path = nil
	}
	f.rallying = false
	f.helping = ""
	f.helpCast = fieldCast{}
}

func (f *fieldSession) startHelp(id string) {
	i := slices.Index(f.Lineup[:f.Progress.Size], id)
	if reason := f.aidOptions(i).reason; reason != "" {
		f.Progress.Message = reason
		return
	}
	f.lootWalk = nil
	f.path = nil
	if f.inBattle() {
		r := f.rules.Rally
		f.rallying = true
		f.helping = id
		f.helpCast = fieldCast{"Rally " + f.Company[i].Name, r.Seconds, r.Seconds}
		f.Progress.Message = "Stand still · Heavy hits interrupt Rally."
		return
	}
	if !f.canHelpFrom(f.anchor(), i) {
		dest := f.Members[i]
		path := f.travelMesh().route(f.anchor(), dest)
		if len(path) == 0 || !f.canHelpFrom(path[len(path)-1], i) {
			f.Progress.Message = "No path to " + f.Company[i].Name + "."
			return
		}
		f.path = path
		f.helping = id
		f.helpCast = fieldCast{}
		f.Progress.Message = "Moving to help " + f.Company[i].Name + "."
		return
	}
	f.helping = id
	f.helpCast = fieldCast{"Helping " + f.Company[i].Name, helpDuration, helpDuration}
	f.Progress.Message = f.helpCast.Cast + " • Stand still"
}

func (f *fieldSession) advanceHelp(dt float64) {
	i := slices.Index(f.Lineup[:f.Progress.Size], f.helping)
	if f.aidOptions(i).reason != "" {
		f.cancelHelp()
		return
	}
	if f.helpCast.Duration == 0 {
		if len(f.path) > 0 && (f.anchor().dist(f.Members[i]) > interactionReach || !f.aidVisible(f.Leader, i)) {
			return
		}
		if !f.canHelpFrom(f.anchor(), i) {
			f.cancelHelp()
			return
		}
		f.startHelp(f.helping)
		return
	}
	if !f.canHelpFrom(f.anchor(), i) || len(f.path) > 0 {
		f.cancelHelp()
		return
	}
	f.helpCast.Remaining -= dt
	if f.helpCast.Remaining > 1e-9 {
		return
	}
	if f.rallying {
		f.spendMana(f.Leader, f.rules.Rally.Mana)
		f.Cooldowns[rescueCooldown] = f.rules.Rally.Cooldown
	}
	f.cancelHelp()
	hp := revivedHP(f.member(f.Progress, i).MaxHP)
	f.Progress.HP[i] = hp
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: strconv.Itoa(i), Kind: "mend", Amount: -hp})
	f.Progress.Message = f.Company[i].Name + " is back on their feet."
	f.dirty = true
}

type recoveryImpact struct {
	Inside  float64 `json:"inside"`
	Guarded bool    `json:"guarded"`
}

type recoveryHit struct {
	EnemyHP    int             `json:"enemy_hp,omitempty"`
	EnemyMaxHP int             `json:"enemy_max_hp,omitempty"`
	Impact     *recoveryImpact `json:"impact,omitempty"`
	at         float64
	source     string
	SameCast   bool    `json:"same_cast,omitempty"`
	Ago        float64 `json:"ago"`
	Enemy      string  `json:"enemy"`
	Hero       string  `json:"hero"`
	Cast       string  `json:"cast,omitempty"`
	Damage     int     `json:"damage"`
}

type fieldRecovery struct {
	Hits  []recoveryHit `json:"hits,omitempty"`
	Stage string        `json:"stage"`
	point
	GraveX     float64 `json:"grave_x"`
	GraveZ     float64 `json:"grave_z"`
	Remaining  float64 `json:"remaining"`
	CanReclaim bool    `json:"can_reclaim"`
	Next       *point  `json:"next,omitempty"`
	Route      []point `json:"route,omitempty"`
	Distance   float64 `json:"distance,omitempty"`
}

func (f *fieldSession) departed() bool {
	return f.Afterlife != nil && f.Afterlife.Stage != "weak"
}

func (f *fieldSession) graveyard(body point) (point, bool) {
	grave := f.rules.Spawn
	if f.Rescue.Active {
		if f.frontierStage().ID == "" {
			return grave, false
		}
		grave = f.place(f.frontierCheckpoint()).point
		if i := f.Rescue.Index; i > 0 && i != f.rescue.Boundary {
			last := f.place(f.rescue.Stages[i-1].ID).point
			if !f.inPatrolRange(last) && len(f.mesh.route(last, body)) > 0 {
				return last, true
			}
		}
	} else if f.inChoir(body) {
		grave = f.place(choirReturn).point
	} else if f.inCoal(body) {
		grave = f.place("coal_camp").point
	} else if f.inBasin(body) {
		grave = f.place("basin_hut").point
	} else if f.inShelf(body) {
		grave = f.shelfGrave(body).point
	} else if f.inWood(body) {
		grave = f.place("wood_cot").point
	} else if f.inShoals(body) {
		grave = f.shoalGrave(body).point
	} else if f.inMint(body) {
		grave = f.place(mintReturn).point
	} else if f.wild.Reach.inside(body) {
		grave = f.place("reach_camp").point
	} else if id := f.homelandID(); id != "" {
		grave = f.story(id).Start
	} else {
		for _, district := range f.wild.Regions {
			if district.ID == "rime" && f.inHuntDistrict(district, body) {
				grave = f.place(district.ID + "_camp").point
				break
			}
		}
	}
	if len(f.mesh.route(grave, body)) > 0 {
		return grave, true
	}
	if f.Home != nil || f.Visiting != "" || f.Contract != nil || f.inLock() {
		return grave, false
	}
	for _, id := range []string{"vault_exit", "vault_return", f.court.Entry.Site.ID, f.court.Throne.Site.ID} {
		site := f.place(id)
		if site.ID == "" {
			continue
		}
		at := site.point
		if id == f.court.Throne.Site.ID {
			outward := point{}.toward(f.court.Throne.Site.point, 1)
			at, _ = f.mesh.project(at.add(outward))
		}
		if len(f.mesh.route(at, body)) > 0 {
			return at, true
		}
	}
	return grave, false
}

func (f *fieldSession) restoreGraveyard() bool {
	if f.ReturningGrace < 0 || f.ReturningGrace > reclaimProtection || (f.ReturningGrace > 0 && (f.Afterlife != nil || f.inBattle() || f.Target != "")) {
		return false
	}
	r := f.Afterlife
	if r == nil {
		return true
	}
	switch r.Stage {
	case "weak":
		return r.Remaining > 0 && r.Remaining <= weaknessDuration
	case "fallen", "spirit":
		if f.Rescue.Active && f.frontierStage().ID == "" {
			return false
		}
		r.point, _ = f.mesh.project(r.point)
		grave, ok := f.graveyard(r.point)
		r.GraveX, r.GraveZ = grave.X, grave.Z
		if !ok {
			f.recoverStep(fieldCommand{Action: "recovery:revive"}, 0)
		}
		return true
	}
	return false
}

func (f *fieldSession) fall() bool {
	f.holdLifeline()
	f.clearPost()
	f.holdLaunch()
	f.abandonCanvas()
	f.abandonCrane()
	f.abandonLighter()
	f.holdPump()
	if f.Marks[rimeSlack] > 0 {
		f.dropLine()
	}
	if !f.graveyards {
		return false
	}
	body := f.anchor()
	grave, ok := f.graveyard(body)
	if !ok {
		return false
	}
	f.Afterlife = &fieldRecovery{Stage: "fallen", point: body, GraveX: grave.X, GraveZ: grave.Z}
	var previous recoveryHit
	for _, hit := range f.recentHits {
		if hit.Damage > 0 && f.Elapsed-hit.at <= 10 {
			hit.SameCast = hit.Cast != "" && hit.Cast == previous.Cast && hit.at == previous.at && hit.source != "" && hit.source == previous.source
			previous = hit
			hit.source = ""
			hit.Ago = f.Elapsed - hit.at
			hit.at = 0
			f.Afterlife.Hits = append(f.Afterlife.Hits, hit)
		}
	}
	f.recentHits = [3]recoveryHit{}
	f.resetActions()
	f.direction = point{}
	f.interrupted = ""
	f.Recovery = 0
	if f.Rescue.Active {
		f.Rescue.Channel = 0
		f.deployFrontier()
	}
	if f.Contract != nil {
		f.Contract.Channel = 0
		for slot, foe := range f.contractEnemies() {
			if foe.HP > 0 {
				foe.disengage()
				foe.point = f.wavePosition(f.Contract.Wave, slot)
				foe.Returning = false
				foe.Status = ""
			}
		}
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing {
			e.disengage()
			e.point = f.currentPatrol(i).point
			e.Returning = false
			e.Status = ""
		}
	}
	f.dirty = true
	f.resetHelmWatch()
	f.releaseLoft()
	f.resetHoldThreat()
	f.oarReset()
	f.resetBreach()
	f.resetFlag()
	f.resetGraft()
	f.resetShelter(false)
	f.Progress.HP[f.Leader] = 1
	f.Progress.Message = "Defeated • Release your spirit or revive at the graveyard."
	return true
}

func (f *fieldSession) canReclaim() bool {
	r := f.Afterlife
	return r != nil && r.Stage == "spirit" && f.anchor().dist(r.point) <= reclaimReach && f.mesh.clear(f.anchor(), r.point)
}

func (f *fieldSession) bodyApproach() []point {
	if f.Afterlife == nil || f.Afterlife.Stage != "spirit" || f.canReclaim() {
		return nil
	}
	body := f.Afterlife.point
	path := f.mesh.route(f.anchor(), body)
	if len(path) == 0 {
		return nil
	}
	last := len(path) - 1
	from := f.anchor()
	if last > 0 {
		from = path[last-1]
	}
	path[last] = body.toward(from, reclaimReach-0.1)
	return path
}

func (f *fieldSession) inPatrolRange(at point) bool {
	return f.patrolThreatens(at, false)
}

func (f *fieldSession) patrolThreatens(at point, includeRoute bool) bool {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP <= 0 || e.Returning {
			continue
		}
		reach := f.patrolReach(e.ID, f.combatSpec(e.fieldEnemy).Aggro)
		distance := e.dist(at)
		if distance <= reach && f.mesh.clear(e.point, at) {
			return true
		}
		if includeRoute && distance <= reach+retreatLookahead && i < len(f.world.Patrols) && f.world.Patrols[i].ID == e.ID {
			patrol := f.currentPatrol(i)
			near := e.toward(closestOnSegment(patrol.point, point{patrol.ToX, patrol.ToZ}, at), retreatLookahead)
			if near.dist(at) <= reach && f.mesh.clear(near, at) {
				return true
			}
		}
	}
	return false
}

func (f *fieldSession) retreatBearing() *point {
	at := f.anchor()
	if !f.patrolThreatens(at, true) {
		return nil
	}
	grave, ok := f.graveyard(at)
	if !ok {
		return nil
	}
	route := f.mesh.route(at, grave)
	for _, p := range route {
		if at.dist(p) > 0.05 {
			return &p
		}
	}
	return nil
}

func (f *fieldSession) reclaimFormation() {
	front := f.frontliner()
	if front < 0 || front == f.Leader || f.Progress.Size < 3 {
		return
	}
	wing := 3 - front - f.Leader
	dist := float64(interceptionRange)
	var threat *foeState
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP <= 0 || e.Returning || f.wardedPatrol(e) {
			continue
		}
		if d := e.dist(f.anchor()); d <= dist && f.mesh.clear(e.point, f.anchor()) {
			threat, dist = e, d
		}
	}
	if threat == nil || dist < foeMeleeReach {
		return
	}
	at := f.anchor()
	forward := threat.point.sub(at).mul(1 / dist)
	side := point{-forward.Z, forward.X}
	shield := at.add(forward.mul(min(2.6, dist-foeMeleeReach)))
	if shield.dist(at) < 1 || !f.mesh.clear(at, shield) {
		return
	}
	for _, offset := range []float64{2.7, -2.7, 1.3, -1.3} {
		flank := at.add(side.mul(offset))
		if f.mesh.clear(at, flank) && f.mesh.clear(shield, flank) {
			f.Members[front], f.Members[wing] = shield, flank
			return
		}
	}
}

func (f *fieldSession) recoverStep(c fieldCommand, dt float64) {
	f.events = []fieldEvent{}
	r := f.Afterlife
	if r.Stage == "spirit" {
		f.tickCooldowns(dt)
	}
	grave := point{r.GraveX, r.GraveZ}
	switch c.Action {
	case "recovery:release":
		if r.Stage != "fallen" {
			return
		}
		f.warp(grave)
		r.Stage = "spirit"
		r.Hits = nil
		f.Progress.Message = "Return to your body to reclaim it."
		return
	case "recovery:revive", "recovery:reclaim":
		if c.Action == "recovery:revive" {
			f.warpInFormation(grave)
			if f.Rescue.Active {
				f.Rescue.Follower = crewPlace{}
			}
			f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: weaknessDuration}
			f.Progress.Message = weaknessMessage
		} else {
			if !f.canReclaim() {
				return
			}
			f.warpInFormation(f.anchor())
			f.Afterlife = nil
			f.ReturningGrace = reclaimProtection
			f.Progress.Message = graceMessage
		}
		for i := range f.Progress.Size {
			f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
			f.Mana[i] = 100
			f.clearWound(f.Lineup[i])
		}
		if f.ReturningGrace > 0 {
			f.reclaimFormation()
		}
		return
	}
	if r.Stage != "spirit" {
		return
	}
	f.direction = point{c.DX, c.DZ}
	if f.direction != (point{}) {
		f.direction = point{}.toward(f.direction, 1)
		f.path = nil
	} else if c.Action == "recovery:walk" {
		f.path = f.bodyApproach()
	} else if c.Go {
		f.path = f.mesh.route(f.anchor(), c.point)
	}
	for dt > 0 {
		h := min(dt, combatStep)
		f.walkLeader(h)
		dt -= h
	}
}

func (f *fieldSession) endGrace() {
	f.ReturningGrace = 0
	f.dirty = true
	if f.Progress.Message == graceMessage {
		f.Progress.Message = "Protection has ended."
	}
}

func (f *fieldSession) recoveryFrame(v *fieldFrame) {
	v.ReturningGrace = f.ReturningGrace
	if f.ReturningGrace > 0 {
		v.Escape = f.retreatBearing()
	}
	if f.Afterlife == nil {
		return
	}
	r := *f.Afterlife
	v.Afterlife = &r
	if !f.departed() {
		return
	}
	r.CanReclaim = f.canReclaim()
	if r.Stage == "spirit" && !r.CanReclaim {
		at := f.anchor()
		r.Route = f.mesh.route(at, r.point)
		for _, p := range r.Route {
			d := at.dist(p)
			if r.Next == nil && d > 0.05 {
				r.Next = &p
			}
			r.Distance += d
			at = p
		}
	}
	v.Available = []string{}
	v.Nearby = []fieldOption{}
	v.Loot = []lootView{}
	v.CanSwap = false
	for i := range v.Party {
		if r.Stage == "fallen" || i != f.Leader {
			v.Party[i].HP = 0
			v.Party[i].Status = "Down"
		} else {
			v.Party[i].Status = "Spirit"
		}
	}
	for i := range v.Skills {
		v.Skills[i].Locked = true
		v.Skills[i].Reason = "Revive first"
	}
}
