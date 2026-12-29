package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	rotaBell    = "rota:bell"
	rotaDone    = "rota:done"
	rotaReady   = "rota:ready"
	rotaBreaks  = "rota:breaks"
	rotaAttempt = "rota:attempt"
)

type quayService struct {
	Benefit, Story, Prep, Finish, News string
	Gift, Perks                        []string
}
type quayRota struct {
	Quest                                                      questDef
	Site, Lead, Wait, Opening, Task, Board, Retry, Leave, Done string
	Breaks, Missed                                             []string
	Branches                                                   []quayService
}

func (f *fieldSession) initRota(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_relief.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.rota
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 1, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"quayrelief", b})
}
func (f *fieldSession) checkRota() error {
	d := &f.secondToll.pier.rota
	q := d.Quest
	if q.ID != "winter_relief" || q.Level != 9 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Branches) != 2 || len(d.Breaks) != 3 || len(d.Missed) != 3 || !strings.HasPrefix(d.Site, "toll_pier_") || f.place(d.Site).Kind != "toll" || slices.Contains([]string{q.Name, q.Description, q.ReturnNote, q.ReadyLine, q.Coda, d.Site, d.Lead, d.Wait, d.Opening, d.Task, d.Board, d.Retry, d.Leave, d.Done}, "") {
		return fmt.Errorf("incomplete quay rota")
	}
	for _, s := range d.Branches {
		if len(s.Gift) == 0 || len(s.Perks) != 3 || slices.Contains(s.Perks, "") || slices.Contains([]string{s.Benefit, s.Story, s.Prep, s.Finish, s.News}, "") {
			return fmt.Errorf("incomplete service counter")
		}
		for _, item := range s.Gift {
			if f.material(item).ID == "" {
				return fmt.Errorf("unknown wage %s", item)
			}
		}
	}
	return nil
}

type quayShift struct {
	bell, ready, done, breaks, premium int
}

func (f *fieldSession) quayShift() quayShift {
	return quayShift{f.Marks[rotaBell], f.Marks[rotaReady], f.Marks[rotaDone], f.Marks[rotaBreaks], f.Marks["side_payday:premium"]}
}
func (s quayShift) late() int {
	switch {
	case s.bell >= 3 && s.done < 2 || s.bell >= 6 && s.done < 4 || s.bell >= 8 && s.done < 6:
		return 1
	case s.bell >= 4 && s.breaks < 1:
		return 2
	case s.bell >= 7 && s.breaks < 2:
		return 3
	}
	return 0
}
func (s quayShift) batch() (int, int) {
	prep, finish := 2, 2
	if s.premium == 1 {
		prep = 3
	}
	if s.premium == 2 {
		finish = 3
	}
	return min(prep, 6-s.ready-s.done), min(finish, s.ready)
}

func (f *fieldSession) rotaService() *quayService {
	i := f.Marks["wage_service"] - 1
	if i < 0 || i >= 2 || f.Marks["side_payday:premium"] < 1 || f.Marks["side_payday:premium"] > 3 || !f.done("side_payday") {
		return nil
	}
	return &f.secondToll.pier.rota.Branches[i]
}
func (f *fieldSession) appendRota(book []questDef) []questDef {
	d := &f.secondToll.pier.rota
	q := d.Quest
	b := f.rotaService()
	if b == nil || (!f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.completedOrigin("sol") || f.activeLevel() < q.Level)) {
		return book
	}
	q.Benefit = b.Benefit
	q.Description += " " + b.Story
	q.To, q.Objective = d.Site, d.Task
	if f.done(q.ID) || f.progress(q) >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if f.Marks["accepted:"+q.ID] != 0 {
		s := f.quayShift()
		if late := s.late(); late > 0 {
			q.Objective = d.Missed[late-1]
		} else {
			q.Objective += " " + fmt.Sprintf(d.Board, s.bell+1, s.ready, s.done)
		}
	}
	return append(book, q)
}
func (f *fieldSession) rotaCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.rota
	q := d.Quest
	b := f.rotaService()
	c.Quest = q.Name
	switch {
	case b == nil || f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID):
		c.Question = d.Wait
	case f.done(q.ID):
		if f.near(f.place(d.Site)) && !f.inBattle() {
			counter := f.wageCounter(f.wageBranch())
			c.Quest, c.Question, c.Clue = counter.Quest, counter.Question, counter.Clue
			for _, a := range counter.Replies {
				add(a.ID, a.Label)
			}
			if len(c.Replies) > 0 {
				return c
			}
		}
	case f.progress(q) == q.Goal:
		c.Question, c.Clue = q.ReturnNote, d.Done
	default:
		s := f.quayShift()
		c.Clue = d.Opening + " " + b.Perks[s.premium-1]
		key := fmt.Sprintf("work:%d:%d:", f.Marks[rotaAttempt], s.bell)
		if late := s.late(); late > 0 {
			c.Question = d.Missed[late-1]
			add(key+"retry", d.Retry)
			return c
		}
		c.Question = fmt.Sprintf(d.Board, s.bell+1, s.ready, s.done)
		prep, finish := s.batch()
		if prep > 0 {
			add(key+"prep", fmt.Sprintf(b.Prep, prep))
		}
		if finish > 0 {
			add(key+"finish", fmt.Sprintf(b.Finish, finish))
		}
		if s.breaks < 2 {
			i := s.breaks
			if s.premium == 3 {
				i = 2
			}
			add(key+"break", d.Breaks[i])
		}
		return c
	}
	add("leave", d.Leave)
	return c
}
func (f *fieldSession) rotaReply(verb string) {
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	d := &f.secondToll.pier.rota
	if f.done(d.Quest.ID) {
		f.detourHost = ""
		f.buyWageService("reply:" + verb)
		return
	}
	s := f.quayShift()
	prep, finish := s.batch()
	switch {
	case strings.HasSuffix(verb, ":retry"):
		for _, id := range []string{rotaBell, rotaReady, rotaDone, rotaBreaks} {
			delete(f.Marks, id)
		}
		f.questItem(rotaAttempt, 1)
		return
	case strings.HasSuffix(verb, ":prep"):
		f.Marks[rotaReady] += prep
	case strings.HasSuffix(verb, ":finish"):
		f.Marks[rotaReady] -= finish
		f.Marks[rotaDone] += finish
	case strings.HasSuffix(verb, ":break"):
		f.Marks[rotaBreaks]++
		if s.premium == 3 {
			f.Marks[rotaBreaks] = 2
		}
	default:
		return
	}
	f.Marks[rotaBell]++
	f.dirty = true
	s = f.quayShift()
	if s.late() == 0 && s.done == 6 && s.breaks == 2 {
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Done
	}
}
