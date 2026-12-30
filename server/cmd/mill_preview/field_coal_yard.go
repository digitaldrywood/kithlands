package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const yardPrefix = coalPrefix + "yard_"
const yardWick = "yard_light"
const yardChewer = "yard_jaw"
const yardClinker = "yard_clinker"
const yardKiteID = "yard_cowl"
const yardSealed = "yard:lime-sealed"

type coalYard struct {
	Bottles    bottleRun
	Drum       yardDrum
	LooseChain string
	Glare      struct {
		Perch                    point
		ShadeX                   float64
		Alarm, Shade, Safe, Flee string
	}
	Signal workSignal
	Cage   struct {
		Water, Low, Prepare, Switch, Sip     string
		LimeReach, RailReach                 float64
		LimeWarning, LimeTask, Sealed, Clear string
		Alert, Spread, Incoming              string
		Fracture                             int
		Crack                                string
	}
	Loom                         loomWork
	Tread                        railTread
	Splice                       benchSplice
	Muster                       patrolMuster
	Rest                         []string
	Jobs                         []worksJob
	Signals, Invoice, Shift, Pay []string
	Slots                        map[string]string
	Practice                     int
}

func (f *fieldSession) initCoalYard(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_yard.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.coal.Yard
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Rest) != 2 || d.Rest[0] == "" || d.Rest[1] == "" || len(d.Jobs) != 4 || len(d.Signals) != 2 || len(d.Invoice) != 2 || len(d.Shift) != 2 || len(d.Pay) != 3 || len(d.Slots) != 2 || d.Practice < 1 {
		return fmt.Errorf("incomplete hoist contract")
	}
	if f.wild.Resources == nil {
		f.wild.Resources = make(map[string]string)
	}
	prev := "coal_water"
	for i, id := range []string{"coal_smoke", "coal_catch", "coal_reflector", "coal_lift"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != [4]int{15, 16, 16, 17}[i] || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 1 || len(j.Steps) != 4 {
			return fmt.Errorf("invalid hoist order %s", id)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "yard:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
		if i < 3 {
			if j.Resource == "" || j.Source == "" || j.Donate == "" || j.Hint == "" || f.wild.Resources[j.Resource] != "" {
				return fmt.Errorf("invalid hoist source %s", id)
			}
			f.wild.Resources[j.Resource] = j.Source
		}
	}
	return f.mergeCoalBand("coal_yard", b)
}

func (f *fieldSession) mergeCoalBand(key string, b []byte) error {
	var err error
	var layer map[string]json.RawMessage
	if err = json.Unmarshal(b, &layer); err != nil {
		return err
	}
	if key == "coal_yard" && len(f.rules.Levels) >= 20 {
		var sites []json.RawMessage
		if err = json.Unmarshal(layer["sites"], &sites); err != nil {
			return err
		}
		if layer["sites"], err = json.Marshal(append(sites, f.secondToll.coal.Yard.Loom.Sites...)); err != nil {
			return err
		}
	}
	var patrols []json.RawMessage
	if err = json.Unmarshal(layer["patrols"], &patrols); err != nil {
		return err
	}
	active := patrols[:0]
	for _, raw := range patrols {
		var p patrol
		if err = json.Unmarshal(raw, &p); err != nil {
			return err
		}
		if p.Level <= len(f.rules.Levels) {
			active = append(active, raw)
		}
	}
	if layer["patrols"], err = json.Marshal(active); err != nil {
		return err
	}
	if b, err = json.Marshal(layer); err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{key, b})
}

func (f *fieldSession) checkCoalYard() error {
	d := &f.secondToll.coal.Yard
	if len(d.Jobs) != 4 {
		return fmt.Errorf("missing hoist jobs")
	}
	if err := d.Bottles.check(f); err != nil {
		return err
	}
	if err := d.Drum.check(f); err != nil {
		return err
	}
	if d.LooseChain == "" {
		return fmt.Errorf("missing chain chewer warning")
	}
	lamp := f.place(d.Jobs[2].Steps[2].Site)
	glare := d.Glare
	if glare.Alarm == "" || glare.Shade == "" || glare.Safe == "" || glare.Flee == "" || glare.ShadeX >= lamp.X || glare.ShadeX <= glare.Perch.X || glare.Perch.dist(lamp.point) > musterRadius || !f.mesh.clear(glare.Perch, lamp.point) {
		return fmt.Errorf("invalid reflector perch")
	}
	bowl := d.Cage
	if f.material(bowl.Water).Use != "Drink" || f.rules.Supplies[bowl.Water].Seconds <= 0 || bowl.Low == "" || bowl.Prepare == "" || bowl.Switch == "" || bowl.Sip == "" {
		return fmt.Errorf("invalid balance cage drink")
	}
	if bowl.RailReach <= 0 || bowl.RailReach > musterRadius || bowl.Alert == "" || bowl.Spread == "" || bowl.Incoming == "" || bowl.LimeReach <= 0 || bowl.LimeReach > scoutRange || bowl.LimeTask == "" || bowl.Clear == "" || bowl.LimeWarning == "" || bowl.Sealed == "" || d.Cage.Fracture < 1 || d.Cage.Fracture >= 100 || !strings.Contains(d.Cage.Crack, "%d") {
		return fmt.Errorf("invalid balance cage")
	}
	for i, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing hoist crew")
		}
		for _, s := range j.Steps {
			station := f.place(s.Site)
			if !strings.HasPrefix(s.Site, yardPrefix) || station.Kind != "toll" || !f.inCoal(station.point) || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 || len(s.Choices) == 2 && s.Retry == "" {
				return fmt.Errorf("invalid hoist station %s", s.Site)
			}
		}
		if i < 3 {
			node := f.economy.Nodes[j.Source]
			if f.place(j.Resource).Kind != f.place(j.Source).Kind || node.Profession == "" || f.material(d.Pay[i]).ID == "" {
				return fmt.Errorf("invalid hoist feed %s", j.Resource)
			}
		}
	}
	slots := f.economy.Drops.QuestSlots
	for _, i := range []int{1, 3} {
		q := d.Jobs[i].Quest
		slot := d.Slots[q.ID]
		if q.Keepsake == nil || q.Keepsake.Name == "" || len(q.Keepsake.Affixes) != 2 || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || slot == "" || slots[q.ID] != "" && slots[q.ID] != slot {
			return fmt.Errorf("invalid hoist fitting %s", q.ID)
		}
		if err := f.checkAlternateFitting(q, slot); err != nil {
			return err
		}
		if q.Level <= len(f.rules.Levels) {
			slots[q.ID] = slot
		}
	}
	if err := d.Loom.check(f); err != nil {
		return err
	}
	if err := f.checkTread(); err != nil {
		return err
	}
	if err := d.Signal.link(f, &d.Jobs[2].riverJob, &d.Jobs[3].riverJob); err != nil {
		return err
	}
	return f.checkMuster(d.Muster)
}

func (f *fieldSession) hoistStep(j *worksJob, n int) riverStep {
	d := &f.secondToll.coal.Yard
	s := j.Steps[n]
	switch j.Quest.ID {
	case "coal_smoke":
		if n == 2 && f.Marks[leatBrood]&1 != 0 {
			s.Task = f.secondToll.coal.Spill.Rescue.Trail.Glass
		}
	case "coal_catch":
		if n == 0 {
			s.Line += " " + d.Tread.Lead
		}
		if n == 2 && f.Marks[leatBrood]&2 != 0 {
			s.Task = f.secondToll.coal.Spill.Rescue.Trail.Hook
		}
	case "coal_reflector":
		if n >= 2 {
			signal := int((f.Seed >> 2) & 1)
			s.Line += " " + d.Signals[signal]
			if n == 3 {
				s.Correct = signal
			}
		}
	case "coal_lift":
		s = f.bottleStep(s, n)
		if n == 0 && f.drumReady() {
			s.Task = fmt.Sprintf(d.Drum.Warning, d.Drum.Price)
			if f.drumGuard(yardChewer) == nil {
				s.Task = d.Drum.Alone
			}
			s.Line = d.Drum.Guide
			s.ReadOnly = false
		}
		if n == 1 && d.Signal.armed(f) {
			s.Task = d.Signal.Warning
		} else if n == 1 && f.Progress.Size > 1 && f.foe(yardClinker) != nil && f.cageKite() != nil {
			s.Task = d.Cage.Alert
		} else if n == 1 && f.Marks[yardShift] != 0 {
			s.Task = d.Drum.Back
		}
		if n == 2 {
			if _, kite := f.liveFoe(yardKiteID); kite == nil {
				s.Task = d.Cage.Clear
			} else if f.Progress.Size > 1 && f.Marks[yardSealed] == 0 {
				s.Task = d.Cage.LimeTask
			}
		}
		if n == 0 && f.Progress.Size > 1 && f.Marks[yardShift] != 0 && f.upperKitchen() {
			if f.Marks[roadSupper] == 1 {
				s.Line += " " + d.Drum.Carry
			} else {
				s.Line += " " + d.Drum.Kitchen
			}
		}
		if n <= 1 {
			cargo := int((f.Seed >> 3) & 1)
			s.Line += " " + d.Invoice[cargo]
			if n == 1 {
				s.Correct = cargo
			}
		}
	}
	return s
}

func (f *fieldSession) hoistBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Yard
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if q.Level > len(f.rules.Levels) || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.ReturnNote = f.hoistReturn(q)
			if d.Loom.Quest.Goal > 0 && q.ID == d.Loom.Quest.After && !f.done(loomJob) {
				q.ReadyLine += " " + d.Loom.Lead
			}
			if q.ID == "coal_catch" && !f.done(q.ID) && f.Marks[d.Tread.Quest.Event] == 2 {
				q.ReadyLine += " " + d.Tread.Bench
			}
			if q.ID == "coal_lift" && f.bottlesSent() {
				if f.Marks[bottleSlip] == 1 && len(f.secondToll.coal.Sounding.Jobs) > 0 {
					q.NPC = f.secondToll.coal.Sounding.Jobs[0].Quest.NPC
					q.ReturnNote, q.ReadyLine = d.Bottles.Slip.Route, d.Bottles.Slip.Ready
				}
				q.Coda = d.Bottles.Crews[f.Marks[bottleCrew]-1].Receipt
				q.ReadyLine += " " + q.Coda
			}
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			s := f.hoistStep(j, n)
			q.To, q.Objective = s.Site, s.Task
			if n == 0 && j.Resource != "" {
				q.Description += " " + j.Hint
			}
			if k := f.Marks[coalWater]; i == 0 && k >= 1 && k <= 2 {
				q.Description += " " + d.Shift[k-1]
			}
		}
		if q.After == d.Muster.After && f.musterAt(d.Muster.Site) != nil {
			q.Description += " " + d.Muster.Tip
		}
		book = append(book, q)
	}
	return f.loomBook(f.treadBook(book))
}

func (f *fieldSession) hoistJob(site string) (int, int) {
	for i, j := range f.secondToll.coal.Yard.Jobs {
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); q.Level <= len(f.rules.Levels) && f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal && j.Steps[n].Site == site {
			return i, n
		}
		break
	}
	return -1, 0
}

func (f *fieldSession) canSupplyYard(j *worksJob) bool {
	node := f.economy.Nodes[j.Resource]
	return j.Resource != "" && f.hasProfession(node.Profession) && f.count(node.Item) > f.ingredientClaims().needed(node.Item)
}

func (f *fieldSession) cageHealer(i, n int) (int, bool) {
	if i != 3 || n != 1 || f.Progress.Size < 2 {
		return -1, false
	}
	h := f.roleIndex(healer)
	if h < 0 || f.Progress.HP[h] <= 0 || f.Mana[h] >= fieldMaxMana/2 {
		return -1, false
	}
	d := &f.secondToll.coal.Yard
	ready := f.count(d.Cage.Water) > 0 && f.near(f.place(d.Jobs[i].Steps[n].Site)) && !f.inBattle() && f.rider == "" && !f.channeling(h) && f.supply.Cast == "" && f.direction == (point{}) && len(f.path) == 0 && f.gathering == "" && f.helping == ""
	return h, ready
}

func (f *fieldSession) hoistCard(site string, c *councilCard, add func(string, string)) *councilCard {
	if f.openFittingSlip(site) {
		d := &f.secondToll.coal.Yard
		c.Quest, c.Question, c.Clue = d.Jobs[3].Quest.Name, f.place(site).Name, d.Bottles.Slip.Offer
		add("forward", d.Bottles.Slip.Forward)
		add("return", d.Bottles.Slip.Return)
		return c
	}
	if f.drumStock(site) {
		d := &f.secondToll.coal.Yard
		add("leave", d.Drum.Press)
		crew := &f.secondToll.coal.Choir.Crew
		stock := d.Drum.Stock
		if f.Marks[strikerFlask] == 1 {
			stock = crew.Sent
		} else if f.Marks[strikerFlask] == 0 && f.spareFlask() > 0 {
			held := f.count(crew.Water)
			add(fmt.Sprintf("dispatch:%d", held), fmt.Sprintf(crew.Send, held-1))
		}
		if f.Progress.Size < 2 || !f.upperKitchen() {
			return f.provisionCard(f.place(site), stock, c, add)
		}
		c.Quest, c.Question, c.Clue = f.place(site).Name, fmt.Sprintf("%d gold", f.Gold), stock
		if f.Marks[roadSupper] == 0 {
			action, label, _ := f.supperOrder()
			add(action, label)
		} else {
			f.offerYardSupper(add)
		}
		f.addProvisionBundles(site, c, add)
		return c
	}
	i, n := f.hoistJob(site)
	if i < 0 {
		return f.treadCard(site, c, add)
	}
	j := &f.secondToll.coal.Yard.Jobs[i]
	s := f.hoistStep(j, n)
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if i >= 2 && n == len(j.Steps)-1 && f.Progress.HP[f.Leader]*3 <= 2*f.member(f.Progress, f.Leader).MaxHP {
		c.Clue += " " + f.secondToll.coal.Yard.Rest[i-2]
	}
	if f.Marks["retry:"+site] > 0 {
		c.Question = s.Retry
	}
	if i == 3 && n == 0 && f.drumReady() {
		f.drumCard(c, add)
		return c
	}
	if j.Quest.ID == "coal_lift" && n == 2 {
		for k, crew := range f.secondToll.coal.Yard.Bottles.Crews {
			add(fmt.Sprintf("2:%d", k), crew.Lower)
		}
		return c
	}
	for k, label := range s.Choices {
		s.offer(c, add, fmt.Sprintf("%d:%d", n, k), label)
	}
	if i == 0 && n == 3 {
		if b := f.awningLine(); b != nil {
			c.Clue = b.Offer
			add("awning:lend", b.Pledge)
		}
	}
	if i == 3 && n == 1 {
		f.offerYardSupper(add)
	}
	if h, ready := f.cageHealer(i, n); h >= 0 {
		d := &f.secondToll.coal.Yard.Cage
		name := f.Company[h].Name
		hint := d.Low
		if ready {
			hint = d.Prepare
			drink := f.material(d.Water).Name
			label := fmt.Sprintf(d.Sip, drink)
			if h != f.Leader {
				label = fmt.Sprintf(d.Switch, name, drink)
			}
			add("drink:"+f.Lineup[h], label)
		}
		c.Clue += " " + fmt.Sprintf(hint, name, int(f.Mana[h]))
	}
	if n == 0 && j.Resource != "" {
		c.Clue += " " + j.Hint
		if f.near(f.place(site)) && f.canSupplyYard(j) {
			add("supply", j.Donate)
		}
	}
	return c
}

func (f *fieldSession) hoistReply(site, verb string) {
	if f.openFittingSlip(site) {
		d := &f.secondToll.coal.Yard
		switch verb {
		case "forward":
			f.questItem(bottleSlip, 1)
			f.Progress.Message = d.Bottles.Slip.Route
		case "return":
			f.questItem(bottleSlip, 2)
			f.Progress.Message = f.hoistReturn(d.Jobs[3].Quest)
		}
		return
	}
	if ticket, serve := strings.CutPrefix(verb, "serve:"); serve {
		i, n := f.hoistJob(site)
		if (f.drumStock(site) || i == 3 && n == 1) && f.near(f.place(site)) {
			if _, _, ok := f.yardPortions(); ok {
				f.shareSupper(ticket)
			}
		}
		return
	}
	if f.drumStock(site) {
		if f.near(f.place(site)) && !f.inBattle() && !f.departed() {
			if strings.HasPrefix(verb, "dispatch:") {
				f.dispatchFlask(verb)
				return
			}
			f.buyProvisions(site, verb)
			if f.Progress.Size > 1 && strings.HasPrefix(verb, "buy:supper:") && f.Marks[roadSupper] != 0 {
				f.detourHost = site
			}
		}
		return
	}
	i, n := f.hoistJob(site)
	if i < 0 {
		f.treadReply(site, verb)
		return
	}
	d := &f.secondToll.coal.Yard
	j := &d.Jobs[i]
	s := f.hoistStep(j, n)
	if strings.HasPrefix(verb, "drink:") {
		h, ready := f.cageHealer(i, n)
		if !ready || verb != "drink:"+f.Lineup[h] {
			return
		}
		if h != f.Leader {
			f.handoff(h)
		}
		f.startSupply(d.Cage.Water)
		return
	}
	count := 1
	if i == 3 && n == 0 && f.drumReady() {
		f.ringDrum(site, verb, j.Quest.Event)
		return
	}
	if i == 0 && n == 3 && verb == "awning:lend" && f.awningLine() != nil && f.near(f.place(site)) {
		f.Marks[awningWork] = awningPledged
	} else if verb == "supply" {
		node := f.economy.Nodes[j.Resource]
		if n != 0 || !f.canSupplyYard(j) || !f.take(node.Item, 1) {
			return
		}
		f.gainTrade(node.Profession, d.Practice)
		count = 2
	} else if j.Quest.ID == "coal_lift" && n == 2 {
		switch verb {
		case "2:0":
			f.Marks[bottleCrew] = 1
		case "2:1":
			f.Marks[bottleCrew] = 2
		default:
			return
		}
	} else if verb != fmt.Sprintf("%d:%d", n, s.Correct) {
		f.Marks["retry:"+site] = 1
		f.Progress.Message = s.Retry
		f.dirty = true
		return
	}
	f.questItem(j.Quest.Event, count)
	if j.Quest.ID == "coal_catch" && n == 2 {
		delete(f.Marks, treadPin)
	}
	if j.Quest.ID == "coal_catch" && n == 1 {
		f.questItem(treadPin, 1)
		f.detourHost = site
	}
	if n+count < j.Quest.Goal {
		f.Progress.Message = f.hoistStep(&d.Jobs[i], n+count).Task
		return
	}
	if i == 2 && d.Signal.site == site {
		f.detourHost = site
		f.shiftChewer(drumCalled)
	}
	if f.openFittingSlip(site) {
		f.detourHost = site
	}
	f.Progress.Message = f.hoistReturn(j.Quest)
	if i < len(d.Pay) {
		f.give(d.Pay[i], 1)
		f.Progress.Message += " · " + f.material(d.Pay[i]).Name
	}
}

func (f *fieldSession) silverDirection(q *journalEntry, pos point) {
	d := &f.secondToll.coal.Yard
	if q.ID != "coal_reflector" || !f.watchingSilver() || f.progress(d.Jobs[2].Quest) != 2 {
		return
	}
	kite := f.foe(yardKiteID)
	if kite == nil {
		q.Objective = d.Glare.Safe
		return
	}
	vat := f.place(d.Jobs[2].Steps[0].Site)
	switch {
	case kite.Chasing:
		q.Beacon, q.Objective = &vat, d.Glare.Flee
	case pos.X >= d.Glare.ShadeX || f.near(vat):
		q.Objective = d.Glare.Shade
	default:
		q.Beacon = &vat
	}
}

func (f *fieldSession) watchingSilver() bool {
	d := &f.secondToll.coal.Yard
	if len(d.Jobs) < 3 || f.Marks["accepted:coal_reflector"] == 0 || f.done("coal_reflector") {
		return false
	}
	return f.progress(d.Jobs[2].Quest) < 3
}

func (f *fieldSession) silverAlarm() {
	d := &f.secondToll.coal.Yard
	if !f.watchingSilver() || f.anchor().X >= d.Glare.ShadeX || f.progress(d.Jobs[2].Quest) != 2 {
		return
	}
	lamp := d.Jobs[2].Steps[2].Site
	if f.anchor().dist(f.place(lamp).point) > musterRadius {
		return
	}
	kite := f.foe(yardKiteID)
	if kite == nil || kite.Chasing || f.wardedPatrol(kite) || f.Contract.owns(kite.ID) || kite.Muster != "" {
		return
	}
	kite.Chasing, kite.Muster, kite.Timer = true, lamp, 1.25
	f.Progress.Message = d.Glare.Alarm
}

func (f *fieldSession) kilnLimeTarget(e *foeState) int {
	if e.ID != yardKiteID || f.Progress.Size < 2 || f.Marks[yardSealed] != 0 || e.Muster != "" {
		return -1
	}
	d := &f.secondToll.coal.Yard
	if f.progress(d.Jobs[3].Quest) != 2 {
		return -1
	}
	target, count, far := -1, 0, -1.
	for i := range f.Progress.Size {
		if !f.insideImpact(i, e.point, d.Cage.LimeReach) {
			continue
		}
		count++
		if distance := e.dist(f.Members[i]); distance > far {
			target, far = i, distance
		}
	}
	if count < 2 {
		return -1
	}
	return target
}

func (f *fieldSession) cageKite() *foeState {
	s := &f.secondToll.coal.Yard.Signal
	if s.order == nil || f.Marks["accepted:"+s.order.ID] == 0 || f.done(s.order.ID) || f.progress(*s.order) != 1 {
		return nil
	}
	return f.drumGuard(yardKiteID)
}

func (f *fieldSession) rattleCage(cast string) {
	d := &f.secondToll.coal.Yard
	kite := f.cageKite()
	if kite == nil || f.anchor().dist(f.place(d.Signal.anchor).point) > musterRadius {
		return
	}
	crowded := 0
	for i := 0; i < f.Progress.Size; i++ {
		if f.insideImpact(i, f.place(d.Signal.anchor).point, d.Cage.RailReach) {
			crowded++
		}
	}
	if crowded < 2 {
		return
	}
	i, crab := f.liveFoe(yardClinker)
	if crab == nil {
		return
	}
	p := f.currentPatrol(i)
	if p.Opener == nil || p.FollowUp == nil || cast != p.Opener.Name && cast != p.FollowUp.Name {
		return
	}
	kite.Chasing, kite.Muster, kite.Timer = true, d.Signal.anchor, 1.25
	f.Progress.Message = d.Cage.Incoming
	f.dirty = true
}

func (f *fieldSession) dropBallast(e *foeState, strike *patrolStrike, center point, radius float64, dodge bool) {
	d := &f.secondToll.coal.Yard
	cage := f.place(d.Jobs[3].Steps[1].Site)
	if strike == nil || cage.dist(center) > radius {
		return
	}
	if !dodge {
		if order := f.sliceHelp(1); order != nil {
			f.Progress.Message = order.Crews[0].Help
			return
		}
		f.markCast(e, strike.Name, strike.Windup, strike.Radius, cage.point)
		return
	}
	if e.HP < 2 || cage.dist(e.point) > strike.Radius {
		return
	}
	percent := d.Cage.Fracture
	trained := f.sliceHelp(2)
	if trained != nil {
		percent += trained.Bonus
	}
	damage := min(e.HP-1, max(1, e.MaxHP*percent/100))
	e.HP -= damage
	f.Progress.Message = fmt.Sprintf(d.Cage.Crack, damage)
	if trained != nil {
		f.Progress.Message += " " + trained.Crews[1].Help
	}
	if f.progress(d.Jobs[3].Quest) == 1 {
		f.Marks[yardSealed] = 1
		f.dirty = true
		f.Progress.Message += " • " + d.Cage.Sealed
	}
}
