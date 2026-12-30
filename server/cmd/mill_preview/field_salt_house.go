package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const housePrefix = "toll_pier_house_"

type saltHouse struct {
	bounty     saltBounty
	stores     saltStores
	SecondWick struct {
		Seconds, Percent                                                    int
		Lessons                                                             map[string]string
		Hint, Handoff, Offer, Hurry, Ready, Pot, Serve, Later, Full, Served string
	}
	Hideout riverStep
	Packing struct {
		Meals            int
		Skills           []string
		Cot, Learn, Rest string
	}

	Jobs                                    []riverJob
	Marks, Trails, Signs, Lanes, Passages   []string
	Fuel                                    int
	Timer, Expired, Wait, Leave, Back, Slot string
	Enemies                                 map[string]string
}

func (f *fieldSession) initSaltHouse(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_house.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.house
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 5 || d.Fuel <= 0 || d.Timer == "" || d.Expired == "" || d.Wait == "" || d.Leave == "" || d.Back == "" || len(d.Signs) != 2 || len(d.Passages) != 2 || len(d.Lanes) != 2 || len(d.Enemies) != 2 || len(d.Marks) != 2 || len(d.Trails) != 2 {
		return fmt.Errorf("incomplete Lanternhook accounts")
	}
	h := d.Hideout
	if h.Site == "" || h.Task == "" || h.Line == "" || h.Retry == "" || len(h.Choices) != 2 || h.Correct < 0 || h.Correct >= len(h.Choices) {
		return fmt.Errorf("invalid ferryhand hideout")
	}
	prev := "salt_type"
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != [5]string{"salt_berth", "salt_oil", houseCoal, "salt_oar", houseRoute}[i] || q.Name == "" || q.Description == "" || q.Level != [5]int{11, 12, 12, 12, 13}[i] || q.XP <= 0 || q.Gold < 0 || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || len(j.Steps) != [5]int{3, 2, 3, 2, 2}[i] {
			return fmt.Errorf("invalid Lanternhook job %q", q.ID)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "lanternhook:"+q.ID
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = q.ID
	}
	if err := f.mergeRealms(realmLayer{"salthouse", b}); err != nil {
		return err
	}
	if err := f.initSaltStores(dir); err != nil {
		return err
	}
	return f.initSaltBounty(dir)
}

func (f *fieldSession) checkSaltHouse() error {
	if err := f.checkSaltBounty(); err != nil {
		return err
	}
	if err := f.checkSaltStores(); err != nil {
		return err
	}
	d := &f.secondToll.house
	w := d.SecondWick
	if w.Seconds <= 0 || w.Seconds >= d.Fuel || w.Percent < 1 || w.Percent > 100 || len(w.Lessons) != 3 || slices.Contains([]string{w.Hint, w.Handoff, w.Offer, w.Hurry, w.Ready, w.Pot, w.Serve, w.Later, w.Full, w.Served}, "") {
		return fmt.Errorf("incomplete second wick")
	}
	for _, id := range []string{"anchor", "song", "oath"} {
		if w.Lessons[f.classUtilities[id].Quest.ID] == "" {
			return fmt.Errorf("missing second wick lesson for %s", id)
		}
	}
	a := d.Packing
	if a.Meals <= 0 || f.place(a.Cot).Kind != "rest" || a.Learn == "" || a.Rest == "" || len(a.Skills) == 0 {
		return fmt.Errorf("incomplete ferry provisions")
	}
	for _, skill := range a.Skills {
		if _, ok := f.school.Secondary[skill]; !ok {
			return fmt.Errorf("unknown ferry lesson %q", skill)
		}
	}
	for i, loc := range d.Lanes {
		if f.place(housePrefix+loc).Kind != "toll" || d.Passages[i] == "" || d.Signs[i] == "" || d.Marks[i] == "" || d.Trails[i] == "" {
			return fmt.Errorf("invalid Lanternhook crossing %d", i)
		}
	}
	for i, j := range d.Jobs {
		if i == 1 || i == 3 {
			ok := false
			for _, p := range f.world.Patrols {
				if p.ID == d.Enemies[j.Quest.ID] && p.Level == j.Quest.Level && p.dist(f.place(j.Steps[1].Site).point) < 5 {
					ok = true
				}
			}
			if !ok {
				return fmt.Errorf("missing Lanternhook guard for %q", j.Quest.ID)
			}
		}
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing Lanternhook contact %s", j.Quest.NPC)
		}
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, housePrefix) || f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || s.Retry == "" {
				return fmt.Errorf("invalid Lanternhook stop %q", s.Site)
			}
		}
	}
	if len(d.Jobs[0].Steps) != 3 || d.Hideout.Site != d.Jobs[0].Steps[1].Site {
		return fmt.Errorf("missing ferry cradle")
	}
	return f.registerSaltFitting(d.Jobs[4].Quest, d.Slot, "feet")
}

func (f *fieldSession) ferryPackingAdvice(host fieldSite) string {
	a := f.secondToll.house.Packing
	meals, drinks := f.recoveryStock()
	if meals >= a.Meals && drinks > 0 {
		return ""
	}
	deals := f.courtPrices()
	var offers, lessons []string
	cost := 0
	for _, use := range []string{"Eat", "Drink"} {
		b := deals[use]
		if b.Price == 0 || use == "Eat" && meals >= a.Meals || use == "Drink" && drinks > 0 {
			continue
		}
		cost += b.Price
		offers = append(offers, fmt.Sprintf("%s ×%d · %dg", f.material(b.Item).Name, b.Count, b.Price))
	}
	for _, skill := range a.Skills {
		if f.secondarySkill(skill) == 0 {
			lessons = append(lessons, skill)
		}
	}
	site := f.place(courtLarder)
	cot := f.place(a.Cot)
	tip := fmt.Sprintf("%s · %.0f m %s · %s", site.Name, site.dist(host.point), compassDirection(host.point, site.point), strings.Join(offers, ", "))
	if len(lessons) > 0 {
		tip += "\n" + fmt.Sprintf(a.Learn, strings.Join(lessons, " and "), cot.Name)
	} else if f.Gold < cost {
		tip += "\n" + fmt.Sprintf(a.Rest, cot.Name)
	}
	return tip
}

func (f *fieldSession) houseStep(j riverJob, n int) riverStep {
	s := j.Steps[n]
	d := &f.secondToll.house
	if j.Quest.ID == "salt_berth" && n > 0 {
		s.Correct = int(uint64(f.Seed) >> 3 & 1)
		clue := d.Marks[s.Correct]
		if n == 2 {
			clue = d.Trails[s.Correct]
		}
		s.Task += " " + clue
		s.Line = clue + " " + s.Line
	}
	return s
}

func (f *fieldSession) houseBook(book []questDef) []questDef {
	for _, j := range f.secondToll.house.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == houseCoal && f.Marks[houseWick] >= wickReady {
				q.ReadyLine = f.secondToll.house.SecondWick.Ready
			}
		} else {
			s := f.houseStop(j, n)
			if q.ID == houseCoal && n < 2 {
				if _, hint := f.wickOffer(); hint != "" {
					q.Description += " " + hint
				}
			}
			q.To, q.Objective = s.Site, s.Task
		}
		if q.ID == "salt_oar" && !f.done(houseRoute) && !f.done(worksEnd) {
			q.ReadyLine += " " + f.secondToll.house.stores.Relay.Fork
		}
		if q.ID == houseRoute && !f.done(storeQuest) {
			q.ReadyLine += " " + f.secondToll.house.stores.Relay.Next
		}
		book = append(book, q)
	}
	return f.bountyBook(f.storeBook(book))
}

func (f *fieldSession) houseJob(site string) (*riverJob, int, riverStep) {
	for i := range f.secondToll.house.Jobs {
		j := &f.secondToll.house.Jobs[i]
		q := j.Quest
		n := f.progress(q)
		if f.done(q.After) && !f.done(q.ID) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal && f.houseStop(*j, n).Site == site {
			return j, n, f.houseStop(*j, n)
		}
	}
	return nil, 0, riverStep{}
}

func (f *fieldSession) wickOffer() (answer, string) {
	w := f.secondToll.house.SecondWick
	return f.utilityOffer("wick:", w.Lessons, w.Hint, w.Handoff)
}

func (f *fieldSession) supperReady(site string) bool {
	return f.Marks[houseWick] == wickReady && site == f.secondToll.house.Jobs[2].Steps[2].Site
}

func (f *fieldSession) serveSupper(site string) {
	if !f.supperReady(site) || f.inBattle() || !f.near(f.place(site)) || f.departed() || f.rallying || f.channeling(f.Leader) {
		return
	}
	w := f.secondToll.house.SecondWick
	health, mana := 0, 0.0
	for i := range f.Progress.Size {
		hp, mp := f.Progress.HP[i], f.Mana[i]
		if hp <= 0 || f.Members[i].dist(f.place(site).point) > 8 {
			continue
		}
		f.restoreHealth(f.Leader, i, (f.member(f.Progress, i).MaxHP*w.Percent+50)/100, true, "")
		f.Mana[i] = min(fieldMaxMana, mp+fieldMaxMana*float64(w.Percent)/100)
		health += f.Progress.HP[i] - hp
		mana += f.Mana[i] - mp
	}
	f.detourHost = ""
	if health == 0 && mana == 0 {
		f.Progress.Message = w.Full
		return
	}
	f.Marks[houseWick] = wickServed
	f.Progress.Message = fmt.Sprintf(w.Served, health, mana)
	f.dirty = true
}

func (f *fieldSession) houseCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	ordinary := f.houseOffers(site, c, add)
	ordinary = f.relayCard(site, c, add, ordinary)
	if !f.supperReady(site.ID) {
		return ordinary
	}
	w := f.secondToll.house.SecondWick
	if ordinary == nil {
		c.Quest, c.Question, c.Clue = f.secondToll.house.Jobs[2].Quest.Name, site.Name, w.Pot
	} else {
		c.Clue += " " + w.Pot
	}
	add("supper", fmt.Sprintf(w.Serve, w.Percent))
	if ordinary == nil {
		add("later", w.Later)
	}
	return c
}

func (f *fieldSession) houseOffers(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.house
	if site.ID == bountyBucket && f.bountyAtBucket() {
		f.bountyCard(c, add)
		return c
	}
	if f.skiffCard(site, c, add) || f.storeCard(site, c, add) {
		return c
	}
	if dest, label := f.housePassage(site.ID); dest != "" {
		c.Quest, c.Question, c.Clue = d.Jobs[4].Quest.Name, site.Name, d.Signs[f.Marks[houseShift]-1]
		add("ride", label)
		return c
	}
	j, n, s := f.houseJob(site.ID)
	if j == nil {
		return nil
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if j.Quest.ID == "salt_berth" && f.Marks[houseAlarm] == 0 {
		c.Question = j.Steps[n].Task
	}
	if f.houseGuard(j.Quest, n) != "" {
		c.Clue = d.Wait
		add("leave", d.Leave)
		return c
	}
	if f.Marks["retry:"+site.ID] > 0 {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, i), label)
	}
	if j.Quest.ID == houseCoal && n == 1 && site.ID == j.Steps[1].Site {
		if action, hint := f.wickOffer(); action.ID != "" {
			w := d.SecondWick
			c.Clue += " " + fmt.Sprintf(w.Offer, min(w.Seconds, f.houseRemaining()))
			add(action.ID, action.Label)
		} else if hint != "" {
			c.Clue += " " + hint
		}
	}
	return c
}

func (f *fieldSession) houseReply(site, verb string) {
	if strings.HasPrefix(verb, "writ:") {
		f.bountyReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "relay:") {
		f.relayReply(site, verb)
		return
	}
	if verb == "supper" {
		f.serveSupper(site)
		return
	}
	if verb == "later" {
		f.detourHost = ""
		return
	}
	if strings.HasPrefix(verb, "skiff:") {
		f.skiffReply(verb)
		return
	}
	if strings.HasPrefix(verb, "stores:") {
		f.storeReply(site, verb)
		return
	}
	if verb == "ride" {
		if dest, _ := f.housePassage(site); dest != "" {
			f.detourHost = ""
			f.warpInFormation(f.place(dest).point)
			f.Progress.Message = f.place(dest).Name
		}
		return
	}
	j, n, s := f.houseJob(site)
	if j == nil {
		return
	}
	f.detourHost = ""
	q := j.Quest
	if verb == "leave" || f.houseGuard(q, n) != "" {
		f.Progress.Message = f.secondToll.house.Wait
		return
	}
	if strings.HasPrefix(verb, "wick:") {
		if q.ID != houseCoal || n != 1 || site != j.Steps[1].Site {
			return
		}
		action, _ := f.wickOffer()
		if verb != action.ID {
			return
		}
		f.Marks[houseWick] = wickShared
		f.Marks[houseFuel] = min(f.Marks[houseFuel], int(f.Elapsed)+f.secondToll.house.SecondWick.Seconds)
		verb = fmt.Sprintf("%d:%d", n, s.Correct)
	}
	if q.ID == houseRoute && n == 0 && verb == "0:1" {
		s.Correct = 1
	}
	if verb != fmt.Sprintf("%d:%d", n, s.Correct) {
		if verb != fmt.Sprintf("%d:%d", n, 1-s.Correct) {
			return
		}
		if q.ID == "salt_berth" && n == 2 && site == j.Steps[2].Site {
			f.questItem(houseAlarm, 1)
			f.Progress.Message = s.Retry
			return
		}
		f.questItem("retry:"+site, 1)
		f.Progress.Message = s.Retry
		return
	}
	if q.ID == houseRoute && n == 0 {
		f.Marks[houseShift] = s.Correct + 1
	}
	if q.ID == houseCoal && site == j.Steps[0].Site {
		delete(f.Marks, houseWick)
		f.Marks[houseFuel] = int(f.Elapsed) + f.secondToll.house.Fuel
		n = 0
		delete(f.Marks, q.Event)
	}
	if q.ID == houseCoal && n == 2 && f.Marks[houseWick] == wickShared {
		f.Marks[houseWick] = wickReady
	}
	if q.ID == "salt_berth" && n == 2 {
		delete(f.Marks, houseAlarm)
	}
	delete(f.Marks, "retry:"+site)
	f.questItem(q.Event, 1)
	f.Progress.Message = j.Quest.ReturnNote
	if n+1 < j.Quest.Goal {
		f.Progress.Message = f.houseStop(*j, n+1).Task
	}
}

const (
	houseAlarm = "lanternhook:alarm"
	houseCoal  = "salt_burn"
	houseRoute = "salt_night"
	houseShift = "lanternhook:shift"
	houseFuel  = "lanternhook:fuel"
	houseWick  = "lanternhook:wick"
	wickShared = 1
	wickReady  = 2
	wickServed = 3
)

func (f *fieldSession) houseRemaining() int {
	return f.Marks[houseFuel] - int(f.Elapsed)
}

func (f *fieldSession) houseStop(j riverJob, n int) riverStep {
	d := &f.secondToll.house
	if j.Quest.ID == "salt_berth" && n == 2 && f.Marks[houseAlarm] > 0 {
		return d.Hideout
	}
	if j.Quest.ID == houseCoal && n > 0 {
		if f.houseRemaining() <= 0 {
			s := j.Steps[0]
			s.Task = d.Expired
			return s
		}
		s := j.Steps[n]
		if n == 2 && f.Marks[houseWick] == wickShared {
			s.Task = d.SecondWick.Hurry
		}
		s.Task = fmt.Sprintf(d.Timer, f.houseRemaining()) + " " + s.Task
		return s
	}
	if j.Quest.ID == houseRoute && n > 0 {
		s := j.Steps[n]
		s.Correct = 0
		if f.Marks[houseShift] == 2 {
			s.Correct = 1
		}
		s.Task = d.Signs[s.Correct] + " " + s.Task
		return s
	}
	return f.houseStep(j, n)
}

func (f *fieldSession) houseGuard(q questDef, n int) string {
	if n != 1 {
		return ""
	}
	id := f.secondToll.house.Enemies[q.ID]
	if id != "" && f.Marks["cleared:"+id] == 0 && f.saltGuardAlive(id) {
		return id
	}
	return ""
}

func (f *fieldSession) saltGuardAlive(id string) bool {
	for i := range f.Foes {
		if e := &f.Foes[i]; e.ID == id {
			return e.HP > 0
		}
	}
	return false
}

func (f *fieldSession) houseKill(id string) {
	if !strings.HasPrefix(id, "hook_") {
		return
	}
	d := &f.secondToll.house
	if id == d.stores.Guard && f.Marks["accepted:"+storeQuest] > 0 && !f.done(storeQuest) && f.Marks["cleared:"+id] == 0 {
		f.questItem("cleared:"+id, 1)
	}
	for _, j := range d.Jobs {
		q := j.Quest
		if d.Enemies[q.ID] == id && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks["cleared:"+id] == 0 {
			f.questItem("cleared:"+id, 1)
		}
	}
}

func (f *fieldSession) housePassage(site string) (string, string) {
	shift := f.Marks[houseShift]
	if !f.done(houseRoute) || shift < 1 || shift > 2 {
		return "", ""
	}
	d := &f.secondToll.house
	landing := housePrefix + d.Lanes[shift-1]
	switch site {
	case housePrefix + "winch":
		return landing, d.Passages[shift-1]
	case landing:
		return housePrefix + "winch", d.Back
	}
	return "", ""
}
