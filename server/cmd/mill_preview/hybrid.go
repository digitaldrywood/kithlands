package main

import "strings"

// Choose before the group heal changes the health order. At full health,
// cover the first living ally in formation exposed to an incoming cast.
func (f *fieldSession) protectTarget(i int) int {
	if j := f.visiblePatient(i, 100); j >= 0 {
		return j
	}
	fallback := -1
	for j := range f.Progress.Size {
		if f.Progress.HP[j] <= 0 || !f.aidVisible(i, j) {
			continue
		}
		if fallback < 0 {
			fallback = j
		}
		for k := range f.Foes {
			e := &f.Foes[k]
			if e.Radius > 0 && f.threatensParty(e) && f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
				return j
			}
		}
	}
	return fallback
}

func (f *fieldSession) clearIntercede() {
	for key := range f.Cooldowns {
		if strings.HasPrefix(key, "intercede:") {
			delete(f.Cooldowns, key)
		}
	}
}
func (f *fieldSession) intercede(i int) {
	f.clearIntercede()
	if j := f.protectTarget(i); j >= 0 {
		f.Cooldowns["intercede:"+f.Lineup[j]] = f.veilDuration(i)
	}
}
func (f *fieldSession) absorbIntercede(j, amount int) int {
	key := "intercede:" + f.Lineup[j]
	if amount <= 0 || f.Cooldowns[key] <= 0 {
		return amount
	}
	delete(f.Cooldowns, key)
	_, prevent := f.protection(f.roleIndex(healer))
	return max(1, amount-prevent)
}

func (f *fieldSession) protection(i int) (string, int) {
	if i < 0 || f.classEffect(i).Prevent == 0 {
		return "", 0
	}
	if !f.signatures() {
		a := f.rules.Apprentice["oath"]
		return a.Name, a.Amount
	}
	return f.hero(f.Lineup[i]).Signature, f.classEffect(i).Prevent
}

func (f *fieldSession) lockdown(target *foeState) {
	effect := f.classEffect(tank)
	duration := effect.Seconds + f.talent(tank, "brace")
	pos := f.Members[tank]
	for j := range f.Foes {
		e := &f.Foes[j]
		if e.HP > 0 && !e.Returning && (e == target || e.Chasing) && e.dist(pos) <= effect.Radius && f.mesh.clear(pos, e.point) {
			e.Bind = max(e.Bind, duration)
		}
	}
}
