package main

import (
	"fmt"
	"math"
	"strings"
)

// Story encounter overlays preserve the base kind, XP, drops and save key.
// Repeat contracts borrow these same patrol slots but own their boss phases.
type storyHabitat struct {
	Model, Motion, Warning, Clear string
	Recovery, Travel              float64
	Pulse                         struct {
		Name, Warning, Approach string
		Radius, Windup          float64
	}
	Encounters []nativeEncounter
}
type storyStrike struct {
	patrolStrike
	Release                 string `json:"release,omitempty"`
	Reach, Travel, Recovery float64
	VolleyBeyond            float64 `json:"volleyBeyond,omitempty"`
	Landing                 float64 `json:"landing,omitempty"`
	NextAttack              float64 `json:"nextAttack,omitempty"`
	CrowdPower              int     `json:"crowdPower,omitempty"`
	CrowdDrain              int     `json:"crowdDrain,omitempty"`
	MusterVolley            string  `json:"musterVolley,omitempty"`
	FollowOnCrowd           bool    `json:"followOnCrowd,omitempty"`
	FollowOnBlock           bool    `json:"followOnBlock,omitempty"`
}

type nativeEncounter struct {
	Step                  int
	Variant, Name, Cast   string
	Radius, Windup, Reach float64
	habitat               *storyHabitat
}

func (n *nativeEncounter) castCue(cast string) string {
	if n.habitat.Motion == "vent" && cast == n.habitat.Pulse.Name {
		return "vent_pulse"
	}
	return n.habitat.Motion
}

func (f *fieldSession) installHabitat(d storyDef) error {
	h := d.Habitat
	if h == nil {
		return nil
	}
	if h.Model == "" || h.Warning == "" || h.Recovery <= 0 || len(h.Encounters) == 0 {
		return fmt.Errorf("incomplete origin habitat: %s", d.ID)
	}
	switch h.Motion {
	case "surge":
		if h.Travel <= 0 {
			return fmt.Errorf("missing surge duration: %s", d.ID)
		}
	case "vent":
		if h.Clear == "" || h.Pulse.Approach == "" || h.Pulse.Warning == "" || h.Pulse.Name == "" || h.Pulse.Windup <= 0 || h.Pulse.Radius <= 0 {
			return fmt.Errorf("missing thermal pulse: %s", d.ID)
		}
	default:
		return fmt.Errorf("unknown habitat motion: %s", h.Motion)
	}
	if f.natives == nil {
		f.natives = make(map[string]*nativeEncounter)
	}
	for j := range h.Encounters {
		entry := &h.Encounters[j]
		id := d.stepID(entry.Step)
		if entry.Step < 0 || entry.Step >= len(d.Steps) || f.natives[id] != nil || entry.Name == "" || entry.Cast == "" || entry.Cast == h.Pulse.Name || entry.Radius <= 0 || entry.Windup <= h.Travel || entry.Reach <= 0 {
			return fmt.Errorf("invalid native encounter: %s", id)
		}
		if _, ok := f.rules.Foes[d.Steps[entry.Step][0]]; !ok {
			return fmt.Errorf("native encounter is not a combat step: %s", id)
		}
		switch entry.Variant {
		case "hatchling", "hunter", "guardian":
		default:
			return fmt.Errorf("unknown native variant: %s", id)
		}
		if entry.Step == sentinel && entry.Name != d.Chronicle.Guard {
			return fmt.Errorf("native sentinel name mismatch: %s", id)
		}
		entry.habitat = h
		f.natives[id] = entry
	}
	return nil
}

// Render each wave with the local species. The final contract guardian keeps
// its authored title, livery and mechanics even when using the first slot.
func (f *fieldSession) nativeAppearance(e *fieldEnemy) {
	n := f.natives[e.ID]
	if n != nil {
		e.Model = n.habitat.Model
	}
	if f.Contract.owns(e.ID) && e.Livery != "" {
		for _, stage := range f.contract(f.Contract.ID).Stages {
			if stage.Elite != "" && stage.Elite == e.Name && stage.Livery == e.Livery {
				e.Variant = "guardian"
				return
			}
		}
	}
	if n == nil {
		return
	}
	e.Variant = n.Variant
	e.Name = n.Name
}

// Commit to the position marked at the start, even if the player dodges.
const landingClearance = .85

func (f *fieldSession) approachMark(e *foeState, travel, dt, clearance float64) {
	remaining := min(e.Remaining, travel)
	step := dt - (e.Remaining - remaining)
	if step <= 0 || e.Bind > 0 {
		return
	}
	mark := point{e.AOEX, e.AOEZ}
	distance := e.dist(mark)
	if distance <= clearance || !f.mesh.clear(e.point, mark) {
		return
	}
	forward := mark.sub(e.point).mul(1 / distance)
	advance := (distance - clearance) * min(1., step/remaining)
	for i := range f.Progress.Size {
		if !f.insideImpact(i, mark, e.Radius) {
			continue
		}
		offset := f.Members[i].sub(e.point)
		along := offset.X*forward.X + offset.Z*forward.Z
		across := offset.X*forward.Z - offset.Z*forward.X
		if along <= 0 || math.Abs(across) >= clearance {
			continue
		}
		contact := along - math.Sqrt(clearance*clearance-across*across)
		advance = min(advance, max(0, contact))
	}
	e.point = e.add(forward.mul(advance))
}

func (f *fieldSession) isNewtPulse(e *foeState) bool {
	n := f.natives[e.ID]
	return n != nil && n.habitat.Motion == "vent" && e.Cast == n.habitat.Pulse.Name && !f.Contract.owns(e.ID)
}

func (f *fieldSession) pendingPulse(e *foeState) float64 {
	if e == nil || !liveBlast(e) || e.Returning || f.Contract.owns(e.ID) {
		return 0
	}
	n := f.natives[e.ID]
	if n == nil || n.habitat.Motion != "vent" || e.Cast != n.Cast {
		return 0
	}
	return n.habitat.Pulse.Radius
}

func (f *fieldSession) patrolWarning(warning string, power, inside int) string {
	if inside > 1 && power > 0 {
		return fmt.Sprintf("Spread · %d inside · +%d power", inside, f.overlapBonus(inside, power))
	}
	return warning
}

func (f *fieldSession) openingWarning(i int, e *foeState, inside int) (string, float64, bool, bool) {
	if e.Returning || f.Contract.owns(e.ID) {
		return "", 0, false, false
	}
	var vent *storyHabitat
	clear := f.rules.Origin.Clear
	var travel float64
	warning := ""
	if n := f.natives[e.ID]; n != nil {
		h := n.habitat
		if e.Cast == n.Cast {
			warning, travel = h.Warning, h.Travel
			if h.Motion == "vent" {
				clear = h.Clear
				vent = h
			}
		} else if h.Motion == "vent" && e.Cast == h.Pulse.Name {
			warning = h.Pulse.Warning
		}
	} else if p := f.currentPatrol(i); p.Opener != nil {
		e.WindupCue = p.strikeCue(e.Cast, e.WindupCue)
		if wireStop(e.ID) != 0 {
			if clue := f.wireNotice(e, p); clue != "" {
				e.PriorityWarning = true
				return clue, 0, inside == 0, false
			}
		}
		if f.eastWatch(e) {
			s := f.secondToll.shoals.Lightship.Sights.Shield
			if f.glassShield(e) {
				e.PriorityWarning = true
				return fmt.Sprintf(s.Brace, s.Block), 0, inside == 0, false
			}
			if e.BraceSpent && e.Cast == p.Opener.Name && inside > 0 {
				e.PriorityWarning = true
				return s.Reload, 0, false, false
			}
		}
		if e.Cast == p.Opener.Name {
			travel = p.Opener.Travel
			if bit := f.craneSide(e.ID); bit != 0 && !e.BraceSpent {
				e.PriorityWarning = true
				return f.secondToll.shoals.Crane.Relay.Warning[bit-1], travel, inside == 0, false
			}
			if e.ID == leatMatron && inside > 0 && f.pitchAtRisk() {
				e.PriorityWarning = true
				return f.secondToll.coal.Spill.Rescue.Trail.Warning, travel, false, false
			}
			if e.ID == yardClinker && inside > 0 {
				if cue := f.sliceWarning(e, p.FollowUp); cue != "" {
					e.PriorityWarning = true
					return cue, travel, false, false
				}
			}
			if f.coolingLine(e.ID) {
				h := &f.secondToll.coal.Spill.HeaderTank
				e.PriorityWarning = true
				return fmt.Sprintf(h.Warning, h.Mana), travel, inside == 0, false
			}
			if shelterBit(e.ID) != 0 {
				e.PriorityWarning = true
				d := &f.secondToll.coal.Choir.Shelter
				if f.place(d.Site).dist(point{e.AOEX, e.AOEZ}) <= e.Radius {
					return d.Warning, travel, false, false
				}
				return p.Opener.Warning, travel, false, false
			}
			if flagBit(e.ID) != 0 || e.ID == namesBar || e.ID == namesFlame || e.ID == "rime_pack1" || e.ID == "rime_pack3" || e.ID == "fork_hound" {
				e.PriorityWarning = true
				if inside > 0 {
					return p.Opener.Warning, travel, false, false
				}
			}
			if e.ID == yardChewer && p.Opener.FollowOnBlock && inside > 0 {
				e.PriorityWarning = true
			}
			if (e.ID == cageID || e.ID == inkID) && f.traceWing(e.ID) && (f.Marks[courtStain] != 0 || e.ID == inkID && inside > 1 && f.Marks[diveRinse] == 0) {
				e.PriorityWarning = true
				if e.ID == inkID && inside > 1 {
					return f.secondToll.dive.Trace.Stacked, travel, false, false
				}
				return f.secondToll.dive.Trace.Brace, travel, false, false
			}
			if e.ID == sowWire && f.savingCopper() {
				d := &f.secondToll.coal.Sounding
				if e.Cast == d.Sling.Name {
					e.PriorityWarning = true
					return d.Copper.Shot, travel, false, false
				}
				if f.coilAttacker(e) >= 0 {
					e.PriorityWarning = true
					return d.Copper.Rush, travel, false, false
				}
			}
			if e.ID == wreckHound && !e.BraceSpent && f.impactCount(point{e.AOEX, e.AOEZ}, f.secondToll.shoals.Hawser.Snap.Radius) > 1 {
				e.PriorityWarning = true
				h := &f.secondToll.shoals.Hawser
				return fmt.Sprintf(h.Warn, h.Snap.Radius), travel, false, false
			}
			if e.ID == yardKiteID && f.kilnLimeTarget(e) >= 0 {
				return f.secondToll.coal.Yard.Cage.LimeWarning, travel, false, false
			}
			if p.Opener.VolleyBeyond > 0 && f.volleyTarget(e, p.Opener) >= 0 {
				return p.Opener.Warning, travel, false, false
			}
			if inside > 1 && p.Opener.CrowdDrain > 0 {
				warning = fmt.Sprintf("Spread or interrupt · +%d power · −%d mana", f.overlapBonus(inside, p.Opener.CrowdPower), p.Opener.CrowdDrain)
			} else {
				warning = f.patrolWarning(p.Opener.Warning, p.Opener.CrowdPower, inside)
			}
		} else if p.FollowUp != nil && e.Cast == p.FollowUp.Name {
			if e.ID == cageID || e.ID == inkID {
				e.PriorityWarning = true
				return p.FollowUp.Warning, travel, false, false
			}
			if f.lineTaut(e) {
				e.PriorityWarning = true
				return fmt.Sprintf(p.FollowUp.Warning, f.secondToll.shoals.Hawser.Brace), travel, false, false
			}
			if (e.ID == flagCommander || e.ID == namesBar || e.ID == namesFlame) && inside > 0 {
				e.PriorityWarning = true
				return p.FollowUp.Warning, travel, false, false
			}
			warning = f.patrolWarning(p.FollowUp.Warning, p.FollowUp.CrowdPower, inside)
			if e.ID == yardKiteID {
				clear = p.FollowUp.Warning
			}
		}
	}
	if warning == "" || f.Progress.HP[f.Leader] <= 0 {
		return warning, travel, false, false
	}
	if inside > 0 {
		if stage := f.preparedTool(e.ID); (stage == openingReadySlow || stage == openingReadyNarrow) && !f.isNewtPulse(e) {
			d := f.story(f.Lineup[f.Leader])
			warning = d.Opening.Kit.Tools[stage-openingReadySlow].Name + " · " + warning
		}
		return warning, travel, false, false
	}
	if vent != nil {
		if f.insideImpact(f.Leader, e.point, vent.Pulse.Radius) {
			return vent.Pulse.Approach, travel, true, true
		}
		var atRisk []string
		for slot := range f.Progress.Size {
			if slot != f.Leader && f.insideImpact(slot, e.point, vent.Pulse.Radius) {
				atRisk = append(atRisk, f.impactName(slot))
			}
		}
		if len(atRisk) > 0 {
			return vent.Pulse.Name + " • " + strings.Join(atRisk, ", "), travel, true, true
		}
	}
	return clear, travel, true, false
}

func (f *fieldSession) finishNative(e *foeState, n *nativeEncounter, cast string, caught, damage int) {
	h := n.habitat
	if h.Motion == "vent" && cast == n.Cast {
		// One fixed ring around the animal after the distant vent, even on
		// a miss. Interrupting the first ring stops both.
		f.markCast(e, h.Pulse.Name, h.Pulse.Windup, h.Pulse.Radius, e.point)
		return
	}
	if cast != n.Cast && (h.Motion != "vent" || cast != h.Pulse.Name) {
		return
	}
	if caught == 0 {
		e.Stun = h.Recovery
		e.Status = "Stunned"
	}
	if f.Progress.Message != h.Warning {
		return
	}
	switch {
	case caught == 0:
		f.Progress.Message = cast + " dodged • Strike back!"
	case damage == 0:
		f.Progress.Message = cast + " • No damage"
	case caught == 1:
		f.Progress.Message = fmt.Sprintf("%s • %d damage", cast, damage)
	default:
		f.Progress.Message = fmt.Sprintf("%s • %d hit for %d total", cast, caught, damage)
	}
}
