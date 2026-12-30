package main

import (
	"fmt"
	"slices"
)

const bellQuest = "bell_diver"

type bellCrew struct {
	Answer, Ready, Coda string
	Delay               float64
}

type bellRoute struct {
	Crew                                                    bellCrew
	phase                                                   string
	Name, Bell, Watch, Warning, Aim, Cast, Material, Supply string
	Windup, Radius                                          float64
}
type verseRoom struct{ Site, Guard, Name string }
type bellRiddle struct {
	Clue   string
	Answer int
}
type bellPlan struct {
	GuardReach, EchoDelay   float64
	Echo                    string
	Name, Host, Offer, Boss string
	Chart, Lift             fieldSite
	Routes                  []bellRoute
	Verses                  []verseRoom
	Riddles                 []bellRiddle
	Notes                   []string
	Level, XP, Gold, Bonus  int
}

// Permanent bells, chests and quest flags stay untouched. Only these
// objectives roll over. A detour or recall leaves the current run intact.
type bellRun struct {
	Route, Verse, Riddle int
	Found                [2]bool
	Tuned, Quiet, Ready  bool
	TrackBonus           bool `json:",omitempty"`
	RetrySentry          bool `json:",omitempty"`
}

func (f *fieldSession) checkBells() error {
	p := &f.reprise
	if p.EchoDelay <= 0 || p.Echo == "" || p.GuardReach < 7 || p.Name == "" || p.Host == "" || p.Offer == "" || p.Chart.ID == "" || p.Lift.ID == "" || f.foe(p.Boss) == nil || len(p.Routes) != 2 || len(p.Verses) != 2 || len(p.Notes) != 3 || len(p.Riddles) < 3 || min(p.Level, p.Gold, p.XP, p.Bonus) < 1 {
		return fmt.Errorf("invalid vault replay")
	}
	for _, phase := range f.rules.Foes[f.foe(p.Boss).Kind].Phases {
		if phase.Bell != "" && !slices.ContainsFunc(p.Routes, func(w bellRoute) bool { return w.Bell == phase.Bell }) {
			return fmt.Errorf("unknown bell for %q", phase.Name)
		}
	}
	for i, w := range p.Routes {
		for _, phase := range f.rules.Foes[f.foe(p.Boss).Kind].Phases {
			if phase.Bell == w.Bell {
				p.Routes[i].phase = phase.Name
			}
		}
		if p.Routes[i].phase == "" || w.Crew.Answer == "" || w.Crew.Ready == "" || w.Crew.Coda == "" || w.Crew.Delay <= 0 || w.Crew.Delay > 1 {
			return fmt.Errorf("invalid crew signal %q", w.Bell)
		}
		if w.Name == "" || w.Warning == "" || w.Cast == "" || w.Radius <= 0 || w.Windup <= 0 || (w.Aim != "self" && w.Aim != "far") || f.place(w.Bell).Kind != "sigil" || f.foe(w.Watch) == nil || f.material(w.Material).ID == "" || f.material(w.Supply).ID == "" {
			return fmt.Errorf("invalid bell route %s", w.Name)
		}
	}
	for _, v := range p.Verses {
		if v.Name == "" || f.place(v.Site).Kind != "chest" || f.foe(v.Guard) == nil {
			return fmt.Errorf("unknown verse room %s", v.Name)
		}
	}
	for _, r := range p.Riddles {
		if r.Clue == "" || r.Answer < 0 || r.Answer >= len(p.Notes) {
			return fmt.Errorf("invalid bell puzzle")
		}
	}
	return nil
}

func (f *fieldSession) validBells(s *expedition) bool {
	if s.Replays < 0 {
		return false
	}
	r := s.Replay
	return r == nil || (r.Route >= 0 && r.Route < len(f.reprise.Routes) && r.Verse >= 0 && r.Verse < len(f.reprise.Verses) && r.Riddle >= 0 && r.Riddle < len(f.reprise.Riddles) && (!r.Tuned || r.Found[r.Verse]) && (!r.Ready || r.Tuned))
}

func (f *fieldSession) unplayedBell(id string) bool {
	return f.Marks["inspect:"+id] > 0 || f.Marks["visit:"+id] == 0
}

func (f *fieldSession) nextVaultBell() string {
	first := ""
	for _, route := range f.reprise.Routes {
		if !f.unplayedBell(route.Bell) {
			continue
		}
		if f.Marks["bell-route:"+route.Bell] > 0 {
			return route.Bell
		}
		if first == "" {
			first = route.Bell
		}
	}
	return first
}

func (f *fieldSession) bellChoices() []fieldOption {
	if !f.done("mine") || f.Marks["accepted:bells"] == 0 || f.done("bells") || f.homelandID() != "" || f.anchor().X > 285 {
		return nil
	}
	var choices []fieldOption
	for _, w := range f.reprise.Routes {
		if !f.unplayedBell(w.Bell) || f.Marks["signal:"+w.Bell] != 0 {
			return nil
		}
		id := "bell:track:" + w.Bell
		if f.Marks["bell-route:"+w.Bell] > 0 {
			id = ""
		}
		choices = append(choices, fieldOption{ID: id, Label: w.signalLabel()})
	}
	return choices
}

func (f *fieldSession) verseChoices() []fieldOption {
	r, p := f.Replay, &f.reprise
	if r == nil || r.Tuned || r.Found[1-r.Verse] || !f.inBellRun() {
		return nil
	}
	main := p.Verses[r.Verse].Name + " · Required verse"
	if r.Found[r.Verse] {
		main = p.Routes[r.Route].Name + " bell"
	}
	other := p.Verses[1-r.Verse]
	choices := []fieldOption{{Label: main}, {Label: fmt.Sprintf("%s · Bonus %dg", other.Name, p.Bonus)}}
	for i := range choices {
		if (i == 1) != r.TrackBonus {
			choices[i].ID = fmt.Sprintf("bell:track:verse:%d:%d", f.Replays, i)
		}
	}
	return choices
}

func (f *fieldSession) trackBell(action string) {
	for i, option := range f.verseChoices() {
		if option.ID != "" && option.ID == action {
			f.Replay.TrackBonus = i == 1
			f.HideObjective = false
			f.Progress.Message = "Tracking " + option.Label
			f.dirty = true
			return
		}
	}
	for i, option := range f.bellChoices() {
		if option.ID != action {
			continue
		}
		f.journalAction("pin:bells")
		for _, w := range f.reprise.Routes {
			delete(f.Marks, "bell-route:"+w.Bell)
		}
		route := f.reprise.Routes[i]
		f.Marks["bell-route:"+route.Bell] = 1
		f.Progress.Message = "Tracking " + f.place(route.Bell).Name
		f.dirty = true
		return
	}
}

func (w bellRoute) signalLabel() string {
	return fmt.Sprintf("%s · %s +%.1fs", w.Name, w.phase, w.Crew.Delay)
}

func (f *fieldSession) answerBell(id string) string {
	if f.Marks["accepted:bells"] == 0 || f.done("bells") {
		return ""
	}
	for _, route := range f.reprise.Routes {
		if f.Marks["signal:"+route.Bell] > 0 {
			return ""
		}
	}
	for _, route := range f.reprise.Routes {
		if route.Bell == id {
			for _, w := range f.reprise.Routes {
				delete(f.Marks, "bell-route:"+w.Bell)
			}
			f.questItem("signal:"+id, 1)
			return route.Crew.Answer
		}
	}
	return ""
}

func (f *fieldSession) crewSignal() string {
	for _, route := range f.reprise.Routes {
		if f.Marks["signal:"+route.Bell] > 0 {
			return route.Crew.Answer
		}
	}
	text := "Choose the first bell, ring both, then return to " + f.place("shaft").Name + " for extra warning against the Queen."
	for _, w := range f.reprise.Routes {
		text += "\n" + w.signalLabel()
	}
	return text
}

func (f *fieldSession) crewReturn() string {
	if benefit := f.crewBenefit(); benefit != "" {
		return "Return to " + f.place("shaft").Name + " • " + benefit
	}
	return ""
}

func (f *fieldSession) crewBenefit() string {
	if f.Marks["accepted:bells"] == 0 || f.done("bells") || f.done("queen") || f.nextVaultBell() != "" {
		return ""
	}
	for _, w := range f.reprise.Routes {
		if f.Marks["signal:"+w.Bell] > 0 {
			return fmt.Sprintf("%s warning • %s +%.1fs", w.Name, w.phase, w.Crew.Delay)
		}
	}
	return ""
}

func (f *fieldSession) crewWatching(w bellRoute) bool {
	return f.done("bells") && f.Marks["signal:"+w.Bell] > 0 && !f.done("queen") && (f.Replay == nil || !f.Replay.Tuned || f.Replay.Ready)
}

func (f *fieldSession) bellLessons() string {
	boss := f.foe(f.reprise.Boss)
	if boss == nil {
		return ""
	}
	text := ""
	for _, phase := range f.combatSpec(boss.fieldEnemy).Phases {
		for _, route := range f.reprise.Routes {
			if phase.Bell == route.Bell && f.Marks["visit:"+route.Bell] > 0 {
				text += "\n\n" + route.Name + " · " + phase.Name + "\n" + route.Warning
				if f.crewWatching(route) {
					text += fmt.Sprintf(" Crew signal · +%.1fs to dodge.", route.Crew.Delay)
				}
			}
		}
	}
	return text
}

func (f *fieldSession) bellReady() bool {
	return f.Replay != nil || f.Replays > 0 || f.Marks["bells"] >= 2 && (f.done("queen") || f.Marks["kill:boss"] > 0)
}

// Each route alternates which treasure wing carries the required verse.
// Persist the selected room and puzzle so retries and saves keep the clues.
func (f *fieldSession) nextBell(route int) bellRun {
	seed := uint64(f.Seed) + uint64(f.Replays)
	return bellRun{Route: route, Verse: int(seed%2) ^ route, Riddle: int((uint64(f.Seed>>2) + uint64(f.Replays) + uint64(route)*2) % uint64(len(f.reprise.Riddles)))}
}

func (f *fieldSession) bellReward(w bellRoute) string {
	return fmt.Sprintf("%s + 2 %s", f.material(w.Material).Name, f.material(w.Supply).Name)
}

func (f *fieldSession) bellCard() *councilCard {
	if !f.bellReady() || !f.beyondGateway(f.anchor()) || f.anchor().X < 190 || f.anchor().X > 285 {
		return nil
	}
	p, r := &f.reprise, f.Replay
	chart := f.near(p.Chart)
	if !chart && (r == nil || !r.Found[r.Verse] || !r.Quiet || r.Tuned || !f.near(f.place(p.Routes[r.Route].Bell))) {
		return nil
	}
	c := &councilCard{Backdrop: "vault", Approach: true, Name: p.Host, Place: p.Name, HeroID: f.Lineup[f.Leader], Clue: p.Offer}
	if r == nil {
		c.Question = fmt.Sprintf("Level %d · Which contract will you take?", p.Level)
		c.Reward = fmt.Sprintf("%s\nBoth verses add %dg", f.bellTask().Reward, p.Bonus)
		for i, w := range p.Routes {
			room := p.Verses[f.nextBell(i).Verse]
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("bell:%d:route:%d", f.Replays, i), Label: "Accept " + w.Name + " · " + room.Name, Preview: w.Warning + "\nReward · " + f.bellReward(w)})
		}
		return c
	}
	w := p.Routes[r.Route]
	c.Reward = f.bellTask().Reward
	if chart && r.Ready {
		c.Clue = "The choir is silent again. I’ll record your verses in the ledger."
		c.Question = w.Name + " · Belfry Queen defeated"
		c.Replies = []answer{{ID: fmt.Sprintf("bell:%d:claim", f.Replays), Label: "Complete quest"}}
		return c
	}
	if chart {
		c.Solved = true
		c.Response = f.bellTask().Objective
		c.Question = w.Name + " · " + w.Warning
		return c
	}
	c.Clue = p.Riddles[r.Riddle].Clue
	c.Question = "Strike the missing note on the " + w.Name + " bell."
	c.Response = "A false note wakes the sentry."
	if !r.Found[1-r.Verse] {
		c.Response += fmt.Sprintf("\nTuning now costs you %dg and the choir’s help. Defeat the %s guard first.", p.Bonus, p.Verses[1-r.Verse].Name)
	} else {
		c.Response += "\n" + p.Echo
	}
	for i, n := range p.Notes {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("bell:%d:note:%d", f.Replays, i), Label: n})
	}
	return c
}

func (f *fieldSession) bellReply(c *councilCard, action string) {
	if c.Name != f.reprise.Host {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	p, r := &f.reprise, f.Replay
	if r != nil && r.Ready {
		if !f.near(p.Chart) || action != fmt.Sprintf("reply:bell:%d:claim", f.Replays) {
			return
		}
		f.claimBell()
	} else if r == nil {
		run := f.nextBell(i)
		f.Replay = &run
		for _, v := range p.Verses {
			f.revivePatrol(v.Guard)
		}
		f.revivePatrol(p.Routes[i].Watch)
		f.Progress.Message = f.bellTask().Objective
	} else {
		w := p.Routes[r.Route]
		if i != p.Riddles[r.Riddle].Answer {
			r.Quiet = false
			r.RetrySentry = true
			f.revivePatrol(w.Watch)
			f.Progress.Message = "False note! Defeat the sentry and try again."
		} else {
			r.Tuned = true
			r.TrackBonus = false
			f.revivePatrol(p.Boss)
			f.Progress.Message = w.Warning
		}
	}
	f.dirty = true
}

func (f *fieldSession) revivePatrol(id string) {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != id {
			continue
		}
		e.disengage()
		e.Returning = false
		e.Status = ""
		e.Respawn = 0
		e.point = f.world.Patrols[i].point
		return
	}
}

func (f *fieldSession) bellLiftLabel() (string, bool) {
	if f.roomLoot(f.reprise.Lift) {
		return "Lift · Loot remains", true
	}
	return f.reprise.Lift.Name, false
}

func (f *fieldSession) bellLiftReady() bool {
	if f.Replay != nil {
		return f.Replay.Ready
	}
	return f.Replays > 0
}

func (f *fieldSession) bellSite(s fieldSite) bool {
	p, r := &f.reprise, f.Replay
	switch {
	case s.ID == p.Lift.ID:
		if f.bellLiftReady() {
			f.warp(p.Chart.point)
			f.Progress.Message = p.Name
		}
		return true
	case s.ID == p.Chart.ID:
		if !f.bellReady() {
			f.Progress.Message = "Defeat the Belfry Queen to read this ledger."
			return true
		}
	case r != nil && !r.Tuned && s.ID == p.Routes[r.Route].Bell:
		if !r.Found[r.Verse] || !r.Quiet {
			f.Progress.Message = f.bellTask().Objective
			return true
		}
	default:
		return false
	}
	f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
	return true
}

func (f *fieldSession) clearBellRetry(id string) bool {
	r := f.Replay
	if r == nil || !r.RetrySentry || r.Tuned || id != f.reprise.Routes[r.Route].Watch {
		return false
	}
	r.RetrySentry = false
	f.bellKill(id)
	f.Progress.Message = "Sentry defeated. Try the bell again."
	f.dirty = true
	return true
}

func (f *fieldSession) bellKill(id string) {
	r, p := f.Replay, &f.reprise
	if r == nil {
		return
	}
	if !r.Tuned {
		if id == p.Routes[r.Route].Watch {
			r.Quiet = true
		}
		for i, v := range p.Verses {
			if id == v.Guard && !r.Found[i] {
				r.Found[i] = true
				if i != r.Verse {
					r.TrackBonus = false
				}
				if !f.HideObjective {
					f.Progress.Message += " • " + v.Name + " verse · " + f.bellTask().Objective
				}
			}
		}
		return
	}
	if id != p.Boss || r.Ready {
		return
	}
	r.Ready = true
	f.dirty = true
	if !f.HideObjective {
		f.Progress.Message += " • " + f.bellTask().Objective + " · " + p.Lift.Name
	}
}

func (f *fieldSession) bellGold() int {
	if r := f.Replay; r != nil && r.Found[1-r.Verse] {
		return f.reprise.Gold + f.reprise.Bonus
	}
	return f.reprise.Gold
}

func (f *fieldSession) claimBell() {
	r, p := f.Replay, &f.reprise
	w := p.Routes[r.Route]
	gold := f.bellGold()
	f.Replay = nil
	f.Replays++
	xp, training := f.awardQuestXP(p.Level, p.XP)
	f.Gold += gold
	f.give(w.Material, 1)
	f.give(w.Supply, 2)
	f.receipt(p.Name+" · "+w.Name, xp, gold, f.bellReward(w), training)
	f.Progress.Message = fmt.Sprintf("%s · %dg · %s", w.Name, gold, f.bellReward(w))
}

// The first peal changes with the contract. The remaining phase attacks,
// health thresholds and all existing rare quarry rewards remain in place.
func (f *fieldSession) bellAttack(e *foeState) bool {
	r := f.Replay
	if r == nil || !r.Tuned || r.Ready || e.ID != f.reprise.Boss || e.Hits != 0 {
		return false
	}
	w := f.reprise.Routes[r.Route]
	e.Hits = 2
	if r.Found[0] && r.Found[1] {
		w.Windup += f.reprise.EchoDelay
		w.Warning += fmt.Sprintf(" · Choir +%.1fs", f.reprise.EchoDelay)
	}
	f.markPeal(e, w, w.Cast, w.Windup, w.Radius)
	return true
}

func (f *fieldSession) markPeal(e *foeState, w bellRoute, cast string, windup, radius float64) {
	center := e.point
	warning := w.Warning
	if w.Aim == "far" {
		for i := range f.Progress.Size {
			m := f.Members[i]
			if f.Progress.HP[i] > 0 && e.dist(m) > e.dist(center) && f.mesh.clear(e.point, m) {
				center = m
				warning = f.hero(f.Lineup[i]).Name + " • " + w.Warning
			}
		}
	}
	if cast == w.phase && f.crewWatching(w) {
		windup += w.Crew.Delay
		warning = w.Name + " signal • " + warning
	}
	f.markCast(e, cast, windup, radius, center)
	f.Progress.Message = warning
}

func (f *fieldSession) bellTask() journalEntry {
	p, r := &f.reprise, f.Replay
	q := journalEntry{Offer: r == nil, Region: f.place("gateway").Name, Level: p.Level, ID: bellQuest, Name: p.Name, Description: p.Offer, Progress: fmt.Sprintf("Clears · %d", f.Replays), Objective: p.Chart.Name}
	loot := ""
	dest := p.Chart
	if r != nil {
		w := p.Routes[r.Route]
		q.Name += " · " + w.Name
		loot = f.bellReward(w)
		q.Objective = "Defeat the guard at " + p.Verses[r.Verse].Name
		dest = f.place(p.Verses[r.Verse].Site)
		dest.Name = p.Verses[r.Verse].Name + " guard"
		q.Progress = "0 / 3"
		if r.Found[r.Verse] {
			q.Objective = "Solve the " + w.Name + " bell"
			if !r.Quiet {
				q.Objective = "Defeat the " + w.Name + " sentry"
			}
			dest = f.place(w.Bell)
			q.Progress = "1 / 3"
		}
		if r.Found[1-r.Verse] {
			q.Description = fmt.Sprintf("%s verse found · The reward includes %dg extra.", p.Verses[1-r.Verse].Name, p.Bonus)
		} else if !r.Tuned {
			other := p.Verses[1-r.Verse]
			q.RouteChoices = f.verseChoices()
			q.Description = fmt.Sprintf("Optional · Defeat the %s guard before tuning for %dg and a slower first peal.", other.Name, p.Bonus)
			if r.TrackBonus {
				q.Description = "Next · " + q.Objective
				q.Objective = "Bonus · Defeat the guard at " + other.Name
				dest = f.place(other.Site)
				dest.Name = other.Name + " guard"
			}
		}
		if r.Ready {
			q.Ready = true
			q.TurnIn = p.Host
			q.Progress = "3 / 3"
			q.Objective = "Return to " + p.Host
			q.Description = "The Queen is silent. Record your verses at the ledger in the Sluice."
			dest = p.Chart
		} else if r.Tuned {
			q.Progress = "2 / 3"
			q.Description = w.Warning
			if r.Found[0] && r.Found[1] {
				q.Description += fmt.Sprintf("\n%s (+%.1fs)", p.Echo, p.EchoDelay)
			}
			q.Objective = "Defeat the Belfry Queen"
			dest = f.place("vault_seal")
		}
	}
	q.Reward = f.journalPrize(p.Level, p.XP, f.bellGold(), loot)
	a := f.anchor()
	switch {
	case a.X >= 285 && a.X < 310 && a.Z > -75:
		if r != nil && r.Tuned && !r.Ready {
			return q
		}
		if f.bellLiftReady() {
			dest = p.Lift
			var unclaimed bool
			dest.Name, unclaimed = f.bellLiftLabel()
			if unclaimed {
				q.Objective = "Loot remains · " + q.Objective
			}
		} else {
			dest = f.place("vault_return")
		}
	case !f.beyondGateway(a) || a.X < 190 || a.X > 310 || a.Z < -75:
		dest = f.place("gateway")
		if f.homelandID() != "" || f.beyondGateway(a) {
			q.Label = "Available in the Vale"
			return q
		}
	}
	q.Label = dest.Name
	q.Action = "use:" + dest.ID
	return q
}

func (f *fieldSession) bellFrame(v *fieldFrame) {
	if !f.bellReady() {
		return
	}
	q := f.bellTask()
	if f.inBellRun() {
		q.Local = true
		v.Quests = slices.Insert(v.Quests, 0, q)
	} else {
		v.Quests = append(v.Quests, q)
	}
}

func (f *fieldSession) inBellRun() bool {
	return f.Replay != nil && f.beyondGateway(f.anchor()) && f.anchor().X >= 190 && f.anchor().X < 310 && !f.inLock()
}

// An interaction stops up to 1.9m from a bell or chest. The guard can
// patrol two metres past room centre in the opposite direction. Cover
// both approaches to the objective without waking neighbouring rooms.
func (f *fieldSession) bellGuard(id string) bool {
	r := f.Replay
	if r == nil || r.Tuned {
		return false
	}
	p := &f.reprise
	if !r.Quiet && id == p.Routes[r.Route].Watch {
		return true
	}
	for i, v := range p.Verses {
		if !r.Found[i] && id == v.Guard {
			return true
		}
	}
	return false
}
