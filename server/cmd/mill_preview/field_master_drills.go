package main

import (
	"fmt"
	"slices"
	"strings"
)

type masterDrill struct {
	Ground                                    fieldRect
	Seconds                                   float64
	Class, Skill, Name, Original, Description string
	Percent                                   int
	Quest                                     questDef
	Steps                                     []drillStep
}

type drillStep struct {
	ID, Site, Hint, Success, Retry string
	Speed, Window                  float64
}

type drillChoice struct {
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
		if d.Class == "leech" && (d.Ground.W <= 0 || d.Ground.D <= 0) {
			return fmt.Errorf("missing bridge bounds for %q", q.ID)
		}
		if d.Class == "" || f.drills[d.Class] != nil || q.ID == "" || q.Level != 20 || q.Goal != len(d.Steps) || q.Goal != 2 || q.XP <= 0 || q.Benefit == "" || d.Skill == "" || d.Name == "" || d.Original == "" || d.Description == "" || d.Percent <= 0 || (d.Class == "ward" || d.Class == "leech" || d.Class == "anchor") && (d.Percent >= 100 || d.Seconds <= 0) || f.place(q.NPC).Kind != "npc" || !slices.ContainsFunc(f.heroes, func(h fieldHero) bool { return slices.Contains(h.Paths, d.Class) }) {
			return fmt.Errorf("invalid master drill %q", q.ID)
		}
		f.drills[d.Class] = d
		for _, step := range d.Steps {
			if d.Class == "anchor" && (step.Speed <= 0 || step.Window < 0) {
				return fmt.Errorf("invalid escape route %q", step.ID)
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
		q.Objective = strings.ReplaceAll(s.Hint, "{skill}", f.ability(f.tacticSkill(d.Skill)).Name)
		if f.Marks[q.Event+":retry"] > 0 {
			q.Description += "\n" + s.Retry
		}
	}
	return append(book, q)
}

func (f *fieldSession) drillQuest(d *masterDrill) (questDef, int) {
	if f.homelandID() == "" {
		for i, id := range f.Lineup[:f.Progress.Size] {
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
	if actor < 0 || f.Marks[q.Event] > 0 && e.ID == d.Steps[0].ID || (d.Class == "leech" || d.Class == "anchor") && f.Marks[q.Event] == 0 && e.ID == d.Steps[1].ID {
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
	case "anchor":
		gap := e.dist(f.place(step.Site).point)
		pass = e.Chasing && gap > .5 && (step.Window == 0 || gap <= step.Window)
	case "leech":
		return
	case "ward":
		if n == 0 {
			pass = e.Drill == "dazed:"+q.ID && e.Stun > 0
		} else {
			pass = liveBlast(e) && e.Remaining <= .7+impactTolerance && f.insideImpact(i, point{e.AOEX, e.AOEZ}, e.Radius)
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
			f.Progress.Message = strings.ReplaceAll(d.Steps[n+1].Hint, "{skill}", f.ability(f.tacticSkill(d.Skill)).Name)
		}
	}
	f.dirty = true
	return true
}

func (f *fieldSession) learnedDrill(id string) *drillChoice {
	d, q := f.masterDrill(id)
	if d == nil || !f.done(q.ID) {
		return nil
	}
	v := &drillChoice{Name: d.Name, Effect: d.Description, Original: d.Original, Chosen: f.Marks[q.Event+":stance"] == 1}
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
	if d.Class != "anchor" {
		return
	}
	gap := e.dist(f.place(step.Site).point)
	switch {
	case step.Window > 0 && gap > step.Window:
		v.CampCue = fmt.Sprintf("Follow · %.1f m to gate · Pin at %g m", gap, step.Window)
	case v.Distance <= f.tacticSkill(d.Skill).Range:
		v.CampCue = "Pin now · " + f.ability(f.tacticSkill(d.Skill)).Name
	default:
		v.CampCue = fmt.Sprintf("Chase · %.1f m to gate", gap)
	}
}
