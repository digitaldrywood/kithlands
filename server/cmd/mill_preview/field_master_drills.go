package main

import (
	"fmt"
	"slices"
	"strings"
)

type masterDrill struct {
	Pulse                                     int
	Ground                                    fieldRect
	Reach, Seconds, Range                     float64
	Class, Skill, Name, Original, Description string
	Percent                                   int
	Quest                                     questDef
	Steps                                     []drillStep
}

type drillStep struct {
	Actor                                 *lessonActor
	Move, Prepare, Cue, Hold, Rest        string
	After, Seal                           float64
	ID, Site, Entry, Hint, Success, Retry string
	Verge, Speed, Window                  float64
}

type drillLesson struct {
	Name     string `json:"name"`
	Original string `json:"original"`
	Effect   string `json:"effect"`
	Level    int    `json:"level"`
	Trainer  string `json:"trainer"`
	Quest    string `json:"quest"`
	ID       string `json:"id"`
	Status   string `json:"status"`
	Guide    string `json:"guide"`
}

type drillChoice struct {
	Active   bool   `json:"active"`
	Name     string `json:"name"`
	Effect   string `json:"effect"`
	Chosen   bool   `json:"chosen"`
	Switch   string `json:"switch,omitempty"`
	Original string `json:"original"`
}

func (f *fieldSession) initMasterDrills(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var data struct {
		Drills  []*masterDrill
		Patrols []patrol
	}
	if err := f.loadLocalJobs(dir, "master_drills", "masterDrills", &data); err != nil {
		return err
	}
	f.drills = map[string]*masterDrill{}
	f.drillTargets = map[string]*masterDrill{}
	for _, d := range data.Drills {
		if d == nil {
			return fmt.Errorf("empty master drill")
		}
		q := d.Quest
		if d.Class == "bloom" && (d.Pulse <= 0 || d.Seconds < 1 || d.Seconds > 8 || d.Seconds != float64(int(d.Seconds))) {
			return fmt.Errorf("invalid pulse %q", q.ID)
		}
		if d.Class == "song" && (d.Seconds <= 3 || d.Percent >= 60) {
			return fmt.Errorf("invalid song %q", q.ID)
		}
		if d.Class == "chain" && d.Range <= f.tacticSkill("spark").Range {
			return fmt.Errorf("invalid arrow range for %q", q.ID)
		}
		if d.Class == "flame" && (d.Range <= 0 || d.Range >= f.tacticSkill("spark").Range) {
			return fmt.Errorf("invalid fire reach for %q", q.ID)
		}
		if d.Class == "leech" && (d.Ground.W <= 0 || d.Ground.D <= 0) {
			return fmt.Errorf("missing bridge bounds for %q", q.ID)
		}
		if d.Class == "" || f.drills[d.Class] != nil || q.ID == "" || q.Level != 20 || q.Goal != len(d.Steps) || q.Goal != 2 || q.XP <= 0 || q.Benefit == "" || d.Skill == "" || d.Name == "" || d.Original == "" || d.Description == "" || d.Percent <= 0 && d.Class != "chain" || (d.Class == "ward" || d.Class == "frost" || d.Class == "leech" || d.Class == "anchor") && (d.Percent >= 100 || d.Seconds <= 0) || f.place(q.NPC).Kind != "npc" || !slices.ContainsFunc(f.heroes, func(h fieldHero) bool { return slices.Contains(h.Paths, d.Class) }) {
			return fmt.Errorf("invalid master drill %q", q.ID)
		}
		if d.Class == "frost" {
			first, second := d.Steps[0], d.Steps[1]
			if slices.Contains([]string{first.Move, first.Cue, first.Hold, first.Prepare, second.Move, second.Cue, second.Hold, second.Prepare}, "") {
				return fmt.Errorf("invalid skate drill %q", q.ID)
			}
		}
		if d.Class == "chain" || d.Class == "flame" {
			first, second := d.Steps[0], d.Steps[1]
			if first.Window <= 0 || second.Window <= 0 || slices.Contains([]string{first.Cue, second.Cue, second.Move, second.Hold, second.Prepare}, "") {
				return fmt.Errorf("invalid ranged drill %q", q.ID)
			}
		}
		if d.Class == "leech" {
			first, second := d.Steps[0], d.Steps[1]
			if slices.Contains([]string{first.Move, first.Prepare, first.Cue, second.Move, second.Cue, second.Prepare, second.Hold}, "") {
				return fmt.Errorf("invalid bridge drill cues %q", q.ID)
			}
		}
		if d.Class == "ward" {
			first, second := d.Steps[0], d.Steps[1]
			if slices.Contains([]string{first.Move, first.Cue, second.Move, second.Prepare, second.Cue}, "") || second.Window <= 0 {
				return fmt.Errorf("invalid twin drill cues %q", q.ID)
			}
		}
		f.drills[d.Class] = d
		for _, step := range d.Steps {
			if d.Skill == "mend" && (step.Actor == nil || step.Actor.Name == "" || step.Actor.Role == "" || step.Actor.HP <= 0 || step.Actor.MaxHP <= step.Actor.HP || step.Window <= 0 || d.Percent >= 100) {
				return fmt.Errorf("missing rescue patient %q", step.ID)
			}
			if d.Class == "song" && (step.Verge <= 0 || step.Window <= 0) {
				return fmt.Errorf("invalid wagon %q", step.ID)
			}
			if d.Class == "anchor" {
				entry := f.place(step.Entry)
				if step.Speed <= 0 || step.Window < 0 || entry.ID == "" || entry.dist(f.place(step.Site).point) <= step.Window || !slices.ContainsFunc(data.Patrols, func(p patrol) bool { return p.ID == step.ID && p.point == entry.point }) {
					return fmt.Errorf("invalid escape route %q", step.ID)
				}
			}
			if f.drillTargets[step.ID] != nil || step.Retry == "" || step.Success == "" || step.Hint == "" || f.place(step.Site).ID == "" || !slices.ContainsFunc(data.Patrols, func(p patrol) bool { return p.ID == step.ID && p.Level == q.Level }) {
				return fmt.Errorf("invalid drill step %q", step.ID)
			}
			f.drillTargets[step.ID] = d
		}
	}
	return nil
}

func (f *fieldSession) masterDrill(id string) (*masterDrill, questDef) {
	if f.drills == nil || id == "" || !f.unlocked(id) || f.Initiate != "" || f.heroLevel(id) < 20 {
		return nil, questDef{}
	}
	d := f.drills[f.hero(id).ClassID]
	if d == nil {
		return nil, questDef{}
	}
	q := d.Quest
	q.ID += "_" + id
	q.Event = "drill:" + q.ID
	return d, q
}

func (f *fieldSession) drillInstruction(d *masterDrill, n int) string {
	step := d.Steps[n]
	hint := strings.ReplaceAll(step.Hint, "{skill}", f.ability(f.tacticSkill(d.Skill)).Name)
	if step.Rest != "" && f.Progress.HP[f.Leader]*5 < f.member(f.Progress, f.Leader).MaxHP*3 && !f.inBattle() {
		return step.Rest + " " + hint
	}
	return hint
}

func (f *fieldSession) drillBook(book []questDef) []questDef {
	if f.drills == nil || !f.ExplicitOffers || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return book
	}
	d, q := f.masterDrill(f.Lineup[f.Leader])
	if d == nil {
		return book
	}
	n := max(0, f.progress(q))
	if n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		s := d.Steps[n]
		q.To = s.Site
		if d.Class == "anchor" {
			if e := f.foe(s.ID); e == nil || !e.Chasing {
				q.To = s.Entry
			}
		}
		q.Objective = f.drillInstruction(d, n)
		if f.Marks[q.Event+":retry"] > 0 {
			q.Description += "\n" + s.Retry
		}
	}
	return append(book, q)
}

func (f *fieldSession) drillQuest(d *masterDrill) (questDef, int) {
	if f.homelandID() == "" {
		for i, id := range f.Lineup[:f.Progress.Size] {
			if f.Marks["accepted:"+d.Quest.ID+"_"+id] == 0 {
				continue
			}
			active, q := f.masterDrill(id)
			if active == d && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] >= 0 && f.Marks[q.Event] < q.Goal {
				return q, i
			}
		}
	}
	return questDef{}, -1
}

func (f *fieldSession) holdDrill(e *foeState) bool {
	d := f.drillTargets[e.ID]
	if d == nil {
		return false
	}
	q, actor := f.drillQuest(d)
	if actor < 0 || f.Marks[q.Event] > 0 && e.ID == d.Steps[0].ID || (d.Class != "cleave" && d.Class != "ward") && f.Marks[q.Event] == 0 && e.ID == d.Steps[1].ID {
		if e.HP > 0 || e.Chasing || e.Respawn > 0 {
			e.disengage()
			e.Returning = false
			e.HP, e.Respawn, e.Status = 0, 0, ""
		}
		return true
	}
	if e.HP <= 0 && e.Respawn == 0 {
		f.revivePatrol(e.ID)
	}
	return false
}

func (f *fieldSession) practiceStrike(skill string, e *foeState) {
	if e == nil {
		return
	}
	d := f.drillTargets[e.ID]
	if d == nil || skill != d.Skill && !(d.Class == "ward" && skill == "interrupt") {
		return
	}
	q, i := f.drillQuest(d)
	if i < 0 || i != f.Leader || f.Progress.HP[i] <= 0 {
		return
	}
	n := f.Marks[q.Event]
	step := d.Steps[n]
	if e.Drill == q.ID {
		return
	}
	if e.ID != step.ID {
		f.Progress.Message = step.Retry
		return
	}
	if skill == "interrupt" {
		if n == 0 && liveBlast(e) && e.Drill != q.ID {
			e.Drill = "dazed:" + q.ID
		}
		return
	}
	var pass bool
	switch d.Class {
	case "song":
		if !f.beat(e, q, step, n) {
			return
		}
		pass = true
	case "frost":
		if n == 0 && liveBlast(e) {
			pass = true
			e.endWindup()
			e.Timer = 1.5
		} else if n == 1 {
			pass = e.Drill == "slip:"+q.ID && e.Stun > 0 && f.Cooldowns[q.Event+":slip"] > 0
		}
	case "chain":
		far := e.dist(f.anchor()) >= step.Window
		if n == 0 {
			pass = far && !e.Chasing
		} else {
			pass = far && liveBlast(e) && !f.insideImpact(i, point{e.AOEX, e.AOEZ}, e.Radius)
			if pass {
				e.endWindup()
				e.Timer = 1.8
			}
		}
	case "flame":
		if n == 0 {
			pass = e.dist(f.place(step.Site).point) >= step.Window
		} else {
			pass = liveBlast(e) && e.dist(f.anchor()) <= step.Window
		}
	case "anchor":
		gap := e.dist(f.place(step.Site).point)
		pass = e.Chasing && gap > .5 && (step.Window == 0 || gap <= step.Window)
	case "leech":
		return
	case "ward":
		if n == 0 {
			pass = e.Drill == "dazed:"+q.ID && e.Stun > 0
		} else {
			pass = liveBlast(e) && e.Remaining <= step.Window+impactTolerance && f.insideImpact(i, point{e.AOEX, e.AOEZ}, e.Radius)
		}
	case "cleave":
		if n == 0 {
			partner := f.foe(d.Steps[1].ID)
			pass = e.X <= 0 && partner != nil && !partner.Chasing
		} else {
			pass = f.guarded(i)
		}
	}
	if pass {
		e.Drill = q.ID
		f.Progress.Message = step.Success
	} else if e.Drill == "" {
		f.Progress.Message = step.Retry
	}
}

func (f *fieldSession) drawingHound(e *foeState) bool {
	d := f.drillTargets[e.ID]
	if d == nil || d.Class != "flame" || d.Steps[0].ID != e.ID {
		return false
	}
	q, i := f.drillQuest(d)
	step := d.Steps[0]
	return i == f.Leader && i >= 0 && e.Drill != q.ID && e.dist(f.place(step.Site).point) < step.Window
}

func (f *fieldSession) rangedDrillCue(d *masterDrill, e *foeState, skills []fieldSkill) string {
	step := d.Steps[1]
	distance := e.dist(f.anchor())
	for j := range skills {
		skill := &skills[j]
		if skill.ID != d.Skill {
			continue
		}
		line := step.Cue
		switch {
		case f.CastID == skill.ID && f.CastTarget == e.ID && f.Casting.Remaining > 0:
			line = step.Hold
		case skill.Duration+skill.Remaining+combatStep > e.Remaining+impactTolerance:
			line = step.Prepare
		case d.Class == "flame" && distance > step.Window,
			d.Class == "chain" && (distance < step.Window || distance > skill.Range || f.insideImpact(f.Leader, point{e.AOEX, e.AOEZ}, e.Radius)):
			line = step.Move
		case skill.Reason != "":
			return skill.Reason
		default:
			skill.Counter = true
		}
		return strings.NewReplacer("{skill}", skill.Name, "{distance}", fmt.Sprintf("%.1f", distance)).Replace(line)
	}
	return ""
}

func (f *fieldSession) reservedDrillCast(e *foeState) bool {
	d := f.drillTargets[e.ID]
	if d == nil || d.Class != "frost" && d.Skill != "mend" {
		return false
	}
	q, i := f.drillQuest(d)
	return i >= 0 && i == f.Leader && f.Progress.HP[i] > 0 && e.Drill != q.ID && e.ID == d.Steps[f.Marks[q.Event]].ID
}

func (f *fieldSession) frostDrillCue(d *masterDrill, n int, e *foeState, skills []fieldSkill, remaining float64) string {
	step := d.Steps[n]
	if n == 1 && liveBlast(e) {
		for i := range f.Progress.Size {
			if f.insideImpact(i, point{e.AOEX, e.AOEZ}, e.Radius) {
				return step.Move
			}
		}
		return step.Hold
	}
	for j := range skills {
		skill := &skills[j]
		if skill.ID != d.Skill {
			continue
		}
		line := step.Cue
		switch {
		case f.CastID == skill.ID && f.CastTarget == e.ID && f.Casting.Remaining > 0:
			line = d.Steps[0].Hold
		case skill.Duration+skill.Remaining+combatStep > remaining+impactTolerance:
			line = step.Prepare
		case skill.Approach != "":
			line = d.Steps[0].Move
		case skill.Reason != "":
			return skill.Reason
		default:
			skill.Counter = true
		}
		return strings.ReplaceAll(line, "{skill}", skill.Name)
	}
	return ""
}

func (f *fieldSession) drillCounter(frame *fieldFrame) bool {
	d := f.drillTargets[frame.Target]
	if d == nil || d.Skill != "mend" && d.Skill != "spark" && d.Class != "ward" && d.Class != "leech" {
		return false
	}
	q, i := f.drillQuest(d)
	if i < 0 || i != f.Leader || f.Progress.HP[i] <= 0 {
		return false
	}
	n := f.Marks[q.Event]
	step := d.Steps[n]
	if frame.Target != step.ID {
		return false
	}
	e := f.foe(frame.Target)
	if e == nil || e.Drill == q.ID {
		return false
	}
	target := slices.IndexFunc(frame.Enemies, func(v fieldEnemy) bool { return v.ID == step.ID })
	if target < 0 {
		return false
	}
	if d.Skill == "mend" {
		return f.patientCounter(&frame.Enemies[target], frame.Skills)
	}
	if d.Class == "song" {
		frame.Enemies[target].DrillHint = f.songDrillCue(e, q, step, n, frame.Skills)
		return true
	}
	remaining := e.Remaining
	if !liveBlast(e) {
		if d.Class != "frost" || n != 1 || e.Drill != "slip:"+q.ID || e.Stun <= 0 || f.Cooldowns[q.Event+":slip"] <= 0 {
			return false
		}
		remaining = min(e.Stun, f.Cooldowns[q.Event+":slip"])
	}
	if remaining <= combatStep+impactTolerance {
		return true
	}
	switch d.Class {
	case "frost":
		frame.Enemies[target].DrillHint = f.frostDrillCue(d, n, e, frame.Skills, remaining)
		return true
	case "flame", "chain":
		if n != 1 {
			return false
		}
		frame.Enemies[target].DrillHint = f.rangedDrillCue(d, e, frame.Skills)
		return true
	case "leech":
		frame.Enemies[target].DrillHint = f.duskCue(d, n, q.ID, e, frame.Skills)
		return true
	}
	var strike, daze *fieldSkill
	for j := range frame.Skills {
		skill := &frame.Skills[j]
		switch skill.ID {
		case d.Skill:
			strike = skill
		case "interrupt":
			daze = skill
		}
	}
	if strike == nil || daze == nil {
		return false
	}
	counter := strike
	if n == 0 {
		counter = daze
	}
	var line string
	switch {
	case n == 1 && !f.insideImpact(i, point{e.AOEX, e.AOEZ}, e.Radius), n == 0 && strike.Approach != "":
		line = step.Move
	case counter.Reason != "":
		line = counter.Reason
	case n == 1 && e.Remaining > step.Window+impactTolerance:
		line = step.Prepare
	default:
		line = step.Cue
		counter.Counter = true
	}
	frame.Enemies[target].DrillHint = strings.NewReplacer("{skill}", strike.Name, "{window}", fmt.Sprint(step.Window)).Replace(line)
	return true
}

func (f *fieldSession) drillDefeat(e *foeState) bool {
	d := f.drillTargets[e.ID]
	if d == nil {
		return false
	}
	q, i := f.drillQuest(d)
	e.Respawn = 8
	if i < 0 {
		return true
	}
	n := f.Marks[q.Event]
	step := d.Steps[n]
	if step.ID != e.ID || e.Drill != q.ID || i != f.Leader || f.Progress.HP[i] <= 0 {
		f.Marks[q.Event+":retry"] = 1
		f.Progress.Message = step.Retry
	} else {
		delete(f.Marks, q.Event+":retry")
		f.questItem(q.Event, 1)
		if n+1 == q.Goal {
			f.Progress.Message = q.ReturnNote
		} else {
			f.Progress.Message = f.drillInstruction(d, n+1)
		}
	}
	f.dirty = true
	return true
}

func (f *fieldSession) masterLesson(id string) *drillLesson {
	if f.drills == nil || !f.ExplicitOffers || f.heroLevel(id) < 15 || !f.unlocked(id) {
		return nil
	}
	hero := f.hero(id)
	d := f.drills[hero.ClassID]
	if d == nil {
		return nil
	}
	q := d.Quest
	key := q.ID + "_" + id
	if f.done(key) {
		return nil
	}
	v := &drillLesson{Name: d.Name, Original: d.Original, Effect: d.Description, Level: q.Level, Trainer: f.place(q.NPC).Name, Quest: q.Name, ID: key}
	switch {
	case f.heroLevel(id) < q.Level:
		v.Status, v.Guide = "locked", "Train with "+v.Trainer+" in Hearthvale."
	case f.homelandID() != "" || f.Initiate != "":
		v.Status, v.Guide = "locked", "Return to Hearthvale after the homeland story."
	case id != f.Lineup[f.Leader]:
		v.Status, v.Guide = "lead", "Take control of "+hero.Name+" for this lesson."
	case f.Marks["accepted:"+key] == 0:
		v.Status, v.Guide = "offered", "Speak to "+v.Trainer+" in Hearthvale."
	case f.Marks["drill:"+key] >= q.Goal:
		v.Status, v.Guide = "ready", "Return to "+v.Trainer+" in Hearthvale."
	default:
		v.Status, v.Guide = "active", fmt.Sprintf("Journal · %s · %d/%d", q.Name, f.Marks["drill:"+key], q.Goal)
	}
	return v
}

func (f *fieldSession) learnedDrill(id string) *drillChoice {
	d, q := f.masterDrill(id)
	if d == nil || !f.done(q.ID) {
		return nil
	}
	v := &drillChoice{Name: d.Name, Effect: d.Description, Original: d.Original, Chosen: f.Marks[q.Event+":stance"] == 1}
	v.Active = v.Chosen && f.signatures() && slices.Contains(f.Lineup[:f.Progress.Size], id)
	if f.canSwap() && slices.Contains(f.Lineup[:f.Progress.Size], id) && !slices.Contains(f.Progress.HP[:f.Progress.Size], 0) {
		v.Switch = fmt.Sprintf("mastery:%s:stance:%s:%d", id, d.Class, f.Marks[q.Event+":revision"])
	}
	return v
}

func (f *fieldSession) switchDrill(id, action string) {
	v := f.learnedDrill(id)
	if v == nil || v.Switch == "" || v.Switch != "mastery:"+id+":"+action {
		return
	}
	_, q := f.masterDrill(id)
	f.questItem(q.Event+":revision", 1)
	if v.Chosen {
		delete(f.Marks, q.Event+":stance")
		f.Progress.Message = v.Original
	} else {
		f.Marks[q.Event+":stance"] = 1
		f.Progress.Message = v.Name + " • " + v.Effect
	}
	f.dirty = true
}

func (f *fieldSession) stance(i int, skill string) *masterDrill {
	if f.drills == nil || !f.signatures() || i < 0 || i >= f.Progress.Size {
		return nil
	}
	d, q := f.masterDrill(f.Lineup[i])
	if d == nil || d.Skill != skill || !f.done(q.ID) || f.Marks[q.Event+":stance"] != 1 {
		return nil
	}
	return d
}

func (f *fieldSession) strikeThreat(i, amount int, skill string) float64 {
	v := f.damageThreat(i, amount)
	if d := f.stance(i, skill); d != nil && d.Class == "cleave" {
		v *= 1 + float64(d.Percent)/100
	}
	return v
}

func (f *fieldSession) breakout(e *foeState, dt float64) bool {
	d := f.drillTargets[e.ID]
	if d == nil || d.Class != "anchor" {
		return false
	}
	q, i := f.drillQuest(d)
	if i < 0 || e.Drill == q.ID {
		return false
	}
	step := d.Steps[f.Marks[q.Event]]
	exit := f.place(step.Site).point
	if e.Bind > 0 {
		e.Status = "Rooted"
		return true
	}
	e.Status = "Running"
	e.point = f.mesh.approach(e.point, exit, step.Speed*dt)
	if e.dist(exit) <= .5 {
		f.Marks[q.Event+":retry"] = 1
		f.Progress.Message = step.Retry
		e.disengage()
		e.HP, e.Returning, e.Respawn, e.Status = 0, false, 8, ""
		if f.Target == e.ID {
			f.Target = ""
		}
		f.dirty = true
	}
	return true
}

func (f *fieldSession) describeDrill(d *masterDrill, e *foeState, v *focusReadout) {
	q, i := f.drillQuest(d)
	if i < 0 {
		return
	}
	n := f.Marks[q.Event]
	step := d.Steps[n]
	if step.ID != e.ID {
		return
	}
	if !f.HideObjective {
		v.Quest = &focusQuest{q.Name, n, q.Goal}
	}
	if !v.Clear || v.Distance > scoutRange {
		return
	}
	if e.Drill == q.ID {
		v.CampCue = step.Success
		return
	}
	if d.Class == "song" {
		_, _, v.CampCue = f.songSide(e, q, step, n)
		return
	}
	if d.Class == "frost" {
		if liveBlast(e) && n == 1 {
			v.CampCue = "Clear the ring together"
		} else if n == 1 && e.Stun > 0 && e.Drill == "slip:"+q.ID && f.Cooldowns[q.Event+":slip"] > 0 || n == 0 && liveBlast(e) {
			v.CampCue = "Strike now · " + f.ability(f.tacticSkill(d.Skill)).Name
		}
		return
	}
	if d.Class == "chain" {
		if n == 0 && e.Chasing {
			v.CampCue = step.Retry
		} else if n == 0 && v.Distance >= step.Window && v.Distance <= f.tacticSkill(d.Skill).Range {
			v.CampCue = strings.ReplaceAll(step.Cue, "{skill}", f.ability(f.tacticSkill(d.Skill)).Name)
		} else if n == 0 {
			v.CampCue = fmt.Sprintf("Open at %g–9 m · %.1f m", step.Window, v.Distance)
		} else if liveBlast(e) {
			v.CampCue = fmt.Sprintf("Leave ring · shoot at %g–9 m · %.1f m", step.Window, v.Distance)
		} else {
			v.CampCue = "Draw out Pack call"
		}
		return
	}
	if d.Class == "flame" {
		if n == 0 && e.dist(f.place(step.Site).point) >= step.Window {
			v.CampCue = strings.ReplaceAll(step.Cue, "{skill}", f.ability(f.tacticSkill(d.Skill)).Name)
		} else if n == 0 {
			v.CampCue = fmt.Sprintf("Draw west · %.1f / %g m from grain", e.dist(f.place(step.Site).point), step.Window)
		} else if liveBlast(e) {
			v.CampCue = fmt.Sprintf("Cast inside %g m · %.1f m away", step.Window, v.Distance)
		} else {
			v.CampCue = "Wait for Pitch pot"
		}
		return
	}
	if d.Class != "anchor" {
		return
	}
	gap := e.dist(f.place(step.Site).point)
	switch {
	case step.Window > 0 && gap > step.Window:
		v.CampCue = fmt.Sprintf("Follow · %.1f m to gate · Pin at %g m", gap, step.Window)
	case v.Distance <= f.tacticSkill(d.Skill).Range:
		skill := f.readinessAt(f.ability(f.tacticSkill(d.Skill)), e, false)
		switch {
		case skill.Remaining > 0:
			v.CampCue = fmt.Sprintf("%s in %.1f s · %.1f m to gate", skill.Name, skill.Remaining, gap)
		case skill.Reason != "":
			v.CampCue = skill.Reason
		default:
			v.CampCue = "Pin now · " + skill.Name
		}
	default:
		v.CampCue = fmt.Sprintf("Chase · %.1f m to gate", gap)
	}
}

func (f *fieldSession) sparkReach(i int) float64 {
	if d := f.stance(i, "spark"); d != nil && d.Range > 0 {
		return d.Range
	}
	return f.tacticSkill("spark").Range
}
