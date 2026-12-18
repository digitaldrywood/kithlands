package main

import "strings"

// Project only this paid cast. Movement, injury and control changes can all
// change the recipients between snapshots, so never save these amounts.
func (f *fieldSession) incomingMend() (gain [enemyID]int) {
	i := f.roleIndex(healer)
	if i < 0 || f.Progress.HP[i] <= 0 {
		return
	}
	automatic := false
	targetID := f.CastTarget
	if f.CastID != "mend" || f.Casting.Remaining <= 0 {
		cast := f.Support[i]
		if cast.ID != "mend" || cast.Remaining <= 0 || cast.Owner != f.Lineup[i] {
			return
		}
		automatic = !cast.Manual
		targetID = cast.Target
	}

	level := f.heroLevel(f.Lineup[i])
	projected := f.Progress
	nectar := f.incomingNectar(i, automatic)
	patient, _ := strings.CutPrefix(targetID, "ally:")
	for target, amount := range f.mendAmountsFor(i, level, f.signatures(), automatic, patient) {
		if amount == 0 || projected.HP[target] <= 0 {
			continue
		}
		f.aid(&projected, i, target, f.healingAmount(i, target, amount))
		if nectar > 0 {
			// A technique is a separate pulse with its own wound rounding.
			f.aid(&projected, i, target, nectar)
		}
		gain[target] = max(0, projected.HP[target]-f.Progress.HP[target])
	}
	return
}

func (f *fieldSession) incomingNectar(i int, automatic bool) int {
	if f.hero(f.Lineup[i]).Trait != "bloom" {
		return 0
	}
	k := f.startTechnique("mend", nil, automatic)
	if k.Effect != "nectar" {
		return 0
	}
	// Threat checks may write a companion decision. Keep that array local.
	probe := *f
	if !probe.bloomAllowed(i, automatic) {
		return 0
	}
	hits := 0
	for j := range f.Foes {
		e := &f.Foes[j]
		if f.bloomTarget(i, e) && !f.wardedPatrol(e) {
			hits++
		}
	}
	return k.nectarAmount(hits)
}
