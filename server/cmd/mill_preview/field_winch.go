package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ropewalk struct {
	Areas  []fieldRect
	Quests []questDef
}

const (
	ropeBell   = "toll_pier_bell"
	ropePost   = "toll_pier_post"
	ropeDrum   = "toll_pier_drum"
	ropeActive = "ropewalk:active"
)

func (f *fieldSession) initRopewalk(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winch.json"))
	if err != nil {
		return err
	}
	w := &f.secondToll.walk
	if err = json.Unmarshal(b, w); err != nil {
		return err
	}
	if len(w.Quests) != 3 {
		return fmt.Errorf("expected three ropewalk jobs")
	}
	for i := range w.Quests {
		q := &w.Quests[i]
		q.Goal, q.Event, q.To = 1, "ropewalk:"+q.ID, ropeDrum
		if i == 0 {
			q.Goal, q.To = 2, ropeBell
		}
	}
	return f.mergeRealms(realmLayer{"ropewalk", b})
}

func (f *fieldSession) ropeCurrent() (questDef, int) {
	if f.tollAvailable() {
		for i, q := range f.secondToll.walk.Quests {
			if f.done(q.ID) {
				continue
			}
			if f.Marks["accepted:"+q.ID] == 0 || f.progress(q) >= q.Goal {
				break
			}
			return q, i
		}
	}
	return questDef{}, -1
}

func (f *fieldSession) ropeBook(book []questDef) []questDef {
	if !f.tollAvailable() {
		return book
	}
	for i, q := range f.secondToll.walk.Quests {
		if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if f.done(q.ID) || f.progress(q) >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else if i == 0 && f.progress(q) == 1 {
			q.To, q.Objective = ropePost, "Follow six echoes east to the sunken milepost by the water."
		}
		book = append(book, q)
		if !f.done(q.ID) {
			break
		}
	}
	return book
}

func (f *fieldSession) ropeCard(id string, c *councilCard, add func(string, string)) *councilCard {
	q, n := f.ropeCurrent()
	c.Quest = q.Name
	switch {
	case id == ropeBell && n == 0:
		c.Question = "A scrap of paper is wound around the clapper. Della has drawn six little circles and a pair of ears."
		add("sound", "Ring the bell")
	case id == ropePost && n == 0 && f.progress(q) == 1:
		c.Question = "Three pairs of iron studs show above the water. The sixth stud is still humming."
		add("trace", "Mark the sixth post")
	case id == ropePost && f.done(f.secondToll.walk.Quests[0].ID):
		c.Quest, c.Question = "Sixth mile", "You can feel the bell through the iron. West across the cut stands the ridge. The winch is northwest."
		add("listen", "Listen to the river")
	case id == ropeDrum && n > 0 && f.Marks[ropeActive] == 0:
		c.Question = q.Objective
		if n == 1 {
			add("bait", "Tie on a red tassel")
		} else {
			add("defend", "Wind the drum · elite")
		}
	default:
		return nil
	}
	return c
}

func (f *fieldSession) ropeReply(verb string) {
	q, n := f.ropeCurrent()
	f.detourHost = ""
	switch verb {
	case "sound":
		if f.progress(q) == 0 {
			f.questItem(q.Event, 1)
		}
		f.Progress.Message = "Six echoes from the east. Look for the iron cap beside the water."
	case "trace":
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
	case "listen":
		f.Progress.Message = "Della’s old school lies under the lilies."
	case "bait", "defend":
		if (verb == "bait" && n != 1) || (verb == "defend" && n != 2) || f.Marks[ropeActive] != 0 {
			return
		}
		f.Marks[ropeActive] = n
		for i := range f.Foes {
			e := &f.Foes[i]
			if !strings.HasPrefix(e.ID, "ropewalk_") || (e.ID == "ropewalk_caller") != (n == 1) {
				continue
			}
			e.disengage()
			e.point = f.world.Patrols[i].point
			e.Respawn, e.Returning, e.Chasing, e.Timer, e.Status = 0, false, true, 1.25, ""
			if n == 2 && e.Kind == "goblin" {
				e.Timer = 2.4
			}
		}
		f.Progress.Message = q.Objective
	}
	f.dirty = true
}

func (f *fieldSession) endRope(msg string) {
	delete(f.Marks, ropeActive)
	for i := range f.Foes {
		e := &f.Foes[i]
		if !strings.HasPrefix(e.ID, "ropewalk_") {
			continue
		}
		e.disengage()
		e.HP, e.Returning, e.Status = 0, false, ""
		if f.Target == e.ID {
			f.Target = ""
		}
	}
	if msg != "" {
		f.Progress.Message = msg
		f.dirty = true
	}
}

func (f *fieldSession) checkRopeDefense() {
	if f.Marks[ropeActive] == 0 {
		return
	}
	_, n := f.ropeCurrent()
	if n != f.Marks[ropeActive] || f.departed() || f.place(ropeDrum).dist(f.anchor()) > 10 {
		f.endRope("The cable went slack. Return to the winch to try again.")
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if strings.HasPrefix(e.ID, "ropewalk_") && e.HP > 0 && !e.Chasing {
			f.endRope("The cutters got away. Wind the drum to try again.")
			return
		}
	}
}

func (f *fieldSession) ropeStrike(e *foeState, center point, radius float64) bool {
	if e.ID == "ropewalk_caller" {
		f.endRope("Tassel escaped. Bait the winch again and interrupt Shrill call.")
		return true
	}
	if (e.ID == "ropewalk_left" || e.ID == "ropewalk_right") && f.place(ropeDrum).dist(center) <= radius {
		f.endRope("A hook cut the cable! Draw the strikes away from the winch or interrupt them.")
		return true
	}
	return false
}

func (f *fieldSession) ropeDefeat() {
	q, n := f.ropeCurrent()
	if n <= 0 || f.Marks[ropeActive] != n {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if strings.HasPrefix(e.ID, "ropewalk_") && e.HP > 0 {
			return
		}
	}
	f.questItem(q.Event, 1)
	f.endRope(q.ReturnNote)
}
