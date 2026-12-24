package main

import (
	"math"
	"slices"
	"testing"
)

type talentBudgetState struct {
	spent              int
	unlocked, excluded uint64
}

type talentBudgetBuild struct {
	bonus float64
	ranks [talentCount]byte
}

func talentTreeFrontier(b talentBook, c talentClass, tree int, kinds []string) map[int]talentBudgetBuild {
	states := map[talentBudgetState]talentBudgetBuild{{}: {}}
	for tier, row := range b.Layouts[tree].Rows {
		for _, local := range row {
			if local < 0 {
				continue
			}
			i := talentIndex(tree, local)
			pos, node := b.positions[i], c.tree[i]
			bit := uint64(1) << i
			var excludes uint64
			for _, rival := range pos.excludes {
				excludes |= 1 << rival
			}
			unlocks := make([]uint64, b.Ranks[local]+1)
			for j, child := range b.positions {
				if slices.Contains(child.requires, i) {
					for rank := child.requiredRank; rank < len(unlocks); rank++ {
						unlocks[rank] |= 1 << j
					}
				}
			}
			next := make(map[talentBudgetState]talentBudgetBuild)
			for state, build := range states {
				limit := b.Ranks[local]
				if state.spent < tier*5 || state.excluded&bit != 0 || len(pos.requires) > 0 && state.unlocked&bit == 0 {
					limit = 0
				}
				state.unlocked &^= bit
				state.excluded &^= bit
				for rank := 0; rank <= limit; rank++ {
					key, candidate := state, build
					if rank > 0 {
						key.spent += rank
						key.unlocked |= unlocks[rank]
						key.excluded |= excludes
						candidate.ranks[i] = byte(rank)
						if slices.Contains(kinds, node.Kind) {
							candidate.bonus += node.power(rank, limit)
						}
					}
					if prev, ok := next[key]; !ok || candidate.bonus > prev.bonus {
						next[key] = candidate
					}
				}
			}
			states = next
		}
	}
	best := make(map[int]talentBudgetBuild)
	for state, build := range states {
		if prev, ok := best[state.spent]; !ok || build.bonus > prev.bonus {
			best[state.spent] = build
		}
	}
	return best
}

func bestTalentBudget(b talentBook, classID string, kinds []string) (talentBudgetBuild, uint8) {
	var start talentBudgetBuild
	var lesson uint8
	for i, node := range b.Lessons[classID] {
		if slices.Contains(kinds, node.Kind) && node.Value > start.bonus {
			start.bonus = node.Value
			lesson = uint8(i + 1)
		}
	}
	best := map[int]talentBudgetBuild{0: start}
	for tree := range b.Layouts {
		next := make(map[int]talentBudgetBuild)
		for cost, option := range talentTreeFrontier(b, b.Classes[classID], tree, kinds) {
			for spent, prior := range best {
				total := spent + cost
				if total > len(b.Steps) {
					continue
				}
				if prev, ok := next[total]; ok && prev.bonus >= prior.bonus+option.bonus {
					continue
				}
				combined := prior
				combined.bonus += option.bonus
				for i, n := range option.ranks {
					combined.ranks[i] += n
				}
				next[total] = combined
			}
		}
		best = next
	}
	return best[len(b.Steps)], lesson
}

func TestTalentBudget(t *testing.T) {
	f := fresh(t)
	b := f.rules.Mastery.Trees
	for _, hero := range trainingCareers(f) {
		t.Run(hero.ClassID, func(t *testing.T) {
			f.Lineup[0] = hero.ID
			f.ClassChoices = map[string]string{hero.ID: hero.ClassID}
			slot := b.Classes[hero.ClassID].Slot
			var ordinary, conditional float64
			check := func(ceiling float64, kinds ...string) float64 {
				t.Helper()
				build, lesson := bestTalentBudget(b, hero.ClassID, kinds)
				track := masteryTrack{Training: b.Steps[len(b.Steps)-1]}
				track.Lessons[slot] = lesson
				spent := 0
				for i, n := range build.ranks {
					for range n {
						track.advanceTalent(slot, i)
						spent++
					}
				}
				if spent != 51 || !b.validBuild(&track, slot) {
					t.Fatalf("illegal maximum for %v: %s", kinds, track.Ranks[slot])
				}
				f.Masteries[hero.ID] = track
				actual := 0.
				for _, kind := range kinds {
					actual += f.talent(0, kind)
				}
				if math.Abs(actual-build.bonus) > .000001 || actual > ceiling+.000001 {
					t.Errorf("%v: combat %.2f%%, optimum %.2f%%, ceiling %.2f%%, lesson %d, ranks %s", kinds, actual*100, build.bonus*100, ceiling*100, lesson, track.Ranks[slot])
				}
				return actual * 100
			}
			healing := check(.70, "restore", "rescue")
			mitigation := check(.50, "heavy", "resolve", "block")
			drain := check(.45, "siphon")
			savings := check(.30, "cost")
			tempo := check(.70, "tempo")
			threat := check(.60, "threat")
			for _, strike := range []string{"attack", "spark", "slash", "rush", "interrupt", "bloom"} {
				if !slices.ContainsFunc(b.Classes[hero.ClassID].tree, func(n talentNode) bool { return n.Kind == strike }) {
					continue
				}
				for _, distance := range []string{"far", "close"} {
					ordinary = max(ordinary, check(.40, strike, distance))
					common := []string{strike, distance, "control", "fury", "shielded", "slayer"}
					conditional = max(conditional, check(.75, append(common, "ambush", "opening")...), check(.75, append(common, "wound")...))
				}
			}
			t.Logf("damage %.0f%%, conditional %.0f%%, healing %.0f%%, mitigation %.0f%%, siphon %.0f%%, mana savings %.0f%%, tempo %.0f%%, threat reduction %.0f%%",
				ordinary, conditional, healing, mitigation, drain, savings, tempo, threat)
		})
	}
}

func TestTalentBudgetAlternatives(t *testing.T) {
	f := fresh(t)
	b := f.rules.Mastery.Trees
	id := f.heroes[0].ClassID
	b.Classes = make(map[string]talentClass)
	b.Lessons = map[string][]talentNode{id: {{Kind: "heavy", Value: .03}, {Kind: "heavy", Value: .05}}}
	for tree := range b.Layouts {
		for _, winner := range []int{7, 15} {
			c := talentClass{tree: make([]talentNode, talentCount)}
			for _, local := range []int{7, 15} {
				c.tree[talentIndex(tree, local)] = talentNode{Kind: "heavy", Value: .1}
			}
			c.tree[talentIndex(tree, winner)].Value = .15
			b.Classes[id] = c
			build, lesson := bestTalentBudget(b, id, []string{"heavy"})
			if lesson != 2 || math.Abs(build.bonus-.20) > .000001 || int(build.ranks[talentIndex(tree, winner)]) != b.Ranks[winner] {
				t.Errorf("tree %d: expected only path %d and the stronger lesson, got lesson %d, %.2f%% from %v", tree, winner, lesson, build.bonus*100, build.ranks)
			}
		}
	}
}
