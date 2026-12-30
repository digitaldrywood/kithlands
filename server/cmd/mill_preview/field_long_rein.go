package main

import (
	"fmt"
	"slices"
	"strings"
)

const reinPrefix = "toll_pier_rein_"

type reinLesson struct {
	Mail                                                                                                                              nightPost
	Post, Requires, Title, Lead, Terms, Buy, Enroll, Ride, Progress, Miss, Half, Complete, Fit, Poor, Fitted, Supplies, Locked, Close string
	Stops, Directions                                                                                                                 []string
	Level, Price, Spaces, Turn                                                                                                        int
	Radius                                                                                                                            float64
	Gates                                                                                                                             []point
}

type reinView struct {
	point
	Radius float64 `json:"radius"`
	Turn   int     `json:"direction"`
	Index  int     `json:"index"`
	Total  int     `json:"total"`
	Riding bool    `json:"riding"`
}

func (f *fieldSession) initLongRein(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var data struct{ Lesson reinLesson }
	if err := f.loadLocalJobs(dir, "long_rein", "rein_course", &data); err != nil {
		return err
	}
	f.reins = &data.Lesson
	return nil
}

func (f *fieldSession) checkLongRein() error {
	d := f.reins
	if d == nil {
		return nil
	}
	if d.Level != 15 || d.Requires != "salt_wages" || d.Spaces < 1 || d.Price <= 0 || d.Radius <= 0 || len(d.Stops) != 2 || d.Stops[0] == d.Stops[1] || slices.Contains(d.Stops, d.Post) || len(d.Gates) != 8 || d.Turn != 4 || len(d.Directions) != 2 || slices.Contains(d.Directions, "") || slices.Contains([]string{d.Title, d.Lead, d.Terms, d.Buy, d.Enroll, d.Ride, d.Progress, d.Miss, d.Half, d.Complete, d.Fit, d.Poor, d.Fitted, d.Supplies, d.Locked, d.Close}, "") {
		return fmt.Errorf("invalid riding lesson")
	}
	for _, id := range []string{d.Post, d.Stops[0], d.Stops[1]} {
		s := f.place(id)
		if !strings.HasPrefix(id, reinPrefix) || s.Kind != "toll" || s.Prop == "" || f.mountObstructed(s.point) {
			return fmt.Errorf("invalid saddle post %s", id)
		}
	}
	if err := d.Mail.check(f, d); err != nil {
		return err
	}
	prev := f.place(d.Post).point
	for i, g := range d.Gates {
		if (g.X-prev.X)*float64(d.heading(i)) < 1 || !f.mesh.clear(prev, g) || !f.mesh.clear(g.add(point{Z: d.Radius}), g.add(point{Z: -d.Radius})) {
			return fmt.Errorf("invalid riding gate %d", i+1)
		}
		prev = g
	}
	return nil
}

func (d *reinLesson) heading(i int) int {
	if i < d.Turn {
		return -1
	}
	return 1
}

func (f *fieldSession) saddleSpace(id string) int {
	if f.reins != nil && f.Marks["saddle:"+id] == 1 {
		return f.reins.Spaces
	}
	return 0
}

func (f *fieldSession) reinView() *reinView {
	d := f.reins
	if d == nil {
		return nil
	}
	id := f.Lineup[f.Leader]
	i := f.Marks["rein:"+id] - 1
	if i < 0 || i >= len(d.Gates) || f.anchor().dist(f.place(d.Post).point) > 50 {
		return nil
	}
	return &reinView{point: d.Gates[i], Radius: d.Radius, Turn: d.heading(i), Index: i + 1, Total: len(d.Gates), Riding: f.rider == id}
}

func (f *fieldSession) rideGate(a, b point) {
	id := f.rider
	d := f.reins
	i := f.Marks["rein:"+id] - 1
	if i < 0 || i >= len(d.Gates) || id != f.Lineup[f.Leader] || !f.done(d.Requires) || f.inBattle() {
		return
	}
	at := d.Gates[i]
	dx := (b.X - a.X)
	if dx*float64(d.heading(i)) <= 0 {
		return
	}
	t := (at.X - a.X) / dx
	if t <= 0 || t > 1 {
		return
	}
	z := a.Z + (b.Z-a.Z)*t
	if z < at.Z-d.Radius || z > at.Z+d.Radius {
		if z > at.Z-10 && z < at.Z+10 {
			f.Progress.Message = d.Miss
		}
		return
	}
	f.questItem("rein:"+id, 1)
	switch i + 1 {
	case d.Turn:
		f.Progress.Message = d.Half
	case len(d.Gates):
		f.Progress.Message = d.Complete
	default:
		f.Progress.Message = fmt.Sprintf(d.Progress, i+2, len(d.Gates), d.Directions[(d.heading(i+1)+1)/2])
	}
}

func (f *fieldSession) reinCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := f.reins
	if d == nil || f.level() < d.Level || !f.done(d.Requires) {
		return nil
	}
	hero := f.Lineup[f.Leader]
	c.Quest, c.Question = d.Title, site.Name
	if site.ID == d.Mail.Office || f.postReview(site.ID) {
		return f.postCard(site.ID, c, add)
	}
	if slices.Contains(d.Stops, site.ID) {
		f.postOffer(add)
		if f.saddleSpace(hero) > 0 {
			f.addProvisionOffers(site.ID, c, func(verb, label string) { add(hero+":"+verb, label) })
			c.Clue = d.Supplies
		} else {
			c.Clue = d.Locked
		}
	} else if site.ID == d.Post {
		card := f.mountCard(site.ID, f.inBattle())
		if card == nil {
			return nil
		}
		name := f.hero(hero).Name
		step := f.Marks["rein:"+hero]
		c.Clue = fmt.Sprintf(d.Terms, d.Price, d.Spaces)
		switch {
		case !card.Owned:
			if card.BuyBlocked == "" {
				add(fmt.Sprintf("buy:%s:%d", hero, f.Gold), fmt.Sprintf(d.Buy, card.Name, name, card.Cost))
			} else {
				c.Clue = card.BuyBlocked + " " + c.Clue
			}
		case f.saddleSpace(hero) > 0:
			c.Clue = fmt.Sprintf(d.Fitted, name, d.Spaces)
		case step == len(d.Gates)+1:
			if f.Gold >= d.Price {
				add(fmt.Sprintf("fit:%s:%d", hero, f.Gold), fmt.Sprintf(d.Fit, name, d.Spaces, d.Price))
			} else {
				c.Clue = fmt.Sprintf(d.Poor, d.Price-f.Gold) + " " + c.Clue
			}
		case step > 0 && step <= len(d.Gates):
			c.Clue = fmt.Sprintf(d.Progress, step, len(d.Gates), d.Directions[(d.heading(step-1)+1)/2])
		default:
			c.Clue = d.Lead + " " + c.Clue
			add("start:"+hero, d.Enroll)
		}
	} else {
		return nil
	}
	if site.ID == d.Post {
		f.postOffer(add)
	}
	add("leave", d.Close)
	return c
}

func (f *fieldSession) reinReply(site, verb string) {
	d := f.reins
	if d == nil || f.level() < d.Level || !f.done(d.Requires) || !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	if strings.HasPrefix(verb, "post:") {
		f.postReply(site, verb)
		return
	}
	id := f.Lineup[f.Leader]
	f.detourHost = ""
	if slices.Contains(d.Stops, site) && f.saddleSpace(id) > 0 {
		if request, ok := strings.CutPrefix(verb, id+":"); ok {
			f.buyProvisions(site, request)
		}
		return
	}
	if site != d.Post {
		return
	}
	card := f.mountCard(site, false)
	if card == nil {
		return
	}
	switch verb {
	case fmt.Sprintf("buy:%s:%d", id, f.Gold):
		if !card.Owned && card.BuyBlocked == "" {
			f.purchaseMount(card)
		}
	case "start:" + id:
		if card.Owned && f.Marks["rein:"+id] == 0 {
			f.questItem("rein:"+id, 1)
			f.Progress.Message = d.Ride
		}
	case fmt.Sprintf("fit:%s:%d", id, f.Gold):
		if card.Owned && f.Marks["rein:"+id] == len(d.Gates)+1 && f.saddleSpace(id) == 0 && f.Gold >= d.Price {
			f.Gold -= d.Price
			f.questItem("saddle:"+id, 1)
			f.Progress.Message = fmt.Sprintf(d.Fitted, f.hero(id).Name, d.Spaces)
		}
	}
}
