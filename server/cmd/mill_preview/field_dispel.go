package main

import "strconv"

func (f *fieldSession) sealTarget(m fieldItem) (int, string, string) {
	if blocked := f.instantSupplyBlock(m); blocked != "" {
		return -1, "", blocked
	}
	target, key := f.dispelWithin(f.Leader, []string{m.Dispel}, afflictionDuration)
	if target < 0 {
		return -1, "", "No nearby " + m.Dispel
	}
	return target, key, ""
}

func (f *fieldSession) breakSeal(m fieldItem) {
	target, key, blocked := f.sealTarget(m)
	if blocked != "" {
		f.Progress.Message = blocked
		return
	}
	if !f.take(m.ID, 1) {
		return
	}
	delete(f.Cooldowns, key)
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: strconv.Itoa(target), Kind: "ward"})
	f.Progress.Message = f.hero(f.Lineup[target]).Name + " · " + m.Dispel + " lifted"
	f.dirty = true
}

func (f *fieldSession) dispelTarget(i int, kinds []string) (int, string) {
	return f.dispelWithin(i, kinds, afflictionDuration-1)
}

func (f *fieldSession) dispelWithin(i int, kinds []string, through float64) (int, string) {
	best, key, longest := -1, "", 0.0
	health, capacity := 0, 0
	for j, id := range f.Lineup[:f.Progress.Size] {
		hp := f.Progress.HP[j]
		if hp <= 0 || f.Members[i].dist(f.Members[j]) > formationTether {
			continue
		}
		var candidate string
		var duration float64
		for _, kind := range kinds {
			effect := kind + ":" + id
			if left := f.Cooldowns[effect]; left > duration && left <= through {
				candidate, duration = effect, left
			}
		}
		if candidate == "" || !f.aidVisible(i, j) {
			continue
		}
		maxHP := f.member(f.Progress, j).MaxHP
		if best < 0 || hp*capacity < health*maxHP || hp*capacity == health*maxHP && duration > longest {
			best, key, longest = j, candidate, duration
			health, capacity = hp, maxHP
		}
	}
	return best, key
}

func (f *fieldSession) autoDispel() {
	const cost = 8
	if len(f.Profiles) == 0 || f.departed() || f.ReturningGrace > 0 || f.rider != "" || f.drillSeed != nil {
		return
	}
	for i, caster := range f.Lineup[:f.Progress.Size] {
		pair := f.Profiles[caster]
		if !pair.Normal.Dispel && !pair.Boss.Dispel || f.Progress.HP[i] <= 0 || f.Cooldowns["recovery:"+caster] > 0 || f.Cooldowns["dispel:"+caster] > 0 {
			continue
		}
		b := f.blessings[f.hero(caster).ClassID]
		if len(b.Dispels) == 0 || f.channeling(i) || i == f.Leader && (f.gathering != "" || f.helping != "") {
			continue
		}
		j, key := f.dispelTarget(i, b.Dispels)
		if j < 0 || f.heroLevel(caster) < b.level {
			continue
		}
		p, active := f.activeProfile(i)
		if !active || !p.Dispel || f.Mana[i] < float64(p.Mana+cost) || f.holdingCooldowns(p, false) {
			continue
		}
		if f.decisions[i] == "Healing" || f.triageBelow(i, p.Heal) >= 0 {
			continue
		}
		for k := range f.Foes {
			if f.threatensParty(&f.Foes[k]) {
				return
			}
		}
		delete(f.Cooldowns, key)
		f.spendMana(i, cost)
		f.Cooldowns["recovery:"+caster] = b.recovery
		f.Cooldowns["dispel:"+caster] = 6
		f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(i), Target: strconv.Itoa(j), Kind: "ward"})
		f.dirty = true
	}
}
