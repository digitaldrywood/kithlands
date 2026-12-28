package main

import (
	"fmt"
	"maps"
	"strings"
)

// Project only this paid cast. Movement, injury and control changes can all
// change the recipients between snapshots, so never save these amounts.
func (f *fieldSession) incomingMend() (gain [enemyID]int) {
	i := f.roleIndex(healer)
	if i < 0 || f.Progress.HP[i] <= 0 {
		return
	}
	automatic := false
	targetID, remaining := f.CastTarget, f.Casting.Remaining
	if f.CastID != "mend" || remaining <= 0 {
		cast := f.Support[i]
		if cast.ID != "mend" || cast.Remaining <= 0 || cast.Owner != f.Lineup[i] {
			return
		}
		automatic = !cast.Manual
		targetID, remaining = cast.Target, cast.Remaining
	}

	patient, _ := strings.CutPrefix(targetID, "ally:")
	return f.projectMendAfter(i, automatic, patient, remaining)
}

func (f *fieldSession) previewDirectedMend(s fieldSkill, party []fieldMember) {
	if !s.Basic || !s.Learned || len(party) < 2 || s.Owner >= len(party) {
		return
	}
	for slot, m := range party {
		if m.HP <= 0 || m.HP >= m.MaxHP {
			continue
		}
		if reason := f.patientReason(s, slot); reason != "" {
			if !strings.HasPrefix(reason, s.Name+" ") {
				reason = s.Name + " · " + reason
			}
			party[slot].MendPreview = reason
			continue
		}
		gain := f.projectMendAfter(s.Owner, false, f.Lineup[slot], s.Duration)[slot]
		party[slot].MendGain = gain
		party[slot].MendPreview = fmt.Sprintf("%s · +%d HP · %d → %d / %d", s.Name, gain, m.HP, m.HP+gain, m.MaxHP)
	}
}

func (f *fieldSession) mendForecast(s fieldSkill, party []fieldMember) string {
	if !s.Learned || s.Locked || s.Reason != "" {
		return ""
	}
	count, total, recipient := 0, 0, 0
	for target, gain := range f.projectMendAfter(s.Owner, false, "", s.Duration) {
		if gain > 0 {
			count++
			total += gain
			recipient = target
		}
	}
	switch count {
	case 0:
		if f.lessonPatientInReach(s.Owner) {
			return f.lessonActor().Hint
		}
		if f.injured(f.Progress) < 0 {
			return "Living allies at full health"
		}
		return ""
	case 1:
		return recoveryForecast(party[recipient], total)
	default:
		return fmt.Sprintf("%d allies   ·   +%d HP total", count, total)
	}
}

func recoveryForecast(m fieldMember, gain int) string {
	return fmt.Sprintf("%s   +%d HP   ·   %d → %d / %d", m.Name, gain, m.HP, m.HP+gain, m.MaxHP)
}

func (f *fieldSession) previewPotion(s *fieldSkill, party []fieldMember) {
	s.Potion = &potionPreview{Count: f.Progress.Potions, Recipient: -1}
	if !s.Learned || s.Locked || s.Reason != "" {
		return
	}
	i := f.injured(f.Progress)
	if i < 0 {
		s.Forecast = "Living allies at full health"
		return
	}
	s.Potion.Recipient = i
	projected := f.Progress
	f.aid(&projected, i, i, f.data.ConsumableByID(f.Potion).Value)
	s.Forecast = recoveryForecast(party[i], projected.HP[i]-f.Progress.HP[i])
}

func (f *fieldSession) mendTimers(delay float64) map[string]float64 {
	if delay <= 0 {
		return nil
	}
	var timers map[string]float64
	for _, id := range f.Lineup[:f.Progress.Size] {
		for _, key := range []string{"wound:" + id, "deep:" + id, "disease:" + id} {
			if left := f.Cooldowns[key]; left > 0 && expiresBeforeImpact(left, delay) {
				if timers == nil {
					timers = maps.Clone(f.Cooldowns)
				}
				delete(timers, key)
			}
		}
	}
	return timers
}

func (f *fieldSession) mendPreview(delay float64) *fieldSession {
	if timers := f.mendTimers(delay); timers != nil {
		preview := *f
		preview.Cooldowns = timers
		return &preview
	}
	return f
}

func (f *fieldSession) projectMend(i int, automatic bool, patient string) [enemyID]int {
	return f.projectMendAfter(i, automatic, patient, 0)
}

func (f *fieldSession) projectMendAfter(i int, automatic bool, patient string, delay float64) (gain [enemyID]int) {
	f = f.mendPreview(delay)
	level := f.heroLevel(f.Lineup[i])
	amounts := f.mendAmountsFor(i, level, f.signatures(), automatic, patient)
	projected := f.projectHealing(i, amounts, f.incomingNectar(i, automatic, delay))
	for target := range f.Progress.Size {
		gain[target] = max(0, projected.HP[target]-f.Progress.HP[target])
	}
	return
}

func (f *fieldSession) projectHealing(i int, amounts [enemyID]int, nectar int) state {
	projected := f.Progress
	balance := f.talentBalance(i)
	for target, amount := range amounts {
		if amount == 0 || projected.HP[target] <= 0 {
			continue
		}
		f.applyHealing(&projected, i, target, f.healValue(i, target, amount, &balance))
	}
	if nectar > 0 {
		for target := range f.Progress.Size {
			pulse := f.nectarHealing(i, target, projected.HP[target], nectar, &balance)
			if pulse > 0 {
				f.applyHealing(&projected, i, target, pulse)
			}
		}
	}
	return projected
}

func (f *fieldSession) incomingNectar(i int, automatic bool, delay float64) int {
	if f.hero(f.Lineup[i]).Trait != "bloom" {
		return 0
	}
	k := f.startTechnique("mend", nil, automatic)
	if k.Effect != "nectar" {
		return 0
	}
	// Threat checks may write a companion decision. Keep that array local.
	probe := *f
	if !probe.bloomAllowed(i, automatic, delay) {
		return 0
	}
	hits := 0
	for j := range f.Foes {
		e := &f.Foes[j]
		if f.bloomTarget(i, e) && !f.wardedPatrol(e) {
			hits++
		}
	}
	return k.nectarAmount(f, hits, false)
}
