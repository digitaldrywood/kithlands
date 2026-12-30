package main

import (
	"fmt"
	"strings"
)

// Keep a short company history. The item name is the actual roll, even after
// the player sells, equips or upgrades the original item.
type questPayout struct {
	PracticeTrade string `json:"practice_trade,omitempty"`
	Student       string `json:"student,omitempty"`
	GearHeroID    string `json:"gear_hero_id,omitempty"`
	GearID        string `json:"gear_id,omitempty"`
	Training      string `json:"training,omitempty"`
	Name          string `json:"name"`
	Loot          string `json:"loot,omitempty"`
	XP            int    `json:"xp,omitempty"`
	Gold          int    `json:"gold,omitempty"`
}

func (paid questPayout) summary() string {
	unit := "XP"
	if paid.Training != "" {
		unit = "company XP"
	}
	text := fmt.Sprintf("%d %s", paid.XP, unit)
	if paid.Gold != 0 {
		text += fmt.Sprintf(" · %d gold", paid.Gold)
	}
	if paid.Loot != "" {
		text += " · " + paid.Loot
	}
	if paid.Training != "" {
		text += "\nTraining · " + paid.Training
	}
	return text
}

func (f *fieldSession) journalPrize(level, base, gold int, loot string) string {
	return questPayout{
		XP:       f.questXP(level, base),
		Gold:     gold,
		Loot:     loot,
		Training: f.questTraining(level, base),
	}.summary()
}

func (f *fieldSession) recordPayout(id string, paid questPayout) {
	if f.PaidQuests == nil {
		f.PaidQuests = make(map[string]questPayout)
	}
	f.PaidQuests[id] = paid
}

func (f *fieldSession) travelReward(id, loot string) string {
	var benefit string
	switch id {
	case f.wild.Crossing.ID:
		benefit = "two shortcuts"
	case f.wild.Delta.Tale.ID:
		benefit = "packet boats"
	default:
		return loot
	}
	if loot == "" {
		return benefit
	}
	if strings.Contains(loot, benefit) {
		return loot
	}
	return loot + " · " + benefit
}

func (f *fieldSession) questReceipt(id, name string, xp, gold int, loot, training, gearID string) {
	f.questReceiptFor(id, name, xp, gold, loot, training, gearID, "")
}

func (f *fieldSession) questReceiptFor(id, name string, xp, gold int, loot, training, gearID, heroID string) {
	paid := f.receipt(name, xp, gold, f.travelReward(id, loot), training)
	if gearID != "" {
		if heroID == "" {
			heroID = f.Lineup[f.Leader]
		}
		paid.GearID, paid.GearHeroID = gearID, heroID
	}
	f.recordPayout(id, *paid)
}

func (f *fieldSession) restorePayouts() {
	if len(f.Recent) == 0 && len(f.PaidQuests) == 0 {
		return
	}
	restore := func(id, name string, done bool) {
		if _, ok := f.PaidQuests[id]; ok || !done {
			return
		}
		for _, paid := range f.Recent {
			if paid.Name == name {
				f.recordPayout(id, paid)
				return
			}
		}
	}
	for _, book := range [][]questDef{f.questBook, f.court.Dock.Homecoming, f.memories} {
		for _, q := range book {
			restore(q.ID, q.Name, f.done(q.ID))
		}
	}
	for _, q := range f.memories {
		paid := f.PaidQuests[q.ID]
		if q.Keepsake == nil || !f.done(q.ID) || paid.GearID == "" || paid.Name != q.Name || !strings.Contains(paid.Loot, q.Keepsake.Name) {
			continue
		}
		if paid.GearHeroID == "" {
			paid.GearHeroID = q.Companion
			f.recordPayout(q.ID, paid)
		}
		for i := range f.Recent {
			recent := &f.Recent[i]
			if recent.GearID == paid.GearID && recent.Name == paid.Name && recent.GearHeroID == "" {
				recent.GearHeroID = paid.GearHeroID
			}
		}
	}
	for _, d := range f.storyDefs {
		key := detourID(d.ID)
		restore(key, d.Detour.Name, f.done(key))
		keepsake := "keepsake_" + d.ID
		restore(keepsake, d.Detour.Hollow.Keepsake.Title, f.done(keepsake))
		if f.fellowGift(d.ID) != "" {
			restore(fellowID(d.ID, 0), d.Fellow.Title, true)
			if d.Fellow.PreviousTitle != "" {
				restore(fellowID(d.ID, 0), d.Fellow.PreviousTitle, true)
			}
		}
	}
	for _, r := range f.wild.Regions {
		restore(r.ID, r.Title, f.wildStep(r) == len(r.Steps))
		restore(r.Hunt.Host, r.Hunt.Title, f.done(r.Hunt.Host))
	}
	restore(lockQuest, f.court.Dock.Name, f.done(lockQuest))
	restore(f.wild.Crossing.ID, f.wild.Crossing.Title, f.Marks[passage] > 0)
	restore(f.wild.Delta.Tale.ID, f.wild.Delta.Tale.Title, f.Marks[deltaDone] > 0)
}

func (f *fieldSession) paidRewards(rows []journalEntry) {
	for i := range rows {
		row := &rows[i]
		if !row.Done {
			continue
		}
		paid, ok := f.PaidQuests[row.ID]
		if !ok {
			if f.Marks["paid_xp:"+row.ID] == 0 {
				row.Reward = ""
			}
			continue
		}
		paid.Loot = f.travelReward(row.ID, paid.Loot)
		row.Reward = paid.summary()
		row.GearID, row.GearHeroID = paid.GearID, paid.GearHeroID
	}
}

func (f *fieldSession) receipt(name string, xp, gold int, loot, training string) *questPayout {
	f.Recent = append([]questPayout{{Name: name, Loot: loot, XP: xp, Gold: gold, Training: training}}, f.Recent[:min(7, len(f.Recent))]...)
	f.dirty = true
	return &f.Recent[0]
}

// Journal preferences live with each company, including when it changes leaders.
// A blank pin follows the current campaign or the closest available turn-in.
type fieldJournal struct {
	Recent []questPayout `json:"recent,omitempty"`
	surveyPrefs
	HideObjective bool   `json:"hide_objective,omitempty"`
	Pinned        string `json:"pinned,omitempty"`
	RecipePin     string `json:"recipe_pin,omitempty"`
	RecruitSeen   bool   `json:"recruit_seen,omitempty"`
	NewRecruit    string `json:"new_recruit,omitempty"`
	FirstSteps    bool   `json:"first_steps,omitempty"`
}

// A pinned homeland errand overlays the Vale pin only while here. A return
// to camp (including a defeat or a completed story) restores the original.
func (f *fieldSession) journalView() fieldJournal {
	view := f.fieldJournal
	if f.inBellRun() {
		view.Pinned = bellQuest
	}
	if name := f.errandID(); name != "" {
		key := detourID(name)
		run, _ := f.activeFellow()
		if active := f.localErrandKey(name); active != "" && f.Marks["track:"+key] > 0 && (run == nil || !run.DeferDetour) {
			view.Pinned = active
		}
	}
	if guide := f.trackableGuide(); guide != "" && f.Marks["track:"+guide] > 0 {
		view.Pinned = guide
	}
	if hunt := f.visitingHunt(); hunt != "" && f.Marks["track:"+hunt] > 0 {
		view.Pinned = hunt
	}
	return view
}

func (q journalEntry) guidanceRank(level int) int {
	switch {
	case q.Local:
		return 0
	case q.Ready && strings.HasPrefix(q.Action, "quest:"):
		return 1
	case q.Ready:
		return 2
	}
	rank := 3
	switch {
	case q.Level > level+2:
		rank = 7
	case q.Level > 0 && q.Level < level-2:
		rank = 5
	}
	if q.Offer && !q.partyStart {
		rank++
	}
	return rank
}

func (q journalEntry) before(other journalEntry, level int) bool {
	a, b := q.guidanceRank(level), other.guidanceRank(level)
	if a != b {
		return a < b
	}
	if a < 3 {
		return a == 2 && q.TurnInDistance > 0 && (other.TurnInDistance == 0 || q.TurnInDistance < other.TurnInDistance)
	}
	if q.Recommended != other.Recommended {
		return q.Recommended
	}
	left, right := q.Level-level, other.Level-level
	if q.Level == 0 {
		left = 0
	}
	if other.Level == 0 {
		right = 0
	}
	if max(left, -left) != max(right, -right) {
		return max(left, -left) < max(right, -right)
	}
	if left != right {
		return left < right
	}
	return strings.HasPrefix(q.Action, "quest:") && !strings.HasPrefix(other.Action, "quest:")
}

func (v *fieldFrame) guidance() string {
	if v.Frontier.Active {
		return "@frontier"
	}
	if v.Story.ID != "" {
		if strings.HasPrefix(v.Pinned, "side_") || strings.HasPrefix(v.Pinned, "rare_") || strings.HasPrefix(v.Pinned, "shift_") || strings.HasPrefix(v.Pinned, "nursery_") || strings.HasPrefix(v.Pinned, "apiary_") || strings.HasPrefix(v.Pinned, "plumb_") || strings.HasPrefix(v.Pinned, "wage_") || strings.HasPrefix(v.Pinned, "grovewalk_") || strings.HasPrefix(v.Pinned, "hearing_") || strings.HasPrefix(v.Pinned, "choir_") || strings.HasPrefix(v.Pinned, "lift_") || strings.HasPrefix(v.Pinned, "quorum_") || strings.HasPrefix(v.Pinned, "swarm_") || strings.HasPrefix(v.Pinned, "flue_") || strings.HasPrefix(v.Pinned, "assay_") || strings.HasPrefix(v.Pinned, "reedway_") || strings.HasPrefix(v.Pinned, "testimony_") || strings.HasPrefix(v.Pinned, "conch_") || strings.HasPrefix(v.Pinned, "roost_") {
			for _, q := range v.Quests {
				if q.ID == v.Pinned {
					return q.ID
				}
			}
		}
		if v.TownWork != nil && v.TownWork.Route != nil {
			return "@work"
		}
		if strings.HasPrefix(v.Pinned, "detour_") || strings.HasPrefix(v.Pinned, "keepsake_") || strings.HasPrefix(v.Pinned, "aid_") {
			for _, q := range v.Quests {
				if q.ID == v.Pinned && !q.Done {
					return q.ID
				}
			}
		}
		return "@story"
	}
	var pick *journalEntry
	for i := range v.Quests {
		q := &v.Quests[i]
		if q.Done {
			continue
		}
		if q.ID == v.Pinned {
			return q.ID
		}
		if q.ID == temperRoute || q.ID == pumpRoute {
			continue
		}
		if pick == nil || q.before(*pick, v.Level) {
			pick = q
		}
	}
	if v.Frontier.Available && (!v.Frontier.Done || v.Frontier.NextExpedition) &&
		(v.Pinned == "confluence" || pick == nil || (!v.Frontier.Replay || !v.Frontier.Offer) && pick.Offer && !pick.Local && !pick.Ready) {
		return "@frontier"
	}
	if pick == nil {
		return ""
	}
	return pick.ID
}

func (f *fieldSession) restoreFirstSteps() {
	if !f.FirstSteps {
		return
	}
	for _, hero := range f.heroes {
		if f.Fellows[hero.ID] != nil || f.Marks[detourID(hero.ID)] > 0 {
			f.FirstSteps = false
			return
		}
	}
	for key, count := range f.Marks {
		if count > 0 && strings.HasPrefix(key, "accepted:") {
			f.FirstSteps = false
			return
		}
	}
}

func (f *fieldSession) focusOpening(id string) {
	delete(f.Marks, "track:"+detourID(id))
	delete(f.Marks, "track:"+fellowID(id, 0))
	f.dirty = true
}

func (f *fieldSession) journalAction(action string) bool {
	if id, ok := strings.CutPrefix(action, "pin:story:"); ok {
		if id == "" || id != f.errandID() {
			return true
		}
		f.HideObjective = false
		f.dirty = true
		if run, _ := f.activeFellow(); run != nil {
			f.focusGuide(id)
			f.Progress.Message = "Following " + f.story(id).Fellow.Title
		} else {
			f.clearProjectTrack(id)
			delete(f.Marks, "track:"+rarePrefix+id)
			f.focusOpening(id)
			f.Progress.Message = "Following the main story."
			if f.Visiting != "" {
				if f.Marks == nil {
					f.Marks = map[string]int{}
				}
				f.Marks["track:town:"+id+":visit"] = 1
				f.Progress.Message = "Following the homeland visit."
			}
		}
		return true
	}
	if task, ok := strings.CutPrefix(action, "track:town:"); ok {
		f.trackProject(task)
		return true
	}
	if id, ok := strings.CutPrefix(action, "track:opening:"); ok {
		if id != "" && id == f.soloID() && f.done(detourID(id)) && f.leadsToOpening(f.story(id)) && !f.inBattle() {
			if run, _ := f.activeFellow(); run == nil {
				f.focusOpening(id)
				f.HideObjective = false
			}
		}
		return true
	}
	if id, ok := strings.CutPrefix(action, "recipe-pin:"); ok {
		if id != "" {
			valid := false
			for _, r := range f.economy.Recipes {
				if r.ID == id && len(r.Needs) > 0 {
					valid = true
					break
				}
			}
			if !valid {
				return true
			}
		}
		if f.RecipePin != id {
			f.RecipePin = id
			f.dirty = true
		}
		return true
	}
	if lesson, ok := strings.CutPrefix(action, "lesson:"); ok {
		site, _, _ := strings.Cut(strings.TrimPrefix(lesson, "track:"), ":")
		if _, carving := f.court.Carvings[site]; !carving {
			return false
		}
		f.chooseCarving(action)
		return true
	}
	if strings.HasPrefix(action, "chest:track:") {
		f.trackChest(action)
		return true
	}
	if strings.HasPrefix(action, "bell:track:") {
		f.trackBell(action)
		return true
	}
	if strings.HasPrefix(action, "patrol:track:") {
		f.trackPatrol(action)
		return true
	}
	if id, ok := strings.CutPrefix(action, "detour:track:"); ok {
		f.trackDetourStop(id)
		return true
	}
	if id, ok := strings.CutPrefix(action, "guide:track:"); ok {
		f.trackSupply(id)
		return true
	}
	if cmd, ok := strings.CutPrefix(action, "trail:"); ok {
		f.readTrail(cmd)
		return true
	}
	if command, ok := strings.CutPrefix(action, "survey:"); ok {
		f.surveyCommand(command)
		return true
	}
	if id, ok := strings.CutPrefix(action, "guide:recruit:"); ok {
		if id != "" && id == f.NewRecruit && f.canSwap() {
			f.NewRecruit = ""
			f.dirty = true
		}
		return true
	}
	if action == "guide:companions" {
		if !f.RecruitSeen && f.Founder != "" && f.completedOrigin(f.Founder) {
			f.RecruitSeen = true
			f.FirstSteps = false
			f.dirty = true
		}
		return true
	}
	if action == "guide:seen" {
		if f.FirstSteps {
			f.FirstSteps = false
			f.dirty = true
		}
		return true
	}
	if action == "tracking:on" || action == "tracking:off" {
		hidden := action == "tracking:off"
		if hidden != f.HideObjective {
			f.HideObjective = hidden
			f.dirty = true
		}
		return true
	}
	id, ok := strings.CutPrefix(action, "pin:")
	if !ok {
		return false
	}
	hunt := f.visitingHunt()
	switch id {
	case "auto":
		id = ""
	case pumpRoute:
		if !f.canTrackSmith() {
			return true
		}
	case temperRoute:
		if !f.canTrackPan() {
			return true
		}
	case bellQuest:
		if !f.bellReady() {
			return true
		}
	case lockQuest:
		if !f.lockReady() || f.done(id) {
			return true
		}
	case "confluence":
		var frame fieldFrame
		f.frontierFrame(&frame)
		if frame.Frontier.Done && frame.Frontier.Action == "" || !frame.Frontier.Available && !frame.Frontier.Active {
			return true
		}
	default:
		shift, _ := f.watchCurrent()
		valid := f.roostPin(id) || f.conchPin(id) || f.testimonyPin(id) || f.reedwayPin(id) || f.assayPin(id) || f.fluePin(id) || f.swarmPin(id) || f.quorumPin(id) || f.liftPin(id) || f.choirPin(id) || f.hearingPin(id) || f.grovewalkPin(id) || f.wagePin(id) || f.plumbPin(id) || f.apiaryPin(id) || f.nurseryPin(id) || f.canPinToll(id) || shift != nil && shift.ID == id || hunt != "" && id == hunt || f.canPinQuarry(id) || f.canPinWild(id) || f.canPinDetour(id) || id == f.trackableGuide()
		if strings.HasPrefix(id, "side_") {
			for _, s := range f.sides {
				if id == s.quest.ID && s.jobs(f).canPin(id) {
					valid = true
					break
				}
			}
		}
		for _, q := range f.openBook() {
			if q.ID == id && f.questUnlocked(q) && !f.done(id) {
				valid = true
				break
			}
		}
		if !valid {
			return true
		}
	}
	if name := f.errandID(); name != "" {
		key := detourID(name)
		if run, _ := f.activeFellow(); run != nil {
			run.DeferDetour = false
		}
		guide := f.trackableGuide()
		if f.clearProjectTrack(name) {
			f.dirty = true
			if id == "" {
				f.Progress.Message = "Stopped tracking the town project."
				return true
			}
		}
		if id != "" && (id == f.localErrandKey(name) || id == guide || id == hunt) {
			if f.Marks == nil {
				f.Marks = map[string]int{}
			}
			delete(f.Marks, "track:"+key)
			delete(f.Marks, "track:"+guide)
			delete(f.Marks, "track:"+rarePrefix+name)
			d := f.story(name)
			track := id
			switch id {
			case hunt:
				f.Progress.Message = "Tracking " + f.economy.Hunts.Homelands[name].Name
			case guide:
				f.Progress.Message = d.Fellow.Title + " · Talk to " + d.Fellow.Name
			case key:
				f.Progress.Message = "Tracking " + d.Detour.Name
			default:
				track = key
				f.Progress.Message = "Tracking " + d.Detour.Hollow.Keepsake.Title
			}
			f.Marks["track:"+track] = 1
			f.dirty = true
			f.HideObjective = false
			return true
		}
		if f.Marks["track:"+rarePrefix+name] > 0 || f.Marks["track:"+key] > 0 || guide != "" && f.Marks["track:"+guide] > 0 {
			delete(f.Marks, "track:"+key)
			delete(f.Marks, "track:"+guide)
			delete(f.Marks, "track:"+rarePrefix+name)
			f.dirty = true
			f.HideObjective = false
			if id == "" {
				f.Progress.Message = "Following the main story."
				return true
			}
		}
	}
	f.endMillGuide()
	if id != f.Pinned || f.HideObjective {
		f.HideObjective = false
		f.Pinned = id
		f.dirty = true
	}
	return true
}
