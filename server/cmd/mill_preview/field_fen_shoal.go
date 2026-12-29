package main

import (
	"fmt"
	"math"
)

const (
	shoalQuest   = "side_shoal"
	shoalActive  = shoalQuest + ":school"
	shoalSecured = shoalQuest + ":secured"
	shoalBlocked = shoalQuest + ":blocked"
	shoalSaved   = shoalQuest + ":saved"
	shoalX       = shoalQuest + ":x"
	shoalZ       = shoalQuest + ":z"
)

type fenShoal struct {
	sideBrief
	Bounds                            fieldRect
	Radius, Catch                     float64
	Booms                             [][]fieldRect
	Sluice, Reset, Choose             jobPrompt
	Schools                           []swimRun
	Banks, Designs                    []string
	Harvest                           []fenHarvest
	Miss, Free, Arrived, Again, Spent string
	nest                              string
}

type swimRun struct {
	Start          point
	Guide, Release jobPrompt
}

type fenHarvest struct {
	Item, Offer, Taken, Result string
}

type shoalView struct {
	point
	Design  int         `json:"design"`
	Nest    int         `json:"nest"`
	School  int         `json:"school"`
	Saved   int         `json:"saved"`
	Habitat int         `json:"habitat"`
	Active  bool        `json:"active"`
	Secured bool        `json:"secured"`
	Blocked bool        `json:"blocked"`
	Ready   bool        `json:"ready"`
	Target  string      `json:"target"`
	Radius  float64     `json:"radius"`
	Catch   float64     `json:"catch"`
	Booms   []fieldRect `json:"booms,omitempty"`
}

func (f *fieldSession) initFenShoal(dir, previous string) error {
	var d struct {
		Home string `json:"fen_shoal"`
		Fish fenShoal
	}
	if err := f.loadLocalJobs(dir, "fen_shoal", "fen_shoal", &d); err != nil {
		return err
	}
	a := &d.Fish
	if d.Home != f.grovewalk.Home || a.ID != shoalQuest || a.Level != 9 || a.Previous != previous || len(a.Schools) != 3 || len(a.Banks) != 2 || len(a.Designs) != 2 || len(a.Booms) != 2 || len(a.Harvest) != 2 || len(a.Choose.Choices) != 2 || a.Sluice.Site != a.Reset.Site || a.Miss == "" || a.Free == "" || a.Arrived == "" || a.Again == "" || a.Spent == "" || a.Radius <= 0 || a.Catch <= 0 || min(a.Bounds.W, a.Bounds.D) <= a.Radius*2 {
		return fmt.Errorf("invalid fen shoal")
	}
	stops := []jobPrompt{a.Sluice, a.Reset, a.Choose}
	for i, h := range a.Harvest {
		if h.Item == "" || h.Offer == "" || h.Taken == "" || h.Result == "" || a.Banks[i] == "" || a.Designs[i] == "" || len(a.Booms[i]) != 2 {
			return fmt.Errorf("invalid bank %d", i+1)
		}
	}
	for _, r := range a.Schools {
		target := f.place(r.Guide.Site)
		if r.Guide.Site != r.Release.Site || len(r.Guide.Choices) != 2 || !a.Bounds.inside(r.Start) || !a.Bounds.inside(target.point) || r.Start.dist(target.point) <= a.Catch {
			return fmt.Errorf("invalid mudfish run %s", r.Guide.Site)
		}
		for _, path := range a.Booms {
			for _, b := range path {
				if b.inside(r.Start) || b.inside(target.point) || min(b.W, b.D) <= 0 {
					return fmt.Errorf("obstructed mudfish run %s", target.ID)
				}
			}
		}
		stops = append(stops, r.Guide, r.Release)
	}
	a.nest = previous + ":nest"
	f.grovewalk.fish = a
	return f.addSide(&localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, state: a.state, task: a.task, advance: a.advance, service: a.harvest}, stops...)
}

func (a *fenShoal) view(f *fieldSession) shoalView {
	v := shoalView{Design: min(2, max(1, f.Marks["grovewalk_design"])), Nest: min(2, max(1, f.Marks[a.nest])), School: f.Marks[shoalActive], Saved: f.Marks[shoalSaved], Radius: a.Radius, Catch: a.Catch}
	if f.done(a.ID) {
		v.Habitat = f.Marks[a.ID+":habitat"]
		v.Ready = v.Habitat > 0 && f.Marks["picked:"+a.ID] < f.provisionDay()
	} else if v.School >= 1 && v.School <= len(a.Schools) {
		v.Active = true
		v.Target = a.Schools[v.School-1].Guide.Site
		v.Booms = a.Booms[v.Design-1]
		v.Secured = f.Marks[shoalSecured] > 0
		v.Blocked = f.Marks[shoalBlocked] > 0
		v.point = point{float64(f.Marks[shoalX]) / 1000, float64(f.Marks[shoalZ]) / 1000}
	}
	return v
}
func (a *fenShoal) state(f *fieldSession) any { return a.view(f) }

func (f *fieldSession) placeSchool(p point) {
	f.Marks[shoalX] = int(math.Round(p.X * 1000))
	f.Marks[shoalZ] = int(math.Round(p.Z * 1000))
	f.dirty = true
}

func (a *fenShoal) start(f *fieldSession, school int) {
	f.Marks[shoalActive] = school
	delete(f.Marks, shoalBlocked)
	delete(f.Marks, shoalSecured)
	f.placeSchool(a.Schools[school-1].Start)
}

func (a *fenShoal) slide(v shoalView, fish, move point) (point, bool) {
	mid := a.Bounds
	next := fish.add(move)
	next.X = min(mid.X+mid.W/2, max(mid.X-mid.W/2, next.X))
	next.Z = min(mid.Z+mid.D/2, max(mid.Z-mid.D/2, next.Z))
	for _, b := range v.Booms {
		if b.inside(point{next.X, fish.Z}) {
			next.X = fish.X
		}
		if b.inside(next) {
			next.Z = fish.Z
		}
	}
	return next, next.dist(fish.add(move)) > .0001
}

func (a *fenShoal) wade(f *fieldSession, from, to point) {
	if from == to || f.errandID() != f.grovewalk.Home || f.Marks[shoalSecured] > 0 || f.inBattle() {
		return
	}
	v := a.view(f)
	if !v.Active || closestOnSegment(from, to, v.point).dist(v.point) > v.Radius {
		return
	}
	fish := v.point
	target := f.place(v.Target)
	steps := max(1, int(math.Ceil(from.dist(to)/.1)))
	delta := to.sub(from).mul(1 / float64(steps))
	stride := from.dist(to) / float64(steps)
	for range steps {
		ray := fish.sub(from)
		length := fish.dist(from)
		from = from.add(delta)
		alignment := along(ray, delta)
		if length < .0001 || alignment <= 0 {
			continue
		}
		push := min(stride, v.Radius-fish.dist(from))
		if push <= 0 {
			continue
		}
		move := ray.mul(push / length)
		if alignment > .95*length*stride {
			move = delta.mul(push / stride)
		}
		var hit bool
		fish, hit = a.slide(v, fish, move)
		if hit {
			if f.Marks[shoalBlocked] == 0 {
				f.Progress.Message = a.Miss
			}
			f.Marks[shoalBlocked] = 1
		} else {
			delete(f.Marks, shoalBlocked)
		}
		if fish.dist(target.point) <= v.Catch {
			delete(f.Marks, shoalBlocked)
			f.Marks[shoalSecured] = 1
			f.Progress.Message = a.Arrived + " " + target.Name
			break
		}
	}
	f.placeSchool(fish)
}

func (a *fenShoal) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	s := jobStep{mode: "shoal", index: f.Marks[a.ID+":version"]}
	switch {
	case v.Active:
		run := a.Schools[v.School-1]
		if v.Secured {
			s.jobPrompt = run.Release
			s.mode = "release"
		} else if requested == a.Reset.Site {
			s.jobPrompt = a.Reset
			s.mode = "reset"
		} else {
			s.jobPrompt = run.Guide
			s.mode = "guide"
			s.anyChoice = true
			if v.Blocked {
				s.Line = a.Miss + " " + s.Line
			}
		}
	case v.Saved == 0:
		s.jobPrompt = a.Sluice
		s.Line = a.Designs[v.Design-1] + " " + a.Banks[v.Nest-1] + " " + s.Line
	case f.Marks[a.ID+":habitat"] == 0:
		s.jobPrompt = a.Choose
		s.anyChoice = true
	default:
		s = f.jobFinish(&a.homelandJob, a.Host)
		if h := f.Marks[a.ID+":habitat"]; h > 0 && h <= len(a.Harvest) {
			s.Line += " " + a.Harvest[h-1].Result
		}
	}
	return s
}

func (a *fenShoal) advance(f *fieldSession, s jobStep, k int) string {
	v := a.view(f)
	f.questItem(a.ID+":version", 1)
	switch s.mode {
	case "release":
		f.Marks[shoalSaved] |= 1 << (v.School - 1)
		switch f.Marks[shoalSaved] {
		case 7:
			for _, key := range []string{shoalActive, shoalSecured, shoalBlocked, shoalX, shoalZ} {
				delete(f.Marks, key)
			}
		case 3:
			a.start(f, 3)
		default:
			a.start(f, 3-v.School)
		}
		return a.Free + " "
	case "guide", "reset":
		if s.mode == "reset" || k == 1 {
			a.start(f, v.School)
			return a.Again + " "
		}
	default:
		if v.Saved == 0 {
			a.start(f, v.Nest)
		} else {
			f.Marks[a.ID+":habitat"] = k + 1
		}
	}
	return ""
}

func (a *fenShoal) harvest(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Choose.Site {
		return ""
	}
	v := a.view(f)
	if v.Habitat < 1 || v.Habitat > len(a.Harvest) {
		return ""
	}
	if !v.Ready {
		return a.Spent
	}
	h := a.Harvest[v.Habitat-1]
	if use {
		f.give(h.Item, 1)
		f.Marks["picked:"+a.ID] = f.provisionDay()
		f.Progress.Message = h.Taken
	}
	return h.Offer
}
