package main

import (
	"fmt"
	"slices"
)

const (
	lightFerry     = shoalPrefix + "pilotboat"
	lightReturn    = shoalPrefix + "raft"
	lightCaptain   = "shoal_liege"
	lightActive    = "tidal:duel"
	lightLens      = "tidal:lens"
	lightPort      = "tidal:port"
	lightStarboard = "tidal:starboard"
)

type lanternReply struct {
	Offer, Answer, Accept, Later string
}

type lightshipDef struct {
	Reply                                                                 lanternReply
	Recovery                                                              struct{ Down, Hurt string }
	Cutter                                                                cutterDuel
	Cradle                                                                dockRigPlanDef
	Watch                                                                 helmChallenge
	School                                                                shoalSchool
	Winch                                                                 captainWinch
	Belay                                                                 lightBelay
	Sights                                                                lightSights
	fishing                                                               *drydockFishery
	Ride, Back, Locked, Rig, Fiber, Trade, Rope, Count, Helm, Prize, Slot string
	Pay, Glass                                                            []string
	Tension, Practice                                                     int
	Radius, Delay                                                         float64
	Phases                                                                []fieldPhase
	broad                                                                 []fieldPhase
}

func (f *fieldSession) checkLightship() error {
	d := &f.secondToll.shoals.Lightship
	if d.Recovery.Down == "" || d.Recovery.Hurt == "" || f.shoalGrave(f.place("shoal_carpenter").point).Kind != "rest" {
		return fmt.Errorf("invalid drydock recovery")
	}
	reply := d.Reply
	jobs := f.secondToll.shoals.Jobs
	if slices.Contains([]string{reply.Offer, reply.Answer, reply.Accept, reply.Later}, "") || len(jobs[14].Steps) != 3 || jobs[14].Quest.NPC != jobs[15].Quest.NPC || jobs[15].Quest.After != jobs[14].Quest.ID || jobs[14].Quest.Keepsake != nil || jobs[14].Quest.Item != "" {
		return fmt.Errorf("invalid lantern report")
	}
	if err := d.Cutter.check(f); err != nil {
		return err
	}
	if err := d.Watch.check(f); err != nil {
		return err
	}
	if err := d.Winch.check(d); err != nil {
		return err
	}
	if err := d.Belay.check(f); err != nil {
		return err
	}
	if err := d.Cradle.check(f); err != nil {
		return err
	}
	if err := d.Sights.check(f); err != nil {
		return err
	}
	if err := f.checkDrydockFishing(); err != nil {
		return err
	}
	if d.School.Recovery <= 0 || d.School.Shielded == "" || d.Tension < 1 || d.Tension > 6 || d.Practice < 1 || d.Delay <= 0 || d.Radius <= 0 || len(d.Glass) != 2 || slices.Contains(d.Glass, "") || len(d.Pay) != 2 || len(d.Phases) != 3 || f.material(d.Fiber).ID == "" || f.material(d.Prize).ID == "" || slices.Contains([]string{d.Ride, d.Back, d.Locked, d.Rig, d.Trade, d.Rope, d.Count, d.Helm, d.Slot}, "") || f.place(lightFerry).Kind != "toll" || f.place(lightReturn).Kind != "toll" {
		return fmt.Errorf("invalid lightship charts")
	}
	for i, p := range d.Phases {
		if p.Name == "" || p.Levy.Warning == "" || p.Radius <= 0 || p.Interval <= 0 || p.Windup <= 0 || p.Frequency < 1 || p.Threshold <= 0 || i > 0 && d.Phases[i-1].Threshold <= p.Threshold {
			return fmt.Errorf("invalid lightship strike")
		}
	}
	if d.Radius >= min(d.Phases[0].Radius, d.Phases[1].Radius) {
		return fmt.Errorf("narrow beam must shrink both rings")
	}
	d.broad = slices.Clone(d.Phases)
	d.Phases[0].Radius = d.Radius
	d.broad[0].Windup += d.Delay
	d.Phases[1].Radius = d.Radius
	d.broad[2].Windup += d.Delay
	if len(f.rules.Levels) >= 20 {
		q := f.secondToll.shoals.Jobs[16].Quest
		if q.Keepsake == nil || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == lightCaptain && p.Level == 20 && f.shoalIsland(p.point) == 4 }) {
			return fmt.Errorf("missing captain")
		}
		f.economy.Drops.QuestSlots[q.ID] = d.Slot
	}
	return nil
}
func (f *fieldSession) lightshipRest(site fieldSite) *restLead {
	if site.ID != "shoal_carpenter" {
		return nil
	}
	lines := f.secondToll.shoals.Lightship.Recovery
	for i, hp := range f.Progress.HP[:f.Progress.Size] {
		if hp == 0 {
			return &restLead{Site: f.shoalGrave(site.point), Notice: fmt.Sprintf(lines.Down, f.hero(f.Lineup[i]).Name)}
		}
	}
	for i, hp := range f.Progress.HP[:f.Progress.Size] {
		if hp*2 < f.member(f.Progress, i).MaxHP {
			return &restLead{Site: f.shoalGrave(site.point), Notice: fmt.Sprintf(lines.Hurt, f.hero(f.Lineup[i]).Name)}
		}
	}
	return nil
}

func (f *fieldSession) lanternSignal(site string) *workSignal {
	d := &f.secondToll.shoals
	if f.Marks[lightLens] < 1 || f.Marks[lightLens] > 2 || len(f.rules.Levels) < d.Jobs[15].Quest.Level || site != d.Jobs[14].Steps[2].Site {
		return nil
	}
	return &workSignal{site: site, report: &d.Jobs[14].Quest, order: &d.Jobs[15].Quest, Offer: d.Lightship.Reply.Offer}
}

func (f *fieldSession) lanternCard(site string, c *councilCard, add func(string, string)) bool {
	s := f.lanternSignal(site)
	if s == nil {
		return false
	}
	switch s.offered(f) {
	case s.report:
		return f.signalCard(s, c, add)
	case s.order:
		r := f.secondToll.shoals.Lightship.Reply
		c.Quest, c.Question, c.Clue = s.order.Name, s.order.Description, r.Answer
		add("lantern", r.Accept)
		add("leave", r.Later)
		return true
	}
	return false
}

func (f *fieldSession) lightSpliceReady() bool {
	d := &f.secondToll.shoals.Lightship
	return f.hasProfession(d.Trade) && f.count(d.Fiber) > f.ingredientClaims().needed(d.Fiber)
}
func (f *fieldSession) shoalToken() int {
	return f.Marks[shoalSignal] + f.Marks[shoalClicks] + f.Marks[lightPort] + 8*f.Marks[lightStarboard]
}
func (f *fieldSession) lightReadout() string {
	d := &f.secondToll.shoals.Lightship
	return fmt.Sprintf(d.Count, f.Marks[lightPort], f.Marks[lightStarboard], d.Tension)
}
func (f *fieldSession) lightTurn(k int) bool {
	d := &f.secondToll.shoals.Lightship
	if f.Marks[lightPort]+f.Marks[lightStarboard] == 0 {
		f.Marks[belayFirst] = k + 1
	}
	f.Marks[[2]string{lightPort, lightStarboard}[k]]++
	f.dirty = true
	a, b := f.Marks[lightPort], f.Marks[lightStarboard]
	if max(a, b) > d.Tension || max(a, b)-min(a, b) > 1 {
		f.slackRig()
		f.Progress.Message = d.Rope
		return false
	}
	if min(a, b) < d.Tension {
		f.Progress.Message = f.lightReadout()
		return false
	}
	delete(f.Marks, lightPort)
	delete(f.Marks, lightStarboard)
	return true
}
func (f *fieldSession) lightshipDormant(id string) bool {
	if bit := lampRunnerBit(id); bit != 0 {
		return f.Marks[wickWatch]&bit == 0
	}
	if id == collectorEast {
		return f.Marks[suretyTrail] != suretyEast
	}
	if id == collectorWest {
		return f.Marks[suretyTrail] != suretyWest
	}
	if id == namesBar || id == namesFlame {
		return f.holdThreat() != id
	}
	if bit := breachBit(id); bit != 0 {
		return f.Marks[breachWatch]&bit == 0
	}
	if bit := flagBit(id); bit != 0 {
		return f.Marks[flagActive]&bit == 0
	}
	if id == loftCollector {
		return f.Marks[loftRun] != loftReady
	}
	if bit := craneBit(id); bit != 0 {
		return f.Marks[craneAttack]&bit == 0
	}
	if bit := canvasBit(id); bit != 0 {
		return f.Marks[canvasWatch]&bit == 0
	}
	if bit := saltWatchBit(id); bit != 0 {
		return f.Marks[saltWatch]&bit == 0
	}
	if bit := lightGuardBit(id); bit != 0 {
		return id != f.helmGuard() && f.Marks[lightGuards]&f.Marks[lightPending]&bit == 0
	}
	return id == lightCaptain && f.Marks[lightActive] == 0
}
func (f *fieldSession) prepareLightship() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.lightshipDormant(e.ID) || (takeBit(e.ID) != 0 || e.ID == lightThief) && !e.Chasing {
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}
func (f *fieldSession) lightshipSpec(id string, s *foeSpec) {
	if id == flagCommander || id == takeHook {
		s.Reach, s.Projectile = 0, ""
		return
	}
	if id != lightCaptain {
		return
	}
	d := &f.secondToll.shoals.Lightship
	s.Phases = d.Phases
	if f.Marks[lightLens] == 2 {
		s.Phases = d.broad
	}
}
func (f *fieldSession) lightshipDrop(e *foeState, p *lootPile) {
	if e.ID == namesBar || e.ID == namesFlame {
		f.holdGuardDown(e, p)
		return
	}
	if e.ID == loftCollector {
		f.cutterDrop(p)
		return
	}
	if bit := saltWatchBit(e.ID); bit != 0 {
		f.Marks[saltWatch] &^= bit
		if f.Marks[saltWatch] == 0 {
			delete(f.Marks, saltWatch)
		}
		return
	}
	if bit := lightGuardBit(e.ID); bit != 0 {
		f.Marks[lightGuards] &^= bit
		if f.Marks[lightGuards] == 0 {
			delete(f.Marks, lightGuards)
		}
		return
	}
	if f.belayMark(belayFirst) != 0 {
		f.clearRigGuard(e.ID)
	}
	if e.ID != lightCaptain || f.Marks[lightActive] == 0 {
		return
	}
	d := &f.secondToll.shoals
	q := d.Jobs[16].Quest
	if !f.done(q.ID) && f.progress(q) == 1 {
		f.questItem(q.Event, 1)
		p.Items = append(p.Items, f.lootMaterial(d.Lightship.Prize, 2))
		if f.Marks[helmWatch] == watchFinal {
			f.Marks[watchWon] = 1
			delete(f.Marks, helmWatch)
		}
	}
	delete(f.Marks, lightActive)
}
