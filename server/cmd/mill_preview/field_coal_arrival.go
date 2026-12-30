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
	coalPrefix = "toll_pier_coal_"
	coalTram   = coalPrefix + "tram"
	coalHome   = coalPrefix + "home"
	coalClock  = "coal_clock"
	coalHound  = "coal_hound"
	coalPicker = "coal:picker"
	coalHunt   = "coal:hunt"
	coalSide   = "coal:side"
	coalEmber  = "coal:ember"
	coalClose  = "brake:"
	coalFirst  = "coal:first"
)

type coalPickerRun struct {
	Seconds                                                                   int
	Lead, West, Offer, Accept, Hunt, Back, Late, Leave, Claim, Thanks, Report string
}

type coalArrival struct {
	ShiftLine shiftLine
	Night     *nightRun

	follow   map[string][]orchardLink
	Picker   coalPickerRun
	relief   *coalRelief
	sluice   *secondSluice
	slice    *sliceOrder
	roots    *rootExchange
	Choir    coalChoir
	Sounding coalSounding
	Yard     coalYard
	Meadow   coalMeadow
	Spill    coalSpill
	Coal     struct {
		fieldRect
		Name string
	}
	Jobs                                                        []coalJob
	Writ, Winds, First, Gifts                                   []string
	Passage, Leave, Out, Back, Starter, Countdown, Carry, Prize string
	MillGuide, MillTitle, MillRoute                             string
	Seconds                                                     int
}

type coalJob struct {
	riverJob
	Alternate riverStep
	Reverse   []riverStep
}

func (f *fieldSession) initCoalArrival(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_arrival.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.coal
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if d.Coal.Name == "" || len(d.Jobs) != 3 || len(d.Writ) != 3 || len(d.Winds) != 2 || len(d.First) != 2 || len(d.Gifts) != 2 || d.Passage == "" || d.Leave == "" || d.Out == "" || d.Back == "" || d.MillGuide == "" || d.MillTitle == "" || d.MillRoute == "" || d.Starter == "" || !strings.HasPrefix(d.Countdown, "%d") || strings.Count(d.Countdown, "%s") != 1 || d.Carry == "" || d.Seconds <= 0 {
		return fmt.Errorf("missing orchard terms")
	}
	r := d.Picker
	if r.Lead == "" || r.West == "" || r.Seconds <= 0 || strings.Count(r.Offer, "%d") != 1 || r.Accept == "" || r.Hunt == "" || r.Back == "" || r.Late == "" || r.Leave == "" || r.Claim == "" || r.Thanks == "" || r.Report == "" {
		return fmt.Errorf("invalid picker rescue")
	}
	prev := ""
	for i, id := range []string{"coal_wind", "coal_flue", "coal_brake"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || len(j.Steps) != 2 || q.Level != [3]int{14, 14, 15}[i] || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 0 {
			return fmt.Errorf("invalid orchard job %s", id)
		}
		q.After, q.Event, q.Goal = prev, "coal:"+id, 2
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	var layer map[string]json.RawMessage
	if err := json.Unmarshal(b, &layer); err != nil {
		return err
	}
	var sites []map[string]any
	if err := json.Unmarshal(layer["sites"], &sites); err != nil {
		return err
	}
	for _, site := range sites {
		if site["id"] == d.Jobs[0].Steps[0].Site {
			site["west"] = f.Seed&1 == 0
		}
	}
	if layer["sites"], err = json.Marshal(sites); err != nil {
		return err
	}
	if b, err = json.Marshal(layer); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"coal", b}); err != nil {
		return err
	}
	if err = f.initCoalSpill(dir); err != nil {
		return err
	}
	if err = f.initCoalMeadow(dir); err != nil {
		return err
	}
	if err = f.initCoalYard(dir); err != nil {
		return err
	}
	if err = f.initSounding(dir); err != nil {
		return err
	}
	if err := f.initCoalRelief(dir); err != nil {
		return err
	}
	if err := f.initKilnChoir(dir); err != nil {
		return err
	}
	if err := f.initSluice(dir); err != nil {
		return err
	}
	if err := f.initRoots(dir); err != nil {
		return err
	}
	if err := f.initSlice(dir); err != nil {
		return err
	}
	if err := f.initNightRun(dir); err != nil {
		return err
	}
	d.linkOffers()
	return nil
}

type orchardLink struct {
	from, to *questDef
}

func (d *coalArrival) linkOffers() {
	d.follow = make(map[string][]orchardLink)
	seen := make(map[string]*questDef)
	link := func(q *questDef) {
		seen[q.ID] = q
		if before := seen[q.After]; before != nil {
			d.follow[before.Name] = append(d.follow[before.Name], orchardLink{before, q})
		}
	}
	for i := range d.Jobs {
		link(&d.Jobs[i].Quest)
	}
	for i := range d.Yard.Jobs {
		link(&d.Yard.Jobs[i].Quest)
	}
	for _, jobs := range [][]coalJob{d.Sounding.Jobs, d.Choir.Jobs} {
		for i := range jobs {
			link(&jobs[i].Quest)
		}
	}
	if d.sluice != nil {
		link(&d.sluice.Quest)
	}
	for _, links := range d.follow {
		slices.SortStableFunc(links, func(a, b orchardLink) int { return a.to.Level - b.to.Level })
	}
	for i := range d.Meadow.Jobs {
		link(&d.Meadow.Jobs[i].Quest)
	}
}

func (f *fieldSession) orchardHandoff(v *fieldFrame) {
	if len(f.Recent) == 0 || v.Pinned != "" || v.HideObjective || !f.inCoal(f.anchor()) {
		return
	}
	for _, link := range f.secondToll.coal.follow[f.Recent[0].Name] {
		if f.chainHandoff(v, *link.from, *link.to) {
			return
		}
	}
}

func (f *fieldSession) inCoal(at point) bool {
	return f.secondToll.coal.Coal.inside(at) || f.inChoir(at)
}

func (f *fieldSession) checkCoalArrival() error {
	d := &f.secondToll.coal
	if f.place(coalTram).Kind != "toll" || !f.wild.Reach.inside(f.place(coalTram).point) || f.place(coalHome).Kind != "toll" || !f.inCoal(f.place(coalHome).point) || f.place("coal_camp").Kind != "rest" {
		return fmt.Errorf("invalid ash wagon")
	}
	for _, id := range []string{d.Prize, d.Gifts[0], d.Gifts[1]} {
		if f.material(id).ID == "" {
			return fmt.Errorf("missing orchard supply %s", id)
		}
	}
	if err := d.Spill.Rescue.check(f); err != nil {
		return err
	}
	if err := d.Spill.Runner.check(f); err != nil {
		return err
	}
	if err := f.checkNightRun(); err != nil {
		return err
	}
	if err := f.checkShiftLine(); err != nil {
		return err
	}
	if err := f.checkCoalAssay(); err != nil {
		return err
	}
	for _, w := range d.Spill.Wares {
		if f.material(w.Item).ID == "" || w.Price <= f.material(w.Item).Value {
			return fmt.Errorf("invalid Shift kitchen offer %s", w.Item)
		}
	}
	for _, j := range append(slices.Clip(d.Jobs), d.Meadow.Jobs...) {
		if s := f.place(j.Quest.NPC); s.Kind != "npc" || !f.inCoal(s.point) {
			return fmt.Errorf("missing wind reader")
		}
		stations := append(slices.Clip(j.Steps), j.Reverse...)
		if j.Alternate.Site != "" {
			stations = append(stations, j.Alternate)
		}
		for _, s := range stations {
			at := f.place(s.Site)
			if !strings.HasPrefix(s.Site, coalPrefix) || at.Kind != "toll" || !f.inCoal(at.point) || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid orchard station %s", s.Site)
			}
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == coalClock && p.Level == d.Jobs[1].Quest.Level && f.inCoal(p.point) }) {
		return fmt.Errorf("missing clock")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == coalHound && f.inCoal(p.point) }) {
		return fmt.Errorf("missing pit hound")
	}
	if err := f.checkCoalMeadow(); err != nil {
		return err
	}
	if err := f.checkCoalYard(); err != nil {
		return err
	}
	if err := f.checkSounding(); err != nil {
		return err
	}
	if err := f.checkCoalRelief(); err != nil {
		return err
	}
	if err := f.checkSluice(); err != nil {
		return err
	}
	return f.checkChoir()
}

func (f *fieldSession) coalPass() int {
	if f.activeLevel() < f.secondToll.coal.Jobs[0].Quest.Level {
		return -1
	}
	if f.done("salt_wages") {
		return 0
	}
	if f.done(diveFinal) {
		if f.Marks[diveRuling] == 2 {
			return 2
		}
		return 1
	}
	return -1
}

func (f *fieldSession) coalDirection(q *journalEntry, pos point) bool {
	if f.choirDirection(q, pos) {
		return true
	}
	if !strings.HasPrefix(q.ID, "coal_") && !(q.ID == bowlQuest && strings.HasPrefix(q.Action, "use:"+coalPrefix)) && !(q.ID == rootQuest && f.inCoal(f.place(strings.TrimPrefix(q.Action, "use:")).point)) {
		if !f.inCoal(pos) {
			return false
		}
		q.Local = false
		q.via(f.place(coalHome))
		return true
	}
	q.Region = f.secondToll.coal.Coal.Name
	q.Local = f.inCoal(pos)
	switch {
	case q.Local:
		f.silverDirection(q, pos)
	case f.inMint(pos):
		q.via(f.place(mintReturn))
	case f.wild.Reach.inside(pos):
		q.via(f.place(coalTram))
	default:
		f.routeToWildSite(q, f.place("salt_back"))
	}
	return true
}

func (f *fieldSession) coalRemaining() int {
	return max(0, (f.Marks[coalEmber]-int(math.Round(f.Elapsed*1000))+999)/1000)
}

func (f *fieldSession) readingCoalBrake() bool {
	if f.coalRemaining() == 0 || f.Marks[coalPicker] == 1 {
		return false
	}
	i, n := f.coalCurrent()
	if i != 2 || n != 1 {
		return false
	}
	j := &f.secondToll.coal.Jobs[i]
	site := j.Steps[n].Site
	if f.Marks[coalSide] == 2 {
		site = j.Alternate.Site
	}
	return f.detourHost == site && f.near(f.place(site)) && !f.inBattle()
}

func (f *fieldSession) coalStep(i, n int) riverStep {
	d := &f.secondToll.coal
	j := d.Jobs[i]
	s := j.Steps[n]
	switch i {
	case 0:
		wind := int(uint64(f.Seed) % 2)
		if n == 0 {
			s.Line += " " + d.Winds[wind]
		} else if wind == 1 {
			s = j.Alternate
		}
	case 1:
		if n == 1 && f.Marks[coalHunt] > 0 {
			s = j.Alternate
		}
	case 2:
		if n == 0 && f.foe(coalHound) != nil {
			s.Line = d.Picker.Lead
			s.Choices = []string{d.Picker.West, s.Choices[1]}
		}
		if n == 1 && f.Marks[coalPicker] > 0 {
			r := d.Picker
			s.Choices = []string{r.Leave}
			switch {
			case f.coalRemaining() == 0:
				s.Task, s.Line = r.Late, r.Late
				s.Choices = j.Steps[1].Choices
			case f.Marks[coalPicker] == 2:
				s.Task, s.Line = fmt.Sprintf(d.Countdown, f.coalRemaining(), r.Back), r.Thanks
				s.Choices = []string{r.Claim}
			default:
				s.Task, s.Line = fmt.Sprintf(d.Countdown, f.coalRemaining(), r.Hunt), r.Hunt
			}
		} else if n == 1 {
			if f.coalRemaining() == 0 {
				s = f.coalStep(i, 0)
				s.Task = d.Starter
			} else {
				if f.Marks[coalSide] == 2 {
					s = j.Alternate
				} else if f.foe(coalHound) != nil {
					s.Line = fmt.Sprintf(d.Picker.Offer, d.Picker.Seconds)
					s.Choices = append(slices.Clip(s.Choices), d.Picker.Accept)
				}
				s.Task = fmt.Sprintf(d.Countdown, f.coalRemaining(), s.Task)
			}
		}
	default:
		return f.spillStep(j, n)
	}
	return s
}

func (f *fieldSession) coalBook(book []questDef) []questDef {
	d := &f.secondToll.coal
	for i, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done(q.After) || f.activeLevel() < q.Level || f.coalPass() < 0) {
			break
		}
		if q.ID == leatBurn && len(f.rules.Levels) >= 16 && (f.Marks[leatStep] != 0 || f.progress(q) == 0) {
			q.Description = d.Spill.Rescue.Intro
		}
		if bell := f.Marks[leatBell]; bell >= 1 && bell <= 2 && f.Marks[leatStep] == leatClear {
			if q.ID == leatBurn {
				q.ReadyLine = d.Spill.Rescue.Thanks[bell-1]
			}
			if q.ID == "coal_water" {
				q.Description = d.Spill.Rescue.News[bell-1] + " " + q.Description
			}
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if k := f.Marks[coalWater]; q.ID == "coal_water" && k >= 1 && k <= 2 {
				q.Coda = d.Spill.Posted[k-1]
				if d.sluice != nil && f.done(sluiceQuest) {
					q.Coda = d.sluice.Kitchen
				}
				if !f.done("coal_smoke") {
					q.Coda = d.Spill.Next + " " + q.Coda
				}
				if len(f.rules.Levels) >= 20 && f.Marks[shiftPaid] == 0 {
					q.Coda += " " + d.ShiftLine.Lead
				}
				q.Coda += f.supperLead(true)
				if d.slice != nil && !f.done(sliceQuest) {
					q.Coda += " " + d.slice.Lead
				}
				if len(d.Choir.Jobs) > 0 && !f.done("coal_lift") && f.Marks[kitchenRoute] == 0 {
					q.Coda += " " + d.Spill.Runner.Lead
				}
				q.ReadyLine += " " + q.Coda
			}
			if k := f.Marks[coalFirst]; i == 2 && (k == 1 || k == 2) {
				q.Coda = d.First[k-1]
				if k == 1 && f.Marks[coalPicker] == 2 {
					q.Coda += " " + d.Picker.Report
				}
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.coalStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			if i == 2 && n == 1 && f.Marks[coalPicker] == 1 && f.coalRemaining() > 0 {
				q.To = d.Jobs[1].Steps[1].Site
			}
		}
		book = append(book, q)
	}
	book = f.hoistBook(f.flockBook(book))
	book = f.choirBook(f.sowBook(book))
	return f.rootBook(f.sliceBook(f.nightBook(f.sluiceBook(f.reliefBook(book)))))
}

func (f *fieldSession) coalCurrent() (int, int) {
	for i, j := range f.secondToll.coal.Jobs {
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.Marks["accepted:"+q.ID] > 0 && n < q.Goal {
			return i, n
		}
		break
	}
	return -1, 0
}

func (f *fieldSession) coalTaskCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.coal
	c.Quest, c.Question = d.Coal.Name, site.Name
	if f.loomCard(site.ID, c, add) || f.sliceCard(site.ID, c, add) || f.sluiceCard(site.ID, c, add) || f.bowlCard(site.ID, c, add) {
		return c
	}
	if strings.HasPrefix(site.ID, reliefPrefix) {
		return f.coalReliefCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, choirPrefix) {
		return f.kilnChoirCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, sowPrefix) {
		return f.emberSowCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, yardPrefix) {
		return f.hoistCard(site.ID, c, add)
	}
	if strings.HasPrefix(site.ID, flockPrefix) {
		return f.flockCard(site.ID, c, add)
	}
	switch site.ID {
	case coalTram:
		if f.detourHost == coalTram && f.secondToll.mint.Board.page == tramOrder && f.mintOrderOpen() && f.coalPass() >= 0 && !f.done("coal_roof") {
			return f.mintOrderCard(c, add)
		}
		if k := f.coalPass(); k < 0 {
			c.Clue = d.Passage
			add("leave", d.Leave)
		} else {
			c.Clue = d.Writ[k]
			if f.done("coal_roof") {
				c.Clue += " " + d.MillRoute
			}
			add("out", d.Out)
			if f.mintOrderOpen() && !f.done("coal_roof") {
				m := &f.secondToll.mint.Order
				c.Clue += " " + m.WagonLine
				add(tramOrder, fmt.Sprintf(m.Wagon, m.Price, f.material(m.Item).Name))
				if f.detourHost == coalTram {
					f.previewMintOrder(&c.Replies[len(c.Replies)-1], f.hero(f.Lineup[f.Leader]))
				}
			}
		}
		return c
	case coalScales:
		if f.done("coal_water") {
			return f.coalAssayCard(c, add)
		}
	case coalHome:
		c.Clue = d.Back
		if f.done("coal_roof") {
			c.Clue = ""
			f.bottleCard(c, add)
			c.Clue = strings.TrimSpace(d.MillRoute + " " + c.Clue)
			add("mill", d.MillGuide)
		}
		add("back", d.Back)
		return c
	}
	i, n := f.coalCurrent()
	if site.ID == coalStall && (i < 0 || d.Jobs[i].Quest.ID != "coal_water" || n != 1) {
		return f.shiftCard(c, add)
	}
	if i < 0 {
		return nil
	}
	j := d.Jobs[i]
	s := f.coalStep(i, n)
	if s.Site != site.ID {
		if i == 1 && n == 1 && site.ID == j.Steps[0].Site && f.Marks[coalHunt] != 0 {
			s = j.Steps[0]
			s.Choices = s.Choices[:1]
		} else if i == 2 && n == 1 && f.coalRemaining() == 0 && (site.ID == j.Steps[1].Site || site.ID == j.Alternate.Site) {
			c.Clue = d.Starter
			add("leave", d.Leave)
			return c
		} else {
			return nil
		}
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if j.Quest.ID == leatBurn && n == 1 && f.rescuingLeni() {
		f.leatCard(c, s, add)
		return c
	}
	if i == 2 && f.readingCoalBrake() {
		c.Dismiss = coalClose + site.ID
	}
	if f.Marks["retry:"+s.Site] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		s.offer(c, add, fmt.Sprintf("%d:%d", n, k), label)
	}
	return c
}

func (f *fieldSession) coalReply(site, verb string) {
	d := &f.secondToll.coal
	f.detourHost = ""
	if strings.HasPrefix(verb, "loom:") {
		f.loomReply(site, verb)
		return
	}
	if site == coalTram && f.mintOrderOpen() && f.coalPass() >= 0 && !f.done("coal_roof") {
		board := &f.secondToll.mint.Board
		switch {
		case verb == tramOrder:
			board.page = tramOrder
			f.detourHost = site
			return
		case verb == "wagon-back":
			board.page = ""
			f.detourHost = site
			return
		case board.page == tramOrder && strings.HasPrefix(verb, "order:"):
			board.page = ""
			f.mintOrderReply(verb)
			return
		}
	}
	if action, ok := strings.CutPrefix(verb, "slice:"); ok {
		f.sliceReply(site, action)
		return
	}
	if action, ok := strings.CutPrefix(verb, "night:"); ok {
		f.nightReply(site, action)
		return
	}
	if action, ok := strings.CutPrefix(verb, "line:"); ok {
		f.shiftReply(site, action)
		return
	}
	if order, ok := strings.CutPrefix(verb, "basket:"); ok {
		f.kitchenReply(site, order)
		return
	}
	if strings.HasPrefix(verb, "sluice:") {
		f.sluiceReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "bowl:") {
		f.bowlReply(site, verb)
		return
	}
	if strings.HasPrefix(site, reliefPrefix) {
		f.reliefReply(site, verb)
		return
	}
	if strings.HasPrefix(site, choirPrefix) {
		f.kilnChoirReply(site, verb)
		return
	}
	if strings.HasPrefix(site, sowPrefix) {
		f.emberSowReply(site, verb)
		return
	}
	if strings.HasPrefix(site, yardPrefix) {
		f.hoistReply(site, verb)
		return
	}
	if strings.HasPrefix(site, flockPrefix) {
		f.flockReply(site, verb)
		return
	}
	if site == coalScales && strings.HasPrefix(verb, "assay:") {
		f.coalAssayReply(verb)
		return
	}
	if site == coalStall && f.done("coal_water") && strings.HasPrefix(verb, "buy:") {
		f.buyProvisions(site, verb)
		return
	}
	switch verb {
	case "buy":
		if site == coalStall {
			f.buyShiftSupply(false)
		}
		return
	case "leave":
		return
	case "parcel":
		if site == coalHome {
			f.packBottles()
		}
		return
	case "out", "back", "mill":
		if verb == "mill" || verb == "back" && f.Marks[millTrail] == millWagon {
			if site != coalHome || !f.done("coal_roof") || !f.near(f.place(site)) || f.inBattle() {
				return
			}
			f.startMillGuide(millLaunch)
		}
		dest := coalTram
		if verb == "out" {
			if f.coalPass() < 0 {
				return
			}
			dest = coalHome
		}
		f.warpInFormation(f.place(dest).point)
		switch {
		case dest == coalHome:
			f.landAt(d.Coal.Name)
			if !f.done("coal_wind") && f.Marks["accepted:coal_wind"] == 0 && (f.Pinned == "" || f.Pinned == "coal_wind") {
				f.Progress.Message = f.secondToll.mint.Board.Yard
			}
		case f.done("coal_roof"):
			f.Progress.Message = d.MillRoute
		default:
			f.landAt(f.almanac.Places["reach"].Name)
		}
		return
	}
	i, n := f.coalCurrent()
	if i < 0 {
		return
	}
	j := d.Jobs[i]
	q := j.Quest
	s := f.coalStep(i, n)
	if q.ID == leatBurn {
		if n == 1 && f.rescuingLeni() {
			f.leatReply(i, site, verb)
			return
		}
		if s.Site != site || !f.near(f.place(site)) || f.inBattle() || verb != fmt.Sprintf("%d:0", n) && verb != fmt.Sprintf("%d:1", n) {
			return
		}
	}
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch {
	case i == 1 && site == j.Steps[0].Site:
		f.Marks[coalHunt] = k
		if n == 1 {
			f.dirty = true
			f.Progress.Message = j.Steps[1].Task
			return
		}
	case i == 1 && f.Marks[coalHunt] != 0:
		f.Progress.Message = s.Task
		return
	case i == 2 && site == j.Steps[0].Site:
		if f.Marks[coalPicker] != 0 {
			return
		}
		f.Marks[coalSide] = k + 1
		f.Marks[coalEmber] = int(math.Round(f.Elapsed*1000)) + d.Seconds*1000
		if n == 0 {
			f.questItem(q.Event, 1)
		} else {
			f.dirty = true
		}
		f.Progress.Message = d.Carry
		return
	case i == 2 && n == 1:
		if site != s.Site || f.coalRemaining() == 0 && f.Marks[coalPicker] == 0 {
			return
		}
		side := f.Marks[coalSide]
		if side != 1 && side != 2 {
			return
		}
		if k == 1 {
			if side != 1 || f.Marks[coalPicker] != 0 || f.foe(coalHound) == nil {
				return
			}
			f.questItem(coalPicker, 1)
			f.Marks[coalEmber] = int(math.Round(f.Elapsed*1000)) + d.Picker.Seconds*1000
			f.Progress.Message = d.Picker.Hunt
			return
		}
		count := 1
		if f.Marks[coalPicker] == 2 && f.coalRemaining() > 0 && side == 1 {
			count++
		} else {
			delete(f.Marks, coalPicker)
		}
		f.questItem(coalFirst, side)
		f.give(d.Gifts[side-1], count)
		delete(f.Marks, coalEmber)
	case n == 0 && q.ID == "coal_prime":
		if !f.adjustPump(k == 1) {
			return
		}
	case n == 1 && q.ID == "coal_prime" && len(f.rules.Levels) >= 20:
		if site != s.Site || !f.near(f.place(site)) || f.inBattle() || verb != fmt.Sprintf("1:%d", k) || f.Marks[coalHeader] != 0 {
			return
		}
		f.Marks[coalHeader] = k + 1
		q.ReturnNote = d.Spill.HeaderTank.Ready[k]
	case n == 0 && q.ID == "coal_lining":
		f.Marks[coalTool] = k + 1
	case n == 0 && q.ID == "coal_water":
		f.Marks[coalWater] = k + 1
	case s.Correct != k:
		f.questItem("retry:"+site, 1)
		f.Progress.Message = s.Retry
		return
	}
	if q.ID == leatBurn && n == 0 && len(f.rules.Levels) >= 16 {
		f.leatAdvance(leatFind, 1)
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n == 0 {
		f.Progress.Message = f.coalStep(i, 1).Task
	}
}

func (f *fieldSession) coalDrop(e *foeState, p *lootPile) {
	if e.ID == cartThief && f.Marks[cartSignal] == cartDefend {
		delete(f.Marks, cartSignal)
		f.Marks[cartShoe] = cartRecovered
		f.dirty = true
		return
	}
	if e.ID == choirThief {
		f.resolveThiefLens(p)
		return
	}
	if e.ID == cisternBoss {
		f.stopCistern()
		return
	}
	if e.ID == choirKeeper {
		f.choirDrop(p)
		return
	}
	if e.ID == sowBoss {
		f.sowDrop(e, p)
		return
	}
	if e.ID == flockWolf {
		f.flockDrop(p)
		return
	}
	if e.ID == coalHound && f.Marks[coalPicker] == 1 && f.coalRemaining() > 0 {
		if i, n := f.coalCurrent(); i == 2 && n == 1 {
			f.questItem(coalPicker, 1)
		}
	}
	if e.ID != coalClock {
		return
	}
	d := &f.secondToll.coal
	p.Items = append(p.Items, f.lootMaterial(d.Prize, 1))
	if i, n := f.coalCurrent(); i == 1 && n == 1 && f.Marks[coalHunt] != 0 {
		f.questItem(d.Jobs[1].Quest.Event, 1)
	}
}
