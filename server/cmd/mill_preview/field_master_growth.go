package main

import "math"

const greenKey = "green_shoots:"

func (f *fieldSession) greenPulse() int {
	if d := f.stance(healer, "mend"); d != nil && d.Class == "bloom" && f.Progress.HP[healer] > 0 {
		return max(1, ((11+f.heroLevel(f.Lineup[healer]))*d.Pulse+50)/100)
	}
	return 0
}

func pendingPulses(left float64) int {
	return max(0, int(math.Ceil(left-impactTolerance)))
}

func (f *fieldSession) greenTick(dt float64) {
	if !f.signatures() {
		return
	}
	for j, id := range f.Lineup {
		key := greenKey + id
		left, ok := f.Cooldowns[key]
		if !ok {
			continue
		}
		if left <= impactTolerance || f.Progress.HP[j] <= 0 {
			delete(f.Cooldowns, key)
		}
		if f.Progress.HP[j] <= 0 || pendingPulses(left) == pendingPulses(left+dt) {
			continue
		}
		if amount := f.greenPulse(); amount > 0 {
			f.restoreHealth(healer, j, amount, true, "")
			f.dirty = true
		}
	}
}

func (party *impactParty) previewGreen(f *fieldSession, elapsed float64) {
	if !f.signatures() {
		return
	}
	for j, id := range f.Lineup {
		left := f.Cooldowns[greenKey+id]
		if left <= 0 {
			continue
		}
		seq := &party[j]
		due := pendingPulses(left) - pendingPulses(left-elapsed)
		for seq.greenSpent < due {
			at := left - float64(pendingPulses(left)-1-seq.greenSpent)
			seq.greenSpent++
			hp := f.Progress.HP[j] + seq.healing - seq.netLoss()
			if hp > 0 && party[healer].netLoss() < f.Progress.HP[healer]+party[healer].healing {
				amount := seq.afterWound(f, j, f.greenPulse(), impactTick(at))
				seq.recovered += min(amount, max(0, f.member(f.Progress, j).MaxHP-hp))
			}
		}
	}
}
