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
	detours                map[int]*roundShift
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
	HomeArc  int     `json:"home_arc,omitempty"`
	HomeWide int     `json:"home_wide,omitempty"`
}
type roundView struct {
	offset     float64
	outbound   bool
	returnTime float64
	Heading    *point `json:"heading,omitempty"`
	Travel     *point `json:"travel,omitempty"`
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

func (w *roundWork) setReturnArc(arc int) {
	w.HomeArc = max(-3, min(3, arc))
	w.HomeWide = arc - w.HomeArc
}

func (w roundWork) returnArc() int {
	return w.HomeArc + w.HomeWide
}

func (f *fieldSession) validRounds(rounds map[string]roundWork) bool {
	for id, j := range rounds {
		if _, ok := f.almanac.rounds.Towns[id]; !ok || j.Start < 0 || j.Offset < 0 || j.Pending < 0 || j.Pending > 4 || (j.Pending > 0 && j.Results[j.Pending-1] != 0) {
			return false
		}
		if j.HomeFrom < 0 || j.HomeFrom > len(j.Results) || j.HomeAt < 0 || (j.HomeFrom == 0) != (j.HomeAt == 0) || (j.HomeFrom > 0 && j.Results[j.HomeFrom-1] == 0) {
			return false
		}
		if j.HomeArc < -3 || j.HomeArc > 3 || j.HomeFrom == 0 && j.HomeArc != 0 {
			return false
		}
		positiveExtension := j.HomeArc == 3 && j.HomeWide >= 1 && j.HomeWide <= 2
		negativeExtension := j.HomeArc == -3 && j.HomeWide <= -1 && j.HomeWide >= -2
		if j.HomeWide != 0 && !positiveExtension && !negativeExtension {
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
func (w *roundShift) prepare(f *fieldSession, center point, offset *point) {
	if w.route != nil {
		return
	}
	if offset == nil {
		offset = &point{-2, 1.08}
	}
	m := f.mesh
	home, _ := m.project(center.add(*offset))
	w.route = append([]point{home}, m.route(home, w.stop.point)...)
	for i := 1; i < len(w.route); i++ {
		w.length += w.route[i-1].dist(w.route[i])
	}
	gap := min(w.length*.2, 1.3)
	w.length -= gap
	stop := w.position(w.length)
	if len(w.route) < 2 || f.hostAt(stop).ID == "" {
		return
	}
	bearing := math.Atan2(stop.Z-w.stop.Z, stop.X-w.stop.X)
	last := len(w.route) - 1
	from := w.route[last-1]
	for i := 1; i <= 12; i++ {
		for _, sign := range []float64{1, -1} {
			angle := bearing + sign*float64(i)*math.Pi/12
			at := w.stop.add(point{math.Cos(angle) * 1.3, math.Sin(angle) * 1.3})
			if f.hostAt(at).ID != "" || !m.clear(from, at) || !m.clear(at, w.stop.point) {
				continue
			}
			w.length += gap + from.dist(at) - from.dist(w.route[last])
			w.route[last] = at
			return
		}
	}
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

func (w *roundShift) homePath(m navMesh, arc int) *roundShift {
	if arc == 0 || len(w.route) < 2 {
		return w
	}
	if path, ok := w.detours[arc]; ok {
		return path
	}
	if w.detours == nil {
		w.detours = make(map[int]*roundShift)
	}
	w.detours[arc] = w
	start := w.position(w.length)
	last := len(w.route) - 2
	reach := min(7., start.dist(w.route[last]))
	if reach < 3 {
		return w
	}
	end := start.toward(w.route[last], reach)
	forward := end.sub(start).mul(1 / reach)
	side := point{-forward.Z, forward.X}.mul(float64(arc) * 1.65)
	out := start.add(side)
	in := end.sub(forward.mul(reach * .36)).add(side.mul(.64))
	path := &roundShift{route: slices.Clone(w.route[:last+1]), length: w.length - reach}
	if end != w.route[last] {
		path.route = append(path.route, end)
	}
	for i := 1; i <= 24; i++ {
		t := float64(i) / 24
		s := 1 - t
		p := end.mul(s * s * s).add(in.mul(3 * s * s * t)).add(out.mul(3 * s * t * t)).add(start.mul(t * t * t))
		previous := path.route[len(path.route)-1]
		if !m.clear(previous, p) {
			return w
		}
		path.length += previous.dist(p)
		path.route = append(path.route, p)
	}
	w.detours[arc] = path
	return path
}

func (f *fieldSession) returnArc(w *roundShift) int {
	best, margin := 0, math.Inf(-1)
	for _, arc := range [...]int{0, 1, -1, 2, -2, 3, -3, 4, -4, 5, -5} {
		path := w.homePath(f.mesh, arc)
		if arc != 0 && path == w {
			continue
		}
		gap := math.Inf(1)
		start := path.position(path.length)
		from := start
		for i := len(path.route) - 2; i >= 0; i-- {
			to := path.route[i]
			for member, p := range f.Members[:f.Progress.Size] {
				room := residentRoom
				if member == f.Leader && f.rider != "" {
					room = 1.5
				}
				room = min(room, start.dist(p), path.route[0].dist(p))
				gap = min(gap, guideClearance(from, to, p)-room)
			}
			from = to
		}
		if gap >= 0 {
			return arc
		}
		if gap > margin {
			best, margin = arc, gap
		}
	}
	return best
}

func (f *fieldSession) refreshRoundDeparture() {
	now := f.Elapsed + float64(f.RestMinutes)
	for place, work := range f.Rounds {
		if work.HomeFrom == 0 || work.HomeAt <= now {
			continue
		}
		town := f.almanac.rounds.Towns[place]
		shift := &town.Shifts[work.HomeFrom-1]
		shift.prepare(f, f.almanac.Places[place].center, town.HomeOffset)
		previous := shift.homePath(f.mesh, work.returnArc())
		if work.HomeAt-now <= previous.length/f.almanac.rounds.Speed {
			continue
		}
		arc := f.returnArc(shift)
		if arc == work.returnArc() {
			continue
		}
		change := (shift.homePath(f.mesh, arc).length - previous.length) / f.almanac.rounds.Speed
		work.setReturnArc(arc)
		work.HomeAt += change
		if work.Pending != 0 {
			work.Start += change
		}
		f.Rounds[place] = work
		f.dirty = true
	}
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
	w.prepare(f, f.almanac.Places[r.Place].center, town.HomeOffset)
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
	if v.returnTime > 0 {
		previous := &town.Shifts[j.HomeFrom-1]
		previous.prepare(f, f.almanac.Places[r.Place].center, town.HomeOffset)
		previous = previous.homePath(f.mesh, j.returnArc())
		left := v.returnTime * b.Speed
		v.point = previous.position(min(left, previous.length))
		heading := previous.position(max(0, min(left, previous.length)-.25)).sub(v.point)
		if left >= previous.length {
			v.Heading = &heading
		} else {
			v.Travel = &heading
		}
		v.Arrived, v.outbound = false, false
		offset = 0
	} else if direction != 0 {
		ahead := w.position(max(0, min(w.length, offset+direction*.25)))
		heading := ahead.sub(v.point)
		v.Heading = &heading
	} else if offset > 0 && offset < w.length {
		step := .25
		if !v.Active && !v.outbound {
			step = -.25
		}
		travel := w.position(max(0, min(w.length, offset+step))).sub(v.point)
		v.Travel = &travel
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
	shift := &f.almanac.rounds.Towns[r.Place].Shifts[v.Watch]
	if j.Pending == 0 {
		j.HomeFrom = v.Watch + 1
		j.setReturnArc(f.returnArc(shift))
		path := shift.homePath(f.mesh, j.returnArc())
		j.HomeAt = f.Elapsed + float64(f.RestMinutes) + f.almanac.rounds.Turn + path.length/f.almanac.rounds.Speed
	}
	if name := shift.pattern; name != "" && j.Pending == 0 {
		f.Progress.Message += " • Learned " + name
	}
	f.Rounds[r.Place] = j
	f.dirty = true
}
