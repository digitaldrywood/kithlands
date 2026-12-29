package main

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"strings"
)

type nurseryCollars struct {
	Item, Lead, Status, Ask, Held, Lift, Saved string
	Radius                                     float64
	Clamps                                     nurseryStep
}
type nurseryDef struct {
	LostCoals        lostCoals
	Collars          nurseryCollars
	Brother          nurseryBrother
	Home             string `json:"ash_nursery"`
	Host, Profession string
	Tones            []shellTone
	Listen           string
	Shells, Jets     []nurseryStep
	Quests           []nurseryQuest
}

type shellTone struct{ Name, Line string }

type nurseryQuest struct {
	ID, Name, Hook, Goal, Finish, Item, Reward string
	Level, XP, Quantity                        int
	Steps                                      []nurseryStep
	Shortcut                                   nurseryStep
}

type nurseryStep struct {
	Mode, Site, Task, Line, Hint, Landmark string
	Choices                                []string
	Correct                                int
}

type nurseryView struct {
	Task   string `json:"task,omitempty"`
	Tapped int    `json:"tapped"`
	Sample string `json:"sample"`
	North  bool   `json:"north"`
	South  bool   `json:"south"`
	Newt   string `json:"newt"`
	Quiet  bool   `json:"quiet"`
	Knocks bool   `json:"knocks"`
	Tiles  int    `json:"tiles"`
}

func (f *fieldSession) initNursery(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_ash_nursery.json"))
	if err != nil {
		return err
	}
	d := &f.nursery
	if err = json.Unmarshal(data, d); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"ash_nursery", data}); err != nil {
		return err
	}
	siteOK := func(id string) bool {
		s := f.place(id)
		return s.Kind == "nursery" && strings.HasPrefix(id, "nursery_")
	}
	if f.story(d.Home).ID == "" || !siteOK(d.Host) || len(d.Quests) != 3 || d.Listen == "" || len(d.Tones) != 3 || len(d.Shells) != 3 || len(d.Jets) != 2 || d.Profession == "" {
		return fmt.Errorf("invalid ash nursery in %q", d.Home)
	}
	valid := func(s nurseryStep) bool {
		return siteOK(s.Site) && s.Task != "" && s.Line != "" && s.Correct >= 0 && s.Correct < len(s.Choices) && (len(s.Choices) == 1 || s.Hint != "")
	}
	collars := d.Collars
	if !valid(collars.Clamps) || collars.Clamps.Mode != "clamps" || collars.Radius <= 0 || collars.Lead == "" || collars.Status == "" || collars.Ask == "" || collars.Held == "" || collars.Lift == "" || collars.Saved == "" || collars.Item == "" {
		return fmt.Errorf("invalid nursery collar salvage")
	}
	b := d.Brother
	if b.Site != "nursery_cradle" || !siteOK(b.Site) || !b.valid() {
		return fmt.Errorf("missing cradle visit")
	}
	seen := map[string]bool{d.Host: true}
	for i, s := range d.Shells {
		if seen[s.Site] || !siteOK(s.Site) || s.Task == "" || s.Landmark == "" || d.Tones[i].Line == "" || d.Tones[i].Name == "" {
			return fmt.Errorf("invalid shell %q", s.Site)
		}
		seen[s.Site] = true
	}
	for _, s := range d.Jets {
		if seen[s.Site] || !valid(s) {
			return fmt.Errorf("invalid jet %q", s.Site)
		}
		seen[s.Site] = true
	}
	for i, q := range d.Quests {
		if seen[q.ID] || !strings.HasPrefix(q.ID, "nursery_") || q.Level != i+1 || q.XP < 1 || q.Hook == "" || q.Name == "" || q.Finish == "" || q.Goal == "" || q.Reward == "" || len(q.Steps) == 0 || (q.Item != "") != (q.Quantity > 0) {
			return fmt.Errorf("invalid nursery errand %q", q.ID)
		}
		seen[q.ID] = true
		for j, s := range q.Steps {
			switch s.Mode {
			case "tap", "sample":
				if i == 0 && s.Task != "" && len(s.Choices) == 1 && (s.Mode == "tap" && s.Line != "" || s.Mode == "sample" && s.Hint != "") {
					continue
				}
			case "jets":
				if i == 2 && s.Task != "" {
					continue
				}
			case "heat":
				if valid(s) && valid(q.Shortcut) && q.Shortcut.Site == d.Host {
					continue
				}
			case "escape":
				if i == 2 && valid(s) && len(s.Choices) == 2 {
					continue
				}
			case "", "tiles", "knock":
				if valid(s) {
					continue
				}
			}
			return fmt.Errorf("invalid nursery errand %s step %d", q.ID, j)
		}
	}
	return nil
}

func (f *fieldSession) nurseryState() nurseryView {
	v := nurseryView{Tapped: f.Marks["nursery_tapped"], North: f.Marks["nursery_sealed"]&1 != 0, South: f.Marks["nursery_sealed"]&2 != 0, Quiet: f.Marks["nursery_escape"] > 0, Knocks: f.Marks["nursery_knock_back"] > 0}
	if n := f.Marks["nursery_sample"]; n > 0 && n <= len(f.nursery.Shells) {
		v.Sample = f.nursery.Shells[n-1].Site
	}
	if f.Marks["nursery_tiles"] > 0 {
		v.Tiles = max(0, 2-bits.OnesCount(uint(f.Marks["nursery_sealed"])))
	}
	switch {
	case v.Quiet:
		v.Newt = "gone"
	case v.North && v.South:
		v.Newt = "drain"
	case v.North:
		v.Newt = "north"
	case v.South:
		v.Newt = "south"
	case f.Marks["accepted:"+f.nursery.Quests[2].ID] > 0:
		v.Newt = "nest"
	}
	return v
}

func (f *fieldSession) nurseryNext() (*nurseryQuest, int) {
	for i := range f.nursery.Quests {
		q := &f.nursery.Quests[i]
		if !f.done(q.ID) {
			return q, min(len(q.Steps), max(0, f.Marks["work:"+q.ID]))
		}
	}
	return nil, 0
}

func (f *fieldSession) nurseryPin(id string) bool {
	if f.errandID() != f.nursery.Home {
		return false
	}
	q, _ := f.nurseryNext()
	return q != nil && q.ID == id
}

func (f *fieldSession) nurseryHosts(hosts map[string]string) {
	if f.errandID() != f.nursery.Home {
		return
	}
	q, n := f.nurseryNext()
	if q == nil {
		return
	}
	switch {
	case f.Marks["accepted:"+q.ID] == 0:
		if f.activeLevel() >= q.Level {
			hosts[f.nursery.Host] = "offer"
		}
	case n == len(q.Steps):
		hosts[f.nursery.Host] = "ready"
	default:
		hosts[f.nursery.Host] = "active"
	}
}

func (f *fieldSession) nurseryTone(i int) int {
	return (i + int(uint64(f.Seed)%3)) % 3
}

func (f *fieldSession) nurseryNotes() string {
	var notes strings.Builder
	for i, s := range f.nursery.Shells {
		if f.Marks["nursery_tapped"]&(1<<i) != 0 {
			fmt.Fprintf(&notes, "\n%s %s · %s", f.place(s.Site).Name, s.Landmark, f.nursery.Tones[f.nurseryTone(i)].Line)
		}
	}
	return notes.String()
}

func (f *fieldSession) nurseryHeat() bool {
	return f.Lineup[f.Leader] == f.nursery.Home || f.Studies != nil && f.hasProfession(f.nursery.Profession) || f.tradeXP(f.nursery.Profession) > 0
}

func (f *fieldSession) nurseryBraces() int {
	d := &f.nursery
	if f.Marks["nursery_clamps"] > 0 {
		return len(d.Jets)
	}
	held := 0
	for _, jet := range d.Jets {
		site := f.place(jet.Site)
		for i := range f.Progress.Size {
			if i == f.Leader || f.Progress.HP[i] <= 0 {
				continue
			}
			post, ok := f.posts[f.Lineup[i]]
			if ok && post.dist(site.point) <= d.Collars.Radius && f.Members[i].dist(post) <= .1 {
				held++
				break
			}
		}
	}
	return held
}

func (f *fieldSession) nurseryDrain(s nurseryStep, requested string) nurseryStep {
	d := &f.nursery
	collars := d.Collars
	held := f.nurseryBraces()
	ready := held == len(d.Jets)
	if f.Marks["nursery_clamps"] == 0 && (requested == collars.Clamps.Site || requested == "" && !ready && f.Marks["nursery_fetch"] > 0) {
		return collars.Clamps
	}
	s.Choices = append([]string(nil), s.Choices...)
	if ready {
		s.Mode = "salvage"
		s.Line += "\n" + collars.Held
		s.Choices[s.Correct] = collars.Lift
	} else {
		s.Line += "\n" + fmt.Sprintf(collars.Status, held)
		s.Choices = append(s.Choices, collars.Ask)
	}
	return s
}

func (f *fieldSession) nurseryMove(q *nurseryQuest, n int, requested string) (nurseryStep, int) {
	if f.Marks["accepted:"+q.ID] == 0 {
		home := f.story(f.nursery.Home)
		return nurseryStep{Mode: "offer", Site: f.nursery.Host, Task: "Speak with " + home.Resident + " at the " + home.Hall.Name, Line: q.Hook, Choices: []string{"Accept quest"}}, 0
	}
	if n == len(q.Steps) {
		line := q.Finish
		if f.nurserySalvaged(q) {
			line += " " + f.nursery.Collars.Saved
		}
		return nurseryStep{Mode: "finish", Site: f.nursery.Host, Task: "Return to " + f.place(f.nursery.Host).Name, Line: line, Choices: []string{"Complete quest"}}, 0
	}
	s := q.Steps[n]
	switch s.Mode {
	case "escape":
		return f.nurseryDrain(s, requested), 0
	case "tap", "sample":
		for i, shell := range f.nursery.Shells {
			if requested != "" && requested != shell.Site {
				continue
			}
			if s.Mode == "sample" && requested == "" && f.nurseryTone(i) != 0 {
				continue
			}
			heard := f.Marks["nursery_tapped"]&(1<<i) != 0
			if s.Mode == "tap" && heard && requested == "" {
				continue
			}
			s.Site = shell.Site
			if s.Mode == "tap" && !heard {
				s.Task = shell.Task + " " + shell.Landmark
				return s, i
			}
			tone := f.nursery.Tones[f.nurseryTone(i)]
			s.Line = tone.Line
			if s.Mode == "tap" {
				next, _ := f.nurseryMove(q, n, "")
				s.Mode, s.Task, s.Choices = "listen", next.Task, []string{f.nursery.Listen}
			}
			return s, i
		}
	case "heat":
		if requested != s.Site && f.nurseryHeat() {
			return q.Shortcut, 0
		}
	case "jets":
		for i, jet := range f.nursery.Jets {
			if requested != "" && requested != jet.Site || f.Marks["nursery_sealed"]&(1<<i) != 0 {
				continue
			}
			jet.Mode = "jets"
			return jet, i
		}
	}
	return s, 0
}

func (f *fieldSession) nurseryOption(site fieldSite) (option, bool) {
	if f.errandID() != f.nursery.Home {
		return option{}, false
	}
	if s := f.lostCoalStep(); s != nil && s.Site == site.ID {
		return option{ID: site.ID, Label: s.Task}, true
	}
	q, n := f.nurseryNext()
	if site.ID == f.nursery.Host {
		return option{ID: site.ID, Label: "Talk to " + f.story(f.nursery.Home).Resident}, true
	}
	if q == nil {
		b := f.nursery.Brother
		if site.ID != b.Site {
			return option{}, false
		}
		if v := f.flueState(); v.Pulse > 0 || v.Carrying {
			return option{}, false
		}
		label := b.Call
		if f.Marks[nurseryCalled] > 0 {
			label = b.Visit
		}
		return option{ID: site.ID, Label: label}, true
	}
	s, i := f.nurseryMove(q, n, site.ID)
	if s.Site == site.ID && (s.Mode == "listen" || s.Mode == "sample") {
		return option{ID: site.ID, Label: site.Name + " · " + f.nursery.Tones[f.nurseryTone(i)].Name}, true
	}
	return option{ID: site.ID, Label: s.Task}, s.Site == site.ID
}

func (f *fieldSession) visitNursery(site fieldSite) {
	if _, ok := f.nurseryOption(site); !ok || f.inBattle() || !f.near(site) {
		return
	}
	f.detourHost = site.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) nurserySalvaged(q *nurseryQuest) bool {
	return q.ID == f.nursery.Quests[2].ID && f.Marks["nursery_collars"] > 0
}

func (f *fieldSession) nurseryReward(q *nurseryQuest) string {
	if f.nurserySalvaged(q) {
		return f.material(f.nursery.Collars.Item).Name + " ×1 · " + q.Reward
	}
	if q.Item == "" {
		return q.Reward
	}
	return fmt.Sprintf("%s ×%d · %s", f.material(q.Item).Name, q.Quantity, q.Reward)
}

func (f *fieldSession) nurseryCard() *councilCard {
	site := f.place(f.detourHost)
	if _, ok := f.nurseryOption(site); !ok || f.inBattle() || !f.near(site) {
		return nil
	}
	c := &councilCard{Name: site.Name, HeroID: f.nursery.Home, Replies: []answer{}}
	if s := f.lostCoalStep(); s != nil && s.Site == site.ID {
		return f.lostCoalCard(c, s)
	}
	if site.ID == f.nursery.Host {
		c.Name = f.story(f.nursery.Home).Resident
	}
	q, n := f.nurseryNext()
	if q == nil {
		if site.ID == f.nursery.Brother.Site {
			return f.nurseryBrotherCard(c)
		}
		last := f.nursery.Quests[len(f.nursery.Quests)-1]
		c.Quest, c.Clue = last.Name, last.Finish
		if site.ID == f.nursery.Host {
			d := &f.secondToll.pier.culvert
			c.Question = d.Lead
			if f.done(d.Quest.ID) {
				c.Quest, c.Question, c.Clue = d.Quest.Name, d.Plans[f.emberPlan()].News, d.Plans[f.emberPlan()].Coda
			}
		}
		if f.Marks[nurseryCalled] == 0 {
			c.Question += " " + f.nursery.Brother.Lead
		}
		return c
	}
	s, _ := f.nurseryMove(q, n, site.ID)
	c.Quest, c.Clue, c.Question = q.Name, s.Line, s.Task
	c.Reward = f.journalPrize(q.Level, q.XP, 0, f.nurseryReward(q))
	if q.ID == "nursery_wall" && s.Mode == "finish" {
		c.Clue += " " + f.secondToll.pier.culvert.Lead
		c.Question = f.nursery.Brother.Lead
	}
	if s.Mode == "offer" {
		c.Question = q.Goal
		if f.activeLevel() < q.Level {
			c.Question = fmt.Sprintf("Requires level %d • %s", q.Level, q.Goal)
			return c
		}
	} else if s.Site != site.ID {
		target, _ := f.nurseryMove(q, n, "")
		c.Clue, c.Question = q.Goal, target.Task
		return c
	} else if f.Marks["retry:"+s.Site] > 0 && s.Hint != "" {
		c.Question = s.Hint
	}
	for i, label := range s.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("nursery:%s:%s:%s:%d:%d", q.ID, site.ID, s.Mode, n, i), Label: label})
	}
	return c
}

func (f *fieldSession) nurseryReply(c *councilCard, action string) {
	if c == nil {
		return
	}
	current := f.nurseryCard()
	if current == nil || current.Quest != c.Quest {
		return
	}
	chosen := -1
	for i, r := range current.Replies {
		if action == "reply:"+r.ID {
			chosen = i
			break
		}
	}
	if chosen < 0 {
		return
	}
	if s := f.lostCoalStep(); s != nil && s.Site == f.detourHost {
		f.lostCoalAnswer(s, chosen)
		return
	}
	q, n := f.nurseryNext()
	if q == nil {
		f.nurseryBrotherReply(action)
		return
	}
	s, i := f.nurseryMove(q, n, f.detourHost)
	if s.Mode == "escape" && chosen == len(s.Choices)-1 {
		f.detourHost = ""
		if f.Marks["nursery_fetch"] == 0 {
			f.questItem("nursery_fetch", 1)
		}
		f.Progress.Message = f.nursery.Collars.Clamps.Task
		return
	}
	if chosen != s.Correct || s.Mode == "sample" && f.nurseryTone(i) != 0 {
		f.questItem("retry:"+s.Site, 1)
		f.Progress.Message = s.Hint
		return
	}
	delete(f.Marks, "retry:"+s.Site)
	f.detourHost = ""
	summary := ""
	switch s.Mode {
	case "listen":
		f.Progress.Message = s.Line + " · " + s.Task
		return
	case "offer":
		f.questItem("accepted:"+q.ID, 1)
	case "clamps":
		f.questItem("nursery_clamps", 1)
		next, _ := f.nurseryMove(q, n, "")
		f.Progress.Message = next.Task
		return
	case "finish":
		if f.nurserySalvaged(q) {
			f.give(f.nursery.Collars.Item, 1)
		}
		if q.Item != "" {
			f.give(q.Item, q.Quantity)
		}
		f.questItem("done:"+q.ID, 1)
		if f.Pinned == q.ID {
			f.Pinned = ""
		}
		xp, training := f.awardQuestXP(q.Level, q.XP)
		f.questReceipt(q.ID, q.Name, xp, 0, f.nurseryReward(q), training, "")
		f.Progress.Message = q.Name + " • " + f.PaidQuests[q.ID].summary()
		return
	default:
		switch s.Mode {
		case "tap":
			f.questItem("nursery_tapped", 1<<i)
			summary = f.nursery.Tones[f.nurseryTone(i)].Line + " · "
			if f.Marks["nursery_tapped"] != 7 {
				f.Progress.Message = summary + f.nurseryProgress(q, n)
				return
			}
		case "sample":
			f.questItem("nursery_sample", i+1)
		case "tiles":
			f.questItem("nursery_tiles", 1)
		case "jets":
			f.questItem("nursery_sealed", 1<<i)
			if f.Marks["nursery_sealed"] != 3 {
				next, _ := f.nurseryMove(q, n, "")
				f.Progress.Message = next.Task
				return
			}
		case "escape", "salvage":
			if s.Mode == "salvage" {
				f.questItem("nursery_collars", 1)
			}
			f.questItem("nursery_escape", 1)
		case "knock":
			f.questItem("nursery_knock_back", 1)
		}
		f.questItem("work:"+q.ID, 1)
		n++
	}
	next, _ := f.nurseryMove(q, n, "")
	f.Progress.Message = summary + next.Task
}

func (f *fieldSession) nurseryProgress(q *nurseryQuest, n int) string {
	if n < len(q.Steps) {
		switch q.Steps[n].Mode {
		case "tap":
			return fmt.Sprintf("%d / 3 shells", bits.OnesCount(uint(f.Marks["nursery_tapped"])))
		case "jets":
			return fmt.Sprintf("%d / 2 jets", bits.OnesCount(uint(f.Marks["nursery_sealed"])))
		}
	}
	return fmt.Sprintf("%d / %d", n, len(q.Steps))
}

func (f *fieldSession) nurseryRow(q *nurseryQuest, n int) journalEntry {
	row := journalEntry{ID: q.ID, Name: q.Name, Level: q.Level, Local: true, Region: f.hero(f.nursery.Home).Homeland, Done: f.done(q.ID), Reward: f.journalPrize(q.Level, q.XP, 0, f.nurseryReward(q))}
	if row.Done {
		row.Progress, row.Description = "Complete", q.Finish
		return row
	}
	s, _ := f.nurseryMove(q, n, "")
	row.Offer = s.Mode == "offer"
	row.Ready = s.Mode == "finish"
	row.Progress = f.nurseryProgress(q, n)
	row.Action, row.Label, row.Objective = "use:"+s.Site, s.Task, s.Task
	row.Description = q.Goal
	if row.Offer {
		row.Description = q.Hook + "\n" + q.Goal
	}
	if q.ID == f.nursery.Quests[2].ID && !row.Ready && f.Marks["nursery_escape"] == 0 {
		row.Description += "\n" + f.nursery.Collars.Lead
	}
	if s.Mode == "tap" || s.Mode == "sample" {
		row.Description += f.nurseryNotes()
	}
	if row.Ready {
		row.TurnIn = f.place(s.Site).Name
		row.TurnInPlace = row.TurnIn
	}
	return row
}

func (f *fieldSession) pendingNursery(home string) *journalEntry {
	if home != f.nursery.Home || home == f.errandID() {
		return nil
	}
	q, n := f.nurseryNext()
	if q == nil || f.Marks["accepted:"+q.ID] == 0 {
		return nil
	}
	row := f.nurseryRow(q, n)
	row.Local = false
	row.Action = "story:visit:" + home + ":" + q.ID
	row.Label = row.Region
	if !f.visitReady(home) {
		row.Action = "story:errand:" + home + ":" + q.ID
		row.Label = f.hero(home).Name
	}
	return &row
}

func (f *fieldSession) nurseryFrame(frame *fieldFrame) {
	if f.errandID() != f.nursery.Home {
		return
	}
	v := f.nurseryState()
	frame.Nursery = &v
	_, n := f.nurseryNext()
	for i := range f.nursery.Quests {
		row := f.nurseryRow(&f.nursery.Quests[i], n)
		if !f.HideObjective && !row.Offer && !row.Done && v.Newt != "" {
			v.Task = row.Objective
		}
		if i > 0 {
			row.Previous = f.nursery.Quests[i-1].ID
		}
		frame.Quests = append(frame.Quests, row)
		if !row.Done {
			break
		}
	}
}
