package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	acrossID     = "vale_across"
	acrossEvent  = "crossing:crew"
	acrossHeld   = "crossing:held"
	acrossCast   = "crossing:cast"
	acrossPrefix = "across:"
)

type millCrossing struct {
	Quest                                                              questDef
	Banks                                                              [2]string
	Bridge, Bend, Meal                                                 string
	Extra                                                              int
	LetterLead, WatchLead, Broken, Rope, Tie, Send, Late, Retry, Brake string
	Sources                                                            map[string]millSource
	Lessons                                                            map[string]millPractice
}

type millSource struct {
	Letter, Arrival string
	Work            [2]string
}

type millPractice struct {
	Skill, Clue, Move, Action, Wrong string
	Correct                          int
}

func (f *fieldSession) checkMillCrossing() error {
	d := &f.secondToll.tern.Crossing
	q := &d.Quest
	if q.ID != acrossID || q.NPC != "warden" || q.Name == "" || q.Level != 1 || q.XP != 0 || q.ReturnNote == "" || q.ReadyLine == "" || d.Meal == "" || f.material(d.Meal).Name == "" || d.Extra < 1 || d.Extra > 8 || len(d.Sources) != len(f.storyDefs) || len(d.Lessons) != 12 {
		return fmt.Errorf("invalid mill crossing %q: %d origins %d stories", q.ID, len(d.Sources), len(f.storyDefs))
	}
	if slices.Contains([]string{d.LetterLead, d.WatchLead, d.Broken, d.Rope, d.Tie, d.Send, d.Late, d.Retry, d.Brake}, "") {
		return fmt.Errorf("missing crossing instructions")
	}
	for _, site := range []string{d.Bridge, d.Bend, d.Banks[0], d.Banks[1]} {
		if f.place(site).Kind != "search" {
			return fmt.Errorf("invalid crossing %s", site)
		}
	}
	for _, story := range f.storyDefs {
		s := d.Sources[story.ID]
		if s.Letter == "" || s.Arrival == "" || s.Work[0] == "" || s.Work[1] == "" {
			return fmt.Errorf("missing crossing at %s", story.ID)
		}
	}
	for _, l := range f.classLessons {
		p := d.Lessons[l.Class]
		if !slices.Contains([]string{"slash", "guard", "spark", "mend"}, p.Skill) || p.Clue == "" || p.Move == "" || p.Action == "" || p.Wrong == "" || p.Correct < 0 || p.Correct > 1 {
			return fmt.Errorf("missing crossing lesson %s", l.Class)
		}
	}
	q.Goal, q.Event = 4, acrossEvent
	return nil
}

func (f *fieldSession) millPupil() (*openingKit, int) {
	j := f.Marks[pupilKey(f.Founder)] - pupilRescued
	if j < 0 || j > 1 || f.Founder == "" || !f.completedOrigin(f.Founder) || !f.tollAvailable() {
		return nil, 0
	}
	return f.story(f.Founder).Opening.Kit, j
}

func (f *fieldSession) acrossStation(j int) string {
	d := &f.secondToll.tern.Crossing
	switch f.Marks[acrossEvent] {
	case 0:
		return d.Banks[j]
	case 1, 3:
		return d.Bridge
	case 2:
		return d.Bend
	}
	return ""
}

func (f *fieldSession) acrossBook(book []questDef) []questDef {
	k, j := f.millPupil()
	if k == nil {
		return book
	}
	d := &f.secondToll.tern.Crossing
	q := d.Quest
	src := d.Sources[f.Founder]
	q.To = f.acrossStation(j)
	q.Description = fmt.Sprintf("%s • %s", k.Pupil.Name, src.Letter)
	q.Benefit = f.acrossBenefit(false)
	switch f.Marks[acrossEvent] {
	case 0:
		q.Objective = "Fit the " + k.Tools[j].Name + " at " + f.place(q.To).Name
	case 1:
		q.Objective = "Meet " + k.Pupil.Name + " on Mill bridge"
	case 2:
		q.Objective = "Lead the line to East road bend"
	case 3:
		q.Objective = "Bring the last worker across Mill bridge"
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.ReadyLine = k.Pupil.Name + " • " + src.Arrival
		q.Benefit = f.acrossBenefit(true)
	}
	return append(book, q)
}

func (f *fieldSession) acrossBenefit(chosen bool) string {
	d := &f.secondToll.tern.Crossing
	meal := "1 × " + f.material(d.Meal).Name
	guard := fmt.Sprintf("+%d s at the Tern brake", d.Extra)
	if chosen {
		if f.Marks[acrossHeld] > 0 {
			return guard
		}
		return meal
	}
	if f.brakeHelpOpen() {
		return guard + " or " + meal
	}
	return meal
}

func (f *fieldSession) brakeHelpOpen() bool {
	return !f.done("winter_brake") && f.Marks["tern:winter_brake"] == 0 && f.Marks[ivaWrapped] == 0
}

func (f *fieldSession) acrossAt(site string) *questDef {
	if f.Marks["accepted:"+acrossID] == 0 || f.done(acrossID) || site == "" {
		return nil
	}
	j := f.Marks[pupilKey(f.Founder)] - pupilRescued
	if j < 0 || j > 1 || site != f.acrossStation(j) {
		return nil
	}
	k, _ := f.millPupil()
	if k == nil {
		return nil
	}
	return &questDef{ID: acrossID, To: site, Investigate: "Help " + k.Pupil.Name}
}

func (f *fieldSession) millTechnique() (millPractice, fieldSkill, string) {
	d := &f.secondToll.tern.Crossing
	l := f.currentClassLesson()
	if l == nil || l.hero != f.Founder {
		return millPractice{}, fieldSkill{}, "Lead with " + f.hero(f.Founder).Name + " after their class lesson to try a faster crossing."
	}
	if !f.done(l.Quest.ID) {
		return millPractice{}, fieldSkill{}, "For a faster crossing, finish “" + l.Quest.Name + "” with Elin."
	}
	p := d.Lessons[l.Class]
	s := f.ability(f.tacticSkill(p.Skill))
	if s.Owner != f.Leader {
		return millPractice{}, fieldSkill{}, "Take the lead first."
	}
	s = f.trainedSkill(s)
	wait := f.Cooldowns[s.ID]
	if s.Recovery > 0 {
		wait = max(wait, f.Cooldowns["recovery:"+l.hero])
	}
	if wait > 0 {
		return p, s, fmt.Sprintf("%s ready in %.1f s. Reopen this conversation or take the path.", s.Name, wait)
	}
	if f.Mana[s.Owner] < float64(s.Cost) || f.channeling(s.Owner) || f.Progress.HP[s.Owner] <= 0 || f.activeLevel() < s.Unlock {
		return p, s, fmt.Sprintf("%s needs %d mana and a ready cast.", s.Name, s.Cost)
	}
	return p, s, ""
}

func (f *fieldSession) acrossCard(site string) *councilCard {
	if f.acrossAt(site) == nil || !f.near(f.place(site)) || f.inBattle() {
		return nil
	}
	k, j := f.millPupil()
	d := &f.secondToll.tern.Crossing
	n := f.Marks[acrossEvent]
	c := &councilCard{HeroID: f.Founder, Quest: d.Quest.Name, Name: k.Pupil.Name, Dismiss: acrossPrefix + "leave"}
	add := func(id, label string) {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s%d:%s", acrossPrefix, n, id), Label: label})
	}
	switch n {
	case 0:
		t := k.Tools[j]
		c.Clue = d.Sources[f.Founder].Work[j]
		c.Question = t.Name + " · " + t.Clue
		for i, s := range t.Actions {
			add(fmt.Sprint(i), s)
		}
	case 1:
		p, s, reason := f.millTechnique()
		c.Clue = d.Broken
		c.Question = reason
		if reason == "" {
			c.Question = fmt.Sprintf("%s · %d mana · %.1f s cooldown\n%s", s.Name, s.Cost, s.Cooldown, p.Clue)
			for i := range 2 {
				label := p.Wrong
				if i == p.Correct {
					label = p.Action
				}
				add(fmt.Sprintf("%s:%d", p.Skill, i), label)
			}
		}
		add("walk", "Walk the guide line")
		c.Replies[len(c.Replies)-1].Preview = "Escort him to East road bend and back. No skill needed."
	case 2:
		c.Clue = d.Rope
		c.Question = d.Tie
		add("carry", "Carry it back in pairs")
		add("tie", "Tie it to the post")
	case 3:
		c.Clue = d.Sources[f.Founder].Arrival
		c.Question = d.Send
		if f.brakeHelpOpen() {
			add("hold", fmt.Sprintf("Hold the brake · +%d s", d.Extra))
		} else {
			c.Question = d.Late
		}
		add("meal", "Pack a meal for the road")
	}
	if f.Marks["crossing:retry"] > 0 {
		c.Clue = d.Retry
	}
	return c
}

func (f *fieldSession) acrossReply(c *councilCard, action string) {
	if !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	_, j := f.millPupil()
	n := f.Marks[acrossEvent]
	a := strings.TrimPrefix(action, fmt.Sprintf("reply:%s%d:", acrossPrefix, n))
	step := 1
	switch n {
	case 0:
		k, _ := f.millPupil()
		if a != fmt.Sprint(k.Tools[j].Correct) {
			step = 0
		}
	case 1:
		if a != "walk" {
			p, s, reason := f.millTechnique()
			if reason != "" {
				return
			}
			if a != fmt.Sprintf("%s:%d", p.Skill, p.Correct) {
				step = 0
			} else {
				f.spendMana(s.Owner, float64(s.Cost))
				f.startCooldown(s)
				f.Marks[acrossCast] = 1
				step = 2
			}
		}
	case 2:
		if a != "carry" {
			step = 0
		}
	case 3:
		if a == "hold" {
			f.Marks[acrossHeld] = 1
		}
	default:
		return
	}
	if step == 0 {
		f.Marks["crossing:retry"] = 1
		f.dirty = true
		return
	}
	delete(f.Marks, "crossing:retry")
	f.questItem(acrossEvent, step)
	f.meeting = questMeeting{}
	if rows := f.acrossBook(nil); len(rows) > 0 {
		f.Progress.Message = rows[0].Objective
	}
	if step == 2 {
		f.Progress.Message = f.secondToll.tern.Crossing.Lessons[f.hero(f.Founder).ClassID].Move + " · " + f.Progress.Message
	}
}

func (f *fieldSession) brakeWindow() int {
	d := &f.secondToll.tern
	if f.Marks[acrossHeld] > 0 {
		return d.Seconds + d.Crossing.Extra
	}
	return d.Seconds
}
