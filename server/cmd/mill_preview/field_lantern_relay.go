package main

import (
	"fmt"
	"slices"
)

const (
	relayQuest = "salt_relay"
	relayLine  = "relay:line"
	relayCrew  = "relay:crew"
	relayBench = soundPrefix + "west"
)

type lanternRelay struct {
	Quest                                                                    questDef
	Fork, Next, Open, Covered, Led, Guard, Back, Retry, Depot, Light, Missed string
	Tasks, Lines, Actions, Signals, Choices, Crews, Outcomes                 []string
}

func (r *lanternRelay) init(after questDef) error {
	q := &r.Quest
	if q.ID != relayQuest || q.Level != after.Level || q.NPC != after.NPC || q.XP <= 0 || q.Gold <= 0 ||
		slices.Contains([]string{q.Name, q.Description, q.ReturnNote, q.Benefit, r.Fork, r.Next, r.Open, r.Covered, r.Led, r.Guard, r.Back, r.Retry, r.Depot, r.Light, r.Missed}, "") {
		return fmt.Errorf("incomplete night boat relay")
	}
	for i, a := range [][]string{r.Tasks, r.Lines, r.Actions, r.Signals, r.Choices, r.Crews, r.Outcomes} {
		if len(a) != [...]int{6, 6, 3, 2, 2, 2, 2}[i] || slices.Contains(a, "") {
			return fmt.Errorf("invalid night boat relay section %d", i)
		}
	}
	q.After, q.Goal, q.Event = after.ID, 5, "lanternhook:"+q.ID
	return nil
}

func (f *fieldSession) relayStop() int {
	n := f.progress(f.secondToll.house.stores.Relay.Quest)
	if n == 0 {
		return 0
	}
	if n == 1 && f.Marks[relayLine] == 2 {
		return 3
	}
	if n >= 3 {
		return n + 1
	}
	return n
}

func (f *fieldSession) relayBook() questDef {
	r := &f.secondToll.house.stores.Relay
	q := r.Quest
	if f.done(q.ID) || f.progress(q) >= q.Goal {
		q.NPC = f.secondToll.sound.Jobs[0].Quest.NPC
		q.To, q.Objective = q.NPC, q.ReturnNote
		if k := f.Marks[relayCrew]; k > 0 && k <= len(r.Outcomes) {
			q.ReadyLine, q.Coda = r.Outcomes[k-1], r.Outcomes[k-1]
		}
		return q
	}
	i := f.relayStop()
	q.To = [...]string{housePrefix + "pyre", housePrefix + "fork", housePrefix + "oar", soundPrefix + "shelf", soundPrefix + "mast", relayBench}[i]
	q.Objective = r.Tasks[i]
	if i == 3 && !f.saltGuardAlive(soundMoth) {
		q.Objective = r.Led
	}
	if i == 4 {
		q.Objective += " " + r.Signals[f.relaySignal()]
	}
	return q
}

func (f *fieldSession) relaySignal() int {
	if f.Marks[houseShift] == 1 {
		return 1
	}
	return 0
}

func (f *fieldSession) needDayWatch() bool {
	return !f.done("salt_cove") && f.progress(f.secondToll.sound.Jobs[2].Quest) == 0 && f.Marks[coveStage] == 0
}

func (f *fieldSession) relayCard(site fieldSite, c *councilCard, add func(string, string), ordinary *councilCard) *councilCard {
	if !f.done(skiffQuest) {
		return ordinary
	}
	d := &f.secondToll.house.stores
	r := &d.Relay
	if f.done(relayQuest) {
		k := f.Marks[storePick]
		if site.ID != relayBench || ordinary != nil || f.Marks[relayCrew] != 2 || k < 1 || k > len(d.Shares) {
			return ordinary
		}
		c.Quest, c.Question, c.Clue = r.Quest.Name, site.Name, r.Depot
		s := d.Shares[k-1]
		if f.Marks[storeTaken] >= f.provisionDay() {
			c.Clue = d.Empty
		} else {
			add("relay:take", s.Take)
		}
		add("relay:leave", d.Leave)
		return c
	}
	if f.Marks["accepted:"+relayQuest] == 0 || f.progress(r.Quest) >= r.Quest.Goal || f.relayBook().To != site.ID {
		return ordinary
	}
	i := f.relayStop()
	c.Quest, c.Question, c.Clue = r.Quest.Name, site.Name, r.Lines[i]
	switch i {
	case 0:
		add("relay:covered", r.Covered)
		add("relay:open", r.Open)
	case 1, 2:
		add("relay:lash", r.Actions[i-1])
	case 3:
		if f.saltGuardAlive(soundMoth) {
			c.Clue = r.Guard
			add("relay:back", r.Back)
		} else {
			add("relay:clear", r.Actions[2])
		}
	case 4:
		c.Clue += " " + r.Signals[f.relaySignal()]
		add("relay:red", r.Choices[0])
		add("relay:white", r.Choices[1])
	case 5:
		if f.needDayWatch() {
			add("relay:watch", r.Crews[0])
		} else {
			c.Clue = r.Missed
		}
		add("relay:depot", r.Crews[1])
	}
	return c
}

func (f *fieldSession) relayReply(site, verb string) {
	f.detourHost = ""
	if !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	allowed := false
	f.relayCard(f.place(site), &councilCard{}, func(id, _ string) {
		if id == verb {
			allowed = true
		}
	}, nil)
	if !allowed {
		return
	}
	r := &f.secondToll.house.stores.Relay
	delta := 1
	switch verb {
	case "relay:take":
		f.storeReply(site, "stores:take")
		return
	case "relay:leave":
		return
	case "relay:covered", "relay:back":
		f.Marks[relayLine] = 1
		if verb == "relay:back" {
			delta = 0
		}
	case "relay:open":
		f.Marks[relayLine] = 2
	case "relay:clear":
		delta = 2
	case "relay:red", "relay:white":
		if (verb == "relay:red") != (f.relaySignal() == 0) {
			f.Progress.Message = r.Retry
			f.detourHost = site
			return
		}
	case "relay:watch":
		f.Marks[relayCrew] = 1
	case "relay:depot":
		f.Marks[relayCrew] = 2
	}
	f.questItem(r.Quest.Event, delta)
	f.Progress.Message = f.relayBook().Objective
}
