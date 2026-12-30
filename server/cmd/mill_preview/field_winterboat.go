package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	ternBow      = "toll_pier_ice_bow"
	ternEast     = "toll_pier_ice_east"
	ternWest     = "toll_pier_ice_west"
	ternDeadline = "tern:limit"
	ternBank     = "tern:bank"
	ternBerth    = "tern:berth"
	ternHart     = "toll_pier_ice_hart"
	ternForge    = "toll_pier_ice_forge"
)

type winterBoat struct {
	Crossing     millCrossing
	Watch        ternWatch
	Bell         bellCoat
	Jobs         []riverJob
	Seconds, Fee int
}

func (f *fieldSession) initWinterBoat(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winterboat.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.tern
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 3 || d.Seconds < 10 {
		return fmt.Errorf("invalid rescue boat")
	}
	extra, err := os.ReadFile(filepath.Join(dir, "field_winter_claims.json"))
	if err != nil {
		return err
	}
	var claims winterBoat
	if err = json.Unmarshal(extra, &claims); err != nil {
		return err
	}
	if len(claims.Jobs) != 5 || claims.Fee <= 0 {
		return fmt.Errorf("invalid winter claims")
	}
	d.Jobs = append(d.Jobs, claims.Jobs...)
	d.Fee = claims.Fee
	d.Bell.Quest.Goal, d.Bell.Quest.Event = 4, bellEvent
	prev := ""
	for i, id := range []string{"winter_oar", "winter_brake", "winter_light", "winter_spar", "winter_purse", "winter_chain", "winter_shelter", "winter_verdict"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.NPC == "" || len(j.Steps) != []int{3, 2, 2, 2, 3, 3, 2, 2}[i] || q.Description == "" || q.XP <= 0 || q.Level != []int{3, 3, 4, 4, 5, 6, 7, 8}[i] || q.ReadyLine == "" || q.ReturnNote == "" {
			return fmt.Errorf("invalid rescue job %s", id)
		}
		for _, s := range j.Steps {
			if s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) {
				return fmt.Errorf("invalid rescue step %s", id)
			}
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "tern:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return f.mergeRealms(realmLayer{"winterboat", b}, realmLayer{"winterclaims", extra})
}

func (f *fieldSession) ternLanding() string {
	if f.Marks[ternBank] == 2 {
		return ternEast
	}
	return ternWest
}

func (f *fieldSession) winterBerth() string {
	if f.Marks[ternBerth] == 2 {
		return ternForge
	}
	return ternHart
}

func (f *fieldSession) winterStation(j riverJob, n int) riverStep {
	s := j.Steps[n]
	if j.Quest.ID == "winter_brake" && n == 0 && f.Marks[ternTrail] > 0 {
		d := &f.secondToll.tern.Watch
		if f.cableClear() {
			s.Task = d.Clear
			s.Line = fmt.Sprintf(d.Earned, f.brakeWindow())
		} else {
			s.Task = d.Run
			s.Line = fmt.Sprintf(d.Risk, f.brakeWindow())
		}
	}
	if j.Quest.ID == "winter_light" && f.wickRisk() {
		d := &f.secondToll.tern.Watch
		if n == 0 {
			s.Line += " " + d.Trail
		} else {
			s.Line = f.wickRoute(d.Warning)
			s.Choices = []string{d.Challenge}
		}
	}
	if j.Quest.ID == "winter_light" && f.Marks[ternScreen] > 0 && n == 0 {
		s.Line = f.secondToll.tern.Watch.Covered
	}
	if n != 1 {
		return s
	}
	switch j.Quest.ID {
	case "winter_brake":
		if f.done(ivaSting) && f.Marks[ivaWrapped] > 0 {
			s.Task = f.secondToll.nets.Held
			break
		}
		left := f.Marks[ternDeadline] - int(math.Floor(f.Elapsed))
		if left <= 0 {
			s = j.Steps[0]
			s.Task = "The brake caught. Return north to reset the pawl."
		} else {
			s.Task = fmt.Sprintf("%d s · Take the line from Venn to the south.", left)
		}
	case "winter_verdict":
		s.Site = f.winterBerth()
		s.Task = "Fit the key at the " + f.place(s.Site).Name + "."
	case "winter_light":
		s.Site = f.ternLanding()
		s.Task = "Raise the lamp at " + f.place(s.Site).Name + "."
		if f.Marks[ternScreen] > 0 {
			d := &f.secondToll.tern.Watch
			s.Task = fmt.Sprintf(d.Quiet, f.place(s.Site).Name)
			s.Choices = []string{d.Stay, d.Ride}
		}
	}
	return s
}

func (f *fieldSession) winterBook(book []questDef) []questDef {
	for _, j := range f.secondToll.tern.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == "winter_light" && f.Marks[ternPack] != 0 && !f.done(q.ID) {
				q.Objective = f.wickRoute(f.secondToll.tern.Watch.Return)
			}
		} else {
			s := f.winterStation(j, n)
			q.To, q.Objective = s.Site, s.Task
		}
		if q.ID == "winter_brake" && f.progress(q) == 0 && !f.done(q.ID) && (f.Marks["accepted:"+q.ID] == 0 || f.Marks[ternTrail] > 0) {
			q.Description, q.Benefit = f.secondToll.tern.Watch.Offer, f.secondToll.tern.Watch.Benefit
		}
		book = append(book, q)
	}
	return f.appendBellCoat(book)
}

func (f *fieldSession) winterAction(site string) (questDef, int, riverStep) {
	if f.tollAvailable() {
		for _, j := range f.secondToll.tern.Jobs {
			q := j.Quest
			if f.done(q.ID) {
				continue
			}
			if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n >= 0 && n < q.Goal {
				s := f.winterStation(j, n)
				if site == s.Site {
					return q, n, s
				}
			}
			break
		}
	}
	return questDef{}, 0, riverStep{}
}

func (f *fieldSession) ternCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	if f.done("winter_verdict") && site.ID == f.winterBerth() && f.tollAvailable() {
		c.Quest, c.Question = "The Tern", "Nim sets a hand on the tiller. “Back to the quay?”"
		add("winter", "Sail to "+f.place(ternBow).Name)
		return c
	}
	if f.done("winter_light") && (site.ID == ternBow || site.ID == f.ternLanding()) && f.tollAvailable() {
		dest := ternBow
		if site.ID == ternBow {
			dest = f.ternLanding()
		}
		c.Quest, c.Question = "The Tern", "Nim holds the painter. “Everyone aboard?”"
		f.bridaCard(site.ID, c, add)
		add("sail", "Cross to "+f.place(dest).Name)
		if site.ID == ternBow && f.done("winter_verdict") {
			add("winter", "Sail to "+f.place(f.winterBerth()).Name)
			if f.done("winter_bell") {
				add("rescue", "Cross to "+f.place(f.rescueBank()).Name)
			}
		}
		return c
	}
	if f.bridaCard(site.ID, c, add) {
		return c
	}
	q, n, s := f.winterAction(site.ID)
	if q.ID == "" {
		return nil
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if q.ID == "winter_brake" && site.ID == f.secondToll.tern.Jobs[1].Steps[0].Site && f.done(ivaSting) {
		c.Clue = fmt.Sprintf(f.secondToll.nets.Helper, f.brakeWindow()+f.secondToll.nets.Extra)
		if f.Marks[ivaWrapped] > 0 {
			c.Clue = f.secondToll.nets.Boat
		}
	}
	if q.ID == "winter_brake" && n == 0 && f.Marks[acrossHeld] > 0 && f.Marks[ivaWrapped] == 0 {
		if k := f.story(f.Founder).Opening.Kit; k != nil {
			c.Clue = k.Pupil.Name + " " + f.secondToll.tern.Crossing.Brake + " " + c.Clue
		}
	}
	if s.Retry != "" && f.Marks["retry:"+s.Site] > 0 {
		c.Question = s.Retry
	}
	if q.ID == "winter_spar" && n == 0 && f.done(lineQuest) {
		d := f.secondToll.survey.Rescue
		c.Clue = d.Waiver
		add("original", d.Receipt)
		add("winter_spar:0:0", s.Choices[0])
		return c
	}
	if q.ID == "winter_light" && n == 1 && f.wickRisk() {
		d := &f.secondToll.tern.Watch
		add("winter_light:1:0", d.Challenge)
		if f.wickSpare() {
			add("wick:bait", d.Bait)
		} else {
			c.Clue += " " + d.Short
		}
		return c
	}
	for i, label := range s.Choices {
		if q.ID == "winter_spar" && n == 0 && i == 1 && f.Gold < f.secondToll.tern.Fee {
			continue
		}
		if q.ID == "winter_verdict" && n == 0 && f.Marks[ternBerth] > 0 && i+1 != f.Marks[ternBerth] {
			continue
		}
		add(fmt.Sprintf("%s:%d:%d", q.ID, n, i), label)
	}
	return c
}

func (f *fieldSession) ternReply(site, verb string) {
	f.detourHost = ""
	if f.bridaReply(site, verb) {
		return
	}
	if verb == "sail" || verb == "winter" || verb == "rescue" {
		dest := ternBow
		if site == ternBow {
			dest = f.ternLanding()
			if verb == "rescue" {
				dest = f.rescueBank()
			}
			if verb == "winter" {
				dest = f.winterBerth()
			}
		}
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = "The Tern ties up at " + f.place(dest).Name + "."
		f.dirty = true
		return
	}
	q, n, s := f.winterAction(site)
	if q.ID == "" {
		return
	}
	if q.ID == "winter_spar" && n == 0 && f.done(lineQuest) && verb == "original" {
		f.questItem(q.Event, q.Goal)
		f.Progress.Message = f.secondToll.survey.Rescue.Waiver
		return
	}
	if q.ID == "winter_light" && n == 1 && f.wickRisk() && verb == "wick:bait" {
		if !f.wickSpare() || !f.take(f.secondToll.tern.Crossing.Meal, 1) {
			return
		}
		f.questItem(ternFed, 1)
		f.questItem(q.Event, 1)
		f.Progress.Message = f.secondToll.tern.Watch.QuietReturn
		return
	}
	for i := range s.Choices {
		if verb != fmt.Sprintf("%s:%d:%d", q.ID, n, i) {
			continue
		}
		switch {
		case q.ID == "winter_verdict" && n == 0:
			f.Marks[ternBerth] = i + 1
		case q.ID == "winter_spar" && n == 0 && i == 1:
			fee := f.secondToll.tern.Fee
			if f.Gold < fee {
				return
			}
			f.Gold -= fee
			f.questItem(q.Event, q.Goal)
			f.Progress.Message = "The copy reads ‘Paid from Orra’s widow purse’. " + q.ReturnNote
			return
		case q.ID == "winter_light" && n == 1 && f.wickRisk():
			f.Marks[ternPack] = f.Marks[ternBank]
			f.prepareTernWatch()
			q.ReturnNote = f.wickRoute(f.secondToll.tern.Watch.Return)
		case q.ID == "winter_light" && n == 1 && i == 1:
			f.warpInFormation(f.place(ternBow).point)
		case q.ID == "winter_light" && n == 0:
			f.Marks[ternBank] = i + 1
		case q.ID == "winter_brake" && site == f.secondToll.tern.Jobs[1].Steps[0].Site:
			f.Marks[ternDeadline] = int(math.Ceil(f.Elapsed)) + f.brakeWindow()
			if f.done(ivaSting) && f.Marks[ivaWrapped] == 0 {
				f.Marks[ternDeadline] += f.secondToll.nets.Extra
			}
			f.dirty = true
			if f.cableClear() && n == 0 {
				f.questItem(ternScreen, 1)
			}
			if n == 1 {
				f.Progress.Message = "The rope runs free again. Run south to Venn."
				return
			}
		case i != s.Correct:
			f.Marks["retry:"+site] = 1
			f.Progress.Message = s.Retry
			f.dirty = true
			return
		}
		f.questItem(q.Event, 1)
		if q.ID == "winter_brake" && n == 1 {
			f.prepareTernWatch()
		}
		if n+1 == q.Goal {
			f.Progress.Message = q.ReturnNote
		} else {
			f.Progress.Message = q.Name + " · " + s.Choices[i]
		}
		return
	}
}
