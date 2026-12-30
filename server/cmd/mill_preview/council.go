package main

import (
	"math"
	"strconv"
	"strings"
)

type councilDef struct {
	Question, Response, Supply, Dish string
	Waiting, Reunion                 [2]string
	Answers, Hints                   []string
	Correct                          int
}
type answer struct {
	readOnly bool
	Active   bool   `json:"active,omitempty"`
	ID       string `json:"id"`
	Label    string `json:"label"`
	Preview  string `json:"preview,omitempty"`
	Task     string `json:"task,omitempty"`
	Payout   string `json:"payout,omitempty"`
}
type councilCard struct {
	Knocks   int            `json:"pipe_knocks,omitempty"`
	Hunt     bool           `json:"preparation,omitempty"`
	Reminder string         `json:"reminder,omitempty"`
	FollowUp string         `json:"follow_up,omitempty"`
	Pilots   bool           `json:"pilots,omitempty"`
	Dismiss  string         `json:"dismiss,omitempty"`
	Batch    []answer       `json:"batch,omitempty"`
	Topics   []questTopic   `json:"topics,omitempty"`
	Selected string         `json:"selected,omitempty"`
	Errand   *errandDetails `json:"errand,omitempty"`
	Quest    string         `json:"quest,omitempty"`
	Backdrop string         `json:"backdrop,omitempty"`
	Approach bool           `json:"approach,omitempty"`
	Brush    bool           `json:"brush,omitempty"`
	Place    string         `json:"place,omitempty"`
	Name     string         `json:"name"`
	HeroID   string         `json:"hero_id"`
	Clue     string         `json:"clue"`
	Question string         `json:"question"`
	Replies  []answer       `json:"replies"`
	Response string         `json:"response"`
	Solved   bool           `json:"solved"`
	Reward   string         `json:"reward"`
}

func (f *fieldSession) canRecap(d storyDef) bool {
	return f.reminderSite(d) == d.stepID(0)
}

func (f *fieldSession) reminderSite(d storyDef) string {
	step := f.Chapters[d.ID]
	if d.ID == "" || d.ID != f.soloID() || f.Visiting != "" || f.Contract != nil || step <= 0 || step >= len(d.Steps) || f.inBattle() {
		return ""
	}
	if target, active := f.vowTarget(d); active && target.Site == 0 {
		return ""
	}
	if d.Steps[0][0] == "npc" {
		return d.stepID(0)
	}
	return d.stepID(-2)
}

func (f *fieldSession) openingCard(d storyDef) *councilCard {
	if d.ID == "" || f.meeting.storySite != d.stepID(0) || !f.near(f.place(d.stepID(0))) || f.inBattle() {
		return nil
	}
	if step := f.Chapters[d.ID]; step != 0 {
		if !f.canRecap(d) {
			return nil
		}
		return f.reminderCard(d, d.Opening.Speaker)
	}
	return f.openingOffer(d)
}

func (f *fieldSession) reminderCard(d storyDef, speaker string) *councilCard {
	step := f.Chapters[d.ID]
	var frame fieldFrame
	f.chapterFrame(d, step, &frame)
	details := f.originDetails(d, "offer")
	details.Status = "active"
	clue := d.Opening.Recaps[step-1]
	if step == sentinel && f.guardianPlan(d.ID) == 0 {
		a := d.Chronicle.Accord
		clue = a.Clue + "\n" + a.trialDirection()
	} else if d.preparing(&f.expedition) {
		clue = d.Chronicle.Accord.Trial.Task
	} else if goal, active := f.vowTarget(d); active {
		route := f.vow(d)
		clue = route.Question
		if n := f.Marks["evidence:"+d.ID]; f.Marks["repair:"+d.ID] > 0 {
			clue = frame.Story.Description
		} else if n > 0 && n <= len(route.Stops) {
			clue = route.Stops[n-1].Note
		}
		to := f.place(d.stepID(goal.Site))
		if !f.near(to) {
			from := f.anchor()
			clue += "\n" + strconv.Itoa(int(math.Ceil(from.dist(to.point)))) + " m " + compassDirection(from, to.point)
		}
	}
	card := &councilCard{
		Dismiss: "recap:" + d.ID + ":decline", HeroID: d.ID, Name: speaker,
		Quest: frame.Story.Name, Clue: clue, Question: frame.Story.Objective, Errand: details,
		Replies: []answer{},
	}
	if run, _ := f.activeFellow(); run != nil {
		details.Work = strings.TrimSpace(details.Work + "\n" + journeyReminder(d))
	} else {
		card.Replies = []answer{{ID: "recap:" + d.ID, Label: "Track main story"}}
	}
	return f.openingKitOffer(card, d)
}

func (f *fieldSession) openingOffer(d storyDef) *councilCard {
	details := f.originDetails(d, "offer")
	label := "Accept quest"
	if run, _ := f.activeFellow(); run != nil {
		details.Work = strings.TrimSpace(details.Work + "\n" + journeyReminder(d))
	} else if !f.HideObjective && (f.Marks["track:"+detourID(d.ID)] > 0 || f.Marks["track:"+fellowID(d.ID, 0)] > 0) {
		label = "Accept and track"
	}
	request := d.Opening.Request
	if f.done(detourID(d.ID)) {
		request = f.detourRequest(d)
	}
	objective := d.Steps[1][1]
	if _, wait := f.patrolDelay(d.stepID(1)); wait > 0 && f.earlyStoryPatrol(d, 1) {
		seconds := int(math.Ceil(min(wait, f.rules.PatrolRelief)))
		objective += "\nReturns within " + strconv.Itoa(seconds) + "s of accepting"
	}
	return f.openingKitOffer(&councilCard{
		Dismiss: "opening:" + d.ID + ":decline", HeroID: d.ID, Quest: d.Name, Name: d.Opening.Speaker, Clue: request,
		Question: objective, Errand: details,
		Replies: []answer{{ID: "opening:" + d.ID, Label: label}},
	}, d)
}

func (f *fieldSession) openStoryChoice(id string) {
	f.meeting = questMeeting{storySite: id}
	f.events = append(f.events, fieldEvent{Kind: "council", Target: id})
}

func (f *fieldSession) storyChoice(site string, card *councilCard) *councilCard {
	if !card.Solved && f.meeting.storySite != site {
		return nil
	}
	if len(card.Replies) > 0 {
		family, _, _ := strings.Cut(card.Replies[0].ID, ":")
		card.Dismiss = family + ":" + card.HeroID + ":decline"
	}
	return card
}

func (f *fieldSession) conversation() *councilCard {
	// Walking past a resident on the way to a selected site must not
	// offer that resident’s answers. interact clears pending on arrival.
	if f.pending != "" {
		return nil
	}
	if site := f.meeting.crossing; site != "" {
		return f.acrossCard(site)
	}
	if site := f.meeting.intakeSupply; site != "" {
		return f.intakeSupplyCard(site)
	}
	if f.meeting.routeSupply != nil {
		return f.routeSupplyCard()
	}
	if f.meeting.project != "" {
		return f.projectCard()
	}
	if f.meeting.landing {
		return f.landingCard()
	}
	if f.meeting.contract != "" {
		if f.meeting.contractExit {
			return f.contractExitCard()
		}
		return f.contractCard()
	}
	if f.meeting.brush != nil {
		return f.brushCard()
	}
	if f.meeting.host != "" {
		return f.hostCard()
	}
	if f.detourHost != "" {
		if strings.HasPrefix(f.detourHost, "utility_") {
			return f.utilityCard()
		}
		if strings.HasSuffix(f.detourHost, "_hint") {
			return f.rivetCard()
		}
		if strings.HasPrefix(f.detourHost, "sample_cut_") {
			return f.miningCard()
		}
		if strings.HasPrefix(f.detourHost, "roost_") {
			return f.roostCard()
		}
		if strings.HasPrefix(f.detourHost, "conch_") {
			return f.conchCard()
		}
		if strings.HasPrefix(f.detourHost, "testimony_") {
			return f.testimonyCard()
		}
		if strings.HasPrefix(f.detourHost, "order_post_") {
			return f.workshopCard()
		}
		if strings.HasPrefix(f.detourHost, "ward_marker_") {
			return f.inkCard()
		}
		if strings.HasPrefix(f.detourHost, "reedway_") {
			return f.reedwayCard()
		}
		if strings.HasPrefix(f.detourHost, "assay_") {
			return f.assayCard()
		}
		if s := f.sideAt(f.detourHost); s != nil {
			return s.jobs(f).card()
		}
		if strings.HasPrefix(f.detourHost, "flue_") {
			return f.flueCard()
		}
		if strings.HasPrefix(f.detourHost, "swarm_") {
			return f.swarmCard()
		}
		if strings.HasPrefix(f.detourHost, "quorum_") {
			return f.quorumCard()
		}
		if strings.HasPrefix(f.detourHost, "lift_") {
			return f.liftCard()
		}
		if strings.HasPrefix(f.detourHost, "choir_") {
			return f.choirCard()
		}
		if strings.HasPrefix(f.detourHost, "hearing_") {
			return f.hearingCard()
		}
		if strings.HasPrefix(f.detourHost, "grovewalk_") {
			return f.grovewalkCard()
		}
		if strings.HasPrefix(f.detourHost, "wage_") {
			return f.wageCard()
		}
		if strings.HasPrefix(f.detourHost, "plumb_") {
			return f.plumbCard()
		}
		if strings.HasPrefix(f.detourHost, "apiary_") {
			return f.apiaryCard()
		}
		if strings.HasPrefix(f.detourHost, "nursery_") {
			return f.nurseryCard()
		}
		if strings.HasPrefix(f.detourHost, "shift_") {
			return f.watchCard()
		}
		if strings.HasPrefix(f.detourHost, "toll_") {
			return f.tollCard()
		}
		return f.detourCard()
	}
	if c := f.bellCard(); c != nil {
		return c
	}
	if c := f.lockCard(); c != nil {
		return c
	}
	d := f.story(f.soloID())
	if c := f.pupilCard(d); c != nil {
		return c
	}
	if c := f.kitCard(d); c != nil {
		return c
	}
	if c := f.openingCard(d); c != nil {
		return c
	}
	if w := d.Chronicle.Watch; w != nil && f.meeting.storySite == d.stepID(restoration) && f.watchAction(d, f.meeting.storySite) != "" && f.near(f.place(f.meeting.storySite)) {
		return w.signalCard(f, d)
	}
	if d.ID != "" && f.Chapters[d.ID] == homecoming && f.near(f.place(d.stepID(homecoming))) {
		return f.storyChoice(d.stepID(homecoming), f.homecomingCard(d))
	}
	if f.pendingPledge(d) && f.meeting.storySite == d.stepID(fieldwork) && f.near(f.place(d.stepID(fieldwork))) {
		current := memoryID(d.ID, f.memoryBranch(d.ID))
		locked := f.done(current) || f.memoryStarted(current)
		var paths []string
		for i, choice := range d.Chronicle.Choices {
			line := choice[0]
			if !locked {
				line += "\n" + f.bondPreview(d.ID, i)
			}
			paths = append(paths, line)
		}
		return f.storyChoice(d.stepID(fieldwork), &councilCard{
			HeroID: d.ID, Name: "Before you finish", Place: d.Chronicle.Title,
			Clue:     "Return to " + d.Chronicle.Speaker + " to pledge. Finishing now closes both pledges for this journey.",
			Question: f.bondPreview(d.ID, -1),
			Response: strings.Join(paths, "\n"),
			Replies: []answer{
				{ID: "unpledged:" + d.ID + ":decline", Label: "Keep my options open"},
				{ID: "unpledged:" + d.ID, Label: "Finish without a pledge"},
			},
		})
	}
	if c := f.approachCard(d); c != nil {
		return f.storyChoice(d.stepID(fieldwork), c)
	}
	if c := f.fellowCard(d); c != nil {
		return c
	}
	if c := f.vowCard(d); c != nil {
		return f.storyChoice(d.stepID(councilVisit), c)
	}
	if d.ID != "" && f.Chapters[d.ID] == fieldwork && f.near(f.place(d.stepID(councilVisit))) {
		return f.storyChoice(d.stepID(councilVisit), f.chronicleCard(d))
	}
	if f.Visiting != "" {
		d = f.story(f.Visiting)
		if card := f.visitingGuide(d); card != nil {
			return card
		}
	}
	if d.ID == "" || f.meeting.storySite != d.stepID(-2) || !f.near(f.place(d.stepID(-2))) {
		return nil
	}
	cfg := d.Council
	c := &councilCard{Dismiss: "resident:" + d.ID + ":decline", HeroID: d.ID, Name: d.Resident, Clue: d.Greeting, Question: cfg.Question, Replies: []answer{}, Solved: f.Marks["council:"+d.ID] > 0}
	if f.reminderSite(d) == d.stepID(-2) {
		if f.meeting.reminder {
			return f.reminderCard(d, d.Resident)
		}
		c.Reminder = "reminder:" + d.ID
	}
	if c.Solved {
		c.Reward = f.meeting.residentReward
		c.Response = cfg.Response
		if c.Reward != "" {
			c.FollowUp = f.residentCookingTip(cfg)
		} else {
			for i, line := range cfg.Reunion {
				if f.Marks["pledge:"+d.ID+":"+strconv.Itoa(i)] > 0 {
					c.Response = cfg.Waiting[i]
					kept := f.vow(d) == nil || f.Marks["kept:"+d.ID] > 0
					prior := f.PriorStories[d.ID]
					if kept && (f.Chapters[d.ID] >= len(d.Steps) || prior["pledge:"+d.ID+":"+strconv.Itoa(i)] > 0) {
						c.Response = line
					}
					break
				}
			}
		}
		return c
	}
	c.Reward = f.material(cfg.Supply).Name + " ×1"
	latest := 0
	for i, label := range cfg.Answers {
		id := d.ID + "-" + strconv.Itoa(i)
		if attempt := f.Marks["tried:"+id]; attempt > 0 {
			if attempt > latest && i < len(cfg.Hints) {
				latest = attempt
				c.Response = cfg.Hints[i]
			}
			continue
		}
		c.Replies = append(c.Replies, answer{ID: id, Label: label})
	}
	return c
}

func (f *fieldSession) residentCookingTip(cfg councilDef) string {
	for _, recipe := range f.economy.Recipes {
		if recipe.ID != cfg.Dish || recipe.Profession != "Cooking" || recipe.Needs[cfg.Supply] != 1 || len(recipe.Needs) != 2 {
			continue
		}
		for ingredient, amount := range recipe.Needs {
			if ingredient != cfg.Supply && amount == 1 {
				dish, _, _ := strings.Cut(recipe.Name, " · ")
				return "Cooking " + strconv.Itoa(recipe.Level) + " · " + dish + " · Add " + f.material(ingredient).Name
			}
		}
	}
	return ""
}

func (f *fieldSession) reply(action string) {
	for _, e := range f.Foes {
		if e.Chasing {
			return
		}
	}
	c := f.conversation()
	if c != nil && c.Selected != "" {
		f.hostReply(c, action)
		return
	}
	if c == nil {
		return
	}
	if c.Dismiss != "" && action == "reply:"+c.Dismiss {
		if strings.HasPrefix(c.Dismiss, "grovewalk:") || strings.HasPrefix(c.Dismiss, coalClose) {
			f.detourHost = ""
		}
		f.meeting = questMeeting{}
		return
	}
	if f.meeting.crossing != "" {
		f.acrossReply(c, action)
		return
	}
	if f.meeting.host == woodCarver || f.meeting.host == shelfCarver {
		f.whaleReply(c, action)
		return
	}
	if site := f.meeting.intakeSupply; site != "" {
		if action == "reply:"+c.Replies[1].ID {
			f.meeting = questMeeting{}
			f.Progress.Message = f.visitDeltaWithReview(site, action)
		}
		return
	}
	if r := f.meeting.routeSupply; r != nil {
		if action == "reply:"+c.Replies[1].ID {
			f.meeting = questMeeting{}
			f.advanceRoute(*r, f.wildStep(*r))
		}
		return
	}
	if c.Reminder != "" && action == "reply:"+c.Reminder {
		f.meeting.reminder = true
		return
	}
	if c.Solved {
		if f.meeting.project != "" && len(c.Replies) == 1 && action == "reply:"+c.Replies[0].ID {
			if task, ok := strings.CutPrefix(c.Replies[0].ID, "track:town:"); ok && f.trackProject(task) {
				f.meeting = questMeeting{}
			}
		}
		return
	}
	if f.meeting.project != "" {
		f.projectReply(c, action)
		return
	}
	if c.Brush {
		f.brushReply(c, action)
		return
	}
	if action == "reply:unpledged:"+c.HeroID && len(c.Replies) == 2 && action == "reply:"+c.Replies[1].ID {
		f.finishChapter(f.story(c.HeroID), fieldwork, false)
		return
	}
	if strings.HasPrefix(action, "reply:pupil:") {
		f.pupilReply(c, action)
		return
	}
	if strings.HasPrefix(c.Dismiss, "fitkit:") {
		f.fitKit(c, action)
		return
	}
	prepare := len(c.Replies) == 2 && c.Replies[1].ID == "kit:"+c.HeroID && action == "reply:"+c.Replies[1].ID
	if c.Dismiss == "recap:"+c.HeroID+":decline" {
		if prepare || len(c.Replies) > 0 && action == "reply:"+c.Replies[0].ID {
			if prepare {
				f.questItem(kitKey(c.HeroID), openingSeek)
				f.Progress.Message = f.currentStoryCard().Objective
			}
			f.journalAction("pin:story:" + c.HeroID)
			f.meeting = questMeeting{}
		}
		return
	}
	if f.meeting.storySite != "" && len(c.Replies) > 0 && c.Replies[0].ID == "opening:"+c.HeroID && (prepare || action == "reply:"+c.Replies[0].ID) {
		f.meeting = questMeeting{}
		route := directOpening
		if f.done(detourID(c.HeroID)) {
			route = detourOpening
		}
		if f.Marks == nil {
			f.Marks = map[string]int{}
		}
		f.Marks["opening:"+c.HeroID] = route
		if prepare {
			f.Marks[kitKey(c.HeroID)] = openingSeek
		}
		run, _ := f.activeFellow()
		if run == nil {
			f.focusOpening(c.HeroID)
		}
		f.finishChapter(f.story(c.HeroID), 0, false)
		confirmation := c.Quest
		if run == nil && !f.HideObjective {
			confirmation = f.currentStoryCard().Objective
		}
		f.Progress.Message = "Quest accepted • " + confirmation
		return
	}
	if f.meeting.landing {
		f.claimLanding(action)
		return
	}
	if f.meeting.contract != "" {
		if f.meeting.contractExit {
			if action != "reply:"+c.Replies[1].ID {
				return
			}
			if f.meeting.contractRecall {
				f.meeting = questMeeting{}
				f.castFor("retreat", "")
			} else {
				f.contractAction("leave")
			}
			return
		}
		alternative := action == "reply:contract:alternative"
		if (action == "reply:contract:claim" || alternative) && f.contractCard() != nil {
			f.finishContract(true, alternative)
		}
		return
	}
	if strings.HasPrefix(action, "reply:lock:") {
		f.lockReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:aid:") {
		f.fellowReply(action)
		return
	}
	if strings.HasPrefix(action, "reply:keeper:") {
		f.keeperReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:lostcoals:") {
		f.lostCoalReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:nine:") {
		f.nineReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:lastwatch:") {
		f.lastWatchReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:manifest:") {
		f.manifestReply(c, action)
		return
	}
	if len(c.Replies) > 0 && c.Replies[0].ID == "homecoming:"+c.HeroID {
		if action == "reply:"+c.Replies[0].ID {
			d := f.story(c.HeroID)
			if d.Chronicle.Watch != nil {
				delete(f.Marks, lastWatch)
			}
			if d.Chronicle.Manifest != nil && f.Marks[ferryService] == 0 {
				f.questItem(ferryService, 1)
			}
			if d.Chronicle.Nine != nil {
				if v := f.nineRun(d); v != nil && v.Rescued == 9 {
					f.Marks[nineKept] = v.Cargo
				}
				f.clearCable()
			}
			f.finishChapter(d, homecoming, false)
		}
		return
	}
	if strings.HasPrefix(action, "reply:toll:") {
		f.tollReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:utility:") {
		f.utilityReply(action)
		return
	}
	if strings.HasPrefix(action, "reply:rivet:") {
		f.rivetReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:survey_cut:") {
		f.miningReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:roost:") {
		f.roostReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:conch:") {
		f.conchReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:testimony:") {
		f.testimonyReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:work_order:") {
		f.workshopReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:ink:") {
		f.inkReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:reedway:") {
		f.reedwayReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:assay:") {
		f.assayReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:side:") {
		if s := f.sideAt(f.detourHost); s != nil {
			s.jobs(f).reply(c, action, func(m jobStep, chosen int) string { return s.advance(f, m, chosen) })
		}
		return
	}
	if strings.HasPrefix(action, "reply:flue:") {
		f.flueReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:swarm:") {
		f.swarmReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:quorum:") {
		f.quorumReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:lift:") {
		f.liftReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:choir:") {
		f.choirReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:hearing:") {
		f.hearingReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:grovewalk:") {
		f.grovewalkReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:wage:") {
		f.wageReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:plumb:") {
		f.plumbReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:apiary:") {
		f.apiaryReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:nursery:") {
		f.nurseryReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:shift:") {
		f.watchReply(c, action)
		return
	}
	if c.Quest != "" {
		f.detourReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:bell:") {
		f.bellReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:approach:") {
		f.approachReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:vow:") {
		f.vowReply(c, action)
		return
	}
	if strings.HasPrefix(action, "reply:pledge:") {
		f.pledge(c, action)
		return
	}
	cfg := f.story(c.HeroID).Council
	for _, a := range c.Replies {
		if action != "reply:"+a.ID {
			continue
		}
		if a.ID != c.HeroID+"-"+strconv.Itoa(cfg.Correct) {
			f.questItem("tried:"+a.ID, len(cfg.Answers)-len(c.Replies)+1)
			return
		}
		f.questItem("council:"+c.HeroID, 1)
		f.give(cfg.Supply, 1)
		f.receipt(c.Name, 0, 0, c.Reward, "")
		f.meeting.residentReward = c.Reward
		f.Progress.Message = c.Name + " • " + f.meeting.residentReward
		return
	}
}
