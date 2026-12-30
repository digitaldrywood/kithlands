package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	surveyChain    = "toll_chart_chain"
	surveyLift     = "toll_chart_lift"
	surveyGuardian = "chart_keeper"
)

type surveyLiftDef struct {
	Rescue lineRescue
	Door   doorRescue
	Power  int
	Phases []fieldPhase
	Floors []struct {
		ID, Name, Kind string
		point
		W, D int
	}
	Jobs                                                                        []riverJob
	Hill, Quarry, Sluice                                                        point
	Chain, Ride, Return, Descend, Below, Approach, Enter, Exit, Danger, Salvage string
	Owner, Slot                                                                 string
}

func (f *fieldSession) surveyFloor(dir string, floor func(vaultRoom, point, int, int)) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(dir, "field_survey_lift.json"))
	if err != nil {
		return nil, err
	}
	d := &f.secondToll.survey
	if err = json.Unmarshal(b, d); err != nil {
		return nil, err
	}
	if len(d.Floors) != 2 || len(d.Jobs) != 3 || d.Chain == "" || d.Ride == "" || d.Return == "" || d.Descend == "" || d.Below == "" || d.Approach == "" || d.Enter == "" || d.Exit == "" || d.Danger == "" || d.Salvage == "" || d.Slot == "" {
		return nil, fmt.Errorf("incomplete survey lift")
	}
	if d.Power < 0 || len(d.Phases) != 2 || d.Phases[0].Threshold != 100 || d.Phases[1].Threshold <= 0 || d.Phases[1].Threshold >= 100 {
		return nil, fmt.Errorf("invalid survey keeper")
	}
	for _, phase := range d.Phases {
		if phase.Name == "" || phase.Windup <= 0 || phase.Interval <= 0 || phase.Frequency < 2 || phase.Radius <= 0 {
			return nil, fmt.Errorf("invalid keeper phase %q", phase.Name)
		}
	}
	for _, r := range d.Floors {
		if r.ID == "" || r.Name == "" || r.Kind == "" || r.W <= 0 || r.D <= 0 {
			return nil, fmt.Errorf("invalid survey room %q", r.ID)
		}
		floor(vaultRoom{ID: r.ID, Kind: r.Kind, Name: r.Name}, r.point, r.W, r.D)
	}
	prev := ""
	for i, id := range []string{"survey_channel", "survey_marker", "survey_tally"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Name == "" || q.Description == "" || q.Level != 7+i || q.XP < 1 || q.Gold < 1 || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" || len(j.Steps) != 2 {
			return nil, fmt.Errorf("incomplete survey %q", id)
		}
		if id == "survey_marker" && q.Finding == "" {
			return nil, fmt.Errorf("missing survey map")
		}
		q.NPC, q.Goal, q.Event, q.After = d.Owner, len(j.Steps), "soundings:"+id, prev
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return b, nil
}

func (f *fieldSession) checkSurveyLift() error {
	if err := f.checkDoorRescue(); err != nil {
		return err
	}
	if err := f.checkLineRescue(); err != nil {
		return err
	}
	d := &f.secondToll.survey
	e := f.surveyKeeper()
	if e == nil || e.Level != 9 || f.place(d.Owner).Kind != "npc" || !f.mesh.clear(f.place(surveyChain).point, d.Hill) || !f.mesh.clear(f.place(surveyLift).point, d.Quarry) || !f.mesh.clear(f.place("vault_exit").point, d.Sluice) || !f.mesh.clear(d.Sluice, d.Floors[1].point) {
		return fmt.Errorf("disconnected survey chamber")
	}
	for _, j := range d.Jobs {
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, "toll_chart_") || f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 1 && s.Retry == "" {
				return fmt.Errorf("invalid survey step %s", s.Site)
			}
		}
	}
	q := d.Jobs[2].Quest
	k := q.Keepsake
	if q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || k == nil || k.Name == "" || k.Icon == "" || len(k.Affixes) != 2 || k.Affixes[0] == k.Affixes[1] {
		return fmt.Errorf("invalid survey compass")
	}
	for _, a := range k.Affixes {
		found := false
		for _, affix := range f.economy.Affixes {
			if affix.Name == a {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unknown compass setting %q", a)
		}
	}
	if slot := f.economy.Drops.QuestSlots[q.ID]; slot != "" && slot != d.Slot {
		return fmt.Errorf("conflicting survey prize")
	}
	f.economy.Drops.QuestSlots[q.ID] = d.Slot
	return nil
}

func (f *fieldSession) inSurveyVault() bool {
	return f.beyondGateway(f.anchor()) && f.anchor().X < 285 && f.ExplicitOffers && f.Studies != nil && f.homelandID() == "" && f.Progress.Size > 0 && f.Initiate == ""
}

func (f *fieldSession) appendSurveyLift(book []questDef) []questDef {
	inside := f.inSurveyVault()
	if !inside && !f.tollAvailable() {
		return book
	}
	d := &f.secondToll.survey
	book = f.appendLineRescue(book, inside)
	book = f.appendDoorRescue(book)
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		n := f.progress(q)
		if n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if inside {
				q.To, q.Objective = "vault_exit", d.Exit
			}
		} else {
			q.To, q.Objective = j.Steps[n].Site, j.Steps[n].Task
			if q.ID != "survey_channel" {
				switch {
				case !inside:
					q.To, q.Objective = surveyChain, d.Approach
					if f.anchor().dist(d.Quarry) < f.anchor().dist(d.Hill) {
						q.To, q.Objective = surveyLift, d.Enter
					}
				case q.ID == "survey_marker" && n == 0:
					q.To, q.Objective = "vault_exit", d.Approach
				case q.ID == "survey_tally" && n == 1 && f.Marks["survey:keeper"] == 0:
					q.Objective = d.Danger
				}
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) surveyActivity(site string) (*riverJob, int) {
	for i := range f.secondToll.survey.Jobs {
		j := &f.secondToll.survey.Jobs[i]
		q := &j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(*q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n >= 0 && n < q.Goal && j.Steps[n].Site == site {
			return j, n
		}
		break
	}
	return nil, 0
}

func (f *fieldSession) surveyLiftCard(site fieldSite) *councilCard {
	if !f.tollAvailable() && !f.inSurveyVault() {
		return nil
	}
	d := &f.secondToll.survey
	c := &councilCard{Name: site.Name, HeroID: f.Lineup[f.Leader], Replies: []answer{}}
	add := func(id, label string) {
		c.Replies = append(c.Replies, answer{ID: "toll:" + site.ID + ":" + id, Label: label})
	}
	if f.valeDoorCard(site.ID, c, add) || f.valeLineCard(site.ID, c, add) {
		return c
	}
	if j, n := f.surveyActivity(site.ID); j != nil {
		s := j.Steps[n]
		c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
		if f.Marks["retry:"+site.ID] > 0 {
			c.Question = s.Retry
		}
		if j.Quest.ID == "survey_tally" && n == 1 && f.Marks["survey:keeper"] == 0 {
			c.Clue = d.Danger
			return c
		}
		for i, label := range s.Choices {
			add(fmt.Sprint(i), label)
		}
	}
	if f.done("survey_channel") {
		switch site.ID {
		case surveyChain:
			c.Clue = d.Chain
			add("ride", d.Ride)
		case surveyLift:
			if c.Clue == "" {
				c.Clue = d.Chain
				if f.Marks["accepted:survey_marker"] > 0 || f.done("survey_marker") {
					add("descend", d.Descend)
				}
			}
			add("return", d.Return)
		}
	}
	if len(c.Replies) == 0 {
		return nil
	}
	return c
}

func (f *fieldSession) surveyLiftReply(action string) {
	c := f.tollCard()
	if c == nil {
		return
	}
	idx := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if idx < 0 {
		return
	}
	d := &f.secondToll.survey
	site := f.detourHost
	verb := strings.TrimPrefix(c.Replies[idx].ID, "toll:"+site+":")
	f.detourHost = ""
	if f.valeDoorReply(verb) || f.valeLineReply(verb) {
		return
	}
	switch verb {
	case "ride":
		f.warpInFormation(d.Quarry)
		f.Progress.Message = d.Chain
		return
	case "return":
		f.warpInFormation(d.Hill)
		f.Progress.Message = d.Chain
		return
	case "descend":
		f.warpInFormation(d.Sluice)
		f.Progress.Message = d.Below
		return
	}
	j, n := f.surveyActivity(site)
	if j == nil {
		return
	}
	s, q := j.Steps[n], j.Quest
	if idx != s.Correct {
		f.detourHost = site
		if f.Marks["retry:"+site] == 0 {
			f.questItem("retry:"+site, 1)
		}
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(q.Event, 1)
	switch {
	case site == surveyLift:
		f.warpInFormation(d.Sluice)
		f.Progress.Message = d.Below
	case q.ID == "survey_tally" && n == 0:
		f.prepareSurveyKeeper()
		f.Progress.Message = d.Danger
	case n+1 < q.Goal:
		f.Progress.Message = j.Steps[n+1].Task
	case f.inSurveyVault():
		f.Progress.Message = d.Exit
	default:
		f.Progress.Message = q.ReturnNote
	}
}

func (f *fieldSession) surveyKeeperActive() bool {
	return f.Marks["accepted:survey_tally"] > 0 && f.Marks["soundings:survey_tally"] == 1 && f.Marks["survey:keeper"] == 0 && !f.done("survey_tally")
}

func (f *fieldSession) prepareSurveyKeeper() {
	e := f.surveyKeeper()
	if e == nil {
		return
	}
	if !f.surveyKeeperActive() {
		e.HP = 0
		e.Chasing = false
		return
	}
	if e.HP == 0 {
		e.disengage()
		e.Returning = false
		e.Status = ""
	}
}

func (f *fieldSession) surveyKeeper() *foeState {
	for i := range f.Foes {
		if f.Foes[i].ID == surveyGuardian {
			return &f.Foes[i]
		}
	}
	return nil
}
