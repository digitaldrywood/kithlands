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
	techniquePoints         = 4
	techniqueMask     uint8 = 3 << 6
	legacyTreeSize          = 12
	legacyTalentCount       = 3 * legacyTreeSize
	finisherLocal           = 11
	treeSize                = 18
	talentCount             = 3 * treeSize
)

type talentPosition struct {
	tree, tier, column, local int
	requires, excludes        []int
	requiredRank              int
}

func talentIndex(tree, local int) int {
	if local < 2 {
		return tree*2 + local
	}
	if local < legacyTreeSize {
		return 6 + tree*(legacyTreeSize-2) + local - 2
	}
	return legacyTalentCount + tree*(treeSize-legacyTreeSize) + local - legacyTreeSize
}

type talentLayout struct {
	Rows  [][]int
	Links [][]int
}

func (b *talentBook) linkTrees() error {
	if len(b.Layouts) != 3 {
		return fmt.Errorf("expected three talent layouts")
	}
	b.positions = make([]talentPosition, talentCount)
	for tree, layout := range b.Layouts {
		if len(layout.Rows) != 7 {
			return fmt.Errorf("invalid tier count in tree %d", tree)
		}
		left := []int{talentIndex(tree, 7), talentIndex(tree, 8), talentIndex(tree, 10)}
		right := []int{talentIndex(tree, 15), talentIndex(tree, 9), talentIndex(tree, 17)}
		var seen [treeSize]bool
		for tier, row := range layout.Rows {
			if len(row) != 4 {
				return fmt.Errorf("invalid columns in tree %d tier %d", tree, tier)
			}
			for column, local := range row {
				if local == -1 {
					continue
				}
				if local < 0 || local >= treeSize || seen[local] {
					return fmt.Errorf("invalid or duplicate talent %d in tree %d", local, tree)
				}
				seen[local] = true
				pos := talentPosition{tree: tree, tier: tier, column: column, local: local, requires: []int{}, excludes: []int{}}
				index := talentIndex(tree, local)
				if slices.Contains(left, index) {
					pos.excludes = right
				} else if slices.Contains(right, index) {
					pos.excludes = left
				}
				b.positions[index] = pos
			}
		}
		if slices.Contains(seen[:], false) {
			return fmt.Errorf("missing talent in tree %d", tree)
		}
		for _, link := range layout.Links {
			if len(link) != 2 || link[0] < 0 || link[0] >= treeSize || link[1] < 0 || link[1] >= treeSize {
				return fmt.Errorf("invalid talent link %v in tree %d", link, tree)
			}
			parent := talentIndex(tree, link[0])
			child := &b.positions[talentIndex(tree, link[1])]
			child.requiredRank = 2
			if child.local == finisherLocal {
				child.requiredRank = 1
			}
			if b.positions[parent].tier >= child.tier || b.Ranks[link[0]] < child.requiredRank ||
				len(child.requires) >= 2 || slices.Contains(child.requires, parent) || slices.Contains(child.excludes, parent) {
				return fmt.Errorf("unusable talent link %v in tree %d", link, tree)
			}
			child.requires = append(child.requires, parent)
		}
	}
	return nil
}

func (t *masteryTrack) buildPosition(slot int, p talentPosition) talentPosition {
	if p.local != 17 {
		return p
	}
	legacy := t.LegacyRanks[slot]
	if len(t.Ranks[slot]) == legacyTalentCount {
		legacy = t.Ranks[slot]
	}
	if len(legacy) == legacyTalentCount && legacy[talentIndex(p.tree, 9)] > '0' {
		p.excludes = []int{talentIndex(p.tree, 10)}
	}
	return p
}

func (p talentPosition) unlocked(t *masteryTrack, slot int) bool {
	return len(p.requires) == 0 || slices.ContainsFunc(p.requires, func(parent int) bool {
		return t.talentRank(slot, parent) >= p.requiredRank
	})
}

func (p talentPosition) rival(t *masteryTrack, slot int) int {
	for _, index := range p.excludes {
		if t.talentRank(slot, index) > 0 {
			return index
		}
	}
	return -1
}

func talentOffset(index int) int {
	if index >= 6 {
		return index + 2
	}
	return index
}

func (t *masteryTrack) talentRank(slot, index int) int {
	if ranks := t.Ranks[slot]; index < len(ranks) {
		return int(ranks[index]) - '0'
	}
	if index < 6 && t.Builds[slot]&(1<<index) != 0 {
		return 1
	}
	return 0
}

func (t *masteryTrack) advanceTalent(slot, index int) {
	if len(t.Ranks[slot]) == legacyTalentCount {
		t.LegacyRanks[slot] = t.Ranks[slot]
	}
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

func (b talentBook) validLegacyRanks(ranks string, forks bool) bool {
	if len(ranks) != legacyTalentCount {
		return false
	}
	for tree := range 3 {
		spent := 0
		learned := func(local int) bool { return ranks[talentIndex(tree, local)] > '0' }
		for local := range legacyTreeSize {
			rank := int(ranks[talentIndex(tree, local)]) - '0'
			if rank == 0 {
				continue
			}
			tier := local / 2
			if local == finisherLocal {
				tier = 6
			}
			if rank < 0 || rank > b.Ranks[local] || spent < tier*5 {
				return false
			}
			switch local {
			case 1, finisherLocal:
				if !learned(local - 1) {
					return false
				}
			case 4, 7:
				if !learned(local - 2) {
					return false
				}
			case 8, 9:
				if forks && (!learned(local-2) || learned(17-local)) {
					return false
				}
			case 10:
				if !learned(8) && !learned(9) {
					return false
				}
			}
			spent += rank
		}
	}
	return true
}

func (b talentBook) validBuild(t *masteryTrack, slot int) bool {
	legacy := t.LegacyRanks[slot]
	switch len(t.Ranks[slot]) {
	case 0:
		if legacy != "" {
			return false
		}
		for tree := range 3 {
			if t.talentRank(slot, tree*2+1) > 0 && t.talentRank(slot, tree*2) == 0 {
				return false
			}
		}
	case legacyTalentCount:
		if legacy != "" {
			return false
		}
		legacy = t.Ranks[slot]
	case talentCount:
	default:
		return false
	}
	if legacy != "" && !b.validLegacyRanks(legacy, t.Forks[slot]) {
		return false
	}
	spent := 0
	for tree := range 3 {
		branch := 0
		for tier, row := range b.Layouts[tree].Rows {
			previous := branch
			for _, local := range row {
				if local < 0 {
					continue
				}
				i := talentIndex(tree, local)
				rank := t.talentRank(slot, i)
				if rank < 0 || rank > b.Ranks[local] || (i < 6 && (rank > 0) != (t.Builds[slot]&(1<<i) != 0)) {
					return false
				}
				prior := 0
				if i < len(legacy) {
					prior = int(legacy[i]) - '0'
				}
				if rank < prior {
					return false
				}
				pos := t.buildPosition(slot, b.positions[i])
				if rank > 0 && prior == 0 && (previous < tier*5 || !pos.unlocked(t, slot) || pos.rival(t, slot) >= 0) {
					return false
				}
				branch += rank
			}
		}
		spent += branch
	}
	selected := t.Builds[slot] & techniqueMask
	return spent <= b.points(t.Training) && (selected == 0 || selected != techniqueMask && spent >= techniquePoints && b.Techniques.rank(t.Training) > 0)
}

type talentChannel int

const (
	strikeDamage talentChannel = iota
	spellHealing
	guardReduction
	drainHealing
	manaSavings
	techniqueDamage
	techniqueHealing
	finisherDamage
	finisherHealing
	rhythmPower
	comboDamage
	secondSplashDamage
	thirdSplashDamage
	talentChannels
)

const talentScale = 10000

type talentFractions [talentChannels]int16

func (f *fieldSession) talentBalance(i int) talentFractions {
	id := f.Lineup[i]
	slot := f.rules.Mastery.Trees.Classes[f.hero(id).Trait].Slot
	return f.Masteries[id].Fractions[slot]
}

func (f *fieldSession) talentDelta(i int, channel talentChannel, amount int, rate float64, apply bool) int {
	if amount <= 0 || rate <= 0 || i < 0 || i >= f.Progress.Size {
		return 0
	}
	if apply {
		return f.scaleTalent(i, channel, amount, rate, nil)
	}
	balance := f.talentBalance(i)
	return f.scaleTalent(i, channel, amount, rate, &balance)
}

func (f *fieldSession) scaleTalent(i int, channel talentChannel, amount int, rate float64, balance *talentFractions) int {
	if rate <= 0 || amount <= 0 {
		return 0
	}
	if balance != nil {
		return balance.apply(channel, amount, rate)
	}
	id := f.Lineup[i]
	slot := f.rules.Mastery.Trees.Classes[f.hero(id).Trait].Slot
	t := f.Masteries[id]
	delta := t.Fractions[slot].apply(channel, amount, rate)
	f.Masteries[id] = t
	return delta
}

func (balance *talentFractions) apply(channel talentChannel, amount int, rate float64) int {
	value := int(math.Round(float64(amount)*rate*talentScale)) + int(balance[channel])
	delta := (value + talentScale/2) / talentScale
	balance[channel] = int16(value - delta*talentScale)
	return delta
}

func (n talentNode) percentage() bool {
	switch n.Kind {
	case "guard", "stun", "cooldown", "veil", "freeze", "brace", "cast":
		return false
	}
	return true
}

func (n talentNode) power(rank, limit int) float64 {
	return math.Round(n.Value*float64(rank)*10000/float64(limit)) / 10000
}

func (n talentNode) detail(rank, limit int) string {
	value := n.power(rank, limit)
	if n.percentage() {
		value *= 100
	}
	return strings.ReplaceAll(n.Detail, "#", strconv.FormatFloat(math.Round(value*10000)/10000, 'f', -1, 64))
}

type talentBranch struct {
	Name  string
	Nodes []talentNode
}

type talentClass struct {
	Branches   []talentBranch
	tree       []talentNode
	details    [][]string
	rankValues [][]string
	Slot       int
	Melee      bool
	Nodes      []talentNode
}
type talentBook struct {
	Layouts    []talentLayout
	positions  []talentPosition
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
	TrainingHint    string             `json:"training_hint,omitempty"`
	Drill           *drillLesson       `json:"drill,omitempty"`
	Stance          *drillChoice       `json:"stance,omitempty"`
	Conversion      *talentCampView    `json:"conversion,omitempty"`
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
	Combined       string   `json:"combined,omitempty"`
	RankValues     []string `json:"rank_values,omitempty"`
	Requirement    string   `json:"requirement,omitempty"`
	Warning        string   `json:"warning,omitempty"`
	Excludes       []int    `json:"excludes"`
	Column         int      `json:"column"`
	RequiredRank   int      `json:"required_rank"`
	Tree           int      `json:"tree"`
	Tier           int      `json:"tier"`
	RequiredPoints int      `json:"required_points"`
	Rank           int      `json:"rank"`
	MaxRank        int      `json:"max_rank"`
	NextDetail     string   `json:"next_detail,omitempty"`
	Requires       []int    `json:"requires"`
	Kind           string   `json:"kind"`
	Preview        string   `json:"preview,omitempty"`
	Name           string   `json:"name"`
	Detail         string   `json:"detail"`
	Learned        bool     `json:"learned"`
	Action         string   `json:"action,omitempty"`
	Reason         string   `json:"reason,omitempty"`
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
	if err := b.linkTrees(); err != nil {
		return err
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
		c.tree = make([]talentNode, talentCount)
		copy(c.tree, b.Roles[h.Role])
		copy(c.tree[4:], c.Nodes)
		names := map[string]bool{}
		for tree, branch := range c.Branches {
			if branch.Name == "" || names[branch.Name] || len(branch.Nodes) != treeSize-2 {
				return fmt.Errorf("invalid branch %q for %s", branch.Name, h.Title)
			}
			names[branch.Name] = true
			for i, node := range branch.Nodes {
				c.tree[talentIndex(tree, i+2)] = node
			}
		}
		c.details = make([][]string, len(c.tree))
		c.rankValues = make([][]string, len(c.tree))
		for i, n := range c.tree {
			limit := b.Ranks[b.positions[i].local]
			if strings.Count(n.Detail, "#") != 1 || strings.Contains(n.Detail, "#%") != n.percentage() {
				return fmt.Errorf("missing talent value in %s", n.Name)
			}
			c.details[i] = make([]string, limit+1)
			for rank := 1; rank <= limit; rank++ {
				if n.power(rank, limit) <= n.power(rank-1, limit) {
					return fmt.Errorf("no gain from %s rank %d", n.Name, rank)
				}
				c.details[i][rank] = n.detail(rank, limit)
				if n.percentage() && limit > 1 {
					c.rankValues[i] = append(c.rankValues[i], talentPercent(n.power(rank, limit)))
				}
			}
		}
		b.Classes[id] = c
		for _, n := range slices.Concat(c.tree, b.Lessons[id]) {
			if n.Value <= 0 || n.Name == "" || n.Detail == "" || n.percentage() && (n.Value >= 1 || !strings.Contains(n.Detail, "%")) {
				return fmt.Errorf("invalid talent %s", n.Name)
			}
			switch n.Kind {
			case "attack", "interrupt", "fury", "slayer", "resolve", "guard", "stun", "tempo", "cost", "cooldown", "veil", "freeze", "brace", "siphon", "wound", "rescue", "restore", "heavy", "block", "far", "close", "opening", "ambush", "bloom", "slash", "spark", "rush", "control", "cast", "shielded", "threat":
			default:
				return fmt.Errorf("unknown talent effect %s", n.Kind)
			}
		}
	}
	if err := b.loadFinishers(dir); err != nil {
		return err
	}
	for id, c := range b.Classes {
		card := cards[id]
		trigger := "On " + card.Signature + " hit"
		if f.roleOrder(card.Role) == healer {
			trigger = "On " + card.Signature + " healing in combat"
		}
		for tree, skill := range b.Finishers[id] {
			effect, ok := strings.CutPrefix(skill.Detail, "Signature: ")
			if !ok || effect == "" {
				return fmt.Errorf("missing signature effect in %s tree %d", id, tree)
			}
			detail := trigger + " · " + effect
			b.Finishers[id][tree].Detail = detail
			c.details[talentIndex(tree, finisherLocal)][1] += "\n" + detail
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
func (f *fieldSession) checkTrainingRecords(s *expedition, plan *talentPlan, next talentBook) error {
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
			for _, fraction := range t.Fractions[slot] {
				if fraction < -talentScale/2 || fraction >= talentScale/2 {
					return fmt.Errorf("invalid talent remainder for %s", id)
				}
			}
			if mask == 0 && t.Ranks[slot] == "" && t.LegacyRanks[slot] == "" && t.Fractions[slot] == (talentFractions{}) {
				continue
			}
			allowed := slices.ContainsFunc(h.Classes, func(c classCard) bool { return b.Classes[c.Trait].Slot == slot })
			book := b
			if plan != nil {
				book = plan.bookFor(b, next, id, slot)
			}
			if !allowed || !book.validBuild(&t, slot) {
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

func talentPercent(rate float64) string {
	return strconv.FormatFloat(math.Round(rate*10000)/100, 'f', -1, 64) + "%"
}

func (f *fieldSession) talentFrame(id string) *talentView {
	b := f.careerBook(id)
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
		Choices: make([]talentChoice, 0, len(class.tree)), Techniques: []talentChoice{},
	}
	for _, branch := range class.Branches {
		v.Trees = append(v.Trees, branch.Name)
	}
	totals := make(map[string]float64)
	if n := f.lesson(id); n.Name != "" {
		totals[n.Kind] = n.Value
		v.Lesson = n.Name + " · " + n.Detail
	}
	for i, pos := range b.positions {
		rank := t.talentRank(slot, i)
		if rank > 0 {
			node := class.tree[i]
			totals[node.Kind] += node.power(rank, b.Ranks[pos.local])
		}
		v.TreeSpent[pos.tree] += rank
		v.Spent += rank
	}
	v.Available = points - v.Spent
	if !v.AtCamp {
		switch {
		case f.Home != nil:
			origin := f.story(id)
			progress := f.Chapters[id]
			v.TrainingHint = fmt.Sprintf("%s · %d/%d steps. Finish the story to train at camp. Your points carry over.", origin.chapterTitle(progress), progress, len(origin.Steps))
		case f.Visiting != "":
			v.TrainingHint = "Leave the story visit and return to camp to train."
		case f.Contract != nil:
			v.TrainingHint = "Return from the contract to train at camp."
		}
	}
	if points < len(b.Steps) {
		v.Next = b.Steps[points]
	}
	base := "mastery:" + id + ":talent:" + h.ClassID + ":" + strconv.Itoa(int(mask)) + ":"
	if t.Ranks[slot] != "" {
		base += t.Ranks[slot] + ":"
	}
	if v.AtCamp && v.Spent > 0 && f.Gold >= v.ResetCost {
		v.Reset = fmt.Sprintf("%sreset:%d:%d", base, t.ResetCount, v.ResetCost)
	}
	signatures := f.signatures()
	for i, n := range class.tree {
		pos := t.buildPosition(slot, b.positions[i])
		rank := t.talentRank(slot, i)
		limit := b.Ranks[pos.local]
		c := talentChoice{
			Name: n.Name, RankValues: class.rankValues[i], Detail: class.details[i][max(1, rank)], Kind: n.Kind, Requires: pos.requires,
			Column: pos.column, RequiredRank: pos.requiredRank, Excludes: pos.excludes,
			Learned: rank > 0, Rank: rank, MaxRank: limit, Tree: pos.tree, Tier: pos.tier, RequiredPoints: pos.tier * 5,
		}
		if f.Progress.Size == 1 && n.Kind == "threat" {
			c.Requirement = "Useful in a party. When you fight alone, enemies have no other target."
		}
		if !signatures {
			if pos.local == finisherLocal {
				c.Requirement = fmt.Sprintf("%s needs party level %d and %d heroes.", h.Signature, f.rules.SignatureLevel, enemyID)
			}
			switch n.Kind {
			case "veil", "brace", "freeze", "siphon", "bloom":
				c.Requirement = fmt.Sprintf("Takes effect at party level %d with %d heroes.", f.rules.SignatureLevel, enemyID)
			}
		}
		if rank < limit {
			c.NextDetail = class.details[i][rank+1]
		}
		rival := pos.rival(&t, slot)
		if rank == 0 && rival < 0 && (pos.local == 7 || pos.local == 15) {
			c.Warning = "Choosing this locks the " + class.tree[pos.excludes[0]].Name + " path until reset."
		}
		switch {
		case rank == 0 && rival >= 0:
			c.Reason = "Locked by " + class.tree[rival].Name + ". Reset to switch."
		case rank >= limit:
			c.Reason = "Max rank"
		case rank == 0 && !pos.unlocked(&t, slot):
			c.Reason = "Requires "
			if c.RequiredRank > 1 {
				c.Reason += fmt.Sprintf("rank %d in ", c.RequiredRank)
			}
			c.Reason += class.tree[c.Requires[0]].Name
			if len(c.Requires) > 1 {
				c.Reason += " or " + class.tree[c.Requires[1]].Name
			}
		case v.TreeSpent[c.Tree] < c.RequiredPoints:
			c.Reason = fmt.Sprintf("Requires %d points in %s.", c.RequiredPoints, v.Trees[c.Tree])
		case !v.AtCamp:
			c.Reason = "Visit camp to train."
		case v.Available <= 0:
			c.Reason = "No points available."
		default:
			c.Action = base + strconv.Itoa(talentOffset(i))
		}
		if total := totals[n.Kind]; n.percentage() && total > n.power(rank, limit) {
			c.Combined = talentPercent(total)
			if c.Action != "" {
				c.Combined += " → " + talentPercent(total-n.power(rank, limit)+n.power(rank+1, limit))
			}
		}
		v.Choices = append(v.Choices, c)
	}
	if len(b.Techniques.Steps) > 0 {
		b.Techniques.offer(v, h, base, mask, v.AtCamp)
	}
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
		t.LegacyRanks[slot] = ""
		t.Fractions[slot] = talentFractions{}
		f.Progress.Message = fmt.Sprintf("%s • Talent points refunded for %d gold", h.Name, v.ResetCost)
	} else {
		matches := func(c talentChoice) bool { return c.Action == key }
		if i := slices.IndexFunc(v.Choices, matches); i >= 0 {
			if v.Spent == 0 {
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
	b := f.careerBook(id)
	slot := b.Classes[h.Trait].Slot
	mask := t.Builds[slot]
	if mask == 0 && t.Ranks[slot] == "" {
		return total
	}
	for j, n := range b.Classes[h.ClassID].tree {
		if n.Kind == kind {
			if rank := t.talentRank(slot, j); rank > 0 {
				total += n.power(rank, b.Ranks[b.positions[j].local])
			}
		}
	}
	return total
}

func (f *fieldSession) guardDuration(i int) float64 {
	return math.Round((4+f.talent(i, "guard"))*10000) / 10000
}

func (f *fieldSession) dazeDuration(i int, enraged bool) float64 {
	if enraged {
		return .8
	}
	return math.Round((2+f.talent(i, "stun"))*10000) / 10000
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
		s.Description = fmt.Sprintf("Hold attackers within 8 m and block 75%% of damage for %gs. Protect everyone at level 4 with three heroes.", f.guardDuration(i))
	}
	if s.ID == "interrupt" {
		s.Description = fmt.Sprintf("Solo heroes and tanks stop a cast and stun for %gs, or %gs against enraged foes.", f.dazeDuration(i, false), f.dazeDuration(i, true))
	}
	if s.ID == "spark" && f.meleeDPS(i) {
		s.Range = f.attackReach(i)
	}
	switch s.ID {
	case "mend", "slash", "spark":
		s.Cooldown = max(.8, s.Cooldown-f.talent(i, "cooldown"))
		if rate := f.talent(i, "cost"); rate > 0 && s.Cost > 0 {
			s.baseCost = s.Cost
			s.Cost = max(1, s.Cost-f.talentDelta(i, manaSavings, s.Cost, rate, false))
		}
		s.Duration = max(0, s.Duration-f.talent(i, "cast"))
	}
	return s
}
func (f *fieldSession) attackImpact(e *foeState, i, amount int, kind string) int {
	amount = f.strikeAmount(e, i, amount, kind, true)
	e.Threat[i] += f.strikeThreat(i, amount, kind)
	return amount
}

func (f *fieldSession) strikeAmount(e *foeState, i, amount int, kind string, apply bool) int {
	if apply {
		return f.strikeWithBalance(e, i, amount, kind, nil, 0)
	}
	balance := f.talentBalance(i)
	return f.strikeWithBalance(e, i, amount, kind, &balance, 0)
}

func (f *fieldSession) strikeWithBalance(e *foeState, i, amount int, kind string, balance *talentFractions, delay float64) int {
	add := f.talent(i, kind) + f.apprenticeDamage(i, e, kind)
	if slayer := f.talent(i, "slayer"); slayer > 0 && f.bossEncounter(e) {
		add += slayer
	}
	if fury := f.talent(i, "fury"); fury > 0 && f.Progress.HP[i]*2 < f.member(f.Progress, i).MaxHP {
		add += fury
	}
	if e.HP*3 <= e.MaxHP {
		add += f.talent(i, "wound")
	}
	if e.HP*3 > e.MaxHP*2 {
		add += f.talent(i, "opening")
	}
	if e.HP*4 > e.MaxHP*3 {
		add += f.talent(i, "ambush")
	}
	if e.Remaining > 0 || e.Stun > 0 || e.Bind > 0 {
		add += f.talent(i, "control")
	}
	if f.guarded(i) && !expiresBeforeImpact(f.Shield, delay) {
		add += f.talent(i, "shielded")
	}
	if f.Members[i].dist(e.point) >= 4 {
		add += f.talent(i, "far")
	} else {
		add += f.talent(i, "close")
	}
	amount = f.damageAfterWeakness(amount, delay)
	amount += f.scaleTalent(i, strikeDamage, amount, add, balance)
	if d := f.stance(i, kind); d != nil && amount > 0 {
		switch d.Class {
		case "flame":
			amount = max(1, (amount*(100+d.Percent)+50)/100)
		case "ward", "leech", "frost":
			amount = max(1, (amount*(100-d.Percent)+50)/100)
		}
	}
	if amount > 0 && f.thorns(e) && !expiresBeforeImpact(e.Remaining, delay) {
		return max(1, (amount*(100-f.court.Collar.Block)+50)/100)
	}
	if amount > 0 && f.glassShield(e) && !expiresBeforeImpact(e.Remaining, delay) {
		return max(1, (amount*(100-f.secondToll.shoals.Lightship.Sights.Shield.Block)+50)/100)
	}
	if amount > 0 && f.lineTaut(e) && !expiresBeforeImpact(e.Remaining, delay) {
		return max(1, (amount*(100-f.secondToll.shoals.Hawser.Brace)+50)/100)
	}
	if amount > 0 && f.chainBraced(e) && !expiresBeforeImpact(e.Remaining, delay) {
		return max(1, (amount*(100-f.secondToll.collar.Brace)+50)/100)
	}
	if trap := f.bracedTraps[e.ID]; amount > 0 && trap.braced(e) && !expiresBeforeImpact(e.Remaining, delay) {
		return max(1, (amount*(100-trap.BracePercent)+50)/100)
	}
	return amount
}

func (f *fieldSession) damageThreat(i, amount int) float64 {
	threat := float64(amount) * (1 - f.talent(i, "threat"))
	if i == f.roleIndex(tank) {
		threat *= 1.8
	}
	return threat
}

func (f *fieldSession) healingThreat(source, restored int) {
	if restored <= 0 || f.Progress.HP[source] <= 0 {
		return
	}
	count := 0
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing && e.HP > 0 && !e.Returning {
			count++
		}
	}
	if count == 0 {
		return
	}
	share := float64(restored) * .5 * (1 - f.talent(source, "threat")) / float64(count)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing && e.HP > 0 && !e.Returning {
			e.Threat[source] += share
		}
	}
}

func (f *fieldSession) healingImpact(i, target, amount int, balance *talentFractions) int {
	return f.healingImpactAt(i, target, f.Progress.HP[target], amount, balance)
}

func (f *fieldSession) healingImpactAt(i, target, hp, amount int, balance *talentFractions) int {
	rate := f.talent(i, "restore")
	if hp*2 < f.member(f.Progress, target).MaxHP {
		rate += f.talent(i, "rescue")
	}
	return amount + f.scaleTalent(i, spellHealing, amount, rate, balance)
}

func (f *fieldSession) mitigate(victim, hp, amount int, heavy, guarded bool, balance *talentFractions) int {
	amount = max(1, amount)
	var rate float64
	if resolve := f.talent(victim, "resolve"); resolve > 0 && hp*2 < f.member(f.Progress, victim).MaxHP {
		rate += resolve
	}
	if heavy {
		rate += f.talent(victim, "heavy")
	}
	if guarded {
		rate += f.talent(victim, "block")
	}
	return max(0, amount-f.scaleTalent(victim, guardReduction, amount, rate, balance))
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
	until := f.Elapsed + min(f.Shield, f.guardDuration(i))
	for j := range f.Foes {
		e := &f.Foes[j]
		if f.inChallengeReach(e, i) {
			e.applyChallenge(i)
			e.TauntUntil = until
		}
	}
}

func (f *fieldSession) tauntLeft(e *foeState) float64 {
	if e.TauntUntil <= f.Elapsed+impactTolerance || !e.Chasing || e.Returning {
		return 0
	}
	if owner := f.roleIndex(tank); owner < 0 || f.Progress.HP[owner] <= 0 {
		return 0
	}
	return min(f.Shield, e.TauntUntil-f.Elapsed)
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

func (e *foeState) decayThreat(dt float64) {
	for i := range e.Threat {
		e.Threat[i] *= max(0, 1-dt*.16)
	}
}

func (e *foeState) forecastThreat(duration float64) {
	for remaining := duration; remaining > impactTolerance; remaining -= combatStep {
		e.Bind = max(0, e.Bind-combatStep)
		if e.Stun > 0 {
			e.Stun -= combatStep
			continue
		}
		e.decayThreat(combatStep)
		if e.Remaining > 0 {
			e.Remaining -= combatStep
			if e.Remaining <= impactTolerance {
				e.endWindup()
			}
		}
	}
}

func (f *fieldSession) threatTarget(e *foeState, dt float64) int {
	if dt > 0 {
		e.decayThreat(dt)
	}
	return f.leadingThreat(e, f.tauntLeft(e) > 0)
}

func threatScore(e *foeState, i, front int, taunted bool) float64 {
	score := e.Threat[i]
	if i == front {
		score += tankThreat
		if taunted {
			score += 1000
		}
	}
	return score
}

func (f *fieldSession) leadingThreat(e *foeState, taunted bool) int {
	victim := f.Leader
	best := -1.0
	front := f.frontliner()
	for i := range f.Progress.Size {
		if !f.threatCandidate(e, i) {
			continue
		}
		score := threatScore(e, i, front, taunted)
		if score > best {
			best = score
			victim = i
		}
	}
	return victim
}
