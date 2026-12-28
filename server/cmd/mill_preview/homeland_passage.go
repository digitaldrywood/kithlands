package main

import "fmt"

type localPassage struct {
	Ends, Lines []string
	Name, Verb  string
}

func (p *localPassage) valid(j homelandJobs) bool {
	return len(p.Ends) == 2 && len(p.Lines) == 2 && p.Ends[0] != p.Ends[1] && j.f.place(p.Ends[0]).Kind == j.kind && j.f.place(p.Ends[1]).Kind == j.kind && p.Name != "" && p.Verb != ""
}

type localTrip struct {
	homelandJobs
	passage *localPassage
	rule    int
}

func (t localTrip) landing(id string) fieldSite {
	if t.rule < 1 || t.rule > len(t.passage.Lines) || t.f.errandID() != t.home || !t.f.done(t.quests[2].ID) {
		return fieldSite{}
	}
	for i, end := range t.passage.Ends {
		if id == end {
			return t.f.place(t.passage.Ends[1-i])
		}
	}
	return fieldSite{}
}
func (t localTrip) option(site fieldSite) (option, bool) {
	if dest := t.landing(site.ID); dest.ID != "" {
		return option{ID: site.ID, Label: t.passage.Verb + " · " + dest.Name}, true
	}
	return t.homelandJobs.option(site)
}
func (t localTrip) visit(site fieldSite) {
	if t.landing(site.ID).ID == "" {
		t.homelandJobs.visit(site)
		return
	}
	if !t.f.near(site) || t.f.inBattle() {
		return
	}
	t.f.detourHost = site.ID
	t.f.events = append(t.f.events, fieldEvent{Kind: "council", Target: site.ID})
}
func (t localTrip) card() *councilCard {
	f := t.f
	dest := t.landing(f.detourHost)
	if dest.ID == "" {
		return t.homelandJobs.card()
	}
	s := f.place(f.detourHost)
	if !f.near(s) || f.inBattle() {
		return nil
	}
	c := &councilCard{Name: s.Name, HeroID: t.home, Quest: t.passage.Name, Clue: t.passage.Lines[t.rule-1], Question: "Take the party to " + dest.Name + "?", Replies: []answer{}}
	if run, _ := f.activeFellow(); run != nil {
		c.Question = "Finish or pause the escort first."
	} else if f.Casting.Remaining > 0 || f.companionCasting() {
		c.Question = "Wait until everyone has finished casting."
	} else {
		c.Replies = append(c.Replies, answer{ID: t.kind + ":cross:" + s.ID, Label: t.passage.Verb})
	}
	return c
}
func (t localTrip) reply(c *councilCard, action string, advance func(jobStep, int) string) {
	f := t.f
	dest := t.landing(f.detourHost)
	if dest.ID == "" {
		t.homelandJobs.reply(c, action, advance)
		return
	}
	current := t.card()
	if c == nil || current == nil || current.Quest != c.Quest || len(current.Replies) != 1 || action != "reply:"+current.Replies[0].ID {
		return
	}
	f.resetActions()
	f.warpInFormation(dest.point)
	f.Progress.Message = fmt.Sprintf("%s · Arrived at %s", t.passage.Name, dest.Name)
}
