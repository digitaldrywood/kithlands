package main

import (
	"fmt"
	"strconv"
)

const (
	keeperVoice = "keeper:voice"
	keeperCut   = "keeper:cut"
	keeperRetry = "keeper:retry"
)

type keeperRing struct {
	Intro, Guide, Finish string
	Cuts                 []keeperLine
	Proofs               []keeperProof
}

type keeperLine struct {
	Label, Site, Voice string
	Benefit            treatment
}

type keeperProof struct {
	Clue, Question, Retry string
	Choices               []string
	Correct               int
}

func (r keeperRing) valid(court amberPlan) bool {
	if r.Intro == "" || r.Guide == "" || r.Finish == "" || len(r.Cuts) != 2 || len(r.Proofs) != 2 || r.Cuts[0].Site == r.Cuts[1].Site {
		return false
	}
	for _, c := range r.Cuts {
		if c.Label == "" || court.Carvings[c.Site].Cast == "" || c.Voice == "" || c.Benefit.Name == "" || (c.Benefit.Mend > 0) == (c.Benefit.Recharge > 0) {
			return false
		}
	}
	for _, p := range r.Proofs {
		if p.Clue == "" || p.Question == "" || p.Retry == "" || len(p.Choices) != 2 || p.Correct < 0 || p.Correct >= len(p.Choices) || p.Choices[0] == "" || p.Choices[1] == "" {
			return false
		}
	}
	return true
}

func (f *fieldSession) keeperLine(id string) *keeperLine {
	i := f.Marks[keeperVoice] - 1
	if i < 0 || id == "" {
		return nil
	}
	r := f.story(id).Chronicle.Ring
	if r == nil || i >= len(r.Cuts) {
		return nil
	}
	return &r.Cuts[i]
}

func (f *fieldSession) keeperCue(line keeperLine) string {
	note := f.court.Carvings[line.Site]
	effect := fmt.Sprintf("heal an ally up to %d HP", line.Benefit.Mend)
	if line.Benefit.Recharge > 0 {
		effect = fmt.Sprintf("cut Vara’s primary cooldown by %gs", line.Benefit.Recharge)
	}
	return fmt.Sprintf("Prepare %s and %s %s to %s once against Vesper.", f.place(line.Site).Name, note.Counter, note.Cast, effect)
}

func (f *fieldSession) keeperHome(d storyDef, c *councilCard) {
	r := d.Chronicle.Ring
	if r == nil || f.Chapters[d.ID] != homecoming || f.completedOrigin(d.ID) {
		return
	}
	if line := f.keeperLine(d.ID); line != nil {
		c.Clue = line.Voice + " " + r.Guide + "\n\n" + c.Clue
		c.Question = f.keeperCue(*line)
		return
	}
	c.Clue = r.Intro + "\n\n" + c.Clue
	for i, line := range r.Cuts {
		c.Replies = append(c.Replies, answer{ID: "keeper:" + strconv.Itoa(i), Label: line.Label, Preview: f.keeperCue(line)})
	}
}

func (f *fieldSession) keeperReply(c *councilCard, action string) {
	if f.Marks[keeperVoice] != 0 || f.inBattle() || f.soloID() != c.HeroID {
		return
	}
	for i := range 2 {
		if len(c.Replies) == 3 && c.Replies[i+1].ID == "keeper:"+strconv.Itoa(i) && action == "reply:"+c.Replies[i+1].ID {
			f.questItem(keeperVoice, i+1)
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) keeperMemory(q *questDef) {
	line := f.keeperLine(q.Companion)
	if line == nil {
		return
	}
	r := f.story(q.Companion).Chronicle.Ring
	switch q.ID {
	case memoryID(q.Companion, f.memoryBranch(q.Companion)):
		q.Finding += " " + r.Proofs[f.memoryBranch(q.Companion)].Clue
	case memoryID(q.Companion, 2):
		q.Description += " " + line.Voice
		q.Finding += " " + r.Proofs[f.memoryBranch(q.Companion)].Clue
		if f.Marks[keeperCut] > 0 {
			q.ReadyLine = r.Finish + " " + f.keeperCue(*line)
		}
	case memoryID(q.Companion, 3):
		if f.Marks[keeperCut] > 0 {
			q.Description += " " + f.keeperCue(*line)
		}
	}
}

func (f *fieldSession) keeperPending(q questDef) bool {
	return f.Marks[keeperVoice] > 0 && f.Marks[keeperCut] == 0 && q.ID == memoryID(q.Companion, 2) && f.keeperLine(q.Companion) != nil
}

func (f *fieldSession) keeperPunches(q questDef, c *councilCard) bool {
	if !f.keeperPending(q) {
		return false
	}
	proof := f.story(q.Companion).Chronicle.Ring.Proofs[f.memoryBranch(q.Companion)]
	c.Clue, c.Question = proof.Question, f.keeperLine(q.Companion).Voice
	if f.Marks[keeperRetry] != 0 {
		c.Question = proof.Retry
	}
	c.Errand.Status = "active"
	for i, label := range proof.Choices {
		c.Replies = append(c.Replies, answer{ID: "punch:" + q.ID + ":" + strconv.Itoa(i), Label: label})
	}
	return true
}

func (f *fieldSession) keeperPunch(id, host string, index int) {
	if f.inBattle() || !f.near(f.place(host)) {
		return
	}
	for _, q := range f.openBook() {
		if q.ID != id || q.NPC != host || !f.keeperPending(q) || f.hostStatus(q) != "ready" {
			continue
		}
		proof := f.story(q.Companion).Chronicle.Ring.Proofs[f.memoryBranch(q.Companion)]
		if index != proof.Correct {
			f.Marks[keeperRetry] = 1
			f.Progress.Message = proof.Retry
		} else {
			delete(f.Marks, keeperRetry)
			f.questItem(keeperCut, 1)
			f.Progress.Message = f.keeperCue(*f.keeperLine(q.Companion))
		}
		f.dirty = true
		return
	}
}

func (f *fieldSession) soundKeeper(e *foeState, site string) {
	if e.RingHeard || f.Marks[keeperCut] == 0 {
		return
	}
	for i, id := range f.Lineup[:f.Progress.Size] {
		line := f.keeperLine(id)
		if line == nil || line.Site != site || f.Progress.HP[i] <= 0 || !f.done(memoryID(id, 2)) || !f.applyTrinket(i, line.Benefit) {
			continue
		}
		e.RingHeard = true
		f.Progress.Message += " · " + line.Benefit.Name
		f.events = append(f.events, fieldEvent{Kind: "technique", Actor: strconv.Itoa(i), Target: e.ID, Label: line.Benefit.Name})
	}
}
