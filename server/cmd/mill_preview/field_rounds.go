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

type roundBook struct {
	Speed, Pause, Turn float64
	Training           int
	Towns              map[string]roundTown
}
type roundTown struct {
	Guide      string
	HomeOffset *point `json:"home_offset,omitempty"`
	Shifts     []roundShift
}
type roundShift struct {
	pattern                string
	Site, Trade, Item, Tip string
	stop                   fieldSite
	route                  []point
	length                 float64
}

// Pending lessons survive a change of watch, travel or a cold reload.
// Only the accepted route is persisted, never a frame-by-frame position.
type roundWork struct {
	Pending  int     `json:"pending"` // 1-based, 0 if off duty
	Start    float64 `json:"start"`
	Offset   float64 `json:"offset"`
	Results  [4]int  `json:"results"`
	HomeFrom int     `json:"home_from,omitempty"`
	HomeAt   float64 `json:"home_at,omitempty"`
}
type roundView struct {
	offset     float64
	outbound   bool
	returnTime float64
	Heading    *point `json:"heading,omitempty"`
	point
	Name     string  `json:"name"`
	Stop     string  `json:"stop"`
	Trade    string  `json:"trade"`
	Tip      string  `json:"tip"`
	Prize    string  `json:"prize"`
	Training int     `json:"training"`
	Watch    int     `json:"watch"`
	Active   bool    `json:"active"`
	Arrived  bool    `json:"arrived"`
	Can      bool    `json:"can"`
	Result   int     `json:"result"`
	Count    int     `json:"count"`
	Distance int     `json:"distance"`
	DX       float64 `json:"dx"`
	DZ       float64 `json:"dz"`
}

func (f *fieldSession) initRounds(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_rounds.json"))
	if err != nil {
		return err
	}
	b := &f.almanac.rounds
	if err = json.Unmarshal(data, b); err != nil {
		return err
	}
	if b.Speed <= 0 || b.Turn <= 0 || b.Turn >= b.Pause || b.Training < 1 || len(b.Towns) != 1+len(f.storyDefs) {
		return fmt.Errorf("invalid rounds")
	}
	for id, t := range b.Towns {
		if t.Guide == "" || len(t.Shifts) != 4 || (id != "vale" && f.hero(id).ID == "") {
			return fmt.Errorf("bad instructor at %s", id)
		}
		if t.HomeOffset != nil {
			home := f.almanac.Places[id].center.add(*t.HomeOffset)
			if at, index := f.mesh.project(home); index < 0 || home.dist(at) > .001 || t.HomeOffset.dist(point{}) > 7 {
				return fmt.Errorf("invalid instructor home at %s", id)
			}
		}
		for i := range t.Shifts {
			w := &t.Shifts[i]
			site := w.Site
			if id != "vale" {
				if site == "hall" {
					site = storyDef{ID: id}.stepID(-2)
				} else {
					site += "_" + id
				}
			}
			w.stop = f.place(site)
			if w.stop.ID == "" || w.Tip == "" || !slices.Contains(f.economy.Professions, w.Trade) || f.material(w.Item).ID == "" {
				return fmt.Errorf("invalid lesson %s %q %s %s %s", id, site, w.stop.Name, w.Trade, w.Item)
			}
		}
	}
	if err := f.bindPatterns(); err != nil {
		return err
	}
	return f.checkTraditionGoods()
}

func (f *fieldSession) validRounds(rounds map[string]roundWork) bool {
	for id, j := range rounds {
		if _, ok := f.almanac.rounds.Towns[id]; !ok || j.Start < 0 || j.Offset < 0 || j.Pending < 0 || j.Pending > 4 || (j.Pending > 0 && j.Results[j.Pending-1] != 0) {
			return false
		}
		if j.HomeFrom < 0 || j.HomeFrom > len(j.Results) || j.HomeAt < 0 || (j.HomeFrom == 0) != (j.HomeAt == 0) || (j.HomeFrom > 0 && j.Results[j.HomeFrom-1] == 0) {
			return false
		}
		for _, n := range j.Results {
			if n < 0 || n > 2 {
				return false
			}
		}
	}
	return true
}

// Build at most one static route per settlement and watch, leaving the
// actual merchant and quest interaction targets untouched.
func (w *roundShift) prepare(m navMesh, center point, offset *point) {
	if w.route != nil {
		return
	}
	if offset == nil {
		offset = &point{-2, 1.08}
	}
	home, _ := m.project(center.add(*offset))
	w.route = append([]point{home}, m.route(home, w.stop.point)...)
	for i := 1; i < len(w.route); i++ {
		w.length += w.route[i-1].dist(w.route[i])
	}
	w.length -= min(w.length*.2, 1.3)
}

func (w *roundShift) position(offset float64) point {
	at := w.route[0]
	for _, p := range w.route[1:] {
		d := at.dist(p)
		if d > offset {
			return at.toward(p, offset)
		}
		at = p
		offset -= d
	}
	return at
}

func (f *fieldSession) reportRound(r *skyReport, quiet bool) {
	b := f.almanac.rounds
	town, ok := b.Towns[r.Place]
	if !ok {
		return
	}
	j := f.Rounds[r.Place]
	watch := r.Watch
	if j.Pending != 0 {
		watch = j.Pending - 1
	}
	w := &town.Shifts[watch]
	w.prepare(f.mesh, f.almanac.Places[r.Place].center, town.HomeOffset)
	v := &roundView{
		Name: town.Guide, Stop: w.stop.Name, Watch: watch, Trade: w.Trade,
		Tip: w.Tip, Training: b.Training, Prize: f.material(w.Item).Name,
		Active: j.Pending != 0, Result: j.Results[watch],
	}
	for _, n := range j.Results {
		if n != 0 {
			v.Count++
		}
	}
	// A loop starts in the square, pauses at work, then walks back.
	half := b.Pause + w.length/b.Speed
	elapsed := float64((r.Minute+1440-f.almanac.Watches[r.Watch].Hour*60)%1440) + f.Elapsed - math.Floor(f.Elapsed)
	clock := f.Elapsed + float64(f.RestMinutes)
	v.returnTime = max(0, j.HomeAt-clock)
	remaining := float64((f.almanac.Watches[(r.Watch+1)%4].Hour-f.almanac.Watches[r.Watch].Hour+24)%24)*60 - elapsed
	if j.HomeFrom != 0 {
		elapsed = min(elapsed, max(0, clock-j.HomeAt))
	}
	phase := math.Mod(elapsed, half*2)
	if remaining+phase < 2*half {
		phase = 0
	}
	offset := max(0, phase-b.Pause) * b.Speed
	if phase >= half {
		offset = w.length - max(0, phase-half-b.Pause)*b.Speed
	}
	if v.Active {
		offset = j.Offset + max(0, f.Elapsed-j.Start)*b.Speed
	}
	offset = max(0, min(w.length, offset))
	v.point = w.position(offset)
	v.Arrived = offset >= w.length
	v.outbound = phase > b.Pause && phase < half
	var direction float64
	switch {
	case v.Active && f.Elapsed <= j.Start && !v.Arrived:
		direction = 1
	case !v.Active:
		until := b.Pause - phase
		direction = 1
		if phase >= half {
			until += half
			direction = -1
		}
		if until < 0 || until > b.Turn {
			direction = 0
		}
	}
	if direction != 0 {
		ahead := w.position(max(0, min(w.length, offset+direction*.25)))
		heading := ahead.sub(v.point)
		v.Heading = &heading
	}
	if v.returnTime > 0 {
		previous := &town.Shifts[j.HomeFrom-1]
		previous.prepare(f.mesh, f.almanac.Places[r.Place].center, town.HomeOffset)
		left := v.returnTime * b.Speed
		v.point = previous.position(min(left, previous.length))
		v.Heading = nil
		if left >= previous.length {
			heading := previous.position(max(0, previous.length-.25)).sub(v.point)
			v.Heading = &heading
		}
		v.Arrived, v.outbound = false, false
		offset = 0
	}
	displacement := w.position(w.length).sub(f.anchor())
	v.DX, v.DZ = displacement.X, displacement.Z
	v.Distance = int(math.Ceil(math.Hypot(v.DX, v.DZ)))
	nearby := quiet && f.anchor().dist(v.point) <= 3.3 && f.mesh.clear(f.anchor(), v.point)
	v.Can = v.Result == 0 && ((v.Active && v.Arrived && nearby) || (!v.Active && (r.Gather || nearby)))
	if w.pattern != "" && v.Result == 0 {
		v.Tip = "Learn " + w.pattern + " with either reward. " + v.Tip
	}
	r.Instructor = v
	v.offset = offset
}

func (f *fieldSession) roundAction(r skyReport, action string) {
	v := r.Instructor
	if v == nil {
		return
	}
	verb, ok := strings.CutPrefix(action, fmt.Sprintf("round:%s:%d:", r.Place, v.Watch))
	if !ok {
		return
	}
	if !v.Can {
		return
	}
	j := f.Rounds[r.Place]
	switch {
	case !v.Active && verb == "join":
		j.Pending = v.Watch + 1
		j.Start, j.Offset = f.Elapsed+v.returnTime, v.offset
		if !v.Arrived && !v.outbound {
			j.Start += f.almanac.rounds.Turn
		}
		f.Progress.Message = fmt.Sprintf("Meet %s at %s • L for guild rounds", v.Name, v.Stop)
	case v.Active && verb == "train":
		j.Results[v.Watch] = 1
		j.Pending = 0
		xp := f.practice(v.Trade, v.Training)
		f.Progress.Message = fmt.Sprintf("%s • +%d %s practice", v.Name, xp, v.Trade)
	case v.Active && verb == "supply":
		j.Results[v.Watch] = 2
		j.Pending = 0
		f.give(f.almanac.rounds.Towns[r.Place].Shifts[v.Watch].Item, 1)
		f.Progress.Message = v.Name + " • Received " + v.Prize
	default:
		return
	}
	if f.Rounds == nil {
		f.Rounds = map[string]roundWork{}
	}
	shift := f.almanac.rounds.Towns[r.Place].Shifts[v.Watch]
	if j.Pending == 0 {
		j.HomeFrom = v.Watch + 1
		j.HomeAt = f.Elapsed + float64(f.RestMinutes) + f.almanac.rounds.Turn + shift.length/f.almanac.rounds.Speed
	}
	if name := shift.pattern; name != "" && j.Pending == 0 {
		f.Progress.Message += " • Learned " + name
	}
	f.Rounds[r.Place] = j
	f.dirty = true
}
