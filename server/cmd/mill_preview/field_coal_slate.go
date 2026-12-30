package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	cartStart  = choirPrefix + "test"
	cartPhase  = "choir:cart"
	cartShoe   = "choir:shoe"
	cartTravel = "choir:travel"
	cartTime   = "choir:roll"
)

const (
	cartReady = iota + 1
	cartRolling
	cartCoasting
	cartMissed
	cartDocked
)

type slateTrolley struct {
	Signal                                                                            cartDiversion
	Stripe, Reset, Band, Wide, Dock, Lane, Coast                                      float64
	Shoe, Start, Instructions, IronNote, Fit, Drift, Retry, Lost, Success, Mark, Back string
	ShoeNote, Pull, Roll                                                              [2]string
}

type cartView struct {
	point
	Stop  float64 `json:"stop"`
	Reset float64 `json:"reset"`
	Band  float64 `json:"band"`
	Dock  float64 `json:"dock"`
	Phase int     `json:"phase"`
}

func (d *slateTrolley) check(f *fieldSession) error {
	a := f.place(cartStart)
	if a.Kind != "toll" || a.X != 0 || !f.inChoir(a.point) || f.material(d.Shoe).ID == "" || d.Reset <= 0 || d.Stripe-d.Wide <= d.Reset || d.Dock-d.Stripe <= d.Wide || d.Wide <= d.Band || d.Band <= 0 || d.Lane <= 0 || d.Coast <= 0 {
		return fmt.Errorf("invalid slate siding")
	}
	for _, sign := range []float64{-1, 1} {
		if !f.mesh.clear(a.point, point{X: d.Dock * sign, Z: a.Z}) {
			return fmt.Errorf("blocked slate siding")
		}
	}
	if slices.Contains([]string{d.Start, d.Instructions, d.IronNote, d.Fit, d.Drift, d.Retry, d.Lost, d.Success, d.Mark, d.Back, d.ShoeNote[0], d.ShoeNote[1], d.Pull[0], d.Pull[1], d.Roll[0], d.Roll[1]}, "") {
		return fmt.Errorf("missing slate instruction")
	}
	return d.Signal.check(f)
}

func (f *fieldSession) wideShoe() bool {
	return f.Marks[cartShoe] > 0 || f.Marks[coalTool] == f.Marks[choirRoof] && f.Marks[coalTool] > 0
}

func (f *fieldSession) brakeBand() float64 {
	d := &f.secondToll.coal.Choir
	band := d.Trolley.Band
	if f.wideShoe() {
		band = d.Trolley.Wide
	}
	if f.Marks[lampCrew] == crewBelow {
		band += d.Lamps.Brake
	}
	return band
}

func (f *fieldSession) slateView() *cartView {
	phase := f.Marks[cartPhase]
	if phase < cartReady || phase > cartDocked || !f.inChoir(f.anchor()) {
		return nil
	}
	d := &f.secondToll.coal.Choir.Trolley
	sign := float64(2*f.shoalIndex(choirRoof) - 1)
	band := f.brakeBand()
	x := float64(f.Marks[cartTravel]) / 1000
	if phase == cartCoasting {
		t := min(1.0, float64(f.Marks[cartTime])/(1000*d.Coast))
		x += (d.Dock - x) * t * (2 - t)
	} else if phase == cartDocked {
		x = d.Dock
	}
	return &cartView{point: point{X: x * sign, Z: f.place(cartStart).Z}, Stop: sign * d.Stripe, Reset: sign * d.Reset, Band: band, Dock: sign * d.Dock, Phase: phase}
}

func (f *fieldSession) cleatWearer() string {
	d := &f.secondToll.coal.Yard.Tread
	if f.Marks[treadSpent] != 0 || d.Quest.ID == "" || !f.done(d.Quest.ID) {
		return ""
	}
	for _, g := range f.Equipment {
		if g.Equipped && g.ID != "" && g.OwnerID != "" && g.ID == f.PaidQuests[d.Quest.ID].GearID && g.Slot == d.Slot && slices.Contains(f.Lineup[:f.Progress.Size], g.OwnerID) {
			return g.OwnerID
		}
	}
	return ""
}

func (f *fieldSession) slateStep(s riverStep) riverStep {
	d := &f.secondToll.coal.Choir.Trolley
	k := f.shoalIndex(choirRoof)
	switch f.Marks[cartPhase] {
	case cartReady:
		if f.Marks[cartSignal] != 0 {
			return f.signalStep(s)
		}
		s.Site, s.Task, s.Line = cartStart, d.Start, d.Instructions
		s.Choices = []string{d.Pull[k]}
		if id := f.cleatWearer(); id != "" {
			s.Line += " " + fmt.Sprintf(f.secondToll.coal.Yard.Tread.Grip, f.hero(id).Name)
		}
		if f.Marks[lampCrew] == crewBelow {
			s.Line += " " + f.secondToll.coal.Choir.Lamps.Fitted
		}
		if f.Marks[cartShoe] == cartRecovered {
			s.Line += " " + d.Signal.Recovered
		} else if f.Marks[coalTool] == k+1 {
			s.Line += " " + d.ShoeNote[k]
		} else if !f.wideShoe() {
			s.Line += " " + d.IronNote
			if f.count(d.Shoe) > 0 {
				s.Choices = append(s.Choices, d.Fit)
			}
		}
	case cartRolling, cartMissed, cartCoasting:
		s.Site, s.Task, s.Line = cartStart, d.Roll[k], d.Instructions
		s.Choices = nil
		if f.Marks[cartPhase] == cartMissed {
			s.Task = d.Retry
		}
		if f.Marks[cartPhase] == cartCoasting {
			s.Task = d.Drift
		}
	case cartDocked:
		s.Task = d.Success
	}
	return s
}

func (f *fieldSession) pullSlate(before point, dt float64) {
	phase := f.Marks[cartPhase]
	if phase == cartReady && f.Marks[cartSignal] != 0 {
		f.advanceSignal()
		return
	}
	if phase < cartRolling || phase > cartMissed {
		return
	}
	d := &f.secondToll.coal.Choir.Trolley
	pos := f.anchor()
	along := pos.X * float64(2*f.shoalIndex(choirRoof)-1)
	band := f.brakeBand()
	switch {
	case f.departed() || pos.dist(before) > 1 || math.Abs(pos.Z-f.place(cartStart).Z) > d.Lane || along < -d.Lane:
		f.Marks[cartPhase] = cartReady
		delete(f.Marks, cartTravel)
		delete(f.Marks, cartTime)
		f.Progress.Message = d.Lost
	case phase == cartMissed:
		if along > d.Reset {
			return
		}
		f.Marks[cartPhase] = cartRolling
		f.Marks[cartTravel] = int(math.Round(1000 * max(0.0, along)))
		f.Progress.Message = d.Roll[f.shoalIndex(choirRoof)]
	case phase == cartCoasting:
		f.Marks[cartTime] += int(math.Round(dt * 1000))
		if f.Marks[cartTime] >= int(d.Coast*1000) {
			f.Marks[cartPhase] = cartDocked
			delete(f.Marks, cartTime)
			f.Progress.Message = d.Success
		}
	case along > d.Stripe+band && f.cleatWearer() == f.Lineup[f.Leader]:
		f.questItem(treadSpent, 1)
		f.Marks[cartPhase] = cartCoasting
		f.Progress.Message = f.secondToll.coal.Yard.Tread.Catch
	case along > d.Stripe+band:
		f.Marks[cartPhase] = cartMissed
		f.Progress.Message = d.Retry
	case along >= d.Stripe-band && before == pos:
		f.Marks[cartPhase] = cartCoasting
		f.Progress.Message = d.Drift
	case pos != before:
		f.Marks[cartTravel] = int(math.Round(1000 * max(0.0, along)))
	default:
		return
	}
	f.dirty = true
}
