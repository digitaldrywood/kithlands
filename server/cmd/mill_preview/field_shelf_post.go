package main

import (
	"fmt"
	"math"
)

const (
	shelfPost = "shelf_post"
	postIndex = 30
	postRange = "shelf:post_range"
	postRelay = "shelf:post_relay"
	postUnits = 10000
)

type shelfPostDef struct {
	Reach                float64
	Miss, Blocked, Meter string
	Runs                 []postRun
}

type postRun struct {
	Opening, Ending, Benefit string
	Legs                     []postLeg
}

type postLeg struct {
	Wax, Relay, Hint, Final string
	Limit, Second           int
}

type postView struct {
	*postFlight
	Office *point `json:"office,omitempty"`
}

type postFlight struct {
	Round     int     `json:"round"`
	Bird      point   `json:"bird"`
	Wax       point   `json:"wax"`
	Letter    point   `json:"letter"`
	Remaining float64 `json:"remaining"`
	Active    bool    `json:"active"`
	Relay     *point  `json:"relay,omitempty"`
}

func (f *fieldSession) checkShelfPost() error {
	d := &f.secondToll.shelf
	a := &d.Post
	j := &d.Jobs[postIndex]
	if len(a.Runs) != 2 || len(j.Reverse) != 3 || a.Reach <= 0 || a.Meter == "" || a.Blocked == "" || a.Miss == "" {
		return fmt.Errorf("invalid shelf post")
	}
	for i, r := range a.Runs {
		if r.Opening == "" || r.Ending == "" || r.Benefit == "" || len(r.Legs) != 3 {
			return fmt.Errorf("invalid postal route %d", i)
		}
		for n, l := range r.Legs {
			wax := f.place(l.Wax)
			dest := f.place(postLetters(j, i)[n].Site)
			if n == 2 {
				relay := f.place(l.Relay)
				if relay.Kind != "toll" || !f.inShelf(relay.point) || l.Final == "" || float64(l.Second) < relay.dist(dest.point) {
					return fmt.Errorf("invalid relay %d", i)
				}
				dest = relay
			}
			if wax.Kind != "toll" || !f.inShelf(wax.point) || l.Hint == "" || float64(l.Limit) < wax.dist(dest.point) || (l.Relay != "") != (n == 2) {
				return fmt.Errorf("invalid lure %d/%d", i, n)
			}
		}
	}
	return nil
}

func postLetters(j *coalJob, side int) []riverStep {
	if side == 1 {
		return j.Reverse
	}
	return j.Steps
}

func (f *fieldSession) postRun() *postRun {
	return &f.secondToll.shelf.Post.Runs[f.shoalIndex(shelfKey)]
}

func (f *fieldSession) postReady(n int) bool {
	return f.Marks[postRange] > 0 && (f.postRun().Legs[n].Relay == "" || f.Marks[postRelay] > 0)
}

func (f *fieldSession) postTin(n int) string {
	l := f.postRun().Legs[n]
	if f.Marks[postRange] > 0 && l.Relay != "" {
		return l.Relay
	}
	return l.Wax
}

func (f *fieldSession) postStep(n int) riverStep {
	d := &f.secondToll.shelf
	s := postLetters(&d.Jobs[postIndex], f.shoalIndex(shelfKey))[n]
	if left := f.Marks[postRange]; left > 0 {
		l := f.postRun().Legs[n]
		hint := l.Hint
		if f.Marks[postRelay] > 0 {
			hint = l.Final
		}
		s.Task = fmt.Sprintf(d.Post.Meter, hint, (left+postUnits-1)/postUnits)
	}
	return s
}

func (f *fieldSession) clearPost() {
	delete(f.Marks, postRange)
	delete(f.Marks, postRelay)
}

func (f *fieldSession) walkPost(before point) {
	d := &f.secondToll.shelf
	pos := f.anchor()
	if !f.inShelf(pos) || f.departed() || pos.dist(before) > 1 {
		f.clearPost()
		return
	}
	n := f.progress(d.Jobs[postIndex].Quest)
	if n >= 3 || f.done(shelfPost) {
		return
	}
	if f.Marks[postRange] > 0 {
		f.Marks[postRange] -= int(math.Round(pos.dist(before) * postUnits))
		if f.Marks[postRange] <= 0 {
			f.clearPost()
			f.Progress.Message = d.Post.Miss
			return
		}
	}
	if f.postReady(n) || f.place(f.postTin(n)).dist(pos) > d.Post.Reach {
		return
	}
	l := f.postRun().Legs[n]
	if f.Marks[postRange] > 0 {
		f.Marks[postRange] = l.Second * postUnits
		f.Marks[postRelay] = 1
	} else {
		f.Marks[postRange] = l.Limit * postUnits
	}
	f.Progress.Message = f.postStep(n).Task
}

func (f *fieldSession) postOffice() fieldSite {
	return f.place(f.postStep(2).Site)
}
func (f *fieldSession) postMailbox() bool {
	return f.done(shelfPost) && f.inShelf(f.anchor()) && f.near(f.postOffice())
}

func (f *fieldSession) postState() *postView {
	if !f.inShelf(f.anchor()) {
		return nil
	}
	if f.done(shelfPost) {
		office := f.postOffice()
		return &postView{Office: &office.point}
	}
	if f.Marks["accepted:"+shelfPost] == 0 {
		return nil
	}
	n := f.progress(f.secondToll.shelf.Jobs[postIndex].Quest)
	if n >= 3 {
		return nil
	}
	l := f.postRun().Legs[n]
	letter := f.place(f.postStep(n).Site).point
	flight := &postFlight{Round: n + 1, Letter: letter, Wax: f.place(l.Wax).point, Remaining: float64(f.Marks[postRange]) / postUnits, Active: f.Marks[postRange] > 0}
	limit := l.Limit
	if l.Relay != "" {
		relay := f.place(l.Relay).point
		if f.Marks[postRelay] == 0 {
			flight.Relay = &relay
		} else {
			flight.Wax = relay
			limit = l.Second
		}
	}
	flight.Bird = letter.add(flight.Wax.sub(letter).mul(min(1, flight.Remaining*2/float64(limit))))
	return &postView{postFlight: flight}
}
