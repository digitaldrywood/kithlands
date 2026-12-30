package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

type restLead struct {
	Site   fieldSite `json:"site"`
	Notice string    `json:"notice"`
}

type errandDetails struct {
	Regroup      *restLead     `json:"regroup,omitempty"`
	PartyGuide   string        `json:"party_guide,omitempty"`
	NextStory    string        `json:"next_story,omitempty"`
	OptionalLoot *optionalLoot `json:"optional_loot,omitempty"`
	rewardArt
	Training    string         `json:"training,omitempty"`
	Bonus       string         `json:"bonus,omitempty"`
	GearID      string         `json:"gear_id,omitempty"`
	GearBag     string         `json:"gear_bag,omitempty"`
	Received    string         `json:"received,omitempty"`
	Choices     []errandChoice `json:"choices,omitempty"`
	XP          int            `json:"xp,omitempty"`
	Level       int            `json:"level,omitempty"`
	Work        string         `json:"work,omitempty"`
	Gold        int            `json:"gold"`
	Item        string         `json:"item"`
	Icon        string         `json:"icon"`
	Description string         `json:"description"`
	Quantity    int            `json:"quantity"`
	Steps       []string       `json:"steps,omitempty"`
	Lit         int            `json:"lit"`
	Count       int            `json:"count"`
	Goal        int            `json:"goal"`
	Status      string         `json:"status"`
	Cargo       string         `json:"cargo,omitempty"`
}

type detourView struct {
	MapClue     string         `json:"map_clue,omitempty"`
	Reminder    string         `json:"reminder,omitempty"`
	Roost       string         `json:"roost,omitempty"`
	Capacity    int            `json:"capacity,omitempty"`
	Harvest     map[string]int `json:"harvest,omitempty"`
	Stations    []string       `json:"stations,omitempty"`
	Work        string         `json:"work,omitempty"`
	Cargo       string         `json:"cargo,omitempty"`
	Speaker     string         `json:"speaker"`
	Host        string         `json:"host"`
	Status      string         `json:"status"`
	Destination string         `json:"destination"`
	Lit         int            `json:"lit"`
	Complete    bool           `json:"complete"`
}
type trailState struct {
	active, ready, done, load, directed bool
	count, mask, next, goal             int
}

func (f *fieldSession) errandOrigin(d storyDef) point {
	if f.errandID() != d.ID {
		return d.Start
	}
	return f.anchor()
}

func (f *fieldSession) trail(d storyDef) trailState {
	p := d.Detour
	key := detourID(d.ID)
	t := trailState{active: f.Marks[key] > 0, done: f.done(key), mask: f.Marks["lit:"+key] & 7, load: f.Marks["load:"+key] > 0, goal: 3}
	switch p.Mode {
	case "survey":
		t.goal = 2
	case "order":
		t.goal = len(p.Sequence)
	}
	if !t.active {
		return t
	}
	t.count = bits.OnesCount(uint(t.mask))
	switch p.Mode {
	case "order":
		t.count = f.Marks["order:"+key]
		if t.count >= 0 && t.count < t.goal {
			t.next = p.Sequence[t.count]
		}
	case "links":
		// Give an attainable hint even after arbitrarily many turns. Each
		// move reverses a set of lights. The three masks are independent.
		for keys := 1; keys < 8; keys++ {
			v := t.mask
			for i, m := range p.Links {
				if keys&(1<<i) != 0 {
					v ^= m
				}
			}
			if v == 7 {
				best := -1
				for i, mask := range p.Links {
					lit := bits.OnesCount(uint(t.mask ^ mask))
					if keys&(1<<i) != 0 && lit > best {
						t.next, best = i+1, lit
					}
				}
				break
			}
		}
	}
	t.ready = t.count >= t.goal
	if t.ready || t.done {
		t.next = 0
		return t
	}
	if p.Mode == "ferry" && !t.load {
		if p.Spring != nil && t.count > 0 {
			origin := f.errandOrigin(d)
			best := origin.dist(f.place(stopID(d.ID, 0)).point)
			for n := 1; n <= 3; n++ {
				if t.mask&(1<<(n-1)) != 0 {
					if dist := origin.dist(f.place(stopID(d.ID, n)).point); dist < best {
						t.next, best = n, dist
					}
				}
			}
		}
		return t
	}
	if n := f.Marks["route:"+key]; n > 0 && n < len(p.Stops) && t.mask&(1<<(n-1)) == 0 && (p.Mode == "gather" || p.Mode == "ferry") {
		t.next, t.directed = n, true
		return t
	}
	if len(p.Tasks) > 1 {
		for n := 1; n <= 3; n++ {
			id := stopID(d.ID, n)
			if t.mask&(1<<(n-1)) != 0 || f.Marks["work:"+id] == 0 {
				continue
			}
			if t.next == 0 || f.near(f.place(id)) {
				t.next = n
			}
		}
	}
	if t.next == 0 {
		t.next = bits.TrailingZeros(uint((^t.mask)&7)) + 1
	}
	return t
}
func (f *fieldSession) localErrandKey(name string) string {
	if name == "" {
		return ""
	}
	if key := detourID(name); !f.done(key) {
		return key
	}
	if f.hasKeepsake(name) {
		return "keepsake_" + name
	}
	return ""
}

func (f *fieldSession) pendingErrandKey(name string) string {
	if f.Marks[detourID(name)] == 0 && !f.hasKeepsake(name) {
		return ""
	}
	return f.localErrandKey(name)
}

func (f *fieldSession) canPinDetour(id string) bool {
	return id != "" && id == f.localErrandKey(f.errandID())
}
func (f *fieldSession) detourTask(d storyDef, siteID string) detourTask {
	tasks := d.Detour.Tasks
	if len(tasks) == 0 || siteID == stopID(d.ID, 0) {
		return detourTask{}
	}
	if d.Detour.Spring != nil && f.Marks["load:"+detourID(d.ID)] == 0 {
		return *d.Detour.Spring
	}
	return tasks[min(len(tasks)-1, max(0, f.Marks["work:"+siteID]))]
}

func (f *fieldSession) detourWork(d storyDef, t trailState) string {
	if t.status() == "active" && d.Detour.Mode == "survey" {
		var steps []string
		for i, stop := range d.Detour.Stops[1:] {
			action := "Completed"
			if t.mask&(1<<i) == 0 {
				action = f.detourTask(d, stopID(d.ID, i+1)).Action
			}
			steps = append(steps, stop.Name+" · "+action)
		}
		return strings.Join(steps, "\n")
	}
	if t.active && !t.done && d.Detour.Mode == "order" && t.count > 0 {
		var steps []string
		for _, n := range d.Detour.Sequence[:min(t.count, t.goal)] {
			steps = append(steps, d.Detour.Stops[n].Record)
		}
		return strings.Join(steps, " · ")
	}
	if t.status() == "active" && d.Detour.Spring != nil && !t.load {
		return d.Detour.Spring.Action
	}
	if t.status() != "active" || t.next == 0 || len(d.Detour.Tasks) < 2 {
		return ""
	}
	id := stopID(d.ID, t.next)
	return fmt.Sprintf("%s · %d/%d", f.detourTask(d, id).Action, f.Marks["work:"+id], len(d.Detour.Tasks))
}

func (f *fieldSession) requestedHint(d storyDef, t trailState) string {
	if t.next == 0 || f.Marks["hint:"+detourID(d.ID)] != t.next {
		return ""
	}
	return "Try next • " + d.Detour.Stops[t.next].Name
}

func (f *fieldSession) retryClue(d storyDef, t trailState) string {
	step := f.Marks["retry:"+detourID(d.ID)]
	if step < 1 || step > len(d.Detour.Retries) || t.status() != "active" || t.count != 0 {
		return ""
	}
	restart := "Start again"
	if f.requestedHint(d, t) == "" {
		restart += " • " + d.Detour.Stops[t.next].Name
	}
	return fmt.Sprintf("%s\nMissed step %d • %s", restart, step, d.Detour.Retries[step-1])
}

func (f *fieldSession) detourOption(site fieldSite) (option, bool) {
	o := option{ID: site.ID, Label: site.Name}
	id := f.errandID()
	if id == "" || !strings.HasPrefix(site.ID, detourID(id)+"_") {
		return o, false
	}
	d := f.story(id)
	t := f.trail(d)
	if site.ID == stopID(id, 0) {
		o.Label = "Talk to " + d.Detour.Host
		if f.hasKeepsake(id) {
			o.Label = "Show " + d.Detour.Host + " the " + d.Detour.Hollow.Keepsake.Item
		}
		return o, true
	}
	if t.done || !t.active || t.ready {
		return o, false
	}
	for n := 1; n <= 3; n++ {
		if site.ID == stopID(id, n) {
			if task := f.detourTask(d, site.ID); task.Action != "" {
				o.Label = task.Action
			}
			if d.Detour.Bakery != nil && t.load {
				o.Label = "Deliver bread"
			}
			if d.Detour.Mode == "ferry" && !t.load {
				return o, d.Detour.Spring != nil && t.mask&(1<<(n-1)) != 0
			}
			return o, d.Detour.Mode == "links" || d.Detour.Mode == "order" || t.mask&(1<<(n-1)) == 0
		}
	}
	return o, false
}

func (f *fieldSession) brushCard() *councilCard {
	id := f.errandID()
	site := f.place(f.meeting.brushSite)
	if id == "" || !f.near(site) || f.inBattle() || f.Marks["work:"+site.ID] != 1 {
		return nil
	}
	if _, ok := f.detourOption(site); !ok {
		return nil
	}
	b := f.meeting.brush
	card := &councilCard{Brush: true, HeroID: id, Name: f.story(id).Detour.Name, Place: site.Name, Clue: b.Clue, Question: b.Question, Response: f.meeting.puzzleHint}
	for i, choice := range b.Choices {
		card.Replies = append(card.Replies, answer{ID: fmt.Sprintf("brush:%s:%d", site.ID, i), Label: choice})
	}
	return card
}

func (f *fieldSession) brushReply(c *councilCard, action string) {
	site, b := f.meeting.brushSite, f.meeting.brush
	for i, choice := range c.Replies {
		if "reply:"+choice.ID != action {
			continue
		}
		if i != b.Correct {
			f.meeting.puzzleHint = b.Hint
			return
		}
		f.Marks["work:"+site] = 2
		f.meeting = questMeeting{}
		f.Progress.Message = b.Success + " • " + f.detourTask(f.story(c.HeroID), site).Action
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: site})
		f.dirty = true
		return
	}
}

func (p *detourPlan) signals(mask, visible int, separator string) []string {
	var lines []string
	for i, stop := range p.Stops[1:] {
		if visible&(1<<i) == 0 {
			continue
		}
		state := p.DarkLabel
		if mask&(1<<i) != 0 {
			state = p.LitLabel
		}
		lines = append(lines, stop.Name+separator+state)
	}
	return lines
}

func (f *fieldSession) visitDetour(site fieldSite) {
	if _, ok := f.detourOption(site); !ok || !f.near(site) || f.inBattle() {
		return
	}
	d := f.story(f.errandID())
	p := d.Detour
	t := f.trail(d)
	key := detourID(d.ID)
	n := 0
	for i := range p.Stops {
		if site.ID == stopID(d.ID, i) {
			n = i
			break
		}
	}
	if n == 0 {
		f.meeting.returningKeepsake = f.hasKeepsake(d.ID)
		f.detourHost = d.ID
		f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
		return
	}
	f.dirty = true
	if p.Spring != nil && !t.load {
		f.Marks["load:"+key] = 1
		f.Progress.Message = p.Carry + " • " + p.Tasks[0].Action
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: site.ID})
		return
	}
	if len(p.Tasks) > 1 {
		mark := "work:" + site.ID
		if p.Stops[n].Brush != nil && f.Marks[mark] < 2 {
			f.Marks[mark] = 1
			f.meeting = questMeeting{brushSite: site.ID, brush: p.Stops[n].Brush}
			f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
			return
		}
		f.Marks[mark]++
		if f.Marks[mark] < len(p.Tasks) {
			action := f.detourTask(d, site.ID).Action
			f.Progress.Message = site.Name + " • " + action
			if p.Mode == "survey" && t.count == 1 {
				f.Progress.Message = action + " here to spare " + f.surveyPreview(d, t, n, " · ")
			}
			f.events = append(f.events, fieldEvent{Kind: "chime", Target: site.ID})
			return
		}
		delete(f.Marks, mark)
	}
	delete(f.Marks, "hint:"+key)
	line := p.Stops[n].Line
	bit := 1 << (n - 1)
	switch p.Mode {
	case "links":
		changed := p.Links[n-1]
		f.Marks["lit:"+key] ^= changed
		line = strings.Join(p.signals(f.Marks["lit:"+key], changed, " "), " · ")
	case "order":
		if n != t.next {
			f.Marks["order:"+key] = 0
			f.Marks["lit:"+key] = 0
			f.Marks["retry:"+key] = t.count + 1
			line = f.retryClue(d, f.trail(d))
		} else {
			delete(f.Marks, "retry:"+key)
			f.Marks["order:"+key]++
			f.Marks["lit:"+key] |= bit
		}
	default:
		f.Marks["lit:"+key] |= bit
		delete(f.Marks, "route:"+key)
		if p.Mode == "ferry" {
			delete(f.Marks, "load:"+key)
			if p.Bakery != nil {
				if t.count == 0 {
					f.Marks["first_basket:"+key] = n
					line = p.Stops[n].FirstBasket.Line
				}
				line = fmt.Sprintf("%s · %d/%d delivered. %s", site.Name, t.count+1, t.goal, line)
			}
			if p.Spring != nil && t.count+1 < t.goal {
				line += " • " + p.Spring.Action
			}
		}
	}
	if !f.HideObjective {
		if f.trail(d).ready {
			line = "Return to " + p.Host + " • " + line
		} else if p.Bakery != nil {
			next, _ := f.bakeryProgress(d)
			line += " • " + f.bakeryObjective(d, next)
		}
	}
	f.Progress.Message = line
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: site.ID})
}

func workID(id string, n int) string {
	return fmt.Sprintf("%s_work_%d", detourID(id), n)
}

func (f *fieldSession) bakerySite(site fieldSite) (bakerySite, bool) {
	id := f.errandID()
	if id == "" || site.Kind != "detour_work" {
		return bakerySite{}, false
	}
	d := f.story(id)
	b := d.Detour.Bakery
	t := f.trail(d)
	if b == nil || t.status() != "active" || t.load {
		return bakerySite{}, false
	}
	key := detourID(id)
	wheat, flour := f.Marks["wheat:"+key], f.Marks["flour:"+key]
	for n, job := range b.Sites {
		if site.ID != workID(id, n) {
			continue
		}
		switch n {
		case 2:
			return job, wheat >= b.Sheaves
		case 3:
			return job, flour > 0
		default:
			left := b.Capacity - f.Marks["cut:"+site.ID]
			job.Remaining = left
			return job, left > 0 && wheat < (t.goal-t.count-flour)*b.Sheaves
		}
	}
	return bakerySite{}, false
}

func (f *fieldSession) detourSiteHint(site fieldSite) string {
	id := f.errandID()
	if id == "" || !strings.HasPrefix(site.ID, detourID(id)+"_") {
		return ""
	}
	d := f.story(id)
	p := d.Detour
	t := f.trail(d)
	switch t.status() {
	case "done":
		return ""
	case "offer":
		return "Talk to " + p.Host + " to start"
	case "ready":
		return "Return to " + p.Host + " for your reward"
	}
	if site.Kind == "detour" && (p.Mode != "ferry" || t.load) {
		for i := 1; i < len(p.Stops); i++ {
			if site.ID == stopID(id, i) && t.mask&(1<<(i-1)) != 0 {
				if p.Survey != "" {
					var options []string
					for j, stop := range p.Stops[1:] {
						if t.mask&(1<<j) == 0 {
							options = append(options, stop.Name)
						}
					}
					return "Completed · Choose " + strings.Join(options, " or ")
				}
				return "Already helped · Visit " + p.Stops[t.next].Name
			}
		}
	}
	if b := p.Bakery; b != nil {
		if t.load {
			return "Deliver bread to " + p.Stops[t.next].Name
		}
		n, _ := f.bakeryProgress(d)
		if f.Marks["cut:"+site.ID] >= b.Capacity {
			return "Bed empty · " + f.bakeryObjective(d, n)
		}
		return f.bakeryObjective(d, n)
	}
	if p.Mode == "ferry" && !t.load {
		return "Refill at " + p.Stops[t.next].Name
	}
	return ""
}

func (f *fieldSession) bakeryProgress(d storyDef) (int, string) {
	key := detourID(d.ID)
	b := d.Detour.Bakery
	wheat, flour := f.Marks["wheat:"+key], f.Marks["flour:"+key]
	next := 0
	switch {
	case flour > 0:
		next = 3
	case wheat >= b.Sheaves:
		next = 2
	case f.Marks["cut:"+workID(d.ID, 0)] >= b.Capacity:
		next = 1
	case f.Marks["cut:"+workID(d.ID, 1)] < b.Capacity && f.errandOrigin(d).dist(f.place(workID(d.ID, 1)).point) < f.errandOrigin(d).dist(f.place(workID(d.ID, 0)).point):
		next = 1
	}
	return next, fmt.Sprintf("Wheat %d · Flour %d", wheat, flour)
}

func (f *fieldSession) bakeryPlan(d storyDef, t trailState) string {
	b := d.Detour.Bakery
	key := detourID(d.ID)
	baskets := t.goal - t.count
	sacks := baskets - f.Marks["flour:"+key]
	sheaves := sacks*b.Sheaves - f.Marks["wheat:"+key]
	var tasks []string
	add := func(site, count int) {
		if count > 0 {
			tasks = append(tasks, fmt.Sprintf("%s ×%d", b.Sites[site].Action, count))
		}
	}
	add(0, sheaves)
	add(2, sacks)
	add(3, baskets)
	return "Still to do · " + strings.Join(tasks, " · ")
}

func (f *fieldSession) bakeryObjective(d storyDef, n int) string {
	b := d.Detour.Bakery
	site := b.Sites[n]
	if n < 2 {
		return fmt.Sprintf("%s %d/%d · %s", site.Action, f.Marks["wheat:"+detourID(d.ID)], b.Sheaves, site.Name)
	}
	return site.Action + " · " + site.Name
}

func (f *fieldSession) bake(site fieldSite) {
	job, ok := f.bakerySite(site)
	if !ok || !f.near(site) || f.inBattle() {
		return
	}
	d := f.story(f.errandID())
	key := detourID(d.ID)
	switch site.ID {
	case workID(d.ID, 2):
		f.Marks["wheat:"+key] -= d.Detour.Bakery.Sheaves
		f.Marks["flour:"+key]++
	case workID(d.ID, 3):
		f.Marks["flour:"+key]--
		f.Marks["load:"+key] = 1
	default:
		f.Marks["cut:"+site.ID]++
		f.Marks["wheat:"+key]++
		job.Action = fmt.Sprintf("%s · %d left", site.Name, job.Remaining-1)
	}
	next, work := f.bakeryProgress(d)
	f.Progress.Message = job.Action + " • " + work
	if t := f.trail(d); t.load {
		f.Progress.Message = d.Detour.Carry
		if !f.HideObjective {
			f.Progress.Message += " • Deliver to " + d.Detour.Stops[t.next].Name
			if t.goal-t.count > 1 && !t.directed {
				f.Progress.Message += " or choose another island in the journal"
			}
		}
	} else if !f.HideObjective && site.ID != workID(d.ID, next) {
		f.Progress.Message += " • " + f.bakeryObjective(d, next)
	}
	f.dirty = true
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: site.ID})
}

func (f *fieldSession) refugeSeed(stock string) seedKind {
	for _, seed := range f.economy.Seeds {
		if seed.Stock != "" && seed.Stock == stock {
			return seed
		}
	}
	return seedKind{}
}

func (f *fieldQuests) firstBasket(d storyDef) *detourStop {
	key := detourID(d.ID)
	n := f.Marks["first_basket:"+key]
	if n < 1 || n >= len(d.Detour.Stops) || f.Marks["lit:"+key]&(1<<(n-1)) == 0 || d.Detour.Stops[n].FirstBasket == nil {
		return nil
	}
	return &d.Detour.Stops[n]
}

func (f *fieldQuests) detourRequest(d storyDef) string {
	if stop := f.firstBasket(d); stop != nil {
		return stop.FirstBasket.Request
	}
	return d.Detour.OpeningRequest
}

func (f *fieldSession) detourBonus(d storyDef, t trailState) (string, string) {
	if d.Detour.Bakery != nil {
		if stop := f.firstBasket(d); stop != nil {
			item := stop.FirstBasket.Item
			return item, stop.Name + " · " + f.material(item).Name + "\n" + stop.FirstBasket.Tip
		}
		if t.count > 0 || t.done {
			return "", ""
		}
		options := []string{"First basket bonus"}
		for _, stop := range d.Detour.Stops[1:] {
			options = append(options, stop.Name+" · "+f.material(stop.FirstBasket.Item).Name)
		}
		return "", strings.Join(options, "\n")
	}
	item, options := f.refugeOptions(d, t, " · ")
	if options != "" && !t.ready {
		options = "Seed for the site you spare\n" + options
	}
	return item, options
}

func (f *fieldSession) refugeOptions(d storyDef, t trailState, separator string) (string, string) {
	if d.Detour.Mode != "survey" || t.done && f.Marks["refuge:"+detourID(d.ID)] == 0 {
		return "", ""
	}
	var options []string
	var item string
	for i, stop := range d.Detour.Stops[1:] {
		if t.mask&(1<<i) == 0 {
			item = stop.Refuge
			options = append(options, fmt.Sprintf("%s%s%s · Farming %d", stop.Name, separator, f.material(item).Name, f.refugeSeed(item).Level))
		}
	}
	if len(options) == 1 && t.ready {
		return item, options[0]
	}
	return "", strings.Join(options, "\n")
}

func (f *fieldSession) surveyPreview(d storyDef, t trailState, n int, separator string) string {
	t.mask |= 1 << (n - 1)
	t.ready = true
	_, preview := f.refugeOptions(d, t, separator)
	return preview
}

func (f *fieldSession) localStopRecord(d storyDef, t trailState, description string) string {
	p := d.Detour
	var pending, outcomes []string
	for i, stop := range p.Stops[1:] {
		if t.mask&(1<<i) != 0 {
			label := stop.Name
			if p.Bakery != nil {
				label = "Delivered to " + label
			}
			outcomes = append(outcomes, label+" · "+stop.Line)
		} else if t.status() == "active" {
			if p.Mode == "gather" {
				task := f.detourTask(d, stopID(d.ID, i+1))
				pending = append(pending, stop.Name+" · "+task.Action)
			} else {
				pending = append(pending, stop.Name)
			}
		}
	}
	firstBasket := p.Bakery != nil && t.load && t.count == 0
	if len(pending) > 0 && !firstBasket {
		if p.Mode == "ferry" {
			pending = []string{"Still waiting · " + strings.Join(pending, ", ")}
		}
		description = strings.Join(pending, "\n") + "\n" + description
	}
	return strings.Join(append([]string{description}, outcomes...), "\n")
}

func journeyReminder(d storyDef) string {
	return d.Fellow.Title + " stays active. You can pause it in the journal."
}

func (f *fieldSession) leadsToOpening(d storyDef) bool {
	return f.soloID() == d.ID && f.Visiting == "" && f.Chapters[d.ID] == 0 && !f.completedOrigin(d.ID)
}

func (f *fieldSession) detourClosing(d storyDef) string {
	if f.leadsToOpening(d) {
		return d.Detour.Finish + "\n" + d.Detour.OpeningLead
	}
	return d.Detour.Finish
}

func (t trailState) canChooseStop(p *detourPlan) bool {
	return p != nil && t.status() == "active" && (p.Mode == "gather" || p.Mode == "ferry" && t.load)
}

func (f *fieldSession) trackDetourStop(site string) {
	id := f.errandID()
	if id == "" {
		return
	}
	d := f.story(id)
	t := f.trail(d)
	if !t.canChooseStop(d.Detour) {
		return
	}
	for n := 1; n < len(d.Detour.Stops); n++ {
		if site == stopID(id, n) && t.mask&(1<<(n-1)) == 0 {
			f.journalAction("pin:" + detourID(id))
			f.Marks["route:"+detourID(id)] = n
			f.Progress.Message = "Tracking " + d.Detour.Stops[n].Name
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) completedErrands(frame *fieldFrame) {
	local := f.errandID()
	for _, d := range f.storyDefs {
		if d.ID != local && f.fellowGift(d.ID) != "" {
			f.fellowEntry(d, frame)
		}
		if !f.done(detourID(d.ID)) || frame.Detour != nil && frame.Detour.Host == stopID(d.ID, 0) {
			continue
		}
		var archive fieldFrame
		f.detourFrame(d, &archive)
		frame.Quests = append(frame.Quests, archive.Quests...)
	}
}

func (f *fieldSession) detourFrame(d storyDef, frame *fieldFrame) {
	t := f.trail(d)
	p := d.Detour
	flexible := p.Mode == "gather" || p.Mode == "ferry"
	if !t.directed && t.canChooseStop(p) {
		for n := 1; n <= t.goal; n++ {
			id := stopID(d.ID, n)
			if slices.ContainsFunc(frame.Nearby, func(o fieldOption) bool { return o.ID == id }) {
				t.next = n
				break
			}
		}
	}
	aim := p.Stops[t.next]
	dest := stopID(d.ID, t.next)
	frame.Detour = &detourView{Work: f.detourWork(d, t), Speaker: p.Host, Host: stopID(d.ID, 0), Status: t.status(), Destination: dest, Lit: t.mask, Complete: t.done}
	if b := p.Bakery; b != nil {
		frame.Detour.Capacity = b.Capacity
		frame.Detour.Harvest = make(map[string]int, 2)
		for i := range 2 {
			id := workID(d.ID, i)
			frame.Detour.Harvest[id] = f.Marks["cut:"+id]
		}
	}
	if p.Mode == "ferry" && t.active && t.load && !t.done && !t.ready {
		frame.Detour.Cargo = d.ID
	}
	row := journalEntry{Local: true, Offer: t.status() == "offer", Region: f.almanac.Places[d.ID].Name, Level: p.Level, ID: detourID(d.ID), Name: p.Name, Description: p.Hook, Objective: aim.Name, Progress: fmt.Sprintf("%d / %d", t.count, t.goal), Reward: f.detourReward(d), Done: t.done}
	if !t.done {
		if p.Mode == "survey" && t.ready {
			if item, _ := f.detourBonus(d, t); item != "" {
				row.Reward += fmt.Sprintf(" (Farming %d)", f.refugeSeed(item).Level)
			}
		}
		row.Reward += " • Choose " + f.slotLabel(p.Rewards[0].Slot) + " or " + f.slotLabel(p.Rewards[1].Slot)
	}
	if t.active {
		row.Description = p.Help
		if clue := f.retryClue(d, t); clue != "" {
			row.Description = clue + "\n" + row.Description
		}
		if !flexible && frame.Detour.Work != "" {
			separator := " • "
			if p.Mode == "order" || p.Mode == "survey" {
				separator = "\n"
				if t.ready {
					row.Description = p.Ready
				}
			}
			row.Description = frame.Detour.Work + separator + row.Description
		}
	}
	if t.load {
		row.Description = p.Carry + ". " + row.Description
	}
	if t.done {
		frame.Detour.Destination = ""
		row.Description = f.detourClosing(d)
		h := p.Hollow
		switch {
		case f.hasKeepsake(d.ID):
			frame.Detour.Status = "ready"
			row.Description += "\nShow " + p.Host + " the " + h.Keepsake.Item + " from " + h.Name + "."
		case f.done("keepsake_" + d.ID):
			row.Description += "\n" + h.Keepsake.Title + " · " + h.Keepsake.Finish
		default:
			row.Description += "\n" + p.Host + " lost a " + h.Keepsake.Item + ". Search " + h.Cache + " in " + h.Name + "."
		}
		if stop := f.firstBasket(d); stop != nil {
			row.Description += "\n" + stop.FirstBasket.Tip
		}
		row.Progress = "Complete"
		row.Objective = ""
	} else if (p.Puzzle != "" || p.Survey != "") && t.status() == "active" {
		frame.Detour.MapClue = p.MapClue
		frame.Detour.Destination = ""
		for n := 1; n <= 3; n++ {
			if p.Survey != "" && t.mask&(1<<(n-1)) != 0 {
				continue
			}
			id := stopID(d.ID, n)
			frame.Detour.Stations = append(frame.Detour.Stations, id)
			for i, site := range frame.Nearby {
				if site.ID != id {
					continue
				}
				if p.Mode == "links" {
					changed := p.Links[n-1]
					frame.Nearby[i].Preview = strings.Join(p.signals(t.mask^changed, changed, " → "), "\n")
				} else if p.Survey != "" && t.count == 1 && f.Marks["work:"+id] == len(p.Tasks)-1 {
					frame.Nearby[i].Preview = "Spare " + f.surveyPreview(d, t, n, "\n")
				}
			}
		}
		if p.Survey != "" {
			row.Objective = p.Survey
			_, options := f.detourBonus(d, t)
			row.Description += "\n" + options
		} else {
			row.Objective = p.Puzzle
			if hint := f.requestedHint(d, t); hint != "" {
				row.Description = p.Host + " • " + hint + "\n" + row.Description
			} else {
				row.Description += " • Ask " + p.Host + " for a hint."
			}
		}
	} else {
		if p.Bakery != nil && t.status() == "active" && !t.load {
			n, work := f.bakeryProgress(d)
			dest = workID(d.ID, n)
			frame.Detour.Work = work
			frame.Detour.Destination = dest
			row.Description = p.Bakery.Sites[n].Hint + "\n" + work + "\n" + f.bakeryPlan(d, t)
			row.Subtask = true
			row.Objective = f.bakeryObjective(d, n)
		} else if p.Bakery != nil && t.load && !t.ready {
			row.Objective = "Deliver to " + aim.Name
			_, stock := f.bakeryProgress(d)
			row.Description = p.Carry + " · " + stock
		}
		if p.Spring != nil && t.status() == "active" && !t.load {
			row.Objective = p.Spring.Action + " · " + aim.Name
		} else if flexible && t.status() == "active" && p.Bakery == nil {
			row.Objective = f.detourTask(d, dest).Action + " · " + aim.Name
		}
		row.Label = "Go to " + row.Objective
		if flexible && t.active && !t.ready {
			row.Label = row.Objective
		}
		row.Action = "use:" + dest
		row.Ready = t.ready
		if t.ready {
			if flexible || p.Mode == "survey" || p.Mode == "links" {
				row.Description = p.Ready
			}
			row.TurnIn = p.Host
			row.TurnInPlace = aim.Name
			row.Label = "Return to " + p.Host
			row.Objective = row.Label + " · " + aim.Name
		}
	}
	if p.Mode == "links" && t.active && !t.done {
		row.Description = strings.Join(p.signals(t.mask, 7, " · "), "\n") + "\n" + row.Description
	}
	if t.canChooseStop(p) && f.errandID() == d.ID {
		for n := 1; n < len(p.Stops); n++ {
			if n != t.next && t.mask&(1<<(n-1)) == 0 {
				option := fieldOption{ID: stopID(d.ID, n), Label: p.Stops[n].Name}
				if gift := p.Stops[n].FirstBasket; gift != nil && t.count == 0 {
					option.Preview = f.material(gift.Item).Name
				}
				row.Stops = append(row.Stops, option)
			}
		}
	}
	if p.Bakery != nil && !t.done {
		if stop := f.firstBasket(d); stop != nil {
			row.Description += "\n" + stop.FirstBasket.Line
		} else if !t.load && t.count == 0 && t.status() == "active" {
			oven := workID(d.ID, 3)
			for i, nearby := range frame.Nearby {
				if nearby.ID == oven {
					_, frame.Nearby[i].Preview = f.detourBonus(d, t)
					break
				}
			}
		} else if gift := aim.FirstBasket; gift != nil && t.load && t.count == 0 {
			row.Description = fmt.Sprintf("First delivery to %s earns %s.\n%s\n%s", aim.Name, f.material(gift.Item).Name, gift.Tip, row.Description)
			for i, nearby := range frame.Nearby {
				for n, stop := range p.Stops {
					if stop.FirstBasket != nil && nearby.ID == stopID(d.ID, n) {
						frame.Nearby[i].Preview = stop.Name + "\nAt turn-in · " + f.material(stop.FirstBasket.Item).Name
						break
					}
				}
			}
		}
	}
	if t.active && flexible {
		row.Description = f.localStopRecord(d, t, row.Description)
	}
	if t.active && p.Mode == "survey" && t.ready {
		var names []string
		for i, stop := range p.Stops[1:] {
			if t.mask&(1<<i) != 0 {
				names = append(names, stop.Name)
			}
		}
		if len(names) > 0 {
			row.Description = "Completed · " + strings.Join(names, ", ") + "\n" + row.Description
		}
	}
	if p.Mode == "survey" && t.ready && t.count == t.goal {
		n := bits.TrailingZeros(uint(7^t.mask)) + 1
		frame.Detour.Roost = stopID(d.ID, n)
		row.Description = p.Nest + " " + p.Stops[n].Name + ".\n" + row.Description
	}
	if !t.done && f.Refill[hollowChest(d.ID)] == 1 {
		row.Description += "\nAfter this errand, show " + p.Host + " the " + p.Hollow.Keepsake.Item + " from " + p.Hollow.Name + "."
	}
	frame.Quests = append([]journalEntry{row}, frame.Quests...)
	if d.ID == f.errandID() && f.hasKeepsake(d.ID) {
		frame.Detour.Destination = frame.Detour.Host
		frame.Quests = append([]journalEntry{f.keepsakeEntry(d)}, frame.Quests...)
	} else if t.done && f.done("keepsake_"+d.ID) {
		k := p.Hollow.Keepsake
		frame.Quests = append(frame.Quests, journalEntry{
			ID: "keepsake_" + d.ID, Name: k.Title, Region: row.Region, Level: row.Level,
			Local: true, Done: true, Previous: row.ID, Progress: "Complete",
			Description: "You returned the " + k.Item + " to " + p.Host + ".\n" + k.Finish,
		})
	}
}

func (f *fieldSession) keepsakeEntry(d storyDef) journalEntry {
	p := d.Detour
	k := p.Hollow.Keepsake
	label := "Return to " + p.Host
	return journalEntry{
		ID: "keepsake_" + d.ID, Name: k.Title, Region: f.almanac.Places[d.ID].Name, Level: p.Level,
		Local: true, Ready: true, Progress: "1 / 1", Reward: fmt.Sprintf("%d gold", k.Gold),
		Description: "Show " + p.Host + " the " + k.Item + " from " + p.Hollow.Name + ".",
		TurnIn:      p.Host, TurnInPlace: p.Stops[0].Name, Label: label,
		Objective: label + " · " + p.Stops[0].Name, Action: "use:" + stopID(d.ID, 0),
	}
}

func (t trailState) status() string {
	switch {
	case t.done:
		return "done"
	case t.ready:
		return "ready"
	case t.active:
		return "active"
	default:
		return "offer"
	}
}

func (f *fieldSession) detourPayout(d storyDef) (int, int, string) {
	p := d.Detour
	key := detourID(d.ID)
	prize := f.Marks["prize:"+key]
	if prize < 1 || prize > len(p.Rewards) {
		if f.Marks[key] > 0 && d.ID != f.errandID() {
			return f.homelandXP(d.ID, p.Level, p.XP), p.Gold, ""
		}
		return f.questXP(p.Level, p.XP), p.Gold, ""
	}
	name := f.slotLabel(p.Rewards[prize-1].Slot)
	if paid, ok := f.PaidQuests[key]; ok {
		if _, gear, found := strings.Cut(paid.Loot, " • "); found {
			name = gear
		}
		return paid.XP, paid.Gold, name
	}
	gold := p.LegacyGold
	if gold == 0 {
		gold = p.Gold
	}
	return f.Marks["paid_xp:"+key], gold, name
}

func (f *fieldSession) detourReward(d storyDef) string {
	p := d.Detour
	xp, gold, gear := f.detourPayout(d)
	reward := fmt.Sprintf("%d gold • %s ×2", gold, f.material(p.Item).Name)
	if item, _ := f.detourBonus(d, f.trail(d)); item != "" {
		reward += " + " + f.material(item).Name
	}
	if gear != "" {
		reward += " • " + gear
	}
	if p.XP > 0 {
		return fmt.Sprintf("%d XP • %s", xp, reward)
	}
	return reward
}

func (f *fieldSession) hasKeepsake(id string) bool {
	return f.Refill[hollowChest(id)] == 1 && f.done(detourID(id)) && !f.done("keepsake_"+id)
}

func (f *fieldSession) keepsakeCard(d storyDef) *councilCard {
	p := d.Detour
	k := p.Hollow.Keepsake
	c := &councilCard{
		Quest: k.Title, Name: p.Host, HeroID: d.ID, Clue: k.Offer,
		Question: "Return the " + k.Item + " from " + p.Hollow.Name + " to " + p.Host + ".",
		Reward:   fmt.Sprintf("%d gold", k.Gold), Response: "Ready to return",
		Errand:  &errandDetails{Status: "ready", Level: p.Level, Gold: k.Gold},
		Replies: []answer{{ID: "detour:" + d.ID + ":return", Label: "Return keepsake"}},
	}
	if f.done("keepsake_" + d.ID) {
		c.Solved, c.Clue, c.Response = true, k.Finish, "Keepsake returned"
		c.Question = "You returned the " + k.Item + " to " + p.Host + "."
		c.Errand.Status, c.Replies = "done", []answer{}
	}
	return c
}

func (f *fieldSession) detourCard() *councilCard {
	id := f.detourHost
	if id == "" || id != f.errandID() || f.inBattle() || !f.near(f.place(stopID(id, 0))) {
		return nil
	}
	d := f.story(id)
	p := d.Detour
	t := f.trail(d)
	if f.meeting.returningKeepsake && t.done && f.Refill[hollowChest(id)] == 1 {
		return f.keepsakeCard(d)
	}
	c := &councilCard{Quest: p.Name, Name: p.Host, HeroID: id, Clue: p.Hook, Question: p.Help, Response: fmt.Sprintf("%d / %d", t.count, t.goal), Reward: f.detourReward(d), Solved: t.done, Replies: []answer{}}
	item := f.material(p.Item)
	c.Errand = &errandDetails{Work: f.detourWork(d, t), XP: f.questXP(p.Level, p.XP), Level: p.Level, Gold: p.Gold, Item: item.Name, Icon: item.Icon, Description: item.Description, Quantity: 2, Lit: t.mask, Count: t.count, Goal: t.goal, Status: t.status()}
	if t.done {
		c.Errand.Training = f.PaidQuests[detourID(id)].Training
	} else {
		c.Errand.Training = f.questTraining(p.Level, p.XP)
	}
	_, c.Errand.Bonus = f.detourBonus(d, t)
	if t.status() == "offer" || t.status() == "ready" {
		c.Errand.Choices = f.errandChoices(d)
	}
	switch p.Mode {
	case "links":
		c.Errand.Steps = p.signals(t.mask, 7, " · ")
	case "ferry", "gather":
		for _, stop := range p.Stops[1:] {
			c.Errand.Steps = append(c.Errand.Steps, stop.Name)
		}
	}
	if t.load {
		c.Errand.Cargo = p.Carry
	}
	reply := func(action, label string) {
		c.Replies = append(c.Replies, answer{ID: "detour:" + id + ":" + action, Label: label})
	}
	switch t.status() {
	case "done":
		c.Errand.XP, c.Errand.Gold, c.Errand.Received = f.detourPayout(d)
		gearID := errandGearID(id)
		for _, g := range f.Equipment {
			if g.ID == gearID {
				f.showGearReceipt(c.Errand, g)
				break
			}
		}
		c.Clue = f.detourClosing(d)
		if f.hasKeepsake(id) {
			c.Clue += "\nSpeak to " + p.Host + " again about the " + p.Hollow.Keepsake.Item + "."
		} else if f.done("keepsake_" + id) {
			c.Clue = p.Hollow.Keepsake.Finish
		}
		if f.leadsToOpening(d) {
			if run, _ := f.activeFellow(); run != nil {
				c.Errand.Work = journeyReminder(d)
			} else {
				c.Errand.NextStory = d.Name + "\n" + d.Steps[0][1]
			}
		}
		c.Question = ""
		c.Response = "Quest complete • Reward collected"
	case "offer":
		reply("accept", "Accept quest")
	case "ready":
		c.Clue = p.Ready
		c.Question = ""
		c.Response += " • Ready to turn in"
		for _, choice := range c.Errand.Choices {
			reply("complete:"+choice.ID, "Complete quest")
		}
	case "active":
		c.Clue = p.Active
		switch {
		case p.Puzzle != "":
			if clue := f.retryClue(d, t); clue != "" {
				c.Clue = clue
			}
			if hint := f.requestedHint(d, t); hint != "" {
				if c.Errand.Work != "" {
					c.Errand.Work += "\n"
				}
				c.Errand.Work += hint
			} else {
				reply("hint", "Ask for a hint")
			}
		case t.load:
			if p.Bakery != nil {
				c.Question = "Deliver to " + p.Stops[t.next].Name
			}
			c.Response += " • " + p.Carry
		case p.Bakery != nil:
			n, work := f.bakeryProgress(d)
			c.Errand.Work = work
			c.Clue = p.Bakery.Sites[n].Hint
			c.Question = f.bakeryObjective(d, n)
			c.Response += " • " + c.Errand.Work
		case p.Spring != nil:
			reply("refill", p.Spring.Action)
		case t.next == 0:
			c.Response += " • Pick up another load"
			reply("refill", "Pick up another load")
		}
	}
	return c
}

func (f *fieldSession) detourReply(c *councilCard, action string) {
	if c.Errand == nil || c.HeroID != f.detourHost || c.HeroID != f.errandID() {
		return
	}
	selected := -1
	for i, r := range c.Replies {
		if action == "reply:"+r.ID {
			selected = i
			break
		}
	}
	if selected < 0 {
		return
	}
	d := f.story(c.HeroID)
	key := detourID(d.ID)
	p := d.Detour
	switch {
	case action == "reply:detour:"+d.ID+":return" && f.hasKeepsake(d.ID):
		k := p.Hollow.Keepsake
		id := "keepsake_" + d.ID
		f.questItem("done:"+id, 1)
		delete(f.Marks, "track:"+key)
		f.Gold += k.Gold
		f.questReceipt(id, k.Title, 0, k.Gold, "", "", "")
		f.Progress.Message = k.Title + " • +" + c.Reward
	case action == "reply:detour:"+d.ID+":hint":
		t := f.trail(d)
		f.Marks["hint:"+key] = t.next
		f.dirty = true
		f.Progress.Message = p.Host + " • " + f.requestedHint(d, t)
	case c.Errand.Status == "ready" && selected < len(p.Rewards) && f.trail(d).status() == "ready":
		gear := f.errandGear(d, f.hero(f.Lineup[f.Leader]), p.Rewards[selected])
		loot := f.material(p.Item).Name + " ×2"
		if item, _ := f.detourBonus(d, f.trail(d)); item != "" {
			f.give(item, 1)
			if p.Mode == "survey" {
				f.Marks["refuge:"+key] = 1
			}
			loot += " + " + f.material(item).Name
		}
		f.storeGear(gear)
		f.questItem("done:"+key, 1)
		f.Gold += p.Gold
		f.give(p.Item, 2)
		delete(f.Marks, "track:"+key)
		xp, training := f.awardQuestXP(p.Level, p.XP)
		f.Marks["prize:"+key] = selected + 1
		f.Marks["paid_xp:"+key] = xp
		f.questReceipt(key, p.Name, xp, p.Gold, loot+" • "+gear.Name, training, gear.ID)
		f.Progress.Message = p.Finish + " • +" + c.Reward + " • " + gear.Name
	case action == "reply:detour:"+d.ID+":accept" || action == "reply:detour:"+d.ID+":refill":
		if !f.trail(d).active {
			f.FirstSteps = false
			f.questItem(key, 1)
			delete(f.Marks, "track:"+fellowID(d.ID, 0))
			delete(f.Marks, "track:"+rarePrefix+d.ID)
			if run, _ := f.activeFellow(); run != nil {
				run.DeferDetour = false
			}
			f.clearProjectTrack(d.ID)
			f.Marks["track:"+key] = 1
		}
		if p.Mode == "ferry" && p.Bakery == nil {
			f.Marks["load:"+key] = 1
		}
		f.Progress.Message = p.Stops[0].Line
		f.dirty = true
	}
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: stopID(d.ID, 0)})
}
