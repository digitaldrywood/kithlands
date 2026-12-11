package main

import "strconv"

type ancestralSkill struct {
	fieldSkill
	Radius   float64
	Seconds  float64
	Strength int
}

type emberPool struct {
	Center point
	Owner  int
	Hero   string
	Ticks  int
	Next   float64
}

func (f *fieldSession) ancestralAbility() ancestralSkill {
	s := f.rules.Ancestry[f.Lineup[f.Leader]]
	s.Owner = f.Leader
	s.Remaining = f.Cooldowns[s.ID]
	s.Locked = f.locked(s.fieldSkill)
	return s
}

// Only the currently controlled character offers a heritage skill. Each
// cooldown follows its own id across leader changes.
func (f *fieldSession) useHeritage(s ancestralSkill) {
	target := f.foe(f.Target)
	switch {
	case s.Locked:
		f.Progress.Message = "Ability unavailable."
		return
	case f.Casting.Remaining > 0:
		f.Progress.Message = "Finish casting first."
		return
	case s.Remaining > 0:
		f.Progress.Message = s.Name + " is recharging."
		return
	case f.Mana[f.Leader] < float64(s.Cost):
		f.Progress.Message = "Not enough mana."
		return
	case s.Range > 0 && target == nil:
		f.Progress.Message = "Select an enemy first."
		return
	case s.Range > 0 && (f.anchor().dist(target.point) > s.Range || !f.mesh.clear(f.anchor(), target.point)):
		f.Progress.Message = "Move closer for a clear shot."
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
	f.Mana[owner] -= float64(s.Cost)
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
			f.Shield = max(f.Shield, s.Seconds)
		}
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				continue
			}
			if s.ID == "moonwell" {
				f.Mana[i] = min(100, f.Mana[i]+float64(s.Strength))
			} else {
				f.heal(owner, i, s.Strength+f.Progress.level())
			}
		}
	case "caldera":
		f.Pool = emberPool{Center: center, Owner: owner, Hero: f.Lineup[owner], Ticks: int(s.Seconds)}
		// First burst is immediate, then the same location burns once per second.
		f.emberTick(0)
	default:
		for i := range f.Foes {
			e := &f.Foes[i]
			if e.Returning || e.HP <= 0 || e.dist(center) > s.Radius || !f.mesh.clear(center, e.point) {
				continue
			}
			switch s.ID {
			case "roots":
				e.Bind = max(e.Bind, s.Seconds)
			case "quake", "rime":
				e.endWindup()
				e.Stun = max(e.Stun, s.Seconds)
			case "gale":
				e.endWindup()
				delta := e.sub(f.anchor())
				if length := delta.dist(point{}); length > 0 {
					e.point = f.mesh.slide(e.point, delta.mul(2.8/length))
				}
			}
			f.hit(e, owner, s.Strength+f.Progress.level(), "attack")
		}
	}
}

func (f *fieldSession) emberTick(dt float64) {
	pool := &f.Pool
	if pool.Ticks <= 0 {
		return
	}
	if pool.Owner < 0 || pool.Owner >= f.Progress.Size || pool.Hero != f.Lineup[pool.Owner] {
		*pool = emberPool{}
		return
	}
	pool.Next -= dt
	if pool.Next > 0 {
		return
	}
	pool.Next++
	pool.Ticks--
	s := f.rules.Ancestry[pool.Hero]
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP > 0 && !e.Returning && e.dist(pool.Center) <= s.Radius && f.mesh.clear(pool.Center, e.point) {
			f.hit(e, pool.Owner, s.Strength+f.Progress.level(), "attack")
			if pool.Ticks == 0 && pool.Hero == "" {
				return
			}
		}
	}
}
