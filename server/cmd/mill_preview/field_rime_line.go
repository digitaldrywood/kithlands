package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	rimeLinePrefix = "toll_pier_line_"
	rimeRoute      = "rime:road"
	rimeSlack      = "rime:rope"
	rimeHandX      = "rime:handx"
	rimeHandZ      = "rime:handz"
)

type rimeHandrail struct {
	Quest                                        questDef
	Sites                                        []fieldSite
	Choose, Tie, Retry, Recover, Status, Warning string
	Routes                                       []rimeRoad
	ExtraLength                                  int
	Splice                                       string
}

type rimeRoad struct {
	Label, Gift, Ready, Coda string
	Lengths                  []int
	Knots                    []string
}

func (f *fieldSession) initRimeLine(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_rime_line.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.line
	if err = json.Unmarshal(raw, d); err != nil {
		return err
	}
	q := &d.Quest
	if d.ExtraLength <= 0 || strings.Count(d.Splice, "%d") != 1 || len(d.Sites) != 7 || len(d.Routes) != 2 || q.ID != "winter_handrail" || q.After != "load_wick" || q.Level != 8 || q.XP <= 0 || q.Gold < 0 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.Benefit, d.Choose, d.Tie, d.Retry, d.Recover, d.Status, d.Warning}, "") {
		return fmt.Errorf("invalid hospice handline")
	}
	q.Goal, q.To, q.Event = 4, d.Sites[0].ID, "line:"+q.ID
	return f.mergeRealms(realmLayer{"rimeline", raw})
}

func (f *fieldSession) checkRimeLine() error {
	d := &f.secondToll.line
	if f.place(d.Quest.NPC).Kind != "npc" {
		return fmt.Errorf("missing hospice steward")
	}
	for _, s := range d.Sites {
		if !strings.HasPrefix(s.ID, rimeLinePrefix) || f.place(s.ID).Kind != "toll" || s.Name == "" {
			return fmt.Errorf("missing handline post %s", s.ID)
		}
	}
	for i, road := range d.Routes {
		if len(road.Lengths) != 3 || len(road.Knots) != 3 || slices.Contains(road.Knots, "") || road.Label == "" || road.Ready == "" || road.Coda == "" || f.material(road.Gift).ID == "" {
			return fmt.Errorf("invalid handline route %d", i)
		}
		for n, length := range road.Lengths {
			a, b := d.post(i+1, n), d.post(i+1, n+1)
			if a.dist(b.point)+2*interactionReach > float64(length) || !f.mesh.clear(a.point, b.point) {
				return fmt.Errorf("unreachable handline post %s", b.ID)
			}
		}
	}
	return nil
}

func (d *rimeHandrail) post(route, n int) fieldSite {
	if n == 0 {
		return d.Sites[0]
	}
	return d.Sites[3*(route-1)+n]
}

func (d *rimeHandrail) extraLine(m map[string]int) int {
	if m["done:"+d.Quest.After] > 0 && m["haul:"+d.Quest.After] == 2 {
		return d.ExtraLength
	}
	return 0
}

func (d *rimeHandrail) validateMarks(m map[string]int) error {
	r, n, left := m[rimeRoute], m[d.Quest.Event], m[rimeSlack]
	if r < 0 || r > len(d.Routes) || n < 0 || n > d.Quest.Goal || (r == 0) != (n == 0) {
		return fmt.Errorf("invalid hospice handline progress")
	}
	if left < 0 || left > 0 && (r == 0 || n >= d.Quest.Goal || left > (d.Routes[r-1].Lengths[n-1]+d.extraLine(m))*1000) {
		return fmt.Errorf("invalid hospice rope allowance")
	}
	return nil
}

func (f *fieldSession) lineBook(book []questDef) []questDef {
	d := &f.secondToll.line
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	r, n := f.Marks[rimeRoute], f.Marks[q.Event]
	if r >= 1 && r <= len(d.Routes) && n > 0 {
		road := d.Routes[r-1]
		q.ReadyLine, q.Coda = road.Ready, road.Coda
		q.Benefit = f.material(road.Gift).Name + " ×2"
		switch {
		case n >= q.Goal:
			q.To, q.Objective = q.NPC, q.ReturnNote
		case f.Marks[rimeSlack] == 0:
			post := d.post(r, n-1)
			q.To, q.Objective = post.ID, fmt.Sprintf(d.Recover, post.Name)
		default:
			post := d.post(r, n)
			q.To, q.Objective = post.ID, fmt.Sprintf(d.Status, float64(f.Marks[rimeSlack])/1000, post.Name)
		}
	}
	return append(book, q)
}

func (f *fieldSession) lineCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.line
	q := d.Quest
	r, n := f.Marks[rimeRoute], f.Marks[q.Event]
	if !f.done(q.After) || f.Marks["accepted:"+q.ID] == 0 {
		return nil
	}
	c.Quest = q.Name
	if n == 0 && site.ID == q.To {
		c.Clue = d.Choose
		if extra := d.extraLine(f.Marks); extra > 0 {
			c.Clue = fmt.Sprintf(d.Splice, extra) + " " + c.Clue
		}
		for i, road := range d.Routes {
			add(fmt.Sprint(i+1), road.Label)
		}
		return c
	}
	if r < 1 || r > len(d.Routes) || n < 1 {
		return nil
	}
	road := d.Routes[r-1]
	if n >= q.Goal {
		if site.ID != d.post(r, 3).ID {
			return nil
		}
		c.Clue = road.Coda
		return c
	}
	switch {
	case site.ID == d.post(r, n-1).ID:
		c.Clue = d.Warning
		add("rewind", d.Retry)
	case site.ID == d.post(r, n).ID && f.Marks[rimeSlack] > 0:
		c.Clue = road.Knots[n-1]
		add("tie", d.Tie)
	default:
		return nil
	}
	return c
}

func (f *fieldSession) lineReply(verb string) {
	f.detourHost = ""
	d := &f.secondToll.line
	q := d.Quest
	switch verb {
	case "1", "2":
		f.Marks[rimeRoute] = 1
		if verb == "2" {
			f.Marks[rimeRoute] = 2
		}
		f.questItem(q.Event, 1)
	case "tie":
		f.questItem(q.Event, 1)
	}
	r, n := f.Marks[rimeRoute], f.Marks[q.Event]
	if n >= q.Goal {
		f.dropLine()
		f.Progress.Message = q.ReturnNote
		return
	}
	f.Marks[rimeSlack] = (d.Routes[r-1].Lengths[n-1] + d.extraLine(f.Marks)) * 1000
	f.setHandPosition()
	f.Progress.Message = fmt.Sprintf(d.Status, float64(f.Marks[rimeSlack])/1000, d.post(r, n).Name)
	f.dirty = true
}

func (f *fieldSession) setHandPosition() {
	at := f.anchor()
	f.Marks[rimeHandX] = int(math.Round(at.X * 1000))
	f.Marks[rimeHandZ] = int(math.Round(at.Z * 1000))
}

func (f *fieldSession) dropLine() {
	delete(f.Marks, rimeSlack)
	delete(f.Marks, rimeHandX)
	delete(f.Marks, rimeHandZ)
	f.dirty = true
}

func (f *fieldSession) walkLine() {
	hand := point{float64(f.Marks[rimeHandX]) / 1000, float64(f.Marks[rimeHandZ]) / 1000}
	used := int(math.Round(hand.dist(f.anchor()) * 1000))
	if used == 0 {
		return
	}
	if used >= f.Marks[rimeSlack] {
		f.dropLine()
		d := &f.secondToll.line
		r, n := f.Marks[rimeRoute], f.Marks[d.Quest.Event]
		if r > 0 && r <= len(d.Routes) && n > 0 && n < d.Quest.Goal {
			f.Progress.Message = fmt.Sprintf(d.Recover, d.post(r, n-1).Name)
		}
		return
	}
	f.Marks[rimeSlack] -= used
	f.setHandPosition()
}

type lineView struct {
	Route int     `json:"route"`
	Tied  int     `json:"tied"`
	Left  float64 `json:"left"`
	Paid  bool    `json:"paid"`
}

func (f *fieldSession) lineView() *lineView {
	q := &f.secondToll.line.Quest
	if f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return nil
	}
	return &lineView{Route: f.Marks[rimeRoute], Tied: max(0, f.Marks[q.Event]-1), Left: float64(f.Marks[rimeSlack]) / 1000, Paid: f.done(q.ID)}
}
