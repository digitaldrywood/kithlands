package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	divePrefix   = "toll_pier_dive_"
	diveBell     = saltPrefix + "bell"
	courtLarder  = divePrefix + "larder"
	diveDesk     = divePrefix + "desk"
	diveRinse    = "salt:rinse"
	diveAir      = "salt:air"
	diveBranch   = "salt:branch"
	divePetition = "salt:petition"
	diveBoth     = "salt:both"
	diveRuling   = "salt:ruling"
	diveBills    = "salt:bills"
	diveFinal    = "salt_verdict"
)

type courtBundle struct {
	Item         string
	Count, Price int
}

func (b courtBundle) action(gold int) string {
	return fmt.Sprintf("buy:%s:%d:%d:%d", b.Item, b.Count, b.Price, gold)
}

type saltDive struct {
	Supper supperTerms
	Trace  courtTrace
	Escort courtEscort
	Appeal saltAppeal
	Rinse  struct {
		Radius                                                  float64
		Lessons                                                 map[string]string
		Directions, Switch, Offer, Active, Task, Clear, Warning string
	}
	Larder struct {
		Offer, Receipt, Lesson, Trade string
		Salvage                       courtBundle
		Bundles                       []courtBundle
	}
	Cradle                                                         saltCradle
	Jobs                                                           []diveJob
	Air                                                            []int
	Stops, Claims, Decisions, Outcomes, Lift                       []string
	Fill, Pump, Supply, Expense, Return, Guard, Leave, Alternative string
	Bounty                                                         struct {
		Item, Offer, Take string
		Count, Needed     int
	}
}

type diveJob struct {
	Quest            questDef
	Steps, Testimony []diveStep
}

type diveStep struct {
	riverStep
	Cost                  int
	Enemy                 string
	Haul, Branch, Verdict bool
}

func (f *fieldSession) initSaltDive(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_dive.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.dive
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 5 || len(d.Air) != 2 || d.Air[0] < 3 || d.Air[1] <= d.Air[0] || len(d.Stops) != 3 || d.Stops[0] != diveBell || d.Fill == "" || d.Pump == "" || d.Supply == "" || d.Expense == "" || d.Return == "" || d.Guard == "" || d.Leave == "" || d.Alternative == "" {
		return fmt.Errorf("incomplete diving equipment")
	}
	for _, labels := range [][]string{d.Claims, d.Decisions, d.Outcomes, d.Lift} {
		if len(labels) != 2 || labels[0] == "" || labels[1] == "" {
			return fmt.Errorf("missing salt verdict terms")
		}
	}
	prev := saltBell
	for i, id := range []string{"salt_flask", "salt_type", "salt_oath", "salt_wash", diveFinal} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Name == "" || q.Description == "" || q.Level != 10+i/2 || q.XP <= 0 || q.Gold < 0 || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" || len(j.Steps) != [5]int{3, 2, 2, 3, 3}[i] {
			return fmt.Errorf("invalid dive %q", id)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "dive:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return f.mergeRealms(realmLayer{"saltwork", b})
}

func (f *fieldSession) checkSaltDive() error {
	d := &f.secondToll.dive
	if err := d.Trace.check(f); err != nil {
		return err
	}
	r := d.Rinse
	wash := d.Jobs[3].Steps[0]
	if wash.Cost < 1 || wash.Cost >= d.Air[0] || len(r.Lessons) != 3 || r.Directions == "" || r.Switch == "" || r.Offer == "" || r.Active == "" || r.Task == "" || r.Clear == "" || r.Warning == "" || r.Radius <= 0 || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == wash.Enemy && p.Opener != nil && p.Opener.CrowdDrain > 0 && p.Opener.Radius == 2*r.Radius
	}) {
		return fmt.Errorf("invalid court rinse")
	}
	for _, class := range []string{"cleave", "spring", "frost"} {
		if r.Lessons[f.classUtilities[class].Quest.ID] == "" {
			return fmt.Errorf("missing court rinse lesson for %q", class)
		}
	}
	if err := f.checkAppeal(); err != nil {
		return err
	}
	if err := f.checkCradle(); err != nil {
		return err
	}
	if err := d.Supper.check(f); err != nil {
		return err
	}
	if f.place(courtLarder).Kind != "toll" || d.Larder.Offer == "" || d.Larder.Receipt == "" || len(d.Larder.Bundles) != 3 {
		return fmt.Errorf("incomplete court larder")
	}
	s := d.Larder.Salvage
	if !f.knownTrade(d.Larder.Trade) || d.Larder.Lesson == "" || s.Count < 1 || f.economy.Vendor[s.Item] <= 0 || s.Price < s.Count*f.economy.Vendor[s.Item] {
		return fmt.Errorf("invalid die salvage %q", s.Item)
	}
	for _, b := range d.Larder.Bundles {
		m, price := f.material(b.Item), f.economy.Vendor[b.Item]
		if (m.Use != "Eat" && m.Use != "Drink") || price <= 0 || b.Count < 1 || b.Price < price*b.Count {
			return fmt.Errorf("invalid court supplies %q", b.Item)
		}
	}
	if !d.Jobs[1].Steps[1].Branch || len(d.Jobs[2].Testimony) != 2 || !d.Jobs[4].Steps[1].Verdict || d.Jobs[4].Steps[2].Site != diveDesk || f.material(d.Bounty.Item).ID == "" || d.Bounty.Needed < 1 || d.Bounty.Count < 1 || d.Bounty.Offer == "" || d.Bounty.Take == "" {
		return fmt.Errorf("incomplete verdict routes")
	}
	for _, id := range d.Stops {
		if f.place(id).Kind != "toll" {
			return fmt.Errorf("missing air station %s", id)
		}
	}
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing court clerk %q", j.Quest.NPC)
		}
		for _, s := range slices.Concat(j.Steps, j.Testimony) {
			site := f.place(s.Site)
			if site.Kind != "toll" || s.Site != diveBell && !strings.HasPrefix(s.Site, divePrefix) || s.Task == "" || s.Line == "" || s.Cost < 0 || s.Cost > d.Air[0] || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid underwater stop %s", s.Site)
			}
			if s.Enemy != "" && !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == s.Enemy && p.Level == j.Quest.Level && p.dist(site.point) < 5 }) {
				return fmt.Errorf("missing dive guard %s", s.Enemy)
			}
		}
	}
	return f.checkCourtEscort()
}

func (f *fieldSession) diveCapacity() int {
	if f.Marks[saltWeight] == 2 {
		return f.secondToll.dive.Air[1]
	}
	return f.secondToll.dive.Air[0]
}

func (f *fieldSession) diveAlternative() bool {
	return f.Marks[divePetition] > 0 && f.Marks[diveBranch] != f.Marks[divePetition] && f.Marks[diveBoth] == 0
}

func (f *fieldSession) diveStep(j diveJob, n int) diveStep {
	d := &f.secondToll.dive
	s := j.Steps[n]
	switch {
	case j.Quest.ID == "salt_wash" && n == 0:
		if f.Marks["cleared:"+s.Enemy] > 0 {
			s.Task = d.Rinse.Clear
		} else if f.Marks[diveRinse] > 0 {
			s.Task = d.Rinse.Task
		}
	case len(j.Testimony) > 0 && f.Marks[diveBranch] == 2:
		s = j.Testimony[n]
	case j.Quest.ID == diveFinal && n == 2:
		if f.diveAlternative() {
			other := d.Jobs[2]
			s = other.Steps[0]
			if f.Marks[divePetition] == 2 {
				s = other.Testimony[0]
			}
			s.Line = d.Alternative + " " + s.Line
		} else if k := f.Marks[divePetition]; k == 1 || k == 2 {
			s.Task = d.Decisions[k-1] + " · " + s.Task
			s = f.hearingOffer(s)
		}
	}
	if j.Quest.ID != diveFinal && s.Enemy != "" && f.Marks["cleared:"+s.Enemy] == 0 {
		if f.Marks[courtStain] != 0 && (s.Enemy == cageID || s.Enemy == inkID) {
			s.Task += " " + d.Trace.Route
		} else if s.Enemy == cutterID || s.Enemy == cageID {
			s.Task += " " + d.Trace.Lead
		}
	}
	if o := &f.secondToll.pier.objection; s.Enemy != "" && s.Enemy == o.Target && f.done(o.Quest.ID) {
		s.Task += " " + o.Before
	}
	if s.Haul && f.Marks[saltWeight] == 1 {
		s.Cost--
	}
	return s
}

func (f *fieldSession) diveAirText() string {
	return fmt.Sprintf(f.secondToll.dive.Supply, f.Marks[diveAir], f.diveCapacity())
}

func (f *fieldSession) diveDestination(s diveStep) (string, string) {
	d := &f.secondToll.dive
	if s.Cost <= 0 {
		return s.Site, s.Task
	}
	if f.Marks[diveAir] >= s.Cost {
		return s.Site, s.Task + " · " + f.diveAirText()
	}
	at, goal := f.anchor(), f.place(s.Site)
	pump := f.place(d.Stops[0])
	for _, id := range d.Stops[1:] {
		next := f.place(id)
		if next.dist(at)+next.dist(goal.point) < pump.dist(at)+pump.dist(goal.point) {
			pump = next
		}
	}
	return pump.ID, fmt.Sprintf(d.Return, pump.Name, goal.Name) + " · " + f.diveAirText()
}

func (f *fieldSession) diveBook(book []questDef) []questDef {
	d := &f.secondToll.dive
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if k := f.Marks[diveRuling]; q.ID == diveFinal && (k == 1 || k == 2) {
				q.ReadyLine += " " + d.Outcomes[k-1]
				q.Coda = d.Outcomes[k-1]
				if !f.done(q.ID) {
					if _, lesson, ok := f.currentUtility(); ok && !f.done(lesson.ID) {
						q.ReadyLine += " " + d.Escort.First
					}
				}
			}
		} else {
			s := f.diveStep(j, n)
			q.To, q.Objective = f.diveDestination(s)
			if q.ID == "salt_wash" && n == 0 && f.Marks["cleared:"+s.Enemy] == 0 && f.Marks[diveRinse] == 0 {
				if _, hint := f.rinseLesson(); hint != "" {
					q.Description += " " + hint
				}
			}
			if k := f.Marks[diveBranch]; (len(j.Testimony) > 0 || s.Verdict) && (k == 1 || k == 2) {
				q.Description += " " + d.Claims[k-1]
			}
		}
		if !f.done(q.ID) && f.Marks[courtStain] != 0 && q.ID != diveFinal {
			q.Description += " " + d.Trace.Marked
			if f.progress(q) >= q.Goal {
				q.ReadyLine += " " + d.Trace.Marked
			}
		}
		book = append(book, q)
	}
	return f.escortBook(f.appealBook(f.cradleBook(book)))
}

func (f *fieldSession) currentDive() (*diveJob, int, diveStep) {
	for i := range f.secondToll.dive.Jobs {
		j := &f.secondToll.dive.Jobs[i]
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal {
			return j, n, f.diveStep(*j, n)
		}
		break
	}
	return nil, 0, diveStep{}
}

func (f *fieldSession) diveKill(id string) {
	if !strings.HasPrefix(id, "dive_") {
		return
	}
	f.escortDefeat(id)
	if f.appealKill(id) {
		return
	}
	if f.done(diveFinal) && f.Marks[diveRuling] == 1 {
		if f.Marks[diveBills] < f.secondToll.dive.Bounty.Needed {
			f.questItem(diveBills, 1)
		}
		return
	}
	if j, _, s := f.currentDive(); j != nil && s.Enemy == id {
		if j.Quest.ID == "salt_wash" {
			delete(f.Marks, diveRinse)
			delete(f.Marks, courtStain)
		}
		f.questItem("cleared:"+id, 1)
	}
}

func (f *fieldSession) provisionCard(site fieldSite, offer string, c *councilCard, add func(string, string)) *councilCard {
	c.Quest, c.Question, c.Clue = site.Name, fmt.Sprintf("%d gold", f.Gold), offer
	f.addProvisionOffers(site.ID, c, add)
	return c
}

func (f *fieldSession) addProvisionOffers(site string, c *councilCard, add func(string, string)) {
	f.addProvisionBundles(site, c, add)
	if f.upperKitchen() && f.Marks[roadSupper] == 0 {
		action, label, _ := f.supperOrder()
		add(action, label)
	}
}

func (f *fieldSession) addProvisionBundles(site string, c *councilCard, add func(string, string)) {
	licensed := f.escortLicensed()
	for _, b := range f.provisionBundles(site) {
		if b == f.secondToll.dive.Larder.Salvage {
			c.Clue = f.secondToll.dive.Larder.Lesson
		}
		held := f.count(b.Item)
		label := fmt.Sprintf("%s ×%d · %dg · In bags %d → %d", f.material(b.Item).Name, b.Count, b.Price, held, held+b.Count)
		if licensed && b != f.secondToll.dive.Larder.Salvage {
			label = fmt.Sprintf(f.secondToll.dive.Escort.Packet, f.material(b.Item).Name, b.Count, b.Price, held)
		}
		add(b.action(f.Gold), label)
	}
}

func (f *fieldSession) buyProvisions(site, verb string) {
	if strings.HasPrefix(verb, "buy:supper:") {
		f.packSupper(site, verb)
		return
	}
	d := &f.secondToll.dive
	for _, b := range f.provisionBundles(site) {
		if verb != b.action(f.Gold) {
			continue
		}
		if f.Gold < b.Price {
			f.Progress.Message = f.secondToll.pier.Empty
			return
		}
		if b == d.Larder.Salvage {
			f.Marks["salt:dies"] = 1
		}
		f.Gold -= b.Price
		f.give(b.Item, b.Count)
		f.Progress.Message = fmt.Sprintf(d.Larder.Receipt, f.material(b.Item).Name, b.Count, b.Price)
		f.dirty = true
		return
	}
}

func (f *fieldSession) provisionBundles(site string) []courtBundle {
	d := &f.secondToll.dive
	bundles := d.Larder.Bundles
	if f.escortLicensed() {
		bundles = slices.Clone(bundles)
		for i := range bundles {
			bundles[i].Count += bundles[i].Count / 2
		}
	}
	if site == courtLarder && f.done(d.Jobs[1].Quest.ID) && f.Marks["salt:dies"] == 0 && f.hasProfession(d.Larder.Trade) {
		return append(slices.Clip(bundles), d.Larder.Salvage)
	}
	return bundles
}

func (f *fieldSession) canRinse(site string, j *diveJob, n int, s diveStep) bool {
	return j != nil && j.Quest.ID == "salt_wash" && n == 0 && site == f.secondToll.dive.Stops[1] && f.Marks[diveRinse] == 0 && f.Marks["cleared:"+s.Enemy] == 0 && f.foe(s.Enemy) != nil
}

func (f *fieldSession) rinseLesson() (answer, string) {
	r := f.secondToll.dive.Rinse
	return f.utilityOffer("rinse:", r.Lessons, r.Directions, r.Switch)
}

func (f *fieldSession) diveCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.dive
	if site.ID == courtLarder {
		if !f.done(d.Jobs[0].Quest.ID) {
			return nil
		}
		return f.provisionCard(site, d.Larder.Offer, c, add)
	}
	if f.appealCard(site.ID, c, add) || f.cradleCard(site.ID, c, add) {
		return c
	}
	if f.done(diveFinal) {
		c.Quest = d.Jobs[4].Quest.Name
		switch f.Marks[diveRuling] {
		case 1:
			if site.ID != diveDesk {
				return nil
			}
			b := d.Bounty
			c.Question = fmt.Sprintf(b.Offer, f.Marks[diveBills], b.Needed)
			c.Clue = d.Outcomes[0]
			if f.Marks[diveBills] >= b.Needed {
				add("redeem", b.Take)
			} else {
				add("leave", d.Leave)
			}
		case 2:
			c.Question, c.Clue = site.Name, d.Outcomes[1]
			if site.ID == diveBell {
				add("lower", d.Lift[0])
			} else if site.ID == diveDesk {
				add("raise", d.Lift[1])
			} else {
				return nil
			}
		default:
			return nil
		}
		return c
	}
	j, n, s := f.currentDive()
	if j != nil {
		c.Quest = j.Quest.Name
	} else if f.washStain(site.ID) {
		c.Quest = site.Name
	} else {
		return nil
	}
	if site.ID != s.Site {
		if !slices.Contains(d.Stops, site.ID) {
			return nil
		}
		c.Question, c.Clue = f.diveAirText(), d.Pump
		add("air", d.Fill)
		if f.Marks[diveRinse] > 0 {
			c.Clue = d.Rinse.Active
			add("leave", d.Leave)
		} else if f.canRinse(site.ID, j, n, s) {
			if action, hint := f.rinseLesson(); action.ID != "" {
				c.Clue = fmt.Sprintf(d.Rinse.Offer, f.diveCapacity(), s.Cost)
				add(action.ID, action.Label)
			} else if hint != "" {
				c.Clue = hint
			}
		}
		if f.washStain(site.ID) {
			c.Question += " · " + d.Trace.Clean
			if f.haveWashWater() {
				add("scrub", d.Trace.Wash)
			} else {
				c.Question += " " + d.Trace.Short
			}
		}
		return c
	}
	c.Question, c.Clue = s.Task, s.Line
	if s.Enemy != "" && f.Marks["cleared:"+s.Enemy] == 0 {
		for i := range f.Foes {
			e := &f.Foes[i]
			if e.ID == s.Enemy && e.HP > 0 {
				c.Clue = fmt.Sprintf(d.Guard, e.Name)
				add("leave", d.Leave)
				return c
			}
		}
	}
	if f.Marks[diveAir] < s.Cost {
		_, c.Clue = f.diveDestination(s)
		add("leave", d.Leave)
		return c
	}
	if s.Retry != "" && f.Marks["retry:"+s.Site+":"+strconv.Itoa(n)] > 0 {
		c.Question = s.Retry
	}
	if s.Cost > 0 {
		c.Clue += " · " + f.diveAirText() + " · " + fmt.Sprintf(d.Expense, s.Cost)
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, k), label)
	}
	return c
}

func (f *fieldSession) diveReply(site, verb string) {
	d := &f.secondToll.dive
	f.detourHost = ""
	if site == courtLarder {
		f.buyProvisions(site, verb)
		return
	}
	if strings.HasPrefix(verb, "appeal:") {
		f.appealReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "cradle:") {
		f.cradleReply(site, verb)
		return
	}
	switch verb {
	case "leave":
		return
	case "scrub":
		f.wipePressInk(site)
		return
	case "air":
		delete(f.Marks, diveRinse)
		f.Marks[diveAir] = f.diveCapacity()
		f.Progress.Message = f.diveAirText()
		f.dirty = true
		return
	case "redeem":
		f.Marks[diveBills] -= d.Bounty.Needed
		f.give(d.Bounty.Item, d.Bounty.Count)
		f.Progress.Message = d.Bounty.Take
		return
	case "lower", "raise":
		dest := diveDesk
		if verb == "raise" {
			dest = diveBell
		}
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = f.place(dest).Name
		return
	}
	j, n, s := f.currentDive()
	if strings.HasPrefix(verb, "rinse:") {
		if action, _ := f.rinseLesson(); verb == action.ID && f.canRinse(site, j, n, s) {
			delete(f.Marks, courtStain)
			f.Marks[diveAir], f.Marks[diveRinse] = s.Cost, 1
			f.Progress.Message = d.Rinse.Task + " · " + f.diveAirText()
			f.dirty = true
		}
		return
	}
	if j == nil || site != s.Site || f.Marks[diveAir] < s.Cost {
		return
	}
	q := j.Quest
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	f.Marks[diveAir] -= s.Cost
	switch {
	case site == diveBell:
		f.Marks[diveAir] = f.diveCapacity()
	case s.Branch:
		f.Marks[diveBranch] = 1 + k
	case s.Verdict:
		f.Marks[divePetition] = 1 + k
	case q.ID == diveFinal && n == 2 && s.Site == diveDesk:
		if k == 1 {
			delete(f.Marks, divePetition)
			f.Marks[q.Event] = 1
			f.Progress.Message = j.Steps[1].Task
			f.dirty = true
			return
		}
		if f.done(saltWrit) && f.Marks[saltSettlement] >= 1 && f.Marks[saltSettlement] <= 3 {
			f.Marks[householdPaper] = handCarry
			if verb == "2:2" && len(s.Choices) == 3 {
				f.Marks[householdPaper] = handRunner
			}
		}
		f.Marks[diveRuling] = f.Marks[divePetition]
	case k != s.Correct:
		f.questItem("retry:"+s.Site+":"+strconv.Itoa(n), 1)
		f.Progress.Message = s.Retry
		return
	case q.ID == diveFinal && n == 2:
		f.questItem(diveBoth, 1)
		f.Progress.Message = j.Steps[2].Task
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		_, f.Progress.Message = f.diveDestination(f.diveStep(*j, n+1))
	}
}
