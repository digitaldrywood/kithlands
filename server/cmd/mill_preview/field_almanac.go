package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A minute of daylight passes per active second. Resting advances only
// the celestial clock. Gathering, enemies and crops still use Elapsed.
type almanac struct {
	Traditions traditionBook `json:"traditions"`
	rounds     roundBook
	roadFronts [8]map[string]string
	Circles    map[string]streetCircle `json:"circles"`
	Reward     int                     `json:"reward"`
	Watches    []watchPeriod           `json:"watches"`
	Places     map[string]habitat      `json:"places"`
}
type watchPeriod struct {
	Name string `json:"name"`
	Hour int    `json:"hour"`
	Work string `json:"work"`
}
type habitat struct {
	Name    string   `json:"name"`
	Animal  string   `json:"animal"`
	Model   string   `json:"model"`
	Watch   int      `json:"watch"`
	Hint    string   `json:"hint"`
	Note    string   `json:"note"`
	Weather []string `json:"weather"`
	Meeting string   `json:"meeting"`
	center  point
}
type calendar struct {
	Openings      []string             `json:"openings,omitempty"`
	Rounds        map[string]roundWork `json:"rounds,omitempty"`
	Recollections map[string]int       `json:"recollections,omitempty"`
	RestMinutes   int                  `json:"rest_minutes,omitempty"`
	SkyLook       string               `json:"sky_look,omitempty"`
	Sightings     []string             `json:"sightings,omitempty"`
}
type skyReport struct {
	Openings   []string          `json:"openings,omitempty"`
	Work       *workVisit        `json:"work,omitempty"`
	Instructor *roundView        `json:"instructor,omitempty"`
	Day        int               `json:"day"`
	Minute     int               `json:"minute"`
	Watch      int               `json:"watch"`
	Place      string            `json:"place"`
	Weather    string            `json:"weather"`
	RoadFronts map[string]string `json:"road_fronts,omitempty"`
	Next       string            `json:"next"`
	Change     int               `json:"change"`
	Look       string            `json:"look"`
	Shelter    bool              `json:"shelter"`
	Gather     bool              `json:"gather,omitempty"`
	Mementos   map[string]int    `json:"mementos,omitempty"`
	Present    bool              `json:"present"`
	Seen       []string          `json:"seen"`
}

func (f *fieldSession) initAlmanac(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_almanac.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &f.almanac); err != nil {
		return err
	}
	a := f.almanac
	if a.Reward <= 0 || len(a.Watches) != 4 || len(a.Places) != len(f.storyDefs)+len(f.wild.Regions)+4 {
		return fmt.Errorf("invalid almanac")
	}
	for i, w := range a.Watches {
		if w.Name == "" || w.Work == "" || w.Hour < 0 || w.Hour >= 24 || i > 0 && w.Hour <= a.Watches[i-1].Hour {
			return fmt.Errorf("invalid watch %d", i)
		}
	}
	centers := map[string]fieldSite{"vale": f.place("camp"), "delta": f.place("sun_camp"), "reach": f.place("reach_camp"), "coal": f.place("coal_camp")}
	if d := &f.secondToll.basin; len(d.Jobs) > 0 {
		centers["basin"] = f.place("basin_hut")
		a.Places["basin"] = d.Habitat
	}
	if d := &f.secondToll.wood; len(d.Jobs) > 0 {
		centers["wood"] = f.place("wood_cot")
		a.Places["wood"] = d.Habitat
	}
	if d := &f.secondToll.shelf; len(d.Jobs) > 0 {
		centers["shelf"] = f.place("shelf_inn")
		a.Places["shelf"] = d.Habitat
	}
	for _, d := range f.storyDefs {
		centers[d.ID] = fieldSite{point: d.Start.add(point{1, 0}), Name: "arrival square"}
	}
	for _, region := range f.wild.Regions {
		centers[region.ID] = f.place(region.ID + "_camp")
	}
	for id, center := range centers {
		h := a.Places[id]
		if h.Name == "" || h.Animal == "" || h.Note == "" || h.Hint == "" || h.Watch < 0 || h.Watch >= len(a.Watches) || len(h.Weather) != len(a.roadFronts) || !slices.Contains([]string{"Hare", "Newt", "Crab", "Fox"}, h.Model) {
			return fmt.Errorf("invalid habitat %s", id)
		}
		for _, sky := range h.Weather {
			if !slices.Contains([]string{"Fair", "Rain", "Storm", "Mist", "Breeze", "Ash", "Snow", "Swell", "Clear tide"}, sky) {
				return fmt.Errorf("unknown weather %q at %s", sky, id)
			}
		}
		h.center, h.Meeting = center.point, center.Name
		a.Places[id] = h
	}
	for slot := range f.almanac.roadFronts {
		fronts := make(map[string]string, len(f.wild.Regions)+1)
		for _, region := range f.wild.Regions {
			fronts[region.ID] = a.Places[region.ID].Weather[slot]
		}
		fronts["delta"] = a.Places["delta"].Weather[slot]
		fronts["coal"] = a.Places["coal"].Weather[slot]
		fronts["reach"] = a.Places["reach"].Weather[slot]
		if h, ok := a.Places["basin"]; ok {
			fronts["basin"] = h.Weather[slot]
		}
		if h, ok := a.Places["wood"]; ok {
			fronts["wood"] = h.Weather[slot]
		}
		if h, ok := a.Places["shelf"]; ok {
			fronts["shelf"] = h.Weather[slot]
		}
		f.almanac.roadFronts[slot] = fronts
	}
	// Stable content travels with the initial world, not every movement frame.
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(f.raw, &raw); err != nil {
		return err
	}
	if err = f.readCircles(dir); err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(f.almanac.Circles)) {
		center := a.Places[id].center.add(f.almanac.Circles[id].point)
		f.residents = append(f.residents, center.add(point{X: -.74}), center.add(point{X: .74}))
	}
	if err = f.readTraditions(dir); err != nil {
		return err
	}
	raw["almanac"], err = json.Marshal(f.almanac)
	if err != nil {
		return err
	}
	f.raw, err = json.Marshal(raw)
	return err
}

func (f *fieldSession) validCalendar(c calendar) bool {
	if !f.validRounds(c.Rounds) {
		return false
	}
	for id, mark := range c.Recollections {
		if _, ok := f.almanac.Circles[id]; !ok || mark == 0 || mark < -2 || mark > 2 {
			return false
		}
	}
	for i, id := range c.Openings {
		d, ok := f.almanac.Traditions.Towns[id]
		if !ok || c.Recollections[d.Source] >= 0 || slices.Contains(c.Openings[:i], id) {
			return false
		}
	}
	if c.RestMinutes < 0 || c.RestMinutes > 1<<30 || !slices.Contains([]string{"", "auto", "sun", "moon", "rain"}, c.SkyLook) {
		return false
	}
	for i, id := range c.Sightings {
		if _, ok := f.almanac.Places[id]; !ok || slices.Contains(c.Sightings[:i], id) {
			return false
		}
	}
	return true
}

func (f *fieldSession) skyReport() skyReport {
	total := 8*60 + int(min(f.Elapsed, 1<<29)) + f.RestMinutes
	day, minute := total/1440, total%1440
	id := f.homelandID()
	onRoad := false
	if id == "" {
		id = "vale"
		if f.inBasin(f.anchor()) {
			id = "basin"
		} else if f.inShelf(f.anchor()) {
			id = "shelf"
		} else if f.inWood(f.anchor()) {
			id = "wood"
		} else if f.inCoal(f.anchor()) || f.inChoir(f.anchor()) {
			id = "coal"
		} else if f.inShoals(f.anchor()) || f.inMint(f.anchor()) || f.wild.Reach.inside(f.anchor()) {
			id = "reach"
		} else if f.wild.Delta.Sunwash.inside(f.anchor()) {
			id = "delta"
		} else if f.wild.Wilderness.inside(f.anchor()) {
			nearest := 1e9
			for _, r := range f.wild.Regions {
				d := f.anchor().Z - r.Z
				if d*d < nearest {
					nearest = d * d
					id = r.ID
				}
			}
		}
		onRoad = id != "vale"
	}
	h := f.almanac.Places[id]
	w := len(f.almanac.Watches) - 1
	for i, a := range f.almanac.Watches {
		if minute >= a.Hour*60 {
			w = i
		}
	}
	// Regional fronts move every three hours. A day shifts the pattern
	// independently of the time of day, with the next front crossing midnight.
	weatherSlot := func(clock int) int {
		return ((clock+60)/180 + clock/1440) % len(h.Weather)
	}
	next := (total+60)/180*180 + 120
	if boundary := (day + 1) * 1440; next > boundary {
		next = boundary
	}
	quiet := f.Contract == nil && f.Casting.Remaining <= 0 && f.gathering == "" && f.engaging == "" && f.Progress.HP[f.Leader] > 0
	for _, foe := range f.Foes {
		if foe.Chasing {
			quiet = false
			break
		}
	}
	near := f.anchor().dist(h.center) <= 5.9
	shelter := false
	if quiet {
		if near || f.canSwap() {
			shelter = true
		} else if id != "vale" && id != "delta" && !f.wild.Wilderness.inside(f.anchor()) {
			cot := f.place("cot_" + id)
			shelter = f.anchor().dist(cot.point) <= 3.3 && f.mesh.clear(f.anchor(), cot.point)
		}
	}
	slot := weatherSlot(total)
	out := skyReport{
		Day: day + 1, Minute: minute, Watch: w, Place: id,
		Weather: h.Weather[slot], Next: h.Weather[weatherSlot(next)], Change: next % 1440, Look: f.SkyLook,
		Shelter: shelter, Present: quiet && near && h.Watch == w, Seen: f.Sightings,
		Gather: quiet && near, Mementos: f.Recollections,
	}
	if onRoad {
		out.RoadFronts = f.almanac.roadFronts[slot]
	}
	f.reportRound(&out, quiet)
	f.reportTradition(&out)
	return out
}

func (f *fieldSession) skyAction(action string) {
	report := f.skyReport()
	switch {
	case strings.HasPrefix(action, "work:"):
		f.traditionAction(report, action)
		return
	case strings.HasPrefix(action, "round:"):
		f.roundAction(report, action)
		return
	case strings.HasPrefix(action, "circle:"):
		f.circleAction(report, action)
		return
	case strings.HasPrefix(action, "look:"):
		mode := strings.TrimPrefix(action, "look:")
		if !slices.Contains([]string{"auto", "rain", "sun", "moon"}, mode) {
			return
		}
		f.SkyLook = mode
	case action == "observe:"+report.Place:
		if !report.Present || slices.Contains(f.Sightings, report.Place) {
			return
		}
		h := f.almanac.Places[report.Place]
		f.Sightings = append(f.Sightings, report.Place)
		f.Gold += f.almanac.Reward
		f.Progress.Message = fmt.Sprintf("Recorded %s • +%d gold", h.Animal, f.almanac.Reward)
	case report.Shelter:
		i := slices.IndexFunc(f.almanac.Watches, func(w watchPeriod) bool { return strings.EqualFold(w.Name, action) })
		if i < 0 {
			return
		}
		watch := f.almanac.Watches[i]
		advance := (watch.Hour*60 - report.Minute + 1440) % 1440
		if advance == 0 {
			return
		}
		clock := f.Elapsed + float64(f.RestMinutes)
		for id, lesson := range f.Rounds {
			if lesson.Pending != 0 && lesson.HomeAt > clock {
				lesson.Start -= min(float64(advance), lesson.HomeAt-clock)
				f.Rounds[id] = lesson
			}
		}
		f.RestMinutes += advance
		f.Progress.Message = "Rested until " + strings.ToLower(watch.Name) + "."
	default:
		return
	}
	f.dirty = true
}
