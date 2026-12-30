package main

import "slices"

func (f *fieldSession) nightView() *nightView {
	if !f.nightRolling() || f.inChoir(f.anchor()) {
		return nil
	}
	d := f.secondToll.coal.Night
	stage := f.Marks[nightEvent]
	at := d.cart
	if s := f.nightBattle(); s != nil && (f.Marks[nightWave] > 0 || f.Marks[nightQueue] > 0) {
		at = f.place(s.Site).point
	} else if at == (point{}) {
		at = f.anchor()
	}
	clear := func(candidate point) bool {
		for _, p := range f.Members[:f.Progress.Size] {
			if candidate.dist(p) < 1.8 {
				return false
			}
		}
		return f.mesh.clear(at, candidate)
	}
	if !clear(at) {
		back := point{0, 2.3}
		if stage > 1 {
			from := f.place(d.Stages[stage-2].Site).point
			if distance := at.dist(from); distance > .1 {
				back = from.sub(at).mul(2.3 / distance)
			}
		}
		side := point{-back.Z, back.X}
		for _, delta := range [...]point{back, side, side.mul(-1), back.mul(-1), side.add(back), side.sub(back), back.sub(side), back.add(side).mul(-1)} {
			if candidate := at.add(delta); clear(candidate) {
				at = candidate
				break
			}
		}
	}
	return &nightView{at, stage}
}

func (f *fieldSession) clearNightLoad() {
	for _, id := range [...]string{nightTools, nightAid, nightWave, nightQueue, nightTreat} {
		delete(f.Marks, id)
	}
	d := f.secondToll.coal.Night
	d.open = false
	d.cart = point{}
}

func (f *fieldSession) abortNight() {
	if !f.nightRolling() {
		return
	}
	f.clearNightLoad()
	delete(f.Marks, nightEvent)
	f.prepareSow()
	f.dirty = true
	f.Progress.Message = f.secondToll.coal.Night.Lost
}

func (f *fieldSession) nightDormant(id string) bool {
	s := f.nightBattle()
	if s == nil {
		return true
	}
	i := slices.Index(s.Foes, id)
	return i < 0 || f.Marks[nightWave]&(1<<i) == 0
}

func (f *fieldSession) startNightFight(verb string) {
	s := f.nightBattle()
	if s == nil || f.Marks[nightWave] != 0 {
		return
	}
	if pending := f.Marks[nightQueue]; pending != 0 {
		if verb == "divert" && pending == 4 && f.nightSpare(s.Item) && f.take(s.Item, 1) {
			delete(f.Marks, nightQueue)
			f.finishNightStop()
		} else if verb == "release" && (pending == 6 || pending == 4 || pending == 1 && f.canSmokeBowl()) {
			bit := pending & -pending
			f.Marks[nightQueue] &^= bit
			f.callNight(s, bit)
			f.Progress.Message = f.secondToll.coal.Night.Hold
		}
		return
	}
	first, next := 3, 4
	switch verb {
	case "smoke":
		if !f.canSmokeBowl() {
			return
		}
		first, next = 2, 1
	case "pack":
	case "lure":
		if !f.nightSpare(s.Item) || !f.take(s.Item, 1) {
			return
		}
		next = 0
	case "split":
		if f.Marks[nightTools] < 1 {
			return
		}
		f.Marks[nightTools]--
		first, next = 1, 6
	case "kit":
		if f.Marks[nightAid] < 1 {
			return
		}
		f.Marks[nightAid]--
		f.Marks[nightTreat] = 1
	default:
		return
	}
	d := f.secondToll.coal.Night
	d.cart = f.place(s.Site).point
	f.Marks[nightQueue] = next
	f.callNight(s, first)
	f.Progress.Message = d.Hold
	if verb == "smoke" {
		f.Progress.Message = d.Root.Smoke
	}
}

func (f *fieldSession) callNight(s *nightStage, mask int) {
	f.Marks[nightWave] |= mask
	for i, id := range s.Foes {
		if mask&(1<<i) == 0 {
			continue
		}
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Chasing = true
			e.Muster = s.Site
			if f.Target == "" {
				f.Target = id
			}
		}
	}
}

func (f *fieldSession) nightDefeat(id string) {
	s := f.nightBattle()
	if s == nil || f.nightDormant(id) {
		return
	}
	d := f.secondToll.coal.Night
	f.Marks[nightWave] &^= 1 << slices.Index(s.Foes, id)
	f.dirty = true
	if f.Marks[nightTreat] == 1 {
		delete(f.Marks, nightTreat)
		for i := range f.Progress.Size {
			if f.Progress.HP[i] > 0 {
				f.restoreHealth(f.Leader, i, (d.Percent*f.member(f.Progress, i).MaxHP+50)/100, true, "")
				f.Mana[i] = min(fieldMaxMana, f.Mana[i]+fieldMaxMana*float64(d.Percent)/100)
			}
		}
	}
	if pending := f.Marks[nightQueue]; pending != 0 {
		if f.Marks[nightWave] == 0 {
			f.Progress.Message = d.Paused
			if pending == 1 {
				f.Progress.Message = d.Root.Gate
			}
			return
		}
		bit := pending & -pending
		f.Marks[nightQueue] &^= bit
		f.callNight(s, bit)
	}
	if f.Marks[nightWave] > 0 {
		for _, id := range s.Foes {
			if f.Target == "" && !f.nightDormant(id) {
				f.Target = id
			}
		}
		return
	}
	f.finishNightStop()
}

func (f *fieldSession) finishNightStop() {
	d := f.secondToll.coal.Night
	f.questItem(nightEvent, 1)
	f.Progress.Message = d.Assign
	if next := f.nightBattle(); next != nil {
		f.Progress.Message = next.Task
	}
}

func (f *fieldSession) advanceNight() {
	if !f.nightRolling() {
		return
	}
	at := f.anchor()
	if !f.inCoal(at) || f.inChoir(at) || f.departed() {
		f.abortNight()
		return
	}
	d := f.secondToll.coal.Night
	if wave := f.Marks[nightWave]; wave > 0 || f.Marks[nightQueue] > 0 {
		s := f.nightBattle()
		if s == nil || wave > 7 {
			f.abortNight()
			return
		}
		d.cart = f.place(s.Site).point
		if at.dist(d.cart) > musterRadius {
			f.abortNight()
			return
		}
		for i, id := range s.Foes {
			if wave&(1<<i) != 0 {
				if e := f.foe(id); e == nil || !e.Chasing {
					f.abortNight()
					return
				}
			}
		}
		return
	}
	if d.cart == (point{}) || !f.mesh.clear(d.cart, at) {
		d.cart = at
	} else if distance := d.cart.dist(at); distance > 2 {
		d.cart = d.cart.toward(at, distance-2)
	}
}
