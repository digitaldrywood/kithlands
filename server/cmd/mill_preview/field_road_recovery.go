package main

import "strings"

type roadRecoveryRule struct {
	Level, Health, Reserve, Rate int
	Meal, Drink                  string
}

func (r roadRecoveryRule) valid() bool {
	return r.Level > 0 && r.Health > 0 && r.Health < 100 && r.Reserve > 0 && r.Reserve < fieldMaxMana && r.Rate > 0 && r.Rate < 100 && strings.Count(r.Meal, "%d") == 1 && strings.Count(r.Drink, "%d") == 1
}

func (f *fieldSession) onUpperRoad() bool {
	if len(f.rules.Levels) < 20 || f.Progress.Size == 0 {
		return false
	}
	pos := f.anchor()
	return (f.inCoal(pos) || f.inShoals(pos) || f.crossingLightshipQuay(pos)) && f.activeLevel() >= f.rules.RoadRecovery.Level
}

func (f *fieldSession) crossingLightshipQuay(pos point) bool {
	if !f.wild.Delta.Sunwash.inside(pos) || !f.done("shoal_post") || f.done("shoal_light") {
		return false
	}
	landing, pilot := f.place("salt_out"), f.place(lightFerry)
	return pos.dist(closestOnSegment(landing.point, pilot.point, pos)) <= 2*interactionReach
}

func (r roadRecoveryRule) manaGain(mana, gain float64) float64 {
	full := min(gain, max(0, float64(r.Reserve)-mana))
	return full + (gain-full)*float64(r.Rate)/100
}

func (r roadRecoveryRule) manaNeeded(mana, needed float64) float64 {
	full := min(needed, max(0, float64(r.Reserve)-mana))
	return full + (needed-full)*100/float64(r.Rate)
}
