package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const postPaid = "rein:post"

type postStop struct {
	Site, Landmark, After, Label string
}

type nightPost struct {
	Price                                                      int
	Stops                                                      []postStop
	Office, Title, Pitch, Open, Lead, Terms, NewMount, Mounted string
	Buy, Paid, Need, Order, Directions, Held, Closed, Known    string
	All, Arrival, Leave, Hint, Owned                           string
}

func (d *nightPost) check(f *fieldSession, r *reinLesson) error {
	if d.Price < 1 || len(d.Stops) != 4 || slices.Contains([]string{d.Office, d.Title, d.Pitch, d.Open, d.Lead, d.Terms, d.NewMount, d.Mounted, d.Buy, d.Paid, d.Need, d.Order, d.Directions, d.Held, d.Closed, d.Known, d.All, d.Arrival, d.Leave, d.Hint, d.Owned}, "") {
		return fmt.Errorf("invalid night post terms")
	}
	for i, stop := range d.Stops {
		site := f.place(stop.Site)
		if site.Kind != "toll" || !strings.HasPrefix(site.ID, reinPrefix) || site.ID != [4]string{d.Office, r.Post, r.Stops[0], r.Stops[1]}[i] || f.place(stop.Landmark).ID == "" || stop.After != [4]string{r.Requires, r.Requires, "coal_water", "shoal_salt"}[i] || stop.Label == "" || f.mountObstructed(site.point) {
			return fmt.Errorf("invalid night post stop %q", stop.Site)
		}
	}
	return nil
}

func (f *fieldSession) postKnown(s postStop) bool {
	if !f.done(s.After) {
		return false
	}
	if f.Marks["post:seen:"+s.Site] > 0 {
		return true
	}
	at := f.place(s.Landmark)
	x, z := int16(math.Floor(at.X/4)), int16(math.Floor(at.Z/4))
	for i := x - 1; i <= x+1; i++ {
		for j := z - 1; j <= z+1; j++ {
			if f.explored[mapCell{i, j}] {
				return true
			}
		}
	}
	return false
}

func (f *fieldSession) nightPostReady() bool {
	r := f.reins
	return r != nil && f.level() >= r.Level && f.done(r.Requires)
}

func (f *fieldSession) postRider() string {
	if f.Founder != "" {
		return f.Founder
	}
	return f.Lineup[0]
}

func (f *fieldSession) postPrice() (mountOffer, int) {
	price := f.reins.Mail.Price
	id := f.postRider()
	mount := f.economy.Mounts[id]
	if f.Marks["mount:"+id] == 0 {
		price += mount.Cost
	}
	return mount, price
}

func (f *fieldSession) canSignPost(id string, mount mountOffer) bool {
	return f.Lineup[f.Leader] == id && f.completedOrigin(id) && mount.Name != "" && f.level() >= mount.Level
}

func (f *fieldSession) postOffer(add func(string, string)) {
	if !f.nightPostReady() {
		return
	}
	d := &f.reins.Mail
	label := d.Open
	if f.Marks[postPaid] == 0 {
		_, price := f.postPrice()
		label = fmt.Sprintf(d.Pitch, price)
	}
	add("post:open", label)
}

func (f *fieldSession) postReview(site string) bool {
	return f.nightPostReady() && f.detourHost == site && f.secondToll.mint.Board.page == "post"
}

func (f *fieldSession) postHeld() bool {
	if f.shiftHold() != "" || f.departed() || !f.ridingGround() || f.Casting.Remaining > 0 || f.companionCasting() || f.supply.Cast != "" || f.helping != "" {
		return true
	}
	if f.sampleHeld() || f.chairActive() || f.houseRemaining() > 0 || f.reinView() != nil {
		return true
	}
	for i := range f.secondToll.shoals.Jobs {
		q := &f.secondToll.shoals.Jobs[i].Quest
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(*q) > 0 {
			return true
		}
	}
	return false
}

func (f *fieldSession) postCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.reins.Mail
	c.Quest, c.Question = d.Title, d.Lead
	defer add("post:leave", d.Leave)
	if f.Marks[postPaid] == 0 {
		if !f.postReview(site) {
			c.Clue = d.Terms
			f.postOffer(add)
			return c
		}
		id := f.postRider()
		mount, price := f.postPrice()
		name := f.hero(id).Name
		c.Question = fmt.Sprintf(d.Mounted, name, mount.Name, d.Price)
		if f.Marks["mount:"+id] == 0 {
			c.Question = fmt.Sprintf(d.NewMount, mount.Name, name, mount.Cost, d.Price)
		}
		c.Clue = d.Terms
		switch {
		case !f.canSignPost(id, mount):
			c.Clue = d.Order
		case price > f.Gold:
			c.Clue = fmt.Sprintf(d.Need, price-f.Gold) + " " + d.Terms
		default:
			add(fmt.Sprintf("post:buy:%s:%d:%d", id, price, f.Gold), fmt.Sprintf(d.Buy, price, f.Gold-price))
		}
		return c
	}
	c.Question = d.Paid
	if site == mintReturn {
		c.Clue = d.Directions
		return c
	}
	if f.postHeld() {
		c.Clue = d.Held
		return c
	}
	var unknown []string
	for _, s := range d.Stops {
		if s.Site == site {
			continue
		}
		if f.postKnown(s) {
			add("post:ride:"+s.Site, s.Label)
		} else {
			unknown = append(unknown, s.Label)
		}
	}
	c.Clue = d.All
	if len(unknown) == len(d.Stops)-1 {
		c.Clue = d.Closed + " " + d.Terms
	} else if len(unknown) > 0 {
		c.Clue = fmt.Sprintf(d.Known, strings.Join(unknown, ", "))
	}
	return c
}

func (f *fieldSession) postReply(site, verb string) {
	if !f.nightPostReady() || f.detourHost != site || !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	d := &f.reins.Mail
	var here *postStop
	for i := range d.Stops {
		if d.Stops[i].Site == site {
			here = &d.Stops[i]
		}
	}
	if site != mintReturn && here == nil {
		return
	}
	page := &f.secondToll.mint.Board.page
	if verb == "post:leave" {
		*page = ""
		f.detourHost = ""
		return
	}
	if verb == "post:open" {
		*page = "post"
		if here != nil && f.done(here.After) && f.Marks["post:seen:"+site] == 0 {
			f.questItem("post:seen:"+site, 1)
		}
		return
	}
	if !f.postReview(site) && site != d.Office {
		return
	}
	if f.Marks[postPaid] == 0 {
		id := f.postRider()
		mount, price := f.postPrice()
		if !f.postReview(site) || !f.canSignPost(id, mount) || f.Gold < price || verb != fmt.Sprintf("post:buy:%s:%d:%d", id, price, f.Gold) {
			return
		}
		if f.Marks["mount:"+id] == 0 {
			f.purchaseMount(&mountCard{mountOffer: mount, Hero: id})
		}
		f.Gold -= d.Price
		f.questItem(postPaid, 1)
		f.Progress.Message = d.Paid
		return
	}
	if here == nil || f.postHeld() {
		return
	}
	for _, s := range d.Stops {
		if s.Site != site && verb == "post:ride:"+s.Site && f.postKnown(s) {
			*page = ""
			f.warpInFormation(f.place(s.Site).point)
			f.Progress.Message = fmt.Sprintf(d.Arrival, s.Label)
			return
		}
	}
}
