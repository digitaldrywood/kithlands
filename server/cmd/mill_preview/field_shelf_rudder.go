package main

import (
	"fmt"
	"slices"
)

const (
	shelfKnock   = "shelf_knock"
	shelfDecoy   = "shelf_decoy"
	knockJob     = 31
	decoyJob     = 32
	launchMode   = "shelf:chart"
	launchActive = "shelf:challenge"
	launchDown   = "shelf:cleared"
	launchSlip   = shelfPrefix + "baitboat"
)

var landingIDs = [...]string{shelfPrefix + "yawl", shelfPrefix + "dory"}
var launchFoes = [...]string{"shelf_writ", "shelf_howler"}

type shelfRudderDef struct {
	Night, Charts, West, East, Ending, Benefit, Call []string
	Linked, Resume                                   riverStep
	Battle, Sail                                     string
}

func (f *fieldSession) checkRudder() error {
	d := &f.secondToll.shelf
	r := d.Rudder
	for _, set := range [][]string{r.Night, r.Charts, r.West, r.East} {
		if len(set) != 2 || slices.Contains(set, "") {
			return fmt.Errorf("missing rudder clue")
		}
	}
	for _, set := range [][]string{r.Ending, r.Benefit, r.Call} {
		if len(set) != 3 || slices.Contains(set, "") {
			return fmt.Errorf("missing launch outcome")
		}
	}
	for _, id := range launchFoes {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id && p.Level == 20 && p.dist(f.place(launchSlip).point) < 5 }) {
			return fmt.Errorf("missing launch patrol %s", id)
		}
	}
	if len(d.Jobs[knockJob].Reverse) != 2 || len(d.Jobs[decoyJob].Reverse) != 2 || r.Battle == "" || r.Sail == "" || len(r.Linked.Choices) != 2 || r.Linked.Site != launchSlip || r.Resume.Site != launchSlip {
		return fmt.Errorf("incomplete launch")
	}
	return nil
}

func (f *fieldSession) launchOutcome() int {
	if f.Marks[launchMode] == 2 {
		return 3
	}
	return 1 << f.shoalIndex(shelfNight)
}

func (f *fieldSession) launchMask() int {
	if !f.done(shelfDecoy) {
		return 0
	}
	return f.launchOutcome()
}

func (f *fieldSession) rudderDetails(q *questDef) {
	r := &f.secondToll.shelf.Rudder
	if q.ID == shelfKnock {
		q.Description += " " + r.Night[f.shoalIndex(shelfNight)]
		return
	}
	q.Description += " " + r.Charts[f.shoalIndex(shelfRope)]
	if f.Marks[launchMode] != 0 {
		k := f.launchOutcome() - 1
		q.ReadyLine, q.Coda, q.Benefit = r.Ending[k], r.Ending[k], r.Benefit[k]
	}
}

func (f *fieldSession) rudderStep(i, n int) riverStep {
	d := &f.secondToll.shelf
	r := &d.Rudder
	j := &d.Jobs[i]
	s := j.Steps[n]
	side := f.shoalIndex(shelfNight)
	if i == knockJob {
		switch n {
		case 0:
			s.Line += " " + r.West[side]
		case 1:
			s.Line = r.West[side] + " " + r.East[side] + " " + s.Line
			s.Correct = side
		default:
			if side == 1 {
				return j.Reverse[n-2]
			}
		}
		return s
	}
	switch n {
	case 0, 4:
		if side == 1 {
			return j.Reverse[n/4]
		}
	case 2:
		if f.Marks[launchMode] == 2 {
			return r.Linked
		}
	case 3:
		if f.Marks[launchActive] != 0 {
			s.Task = r.Battle
		} else if left := 3 &^ f.Marks[launchDown]; left != 0 {
			if left == 3 && f.Marks[launchMode] == 1 {
				return j.Steps[2]
			}
			s = r.Resume
			s.Choices = []string{r.Call[left-1]}
			if left == 3 {
				s.Choices = append(s.Choices, r.Linked.Choices[1])
			}
		}
	}
	return s
}

func (f *fieldSession) callLaunch(mask int) {
	f.Marks[launchActive] = mask
	for k, id := range launchFoes {
		if mask&(1<<k) != 0 {
			f.revivePatrol(id)
		}
	}
	f.dirty = true
}

func (f *fieldSession) decoyWork(q questDef, n, k int) bool {
	linked := f.Marks[launchMode] == 2
	switch n {
	case 1:
		f.Marks[launchMode] = k + 1
	case 2:
		if linked {
			if k == 1 {
				f.replanLaunch(q, n)
				return false
			}
			f.callLaunch(3)
		} else {
			f.callLaunch(1 << k)
		}
	case 3:
		if f.Marks[launchActive] != 0 {
			return false
		}
		left := 3 &^ f.Marks[launchDown]
		if left != 0 {
			if left == 3 && linked && k == 1 {
				f.replanLaunch(q, n)
				return false
			}
			if left == 3 && !linked {
				f.callLaunch(1 << k)
			} else {
				f.callLaunch(left)
			}
			f.Progress.Message = f.secondToll.shelf.Rudder.Battle
			return false
		}
	}
	return true
}

func (f *fieldSession) replanLaunch(q questDef, n int) {
	delete(f.Marks, launchMode)
	f.questItem(q.Event, 1-n)
	f.Progress.Message = f.shelfStep(decoyJob, 1).Task
}

func launchBit(id string) int {
	for k, v := range launchFoes {
		if id == v {
			return 1 << k
		}
	}
	return 0
}

func (f *fieldSession) launchDrop(id string) {
	if bit := launchBit(id); bit&f.Marks[launchActive] != 0 {
		f.Marks[launchDown] |= bit
		f.Marks[launchActive] &^= bit
		f.dirty = true
	}
}

func (f *fieldSession) holdLaunch() {
	if f.Marks[launchActive] != 0 {
		delete(f.Marks, launchActive)
		f.prepareSaltCeasefire()
		f.dirty = true
	}
}

func (f *fieldSession) launchPass(site, dest string) bool {
	for k, id := range landingIDs {
		if (site == launchSlip && dest == id || site == id && dest == launchSlip) && f.launchMask()&(1<<k) != 0 {
			return true
		}
	}
	return false
}

func (f *fieldSession) launchCard(site string, add func(string, string)) bool {
	if !f.done(shelfDecoy) {
		return false
	}
	offered := false
	for _, dest := range [...]string{launchSlip, landingIDs[0], landingIDs[1]} {
		if f.launchPass(site, dest) {
			add("launch:"+dest, fmt.Sprintf(f.secondToll.shelf.Rudder.Sail, f.place(dest).Name))
			offered = true
		}
	}
	return offered
}
