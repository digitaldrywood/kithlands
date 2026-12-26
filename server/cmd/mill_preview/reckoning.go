package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type tideScene struct {
	Objective, Text, FollowUp, Aftermath string
	Pilot, Bell                          bool
}
type tideModifier struct {
	Intro         string
	Scenes        map[string]tideScene
	Health, Haste float64
	Level, Power  int
}
type tideEffect struct {
	Mana, Delay float64
	Leech       int
	Farthest    bool
}
type tidePrize struct {
	Base, Name, Icon   string
	Power, Armor, Mana int
}
type reckoningPlan struct {
	Name, Intro, ReplayIntro string
	TierNames                []string
	Tiers                    []tideModifier
	Rewards                  []tidePrize
	Foes                     map[string]foeSpec
	Effects                  map[string]tideEffect
	Gold, XP                 int
	Stages                   []frontierStep
}

// Give the return journey its own persistent patrol IDs. The original
// patrols, checkpoint indices and recovered villagers stay in the save.
func (f *fieldSession) initReckoning(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_reckoning.json"))
	if err != nil {
		return err
	}
	b := &f.rescue.Return
	if err = json.Unmarshal(raw, b); err != nil {
		return err
	}
	if len(b.Tiers) < 2 || len(b.TierNames) != len(b.Tiers) || len(b.Rewards) != 3 || len(b.Stages) == 0 || !b.Stages[0].Checkpoint || b.XP <= 0 || b.Gold <= 0 {
		return fmt.Errorf("incomplete return expedition")
	}
	if strings.TrimSpace(b.Intro) == "" || strings.TrimSpace(b.ReplayIntro) == "" {
		return fmt.Errorf("missing return voyage introduction")
	}
	for i, t := range b.Tiers {
		if i > 0 {
			if strings.TrimSpace(t.Intro) == "" || len(t.Scenes) != len(b.Stages) {
				return fmt.Errorf("incomplete story for %s", b.TierNames[i])
			}
			for _, stage := range b.Stages {
				scene := t.Scenes[stage.ID]
				if strings.TrimSpace(scene.Objective) == "" || strings.TrimSpace(scene.Text) == "" {
					return fmt.Errorf("missing %s scene at %s", b.TierNames[i], stage.ID)
				}
			}
		}
		if t.Level < 1 || t.Level > len(f.rules.Levels) || i > 0 && t.Level <= b.Tiers[i-1].Level || t.Health < 1 || t.Haste < 1 || t.Power < 0 {
			return fmt.Errorf("invalid tide scaling")
		}
	}
	for id, spec := range b.Foes {
		if _, exists := f.rules.Foes[id]; exists || spec.Model == "" || spec.Name == "" || spec.HP <= 0 || spec.Interval <= 0 || spec.Speed <= 0 {
			return fmt.Errorf("invalid tide foe %s", id)
		}
		if spec.Boss && len(spec.Phases) < 2 {
			return fmt.Errorf("missing tide phases for %s", id)
		}
		if spec.Boss && spec.Release != "choir" && spec.Release != "forge" && spec.Release != "keel" {
			return fmt.Errorf("unknown tide release %q for %s", spec.Release, id)
		}
		for _, p := range spec.Phases {
			if _, ok := b.Effects[p.Name]; !ok {
				return fmt.Errorf("missing tide effect %s", p.Name)
			}
		}
		f.rules.Foes[id] = spec
	}
	offsets := [3]point{{0, 0}, {-2.6, 1.8}, {2.6, -1.8}}
	for i := range b.Stages {
		s := &b.Stages[i]
		site := f.place(s.ID)
		if site.Kind != "frontier" || s.Objective == "" || s.Text == "" || len(s.Spawn) > len(offsets) || len(s.Spawn) == 0 && s.Seconds <= 0 {
			return fmt.Errorf("bad return site %s", s.ID)
		}
		for j, kind := range s.Spawn {
			if _, ok := b.Foes[kind]; !ok {
				return fmt.Errorf("unknown tide foe %s", kind)
			}
			key := fmt.Sprintf("cf_tide_%02d_%d", i, j)
			if j == 0 {
				s.Patrol = key
				s.Enemy = b.Foes[kind].Name
			} else {
				s.Wardens = append(s.Wardens, key)
			}
			pos := site.add(offsets[j])
			f.world.Patrols = append(f.world.Patrols, patrol{point: pos, ToX: pos.X, ToZ: pos.Z, ID: key, Kind: kind, Level: b.Tiers[0].Level, Group: "tide_" + s.ID})
		}
	}
	var world map[string]json.RawMessage
	if err := json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	if world["patrols"], err = json.Marshal(f.world.Patrols); err != nil {
		return err
	}
	f.raw, err = json.Marshal(world)
	return err
}
func (f *fieldSession) checkTide(s *expedition) error {
	r := s.Rescue
	if r.Ready && (r.Channel != 0 || r.Reckoning && r.Index != len(f.rescue.Stages)-1 || !r.Reckoning && r.Index != f.rescue.Boundary-1) {
		return fmt.Errorf("invalid pending rescue")
	}
	if r.Clears < 0 || r.Index < 0 || r.Index > len(f.rescue.Stages) || r.Index > f.rescue.Boundary && !r.Reckoning || r.Index < f.rescue.Boundary && (r.Reckoning || r.Clears > 0) {
		return fmt.Errorf("invalid expedition stage")
	}
	if r.Active && (r.Index >= len(f.rescue.Stages) || r.Index == f.rescue.Boundary && !r.Reckoning || r.Secured == nil || s.Home != nil || s.Contract != nil || s.Progress.Size != 3) {
		return fmt.Errorf("invalid expedition party")
	}
	if r.Reckoning && (r.Index >= len(f.rescue.Stages) || r.Secured == nil) {
		return fmt.Errorf("invalid return checkpoint")
	}
	return nil
}
func (f *fieldSession) tideIndex(r rescueState) int {
	return min(r.Clears, len(f.rescue.Return.Tiers)-1)
}
func (f *fieldSession) applyTide(e *foeState, r rescueState) {
	if !r.Reckoning || !strings.HasPrefix(e.ID, "cf_tide_") {
		return
	}
	tier := f.rescue.Return.Tiers[f.tideIndex(r)]
	e.Level = tier.Level
	base := f.rules.Foes[e.Kind].HP + 12*(tier.Level-1)
	e.MaxHP = int(float64(base) * tier.Health)
}
func (f *fieldSession) beginReturn() bool {
	if !f.frontierAvailable() || !f.canSwap() || f.Rescue.Index < f.rescue.Boundary || f.Rescue.Active {
		return false
	}
	f.Rescue.Reckoning = true
	return true
}
func (f *fieldSession) tideRing(item tidePrize) fieldItem {
	tier := f.tideIndex(f.Rescue)
	g := f.gearAtSerial(item.Base, min(5, 4+tier), len(f.economy.Rarities)-1, f.rescue.Return.Tiers[tier].Level, f.Serial+1)
	g.Name = item.Name + " of the " + g.Affix
	g.Icon = item.Icon
	g.Power += item.Power
	g.Armor += item.Armor
	g.Mana += item.Mana
	return g
}
func (f *fieldSession) finishReturn(item tidePrize) {
	b := f.rescue.Return
	tier := f.tideIndex(f.Rescue)
	g := f.tideRing(item)
	f.Serial++
	f.storeGear(g)
	f.Rescue.Clears++
	f.Rescue.Index = f.rescue.Boundary
	f.Rescue.Reckoning = false
	for key := range f.Rescue.Secured {
		if strings.HasPrefix(key, "cf_tide_") {
			delete(f.Rescue.Secured, key)
		}
	}
	f.exitFrontier()
	xp, training := f.awardQuestXP(b.Tiers[tier].Level, b.XP)
	f.Gold += b.Gold
	receipt := f.receipt(b.TierNames[tier], xp, b.Gold, g.Name, training)
	receipt.GearID, receipt.GearHeroID = g.ID, f.wearer(g)
	f.Progress.Message = fmt.Sprintf("%s • %s • +%d XP • +%d gold", b.TierNames[tier], g.Name, xp, b.Gold)
	f.dirty = true
}
func (f *fieldSession) voyageStep(index int) frontierStep {
	b := &f.rescue.Return
	s := b.Stages[index]
	if tier := f.tideIndex(f.Rescue); tier > 0 {
		scene := b.Tiers[tier].Scenes[s.ID]
		s.Objective, s.Text, s.FollowUp = scene.Objective, scene.Text, scene.FollowUp
		s.Aftermath = scene.Aftermath
		s.Pilot, s.Bell = scene.Pilot, scene.Bell
	}
	return s
}

func (f *fieldSession) returnCard(r *rescueView) {
	b := f.rescue.Return
	index := f.Rescue.Index - f.rescue.Boundary
	tier := f.tideIndex(f.Rescue)
	r.Level = b.Tiers[tier].Level
	r.Replay = f.Rescue.Clears >= len(b.Tiers)
	r.Name = b.Name
	if tier > 0 {
		r.Name = b.TierNames[tier]
	}
	if r.Replay {
		r.Name += " · Replay"
	}
	r.Stage = index + 1
	r.Progress = fmt.Sprintf("%s · %d / %d", b.TierNames[tier], index, len(b.Stages))
	r.Reward = fmt.Sprintf("Choice of ring · %d XP · %d gold", f.questXP(r.Level, b.XP), b.Gold)
	if index == 0 {
		r.Description = b.Intro
		if tier > 0 {
			t := b.Tiers[tier]
			r.Description = t.Intro
			if r.Replay {
				r.Description = b.ReplayIntro
			}
			r.Description += fmt.Sprintf(" Enemies have +%.0f%% health, +%d power and +%.0f%% attack speed.", (t.Health-1)*100, t.Power, (t.Haste-1)*100)
		}
	} else {
		r.Description = f.voyageStep(index - 1).Text
	}
	if r.Active {
		return
	}
	r.NextExpedition = true
	r.NextSite = ""
	r.Objective = f.voyageStep(index).Objective
	r.Action = ""
	r.Label = ""
	switch {
	case !r.Available:
		r.Objective = "Bring three heroes to camp."
	case !f.canSwap():
		r.Action = "use:camp"
		r.Label = "Return to camp"
	default:
		r.Action = "frontier:reckoning"
		r.Label = "Depart for " + b.TierNames[tier]
		if f.Rescue.Reckoning {
			r.Label = "Resume voyage"
		}
	}
}

func (f *fieldSession) checkTidePrizes() error {
	seen := map[string]bool{}
	for _, p := range f.rescue.Return.Rewards {
		if seen[p.Base] {
			return fmt.Errorf("duplicate tide prize %s", p.Base)
		}
		seen[p.Base] = true
		if p.Name == "" || p.Icon == "" || !slices.ContainsFunc(f.economy.Equipment, func(g fieldItem) bool { return g.ID == p.Base }) {
			return fmt.Errorf("invalid tide prize %s", p.Base)
		}
	}
	return nil
}

// Resolve the telegraphed cast, even if health crossed a phase boundary
// during windup. Legacy shared boss casts finish without extra effects.
func (f *fieldSession) impactEffect(e *foeState, cast string) tideEffect {
	if h := f.economy.Hunts.Homelands[f.Visiting]; h != nil && e.ID == h.ID && f.Hunting[e.ID] > 0 {
		for _, p := range h.Phases {
			if p.Name == cast {
				return h.Effect
			}
		}
	}
	if f.Contract.owns(e.ID) {
		g := f.contract(f.Contract.ID).Guardian
		for _, p := range g.Phases {
			if p.Name == cast {
				return g.Effect
			}
		}
		return tideEffect{}
	}
	if f.Rescue.Reckoning {
		return f.rescue.Return.Effects[cast]
	}
	return tideEffect{}
}

func (f *fieldSession) windupPoint(e *foeState, phase string, center point) point {
	if !f.impactEffect(e, phase).Farthest {
		return center
	}
	for i := range f.Progress.Size {
		p := f.Members[i]
		if f.Progress.HP[i] > 0 && e.dist(p) > e.dist(center) && f.mesh.clear(e.point, p) {
			center = p
		}
	}
	return center
}
func (f *fieldSession) tideImpact(e *foeState, cast string, i, loss int) {
	if f.guarded(i) || loss <= 0 {
		return
	}
	effect := f.impactEffect(e, cast)
	f.Mana[i] = max(0, f.Mana[i]-effect.Mana)
	f.Attack[i] += effect.Delay
	if gain := min(e.MaxHP-e.HP, effect.Leech*loss); gain > 0 {
		e.HP += gain
		f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Amount: -gain, Kind: "mend"})
	}
}
