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
	shoalPrefix   = "toll_pier_shoal_"
	shoalFerry    = shoalPrefix + "ferry"
	shoalReturn   = shoalPrefix + "return"
	shoalCoast    = shoalPrefix + "coast"
	shoalPass     = "shoal_writ"
	shoalEvidence = "shoal:evidence"
	shoalFreight  = "shoal:freight"
	shoalClicks   = "shoal:clicks"
	shoalSignal   = "shoal:signal"
	shoalLitter   = "shoal:litter"
	shoalPatch    = "shoal:patch"
	shoalUntil    = "shoal:until"
	shoalFirst    = "shoal:first"
)

type litterRoute struct{ Site, Guard, Risk, Task, Warning, Threat, Defend string }

type shoalLitterRun struct {
	Pawl                                                             rolyPawl
	Prize, Offer, Reserve, Wait, Secured, Line, Back, Aboard, Landed string
	Routes                                                           [2]litterRoute
}

type warrantPath struct {
	Steps [2]riverStep
	Reply string
	Coda  [2]string
}

const warrantRoute = "shoal:warrant"

func (f *fieldSession) warrantPath() *warrantPath {
	paths := &f.secondToll.shoals.Warrant
	if choice := f.Marks[warrantRoute]; choice > 0 && choice <= len(paths) {
		return &paths[choice-1]
	}
	return nil
}

const wreckHound = "shoal_scavenger"

type wreckHawser struct {
	Reach            float64
	Notice           [3]string
	Brace            int
	Warn, Lead, Task string
	Snap             patrolStrike
}

func (f *fieldSession) lineTaut(e *foeState) bool {
	job, _ := coilWatch(e.ID)
	return job != 0 && liveBlast(e) && e.Cast == f.secondToll.shoals.Hawser.Snap.Name
}

type tidalShoals struct {
	Runners    lampRunners
	Hawser     wreckHawser
	Names      namesBelow
	linen      shoalLinen
	Flag       flagWatch
	Outfit     sailclothOrder
	Passage    dockPassage
	WorkSignal workSignal
	Patch      struct {
		Offer, Found, Result []string
		Back, Inspect        string
	}
	Crane   craneRescue
	Canvas  canvasPursuit
	Launch  provingCourse
	Relief  reefRelief
	Brake   rescueBrake
	Unload  [2]unloadShift
	Warrant [2]warrantPath
	Surety  quaySurety
	Takeup  loadedTow
	Litter  shoalLitterRun
	Echo    bellWalk
	rent    *shaleRent
	bolts   *shoalBolts
	vane    *stormOrder
	seam    *seamOrder
	breach  *breachOrder
	bowl    *supperRun
	sitting *secondSitting

	Anvil     shoalAnvil
	Glass     shoalGlass
	Crossing  shoalBoards
	Pannier   shoalPannier
	Yew       rescueYew
	Muster    patrolMuster
	Lightship lightshipDef
	Inquiry   shoalInquiry
	Shore     struct{ Press, Ruling, Giving, Portions []string }
	Shoals    struct {
		fieldRect
		Name, Anchor string
		South        float64
	}
	Jobs                                                                          []coalJob
	Crew, Paper, Cord, Prices, Health, Chimes, Office                             []string
	Leave, Closed, Need, East, Back, Next, Fare, Haul, Signal, Miss, Dry, Expired string
	Target, Seconds                                                               int
	Pull                                                                          []int
	Slots                                                                         map[string]string
}

var shoalOrders = [...]struct {
	key                                  string
	level, stops, alternates, host, zone int
}{
	{"writ", 15, 3, 2, 0, 1},
	{"snag", 15, 3, 0, 1, 1},
	{"chain", 15, 3, 0, 1, 1},
	{"salt", 16, 3, 0, 2, 2},
	{"shelter", 16, 3, 3, 2, 2},
	{"call", 16, 3, 0, 2, 2},
	{"pitch", 17, 3, 4, 3, 3},
	{"tow", 17, 5, 0, 3, 3},
	{"reef", 17, 3, 0, 3, 3},
	{"post", 18, 3, 0, 3, 3},
	{"paper", 14, 3, 0, 0, 0},
	{"hold", 18, 3, 3, 4, 4},
	{"rig", 18, 3, 0, 4, 4},
	{"tiller", 19, 3, 0, 4, 4},
	{"optic", 19, 3, 0, 4, 4},
	{"light", 19, 4, 0, 4, 4},
	{"master", 20, 2, 0, 4, 4},
	{"pulp", 14, 3, 0, 0, 0},
	{"cedar", 14, 3, 0, 0, 0},
	{"change", 14, 3, 1, 0, 0},
}

func (f *fieldSession) initShoals(dir string) error {
	if len(f.rules.Levels) < 16 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_shoals.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.shoals
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(f.rules.Levels) >= 19 {
		linen, err := os.ReadFile(filepath.Join(dir, "field_shoal_linen.json"))
		if err != nil {
			return err
		}
		if err = json.Unmarshal(linen, &d.linen); err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, "field_shoal_wedge.json"))
		if err != nil {
			return err
		}
		if err = json.Unmarshal(data, &d.Lightship.Sights.wedge); err != nil {
			return err
		}
	}
	if len(f.rules.Levels) >= 18 {
		if err := f.initDrydockFishing(dir); err != nil {
			return err
		}
	}
	if len(d.Jobs) != len(shoalOrders) || len(d.Crew) != 3 || d.Shoals.Anchor != shoalReturn || d.Shoals.Name == "" || len(d.Pull) != 2 || d.Pull[0] <= 0 || d.Pull[1] <= 0 || d.Target != d.Pull[0]+2*d.Pull[1] || d.Seconds <= 0 || len(d.Slots) != 4 {
		return fmt.Errorf("invalid Tidemarks")
	}
	for _, lines := range [][]string{d.Patch.Offer, d.Patch.Found, d.Patch.Result, d.Paper, d.Cord, d.Prices, d.Health, d.Chimes, d.Office, d.Shore.Press, d.Shore.Ruling, d.Shore.Giving, d.Shore.Portions} {
		if len(lines) != 2 || slices.Contains(lines, "") {
			return fmt.Errorf("missing island terms")
		}
	}
	if slices.Contains([]string{d.Patch.Back, d.Patch.Inspect, d.Leave, d.Closed, d.Need, d.East, d.Back, d.Next, d.Fare, d.Haul, d.Signal, d.Miss, d.Dry, d.Expired}, "") {
		return fmt.Errorf("missing island signs")
	}
	prev := diveFinal
	for i, row := range shoalOrders {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != "shoal_"+row.key || q.Level != row.level || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 1 || len(j.Steps) != row.stops || len(j.Reverse) != row.alternates {
			return fmt.Errorf("bad island order %s", row.key)
		}
		switch row.key {
		case "hold":
			prev = "shoal_post"
		case "paper":
			prev = diveFinal
		case "pulp":
			prev = "shoal_paper"
		}
		q.After, q.Event, q.Goal = prev, "tidal:"+q.ID, len(j.Steps)
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = q.ID
	}
	if err := f.mergeCoalBand("shoals", b); err != nil {
		return err
	}
	if err := f.initShaleRent(dir); err != nil {
		return err
	}
	if err := f.initSupperRun(dir); err != nil {
		return err
	}
	if err := f.initSitting(dir); err != nil {
		return err
	}
	if err := f.initBreach(dir); err != nil {
		return err
	}
	if err := f.initWhiteSeam(dir); err != nil {
		return err
	}
	if err := f.initVane(dir); err != nil {
		return err
	}
	return f.initShoalBolts(dir)
}

func (f *fieldSession) checkShoals() error {
	d := &f.secondToll.shoals
	if len(d.Jobs) == 0 {
		return nil
	}
	if len(d.Jobs) != len(shoalOrders) || d.WorkSignal.Help == "" {
		return fmt.Errorf("missing island orders")
	}
	if err := d.Takeup.check(f); err != nil {
		return err
	}
	if err := d.Surety.check(f); err != nil {
		return err
	}
	if err := d.WorkSignal.link(f, &d.Jobs[12].riverJob, &d.Jobs[13].riverJob); err != nil {
		return err
	}
	if err := f.checkBreach(); err != nil {
		return err
	}
	if err := f.checkFlag(); err != nil {
		return err
	}
	if err := f.checkNames(); err != nil {
		return err
	}
	if err := d.Relief.check(); err != nil {
		return err
	}
	if err := d.Brake.check(d.Jobs[7]); err != nil {
		return err
	}
	if err := d.Anvil.check(f); err != nil {
		return err
	}
	r := d.Litter
	if err := r.Pawl.check(f); err != nil {
		return err
	}
	if f.material(r.Prize).ID == "" || slices.Contains([]string{r.Offer, r.Reserve, r.Wait, r.Secured, r.Line, r.Back, r.Aboard, r.Landed}, "") {
		return fmt.Errorf("missing litter terms")
	}
	for i, path := range r.Routes {
		if path.Warning == "" || path.Threat == "" || path.Defend == "" || path.Task == "" || path.Risk == "" || path.Site != []string{d.Jobs[4].Reverse[1].Site, d.Jobs[4].Steps[1].Site}[i] || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == path.Guard && p.dist(f.place(path.Site).point) < 4 }) {
			return fmt.Errorf("invalid litter route %s", path.Site)
		}
	}
	for _, step := range d.Jobs[6].Reverse {
		if step.Site != d.Jobs[6].Steps[0].Site || len(step.Choices) != 2 || step.Retry == "" {
			return fmt.Errorf("invalid field repair at %s", step.Site)
		}
	}
	if err := d.Pannier.check(f); err != nil {
		return err
	}
	if err := d.Crossing.check(f); err != nil {
		return err
	}
	if err := d.Glass.check(f); err != nil {
		return err
	}
	if err := f.checkMuster(d.Muster); err != nil {
		return err
	}
	if err := f.expandWildChart("shoals", d.Shoals.South); err != nil {
		return err
	}
	for _, s := range []string{shoalFerry, shoalReturn, shoalPrefix + "kite", shoalPrefix + "shale", shoalPrefix + "bank", shoalPrefix + "cod", shoalCoast} {
		if f.place(s).Kind != "toll" {
			return fmt.Errorf("missing ferry %s", s)
		}
	}
	slots := map[int]string{2: "feet", 5: "body", 8: "shoulders", 13: "main_hand"}
	for i, j := range d.Jobs {
		q := j.Quest
		if host := f.place(q.NPC); host.Kind != "npc" || f.shoalIsland(host.point) != shoalOrders[i].host {
			return fmt.Errorf("wrong island for %s", q.NPC)
		}
		stations := append(slices.Clip(j.Steps), j.Reverse...)
		if i == 0 {
			if len(j.Steps) != 3 || len(j.Steps[0].Choices) != len(d.Warrant) {
				return fmt.Errorf("invalid warrant routes")
			}
			for _, path := range d.Warrant {
				if path.Reply == "" || slices.Contains(path.Coda[:], "") || path.Steps[1].Site != j.Steps[0].Site {
					return fmt.Errorf("invalid warrant testimony")
				}
				for _, step := range path.Steps {
					if len(step.Choices) != 2 || step.Retry == "" || slices.Contains(step.Choices, "") {
						return fmt.Errorf("invalid warrant evidence at %s", step.Site)
					}
					stations = append(stations, step)
				}
			}
		}
		for _, s := range stations {
			site := f.place(s.Site)
			if site.Kind != "toll" || !strings.HasPrefix(s.Site, shoalPrefix) || f.shoalIsland(site.point) != shoalOrders[i].zone || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("bad tidal station %s", s.Site)
			}
		}
		if slot := slots[i]; slot != "" {
			if q.Keepsake == nil || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || d.Slots[q.ID] != slot {
				return fmt.Errorf("missing tidal issue")
			}
			if q.Level <= len(f.rules.Levels) {
				if err := f.registerSaltFitting(q, d.Slots[q.ID], slot); err != nil {
					return err
				}
			}
		}
	}
	for _, item := range d.Shore.Portions {
		if f.material(item).ID == "" {
			return fmt.Errorf("missing shore stores %s", item)
		}
	}
	if err := d.Outfit.check(d.Jobs); err != nil {
		return err
	}
	if err := f.checkRescueYew(); err != nil {
		return err
	}
	if err := f.checkUnload(); err != nil {
		return err
	}
	h := &d.Hawser
	if h.Reach < h.Snap.Radius || slices.Contains(h.Notice[:], "") || h.Brace <= 0 || h.Brace >= 100 || h.Lead == "" || h.Task == "" || !strings.Contains(h.Warn, "%g") || !strings.Contains(h.Snap.Warning, "%d%%") || h.Snap.Name == "" || h.Snap.Windup < 2 || h.Snap.Radius <= 0 || h.Snap.Impact <= 0 || h.Snap.CrowdPower < 0 || h.Snap.CrowdPower > f.rules.Tempest.Overlap || !h.Snap.WoundOnHit {
		return fmt.Errorf("invalid wreck line")
	}
	if err := f.checkInquiry(); err != nil {
		return err
	}
	if err := f.checkShaleRent(); err != nil {
		return err
	}
	if err := d.seam.check(f); err != nil {
		return err
	}
	if err := f.checkVane(); err != nil {
		return err
	}
	if err := f.checkShoalBolts(); err != nil {
		return err
	}
	if err := f.checkSupperRun(); err != nil {
		return err
	}
	if err := f.checkCrane(); err != nil {
		return err
	}
	if err := f.checkLampRunners(); err != nil {
		return err
	}
	if err := f.checkCanvas(); err != nil {
		return err
	}
	if err := f.checkLaunch(); err != nil {
		return err
	}
	if err := f.checkDockPassage(); err != nil {
		return err
	}
	if err := f.checkBellWalk(); err != nil {
		return err
	}
	return f.checkLightship()
}

func (f *fieldSession) inShoals(p point) bool {
	r := f.secondToll.shoals.Shoals
	return r.W > 0 && r.inside(p)
}

func (f *fieldSession) shoalIsland(p point) int {
	if !f.inShoals(p) {
		return 0
	}
	if p.Z >= f.place(lightReturn).Z-6 {
		return 4
	}
	if p.Z >= f.place(shoalPrefix+"bank").Z-6 {
		return 3
	}
	if p.Z >= f.place(shoalPrefix+"kite").Z-6 {
		return 2
	}
	return 1
}

func (f *fieldSession) shoalGrave(p point) fieldSite {
	return f.place([5]string{"reach_camp", "shoal_kite_cot", "shoal_shale_cot", "shoal_cod_cot", "shoal_bunk"}[f.shoalIsland(p)])
}

func (f *fieldSession) shoalHandoff(v *fieldFrame) {
	jobs := f.secondToll.shoals.Jobs
	if len(jobs) == 0 || len(f.Recent) == 0 || v.Pinned != "" || v.HideObjective || f.done("shoal_light") {
		return
	}
	for i := range jobs {
		prev := &jobs[i].Quest
		receipt := prev
		if rescue := f.secondToll.shoals.breach; rescue != nil && prev.ID == rescue.Quest.After && f.Recent[0].Name == rescue.Quest.Name && f.done(prev.ID) {
			receipt = &rescue.Quest
		}
		if receipt.Name != f.Recent[0].Name {
			continue
		}
		k := -1
		if prev.Level < jobs[0].Quest.Level && v.Level >= jobs[0].Quest.Level {
			k = 0
		} else {
			for j := range jobs {
				if jobs[j].Quest.After == prev.ID {
					k = j
					break
				}
			}
		}
		if k < 0 {
			return
		}
		pos := f.anchor()
		if on := f.shoalIsland(pos); on != 0 {
			if on != shoalOrders[i].host && on != shoalOrders[k].host {
				return
			}
		} else if prev.ID == "shoal_post" {
			if pos.dist(f.place(lightFerry).point) > 18 && pos.dist(f.place("salt_back").point) > 15 {
				return
			}
		} else if shoalOrders[i].host != 0 || pos.dist(f.place(prev.NPC).point) > 15 {
			return
		}
		f.chainHandoff(v, *receipt, jobs[k].Quest)
		return
	}
}

func (f *fieldSession) shoalDirection(q *journalEntry, pos point) bool {
	on := f.shoalIsland(pos)
	if !strings.HasPrefix(q.ID, "shoal_") && on == 0 {
		return false
	}
	id, ok := strings.CutPrefix(q.Action, "use:")
	if !ok {
		id = q.Speaker
	}
	if on == 0 && q.ID == sittingQuest && f.choirDirection(q, pos) {
		return true
	}
	if on == 0 && q.ID == rootQuest && f.inCoal(f.place(id).point) {
		return f.coalDirection(q, pos)
	}
	if on == 0 && q.ID == bowlQuest && strings.HasPrefix(id, coalPrefix) {
		return f.coalDirection(q, pos)
	}
	target := f.place(id).point
	to := f.shoalIsland(target)
	if to != 0 {
		q.Region = f.secondToll.shoals.Shoals.Name
	} else if strings.HasPrefix(q.ID, "shoal_") {
		q.Region = f.almanac.Places["reach"].Name
	}
	q.Local = false
	switch {
	case on == 3 && f.onLaunch(pos) && !f.onLaunch(target):
		d := &f.secondToll.shoals.Launch
		stop := f.place(d.Return.Site)
		stop.Name = d.Ashore
		q.via(stop)
		q.SearchNearby = false
	case on == 4 && to != 4:
		q.via(f.dockPassageStop(id))
	case on == 3 && to == 4:
		q.via(f.place(shoalCoast))
	case on == 0 && to == 4 && f.wild.Delta.Sunwash.inside(pos):
		q.via(f.place(lightFerry))
	case on == 0 && to == 4 && f.wild.Reach.inside(pos):
		q.via(f.place("salt_back"))
	case on == 3 && to == 0 && f.done("shoal_post") && !strings.HasPrefix(q.ID, "shoal_") && !strings.HasPrefix(q.ID, "salt_"):
		q.via(f.place(shoalCoast))
	case on > to:
		q.via(f.place([4]string{"", shoalReturn, shoalPrefix + "kite", shoalPrefix + "bank"}[on]))
	case on > 0 && on < to:
		q.via(f.place([3]string{"", shoalPrefix + "shale", shoalPrefix + "cod"}[on]))
	case on != 0:
		q.Local = true
		if on == 2 && q.ID == "shoal_salt" {
			if b := f.nextBoard(); b != nil {
				q.Beacon = &fieldSite{ID: "shoal_quiet_boards", Name: b.Name, Kind: "search", Prop: "quest", point: b.point}
			}
		}
	case f.wild.Reach.inside(pos) && to > 0:
		q.via(f.place(shoalFerry))
	case f.wild.Reach.inside(pos):
		q.Local = true
	case f.inMint(pos):
		q.via(f.place(mintReturn))
	case f.inCoal(pos):
		return f.coalDirection(q, pos)
	default:
		if to == 4 {
			f.routeToWildSite(q, f.place("salt_out"))
		} else {
			f.routeToWildSite(q, f.place("salt_back"))
		}
	}
	return true
}

func (f *fieldSession) shoalPermit() bool {
	return f.done(diveFinal) && (f.done(shoalPass) || f.Marks["accepted:"+shoalPass] > 0 && f.activeLevel() >= 15)
}

func (f *fieldSession) shoalTime() int {
	return max(0, int(math.Ceil(float64(f.Marks[shoalUntil])/1000-f.Elapsed)))
}

func (f *fieldSession) shelterGuard(i, n int) *litterRoute {
	if i != 4 || n != 1 {
		return nil
	}
	lane := &f.secondToll.shoals.Litter.Routes[1-f.shoalIndex(shoalFreight)]
	for j := range f.Foes {
		if e := &f.Foes[j]; e.ID == lane.Guard && e.HP > 0 {
			if lane.Guard == bankOoze && f.Marks[wellChoice] == wellWire {
				clear := *lane
				clear.Warning = f.secondToll.shoals.Crossing.Well.Ooze
				clear.Threat = clear.Warning
				return &clear
			}
			return lane
		}
	}
	return nil
}

func (f *fieldSession) shoalRecovery(id string) bool {
	if (id == loftHound || id == "shoal_sour") && f.done("shoal_shelter") && !f.done("shoal_call") {
		return true
	}
	if f.Marks["accepted:shoal_shelter"] > 0 && !f.done("shoal_shelter") && id == f.secondToll.shoals.Litter.Routes[1-f.shoalIndex(shoalFreight)].Guard {
		return true
	}
	switch id {
	case "shoal_crab":
		return f.Marks["accepted:shoal_pitch"] > 0 && !f.done("shoal_pitch")
	case wreckHound:
		return f.Marks["accepted:shoal_tow"] > 0 && !f.done("shoal_tow")
	}
	return false
}

func (f *fieldSession) shoalStep(i, n int) riverStep {
	d := &f.secondToll.shoals
	j := d.Jobs[i]
	s := j.Steps[n]
	switch i {
	case 0:
		if n == 0 {
			s.Line += " " + d.Paper[f.shoalIndex(diveRuling)]
		} else if path := f.warrantPath(); path != nil {
			s = path.Steps[n-1]
		} else if f.Marks[diveRuling] == 2 {
			s = j.Reverse[n-1]
		}
	case 1:
		if n == 0 && f.Marks[suretyTrail] == suretyEast {
			s.Task = d.Surety.East
		}
		if n == 1 && f.Marks[suretyTrail] == suretyWest {
			s.Line += " " + d.Surety.Flight
		}
		if n == 2 && f.Marks[suretyTrail] == suretyWest {
			s.Task = d.Surety.West
		}
	case 2:
		if n == 1 {
			if f.Marks[takePlan] == takeLive {
				return f.loadedStep(s)
			}
			s.Line += " " + fmt.Sprintf(d.Haul, f.Marks[shoalClicks], d.Target)
		}
	case 3:
		s = d.Glass.step(f, s, n)
		if n == 1 {
			if b := f.nextBoard(); b != nil {
				s.Task = b.Task
			} else if f.Marks[saltWatch] != 0 {
				s.Task = d.Crossing.Fight
			}
		}
		if n == 0 {
			if f.Marks[lostPannier] > 0 {
				s.Line += " " + d.Pannier.Found
			} else {
				s.Task = d.Pannier.Task
			}
		}
	case 4:
		if f.Marks[shoalFreight] == 2 {
			s = j.Reverse[n]
		}
	case 5:
		if n == 2 {
			r := d.Litter
			lane := r.Routes[f.shoalIndex(shoalFreight)]
			if f.Marks[shoalLitter] == 1 {
				s.Site, s.Task, s.Line, s.Choices = lane.Site, lane.Task, r.Line, []string{r.Secured}
				if f.litterClear() {
					s.Task = r.Secured
				}
			} else {
				s.Line = lane.Risk
				s.Choices = []string{r.Reserve, r.Offer}
			}
		}
		call := d.Chimes[int(f.Seed&1)]
		if n == 0 {
			if post := f.bellStop(); post != nil {
				return f.bellInstruction(post)
			}
			s.Choices = []string{s.Choices[0], fmt.Sprintf(d.Echo.Hire, d.Echo.Price)}
			if f.wireLive(wirePuller) {
				s.Line += " " + d.Echo.Wire.Next
			}
			s.Line += " " + call
		}
		if n == 1 {
			if f.Marks[falseBell] > 0 && f.Marks[shoalSignal] == 0 {
				if f.Marks[bellHand] != 0 {
					s.Line = d.Echo.Covered
				} else {
					s.Line = d.Echo.Alone
				}
			}
			s.Line += " " + fmt.Sprintf(d.Signal, f.Marks[shoalSignal]+1, call)
			if f.Marks["retry:"+s.Site] > 0 {
				s.Retry = d.Miss
			}
		}
	case 7:
		if f.Progress.Size > 1 && f.foe(wreckHound) != nil {
			switch n {
			case 0:
				s.Line = d.Hawser.Lead
			case 1:
				s.Task = d.Hawser.Task
			}
		}
		if !f.chairActive() {
			return f.towStep(n, s)
		}
		if n == 3 {
			return f.chairStep(s)
		}
		if n == 4 {
			s.Line = d.Brake.Landed
		}
	case 8:
		if n == 2 {
			return f.inquiryStep(s)
		}
		if n == 1 && f.Marks[reefSignal] > 0 {
			if left := f.reefTime(); left > 0 {
				s.Task = fmt.Sprintf(d.Relief.Window, left)
			} else {
				s.Line += " " + d.Relief.Passed
			}
		}
	case 9:
		if n == 2 && f.Marks[provingRun] > 0 {
			return f.launchStep()
		}
		s = f.canvasStep(n, s)
		if n == 0 {
			s = f.lampFlag(s)
		}
	case 11:
		if f.Marks[shoalFirst] == 2 {
			s = j.Reverse[n]
		}
		s = f.unloadStep(n, s)
		if n == 2 && f.Marks[provingReceipt] > 0 && f.belayMark(unloadStage) == 0 {
			s = f.craneStep(s)
		}
	case 12:
		if n == 2 {
			s.Line += " " + f.lightReadout()
			if f.Marks[lightPort]+f.Marks[lightStarboard] == 0 {
				lead := d.Lightship.Belay.Lead
				if h := f.deckhand(); h != nil {
					lead = h.Winch
				}
				s.Line = lead + " " + f.lightReadout()
				s.Choices = d.Lightship.Belay.Set[:]
				if f.Marks[dockRigPlan] == dockRigRun {
					s.Line = d.Lightship.Cradle.Ready
					s.Choices = d.Lightship.Cradle.Set[:]
				}
			} else if f.belayMark(belayFirst) != 0 {
				if f.Marks[dockRigPlan] == dockRigRun {
					s.Line += " " + d.Lightship.Cradle.Set[f.belayMark(belayFirst)-1]
				} else {
					s.Line += " " + d.Lightship.Belay.Lines[f.belayMark(belayFirst)-1].Result
				}
			}
		}
	case 13:
		if n == 2 && d.Lightship.Sights.wedge.Offer != "" {
			s.Line = d.Lightship.Sights.wedge.Offer
			if f.craneHands() != 0 {
				s.Line += " " + d.Lightship.Sights.wedge.Cost
			}
			s.Choices = append(slices.Clip(s.Choices), d.Lightship.Sights.wedge.Fit[:]...)
		}
		if n == 0 && (f.belayMark(belayFirst) == 1 || f.Marks[dockRigPlan] == dockRigRun) {
			if guard := f.rigGuard(i, 1); guard != nil {
				s.Line += " " + guard.Warning
			}
		}
	case 17:
		mark := int(f.Seed >> 3 & 1)
		if n == 0 {
			s.Line += " " + d.Shore.Press[mark]
		} else if n == 1 {
			s.Correct = mark
			s.Task += " " + d.Shore.Press[mark]
		}
	case 19:
		if n == 1 && f.Marks["tidal:relief"] == 2 {
			s = j.Reverse[0]
		}
	case 15:
		if n == 2 {
			s.Line = d.Lightship.Sights.Pin + " " + d.Lightship.Sights.Lens[f.shoalIndex(lightLens)]
		}
		if n == 3 && f.Marks[lightPending] > 0 && f.Marks[lightPending] <= 3 {
			s = f.sightStep()
		}
	case 16:
		if n == 0 {
			s.Line = d.Lightship.Winch.Offer
			if f.Progress.Size > 1 {
				s.Task = fmt.Sprintf(d.Lightship.Winch.Brace.Task, d.Lightship.Phases[1].Levy.Mana)
			}
		} else if cue := f.watchHint(); cue != "" {
			s.Line, s.Task = cue, cue
		} else if f.Marks[lightActive] == haulCrew {
			if e := f.foe(lightCaptain); e != nil && e.HelmCut {
				s.Line = d.Lightship.Winch.Broken
			} else {
				s.Line = d.Lightship.Winch.Lead
				s.Task = d.Lightship.Winch.Task
			}
		} else {
			s.Line += " " + d.Lightship.Helm
		}
	case 6:
		if n == 0 {
			if _, guard := f.liveFoe("shoal_crab"); guard == nil {
				s.Task = d.Patch.Inspect
			}
		}
		if n == 0 && f.Marks[shoalFreight] != 0 {
			cargo := f.shoalIndex(shoalFreight)
			s.Line += " " + d.Patch.Found[cargo]
			s.Choices = append(slices.Clip(s.Choices), d.Patch.Offer[cargo])
		} else if n > 0 && f.Marks[shoalPatch] != 0 {
			return j.Reverse[2*f.shoalIndex(shoalPatch)+n-1]
		} else if n == 2 {
			if left := f.shoalTime(); left == 0 {
				s = j.Steps[1]
				s.Task = d.Expired
			} else {
				s.Task += " " + fmt.Sprintf(d.Dry, left)
			}
		}
	}
	return f.rolyStep(i, n, s)
}

func (f *fieldSession) shoalIndex(id string) int {
	if f.Marks[id] == 2 {
		return 1
	}
	return 0
}

func (f *fieldSession) shoalBook(book []questDef) []questDef {
	d := &f.secondToll.shoals
	for i, j := range d.Jobs {
		q := j.Quest
		if q.Level > len(f.rules.Levels) || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if i == 17 {
			q.Description += " " + d.Shore.Ruling[f.shoalIndex(diveRuling)]
		}
		if i == 2 {
			f.loadedOffer(&q)
		}
		if i == 0 {
			q.Description += " " + d.Paper[f.shoalIndex(diveRuling)]
		}
		if i == 12 {
			if f.Marks[dockRigPlan] == dockRigRun {
				q.Description += " " + d.Lightship.Cradle.Ready
				if f.belayMark(belayFirst) != 0 {
					q.Benefit += " " + d.Lightship.Cradle.Set[f.belayMark(belayFirst)-1]
				}
			} else if f.Marks[dockRigPlan] == 0 && f.belayMark(belayFirst) == 0 {
				q.Description += " " + d.Lightship.Cradle.Lead
			} else {
				q.Description += " " + d.Lightship.Belay.Lead
				if f.belayMark(belayFirst) != 0 {
					q.Benefit += " " + d.Lightship.Belay.Lines[f.belayMark(belayFirst)-1].Result
				}
			}
		}
		if i >= 13 && i <= 15 && f.Marks[dockRigPlan] == dockRigRun {
			if f.dockRigAssist() {
				q.Benefit += " " + d.Lightship.Cradle.Reward
			} else if f.Marks[dockRigMiss] != 0 {
				q.Benefit += " " + d.Lightship.Cradle.Lost
			} else if i < 15 {
				q.Benefit += " " + d.Lightship.Cradle.Return
			}
		}
		if i >= 7 && i <= 9 && f.Progress.Size > 1 && !f.done(q.ID) {
			q.Description += " " + d.Hawser.Notice[i-7]
		}
		if i == 11 {
			if f.Marks[provingReceipt] > 0 {
				q.Description += " " + d.Crane.Lead
			}
			q.Description += " " + d.Lightship.Pay[f.shoalIndex(shoalFirst)]
			if f.progress(q) == 0 {
				if f.Marks[tidePilotKey] == pilotLanded {
					q.Description += " " + d.Canvas.Trainee.Dock
				} else if f.Marks[canvasWon] > 0 {
					q.Description += " " + d.Canvas.Shift[f.shoalIndex(shoalFirst)]
				} else if f.Marks[provingReceipt] > 0 {
					q.Description += " " + f.provingCargo().Dock[f.shoalIndex(provingReceipt)]
				} else {
					q.Description += " " + f.dockShift().Lead
				}
			}
		}
		if i == 1 {
			switch f.Marks[suretyTrail] {
			case suretyEast, suretyWest:
				q.Benefit = fmt.Sprintf(d.Surety.Threat, d.Surety.Bonus)
			case suretyBook:
				q.Gold += d.Surety.Bonus
				if q.LegacyGold > 0 {
					q.LegacyGold += d.Surety.Bonus
				}
				q.Benefit = d.Surety.Taken
				q.Coda = d.Surety.Paid
			case suretyWithdrawn:
				q.Coda = d.Surety.Shelter
			case suretyLost:
				q.Coda = d.Surety.Lost
			}
		}
		if i == 3 && !f.done(q.ID) && f.progress(q) == 0 {
			q.Description += " " + d.Glass.Lead
			if f.Marks[lostPannier] == 0 {
				q.Benefit = d.Pannier.Lead
			}
		}
		if i == 6 && f.Marks[shoalLitter] == 2 {
			q.Description += " " + d.Litter.Landed
		}
		if i == 4 {
			q.Description += " " + d.Prices[f.shoalIndex(shoalFreight)]
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			switch i {
			case 0:
				if path := f.warrantPath(); path != nil {
					q.ReadyLine = path.Reply
					q.Coda = path.Coda[f.shoalIndex(diveRuling)]
				}
			case 2:
				lead := d.Anvil.Lead
				if pattern := f.pressPattern(); pattern != nil {
					lead = pattern.Lead
				}
				q.Coda = d.Cord[f.shoalIndex(shoalEvidence)] + " " + d.Prices[f.shoalIndex(shoalFreight)] + " " + lead
			case 3:
				if f.Marks[caskSaved] > 0 {
					q.Coda = d.Glass.Saved
				} else if f.Marks[quietStride] > 0 {
					q.Coda = d.Crossing.Safe
				} else if f.Marks[wellChoice] == wellWire {
					q.Coda = d.Crossing.Well.CutHome
				} else if f.Marks[wellChoice] == wellWater {
					q.Coda = d.Crossing.Well.WaterHome
				} else if f.Marks[saltAlarm] != 0 {
					q.Coda = d.Crossing.Clear
				}
			case 4:
				q.Coda = d.Health[f.shoalIndex(shoalFreight)] + f.supperLead(false)
				if !f.done(rentCase) {
					q.Coda += " " + d.rent.Lead
				}
			case 5:
				if f.Marks[openCell] > 0 {
					q.ReadyLine = d.Echo.Cell.Home
					q.Coda = d.Echo.Cell.Record
				}
				if f.Marks[shoalLitter] == 2 {
					q.Coda = strings.TrimSpace(q.Coda + " " + d.Litter.Aboard)
					q.ReturnNote = d.Litter.Back
					q.Objective = q.ReturnNote
				}
			case 6:
				if f.Marks[shoalPatch] != 0 {
					q.ReturnNote = d.Patch.Back
					q.Objective = q.ReturnNote
					q.Coda = d.Patch.Result[f.shoalIndex(shoalPatch)]
				}
			case 7:
				if f.towFiled() {
					q.ReadyLine += " " + d.Brake.Saved
				} else if w := f.towWitness(); w != nil && f.Marks[towTaken] == w.Right+1 {
					q.ReadyLine += " " + d.Brake.Unchecked
				}
				if d.bolts != nil && !f.done(d.bolts.Quest.ID) {
					q.Coda = d.bolts.Lead
				}
			case 11:
				if h := f.deckhand(); h != nil {
					q.Coda = h.End
				}
				if report := f.craneReport(); report != "" {
					q.ReadyLine = report
					if f.Marks[craneAttack] != 0 {
						q.To = f.craneHouse().ID
						q.Objective = report
					}
				}
			case 13:
				if !f.done(holdRescue) {
					q.Coda = d.Names.Lead
				}
			case 16:
				if f.Marks[watchWon] == 1 {
					q.ReadyLine, q.Coda = d.Lightship.Watch.Paid, d.Lightship.Watch.Record
				}
			case 15:
				q.Coda = f.secondToll.mint.News.Lead
				if ending := f.warrantEnding(); ending != nil {
					q.ReadyLine = ending.Aster
					q.Coda = d.Surety.Home.Route + " " + q.Coda
				}
				if note := f.craneHome(); note != "" {
					q.ReadyLine += " " + note
					if f.Marks[craneLine] != 0 && f.Marks[craneServed] == 0 {
						q.Coda = d.Crane.Relay.Landing + " " + q.Coda
					}
				}
				if d.Flag.Quest.Goal > 0 && !f.done(flagQuest) {
					q.Coda += " " + d.Flag.Lead
				}
			case 19:
				q.Coda = d.Shore.Giving[f.shoalIndex("tidal:relief")]
			case 14:
				q.Coda = d.Lightship.Glass[f.shoalIndex(lightLens)]
			case 8:
				if f.Marks[shoalWatch] != 0 {
					q.Coda = d.Inquiry.Watches[f.shoalIndex(shoalWatch)].Letter
				}
			case 9:
				q.Coda = d.Office[f.shoalIndex(shoalFirst)]
				if d.breach != nil && !f.done(breachQuest) && f.Marks["accepted:"+breachQuest] == 0 {
					q.Coda += " " + d.breach.Lead
				}
				if f.Marks[provingReceipt] > 0 {
					q.ReadyLine = f.provingCargo().End[f.shoalIndex(provingReceipt)]
				}
				if f.Marks[shoalWatch] != 0 && f.Marks[shoreSafe] == 0 {
					q.Coda += " " + d.Inquiry.Lead
				}
			}
			if q.Coda != "" {
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.shoalStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			f.rigObjective(i, n, &q)
			if lane := f.shelterGuard(i, n); lane != nil {
				q.Objective = lane.Warning
			}
		}
		f.rolyStory(&q)
		if q.ID == d.Passage.Quest.After && !f.done(q.ID) && f.dockPassageAvailable() {
			q.ReadyLine += " " + d.Passage.Lead
		}
		if d.sitting != nil && q.ID == d.sitting.Quest.After && !f.done(q.ID) {
			q.ReadyLine += " " + d.sitting.Lead
		}
		if s := d.seam; s != nil {
			if q.ID == s.Quest.After && !f.done(q.ID) && f.tradeLevel(s.Trade) >= 2 {
				q.ReadyLine += " " + s.Invite
			}
			if q.ID == "shoal_light" && f.done(whiteSeam) {
				signal := s.Routes[f.shoalIndex(sailCut)]
				q.Description += " " + signal.Home
				q.ReadyLine += " " + signal.Ending
			}
		}
		if v := d.vane; v != nil && q.ID == v.Quest.After && !f.done(q.ID) && f.hasProfession(v.Trade) {
			q.ReadyLine += " " + v.Lead
		}
		if fish := d.Lightship.fishing; fish != nil && q.ID == fish.Quest.After && f.done(q.ID) {
			book = append(book, f.drydockQuest())
		}
		if q.After == d.Muster.After && f.musterAt(d.Muster.Site) != nil {
			q.Description += " " + d.Muster.Tip
		}
		book = append(book, q)
	}
	if f.dockPassageAvailable() && f.done(d.Passage.Quest.After) {
		book = append(book, f.dockPassageQuest())
	}
	book = f.breachBook(book)
	book = f.flagBook(book)
	book = f.whiteSeamBook(book)
	return f.vaneBook(f.namesBook(f.sittingBook(f.bowlBook(f.boltBook(f.rentBook(book))))))
}

func (f *fieldSession) litterPending(site string) bool {
	d := &f.secondToll.shoals
	if f.Marks[shoalLitter] != 1 || site != d.Jobs[5].Steps[2].Site {
		return false
	}
	q := d.Jobs[5].Quest
	return !f.done(q.ID) && f.done(q.After) && f.progress(q) == 2
}

func (f *fieldSession) shoalCurrent(site string) (int, int) {
	jobs := f.secondToll.shoals.Jobs
	for _, i := range f.activeSiteJobs(jobs) {
		q := &jobs[i].Quest
		if q.Level > len(f.rules.Levels) {
			continue
		}
		if n := f.progress(*q); n < q.Goal && f.shoalStep(i, n).Site == site {
			return i, n
		}
	}
	return -1, 0
}

func (f *fieldSession) shoalCrossing(id string) (string, string) {
	d := &f.secondToll.shoals
	switch id {
	case lightFerry:
		if f.done("shoal_post") && f.activeLevel() >= 18 {
			return lightReturn, d.Lightship.Ride
		}
	case lightReturn:
		return lightFerry, d.Lightship.Back
	case shoalFerry:
		if f.shoalPermit() {
			return shoalReturn, d.East
		}
	case shoalReturn:
		return shoalFerry, d.Back
	case shoalPrefix + "shale":
		if f.done("shoal_chain") && f.activeLevel() >= 16 {
			return shoalPrefix + "kite", fmt.Sprintf(d.Next, d.Crew[1])
		}
	case shoalPrefix + "kite":
		return shoalPrefix + "shale", fmt.Sprintf(d.Next, d.Crew[0])
	case shoalPrefix + "cod":
		if f.done("shoal_call") && f.activeLevel() >= 17 {
			return shoalPrefix + "bank", fmt.Sprintf(d.Next, d.Crew[2])
		}
	case shoalPrefix + "bank":
		return shoalPrefix + "cod", fmt.Sprintf(d.Next, d.Crew[1])
	case shoalCoast:
		if f.done("shoal_post") {
			return "salt_out", d.Fare
		}
	default:
		return "", ""
	}
	return "", d.Closed
}

func (f *fieldSession) courtPrices() map[string]courtBundle {
	deals := map[string]courtBundle{}
	for _, b := range f.provisionBundles(courtLarder) {
		use := f.material(b.Item).Use
		if use != "Eat" && use != "Drink" {
			continue
		}
		if deal := deals[use]; deal.Price == 0 || b.Price < deal.Price {
			deals[use] = b
		}
	}
	return deals
}

func (f *fieldSession) packetProvisions(dock fieldSite, fallback string) string {
	court := &f.secondToll.dive
	if !f.done(court.Jobs[0].Quest.ID) {
		return fallback
	}
	larder := f.place(courtLarder)
	heading := fmt.Sprintf("%s · %.0f m %s", larder.Name, dock.dist(larder.point), compassDirection(dock.point, larder.point))
	deals := f.courtPrices()
	for _, use := range []string{"Eat", "Drink"} {
		deal := deals[use]
		if deal.Price == 0 {
			continue
		}
		heading += fmt.Sprintf("\n%s ×%d · %dg · %d in bags", f.material(deal.Item).Name, deal.Count, deal.Price, f.count(deal.Item))
	}
	return heading
}

func (f *fieldSession) shoalCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.shoals
	c.Quest, c.Question = d.Shoals.Name, site.Name
	if f.lanternCard(site.ID, c, add) {
		return c
	}
	if f.breachCard(site.ID, c, add) {
		return c
	}
	if f.seamCard(site.ID, c, add) {
		return c
	}
	if d.vane != nil && site.ID == d.vane.Mast {
		return f.vaneCard(c, add)
	}
	if site.ID == d.Launch.Return.Site && f.onLaunch(f.anchor()) && f.Marks[provingRun] == provingOut {
		c.Clue = d.Launch.Back
		add("launch:back", d.Launch.Back)
		add("leave", d.Leave)
		return c
	}
	if f.dockPassageCard(site.ID, c, add) {
		return c
	}
	if f.saltCrossingCard(site.ID, c, add) {
		return c
	}
	if f.dockRigRetie(site.ID, c, add) {
		return c
	}
	if f.belayCard(site.ID, c, add) {
		return c
	}
	if f.sightCard(site.ID, c, add) {
		return c
	}
	if strings.HasPrefix(site.ID, boltPrefix) {
		return f.boltCard(site, c, add)
	}
	if f.rentCard(site.ID, c, add) {
		return c
	}
	if f.litterPending(site.ID) {
		c.Quest, c.Clue = d.Jobs[5].Quest.Name, d.Litter.Wait
		add("release", d.Litter.Reserve)
		return c
	}
	i, n := f.shoalCurrent(site.ID)
	if i < 0 && f.canWithdrawWrit(site.ID) {
		c.Quest, c.Clue = d.Jobs[1].Quest.Name, d.Surety.Return
		add("withdraw", fmt.Sprintf(d.Surety.Withdraw, d.Surety.Bonus))
		add("leave", d.Leave)
		return c
	}
	if i >= 0 {
		s := f.shoalStep(i, n)
		c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, s.Task, s.Line
		if i == 2 && f.loadedCard(c, add) {
			return c
		}
		if i == 9 && n == 0 && f.Marks[lampRoad] == lampEast {
			c.Clue = d.Runners.East
			add("runner", d.Runners.Challenge)
			return c
		}
		if i == 9 && n == 0 && f.Marks[lampRoad] != lampSaved && !f.spareBait() {
			s.Choices = s.Choices[:1]
			c.Clue = d.Jobs[i].Steps[n].Line + " " + d.Canvas.Need
		}
		if i == 3 && n == 1 {
			w := d.Crossing.Well
			switch {
			case f.wellOpen():
				c.Clue += " " + w.Offer
				add("well:wire", w.Wire)
				add("well:water", fmt.Sprintf("%s ×%d", w.Water, w.Bottles))
			case f.Marks[wellChoice] == wellWire:
				c.Clue = w.Cut + " " + c.Clue
			case f.Marks[wellChoice] == wellWater:
				c.Clue = w.Filled + " " + c.Clue
			}
		}
		if i == 3 && n == 0 {
			c.Question = d.Crossing.Choice
		}
		if i == 3 && n == 1 && f.sampleHeld() {
			c.Clue, c.Question = s.Task, ""
			add("leave", d.Leave)
			return c
		}
		if lane := f.shelterGuard(i, n); lane != nil {
			c.Clue, c.Question = lane.Threat, ""
			add("defend:"+lane.Guard, lane.Defend)
			add("leave", d.Leave)
			return c
		}
		if i == 12 && n == 2 && f.dockRigCard(c, add) {
			return c
		}
		if line := f.rigGuard(i, n); line != nil {
			c.Clue = line.Warning
			add("leave", d.Leave)
			return c
		}
		if i == 15 && n == 2 {
			f.flashChoices(c, add)
			return c
		}
		if i == 12 && n == 2 && f.Marks[lightPort]+f.Marks[lightStarboard] != 0 {
			add(fmt.Sprintf("rerig:%d", f.shoalToken()), d.Lightship.Belay.Reset)
		}
		c.Pilots = i == 8 && n == 2 && f.Marks[shoalInquiryStage] == 2
		if s.Retry != "" && f.Marks["retry:"+site.ID] > 0 {
			c.Question = s.Retry
		}
		if offer := f.rolyOffer(i, n); offer != "" {
			add("roly", offer)
		}
		if i == 12 && n == 0 && f.lightSpliceReady() {
			add("splice", d.Lightship.Rig)
		}
		if i == 5 && n == 2 && f.Marks[shoalLitter] == 1 && !f.litterClear() {
			c.Clue = s.Task
			add("leave", d.Leave)
			return c
		}
		for k, v := range s.Choices {
			s.offer(c, add, f.shoalAnswer(i, n, k, s), v)
		}
		if i == 8 && n == 1 {
			if c.Question == s.Task && (f.Marks[lampRoad] == 0 || f.Marks[lampRoad] == lampSaved) {
				c.Question = ""
			}
			switch f.Marks[lampRoad] {
			case 0:
				c.Clue = d.Runners.Offer
				add("flashlamp", d.Runners.Flash)
			case lampSaved:
				c.Clue = d.Runners.Saved
			}
		}
		if i == 5 && n == 0 && f.canOpenCell() {
			add("grate", d.Echo.Cell.Open)
		}
		if i == 12 && n == 2 && f.Marks[dockRigPlan] == dockRigRun && f.belayMark(belayFirst) == 0 {
			add("dockRig:back", d.Lightship.Cradle.Back)
		}
		if f.canWithdrawWrit(site.ID) {
			add("withdraw", fmt.Sprintf(d.Surety.Withdraw, d.Surety.Bonus))
		}
		if i == 2 && n == 0 {
			add("tow:offer", d.Takeup.Offer)
		}
		if i == 3 && n == 0 {
			add("alarm", d.Crossing.Alarm)
		}
		if reefStop(i, n) {
			f.reefOptions(i, c, add)
		}
		return c
	}
	if f.flagCard(site.ID, c, add) || f.namesCard(site.ID, c, add) {
		return c
	}
	if f.sittingCard(site.ID, c, add) || f.bowlCard(site.ID, c, add) {
		return c
	}
	if site.ID == shoalBooth && f.done("shoal_chain") {
		return f.shoalSalvageCard(c, add)
	}
	if strings.HasPrefix(site.ID, drydockPrefix) {
		return f.drydockCard(site.ID, c, add)
	}
	if f.yewAvailable(site.ID) {
		if f.detourHost != site.ID {
			return c
		}
		return f.yewCard(c, add)
	}
	dest, label := f.shoalCrossing(site.ID)
	switch {
	case label == "":
		return nil
	case dest == "":
		c.Clue = d.Closed
		if site.ID == lightFerry {
			c.Clue = d.Lightship.Locked
		}
		if site.ID == shoalFerry {
			c.Clue = d.Need
		}
		add("leave", d.Leave)
	default:
		c.Clue = label
		if site.ID == shoalFerry {
			c.Clue = f.packetProvisions(site, label)
		}
		if site.ID == shoalCoast {
			c.Clue = d.Office[f.shoalIndex(shoalFirst)]
		}
		if site.ID == lightReturn && f.done("shoal_light") {
			add("mill", f.secondToll.coal.MillGuide)
		}
		if site.ID == shoalFerry && f.packetCounterCard(c, add) {
			return c
		}
		add("cross", label)
		if site.ID == shoalFerry && f.detourHost == shoalFerry {
			f.packetCounterOffer(c, add)
		}
		if site.ID == lightReturn {
			f.dockPassageRides(add)
			f.loftCard(c, add)
		}
		if site.ID == lightFerry && f.Marks[shoalWatch] != 0 {
			f.quayCard(c, add)
		}
		if site.ID == lightFerry && f.done("shoal_light") {
			if note := f.craneHome(); note != "" {
				c.Clue += "\n" + note
			}
			if f.craneLanding() {
				f.craneMenu(d.Lightship.fishing, c, add)
			}
		}
		f.ferryOrderCard(site.ID, c, add)
	}
	return c
}

func (f *fieldSession) litterClear() bool {
	route := f.secondToll.shoals.Litter.Routes[f.shoalIndex(shoalFreight)]
	return slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == route.Guard && e.HP <= 0 })
}

func (f *fieldSession) shoalReply(site, verb string) {
	f.detourHost = ""
	if site == shoalFerry && f.packetCounterReply(verb) {
		return
	}
	if s := f.lanternSignal(site); s != nil && s.offered(f) != nil {
		if verb == "report" {
			f.signalDispatch(s, verb)
		} else if verb == "lantern" {
			f.questChoiceAt("quest:accept:"+s.order.ID, "", s)
		}
		return
	}
	if strings.HasPrefix(verb, "breach:") {
		f.breachReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "flag:") {
		f.flagReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "names:") {
		f.namesReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "hem:") {
		f.seamReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "vane:") {
		f.vaneReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "loft:") {
		f.loftReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "cut:") {
		f.ferryOrderReply(site, verb)
		return
	}
	f.secondToll.shoals.Outfit.review = ""
	if strings.HasPrefix(verb, "passage:") {
		f.dockPassageReply(site, verb)
		return
	}
	if verb == "alarm" || verb == "muffle" {
		f.saltCrossingReply(site, verb)
		return
	}
	if verb == "launch:back" && site == f.secondToll.shoals.Launch.Return.Site && f.Marks[provingRun] == provingOut && f.onLaunch(f.anchor()) && f.near(f.place(site)) {
		f.launchBack()
		return
	}
	if strings.HasPrefix(verb, "sitting:") {
		f.sittingReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "bowl:") {
		f.bowlReply(site, verb)
		return
	}
	if verb == "release" && f.litterPending(site) {
		delete(f.Marks, shoalLitter)
		q := f.secondToll.shoals.Jobs[5].Quest
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
		return
	}
	if site == shoalBooth && strings.HasPrefix(verb, "pin:") {
		f.liftAmber(verb)
		return
	}
	if strings.HasPrefix(verb, "dockRig:") {
		f.dockRigReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "belay:") {
		f.belayReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "rerig:") {
		f.slackRig()
		return
	}
	if strings.HasPrefix(verb, "flash:") {
		f.flashReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "sight:") {
		f.sightReply(site, verb)
		return
	}
	if strings.HasPrefix(site, boltPrefix) {
		f.boltReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "rent:") {
		f.rentReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "bind:") {
		f.bindYew(site, verb)
		return
	}
	if site == lightFerry && verb == "crane" {
		if f.craneLanding() && f.near(f.place(site)) && !f.inBattle() && !f.departed() {
			d := f.secondToll.shoals.Lightship.fishing
			f.collectCrewShare(d)
		}
		return
	}
	if site == lightFerry && strings.HasPrefix(verb, "watch:") {
		f.quayReply(verb)
		return
	}
	if verb == "cross" || verb == "mill" {
		if dest, _ := f.shoalCrossing(site); dest != "" {
			if verb == "mill" || site == lightReturn && f.Marks[millTrail] == millPilot {
				if site != lightReturn || !f.done("shoal_light") || !f.near(f.place(site)) || f.inBattle() {
					return
				}
				f.startMillGuide(millSkiff)
			}
			f.warpInFormation(f.place(dest).point)
			f.Progress.Message = f.place(dest).Name
			if dest == shoalFerry {
				f.landAt(f.almanac.Places["reach"].Name)
			} else if n := f.shoalIsland(f.anchor()); n > 0 && n <= len(f.secondToll.shoals.Crew) {
				f.landAt(f.secondToll.shoals.Crew[n-1])
			}
			if (dest == lightFerry || dest == "salt_out") && f.done("shoal_light") {
				f.quayArrival()
			}
			if (dest == shoalReturn || dest == shoalFerry) && (f.Pinned == "" || f.Pinned == shoalPass) && !f.done(shoalPass) && f.Marks["accepted:"+shoalPass] > 0 {
				q := f.secondToll.shoals.Jobs[0].Quest
				n := f.progress(q)
				if dest == shoalReturn && n < q.Goal {
					f.Progress.Message = f.shoalStep(0, n).Task
				} else if dest == shoalFerry && n >= q.Goal {
					f.Progress.Message = q.ReturnNote
				}
			}
		}
		return
	}
	if strings.HasPrefix(site, drydockPrefix) {
		f.drydockReply(site, verb)
		return
	}
	if verb == "withdraw" {
		f.withdrawWrit(site)
		return
	}
	i, n := f.shoalCurrent(site)
	if i < 0 {
		return
	}
	if i == 2 && (f.Marks[takePlan] != 0 || strings.HasPrefix(verb, "tow:")) {
		f.loadedReply(site, verb, n)
		return
	}
	d := &f.secondToll.shoals
	q := d.Jobs[i].Quest
	s := f.shoalStep(i, n)
	if lane := f.shelterGuard(i, n); lane != nil {
		if verb == "defend:"+lane.Guard && f.near(f.place(site)) && !f.inBattle() {
			f.engage(lane.Guard)
		}
		return
	}
	if i == 8 && n == 1 {
		if verb == "flashlamp" {
			f.flashLamp(site)
			return
		}
		if f.Marks[wickWatch] != 0 || !f.near(f.place(site)) || f.inBattle() {
			return
		}
	}
	if i == 9 && n == 0 && f.Marks[lampRoad] == lampEast {
		if verb == "runner" && f.near(f.place(site)) && !f.inBattle() {
			f.engage(lampFugitive)
		}
		return
	}
	if i == 3 && n == 1 && f.sampleHeld() {
		return
	}
	if i == 3 && n == 1 && strings.HasPrefix(verb, "well:") {
		f.drawWell(site, verb)
		return
	}
	if reefStop(i, n) && (verb == "bandage" || verb == "bell") {
		f.reefReply(i, site, verb)
		return
	}
	if verb == "roly" {
		f.takePawl(i, n, s, q)
		return
	}
	if i == 12 && n == 0 && verb == "splice" {
		l := d.Lightship
		if f.lightSpliceReady() && f.take(l.Fiber, 1) {
			f.gainTrade(l.Trade, l.Practice)
			f.questItem(q.Event, 2)
			f.Progress.Message = d.Jobs[i].Steps[2].Task
		}
		return
	}
	if i == 5 && n == 0 && verb == "grate" && f.canOpenCell() && f.near(f.place(site)) && !f.inBattle() {
		f.openRainCell()
		return
	}
	k := -1
	for idx := range s.Choices {
		if verb == f.shoalAnswer(i, n, idx, s) {
			k = idx
			break
		}
	}
	if k < 0 {
		return
	}
	switch {
	case i == 0 && n == 0:
		f.Marks[warrantRoute] = k + 1
		if k == 0 {
			f.Marks[suretyTrail] = suretyRumour
		}
	case i == 3 && n == 0 && k == 0:
		f.questItem(quietStride, 1)
	case i == 3 && n == 0 && k == 1:
		f.questItem(caskTest, 1)
	case i == 3 && n == 1 && len(s.Choices) == 3 && k == s.Correct:
		f.questItem(caskIsolated, 1)
	case i == 3 && n == 2 && len(s.Choices) == 3 && k == s.Correct:
		if f.Marks[caskSaved] == 0 {
			f.questItem(caskSaved, 1)
			f.give(d.Glass.Prize, 1)
			f.chestReceipt(f.place(site), f.material(d.Glass.Prize).Name+" ×1")
		}
	case i == 2 && n == 0:
		f.Marks[shoalEvidence] = k + 1
	case i == 2 && n == 1:
		next := f.Marks[shoalClicks] + d.Pull[k]
		f.dirty = true
		if next != d.Target {
			if next > d.Target {
				next = 0
			}
			if next == 0 {
				delete(f.Marks, shoalClicks)
			} else {
				f.Marks[shoalClicks] = next
			}
			f.Progress.Message = fmt.Sprintf(d.Haul, next, d.Target)
			return
		}
		delete(f.Marks, shoalClicks)
	case i == 2 && n == 2:
		f.Marks[shoalFreight] = k + 1
	case i == 5 && n == 0:
		if !f.near(f.place(site)) || f.inBattle() {
			return
		}
		f.advanceBellWalk(k)
		return
	case i == 5 && n == 1:
		f.dirty = true
		beat := f.Marks[shoalSignal]
		if k != int(f.Seed&1)^(beat%2) {
			delete(f.Marks, shoalSignal)
			f.Marks["retry:"+site] = 1
			f.Progress.Message = d.Miss
			return
		}
		delete(f.Marks, "retry:"+site)
		if beat < 2 {
			f.Marks[shoalSignal] = beat + 1
			f.Progress.Message = f.shoalStep(i, n).Line
			return
		}
		delete(f.Marks, shoalSignal)
	case i == 5 && n == 2 && k == 1:
		f.questItem(shoalLitter, 1)
		f.Progress.Message = f.shoalStep(i, n).Task
		return
	case i == 5 && n == 2 && f.Marks[shoalLitter] == 1:
		if !f.litterClear() {
			return
		}
		f.questItem(shoalLitter, 1)
		f.give(d.Litter.Prize, 1)
		f.chestReceipt(f.place(site), f.material(d.Litter.Prize).Name+" ×1")
		q.ReturnNote = d.Litter.Back
	case i == 6 && n == 0:
		delete(f.Marks, shoalPatch)
		delete(f.Marks, shoalUntil)
		if k == 1 {
			f.Marks[shoalPatch] = f.shoalIndex(shoalFreight) + 1
		}
	case i == 6 && n == 1 && f.Marks[shoalPatch] == 0:
		f.Marks[shoalUntil] = int(f.Elapsed*1000) + d.Seconds*1000
	case i == 6 && n == 2 && f.Marks[shoalPatch] != 0 && k == s.Correct:
		q.ReturnNote = d.Patch.Back
	case i == 6 && n == 2 && f.Marks[shoalPatch] == 0:
		if f.shoalTime() == 0 {
			if site == d.Jobs[i].Steps[1].Site {
				f.Marks[shoalUntil] = int(f.Elapsed*1000) + d.Seconds*1000
				f.dirty = true
				f.Progress.Message = f.shoalStep(i, n).Task
			}
			return
		}
		delete(f.Marks, shoalUntil)
	case i == 7 && n == 2:
		delete(f.Marks, chairStop)
		delete(f.Marks, chairHaul)
		delete(f.Marks, chairSpan)
		if k == 1 {
			f.Marks[chairSpan] = 1
			f.detourHost = site
		}
	case i == 7 && n == 3 && f.chairActive():
		if !f.pullChair(site, k) {
			return
		}
	case i == 7 && n == 3 && k > 0:
		if !f.near(f.place(site)) || f.inBattle() {
			return
		}
		f.Marks[towTaken] = k
	case i == 7 && n == 4:
		if w := f.towWitness(); w != nil && f.Marks[towTaken] == w.Right+1 && w.Correct == k && !f.chairActive() {
			if !f.near(f.place(site)) || f.inBattle() {
				return
			}
			f.Marks[towSigned] = f.Marks[shoalEvidence]
		}
		delete(f.Marks, chairSpan)
	case i == 8 && n == 1 && k == s.Correct && f.Marks[lampRoad] == 0:
		f.Marks[lampRoad] = lampEast
	case i == 8 && n == 2 && f.inquiryTurn(k):
		return
	case i == 9 && n == 0 && (k == 1 || k == 2):
		if !f.near(f.place(site)) || f.inBattle() || f.Marks[lampRoad] != lampSaved && (!f.spareBait() || !f.take(d.Canvas.Item, 1)) {
			return
		}
		f.Marks[canvasBait] = 1
		if k == 2 {
			f.Marks[tidePilotKey] = pilotLaunched
		}
	case i == 9 && n == 1:
		if f.Marks[canvasBait] != 0 || f.Marks[canvasWatch] != 0 {
			return
		}
		f.Marks[shoalFirst] = k + 1
		f.Marks[provingRun] = provingOut
	case i == 9 && n == 2 && f.Marks[provingRun] != 0:
		if f.near(f.place(site)) && !f.inBattle() {
			f.launchTurn(site, k)
		}
		return
	case i == 11 && n == 0 && f.Marks[tidePilotKey] == pilotLanded:
		if !f.near(f.place(site)) || f.inBattle() {
			return
		}
		f.Marks[unloadAid] = k + 1
	case i == 11 && n == 0 && f.Marks[canvasWon] > 0:
		f.Marks[unloadAid] = 1 + f.shoalIndex(shoalFirst)
	case i == 11 && n == 0 && k == 1:
		f.Marks[unloadStage] = 1
		if f.Marks[provingReceipt] == 1 {
			f.Marks[unloadStage] = 2
		}
	case i == 11 && n == 2 && f.belayMark(unloadStage) > 0 && (k == s.Correct || k == 2):
		f.unloadTurn(s, k)
		return
	case i == 11 && n == 2 && f.Marks[provingReceipt] > 0 && f.belayMark(unloadStage) == 0:
		f.startCrane(k)
		return
	case i == 12 && n == 1 && f.reelingPawl():
		if !f.haulPawl(q, k == s.Correct) {
			return
		}
	case i == 12 && n == 2:
		if !f.lightTurn(k) {
			return
		}
		if d.WorkSignal.site == site && f.belayMark(belayFirst) == 1 {
			f.detourHost = site
		}
	case i == 13 && n == 2 && k > 0:
		if !f.near(f.place(site)) || f.inBattle() {
			return
		}
		f.Marks[lightWedge] = k
	case i == 15 && n == 2:
		f.Marks[lightPending] = 3
		f.Marks[lightGuards] = 3
		f.revivePatrol(westMastiff)
		f.revivePatrol(eastSlinger)
	case i == 14 && n == 2:
		f.Marks[lightLens] = k + 1
		f.detourHost = site
	case i == 16:
		if n == 0 {
			if k == 1 {
				f.Marks[helmWatch] = watchCalled
			}
			f.Marks[lightActive] = haulCrew
			f.revivePatrol(lightCaptain)
			f.questItem(q.Event, 1)
		}
		f.Progress.Message = f.shoalStep(16, 1).Line
		return
	case i == 19 && n == 0:
		f.Marks["tidal:relief"] = k + 1
	case i == 19 && n == 2:
		f.give(d.Shore.Portions[f.shoalIndex("tidal:relief")], 1)
	case k != s.Correct:
		f.Marks["retry:"+site] = 1
		f.dirty = true
		f.Progress.Message = s.Retry
		return
	}
	f.suretyStep(i, n)
	delete(f.Marks, "retry:"+site)
	if rigIndex(i, n) >= 0 {
		delete(f.Marks, belayPhase)
		delete(f.Marks, belayRetry)
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		q.Objective = f.shoalStep(i, n+1).Task
		f.rigObjective(i, n+1, &q)
		f.Progress.Message = q.Objective
	}
}
