package main

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// Each career already owns a byte in the save. The lower six bits remain
// the original talent purchases. Only one upper bit can ever be selected.
const coreMask uint8 = 0x3f

type technique struct {
	Name, Effect, Detail, Unit string
	Power                      []float64
}
type techniqueBook struct {
	Steps []int
	Paths map[string][]technique
}

func (b talentBook) checkTechniques(heroes []fieldHero) error {
	book := b.Techniques
	if len(book.Steps) != 3 || len(book.Paths) != len(b.Classes) {
		return fmt.Errorf("invalid technique book")
	}
	last := b.Steps[len(b.Steps)-1]
	for _, n := range book.Steps {
		if n <= last {
			return fmt.Errorf("invalid technique threshold %d", n)
		}
		last = n
	}
	seen := map[string]bool{}
	for id, h := range careerCards(heroes) {
		paths := book.Paths[id]
		if len(paths) != 2 {
			return fmt.Errorf("expected two techniques for %s", h.Title)
		}
		for _, k := range paths {
			if seen[k.Effect] || k.Name == "" || k.Unit == "" || strings.Count(k.Detail, "#") != 1 || len(k.Power) != len(book.Steps) {
				return fmt.Errorf("invalid technique %s", k.Name)
			}
			seen[k.Effect] = true
			previous := 0.0
			for _, v := range k.Power {
				if v <= previous || v > 100 {
					return fmt.Errorf("invalid rank for %s", k.Name)
				}
				previous = v
			}
			switch k.Effect {
			case "hold", "bulwark", "sweep", "rally", "rampart", "quake", "bloodgift", "hunger":
				if h.Role != "Tank" {
					return fmt.Errorf("expected tank for %s", k.Name)
				}
			case "pin", "encore", "scatter", "execute", "snare", "volley", "shatter", "rime":
				if h.Role != "DPS" {
					return fmt.Errorf("expected damage dealer for %s", k.Name)
				}
			case "vigil", "tithe", "revive", "wave", "prism", "refill", "roots", "nectar":
				if h.Role != "Healer" {
					return fmt.Errorf("expected healer for %s", k.Name)
				}
			default:
				return fmt.Errorf("unknown technique %s", k.Effect)
			}
		}
	}
	return nil
}

func (b talentBook) validBuild(mask uint8, training int) bool {
	core := mask & coreMask
	spent := bits.OnesCount8(core)
	if (core&0x2a)>>1 & ^core != 0 || spent > b.points(training) {
		return false
	}
	return mask == core || mask>>6 != 3 && spent == len(b.Steps) && training >= b.Techniques.Steps[0]
}

func (b techniqueBook) rank(xp int) int {
	for i, n := range b.Steps {
		if xp < n {
			return i
		}
	}
	return len(b.Steps)
}

func (k technique) detail(rank int) string {
	return strings.ReplaceAll(k.Detail, "#", strconv.FormatFloat(k.Power[max(rank, 1)-1], 'f', -1, 64))
}
func (b techniqueBook) offer(v *talentView, h fieldHero, base string, mask uint8, ready bool) {
	rank := b.rank(v.XP)
	v.TechniqueRank = rank
	if rank < len(b.Steps) {
		v.TechniqueNext = b.Steps[rank]
	}
	for i, k := range b.Paths[h.ClassID] {
		entry := talentChoice{Name: k.Name, Detail: k.detail(rank), Learned: mask&(1<<(i+6)) != 0}
		if rank > 0 && rank < len(b.Steps) {
			entry.Preview = fmt.Sprintf("%g %s", k.Power[rank], k.Unit)
		}
		switch {
		case entry.Learned:
			entry.Reason = "Active with a full party."
		case mask > coreMask:
			entry.Reason = "Refund this build to switch."
		case rank == 0:
			entry.Reason = fmt.Sprintf("Requires %d training XP.", b.Steps[0])
		case v.Available > 0:
			entry.Reason = "Spend all your talent points first."
		case !ready:
			entry.Reason = "Visit camp to specialize."
		default:
			entry.Action = base + strconv.Itoa(i+6)
		}
		v.Techniques = append(v.Techniques, entry)
	}
}

func (f *fieldSession) activeTechnique(i int) (technique, int) {
	if i < 0 || i >= f.Progress.Size || !f.signatures() {
		return technique{}, 0
	}
	id := f.Lineup[i]
	t := f.Masteries[id]
	if t.Builds == [9]uint8{} {
		return technique{}, 0
	}
	h := f.hero(id)
	b := f.rules.Mastery.Trees
	side := t.Builds[b.Classes[h.Trait].Slot] >> 6
	if side == 1 || side == 2 {
		return b.Techniques.Paths[h.ClassID][side-1], b.Techniques.rank(t.Training)
	}
	return technique{}, 0
}

// Capture the trigger before the signature changes shields, health or a
// windup. Resolve only after the attack actually landed.
type techniqueCast struct {
	profile *tacticProfile
	technique
	actor, firstEvent int
	value             float64
	shield            float64
	target            *foeState
}

func (f *fieldSession) startTechnique(id string, target *foeState, automatic bool) techniqueCast {
	if !f.signatures() {
		return techniqueCast{}
	}
	var i int
	switch id {
	case "slash":
		i = tank
	case "spark":
		i = striker
	case "mend":
		i = healer
	default:
		return techniqueCast{}
	}
	k, r := f.activeTechnique(i)
	if r == 0 || f.Progress.HP[i] <= 0 || i != healer && target == nil || i == healer && !f.inBattle() {
		return techniqueCast{}
	}
	switch k.Effect {
	case "prism":
		if p, active := f.activeProfile(i); automatic && active && !p.Damage {
			return techniqueCast{}
		}
	case "rally", "rampart", "refill", "rime":
		if !f.guarded(i) {
			return techniqueCast{}
		}
	case "execute":
		if target.HP*2 >= target.MaxHP {
			return techniqueCast{}
		}
	case "shatter":
		if target.Remaining <= 0 {
			return techniqueCast{}
		}
	case "hunger":
		if f.Progress.HP[i]*4 >= 3*f.member(f.Progress, i).MaxHP {
			return techniqueCast{}
		}
	case "snare", "pin":
		if target.dist(f.Members[i]) < 4 {
			return techniqueCast{}
		}
	case "revive", "wave":
		urgent := false
		for n := range f.Progress.Size {
			hp, capacity := f.Progress.HP[n], f.member(f.Progress, n).MaxHP
			if k.Effect == "wave" && hp*2 <= capacity {
				return techniqueCast{}
			}
			urgent = urgent || hp > 0 && hp*2 < capacity && f.aidVisible(i, n)
		}
		if k.Effect == "revive" && !urgent {
			return techniqueCast{}
		}
	}
	return techniqueCast{technique: k, actor: i, firstEvent: len(f.events), value: k.Power[r-1], shield: f.Shield, target: target}
}

func (f *fieldSession) finishTechnique(k techniqueCast) {
	if k.value == 0 {
		return
	}
	hits := 0
	second := ""
	actor := strconv.Itoa(k.actor)
	for _, ev := range f.events[k.firstEvent:] {
		if ev.Actor == actor && ev.Amount > 0 && (ev.Kind == "slash" || ev.Kind == "spark" || ev.Kind == "bloom") {
			hits++
			if k.target == nil || ev.Target != k.target.ID {
				second = ev.Target
			}
		}
	}
	if k.actor != healer && hits == 0 {
		return
	}
	if k.apply(f, hits, second) {
		f.events = append(f.events, fieldEvent{Actor: actor, Target: actor, Kind: "technique", Label: k.Name})
	}
}

func (k techniqueCast) nectarAmount(hits int) int {
	return min(hits, 3) * int(k.value)
}

func (k techniqueCast) apply(f *fieldSession, hits int, second string) bool {
	v := k.value
	switch k.Effect {
	case "hold":
		// Extend only the marked target’s Lockdown. A longer existing
		// root takes precedence and can never stack with this bonus.
		e := k.target
		if e.HP <= 0 || e.Bind <= 0 {
			return false
		}
		duration := f.classEffect(k.actor).Seconds + f.talent(k.actor, "brace") + v
		if e.Bind >= duration {
			return false
		}
		e.pin(duration)
	case "bulwark":
		return f.techniqueRecharge("guard", v)
	case "encore":
		duration := f.classEffect(k.actor).Seconds + v
		if f.Haste >= duration {
			return false
		}
		f.quickstep(duration)
	case "vigil":
		for _, id := range f.Lineup[:f.Progress.Size] {
			key := "intercede:" + id
			if f.Cooldowns[key] > 0 {
				f.Cooldowns[key] += v
				return true
			}
		}
		return false
	case "tithe":
		return f.refillLowest(-1, v)
	case "sweep":
		if hits < 2 && k.shield <= 0 {
			return false
		}
		return f.techniqueRecharge("interrupt", v)
	case "rally", "rime":
		gained := false
		for i := striker; i <= healer; i++ {
			if f.Progress.HP[i] > 0 && f.Mana[i] < 100 {
				f.Mana[i] = min(100, f.Mana[i]+v)
				gained = true
			}
		}
		return gained
	case "rampart":
		before := f.Shield
		f.Shield = max(f.Shield, min(6, k.shield+v))
		return f.Shield > before
	case "bloodgift":
		return f.shareHealth(k.actor, int(v)) || f.refillLowest(k.actor, v/2)
	case "hunger", "shatter":
		if k.target.HP <= 0 || !f.allowFollowUp(k.actor, k.profile, k.target, int(v)) {
			return false
		}
		before := k.target.HP
		f.hit(k.target, k.actor, int(v), "link")
		if k.Effect == "hunger" {
			f.techniqueHeal(k.actor, k.actor, before-k.target.HP)
		}
		return k.target.HP < before
	case "execute":
		return f.techniqueRecharge("spark", v)
	case "snare", "pin":
		if k.target.HP <= 0 || k.target.Bind >= v {
			return false
		}
		k.target.Bind = v
	case "revive":
		return f.techniqueRecharge("mend", v)
	case "wave":
		if f.Haste >= v {
			return false
		}
		f.Haste = v
	case "refill":
		return f.refillLowest(-1, v)
	case "nectar":
		added := false
		for i := range f.Progress.Size {
			if f.techniqueHeal(k.actor, i, k.nectarAmount(hits)) {
				added = true
			}
		}
		return added
	default:
		return k.area(f, hits, second)
	}
	return true
}

func (k techniqueCast) area(f *fieldSession, hits int, second string) bool {
	center := f.Members[k.actor]
	radius, limit := 4.0, len(f.Foes)
	bounceFrom := ""
	switch k.Effect {
	case "scatter":
		center, limit = k.target.point, 2
	case "volley":
		if hits < 2 {
			return false
		}
		center, radius, limit = k.target.point, 5, 1
		bounceFrom = second
	case "prism":
		radius, limit = 8, 3
	case "roots":
		radius = 7
	case "quake":
	default:
		return false
	}
	changed := 0
	for i := range f.Foes {
		e := &f.Foes[i]
		if !e.Chasing || e.Returning || e.HP <= 0 || e.dist(center) > radius || !f.mesh.clear(center, e.point) {
			continue
		}
		if k.actor != healer && (e == k.target || e.ID == second) {
			continue
		}
		if k.Effect == "prism" && e.Remaining <= 0 && e.dist(center) > 2.55 {
			continue
		}
		if k.Effect == "roots" || k.Effect == "quake" {
			if e.Bind >= k.value {
				continue
			}
			e.Bind = k.value
		} else {
			if !f.allowFollowUp(k.actor, k.profile, e, int(k.value)) {
				continue
			}
			hp := e.HP
			f.hitFrom(e, k.actor, int(k.value), "link", bounceFrom)
			if hp == e.HP {
				continue
			}
		}
		changed++
		if changed >= limit {
			break
		}
	}
	if changed == 0 && k.Effect == "volley" && k.target.HP > 0 && f.allowFollowUp(k.actor, k.profile, k.target, int(k.value)) {
		before := k.target.HP
		f.hitFrom(k.target, k.actor, int(k.value), "link", bounceFrom)
		return k.target.HP < before
	}
	return changed > 0
}

func (f *fieldSession) techniqueRecharge(id string, amount float64) bool {
	if f.Cooldowns[id] <= 0 {
		return false
	}
	f.Cooldowns[id] = max(0, f.Cooldowns[id]-amount)
	return true
}

func (f *fieldSession) shareHealth(source, amount int) bool {
	target, deficit := -1, 0
	for i := range f.Progress.Size {
		missing := f.member(f.Progress, i).MaxHP - f.Progress.HP[i]
		if i != source && f.Progress.HP[i] > 0 && missing > deficit && f.aidVisible(source, i) {
			target, deficit = i, missing
		}
	}
	return target >= 0 && f.techniqueHeal(source, target, amount)
}

// A technique bonus has already been scaled by its rank. Avoid multiplying
// healing passives again on this second portion of the original cast.
func (f *fieldSession) techniqueHeal(source, target, amount int) bool {
	if amount <= 0 || f.Progress.HP[target] <= 0 || !f.aidVisible(source, target) {
		return false
	}
	event := f.aid(&f.Progress, source, target, amount)
	if event.Amount == 0 {
		return false
	}
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(source), Target: strconv.Itoa(target), Amount: event.Amount, Kind: "mend"})
	return true
}

func (f *fieldSession) refillLowest(exclude int, v float64) bool {
	pick := -1
	for i := range f.Progress.Size {
		if i != exclude && f.Progress.HP[i] > 0 && f.Mana[i] < 100 && (pick < 0 || f.Mana[i] < f.Mana[pick]) {
			pick = i
		}
	}
	if pick < 0 {
		return false
	}
	f.Mana[pick] = min(100, f.Mana[pick]+v)

	return true
}
