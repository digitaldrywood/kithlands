package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type watchShiftDef struct {
	Crossing         watchCrossing
	Home             string `json:"watch_shift"`
	Host, Profession string
	Quests           []shiftQuest
}

type watchPose struct {
	point
	Yaw   float64 `json:"yaw"`
	Stage string  `json:"stage"`
}

type watchScreen struct {
	Barge     int    `json:"barge,omitempty"`
	Ruling    int    `json:"ruling,omitempty"`
	Shuttered bool   `json:"shuttered,omitempty"`
	Signal    string `json:"signal,omitempty"`
	Runner    *point `json:"runner,omitempty"`
	Crew      string `json:"crew,omitempty"`
	watchPose
	Fen point `json:"fen"`
}

type watchScreenDef struct {
	Watchman string
	Post     point
	Parked   watchPose
	start    point
}

type shiftQuest struct {
	Invitation, Account                        string
	Payouts                                    []watchPayout
	Shutter                                    bool
	Screen                                     *watchScreenDef
	ID, Name, Hook, Goal, Finish, Reward, Item string
	Level, XP, Quantity                        int
	Steps                                      []shiftStep
}

type shiftStep struct {
	Proof                                       *shiftStep
	Signal                                      string
	Runner                                      *point
	Screen                                      *watchPose
	Site, Task, Line, Shortcut, Hint, Bat, Note string
	Choices                                     []string
	Correct                                     int
}

func (f *fieldSession) initWatchShift(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_watch_shift.json"))
	if err != nil {
		return err
	}
	w := &f.watchShift
	if err = json.Unmarshal(data, w); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"watch_shift", data}); err != nil {
		return err
	}
	if f.story(w.Home).ID == "" || f.place(w.Host).Kind != "shift" || len(w.Quests) == 0 {
		return fmt.Errorf("invalid watch shift host")
	}
	seen := map[string]bool{}
	for _, q := range w.Quests {
		if !strings.HasPrefix(q.ID, "shift_") || seen[q.ID] || q.Level < 1 || q.XP < 1 || len(q.Steps) == 0 || q.Name == "" || q.Hook == "" || q.Finish == "" || q.Goal == "" || q.Reward == "" && q.Item == "" || (q.Item != "") != (q.Quantity > 0) {
			return fmt.Errorf("invalid watch quest %q", q.ID)
		}
		seen[q.ID] = true
		if screen := q.Screen; screen != nil {
			host := f.place(screen.Watchman)
			if host.Kind != "shift" || host.Prop != "npc" || screen.Parked.Stage != "parked" || screen.Post.dist(host.point) < 1 {
				return fmt.Errorf("invalid watch screen for %q", q.ID)
			}
			screen.start = host.point
		}
		for n, s := range q.Steps {
			if f.place(s.Site).Kind != "shift" || s.Task == "" {
				return fmt.Errorf("invalid watch site %q", s.Site)
			}
			if p := s.Proof; p != nil && (f.place(p.Site).Kind != "shift" || p.Site == s.Site || p.Task == "" || p.Line == "" || p.Hint == "" || len(p.Choices) < 2 || p.Correct < 0 || p.Correct >= len(p.Choices) || p.Proof != nil || p.Bat != "" || s.Bat != "") {
				return fmt.Errorf("invalid watch evidence %s step %d", q.ID, n)
			}
			if s.Bat != "" {
				found := false
				for _, p := range f.world.Patrols {
					if p.ID == s.Bat {
						found = true
						break
					}
				}
				if q.Screen != nil && (s.Screen == nil || s.Screen.Stage == "" || s.Site != q.Screen.Watchman) {
					return fmt.Errorf("missing screen placement for %q", s.Bat)
				}
				if !found || !strings.HasPrefix(s.Bat, "shift_bat_") || seen[s.Bat] {
					return fmt.Errorf("invalid watch patrol %q", s.Bat)
				}
				seen[s.Bat] = true
			} else if s.Correct < 0 || s.Correct >= len(s.Choices) || s.Line == "" || len(s.Choices) > 1 && s.Hint == "" {
				return fmt.Errorf("invalid watch dialogue %s step %d", q.ID, n)
			}
		}
	}
	return f.validateWatchReturn()
}

func (f *fieldSession) watchScreen() *watchScreen {
	if f.errandID() != f.watchShift.Home {
		if r, b := f.paidRuling(), f.bargeStage(); (r > 0 || b > 0 || f.Marks["toll:walking"] > 0) && f.tollAvailable() {
			s := &watchScreen{Ruling: r, Barge: b}
			if f.Marks["toll:walking"] > 0 {
				p := f.witnessPosition()
				s.Runner = &p
			}
			return s
		}
		return nil
	}
	for i := range f.watchShift.Quests {
		q := &f.watchShift.Quests[i]
		screen := q.Screen
		if screen == nil {
			continue
		}
		if f.done(q.ID) {
			returned := watchScreen{watchPose: screen.Parked, Fen: screen.Post}
			returned.Stage = "returned"
			f.watchReturnView(&returned)
			return &returned
		}
		if f.Marks["accepted:"+q.ID] == 0 {
			return nil
		}
		active := watchScreen{watchPose: screen.Parked, Fen: screen.start}
		for n := min(f.Marks["work:"+q.ID], len(q.Steps)-1); n >= 0; n-- {
			if pose := q.Steps[n].Screen; pose != nil {
				active.watchPose = *pose
				break
			}
		}
		return &active
	}
	return nil
}

func (f *fieldSession) watchCurrent() (*shiftQuest, int) {
	if f.errandID() != f.watchShift.Home {
		return nil, 0
	}
	for i := range f.watchShift.Quests {
		q := &f.watchShift.Quests[i]
		if !f.done(q.ID) {
			return q, min(len(q.Steps), max(0, f.Marks["work:"+q.ID]))
		}
	}
	return nil, 0
}

func (f *fieldSession) watchStep(q *shiftQuest, n int) shiftStep {
	if f.Marks["accepted:"+q.ID] == 0 {
		return shiftStep{Site: f.watchShift.Host, Task: "Talk to " + f.place(f.watchShift.Host).Name, Line: q.Hook, Choices: []string{"Accept quest"}}
	}
	if n == len(q.Steps) {
		choices := []string{"Complete quest"}
		if len(q.Payouts) > 0 {
			choices = nil
			for _, p := range q.Payouts {
				choices = append(choices, p.Label)
			}
		}
		return shiftStep{Site: f.watchShift.Host, Task: "Return to " + f.place(f.watchShift.Host).Name, Line: q.Finish, Note: q.Account, Choices: choices}
	}
	s := q.Steps[n]
	if s.Proof != nil && f.Marks["proof:"+q.ID] > 0 {
		return *s.Proof
	}
	if s.Shortcut != "" && (f.hero(f.Lineup[f.Leader]).Passive.Profession == f.watchShift.Profession || f.tradeXP(f.watchShift.Profession) > 0) {
		s.Site = f.watchShift.Host
		s.Task = "Date the cords with " + f.watchShift.Profession + " or River calendar"
		s.Line = s.Shortcut
	}
	return s
}

func (f *fieldSession) watchOption(site fieldSite) (option, bool) {
	if dest, crew := f.watchLanding(site.ID); crew != nil {
		return option{ID: site.ID, Label: crew.Name + " · Cross to " + dest.Name}, true
	}
	q, n := f.watchCurrent()
	if site.ID == f.watchShift.Host && f.errandID() == f.watchShift.Home && (q != nil || f.watchCrew() != nil) {
		return option{ID: site.ID, Label: "Talk to " + site.Name}, true
	}
	if q == nil {
		return option{}, false
	}
	step := f.watchStep(q, n)
	return option{ID: site.ID, Label: step.Task}, site.ID == step.Site && step.Bat == ""
}

func (f *fieldSession) visitWatch(site fieldSite) {
	if _, ok := f.watchOption(site); !ok || f.inBattle() || !f.near(site) {
		return
	}
	f.detourHost = site.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) watchLoot(q *shiftQuest) string {
	if paid, ok := f.PaidQuests[q.ID]; ok && f.done(q.ID) {
		return paid.Loot
	}
	if q.Item == "" {
		return q.Reward
	}
	return fmt.Sprintf("%s ×%d", f.material(q.Item).Name, q.Quantity)
}

func (s shiftStep) withNote(text string) string {
	if s.Note == "" {
		return text
	}
	return text + "\n" + s.Note
}

func (f *fieldSession) watchCard() *councilCard {
	site := f.place(f.detourHost)
	if _, ok := f.watchOption(site); !ok || f.inBattle() || !f.near(site) {
		return nil
	}
	if dest, crew := f.watchLanding(site.ID); crew != nil {
		return f.ferryWatchCard(site, dest, crew)
	}
	q, n := f.watchCurrent()
	if q == nil {
		crew := f.watchCrew()
		return &councilCard{Name: site.Name, HeroID: f.watchShift.Home, Quest: crew.Name, Clue: crew.Line, Question: f.watchShift.Crossing.Directions, Replies: []answer{}}
	}
	step := f.watchStep(q, n)
	c := &councilCard{Name: site.Name, HeroID: f.watchShift.Home, Quest: q.Name, Clue: step.withNote(step.Line), Question: step.Task, Reward: f.journalPrize(q.Level, q.XP, 0, f.watchLoot(q)), Replies: []answer{}}
	accepted := f.Marks["accepted:"+q.ID] > 0
	if !accepted {
		c.Question = q.Goal
		if f.activeLevel() < q.Level {
			c.Question = fmt.Sprintf("Requires level %d • %s", q.Level, q.Goal)
			return c
		}
	} else if step.Site != site.ID {
		c.Clue = step.withNote(q.Goal)
		return c
	} else if n == len(q.Steps) && f.bagFull(companyBag) {
		for _, p := range q.Payouts {
			if p.Slot != "" {
				c.Question = "Company bag full. Make room for the belt or choose the ore."
			}
		}
	} else if f.Marks["retry:"+q.ID] > 0 {
		c.Question = step.Hint
	}
	stage := q.ID
	if f.Marks["proof:"+q.ID] > 0 {
		stage += ":proof"
	}
	for i, label := range step.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("shift:%s:%t:%d:%d", stage, accepted, n, i), Label: label})
	}
	return c
}

func (f *fieldSession) watchReply(c *councilCard, action string) {
	if c == nil {
		return
	}
	selected := -1
	for i, r := range c.Replies {
		if "reply:"+r.ID == action {
			selected = i
			break
		}
	}
	if selected < 0 {
		return
	}
	if dest, crew := f.watchLanding(f.detourHost); crew != nil && action == "reply:shift:cross:"+f.detourHost {
		f.resetActions()
		f.warpInFormation(dest.point)
		f.Progress.Message = crew.Name + " · Arrived at " + dest.Name
		return
	}
	q, n := f.watchCurrent()
	if q == nil || c.Quest != q.Name {
		return
	}
	step := f.watchStep(q, n)
	if n < len(q.Steps) && selected != step.Correct {
		if step.Proof != nil && f.Marks["retry:"+q.ID] == 0 {
			f.questItem("proof:"+q.ID, 1)
			f.detourHost = ""
			f.Progress.Message = step.Proof.Task
			return
		}
		f.questItem("retry:"+q.ID, 1)
		f.Progress.Message = step.Hint
		return
	}
	if n < len(q.Steps) && q.Steps[n].Proof != nil && f.Marks["proof:"+q.ID] > 0 {
		delete(f.Marks, "proof:"+q.ID)
		delete(f.Marks, "retry:"+q.ID)
		f.questItem("retry:"+q.ID, 1)
		f.detourHost = ""
		f.Progress.Message = q.Steps[n].Task
		return
	}
	delete(f.Marks, "retry:"+q.ID)
	switch {
	case f.Marks["accepted:"+q.ID] == 0:
		f.questItem("accepted:"+q.ID, 1)
	case n == len(q.Steps):
		loot, gear, ok := f.watchPayout(q, selected)
		if !ok {
			return
		}
		f.questItem("done:"+q.ID, 1)
		if f.Pinned == q.ID {
			f.Pinned = ""
		}
		xp, training := f.awardQuestXP(q.Level, q.XP)
		f.questReceipt(q.ID, q.Name, xp, 0, loot, training, gear)
		f.Progress.Message = q.Name + " • " + f.PaidQuests[q.ID].summary()
		f.detourHost = ""
		return
	default:
		f.questItem("work:"+q.ID, 1)
		n++
	}
	next := f.watchStep(q, n)
	f.Progress.Message = next.Task
	if n == len(q.Steps) && q.Account != "" {
		f.Progress.Message = q.Account + " · " + next.Task
	}
	if next.Bat != "" || next.Site != f.detourHost {
		f.detourHost = ""
	}
	if next.Bat != "" {
		f.prepareWatchBats()
	}
}

func (f *fieldSession) watchBatActive(id string) bool {
	q, n := f.watchCurrent()
	return q != nil && n < len(q.Steps) && f.Marks["accepted:"+q.ID] > 0 && q.Steps[n].Bat == id
}

func (f *fieldSession) prepareWatchBats() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if !strings.HasPrefix(e.ID, "shift_bat_") {
			continue
		}
		if !f.watchBatActive(e.ID) {
			e.HP = 0
			e.Chasing = false
			continue
		}
		if e.HP == 0 {
			e.disengage()
			e.point = f.world.Patrols[i].point
			e.Returning = false
			e.Status = ""
			e.Respawn = 0
		}
	}
}

func (f *fieldSession) watchKill(e *foeState) {
	if !strings.HasPrefix(e.ID, "shift_bat_") || !f.watchBatActive(e.ID) {
		return
	}
	q, n := f.watchCurrent()
	f.questItem("work:"+q.ID, 1)
	f.Progress.Message = f.watchStep(q, n+1).Task
}

func (f *fieldSession) watchFrame(frame *fieldFrame) {
	if f.errandID() != f.watchShift.Home {
		return
	}
	for i := range f.watchShift.Quests {
		q := &f.watchShift.Quests[i]
		row := journalEntry{Local: true, Region: f.almanac.Places[f.watchShift.Home].Name, Level: q.Level, ID: q.ID, Name: q.Name, Reward: f.journalPrize(q.Level, q.XP, 0, f.watchLoot(q)), Done: f.done(q.ID)}
		if i > 0 {
			row.Previous = f.watchShift.Quests[i-1].ID
		}
		if row.Done {
			row.Progress = "Complete"
			row.Description = q.Finish
			if crew := f.watchCrew(); q.ID == f.watchShift.Crossing.Quest && crew != nil {
				row.Description = crew.Line + "\n" + f.watchShift.Crossing.Directions
			}
			frame.Quests = append(frame.Quests, row)
			continue
		}
		_, n := f.watchCurrent()
		s := f.watchStep(q, n)
		row.Offer = f.Marks["accepted:"+q.ID] == 0
		row.Ready = !row.Offer && n == len(q.Steps)
		row.Progress = fmt.Sprintf("%d / %d", n, len(q.Steps))
		row.Description = s.withNote(q.Goal)
		row.Label = s.Task
		row.Objective = s.Task
		if name := f.place(s.Site).Name; !strings.Contains(s.Task, name) {
			row.Objective += " · " + name
		}
		row.Action = "use:" + s.Site
		if row.Offer {
			row.Description = q.Hook + "\n" + q.Goal
		}
		if row.Ready {
			row.TurnIn = f.place(s.Site).Name
			row.TurnInPlace = f.place(s.Site).Name
		}
		frame.Quests = append(frame.Quests, row)
		break
	}
}
