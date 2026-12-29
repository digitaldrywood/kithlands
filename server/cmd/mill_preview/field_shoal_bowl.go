package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	bowlQuest = "shoal_bowl"
	bowlRun   = "bowl:run"
	bowlRetry = "bowl:retry"
)

type bowlClue struct {
	Site, Task, Scene, Mark, Holder string
}
type bowlRunOrder struct {
	Site, Choice, Ending, Offer, Receipt string
	Price                                int
	Goods                                map[string]int
}
type supperRun struct {
	Quest                                                                     questDef
	CoalLead, BankLead, Ready, Board                                          string
	Orchard, Bank                                                             [2]bowlClue
	Trace, Remember, Compare, Match, Wrong, Choose, Terms, Leave, Close, Poor string
	Orders                                                                    [2]bowlRunOrder
}

func (f *fieldSession) initSupperRun(dir string) error {
	var data struct{ Bowl supperRun }
	if err := f.loadLocalJobs(dir, "shoal_bowl", "shoalbowl", &data); err != nil {
		return err
	}
	d := &data.Bowl
	d.Quest.Event, d.Quest.Goal = "tidal:"+bowlQuest, 4
	f.secondToll.shoals.bowl = d
	return nil
}

func (f *fieldSession) checkSupperRun() error {
	d := f.secondToll.shoals.bowl
	if d == nil {
		return nil
	}
	q := d.Quest
	if q.ID != bowlQuest || q.NPC != "salt_clerk" || q.After != "shoal_shelter" || q.Level != 16 || q.Gold != 0 || q.XP != 0 || f.place(d.Board).Kind != "toll" || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReadyLine, q.ReturnNote, q.Objective, d.CoalLead, d.BankLead, d.Ready, d.Trace, d.Remember, d.Compare, d.Match, d.Wrong, d.Choose, d.Terms, d.Leave, d.Close, d.Poor}, "") {
		return fmt.Errorf("invalid supper run")
	}
	for _, pair := range [][2]bowlClue{d.Orchard, d.Bank} {
		if pair[0].Site == pair[1].Site || pair[0].Mark == pair[1].Mark {
			return fmt.Errorf("duplicate bowl clue")
		}
		for _, cl := range pair {
			if f.place(cl.Site).Kind != "toll" || slices.Contains([]string{cl.Task, cl.Scene, cl.Mark, cl.Holder}, "") {
				return fmt.Errorf("invalid bowl clue at %s", cl.Site)
			}
		}
	}
	for _, o := range d.Orders {
		if f.place(o.Site).Kind != "toll" || slices.Contains([]string{o.Choice, o.Ending, o.Offer, o.Receipt}, "") || len(o.Goods) == 0 {
			return fmt.Errorf("missing service at %s", o.Site)
		}
		value := 0
		for id, n := range o.Goods {
			item := f.material(id)
			if n < 1 || !slices.Contains([]string{"Drink", "Eat"}, item.Use) {
				return fmt.Errorf("invalid exchange item %s", id)
			}
			bid := item.Value
			for merchant := range f.economy.Exchange.Markets {
				bid = max(bid, f.localBid(item, merchant))
			}
			value += n * bid
		}
		if value >= o.Price {
			return fmt.Errorf("resale at %s", o.Site)
		}
	}
	return nil
}

func (f *fieldSession) supperLead(orchard bool) string {
	d := f.secondToll.shoals.bowl
	if d == nil || f.done(bowlQuest) || f.Marks["accepted:"+bowlQuest] != 0 {
		return ""
	}
	if orchard && !f.done(d.Quest.After) {
		return " " + d.CoalLead
	}
	if !orchard && !f.done("coal_water") {
		return " " + d.BankLead
	}
	return " " + d.Ready
}

func (f *fieldSession) bowlClues() [2]bowlClue {
	d := f.secondToll.shoals.bowl
	return [2]bowlClue{d.Orchard[f.shoalIndex(coalWater)], d.Bank[f.shoalIndex(shoalFreight)]}
}

func (f *fieldSession) bowlBook(book []questDef) []questDef {
	d := f.secondToll.shoals.bowl
	if d == nil || !f.done(d.Quest.After) || !f.done("coal_water") {
		return book
	}
	q := d.Quest
	if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	clues := f.bowlClues()
	switch n := f.progress(q); {
	case n >= q.Goal || f.done(q.ID):
		q.Coda = d.Orders[f.shoalIndex(bowlRun)].Ending
		q.ReadyLine += " " + q.Coda
		q.To, q.Objective = q.NPC, q.ReturnNote
	case n >= 2:
		q.To, q.Objective = d.Board, d.Compare
		if n == 3 {
			q.Objective = d.Choose
		}
	case n == 1:
		found := 0
		if f.Marks["bowl:"+clues[1].Site] > 0 {
			found = 1
		}
		q.To, q.Objective = clues[1-found].Site, clues[1-found].Task
		q.Description += " " + fmt.Sprintf(d.Remember, clues[found].Mark)
	default:
		q.To = clues[0].Site
		if f.inShoals(f.anchor()) {
			q.To = clues[1].Site
		}
		q.Objective += " " + clues[0].Task + " " + clues[1].Task
	}
	return append(book, q)
}

func (f *fieldSession) bowlCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.shoals.bowl
	if d == nil {
		return false
	}
	if f.done(bowlQuest) {
		if f.Marks[bowlRun] == 0 || (site != d.Orders[0].Site && site != d.Orders[1].Site) {
			return false
		}
		o := d.Orders[f.shoalIndex(bowlRun)]
		c.Quest, c.Question, c.Clue = d.Quest.Name, c.Name, o.Ending
		if site == o.Site {
			if f.Gold >= o.Price {
				add(fmt.Sprintf("bowl:buy:%d", f.Gold), o.Offer)
			} else {
				c.Clue += " " + fmt.Sprintf(d.Poor, o.Price)
			}
		}
		add("bowl:leave", d.Close)
		return true
	}
	if f.Marks["accepted:"+bowlQuest] == 0 {
		return false
	}
	n := f.progress(d.Quest)
	clues := f.bowlClues()
	switch {
	case n < 2:
		for _, cl := range clues {
			if site == cl.Site && f.Marks["bowl:"+site] == 0 {
				c.Quest, c.Question, c.Clue = d.Quest.Name, cl.Task, cl.Scene
				add("bowl:trace", d.Trace)
				return true
			}
		}
		return false
	case n == 2 && site == d.Board:
		c.Quest, c.Question = d.Quest.Name, d.Match
		c.Clue = fmt.Sprintf(d.Remember, clues[0].Mark+" · "+clues[1].Mark)
		if f.Marks[bowlRetry] > 0 {
			c.Clue = d.Wrong + " " + c.Clue
		}
		for i := range 4 {
			add(fmt.Sprintf("bowl:match:%d", i), d.Orchard[i/2].Holder+" · "+d.Bank[i%2].Holder)
		}
	case n == 3 && site == d.Board:
		c.Quest, c.Question, c.Clue = d.Quest.Name, d.Choose, d.Terms
		for i, o := range d.Orders {
			add(fmt.Sprintf("bowl:run:%d", i+1), o.Choice)
		}
		add("bowl:leave", d.Leave)
	default:
		return false
	}
	return true
}

func (f *fieldSession) bowlReply(site, verb string) {
	d := f.secondToll.shoals.bowl
	if d == nil || verb == "bowl:leave" {
		return
	}
	if f.done(bowlQuest) {
		o := d.Orders[f.shoalIndex(bowlRun)]
		if f.Marks[bowlRun] == 0 || site != o.Site || f.Gold < o.Price || verb != fmt.Sprintf("bowl:buy:%d", f.Gold) {
			return
		}
		f.Gold -= o.Price
		for id, n := range o.Goods {
			f.give(id, n)
		}
		f.Progress.Message = o.Receipt
		return
	}
	if f.Marks["accepted:"+bowlQuest] == 0 {
		return
	}
	q := d.Quest
	switch n := f.progress(q); {
	case n < 2 && verb == "bowl:trace":
		cl := f.bowlClues()
		if (site != cl[0].Site && site != cl[1].Site) || f.Marks["bowl:"+site] > 0 {
			return
		}
		f.Marks["bowl:"+site] = 1
	case n == 2 && site == d.Board && strings.HasPrefix(verb, "bowl:match:"):
		f.detourHost = site
		if verb != fmt.Sprintf("bowl:match:%d", 2*f.shoalIndex(coalWater)+f.shoalIndex(shoalFreight)) {
			f.Marks[bowlRetry] = 1
			f.dirty = true
			f.Progress.Message = d.Wrong
			return
		}
		delete(f.Marks, bowlRetry)
	case n == 3 && site == d.Board && (verb == "bowl:run:1" || verb == "bowl:run:2"):
		f.Marks[bowlRun] = 1
		if verb == "bowl:run:2" {
			f.Marks[bowlRun] = 2
		}
	default:
		return
	}
	f.questItem(q.Event, 1)
	if book := f.bowlBook(nil); len(book) != 0 {
		f.Progress.Message = book[0].Objective
	}
}
