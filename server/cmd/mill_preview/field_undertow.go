package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	underPrefix = worksPrefix + "under_"
	underJob    = "salt_undertow"
	underBoss   = "undertow_foreman"
	underOrder  = "undertow:gallery"
	underSupply = "undertow:supply"
	underExit   = "undertow:exit"
	underAlarm  = "undertow:alarm"
)

type underRoom struct {
	riverStep
	Enemy string
}
type pumpExchange struct {
	Supply, Reward, Offer, Ending string
	Fee                           int
}
type intakeCounter struct{ First, Receipt, Line string }
type pumpworks struct {
	Supplies struct {
		Meals int
		Pack  string
	}
	Fork, Lead, Papers, Delivery, Filed, Lost string
	Counters                                  []intakeCounter
	Backlash                                  int
	Crack                                     string
	EarlyWarning                              float64
	timely                                    [2][]fieldPhase
	Quest                                     questDef
	Stops                                     []underRoom
	Phases                                    []fieldPhase
	Services                                  []pumpExchange
	Watch, Aid                                []string
	Guard, Short, Safe, Spare, Trade, Paid    string
}

func (f *fieldSession) initUndertow(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_undertow.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.works.undertow
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	q := &d.Quest
	q.Goal, q.Event = 10, "undertow:progress"
	if q.ID != underJob || q.Level != 13 || q.XP < 1 || q.Gold < 1 || len(d.Stops) != 11 || len(d.Phases) != 3 || len(d.Services) != 2 || len(d.Watch) != 3 || len(d.Aid) != 2 || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Guard, d.Short, d.Safe, d.Spare, d.Trade, d.Paid, d.Fork, d.Lead, d.Papers, d.Delivery, d.Filed, d.Lost}, "") || len(d.Counters) != 2 {
		return fmt.Errorf("incomplete pumpworks")
	}
	if d.Supplies.Meals < 1 || strings.Count(d.Supplies.Pack, "%d") != 2 {
		return fmt.Errorf("invalid pumpworks packing advice")
	}
	if d.EarlyWarning <= 0 || d.Backlash <= 0 || d.Backlash > 10 || d.Crack == "" {
		return fmt.Errorf("missing lookout warning")
	}
	for i := range d.timely {
		d.timely[i] = slices.Clone(d.Phases)
		d.timely[i][i].Windup += d.EarlyWarning
	}
	q.ReadyLine = d.Safe
	for i := range d.Stops {
		d.Stops[i].Site = underPrefix + d.Stops[i].Site
	}
	return f.mergeRealms(realmLayer{"undertow", b})
}
func (f *fieldSession) checkUndertow() error {
	d := &f.secondToll.works.undertow
	if f.place(d.Quest.NPC).Kind != "npc" {
		return fmt.Errorf("missing pumpworks contact")
	}
	for i, s := range d.Stops {
		site := f.place(s.Site)
		if site.Kind != "toll" || !f.wild.Reach.inside(site.point) || s.Line == "" || s.Task == "" || len(s.Choices) != [11]int{2, 1, 2, 1, 2, 3, 2, 2, 2, 1, 1}[i] || s.Correct < 0 || s.Correct >= len(s.Choices) || ((i == 2 || i == 4 || i == 7 || i == 8) && s.Retry == "") {
			return fmt.Errorf("invalid pumpworks stop %d", i)
		}
		if i >= 1 && i <= 4 || i == 7 || i == 8 || i == 10 {
			if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
				return p.ID == s.Enemy && p.OwnPace && p.Level == 13+min(1, i/7) && p.dist(site.point) < 10
			}) {
				return fmt.Errorf("missing pumpworks guard %s", s.Enemy)
			}
		}
	}
	for i, s := range d.Services {
		desk := d.Counters[i]
		if desk.First == "" || desk.Receipt == "" || desk.Line == "" {
			return fmt.Errorf("incomplete Mint counter %d", i)
		}
		if s.Fee <= f.material(s.Reward).Value || f.material(s.Supply).ID == "" || f.material(s.Reward).ID == "" || s.Offer == "" || s.Ending == "" {
			return fmt.Errorf("invalid intake service %s", s.Supply)
		}
	}
	for i, p := range d.Phases {
		if p.Name == "" || p.Release == "" || p.Threshold <= 0 || i > 0 && p.Threshold >= d.Phases[i-1].Threshold || p.Frequency < 1 || p.Levy.Warning == "" || p.Interval <= 0 || p.Windup <= 0 || p.Radius <= 0 {
			return fmt.Errorf("invalid drum phase %d", i)
		}
	}
	return nil
}
func (f *fieldSession) underRoom(n int) underRoom {
	d := &f.secondToll.works.undertow
	switch {
	case n < 0 || n >= d.Quest.Goal:
		return underRoom{}
	case n > 0 && n <= 4 && f.Marks[underOrder] == 2:
		n = 1 + (n+1)%4
	case n == 7 && f.Marks[underExit] == 2, n >= 8:
		n++
	}
	s := d.Stops[n]
	if s.Enemy == underBoss && f.Marks["down:"+underBoss] != 0 {
		for _, id := range []string{"undertow_hook", "undertow_wing"} {
			if !f.undertowDormant(id) {
				s.Enemy = id
				break
			}
		}
	}
	return s
}
func (f *fieldSession) underService() *pumpExchange {
	k := f.Marks[underExit]
	if k != 1 && k != 2 {
		return nil
	}
	return &f.secondToll.works.undertow.Services[k-1]
}
func (f *fieldSession) underWatch() string {
	return f.secondToll.works.undertow.Watch[min(2, max(0, f.Marks[underSupply]))]
}
func (f *fieldSession) undertowBook(book []questDef) []questDef {
	d := &f.secondToll.works.undertow
	q := d.Quest
	if f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	lead := f.done("salt_moth") && !f.done("salt_cove") && !f.done(mintStart) && f.Marks["accepted:"+mintStart] == 0
	if lead {
		q.Benefit += " " + d.Lead
	}
	n := f.progress(q)
	if n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
		if svc := f.underService(); svc != nil {
			q.ReadyLine = svc.Ending
			q.Coda = q.ReadyLine
			if lead {
				q.ReadyLine += " " + d.Delivery
				q.Coda = d.Delivery
			}
		}
	} else {
		room := f.underRoom(n)
		q.To, q.Objective = room.Site, room.Task
		if room.Enemy != "" && f.Marks["down:"+room.Enemy] == 0 {
			if e := f.foe(room.Enemy); e != nil {
				q.Objective = fmt.Sprintf(d.Guard, e.Name, room.Task)
			}
		}
		if n == 8 || n == 9 && f.Marks["down:"+underBoss] == 0 {
			q.Objective += " " + f.underWatch()
		}
	}
	return append(book, q)
}
func (f *fieldSession) undertowCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.works.undertow
	q := d.Quest
	c.Quest, c.Question = q.Name, site.Name
	if f.done(q.ID) {
		svc := f.underService()
		if svc == nil || !f.intakeOpen(site.ID) {
			return nil
		}
		c.Clue = fmt.Sprintf(d.Trade, f.material(svc.Supply).Name, svc.Fee, f.material(svc.Reward).Name)
		if site.ID != d.Stops[0].Site {
			c.Clue = d.Counters[f.Marks[underExit]-1].Line + " " + c.Clue
		}
		add(fmt.Sprintf("pump:trade:%d", f.Gold), svc.Offer)
		return c
	}
	n := f.progress(q)
	room := f.underRoom(n)
	if f.Marks["accepted:"+q.ID] == 0 || room.Site != site.ID {
		return nil
	}
	c.Clue = room.Line
	if room.Enemy != "" && f.Marks["down:"+room.Enemy] == 0 {
		if e := f.foe(room.Enemy); e != nil {
			c.Clue = fmt.Sprintf(d.Guard, e.Name, room.Task)
		}
		add("pump:leave", d.Spare)
		return c
	}
	if n == 8 {
		c.Clue += " " + f.underWatch()
	}
	for i, text := range room.Choices {
		add(fmt.Sprintf("pump:%d:%d", n, i), text)
	}
	return c
}
func (f *fieldSession) underSpend(s pumpExchange, fee int) bool {
	if f.Gold < fee {
		f.Progress.Message = f.secondToll.pier.Empty
		return false
	}
	if f.count(s.Supply) <= f.ingredientClaims().needed(s.Supply) || !f.take(s.Supply, 1) {
		f.Progress.Message = fmt.Sprintf(f.secondToll.works.undertow.Short, f.material(s.Supply).Name)
		return false
	}
	f.Gold -= fee
	return true
}
func (f *fieldSession) undertowReply(site, verb string) {
	d := &f.secondToll.works.undertow
	q := d.Quest
	if !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	if f.done(q.ID) {
		svc := f.underService()
		if svc != nil && f.intakeOpen(site) && verb == fmt.Sprintf("pump:trade:%d", f.Gold) && f.underSpend(*svc, svc.Fee) {
			f.give(svc.Reward, 1)
			f.Progress.Message = fmt.Sprintf(d.Paid, f.material(svc.Reward).Name, f.material(svc.Supply).Name, svc.Fee)
		}
		return
	}
	n := f.progress(q)
	room := f.underRoom(n)
	if f.Marks["accepted:"+q.ID] == 0 || room.Site != site || room.Enemy != "" && f.Marks["down:"+room.Enemy] == 0 {
		return
	}
	k := -1
	for i := range room.Choices {
		if verb == fmt.Sprintf("pump:%d:%d", n, i) {
			k = i
		}
	}
	if k < 0 {
		return
	}
	switch n {
	case 0:
		f.Marks[underOrder] = k + 1
	case 5:
		if k < 2 {
			if !f.underSpend(d.Services[k], 0) {
				return
			}
			f.Marks[underSupply] = k + 1
		}
	case 6:
		f.Marks[underExit] = k + 1
	default:
		if k != room.Correct {
			f.Progress.Message = room.Retry
			return
		}
	}
	f.questItem(q.Event, 1)
	if n+1 == q.Goal {
		f.Progress.Message = d.Safe
		return
	}
	next := f.underRoom(n + 1)
	f.Progress.Message = next.Task
	if next.Enemy != "" {
		f.revivePatrol(next.Enemy)
		if next.Enemy == underBoss {
			f.rider = ""
			if e := f.foe(underBoss); e != nil {
				e.Chasing = true
				f.Target = e.ID
			}
			f.Progress.Message = f.underWatch()
		}
	}
}
func (f *fieldSession) undertowDormant(id string) bool {
	if !strings.HasPrefix(id, "undertow_") {
		return false
	}
	d := &f.secondToll.works.undertow
	if f.Marks["accepted:"+underJob] == 0 || f.done(underJob) || f.Marks["down:"+id] != 0 {
		return true
	}
	if id == "undertow_hook" || id == "undertow_wing" {
		return f.Marks[underAlarm+":"+id] == 0
	}
	return f.underRoom(f.progress(d.Quest)).Enemy != id
}
func (f *fieldSession) undertowImpact(cast string, exposed int) {
	d := &f.secondToll.works.undertow
	if exposed == 0 {
		if e := f.foe(underBoss); e != nil {
			f.underBrake(e)
		}
		return
	}
	for i, id := range []string{"undertow_hook", "undertow_wing"} {
		if d.Phases[i].Name != cast || f.Marks[underSupply] == i+1 || f.Marks[underAlarm+":"+id] != 0 {
			continue
		}
		f.questItem(underAlarm+":"+id, 1)
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Chasing = true
		}
		f.Progress.Message = d.Aid[i]
	}
}

func (f *fieldSession) underPhases() []fieldPhase {
	d := &f.secondToll.works.undertow
	i := f.Marks[underExit]
	if i == 1 || i == 2 {
		return d.timely[i-1]
	}
	return d.Phases
}

func (f *fieldSession) underBrake(e *foeState) {
	d := &f.secondToll.works.undertow
	if n := min(e.HP-1, e.MaxHP*d.Backlash/100); n > 0 {
		e.HP -= n
		f.Progress.Message = fmt.Sprintf(d.Crack, n)
		f.dirty = true
	}
}

const (
	mintPayWindow = mintPrefix + "pay"
	underCounter  = "undertow:counter"
)

func (f *fieldSession) intakeCrew() *intakeCounter {
	if !f.done(underJob) || f.underService() == nil {
		return nil
	}
	return &f.secondToll.works.undertow.Counters[f.Marks[underExit]-1]
}

func (f *fieldSession) intakeOpen(site string) bool {
	if !f.done(underJob) {
		return false
	}
	if site == f.secondToll.works.undertow.Stops[0].Site {
		return true
	}
	return site == mintPayWindow && f.done("salt_wages") && f.Marks[underCounter] > 0 && f.Marks[underCounter] == f.Marks[mintWages] && f.Marks[underCounter] == f.Marks[underExit]
}

func (f *fieldSession) applyMintEvidence(q *questDef) {
	if q.ID == mintStart && !f.done(q.After) && f.done("salt_moth") && f.intakeCrew() != nil {
		q.After = underJob
		q.Description = f.secondToll.works.undertow.Papers
	}
}

func (f *fieldSession) intakePacking() string {
	d := f.secondToll.works.undertow.Supplies
	if f.Progress.Size != 1 || !f.done("salt_flask") {
		return ""
	}
	if meals, _ := f.recoveryStock(); meals >= d.Meals {
		return ""
	}
	b := f.courtPrices()["Eat"]
	if b.Count == 0 {
		return ""
	}
	return " " + fmt.Sprintf(d.Pack, b.Count, b.Price)
}
