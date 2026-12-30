package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The original five site IDs also anchor contracts and old save files.
// Each second act adds a decision, expedition, encounter, repair and return.
const (
	councilVisit = iota + 5
	fieldwork
	sentinel
	restoration
	homecoming
)

type chronicle struct {
	Ring                                                          *keeperRing
	Watch                                                         *lampWatch
	Manifest                                                      *ferryManifest
	Nine                                                          *nineKnocks
	HomecomingStand                                               *fieldRect
	FieldOffset                                                   *point
	Accord                                                        *accordPlan
	Vows                                                          []vowRoute
	Title, Speaker, Clue, Question                                string
	Choices                                                       [][3]string
	Rooms                                                         [][2]float64
	Roads                                                         [][2]int
	Route                                                         []int
	Foe, Guard, Livery, Profession, Resource, Prop, Trade, Reward string
	Steps                                                         [][2]string
}

func loadChronicles(dir string) (map[string]chronicle, error) {
	data, err := os.ReadFile(filepath.Join(dir, "field_chronicles.json"))
	if err != nil {
		return nil, err
	}
	var book map[string]chronicle
	if err = json.Unmarshal(data, &book); err != nil {
		return nil, err
	}
	if err = loadAccords(dir, book); err != nil {
		return nil, err
	}
	return book, attachVows(dir, book)
}

func (f *fieldSession) extendStory(d *storyDef, c chronicle) error {
	if c.Ring != nil && !c.Ring.valid(f.court) {
		return fmt.Errorf("invalid keeper ring %s", d.ID)
	}
	for _, t := range d.Trials {
		if c.Accord == nil || c.Accord.Trial.Kind == t.Kind {
			return fmt.Errorf("missing unique guardian trial for %s", d.ID)
		}
	}
	if len(c.Steps) != 5 || len(c.Route) != 4 || len(c.Choices) != 2 || c.Title == "" || c.Speaker == "" || c.Clue == "" || c.Question == "" || c.Guard == "" {
		return fmt.Errorf("incomplete chronicle for %s", d.ID)
	}
	if c.FieldOffset != nil && !(fieldRect{W: 13, D: 13}).inside(*c.FieldOffset) {
		return fmt.Errorf("fieldwork outside the walkable room for %s", d.ID)
	}
	for _, r := range c.Rooms {
		d.Points = append(d.Points, point{r[0], r[1]})
	}
	for _, room := range c.Route {
		if room < 0 || room >= len(d.Points) {
			return fmt.Errorf("invalid route for %s", d.ID)
		}
	}
	if stand := c.HomecomingStand; stand != nil {
		if c.Route[homecoming-fieldwork] != 0 || !stand.validStand() || !(fieldRect{W: 13 - stand.W, D: 13 - stand.D}).inside(stand.point) {
			return fmt.Errorf("invalid homecoming stand for %s", d.ID)
		}
	} else if c.Route[homecoming-fieldwork] == 0 {
		return fmt.Errorf("missing arrival square stand for %s", d.ID)
	}
	d.Roads = append(d.Roads, c.Roads...)
	d.Chronicle = c
	if _, ok := f.rules.Foes[c.Foe]; !ok {
		return fmt.Errorf("unknown guardian for %s", d.ID)
	}
	if _, err := strconv.ParseUint(c.Livery, 16, 24); err != nil || len(c.Livery) != 6 {
		return fmt.Errorf("invalid guardian color for %s", d.ID)
	}
	props := []string{"npc", c.Prop, c.Foe, "altar", "treasure"}
	for i, s := range c.Steps {
		if s[0] == "" || s[1] == "" {
			return fmt.Errorf("missing step %d for %s", i, d.ID)
		}
		d.Steps = append(d.Steps, [3]string{props[i], s[0], s[1]})
	}
	return nil
}

func (f *fieldSession) checkChronicles() error {
	if err := f.checkLostCoals(); err != nil {
		return err
	}
	for _, d := range f.storyDefs {
		c := d.Chronicle
		for _, route := range d.Fellow.Paths {
			if f.material(route.Gift).ID == "" {
				return fmt.Errorf("invalid fellowship supply in %s", d.ID)
			}
		}
		if d.ID == "alden" {
			if err := c.Nine.check(f, d); err != nil {
				return err
			}
		}
		if d.ID == "fenn" {
			if err := c.Manifest.check(f); err != nil {
				return err
			}
		}
		if d.ID == "sol" {
			if err := c.Watch.check(f); err != nil {
				return err
			}
		}
		if err := f.checkVows(d); err != nil {
			return err
		}
		if !slices.Contains(f.economy.Professions, c.Profession) || !slices.Contains(f.economy.Professions, c.Trade) || f.material(c.Resource).ID == "" {
			return fmt.Errorf("invalid trade for %s", d.ID)
		}
		for _, choice := range c.Choices {
			if choice[0] == "" || choice[1] == "" || f.material(choice[2]).ID == "" {
				return fmt.Errorf("invalid choice for %s", d.ID)
			}
		}
		for _, path := range f.hero(d.ID).Classes {
			if !slices.ContainsFunc(f.economy.Equipment, func(g fieldItem) bool { return g.Slot == c.Reward && g.Role == path.Role }) {
				return fmt.Errorf("missing reward for %s %s", d.ID, path.Title)
			}
		}
	}
	return nil
}

func (d storyDef) location(i int) point {
	switch i {
	case 0:
		return d.Points[0].add(point{3, 2})
	case councilVisit:
		return d.Points[4].add(point{3, -2})
	case fieldwork, sentinel, restoration, homecoming:
		offsets := []point{{-2, -2}, {0, 0}, {-3, 2}, {3, 3}}
		room := d.Chronicle.Route[i-fieldwork]
		if i == fieldwork && d.Chronicle.FieldOffset != nil {
			return d.Points[room].add(*d.Chronicle.FieldOffset)
		}
		if stand := d.Chronicle.HomecomingStand; i == homecoming && stand != nil {
			return d.Points[room].add(stand.point).add(stand.approach())
		}
		return d.Points[room].add(offsets[i-fieldwork])
	default:
		return d.Points[i]
	}
}

func (f *fieldSession) migrateChapters(s *expedition) error {
	// A save made before the first objective omits the empty chapters map.
	if s.Chapters == nil {
		s.Chapters = make(map[string]int)
	}
	for id, n := range s.Chapters {
		d := f.story(id)
		if d.ID == "" || n < 0 || n > len(d.Steps) {
			return fmt.Errorf("invalid chapter for %s", id)
		}
		if s.StoryEdition == 0 && n == councilVisit && s.Unlocked[id] {
			if s.Marks == nil {
				s.Marks = make(map[string]int)
			}
			s.Marks["completed_origin:"+id] = 1
			s.Marks["legacy_council:"+id] = 1
		}
	}
	if !f.validBells(s) {
		return fmt.Errorf("invalid vault replay")
	}
	if !f.validLock(s) {
		return fmt.Errorf("invalid ninth lock rescue")
	}
	if err := f.checkTrials(s); err != nil {
		return err
	}
	s.StoryEdition = 1
	return f.validateFellows(s)
}

func (f *fieldSession) chapterEncounter(e *foeState) bool {
	id, index, ok := strings.Cut(strings.TrimPrefix(e.ID, "origin_"), "_")
	if !ok {
		return false
	}
	if index == strconv.Itoa(sentinel) {
		if id != f.soloID() || f.Chapters[id] != sentinel || f.guardianPlan(id) == offerAid {
			e.HP = 0
			e.Chasing = false
			e.Respawn = 0
			return true
		}
		c := f.story(id).Chronicle
		e.Name = c.Guard
		e.Livery = c.Livery
	} else if id == f.soloID() && f.Chapters[id] >= councilVisit {
		e.HP = 0
		e.Chasing = false
		return true
	}
	return false
}

func (f *fieldSession) chapterChannel(site fieldSite) float64 {
	if site.Kind == "aid" {
		if r, path := f.activeFellow(); r != nil && path.Stops[r.Stage].Mode == "care" && !r.Pending && !r.Retry {
			if _, ok := f.fellowOption(site); ok {
				return 2.2
			}
		}
	}
	if site.Kind != "story" || f.Home == nil {
		return 0
	}
	id := f.soloID()
	step := f.Chapters[id]
	if step == restoration {
		d := f.story(id)
		if goal, active := f.vowTarget(d); active {
			if goal.Site != councilVisit && site.ID == d.stepID(goal.Site) {
				return 1.2
			}
			return 0
		}
	}
	if (step == fieldwork || step == restoration) && site.ID == f.story(id).stepID(step) {
		if step == restoration {
			return 2.2
		}
		return 1.5
	}
	return 0
}

const (
	directOpening = iota + 1
	detourOpening
)

func (f *fieldSession) keepFinishedStory(d storyDef) {
	if f.PriorStories == nil {
		f.PriorStories = make(map[string]map[string]int)
	}
	marks := make(map[string]int)
	for _, prefix := range []string{"opening:", "settled:", "vow:", "evidence:", "repair:", "kept:"} {
		key := prefix + d.ID
		if n := f.Marks[key]; n > 0 {
			marks[key] = n
		}
	}
	for i := range d.Chronicle.Choices {
		key := "pledge:" + d.ID + ":" + strconv.Itoa(i)
		if f.Marks[key] > 0 {
			marks[key] = 1
		}
	}
	if key := pupilKey(d.ID); f.Marks[key] > 0 {
		marks[key] = f.Marks[key]
	}
	if d.Chronicle.Manifest != nil && f.Marks[ferryService] != 0 {
		marks[ferryService] = f.Marks[ferryService]
	}
	if d.Chronicle.Watch != nil && f.Marks[lampPledge] != 0 {
		marks[lampPledge] = f.Marks[lampPledge]
	}
	f.PriorStories[d.ID] = marks
}

func (f *fieldSession) finishedNotes(d storyDef) []storyNote {
	if f.Marks["legacy_council:"+d.ID] > 0 {
		return f.journalNotes(d, f.Chapters[d.ID])
	}
	if prior, ok := f.PriorStories[d.ID]; ok && f.Chapters[d.ID] < len(d.Steps) {
		saved := fieldSession{economy: f.economy, secondToll: f.secondToll}
		saved.Marks = prior
		return f.withOpening(d, saved.storyNotes(d, len(d.Steps)), prior["opening:"+d.ID])
	}
	return f.journalNotes(d, len(d.Steps))
}

func (f *fieldSession) journalNotes(d storyDef, step int) []storyNote {
	return f.withOpening(d, f.storyNotes(d, step), f.Marks["opening:"+d.ID])
}

func (f *fieldQuests) withOpening(d storyDef, notes []storyNote, route int) []storyNote {
	if len(notes) == 0 {
		return notes
	}
	var intro, request string
	switch route {
	case directOpening:
		intro, request = d.Intro, d.Opening.Request
	case detourOpening:
		intro, request = d.Detour.OpeningIntro, f.detourRequest(d)
	}
	if request != "" {
		notes[0].Text = intro + "\n\n" + d.Opening.Speaker + " · " + request + "\n\n" + notes[0].Text
	}
	return notes
}

func (f *fieldSession) storyNotes(d storyDef, step int) []storyNote {
	var notes []storyNote
	for i, entry := range d.Steps[:step] {
		note := storyNote{entry[1], entry[2]}
		if i == sentinel && f.Marks["settled:"+d.ID] == offerAid {
			note = storyNote{d.Chronicle.Accord.Offer, d.Chronicle.Accord.Result}
		}
		notes = append(notes, note)
		if i == homecoming && d.Chronicle.Watch != nil {
			if n := f.Marks[lampPledge]; n >= 1 && n <= 2 {
				notes[len(notes)-1].Text += " " + d.Chronicle.Watch.Aid[n-1].Receipt
			}
		}
		if i == homecoming && d.Chronicle.Manifest != nil && f.Marks[ferryService] > 0 {
			if route := d.Chronicle.Manifest.chosen(f); route != nil {
				notes[len(notes)-1].Text = route.Result + " " + route.Benefit
			} else if f.Marks[ferryService] == ferryAssaySeal {
				a := d.Chronicle.Manifest.Assay
				notes[len(notes)-1].Text = a.Result + " " + a.Benefit
			}
			notes[len(notes)-1].Text += " " + f.secondToll.nets.Assembly
		}
		if n := f.Marks[pupilKey(d.ID)] - pupilRescued; i == homecoming && n >= 0 && n <= 1 && d.Opening.Kit != nil {
			notes[len(notes)-1].Text += " " + d.Opening.Kit.Pupil.Finish + " " + kitEffect(d.Opening.Kit, n) + " at the Tern cable and bell when you lead."
		}
		if i == councilVisit {
			notes[councilVisit].Text = d.Chronicle.Speaker + " · " + d.Chronicle.Clue + "\n" + d.Chronicle.Question + "\n\n" + note.Text
			for branch, choice := range d.Chronicle.Choices {
				if f.Marks["pledge:"+d.ID+":"+strconv.Itoa(branch)] > 0 {
					notes = append(notes, storyNote{choice[0], choice[1] + "\n\nReceived  ·  " + f.pledgeGift(choice)})
					break
				}
			}
		}
		if i == sentinel {
			notes = f.appendPledgeNotes(notes, d)
		}
	}
	return notes
}

func (f *fieldQuests) appendPledgeNotes(notes []storyNote, d storyDef) []storyNote {
	if route := f.vow(d); route != nil {
		for i, stop := range route.Stops {
			if i < f.Marks["evidence:"+d.ID] {
				notes = append(notes, storyNote{stop.Action, stop.Note})
			}
		}
		if mark := f.Marks["repair:"+d.ID]; mark > 0 {
			notes = append(notes, route.setback(mark))
			if f.Marks["kept:"+d.ID] > 0 {
				notes = append(notes, storyNote{route.Repair.Action, route.Repair.Note})
			}
		}
		if f.Marks["kept:"+d.ID] > 0 {
			notes = append(notes, storyNote{route.Title, route.Outcome})
		}
	}
	return notes
}

func (f *fieldSession) pendingPledge(d storyDef) bool {
	if d.ID == "" || f.Chapters[d.ID] != fieldwork || f.Marks["vow:"+d.ID] != 0 {
		return false
	}
	for branch := range d.Chronicle.Choices {
		if f.Marks["pledge:"+d.ID+":"+strconv.Itoa(branch)] > 0 {
			return false
		}
	}
	return true
}

func (f *fieldSession) chronicleCard(d storyDef) *councilCard {
	c := d.Chronicle
	card := &councilCard{Name: c.Speaker, HeroID: d.ID, Clue: c.Clue, Question: c.Question, Replies: []answer{}, Response: fmt.Sprintf("Pledges are optional. Decide before you finish “%s”.", d.Steps[fieldwork][1])}
	for i, choice := range c.Choices {
		id := "pledge:" + d.ID + ":" + strconv.Itoa(i)
		if f.Marks[id] > 0 {
			card.Solved = true
			card.Place = c.Title
			card.Clue = d.Steps[councilVisit][2]
			card.Question = choice[0]
			card.Response = choice[1]
			card.Reward = f.material(choice[2]).Name
			card.FollowUp = "Next  ·  " + d.Steps[fieldwork][1]
			if route := f.vow(d); route != nil {
				if f.Marks["kept:"+d.ID] > 0 {
					card.Clue = ""
					card.Reward = ""
					card.Response = route.Outcome
					card.FollowUp += "\nPledge kept  ·  " + route.Title + "\nAfter the guardian  ·  " + d.Steps[restoration][1]
				} else {
					card.FollowUp += "\nAfter the guardian  ·  " + route.Title + "\n" + route.Stops[0].Action
				}
			}
			card.Replies = []answer{}
			return card
		}
		route := c.Vows[i]
		gift := f.material(route.Gift).Name
		preview := fmt.Sprintf("After the guardian  ·  %s\n%s\nFirst try  ·  %s ×2  ·  %s\nAfter repair  ·  %s ×1  ·  %s", route.Title, route.Stops[0].Action,
			gift, f.vowPractice(route.Trade, f.practiceXP(route.Trade, 4)),
			gift, f.vowPractice(route.Trade, f.practiceXP(route.Trade, 2)))
		if aid := f.contract(d.ID).signal(i + 1); aid != nil && f.Marks["contract:"+d.ID] == 0 {
			preview += fmt.Sprintf("\nFirst contract · %s +%.1fs warning", aid.phases[aid.Phase-1].Name, aid.Seconds)
			preview += "\n" + aid.instruction() + " · " + aid.benefit() + " once"
		}
		if bond := f.bondPreview(d.ID, i); bond != "" {
			preview += "\n" + bond
		}
		if crew := f.pledgeCrew(d.ID, i); crew != "" {
			preview += "\n" + crew
		}
		card.Replies = append(card.Replies, answer{
			ID: id, Label: choice[0] + "  ·  " + f.material(choice[2]).Name,
			Preview: preview,
		})
	}
	if skipped := f.bondPreview(d.ID, -1); skipped != "" {
		card.Response += "\n" + skipped
	}
	return card
}
func (f *fieldSession) pledgeGift(choice [3]string) string {
	return f.material(choice[2]).Name + " ×1"
}

func (f *fieldSession) pledge(card *councilCard, action string) {
	d := f.story(card.HeroID)
	if !f.pendingPledge(d) || !f.near(f.place(d.stepID(councilVisit))) {
		return
	}
	for i, r := range card.Replies {
		if action == "reply:"+r.ID {
			choice := d.Chronicle.Choices[i]
			f.questItem(r.ID, 1)
			f.questItem("vow:"+d.ID, i+1)
			f.give(choice[2], 1)
			f.receipt(choice[0], 0, 0, f.pledgeGift(choice), "")
			f.Progress.Message = choice[1]
			return
		}
	}
}

func (f *fieldSession) chronicleStep(d storyDef, i int) {
	c := d.Chronicle
	switch i {
	case councilVisit:
		f.openStoryChoice(d.stepID(i))
	case sentinel:
		f.resolveAccord(d)
	case fieldwork, restoration:
		key := "chronicle:" + d.stepID(i)
		if f.Marks[key] == 0 {
			f.questItem(key, 1)
			trade, base := c.Trade, 3
			if i == fieldwork {
				trade, base = c.Profession, 2
			}
			xp := f.practice(trade, base)
			loot := fmt.Sprintf("%s practice +%d", trade, xp)
			if i == fieldwork {
				f.give(c.Resource, 1)
				f.discover(c.Profession, c.Resource)
				f.Progress.Message = fmt.Sprintf("+1 %s · %d in bags • %s", f.material(c.Resource).Name, f.count(c.Resource), f.Progress.Message)
				loot = f.material(c.Resource).Name + " ×1 • " + loot
			}
			f.Progress.Message += " • " + f.vowPractice(trade, xp)
			paid := f.receipt(d.Steps[i][1], 0, 0, loot, "")
			paid.PracticeTrade = trade
			paid.Student = d.ID
		}
		if i == fieldwork {
			f.events = append(f.events, fieldEvent{Kind: "gather", Actor: "0", Target: d.stepID(i)})
			f.openStoryChoice(d.stepID(i))
		} else {
			f.tradeEvent("craft")
		}
	}
}

func (f *fieldSession) originDetails(d storyDef, status string) *errandDetails {
	details := &errandDetails{}
	f.describeOriginReward(d, status, details)
	return details
}

func (f *fieldSession) describeOriginReward(d storyDef, status string, details *errandDetails) {
	hero := f.hero(d.ID)
	details.Status, details.Level = status, 1
	if !f.unlocked(d.ID) {
		details.Work = hero.Name + " joins your active party as " + hero.Role + "."
		if f.Home != nil {
			for _, id := range f.Home.Lineup {
				if id != "" && f.hero(id).Role == hero.Role {
					details.Work = hero.Name + " joins the reserve. " + f.hero(id).Name + " fills " + hero.Role + ". Swap them in the roster at camp."
					break
				}
			}
		}
	}
	if f.earnsOriginReward(d.ID) {
		details.XP, details.Gold = f.originRewardXP(), 10
		details.Training = f.questTrainingFor(details.XP, details.Level, originBaseXP)
	}
	if !f.hasOriginHeirloom(d.ID) {
		if piece := f.classPiece(hero, d.Chronicle.Reward); piece.ID != "" {
			if status == "offer" {
				piece = f.fittedFor(piece, hero)
				details.Item, details.Icon, details.Quantity = piece.Name, piece.Icon, 1
				details.rewardArt = piece.rewardArt()
				details.Bonus = f.economy.StarterRewards.Heirloom + " · " + f.questGearFit(piece, d.ID, details.Level)
			} else {
				quality := slices.Index(f.economy.Rarities, f.economy.StarterRewards.Heirloom)
				item := f.gearAtSerial(piece.ID, quality, quality, details.Level, f.Serial+1)
				f.setCoalStone(d.ID, &item)
				f.previewItemTurnIn(details, item, hero)
			}
		}
	}
	if details.Item == "" && details.XP == 0 && details.Gold == 0 {
		details.Received = "Already collected on your first journey."
	} else if status == "offer" && details.Work == "" {
		details.Work = "Rewards come at the end of your story."
	}
}

func (f *fieldSession) originRewardPreview(d storyDef) string {
	var offer errandDetails
	f.describeOriginReward(d, "offer", &offer)
	if offer.Received != "" {
		return offer.Received
	}
	rows := make([]string, 0, 3)
	if offer.XP != 0 || offer.Gold != 0 {
		paid := questPayout{XP: offer.XP, Gold: offer.Gold, Training: offer.Training}
		rows = append(rows, paid.summary())
	}
	if offer.Item != "" {
		rows = append(rows, f.economy.StarterRewards.Heirloom+" "+offer.Item+" · "+f.slotLabel(d.Chronicle.Reward))
	}
	if !f.unlocked(d.ID) {
		rows = append(rows, offer.Work)
	}
	return strings.Join(rows, "\n")
}

func (f *fieldSession) homecomingCard(d storyDef) *councilCard {
	details := f.originDetails(d, "ready")
	if bonus := f.guardianBonus(d, f.Marks["settled:"+d.ID]); bonus != "" {
		contract := fmt.Sprintf("Lv %d · %s · 3 heroes\n%s", contractLevel(f.contractTier(d.ID)), f.contract(d.ID).Name, bonus)
		details.Bonus = strings.TrimSpace(details.Bonus + "\n" + contract)
	}
	clue := d.Steps[restoration][2]
	opening := memoryID(d.ID, f.memoryBranch(d.ID))
	for _, q := range f.memories {
		if q.ID == opening && f.hostStatus(q) == "offer" {
			clue += fmt.Sprintf("\n\nLv %d · %s\nBring %s to %s in the Vale.", q.Level, q.Name, f.hero(d.ID).Name, f.place(q.NPC).Name)
			break
		}
	}
	if vow := f.vow(d); vow != nil && f.Marks["kept:"+d.ID] > 0 {
		clue = vow.Outcome + "\n\n" + clue
	}
	card := &councilCard{
		HeroID: d.ID, Name: d.Chronicle.Speaker, Place: d.Chronicle.Title, Quest: d.Name,
		Clue: clue, Question: d.Steps[homecoming][1],
		Errand:  details,
		Replies: []answer{{ID: "homecoming:" + d.ID, Label: "Finish & return to camp"}},
	}
	f.keeperHome(d, card)
	f.lostCoalHome(d, card)
	if w := d.Chronicle.Watch; w != nil {
		w.home(f, card)
	}
	f.nineCard(d, card)
	if manifest := d.Chronicle.Manifest; manifest != nil {
		manifest.card(f, card)
	}
	f.pupilHome(d, card)
	return card
}

func (f *fieldSession) hasOriginHeirloom(id string) bool {
	if f.Marks["heirloom:"+id] > 0 {
		return true
	}
	for _, items := range [][]fieldItem{f.Equipment, f.Vault} {
		for _, item := range items {
			if item.Heirloom == id {
				return true
			}
		}
	}
	return false
}

func (f *fieldSession) chronicleReward(d storyDef) fieldItem {
	key := "heirloom:" + d.ID
	if f.hasOriginHeirloom(d.ID) {
		if f.Marks[key] == 0 {
			f.questItem(key, 1)
			f.dirty = true
		}
		return fieldItem{}
	}
	hero := f.hero(d.ID)
	piece := f.classPiece(hero, d.Chronicle.Reward)
	if piece.ID == "" {
		return fieldItem{}
	}
	quality := slices.Index(f.economy.Rarities, f.economy.StarterRewards.Heirloom)
	item := f.rollLimitedItem(piece.ID, quality, quality, 1)
	item.Heirloom = d.ID
	f.setCoalStone(d.ID, &item)
	f.questItem(key, 1)
	f.storeGear(item)
	return f.fittedFor(item, hero)
}

// Leaving midway through a replay must not lock previously earned contracts.
func (f *fieldSession) completedOrigin(id string) bool {
	return f.Chapters[id] >= len(f.story(id).Steps) || f.Marks["completed_origin:"+id] > 0
}
