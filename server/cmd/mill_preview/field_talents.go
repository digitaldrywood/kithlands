package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type talentNode struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Kind   string  `json:"kind"`
	Value  float64 `json:"value"`
}

const (
	techniquePoints       = 4
	techniqueMask   uint8 = 3 << 6
	treeSize              = 12
	talentCount           = 3 * treeSize
)

type talentPosition struct {
	tree     int
	tier     int
	local    int
	requires []int
}

func talentIndex(tree, local int) int {
	if local < 2 {
		return tree*2 + local
	}
	return 6 + tree*(treeSize-2) + local - 2
}

var talentPositions = func() [talentCount]talentPosition {
	var positions [talentCount]talentPosition
	for tree := range 3 {
		for local := range treeSize {
			tier := local / 2
			if local == 11 {
				tier = 6
			}
			pos := talentPosition{tree: tree, tier: tier, local: local, requires: []int{}}
			switch local {
			case 1, 11:
				pos.requires = []int{talentIndex(tree, local-1)}
			case 10:
				pos.requires = []int{talentIndex(tree, 8), talentIndex(tree, 9)}
			case 4, 7, 8, 9:
				pos.requires = []int{talentIndex(tree, local-2)}
			}
			positions[talentIndex(tree, local)] = pos
		}
	}
	return positions
}()

func talentOffset(index int) int {
	if index >= 6 {
		return index + 2
	}
	return index
}

func (t *masteryTrack) talentRank(slot, index int) int {
	if ranks := t.Ranks[slot]; len(ranks) == talentCount {
		return int(ranks[index]) - '0'
	}
	if index < 6 && t.Builds[slot]&(1<<index) != 0 {
		return 1
	}
	return 0
}

func (t *masteryTrack) advanceTalent(slot, index int) {
	var ranks [talentCount]byte
	for j := range ranks {
		ranks[j] = '0' + byte(t.talentRank(slot, j))
	}
	ranks[index]++
	t.Ranks[slot] = string(ranks[:])
	if index < 6 {
		t.Builds[slot] |= 1 << index
	}
}

func (b talentBook) validBuild(t *masteryTrack, slot int) bool {
	if n := len(t.Ranks[slot]); n != 0 && n != talentCount {
		return false
	}
	spent := 0
	for tree := range 3 {
		branch := 0
		for local := range treeSize {
			i := talentIndex(tree, local)
			rank := t.talentRank(slot, i)
			if rank < 0 || rank > b.Ranks[local] || (i < 6 && (rank > 0) != (t.Builds[slot]&(1<<i) != 0)) {
				return false
			}
			if rank == 0 {
				continue
			}
			pos := talentPositions[i]
			if pos.tier*5 > branch {
				return false
			}
			if t.Forks[slot] && local == 9 && t.talentRank(slot, talentIndex(tree, 8)) > 0 {
				return false
			}
			legacyFork := !t.Forks[slot] && (local == 8 || local == 9)
			if !legacyFork && len(pos.requires) > 0 && !slices.ContainsFunc(pos.requires, func(parent int) bool { return t.talentRank(slot, parent) > 0 }) {
				return false
			}
			branch += rank
		}
		spent += branch
	}
	selected := t.Builds[slot] & techniqueMask
	return spent <= b.points(t.Training) && (selected == 0 || selected != techniqueMask && spent >= techniquePoints && t.Training >= b.Techniques.Steps[0])
}

func (n talentNode) power(rank, limit int) float64 {
	value := n.Value * float64(rank) / float64(limit)
	switch n.Kind {
	case "guard", "stun", "tempo", "cooldown", "veil", "freeze", "brace", "cast", "threat":
		return math.Round(value*10000) / 10000
	default:
		return math.Round(value)
	}
}

func (n talentNode) detail(rank, limit int) string {
	value := n.power(rank, limit)
	if strings.Contains(n.Detail, "#%") {
		value *= 100
	}
	return strings.ReplaceAll(n.Detail, "#", strconv.FormatFloat(math.Round(value*10000)/10000, 'f', -1, 64))
}

type talentBranch struct {
	Name  string
	Nodes []talentNode
}

type talentClass struct {
	Branches []talentBranch
	tree     []talentNode
	details  [][]string
	Slot     int
	Melee    bool
	Nodes    []talentNode
}
type talentBook struct {
	Finishers  map[string][]finisher
	ResetFees  []int `json:"reset_fees"`
	DecayDays  int   `json:"decay_days"`
	Ranks      []int
	Techniques techniqueBook
	Lessons    map[string][]talentNode
	Steps      []int
	Roles      map[string][]talentNode
	Classes    map[string]talentClass
}
type talentView struct {
	ResetCost       int                `json:"reset_cost"`
	NextResetCost   int                `json:"next_reset_cost"`
	Gold            int                `json:"gold"`
	TreeSpent       [3]int             `json:"tree_spent"`
	Trees           []string           `json:"trees"`
	AtCamp          bool               `json:"at_camp"`
	MaxPoints       int                `json:"max_points"`
	TechniquePoints int                `json:"technique_points"`
	Roadmap         []abilityMilestone `json:"roadmap,omitempty"`
	TechniqueRank   int                `json:"technique_rank"`
	TechniqueNext   int                `json:"technique_next"`
	Techniques      []talentChoice     `json:"techniques"`
	Lesson          string             `json:"lesson,omitempty"`
	XP              int                `json:"xp"`
	Next            int                `json:"next"`
	Available       int                `json:"available"`
	Spent           int                `json:"spent"`
	Choices         []talentChoice     `json:"choices"`
	Reset           string             `json:"reset,omitempty"`
}
type talentChoice struct {
	Requirement    string `json:"requirement,omitempty"`
	Warning        string `json:"warning,omitempty"`
	Excludes       []int  `json:"excludes,omitempty"`
	Tree           int    `json:"tree"`
	Tier           int    `json:"tier"`
	RequiredPoints int    `json:"required_points"`
	Rank           int    `json:"rank"`
	MaxRank        int    `json:"max_rank"`
	NextDetail     string `json:"next_detail,omitempty"`
	Requires       []int  `json:"requires"`
	Kind           string `json:"kind"`
	Preview        string `json:"preview,omitempty"`
	Name           string `json:"name"`
	Detail         string `json:"detail"`
	Learned        bool   `json:"learned"`
	Action         string `json:"action,omitempty"`
	Reason         string `json:"reason,omitempty"`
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
	if len(b.ResetFees) < 3 || b.DecayDays < 1 || b.DecayDays > 365 || b.ResetFees[0] < 1 {
		return fmt.Errorf("invalid talent reset fees")
	}
	for i, price := range b.ResetFees[1:] {
		if price <= b.ResetFees[i] {
			return fmt.Errorf("invalid talent reset tier %d", i+1)
		}
	}
	if len(b.Ranks) != treeSize {
		return fmt.Errorf("invalid talent ranks")
	}
	for _, limit := range b.Ranks {
		if limit < 1 || limit > 5 {
			return fmt.Errorf("invalid talent rank %d", limit)
		}
	}
	if len(b.Steps) != 51 {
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
		if len(b.Lessons[id]) != 2 || len(c.Nodes) != 2 || len(c.Branches) != 3 || len(b.Roles[h.Role]) != 4 {
			return fmt.Errorf("invalid talent tree %s", h.Title)
		}
		c.tree = slices.Concat(b.Roles[h.Role], c.Nodes)
		names := map[string]bool{}
		for _, branch := range c.Branches {
			if branch.Name == "" || names[branch.Name] || len(branch.Nodes) != treeSize-2 {
				return fmt.Errorf("invalid branch %q for %s", branch.Name, h.Title)
			}
			names[branch.Name] = true
			c.tree = append(c.tree, branch.Nodes...)
		}
		c.details = make([][]string, len(c.tree))
		for i, n := range c.tree {
			limit := b.Ranks[talentPositions[i].local]
			if strings.Count(n.Detail, "#") != 1 {
				return fmt.Errorf("missing talent value in %s", n.Name)
			}
			c.details[i] = make([]string, limit+1)
			for rank := 1; rank <= limit; rank++ {
				if n.power(rank, limit) <= n.power(rank-1, limit) {
					return fmt.Errorf("no gain from %s rank %d", n.Name, rank)
				}
				c.details[i][rank] = n.detail(rank, limit)
			}
		}
		b.Classes[id] = c
		for _, n := range slices.Concat(c.tree, b.Lessons[id]) {
			if n.Value <= 0 || n.Name == "" || n.Detail == "" {
				return fmt.Errorf("invalid talent %s", n.Name)
			}
			switch n.Kind {
			case "attack", "interrupt", "fury", "slayer", "resolve", "guard", "stun", "tempo", "cost", "cooldown", "veil", "freeze", "brace", "siphon", "wound", "rescue", "restore", "heavy", "block", "far", "close", "ambush", "bloom", "slash", "spark", "rush", "control", "cast", "shielded", "threat":
			default:
				return fmt.Errorf("unknown talent effect %s", n.Kind)
			}
		}
	}
	if err := b.loadFinishers(dir); err != nil {
		return err
	}
	for id, c := range b.Classes {
		for tree, skill := range b.Finishers[id] {
			c.details[talentIndex(tree, 11)][1] += " " + skill.Detail
		}
	}
	return b.checkTechniques(f.heroes[:])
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
func (f *fieldSession) checkTraining(s *expedition) error {
	b := f.rules.Mastery.Trees
	for id, t := range s.Masteries {
		h := f.hero(id)
		if t.ResetTier < 0 || t.ResetTier >= len(b.ResetFees) || t.ResetCount < int64(t.ResetTier) || t.ResetAt < 0 || (t.ResetTier == 0) != (t.ResetCount == 0) || (t.ResetTier == 0) != (t.ResetAt == 0) {
			return fmt.Errorf("invalid talent reset history for %s", id)
		}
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
			if mask == 0 && t.Ranks[slot] == "" {
				continue
			}
			allowed := slices.ContainsFunc(h.Classes, func(c classCard) bool { return b.Classes[c.Trait].Slot == slot })
			if !allowed || !b.validBuild(&t, slot) {
				return fmt.Errorf("invalid talent build for %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) resetTime() int64 {
	if f.last.IsZero() {
		return time.Now().Unix()
	}
	return max(1, f.last.Unix())
}

func (b talentBook) resetTier(t masteryTrack, now int64) int {
	if t.ResetTier <= 2 {
		return t.ResetTier
	}
	months := max(int64(0), now-t.ResetAt) / int64(b.DecayDays*86400)
	return t.ResetTier - int(min(months, int64(t.ResetTier-2)))
}

func (f *fieldSession) talentFrame(id string) *talentView {
	b := f.rules.Mastery.Trees
	h := f.hero(id)
	t := f.Masteries[id]
	slot := b.Classes[h.Trait].Slot
	mask := t.Builds[slot]
	points := b.points(t.Training)
	class := b.Classes[h.ClassID]
	tier := b.resetTier(t, f.resetTime())
	v := &talentView{
		Gold: f.Gold, ResetCost: b.ResetFees[tier], NextResetCost: b.ResetFees[min(tier+1, len(b.ResetFees)-1)],
		XP:        t.Training,
		MaxPoints: len(b.Steps), TechniquePoints: techniquePoints,
		AtCamp:  f.unlocked(id) && f.canSwap(),
		Trees:   make([]string, 0, len(class.Branches)),
		Choices: make([]talentChoice, 0, len(class.tree)),
	}
	for _, branch := range class.Branches {
		v.Trees = append(v.Trees, branch.Name)
	}
	if n := f.lesson(id); n.Name != "" {
		v.Lesson = n.Name + " · " + n.Detail
	}
	for i, pos := range talentPositions {
		rank := t.talentRank(slot, i)
		v.TreeSpent[pos.tree] += rank
		v.Spent += rank
	}
	v.Available = points - v.Spent
	if points < len(b.Steps) {
		v.Next = b.Steps[points]
	}
	base := "mastery:" + id + ":talent:" + h.ClassID + ":" + strconv.Itoa(int(mask)) + ":"
	if t.Ranks[slot] != "" {
		base += t.Ranks[slot] + ":"
	}
	if v.AtCamp && mask != 0 && f.Gold >= v.ResetCost {
		v.Reset = fmt.Sprintf("%sreset:%d:%d", base, t.ResetCount, v.ResetCost)
	}
	signatures := f.signatures()
	for i, n := range class.tree {
		pos := talentPositions[i]
		rank := t.talentRank(slot, i)
		limit := b.Ranks[pos.local]
		c := talentChoice{
			Name: n.Name, Detail: class.details[i][max(1, rank)], Kind: n.Kind, Requires: pos.requires,
			Learned: rank > 0, Rank: rank, MaxRank: limit, Tree: pos.tree, Tier: pos.tier, RequiredPoints: pos.tier * 5,
		}
		if !signatures {
			switch n.Kind {
			case "veil", "brace", "freeze", "siphon", "bloom":
				c.Requirement = fmt.Sprintf("Takes effect at party level %d with %d heroes.", f.rules.SignatureLevel, enemyID)
			}
		}
		if rank < limit {
			c.NextDetail = class.details[i][rank+1]
		}
		blocked := ""
		if pos.local == 8 || pos.local == 9 {
			other := talentIndex(pos.tree, 17-pos.local)
			c.Excludes = []int{other}
			if rank == 0 {
				if t.talentRank(slot, other) > 0 {
					blocked = "Locked by " + class.tree[other].Name + ". Reset to switch."
				} else {
					c.Warning = "Choosing this locks " + class.tree[other].Name + " until reset."
				}
			}
		}
		switch {
		case blocked != "":
			c.Reason = blocked
		case rank >= limit:
			c.Reason = "Max rank"
		case rank == 0 && len(c.Requires) == 2 && !v.Choices[c.Requires[0]].Learned && !v.Choices[c.Requires[1]].Learned:
			c.Reason = "Requires " + class.tree[c.Requires[0]].Name + " or " + class.tree[c.Requires[1]].Name
		case rank == 0 && len(c.Requires) == 1 && !v.Choices[c.Requires[0]].Learned:
			c.Reason = "Requires " + v.Choices[c.Requires[0]].Name
		case v.TreeSpent[c.Tree] < c.RequiredPoints:
			c.Reason = fmt.Sprintf("Requires %d points in %s.", c.RequiredPoints, v.Trees[c.Tree])
		case !v.AtCamp:
			c.Reason = "Visit camp to train."
		case v.Available <= 0:
			c.Reason = "No points available."
		default:
			c.Action = base + strconv.Itoa(talentOffset(i))
		}
		v.Choices = append(v.Choices, c)
	}
	b.Techniques.offer(v, h, base, mask, v.AtCamp)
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
		b := f.rules.Mastery.Trees
		now := f.resetTime()
		t.ResetTier = min(b.resetTier(t, now)+1, len(b.ResetFees)-1)
		t.ResetCount++
		t.ResetAt = now
		f.Gold -= v.ResetCost
		t.Forks[slot] = true
		t.Builds[slot] = 0
		t.Ranks[slot] = ""
		f.Progress.Message = fmt.Sprintf("%s • Talent points refunded for %d gold", h.Name, v.ResetCost)
	} else {
		matches := func(c talentChoice) bool { return c.Action == key }
		if i := slices.IndexFunc(v.Choices, matches); i >= 0 {
			if t.Builds[slot] == 0 {
				t.Forks[slot] = true
			}
			t.advanceTalent(slot, i)
			f.Progress.Message = fmt.Sprintf("%s learned %s · Rank %d", h.Name, v.Choices[i].Name, v.Choices[i].Rank+1)
		} else if i := slices.IndexFunc(v.Techniques, matches); i >= 0 {
			t.Builds[slot] |= 1 << (i + 6)
			f.Progress.Message = h.Name + " learned " + v.Techniques[i].Name
		} else {
			return
		}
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
	slot := b.Classes[h.Trait].Slot
	mask := t.Builds[slot]
	if mask == 0 {
		return total
	}
	for j, n := range b.Classes[h.ClassID].tree {
		if n.Kind == kind {
			if rank := t.talentRank(slot, j); rank > 0 {
				total += n.power(rank, b.Ranks[talentPositions[j].local])
			}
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
	if f.rules.Foes[e.Kind].Boss {
		add += f.talent(i, "slayer")
	}
	if fury := f.talent(i, "fury"); fury > 0 && f.Progress.HP[i]*2 < f.member(f.Progress, i).MaxHP {
		add += fury
	}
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
	if resolve := f.talent(victim, "resolve"); resolve > 0 && f.Progress.HP[victim]*2 < f.member(f.Progress, victim).MaxHP {
		amount -= int(resolve)
	}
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
