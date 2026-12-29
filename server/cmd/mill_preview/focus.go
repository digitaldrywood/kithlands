package main

import (
	"slices"
	"strconv"
)

// Report only the selected foe. Do not reveal other creatures to the map.
type focusReadout struct {
	CampCue      string      `json:"camp_cue,omitempty"`
	KillXP       int         `json:"kill_xp,omitempty"`
	RestedXP     int         `json:"rested_xp,omitempty"`
	AutoAction   string      `json:"auto_action,omitempty"`
	AutoIn       float64     `json:"auto_in,omitempty"`
	TrialContact string      `json:"trial_contact,omitempty"`
	AssistIDs    []string    `json:"assist_ids,omitempty"`
	ApproachRisk bool        `json:"approach_risk,omitempty"`
	Detection    float64     `json:"detection,omitempty"`
	Scouting     bool        `json:"scouting,omitempty"`
	Quest        *focusQuest `json:"quest,omitempty"`
	ShotReach    float64     `json:"shot_reach,omitempty"`
	Elite        bool        `json:"elite,omitempty"`
	Challenger   string      `json:"challenger,omitempty"`
	ThreatPct    int         `json:"threat_pct,omitempty"`
	Pursued      string      `json:"pursued,omitempty"`
	AfterGuard   string      `json:"after_guard,omitempty"`
	GuardLeft    float64     `json:"guard_left,omitempty"`
	Distance     float64     `json:"distance"`
	Reach        float64     `json:"reach"`
	Clear        bool        `json:"clear"`
	Closing      bool        `json:"closing"`
}

type focusQuest struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Goal  int    `json:"goal"`
}

func (f *fieldSession) patrolCredit(q questDef, e *foeState, assists []string) focusQuest {
	ids := f.pairedPatrols(q)
	if pair := q.PairedVictory; slices.Contains(ids, e.ID) && f.progress(q) < q.Goal {
		if e.PairedQuest == q.ID && e.Chasing {
			return focusQuest{pair.Preview, 1, 2}
		}
		if f.progress(q)+1 < q.Goal {
			for _, id := range ids {
				if id == e.ID {
					continue
				}
				partner := f.foe(id)
				if slices.Contains(assists, id) || e.Chasing && partner != nil && partner.Chasing {
					return focusQuest{pair.Preview, 0, 2}
				}
			}
		}
	}
	count, goal := f.patrolQuota(q, e.ID)
	return focusQuest{q.Name, count, goal}
}

func (f *fieldSession) focusCredit(e *foeState, assists ...string) *focusQuest {
	if f.HideObjective {
		return nil
	}
	return f.objectiveCredit(e, assists)
}

func (f *fieldSession) objectiveCredit(e *foeState, assists []string) *focusQuest {
	if credit := f.trailCredit(e, assists); credit != nil {
		return credit
	}
	if c := f.Contract; c != nil {
		if c.Ready || c.Wave == 0 || c.Delay > 0 || !c.owns(e.ID) || e.HP <= 0 {
			return nil
		}
		stage := f.contractStage()
		name := f.contract(c.ID).Name
		if stage.Waves > 1 {
			name = "Wave " + strconv.Itoa(c.Wave) + " of " + strconv.Itoa(stage.Waves)
		}
		goal := 1
		if stage.Partner != "" {
			goal++
		}
		count := 0
		enemies := f.contractEnemies()
		for _, enemy := range enemies[:goal] {
			if enemy.HP <= 0 {
				count++
			}
		}
		return &focusQuest{name, count, goal}
	}
	if id := f.soloID(); id != "" {
		d := f.story(id)
		step := f.Chapters[id]
		if step <= 0 || step >= len(d.Steps) || e.ID != d.stepID(step) || e.HP <= 0 || d.preparing(&f.expedition) {
			return nil
		}
		if step == sentinel {
			return &focusQuest{d.Chronicle.Title, 0, 1}
		}
		if f.earlyStoryPatrol(d, step) {
			return &focusQuest{d.Name, 0, 1}
		}
		return nil
	}
	if _, wild := f.wild.Foes[e.Kind]; wild && e.HP > 0 && !e.Returning && f.Marks["guardian:"+e.ID] == 0 {
		if title, active := f.guardianQuest(e.ID); active {
			return &focusQuest{title, 0, 1}
		}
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
			credit := focusQuest{q.Name, f.progress(q), q.Goal}
			if len(q.Patrols) > 0 {
				credit = f.patrolCredit(q, e, assists)
			}
			if credit.Count < credit.Goal {
				match = &credit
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
	role := f.roleOrder(f.Company[i].Role)
	return basicReach(role, role == striker && f.meleeDPS(i), role == healer && f.Progress.Size > 1 && f.frontliner() == i)
}

func basicReach(role int, melee, front bool) float64 {
	switch role {
	case striker:
		if melee {
			return 2.55
		}
		return 8
	case healer:
		if front {
			return 2.3
		}
		return 7
	default:
		return 2.3
	}
}

func (f *fieldSession) pursuitVictim(e *foeState) int {
	if !e.Chasing || e.HP <= 0 || e.Returning || e.Remaining > 0 || e.Stun > 0 {
		return -1
	}
	i := f.leadingThreat(e, f.tauntLeft(e) > 0)
	if i < 0 || i >= f.Progress.Size || f.Progress.HP[i] <= 0 {
		return -1
	}
	return i
}

func (f *fieldSession) enemyVictim(e foeState) string {
	if i := f.pursuitVictim(&e); i >= 0 {
		return strconv.Itoa(i)
	}
	return ""
}

func (f *fieldSession) liveThreat(i int, e *foeState) *int {
	victim := f.pursuitVictim(e)
	if victim < 0 || !f.threatCandidate(e, victim) || !f.threatCandidate(e, i) {
		return nil
	}
	front := f.frontliner()
	taunt := f.tauntLeft(e)
	high := threatScore(e, victim, front, taunt > 0)
	if high <= 0 {
		return nil
	}
	pct := 100
	if i != victim {
		pct = int(100 * threatScore(e, i, front, taunt > 0) / high)
	}
	return &pct
}

func (f *fieldSession) compareThreat(view *focusReadout, e *foeState, victim int) {
	front := f.frontliner()
	taunt := f.tauntLeft(e)
	high := threatScore(e, victim, front, taunt > 0)
	if high <= 0 || !f.threatCandidate(e, victim) {
		return
	}
	if taunt > 0 && victim == front && f.leadingThreat(e, false) != victim {
		preview := *e
		preview.forecastThreat(taunt)
		if next := f.leadingThreat(&preview, false); next != victim && f.threatCandidate(&preview, next) {
			view.AfterGuard = strconv.Itoa(next)
			view.GuardLeft = taunt
		}
	}
	best := 0.
	for i := range f.Progress.Size {
		if i == victim {
			continue
		}
		score := threatScore(e, i, front, taunt > 0)
		if score >= high*.8 && score > best && f.threatCandidate(e, i) {
			best = score
			view.Challenger = strconv.Itoa(i)
			view.ThreatPct = int(100 * score / high)
		}
	}
}

func (f *fieldSession) describeAutoAction(view *focusReadout, e *foeState) {
	i := f.Leader
	if !e.Chasing || e.Returning || e.HP <= 0 || f.Progress.HP[i] <= 0 || f.ReturningGrace > 0 || f.channeling(i) || f.rallying || !view.Clear || view.Distance >= view.Reach {
		return
	}
	role := f.roleOrder(f.Company[i].Role)
	view.AutoAction = "strike"
	if f.shotStyle(i, "attack") != "" {
		view.AutoAction = "shot"
	}
	if role == healer && f.automaticPatient(i, e, 100) >= 0 {
		view.AutoAction = "heal"
	}
	view.AutoIn = f.basicActionDelay(i)
}

func (f *fieldSession) basicActionDelay(i int) float64 {
	_, _, regen, haste, _ := f.memberBonuses(i)
	speed := f.attackSpeed(i, haste, false)
	boost := f.attackSpeed(i, haste, true)
	early := min(f.Haste, f.Attack[i]/boost)
	remaining := max(0, f.Attack[i]-early*boost)
	left, bonus := f.roadBeat()
	middle := min(max(0, left-early), remaining/(speed+bonus))
	delay := early + middle + max(0, remaining-middle*(speed+bonus))/speed
	if f.roleOrder(f.Company[i].Role) == striker {
		cost := float64(f.strikerBasic(i).cost)
		delay = max(delay, f.manaDelay(i, max(0, cost-f.Mana[i]), regen))
	}
	return delay
}

func (f *fieldSession) describeAutoHeal(frame *fieldFrame) {
	if !frame.Combat || f.Progress.Size < 2 || f.ReturningGrace > 0 || f.departed() {
		return
	}
	i := f.roleIndex(healer)
	if i < 0 || f.Progress.HP[i] <= 0 || f.channeling(i) || i == f.Leader && f.rallying {
		return
	}
	profile, custom := f.activeProfile(i)
	if patient := f.automaticPatient(i, nil, healThreshold(profile, custom && i != f.Leader)); patient >= 0 {
		for _, slot := range [...]int{i, patient} {
			if at := frame.Party[slot].lethalAt; at > 0 && (at <= combatStep || !f.basicReadyBeforeImpact(i, 0, at)) {
				return
			}
		}
		delay := f.basicActionDelay(i)
		frame.Party[patient].AutoHealIn = &delay
	}
}

func (f *fieldSession) focusReadout() *focusReadout {
	i, e := f.liveFoe(f.Target)
	if e == nil {
		return nil
	}
	here := f.anchor()
	view := &focusReadout{
		Scouting:  e.ID == f.Scouting && !e.Chasing,
		ShotReach: f.basicSpec(e.fieldEnemy).Reach, Elite: f.elite(e),
		Distance: e.dist(here), Reach: f.attackReach(f.Leader),
		Clear: f.mesh.clear(e.point, here), Closing: f.engaging == e.ID,
	}
	if !e.Chasing && i < len(f.world.Patrols) && f.world.Patrols[i].ID == e.ID && !f.wardedPatrol(e) {
		if f.drillTargets[e.ID] == nil && f.sharedPatrolXP(e.ID) {
			id := f.Lineup[f.Leader]
			base := f.rules.Foes[e.Kind].XP
			view.KillXP, view.RestedXP, _ = f.killTraining(id, f.heroLevel(id), e.Level, base, f.companyKillXP(e, base))
		}
		view.Detection = f.detectionRange(e.ID, f.world.Patrols[i], f.combatSpec(e.fieldEnemy).Aggro)
		view.AssistIDs, view.ApproachRisk = f.patrolAssistIDs(i)
	}
	view.Quest = f.focusCredit(e, view.AssistIDs...)
	f.describeAutoAction(view, e)
	// Ground casts have committed to a position. A current threat target
	// would point to the wrong party member after a dodge or taunt.
	if victim := f.pursuitVictim(e); victim >= 0 {
		view.Pursued = strconv.Itoa(victim)
		if f.Progress.Size > 1 {
			f.compareThreat(view, e, victim)
		}
	}
	if id := f.soloID(); id != "" && view.Quest != nil && f.Chapters[id] == sentinel && f.Marks["approach:"+id] == 0 {
		d := f.story(id)
		if e.ID == d.stepID(sentinel) {
			view.TrialContact = d.Chronicle.Accord.Voice
		}
	}
	view.CampCue = f.campCue(e, view)
	if e.ID == lightCaptain && view.Scouting && view.Clear && view.Distance <= scoutRange && f.Marks[lightActive] != 0 {
		view.CampCue = f.secondToll.shoals.Lightship.Glass[f.shoalIndex(lightLens)]
	}
	if d := f.drillTargets[e.ID]; d != nil {
		f.describeDrill(d, e, view)
	}
	if hint := f.lessonAim(e, view); hint != "" {
		view.CampCue = hint
	}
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
