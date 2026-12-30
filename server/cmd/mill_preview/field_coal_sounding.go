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
	sowPrefix   = "toll_pier_sow_"
	sowDoor     = sowPrefix + "door"
	sowPost     = sowPrefix + "pillar"
	sowRoute    = "sow:route"
	sowActive   = "sow:active"
	sowShift    = "sow:shift"
	sowCrack    = "sow:post"
	sowWire     = "sow_wire"
	sowBoss     = "ember_sow"
	sowFinish   = "coal_choir"
	coilQuest   = "coal_coil"
	coilTrail   = "sow:trail"
	coilClue    = "sow:clue"
	coilReserve = "sow:reserve"
)

type coilReservation struct {
	Offer, Retry, Reply, Brief, Approach string
	Calls                                [2]string
	Collect, Print                       riverStep
}

type coilWhistle struct {
	Reserve                      coilReservation
	Trails, Settings             [2]riverStep
	Outcomes                     [2]string
	Delivery, Shared, Leave      string
	DeliveryOffer, DeliveryPrize string
}

type coalSounding struct {
	Kettle                                                                    bankedFire
	Frame                                                                     winterFrame
	Copper                                                                    coilCopper
	Relay                                                                     coilRelay
	Leaf                                                                      singingLeaf
	Whistle                                                                   coilWhistle
	Awning                                                                    spareAwning
	Pressure                                                                  pressureDef
	Sling                                                                     storyStrike
	SlingBelow                                                                int
	Slot, Broken                                                              string
	Jobs                                                                      []coalJob
	Tone, Stock                                                               []string
	Scent, Raid, Ready, Choose, Arena, Strike, Bonus, Collect, WaitLine, Away string
	Offset, Stun                                                              float64
	Fracture, Wait                                                            int
	Phases                                                                    []fieldPhase
}

func (f *fieldSession) initSounding(dir string) error {
	if len(f.rules.Levels) < 17 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_sounding.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.coal.Sounding
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 4 || len(d.Tone) != 2 || len(d.Stock) != 2 || d.Offset <= 0 || d.Stun <= 0 || d.Fracture <= 0 || d.Fracture > 20 || d.Wait <= 0 || len(d.Phases) != 3 || d.Ready == "" || d.Arena == "" || d.Choose == "" || d.Strike == "" || d.Raid == "" || d.Scent == "" || d.Collect == "" || d.WaitLine == "" || d.Away == "" {
		return fmt.Errorf("incomplete listening ground")
	}
	prev := "coal_lift"
	for i, id := range []string{"coal_pitch", coilQuest, "coal_draft", sowFinish} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != [4]int{17, 17, 18, 18}[i] || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 1 || len(j.Steps) != 4 || i == 3 && (len(j.Reverse) != 2 || j.Reverse[1].Site != sowPost || j.Steps[3].Site != sowDoor) {
			return fmt.Errorf("invalid listening post %s", id)
		}
		q.After, q.Event, q.Goal = prev, "sow:"+id, len(j.Steps)
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return f.mergeCoalBand("coal_sounding", b)
}

func (f *fieldSession) checkSounding() error {
	d := &f.secondToll.coal.Sounding
	if len(d.Jobs) == 0 {
		return nil
	}
	if err := d.Awning.check(f); err != nil {
		return err
	}
	if err := f.checkFrameCrew(); err != nil {
		return err
	}
	if err := d.Copper.check(d.Sling); err != nil {
		return err
	}
	if err := d.Relay.check(f); err != nil {
		return err
	}
	if err := d.Leaf.check(f); err != nil {
		return err
	}
	if err := d.Pressure.check(f); err != nil {
		return err
	}
	w := &d.Whistle
	if w.DeliveryOffer == "" || strings.Count(w.DeliveryPrize, "%s") != 1 || w.Delivery == "" || w.Shared == "" || w.Leave == "" || w.Trails[0].Site == w.Trails[1].Site || len(d.Jobs[1].Steps[2].Choices) != len(w.Trails) {
		return fmt.Errorf("invalid nest whistle")
	}
	r := w.Reserve
	if r.Offer == "" || r.Retry == "" || r.Reply == "" || r.Brief == "" || r.Approach == "" || r.Calls[0] == "" || r.Calls[1] == "" || r.Calls[0] == r.Calls[1] || w.Trails[1].Site != d.Jobs[0].Steps[2].Site || r.Collect.Site != d.Jobs[1].Steps[3].Site || r.Print.Site != d.Jobs[1].Steps[2].Site || len(r.Collect.Choices) != 2 || len(r.Print.Choices) != 1 {
		return fmt.Errorf("invalid early crew call")
	}
	for _, step := range []riverStep{r.Collect, r.Print} {
		if step.Task == "" || step.Line == "" || slices.Contains(step.Choices, "") || step.Correct != 0 {
			return fmt.Errorf("invalid crew pickup %s", step.Site)
		}
	}
	for i, trail := range w.Trails {
		if w.Outcomes[i] == "" || w.Settings[i].Site != d.Jobs[1].Steps[3].Site || trail.Site == w.Settings[i].Site {
			return fmt.Errorf("invalid nest trail %d", i)
		}
		for _, step := range []riverStep{trail, w.Settings[i]} {
			site := f.place(step.Site)
			if !strings.HasPrefix(step.Site, sowPrefix) || site.Kind != "toll" || !f.inCoal(site.point) || step.Task == "" || step.Line == "" || step.Retry == "" || len(step.Choices) != 2 || step.Choices[0] == "" || step.Choices[1] == "" || step.Correct < 0 || step.Correct >= len(step.Choices) {
				return fmt.Errorf("invalid nest evidence %s", step.Site)
			}
		}
	}
	s := d.Sling
	if d.SlingBelow <= 0 || d.SlingBelow >= 100 || s.Reach <= foeMeleeReach || s.Reach >= pursuitRange || s.Name == "" || s.Warning == "" || s.Impact < 0 || s.Windup <= 0 || s.Travel != 0 || s.Recovery <= 0 || s.Radius <= 0 || s.CrowdPower < 0 || s.CrowdPower > f.rules.Tempest.Overlap {
		return fmt.Errorf("invalid coil sling")
	}
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing listener")
		}
		for _, s := range append(slices.Clip(j.Steps), j.Reverse...) {
			at := f.place(s.Site)
			if !strings.HasPrefix(s.Site, sowPrefix) || at.Kind != "toll" || !f.inCoal(at.point) || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid listening station %s", s.Site)
			}
		}
	}
	for _, id := range []string{d.Stock[0], d.Stock[1], d.Bonus} {
		if f.material(id).ID == "" {
			return fmt.Errorf("missing sow reward %s", id)
		}
	}
	if len(f.rules.Levels) >= 18 {
		q := d.Jobs[2].Quest
		if err := f.registerSaltFitting(q, d.Slot, "main_hand"); err != nil {
			return err
		}
	}
	if len(f.rules.Levels) >= 18 && !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == sowBoss && p.Level == 18 && p.Opener != nil && p.Opener.Travel > 0 && f.inCoal(p.point)
	}) {
		return fmt.Errorf("missing Ember Sow")
	}
	if d.Phases[2].Rebound != f.rules.Resonance.Name || strings.Count(d.Broken, "%s") != 1 {
		return fmt.Errorf("invalid tusk follow-up")
	}
	for i, p := range d.Phases {
		if p.Name == "" || p.Levy.Warning == "" || p.Radius <= 0 || p.Interval <= 0 || p.Frequency < 2 || p.Windup <= 0 || p.Threshold <= 0 || i > 0 && d.Phases[i-1].Threshold <= p.Threshold {
			return fmt.Errorf("invalid sow phase %d", i)
		}
	}
	return nil
}

func (f *fieldSession) sowStep(j *coalJob, n int) riverStep {
	d := &f.secondToll.coal.Sounding
	s := j.Steps[n]
	switch j.Quest.ID {
	case coilQuest:
		if n == 2 {
			if step, ok := f.coilRelayStop(); ok {
				return step
			}
		}
		if f.Marks[coilReserve] == 1 {
			r := &d.Whistle.Reserve
			switch n {
			case 0:
				return r.Collect
			case 1:
				s.Task = r.Approach
			case 2:
				return r.Print
			}
		}
		if n == 1 && f.relayRoute() != nil {
			switch f.Marks[coilCopperMark] {
			case copperSaved:
				s.Line = d.Copper.Saved
			case copperBurnt:
				s.Line = d.Copper.Burnt
			default:
				if f.foe(sowWire) != nil {
					if f.Marks[coilReserve] == 1 {
						s.Task = d.Copper.Crew
					} else {
						s.Task = d.Copper.Lead
					}
				}
			}
		}
		if k := f.Marks[coilTrail]; n == 3 && k >= 1 && k <= len(d.Whistle.Trails) {
			if f.Marks[coilClue] == 0 {
				return d.Whistle.Trails[k-1]
			}
			return d.Whistle.Settings[k-1]
		}
	case draftQuest:
		if n == 3 {
			return f.awningStep(s)
		}
		if n == 1 {
			return f.pressureStep(s)
		}
	case "coal_pitch":
		s = f.leafPitch(s, n)
		if n == 2 {
			r := &d.Whistle.Reserve
			s.Line += " " + r.Offer
			s.Choices = append(slices.Clip(s.Choices), r.Calls[:]...)
			s.Retry = r.Retry
		}
	case sowFinish:
		if f.Marks[sowRoute] == 2 && (n == 1 || n == 2) {
			s = j.Reverse[n-1]
			if n == 1 && f.Marks[pressureGrate] == grateHot {
				s.Task = d.Pressure.Detour
			}
			s.Line += " " + d.Arena
		} else if n == 0 {
			s.Line = f.leafGate() + " " + d.Choose + " " + s.Line
		}
		if n == 3 && f.Marks[pigletWire] == pigletTrapped {
			return f.snareStep(j.Steps[1].Site)
		}
		if f.Marks[leafBlank] == leafWhistle && f.Marks[sowRoute] != 2 {
			s = f.leafLane(s, n)
		}
	}
	return s
}

func (f *fieldSession) sowOutcome() string {
	d := &f.secondToll.coal.Sounding
	if f.Marks[sowRoute] == 2 {
		if f.Marks[shuntRing] == 1 {
			return d.Raid + " " + f.secondToll.coal.Choir.Shunt.Salvage
		}
		return d.Raid
	}
	if k := f.Marks[pigletWire]; k == pigletQuiet || k == pigletCoil {
		return d.Scent + " " + d.Leaf.Snare.Report[k-pigletQuiet]
	}
	return d.Scent
}

func (f *fieldSession) sowBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Sounding
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if q.Level > len(f.rules.Levels) || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		n := f.progress(q)
		if q.ID == draftQuest && f.Marks[awningWork] == awningPledged {
			if b := f.awningLine(); b != nil {
				q.Description += " " + b.Lead
			}
		}
		if q.ID == sowFinish && n == 0 {
			q.Description += " " + f.leafGate()
		}
		if q.ID == coilQuest {
			if r := f.relayRoute(); r != nil {
				if n < 2 || f.Marks[relayProgress] != 0 {
					q.Description += " " + r.Intro
				}
				if f.Marks[relayProgress] == relaySafe {
					q.ReadyLine = r.Thanks
				}
			}
			if f.Marks[coilReserve] == 1 && n == 0 {
				q.Benefit = d.Whistle.Reserve.Brief
			} else if k := f.Marks[coilTrail]; k >= 1 && k <= len(d.Stock) {
				q.Benefit = fmt.Sprintf(d.Whistle.DeliveryPrize, f.material(d.Stock[k-1]).Name)
			} else if n < 3 && !f.done(q.ID) {
				q.Benefit = d.Whistle.DeliveryOffer
			}
		}
		if f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if v := f.Marks[pressureRoute]; q.ID == draftQuest && (v == pressureBled || v == pressureClear) {
				q.Coda = d.Pressure.End[v-pressureBled]
				switch f.Marks[pressureGrate] {
				case grateHot:
					q.Coda = d.Pressure.Hot
				case grateShut:
					q.Coda += " " + d.Pressure.Quiet
				}
				q.ReadyLine += " " + q.Coda
			}
			if k := f.Marks[coilTrail]; q.ID == coilQuest && k >= 1 && k <= len(d.Stock) && f.Marks[coilClue] == 1 {
				q.Coda = d.Whistle.Outcomes[k-1] + " " + d.Whistle.Delivery
				q.ReadyLine += " " + q.Coda
			}
			if q.ID == "coal_pitch" && f.Marks[leafBlank] > 0 && f.Marks[leafBlank] <= 2 {
				q.Coda = d.Leaf.Report[f.Marks[leafBlank]-1]
				if d.Kettle.Quest.Goal > 0 && !f.done(kettleQuest) {
					q.Coda += " " + d.Kettle.Lead
				}
				q.ReadyLine += " " + q.Coda
				if f.Marks[coilReserve] == 1 {
					q.ReadyLine += " " + d.Whistle.Reserve.Reply
				}
			}
			if q.ID == draftQuest && f.Marks[awningWork] == awningBuilt {
				if b := f.awningLine(); b != nil {
					q.ReadyLine += " " + b.Thanks
				}
			}
			if q.ID == sowFinish {
				q.Coda = f.sowOutcome()
				if d.Frame.Quest.Goal > 0 && !f.done(graftQuest) {
					q.Coda += " " + d.Frame.Lead
				}
				if f.Marks[leafCalled] == 2 {
					q.Coda += " " + d.Leaf.Back
				}
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.sowStep(j, n)
			q.To, q.Objective = s.Site, s.Task
			if q.ID == coilQuest && n == 2 && f.Marks[relayRest] > 0 && f.Marks[relayRest] == f.Marks[relayProgress] && f.relayWounded() {
				q.To, q.Objective = d.Relay.Rest.Site, fmt.Sprintf(d.Relay.Rest.Task, f.place(s.Site).Name)
			}
		}
		book = append(book, q)
	}
	return f.kettleBook(f.graftBook(book))
}

func (f *fieldSession) sowCurrent() (*coalJob, int) {
	d := &f.secondToll.coal.Sounding
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); q.Level <= len(f.rules.Levels) && f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal {
			return j, n
		}
		break
	}
	return nil, 0
}

func (f *fieldSession) whistleDelivery(site string) (int, int) {
	d := &f.secondToll.coal.Sounding
	k := f.Marks[coilTrail]
	if k < 1 || k > len(d.Stock) || f.Marks[coilClue] != 1 || !f.done(coilQuest) {
		k = 0
	}
	if !f.done(sowFinish) {
		if k != 0 && site == d.Whistle.Settings[k-1].Site {
			return k, 0
		}
		return 0, 0
	}
	route := f.Marks[sowRoute]
	if site != sowDoor || route < 1 || route > len(d.Stock) {
		return 0, 0
	}
	if k == route {
		k = 0
	}
	return route, k
}

func (f *fieldSession) emberSowCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.coal.Sounding
	if f.kettleCard(site, c, add) || f.graftCard(site, c, add) {
		return c
	}
	if k, alternate := f.whistleDelivery(site); k != 0 {
		leave := d.Away
		if site == sowDoor {
			c.Clue = d.Ready + " " + f.sowOutcome()
			if alternate != 0 {
				c.Question = d.Whistle.Shared
			}
		} else {
			c.Clue = d.Whistle.Outcomes[k-1] + " " + d.Whistle.Delivery
			leave = d.Whistle.Leave
		}
		if left := f.Marks[sowShift] - int(f.Elapsed); left > 0 {
			c.Question = fmt.Sprintf(d.WaitLine, left)
		} else {
			add("collect", fmt.Sprintf(d.Collect, f.material(d.Stock[k-1]).Name))
			if alternate != 0 {
				add("whistle", fmt.Sprintf(d.Collect, f.material(d.Stock[alternate-1]).Name))
			}
		}
		add("leave", leave)
		return c
	}
	j, n := f.sowCurrent()
	if j == nil {
		return nil
	}
	s := f.sowStep(j, n)
	if j.Quest.ID == draftQuest && n == 3 && f.awningCard(j, site, c, add) {
		return c
	}
	if j.Quest.ID == sowFinish && site == j.Steps[0].Site && (n == 1 || n == 2) {
		s = f.sowStep(j, 0)
	} else if site != s.Site {
		return nil
	}
	if j.Quest.ID == sowFinish && n == 1 && site == j.Steps[1].Site && f.Marks[leafBlank] == leafWhistle && f.foe(graftHound) == nil {
		s = j.Steps[1]
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if j.Quest.ID == sowFinish && n == 3 && f.Marks[pigletWire] == pigletTrapped && f.Marks[graftPack] == 0 {
		c.Question = ""
	}
	if j.Quest.ID == "coal_pitch" {
		switch n {
		case 1:
			c.Knocks = 1 + 2*f.leafReading()
		case 2:
			c.Knocks = 2
		}
	}
	if j.Quest.ID == coilQuest && n == 2 {
		if _, ok := f.coilRelayStop(); ok {
			f.coilRelayCard(c, s, add)
			return c
		}
	}
	if f.Marks["retry:"+site] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		if j.Quest.ID == draftQuest && n == 1 {
			if f.Marks[pressureRoute] == k+1 || k == 1 && f.Marks[pressureKills] != 0 && f.Marks[pressureWave] != 0 {
				continue
			}
		}
		if j.Quest.ID == sowFinish && site == j.Steps[0].Site && n > 0 && f.Marks[sowRoute] == k+1 {
			continue
		}
		add(fmt.Sprintf("%d:%d", n, k), label)
	}
	return c
}

func (f *fieldSession) emberSowReply(site, verb string) {
	d := &f.secondToll.coal.Sounding
	if action, ok := strings.CutPrefix(verb, "kettle:"); ok {
		f.kettleReply(site, action)
		return
	}
	if strings.HasPrefix(verb, "frame:") {
		f.graftReply(site, verb)
		return
	}
	if k, alternate := f.whistleDelivery(site); k != 0 {
		if verb == "whistle" {
			k = alternate
		} else if verb != "collect" {
			return
		}
		if k != 0 && f.Marks[sowShift] <= int(f.Elapsed) {
			item := d.Stock[k-1]
			f.Marks[sowShift] = int(math.Ceil(f.Elapsed)) + d.Wait
			f.give(item, 1)
			f.Progress.Message = f.material(item).Name
		}
		return
	}
	j, n := f.sowCurrent()
	if j == nil {
		return
	}
	q := j.Quest
	if q.ID == draftQuest && n == 3 && f.awningLine() != nil && f.Marks[awningWork] >= awningPledged && f.Marks[awningWork] <= awningReturn {
		f.awningReply(j, site, verb)
		return
	}
	if strings.HasPrefix(verb, "awning:") {
		return
	}
	s := f.sowStep(j, n)
	if q.ID == coilQuest && n == 2 {
		if _, ok := f.coilRelayStop(); ok {
			f.coilRelayReply(j, s, site, verb)
			return
		}
	}
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch {
	case q.ID == "coal_pitch" && n == 0:
		if verb != "0:0" && verb != "0:1" {
			return
		}
		f.Marks[leafBlank] = k + 1
	case q.ID == "coal_pitch" && n == 2:
		if verb != "2:0" {
			if verb != fmt.Sprintf("2:%d", d.Whistle.Trails[1].Correct+1) {
				f.Marks["retry:"+site] = 1
				f.Progress.Message = s.Retry
				f.detourHost = site
				f.dirty = true
				return
			}
			f.Marks[coilReserve] = 1
		}
		delete(f.Marks, "retry:"+site)
	case q.ID == coilQuest && n == 0 && f.Marks[coilReserve] == 1:
		if k == 1 {
			delete(f.Marks, coilReserve)
			f.Progress.Message = f.sowStep(j, 0).Task
			f.dirty = true
			return
		}
		f.Marks[coilTrail] = 2
	case q.ID == sowFinish && n == 1 && site == j.Steps[1].Site && f.Marks[sowRoute] == 1 && f.Marks[leafBlank] == leafWhistle:
		if !f.callGraftHound(site, verb) {
			return
		}
	case q.ID == sowFinish && n == 2 && f.Marks[sowRoute] == 1 && site == j.Steps[2].Site:
		if verb != "2:0" || !f.near(f.place(site)) || f.inBattle() {
			return
		}
		f.Marks[pigletWire] = pigletTrapped
	case q.ID == sowFinish && n == 3:
		if site != s.Site {
			return
		}
		if f.Marks[pigletWire] == pigletTrapped {
			f.snareReply(s, verb)
			return
		}
		if verb != "3:0" {
			return
		}
		if f.Marks[leafCalled] == 1 {
			f.returnGraftHound()
			f.Marks[leafCalled] = 2
		}
	case q.ID == coilQuest && n == 2:
		if f.Marks[coilReserve] == 1 {
			f.Marks[coilClue] = 1
		} else {
			f.Marks[coilTrail] = k + 1
		}
	case q.ID == draftQuest && n == 1:
		if verb == "1:2" {
			f.openPressure(pressureBurst, true)
		} else {
			f.openPressure(k+1, false)
		}
		return
	case q.ID == sowFinish && site == j.Steps[0].Site:
		if n > 0 && f.Marks[sowRoute] == k+1 {
			return
		}
		f.returnGraftHound()
		delete(f.Marks, "retry:"+j.Steps[1].Site)
		f.Marks[sowRoute] = k + 1
		if n > 0 {
			delete(f.Marks, sowActive)
			f.prepareSow()
			f.Marks[q.Event] = 1
			f.Progress.Message = f.sowStep(j, 1).Task
			f.dirty = true
			return
		}
	case q.ID == sowFinish && f.Marks[sowRoute] == 2 && n == 1:
		f.questItem(sowActive, 1)
		f.revivePatrol(sowBoss)
	case q.ID == sowFinish && f.Marks[sowRoute] == 2 && n == 2:
		f.Progress.Message = d.Arena
		return
	case k != s.Correct:
		f.Marks["retry:"+site] = 1
		f.Progress.Message = s.Retry
		f.dirty = true
		return
	}
	if q.ID == coilQuest && n == 1 && f.relayRoute() != nil {
		if site != s.Site || verb != "1:1" || !f.near(f.place(site)) || f.inBattle() {
			return
		}
		f.setCoilRelay(relayCall)
	}
	if q.ID == coilQuest && n == 3 && f.Marks[coilTrail] != 0 && f.Marks[coilClue] == 0 {
		f.questItem(coilClue, 1)
		f.Progress.Message = f.sowStep(j, n).Task
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.sowStep(j, n+1).Task
	}
}

func (f *fieldSession) sowDormant(id string) bool {
	if id == boilerLouse {
		return f.Marks[pressureGrate] == grateShut
	}
	if bit := graftBit(id); bit != 0 {
		return f.Marks[graftPack]&bit == 0
	}
	if bit := shelterBit(id); bit != 0 {
		return f.Marks[shelterFlock]&bit == 0
	}
	if strings.HasPrefix(id, "mess_") {
		return !f.sittingGuard(id)
	}
	if strings.HasPrefix(id, "night_") {
		return f.nightDormant(id)
	}
	if id == graftHound {
		return f.Marks[leafCalled] == 1
	}
	if bit := strikerBit(id); bit != 0 {
		return f.Marks[strikerWave]&bit == 0
	}
	if bit := grateBit(id); bit != 0 {
		return f.Marks[grateWave]&bit == 0
	}
	if key := relayEnemy(id); key != 0 {
		return f.Marks[relayGuard] != key
	}
	if bit := pitchWingBit(id); bit != 0 {
		return f.Marks[leatBrood]&bit == 0
	}
	if bit := leatBit(id); bit != 0 {
		return f.Marks[leatPack]&bit == 0
	}
	if bit := inletBit(id); bit != 0 {
		return f.Marks[lampPhase] != lampDefend || f.Marks[inletWatch]&bit == 0
	}
	if id == lampLeech {
		return f.Marks[lampPhase] != lampDefend || f.Marks[inletWatch] != 0
	}
	if id == cartThief {
		return f.Marks[cartSignal] != cartDefend
	}
	if id == pitchStoker && (f.Marks[pressureWave] == 0 || f.Marks[pressureKills] == 0) {
		return true
	}
	if mask := broodBit(id); mask != 0 {
		return f.Marks[pressureRoute] != pressureBurst || f.Marks[pressureKills]&mask != 0
	}
	return id == cisternBoss && f.Marks[cisternAwake] == 0 || id == sowBoss && f.Marks[sowActive] == 0 || id == choirKeeper && f.Marks[choirCall] == 0
}

func (f *fieldSession) prepareSow() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.sowDormant(e.ID) && e.HP > 0 {
			e.disengage()
			e.HP, e.Returning = 0, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (f *fieldSession) sowSpec(id string, s *foeSpec) {
	if id == cartThief && f.ferraChase() {
		s.Reach, s.Projectile = 0, ""
	}
	if id == cisternBoss {
		s.Phases = f.secondToll.coal.Choir.cistern.Phases
	}
	if id == choirKeeper {
		d := &f.secondToll.coal.Choir
		switch f.Marks[choirCall] {
		case hammerDamped:
			s.Phases = d.Striker.hammerOff
		case pipeDamped:
			s.Phases = d.Striker.pipeOff
			if f.Marks[strikerFelt] == wrapDrum {
				s.Phases = d.Striker.bothOff
			}
		default:
			s.Phases = d.Phases
		}
	}
	if id == sowBoss {
		s.Phases = f.secondToll.coal.Sounding.Phases
	}
}

func (f *fieldSession) slingShot(e *foeState, pos point) bool {
	d := &f.secondToll.coal.Sounding
	s := d.Sling
	if e.Hits != 2 || e.HP*100 > e.MaxHP*d.SlingBelow {
		return false
	}
	if f.crossfireShot(e) {
		return true
	}
	if e.Bind > 0 || f.tauntLeft(e) > 0 {
		return false
	}
	if e.dist(pos) > s.Reach || !f.mesh.clear(e.point, pos) {
		return false
	}
	e.Hits++
	f.markCast(e, s.Name, s.Windup, s.Radius, pos)
	return true
}

func (f *fieldSession) retreatFromCoil(e *foeState, p patrol, step float64) {
	if e.Bind > 0 || f.tauntLeft(e) > 0 {
		return
	}
	mark := point{e.AOEX, e.AOEZ}
	dist := e.dist(mark)
	if dist <= 0 || dist == p.Opener.Reach {
		return
	}
	offset := max(-step, min(step, p.Opener.Reach-dist))
	next := e.add(e.sub(mark).mul(offset / dist))
	if next.dist(f.anchor()) <= pursuitRange && !p.beyondLeash(next) && f.mesh.clear(e.point, next) && f.mesh.clear(next, mark) {
		e.point = next
	}
}

func (f *fieldSession) sowWarning(e *foeState) {
	d := &f.secondToll.coal.Sounding
	switch e.Cast {
	case d.Phases[0].Name:
		e.CastWarning = d.Phases[0].Levy.Warning
	case d.Phases[2].Name:
		if e.ReboundTarget != "" {
			e.CastWarning = fmt.Sprintf(d.Broken, e.ReboundTarget)
		}
	}
	e.PriorityWarning = e.CastWarning != ""
}

func (f *fieldSession) sowImpact(e *foeState, cast string, center point, caught int) {
	if e.ID == leatStoker && caught >= 2 {
		f.rakeAlarm(cast)
		return
	}
	if e.ID == yardClinker && caught > 0 {
		f.rattleCage(cast)
		return
	}
	if e.ID == sowWire && caught > 0 && cast == f.secondToll.coal.Sounding.Sling.Name {
		f.noteCopper(copperBurnt)
		return
	}
	if e.ID == cisternBoss {
		f.startReverse(e, cast)
		return
	}
	if e.ID == choirKeeper {
		f.choirImpact(e, cast, caught)
		return
	}
	if e.ID != sowBoss || caught != 0 || f.Marks[sowActive] == 0 || e.HP < 2 {
		return
	}
	d := &f.secondToll.coal.Sounding
	if cast == d.Phases[1].Name || cast == d.Phases[2].Rebound || center.dist(f.place(sowPost).point) > d.Offset {
		return
	}
	amount := min(e.HP-1, max(1, e.MaxHP*d.Fracture/100))
	e.HP -= amount
	e.Stun = d.Stun
	e.PostStruck = true
	f.questItem(sowCrack, 1)
	f.Progress.Message = fmt.Sprintf(d.Strike, amount)
}

func (f *fieldSession) sowDrop(e *foeState, p *lootPile) {
	if f.Marks[sowActive] == 0 {
		return
	}
	if j, n := f.sowCurrent(); j != nil && j.Quest.ID == sowFinish && n == 2 && f.Marks[sowRoute] == 2 {
		f.questItem(j.Quest.Event, 1)
		if e.PostStruck {
			f.questItem(shuntRing, 1)
		}
		p.Items = append(p.Items, f.lootMaterial(f.secondToll.coal.Sounding.Bonus, 2))
	}
	delete(f.Marks, sowActive)
}
