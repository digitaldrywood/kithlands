package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	nineCargo    = "knocks:cargo"
	nineKept     = "knocks:kept"
	nineLeg      = "knocks:leg"
	nineUntil    = "knocks:until"
	nineHeld     = "knocks:hold"
	nineMiss     = "knocks:miss"
	nineLights   = 1
	nineRope     = 2
	ninePin      = 3
	nineNet      = 1
	nineSieve    = 2
	nineChoosing = 3
)

type nineKnocks struct {
	Review, Report, Foot, Title, Offer, Intro, Pick, Quit, Resume, Leave, Return, Note, Miss, Pinned, Load, Catch, Next string
	Bank, Oven, Recipe, Fish, Bake                                                                                      string
	Aid                                                                                                                 [4]string
	Names                                                                                                               [3]string
	Stops                                                                                                               [3]point
	Radius                                                                                                              float64
	Window, Slack, HoldMS                                                                                               int
	Cargo                                                                                                               [2]struct {
		Label, Result string
		Route         [6]int
	}
}

type nineView struct {
	Stops    [3]point `json:"stops"`
	X        float64  `json:"x"`
	Index    int      `json:"index"`
	Next     int      `json:"next"`
	Rescued  int      `json:"rescued"`
	Radius   float64  `json:"radius"`
	Held     float64  `json:"held"`
	Cue      string   `json:"cue"`
	Aid      int      `json:"aid"`
	Cargo    int      `json:"cargo"`
	Seconds  float64  `json:"seconds"`
	Duration int      `json:"duration"`
}

func (r *nineKnocks) check(f *fieldSession, d storyDef) error {
	if r == nil || r.Radius <= 0 || r.HoldMS <= 0 || r.Window <= 0 || r.Slack <= 0 || slices.Contains(r.Aid[:], "") || slices.Contains(r.Names[:], "") || slices.Contains([]string{r.Review, r.Report, r.Foot, r.Title, r.Offer, r.Intro, r.Pick, r.Quit, r.Resume, r.Leave, r.Return, r.Note, r.Miss, r.Pinned, r.Load, r.Catch, r.Next, r.Fish, r.Bake}, "") {
		return fmt.Errorf("missing cable rescue rules for %s", d.ID)
	}
	for i, p := range r.Stops {
		if i > 0 && (p.X-r.Stops[i-1].X <= 2*r.Radius || !f.mesh.clear(p, r.Stops[i-1])) {
			return fmt.Errorf("unreachable brake %d", i)
		}
	}
	for _, load := range r.Cargo {
		if load.Label == "" || load.Result == "" {
			return fmt.Errorf("missing cable salvage")
		}
		for i, k := range load.Route {
			if k < 0 || k >= len(r.Stops) || i > 0 && k == load.Route[i-1] {
				return fmt.Errorf("invalid brake sequence")
			}
		}
	}
	if f.economy.Husbandry.Waters[r.Bank].Land < 1 || !slices.ContainsFunc(f.economy.Recipes, func(q fieldRecipe) bool {
		return q.ID == r.Recipe && q.Station == f.place(r.Oven).Kind && len(q.Needs) > 0 && f.material(q.Output).Value == 0
	}) {
		return fmt.Errorf("invalid rescue services")
	}
	return nil
}

func (f *fieldSession) nineAid(d storyDef) int {
	if f.firstBasket(d) != nil {
		return f.Marks["first_basket:"+detourID(d.ID)]
	}
	return 0
}

func (f *fieldSession) nineWindow(r *nineKnocks, aid int) int {
	if aid == nineRope {
		return r.Window + r.Slack
	}
	return r.Window
}

func (f *fieldSession) nineProgress(r *nineKnocks) int {
	n := f.Marks[nineLeg]
	if n < 0 || n > len(r.Cargo[0].Route) {
		return 0
	}
	return n
}

func (f *fieldSession) nineRun(d storyDef) *nineView {
	r := d.Chronicle.Nine
	k := f.Marks[nineCargo]
	if r == nil || k < 1 || k > len(r.Cargo) {
		return nil
	}
	route := r.Cargo[k-1].Route
	n := f.nineProgress(r)
	v := &nineView{X: max(r.Stops[0].X, min(r.Stops[2].X, f.anchor().X)), Stops: r.Stops, Index: -1, Next: -1, Rescued: n / 2 * 3, Radius: r.Radius, Cargo: k, Aid: f.nineAid(d), Cue: r.Return}
	if n == len(route) {
		return v
	}
	v.Index = route[n]
	v.Held = min(1, max(0, float64(f.Marks[nineHeld])/float64(r.HoldMS)))
	if n%2 == 0 {
		v.Cue = fmt.Sprintf(r.Load, n/2+1, r.Names[v.Index])
		if v.Aid == nineLights {
			v.Next = route[n+1]
			v.Cue += " " + fmt.Sprintf(r.Next, r.Names[v.Next])
		}
		if f.Marks[nineMiss] > 0 {
			v.Cue = r.Miss + " " + v.Cue
		}
	} else {
		v.Duration = f.nineWindow(r, v.Aid)
		v.Seconds = max(0, float64(f.Marks[nineUntil])/1000-f.Elapsed)
		v.Cue = fmt.Sprintf(r.Catch, r.Names[v.Index])
		if f.Marks[nineMiss] > 0 {
			v.Cue = r.Pinned + " " + v.Cue
		}
	}
	return v
}

func (f *fieldSession) nineStory(d storyDef, frame *fieldFrame) {
	v := f.nineRun(d)
	if v == nil {
		return
	}
	r := d.Chronicle.Nine
	if f.rider != "" && v.Index >= 0 {
		v.Cue = r.Foot + " " + v.Cue
	}
	if f.anchor().dist(r.Stops[1]) <= 22 {
		frame.Nine = v
	}
	s := &frame.Story
	s.Objective = v.Cue
	s.Description = r.Note + " " + r.Aid[v.Aid]
	if v.Index >= 0 {
		s.Beacon = &fieldSite{ID: fmt.Sprintf("origin_%s_catch_%d", d.ID, v.Index), Name: r.Names[v.Index], Kind: "search", Prop: "quest", point: v.Stops[v.Index]}
	}
}

func (f *fieldSession) advanceNine(before point, dt float64) {
	id := f.soloID()
	if id == "" || f.Chapters[id] != homecoming {
		return
	}
	d := f.story(id)
	r := d.Chronicle.Nine
	k := f.Marks[nineCargo]
	if r == nil || k < 1 || k > len(r.Cargo) {
		return
	}
	n := f.nineProgress(r)
	if n == len(r.Cargo[0].Route) {
		return
	}
	if n%2 == 1 && f.Elapsed*1000 >= float64(f.Marks[nineUntil]) {
		if f.nineAid(d) == ninePin && f.Marks[nineMiss] == 0 {
			f.Marks[nineUntil] = int(math.Ceil(f.Elapsed*1000)) + r.Window*1000
			f.Progress.Message = r.Pinned
		} else {
			delete(f.Marks, nineUntil)
			f.Marks[nineLeg] = n - 1
			f.Progress.Message = r.Miss
		}
		f.Marks[nineMiss] = 1
		delete(f.Marks, nineHeld)
		f.dirty = true
		return
	}
	target := r.Stops[r.Cargo[k-1].Route[n]]
	if n%2 == 0 && f.Marks[nineMiss] == 1 {
		if f.anchor().dist(target) <= r.Radius {
			return
		}
		f.Marks[nineMiss] = 2
	}
	if before != f.anchor() || f.anchor().dist(target) > r.Radius || f.rider != "" || f.inBattle() || f.Progress.HP[f.Leader] <= 0 {
		delete(f.Marks, nineHeld)
		return
	}
	f.Marks[nineHeld] += int(math.Round(dt * 1000))
	if f.Marks[nineHeld] < r.HoldMS {
		return
	}
	delete(f.Marks, nineHeld)
	delete(f.Marks, nineMiss)
	if n%2 == 0 {
		f.Marks[nineUntil] = int(math.Ceil(f.Elapsed*1000)) + f.nineWindow(r, f.nineAid(d))*1000
	} else {
		delete(f.Marks, nineUntil)
	}
	f.Marks[nineLeg] = n + 1
	f.dirty = true
	f.Progress.Message = f.nineRun(d).Cue
}

func (f *fieldSession) nineCard(d storyDef, c *councilCard) {
	r := d.Chronicle.Nine
	if r == nil || f.Marks[nineKept] != 0 {
		return
	}
	cargo := f.Marks[nineCargo]
	switch {
	case cargo == nineChoosing:
		c.Errand = nil
		c.Quest = r.Title
		c.Clue = r.Note + " " + r.Aid[f.nineAid(d)]
		c.Question = r.Pick
		c.Replies = []answer{{ID: "nine:net", Label: r.Cargo[0].Label}, {ID: "nine:sieve", Label: r.Cargo[1].Label}, {ID: "nine:leave", Label: r.Leave}}
	case cargo == nineNet || cargo == nineSieve:
		v := f.nineRun(d)
		if v.Rescued == 9 {
			c.Clue = r.Cargo[cargo-1].Result + "\n\n" + c.Clue
			return
		}
		c.Errand = nil
		c.Quest = r.Title
		c.Clue = r.Note + " " + r.Aid[v.Aid]
		c.Question = v.Cue
		c.Replies = []answer{{ID: "nine:resume", Label: r.Resume}, {ID: "nine:leave", Label: r.Quit}}
	default:
		c.Clue = r.Intro + " " + r.Aid[f.nineAid(d)] + "\n\n" + c.Clue
		c.Replies = append(c.Replies, answer{ID: "nine:work", Label: r.Offer})
	}
}

func (f *fieldSession) clearCable() {
	for _, id := range []string{nineCargo, nineLeg, nineHeld, nineMiss, nineUntil} {
		delete(f.Marks, id)
	}
	f.dirty = true
}

func (f *fieldSession) nineReply(c *councilCard, action string) {
	if !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	if f.Marks == nil {
		f.Marks = make(map[string]int)
	}
	switch action {
	case "reply:nine:work":
		f.Marks[nineCargo] = nineChoosing
	case "reply:nine:leave":
		f.clearCable()
	case "reply:nine:net", "reply:nine:sieve", "reply:nine:resume":
		if action == "reply:nine:net" {
			f.Marks[nineCargo] = nineNet
		}
		if action == "reply:nine:sieve" {
			f.Marks[nineCargo] = nineSieve
		}
		f.meeting = questMeeting{}
		f.Progress.Message = f.nineRun(f.story(c.HeroID)).Cue
	}
	f.dirty = true
}

func (f *fieldSession) nineLand(site string, line lineRun, w shoalRule) int {
	if f.Marks[nineKept] == nineNet && line.Marks >= w.Marks && site == f.story("alden").Chronicle.Nine.Bank {
		return w.Land + 1
	}
	return w.Land
}

func (f *fieldSession) nineBake(q fieldRecipe) bool {
	if f.Marks[nineKept] != nineSieve || q.Profession != "Cooking" {
		return false
	}
	r := f.story("alden").Chronicle.Nine
	return r != nil && q.ID == r.Recipe
}
