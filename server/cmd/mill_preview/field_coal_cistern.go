package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	cisternBoss   = "choir_siphon"
	cisternQuest  = "coal_cistern"
	cisternAwake  = "cistern:awake"
	cisternVents  = "cistern:vents"
	cisternSupply = "cistern:parcels"
	cisternUntil  = "cistern:until"
)

type cisternLoad struct {
	Order, End, Item string
	Price            int
}

type ashCistern struct {
	Ladder                                                       cisternLadder
	Quest                                                        questDef
	Steps                                                        []jobPrompt
	Loads                                                        []cisternLoad
	Phases                                                       []fieldPhase
	Radius, Pull, Stun                                           float64
	Crack, Repair                                                int
	Reverse, Signal, Hit, Miss, Danger, Reopen, Gift, Sale, Need string
}

type cisternView struct {
	Ladder    bool    `json:"ladder"`
	Cue       string  `json:"cue"`
	Progress  int     `json:"progress"`
	Roof      int     `json:"roof"`
	Remaining float64 `json:"remaining"`
	Duration  float64 `json:"duration"`
	Radius    float64 `json:"radius"`
	Occupied  bool    `json:"occupied"`
	Vents     int     `json:"vents"`
	Paid      bool    `json:"paid"`
}

func (f *fieldSession) initCistern(dir string) error {
	if len(f.rules.Levels) < 19 {
		return nil
	}
	var data struct{ Cistern ashCistern }
	if err := f.loadLocalJobs(dir, "coal_cistern", "ashcistern", &data); err != nil {
		return err
	}
	d := &data.Cistern
	q := &d.Quest
	if q.ID != cisternQuest || q.Level != 19 || q.XP <= 0 || q.Gold <= 0 || q.NPC != "choir_pell" || len(d.Steps) != 4 || len(d.Steps[3].Choices) != 2 || len(d.Loads) != 2 || len(d.Phases) != 1 || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Reverse, d.Signal, d.Hit, d.Miss, d.Danger, d.Reopen, d.Gift, d.Sale, d.Need}, "") {
		return fmt.Errorf("incomplete Ash Cistern")
	}
	p := d.Phases[0]
	if p.Threshold != 100 || p.Name == "" || p.Name == d.Reverse || p.Levy.Warning == "" || p.Levy.Aim != "leader" || p.Frequency <= 0 || p.Interval <= 0 || p.Windup <= 0 || p.Radius <= 0 || p.Impact <= 0 || d.Pull <= 0 || d.Stun <= 0 || d.Repair <= 0 || d.Crack <= d.Repair || d.Crack >= 100 || d.Radius <= 0 {
		return fmt.Errorf("invalid cistern cycle")
	}
	q.After, q.Goal, q.Event = "coal_roof", len(d.Steps), "choir:"+q.ID
	f.secondToll.coal.Choir.cistern = d
	return nil
}

func (f *fieldSession) checkCistern() error {
	d := f.secondToll.coal.Choir.cistern
	if d == nil {
		return nil
	}
	if err := d.Ladder.check(f, d); err != nil {
		return err
	}
	for _, s := range d.Steps {
		site := f.place(s.Site)
		if !s.valid() || s.Task == "" || !strings.HasPrefix(s.Site, choirPrefix) || site.Kind != "toll" || !f.inChoir(site.point) {
			return fmt.Errorf("invalid Ash Cistern station %s", s.Site)
		}
	}
	for _, l := range d.Loads {
		m := f.material(l.Item)
		if m.ID == "" || l.Price <= m.Value || l.Order == "" || l.End == "" {
			return fmt.Errorf("invalid wagon supply %s", l.Item)
		}
	}
	for _, p := range f.world.Patrols {
		if p.ID == cisternBoss && p.Level == d.Quest.Level && p.dist(f.place(d.Steps[2].Site).point) <= d.Radius {
			return nil
		}
	}
	return fmt.Errorf("missing slag siphon")
}

func (f *fieldSession) cisternBook(book []questDef) []questDef {
	d := f.secondToll.coal.Choir.cistern
	if d == nil || !f.done(d.Quest.After) {
		return book
	}
	q := d.Quest
	if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.Loads[f.shoalIndex(choirRoof)].End + " " + d.Reopen
		if f.Marks[choirLadder] > 0 {
			q.Coda += " " + d.Ladder.Open
			q.Description += " " + d.Ladder.Open
		} else if f.canRigCistern(d) {
			q.Coda += " " + d.Ladder.Lead
			q.Description += " " + d.Ladder.Lead
		}
		q.ReadyLine += " " + q.Coda
	} else {
		q.To, q.Objective = d.Steps[n].Site, d.Steps[n].Task
		if n >= 1 {
			q.Description += " " + d.Danger
			if n == 3 {
				q.Description += " " + d.Ladder.Lead
			}
		}
	}
	return append(book, q)
}

func (f *fieldSession) cisternParcels() int {
	if f.Marks[cisternVents] > 0 {
		return 2
	}
	return 1
}

func (f *fieldSession) cisternCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.coal.Choir.cistern
	if d != nil && f.cisternLadderCard(d, site, c, add) {
		return true
	}
	if d == nil || f.Marks["accepted:"+cisternQuest] == 0 {
		return false
	}
	load := d.Loads[f.shoalIndex(choirRoof)]
	if f.done(cisternQuest) {
		if site != d.Steps[0].Site {
			return false
		}
		item := f.material(load.Item).Name
		c.Clue = load.End
		switch {
		case f.Marks[cisternSupply] == 0:
			add("cistern:gift", fmt.Sprintf(d.Gift, item, f.cisternParcels()))
		case f.Gold >= load.Price:
			add(fmt.Sprintf("cistern:buy:%d", f.Marks[cisternSupply]), fmt.Sprintf(d.Sale, item, load.Price))
		default:
			c.Clue += " " + fmt.Sprintf(d.Need, item, load.Price)
		}
		add("cistern:leave", f.secondToll.coal.Choir.Leave)
		return true
	}
	n := f.progress(d.Quest)
	if n >= len(d.Steps) || site != d.Steps[n].Site {
		return false
	}
	s := d.Steps[n]
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	if n == 0 || n == 3 {
		c.Clue += " " + load.Order
	}
	if n == 2 {
		add("cistern:leave", s.Choices[0])
		return true
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("cistern:%d:%d", n, i), label)
	}
	return true
}

func (f *fieldSession) cisternReply(site, verb string) {
	d := f.secondToll.coal.Choir.cistern
	if d == nil || verb == "cistern:leave" {
		return
	}
	if strings.HasPrefix(verb, "cistern:ladder:") {
		f.cisternLadderReply(d, site, verb)
		return
	}
	if f.done(cisternQuest) {
		if site != d.Steps[0].Site {
			return
		}
		load := d.Loads[f.shoalIndex(choirRoof)]
		n := f.Marks[cisternSupply]
		switch {
		case n == 0 && verb == "cistern:gift":
			f.give(load.Item, f.cisternParcels())
		case n > 0 && verb == fmt.Sprintf("cistern:buy:%d", n) && f.Gold >= load.Price:
			f.Gold -= load.Price
			f.give(load.Item, 1)
		default:
			return
		}
		f.questItem(cisternSupply, 1)
		f.Progress.Message = f.material(load.Item).Name
		return
	}
	n := f.progress(d.Quest)
	if n >= len(d.Steps) || site != d.Steps[n].Site || n == 2 {
		return
	}
	if n == 3 && verb != fmt.Sprintf("cistern:3:%d", f.shoalIndex(choirRoof)) {
		f.Progress.Message = d.Steps[n].Hint
		return
	}
	f.questItem(d.Quest.Event, 1)
	switch n {
	case 0:
		f.Progress.Message = d.Steps[1].Task
	case 1:
		f.questItem(cisternAwake, 1)
		f.revivePatrol(cisternBoss)
		f.Progress.Message = d.Danger
	case 3:
		f.Progress.Message = d.Quest.ReturnNote
		if f.canRigCistern(d) {
			f.Progress.Message += " " + d.Ladder.Rig
		}
	}
}

func (f *fieldSession) grateHeld(d *ashCistern) bool {
	center := f.place(d.Steps[2].Site).point
	for i := range f.Progress.Size {
		if f.Progress.HP[i] > 0 && f.Members[i].dist(center) <= d.Radius {
			return true
		}
	}
	return false
}

func (f *fieldSession) startReverse(e *foeState, cast string) {
	d := f.secondToll.coal.Choir.cistern
	if cast != d.Phases[0].Name || f.Marks[cisternAwake] == 0 || e.HP <= 0 {
		return
	}
	e.fieldCast = fieldCast{d.Reverse, d.Pull, d.Pull}
	e.Status = "Casting"
	f.Progress.Message = d.Signal
}

func (f *fieldSession) resolveReverse(e *foeState) bool {
	d := f.secondToll.coal.Choir.cistern
	if e.Cast != d.Reverse {
		return false
	}
	e.endWindup()
	e.Status = "Attacking"
	if f.grateHeld(d) {
		amount := min(e.HP-1, max(1, e.MaxHP*d.Crack/100))
		e.HP -= amount
		e.Stun = d.Stun
		e.Status = "Stunned"
		f.questItem(cisternVents, 1)
		f.Marks[cisternUntil] = int(math.Ceil((f.Elapsed + d.Stun) * 1000))
		f.Progress.Message = fmt.Sprintf(d.Hit, amount)
	} else {
		amount := min(e.MaxHP-e.HP, max(1, e.MaxHP*d.Repair/100))
		e.HP += amount
		f.Progress.Message = fmt.Sprintf(d.Miss, amount)
	}
	return true
}

func (f *fieldSession) stopCistern() {
	d := f.secondToll.coal.Choir.cistern
	if f.Marks[cisternAwake] > 0 && f.progress(d.Quest) == 2 {
		f.questItem(d.Quest.Event, 1)
		f.Progress.Message = d.Steps[3].Task
	}
	delete(f.Marks, cisternAwake)
	delete(f.Marks, cisternUntil)
}

func (f *fieldSession) cisternView() *cisternView {
	d := f.secondToll.coal.Choir.cistern
	if d == nil || !f.inChoir(f.anchor()) {
		return nil
	}
	v := &cisternView{Ladder: f.Marks[choirLadder] > 0, Cue: "idle", Progress: f.progress(d.Quest), Roof: f.Marks[choirRoof], Radius: d.Radius, Occupied: f.grateHeld(d), Vents: f.Marks[cisternVents], Paid: f.done(cisternQuest)}
	if v.Progress >= 3 || v.Paid {
		v.Cue = "open"
		return v
	}
	if v.Progress != 2 {
		return v
	}
	if e := f.foe(cisternBoss); e != nil {
		switch {
		case e.Cast == d.Reverse && e.Remaining > 0:
			v.Cue, v.Duration, v.Remaining = "drain", e.Duration, e.Remaining
		case e.Cast == d.Phases[0].Name && e.Remaining > 0:
			v.Cue, v.Duration, v.Remaining = "dodge", e.Duration, e.Remaining
		case e.Stun > 0 && float64(f.Marks[cisternUntil]) > f.Elapsed*1000:
			v.Cue, v.Duration, v.Remaining = "vented", d.Stun, e.Stun
		}
	}
	return v
}
