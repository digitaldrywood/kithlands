package main

import (
	"slices"
	"strconv"
)

type ancestralSkill struct {
	fieldSkill
	Radius   float64
	Seconds  float64
	Strength int
	Pulse    int
}

type emberPool struct {
	Center point
	Owner  int
	Hero   string
	Ticks  int
	Next   float64
}

func (f *fieldSession) tideBurst(s ancestralSkill, owner int) int {
	return s.Strength - s.Pulse*int(s.Seconds) + f.heroLevel(f.Lineup[owner])
}

func (f *fieldSession) ancestralAbility() ancestralSkill {
	s := f.rules.Ancestry[f.Lineup[f.Leader]]
	s.Owner = f.Leader
	s.fieldSkill = f.readiness(s.fieldSkill)
	return s
}

// Only the currently controlled character offers a heritage skill. Each
// cooldown follows its own id across leader changes.
func (f *fieldSession) useHeritage(s ancestralSkill) {
	target := f.foe(f.Target)
	if s.Reason != "" {
		f.Progress.Message = s.Reason
		return
	}
	owner := f.Leader
	actor := strconv.Itoa(owner)
	center := f.anchor()
	dest := actor
	if s.Range > 0 {
		center = target.point
		dest = target.ID
	}
	f.spendMana(owner, float64(s.Cost))
	f.Cooldowns[s.ID] = s.Cooldown
	f.Progress.Message = s.Name
	f.dirty = true
	f.events = append(f.events, fieldEvent{Actor: actor, Target: dest, Kind: s.ID, X: center.X, Z: center.Z, Radius: s.Radius, Duration: s.Seconds})
	switch s.ID {
	case "rally":
		f.Haste = s.Seconds
	case "bedrock":
		f.Shield = max(f.Shield, s.Seconds)
	case "moonwell", "tide":
		if s.ID == "tide" {
			f.Tide = &tidePulse{Hero: f.Lineup[owner], Owner: owner, Ticks: int(s.Seconds), Next: 1}
			f.Shield = max(f.Shield, s.Seconds)
		}
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				continue
			}
			if s.ID == "moonwell" {
				f.Mana[i] = min(100, f.Mana[i]+float64(s.Strength))
			} else {
				f.directHeal(owner, i, f.tideBurst(s, owner))
			}
		}
	case "caldera":
		f.Pool = emberPool{Center: center, Owner: owner, Hero: f.Lineup[owner], Ticks: int(s.Seconds)}
		// First burst is immediate, then the same location burns once per second.
		f.emberTick(0)
	default:
		interrupted := false
		for i := range f.Foes {
			e := &f.Foes[i]
			if !f.heritageHits(s, center, e) {
				continue
			}
			event := fieldEvent{Kind: "attack"}
			switch s.ID {
			case "roots":
				e.Bind = max(e.Bind, s.Seconds)
			case "quake", "rime":
				e.Stun = max(e.Stun, s.Seconds)
				event.StoppedCast = f.stopCast(e)
			case "gale":
				event.StoppedCast = f.stopCast(e)
				delta := e.sub(f.anchor())
				if length := delta.dist(point{}); length > 0 {
					e.point = f.mesh.slide(e.point, delta.mul(2.8/length))
				}
			}
			if !interrupted && event.StoppedCast != "" {
				interrupted = true
				f.triggerGrip(gripCatch, 1<<owner)
			}
			f.resolveStrike(e, owner, s.Strength+f.heroLevel(f.Lineup[owner]), event, false)
		}
	}
}

func (f *fieldSession) heritageHits(s ancestralSkill, center point, e *foeState) bool {
	return !e.Returning && e.HP > 0 && e.dist(center) <= s.Radius && f.mesh.clear(center, e.point)
}

func (f *fieldSession) heritageCounter(s ancestralSkill, target *foeState, avoidPull bool) bool {
	switch s.ID {
	case "bedrock", "tide":
		return f.guardNeeded(target, s.fieldSkill) && s.Seconds >= target.Remaining+combatStep
	case "gale", "quake", "rime":
		center := f.anchor()
		if s.Range > 0 {
			center = target.point
		}
		if !f.heritageHits(s, center, target) {
			return false
		}
		if !avoidPull {
			return true
		}
		for i := range f.Foes {
			e := &f.Foes[i]
			if !e.Chasing && f.heritageHits(s, center, e) {
				return false
			}
		}
		return true
	}
	return false
}

func (s ancestralSkill) emberDamage(bonus, remaining int) int {
	ticks := int(s.Seconds)
	spent := ticks - remaining
	through := (bonus*spent + ticks/2) / ticks
	previous := (bonus*(spent-1) + ticks/2) / ticks
	return s.Strength + through - previous
}

func (f *fieldSession) emberTick(dt float64) {
	pool := &f.Pool
	if pool.Ticks <= 0 {
		return
	}
	s := f.rules.Ancestry[pool.Hero]
	if s.ID != "caldera" || pool.Ticks > int(s.Seconds) || pool.Next < 0 || pool.Next > 1 {
		*pool = emberPool{}
		return
	}
	if !f.signatures() || f.level() < s.Unlock || pool.Owner < 0 || pool.Owner >= f.Progress.Size || pool.Hero != f.Lineup[pool.Owner] {
		*pool = emberPool{}
		return
	}
	pool.Next -= dt
	if pool.Next > 1e-9 {
		return
	}
	pool.Next = min(1., pool.Next+1.)
	pool.Ticks--
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.heritageHits(s, pool.Center, e) {
			f.hit(e, pool.Owner, f.heroLevel(pool.Hero), s.ID)
			if pool.Ticks == 0 && pool.Hero == "" {
				return
			}
		}
	}
}

// The first surge receives healing bonuses once. Later pulses pay out the
// deferred portion without triggering new casts or stacking equipment bonuses.
type tidePulse struct {
	Hero         string
	Owner, Ticks int
	Next         float64
}

func (s *expedition) alignAncestry() {
	if p := s.Tide; p != nil {
		p.Owner = slices.Index(s.Lineup[:s.Progress.Size], p.Hero)
		if p.Owner < 0 {
			s.Tide = nil
		}
	}
	if s.Pool.Ticks > 0 {
		s.Pool.Owner = slices.Index(s.Lineup[:s.Progress.Size], s.Pool.Hero)
		if s.Pool.Owner < 0 {
			s.Pool = emberPool{}
		}
	}
}

func (p tidePulse) validCast(f *fieldSession, s *expedition) bool {
	skill := f.rules.Ancestry[p.Hero]
	return skill.ID == "tide" && p.Owner >= 0 && p.Owner < len(s.Lineup) && p.Owner < s.Progress.Size && p.Ticks > 0 && p.Ticks <= int(skill.Seconds) && p.Next > 0 && p.Next <= 1
}

func (f *fieldSession) tideHealing(owner, target, hp int, delay float64, balance *talentFractions) int {
	if hp <= 0 || hp >= f.member(f.Progress, target).MaxHP {
		return 0
	}
	amount := f.rules.Ancestry[f.Lineup[owner]].Pulse
	id := f.Lineup[target]
	if left := f.Cooldowns["disease:"+id]; left > 0 && !expiresBeforeImpact(left, delay) {
		amount = woundHealing(amount, 30)
	}
	if left := f.Cooldowns["wound:"+id]; left > 0 && !expiresBeforeImpact(left, delay) {
		percent := f.rules.Resonance.WoundPercent
		if deep := f.Cooldowns["deep:"+id]; deep > 0 && !expiresBeforeImpact(deep, delay) {
			percent = f.rules.Resonance.RepeatPercent
		}
		amount = woundHealing(amount, percent)
	}
	if owner == f.roleIndex(healer) {
		return f.healingImpactAt(owner, target, hp, amount, balance)
	}
	return amount
}

func (f *fieldSession) tideTick(dt float64) {
	p := f.Tide
	if p == nil {
		return
	}
	if !p.validCast(f, &f.expedition) || f.Lineup[p.Owner] != p.Hero {
		f.Tide = nil
		return
	}
	p.Next -= dt
	for p.Next <= 1e-9 {
		for i := range f.Progress.Size {
			amount := f.tideHealing(p.Owner, i, f.Progress.HP[i], 0, nil)
			if amount == 0 {
				continue
			}
			event := f.applyHealing(&f.Progress, p.Owner, i, amount)
			f.healingThreat(p.Owner, -event.Amount)
			if event.Amount != 0 {
				f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(p.Owner), Target: strconv.Itoa(i), Kind: "mend", Amount: event.Amount, Passive: true})
			}
		}
		f.dirty = true
		p.Ticks--
		if p.Ticks == 0 {
			f.Tide = nil
			return
		}
		p.Next++
	}
}
