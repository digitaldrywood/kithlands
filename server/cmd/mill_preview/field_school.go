package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The enrollment belongs to the hero, not a career, role or party position.
// Guild projects, discoveries and inventory remain company property.
type heroStudy struct {
	Training  map[string]tradeTraining `json:"training,omitempty"`
	Primaries []string                 `json:"primaries"`
	Practice  map[string]int           `json:"practice"`
}

type tradeTraining struct{ Skill, Cap int }
type tradeSchool struct {
	Secondary map[string]struct{ Station, Manual, Exam, Task string }
	Ranks     []struct {
		Name                             string
		Cap, Skill, Cost, Books, Samples int
	}
	Limit       int
	Primary     map[string][]string
	Common      []string
	Independent map[string]string
}

type enrollment struct {
	Primary  bool     `json:"primary"`
	Common   bool     `json:"common"`
	Learned  bool     `json:"learned"`
	Supports []string `json:"supports"`
	Reason   string   `json:"reason"`
	Editable bool     `json:"editable"`
	Loses    []string `json:"loses,omitempty"`
	Keeps    []string `json:"keeps,omitempty"`
}

func (s tradeSchool) validate(e *economyRules) error {
	if s.Limit != 2 || len(s.Primary)+len(s.Common) != len(e.Professions)+len(s.Independent) {
		return fmt.Errorf("invalid profession school")
	}
	if len(s.Ranks) != 4 || len(s.Secondary) != 2 {
		return fmt.Errorf("missing secondary training")
	}
	for i, r := range s.Ranks {
		if r.Name == "" || r.Cap != (i+1)*75 || r.Skill > i*75 || r.Skill < 0 || r.Books < 0 || r.Samples < 0 || r.Cost < 0 {
			return fmt.Errorf("invalid secondary rank %d", i+1)
		}
	}
	for name, lesson := range s.Secondary {
		if !slices.Contains(s.Common, name) || e.Stations[lesson.Station] == "" || e.Vendor[lesson.Manual] <= 0 || !slices.ContainsFunc(e.Recipes, func(r fieldRecipe) bool {
			return r.Output == lesson.Exam && r.Profession == name && secondaryRequirement(r.Level) <= s.Ranks[3].Skill
		}) {
			return fmt.Errorf("invalid secondary training for %s", name)
		}
	}
	for name, tip := range s.Independent {
		if name == "" || tip == "" || e.Icons[name] == "" || !slices.Contains(s.Common, name) || slices.Contains(e.Professions, name) {
			return fmt.Errorf("invalid independent skill %q", name)
		}
	}
	for _, name := range e.Professions {
		supports, primary := s.Primary[name]
		if primary == slices.Contains(s.Common, name) {
			return fmt.Errorf("ambiguous or missing profession %q", name)
		}
		for i, skill := range supports {
			if _, selectable := s.Primary[skill]; !selectable || name == skill || e.Specialties[skill].Rare == "" || len(s.Primary[skill]) > 0 || slices.Contains(supports[:i], skill) {
				return fmt.Errorf("invalid gathering skill %q for %q", skill, name)
			}
		}
	}
	return nil
}

// Existing playable saves retain their rank in every trade even after
// changing professions. New companions start with their own blank records.
func (f *fieldSession) openSchool() {
	f.Studies = map[string]heroStudy{}
	for _, h := range f.heroes {
		if f.unlocked(h.ID) || slices.Contains(f.Lineup[:f.Progress.Size], h.ID) {
			f.Studies[h.ID] = heroStudy{Practice: maps.Clone(f.Trades)}
		}
	}
}

func (f *fieldSession) knownTrade(name string) bool {
	return slices.Contains(f.economy.Professions, name) || f.school.Independent[name] != ""
}

func (f *fieldSession) checkSchool(s *expedition) error {
	for id, record := range s.Studies {
		if f.hero(id).ID == "" || len(record.Primaries) > f.school.Limit {
			return fmt.Errorf("invalid profession enrollment for %s", id)
		}
		for i, name := range record.Primaries {
			if _, ok := f.school.Primary[name]; !ok || slices.Contains(record.Primaries[:i], name) {
				return fmt.Errorf("invalid primary profession %q", name)
			}
		}
		for name, lesson := range record.Training {
			if _, ok := f.school.Secondary[name]; !ok || lesson.Cap <= 0 || lesson.Cap > 300 || lesson.Cap%75 != 0 || lesson.Skill < 1 || lesson.Skill > lesson.Cap {
				return fmt.Errorf("invalid training in %q", name)
			}
		}
		for name, xp := range record.Practice {
			if xp < 0 || !f.knownTrade(name) {
				return fmt.Errorf("invalid practice in %q", name)
			}
		}
	}
	return nil
}

func (f *fieldSession) primaries(id string) []string {
	return append([]string{}, f.Studies[id].Primaries...)
}

func (f *fieldSession) hasProfession(name string) bool {
	// The original non-creation demo keeps its shared ledger until enrollment.
	if f.Studies == nil {
		return f.knownTrade(name)
	}
	if _, ok := f.school.Secondary[name]; ok {
		return f.secondarySkill(name) > 0
	}
	return f.school.grants(f.Studies[f.Lineup[f.Leader]].Primaries, name, "")
}

func (s tradeSchool) grants(choices []string, name, except string) bool {
	if slices.Contains(s.Common, name) {
		return true
	}
	for _, chosen := range choices {
		if chosen != except && (name == chosen || slices.Contains(s.Primary[chosen], name)) {
			return true
		}
	}
	return false
}

func (f *fieldSession) tradeXP(name string) int {
	if f.Studies == nil {
		return f.Trades[name]
	}
	return f.Studies[f.Lineup[f.Leader]].Practice[name]
}

func (f *fieldSession) gainTrade(name string, xp int) {
	// Keep legacy company totals and any earned quest instruction. A hero
	// can put those lessons to use only while that profession is selected.
	f.Trades[name] += xp
	if f.Studies != nil {
		id := f.Lineup[f.Leader]
		record := f.Studies[id]
		if record.Practice == nil {
			record.Practice = map[string]int{}
		}
		record.Practice[name] += xp
		f.Studies[id] = record
	}
}

func (f *fieldSession) enrollment(name string, combat, atRest bool) enrollment {
	supports, primary := f.school.Primary[name]
	card := enrollment{Primary: primary, Common: !primary, Learned: f.hasProfession(name), Supports: append([]string{}, supports...)}
	choices := f.Studies[f.Lineup[f.Leader]].Primaries
	switch {
	case !primary:
		card.Reason = "Common · Improve by doing. No primary slot needed."
	case combat:
		card.Reason = "Leave combat to change professions."
	case slices.Contains(choices, name):
		card.Editable = atRest
		if atRest {
			for _, skill := range append([]string{name}, supports...) {
				if f.school.grants(choices, skill, name) {
					card.Keeps = append(card.Keeps, skill)
				} else {
					card.Loses = append(card.Loses, skill)
				}
			}
		}
		card.Reason = "Release at a rest stop. Earned ranks are kept."
	case card.Learned && f.Studies != nil:
		for _, parent := range choices {
			if slices.Contains(f.school.Primary[parent], name) {
				card.Reason = "Included with " + parent + " · No extra slot."
				break
			}
		}
	case len(choices) >= f.school.Limit:
		card.Reason = "Both slots full. Release a primary at a rest stop."
	default:
		card.Editable = true
		card.Reason = "Learn as a primary."
		if len(supports) > 0 {
			card.Reason += " Includes " + strings.Join(supports, " and ") + "."
		}
	}
	return card
}

func (f *fieldSession) schoolAction(arg string) {
	op, name, found := strings.Cut(arg, ":")
	if op == "train" && found {
		f.trainSecondary(name)
		return
	}
	if op == "forget" {
		trade, hero, bound := strings.Cut(name, ":")
		if bound && hero != f.Lineup[f.Leader] {
			f.Progress.Message = "The party leader changed. Review the profession again."
			return
		}
		name = trade
	}
	if _, ok := f.school.Primary[name]; !ok || !found || (op != "learn" && op != "forget") {
		f.Progress.Message = "Choose a primary profession."
		return
	}
	id := f.Lineup[f.Leader]
	card := f.enrollment(name, false, f.restArea() != "")
	had := slices.Contains(f.Studies[id].Primaries, name)
	if !card.Editable || had != (op == "forget") {
		f.Progress.Message = card.Reason
		return
	}
	if f.Studies == nil {
		f.openSchool()
	}
	record := f.Studies[id]
	if had {
		i := slices.Index(record.Primaries, name)
		record.Primaries = slices.Delete(record.Primaries, i, i+1)
		f.Progress.Message = name + " released · Ranks saved."
	} else {
		record.Primaries = append(record.Primaries, name)
		f.Progress.Message = f.hero(id).Name + " learned " + name + "."
	}
	f.Studies[id] = record
	f.dirty = true
}

type secondaryCard struct {
	Skill  int    `json:"skill,omitempty"`
	Cap    int    `json:"cap,omitempty"`
	Rank   string `json:"rank,omitempty"`
	Lesson string `json:"lesson,omitempty"`
	Train  string `json:"train,omitempty"`
	Cost   int    `json:"cost,omitempty"`
}

func secondaryRequirement(level int) int { return max(1, (level-1)*25) }

func (f *fieldSession) training(name string) tradeTraining {
	record := f.Studies[f.Lineup[f.Leader]]
	if lesson, ok := record.Training[name]; ok {
		return lesson
	}
	xp := f.tradeXP(name)
	if xp == 0 && f.Studies != nil {
		return tradeTraining{}
	}
	skill := max(1, min(60, xp)*5)
	return tradeTraining{Skill: skill, Cap: ((skill + 74) / 75) * 75}
}
func (f *fieldSession) secondarySkill(name string) int { return f.training(name).Skill }

func (f *fieldSession) describeSecondary(p *profession, v *fieldFrame) {
	spec, ok := f.school.Secondary[p.Name]
	if !ok || f.Studies == nil {
		return
	}
	lesson := f.training(p.Name)
	p.Skill, p.Cap, p.Rank = lesson.Skill, lesson.Cap, "Untrained"
	p.Level = f.tradeLevel(p.Name)
	p.Reason = "Secondary skill · No primary slot needed."
	if p.Cap > 0 {
		p.Rank = f.school.Ranks[p.Cap/75-1].Name
	}
	for level := 12; level >= 1; level-- {
		p.Specialty = strings.ReplaceAll(p.Specialty, fmt.Sprintf("Lv %d ", level), fmt.Sprintf("Skill %d ", secondaryRequirement(level)))
	}
	if p.Cap == 300 {
		p.Lesson = "Artisan · Keep practicing to reach 300"
		if p.Skill == 300 {
			p.Lesson = "Artisan · Mastered"
		}
		return
	}
	next := f.school.Ranks[p.Cap/75]
	p.Cost = next.Cost
	text := next.Name
	ready := !v.Combat && (v.Vendor || v.Station == spec.Station || v.RestArea != "")
	if next.Cost > 0 {
		text += fmt.Sprintf(" · %dg", next.Cost)
		ready = ready && f.Gold >= next.Cost
	}
	if next.Books > 0 {
		if f.count(spec.Manual) < next.Books {
			text += " · Buy " + f.material(spec.Manual).Name + " at a merchant"
		} else {
			text += " · Use " + f.material(spec.Manual).Name
		}
		ready = ready && f.count(spec.Manual) >= next.Books
	}
	if next.Samples > 0 {
		text += fmt.Sprintf(" · %s · Hand in %d × %s (%d held)", spec.Task, next.Samples, f.material(spec.Exam).Name, f.count(spec.Exam))
		ready = ready && f.count(spec.Exam) >= next.Samples
	}
	if p.Skill < next.Skill {
		p.Lesson = fmt.Sprintf("At %d · %s", next.Skill, text)
		return
	}
	if v.Combat {
		text += " · Leave combat"
	} else if !v.Vendor && v.Station != spec.Station && v.RestArea == "" {
		text += " · Visit a merchant or inn"
	}
	p.Lesson = text
	if ready {
		p.Train = fmt.Sprintf("trade:train:%s:%d:%s", p.Name, next.Cap, f.Lineup[f.Leader])
	}
}

func (f *fieldSession) trainSecondary(arg string) {
	name, _, _ := strings.Cut(arg, ":")
	spec, ok := f.school.Secondary[name]
	if !ok || f.Studies == nil {
		return
	}
	station, vendor := f.facilities()
	card := profession{Name: name}
	f.describeSecondary(&card, &fieldFrame{Combat: f.inBattle(), RestArea: f.restArea(), marketView: marketView{Station: station.Kind, Vendor: vendor != ""}})
	if card.Train != "trade:train:"+arg {
		f.Progress.Message = card.Lesson
		return
	}
	next := f.school.Ranks[card.Cap/75]
	if next.Books > 0 && !f.take(spec.Manual, next.Books) {
		return
	}
	if next.Samples > 0 && !f.take(spec.Exam, next.Samples) {
		return
	}
	f.Gold -= next.Cost
	f.saveTraining(name, tradeTraining{Skill: max(1, card.Skill), Cap: next.Cap})
	f.Progress.Message = fmt.Sprintf("%s %s learned · Skill limit %d", next.Name, name, next.Cap)
}
func (f *fieldSession) saveTraining(name string, t tradeTraining) {
	id := f.Lineup[f.Leader]
	r := f.Studies[id]
	if r.Training == nil {
		r.Training = map[string]tradeTraining{}
	}
	r.Training[name] = t
	f.Studies[id] = r
	f.dirty = true
}

func (t tradeTraining) grade(level int) (string, int) {
	switch delta := t.Skill - secondaryRequirement(level); {
	case delta < 0:
		return "Locked", 0
	case delta < 25:
		return "Orange", 5
	case delta < 40:
		return "Yellow", 3
	case delta < 50:
		return "Green", 1
	default:
		return "Gray", 0
	}
}

func (f *fieldSession) describeDifficulty(r *fieldRecipe) {
	if _, ok := f.school.Secondary[r.Profession]; !ok || f.Studies == nil {
		return
	}
	t := f.training(r.Profession)
	r.SkillRequired = secondaryRequirement(r.Level)
	grade, gain := t.grade(r.Level)
	r.Difficulty = grade
	switch r.Difficulty {
	case "Locked":
		r.SkillHint = fmt.Sprintf("Requires %s %d", r.Profession, r.SkillRequired)
	case "Gray":
		r.SkillHint = "No skill gain"
	default:
		r.SkillHint = fmt.Sprintf("+%d skill", gain)
	}
	if t.Skill > 0 && t.Skill == t.Cap && r.Difficulty != "Locked" {
		r.SkillHint = "Train the next rank first"
		if t.Cap == 300 {
			r.SkillHint = "Skill mastered"
		}
	}
}

func (f *fieldSession) practiceSecondary(r fieldRecipe) {
	t := f.training(r.Profession)
	if _, ok := f.school.Secondary[r.Profession]; !ok || f.Studies == nil {
		return
	}
	_, gain := t.grade(r.Level)
	gain = min(gain, t.Cap-t.Skill)
	if gain <= 0 {
		return
	}
	before := t.Skill
	t.Skill += gain
	f.saveTraining(r.Profession, t)
	f.practice(r.Profession, max(1, (t.Skill/5)-(before/5)))
	if f.knowsLesson(r) {
		f.gainTrade(r.Profession, 1)
	}
	f.Progress.Message += fmt.Sprintf(" · %s %d/%d (+%d)", r.Profession, t.Skill, t.Cap, gain)
}
