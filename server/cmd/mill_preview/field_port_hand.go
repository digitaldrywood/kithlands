package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	portQuest  = "salt_port_hand"
	portBell   = "port:bell"
	portFinish = "port:finish"
	portLoan   = 1
	portMelt   = 2
)

type portHand struct {
	Quest                                                                                                                        questDef
	Steps                                                                                                                        []riverStep
	Slot, Trade, Metal, Fish                                                                                                     string
	Rank, Fee, Saving                                                                                                            int
	Lead, Mother, Locker, Guard, Dodge, Short, Stand, Press, Cast, Pay, Hold, Forged, Loan, Melt, Exchange, Service, Catch, Sold string
	Readings                                                                                                                     []string
}

func (f *fieldSession) checkPortHand() error {
	d := &f.secondToll.sound.Port
	q := d.Quest
	food := f.secondToll.sound.Press.Relief
	if q.ID != portQuest || q.NPC != f.secondToll.sound.Press.Quest.NPC || q.Level != 14 || q.XP <= 0 || q.Gold < 0 || q.Quality != 3 ||
		d.Rank < 1 || !f.knownTrade(d.Trade) || d.Fee <= d.Saving || d.Saving <= 0 || f.material(d.Metal).ID == "" || f.material(d.Fish).ID == "" || f.material(d.Fish).Value < food.Portions*f.material(food.Food).Value ||
		len(d.Steps) != 7 || len(d.Readings) != 2 || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Lead, d.Mother, d.Locker, d.Guard, d.Dodge, d.Short, d.Stand, d.Press, d.Cast, d.Pay, d.Hold, d.Forged, d.Loan, d.Melt, d.Exchange, d.Service, d.Catch, d.Sold, d.Readings[0], d.Readings[1]}, "") {
		return fmt.Errorf("invalid port hand commission")
	}
	sites := []string{soundPrefix + "gate", worksPrefix + "shutter", soundPrefix + "west", soundPrefix + "east", soundPrefix + "wheel", soundPrefix + "hook", divePrefix + "die"}
	for i, s := range d.Steps {
		if s.Site != sites[i] || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != [...]int{1, 1, 1, 1, 2, 2, 0}[i] || slices.Contains(s.Choices, "") || i == 4 && s.Retry == "" {
			return fmt.Errorf("invalid port hand step %d", i)
		}
	}
	return f.registerSaltFitting(q, d.Slot, "ring_2")
}

func (f *fieldSession) portStage() int {
	if f.Marks["accepted:"+portQuest] == 0 || f.done(portQuest) || !f.done("salt_press") {
		return -1
	}
	return f.progress(f.secondToll.sound.Port.Quest)
}

func (f *fieldSession) portBearing() int {
	if n := f.portStage(); n == 2 || n == 3 {
		return n - 1
	}
	return 0
}

func (f *fieldSession) portKnocks() int {
	return (int(uint64(f.Seed)>>4) + f.Marks[soundRig]) & 1
}

func (f *fieldSession) portBook(book []questDef) []questDef {
	d := &f.secondToll.sound.Port
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.ReadyLine = d.Melt
		if f.Marks[portBell] == portLoan {
			q.ReadyLine = d.Loan
		}
		q.Coda = q.ReadyLine
	} else {
		s := d.Steps[n]
		q.To, q.Objective = s.Site, s.Task
		switch n {
		case 2, 3:
			if v := f.bearingState(); v != nil && f.near(f.place(s.Site)) {
				q.Objective = v.Hint
			}
		case 5:
			if !f.saltGuardAlive(soundTax) {
				q.Objective = d.Locker
			}
		case 6:
			if f.count(f.secondToll.sound.Prize) == 0 {
				q.Objective = d.Short
			}
		}
	}
	return append(book, q)
}

func (f *fieldSession) portMaterial(id string) bool {
	return f.count(id) > f.ingredientClaims().needed(id)
}

func (f *fieldSession) portCard(site fieldSite, c *councilCard, add func(string, string), base *councilCard) *councilCard {
	d := &f.secondToll.sound.Port
	if f.done(portQuest) && f.Marks[portBell] == portLoan && site.ID == d.Steps[0].Site {
		c.Quest, c.Question, c.Clue = d.Quest.Name, site.Name, d.Service
		if f.portMaterial(d.Fish) {
			add("port:fish", d.Exchange)
		} else {
			c.Clue += " " + d.Catch
		}
		return c
	}
	n := f.portStage()
	if n < 0 || n >= len(d.Steps) || d.Steps[n].Site != site.ID {
		return base
	}
	s := d.Steps[n]
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	choice := func(i int) { add(fmt.Sprintf("port:%d:%d", n, i), s.Choices[i]) }
	switch n {
	case 0:
		if f.pressIndex() == 1 {
			c.Clue = d.Mother
		}
	case 1:
		if f.saltGuardAlive("works_gleam") {
			c.Clue = d.Guard
			add("port:leave", d.Hold)
			return c
		}
	case 2, 3:
		v := f.bearingState()
		if v == nil || !v.Aligned {
			if v != nil {
				c.Question = v.Hint
			}
			add("port:leave", d.Stand)
			return c
		}
		if n == 3 {
			c.Clue = d.Readings[f.portKnocks()]
		}
	case 4:
		c.Clue += " " + d.Readings[f.portKnocks()]
		choice(1)
	case 5:
		if f.saltGuardAlive(soundTax) {
			c.Clue = d.Dodge
			add("port:leave", d.Hold)
			return c
		}
		c.Question = d.Locker
		choice(1)
	case 6:
		fee := d.Fee
		if f.Marks[portBell] == portMelt {
			fee -= d.Saving
		}
		c.Clue = fmt.Sprintf(d.Press, fee)
		if !f.portMaterial(f.secondToll.sound.Prize) {
			c.Clue = d.Short
		} else if f.near(site) {
			if f.tradeLevel(d.Trade) >= d.Rank && (f.Marks[portBell] == portMelt || f.portMaterial(d.Metal)) {
				label := d.Cast
				if f.Marks[portBell] == portMelt {
					label = d.Forged
				}
				add("port:hammer", label)
			}
			if f.Gold >= fee {
				add("port:pay", fmt.Sprintf(d.Pay, fee))
			}
		}
		add("port:leave", d.Hold)
		return c
	}
	choice(0)
	return c
}

func (f *fieldSession) portReply(site, verb string) {
	f.detourHost = ""
	if verb == "port:leave" || !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	d := &f.secondToll.sound.Port
	if verb == "port:fish" {
		if f.done(portQuest) && f.Marks[portBell] == portLoan && site == d.Steps[0].Site && f.portMaterial(d.Fish) && f.take(d.Fish, 1) {
			r := f.secondToll.sound.Press.Relief
			f.give(r.Food, r.Portions)
			f.Progress.Message = d.Sold
		}
		return
	}
	n := f.portStage()
	if n < 0 || n >= len(d.Steps) || d.Steps[n].Site != site {
		return
	}
	s := d.Steps[n]
	if n == 6 {
		fee := d.Fee
		if f.Marks[portBell] == portMelt {
			fee -= d.Saving
		}
		gem := f.secondToll.sound.Prize
		if !f.portMaterial(gem) {
			return
		}
		switch verb {
		case "port:hammer":
			if f.tradeLevel(d.Trade) < d.Rank {
				return
			}
			if f.Marks[portBell] != portMelt && (!f.portMaterial(d.Metal) || !f.take(d.Metal, 1)) {
				return
			}
			f.gainTrade(d.Trade, 1)
			f.Marks[portFinish] = 1
		case "port:pay":
			if f.Gold < fee {
				return
			}
			f.Gold -= fee
			f.Marks[portFinish] = 2
		default:
			return
		}
		f.take(gem, 1)
	} else {
		i := 0
		if strings.HasSuffix(verb, ":1") {
			i = 1
		}
		if i >= len(s.Choices) || verb != fmt.Sprintf("port:%d:%d", n, i) {
			return
		}
		switch n {
		case 1:
			if f.saltGuardAlive("works_gleam") {
				return
			}
		case 2, 3:
			if v := f.bearingState(); v == nil || !v.Aligned {
				return
			}
		case 4:
			if i != f.portKnocks() {
				f.Progress.Message = s.Retry
				return
			}
		case 5:
			if f.saltGuardAlive(soundTax) {
				return
			}
			f.Marks[portBell] = i + 1
		}
	}
	f.questItem(d.Quest.Event, 1)
	if n == 6 {
		f.Progress.Message = d.Quest.ReturnNote
	} else {
		f.Progress.Message = d.Steps[n+1].Task
	}
}
