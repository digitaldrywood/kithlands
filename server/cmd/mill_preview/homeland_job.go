package main

import (
	"fmt"
	"slices"
	"strings"
)

type homelandJob struct {
	ID, Name, Hook, Goal, Finish, Item, Reward string
	Level, XP, Quantity                        int
}

type jobPrompt struct {
	Site, Task, Line, Hint string
	Choices                []string
	Correct                int
}

func (p jobPrompt) valid() bool {
	return p.Line != "" && p.Correct >= 0 && p.Correct < len(p.Choices) && (len(p.Choices) == 1 || p.Hint != "")
}

type jobStep struct {
	jobPrompt
	mode      string
	index     int
	choices   []int
	anyChoice bool
}

type homelandJobs struct {
	road             bool
	speaker          string
	previous         string
	startLevel       int
	payout           func(*homelandJob) (loot, gearID string, ok bool)
	f                *fieldSession
	home, host, kind string
	quests           []homelandJob
	task             func(*homelandJob, string) jobStep
	notes            func(*homelandJob) string
	detail           func(*journalEntry, jobStep)
}

func (j homelandJobs) hostName() string {
	if j.speaker != "" {
		return j.speaker
	}
	return j.f.story(j.home).Resident
}

func (j homelandJobs) next() *homelandJob {
	if !j.f.done(j.previous) {
		return nil
	}
	for i := range j.quests {
		q := &j.quests[i]
		if !j.f.done(q.ID) {
			return q
		}
	}
	return nil
}

func (j homelandJobs) canPin(id string) bool {
	if !j.road && j.f.errandID() != j.home {
		return false
	}
	q := j.next()
	return q != nil && q.ID == id
}

func (j homelandJobs) step(q *homelandJob, requested string) jobStep {
	if j.f.Marks["accepted:"+q.ID] == 0 {
		return jobStep{jobPrompt: jobPrompt{Site: j.host, Line: q.Hook, Task: "Visit " + j.f.place(j.host).Name, Choices: []string{"Accept quest"}}, mode: "offer"}
	}
	return j.task(q, requested)
}

func (f *fieldSession) jobFinish(q *homelandJob, host string) jobStep {
	return jobStep{jobPrompt: jobPrompt{Site: host, Line: q.Finish, Task: "Return to " + f.place(host).Name, Choices: []string{"Complete quest"}}, mode: "finish"}
}

func (j homelandJobs) hosts(hosts map[string]string) {
	if j.f.errandID() != j.home {
		return
	}
	q := j.next()
	if q == nil {
		return
	}
	switch j.step(q, "").mode {
	case "offer":
		if j.f.activeLevel() >= q.Level {
			hosts[j.host] = "offer"
		}
	case "finish":
		hosts[j.host] = "ready"
	default:
		hosts[j.host] = "active"
	}
}

func (j homelandJobs) option(site fieldSite) (option, bool) {
	if !j.road && j.f.errandID() != j.home || site.Kind != j.kind || !j.f.done(j.previous) {
		return option{}, false
	}
	if site.ID == j.host {
		return option{ID: site.ID, Label: "Talk to " + j.hostName()}, true
	}
	q := j.next()
	if q == nil {
		return option{}, false
	}
	m := j.step(q, site.ID)
	return option{ID: site.ID, Label: m.Task}, m.Site == site.ID && m.mode != "hunt" && m.mode != "hold"
}

func (j homelandJobs) visit(site fieldSite) {
	if _, ok := j.option(site); !ok || j.f.inBattle() || !j.f.near(site) {
		return
	}
	j.f.detourHost = site.ID
	j.f.events = append(j.f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (j homelandJobs) loot(q *homelandJob) string {
	if q.Item == "" {
		return q.Reward
	}
	return fmt.Sprintf("%s ×%d · %s", j.f.material(q.Item).Name, q.Quantity, q.Reward)
}

func (j homelandJobs) card() *councilCard {
	f := j.f
	s := f.place(f.detourHost)
	if _, ok := j.option(s); !ok || f.inBattle() || !f.near(s) {
		return nil
	}
	c := &councilCard{Name: s.Name, HeroID: j.home, Replies: []answer{}}
	if s.ID == j.host {
		c.Name = j.hostName()
	}
	q := j.next()
	if q == nil {
		last := j.quests[len(j.quests)-1]
		c.Quest, c.Clue = last.Name, last.Finish
		return c
	}
	m := j.step(q, s.ID)
	c.Quest, c.Clue, c.Question = q.Name, m.Line, m.Task
	c.Reward = f.journalPrize(q.Level, q.XP, 0, j.loot(q))
	if s.ID != m.Site {
		c.Clue, c.Question = q.Goal, j.step(q, "").Task
		return c
	}
	if m.mode == "offer" {
		c.Question = q.Goal
		if f.activeLevel() < q.Level {
			c.Question = fmt.Sprintf("Requires level %d • %s", q.Level, q.Goal)
			return c
		}
	} else if f.Marks["retry:"+s.ID] > 0 && m.Hint != "" {
		c.Question = m.Hint
	}
	for i, label := range m.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:%s:%s:%s:%d:%d", j.kind, q.ID, s.ID, m.mode, m.index, i), Label: label})
	}
	return c
}

func (j homelandJobs) reply(c *councilCard, action string, advance func(jobStep, int) string) {
	f := j.f
	current := j.card()
	if c == nil || current == nil || current.Quest != c.Quest {
		return
	}
	chosen := slices.IndexFunc(current.Replies, func(r answer) bool { return "reply:"+r.ID == action })
	if chosen < 0 {
		return
	}
	q := j.next()
	m := j.step(q, f.detourHost)
	if !m.anyChoice && chosen != m.Correct {
		f.questItem("retry:"+m.Site, 1)
		f.Progress.Message = m.Hint
		return
	}
	f.detourHost = ""
	delete(f.Marks, "retry:"+m.Site)
	prefix := ""
	switch m.mode {
	case "offer":
		f.questItem("accepted:"+q.ID, 1)
	case "finish":
		loot, gearID := j.loot(q), ""
		if j.payout != nil {
			var ok bool
			loot, gearID, ok = j.payout(q)
			if !ok {
				return
			}
		} else if q.Item != "" {
			f.give(q.Item, q.Quantity)
		}
		f.questItem("done:"+q.ID, 1)
		if f.Pinned == q.ID {
			f.Pinned = ""
		}
		xp, training := f.awardQuestXP(q.Level, q.XP)
		f.questReceipt(q.ID, q.Name, xp, 0, loot, training, gearID)
		f.Progress.Message = q.Name + " • " + f.PaidQuests[q.ID].summary()
		return
	default:
		prefix = advance(m, chosen)
	}
	f.Progress.Message = prefix + j.step(q, "").Task
}

func (j homelandJobs) row(q *homelandJob) journalEntry {
	f := j.f
	row := journalEntry{ID: q.ID, Name: q.Name, Level: q.Level, Local: true, Region: f.hero(j.home).Homeland, Done: f.done(q.ID), Reward: f.journalPrize(q.Level, q.XP, 0, j.loot(q))}
	if row.Done {
		row.Progress, row.Description = "Complete", q.Finish
		return row
	}
	m := j.step(q, "")
	row.Offer = m.mode == "offer"
	row.Ready = m.mode == "finish"
	row.Description, row.Objective, row.Label, row.Action = q.Goal, m.Task, m.Task, "use:"+m.Site
	if j.notes != nil {
		if notes := j.notes(q); notes != "" {
			row.Description += "\n" + notes
		}
	}
	switch m.mode {
	case "offer":
		row.Progress = "Available"
		row.Description = q.Hook + "\n" + row.Description
	case "finish":
		row.Progress = "Ready"
		row.TurnIn = f.place(m.Site).Name
		row.TurnInPlace = row.TurnIn
	default:
		row.Progress = "In progress"
		if j.detail != nil {
			j.detail(&row, m)
		}
	}
	return row
}

func (j homelandJobs) pending(home string) *journalEntry {
	if home != j.home || home == j.f.errandID() {
		return nil
	}
	q := j.next()
	if q == nil || j.f.Marks["accepted:"+q.ID] == 0 {
		return nil
	}
	row := j.row(q)
	row.Local = false
	row.Action = "story:visit:" + home + ":" + q.ID
	row.Label = row.Region
	if !j.f.visitReady(home) {
		row.Action = "story:errand:" + home + ":" + q.ID
		row.Label = j.f.hero(home).Name
	}
	return &row
}

func (j homelandJobs) appendRows(frame *fieldFrame) {
	if !j.f.done(j.previous) {
		return
	}
	for i := range j.quests {
		row := j.row(&j.quests[i])
		row.Previous = j.previous
		if i > 0 {
			row.Previous = j.quests[i-1].ID
		}
		frame.Quests = append(frame.Quests, row)
		if !row.Done {
			break
		}
	}
}

func (q homelandJob) valid(prefix string) bool {
	return strings.HasPrefix(q.ID, prefix+"_") && q.Name != "" && q.Hook != "" && q.Finish != "" && q.Goal != "" && q.Level > 0 && (q.XP > 0 || prefix == "side" && q.Item != "" && q.XP == 0) && (q.Item == "") == (q.Quantity == 0) && q.Quantity >= 0 && q.Reward != ""
}
