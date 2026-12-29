package main

import (
	"fmt"
	"strings"
)

const (
	basinRounds  = 11
	roundsQuest  = "basin_rounds"
	roundsLesson = "basin:linen:"
	roundsSeen   = "basin:cuff"
)

type basinRoundsRule struct {
	Recipe, New, Advice, Remind string
	Results                     []string
}

func (f *fieldSession) roundsRecipe() fieldRecipe {
	r, _ := f.questRecipe(questDef{Event: "craft:" + f.secondToll.basin.Rounds.Recipe})
	return r
}

func (f *fieldSession) checkBasinRounds() error {
	d := &f.secondToll.basin
	a := d.Rounds
	j := d.Jobs[basinRounds]
	r := f.roundsRecipe()
	if r.Level != 1 || r.Profession != "First Aid" || len(a.Results) != 2 || a.Results[0] == "" || a.Results[1] == "" || a.Advice == "" || !strings.Contains(a.New, "%s") || !strings.Contains(a.Remind, "%s") || len(j.Steps[0].Choices) != 2 || !strings.Contains(j.Steps[0].Choices[0], "%s") {
		return fmt.Errorf("missing Basin apprenticeship")
	}
	for i, route := range [][]riverStep{j.Steps[1:], j.Reverse} {
		if route[0].Site == route[1].Site || route[2].Correct != i || route[3].Site != route[i].Site || route[4].Site != route[1-i].Site {
			return fmt.Errorf("invalid Basin rounds route %d", i)
		}
		for _, s := range route[2:] {
			if s.Retry == "" || len(s.Choices) != 2 {
				return fmt.Errorf("missing diagnosis at %s", s.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) roundsRoute() []riverStep {
	j := f.secondToll.basin.Jobs[basinRounds]
	if f.Marks[combCut] == 2 {
		return j.Reverse
	}
	return j.Steps[1:]
}

func (f *fieldSession) roundsWorker(site string, n int) (riverStep, bool) {
	for i, s := range f.roundsRoute()[:2] {
		if s.Site == site && (n == 1 || f.Marks[roundsSeen] != i+1) {
			return s, true
		}
	}
	return riverStep{}, false
}

func (f *fieldSession) roundsChoice(c *councilCard, s riverStep, n int, add func(string, string)) bool {
	id := f.Lineup[f.Leader]
	a := &f.secondToll.basin.Rounds
	switch n {
	case 0:
		if f.Studies != nil {
			label := s.Choices[0]
			if f.secondarySkill("First Aid") == 0 {
				label = a.New
			}
			add("learn:"+id, fmt.Sprintf(label, f.hero(id).Name))
		}
		add("advise", s.Choices[1])
		return true
	case 4, 5:
		if f.Marks[roundsLesson+id] > 0 {
			r := f.roundsRecipe()
			f.describeDifficulty(&r)
			c.Clue += " " + r.Profession + " · " + r.SkillHint
			return false
		}
		for _, hero := range f.heroes {
			if f.Marks[roundsLesson+hero.ID] > 0 {
				c.Clue += " " + fmt.Sprintf(a.Remind, hero.Name)
				return false
			}
		}
		c.Clue += " " + a.Advice
	}
	return false
}

func (f *fieldSession) roundsBegin(verb string) {
	id := f.Lineup[f.Leader]
	if f.Studies != nil && verb == "learn:"+id {
		f.Marks[roundsLesson+id] = 1
		if f.secondarySkill("First Aid") == 0 {
			f.saveTraining("First Aid", tradeTraining{Skill: 1, Cap: f.school.Ranks[0].Cap})
		}
	} else if verb != "advise" {
		return
	}
	f.questItem(f.secondToll.basin.Jobs[basinRounds].Quest.Event, 1)
	f.Progress.Message = f.basinStep(basinRounds, 1).Task
}
