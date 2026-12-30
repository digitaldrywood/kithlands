package main

import (
	"fmt"
	"slices"
)

const (
	craneGuard   = "shoal_hookman"
	craneArcher  = "shoal_bowman"
	craneAttack  = "crane:attack"
	craneOutcome = "crane:crew"
	craneServed  = "crane:served"
	craneLine    = "crane:line"
	craneBelayed = 4
)

type craneRescue struct {
	Relay struct {
		Seconds             float64
		Turns               [3]string
		Warning, Held, Quay [2]string
		Missed              [4]string
		Landing             string
	}
	Lead, Task, Offer, Hook, Need, Hold, Split, Full, Claim string
	Choices, Results                                        [4]string
	Gifts                                                   [2]string
}

func craneBit(id string) int {
	switch id {
	case craneGuard:
		return 1
	case craneArcher:
		return 2
	}
	return 0
}

func (f *fieldSession) craneHouse() fieldSite {
	return f.place(f.secondToll.shoals.Jobs[11].Steps[2].Site)
}

func (f *fieldSession) checkCrane() error {
	d := &f.secondToll.shoals.Crane
	if slices.Contains([]string{d.Lead, d.Task, d.Offer, d.Hook, d.Need, d.Hold, d.Split, d.Full, d.Claim}, "") || slices.Contains(d.Choices[:], "") || slices.Contains(d.Results[:], "") ||
		f.material(d.Gifts[0]).Use != "Eat" || f.material(d.Gifts[1]).Use != "Drink" {
		return fmt.Errorf("missing crane rescue choices")
	}
	r := d.Relay
	if r.Seconds <= 0 || slices.Contains(slices.Concat(r.Turns[:], r.Warning[:], r.Held[:], r.Quay[:], r.Missed[:], []string{r.Landing}), "") {
		return fmt.Errorf("missing crane relay")
	}
	site := f.craneHouse()
	seen := 0
	for _, p := range f.world.Patrols {
		if bit := craneBit(p.ID); bit != 0 {
			if p.Level != 18 || p.Opener == nil || p.FollowUp == nil || !f.mesh.clear(site.point, p.point) || p.dist(site.point) > musterRadius {
				return fmt.Errorf("invalid crane sentry %s", p.ID)
			}
			seen |= bit
		}
	}
	if seen != 3 {
		return fmt.Errorf("missing crane sentries")
	}
	return nil
}

func (f *fieldSession) craneStep(s riverStep) riverStep {
	d := &f.secondToll.shoals.Crane
	s.Task, s.Line = d.Task, d.Offer
	if f.Progress.Size > 1 {
		s.Line += " " + d.Hook
	}
	s.Choices = d.Choices[:]
	if f.Marks[mintParcel] == craneParcel || f.Marks[rescueBillet] != 0 {
		s.Choices = append([]string(nil), s.Choices...)
		s.Choices[3] = f.secondToll.mint.Board.Guild.Crane
		if f.Marks[mintParcel] == craneParcel {
			s.Choices[3] = f.secondToll.mint.Board.Use[0]
		}
	} else if !f.spareBait() {
		s.Line += " " + d.Need
		s.Choices = s.Choices[:3]
	}
	return s
}

func (f *fieldSession) returnCraneHook(e *foeState, tine *patrolStrike) bool {
	if f.Marks[craneOutcome] != 1 || f.Marks[craneAttack] != 1 || tine == nil {
		return false
	}
	count, far, target := 0, -1., point{}
	for i := range f.Progress.Size {
		if e.Threat[i] <= 0 || !f.threatCandidate(e, i) {
			continue
		}
		count++
		if gap := e.dist(f.Members[i]); gap > far {
			target, far = f.Members[i], gap
		}
	}
	if count < 2 {
		return false
	}
	f.markCast(e, tine.Name, tine.Windup, tine.Radius, target)
	return true
}

func (f *fieldSession) startCrane(k int) {
	d := &f.secondToll.shoals
	q := d.Jobs[11].Quest
	if f.Marks[craneOutcome] != 0 || f.inBattle() || f.departed() || !f.near(f.craneHouse()) || k < 0 || k > 3 {
		return
	}
	mask := k + 1
	if k == 3 {
		if f.Marks[mintParcel] == craneParcel {
			f.Marks[mintParcel] = spentParcel
		} else if f.Marks[rescueBillet] == 0 && (!f.spareBait() || !f.take(d.Canvas.Item, 1)) {
			return
		}
		mask = craneBelayed | 1
	}
	f.questItem(q.Event, 1)
	f.Marks[craneOutcome] = min(3, k+1)
	f.Marks[craneAttack] = mask
	f.rider = ""
	for _, id := range []string{craneArcher, craneGuard} {
		if mask&craneBit(id) != 0 {
			f.wakeCraneGuard(id)
		}
	}
	f.Progress.Message = d.Crane.Hold
	f.dirty = true
}

func (f *fieldSession) wakeCraneGuard(id string) {
	f.revivePatrol(id)
	if e := f.foe(id); e != nil {
		e.Muster = f.craneHouse().ID
		e.Chasing = true
		f.Target = id
	}
}

func (f *fieldSession) finishCraneGuard(bit int) {
	mask := f.Marks[craneAttack]
	if mask&bit == 0 {
		return
	}
	mask &^= bit
	d := &f.secondToll.shoals.Crane
	f.dirty = true
	switch mask {
	case craneBelayed:
		f.Marks[craneAttack] = 2
		f.wakeCraneGuard(craneArcher)
		f.Progress.Message = d.Split
	case 0:
		delete(f.Marks, craneAttack)
		f.Progress.Message = f.craneReport()
		if f.Marks[craneOutcome] == 3 {
			f.stampGuildRing(craneParcel)
		}
	default:
		f.Marks[craneAttack] = mask
	}
}

func (f *fieldSession) craneReport() string {
	if f.Marks[craneAttack] != 0 {
		return f.secondToll.shoals.Crane.Hold
	}
	if i := f.Marks[craneOutcome]; i >= 1 && i <= 4 {
		return f.secondToll.shoals.Crane.Results[i-1]
	}
	return ""
}

func (f *fieldSession) checkCraneLine() {
	for _, id := range []string{craneGuard, craneArcher} {
		if f.Marks[craneAttack]&craneBit(id) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			f.abandonCrane()
			return
		}
	}
}

func (f *fieldSession) abandonCrane() {
	if f.Marks[craneAttack] == 0 {
		return
	}
	delete(f.Marks, craneAttack)
	f.Marks[craneOutcome] = 4
	f.prepareLightship()
	f.Progress.Message = f.craneReport()
	f.dirty = true
}

func (f *fieldSession) craneHands() int {
	k := f.Marks[craneOutcome]
	if k < 1 || k > 3 || f.Marks[craneAttack] != 0 || !f.done("shoal_hold") {
		return 0
	}
	return k
}

func (f *fieldSession) cranePlan() string {
	if k := f.craneHands(); k != 0 && f.Marks[craneLine] == 0 {
		return f.secondToll.shoals.Crane.Relay.Turns[k-1]
	}
	return ""
}

func (f *fieldSession) craneSide(id string) int {
	bit := lightGuardBit(id)
	if bit == 0 || f.Marks[lightPending] != 3 || f.Marks[lightGuards]&bit == 0 || f.Marks[craneLine] != 0 || f.craneHands()&bit == 0 {
		return 0
	}
	return bit
}

func (f *fieldSession) catchCraneLine(e *foeState) {
	if bit := f.craneSide(e.ID); bit != 0 {
		r := &f.secondToll.shoals.Crane.Relay
		f.questItem(craneLine, bit)
		e.Stun += r.Seconds
		e.Status = "Stunned"
		f.Progress.Message = r.Held[bit-1]
	}
}

func (f *fieldSession) craneHome() string {
	k := f.Marks[craneOutcome]
	if k < 1 || k > 4 || !f.done("shoal_hold") {
		return ""
	}
	r := &f.secondToll.shoals.Crane.Relay
	report := r.Missed[k-1]
	if side := f.Marks[craneLine]; side == 1 || side == 2 {
		report = r.Quay[side-1]
	}
	if f.Marks[rescueSeal] == craneParcel {
		report += " " + f.secondToll.mint.Board.Guild.Coast
	}
	return report
}

func (f *fieldSession) craneLanding() bool {
	return f.done("shoal_light") && f.craneHands()&f.Marks[craneLine] != 0
}

func (f *fieldSession) craneGift(d *drydockFishery) int {
	k := f.Marks[craneOutcome]
	if k < 1 || k > 3 || f.Marks[craneAttack] != 0 || f.Marks[craneServed] != 0 || !f.done(d.Quest.After) {
		return 0
	}
	return k
}

func (f *fieldSession) craneMenu(d *drydockFishery, c *councilCard, add func(string, string)) {
	k := f.craneGift(d)
	if k == 0 {
		return
	}
	r := &f.secondToll.shoals.Crane
	var gift string
	if k == 3 {
		if f.PackedMeal != "" {
			c.Clue += " " + r.Full
			return
		}
		gift = f.smokeMeal(d.Smoking.Meals[0])
	} else {
		gift = f.material(r.Gifts[k-1]).Name
	}
	add("crane", fmt.Sprintf(r.Claim, gift))
}

func (f *fieldSession) serveCrane(d *drydockFishery) {
	if !f.near(f.place(d.Smokehouse)) || f.inBattle() || f.departed() {
		return
	}
	f.collectCrewShare(d)
}

func (f *fieldSession) collectCrewShare(d *drydockFishery) {
	k := f.craneGift(d)
	if k == 0 {
		return
	}
	if k == 3 {
		if f.PackedMeal != "" {
			return
		}
		f.keepBatch(f.economy.Provisions[d.Smoking.Meals[0]])
	} else {
		item := f.secondToll.shoals.Crane.Gifts[k-1]
		if !f.roomFor(item) {
			return
		}
		f.give(item, 1)
		f.Progress.Message = f.material(item).Name + " ×1"
	}
	f.questItem(craneServed, 1)
	f.dirty = true
}
