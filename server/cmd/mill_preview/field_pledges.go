package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type vowStop struct {
	Site         int
	Action, Note string
}
type pledgeReturn struct {
	Counter, Ally, Aid string
	Amount             float64
	Task, Signal       string
	Phase, Site        int
	Seconds            float64
}

type vowRoute struct {
	Return             pledgeReturn
	Title, Trade, Gift string
	Stops              []vowStop
	Question           string
	Options, Setbacks  []string
	Correct            int
	Repair             vowStop
	Outcome            string
}

func attachVows(dir string, book map[string]chronicle) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_pledges.json"))
	if err != nil {
		return err
	}
	var choices map[string][]vowRoute
	if err = json.Unmarshal(data, &choices); err != nil {
		return err
	}
	if len(choices) != len(book) {
		return fmt.Errorf("pledge count differs from chronicles")
	}
	for id, c := range book {
		c.Vows = choices[id]
		if len(c.Vows) != 2 {
			return fmt.Errorf("missing pledge route for %s", id)
		}
		book[id] = c
	}
	return nil
}

func (f *fieldSession) checkVows(d storyDef) error {
	for _, v := range d.Chronicle.Vows {
		if len(v.Stops) == 0 || v.Title == "" || v.Question == "" || v.Outcome == "" || len(v.Options) != 3 || slices.Contains(v.Options, "") || v.Correct < 0 || v.Correct >= len(v.Options) || f.material(v.Gift).ID == "" || !slices.Contains(f.economy.Professions, v.Trade) {
			return fmt.Errorf("invalid pledge route for %s", d.ID)
		}
		if len(v.Setbacks) != len(v.Options) {
			return fmt.Errorf("missing pledge consequences for %s", d.ID)
		}
		for i, result := range v.Setbacks {
			if (strings.TrimSpace(result) == "") != (i == v.Correct) {
				return fmt.Errorf("invalid pledge consequence for %s option %d", d.ID, i)
			}
		}
		for _, s := range append(slices.Clone(v.Stops), v.Repair) {
			if !slices.Contains([]int{0, 2, 4, fieldwork}, s.Site) || s.Note == "" || s.Action == "" {
				return fmt.Errorf("invalid pledge landmark for %s", d.ID)
			}
		}
	}
	return nil
}

// A new promise creates an independent checkpoint within the existing repair
// chapter. Legacy promises, unpledged runs and contract site IDs stay intact.
func (f *fieldQuests) vow(d storyDef) *vowRoute {
	n := f.Marks["vow:"+d.ID]
	if n < 1 || n > len(d.Chronicle.Vows) {
		return nil
	}
	return &d.Chronicle.Vows[n-1]
}
func (f *fieldSession) vowTarget(d storyDef) (vowStop, bool) {
	if f.Chapters[d.ID] != restoration || f.Marks["kept:"+d.ID] > 0 {
		return vowStop{}, false
	}
	v := f.vow(d)
	if v == nil {
		return vowStop{}, false
	}
	if n := f.Marks["evidence:"+d.ID]; n < len(v.Stops) && n >= 0 {
		return v.Stops[n], true
	}
	if f.Marks["repair:"+d.ID] > 0 {
		return v.Repair, true
	}
	return vowStop{Site: councilVisit, Action: "Report to " + d.Chronicle.Speaker}, true
}

const firstRepairChoice = 2

func (v *vowRoute) setback(mark int) storyNote {
	i := mark - firstRepairChoice
	if i < 0 || i >= len(v.Setbacks) || i == v.Correct {
		return storyNote{"Second chance", "The first attempt went wrong."}
	}
	return storyNote{v.Options[i], v.Setbacks[i]}
}

func (f *fieldSession) vowPractice(trade string, xp int) string {
	return f.practiceStatus(trade, fmt.Sprintf("%s practice +%d", trade, xp))
}

func (f *fieldSession) practiceStatus(trade, text string) string {
	if !f.hasProfession(trade) {
		text += " (saved until learned)"
	}
	return text
}

func (f *fieldSession) vowProgress(d storyDef) string {
	if f.Marks["repair:"+d.ID] > 0 {
		return "Second chance"
	}
	return fmt.Sprintf("Evidence %d / %d", f.Marks["evidence:"+d.ID], len(f.vow(d).Stops))
}

func (f *fieldSession) vowBrief(d storyDef, context string) string {
	v := f.vow(d)
	if mark := f.Marks["repair:"+d.ID]; mark > 0 {
		return v.setback(mark).Text
	}
	if n := f.Marks["evidence:"+d.ID]; n > 0 && n <= len(v.Stops) {
		context = v.Stops[n-1].Note
	}
	return context + "\n" + v.Question
}

func (f *fieldSession) vowStory(d storyDef, c *storyCard) {
	v := f.vow(d)
	if v == nil {
		if _, speaker, kind := f.openDecision(d); kind == "pledge" {
			c.Description += "\nOptional pledge · Return to " + speaker + " before finishing this task."
			if skipped := f.bondPreview(d.ID, -1); skipped != "" {
				c.Description += "\n" + skipped
			}
		}
		return
	}
	if f.Chapters[d.ID] >= fieldwork {
		c.PracticeTrade = v.Trade
	}
	if f.Marks["kept:"+d.ID] > 0 {
		if f.Chapters[d.ID] >= restoration {
			c.Description = v.Outcome + " " + c.Description
		}
		return
	}
	if f.Chapters[d.ID] < fieldwork || f.Chapters[d.ID] > restoration {
		return
	}
	c.Promise = v.Title
	gift := f.material(v.Gift).Name
	c.PathReward = fmt.Sprintf("Up to %s ×2  ·  %s", gift, f.vowPractice(v.Trade, f.practiceXP(v.Trade, 4)))
	target, ok := f.vowTarget(d)
	if !ok {
		return
	}
	c.Name = v.Title
	c.Action = "use:" + d.stepID(target.Site)
	c.Objective = target.Action
	c.Progress = f.vowProgress(d)
	c.Description = f.vowBrief(d, c.Description)
	if f.Marks["repair:"+d.ID] > 0 {
		c.PathReward = fmt.Sprintf("%s ×1  ·  %s", gift, f.vowPractice(v.Trade, f.practiceXP(v.Trade, 2)))
	}
}

func (f *fieldSession) vowVisit(d storyDef, id string) bool {
	target, ok := f.vowTarget(d)
	if !ok {
		return false
	}
	if id != d.stepID(target.Site) {
		f.Progress.Message = target.Action
		return true
	}
	if target.Site == councilVisit {
		f.openStoryChoice(id)
		f.Progress.Message = d.Chronicle.Speaker
	} else {
		f.events = append(f.events, fieldEvent{Kind: "gather", Actor: "0", Target: id})
		if f.Marks["repair:"+d.ID] > 0 {
			f.keepVow(d, 1)
			f.Progress.Message = target.Note + " • " + f.Progress.Message
		} else {
			f.questItem("evidence:"+d.ID, 1)
			f.Progress.Message = target.Note
		}
	}
	return true
}
func (f *fieldSession) vowCard(d storyDef) *councilCard {
	if f.Chapters[d.ID] != restoration {
		return nil
	}
	v := f.vow(d)
	if v == nil || f.Marks["evidence:"+d.ID] != len(v.Stops) || !f.near(f.place(d.stepID(councilVisit))) {
		return nil
	}
	c := &councilCard{HeroID: d.ID, Name: d.Chronicle.Speaker, Question: v.Question, Replies: []answer{}, Reward: f.material(v.Gift).Name + " ×2 · " + f.vowPractice(v.Trade, f.practiceXP(v.Trade, 4))}
	for _, s := range v.Stops {
		c.Clue += s.Note + " "
	}
	switch {
	case f.Marks["kept:"+d.ID] > 0:
		c.Solved = true
		c.Response = v.Outcome
		c.Reward = fmt.Sprintf("%s ×%d", f.material(v.Gift).Name, f.Marks["kept:"+d.ID])
		for _, paid := range f.Recent {
			if paid.Student == d.ID && paid.PracticeTrade == v.Trade && paid.Name == v.Title {
				c.Reward = f.practiceStatus(v.Trade, paid.Loot)
				break
			}
		}
	case f.Marks["repair:"+d.ID] > 0:
		c.Solved = true
		c.Reward = ""
		c.Response = fmt.Sprintf("%s %s.\nAfter repair   %s ×1 · %s", v.setback(f.Marks["repair:"+d.ID]).Text, v.Repair.Action, f.material(v.Gift).Name, f.vowPractice(v.Trade, f.practiceXP(v.Trade, 2)))
	default:
		for i, label := range v.Options {
			c.Replies = append(c.Replies, answer{ID: "vow:" + d.ID + ":" + strconv.Itoa(i), Label: label})
		}
	}
	return c
}

func (f *fieldSession) vowReply(c *councilCard, action string) {
	d := f.story(c.HeroID)
	v := f.vow(d)
	if v == nil || f.Marks["kept:"+d.ID] > 0 || f.Marks["repair:"+d.ID] > 0 {
		return
	}
	for i, a := range c.Replies {
		if action != "reply:"+a.ID || !strings.HasPrefix(a.ID, "vow:") {
			continue
		}
		if i == v.Correct {
			f.keepVow(d, 2)
		} else {
			f.questItem("repair:"+d.ID, firstRepairChoice+i)
			f.Progress.Message = v.Repair.Action
		}
		return
	}
}
func (f *fieldSession) keepVow(d storyDef, n int) {
	v := f.vow(d)
	f.questItem("kept:"+d.ID, n)
	f.give(v.Gift, n)
	xp := f.practice(v.Trade, 2*n)
	loot := fmt.Sprintf("%s ×%d • %s practice +%d", f.material(v.Gift).Name, n, v.Trade, xp)
	f.Progress.Message = f.practiceStatus(v.Trade, loot)
	paid := f.receipt(v.Title, 0, 0, loot, "")
	paid.PracticeTrade = v.Trade
	paid.Student = d.ID
}
