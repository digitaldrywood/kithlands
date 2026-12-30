package main

import (
	"fmt"
	"strconv"
	"strings"
)

type rhythmRule struct {
	Name, Detail    string
	Value, Distance float64
}
type rhythmBook struct {
	Level  int
	Window float64
	Paths  map[string]rhythmRule
}

func (f *fieldSession) checkRhythms() error {
	b := f.rules.Rhythms
	cards := careerCards(f.heroes)
	if b.Level <= f.rules.SignatureLevel || b.Level > len(f.rules.Levels) || b.Window <= 0 || len(b.Paths) != len(cards) {
		return fmt.Errorf("invalid career follow-up progression")
	}
	for id, h := range cards {
		r := b.Paths[id]
		switch id {
		case "cleave", "flame", "bloom", "spring", "oath", "barrier":
			if r.Value > 1 || !strings.Contains(r.Detail, "#%") {
				return fmt.Errorf("invalid percentage for career follow-up %s", id)
			}
		default:
			if !strings.Contains(r.Detail, "#s") {
				return fmt.Errorf("invalid duration for career follow-up %s", id)
			}
		}
		if r.Name == "" || r.Value <= 0 || strings.Count(r.Detail, "#") != 1 || r.Distance < 0 || h.Trait == "chain" && (r.Distance <= 0 || r.Distance >= 8) {
			return fmt.Errorf("invalid career follow-up %s", id)
		}
	}
	return nil
}
func (f *fieldSession) rhythmKey(i int) string {
	id := f.Lineup[i]
	return "follow:" + id + ":" + f.hero(id).ClassID
}
func (r rhythmRule) description(window float64) string {
	detail := strings.ReplaceAll(r.Detail, "#", specialtyNumber(r.Value, strings.Contains(r.Detail, "#%")))
	if r.Distance > 0 {
		detail = strings.ReplaceAll(detail, "@", fmt.Sprint(r.Distance))
	}
	return fmt.Sprintf("Once within %.0fs of this skill in combat, %s", window, detail)
}

func (f *fieldSession) rhythmHint(s *fieldSkill) {
	if !s.Upgraded || s.Owner >= f.Progress.Size {
		return
	}
	b := f.rules.Rhythms
	r := b.Paths[f.hero(f.Lineup[s.Owner]).ClassID]
	info := r.Name + " · " + r.description(b.Window)
	if f.heroLevel(f.Lineup[s.Owner]) < b.Level {
		s.NextRank = fmt.Sprintf("Lv %d · %s", b.Level, info)
		return
	}
	s.FollowThrough = info
	if remaining := f.Cooldowns[f.rhythmKey(s.Owner)]; remaining > 0 {
		s.LinkName = r.Name
		s.LinkTime = remaining
	}
}

// Save the window on the individual hero and career. A second signature
// refreshes one opportunity, never a stack. Missed strikes earn nothing.
func (f *fieldSession) startRhythm(id string, first int) {
	if !f.signatures() || !f.inBattle() {
		return
	}
	var i int
	switch id {
	case "slash":
		i = tank
	case "spark":
		i = striker
	case "mend":
		i = healer
	default:
		return
	}
	if f.Progress.HP[i] <= 0 || f.heroLevel(f.Lineup[i]) < f.rules.Rhythms.Level {
		return
	}
	if i != healer {
		actor := strconv.Itoa(i)
		landed := false
		for _, ev := range f.events[first:] {
			if ev.Actor == actor && ev.Kind == id && ev.Amount > 0 {
				landed = true
				break
			}
		}
		if !landed {
			return
		}
	}
	f.Cooldowns[f.rhythmKey(i)] = f.rules.Rhythms.Window
}

// Springwell instead anticipates the next enemy hit. The ally has to
// survive that blow and the healer has to be conscious.
func (f *fieldSession) rippleBase(balance *talentFractions) int {
	return f.scaleTalent(healer, rhythmPower, f.signatureBase(healer), f.rules.Rhythms.Paths["spring"].Value, balance)
}

func (f *fieldSession) rippleAmount(victim, hp int, balance *talentFractions) int {
	amount := f.afterWound(victim, f.rippleBase(balance))
	return f.healingImpactAt(healer, victim, hp, amount, balance)
}

func (f *fieldSession) ripple(victim int) {
	if !f.signatures() || f.Progress.HP[healer] <= 0 || f.Progress.HP[victim] <= 0 || f.hero(f.Lineup[healer]).Trait != "spring" {
		return
	}
	key := f.rhythmKey(healer)
	r := f.rules.Rhythms.Paths["spring"]
	if f.Cooldowns[key] <= 0 || !f.aidVisible(healer, victim) || f.Progress.HP[victim] >= f.member(f.Progress, victim).MaxHP {
		return
	}
	amount := f.rippleAmount(victim, f.Progress.HP[victim], nil)
	if f.healPulse(healer, victim, amount, "ripple") {
		f.rhythmEvent(healer, key, r.Name)
	}
}

// These follow-ups only use successful automatic attacks or automatic heals.
// Links, active spells and follow-ups never trigger one another.
func (f *fieldSession) releaseRhythm(i int, e *foeState, ally int) {
	if !f.signatures() {
		return
	}
	key := f.rhythmKey(i)
	if f.Cooldowns[key] <= 0 || f.Progress.HP[i] <= 0 {
		return
	}
	path := f.hero(f.Lineup[i]).ClassID
	rule := f.rules.Rhythms.Paths[path]
	v := rule.Value
	var profile *tacticProfile
	if i != f.Leader {
		profile = f.followUpProfile(i)
	}
	switch path {
	case "cleave":
		for j := range f.Foes {
			other := &f.Foes[j]
			if other == e || !other.Chasing || other.HP <= 0 || other.Returning || other.dist(f.Members[i]) > f.attackReach(i) || !f.mesh.clear(f.Members[i], other.point) {
				continue
			}
			if f.specialtyStrike(i, other, profile, rhythmPower, f.signatureBase(i), v, "") > 0 {
				f.rhythmEvent(i, key, rule.Name)
				return
			}
		}
		return
	case "ward", "anchor":
		if e.HP <= 0 || e.Remaining > 0 {
			return
		}
		e.Timer += v
	case "leech":
		if f.Progress.HP[i]*2 >= f.member(f.Progress, i).MaxHP {
			v /= 2
		}
		if !f.techniqueRecharge("guard", v) {
			return
		}
	case "flame":
		if e.HP <= 0 || e.HP*2 >= e.MaxHP || f.specialtyStrike(i, e, profile, rhythmPower, f.signatureBase(i), v, "") == 0 {
			return
		}
	case "chain", "song":
		if e.dist(f.Members[i]) < rule.Distance && e.Stun <= 0 && e.Bind <= 0 || !f.techniqueRecharge("spark", v) {
			return
		}
	case "frost":
		if e.HP <= 0 || e.Stun <= 0 || e.Bind >= e.Stun+v {
			return
		}
		e.Bind = e.Stun + v
	case "oath":
		if ally < 0 || !f.refillLowest(i, fieldMaxMana*v) {
			return
		}
	case "barrier":
		if !f.guarded(i) || !f.refillLowest(i, fieldMaxMana*v) {
			return
		}
	case "bloom":
		if ally < 0 {
			return
		}
		base := f.signatureBase(i)
		amount := f.talentDelta(i, rhythmPower, base, v, false)
		var nearest *foeState
		radius := f.attackReach(i)
		for j := range f.Foes {
			other := &f.Foes[j]
			d := other.dist(f.Members[i])
			if other.Chasing && !other.Returning && other.HP > 0 && d <= radius && f.mesh.clear(f.Members[i], other.point) && !f.wardedPatrol(other) && f.allowFollowUp(i, profile, other, amount) {
				nearest, radius = other, d
			}
		}
		if nearest == nil || f.specialtyStrike(i, nearest, nil, rhythmPower, base, v, "") == 0 {
			return
		}
	default:
		return
	}
	f.rhythmEvent(i, key, rule.Name)
}
func (f *fieldSession) rhythmEvent(i int, key, name string) {
	delete(f.Cooldowns, key)
	actor := strconv.Itoa(i)
	f.events = append(f.events, fieldEvent{Actor: actor, Target: actor, Kind: "technique", Label: name})
}

func (f *fieldSession) healerStrike(i int) int {
	power := 4 + f.heroLevel(f.Lineup[i])
	if f.Progress.Size == 1 {
		power += 6
	}
	return power
}

func (f *fieldSession) lastStanding(i int) bool {
	for other := range f.Progress.Size {
		if other != i && f.Progress.HP[other] > 0 {
			return false
		}
	}
	return true
}

// A solo healer used to spend successive turns matching the enemy's
// incoming damage, even while the enemy had only one hit point left.
func (f *fieldSession) prioritizeHeal(i int, target *foeState, canHit bool) bool {
	if !f.lastStanding(i) {
		return true
	}
	hp, capHP := f.Progress.HP[i], f.member(f.Progress, i).MaxHP
	if hp >= capHP*2/3 {
		return false
	}
	if !canHit {
		return true
	}
	damage, _ := f.projectAttack(i, target, f.healerStrike(i), "attack")
	if target.HP <= damage {
		return false
	}
	return hp*3 < capHP || f.Cooldowns["solo-mend"] <= 0
}

func (f *fieldSession) clearRhythms() {
	delete(f.Cooldowns, soloHealingPause)
	delete(f.Cooldowns, "solo-mend")
	for key := range f.Cooldowns {
		if strings.HasPrefix(key, "follow:") || strings.HasPrefix(key, partyHealingKey) {
			delete(f.Cooldowns, key)
		}
	}
}
