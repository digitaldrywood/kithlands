package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	basinWrap      = 6
	basinBoat      = 7
	basinRelief    = 8
	basinFirst     = "basin:first"
	basinFamily    = "basin:family"
	basinPassenger = "basin:passenger"
	basinRescued   = "basin:rescued"
	basinLaunch    = basinPrefix + "launch"
)

type basinBoatRule struct {
	Skill                      int
	Sheltered                  [2]string
	Next, Transfer, Elsewhere  string
	Skip, Ride, Launch         string
	Current, Helpers, Shelters []string
	Winding, Tow               float64
}

func (f *fieldSession) checkReedboat() error {
	d := &f.secondToll.basin
	b := &d.Boat
	m := &d.Basin
	if b.Skill <= 0 || b.Winding <= 0 || b.Winding >= 4 || b.Tow <= 0 || b.Tow > b.Winding || b.Next == "" || b.Transfer == "" || b.Elsewhere == "" || slices.Contains(b.Sheltered[:], "") || b.Skip == "" || b.Ride == "" || b.Launch == "" || len(b.Current) != 2 || len(b.Helpers) != 2 || len(b.Shelters) != 2 || slices.Contains(slices.Concat(b.Current, b.Helpers, b.Shelters), "") {
		return fmt.Errorf("incomplete reedboat instructions")
	}
	if len(m.Ferry) != 3 || len(m.Snags) != 6 || f.onReedboat(f.place(basinLaunch).point) || !f.onReedboat(f.reedboatLanding()) {
		return fmt.Errorf("invalid reedboat launch")
	}
	for _, r := range m.Ferry {
		if !slices.Contains(f.world.Areas, r) || !m.inside(r.point) {
			return fmt.Errorf("invalid reedboat arm")
		}
	}
	for i, r := range m.Snags[:2] {
		target := f.place(basinPrefix + []string{"westfloat", "eastfloat"}[i]).point
		if !slices.Contains(f.world.Blocks, r) || !m.Ferry[1].inside(r.point) || !f.onReedboat(target) || len(f.mesh.route(f.reedboatLanding(), target)) == 0 {
			return fmt.Errorf("unreachable reedboat family")
		}
	}
	return nil
}

func (f *fieldSession) onReedboat(at point) bool {
	if f.onLaunch(at) {
		return true
	}
	for _, r := range f.secondToll.basin.Basin.Ferry {
		if r.inside(at) {
			return true
		}
	}
	return false
}

func (f *fieldSession) reedboatLanding() point {
	return f.place(basinLaunch).point.add(point{Z: 3})
}

func (f *fieldSession) reedboatSpeed(speed float64) float64 {
	if f.onLaunch(f.anchor()) {
		return speed
	}
	b := &f.secondToll.basin.Boat
	if f.Marks[towLoad] >= 2 {
		speed *= f.secondToll.basin.Tow.Drag
	}
	d := f.direction
	if d == (point{}) && len(f.path) > 0 {
		d = f.path[0].sub(f.anchor())
	}
	if d.X == 0 {
		return speed
	}
	drift := float64(f.basinFlow().Current) * b.Winding
	if d.X < 0 {
		drift = -drift
	}
	if drift < 0 && f.Marks[basinRescued] != 0 {
		drift += b.Tow
	}
	return speed + drift*math.Abs(d.X)/d.dist(point{})
}

func (f *fieldSession) seatReedboat() {
	f.rider = ""
	f.posts = nil
	ahead := f.Facing
	if ahead == (point{}) {
		ahead = point{Z: 1}
	}
	cross := point{-ahead.Z, ahead.X}
	a := f.anchor()
	for rank := 1; rank < f.Progress.Size; rank++ {
		i := (f.Leader + rank) % f.Progress.Size
		wing := cross.mul(.66 * float64(2*rank-3))
		seat := a
		for _, offset := range []point{wing.add(ahead.mul(-.85)), wing, ahead.mul(-.85), wing.add(ahead.mul(.85)), wing.mul(-1)} {
			p := a.add(offset)
			if f.onReedboat(p) && f.mesh.clear(a, p) && (rank == 1 || f.Members[(f.Leader+1)%f.Progress.Size].dist(p) > .4) {
				seat = p
				break
			}
		}
		f.Members[i] = seat
	}
}

func (f *fieldSession) basinLanding(i int) {
	if i == basinRelief {
		f.Marks[basinFamily] = 3 - f.Marks[basinRescued]
	}
	f.warp(f.reedboatLanding())
	f.Facing = point{Z: 1}
	f.seatReedboat()
}

func (f *fieldSession) basinFamilyBack() {
	f.Marks[basinRescued] |= f.Marks[basinPassenger]
	delete(f.Marks, basinPassenger)
	f.warpInFormation(f.place(basinLaunch).point)
}

func (f *fieldSession) basinShoreLead(i int) string {
	d := &f.secondToll.basin
	q, next := d.Jobs[i-1].Quest, d.Jobs[i].Quest
	if f.activeLevel() >= next.Level || f.done(next.ID) || f.Marks["accepted:"+next.ID] != 0 {
		return ""
	}
	if !f.done(q.ID) && (f.progress(q) < q.Goal || f.Progress.XP+f.XPCredit+f.questXP(q.Level, q.XP) >= f.rules.Levels[next.Level-1]) {
		return ""
	}
	sieve := d.Jobs[basinSieve].Quest
	if i == basinTow && !f.done(sieve.ID) && f.activeLevel() >= sieve.Level && f.done(sieve.After) {
		if f.Marks["accepted:"+sieve.ID] != 0 {
			return ""
		}
		return fmt.Sprintf(d.Sieve.Lead, next.Level)
	}
	shore := f.shoalIndex(basinFrom)
	prefix := ""
	if i == basinRelief {
		prefix = d.Boat.Sheltered[f.shoalIndex(basinFirst)] + " "
	}
	berth := d.Passage.Berths[shore]
	for _, destination := range []int{shore, 1 - shore} {
		offer := f.basinShoreOffer(i, destination)
		if offer.ID == "" {
			continue
		}
		host, _, _ := strings.Cut(f.place(offer.NPC).Name, ",")
		if destination != shore {
			return prefix + fmt.Sprintf(d.Boat.Transfer, next.Level, berth, d.Passage.Berths[destination], host, offer.Name)
		}
		return prefix + fmt.Sprintf(d.Boat.Next, next.Level, berth, host, offer.Name)
	}
	return prefix + fmt.Sprintf(d.Boat.Elsewhere, next.Level, berth)
}

func (f *fieldSession) basinReturnHandoff(v *fieldFrame) bool {
	d := &f.secondToll.basin
	if !f.done(d.Jobs[basinBoat].Quest.ID) || f.done(combQuest) {
		return false
	}
	for _, i := range []int{basinRelief, basinTow, basinComb} {
		next := d.Jobs[i].Quest
		if f.done(next.ID) {
			continue
		}
		previous := d.Jobs[i-1].Quest
		if paid := f.PaidQuests[previous.ID]; paid.Name != "" {
			previous.Name = paid.Name
		}
		if previous.Name != f.Recent[0].Name {
			if v.Level < next.Level {
				return false
			}
			for _, jobs := range [][]coalJob{f.secondToll.wood.Jobs, f.secondToll.shelf.Jobs} {
				for j := range jobs {
					if q := &jobs[j].Quest; q.Name == f.Recent[0].Name {
						return f.chainHandoff(v, *q, next)
					}
				}
			}
			return false
		}
		if v.Level >= next.Level {
			return f.chainHandoff(v, previous, next)
		}
		if i == basinTow && !f.done(sieveQuest) {
			return f.chainHandoff(v, previous, d.Jobs[basinSieve].Quest)
		}
		shore := f.shoalIndex(basinFrom)
		offer := f.basinShoreOffer(i, shore)
		if offer.ID == "" {
			offer = f.basinShoreOffer(i, 1-shore)
		}
		return f.chainHandoff(v, previous, offer)
	}
	return false
}

func (f *fieldSession) basinShoreOffer(i, shore int) questDef {
	jobs, prefer := f.secondToll.wood.Jobs, woodRegister
	if i == basinComb {
		prefer = 21
	}
	if shore == 1 {
		jobs, prefer = f.secondToll.shelf.Jobs, netBowls
		if i == basinTow {
			prefer = mereRace
		}
	} else if i == basinRelief && f.done("wood_windfall") {
		prefer = 15
	}
	for n := range len(jobs) {
		offer := jobs[(prefer+n)%len(jobs)].Quest
		if offer.Level > f.activeLevel() || !f.done(offer.After) || f.done(offer.ID) || offer.ID == kiteQuest || offer.ID == "wood_drawroot" {
			continue
		}
		return offer
	}
	return questDef{}
}
