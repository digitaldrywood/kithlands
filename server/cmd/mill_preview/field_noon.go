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
	noonCargo       = "noon:cargo"
	noonTrack       = "noon:track"
	noonReturn      = "noon:return"
	noonSecured     = "noon:secured"
	noonCharter     = "noon:charter"
	noonGuardActive = "noon:guard"
	noonHarlActive  = "noon:harl"
)

var noonGuards = [2]string{"noon_chain", "noon_hound"}
var noonForemen = [2]string{"noon_foreman_west", "noon_foreman_east"}

type noonPath struct {
	Name          string
	Marks         []point
	Titles, Tasks []string
	Finish        riverStep
}

type noonBoat struct {
	Flood                                                                   noonFlood
	Mill                                                                    point
	Landings                                                                [2]point
	Jobs                                                                    [4]questDef
	Log, Admit, Pick, Roll, Charter                                         riverStep
	Caches, Plans                                                           [2]riverStep
	Paths                                                                   [2]noonPath
	Guard, Strip, Votes, Proof, Boss, Alone, Extra, Paired, Sailed, Service [2]string
	Distance                                                                float64
	Lead, Wrong, OffCourse, FinishRoll, Copy, Danger, Battle, Home, Done    string
}

func (f *fieldSession) initNoon(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_noon.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.hearing.Noon
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if err = d.Flood.init(); err != nil {
		return err
	}
	prev := "toll_accounts"
	for i, id := range []string{"noon_pitch", "noon_burden", "noon_roll", "noon_pay"} {
		q := &d.Jobs[i]
		if q.ID != id || q.After != prev || q.Level != [4]int{5, 6, 7, 9}[i] || q.NPC != "vale_reeve" || q.XP <= 0 || q.Gold < 0 || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" {
			return fmt.Errorf("invalid noon job %s", id)
		}
		q.Goal, q.Event = [4]int{3, 3, 4, 3}[i], "case:"+id
		prev = id
	}
	return f.mergeRealms(realmLayer{"noon", b})
}

func (f *fieldSession) checkNoon() error {
	d := &f.secondToll.hearing.Noon
	if d.Distance <= 0 || slices.Contains([]string{d.Lead, d.Wrong, d.OffCourse, d.FinishRoll, d.Copy, d.Danger, d.Battle, d.Home, d.Done}, "") {
		return fmt.Errorf("invalid noon route")
	}
	for _, pair := range [][2]string{d.Guard, d.Strip, d.Votes, d.Proof, d.Boss, d.Alone, d.Extra, d.Paired, d.Sailed, d.Service} {
		if slices.Contains(pair[:], "") {
			return fmt.Errorf("incomplete noon branches")
		}
	}
	steps := []riverStep{d.Log, d.Admit, d.Pick, d.Roll, d.Charter}
	for i, p := range d.Paths {
		if len(p.Marks) < 2 || len(p.Titles) != len(p.Marks) || slices.Contains(p.Titles, "") || len(p.Marks) != len(p.Tasks) || slices.Contains(p.Tasks, "") || p.Name == "" {
			return fmt.Errorf("empty cargo route %d", i)
		}
		for n, at := range p.Marks {
			if spot, _ := f.mesh.project(at); spot.dist(at) > .1 || n > 0 && (!f.mesh.clear(p.Marks[n-1], at) || p.Marks[n-1].dist(at) <= d.Distance*2) {
				return fmt.Errorf("unreachable %s mark %d", p.Name, n)
			}
		}
		for n, id := range []string{noonGuards[i], noonForemen[i]} {
			j := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
			if j < 0 {
				return fmt.Errorf("no patrol %s", id)
			}
			e := f.world.Patrols[j]
			site := f.place(d.Plans[i].Site)
			if e.Level != d.Jobs[2+n].Level || e.Opener == nil || e.dist(site.point) > f.rules.Foes[e.Kind].Aggro || !f.mesh.clear(e.point, site.point) {
				return fmt.Errorf("unreachable noon patrol %s", id)
			}
		}
		steps = append(steps, d.Caches[i], d.Plans[i], p.Finish)
	}
	for id, p := range map[string]point{d.Charter.Site: d.Mill, d.Plans[0].Site: d.Landings[0], d.Plans[1].Site: d.Landings[1]} {
		site := f.place(id)
		if site.dist(p) > interactionReach || !f.mesh.clear(site.point, p) {
			return fmt.Errorf("inaccessible noon landing %s", id)
		}
	}
	for _, s := range steps {
		if f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) == 0 || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= len(s.Choices) {
			return fmt.Errorf("bad noon step %s", s.Site)
		}
	}
	if len(d.Pick.Choices) != 2 || len(d.Roll.Choices) != 2 || len(d.Charter.Choices) != 2 || d.Admit.Retry == "" {
		return fmt.Errorf("missing noon choices")
	}
	return f.checkFlood()
}

func (f *fieldSession) noonBank() int {
	if f.Marks[noonSecured] == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) noonRoute() int {
	if f.Marks[noonCargo] == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) noonMarker() int {
	d := &f.secondToll.hearing.Noon
	return min(max(f.Marks[noonTrack], 0), len(d.Paths[f.noonRoute()].Marks)-1)
}

func (f *fieldSession) noonStep(i, n int) riverStep {
	d := &f.secondToll.hearing.Noon
	bank, route := f.noonBank(), f.noonRoute()
	switch i {
	case 0:
		if n == 0 {
			return d.Log
		}
		if n == 1 {
			return d.Caches[min(max(0, f.Marks["toll:cut"]), 1)]
		}
		return d.Admit
	case 1:
		if n == 0 {
			return d.Pick
		}
		p := d.Paths[route]
		if n == 1 {
			s := riverStep{Site: p.Finish.Site, Task: p.Tasks[f.noonMarker()]}
			if f.Marks[noonReturn] > 0 {
				s.Task = d.OffCourse
			}
			return s
		}
		return p.Finish
	case 2:
		if n == 0 {
			s := d.Roll
			s.Line += " " + d.Proof[route]
			if r := f.paidRuling(); r > 0 && f.done("river_vote") {
				s.Line += " " + d.Votes[r-1]
			}
			return s
		}
		s := d.Plans[bank]
		if n == 2 {
			s.Task = d.Guard[bank]
			s.Choices = nil
		}
		if n == 3 {
			s.Task = fmt.Sprintf(d.FinishRoll, f.place(s.Site).Name)
			s.Line = d.Strip[bank]
			s.Choices = []string{d.Copy}
		}
		return s
	default:
		if n == 2 {
			s := d.Charter
			if f.bellNeedsLine() {
				p := &f.secondToll.salt.Punt
				s.Line, s.Choices = p.Charter, p.Routes[:]
			}
			return s
		}
		other := 1 - bank
		s := riverStep{Site: d.Plans[other].Site, Task: d.Boss[other], Line: d.Danger}
		if n == 1 {
			s.Task = fmt.Sprintf(d.Battle, f.place(s.Site).Name)
			return s
		}
		if route == other {
			s.Choices = []string{d.Alone[other]}
		} else if f.done("river_vote") && f.paidRuling() == other+1 {
			s.Choices = []string{d.Extra[other]}
		}
		s.Choices = append(s.Choices, d.Paired[other])
		return s
	}
}

func (f *fieldSession) appendNoon(book []questDef) []questDef {
	d := &f.secondToll.hearing.Noon
	for i, q := range d.Jobs {
		if !f.done(q.After) || i == 1 && f.paidRuling() == 0 || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		n := f.progress(q)
		if i == 3 && f.bellNeedsLine() {
			q.Benefit += " " + f.secondToll.salt.Punt.Promise
		}
		if n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if i == 3 && f.Marks[noonCharter] > 0 {
				route := min(f.Marks[noonCharter]-1, 1)
				q.Coda = d.Sailed[route] + " " + d.Done + " " + d.Flood.Next
				if f.bellNeedsLine() {
					q.Coda += " " + f.secondToll.salt.Punt.Lead[route]
				}
			}
		} else {
			s := f.noonStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			if i == 1 && n == 1 {
				p := d.Paths[f.noonRoute()]
				q.huntingGround = &fieldSite{ID: "noon_boards", Name: p.Titles[f.noonMarker()], Kind: "search", Prop: "quest", point: p.Marks[f.noonMarker()]}
			}
		}
		book = append(book, q)
	}
	return f.floodBook(book)
}

func (f *fieldSession) noonLanding() string {
	d := &f.secondToll.hearing.Noon
	if f.Marks[noonCharter] == 1 {
		return d.Plans[1].Site
	}
	return d.Plans[0].Site
}

func (f *fieldSession) noonCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.hearing.Noon
	if !f.done(d.Jobs[0].After) {
		return false
	}
	for i, q := range d.Jobs {
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
			continue
		}
		n := f.progress(q)
		if n >= q.Goal {
			break
		}
		s := f.noonStep(i, n)
		if site != s.Site {
			if i == 0 && n == 1 && (site == d.Caches[0].Site || site == d.Caches[1].Site) {
				c.Quest, c.Clue, c.Question = q.Name, d.Wrong, s.Task
				return true
			}
			break
		}
		c.Quest, c.Clue, c.Question = q.Name, s.Line, s.Task
		if i == 0 && n == 2 && f.Marks["noon:retry"] > 0 {
			c.Question = s.Retry
		}
		for idx, label := range s.Choices {
			add(fmt.Sprintf("noon:%d:%d:%d", i, n, idx), label)
		}
		return true
	}
	if !f.done(d.Jobs[3].ID) || f.Marks[noonCharter] < 1 || f.Marks[noonCharter] > 2 {
		return false
	}
	if f.floodCard(site, c, add) {
		if site == d.Charter.Site {
			add("noon:out", d.Service[f.floodRoute()])
		} else if site == f.noonLanding() {
			add("noon:back", d.Home)
		}
		return true
	}
	route := f.Marks[noonCharter] - 1
	switch site {
	case d.Charter.Site:
		add("noon:out", d.Service[route])
	case f.noonLanding():
		add("noon:back", d.Home)
	default:
		return false
	}
	f.floodCrossing(site, c)
	return true
}

func (f *fieldSession) noonReply(action string, idx int) bool {
	d := &f.secondToll.hearing.Noon
	prefix := "reply:toll:" + f.detourHost + ":noon:"
	if !strings.HasPrefix(action, prefix) {
		return false
	}
	key := strings.TrimPrefix(action, prefix)
	if f.floodReply(key, idx) {
		return true
	}
	if key == "out" || key == "back" {
		at, landing := d.Mill, d.Charter.Site
		if key == "out" {
			at, landing = d.Landings[2-f.Marks[noonCharter]], f.noonLanding()
		}
		f.detourHost = ""
		f.resetActions()
		f.warpInFormation(at)
		f.Progress.Message = f.floodCrossing(landing, &councilCard{})
		return true
	}
	for i, q := range d.Jobs {
		n := f.progress(q)
		if key != fmt.Sprintf("%d:%d:%d", i, n, idx) {
			continue
		}
		s := f.noonStep(i, n)
		if i == 0 && n == 2 && idx != s.Correct {
			f.questItem("noon:retry", 1)
			f.Progress.Message = s.Retry
			return true
		}
		f.detourHost = ""
		switch i {
		case 1:
			if n == 0 {
				f.questItem(noonCargo, idx+1)
			}
		case 2:
			if n == 0 {
				f.questItem(noonSecured, idx+1)
			}
			if n == 1 {
				f.callNoon(f.noonBank(), true, false)
			}
		case 3:
			if n == 0 {
				f.callNoon(1-f.noonBank(), idx == len(s.Choices)-1, true)
			}
			if n == 2 {
				f.questItem(noonCharter, idx+1)
			}
		}
		f.questItem(q.Event, 1)
		if n+1 < q.Goal {
			f.Progress.Message = f.noonStep(i, n+1).Task
		} else {
			f.Progress.Message = q.ReturnNote
		}
		return true
	}
	return true
}

func (f *fieldSession) walkNoon() {
	d := &f.secondToll.hearing.Noon
	p := d.Paths[f.noonRoute()]
	n := f.noonMarker()
	at := f.anchor()
	if f.Progress.HP[f.Leader] <= 0 || !f.tollAvailable() {
		return
	}
	if f.rider == "" && at.dist(p.Marks[n]) <= d.Distance {
		if f.Marks[noonReturn] > 0 {
			delete(f.Marks, noonReturn)
		}
		f.questItem(noonTrack, 1)
		if n+1 == len(p.Marks) {
			f.questItem(d.Jobs[1].Event, 1)
			f.Progress.Message = p.Finish.Task
		} else {
			f.Progress.Message = p.Tasks[n+1]
		}
		f.dirty = true
		return
	}
	if n <= 0 || f.Marks[noonReturn] != 0 {
		return
	}
	a := p.Marks[n-1]
	axis := p.Marks[n].sub(a)
	nearest := a.add(axis.mul(max(0.0, min(1.0, along(at.sub(a), axis)/along(axis, axis)))))
	if f.rider != "" || at.dist(nearest) > d.Distance*2 {
		f.Marks[noonTrack] = n - 1
		f.Marks[noonReturn] = 1
		f.Progress.Message = d.OffCourse
		f.dirty = true
	}
}

func (f *fieldSession) callNoon(bank int, guard, boss bool) {
	if guard {
		f.Marks[noonGuardActive] = bank + 1
		f.revivePatrol(noonGuards[bank])
	}
	if boss {
		f.Marks[noonHarlActive] = bank + 1
		f.revivePatrol(noonForemen[bank])
	}
}

func (f *fieldSession) noonDormant(id string) bool {
	if id == floodBroker {
		return f.Marks["case:"+floodLift] != 2 || f.Marks["accepted:"+floodLift] == 0 || f.done(floodLift)
	}
	for i := range noonGuards {
		if id == noonGuards[i] {
			return f.Marks[noonGuardActive] != i+1
		}
		if id == noonForemen[i] {
			return f.Marks[noonHarlActive] != i+1
		}
	}
	return true
}

func (f *fieldSession) noonDefeat(id string) {
	if f.noonDormant(id) {
		return
	}
	if id == floodBroker {
		f.questItem("case:"+floodLift, 1)
		f.Progress.Message = f.secondToll.hearing.Noon.Flood.Release.Task
		return
	}
	if slices.Contains(noonGuards[:], id) {
		delete(f.Marks, noonGuardActive)
	} else {
		delete(f.Marks, noonHarlActive)
	}
	if f.Marks[noonGuardActive]+f.Marks[noonHarlActive] != 0 {
		return
	}
	d := &f.secondToll.hearing.Noon
	for _, stage := range []struct{ job, step int }{{2, 2}, {3, 1}} {
		q := d.Jobs[stage.job]
		if f.progress(q) == stage.step {
			f.questItem(q.Event, 1)
			f.Progress.Message = f.noonStep(stage.job, stage.step+1).Task
			return
		}
	}
}
