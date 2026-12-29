package main

import (
	"fmt"
	"slices"
	"strings"
)

type masteryTrack struct {
	Fractions   [9]talentFractions `json:"talent_fractions,omitzero"`
	ResetTier   int                `json:"reset_tier,omitempty"`
	ResetAt     int64              `json:"reset_at,omitempty"`
	ResetCount  int64              `json:"reset_count,omitempty"`
	Forks       [9]bool            `json:"talent_forks,omitzero"`
	Rested      int64              `json:"rested_units,omitempty"`
	Lessons     [9]uint8
	Trained     bool
	Training    int
	Builds      [9]uint8
	LegacyRanks [9]string `json:"legacy_talent_ranks,omitzero"`
	Ranks       [9]string `json:"talent_ranks,omitzero"`
	XP          int
	Path        string
}
type masteryRules struct {
	Mentoring   mentorRules
	Trees       talentBook
	Thresholds  []int
	Professions map[string]string
}
type masteryView struct {
	Mentoring  *mentorView `json:"mentoring,omitempty"`
	Talents    *talentView `json:"talents,omitempty"`
	Mastery    string      `json:"mastery"`
	Rank       int         `json:"mastery_rank"`
	XP         int         `json:"mastery_xp"`
	Next       int         `json:"mastery_next"`
	Profession string      `json:"profession"`
	Bonus      string      `json:"bonus"`
}

func (f *fieldSession) checkMastery() error {
	if err := f.checkWaysides(); err != nil {
		return err
	}
	r := f.rules.Mastery
	if m := r.Mentoring; m.Percent < 1 || m.Percent > 100 || m.Ceiling <= 10 || m.Ceiling >= len(f.rules.Levels) {
		return fmt.Errorf("invalid reserve mentoring")
	}
	last := 0
	for _, n := range r.Thresholds {
		if n <= last {
			return fmt.Errorf("invalid mastery threshold %d", n)
		}
		last = n
	}
	if last == 0 {
		return fmt.Errorf("missing mastery thresholds")
	}
	for _, h := range f.heroes {
		if h.Passive.Profession != "" && !slices.Contains(f.economy.Professions, h.Passive.Profession) {
			return fmt.Errorf("invalid ancestry profession for %s", h.ID)
		}
		if !slices.Contains(f.economy.Professions, r.Professions[h.ID]) {
			return fmt.Errorf("missing profession for %s", h.ID)
		}
	}
	return nil
}

func (f *fieldSession) migrateMastery() {
	if f.Masteries != nil {
		return
	}
	f.Masteries = map[string]masteryTrack{}
	for id, unlocked := range f.Unlocked {
		if unlocked {
			credit := min(f.Progress.XP, f.rules.Mastery.Thresholds[0])
			f.Masteries[id] = masteryTrack{XP: credit, Training: credit, Trained: true}
		}
	}
}

func (f *fieldSession) gainMastery(id string, n int) {
	t := f.Masteries[id]
	steps := f.rules.Mastery.Thresholds
	t.Trained = true
	t.XP = min(steps[len(steps)-1], t.XP+n)
	f.Masteries[id] = t
}
func (f *fieldSession) masteryRank(id string) int {
	for i, n := range f.rules.Mastery.Thresholds {
		if f.Masteries[id].XP < n {
			return i
		}
	}
	return len(f.rules.Mastery.Thresholds)
}
func (f *fieldSession) masteryView(id string) masteryView {
	t := f.Masteries[id]
	v := masteryView{Mentoring: f.mentorStatus(id), Mastery: t.Path, XP: t.XP, Rank: f.masteryRank(id), Profession: f.rules.Mastery.Professions[id]}
	if v.Rank < len(f.rules.Mastery.Thresholds) {
		v.Next = f.rules.Mastery.Thresholds[v.Rank]
	}
	switch t.Path {
	case "valor":
		v.Bonus = fmt.Sprintf("+%d power • +%d armor", 2*v.Rank, v.Rank)
	case "guild":
		v.Bonus = fmt.Sprintf("+%d %s XP per task", v.Rank, v.Profession)
		if v.Rank >= 2 {
			switch v.Profession {
			case "Blacksmithing", "Weaving":
				v.Bonus += " • higher gear rarity up to the recipe limit"
			case "Alchemy", "Cooking":
				v.Bonus += " • longer boons"
			default:
				v.Bonus += " • +1 yield"
			}
		}
	}
	if slices.Contains(f.Lineup[:f.Progress.Size], id) {
		v.Talents = f.talentFrame(id)
		v.Talents.Stance = f.learnedDrill(id)
		if v.Talents.Stance == nil {
			v.Talents.Drill = f.masterLesson(id)
		}
		if f.TalentPlan != nil {
			f.TalentPlan.decorate(f, id, v.Talents)
		}
	}
	return v
}
func (f *fieldSession) chooseMastery(action string) {
	id, path, _ := strings.Cut(action, ":")
	switch {
	case strings.HasPrefix(path, "stance:"):
		f.switchDrill(id, path)
	case strings.HasPrefix(path, "book:"):
		if f.TalentPlan != nil {
			f.TalentPlan.command(f, id, strings.TrimPrefix(path, "book:"))
		}
	case strings.HasPrefix(path, "talent:") && f.TalentPlan == nil:
		f.chooseTalent(id, strings.TrimPrefix(path, "talent:"))
	case !f.canSwap():
		f.Progress.Message = "Visit camp to choose a path."
	case !f.unlocked(id) || f.masteryRank(id) < 1:
		f.Progress.Message = "Earn a mastery rank with this hero first."
	case path == "valor" || path == "guild":
		t := f.Masteries[id]
		t.Path = path
		f.Masteries[id] = t
		f.Progress.Message = f.hero(id).Name + " • " + f.masteryView(id).Bonus
		f.dirty = true
	}
}

func (f *fieldSession) guildRank(profession string) int {
	best := 0
	for _, id := range f.Lineup[:f.Progress.Size] {
		if f.rules.Mastery.Professions[id] == profession && f.Masteries[id].Path == "guild" {
			best = max(best, f.masteryRank(id))
		}
	}
	return best
}
func (f *fieldSession) harvestBonus(profession string) int {
	if f.guildRank(profession) >= 2 {
		return 1
	}
	return 0
}

// Practicing their own trade gives a hero mastery even outside combat.
// The highest active Guild specialist mentors the entire company.
func (f *fieldSession) practiceXP(profession string, n int) int {
	xp := n + f.guildRank(profession) + f.manualBonus(profession)
	for _, id := range f.Lineup[:f.Progress.Size] {
		if f.hero(id).Passive.Profession == profession {
			xp++
			break
		}
	}
	return xp
}

func (f *fieldSession) practice(profession string, n int) int {
	f.practiceTools(profession)
	xp := f.practiceXP(profession, n)
	f.gainTrade(profession, xp)
	for _, id := range f.Lineup[:f.Progress.Size] {
		if f.rules.Mastery.Professions[id] == profession {
			f.gainMastery(id, 2*n)
		}
	}
	f.dirty = true
	return xp
}
