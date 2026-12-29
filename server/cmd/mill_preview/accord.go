package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A guardian may be fought as before or approached with a local trade.
// Planning happens at the fieldwork station. The contract only changes
// once the company has actually resolved the meeting.
type accordPlan struct {
	Voice, Clue, Choice, Offer, Result, Ally, Watch, Aid string
	Room                                                 int
	Trial                                                trialDef
}

const (
	offerAid   = 1
	standWatch = 2
)

func loadAccords(dir string, book map[string]chronicle) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_accords.json"))
	if err != nil {
		return err
	}
	var plans map[string]*accordPlan
	if err = json.Unmarshal(data, &plans); err != nil {
		return err
	}
	if len(plans) != len(book) {
		return fmt.Errorf("guardian decisions do not match chronicles")
	}
	for id, c := range book {
		a := plans[id]
		if a == nil || a.Voice == "" || a.Choice == "" || a.Clue == "" || a.Offer == "" || a.Result == "" ||
			a.Ally == "" || a.Watch == "" || a.Aid == "" || a.Room < councilVisit || a.Room > homecoming {
			return fmt.Errorf("incomplete guardian decision for %s", id)
		}
		if !a.Trial.valid() || len(a.Trial.solution(a.Trial.Start)) < 3 {
			return fmt.Errorf("invalid guardian trial for %s", id)
		}
		c.Accord = a
		book[id] = c
	}
	return nil
}

func (s *expedition) guardianPlan(id string) int {
	if plan := s.Marks["approach:"+id]; plan != 0 {
		return plan
	}
	return s.Marks["settled:"+id]
}

func (d storyDef) preparing(s *expedition) bool {
	return s.Chapters[d.ID] == sentinel && s.guardianPlan(d.ID) == offerAid
}

func (f *fieldSession) openDecision(d storyDef) (site, name, kind string) {
	switch f.Chapters[d.ID] {
	case fieldwork:
		if f.pendingPledge(d) {
			return d.stepID(councilVisit), d.Chronicle.Speaker, "pledge"
		}
	case sentinel:
		if f.Marks["approach:"+d.ID] == 0 {
			return d.stepID(fieldwork), d.Chronicle.Accord.Voice, "approach"
		}
	}
	return "", "", ""
}

func (f *fieldSession) guardianBonus(d storyDef, decision int) string {
	switch decision {
	case offerAid:
		return "One fewer wave in local contracts"
	case standWatch:
		return f.material(d.Chronicle.Resource).Name + " ×1 per local contract"
	}
	return ""
}

func (f *fieldSession) approachRewards(d storyDef) string {
	trial := fmt.Sprintf("Trial   %d XP", f.rescueXP(d))
	if bonus := f.trialMastery(d, d.stepID(sentinel), d.Chronicle.Accord.Trial); bonus > 0 {
		trial += fmt.Sprintf(" • +%d mastery unaided", bonus)
	}
	base := f.rules.Foes[d.Chronicle.Foe].XP
	level := storyPatrolLevel(sentinel)
	xp := killXP(f.activeLevel(), level, base)
	personal, rest, _ := f.killTraining(d.ID, f.heroLevel(d.ID), level, base, xp)
	combat := fmt.Sprintf("Combat   %d XP", personal)
	if rest > 0 {
		combat += fmt.Sprintf(" + %d rested", rest)
	}
	return trial + "\n" + fmt.Sprintf("%s • %d gold", combat, f.rules.Foes[d.Chronicle.Foe].Gold)
}

func (f *fieldSession) guardianTactic(d storyDef) string {
	if s := d.Openers[sentinel]; s != nil {
		return s.Name + "  ·  " + s.Warning
	}
	cast, warning := f.rules.Foes[d.Chronicle.Foe].Cast, f.rules.Origin.Warning
	if n := f.natives[d.stepID(sentinel)]; n != nil {
		cast, warning = n.Cast, n.habitat.Warning
	}
	return cast + "  ·  " + warning
}

func (f *fieldSession) guardianPreparation() string {
	i := f.Leader
	if hp := f.Progress.HP[i]; hp <= 0 || hp*5 >= f.member(f.Progress, i).MaxHP*3 || f.supply.Cast != "" || f.inBattle() {
		return "Close to decide later."
	}
	item := ""
	for j := range f.economy.Materials {
		m := &f.economy.Materials[j]
		if (m.Use != "Eat" && m.Use != "Bandage") || f.count(m.ID) < 1 || f.rules.Supplies[m.ID].Seconds <= 0 {
			continue
		}
		if m.Use == "Eat" {
			item = m.Name
			break
		}
		if item == "" && f.bandageRequirement(m.ID) > 0 && f.bandageHint(m.ID) == "" {
			item = m.Name
		}
	}
	if item != "" {
		return "Before combat, close and use " + item + " in Bags (B)."
	}
	return "Close and rest before combat."
}

func (f *fieldSession) approachCard(d storyDef) *councilCard {
	if d.ID == "" || f.Chapters[d.ID] != sentinel || !f.near(f.place(d.stepID(fieldwork))) {
		return nil
	}
	a := d.Chronicle.Accord
	trialBonus := f.guardianBonus(d, offerAid)
	combatBonus := f.guardianBonus(d, standWatch)
	rewards := f.approachRewards(d)
	trialPay, combatPay, _ := strings.Cut(rewards, "\n")
	c := &councilCard{Approach: true, HeroID: d.ID, Place: d.Chronicle.Title, Name: a.Voice, Clue: a.Clue,
		Response: rewards,
		Replies: []answer{
			{ID: "approach:" + d.ID + ":aid", Label: a.Offer + "  ·  Trial", Preview: trialBonus, Task: a.Trial.Task, Payout: trialPay},
			{ID: "approach:" + d.ID + ":watch", Label: d.Steps[sentinel][1] + "  ·  Combat", Preview: combatBonus, Task: f.guardianTactic(d), Payout: combatPay},
		}}
	switch f.Marks["settled:"+d.ID] {
	case offerAid:
		c.Question = "Confirm to lock your choice for this run. Close to keep the trial. A combat victory replaces your contract bonus."
	case standWatch:
		c.Question = "Confirm to lock your choice for this run. Close to keep combat. Completing the trial replaces your contract bonus."
	default:
		c.Question = "Confirm to lock your choice for this run. " + f.guardianPreparation() + " Winning the fight rules out the trial."
	}
	if f.Marks["approach:"+d.ID] != 0 {
		c.Solved = true
		c.Replies = []answer{}
		c.Response = a.Watch
		c.Question = d.Steps[sentinel][1]
		c.Reward = combatBonus
		if d.preparing(&f.expedition) {
			c.Question = a.Offer
			c.Response = a.Trial.Task
			c.Reward = trialBonus
		}
	}
	return c
}

func (f *fieldSession) approachReply(c *councilCard, action string) {
	d := f.story(f.soloID())
	if !c.Approach || c.HeroID != d.ID {
		return
	}
	for i, r := range c.Replies {
		if !strings.HasPrefix(r.ID, "approach:") || "reply:"+r.ID != action {
			continue
		}
		f.questItem("approach:"+d.ID, i+1)
		f.Progress.Message = d.Steps[sentinel][1]
		if i == 0 {
			f.Progress.Message = d.Chronicle.Accord.Offer
			if e := f.foe(d.stepID(sentinel)); e != nil {
				e.HP = 0
				e.endWindup()
				if f.Target == e.ID {
					f.Target = ""
				}
			}
		}
		return
	}
}

func (f *fieldSession) resolveAccord(d storyDef) {
	key := "settled:" + d.ID
	if f.guardianPlan(d.ID) == offerAid {
		// No fabricated kill, loot roll or kill-quest credit. The first rescue
		// teaches as much as the corresponding encounter, including guided play.
		f.Progress.Message = d.Chronicle.Accord.Result
		if f.Marks["rescueXP:"+d.ID] == 0 {
			before := f.Masteries[d.ID].Training
			training := f.rescueXP(d)
			f.questItem("rescueXP:"+d.ID, 1)
			base := f.rescueBaseXP(d)
			level := storyPatrolLevel(sentinel)
			company := f.questXP(level, base)
			if f.Initiate == d.ID {
				company = max(0, before+training-f.Progress.XP)
			}
			f.distributeXP(company, base, level, false)
			earned := f.Masteries[d.ID].Training - before
			reward := fmt.Sprintf("+%d XP", earned)
			if company > 0 && earned != company {
				reward += fmt.Sprintf(" • Company +%d XP", company)
			}
			f.Progress.Message = reward + " • " + f.Progress.Message
		}
		f.Marks[key] = offerAid
		f.tradeEvent("chime")
	} else {
		if f.Marks == nil {
			f.Marks = map[string]int{}
		}
		f.Marks[key] = standWatch
	}
	delete(f.Marks, "approach:"+d.ID)
}

func (a *accordPlan) trialDirection() string {
	return "For the trial, return to " + a.Voice + " before the fight."
}

func (a *accordPlan) rescueBrief() string {
	return a.Clue + " " + a.Trial.Task
}

func (f *fieldSession) accordStory(d storyDef, v *fieldFrame) {
	a := d.Chronicle.Accord
	switch f.Chapters[d.ID] {
	case sentinel:
		v.Story.ContractBonus = f.guardianBonus(d, f.guardianPlan(d.ID))
		if d.preparing(&f.expedition) {
			v.Story.Objective = a.Offer
			v.Story.Description = a.rescueBrief()
			if f.Marks["approach:"+d.ID] == 0 {
				v.Story.Description += " To switch to combat, return to " + a.Voice + " before starting the trial."
			}
			f.envoy(d, v, f.place(d.stepID(sentinel)))
		} else if f.Marks["approach:"+d.ID] == 0 {
			if f.guardianPlan(d.ID) == 0 {
				v.Story.Objective = a.Choice
			}
			v.Story.Description += " " + a.trialDirection()
		}
	case restoration, homecoming:
		v.Story.ContractBonus = f.guardianBonus(d, f.Marks["settled:"+d.ID])
		switch f.Marks["settled:"+d.ID] {
		case offerAid:
			if f.Chapters[d.ID] == restoration {
				v.Story.Description = a.Result
			}
			v.Story.Description += " Contract aid · " + a.Ally
		case standWatch:
			v.Story.Description += " " + a.Watch
		}
	}
}

func (f *fieldSession) envoy(d storyDef, v *fieldFrame, s fieldSite) {
	p := s.add(point{.8, -1.35})
	if !f.mesh.clear(s.point, p) {
		p = s.point
	}
	c := d.Chronicle
	v.Envoy = &fieldEnemy{point: p, ID: d.stepID(sentinel), Name: c.Guard, Kind: c.Foe, Livery: c.Livery, HP: 1, MaxHP: 1, Phase: 1}
	f.nativeAppearance(v.Envoy)
}

func (f *fieldSession) helpedStage(id string, stage contractStage) bool {
	return stage.Waves > 1 && stage.Elite == "" && f.Marks["settled:"+id] == offerAid
}

func (f *fieldSession) accordStage(id string, stage contractStage) contractStage {
	if f.helpedStage(id, stage) {
		a := f.story(id).Chronicle.Accord
		stage.Room = a.Room
		stage.Objective = a.Aid
		stage.Waves--
	}
	return stage
}

func (f *fieldSession) accordRecall(id string) string {
	switch f.Marks["settled:"+id] {
	case offerAid:
		return " " + f.story(id).Chronicle.Accord.Ally + " One fewer wave."
	case standWatch:
		return " " + f.story(id).Chronicle.Accord.Watch
	}
	return ""
}

func (f *fieldSession) watchSupplies(id string) string {
	if f.Marks["settled:"+id] == standWatch {
		return f.story(id).Chronicle.Resource
	}
	return ""
}
