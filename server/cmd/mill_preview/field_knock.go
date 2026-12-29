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

const (
	knockPrefix  = "toll_pier_knock_"
	knockPlanKey = "knock:road"
	knockEcho    = "knock:echo"
	knockCall    = "knock:call"
	knockRetry   = "knock:retry"
)

type knockWalk struct {
	Quest                                                                                    questDef
	Lead, Wait, LevelGate, Send, Clear, Score, Silence, Empty, Freed, Blocked, Sealed, Leave string
	Taps, Notes                                                                              []string
	Calls                                                                                    []struct {
		Site, Task, Line string
		Code             []int
	}
	Replies []struct {
		Memory, Answer string
		Code           []int
	}
	Roll, Choice riverStep
	Road         point
	Plans        []struct {
		Sign                         riverStep
		Ready, Coda, News, Out, Back string
		Landing                      point
	}
}

func (f *fieldSession) initKnock(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_knock.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.knock
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 5, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"causeway_signal", b})
}

func (f *fieldSession) checkKnock() error {
	d := &f.secondToll.pier.knock
	q := d.Quest
	if q.ID != "causeway_signal" || q.Level != 3 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Taps) != 2 || len(d.Notes) != 2 || len(d.Calls) != 2 || len(d.Replies) != 3 || len(d.Plans) != 2 || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Lead, d.Wait, d.LevelGate, d.Send, d.Clear, d.Score, d.Silence, d.Empty, d.Freed, d.Blocked, d.Sealed, d.Leave}, "") {
		return fmt.Errorf("incomplete causeway rescue")
	}
	validCode := func(code []int) bool {
		return len(code) >= 2 && len(code) <= 5 && !slices.ContainsFunc(code, func(i int) bool { return i != 0 && i != 1 })
	}
	for _, r := range d.Replies {
		if r.Memory == "" || r.Answer == "" || !validCode(r.Code) {
			return fmt.Errorf("bad gallery answer")
		}
	}
	landing := func(id string, to point) bool {
		s := f.place(id)
		return strings.HasPrefix(id, knockPrefix) && s.Kind == "toll" && s.dist(to) <= interactionReach && f.mesh.clear(s.point, to)
	}
	valid := func(s riverStep, k int) bool {
		return s.Site == d.Roll.Site && s.Line != "" && s.Task != "" && len(s.Choices) == k && !slices.Contains(s.Choices, "")
	}
	if !validCode(d.Calls[0].Code) || !landing(d.Roll.Site, d.Road) || !valid(d.Roll, 3) || d.Roll.Retry == "" || d.Roll.Correct < 0 || d.Roll.Correct >= 3 || !valid(d.Choice, 2) {
		return fmt.Errorf("incomplete causeway roll")
	}
	for i, p := range d.Plans {
		s := d.Calls[i]
		if !landing(s.Site, p.Landing) || s.Task == "" || s.Line == "" || !valid(p.Sign, 2) || slices.Contains([]string{p.Ready, p.Coda, p.News, p.Out, p.Back}, "") {
			return fmt.Errorf("invalid pipe %s", s.Site)
		}
	}
	return nil
}

func (f *fieldSession) knockPlan() int { return min(1, max(0, f.Marks[knockPlanKey]-1)) }

func (f *fieldSession) knockDisplay() string {
	if f.Marks[knockPlanKey] == 0 || !f.done(f.secondToll.pier.knock.Quest.ID) {
		return ""
	}
	if f.knockPlan() == 0 {
		return "heath"
	}
	return "ruin"
}

func (f *fieldSession) knockMemory() int {
	if n := f.Marks[knockEcho]; n > 0 && n <= 3 {
		return n - 1
	}
	marks := f.Marks
	if prior, ok := f.PriorStories["brin"]; ok && f.Chapters["brin"] < len(f.story("brin").Steps) {
		marks = prior
	}
	return min(2, max(0, marks["vow:brin"]))
}

func (f *fieldSession) knockStep(n int) riverStep {
	d := &f.secondToll.pier.knock
	switch n {
	case 0, 1:
		c := d.Calls[n]
		return riverStep{Site: c.Site, Task: c.Task, Line: c.Line}
	case 2:
		return d.Roll
	case 3:
		return d.Choice
	default:
		return d.Plans[f.knockPlan()].Sign
	}
}

func (f *fieldSession) appendKnock(book []questDef) []questDef {
	d := &f.secondToll.pier.knock
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("plumb_brace") || !f.completedOrigin("brin") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		p := d.Plans[f.knockPlan()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, p.Ready, p.Coda
	} else {
		s := f.knockStep(n)
		q.To, q.Objective = s.Site, s.Task
		if n == 1 {
			q.Description += " " + d.Replies[f.knockMemory()].Answer
		}
	}
	return append(book, q)
}

func (f *fieldSession) knockVerb(n int, key string) string {
	return fmt.Sprintf("knock:%d:%d:%d:%s", n, f.Marks[knockCall], f.Marks[knockPlanKey], key)
}

func (f *fieldSession) knockCode(n int) []int {
	d := &f.secondToll.pier.knock
	if n == 0 {
		return d.Calls[0].Code
	}
	return d.Replies[f.knockMemory()].Code
}

func (f *fieldSession) pipeCard(n int, c *councilCard, add func(string, string)) {
	d := &f.secondToll.pier.knock
	reply := d.Replies[f.knockMemory()]
	c.Question = d.Empty
	if v := f.Marks[knockCall]; v > 0 {
		notes := []string{}
		for ; v > 0; v /= 10 {
			notes = append(notes, d.Notes[(v%10-1)&1])
		}
		slices.Reverse(notes)
		c.Question = fmt.Sprintf(d.Score, strings.Join(notes, " · "))
	}
	if f.Marks[knockRetry] > 0 {
		c.Question = d.Silence
	}
	if n == 1 {
		c.Clue = reply.Memory + " " + reply.Answer + " " + c.Clue
	}
	count := f.Marks[knockCall]
	if count > 0 && len(strconv.Itoa(count)) >= len(f.knockCode(n)) {
		add(f.knockVerb(n, "listen"), d.Send)
	} else {
		for i, tap := range d.Taps {
			add(f.knockVerb(n, strconv.Itoa(i)), tap)
		}
	}
	if count > 0 {
		add(f.knockVerb(n, "clear"), d.Clear)
	}
}

func (f *fieldSession) knockRoad(site string, c *councilCard, add func(string, string)) {
	d := &f.secondToll.pier.knock
	p := d.Plans[f.knockPlan()]
	c.Clue = p.Coda
	_, escorting := f.patientEscort()
	switch {
	case f.activeLevel() < d.Quest.Level:
		c.Question = d.LevelGate
	case escorting || f.Marks[cargoDefense] > 0:
		c.Question = d.Blocked
	case site == d.Roll.Site:
		add("out", p.Out)
	case site == d.Calls[f.knockPlan()].Site:
		add("back", p.Back)
	default:
		c.Question = d.Sealed
	}
}

func (f *fieldSession) knockCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.knock
	q := d.Quest
	c.Quest = q.Name
	n := f.progress(q)
	switch {
	case f.done(q.ID):
		f.knockRoad(site, c, add)
	case f.Marks["accepted:"+q.ID] == 0:
		c.Clue = d.Wait
		if f.done("plumb_brace") {
			c.Clue = d.Lead
		}
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.knockStep(n)
		c.Question = s.Task
		if site == s.Site {
			c.Clue = s.Line
			if n < 2 {
				f.pipeCard(n, c, add)
				return c
			}
			if n == 2 && f.Marks[knockRetry] > 0 {
				c.Question = s.Retry
			}
			if n == 3 {
				c.Clue = d.Freed + " " + c.Clue
			}
			for i, label := range s.Choices {
				add(f.knockVerb(n, strconv.Itoa(i)), label)
			}
		}
	}
	if len(c.Replies) == 0 || f.done(q.ID) {
		add("leave", d.Leave)
	}
	return c
}

func (f *fieldSession) ringPipe(n int, verb string) bool {
	d := &f.secondToll.pier.knock
	delete(f.Marks, knockRetry)
	switch verb {
	case f.knockVerb(n, "clear"):
		delete(f.Marks, knockCall)
	case f.knockVerb(n, "listen"):
		value := 0
		for _, i := range f.knockCode(n) {
			value = value*10 + i + 1
		}
		played := f.Marks[knockCall]
		delete(f.Marks, knockCall)
		if played == value {
			if n == 0 {
				f.Marks[knockEcho] = f.knockMemory() + 1
			}
			return true
		}
		f.Marks[knockRetry] = 1
	default:
		for i := range d.Taps {
			if verb == f.knockVerb(n, strconv.Itoa(i)) {
				f.Marks[knockCall] = 10*f.Marks[knockCall] + i + 1
				break
			}
		}
	}
	return false
}

func (f *fieldSession) knockReply(site, verb string) {
	d := &f.secondToll.pier.knock
	q := d.Quest
	switch verb {
	case "leave":
		f.detourHost = ""
		return
	case "out", "back":
		landing := d.Road
		if verb == "out" {
			landing = d.Plans[f.knockPlan()].Landing
		}
		f.resetActions()
		f.warpInFormation(landing)
		f.Progress.Message = d.Plans[f.knockPlan()].Coda
		return
	}
	f.dirty = true
	n := f.progress(q)
	switch n {
	case 0, 1:
		if !f.ringPipe(n, verb) {
			return
		}
	case 2:
		if verb != f.knockVerb(n, strconv.Itoa(d.Roll.Correct)) {
			f.Marks[knockRetry] = 1
			return
		}
		delete(f.Marks, knockRetry)
	case 3:
		f.Marks[knockPlanKey] = 1
		if strings.HasSuffix(verb, ":1") {
			f.Marks[knockPlanKey] = 2
		}
	case 4:
		if verb == f.knockVerb(n, "1") {
			delete(f.Marks, knockPlanKey)
			f.Marks[q.Event]--
			return
		}
	}
	f.questItem(q.Event, 1)
	if n+1 == q.Goal {
		f.Progress.Message = q.ReturnNote
	} else {
		next := f.knockStep(n + 1)
		f.Progress.Message = next.Task
		if next.Site == site {
			return
		}
	}
	f.detourHost = ""
}
