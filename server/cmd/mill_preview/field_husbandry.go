package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type shoalRule struct {
	Name                   string
	Pulls                  []int
	Marks, Land, ReleaseXP int
}
type husbandryBook struct {
	Demand struct {
		Units, Seconds int
		Wholesale      map[string]int
	}
	Irrigation     struct{ Draws, Seconds int }
	Prospecting    seamBook
	Waters         map[string]shoalRule
	Channels       map[string]int
	Guide, Nursery string
	Rotation       int
}
type lineRun struct {
	WickUsed                           bool `json:"wick_used,omitempty"`
	Survey                             bool `json:"survey,omitempty"`
	GlassUsed                          bool `json:"glass_used,omitempty"`
	Turn, Offset, Step, Tension, Marks int
	Lesson                             string `json:",omitempty"`
	ReleaseFor                         string `json:"release_for,omitempty"`
}
type channels struct {
	Turn, Start, Wet, Moves int
	Prize, Rotated          bool
}
type farmPlay struct {
	Board   bool   `json:"board,omitempty"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Icon    string `json:"icon"`
	Detail  string `json:"detail"`
	Command string `json:"command,omitempty"`
	First   string `json:"first,omitempty"`
	Second  string `json:"second,omitempty"`
	Wet     int    `json:"wet,omitempty"`
	Tension int    `json:"tension,omitempty"`
	Pull    int    `json:"pull,omitempty"`
}

func (f *fieldSession) readHusbandry(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_husbandry.json"))
	if err != nil {
		return err
	}
	b := &f.economy.Husbandry
	if err = json.Unmarshal(raw, b); err != nil {
		return err
	}
	if b.Irrigation.Draws < 1 || b.Irrigation.Seconds < 1 || b.Rotation < 1 || b.Guide == "" || b.Nursery == "" || len(b.Waters) == 0 {
		return fmt.Errorf("missing husbandry rules")
	}
	if b.Demand.Units < 1 || b.Demand.Seconds < 1 || len(b.Demand.Wholesale) == 0 {
		return fmt.Errorf("missing crop demand")
	}
	for id, price := range b.Demand.Wholesale {
		if f.seed(id).Stock == "" || price <= 0 || price >= f.material(id).Value {
			return fmt.Errorf("bad surplus price for %s", id)
		}
	}
	if d := f.secondToll.shoals.sitting; d != nil {
		b.Waters[d.Pool] = d.Water
		b.Waters[d.Bank] = d.School
	}
	for site, w := range b.Waters {
		if f.economy.Nodes[site].Profession != "Fishing" || w.Name == "" || len(w.Pulls) < 3 || w.Marks < 1 || w.Marks > len(w.Pulls) || w.Land < 1 || w.ReleaseXP < 1 {
			return fmt.Errorf("bad fishing site %s", site)
		}
		for _, p := range w.Pulls {
			if p < -2 || p > 2 {
				return fmt.Errorf("bad pull at %s", site)
			}
		}
	}
	for _, s := range f.economy.Seeds {
		if n := b.Channels[s.ID]; n < 1 || n > 6 {
			return fmt.Errorf("invalid channels for %s", s.ID)
		}
	}
	return f.checkSeams()
}
func (f *fieldSession) nextFarmTurn() int { f.FarmTurn++; f.dirty = true; return f.FarmTurn }

func (f *fieldSession) hook(site string) {
	w, ok := f.economy.Husbandry.Waters[site]
	if !ok {
		return
	}
	if f.Lines == nil {
		f.Lines = map[string]lineRun{}
	}
	n := f.nextFarmTurn()
	offset := int((uint64(f.Seed) + uint64(n)) % uint64(len(w.Pulls)))
	lesson := f.lessonLine(site)
	if lesson == "" {
		lesson = f.currentLine(site)
	}
	f.Lines[site] = lineRun{Turn: n, Offset: offset, Tension: 4, Lesson: lesson, Survey: f.frySurvey(site), ReleaseFor: f.releaseOwner(site)}
	f.Progress.Message += " • Second bite · Garden / Fish"
}

func (f *fieldSession) fishingLineReady(id string) bool {
	line, ok := f.Lines[id]
	return ok && line.valid(f.economy.Husbandry.Waters[id]) && (f.Refill[id] > f.Elapsed || line.ReleaseFor != "" && line.ReleaseFor == f.releaseOwner(id))
}

func (r lineRun) valid(w shoalRule) bool {
	return r.Turn > 0 && r.Offset >= 0 && r.Offset < len(w.Pulls) && r.Step >= 0 && r.Step <= len(w.Pulls) &&
		r.Marks >= 0 && r.Marks <= r.Step && r.Tension > 0 && r.Tension < 8
}

func (f *fieldSession) drawLine(id string, turn int, op string) {
	r, ok := f.Lines[id]
	w := f.economy.Husbandry.Waters[id]
	if !ok || turn != r.Turn || !r.valid(w) {
		return
	}
	if r.Step < len(w.Pulls) {
		pull := w.Pulls[(r.Offset+r.Step)%len(w.Pulls)]
		switch op {
		case "a":
			r.Tension += pull + 2
		case "b":
			r.Tension += pull - 2
		default:
			return
		}
		r.Turn = f.nextFarmTurn()
		r.Step++
		if (r.Tension <= 0 || r.Tension >= 8) && !r.GlassUsed && f.fryBank() == id {
			r.Tension = min(7, max(1, r.Tension))
			r.GlassUsed = true
			f.Lines[id] = r
			f.Progress.Message = f.secondToll.pier.fry.Used
			return
		}
		if r.Tension <= 0 || r.Tension >= 8 {
			delete(f.Lines, id)
			f.Progress.Message = "The fish slipped away. Your first catch is safe."
			if r.Lesson != "" && r.Lesson == f.currentLine(id) {
				f.Progress.Message = f.studiesB.current.Again
			}
			return
		}
		corrected := f.adjustWick(&r)
		if r.Tension >= 3 && r.Tension <= 5 {
			r.Marks++
		}
		f.Lines[id] = r
		f.Progress.Message = fmt.Sprintf("Line tension %d • Steady pulls %d / %d", r.Tension, min(r.Marks, w.Marks), w.Marks)
		if corrected {
			f.Progress.Message = f.assay.Float.Correct + " " + f.Progress.Message
		}
		return
	}
	item := f.economy.Nodes[id].Item
	switch op {
	case "a":
		land := f.nineLand(id, r, w)
		f.give(item, land)
		f.Progress.Message = fmt.Sprintf("Landed %d %s", land, f.material(item).Name)
		if land > w.Land {
			f.Progress.Message += " • " + f.story("alden").Chronicle.Nine.Fish
		}
		f.landSittingFish(id)
		f.landSittingSchool(id, r.Marks >= w.Marks)
		f.landLessonFish(r.Lesson, id)
		f.landCurrent(r.Lesson, id)
		f.releaseProof(id, r, false)
	case "b":
		xp := f.practice("Fishing", w.ReleaseXP)
		f.Progress.Message = fmt.Sprintf("Released • Fishing +%d", xp)
		if r.Marks >= w.Marks {
			scale := f.economy.Specialties["Fishing"].Find
			f.give(scale, 1)
			f.Progress.Message += " • " + f.material(scale).Name
		}
		f.releaseProof(id, r, true)
	default:
		return
	}
	if r.Survey && f.frySurvey(id) {
		f.recordFry(id, op)
	}
	f.refillPlot()
	delete(f.Lines, id)
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: id, Kind: "gather"})
}

// Each tap toggles the gate and its orthogonal neighbours. Scramble by
// applying legal taps from the solved state, making every board reversible.
const allWatered = 511

func sluice(i int) int {
	mask := 1 << i
	if i%3 > 0 {
		mask |= 1 << (i - 1)
	}
	if i%3 < 2 {
		mask |= 1 << (i + 1)
	}
	if i >= 3 {
		mask |= 1 << (i - 3)
	}
	if i < 6 {
		mask |= 1 << (i + 3)
	}
	return mask
}
func (f *fieldSession) startChannels(plot, id string) channels {
	n := f.nextFarmTurn()
	tiles := rand.New(rand.NewPCG(uint64(f.Seed), uint64(n))).Perm(9)
	wet := allWatered
	for _, i := range tiles[:f.economy.Husbandry.Channels[id]] {
		wet ^= sluice(i)
	}
	last := f.LastCrop[plot]
	return channels{Turn: n, Start: wet, Wet: wet, Rotated: last != "" && last != id}
}
func (f *fieldSession) plotWater(id string) (int, int) {
	w := f.economy.Husbandry.Irrigation
	return f.refillStock("irrigation:"+id, w.Draws, w.Seconds)
}

func (f *fieldSession) refillStock(key string, capacity, seconds int) (int, int) {
	remaining := int(math.Ceil(f.Refill[key] - f.Elapsed - 1e-6))
	if remaining <= 0 {
		return capacity, 0
	}
	missing := 1 + (remaining-1)/seconds
	return max(0, capacity-missing), 1 + (remaining-1)%seconds
}

func (f *fieldSession) refillPlot() {
	plot := ""
	latest := f.Elapsed
	for id := range f.economy.Plots {
		end := f.Refill["irrigation:"+id]
		if end > latest || plot != "" && end == latest && id < plot {
			latest, plot = end, id
		}
	}
	if plot == "" {
		return
	}
	f.Refill["irrigation:"+plot] = max(f.Elapsed, latest-float64(f.economy.Husbandry.Irrigation.Seconds))
	f.Progress.Message += " • " + f.place(plot).Name + " +1 draw"
}

func (f *fieldSession) irrigate(id string, turn int, op string) {
	bed, ok := f.Beds[id]
	if !ok || turn != bed.Flow.Turn || turn <= 0 {
		return
	}
	flow := &bed.Flow
	switch {
	case flow.Wet != allWatered:
		if op == "a" {
			flow.Wet = flow.Start
			flow.Moves = 0
		} else {
			i, err := strconv.Atoi(op)
			if err != nil || i < 0 || i >= 9 {
				return
			}
			flow.Wet ^= sluice(i)
			flow.Moves++
		}
		flow.Turn = f.nextFarmTurn()
		f.Progress.Message = fmt.Sprintf("Water reaches %d / 9 tiles", bits.OnesCount(uint(flow.Wet)))
	case op == "a" && bed.Due > f.Elapsed:
		draws, wait := f.plotWater(id)
		if draws == 0 {
			f.Progress.Message = fmt.Sprintf("Next draw in %ds. Save root gold or finish a second bite to refill.", wait)
			return
		}
		key := "irrigation:" + id
		f.Refill[key] = max(f.Elapsed, f.Refill[key]) + float64(f.economy.Husbandry.Irrigation.Seconds)
		bed.Due = f.Elapsed
		flow.Turn = 0
		f.Progress.Message = fmt.Sprintf("Harvest now • %d/%d draws left", draws-1, f.economy.Husbandry.Irrigation.Draws)
	case op == "b":
		flow.Prize = true
		flow.Turn = 0
		f.Progress.Message = "Sap reserved • Harvest when ripe"
	default:
		return
	}
	f.Beds[id] = bed
	f.dirty = true
}
func (f *fieldSession) farmAction(args string) {
	id, rest, _ := strings.Cut(args, ":")
	key, op, _ := strings.Cut(rest, ":")
	turn, err := strconv.Atoi(key)
	s := f.place(id)
	if err != nil || turn <= 0 || f.anchor().dist(s.point) > bedReach || !f.mesh.clear(f.anchor(), s.point) {
		f.Progress.Message = "Move closer to the pool, plot or deposit."
		return
	}
	switch s.Kind {
	case "mine":
		f.cutSeam(id, turn, op)
	case "fish":
		f.drawLine(id, turn, op)
	case "plant":
		f.irrigate(id, turn, op)
	}
}

func (f *fieldSession) farmOffer(c *farmPlay, site fieldSite, turn int, combat bool) {
	switch {
	case combat:
		c.Status = "Leave combat first."
	case f.anchor().dist(site.point) > bedReach || !f.mesh.clear(f.anchor(), site.point):
		c.Status = "Return to " + site.Name
	case turn > 0:
		c.Command = fmt.Sprintf("cultivate:%s:%d:", site.ID, turn)
	}
}
func (f *fieldSession) husbandryFrame(v *fieldFrame) {
	book := f.economy.Husbandry
	f.miningFrame(v)
	for _, site := range f.world.Sites {
		id := site.ID
		if bed, ok := f.Beds[id]; ok && bed.Flow.Turn > 0 {
			s := f.seed(bed.ID)
			flow := bed.Flow
			c := farmPlay{ID: id, Name: s.Name + " · " + site.Name, Icon: s.Icon, First: "Reset channels", Status: fmt.Sprintf("%d / 9 watered · %d taps", bits.OnesCount(uint(flow.Wet)), flow.Moves), Detail: "Turn all nine tiles blue. Tap a gate to switch its tile and its neighbours above, below and beside it.", Wet: flow.Wet, Board: flow.Wet != allWatered}
			if flow.Wet == allWatered {
				c.Wet = 0
				draws, wait := f.plotWater(id)
				c.Status = fmt.Sprintf("Water · %d/%d draws", draws, book.Irrigation.Draws)
				c.First = "Ripen now"
				c.Second = "Save root gold"
				c.Detail = fmt.Sprintf("Spend a draw to ripen now, or save root gold for weir brocade. This plot recovers one draw every %ds.", book.Irrigation.Seconds)
				if draws == 0 {
					c.First = ""
					c.Detail = fmt.Sprintf("Next draw in %ds. Finish a second bite in Garden / Fish to refill the driest plot. Or save root gold and let the crop grow.", wait)
				}
				if bed.Due <= f.Elapsed {
					c.First = ""
					c.Detail = "Your crop has ripened. Reserve the root gold before you harvest."
				}
			}
			if flow.Rotated {
				c.Detail += fmt.Sprintf("\nRotation · +%d yield", book.Rotation)
			}
			f.farmOffer(&c, site, flow.Turn, v.Combat)
			v.Channels = append(v.Channels, c)
		}
		if r, ok := f.Lines[id]; ok {
			w := book.Waters[id]
			if !r.valid(w) {
				continue
			}
			c := farmPlay{ID: id, Name: w.Name, Icon: f.material(f.economy.Nodes[id].Item).Icon, Status: fmt.Sprintf("Pull %d / %d   ·   Steady %d / %d", min(r.Step+1, len(w.Pulls)), len(w.Pulls), min(r.Marks, w.Marks), w.Marks)}
			if r.Step < len(w.Pulls) {
				c.Tension = r.Tension
				c.Pull = w.Pulls[(r.Step+r.Offset)%len(w.Pulls)]
				c.First = fmt.Sprintf("Reel +2   (to %d)", r.Tension+c.Pull+2)
				c.Second = fmt.Sprintf("Ease −2   (to %d)", r.Tension+c.Pull-2)
				c.Detail = fmt.Sprintf("Keep tension between 1 and 7. Reach the middle (3–5) on %d pulls for an opal scale on release.", w.Marks)
				f.tavGuide(r, w, &c)
				f.fryGuide(id, r, &c)
			} else {
				land := f.nineLand(id, r, w)
				c.First = fmt.Sprintf("Land ×%d", land)
				c.Second = "Release"
				c.Detail = fmt.Sprintf("Land %d %s for food or sale. Release instead for %d base Fishing XP.", land, site.Name, w.ReleaseXP)
				if land > w.Land {
					c.Detail += " " + f.story("alden").Chronicle.Nine.Fish
				}
				if r.Marks >= w.Marks {
					c.Detail += "\n\nSteady line · Release also earns an opal scale. Combine with root gold and flax at the workbench."
				}
			}
			if r.ReleaseFor != "" && r.ReleaseFor == f.releaseOwner(id) {
				if r.Step == len(w.Pulls) && r.Marks >= w.Marks {
					c.Detail = f.fishingLesson.Release.Choice
				} else if r.Step == len(w.Pulls) {
					c.Detail = f.fishingLesson.Release.Retry
				}
			}
			f.farmOffer(&c, site, r.Turn, v.Combat)
			v.Angling = append(v.Angling, c)
		}
	}
	if len(v.Angling) == 0 {
		v.Angling = []farmPlay{{ID: "how", Name: "Second bite", Status: "Fishing", Icon: f.economy.Icons["Fishing"], Detail: book.Guide}}
	}
	if len(v.Channels) == 0 {
		v.Channels = []farmPlay{{ID: "how", Name: "Irrigate a crop", Status: "Farming", Icon: f.economy.Icons["Farming"], Detail: book.Nursery}}
	}
}
