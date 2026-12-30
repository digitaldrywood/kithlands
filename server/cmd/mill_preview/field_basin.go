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
	basinPrefix = "toll_pier_basin_"
	basinBack   = basinPrefix + "back"
	basinDog    = "basin_dog"
	basinFrom   = "basin:shore"
	basinFelled = "basin:felled"
	basinMercy  = "basin:called"
	basinChoice = "basin:aid"
	basinPin    = "basin:pin"
	basinRun    = "basin:run"
	basinLights = 12
	basinNight  = "basin:night"
	basinPool   = "basin:pool"
)

type whiteBasin struct {
	Frontier frontierLevels
	Passage  struct {
		Orchard, Light, Board, ViaWood, ViaShelf, Later string
		Wood, Shelf, Berths                             [2]string
	}
	Nets     basinNets
	Grain    basinGrain
	Oar      oarOrder
	Pale     paleOrder
	Landings []string
	Rounds   basinRoundsRule
	Comb     basinCombRule
	Sieve    basinSieveRule
	Tow      basinTowRule
	Boat     basinBoatRule
	Mill     basinMill
	Basin    struct {
		fieldRect
		Name, Anchor          string
		South                 float64
		Wheel                 point
		Pools                 map[string]point
		Channels              map[string][]point
		Bridges, Ferry, Snags []fieldRect
	}
	Habitat                                                                habitat
	Circle                                                                 streetCircle
	Tradition                                                              tradition
	Pulse, Inflow, Gate, Minimum                                           int
	Draw                                                                   []int
	Punt, Back, Leave, Dry, Wet, Held, Release, Guard, Help, Late, Arrived string
	Unopposed                                                              riverStep
	Ending                                                                 []string
	Jobs                                                                   []coalJob
}

type basinView struct {
	Lights    [3]int        `json:"lights"`
	Refuge    int           `json:"refuge"`
	Tow       *basinTowView `json:"tow,omitempty"`
	Boating   bool          `json:"boating"`
	Passenger int           `json:"passenger"`
	Rescued   int           `json:"rescued"`
	Current   int           `json:"current"`
	Drive     int           `json:"drive"`
	Pulse     int           `json:"pulse"`
	Seconds   float64       `json:"seconds"`
	Mill      int           `json:"mill"`
	Marsh     int           `json:"marsh"`
	Bypass    int           `json:"bypass"`
	School    string        `json:"school"`
	Fraction  float64       `json:"fraction"`
	Nursery   int           `json:"nursery"`
	DogSafe   bool          `json:"dog_safe"`
}

func (f *fieldSession) initBasin(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_basin.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.basin
	if err := json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != basinSieve+1 || len(d.Landings) != 2 || slices.Contains(d.Landings, "") || d.Basin.Anchor != basinBack || d.Basin.Name == "" || d.Basin.South != d.Basin.Z+d.Basin.D/2 || d.Pulse < 4 || d.Minimum < 1 || d.Gate < d.Minimum || d.Gate > d.Inflow || len(d.Draw) != 2 || len(d.Ending) != 2 || slices.Contains(d.Ending, "") {
		return fmt.Errorf("invalid White Reed Basin")
	}
	a := &d.Passage
	if slices.Contains([]string{a.Orchard, a.Light, a.Board, a.ViaWood, a.ViaShelf, a.Later}, "") || slices.Contains(a.Wood[:], "") || slices.Contains(a.Shelf[:], "") || slices.Contains(a.Berths[:], "") {
		return fmt.Errorf("incomplete White Reed passage")
	}
	if slices.Contains([]string{d.Punt, d.Back, d.Leave, d.Dry, d.Wet, d.Held, d.Release, d.Guard, d.Help, d.Late, d.Arrived}, "") {
		return fmt.Errorf("missing Basin dialogue")
	}
	for _, draw := range d.Draw {
		if draw < 0 || draw > d.Inflow || max(draw, d.Inflow-draw) < d.Minimum {
			return fmt.Errorf("unusable Basin pulse")
		}
	}
	if d.Unopposed.Line == "" || d.Unopposed.Task == "" || len(d.Unopposed.Choices) != 1 || d.Unopposed.Choices[0] == "" {
		return fmt.Errorf("missing Basin recovery")
	}
	prev := ""
	for i, id := range []string{"basin_fry", "basin_snag", "basin_march", "basin_grist", "basin_tide", "basin_jaw", "basin_wrap", "basin_boat", "basin_relief", "basin_tow", combQuest, roundsQuest, "basin_lights", sieveQuest} {
		j := &d.Jobs[i]
		q := &j.Quest
		count := []int{2, 3, 3, 2, 3, 2, 3, 3, 3, 6, 5, 6, 4, 5}[i]
		reverse := count - 1
		if i == basinWrap || i == basinSieve {
			prev = d.Jobs[basinTide].Quest.ID
		}
		if i == basinBounty || i == basinWrap || i == basinTow || i == basinComb {
			reverse = 0
		}
		if q.ID != id || q.Level != 20 || q.XP < 1 || q.Gold < 1 || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.Benefit == "" || q.ReadyLine == "" || len(j.Steps) != count || len(j.Reverse) != reverse {
			return fmt.Errorf("incomplete Basin job %s", id)
		}
		q.After, q.Event, q.Goal = prev, "water:"+id, count
		if i == basinTow {
			q.Goal = d.Tow.Target
		}
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	if err := f.mergeRealms(realmLayer{"basin", b}); err != nil {
		return err
	}
	if err := f.initOar(dir); err != nil {
		return err
	}
	return f.initPale(dir)
}

func (f *fieldSession) inBasin(p point) bool {
	r := f.secondToll.basin.Basin
	return r.W > 0 && r.inside(p)
}

func (f *fieldSession) checkBasin() error {
	d := &f.secondToll.basin
	if len(d.Jobs) == 0 {
		return nil
	}
	if err := f.checkGrain(); err != nil {
		return err
	}
	if err := f.checkBasinNets(); err != nil {
		return err
	}
	b := d.Basin
	start := f.place(basinBack)
	if start.Kind != "toll" || !f.inBasin(start.point) || f.place("basin_hut").Kind != "rest" || !b.inside(b.Wheel) || len(b.Bridges) == 0 {
		return fmt.Errorf("invalid Basin landing")
	}
	for _, bridge := range b.Bridges {
		if !b.inside(bridge.point) || bridge.W <= 0 || bridge.D <= 0 || len(f.mesh.route(start.point, bridge.point)) == 0 {
			return fmt.Errorf("unreachable Basin bridge")
		}
	}
	for _, branch := range []string{"mill", "marsh", "bypass"} {
		path := b.Channels[branch]
		end := branch
		if end == "bypass" {
			end = "mill"
		}
		if len(path) < 2 || path[len(path)-1] != b.Pools[end] || slices.ContainsFunc(path, func(p point) bool { return !b.inside(p) }) {
			return fmt.Errorf("invalid Basin channel %s", branch)
		}
	}
	for _, j := range d.Jobs {
		host := f.place(j.Quest.NPC)
		if host.Kind != "npc" || !f.inBasin(host.point) || len(f.mesh.route(start.point, host.point)) == 0 {
			return fmt.Errorf("unreachable Basin host %s", j.Quest.NPC)
		}
		for _, s := range slices.Concat(j.Steps, j.Reverse) {
			site := f.place(s.Site)
			if !strings.HasPrefix(s.Site, basinPrefix) || site.Kind != "toll" || !f.inBasin(site.point) || len(f.mesh.route(start.point, site.point)) == 0 || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 || slices.Contains(s.Choices, "") {
				return fmt.Errorf("bad Basin site %s", s.Site)
			}
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == basinDog && p.Level == 20 && p.dist(f.place(basinPrefix+"snag").point) < 3 && p.dist(f.place(basinPrefix+"handler").point) > 20
	}) {
		return fmt.Errorf("unsafe Basin parley")
	}
	if err := f.checkBasinSieve(); err != nil {
		return err
	}
	if err := f.checkBasinMill(); err != nil {
		return err
	}
	if err := f.checkReedboat(); err != nil {
		return err
	}
	if err := f.checkBasinTow(); err != nil {
		return err
	}
	if err := f.checkBasinComb(); err != nil {
		return err
	}
	lights := d.Jobs[basinLights]
	if len(lights.Steps[0].Choices) != len(d.Landings) {
		return fmt.Errorf("missing night landing")
	}
	for _, route := range [][]riverStep{lights.Steps[1:], lights.Reverse} {
		seen := map[string]bool{}
		for _, signal := range route {
			if seen[signal.Site] || !slices.Contains([]string{basinPrefix + "west", basinPrefix + "east", basinPrefix + "split"}, signal.Site) || len(signal.Choices) != 2 || signal.Retry == "" {
				return fmt.Errorf("invalid night signal at %s", signal.Site)
			}
			seen[signal.Site] = true
		}
	}
	if err := f.checkBasinRounds(); err != nil {
		return err
	}
	if err := f.checkOar(); err != nil {
		return err
	}
	return f.expandWildChart("basin", b.South)
}

func (f *fieldSession) basinState() *basinView {
	if !f.inBasin(f.anchor()) {
		return nil
	}
	v := f.basinFlow()
	v.Tow = f.towState()
	for i, site := range []string{"west", "east", "split"} {
		v.Lights[i] = f.Marks[basinNight+":"+basinPrefix+site]
	}
	if f.done(combQuest) {
		v.Refuge = f.Marks[combCut]
	}
	return v
}

func (f *fieldSession) basinFlow() *basinView {
	d := &f.secondToll.basin
	start := f.Marks[basinRun]
	pulse := float64(d.Pulse)
	elapsed := f.Elapsed
	if start > 0 {
		elapsed = max(0., elapsed-float64(start-1)/1000)
	}
	cycle := math.Mod(elapsed, 2*pulse)
	v := &basinView{Pulse: int(cycle / pulse), Seconds: pulse - math.Mod(cycle, pulse), DogSafe: f.Marks[basinMercy] == 1}
	v.Boating = f.onReedboat(f.anchor())
	v.Passenger = f.Marks[basinPassenger]
	v.Rescued = f.Marks[basinRescued]
	v.Current = 2*v.Pulse - 1
	draw := d.Draw[v.Pulse]
	v.Mill = draw
	v.Marsh = d.Inflow - draw
	v.School = "mill"
	if v.Marsh > v.Mill {
		v.School = "marsh"
	}
	v.Fraction = math.Mod(cycle, pulse) / pulse
	if start > 0 {
		v.Nursery = f.Marks[basinPin]
		v.Mill = min(draw, d.Inflow-d.Gate)
		v.Drive = f.Marks[basinDrive]
		if v.Drive == 1 || v.Drive == 2 && v.Pulse == 1 {
			v.Mill = 0
		}
		if v.Nursery == 1 {
			v.School = "bypass"
			v.Bypass = d.Gate
		} else {
			v.School = "marsh"
		}
		v.Marsh = d.Inflow - v.Mill - v.Bypass
		v.Fraction = min(1., cycle/(pulse*1.5))
	}
	return v
}

func (f *fieldSession) basinAccess() bool {
	return len(f.secondToll.basin.Jobs) > 0 && (f.done("wood_sills") || f.done(shelfWatch))
}

func (f *fieldSession) basinLead(line string) string {
	d := &f.secondToll.basin
	if len(d.Jobs) > 0 && f.activeLevel() < d.Jobs[0].Quest.Level && f.Marks["accepted:basin_fry"] == 0 {
		return fmt.Sprintf(d.Passage.Later, d.Jobs[0].Quest.Level)
	}
	return line
}

func (f *fieldSession) basinPass(site, verb string) string {
	if site == basinBack && verb == "return" {
		if f.Marks[basinFrom] == 2 {
			return shelfBack
		}
		return woodHome
	}
	if verb != "punt" || site != woodHome && site != shelfBack || !f.basinAccess() || f.activeLevel() < 20 {
		return ""
	}
	if site == woodHome && f.done("wood_sills") || site == shelfBack && f.done(shelfWatch) {
		return basinBack
	}
	return ""
}

func (f *fieldSession) basinStep(i, n int) riverStep {
	j := f.secondToll.basin.Jobs[i]
	if i == basinGrist && n == 1 && f.Marks[grainWatch] != 0 {
		a := &f.secondToll.basin.Grain
		if f.Marks[grainWatch] == grainLast {
			return a.Gate
		}
		return a.Bank
	}
	if i == 2 && n == 1 && f.Marks[netWatch] != 0 {
		s := j.Steps[1]
		if f.Marks[basinPin] == 2 {
			s = j.Reverse[0]
		}
		s.Task, s.Line = f.netWarning()
		return s
	}
	if i == basinSieve {
		return f.sieveStep(n)
	}
	if i == basinRounds && n > 0 {
		route := f.roundsRoute()
		if n == 2 && f.Marks[roundsSeen] == 2 {
			return route[0]
		}
		return route[n-1]
	}
	if i == basinComb && n > 0 && n < 4 {
		return f.combGuide()
	}
	if i == basinTow {
		return j.Steps[f.towStepIndex()]
	}
	if i == 1 && n == 0 && f.Marks[basinFelled] > 0 {
		s := f.secondToll.basin.Unopposed
		s.Site = j.Steps[0].Site
		return s
	}
	reverse := i == basinLights && f.Marks[basinNight] == 2 || i == 1 && f.Marks[basinChoice] == 2 || i == 2 && f.Marks[basinPin] == 2 || i == basinGrist && f.Marks[basinMeal] == 2 || i == basinTide && f.Marks[basinTrial] == 2
	if i == basinBoat || i == basinRelief {
		reverse = f.Marks[basinFamily] == 2
	}
	if n > 0 && reverse {
		return j.Reverse[n-1]
	}
	return j.Steps[n]
}

func (f *fieldSession) basinBook(book []questDef) []questDef {
	if !f.basinAccess() {
		return book
	}
	for i, j := range f.secondToll.basin.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if i == basinComb {
			q.Description = fmt.Sprintf(q.Description, f.combHouse().Intro)
			if f.progress(q) >= q.Goal || f.done(q.ID) {
				k := f.shoalIndex(combCut)
				a := &f.secondToll.basin.Comb
				q.Coda, q.Benefit = a.Results[k], a.Offers[k].Line
				q.ReadyLine += " " + q.Coda
				if len(f.secondToll.basin.Pale.Jobs) > 0 && !f.done("shelf_pale") {
					q.ReadyLine += " " + f.secondToll.basin.Pale.Lead
				}
			}
		}
		if i == basinTow {
			h := f.secondToll.basin.Tow.Households[f.shoalIndex(basinFirst)]
			q.Name, q.Description, q.ReadyLine = h.Name, h.Line, h.Ready
		}
		if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if i == 2 {
				q.Coda = strings.TrimSpace(f.secondToll.basin.Ending[f.shoalIndex(basinPin)] + " " + f.basinShoreLead(basinGrist))
				q.ReadyLine += " " + q.Coda
			} else if i == basinGrist && f.Marks[grainFull] > 0 {
				q.Coda = f.secondToll.basin.Grain.Kept
				q.ReadyLine += " " + q.Coda
			} else if i == basinTide {
				q.Coda = f.secondToll.basin.Mill.Coda[f.shoalIndex(basinDrive)]
				q.ReadyLine += " " + q.Coda
			} else if i == basinSieve {
				a := &f.secondToll.basin.Sieve
				k := f.shoalIndex(sieveMethod)
				q.Coda = a.Results[k]
				if f.Marks[sieveSupper] == 0 {
					q.Coda += " " + a.Supper
				}
				q.ReadyLine += " " + q.Coda
				q.Benefit = a.Offers[k].Line
			} else if i == basinRelief || i == basinTow {
				if line := f.basinShoreLead(i + 1); line != "" {
					q.Coda = line
					q.ReadyLine += " " + line
				}
			} else if i == basinLights {
				q.Coda = f.secondToll.basin.Landings[f.shoalIndex(basinNight)] + " " + f.secondToll.basin.Oar.Lead
				q.ReadyLine += " " + q.Coda
			} else if i == basinRounds {
				q.Coda = f.secondToll.basin.Rounds.Results[f.shoalIndex(combCut)]
				if f.Marks[paleCare] != 0 {
					q.Coda += " " + f.secondToll.basin.Pale.Diagnosis
				}
				q.ReadyLine += " " + q.Coda
			} else if i == basinBoat {
				q.Coda = f.basinShoreLead(basinRelief)
				if q.Coda == "" {
					q.Coda = f.secondToll.basin.Boat.Shelters[f.shoalIndex(basinFirst)]
				}
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.basinStep(i, n)
			q.To, q.Objective = s.Site, s.Task
		}
		book = append(book, q)
	}
	return f.paleBook(f.oarBook(book))
}

func (f *fieldSession) basinHandoff(v *fieldFrame) {
	d := &f.secondToll.basin
	if len(d.Jobs) == 0 || v.Level < 20 || v.HideObjective || v.Pinned != "" || len(f.Recent) == 0 {
		return
	}
	if len(f.rules.Levels) > 20 && f.basinReturnHandoff(v) {
		return
	}
	prevPale := d.Jobs[basinComb].Quest
	for _, next := range d.Pale.Jobs {
		if f.chainHandoff(v, prevPale, next.Quest) {
			return
		}
		prevPale = next.Quest
	}
	pos := f.anchor()
	switch {
	case f.inWood(pos):
		w := f.secondToll.wood.Jobs
		if !f.chainHandoff(v, w[0].Quest, w[1].Quest) {
			f.chainHandoff(v, w[1].Quest, d.Jobs[0].Quest)
		}
	case f.inShelf(pos):
		s := f.secondToll.shelf.Jobs
		if !f.chainHandoff(v, s[0].Quest, s[1].Quest) && !f.chainHandoff(v, s[1].Quest, s[2].Quest) {
			f.chainHandoff(v, s[2].Quest, d.Jobs[0].Quest)
		}
	case f.inBasin(pos):
		if !f.done(d.Jobs[0].Quest.ID) {
			if !f.chainHandoff(v, f.secondToll.wood.Jobs[1].Quest, d.Jobs[0].Quest) {
				f.chainHandoff(v, f.secondToll.shelf.Jobs[2].Quest, d.Jobs[0].Quest)
			}
			return
		}
		for i := 0; i < basinLights; i++ {
			if f.Recent[0].Name != d.Jobs[i].Quest.Name {
				continue
			}
			next := i + 1
			if next == basinBounty {
				next++
			}
			if next == basinTow && v.Level < d.Jobs[basinTow].Quest.Level {
				next = basinSieve
			}
			f.chainHandoff(v, d.Jobs[i].Quest, d.Jobs[next].Quest)
			return
		}
		prev := d.Jobs[basinLights].Quest
		for _, next := range d.Oar.Jobs {
			if f.chainHandoff(v, prev, next) {
				return
			}
			prev = next
		}
	}
}

func (f *fieldSession) basinDirection(row *journalEntry, pos point) bool {
	inside := f.inBasin(pos)
	if !strings.HasPrefix(row.ID, "basin_") {
		if inside {
			row.Local = false
			row.via(f.place(basinBack))
		}
		return inside
	}
	row.Region = f.secondToll.basin.Basin.Name
	row.Local = inside
	switch {
	case inside:
	case f.inWood(pos) && f.belowWell(pos):
		row.via(f.place(lowerCage))
	case f.inWood(pos) && f.woodOpen() && pos.Z >= f.place(f.woodCradle(true)).Z-2:
		row.via(f.place(f.woodCradle(true)))
	case f.inWood(pos), f.inShelf(pos):
		d := &f.secondToll.basin
		stop := f.place(woodHome)
		stop.Name = d.Passage.ViaShelf
		if f.inShelf(pos) {
			stop = f.place(shelfBack)
			stop.Name = d.Passage.ViaWood
		}
		if f.basinPass(stop.ID, "punt") != "" {
			stop.Name = d.Punt
		}
		row.via(stop)
	case f.wild.Reach.inside(pos):
		if f.done("wood_sills") {
			row.via(f.place(woodCart))
		} else {
			row.via(f.place(shelfSail))
		}
	case f.inShoals(pos):
		return f.shoalDirection(row, pos)
	case f.inMint(pos):
		row.via(f.place(mintReturn))
	case f.inCoal(pos):
		return f.coalDirection(row, pos)
	default:
		f.routeToWildSite(row, f.place("salt_back"))
	}
	return true
}
