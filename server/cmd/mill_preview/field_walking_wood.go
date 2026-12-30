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
	woodPrefix = "toll_pier_wood_"
	woodCart   = woodPrefix + "cart"
	woodHome   = woodPrefix + "home"
	woodRoute  = "wood:route"
	woodUntil  = "wood:until"
	woodSide   = "wood:side"
)

type walkingWood struct {
	Frontier   frontierLevels
	Watch      woodWatch
	Yoke       woodYoke
	Pull       woodPullRule
	Dew        woodDew
	Whale      whaleTale
	Mender     woodMender
	Well       rootWell
	WellCombat wellCombat
	Roost      westBell
	Garth      orchardGarth
	Ridge      wrenhook
	Yard       southernYard
	Habitat    habitat
	Circle     streetCircle
	Tradition  tradition
	Wood       struct {
		fieldRect
		Bounds       fieldRect
		Name, Anchor string
		South        float64
	}
	Jobs                                                               []coalJob
	Out, Back, Closed, Leave, Sleep, Ride, Wait, Clock, Cold, Crossing string
	Sides, Gauges, Digits, Endings                                     []string
	Seconds, Ember                                                     int
}

type woodView struct {
	Shelter string `json:"shelter,omitempty"`
	Family  bool   `json:"family,omitempty"`
	woodYardView
	woodRidgeView
	woodGarthView
	woodRoostView
	Pull    int    `json:"pull"`
	Tug     *point `json:"tug,omitempty"`
	Nursery int    `json:"nursery"`
	Lodging int    `json:"lodging"`
	Side    int    `json:"side"`
	Route   int    `json:"route"`
	Stage   int    `json:"stage"`
	Seconds int    `json:"seconds"`
	Open    bool   `json:"open"`
}

func (f *fieldSession) initWood(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(dir, "field_walking_wood.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.wood
	if err = json.Unmarshal(raw, d); err != nil {
		return err
	}
	if d.Wood.Name == "" || d.Wood.Anchor != woodHome || len(d.Jobs) != len(woodOrders) || d.Seconds < 1 || d.Ember < 1 || slices.Contains([]string{d.Out, d.Back, d.Closed, d.Leave, d.Sleep, d.Ride, d.Wait, d.Clock, d.Cold, d.Crossing}, "") {
		return fmt.Errorf("invalid Walking Wood")
	}
	for _, lines := range [][]string{d.Sides, d.Gauges, d.Digits, d.Endings} {
		if len(lines) != 2 || slices.Contains(lines, "") {
			return fmt.Errorf("missing house bearings")
		}
	}
	prev := ""
	for i, row := range woodOrders {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != "wood_"+row.key || q.Level != 20 || q.Name == "" || q.XP < 1 || q.Gold < 1 || q.Description == "" || q.ReturnNote == "" || q.Benefit == "" || q.ReadyLine == "" || len(j.Steps) != row.steps || len(j.Reverse) != row.other {
			return fmt.Errorf("invalid wood job %s", row.key)
		}
		if q.ID == "wood_stile" || q.ID == "wood_skep" || q.ID == "wood_shadow" || q.ID == "wood_register" || q.ID == woodWhale || i == woodTokens {
			prev = "wood_sills"
		}
		if q.ID == "wood_plumb" {
			prev = "wood_line"
		}
		if q.ID == woodPullQuest {
			prev = "wood_pip"
		}
		if q.ID == woodDewQuest {
			prev = "wood_graft"
		}
		q.After, q.Event, q.Goal = prev, "walk:"+row.key, len(j.Steps)
		prev = q.ID
	}
	return f.mergeRealms(realmLayer{"wood", raw})
}

func (f *fieldSession) inWood(at point) bool {
	box := f.secondToll.wood.Wood
	return box.W > 0 && box.inside(at)
}

func (f *fieldSession) checkWood() error {
	d := &f.secondToll.wood
	if len(d.Jobs) == 0 {
		return nil
	}
	if err := f.expandWildChart("wood", d.Wood.South); err != nil {
		return err
	}
	if !f.wild.Reach.inside(f.place(woodCart).point) || f.place(woodCart).Kind != "toll" || f.place("wood_cot").Kind != "rest" || !f.inWood(f.place(woodHome).point) {
		return fmt.Errorf("missing wood cart or bunk")
	}
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" || !f.inWood(f.place(j.Quest.NPC).point) {
			return fmt.Errorf("missing house mover")
		}
		if j.Quest.ID == woodWhale {
			if err := f.checkWhale(j, d.Whale, woodCarver, f.inWood); err != nil {
				return err
			}
			continue
		}
		for _, s := range append(slices.Clip(j.Steps), j.Reverse...) {
			for side := range 2 {
				id := d.words(side, 1).Replace(s.Site)
				if !strings.HasPrefix(id, woodPrefix) || !f.inWood(f.place(id).point) || f.place(id).Kind != "toll" || len(s.Choices) == 0 || len(s.Choices) > 2 || s.Correct < 0 || s.Correct >= len(s.Choices) || s.Line == "" || s.Task == "" {
					return fmt.Errorf("invalid wood stop %s", id)
				}
			}
		}
	}
	for _, side := range d.Sides {
		for _, end := range []string{"_north", "_south"} {
			if f.place(woodPrefix+side+end).Kind != "toll" {
				return fmt.Errorf("missing %s cradle", side)
			}
		}
	}
	seen := make(map[string]bool)
	for _, site := range f.world.Sites {
		if !strings.HasPrefix(site.ID, woodPrefix) {
			continue
		}
		if seen[site.ID] {
			return fmt.Errorf("duplicate Walking Wood site %s", site.ID)
		}
		seen[site.ID] = true
	}
	if err := f.checkYard(); err != nil {
		return err
	}
	if err := f.checkWrenhook(); err != nil {
		return err
	}
	if err := f.checkGarth(); err != nil {
		return err
	}
	if err := f.checkRootWell(); err != nil {
		return err
	}
	if err := f.checkWellCombat(); err != nil {
		return err
	}
	if err := f.checkMender(); err != nil {
		return err
	}
	if err := f.checkWoodDew(); err != nil {
		return err
	}
	if err := f.checkPull(); err != nil {
		return err
	}
	if err := f.checkWoodWatch(); err != nil {
		return err
	}
	if err := f.checkWoodYoke(); err != nil {
		return err
	}
	return f.checkRoost()
}

func (f *fieldSession) woodIndex() int {
	if side := f.Marks[woodSide]; side > 0 {
		return (side - 1) & 1
	}
	return int((f.Seed >> 3) & 1)
}

func (f *fieldSession) woodSeconds() int {
	return max(0, int(math.Ceil(float64(f.Marks[woodUntil])/1000-f.Elapsed)))
}

func (f *fieldSession) woodState() *woodView {
	if !f.inWood(f.anchor()) {
		return nil
	}
	d := &f.secondToll.wood
	v := &woodView{woodYardView: f.yardState(), woodRidgeView: f.ridgeState(), woodGarthView: f.garthState(), woodRoostView: f.westBellState(), Side: f.woodIndex()*2 - 1, Route: f.Marks[woodRoute], Seconds: f.woodSeconds(), Open: f.woodOpen()}
	v.Lodging = f.woodLodging()
	v.Shelter = f.woodWatchStand()
	v.Family = v.Shelter == "" && (f.done("wood_skids") || f.progress(d.Jobs[woodSkids].Quest) >= 3)
	f.bellPullView(v)
	if f.done(woodDewQuest) {
		v.Nursery = f.graftSide() + 1
	}
	switch {
	case v.Open:
		v.Stage = 3
	case v.Route > 0:
		v.Stage = 2
	case f.progress(d.Jobs[0].Quest) >= d.Jobs[0].Quest.Goal:
		v.Stage = 1
	}
	return v
}

func (f *fieldSession) woodOpen() bool {
	d := &f.secondToll.wood
	return len(d.Jobs) > 1 && f.Marks[woodRoute] > 0 && f.progress(d.Jobs[1].Quest) >= d.Jobs[1].Quest.Goal
}

func woodBank(side, route int) int {
	if route == 2 {
		return 1 - side
	}
	return side
}

func (d *walkingWood) words(side, route int) *strings.Replacer {
	return strings.NewReplacer("{side}", d.Sides[side], "{other}", d.Sides[1-side], "{open}", d.Sides[woodBank(side, route)])
}
func (d *walkingWood) timed(i int) (int, int) {
	switch i {
	case 1:
		return 3, d.Seconds
	case 2:
		return 1, d.Ember
	}
	return -1, 0
}

func (f *fieldSession) woodStep(i, n int) riverStep {
	d := &f.secondToll.wood
	side, route := f.woodIndex(), f.Marks[woodRoute]
	j := d.Jobs[i]
	s := j.Steps[n]
	if i == 1 && n == 1 && f.Marks[yokeGuard] != 0 {
		return f.yokeStep()
	}
	if i >= woodTokens && i <= woodLamp {
		return f.woodWatchStep(i, n)
	}
	if j.Quest.ID == woodPullQuest {
		return f.pullStep(n)
	}
	if j.Quest.ID == woodDewQuest {
		return f.dewStep(n)
	}
	if j.Quest.ID == woodWhale {
		return f.whaleStep(j, n)
	}
	if i >= woodRegister {
		return f.menderStep(i, n)
	}
	if i >= 21 {
		return f.rootStep(i, n, s)
	}
	if i >= 17 {
		return f.roostStep(i, n)
	}
	if i >= 13 {
		return f.garthStep(i, n)
	}
	if i >= 8 {
		return f.ridgeStep(i, n)
	}
	if i >= 3 {
		return f.yardStep(i, n)
	}
	timedStep, _ := d.timed(i)
	if i == 1 && route == 2 && n > 0 {
		s = j.Reverse[n-1]
	}
	switch {
	case i == 0 && n < 2:
		s.Line += " " + d.Digits[n^side]
	case i == 0:
		s.Line += " " + d.Gauges[side]
		s.Correct = side
	case n == timedStep:
		if left := f.woodSeconds(); left > 0 {
			s.Task += " · " + fmt.Sprintf(d.Clock, left)
		} else {
			s = f.woodStep(i, n-1)
			if i == 1 {
				s.Task = d.Wait + " " + s.Task
			} else {
				s.Task = d.Cold
			}
			return s
		}
	case i == 2 && n == 2:
		s.Correct = woodBank(0, route)
		s.Line += " " + d.Endings[s.Correct]
	}
	r := d.words(side, route)
	s.Site, s.Line, s.Task = r.Replace(s.Site), r.Replace(s.Line), r.Replace(s.Task)
	s.Choices = slices.Clone(s.Choices)
	for i, c := range s.Choices {
		s.Choices[i] = r.Replace(c)
	}
	return s
}

func (f *fieldSession) woodBook(book []questDef) []questDef {
	d := &f.secondToll.wood
	for i, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if i == woodLamp && f.progress(q) >= q.Goal {
			q.Coda = d.Watch.Ends[f.shoalIndex(woodWatchPost)]
			q.ReadyLine += " " + q.Coda
		}
		if q.ID == woodPullQuest {
			f.pullDetails(&q)
		}
		if q.ID == woodDewQuest {
			f.dewDetails(&q)
		}
		if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if i == 1 {
				route := f.Marks[woodRoute]
				q.Coda = d.Endings[woodBank(0, route)] + " " + fmt.Sprintf(d.Crossing, d.Sides[woodBank(f.woodIndex(), route)])
				if !f.done("basin_fry") {
					q.Coda += " " + f.basinLead(f.secondToll.basin.Passage.Wood[woodBank(0, route)])
				}
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.woodStep(i, n)
			q.To, q.Objective = s.Site, s.Task
		}
		if q.ID == woodWhale {
			f.whaleDetails(&q, d.Whale)
		} else if i >= woodRegister && i <= woodLodgingJob {
			f.menderText(i, &q)
		} else if i >= 21 {
			if i == 24 && f.Marks["wood:graft"] > 0 {
				q.Coda = d.Well.Ends[f.graftSide()]
				q.ReadyLine += " " + q.Coda
			}
		} else if i >= 17 {
			f.roostText(i, &q)
		} else if i >= 13 {
			f.garthText(i, &q)
		} else if i >= 8 {
			f.ridgeText(i, &q)
		} else if i >= 3 {
			f.yardText(i, &q)
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) woodCurrent(site string) (int, int, riverStep) {
	for i := range f.secondToll.wood.Jobs {
		j := &f.secondToll.wood.Jobs[i]
		q := &j.Quest
		if f.Marks["accepted:"+q.ID] == 0 || !f.done(q.After) || f.done(q.ID) {
			continue
		}
		if n := f.progress(*q); n < q.Goal {
			if i == 4 && n == 1 && site == j.Reverse[0].Site {
				return i, n, j.Reverse[0]
			}
			if step := f.woodStep(i, n); step.Site == site {
				return i, n, step
			}
		}
	}
	return -1, 0, riverStep{}
}

func (f *fieldSession) woodCradle(south bool) string {
	side := f.secondToll.wood.Sides[woodBank(f.woodIndex(), f.Marks[woodRoute])]
	if south {
		return woodPrefix + side + "_south"
	}
	return woodPrefix + side + "_north"
}

func (f *fieldSession) woodCross(id string) (string, string) {
	d := &f.secondToll.wood
	switch id {
	case upperCage:
		if f.done("wood_line") {
			return lowerCage, d.Well.Descend
		}
		return "", d.Well.Sealed
	case lowerCage:
		return upperCage, d.Well.Ascend
	case westSpan, eastSpan:
		return f.ridgeSpan(id)
	case westTruck, eastTruck:
		return f.yardRide(id)
	case woodCart:
		if f.activeLevel() >= d.Jobs[0].Quest.Level {
			return woodHome, d.Out
		}
		return "", d.Closed
	case woodHome:
		return woodCart, d.Back
	}
	if strings.HasSuffix(id, "_north") || strings.HasSuffix(id, "_south") {
		south := strings.HasSuffix(id, "_south")
		if f.woodOpen() && f.done(woodPullQuest) && id == f.secondCradle(south) {
			to := f.secondCradle(!south)
			return to, fmt.Sprintf(d.Ride, f.place(to).Name)
		}
		if f.woodOpen() && id == f.woodCradle(south) {
			to := f.woodCradle(!south)
			return to, fmt.Sprintf(d.Ride, f.place(to).Name)
		}
		return "", d.Sleep
	}
	return "", ""
}

func (f *fieldSession) woodDirection(q *journalEntry, pos point) bool {
	here := f.inWood(pos)
	localQuest := strings.HasPrefix(q.ID, "wood_")
	if localQuest {
		q.Region = f.secondToll.wood.Wood.Name
		q.Local = here
	}
	if here && f.belowWell(pos) {
		id := strings.TrimPrefix(q.Action, "use:")
		if !f.belowWell(f.place(id).point) {
			q.Local = localQuest
			q.via(f.place(lowerCage))
			return true
		}
	}
	if !localQuest {
		if !here {
			return false
		}
		q.Local = false
		q.via(f.place(woodHome))
		return true
	}
	switch {
	case here:
		if q.ID == woodPullQuest && f.Marks[pullMark] == pullOut {
			q.Beacon = &fieldSite{ID: woodPrefix + "coil", Name: f.secondToll.wood.Pull.Coil, Kind: "search", Prop: "quest", point: f.pullCoil()}
			return true
		}
		if id, ok := strings.CutPrefix(q.Action, "use:"); ok && f.woodOpen() {
			bank := f.place(f.woodCradle(true))
			near := f.place(f.woodCradle(false))
			to := f.place(id)
			if f.done(woodPullQuest) {
				far := f.place(f.secondCradle(true))
				next := f.place(f.secondCradle(false))
				a, b := pos, to.point
				if pos.Z > near.Z+2 {
					a, b = b, a
				}
				if a.dist(next.point)+b.dist(far.point) < a.dist(near.point)+b.dist(bank.point) {
					bank, near = far, next
				}
			}
			if f.belowWell(to.point) && !f.belowWell(pos) && pos.Z >= bank.Z-2 {
				q.via(f.place(upperCage))
			} else if to.Z >= bank.Z && pos.Z <= near.Z+2 {
				q.via(near)
			} else if to.Z <= near.Z && pos.Z >= bank.Z-2 {
				q.via(bank)
			}
		}
	case f.inShelf(pos):
		q.via(f.place(shelfBack))
	case f.inShoals(pos):
		return f.shoalDirection(q, pos)
	case f.inCoal(pos):
		return f.coalDirection(q, pos)
	case f.wild.Reach.inside(pos):
		q.via(f.place(woodCart))
	default:
		f.routeToWildSite(q, f.place("salt_back"))
	}
	return true
}

func (f *fieldSession) woodCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.wood
	c.Quest, c.Question = d.Wood.Name, site.Name
	if site.ID == f.woodWatchStand() {
		c.Clue = d.Watch.Greeting
		if !f.inBattle() {
			add("watch", d.Watch.Rest)
		}
		add("leave", d.Leave)
		return c
	}
	if f.woodDewCard(site.ID, c, add) || f.menderCard(site.ID, c, add) {
		return c
	}
	if i, n, s := f.woodCurrent(site.ID); i >= 0 {
		c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, s.Task, s.Line
		if d.Jobs[i].Quest.ID == woodPullQuest && n == 5 && f.Marks[pullMark] != pullReady {
			c.Clue = d.Pull.Hold
			add("leave", d.Leave)
			return c
		}
		if f.watchGuarded(i, n) {
			c.Clue = d.Watch.Wait
			add("leave", d.Leave)
			return c
		}
		if i == woodThimble && n == 1 && !f.briarDenClear() {
			c.Clue = d.Mender.Wait
			add("leave", d.Leave)
			return c
		}
		if f.Marks["retry:"+site.ID] > 0 && s.Retry != "" {
			c.Question = s.Retry
		}
		for k, label := range s.Choices {
			add(f.woodToken(i, n, k), label)
		}
		return c
	}
	dest, label := f.woodCross(site.ID)
	if label == "" {
		return nil
	}
	c.Clue = label
	if dest != "" {
		add("cross", label)
	} else {
		add("leave", d.Leave)
	}
	return c
}

func (f *fieldSession) woodReply(site, verb string) {
	f.detourHost = ""
	if verb == "watch" {
		if site != "" && site == f.woodWatchStand() && !f.inBattle() && f.near(f.place(site)) {
			f.restAtBench()
			f.dirty = true
		}
		return
	}
	if strings.HasPrefix(verb, "dew:") {
		f.dewHarvest(site, verb)
		return
	}
	if strings.HasPrefix(verb, "buy:") {
		f.menderBuy(site, verb)
		return
	}
	if verb == "cross" {
		if dest, _ := f.woodCross(site); dest != "" {
			f.warpInFormation(f.place(dest).point)
			f.Progress.Message = f.place(dest).Name
		}
		return
	}
	i, n, s := f.woodCurrent(site)
	if i < 0 {
		return
	}
	d := &f.secondToll.wood
	q := d.Jobs[i].Quest
	for k := range s.Choices {
		if verb != f.woodToken(i, n, k) {
			continue
		}
		f.dirty = true
		if i == 1 && n == 1 && f.Marks[yokeGuard] != 0 {
			f.defendYoke(site, k)
			return
		}
		if q.ID == woodPullQuest {
			if !f.pullWork(n, k, s) {
				return
			}
		} else if q.ID == woodDewQuest {
			if !f.dewWork(n, k, s) {
				return
			}
		} else if i >= woodTokens && i <= woodLamp {
			if !f.woodWatchWork(i, n, k, s) {
				return
			}
		} else if i >= woodRegister {
			if !f.menderWork(i, n, k, s) {
				return
			}
		} else if i >= 21 {
			if !f.rootWork(i, n, k, s) {
				return
			}
		} else if i >= 17 {
			if !f.roostWork(i, n, k, s) {
				return
			}
		} else if i == 15 && n == 0 {
			f.Marks[woodBatch] = k + 1
		} else if i == 9 && n == 0 && k == 1 {
			if !f.wakeBud() {
				return
			}
			n += 2
			f.questItem(q.Event, 2)
		} else if i == 10 && n == 1 {
			f.Marks[woodWater] = k + 1
		} else if i == 6 && n == 1 {
			if !f.turnYard(k) {
				f.detourHost = site
				return
			}
		} else if i == 5 && n == 2 {
			f.Marks[woodShaft] = k + 1
		} else if i == 1 && n == 0 {
			f.Marks[woodRoute] = k + 1
			f.Marks[yokeGuard] = yokeOffer
			f.detourHost = site
		} else if k != s.Correct {
			f.detourHost = site
			f.Marks["retry:"+site] = 1
			f.Progress.Message = s.Retry
			return
		}
		if i >= 13 && i < 17 && !f.garthWork(i, n) {
			return
		}
		if i == 11 && n == 2 {
			f.give(d.Ridge.Gifts[f.ridgeOutlet()], 1)
		}
		if i >= 3 && i < 8 && !f.fitYard(i, n, site) {
			return
		}
		delete(f.Marks, "retry:"+site)
		if i == 0 && n == 0 {
			f.Marks[woodSide] = 1 + f.woodIndex()
		}
		timedStep, seconds := d.timed(i)
		if n == timedStep || n == timedStep-1 {
			if n == timedStep && f.woodSeconds() > 0 {
				delete(f.Marks, woodUntil)
			} else {
				f.Marks[woodUntil] = int(math.Ceil(f.Elapsed*1000)) + seconds*1000
				if n == timedStep {
					f.Progress.Message = f.woodStep(i, n).Task
					return
				}
			}
		}
		f.questItem(q.Event, 1)
		if n+1 >= q.Goal {
			f.Progress.Message = q.ReturnNote
		} else {
			f.Progress.Message = f.woodStep(i, n+1).Task
		}
		return
	}
}
