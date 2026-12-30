package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type councilHall struct {
	point
	Offset     float64
	HostOffset float64 `json:"host_offset"`
	Name       string
}

type jumpProfile struct {
	Style    string  `json:"style"`
	Height   float64 `json:"height"`
	Duration float64 `json:"duration"`
}

func (r fieldRect) approach() point {
	distance := r.D/2 + .05
	if r.Z > 0 {
		distance = -distance
	}
	return point{Z: distance}
}

func (r fieldRect) validStand() bool {
	return r.W > 0 && r.D > 0 && r.W < 2*interactionReach && r.D < 2*interactionReach
}

type storyDef struct {
	Opening struct {
		Kit                        *openingKit
		Speaker, Request, Landmark string
		Clearance                  *fieldRect
		Recaps                     []string
	}
	Jump                      jumpProfile
	Technique                 regionalTechnique
	Habitat                   *storyHabitat
	FoeNames                  map[int]string
	Openers                   map[int]*storyStrike
	Project                   *townProject `json:"-"`
	Wayside                   *wayside     `json:"-"`
	Detour                    *detourPlan
	Trials                    []trialDef
	Fellow                    *fellowshipDef
	Heritage                  heritageHouse
	Chronicle                 chronicle
	Hall                      councilHall
	Workshop                  workshopDef
	Council                   councilDef
	ID, Name, Intro           string
	Resident, Model, Greeting string
	Points                    []point
	Roads                     [][2]int
	Steps                     [][3]string
	Start                     point
}
type fieldStories struct {
	PriorStories map[string]map[string]int `json:"prior_stories,omitempty"`
	Visiting     string                    `json:"visiting,omitempty"`
	Practice     map[string]*trialRun      `json:"practice,omitempty"`
	Fellows      map[string]*fellowshipRun `json:"fellows,omitempty"`
	StoryEdition int                       `json:"story_edition,omitempty"`
	Chapters     map[string]int            `json:"chapters,omitempty"`
}
type storyView struct {
	TownWork   *projectView           `json:"town_work,omitempty"`
	Visiting   string                 `json:"visiting,omitempty"`
	Envoy      *fieldEnemy            `json:"envoy,omitempty"`
	Trails     map[string]trailStatus `json:"trails,omitempty"`
	Detour     *detourView            `json:"detour,omitempty"`
	Trial      *trialView             `json:"trial,omitempty"`
	Fellow     *fellowshipView        `json:"fellow,omitempty"`
	Legacy     *heritageView          `json:"legacy,omitempty"`
	Tending    int                    `json:"tending,omitempty"`
	GearBoard  string                 `json:"gear_board,omitempty"`
	OriginStep int                    `json:"origin_step,omitempty"`
	Renewal    int                    `json:"renewal,omitempty"`
	Story      storyCard              `json:"story"`
}
type storyNote struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type storyCard struct {
	Beacon           *fieldSite    `json:"beacon,omitempty"`
	CompletionReward string        `json:"completion_reward,omitempty"`
	Wave             *contractWave `json:"wave,omitempty"`

	Notes         []storyNote `json:"notes,omitempty"`
	ReminderSite  string      `json:"reminder_site,omitempty"`
	ChoiceSite    string      `json:"choice_site,omitempty"`
	ChoiceName    string      `json:"choice_name,omitempty"`
	ContractBonus string      `json:"contract_bonus,omitempty"`
	Promise       string      `json:"promise,omitempty"`
	PathReward    string      `json:"path_reward,omitempty"`
	PracticeTrade string      `json:"practice_trade,omitempty"`
	Offer         bool        `json:"offer,omitempty"`
	Level         int         `json:"level,omitempty"`
	Instructor    string      `json:"instructor,omitempty"`
	Lesson        string      `json:"lesson,omitempty"`
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	Objective     string      `json:"objective"`
	Progress      string      `json:"progress"`
	Action        string      `json:"action"`
	Label         string      `json:"label"`
}

func (d storyDef) stepID(i int) string { return fmt.Sprintf("origin_%s_%d", d.ID, i) }
func storyPatrolLevel(step int) int {
	switch {
	case step >= sentinel:
		return 3
	case step >= 3:
		return 2
	default:
		return 1
	}
}

func (f *fieldSession) initStories(dir string) error {
	var book struct {
		Stories []storyDef
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_origins.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &book); err != nil {
		return err
	}
	if err = readTrials(dir, book.Stories); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(f.raw, &raw); err != nil {
		return err
	}
	var areas, sites, origins []json.RawMessage
	var blocks []fieldRect
	if err = json.Unmarshal(raw["blocks"], &blocks); err != nil {
		return err
	}
	if err = json.Unmarshal(raw["areas"], &areas); err != nil {
		return err
	}
	if err = json.Unmarshal(raw["sites"], &sites); err != nil {
		return err
	}
	// Build the same walkable floor and dressing anchors for both clients.
	tile := func(id string, story storyDef, name, prop string, p point, w, d float64) json.RawMessage {
		item := map[string]any{"id": id, "name": name, "story": story.ID, "x": p.X, "z": p.Z, "w": w, "d": d}
		if prop != "" {
			item["kind"] = "story"
			item["prop"] = prop
			var size *fieldRect
			if id == story.stepID(0) {
				item["landmark"] = story.Opening.Landmark
				size = story.Opening.Clearance
			} else if id == story.stepID(homecoming) {
				size = story.Chronicle.HomecomingStand
			}
			if size != nil {
				block := fieldRect{p.sub(size.approach()), size.W, size.D}
				item["solid"] = block
				blocks = append(blocks, block)
			}
		}
		buf, _ := json.Marshal(item)
		return buf
	}
	fellows, err := loadFellows(dir)
	if err != nil {
		return err
	}
	chronicles, err := loadChronicles(dir)
	if err != nil {
		return err
	}
	trails, err := readDetours(dir)
	if err != nil {
		return err
	}
	cuts, err := readCrosscuts(dir)
	if err != nil {
		return err
	}
	if len(cuts) != len(book.Stories) {
		return fmt.Errorf("crosscut count differs from origins")
	}
	stories, err := readWaysides(dir)
	if err != nil {
		return err
	}
	if len(stories) != len(book.Stories) {
		return fmt.Errorf("wayside story count differs from origins")
	}
	if err = f.readTownProjects(dir, book.Stories); err != nil {
		return err
	}
	var cards []trailCard
	jumps := make(map[string]jumpProfile)
	f.StoryEdition = 1
	seen := map[string]bool{}
	for i, d := range book.Stories {
		if seen[d.ID] || f.hero(d.ID).ID == "" || len(d.Steps) != 5 || len(d.Points) < 5 {
			return fmt.Errorf("invalid origin %q", d.ID)
		}
		if !d.Opening.Kit.valid() {
			return fmt.Errorf("incomplete opening kit for %s", d.ID)
		}
		if d.Opening.Speaker == "" || d.Opening.Request == "" || d.Opening.Landmark == "" {
			return fmt.Errorf("missing opening conversation for %q", d.ID)
		}
		if size := d.Opening.Clearance; size != nil && (!size.validStand() || d.Steps[0][0] == "npc") {
			return fmt.Errorf("invalid opening clearance for %q", d.ID)
		}
		if d.Jump.Style != d.ID || d.Jump.Height <= 0 || d.Jump.Duration <= 0 {
			return fmt.Errorf("invalid jump profile for %q", d.ID)
		}
		jumps[d.ID] = d.Jump
		seen[d.ID] = true
		if err = f.extendStory(&d, chronicles[d.ID]); err != nil {
			return err
		}
		if len(d.Opening.Recaps) != len(d.Steps)-1 {
			return fmt.Errorf("missing opening speaker recaps for %q", d.ID)
		}
		for j, line := range d.Opening.Recaps {
			if strings.TrimSpace(line) == "" {
				return fmt.Errorf("empty opening speaker recap for %q step %d", d.ID, j+1)
			}
		}
		for step, s := range d.Openers {
			if (step != sentinel && !f.earlyStoryPatrol(d, step)) || s == nil || d.Habitat != nil {
				return fmt.Errorf("unexpected opener in %s step %d", d.ID, step)
			}
		}
		if err = f.installHabitat(d); err != nil {
			return err
		}
		center := point{-300 - 100*float64(i), 0}
		d.Detour = trails[d.ID]
		origin, err := d.expandMap(center, &areas, &sites)
		if err != nil {
			return err
		}
		origins = append(origins, origin)
		if err = f.hollowMap(d, center, &areas, &sites); err != nil {
			return err
		}
		for j, p := range d.Points {
			key := fmt.Sprintf("room_%d", j)
			switch j {
			case 0:
				key = "refuge"
			case 4:
				key = "summit"
			}
			areas = append(areas, tile(d.ID+"_"+key, d, d.Name, "", center.add(p), 14, 14))
		}
		for j, road := range d.Roads {
			if road[0] < 0 || road[1] < 0 || road[0] >= len(d.Points) || road[1] >= len(d.Points) {
				return fmt.Errorf("invalid origin road %s", d.ID)
			}
			a, b := d.Points[road[0]], d.Points[road[1]]
			width, depth := a.dist(b), 5.0
			if a.X == b.X {
				width, depth = depth, width
			} else if a.Z != b.Z {
				return fmt.Errorf("diagonal origin road %s", d.ID)
			}
			areas = append(areas, tile(fmt.Sprintf("%s_path_%d", d.ID, j), d, d.Name, "", center.add(a.add(b).mul(.5)), width, depth))
		}
		lanes, err := d.crosscuts(center, cuts[d.ID])
		if err != nil {
			return err
		}
		areas = append(areas, lanes...)
		d.Wayside = stories[d.ID]
		card, err := d.Wayside.arrange(d, center, cuts[d.ID])
		if err != nil {
			return err
		}
		cards = append(cards, card)
		hearth := center.add(d.Points[0])
		d.Start = hearth.add(point{-1, 0})
		sites = append(sites, tile(d.stepID(-1), d, "Return to camp", "gate", hearth.add(point{-5, 2}), 0, 0))
		// Legal agent centers leave the walls and the furnished alcoves
		// outside the walkable floor. Only the doorway joins the square.
		normal := d.Hall.point
		w, depth := 6.0, 5.0
		switch normal {
		case point{0, -1}, point{0, 1}:
		case point{-1, 0}, point{1, 0}:
			w, depth = depth, w
		default:
			return fmt.Errorf("invalid council hall direction for %s", d.ID)
		}
		if d.Hall.Name == "" || d.Hall.Offset < -3 || d.Hall.Offset > 3 || d.Hall.HostOffset < -.9 || d.Hall.HostOffset > .9 {
			return fmt.Errorf("invalid council hall for %s", d.ID)
		}
		across := point{-normal.Z, normal.X}
		threshold := hearth.add(across.mul(d.Hall.Offset))
		hall := threshold.add(normal.mul(11.5))
		areas = append(areas,
			tile(d.ID+"_door", d, d.Hall.Name, "", threshold.add(normal.mul(8)), 2, 2),
			tile(d.ID+"_hall", d, d.Hall.Name, "", hall, w, depth),
		)
		resident := hall.add(normal.mul(1.25)).add(across.mul(d.Hall.HostOffset))
		person, _ := json.Marshal(map[string]any{"id": d.stepID(-2), "name": d.Resident, "story": d.ID, "prop": "npc", "model": d.Model, "kind": "story", "x": resident.X, "z": resident.Z})
		sites = append(sites, person)
		workRooms, facilities, err := workshop(d, hearth)
		if err != nil {
			return err
		}
		areas = append(areas, workRooms...)
		sites = append(sites, facilities...)
		floors, panels, err := d.heritageRooms(center, &blocks)
		if err != nil {
			return err
		}
		d.Fellow = fellows[d.ID]
		fellowSites, err := d.fellowSites(center)
		if err != nil {
			return err
		}
		sites = append(sites, fellowSites...)
		areas = append(areas, floors...)
		sites = append(sites, panels...)
		for j, step := range d.Steps {
			p := center.add(d.location(j))
			prop := step[0]
			if _, enemy := f.rules.Foes[prop]; enemy {
				name := d.FoeNames[j]
				if native := f.natives[d.stepID(j)]; native != nil {
					name = native.Name
				} else if (j == sentinel || f.earlyStoryPatrol(d, j)) && d.Openers[j] == nil {
					return fmt.Errorf("missing opener in %s step %d", d.ID, j)
				}
				if f.earlyStoryPatrol(d, j) && (name == "" || !strings.Contains(step[1], name)) {
					return fmt.Errorf("missing target name in %s step %d", d.ID, j)
				}
				f.world.Patrols = append(f.world.Patrols, patrol{Name: name, Opener: d.Openers[j], storyGuardian: j == sentinel, point: p, ID: d.stepID(j), Kind: prop, Level: storyPatrolLevel(j), ToX: p.X + 2, ToZ: p.Z + 1})
				prop = "trail"
			}
			name := step[1]
			if j == 0 {
				name = d.Opening.Speaker
			}
			if j == councilVisit {
				name = d.Chronicle.Speaker
			}
			sites = append(sites, tile(d.stepID(j), d, name, prop, p, 0, 0))
		}
		f.storyDefs = append(f.storyDefs, d)
	}
	if len(seen) != len(f.heroes) {
		return fmt.Errorf("each hero requires an origin")
	}
	for k, v := range map[string]any{"blocks": blocks, "jumps": jumps, "trails": cards, "plans": f.planGuide(), "areas": areas, "sites": sites, "origins": origins, "patrols": f.world.Patrols} {
		raw[k], err = json.Marshal(v)
		if err != nil {
			return err
		}
	}
	f.raw, err = json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(f.raw, &f.world)
}
func (f *fieldSession) story(id string) storyDef {
	for _, d := range f.storyDefs {
		if d.ID == id {
			return d
		}
	}
	return storyDef{}
}

// Reconstruct scenery from the same chapter record as the journal. Nothing
// new is written to saves, even on a return visit with the full company.
func (f *fieldSession) renewalStage(d storyDef) int {
	if d.ID == "" {
		return 0
	}
	step := f.Chapters[d.ID]
	switch {
	case step >= len(d.Steps) || f.Marks["completed_origin:"+d.ID] > 0:
		return 3
	case step >= homecoming:
		return 2
	case step >= councilVisit:
		return 1
	default:
		return 0
	}
}

func (d storyDef) chapterTitle(step int) string {
	if step >= councilVisit {
		return d.Chronicle.Title
	}
	return d.Name
}

func (f *fieldSession) storyFrame(frame *fieldFrame) {
	land := f.heritageStory()
	frame.Renewal = f.renewalStage(land)
	if land.ID != "" {
		frame.OriginStep = f.Chapters[land.ID]
		if frame.Renewal == 3 {
			frame.OriginStep = len(land.Steps)
		}
	}
	frame.GearBoard = f.gearBoard(land, frame.OriginStep)
	if frame.Renewal >= 2 && f.Marks["kept:"+land.ID] > 0 && f.vow(land) != nil {
		frame.Tending = f.Marks["vow:"+land.ID]
	}
	f.trailFrame(frame)
	frame.Legacy = f.heritageState(land)
	if f.Visiting != "" {
		f.visitFrame(f.story(f.Visiting), frame)
		return
	}
	d := f.story(f.soloID())
	if d.ID == "" {
		return
	}
	step := f.Chapters[d.ID]
	if step < 0 || step >= len(d.Steps) {
		return
	}
	f.chapterFrame(d, step, frame)
	f.fellowFrame(d, frame)
	f.localErrandFrame(d, frame)
	if frame.Fellow == nil || !frame.Fellow.Active {
		frame.Story.CompletionReward = f.originRewardPreview(d)
		frame.Story.ReminderSite = f.reminderSite(d)
	}
	frame.Objective = frame.Story.Objective
}

func (f *fieldSession) chapterFrame(d storyDef, step int, frame *fieldFrame) {
	text := d.Intro
	if step == 0 && f.done(detourID(d.ID)) {
		text = d.Detour.OpeningIntro
	} else if step > 0 {
		text = d.Steps[step-1][2]
	}
	frame.Story = storyCard{Level: 1, ID: d.ID, Name: d.chapterTitle(step), Description: text, Objective: d.Steps[step][1], Progress: fmt.Sprintf("%d / %d", step, len(d.Steps)), Action: "use:" + d.stepID(step), Label: "Track objective"}
	if step == sentinel || f.earlyStoryPatrol(d, step) {
		frame.Story.Level = storyPatrolLevel(step)
	}
	if f.earlyStoryPatrol(d, step) {
		if wait := f.patrolReturn(d.stepID(step)); wait != "" {
			frame.Story.Description += " " + frame.Story.Objective
			frame.Story.Objective = wait
		}
	}
	frame.Story.Offer = step == 0
	frame.Story.Instructor = "use:" + d.stepID(-2)
	frame.Story.Lesson = f.lesson(d.ID).Name
	if step == fieldwork {
		if c := f.chronicleCard(d); c.Solved {
			frame.Story.Description = c.Response + " " + text
		}
	}
	frame.Trial = f.trialView(d)
	if q, ok := d.trial(step); ok {
		frame.Story.Description += " " + q.Task
	}
	if q, ok := d.trial(step - 1); ok && f.Marks["trial:"+d.stepID(step-1)] > 0 {
		frame.Story.Description += " Mastered " + q.Title + "."
	}
	frame.Story.ChoiceSite, frame.Story.ChoiceName, _ = f.openDecision(d)
	f.accordStory(d, frame)
	if frame.Trial == nil {
		if reminder := f.trialReminder(d); reminder != "" {
			frame.Story.Description += "\n" + reminder
		}
	}
	f.lostCoalStory(d, &frame.Story)
 f.ferryAssayStory(d,&frame.Story)
	f.vowStory(d, &frame.Story)
	if step == homecoming && d.Chronicle.Nine != nil {
		f.nineStory(d, frame)
	}
	if step == homecoming && d.Chronicle.Watch != nil {
		d.Chronicle.Watch.story(f, d, &frame.Story)
	}
	if step == homecoming {
		f.pupilStory(d, &frame.Story)
	}
	f.kitStory(d, step, &frame.Story)
	frame.Story.Notes = f.journalNotes(d, step)
}
func (f *fieldSession) currentStoryCard() storyCard {
	var frame fieldFrame
	f.storyFrame(&frame)
	return frame.Story
}

func (f *fieldSession) storyAction(action string) bool {
	id := strings.TrimPrefix(action, "story:")
	if task, ok := strings.CutPrefix(id, "project:"); ok {
		return f.openProject(task)
	}
	if task, ok := strings.CutPrefix(id, "work:"); ok {
		return f.projectAction(task)
	}
	if hero, ok := strings.CutPrefix(id, "errand:"); ok {
		key := f.pendingErrandKey(hero)
		if home, target, watch := strings.Cut(hero, ":"); watch {
			row := f.localInvitation(home, target)
			if row == nil || row.ID != target {
				return false
			}
			hero, key = home, target
		}
		if f.story(hero).ID == "" || key == "" || f.visitReady(hero) || f.Rescue.Active || f.Progress.HP[f.Leader] <= 0 || !f.storyAction("story:"+hero) {
			return false
		}
		if run, path := f.activeFellow(); run != nil {
			run.returnParcel(path)
			run.Paused = true
		}
		f.journalAction("pin:" + key)
		return true
	}
	if hero, ok := strings.CutPrefix(id, "guide:"); ok {
		row := f.pendingGuide(hero)
		if row == nil || f.Rescue.Active || f.Progress.HP[f.Leader] <= 0 || !f.storyAction("story:"+hero) {
			return false
		}
		f.Fellows[hero].Paused = false
		f.focusGuide(hero)
		f.Progress.Message = row.Name + " · " + row.Objective
		f.dirty = true
		return true
	}
	if next, ok := strings.CutPrefix(id, "visit:"); ok {
		if home, target, track := strings.Cut(next, ":"); track {
			return f.travelToObjective(home, target)
		}
		return f.travelHome(next)
	}
	if id == "leave" && f.Visiting != "" {
		return f.returnFromVisit()
	}
	if id == "pause" || id == "resume" {
		return f.switchFellow(id)
	}
	if id == "leave" && f.soloID() != "" {
		if f.inBattle() {
			f.Progress.Message = "Leave combat before leaving the story. Your checkpoint is safe."
			return false
		}
		f.storyDefeat()
		return true
	}
	id, chapter := strings.CutPrefix(id, "chapter:")
	d := f.story(id)
	if chapter {
		step := f.Chapters[id]
		if step < 0 || step >= len(d.Steps) || step == 0 && (f.visitReady(id) || f.pendingGuide(id) == nil) {
			return false
		}
	}
	if d.ID == "" || !f.canSwap() || !f.beginSolo(id) {
		f.Progress.Message = "Visit camp or the inn to start a story."
		return false
	}
	if f.Chapters == nil {
		f.Chapters = map[string]int{}
	}
	if f.Chapters[id] >= len(d.Steps) {
		f.keepFinishedStory(d)
		f.questItem("completed_origin:"+id, 1)
	}
	if f.Chapters[id] >= len(d.Steps) || f.Chapters[id] < 0 {
		delete(f.Marks, kitKey(id))
		delete(f.Marks, "kit_retry:"+id)
		f.Chapters[id] = 0
	}
	if chapter {
		f.focusOpening(id)
		if run, path := f.activeFellow(); run != nil {
			run.returnParcel(path)
			run.Paused = true
		}
	}
	f.warp(d.Start)
	arrival := f.currentStoryCard()
	f.Progress.Message = arrival.Name + "  •  " + arrival.Objective
	return true
}
func (f *fieldSession) storyDefeat() {
	f.endVisit()
	if f.soloID() != "" {
		f.endSolo()
		f.warp(f.rules.Spawn)
		f.Progress.Message = "Back at camp. Your story progress is saved."
	}
}
func (f *fieldSession) advanceStory(id string, kill bool) {
	if f.Visiting != "" {
		d := f.story(f.Visiting)
		if id == d.stepID(-1) {
			f.returnFromVisit()
		}
		if id == d.stepID(-2) {
			f.openStoryChoice(id)
			f.Progress.Message = d.Resident + "  •  " + d.Greeting
		}
		return
	}
	d := f.story(f.soloID())
	if d.ID == "" {
		return
	}
	if id == d.stepID(-2) {
		f.openStoryChoice(id)
		f.Progress.Message = d.Resident
		return
	}
	if id == d.stepID(-1) {
		f.storyDefeat()
		return
	}
	i := f.Chapters[d.ID]
	if i < 0 || i >= len(d.Steps) {
		return
	}
	if !kill && f.pupilStep(d.ID) != 0 && id == d.stepID(pupilSite(f.pupilStep(d.ID))) {
		f.openStoryChoice(id)
		return
	}
	if !kill && id == d.stepID(0) && (f.canRecap(d) || f.fittingTool(d)) {
		f.openStoryChoice(id)
		return
	}
	if !kill && f.watchAction(d, id) != "" {
		d.Chronicle.Watch.visit(f, d, id)
		return
	}
	if !kill && f.vowVisit(d, id) {
		return
	}
	if !kill && ((i == sentinel && id == d.stepID(fieldwork)) || (i == fieldwork && id == d.stepID(councilVisit))) {
		f.openStoryChoice(id)
		return
	}
	if id != d.stepID(i) {
		if !kill {
			f.Progress.Message = f.currentStoryCard().Objective
		}
		return
	}
	_, combat := f.rules.Foes[d.Steps[i][0]]
	if d.preparing(&f.expedition) {
		if !kill {
			if f.Marks["approach:"+d.ID] == 0 {
				f.questItem("approach:"+d.ID, offerAid)
			}
			f.beginTrial(d, d.Chronicle.Accord.Trial)
		}
		return
	}
	if combat != kill {
		return
	}
	if i == 0 {
		f.openStoryChoice(id)
		return
	}
	if q, ok := d.trial(i); ok {
		f.beginTrial(d, q)
		return
	}
	if f.pendingPledge(d) {
		f.openStoryChoice(id)
		return
	}
	if i == homecoming {
		f.openStoryChoice(id)
		f.Progress.Message = d.Steps[i][1]
		return
	}
	f.finishChapter(d, i, kill)
}

const originBaseXP = 12

func (f *fieldSession) earnsOriginReward(id string) bool {
	return !f.completedOrigin(id) && (id == f.Founder || !f.unlocked(id))
}

func (f *fieldSession) originRewardXP() int {
	return questRewardXP(f.level(), 1, originBaseXP)
}

func (f *fieldSession) earlyStoryPatrol(d storyDef, step int) bool {
	if step < 1 || step >= councilVisit || step >= len(d.Steps) {
		return false
	}
	_, combat := f.rules.Foes[d.Steps[step][0]]
	return combat
}

func (f *fieldSession) resumeStoryPatrol(d storyDef) {
	step := f.Chapters[d.ID]
	if !f.earlyStoryPatrol(d, step) {
		return
	}
	id := d.stepID(step)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == id && e.HP == 0 {
			e.Respawn = min(e.Respawn, f.rules.PatrolRelief)
			return
		}
	}
}

func (f *fieldSession) finishChapter(d storyDef, i int, kill bool) {
	if i == 0 {
		f.FirstSteps = false
	}
	pays := i+1 == len(d.Steps) && f.earnsOriginReward(d.ID)
	if i == homecoming && f.pupilStep(d.ID) != 0 {
		delete(f.Marks, pupilKey(d.ID))
		delete(f.Marks, "pupil_retry:"+d.ID)
	}
	f.Chapters[d.ID] = i + 1
	f.resumeStoryPatrol(d)
	f.dirty = true
	if !kill {
		f.Progress.Message = d.Steps[i][2]
	}
	// Early solo sites complete immediately or at the end of a trial.
	// Later chapters already issue their own council and work cues.
	if !kill && i < councilVisit {
		f.events = append(f.events, fieldEvent{Kind: "inspect", Actor: "0", Target: d.stepID(i)})
	}
	f.chronicleStep(d, i)
	if i+1 == len(d.Steps) {
		delete(f.PriorStories, d.ID)
		delete(f.Marks, "legacy_council:"+d.ID)
		heirloom := f.chronicleReward(d)
		reward := heirloom.Name
		joining := !f.unlocked(d.ID)
		xp := f.originRewardXP()
		training := f.questTrainingFor(xp, 1, originBaseXP)
		if pays {
			f.distributeXP(xp, originBaseXP, 1, false)
		}
		f.finishSolo(d.ID)
		if joining {
			f.NewRecruit = d.ID
		}
		f.warp(f.rules.Spawn)
		if pays {
			f.Gold += 10
			f.receipt(d.Name, xp, 10, reward, training)
			if joining {
				hero := f.hero(d.ID)
				placement := hero.Name + " joined the active party"
				if slot := f.roleIndex(f.roleOrder(hero.Role)); slot >= 0 && f.Lineup[slot] != d.ID {
					placement = hero.Name + " in reserve • " + f.hero(f.Lineup[slot]).Name + " fills " + hero.Role
				} else if slot >= 0 && f.profilePair(slot).Switch == "auto" {
					placement += " • Auto (Party orders)"
				}
				f.Progress.Message += "  •  " + placement
			}
			if training != "" {
				f.Progress.Message = fmt.Sprintf("%s • +%d company XP • +10 gold  •  %s", training, xp, f.Progress.Message)
			} else {
				f.Progress.Message += fmt.Sprintf("  •  +%d XP  •  +10 gold", xp)
			}
		} else if reward != "" {
			f.receipt(d.Name, 0, 0, reward, "")
		}
		if reward != "" {
			f.Recent[0].GearID = heirloom.ID
			f.Recent[0].GearHeroID = d.ID
			f.Progress.Message += " • " + reward
		}
		f.bringGuardianLoot(d)
	} else if kill && !f.HideObjective {
		if i == sentinel || f.earlyStoryPatrol(d, i) {
			f.Progress.Message += "  •  " + d.Steps[i][2]
		}
		f.Progress.Message += "  •  " + f.currentStoryCard().Objective
	}
}
