package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func (f *fieldSession) markLevy(e *foeState, phase fieldPhase, victim int) {
	if e.HelmCut && e.ID == lightCaptain && phase.Name == f.secondToll.shoals.Lightship.Phases[0].Name {
		w := f.secondToll.shoals.Lightship.Winch
		e.Stun = phase.Windup
		f.Progress.Message = w.Broken
		f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Kind: "technique", Label: w.Credit, StoppedCast: phase.Name})
		return
	}
	center := e.point
	warning := phase.Levy.Warning
	if phase.Levy.Aim != "self" {
		if phase.Levy.Aim == "leader" && f.Progress.HP[f.Leader] > 0 && f.mesh.clear(e.point, f.anchor()) {
			victim = f.Leader
		} else if phase.Levy.Aim == "mana" {
			for i := range f.Progress.Size {
				if f.Progress.HP[i] > 0 && f.Mana[i] > f.Mana[victim] && f.mesh.clear(e.point, f.Members[i]) {
					victim = i
				}
			}
		}
		center = f.Members[victim]
		warning = f.hero(f.Lineup[victim]).Name + " • " + warning
	}
	f.markCast(e, phase.Name, phase.Windup, phase.Radius, center)
	f.Progress.Message = warning
}

func (f *fieldSession) inLock() bool {
	a := f.anchor()
	return a.X > 150 && a.X < 310 && a.Z < -75
}
func (f *fieldSession) lockReady() bool {
	return f.Lock != nil || f.Marks["kill:boss"] > 0 || f.done(f.court.Dock.After)
}
func (f *fieldSession) wardAt(leg int) lockWard {
	return f.court.Dock.Wards[(leg+int(uint64(f.Seed)%3))%3]
}
func (f *fieldSession) lockDest() string {
	r := f.Lock
	if r == nil {
		return lift
	}
	switch r.Phase {
	case "assign", "report", "return":
		return dock
	case "steward":
		return steward
	case "done":
		return surface
	case "tow":
		if f.towBlocked() {
			return lockPrefix + "clinic_cross"
		}
		// Meet the barge from whichever end of the straight towpath the
		// party is on. A fixed midpoint can strand it between two stops.
		if f.anchor().dist(r.Barge) > 6 && f.anchor().dist(f.court.Dock.Base.point) < r.Barge.dist(f.court.Dock.Base.point) {
			return lockPrefix + "clinic"
		}
		return dock
	case "cross":
		return lockPrefix + f.wardAt(r.Leg).ID + "_cross"
	default:
		return lockPrefix + f.wardAt(r.Leg).ID
	}
}

type recruitOption struct {
	Hero  string `json:"hero"`
	Role  string `json:"role"`
	Class string `json:"class,omitempty"`
}

func (f *fieldSession) recruitOptions(roster []fieldHero) []recruitOption {
	var options []recruitOption
	for role, slot := range f.heroes[:3] {
		if f.roleIndex(role) >= 0 {
			continue
		}
		var pick *fieldHero
		for i := range roster {
			h := &roster[i]
			if h.Active || h.Role != slot.Role {
				continue
			}
			if h.Available {
				pick = h
				break
			}
			if pick == nil || h.Checkpoint != nil && (pick.Checkpoint == nil || f.Chapters[h.ID] > f.Chapters[pick.ID]) {
				pick = h
			}
		}
		if pick != nil {
			options = append(options, recruitOption{Hero: pick.ID, Role: pick.Role, Class: pick.ClassID})
		}
	}
	return options
}

type recruitPlan struct {
	hero, class, hint string
}

func (f *fieldSession) recruitmentHint() string {
	return f.recruitmentPlan().hint
}

func (f *fieldSession) vacancyClass(hero fieldHero) classCard {
	for _, c := range hero.Classes {
		if role := f.roleOrder(c.Role); role >= 0 && f.roleIndex(role) < 0 {
			return c
		}
	}
	return classCard{}
}

func (f *fieldSession) recruitmentPlan() recruitPlan {
	var roles []string
	for i, h := range f.heroes[:3] {
		if f.roleIndex(i) < 0 {
			roles = append(roles, h.Role)
		}
	}
	if len(roles) == 0 {
		return recruitPlan{}
	}
	missing := "Missing " + strings.Join(roles, " and ") + ". "
	var saved, fresh, alternative recruitPlan
	var reserve string
	for _, unlocked := range []bool{true, false} {
		for _, candidate := range f.heroes {
			if f.unlocked(candidate.ID) != unlocked {
				continue
			}
			h := f.hero(candidate.ID)
			if slices.Contains(f.Lineup[:f.Progress.Size], h.ID) {
				continue
			}
			if slices.Contains(roles, h.Role) {
				if unlocked {
					return recruitPlan{hero: h.ID, hint: missing + "At camp or an inn, select " + h.Name + " and choose Join party."}
				}
				if f.storyCheckpoint(h.ID) != nil {
					if saved.hero == "" || f.Chapters[h.ID] > f.Chapters[saved.hero] {
						saved = recruitPlan{hero: h.ID, hint: missing + "At camp or an inn, select " + h.Name + " and choose Resume story for " + h.Role + "."}
					}
				} else if fresh.hero == "" {
					fresh = recruitPlan{hero: h.ID, hint: missing + "At camp or an inn, finish " + h.Name + "’s story for " + h.Role + "."}
				}
				continue
			}
			if alternative.hero != "" {
				continue
			}
			if c := f.vacancyClass(h); c.ID != "" {
				action := "finish their story"
				if unlocked {
					action = "choose Join party"
					reserve = fmt.Sprintf("\nReserve · %s can fill %s as %s.", h.Name, c.Role, c.Title)
				}
				alternative = recruitPlan{hero: h.ID, class: c.ID, hint: missing + "At camp or an inn, set " + h.Name + " to " + c.Title + " and " + action + "."}
			}
		}
	}
	if saved.hero == "" {
		saved = fresh
	}
	if saved.hero == "" {
		return alternative
	}
	saved.hint += reserve
	return saved
}

func (f *fieldSession) lockOption(s fieldSite) (option, bool) {
	o := option{ID: s.ID, Label: s.Name}
	if s.ID == lift {
		o.Label = "Review rescue"
		if f.Lock != nil {
			o.Label = "Ride lift"
		}
		return o, !f.done(lockQuest) && f.lockReady() && (f.Lock == nil || f.Progress.Size == 3) && f.soloID() == "" && f.Contract == nil
	}
	if s.ID == steward && f.Lock != nil && f.Lock.Phase == "steward" {
		if defender := f.lockDefender(""); defender != nil {
			o.Label = "Defeat " + defender.Name + " before releasing the counterweight."
			return o, false
		}
		o.Label = "Release the counterweight"
		return o, true
	}
	if s.ID == lockPrefix+"foundry" && f.Lock != nil {
		o.Label = "Operate winch"
		if f.Lock.Phase == "winch" {
			if f.Lock.Plates > 0 {
				return o, false
			}
			o.Label = "Reassign crew"
		}
	}
	if s.ID == lockPrefix+"records" && f.lockStanding("paper") {
		return o, false
	}
	if s.ID == dock {
		o.Label = "Talk to " + s.Name
	}
	return o, f.Lock != nil && (s.ID == surface || s.ID == f.lockDest() || s.ID == dock)
}
func (f *fieldSession) wakeLock(id string) {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == lockGuard+id {
			e.disengage()
			e.Returning = false
			e.Status = ""
			e.Respawn = 0
			e.point = f.world.Patrols[i].point
			f.dirty = true
			return
		}
	}
}
func (f *fieldSession) lockStanding(prefix string) bool {
	return f.lockDefender(prefix) != nil
}

// Keep the counterweight prompt and the pinned journal on the same living
// defender. The steward may fall before either escort.
func (f *fieldSession) lockDefender(prefix string) *foeState {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP > 0 && strings.HasPrefix(e.ID, lockGuard+prefix) {
			return e
		}
	}
	return nil
}

func (f *fieldSession) pledgeCrew(id string, branch int) string {
	if f.done(lockQuest) {
		return ""
	}
	allies := f.court.Dock.Allies[id]
	if r := f.Lock; r != nil {
		if boat := slices.Index(r.Captains[:], id); boat >= 0 {
			return "Already sent  ·  " + allies[r.Choices[boat]][1]
		}
		if !slices.Contains(r.Captains[:], "") {
			return ""
		}
	}
	crew := allies[branch]
	return fmt.Sprintf("Rescue allies  ·  %s (%s)", crew[1], crew[0])
}

func (f *fieldSession) lockBranch(id string) int {
	for branch := range 2 {
		if f.Marks["pledge:"+id+":"+strconv.Itoa(branch)] > 0 {
			return branch
		}
	}
	return f.memoryBranch(id)
}

// An appropriate pledge eliminates a sentry. Completed town projects add
// one supply each. Store these results when the delegate leaves the table,
// so changing the roster at camp can't rewrite a rescue in progress.
func (f *fieldSession) lockAid(id string, w lockWard) (int, bool) {
	i := f.lockBranch(id)
	match := f.court.Dock.Allies[id][i][0] == w.Call
	n := 0
	if match {
		n++
	}
	if f.Recollections[id] < 0 {
		n++
	}
	if f.Marks["kept:"+id] > 0 {
		n++
	}
	s := f.story(id)
	if f.Marks["trial:"+s.stepID(2)] > 0 || f.Marks["trial:"+s.stepID(4)] > 0 {
		n++
	}
	if r := f.Fellows[id]; r != nil && r.Stage == len(s.Fellow.Paths[r.Path].Stops) {
		n++
	}
	return n, match
}

func (r *lockRun) backing() int {
	return r.Aid[0] + r.Aid[1] + r.Aid[2]
}

func (f *fieldSession) pilotOutlook() string {
	r := f.Lock
	var lines []string
	for leg := r.Leg + 1; leg < len(f.court.Dock.Wards); leg++ {
		call := f.wardAt(leg).Call
		var names []string
		for _, id := range f.Lineup[:f.Progress.Size] {
			if !slices.Contains(r.Captains[:r.Leg], id) && f.court.Dock.Allies[id][f.lockBranch(id)][0] == call {
				names = append(names, f.hero(id).Name)
			}
		}
		match := "No match in party"
		if len(names) > 0 {
			match = strings.Join(names, " or ")
		}
		lines = append(lines, fmt.Sprintf("Boat %d · %s · %s", leg+1, call, match))
	}
	return strings.Join(lines, "\n")
}

func (f *fieldSession) lockCard() *councilCard {
	r := f.Lock
	if f.meeting.liftOffer && r == nil && !f.inBattle() {
		gate := f.place(lift)
		if _, ok := f.lockOption(gate); !ok || !f.near(gate) {
			return nil
		}
		p := &f.court.Dock
		piece := f.questPiece(lockQuest, "")
		card := &councilCard{
			Quest: p.Name, Name: p.Captain, HeroID: f.Lineup[f.Leader], Clue: p.Request, Question: p.Mission,
			Errand:  &errandDetails{rewardArt: piece.rewardArt(), Status: "offer", Level: p.Level, Goal: len(p.Wards), XP: f.questXP(p.Level, p.XP), Gold: p.Gold, Item: f.economy.Rarities[p.Quality] + " " + piece.Name, Icon: piece.Icon, Quantity: 1},
			Replies: []answer{{ID: "lock:accept", Label: "Accept quest"}, {ID: "lock:decline", Label: "Not now"}},
		}
		card.Errand.Training = f.questTraining(p.Level, p.XP)
		card.Errand.Bonus = f.questGearFit(piece, "", p.Level)
		if f.Progress.Size < 3 {
			card.Errand.Work = f.recruitmentHint()
			card.Replies[0] = answer{ID: "lock:recruit", Label: "Track company banner"}
		}
		return card
	}
	if r == nil || !f.inLock() || f.inBattle() {
		return nil
	}
	p := f.court.Dock
	if r.Leg == 3 {
		if r.Phase != "return" || !f.near(f.place(dock)) {
			return nil
		}
		details := &errandDetails{Status: "ready", Level: p.Level, Goal: len(p.Wards), Count: r.Leg, XP: f.questXP(p.Level, p.XP), Gold: p.Gold}
		details.Training = f.questTraining(p.Level, p.XP)
		f.previewTurnIn(details, f.questPiece(lockQuest, ""), "", p.Quality)
		return &councilCard{
			Quest: p.Name, Name: p.Captain, HeroID: f.Lineup[f.Leader],
			Clue: p.Finish, Question: "Three crews home · Counterweight released",
			Errand:  details,
			Replies: []answer{{ID: "lock:claim", Label: "Complete quest"}},
		}
	}
	w := f.wardAt(r.Leg)
	c := &councilCard{Place: p.Name, HeroID: f.Lineup[f.Leader], Name: p.Captain, Clue: w.Offer, Replies: []answer{}}
	switch {
	case r.Phase == "assign" && f.near(f.place(dock)):
		c.Pilots = true
		c.Place = fmt.Sprintf("Boat %d of %d · %s", r.Leg+1, len(p.Wards), w.Name)
		c.Question = "Each hero leads once. " + w.Call + " bypasses one guard."
		if outlook := f.pilotOutlook(); outlook != "" {
			c.Question += "\n" + outlook
		}
		c.Response = fmt.Sprintf("Aid earned %d · At %d the Steward loses one escort. At %d he fights alone.", r.backing(), p.AidTargets.Hound, p.AidTargets.Scribe)
		for _, id := range f.Lineup[:f.Progress.Size] {
			if slices.Contains(r.Captains[:r.Leg], id) {
				continue
			}
			branch := f.lockBranch(id)
			aid, match := f.lockAid(id, w)
			ally := p.Allies[id][branch]
			guards := len(w.Wave)
			if match {
				guards--
			}
			gift := f.material(f.story(id).Chronicle.Choices[branch][2]).Name
			preview := fmt.Sprintf("%s · %s\n%d guards · +%d aid · %s ×%d", ally[1], ally[0], guards, aid, gift, aid+1)
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("lock:%d:%s", r.Leg, id), Label: f.hero(id).Name, Preview: preview})
		}
	case r.Phase == "land" && w.ID == "records" && f.near(f.place(lockPrefix+w.ID)) && !f.lockStanding("paper"):
		c.HeroID = r.Captains[r.Leg]
		c.Name = p.Clerk
		c.Clue = p.Clues[uint64(f.Seed)/5%3]
		c.Question = "Which boat carries the missing family?"
		c.Reward = "One family aboard"
		for i, b := range p.Boats {
			if r.Wrong&(1<<i) == 0 {
				c.Replies = append(c.Replies, answer{ID: "lock:boat:" + strconv.Itoa(i), Label: b})
			}
		}
		if r.Wrong != 0 {
			c.Clue = f.rollCallNote()
			c.Question = "Which remaining boat matches the clerk’s note?"
		}
	default:
		return nil
	}
	return c
}
func (f *fieldSession) lockReply(card *councilCard, action string) {
	r := f.Lock
	if card == nil || f.inBattle() || !slices.ContainsFunc(card.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	if r == nil {
		if !f.meeting.liftOffer || f.lockCard() == nil {
			return
		}
		f.meeting = questMeeting{}
		if action == "reply:lock:recruit" && f.Progress.Size < 3 {
			f.journalAction("pin:" + lockQuest)
			return
		}
		if action == "reply:lock:accept" && f.Progress.Size == 3 {
			f.Lock = &lockRun{Phase: "assign"}
			if f.Pinned != lockQuest {
				f.Lock.PreviousPin = f.Pinned
			}
			f.Pinned = lockQuest
			f.dirty = true
			f.Progress.Message = "Quest accepted • Ride the lift when ready."
		}
		return
	}
	if !f.inLock() {
		return
	}
	if r.Leg == 3 {
		if action != "reply:lock:claim" || r.Phase != "return" || !f.near(f.place(dock)) || f.done(lockQuest) {
			return
		}
		p := &f.court.Dock
		r.Phase = "done"
		f.questItem("done:"+lockQuest, 1)
		xp, training := f.awardQuestXP(p.Level, p.XP)
		f.Gold += p.Gold
		prize := f.questGear(lockQuest, "", p.Quality, p.Level)
		f.questReceipt(lockQuest, p.Name, xp, p.Gold, prize.Name, training, prize.ID)
		f.Progress.Message = fmt.Sprintf("%s • +%d XP • +%d gold • %s", p.Name, xp, p.Gold, prize.Name)
		if f.Pinned == lockQuest {
			f.Pinned = r.PreviousPin
		}
		next := p.Homecoming[0]
		card.Selected = lockQuest
		card.Solved = true
		card.Errand.Status = "done"
		card.Errand.Item = prize.Name
		card.Errand.GearID = prize.ID
		card.Errand.Work = fmt.Sprintf("Take the %s, then ask %s about “%s” (level %d).", p.Exit, f.place(next.NPC).Name, next.Name, next.Level)
		card.Replies = []answer{{ID: "track:" + next.ID, Label: "Track next quest"}}
		f.meeting = questMeeting{host: dock, selected: lockQuest, paid: card}
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: dock})
		return
	}
	w := f.wardAt(r.Leg)
	switch r.Phase {
	case "assign":
		id := strings.TrimPrefix(action, fmt.Sprintf("reply:lock:%d:", r.Leg))
		if !slices.Contains(f.Lineup[:f.Progress.Size], id) {
			return
		}
		aid, match := f.lockAid(id, w)
		r.Captains[r.Leg] = id
		r.Choices[r.Leg] = f.lockBranch(id)
		r.Aid[r.Leg] = aid
		for i := 0; i < 3; i++ {
			if i == 2 && match {
				break
			}
			f.wakeLock(w.ID + strconv.Itoa(i))
		}
		r.Phase = "cross"
		f.Progress.Message = f.court.Dock.Allies[id][r.Choices[r.Leg]][2]
	case "land":
		index, err := strconv.Atoi(strings.TrimPrefix(action, "reply:lock:boat:"))
		if err != nil {
			return
		}
		if index == int(uint64(f.Seed)/5%3) {
			f.landCrew()
		} else {
			r.Wrong |= 1 << index
			f.wakeLock("paper")
			f.Progress.Message = "A false call! An ink moth tears free."
		}
	}
	f.dirty = true
}
func (f *fieldSession) landCrew() {
	r := f.Lock
	r.Phase = "report"
	r.Plates = 0
	f.posts = nil
	f.Progress.Message = f.wardAt(r.Leg).Reward
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: lockPrefix + f.wardAt(r.Leg).ID})
	f.dirty = true
}
func (f *fieldSession) returnCrew() {
	r := f.Lock
	id := r.Captains[r.Leg]
	gift := f.story(id).Chronicle.Choices[r.Choices[r.Leg]][2]
	f.give(gift, 1+r.Aid[r.Leg])
	// Each returning boat carries fresh food and water for the next trip.
	for i := range f.Progress.Size {
		f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
		f.Mana[i] = 100
	}
	f.Progress.Message = fmt.Sprintf("Crew rested • %s • %s ×%d", f.hero(id).Name, f.material(gift).Name, 1+r.Aid[r.Leg])
	r.Leg++
	r.Phase = "assign"
	r.Wrong = 0
	if r.Leg == 3 {
		r.Phase = "steward"
		f.wakeLock("captain")
		targets := f.court.Dock.AidTargets
		if r.backing() < targets.Scribe {
			f.wakeLock("scribe")
		}
		if r.backing() < targets.Hound {
			f.wakeLock("hound")
		}
		f.Progress.Message += " • The chamber opens to the south."
	}
	f.dirty = true
}
func (f *fieldSession) visitLock(s fieldSite) {
	p := &f.court.Dock
	if o, ok := f.lockOption(s); !ok {
		if s.ID == steward && f.inLock() && f.Lock != nil && f.Lock.Phase == "steward" {
			f.Progress.Message = o.Label
		}
		return
	}
	if s.ID == lift {
		if f.Lock == nil {
			f.meeting = questMeeting{liftOffer: true}
			f.events = append(f.events, fieldEvent{Kind: "council", Target: lift})
			return
		}
		if f.Pinned != lockQuest {
			f.Lock.PreviousPin = f.Pinned
		}
		f.Pinned = lockQuest
		f.warp(p.Base.add(point{0, 4}))
		f.Progress.Message = p.Name + " • " + p.Table
		return
	}
	if !f.inLock() {
		return
	}
	r := f.Lock
	switch s.ID {
	case surface:
		f.returnToQuarry()
		if f.Pinned == lockQuest {
			f.Pinned = r.PreviousPin
		}
	case dock:
		switch r.Phase {
		case "assign", "return":
			f.events = append(f.events, fieldEvent{Kind: "council", Target: dock})
		case "report":
			f.returnCrew()
		case "tow":
			f.Progress.Message = f.towObjective()
		default:
			f.Progress.Message = f.place(f.lockDest()).Name
		}
	case steward:
		r.Phase = "return"
		f.Progress.Message = "Return to " + p.Captain + " at " + p.Table + "."
	default:
		if r.Leg >= 3 {
			return
		}
		w := f.wardAt(r.Leg)
		if r.Phase == "tow" {
			f.Progress.Message = f.towObjective()
			return
		}
		if r.Phase == "cross" {
			if f.lockStanding(w.ID) {
				f.Progress.Message = "Clear the lock watch."
				return
			}
			r.Phase = "land"
			f.Progress.Message = w.Task
		} else {
			switch w.ID {
			case "clinic":
				r.Phase = "tow"
				r.Barge = s.point
				f.wakeLock("tow")
			case "foundry":
				// The riggers lift fallen companions onto the platform.
				// No hero may be excluded from the three-person mechanism.
				for i := range f.Progress.Size {
					if f.Progress.HP[i] == 0 {
						f.Progress.HP[i] = 1
						f.Members[i] = f.anchor()
					}
				}
				r.Phase = "winch"
				for j, at := range f.lockPlates() {
					hero := f.Lineup[(f.Leader+1+j)%3]
					f.command(fieldOrder{Hero: hero, Mode: "guard", point: at})
				}
			case "records":
				if !f.lockStanding("paper") {
					f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
				}
			}
			f.Progress.Message = w.Detail
			if r.Phase == "winch" {
				f.Progress.Message = f.winchObjective()
			}
		}
	}
	f.dirty = true
}

func (f *fieldSession) lockPlates() []point {
	c := f.place(lockPrefix + "foundry").point
	return []point{c.add(point{-3.6, 1.7}), c.add(point{3.6, 1.7})}
}

func (f *fieldSession) towBlocked() bool {
	return f.Lock.Barge.dist(f.court.Dock.Base.point) < 1.1 && f.lockStanding("tow")
}

func (f *fieldSession) towObjective() string {
	if f.towBlocked() {
		return "Defeat " + f.lockDefender("tow").Name + " at " + f.wardAt(f.Lock.Leg).Cross
	}
	if f.anchor().dist(f.Lock.Barge) > 6 {
		return "Regroup at the barge"
	}
	if defender := f.lockDefender("tow"); defender != nil && f.inBattle() {
		return "Defeat " + defender.Name
	}
	if f.inBattle() {
		return "Protect the barge"
	}
	return "Escort the barge to Senn"
}

func (f *fieldSession) winchObjective() string {
	if !f.near(f.place(lockPrefix + "foundry")) {
		return "Return to the winch"
	}
	if f.Lock.Plates > 0 {
		return fmt.Sprintf("Hold the wheel  %.1f / 3 s", f.Lock.Plates)
	}
	for _, plate := range f.lockPlates() {
		posted := false
		for i := range f.Progress.Size {
			at, ok := f.posts[f.Lineup[i]]
			if i != f.Leader && f.Progress.HP[i] > 0 && ok && at.dist(plate) < 1.15 {
				posted = true
				break
			}
		}
		if !posted {
			return "Use winch to reassign crew"
		}
	}
	return "Stay at the wheel"
}

func (f *fieldSession) lockTick(dt float64) {
	r := f.Lock
	if r == nil || !f.inLock() || f.Progress.Size != 3 {
		return
	}
	switch r.Phase {
	case "tow":
		if f.inBattle() || r.Barge.dist(f.court.Dock.Base.point) >= 1.1 && f.anchor().dist(r.Barge) > 6 {
			return
		}
		base := f.court.Dock.Base.point
		// Leave the towline slack when the leader stops. The last few
		// metres float free once the leader reaches the dock itself.
		travel := dt * 4.8
		if distance := f.anchor().dist(base); distance > 2 {
			travel = min(travel, max(0, r.Barge.dist(base)-distance-2.1))
		}
		if travel > 0 {
			r.Barge = r.Barge.toward(base, travel)
		}
		if r.Barge.dist(base) < 1.1 && !f.lockStanding("tow") {
			f.landCrew()
		}
	case "winch":
		for _, p := range f.lockPlates() {
			held := false
			for i, a := range f.Members {
				held = held || f.Progress.HP[i] > 0 && p.dist(a) < 1.15
			}
			if !held {
				r.Plates = 0
				return
			}
		}
		if !f.near(f.place(lockPrefix + "foundry")) {
			r.Plates = 0
			return
		}
		r.Plates += dt
		if r.Plates >= 3 {
			f.landCrew()
		}
	}
}
