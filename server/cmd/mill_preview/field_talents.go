package main

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

type talentNode struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Kind   string  `json:"kind"`
	Value  float64 `json:"value"`
}
type talentClass struct {
	Slot  int
	Melee bool
	Nodes []talentNode
}
type talentBook struct {
	Techniques techniqueBook
	Lessons    map[string][]talentNode
	Steps      []int
	Roles      map[string][]talentNode
	Classes    map[string]talentClass
}
type talentView struct {
	Roadmap       []abilityMilestone `json:"roadmap,omitempty"`
	TechniqueRank int                `json:"technique_rank"`
	TechniqueNext int                `json:"technique_next"`
	Techniques    []talentChoice     `json:"techniques"`
	Lesson        string             `json:"lesson,omitempty"`
	XP            int                `json:"xp"`
	Next          int                `json:"next"`
	Available     int                `json:"available"`
	Spent         int                `json:"spent"`
	Choices       []talentChoice     `json:"choices"`
	Reset         string             `json:"reset,omitempty"`
}
type talentChoice struct {
	Preview string `json:"preview,omitempty"`
	Name    string `json:"name"`
	Detail  string `json:"detail"`
	Learned bool   `json:"learned"`
	Action  string `json:"action,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

func (f *fieldSession) initTalents(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_talents.json"))
	if err != nil {
		return err
	}
	b := &f.rules.Mastery.Trees
	if err = json.Unmarshal(raw, b); err != nil {
		return err
	}
	if len(b.Steps) < 2 || len(b.Steps) >= 6 {
		return fmt.Errorf("invalid training curve")
	}
	last := 0
	for _, n := range b.Steps {
		if n <= last {
			return fmt.Errorf("invalid training step %d", n)
		}
		last = n
	}
	// Variants share a save slot with their base trait. Class selection
	// rejects two choices using the same trait on any one hero.
	var slots [9]string
	cards := careerCards(f.heroes)
	if len(b.Classes) != len(cards) || len(b.Lessons) != len(cards) {
		return fmt.Errorf("incomplete career training")
	}
	for id, h := range cards {
		c := b.Classes[id]
		if c.Slot < 0 || c.Slot >= len(slots) || c.Slot != b.Classes[h.Trait].Slot || slots[c.Slot] != "" && slots[c.Slot] != h.Trait {
			return fmt.Errorf("invalid talent slot for %s", h.Title)
		}
		slots[c.Slot] = h.Trait
		if len(b.Lessons[id]) != 2 || len(c.Nodes) != 2 || len(b.Roles[h.Role]) != 4 {
			return fmt.Errorf("invalid talent tree %s", h.Title)
		}
		nodes := b.tree(h.Role, id)
		for _, n := range append(nodes[:], b.Lessons[id]...) {
			if n.Value <= 0 || n.Name == "" || n.Detail == "" {
				return fmt.Errorf("invalid talent %s", n.Name)
			}
			switch n.Kind {
			case "guard", "stun", "tempo", "cost", "cooldown", "veil", "freeze", "brace", "siphon", "wound", "rescue", "restore", "heavy", "block", "far", "close", "ambush", "bloom", "slash", "spark", "rush", "control", "cast", "shielded", "threat":
			default:
				return fmt.Errorf("unknown talent effect %s", n.Kind)
			}
		}
	}
	return b.checkTechniques(f.heroes[:])
}
func (b talentBook) tree(role, classID string) [6]talentNode {
	var nodes [6]talentNode
	copy(nodes[:4], b.Roles[role])
	copy(nodes[4:], b.Classes[classID].Nodes)
	return nodes
}
func (b talentBook) points(xp int) int {
	for i, n := range b.Steps {
		if xp < n {
			return i
		}
	}
	return len(b.Steps)
}
func (f *fieldSession) trainHero(id string, n int) {
	t := f.Masteries[id]
	t.Training += n
	t.Trained = true
	f.Masteries[id] = t
}

// Saves retain each build by explicit career slot, independent of roster order.
// The first four nodes teach the role and the last pair teach the class.
func (f *fieldSession) checkTraining(s *expedition) error {
	b := f.rules.Mastery.Trees
	for id, t := range s.Masteries {
		h := f.hero(id)
		// Before talent books, mastery was the only per-hero record.
		// Credit that portion without granting bench heroes the whole campaign.
		if !t.Trained {
			t.Training = max(t.Training, min(t.XP, s.Progress.XP))
			t.Trained = true
			s.Masteries[id] = t
		}
		if h.ID == "" || t.Training < 0 || t.Training > s.Progress.XP {
			return fmt.Errorf("invalid training for %s", id)
		}
		for slot, mask := range t.Builds {
			if mask == 0 {
				continue
			}
			allowed := slices.ContainsFunc(h.Classes, func(c classCard) bool { return b.Classes[c.Trait].Slot == slot })
			if !allowed || !b.validBuild(mask, t.Training) {
				return fmt.Errorf("invalid talent build for %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) talentFrame(id string) *talentView {
	b := f.rules.Mastery.Trees
	h := f.hero(id)
	t := f.Masteries[id]
	mask := t.Builds[b.Classes[h.Trait].Slot]
	points := b.points(t.Training)
	v := &talentView{XP: t.Training, Spent: bits.OnesCount8(mask & coreMask)}
	if n := f.lesson(id); n.Name != "" {
		v.Lesson = n.Name + " · " + n.Detail
	}
	v.Available = points - v.Spent
	if points < len(b.Steps) {
		v.Next = b.Steps[points]
	}
	base := "mastery:" + id + ":talent:" + h.ClassID + ":" + strconv.Itoa(int(mask)) + ":"
	ready := f.unlocked(id) && f.canSwap()
	if ready && mask != 0 {
		v.Reset = base + "reset"
	}
	for i, n := range b.tree(h.Role, h.ClassID) {
		c := talentChoice{Name: n.Name, Detail: n.Detail, Learned: mask&(1<<i) != 0}
		switch {
		case c.Learned:
			c.Reason = "Learned"
		case i%2 == 1 && mask&(1<<(i-1)) == 0:
			c.Reason = "Requires " + v.Choices[i-1].Name
		case !ready:
			c.Reason = "Visit camp to train."
		case v.Available <= 0:
			c.Reason = "No points available."
		default:
			c.Action = base + strconv.Itoa(i)
		}
		v.Choices = append(v.Choices, c)
	}
	b.Techniques.offer(v, h, base, mask, ready)
	return v
}

func (f *fieldSession) chooseTalent(id, action string) {
	f.Progress.Message = "Review your hero’s talents at camp."
	if !slices.Contains(f.Lineup[:f.Progress.Size], id) || !f.canSwap() || !f.unlocked(id) {
		return
	}
	v := f.talentFrame(id)
	h := f.hero(id)
	slot := f.rules.Mastery.Trees.Classes[h.Trait].Slot
	t := f.Masteries[id]
	key := "mastery:" + id + ":talent:" + action
	if key == v.Reset {
		t.Builds[slot] = 0
		f.Progress.Message = h.Name + " • Talent points refunded"
	} else {
		all := append(v.Choices, v.Techniques...)
		i := slices.IndexFunc(all, func(c talentChoice) bool { return c.Action == key })
		if i < 0 {
			return
		}
		t.Builds[slot] |= 1 << i
		f.Progress.Message = h.Name + " learned " + all[i].Name
	}
	f.Masteries[id] = t
	f.dirty = true
}

func (f *fieldSession) meleeDPS(i int) bool {
	return f.rules.Mastery.Trees.Classes[f.hero(f.Lineup[i]).Trait].Melee
}
func (f *fieldSession) talent(i int, kind string) float64 {
	if i < 0 || i >= f.Progress.Size {
		return 0
	}
	id := f.Lineup[i]
	t := f.Masteries[id]
	var total float64
	if t.Lessons != [9]uint8{} {
		if n := f.lesson(id); n.Kind == kind {
			total = n.Value
		}
	}
	if t.Training == 0 {
		return total
	}
	h := f.hero(id)
	b := f.rules.Mastery.Trees
	mask := t.Builds[b.Classes[h.Trait].Slot]
	if mask == 0 {
		return total
	}
	for j, n := range b.tree(h.Role, h.ClassID) {
		if mask&(1<<j) != 0 && n.Kind == kind {
			total += n.Value
		}
	}
	return total
}

func (f *fieldSession) guardDuration(i int) float64 {
	return 4 + f.talent(i, "guard")
}

func (f *fieldSession) trainedSkill(s fieldSkill) fieldSkill {
	s = f.trainedValues(s)
	switch s.ID {
	case "mend", "slash", "spark":
		if k, rank := f.activeTechnique(s.Owner); rank > 0 {
			s.Description += " " + k.Name + " · " + k.detail(rank)
		}
	}
	return s
}

func (f *fieldSession) trainedValues(s fieldSkill) fieldSkill {
	i := s.Owner
	if s.ID == "guard" {
		s.Description = fmt.Sprintf("Hold nearby foes’ attention and block 75%% of damage for %gs. Protect everyone at level 4 with three heroes.", f.guardDuration(i))
	}
	if s.ID == "spark" && f.meleeDPS(i) {
		s.Range = f.attackReach(i)
	}
	switch s.ID {
	case "mend", "slash", "spark":
		s.Cooldown = max(.8, s.Cooldown-f.talent(i, "cooldown"))
		s.Cost = max(1, s.Cost-int(f.talent(i, "cost")))
		s.Duration = max(0, s.Duration-f.talent(i, "cast"))
	}
	return s
}
func (f *fieldSession) attackImpact(e *foeState, i, amount int, kind string) int {
	add := f.talent(i, kind)
	if e.HP*3 <= e.MaxHP {
		add += f.talent(i, "wound")
	}
	if e.HP == e.MaxHP {
		add += f.talent(i, "ambush")
	}
	if e.Remaining > 0 || e.Stun > 0 || e.Bind > 0 {
		add += f.talent(i, "control")
	}
	if f.guarded(i) {
		add += f.talent(i, "shielded")
	}
	if f.Members[i].dist(e.point) >= 4 {
		add += f.talent(i, "far")
	} else {
		add += f.talent(i, "close")
	}
	amount += int(add)
	e.Threat[i] += f.damageThreat(i, amount)
	return amount
}

func (f *fieldSession) damageThreat(i, amount int) float64 {
	threat := float64(amount) * (1 - f.talent(i, "threat"))
	if i == f.roleIndex(tank) {
		threat *= 1.8
	}
	return threat
}
func (f *fieldSession) healingImpact(i, target, amount int) int {
	amount += int(f.talent(i, "restore"))
	if f.Progress.HP[target]*2 < f.member(f.Progress, target).MaxHP {
		amount += int(f.talent(i, "rescue"))
	}
	return amount
}
func (f *fieldSession) mitigate(victim, amount int, heavy, guarded bool) int {
	if heavy {
		amount -= int(f.talent(victim, "heavy"))
	}
	if guarded {
		amount -= int(f.talent(victim, "block"))
	}
	return max(1, amount)
}
func (f *fieldSession) inChallengeReach(e *foeState, i int) bool {
	return e.Chasing && e.dist(f.Members[i]) <= 8
}

func (e *foeState) applyChallenge(i int) {
	e.Threat[i] = slices.Max(e.Threat[:]) + 30
}

func (f *fieldSession) challenge() {
	i := f.roleIndex(tank)
	if i < 0 {
		return
	}
	for j := range f.Foes {
		e := &f.Foes[j]
		if f.inChallengeReach(e, i) {
			e.applyChallenge(i)
		}
	}
}

const tankThreat = 22
const pursuitRange = 11

func (f *fieldSession) canPursueParty(e *foeState) bool {
	if e.dist(f.anchor()) <= pursuitRange {
		return true
	}
	for i := range f.Progress.Size {
		if i != f.Leader && f.threatCandidate(e, i) {
			return true
		}
	}
	return false
}

// Close formation members can draw the first attack. A companion dealing
// damage from a distant post is also a valid target while visible and in
// pursuit range. Merely placing a distant tank must not pull another pack.
func (f *fieldSession) threatCandidate(e *foeState, i int) bool {
	if f.Progress.HP[i] <= 0 {
		return false
	}
	at := f.Members[i]
	if at.dist(f.anchor()) <= 4 && e.dist(f.anchor()) <= pursuitRange {
		return e.dist(at) <= pursuitRange && f.mesh.clear(e.point, at)
	}
	_, posted := f.posts[f.Lineup[i]]
	intercept := e.Chasing && !posted && i == f.frontliner() && at.dist(e.point) <= f.attackReach(i)
	return (intercept || e.Threat[i] > 0 && at.dist(e.point) <= pursuitRange) && f.mesh.clear(e.point, at)
}

func (f *fieldSession) threatTarget(e *foeState, dt float64) int {
	if dt > 0 {
		for i := range f.Progress.Size {
			e.Threat[i] *= max(0, 1-dt*.16)
		}
	}
	return f.leadingThreat(e, f.Shield > 0)
}

func threatScore(e *foeState, i, front int, shielded bool) float64 {
	score := e.Threat[i]
	if i == front {
		score += tankThreat
		if shielded {
			score += 1000
		}
	}
	return score
}

func (f *fieldSession) leadingThreat(e *foeState, shielded bool) int {
	victim := f.Leader
	best := -1.0
	front := f.frontliner()
	for i := range f.Progress.Size {
		if !f.threatCandidate(e, i) {
			continue
		}
		score := threatScore(e, i, front, shielded)
		if score > best {
			best = score
			victim = i
		}
	}
	return victim
}
