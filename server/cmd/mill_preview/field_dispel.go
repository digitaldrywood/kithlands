package main

import "strconv"

func (f *fieldSession) dispelTarget(i int, kinds []string) (int, string) {
	best, key, longest := -1, "", 0.0
	for j, id := range f.Lineup[:f.Progress.Size] {
		if f.Progress.HP[j] <= 0 || f.Members[i].dist(f.Members[j]) > formationTether {
			continue
		}
		for _, kind := range kinds {
			effect := kind + ":" + id
			left := f.Cooldowns[effect]
			if left > longest && left <= 11 && f.aidVisible(i, j) {
				best, key, longest = j, effect, left
			}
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
