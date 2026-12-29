package main

import (
	"fmt"
	"strings"
)

const trialLimit = 64
const trialDeadEnd = "No route from here. Undo a move or reset."

type trialRun struct {
	Trace  string `json:"trace"`
	Guide  bool   `json:"guide,omitempty"`
	Open   bool   `json:"open,omitempty"`
	Hand   int    `json:"hand,omitempty"`
	Serial uint32 `json:"serial"`
	Note   string `json:"-"`
}
type trialView struct {
	trialDef
	Status  string `json:"status"`
	Blocked int    `json:"blocked,omitempty"`
	Board   string `json:"board"`
	Serial  string `json:"serial"`
	Count   int    `json:"count"`
	Guided  bool   `json:"guided"`
	Manual  bool   `json:"manual"`
	Needle  int    `json:"needle"`
	Note    string `json:"note"`
	Award   int    `json:"award"`
	XP      int    `json:"xp,omitempty"`
}

func (d storyDef) trial(i int) (trialDef, bool) {
	if (i == 2 || i == 4) && len(d.Trials) == 2 {
		return d.Trials[i/2-1], true
	}
	return trialDef{}, false
}

func (f *fieldSession) gearBoard(land storyDef, chapter int) string {
	for _, step := range []int{2, 4} {
		q, ok := land.trial(step)
		if !ok || q.Kind != "gears" {
			continue
		}
		if chapter > step {
			return q.Goal
		}
		if run := f.Practice[land.ID]; chapter == step && run != nil {
			if board, legal := q.replay(run.Trace); legal {
				return board
			}
		}
		return q.Start
	}
	return ""
}

func (d storyDef) currentTrial(s *expedition) (trialDef, bool) {
	if d.ID != "" && d.preparing(s) {
		return d.Chronicle.Accord.Trial, true
	}
	return d.trial(s.Chapters[d.ID])
}
func (q trialDef) replay(trace string) (string, bool) {
	state := q.Start
	for i := 0; i < len(trace); i++ {
		next := q.move(state, int(trace[i])-int('1'))
		if next == state || q.complete(next) {
			return "", false
		}
		state = next
	}
	return state, true
}

func (t *trialRun) checkRoute(q trialDef, board string) {
	if q.Kind != "trail" && q.Kind != "push" && q.Kind != "pour" {
		return
	}
	route := q.solution(board)
	if route == "" || len(t.Trace)+len(route) > trialLimit {
		t.Note = trialDeadEnd
	}
}

func (f *fieldSession) trialReminder(d storyDef) string {
	run := f.Practice[d.ID]
	if run == nil {
		return ""
	}
	q, ok := d.currentTrial(&f.expedition)
	if !ok {
		return ""
	}
	text := fmt.Sprintf("%s · Resume at move %d", q.Title, len(run.Trace)+1)
	if run.Guide {
		text += " · Guided · No mastery"
	}
	if run.Note == trialDeadEnd {
		text += "\n" + trialDeadEnd
	}
	return text
}

func (f *fieldSession) checkTrials(s *expedition) error {
	for id, t := range s.Practice {
		d := f.story(id)
		q, ok := d.currentTrial(s)
		if !ok || t == nil || len(t.Trace) > trialLimit || t.Hand < 0 || t.Hand > 7 || t.Hand != 0 && q.Kind != "signal" {
			return fmt.Errorf("invalid trial for %s", id)
		}
		board, legal := q.replay(t.Trace)
		if !legal {
			return fmt.Errorf("invalid trial history for %s", id)
		}
		t.checkRoute(q, board)
	}
	return nil
}

func (f *fieldSession) storyPrompt(prompt *fieldOption) {
	d := f.story(f.soloID())
	if d.ID == "" || prompt.ID != d.stepID(f.Chapters[d.ID]) {
		return
	}
	if f.Chapters[d.ID] == homecoming && d.Chronicle.Nine != nil {
		if v := f.nineRun(d); v != nil {
			prompt.Label = d.Chronicle.Nine.Review
			if v.Rescued == 9 {
				prompt.Label = d.Chronicle.Nine.Report
			}
			if v.Rescued < 9 {
				return
			}
		}
	}
	if _, _, kind := f.openDecision(d); kind == "pledge" {
		prompt.Preview = "Finishing skips the pledge"
		return
	}
	q, ok := d.currentTrial(&f.expedition)
	if !ok {
		return
	}
	prompt.Trial = true
	prompt.Label = "Start trial"
	prompt.Preview = q.Title
	if t := f.Practice[d.ID]; t != nil {
		prompt.Label = fmt.Sprintf("Resume trial · Move %d", len(t.Trace)+1)
		if t.Guide {
			prompt.Preview = "Guided · No mastery"
		}
	}
}

func (f *fieldSession) beginTrial(d storyDef, q trialDef) {
	if f.Practice == nil {
		f.Practice = map[string]*trialRun{}
	}
	if f.Practice[d.ID] == nil {
		f.Practice[d.ID] = &trialRun{}
	}
	run := f.Practice[d.ID]
	run.Open = true
	run.Serial++
	f.Progress.Message = q.Title
	f.dirty = true
}

func (f *fieldSession) trialMastery(d storyDef, site string, q trialDef) int {
	if f.Marks["trial:"+site] != 0 {
		return 0
	}
	caps := f.rules.Mastery.Thresholds
	track := f.Masteries[d.ID]
	room := caps[len(caps)-1] - track.XP
	if site == d.stepID(sentinel) {
		room -= f.rescueXP(d)
	}
	return max(0, min(q.Mastery, room))
}

func (f *fieldSession) rescueBaseXP(d storyDef) int {
	level := storyPatrolLevel(sentinel)
	return killXP(min(f.activeLevel(), level), level, f.rules.Foes[d.Chronicle.Foe].XP)
}

func (f *fieldSession) rescueXP(d storyDef) int {
	if f.Marks["rescueXP:"+d.ID] != 0 {
		return 0
	}
	base := f.rescueBaseXP(d)
	level := storyPatrolLevel(sentinel)
	gap := max(0, f.Progress.XP-f.Masteries[d.ID].Training)
	return personalQuestXP(f.questXP(level, base), gap, f.heroLevel(d.ID), level, base)
}

func (f *fieldSession) trialView(d storyDef) *trialView {
	t := f.Practice[d.ID]
	if t == nil || !t.Open {
		return nil
	}
	i := f.Chapters[d.ID]
	q, ok := d.currentTrial(&f.expedition)
	site := d.stepID(i)
	if !ok || d.ID != f.soloID() || !f.near(f.place(site)) || f.Progress.HP[f.Leader] <= 0 || f.pending != "" || len(f.path) > 0 {
		return nil
	}
	for _, e := range f.Foes {
		if e.Chasing {
			return nil
		}
	}
	board, _ := q.replay(t.Trace)
	needle := 0
	if q.Kind == "signal" {
		needle = int(f.Elapsed*1.9) % 7
		if t.Hand > 0 {
			needle = t.Hand - 1
		}
	}
	award := 0
	if !t.Guide {
		award = f.trialMastery(d, site, q)
	}
	xp := 0
	if d.preparing(&f.expedition) {
		xp = f.rescueXP(d)
	}
	blocked := 0
	if q.Kind == "pour" || q.Kind == "push" || q.Kind == "trail" {
		for k := range q.controls() {
			if q.move(board, k) == board {
				blocked |= 1 << k
			}
		}
	}
	return &trialView{trialDef: q, Status: q.status(board), Blocked: blocked, XP: xp, Board: board, Serial: fmt.Sprintf("trial:%s:%d:", site, t.Serial), Count: len(t.Trace), Guided: t.Guide, Manual: t.Hand > 0, Needle: needle, Note: t.Note, Award: award}
}

func (f *fieldSession) trialAction(action string) {
	d := f.story(f.soloID())
	v := f.trialView(d)
	if v == nil {
		return
	}
	cmd, ok := strings.CutPrefix(action, v.Serial)
	if !ok {
		return
	}
	t := f.Practice[d.ID]
	q := v.trialDef
	t.Note = ""
	defer func() {
		if t.Note == "" && f.Practice[d.ID] == t {
			board, _ := q.replay(t.Trace)
			t.checkRoute(q, board)
		}
	}()
	t.Serial++
	f.dirty = true
	switch cmd {
	case "close":
		t.Open = false
		f.Progress.Message = fmt.Sprintf("%s • Paused at move %d", q.Title, v.Count+1)
		return
	case "undo":
		if len(t.Trace) > 0 {
			t.Trace = t.Trace[:len(t.Trace)-1]
		}
		return
	case "reset":
		t.Trace = ""
		return
	case "guide":
		route := q.solution(v.Board)
		if len(route) == 0 || len(t.Trace)+len(route) > trialLimit {
			t.Note = trialDeadEnd
			return
		}
		t.Guide = true
		cmd = route[:1]
		t.Note = "Your guide used control " + cmd + "."
	default:
		if q.Kind == "signal" {
			switch cmd {
			case "2":
				if t.Hand == 0 {
					t.Hand = v.Needle + 1
				} else {
					t.Hand = 0
				}
				return
			case "3":
				t.Hand = (v.Needle+1)%7 + 1
				return
			case "1":
				if v.Needle != int(q.Goal[len(t.Trace)]-'0') {
					t.Note = "Try the gold notch. You can stop the wheel with 2."
					return
				}
			}
		}
	}
	if len(t.Trace) >= trialLimit {
		t.Note = "Board full. Reset or undo a move."
		return
	}
	if len(cmd) != 1 || cmd[0] < '1' || cmd[0] > '9' {
		return
	}
	next := q.move(v.Board, int(cmd[0]-'1'))
	if next == v.Board {
		t.Note = "That move is blocked. Try another."
		return
	}
	if !q.complete(next) {
		t.Trace += cmd
		if q.Kind == "signal" && t.Hand > 0 {
			t.Hand = t.Hand%7 + 1
		}
		return
	}
	i := f.Chapters[d.ID]
	delete(f.Practice, d.ID)
	f.finishChapter(d, i, false)
	if !t.Guide && v.Award > 0 {
		f.gainMastery(d.ID, v.Award)
		f.questItem("trial:"+d.stepID(i), 1)
		f.Progress.Message = fmt.Sprintf("%s • +%d mastery • %s", q.Title, v.Award, f.Progress.Message)
	}
	if !f.HideObjective && (i == sentinel || f.earlyStoryPatrol(d, i+1)) {
		f.Progress.Message += "  •  " + f.currentStoryCard().Objective
	}
}
