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
	choirPrefix  = "toll_pier_choir_"
	choirHoist   = choirPrefix + "hoist"
	choirReturn  = choirPrefix + "return"
	choirKeeper  = "choir_keeper"
	choirThief   = "choir_snuff"
	choirLens    = "choir:lens"
	lensSaved    = 1
	lensMelted   = 2
	choirCall    = "choir:call"
	hammerDamped = 2
	pipeDamped   = 3
	choirUntil   = "choir:until"
	choirRoof    = "choir:roof"
)

type coalChoir struct {
	HomeLead string
	Upstairs string
	Wagon    string
	Lens     struct{ Item, Lead, Saved, Lost string }
	cistern  *ashCistern
	Hood     choirHood
	Shunt    shuntRule
	Lamps    lampRule
	Grate    grateRescue
	Bridge   bridgeDefense
	Filter   steamFilter
	Rescue   choirRescueDef
	bell     string
	RoofHelp struct {
		Brine                           int
		Hold                            float64
		Choices, Offer, Warning, Result [2]string
	}
	Striker struct {
		Drain, Repair               int
		Hammer, Pitch, Muted, Live  string
		Empty, Bait, Slate          string
		hammerOff, pipeOff, bothOff []fieldPhase
	}
	Trolley slateTrolley
	Shelter slateShelter
	Spring  springWatch
	Crew    strikerCrew

	Choir struct {
		fieldRect
		Name, Anchor, Quest string
		South               float64
	}
	Jobs                                                                                  []coalJob
	Slot, Prize, Rise, Sink, Home, Ride, Leave, Need, Clock, Expired, Danger, Heal, Crack string
	Repair, Shatter, Seconds                                                              int
	Clue, Report, Tune, Switch                                                            []string
	Phases                                                                                []fieldPhase
}

func (f *fieldSession) initKilnChoir(dir string) error {
	if len(f.rules.Levels) < 18 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_choir.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.coal.Choir
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 5 || len(d.Clue) != 2 || len(d.Report) != 2 || len(d.Tune) != 2 || len(d.Switch) != 2 || len(d.Phases) != 3 || d.Choir.Name == "" || d.Choir.Anchor != choirReturn || d.Choir.South != d.Choir.Z+d.Choir.D/2 || d.Seconds <= 0 || d.Repair <= 0 || d.Shatter <= 0 || d.Ride == "" || d.Leave == "" || d.Clock == "" || d.Expired == "" || d.Heal == "" || d.Crack == "" || d.Danger == "" || d.Sink == "" || d.Rise == "" || d.Home == "" || d.HomeLead == "" || d.Upstairs == "" || d.Wagon == "" || d.Need == "" {
		return fmt.Errorf("incomplete Choir")
	}
	prev := sowFinish
	for i, id := range []string{"coal_breath", "coal_draw", "coal_interval", "coal_orr", "coal_roof"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != [5]int{18, 19, 19, 20, 19}[i] || q.Name == "" || q.ReadyLine == "" || q.Description == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold <= 0 || len(j.Steps) != [5]int{2, 3, 4, 2, 2}[i] || len(j.Reverse) != [5]int{0, 2, 2, 0, 0}[i] {
			return fmt.Errorf("invalid Choir order %s", id)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "choir:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		if i != 3 {
			prev = id
		}
	}
	if err := f.mergeCoalBand("choir", b); err != nil {
		return err
	}
	return f.initCistern(dir)
}

func (f *fieldSession) expandWildChart(key string, south float64) error {
	var err error
	var world, wild map[string]json.RawMessage
	if err = json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	if err = json.Unmarshal(world["wilderness"], &wild); err != nil {
		return err
	}
	var charts []json.RawMessage
	if err = json.Unmarshal(wild["charts"], &charts); err != nil {
		return err
	}
	w := &f.wild.Wilderness
	if len(world[key]) == 0 {
		return fmt.Errorf("missing wilderness sheet %s", key)
	}
	index := len(charts)
	for i, raw := range charts {
		var sheet struct{ South float64 }
		if err := json.Unmarshal(raw, &sheet); err != nil {
			return err
		}
		if south == sheet.South {
			return fmt.Errorf("duplicate wilderness boundary for %s", key)
		}
		if south < sheet.South {
			index = i
			break
		}
	}
	charts = slices.Insert(charts, index, world[key])
	more := south - (w.Z + w.D/2)
	if more > 0 {
		w.Z += more / 2
		w.D += more
	}
	for k, v := range map[string]any{"z": w.Z, "d": w.D, "charts": charts} {
		if wild[k], err = json.Marshal(v); err != nil {
			return err
		}
	}
	if world["wilderness"], err = json.Marshal(wild); err != nil {
		return err
	}
	f.raw, err = json.Marshal(world)
	return err
}

func (f *fieldSession) inChoir(pos point) bool {
	r := f.secondToll.coal.Choir.Choir
	return r.W > 0 && r.inside(pos)
}

func (f *fieldSession) checkChoir() error {
	d := &f.secondToll.coal.Choir
	if len(d.Jobs) == 0 {
		return nil
	}
	if f.material(d.Lens.Item).ID == "" || d.Lens.Lead == "" || d.Lens.Saved == "" || d.Lens.Lost == "" {
		return fmt.Errorf("missing oil thief lens")
	}
	h := &d.RoofHelp
	if h.Brine < 1 || h.Brine > d.Shatter || h.Hold <= 0 || slices.Contains(h.Choices[:], "") || slices.Contains(h.Offer[:], "") || slices.Contains(h.Warning[:], "") || strings.Count(h.Result[0], "%d") != 1 || strings.Count(h.Result[1], "%g") != 1 {
		return fmt.Errorf("invalid roof crew help")
	}
	if err := d.Spring.check(f); err != nil {
		return err
	}
	if err := f.checkShelter(); err != nil {
		return err
	}
	if err := d.Trolley.check(f); err != nil {
		return err
	}
	if err := d.Filter.check(f); err != nil {
		return err
	}
	if err := d.Shunt.check(); err != nil {
		return err
	}
	if err := d.Lamps.check(f); err != nil {
		return err
	}
	if err := d.Bridge.check(f); err != nil {
		return err
	}
	if err := d.Grate.check(f); err != nil {
		return err
	}
	if err := d.Hood.check(f); err != nil {
		return err
	}
	if err := f.expandWildChart("choir", d.Choir.South); err != nil {
		return err
	}
	if f.material(d.Prize).ID == "" || f.place(choirHoist).Kind != "toll" || f.place(choirReturn).Kind != "toll" || !f.inChoir(f.place(choirReturn).point) || f.inChoir(f.place(choirHoist).point) {
		return fmt.Errorf("invalid Choir cage")
	}
	for i, j := range d.Jobs {
		if host := f.place(j.Quest.NPC); host.Kind != "npc" || f.inChoir(host.point) != (i > 0) {
			return fmt.Errorf("invalid Choir host")
		}
		for _, s := range append(slices.Clip(j.Steps), j.Reverse...) {
			if !strings.HasPrefix(s.Site, choirPrefix) || f.place(s.Site).Kind != "toll" || !f.inChoir(f.place(s.Site).point) || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid Choir station %s", s.Site)
			}
		}
	}
	for i, p := range d.Phases {
		if p.Name == "" || p.Levy.Warning == "" || p.Radius <= 0 || p.Frequency < 1 || p.Interval <= 0 || p.Windup <= 0 || p.Threshold <= 0 || i > 0 && d.Phases[i-1].Threshold <= p.Threshold {
			return fmt.Errorf("invalid Choir strike")
		}
	}
	if err := f.checkCistern(); err != nil {
		return err
	}
	if len(f.rules.Levels) < 20 {
		return nil
	}
	a := &d.Rescue
	if len(a.Warning) != len(d.Phases) || slices.Contains(a.Warning, "") || slices.Contains([]string{a.Offer, a.Question, a.Plan, a.Launch, a.Cancel, a.Task, a.Retry, a.Failed, a.Help, a.Clear, a.Won}, "") || strings.Count(a.Help, "%s") != 1 {
		return fmt.Errorf("invalid choir rescue")
	}
	if err := d.Crew.check(f); err != nil {
		return err
	}
	r := &d.Striker
	if len(d.Jobs[3].Steps) != 2 || len(d.Jobs[3].Steps[0].Choices) != 2 || r.Drain < 1 || r.Drain > fieldMaxMana || r.Repair <= d.Repair || r.Repair > 100 || r.Hammer == "" || r.Pitch == "" || r.Muted == "" || r.Live == "" || r.Slate == "" || r.Bait == "" || strings.Count(r.Empty, "%s") != 1 || d.Phases[2].Rebound == "" || d.Phases[1].Levy.Aim != "mana" {
		return fmt.Errorf("invalid glass striker")
	}
	r.hammerOff = slices.Clone(d.Phases)
	r.pipeOff = slices.Clone(d.Phases)
	r.hammerOff[0].Levy.Warning = r.Muted
	r.hammerOff[1].Levy.Mana = r.Drain
	r.hammerOff[1].Levy.Warning = fmt.Sprintf(r.Live, r.Drain)
	r.pipeOff[1].ResonateOnHit = false
	r.pipeOff[1].Levy.Warning = r.Pitch
	r.bothOff = slices.Clone(r.pipeOff)
	r.bothOff[0].Levy.Warning = r.Muted
	q := d.Jobs[3].Quest
	for _, p := range f.world.Patrols {
		if p.ID == choirKeeper && p.Level == 20 && f.inChoir(p.point) && p.Opener != nil {
			d.bell = p.Opener.Name
		}
	}
	if d.bell == "" || d.Slot == "" || q.Keepsake == nil || q.Quality < 1 || q.Quality >= len(f.economy.Rarities) {
		return fmt.Errorf("invalid Choir keeper")
	}
	f.economy.Drops.QuestSlots[q.ID] = d.Slot
	return nil
}

func (f *fieldSession) choirDirection(q *journalEntry, pos point) bool {
	inside := f.inChoir(pos)
	id, ok := strings.CutPrefix(q.Action, "use:")
	if !ok {
		id = q.Speaker
	}
	if !strings.HasPrefix(id, choirPrefix) && id != "choir_pell" || id == choirHoist {
		if !inside {
			return false
		}
		q.Local = false
		q.via(f.place(choirReturn))
		return true
	}
	q.Region = f.secondToll.coal.Choir.Choir.Name
	q.Local = inside
	switch {
	case inside:
		if q.ID == springShift && !q.Ready && !q.Offer && !q.Done {
			q.Beacon = f.springSpot()
		}
		if q.ID == "coal_breath" {
			if v := f.lampView(); v != nil && v.Plate != 0 {
				q.Beacon = &fieldSite{ID: choirPrefix + "plate", Name: f.secondToll.coal.Choir.Lamps.Plates[v.Plate-1], Kind: "search", Prop: "quest", point: [2]point{v.Blue, v.Red}[v.Plate-1]}
			}
		}
		if q.ID == "coal_roof" {
			if f.ferraChase() {
				a := f.secondToll.coal.Choir.Trolley.Signal.Ferra
				q.Beacon = &fieldSite{ID: choirPrefix + "catch", Name: a.Name, Kind: "search", Prop: "quest", point: f.ferraCatch()}
			} else if cart := f.slateView(); cart != nil && (cart.Phase == cartRolling || cart.Phase == cartMissed) {
				d := &f.secondToll.coal.Choir.Trolley
				x, name := cart.Stop, d.Mark
				if cart.Phase == cartMissed {
					x, name = cart.Reset, d.Back
				}
				q.Beacon = &fieldSite{ID: choirPrefix + "stripe", Name: name, Kind: "search", Prop: "quest", point: point{X: x, Z: cart.Z}}
			}
		}
	case f.inCoal(pos):
		q.via(f.place(choirHoist))
	case f.inMint(pos):
		q.via(f.place(mintReturn))
	case f.wild.Reach.inside(pos):
		q.via(f.place(coalTram))
	default:
		f.routeToWildSite(q, f.place("salt_back"))
	}
	return true
}

func (f *fieldSession) choirSupply() int {
	if f.Marks[coalWater] == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) choirTime() int {
	return max(0, int(math.Ceil((float64(f.Marks[choirUntil])-f.Elapsed*1000)/1000)))
}

func (f *fieldSession) choirStep(i, n int) riverStep {
	d := &f.secondToll.coal.Choir
	j := d.Jobs[i]
	s := j.Steps[n]
	switch i {
	case 0:
		if n == 1 && f.Marks[lampPhase] > 0 {
			s.Task = f.lampCue()
		}
		if n == 1 && f.Marks[hoodHelp] == 0 {
			s.Line += " " + d.Hood.Lead
		}
	case 1:
		if f.choirSupply() == 1 && n < 2 {
			s = j.Reverse[n]
			if n == 0 && f.Marks[steamCloth] == filterReady {
				s.Task = d.Filter.Ready
			}
		} else if n == 0 {
			switch f.Marks[choirLens] {
			case lensSaved:
				s.Line += " " + d.Lens.Saved
			case lensMelted:
				s.Line += " " + d.Lens.Lost
			default:
				s.Task += " " + d.Lens.Lead
			}
		}
		if n == 1 {
			f.grateStep(&s)
		}
		if n == 0 && f.Marks[hoodHelp] == 1 {
			if f.Marks[hoodStandby] == 1 {
				s.Line += " " + d.Hood.Standby
			} else {
				s.Line += " " + f.hoodOffer(d.Hood.Feed)
			}
		}
	case 2:
		if n == 0 && f.bridgeThreat() {
			s.Task = d.Bridge.Ready
			if f.Marks[grateWave]&bridgeBoth != 0 {
				s.Task = d.Bridge.instruction(f.Marks[grateWave])
				s.Choices = nil
			}
			return s
		}
		if n == 3 {
			return f.strikerStep(s)
		}
		tone := int(f.Seed & 1)
		if n == 2 && f.choirTime() == 0 {
			s = j.Steps[0]
			s.Task = d.Expired
		} else if (n == 1 || n == 2) && tone == 1 {
			s = j.Reverse[n-1]
		}
		if n == 1 && f.Marks[grateResult] == grateWon {
			s.Site, s.Task, s.Line = j.Steps[0].Site, d.Grate.Relay, d.Grate.Signal
			s.Choices = []string{d.Grate.Low}
		}
		if f.Marks[leafBlank] == leafReed {
			s = f.leafValve(s, n)
		}
		if n < 3 {
			s.Line += " " + d.Tune[tone]
		}
		if n == 0 && f.Marks[hoodHelp] == 1 {
			s.Line += " " + fmt.Sprintf(d.Hood.Relay, f.chordSeconds())
		}
		if n == 2 && f.choirTime() > 0 {
			if f.Marks[hoodHelp] == 3 {
				s.Line = d.Hood.Waiting + " " + s.Line
			}
			s.Task += " " + fmt.Sprintf(d.Clock, f.choirTime())
		}
	case 3:
		if n == 0 && f.Marks[strikerFelt] == wrapDrum {
			s.Line = d.Crew.Wrapped
			s.Choices = []string{d.Crew.Both}
		}
		if roof := f.roofCrew(); n == 0 && roof != 0 {
			s.Line += " " + d.RoofHelp.Offer[roof-1]
		}
		if n == 0 && f.Marks[choirRetry] > 0 {
			s.Task = d.Rescue.Retry
		}
		if n == 1 {
			if f.Marks[choirCall] == choirRescue {
				s.Task, s.Line = d.Rescue.Task, d.Rescue.Plan
				return s
			}
			switch f.Marks[choirCall] {
			case hammerDamped:
				s.Line = fmt.Sprintf(d.Striker.Live, d.Striker.Drain)
			case pipeDamped:
				s.Line = d.Striker.Hammer
				if f.Marks[strikerFelt] == wrapDrum {
					s.Line = d.Crew.Wrapped
				}
			}
			s.Line += " " + d.Danger
		}
	case 4:
		if n == 0 {
			if q := d.Jobs[3].Quest; q.Level <= len(f.rules.Levels) && !f.done(q.ID) && f.progress(q) < q.Goal {
				s.Choices = d.RoofHelp.Choices[:]
			}
			s = f.bottleShipping(s)
			if b := f.builtAwning(); b != nil && f.Marks[awningBridge] == 0 {
				s.Line += " " + b.Kept
			}
			return s
		}
		if n == 1 {
			return f.slateStep(s)
		}
	}
	return s
}

func (f *fieldSession) choirBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Choir
	for i, j := range d.Jobs {
		q := j.Quest
		if q.Level > len(f.rules.Levels) || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if i == 0 {
			if crew := f.Marks[lampCrew]; crew == crewAbove || crew == crewBelow {
				q.Coda = d.Lamps.Receipt[crew-1]
				q.ReadyLine += " " + q.Coda
			}
			if f.Marks[hoodHelp] > 0 {
				q.Benefit += " " + d.Hood.Balanced
			} else if !f.done(q.ID) {
				q.Description += " " + d.Hood.Lead
			}
		}
		if i == 2 {
			q.Description = fmt.Sprintf(q.Description, f.chordSeconds())
			if f.bridgeThreat() {
				q.Description += " " + d.Bridge.Approach
			}
			if f.Marks[grateResult] == grateWon {
				q.Description += " " + d.Grate.Relay
			}
			if f.Marks[lampCrew] == crewAbove {
				q.Description += " " + d.Lamps.Valve
			}
		}
		if i == 2 && f.Marks[leafBlank] == leafReed {
			if f.Marks[leafAnswered] == 1 {
				q.Coda = f.secondToll.coal.Sounding.Leaf.Thanks
				q.ReadyLine += " " + q.Coda
			} else if !f.done(q.ID) && f.progress(q) < 2 {
				q.Description += " " + f.secondToll.coal.Sounding.Leaf.Offer
			}
		}
		if i > 0 && i <= 2 && f.Marks[hoodHelp] == i+1 {
			q.Coda = d.Hood.After[i-1]
		}
		if k := f.Marks[strikerFelt]; i == 2 && (k == wrapDrum || k == coverCrew) {
			q.Coda = strings.TrimSpace(q.Coda + " " + d.Crew.Report[k-1])
			q.ReadyLine += " " + d.Crew.Report[k-1]
		} else if i == 2 && f.Marks[strikerQuiet] == 2 {
			q.Coda = strings.TrimSpace(q.Coda + " " + d.Crew.Later)
			q.ReadyLine += " " + d.Crew.Later
		}
		if i == 1 {
			if f.Marks[hoodHelp] == 1 {
				q.Description += " " + f.hoodOffer(d.Hood.Feed)
			}
			q.Description += " " + d.Clue[f.choirSupply()]
			if f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
				q.Description += " " + d.Grate.Practice
			}
			if f.choirSupply() == 0 && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
				q.Description += " " + d.Lens.Lead
			}
			if f.choirSupply() == 1 && !f.done(q.ID) && f.progress(q) == 0 && f.Marks[steamCloth] == 0 {
				q.Description += " " + fmt.Sprintf(d.Filter.Lead, d.Filter.Price)
			}
			q.ReadyLine += " " + d.Report[f.choirSupply()]
			if k := f.Marks[grateResult]; k == grateWon || k == grateCrawl {
				q.Coda = d.Grate.Outcome[k-1]
				if f.done("coal_roof") && f.fitterReport() != "" {
					q.Coda = f.fitterReport()
				}
				q.ReadyLine += " " + q.Coda
			}
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if (i == 3 || i == 4) && len(f.rules.Levels) >= f.kiln.Measure.Quest.Level && !f.done(q.ID) {
				q.ReadyLine += " " + f.kiln.Measure.Lead
			}
			if i == 3 && f.secondToll.coal.sluice != nil && !f.done(sluiceQuest) && f.done("coal_water") {
				q.ReadyLine += " " + f.secondToll.coal.sluice.Lead
			}
			if i == 3 && f.Marks[choirRescueWon] == 1 {
				q.Coda = d.Rescue.Won
				q.ReadyLine += " " + q.Coda
			}
			if k := f.Marks[choirRoof]; i == 4 && k >= 1 && k <= 2 {
				q.Coda = d.Switch[k-1] + " " + d.HomeLead + " " + f.secondToll.mint.News.Lead
				if end, items := f.bottleReceipt(); end != "" {
					q.Coda = end + " " + d.HomeLead
					if f.Marks[bottlePaid] == 0 {
						q.Coda += " " + fmt.Sprintf(f.secondToll.coal.Yard.Bottles.Ticket, items)
					}
					q.Coda += " " + f.secondToll.mint.News.Lead
				}
				if report := f.fitterReport(); report != "" {
					q.Coda = report + " " + q.Coda
				}
				if result := f.awningEnd(); result != "" {
					q.Coda = result + " " + q.Coda
				}
				if d.Shelter.Quest.Goal > 0 && !f.done(shelterQuest) {
					lead, _, _ := f.shelterStory()
					q.Coda += " " + lead
				}
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.choirStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			if i == 0 && n == 1 && !f.workingBellows() {
				f.hoodGuide(&q)
			}
		}
		book = append(book, q)
	}
	return f.springWatchBook(f.shelterBook(f.cisternBook(book)))
}

func (f *fieldSession) choirCurrent(site string) (int, int) {
	jobs := f.secondToll.coal.Choir.Jobs
	for _, i := range f.activeSiteJobs(jobs) {
		j := &jobs[i]
		q := j.Quest
		if q.Level > len(f.rules.Levels) {
			continue
		}
		if i == 3 && site == j.Steps[0].Site && f.Marks[choirCall] == choirRescue && f.progress(q) == 1 && !f.inBattle() {
			return i, 0
		}
		if n := f.progress(q); n < q.Goal && f.choirStep(i, n).Site == site {
			return i, n
		}
	}
	return -1, 0
}

func (f *fieldSession) choirAccess() bool {
	return f.done(sowFinish) && f.activeLevel() >= 18 && (f.done("coal_breath") || f.Marks["accepted:coal_breath"] > 0)
}

func (f *fieldSession) kilnChoirCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.coal.Choir
	c.Quest, c.Question, c.Clue = d.Choir.Name, site.Name, d.Ride
	switch site.ID {
	case choirHoist:
		if f.choirAccess() {
			add("sink", d.Sink)
		} else {
			c.Clue = d.Need
			add("leave", d.Leave)
		}
		return c
	case choirReturn:
		b := &f.secondToll.coal.Yard.Bottles
		if b.open && f.cageShipment() {
			f.cageParcel(c, add)
			return c
		}
		c.Clue = d.Upstairs
		add("rise", d.Rise)
		if item, left := f.frameDelivery(); left > 0 {
			add("frame", fmt.Sprintf(f.secondToll.coal.Sounding.Frame.Served, f.material(item).Name, left))
		}
		if f.done("coal_roof") {
			c.Clue = d.Wagon
			if result := f.awningEnd(); result != "" {
				c.Clue = result + " " + c.Clue
			}
			add("home", d.Home)
			if f.cageShipment() {
				add("parcel:open", b.Cage.Check)
			}
		}
		return c
	}
	if f.shelterCard(site.ID, c, add) || f.sittingCard(site.ID, c, add) || f.cisternCard(site.ID, c, add) || !f.workingBellows() && f.hoodCard(site.ID, c, add) || f.filterCard(site.ID, c, add) {
		return c
	}
	i, n := f.choirCurrent(site.ID)
	if i < 0 {
		return nil
	}
	s := f.choirStep(i, n)
	if i == 4 && n == 1 && f.Marks[cartSignal] == cartQuiet {
		c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, s.Task, d.Trolley.Start
		add("leave", d.Leave)
		return c
	}
	if i == 3 && n == 0 && f.Marks[choirBrief] > 0 {
		c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, d.Rescue.Question, d.Rescue.Plan
		add("launch", d.Rescue.Launch)
		add("decline", d.Rescue.Cancel)
		return c
	}
	if len(s.Choices) == 0 {
		return nil
	}
	c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, s.Task, s.Line
	if f.Marks["retry:"+s.Site] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	if i == 0 && n == 0 && f.Marks[shuntRing] == 1 {
		f.shuntCard(c, add)
		return c
	}
	if i == 2 && n == 0 && f.bridgeThreat() {
		f.bridgeCard(c, add)
		return c
	}
	if i == 1 && n == 1 {
		d.Grate.card(f, c, add)
		return c
	}
	if i == 2 && n == 3 && f.Marks[strikerQuiet] > 0 {
		for k, label := range s.Choices {
			add(fmt.Sprintf("felt:%d", k), label)
		}
		return c
	}
	if i == 4 && n == 1 && f.Marks[cartSignal] != 0 {
		if f.Marks[cartSignal] == cartRing {
			add("divert:ring", s.Choices[0])
		} else {
			for k, label := range s.Choices {
				add(fmt.Sprintf("divert:%d", k), label)
			}
		}
		return c
	}
	if i == 0 && n == 1 && (f.Marks[lampPhase] == lampChoice || f.workingBellows()) {
		f.lampCard(c, add)
		if f.workingBellows() {
			return c
		}
	} else {
		for k, label := range s.Choices {
			add(fmt.Sprintf("%d:%d", n, k), label)
		}
	}
	switch {
	case i == 3 && n == 0:
		add("rescue", d.Rescue.Offer)
	case i == 0 && n == 1 && f.Marks[hoodHelp] == 0:
		add("hood:begin", d.Hood.Offer)
	case i == 1 && n == 0 && f.Marks[hoodHelp] == 1:
		if f.Marks[hoodStandby] == 1 {
			add("assist:cancel", d.Hood.Cancel)
		} else {
			add("assist:feed", f.hoodOffer(d.Hood.Send))
		}
	case i == 2 && n == 0 && f.Marks[hoodHelp] == 1:
		add("assist:west", d.Hood.Signal[0])
		add("assist:east", d.Hood.Signal[1])
	}
	return c
}

func (f *fieldSession) kilnChoirReply(site, verb string) {
	d := &f.secondToll.coal.Choir
	dest := ""
	switch {
	case site == choirHoist && verb == "sink" && f.choirAccess():
		dest = choirReturn
	case site == choirReturn && strings.HasPrefix(verb, "parcel:"):
		f.cageShipmentReply(verb)
		return
	case site == choirReturn && verb == "frame":
		f.collectFrame(site)
		return
	case site == choirReturn && verb == "rise":
		dest = choirHoist
	case site == choirReturn && verb == "home" && f.done("coal_roof"):
		dest = coalHome
		if f.Marks[millTrail] == millCage {
			f.startMillGuide(millWagon)
		}
	}
	if dest != "" {
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = f.place(dest).Name
		return
	}
	if strings.HasPrefix(verb, "canvas:") {
		f.shelterReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "sitting:") {
		f.sittingReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "filter:") {
		f.fitSteamCloth(site, verb)
		return
	}
	if strings.HasPrefix(verb, "hood:") {
		if !f.workingBellows() {
			f.hoodReply(site, verb)
		}
		return
	}
	if strings.HasPrefix(verb, "cistern:") {
		f.cisternReply(site, verb)
		return
	}
	i, n := f.choirCurrent(site)
	if i < 0 {
		return
	}
	j := d.Jobs[i]
	q := j.Quest
	s := f.choirStep(i, n)
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch {
	case i == 0 && n == 0:
		if verb != "0:0" && !f.fitShunt(verb) {
			return
		}
		f.Marks[lampPhase] = lampChoice
	case i == 0 && n == 1 && (f.Marks[lampPhase] == lampChoice || f.workingBellows()):
		f.lampReply(verb)
		return
	case i == 0 && n == 1 && verb != "1:0" && verb != "1:1":
		return
	case i == 0 && n == 1 && k == s.Correct:
		delete(f.Marks, lampPhase)
		delete(f.Marks, hoodTest)
	case i == 1 && n == 1:
		if f.Marks[grateWave] != 0 || f.inBattle() {
			return
		}
		if verb != "1:0" {
			f.openGrate(verb)
			return
		}
		d.Grate.reading = ""
		f.Marks[grateResult] = grateCrawl
	case i == 1 && n == 0 && verb == "assist:feed" && f.Marks[hoodHelp] == 1:
		f.Marks[hoodStandby] = 1
		f.dirty = true
		f.Progress.Message = d.Hood.Standby
		return
	case i == 1 && n == 0 && verb == "assist:cancel":
		delete(f.Marks, hoodStandby)
		f.dirty = true
		f.Progress.Message = f.hoodOffer(d.Hood.Feed)
		return
	case i == 1 && n == 0 && f.Marks[hoodStandby] == 1 && f.Marks[hoodHelp] == 1 && k == s.Correct:
		delete(f.Marks, hoodStandby)
		f.Marks[hoodHelp] = 2
		f.give(f.hoodSupply(), 1)
		f.questItem(q.Event, 2)
		f.Progress.Message = f.hoodOffer(d.Hood.Opened)
		return
	case i == 2 && n == 0 && f.bridgeThreat():
		f.bridgeReply(site, verb)
		return
	case i == 2 && n == 0 && strings.HasPrefix(verb, "assist:") && f.Marks[hoodHelp] == 1:
		if (verb == "assist:west") != (f.Seed&1 == 0) {
			f.Progress.Message = d.Hood.Wrong
			return
		}
		f.Marks[hoodHelp] = 3
		f.Marks[choirUntil] = int(math.Ceil(f.Elapsed*1000)) + 1000*f.chordSeconds()
		f.questItem(q.Event, 2)
		f.Progress.Message = d.Hood.Waiting + " " + f.choirStep(i, 2).Task
		return
	case i == 2 && n == 1:
		if k == 1 {
			if f.Marks[leafBlank] != leafReed || verb != "1:1" {
				return
			}
			f.Marks[leafMounted] = 1
		}
		f.Marks[choirUntil] = int(math.Ceil(f.Elapsed*1000)) + 1000*f.chordSeconds()
	case i == 2 && n == 2:
		if f.choirTime() == 0 {
			if site == j.Steps[0].Site {
				f.Marks[q.Event] = 1
				if f.Marks[hoodHelp] == 3 {
					f.Marks[hoodHelp] = 1
					delete(f.Marks, q.Event)
				}
				delete(f.Marks, choirUntil)
				delete(f.Marks, leafMounted)
				delete(f.Marks, "retry:"+site)
				f.dirty = true
				f.Progress.Message = f.choirStep(i, f.progress(q)).Task
			}
			return
		}
		if f.Marks[leafMounted] == 1 {
			if k != s.Correct {
				f.Marks["retry:"+site] = 1
				f.Progress.Message = s.Retry
				f.dirty = true
				f.detourHost = site
				return
			}
			delete(f.Marks, "retry:"+site)
			delete(f.Marks, leafMounted)
			f.Marks[leafAnswered] = 1
		}
		delete(f.Marks, choirUntil)
	case i == 2 && n == 3:
		if !f.ringRepair(verb) {
			return
		}
	case i == 3:
		if n == 0 && f.Marks[strikerFelt] == wrapDrum && verb == "0:0" {
			verb = "0:1"
		}
		if n == 0 {
			f.ringOrr(site, verb, q)
			return
		}
		f.Progress.Message = f.choirStep(i, 1).Line
		return
	case i == 4 && n == 0:
		f.questItem(choirRoof, k+1)
		f.Marks[cartPhase] = cartReady
		f.Marks[cartSignal] = cartChoose
	case i == 4 && n == 1 && f.Marks[cartPhase] == cartReady:
		if f.Marks[cartSignal] != 0 {
			f.signalReply(verb)
			return
		}
		if verb != "1:0" && verb != "1:1" {
			return
		}
		if k == 1 {
			if f.wideShoe() || !f.take(d.Trolley.Shoe, 1) {
				return
			}
			f.Marks[cartShoe] = 1
		}
		f.Marks[cartPhase] = cartRolling
		f.dirty = true
		f.Progress.Message = d.Trolley.Roll[f.shoalIndex(choirRoof)]
		return
	case i == 4 && n == 1:
		if verb != "1:0" || f.Marks[cartPhase] != 0 && f.Marks[cartPhase] != cartDocked {
			return
		}
		delete(f.Marks, cartPhase)
		delete(f.Marks, cartTravel)
		delete(f.Marks, cartShoe)
	case k != s.Correct:
		f.Marks["retry:"+site] = 1
		f.dirty = true
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.choirStep(i, n+1).Task
	}
}

func (f *fieldSession) roofCrew() int {
	if k := f.Marks[choirRoof]; (k == 1 || k == 2) && f.done("coal_roof") {
		return k
	}
	return 0
}

func (f *fieldSession) bellCrew(e *foeState) int {
	if e.ID == choirKeeper && e.Cast != "" && e.Cast == f.secondToll.coal.Choir.bell && f.Marks[choirCall] > 0 && e.Marked != 0 {
		return f.roofCrew()
	}
	return 0
}

func (f *fieldSession) catchBell(e *foeState) {
	if f.Marks[choirCall] == 0 || e.HP <= 1 {
		return
	}
	h := &f.secondToll.coal.Choir.RoofHelp
	switch f.roofCrew() {
	case 1:
		damage := min(e.HP-1, e.MaxHP*h.Brine/100)
		e.HP -= damage
		f.Progress.Message = fmt.Sprintf(h.Result[0], damage)
	case 2:
		e.Stun += h.Hold
		f.Progress.Message = fmt.Sprintf(h.Result[1], h.Hold)
	}
}

func (f *fieldSession) choirImpact(e *foeState, cast string, caught int) {
	if e.HP <= 1 || f.Marks[choirCall] == 0 {
		return
	}
	d := &f.secondToll.coal.Choir
	if cast == d.Phases[0].Name && caught > 0 {
		rate := d.Repair
		switch f.Marks[choirCall] {
		case hammerDamped:
			f.Progress.Message = d.Striker.Muted
			return
		case pipeDamped:
			if f.Marks[strikerFelt] == wrapDrum {
				f.Progress.Message = d.Striker.Muted
				return
			}
			rate = d.Striker.Repair
		}
		amount := min(e.MaxHP-e.HP, e.MaxHP*rate*caught/100)
		e.HP += amount
		f.Progress.Message = fmt.Sprintf(d.Heal, amount)
	} else if cast == d.Phases[2].Name && caught == 0 && !e.DrumCracked {
		e.DrumCracked = true
		amount := min(e.HP-1, e.MaxHP*d.Shatter/100)
		e.HP -= amount
		f.Progress.Message = fmt.Sprintf(d.Crack, amount)
	}
}

func (f *fieldSession) choirDrop(p *lootPile) {
	if f.Marks[choirCall] == 0 {
		return
	}
	d := &f.secondToll.coal.Choir
	q := d.Jobs[3].Quest
	if !f.done(q.ID) && f.progress(q) == 1 {
		f.questItem(q.Event, 1)
		if f.Marks[choirCall] == choirRescue {
			f.questItem(choirRescueWon, 1)
			f.Progress.Message = d.Rescue.Won
		}
		p.Items = append(p.Items, f.lootMaterial(d.Prize, 2))
	}
	delete(f.Marks, choirCall)
}

func (f *fieldSession) resolveThiefLens(p *lootPile) {
	d := &f.secondToll.coal.Choir
	if f.Marks[choirLens] != 0 || f.choirSupply() != 0 || len(d.Jobs) < 2 {
		return
	}
	q := d.Jobs[1].Quest
	if q.Level > len(f.rules.Levels) || !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || f.progress(q) > 0 {
		return
	}
	if p == nil {
		f.questItem(choirLens, lensMelted)
		f.Progress.Message = d.Lens.Lost
		return
	}
	f.questItem(choirLens, lensSaved)
	p.Items = append(p.Items, f.lootMaterial(d.Lens.Item, 1))
}
