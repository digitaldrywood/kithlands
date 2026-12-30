package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

func (q questDef) recommended(level, size int) bool {
	return q.Campaign && (size >= q.RecommendFromSize || q.pairStart) && q.Level <= level && level-q.Level <= 2
}

type questTopic struct {
	recommended bool
	PartyGuide  string `json:"party_guide,omitempty"`
	PartyStart  bool   `json:"party_start,omitempty"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Level       int    `json:"level"`
	Status      string `json:"status"`
}

func (q questDef) topic(status string, level, size int) questTopic {
	recommended := q.recommended(level, size)
	return questTopic{
		ID: q.ID, Name: q.Name, Level: q.Level, Status: status, recommended: recommended,
		PartyGuide: q.PartyGuide, PartyStart: status == "offer" && q.OriginPartyStart && recommended,
	}
}

func (q questTopic) priority(level int, pinned string) int {
	switch {
	case q.Status == "ready" && q.ID == pinned:
		return -1
	case q.Status == "ready":
		return 0
	case q.ID == pinned:
		return 1
	}
	offer := q.Status == "offer"
	switch {
	case q.Level > level+2 && offer:
		return 8
	case q.Level > level+2:
		return 7
	case q.Level < level-2 && offer:
		return 6
	case q.Level < level-2:
		return 5
	case !offer || q.PartyStart:
		return 2
	case q.recommended:
		return 3
	default:
		return 4
	}
}

func compareTopics(a, b questTopic, level int, pinned string) int {
	left, right := a.Level-level, b.Level-level
	return cmp.Or(cmp.Compare(a.priority(level, pinned), b.priority(level, pinned)), cmp.Compare(max(left, -left), max(right, -right)), cmp.Compare(a.Level, b.Level))
}

type questMeeting struct {
	crossing          string
	routeSupply       *wildRegion
	intakeSupply      string
	project           string
	storySite         string
	residentReward    string
	reminder          bool
	returningKeepsake bool
	fellow            string
	landing           bool
	contract          string
	contractExit      bool
	contractRecall    bool
	liftOffer         bool
	brushSite         string
	brush             *brushPuzzle
	puzzleHint        string
	host, selected    string
	fitHero           string
	reviewClue        string
	serviceReady      string
	serviceMiss       string
	paid              *councilCard
}

func (f *fieldSession) approachGuard(road questApproach) patrol {
	for _, guard := range f.world.Patrols {
		if guard.ID == road.Patrol {
			if guard.Name == "" {
				guard.Name = f.rules.Foes[guard.Kind].Name
			}
			return guard
		}
	}
	return patrol{}
}

func (f *fieldSession) guardedApproach(npc fieldSite) (questApproach, bool) {
	road, ok := f.world.Approaches[npc.ID]
	return road, ok && f.activeLevel() < road.guard.Level && !f.near(npc)
}

func (f *fieldSession) approachAdvice(npc fieldSite) string {
	road, warn := f.guardedApproach(npc)
	if !warn {
		return ""
	}
	guard := road.guard
	warning := fmt.Sprintf("A level %d %s patrols the road to %s.", guard.Level, guard.Name, npc.Name)
	for _, id := range road.Practice {
		if f.done(id) {
			continue
		}
		for _, q := range f.questBook {
			if q.ID == id && f.questUnlocked(q) {
				if f.Marks["accepted:"+id] > 0 {
					return warning + " Finish “" + q.Name + "” first."
				}
				return warning + " Ask " + f.place(q.NPC).Name + " about “" + q.Name + "” first."
			}
		}
	}
	return warning
}

func (f *fieldSession) questAdvice(q questDef) string {
	if pair := q.PairedVictory; pair != nil && pair.AlternatePartner != "" && len(f.pairedPatrols(q)) == 0 {
		return ""
	}
	if q.WorkSite != "" && f.needsInvestigation(q) {
		return ""
	}
	if r, ok := f.commissionRecipe(q); ok {
		return f.commissionBudget(q, r, true)
	}
	if q.ID == "bells" {
		return f.crewSignal()
	}
	if q.guardName != "" && f.Progress.Size == 1 && f.activeLevel() <= q.Level && (f.needsInvestigation(q) || !f.memoryAccepted(q)) {
		return fmt.Sprintf("Level %d %s · Bring a companion to %s.", q.Level, q.guardName, q.Landmark)
	}
	if route := q.SplitApproach; route != nil && f.Progress.Size < q.RecommendFromSize {
		advice := route.Primary
		if f.patrolDestination(q).ID == q.Alternate {
			advice = route.Alternate
		}
		return strings.TrimSpace(f.recruitmentHint() + "\n" + advice)
	}
	kind, ok := strings.CutPrefix(q.Event, "kill:")
	if !ok || !f.rules.Foes[kind].Boss {
		return q.PartyAdvice
	}
	if hint := f.recruitmentHint(); hint != "" {
		return "Boss · Three heroes recommended\n" + hint
	}
	return "Boss · Watch for " + f.rules.Foes[kind].Cast + "."
}

func (f *fieldSession) hostStatus(q questDef) string {
	switch {
	case f.done(q.ID):
		return "done"
	case f.progress(q) >= q.Goal && !f.needsPreparation(q) && !f.needsInvestigation(q):
		return "ready"
	case f.Marks["accepted:"+q.ID] > 0 || q.Companion != "" && f.memoryAccepted(q):
		return "active"
	default:
		return "offer"
	}
}

func (f *fieldSession) huntStatus(h wildHunt) string {
	switch {
	case f.done(h.Host):
		return "done"
	case f.Marks[h.Host] == 0:
		return "offer"
	case h.Host == beeHunt && f.Marks[beeHome] == 3:
		return "ready"
	case h.Host == fuelHunt && f.Marks[tallyChoice] != 0:
		return "ready"
	case f.Marks["hunt:"+h.Host] >= h.Goal:
		return "ready"
	default:
		return "active"
	}
}

func (f *fieldSession) questHosts() map[string]string {
	hosts := make(map[string]string)
	f.roostHosts(hosts)
	f.conchHosts(hosts)
	f.testimonyHosts(hosts)
	f.reedwayHosts(hosts)
	f.assayHosts(hosts)
	for _, s := range f.sides {
		if s.home == f.errandID() {
			s.jobs(f).hosts(hosts)
		}
	}
	f.flueHosts(hosts)
	f.swarmHosts(hosts)
	f.quorumHosts(hosts)
	f.liftHosts(hosts)
	f.choirHosts(hosts)
	f.hearingHosts(hosts)
	f.grovewalkHosts(hosts)
	f.wageHosts(hosts)
	f.plumbHosts(hosts)
	f.apiaryHosts(hosts)
	f.nurseryHosts(hosts)
	if q, n := f.watchCurrent(); q != nil {
		host := f.watchShift.Host
		switch {
		case f.Marks["accepted:"+q.ID] == 0:
			if f.activeLevel() >= q.Level {
				hosts[host] = "offer"
			}
		case n == len(q.Steps):
			hosts[host] = "ready"
		default:
			hosts[host] = "active"
		}
	}
	if f.inLock() && f.Lock != nil && f.Lock.Phase == "return" {
		hosts[dock] = "ready"
	}
	if id := f.errandID(); f.guideReady(id) {
		hosts[fellowID(id, 0)] = "ready"
	} else if guide := f.trackableGuide(); guide != "" {
		hosts[guide] = "offer"
	}
	if f.Rescue.Active && f.Rescue.Ready {
		hosts[f.frontierStage().ID] = "ready"
	}
	if f.Contract != nil && f.Contract.Ready {
		hosts[f.contractGoal().ID] = "ready"
	}
	if d := f.story(f.soloID()); d.ID != "" {
		if n := f.pupilStep(d.ID); n != 0 {
			hosts[d.stepID(pupilSite(n))] = "active"
		} else if f.kitStage(d) == openingSeek {
			hosts[d.stepID(-2)] = "active"
		} else if f.fittingTool(d) {
			hosts[d.stepID(0)] = "active"
		} else if site := f.reminderSite(d); site != "" {
			hosts[site] = "active"
		}
		if f.Chapters[d.ID] == 0 {
			hosts[d.stepID(0)] = "offer"
		} else if step := f.ferryAssayStep(); step != nil {
			hosts[step.Site] = "active"
		} else if f.Chapters[d.ID] == homecoming {
			hosts[d.stepID(homecoming)] = "ready"
		} else if target, ok := f.vowTarget(d); ok && target.Site == councilVisit {
			hosts[d.stepID(councilVisit)] = "ready"
		} else if site, _, kind := f.openDecision(d); site != "" {
			hosts[site] = kind
		}
	}
	for _, q := range f.openBook() {
		if !f.questUnlocked(q) || f.done(q.ID) {
			continue
		}
		status := f.hostStatus(q)
		if w, ok := f.nextWitness(q); ok && hosts[w.NPC] == "" {
			hosts[w.NPC] = "active"
		}
		old := hosts[q.NPC]
		if old == "" || old == "active" || status == "ready" {
			hosts[q.NPC] = status
		}
	}
	for _, r := range f.wild.Regions {
		if status := f.routeStatus(r); status != "done" {
			hosts[r.Steps[0].Site] = status
		}
		if !f.done(r.Hunt.Host) {
			hosts[r.Hunt.Host] = f.huntStatus(r.Hunt)
		}
	}
	if status := f.deltaStatus(); status != "done" {
		hosts["sun_home"] = status
	}
	if host, status := f.crossingHost(); host != "" {
		hosts[host] = status
	}
	return hosts
}

func (f *fieldSession) preferTrackedSpeaker(v *fieldFrame) {
	if len(v.Nearby) < 2 || v.Combat || v.HideObjective || v.Guidance == "" || f.investigationAt(v.Nearby[0].ID) != nil {
		return
	}
	var speaker string
	if v.Guidance == "@story" {
		speaker = strings.TrimPrefix(v.Story.Action, "use:")
	} else {
		for _, q := range v.Quests {
			if q.ID != v.Guidance || q.Done {
				continue
			}
			nearest := f.place(v.Nearby[0].ID)
			byForge := nearest.Kind == "forge" && f.anchor().dist(nearest.point) > interactionReach/2
			if q.Ready || q.ID == v.Pinned || q.Offer && q.Recommended && byForge {
				speaker = q.Speaker
				if speaker == "" {
					speaker = strings.TrimPrefix(q.Action, "use:")
				}
				break
			}
		}
	}
	if speaker == "" || v.QuestHosts[speaker] == "" {
		return
	}
	for i, option := range v.Nearby {
		if option.ID == speaker {
			copy(v.Nearby[1:i+1], v.Nearby[:i])
			v.Nearby[0] = option
			return
		}
	}
}

func (f *fieldSession) activeSpeaker(q questDef) string {
	if w, ok := f.nextWitness(q); ok {
		return w.NPC
	}
	if _, ok := f.commissionRecipe(q); ok || f.serviceLesson(q) != nil {
		return q.NPC
	}
	return ""
}

func (f *fieldSession) openQuestTopic(id string) bool {
	for _, q := range f.openBook() {
		if q.ID != id || !f.questUnlocked(q) {
			continue
		}
		speaker := q.NPC
		switch f.hostStatus(q) {
		case "offer", "ready":
		case "active":
			speaker = f.activeSpeaker(q)
			if speaker == "" {
				return false
			}
		default:
			return false
		}
		if !f.near(f.place(speaker)) {
			f.Progress.Message = "Move closer to interact."
			return false
		}
		if !f.openQuestHost(speaker) {
			return false
		}
		f.meeting.selected = id
		return true
	}
	return false
}

func (f *fieldSession) openQuestHost(id string) bool {
	if f.inBattle() || !f.near(f.place(id)) {
		return false
	}
	f.meeting = questMeeting{host: id}
	card := f.hostCard()
	if card == nil {
		f.meeting = questMeeting{}
		return false
	}
	f.meeting.selected = card.Selected
	f.events = append(f.events, fieldEvent{Kind: "council", Target: id})
	return true
}

const dockHomeGuide = "guide:home"

func (f *fieldSession) homeFromHost() (string, int) {
	var quest string
	var leg int
	switch f.meeting.host {
	case "shoal_carpenter":
		quest, leg = "shoal_light", millPilot
	case "choir_pell":
		quest, leg = "coal_roof", millCage
	default:
		return "", 0
	}
	if !f.done(quest) || !f.near(f.place(f.meeting.host)) || f.inBattle() {
		return "", 0
	}
	return quest, leg
}

func (f *fieldSession) hostCard() *councilCard {
	if f.meeting.host == woodCarver || f.meeting.host == shelfCarver {
		return f.whaleCard()
	}
	c := f.warrantCard(f.questPage(f.meeting))
	if quest, leg := f.homeFromHost(); leg != 0 {
		if c == nil {
			c = &councilCard{Selected: quest, Name: f.place(f.meeting.host).Name, Quest: f.secondToll.coal.MillTitle, Question: f.place(millStop(leg)).Name}
			c.Replies = []answer{{ID: dockHomeGuide, Label: f.secondToll.coal.MillTitle}}
		} else {
			c.Batch = append(c.Batch, answer{ID: dockHomeGuide, Label: f.secondToll.coal.MillTitle})
		}
	}
	if c == nil || len(c.Topics) < 2 {
		return c
	}
	for _, status := range []string{"ready", "offer"} {
		var ids []string
		for _, topic := range c.Topics {
			if topic.Status == status {
				ids = append(ids, topic.ID)
			}
		}
		if len(ids) < 2 {
			continue
		}
		label, verb := "Accept all", "accept_all"
		if status == "ready" {
			label, verb = "Turn in all", "turn_in_all"
			ids = slices.DeleteFunc(ids, func(id string) bool {
				return f.batchPage(id, "complete") == nil
			})
		}
		if len(ids) >= 2 {
			c.Batch = append(c.Batch, answer{ID: verb + ":" + f.meeting.host + ":" + strings.Join(ids, ","), Label: fmt.Sprintf("%s (%d)", label, len(ids))})
		}
	}
	return c
}

func (f *fieldSession) batchPage(id, verb string) *councilCard {
	m := f.meeting
	m.selected, m.reviewClue, m.paid = id, "", nil
	page := f.questPage(m)
	if page == nil || page.Selected != id || len(page.Replies) != 1 || page.Replies[0].ID != verb+":"+id || page.Errand.OptionalLoot != nil && verb == "complete" {
		return nil
	}
	return page
}

func (f *fieldSession) replyBatch(action string) {
	kind, rest, _ := strings.Cut(action, ":")
	_, list, _ := strings.Cut(rest, ":")
	ids := strings.Split(list, ",")
	verb := "complete"
	if kind == "accept_all" {
		verb = "accept"
	}
	var receipts []*councilCard
	var accepted []string
	for _, id := range ids {
		page := f.batchPage(id, verb)
		if page == nil {
			continue
		}
		before := f.meeting
		f.meeting.selected, f.meeting.reviewClue, f.meeting.paid = id, "", nil
		f.hostReply(page, "reply:"+page.Replies[0].ID)
		if verb == "accept" && f.batchPage(id, "accept") == nil {
			accepted = append(accepted, id)
		} else if f.meeting.paid != nil {
			receipts = append(receipts, f.meeting.paid)
		} else {
			f.meeting = before
		}
	}
	if len(accepted) > 0 {
		f.meeting.selected = accepted[0]
		f.journalAction("pin:" + accepted[0])
		f.Progress.Message = fmt.Sprintf("Accepted %d quests", len(accepted))
	}
	if len(receipts) > 1 {
		last := f.meeting.paid
		var names []string
		for _, paid := range receipts {
			line := paid.Quest
			if paid != last {
				last.Errand.XP += paid.Errand.XP
				last.Errand.Gold += paid.Errand.Gold
				if paid.Errand.Item != "" {
					line += " · " + paid.Errand.Item
				}
			}
			names = append(names, line)
		}
		if page := f.questPage(f.meeting); page != nil {
			for _, topic := range page.Topics {
				if topic.Status == "ready" && f.Marks["refit:"+topic.ID] > 0 {
					names = append(names, topic.Name)
				}
			}
		}
		last.Quest = fmt.Sprintf("%d quests turned in", len(receipts))
		last.Clue = strings.Join(names, "\n")
		f.Progress.Message = last.Quest
	}
}

func (f *fieldSession) questPage(m questMeeting) *councilCard {
	site := f.place(m.host)
	if site.ID == "" || !f.near(site) || f.inBattle() {
		return nil
	}
	var topics []questTopic
	var selected questDef
	var count int
	var status string
	level := f.activeLevel()
	compare := func(a, b questTopic) int { return compareTopics(a, b, level, f.Pinned) }
	var best questTopic
	consider := func(q questDef, s string, n int) {
		topic := q.topic(s, level, f.Progress.Size)
		if s == "ready" && q.Refit != nil && f.Marks["refit:"+q.ID] > 0 {
			topic.Name = "Choose reward · " + topic.Name
		}
		if q.Companion != "" {
			topic.Name = f.hero(q.Companion).Name + " · " + topic.Name
		}
		topics = append(topics, topic)
		if best.ID == "" || q.ID == m.selected || best.ID != m.selected && compare(topic, best) < 0 {
			selected, status, count, best = q, s, n, topic
		}
	}
	for _, q := range f.openBook() {
		if q.NPC == m.host && f.questUnlocked(q) && !f.done(q.ID) {
			consider(q, f.hostStatus(q), f.progress(q))
		} else if w, ok := f.nextWitness(q); ok && w.NPC == m.host {
			consider(q, "active", f.progress(q))
		}
	}
	for _, r := range f.wild.Regions {
		if r.Steps[0].Site == m.host && f.routeStatus(r) != "done" {
			consider(f.routeOffer(r))
		}
	}
	if r, ok := f.nearbyHunt(m.host); ok && !f.done(m.host) {
		h, n := f.huntTerms(r)
		offer := questDef{ID: h.Host, Name: h.Title, Level: r.Level, Description: h.Story, Objective: f.huntObjective(h), Goal: h.Goal, XP: h.XP, Gold: h.Gold, Quality: h.Quality}
		if h.Supply != nil {
			offer.Benefit = f.huntGift(h.Supply)
			offer.Icon = f.material(h.Supply.Item).Icon
		}
		if h.Host == ridgeHunt && f.done("load_wick") {
			offer.Description += " " + f.secondToll.cargo.Ridge.Hint
		}
		if h.Host == beeHunt && f.Marks[beeHome] == 3 {
			offer.Objective = h.Objective
		}
		if h.Host == fuelHunt && f.Marks[tallyChoice] != 0 {
			offer.Objective = f.secondToll.cargo.Tallies.Route
		}
		consider(offer, f.huntStatus(h), n)
	}
	if m.host == "sun_home" && f.deltaStatus() != "done" {
		consider(f.deltaOffer())
	}
	if host, status := f.crossingHost(); host != "" && host == m.host {
		consider(f.crossingOffer(status))
	}
	slices.SortStableFunc(topics, compare)
	if m.paid != nil {
		receipt := *m.paid
		f.fittedReceipt(&receipt, m.fitHero)
		receipt.Topics = append(slices.Clip(receipt.Topics), topics...)
		f.pilotDirections(&receipt, site)
		return &receipt
	}
	if len(topics) == 0 {
		if site.ID == "salt_linn" {
			card := &councilCard{Name: site.Name, Place: site.Name, Selected: "salt_gate", Solved: true}
			if f.pilotDirections(card, site) {
				return card
			}
		}
		return nil
	}
	q := f.questDirections(selected)
	f.offerRefit(&q)
	if f.revisiting(q) {
		count = f.progress(q)
	}
	details := &errandDetails{PartyGuide: q.PartyGuide, Status: status, Level: q.Level, Count: min(count, q.Goal), Goal: q.Goal, XP: f.remainingQuestXP(q), Gold: q.Gold}
	if pair := q.PairedVictory; pair != nil && pair.AlternatePartner == "" && f.Marks["paired:"+q.ID] > 0 {
		details.Count, details.Goal = 2, 2
	}
	details.Training = f.questTrainingFor(details.XP, q.Level, q.XP)
	details.Regroup = f.lightshipRest(site)
	if status == "offer" || status == "active" {
		details.Work = f.questAdvice(q)
		if q.ID == backPayQuest {
			details.Work = f.secondToll.mint.Pay.Hint
		}
		if q.ID == "salt_berth" && details.Work == "" {
			details.Work = f.ferryPackingAdvice(site)
		}
		if details.Work == "" {
			details.Work = f.winterPackingAdvice(site)
		}
	}
	if status == "ready" && q.ID == "salt_glare" && f.done("salt_flask") {
		details.Work = f.ferryPackingAdvice(site)
	}
	if status == "ready" && q.Evidence != nil && f.Marks["picked:"+q.ID+":"+evidenceSource] == 0 {
		details.Work = f.evidenceHint(q)
		q.Description = strings.TrimSuffix(q.Description, "\n"+details.Work)
		details.OptionalLoot = f.clueLocation(q)
	}
	if f.needsInvestigation(q) && count >= q.Goal {
		details.Count, details.Goal = 0, 1
	}
	if q.Prepare != nil && f.Marks["prepare:"+q.ID] > 0 && count >= q.Goal {
		details.Count, details.Goal = 0, 1
		if !f.needsPreparation(q) {
			details.Count = 1
		}
	}
	var loot []string
	if offer := q.rewardOffer(); offer != "" {
		loot = append(loot, offer)
		details.Icon = q.Icon
	}
	if q.Keepsake != nil {
		details.Choices = f.keepsakeChoices(q)
	} else if quality := f.questQuality(q); quality > 0 {
		piece := f.questPiece(q.ID, q.Companion)
		if status == "ready" {
			f.previewTurnIn(details, piece, q.Companion, quality)
			loot = append(loot, details.Item)
		} else {
			loot = append(loot, f.economy.Rarities[quality]+" "+piece.Name)
			details.Icon = piece.Icon
			details.rewardArt = piece.rewardArt()
			if status == "offer" || status == "active" {
				details.Bonus = f.questGearFit(piece, q.Companion, q.Level)
			}
		}
	}
	if q.Companion != "" {
		gift := f.material(f.memoryGift(q.Companion))
		loot = append(loot, gift.Name)
		if bonus := f.previewMemoryBonus(q, details.XP); bonus > 0 {
			loot = append(loot, fmt.Sprintf("+%d mastery", bonus))
		}
		if details.Icon == "" {
			details.Icon = gift.Icon
		}
	}
	if reward := f.travelReward(q.ID, strings.Join(loot, " • ")); reward != "" {
		details.Item = reward
		details.Quantity = 1
		details.Description = details.Item
	}
	clue := q.Description
	if speaker, line, ok := strings.Cut(clue, " • "); ok && strings.Contains(site.Name, speaker) {
		clue = line
	}
	if q.Companion != "" {
		clue = f.hero(q.Companion).Name + " • " + clue
	}
	if status == "ready" && q.Item != "" && (q.Prepare == nil || f.Marks["prepare:"+q.ID] == 0) {
		q.Objective = f.handoffSummary(q)
	}
	if status == "ready" && q.ReadyLine != "" {
		clue = q.ReadyLine
	}
	if len(q.Patrols) > 0 {
		if status != "ready" {
			clue += " " + q.Objective + "."
		}
		q.Objective = f.patrolObjective(q)
	}
	c := &councilCard{Topics: topics, Selected: q.ID, Name: site.Name, Quest: q.Name, Question: q.Objective, Clue: clue, Errand: details, Replies: []answer{}}
	switch status {
	case "offer":
		c.Replies = append(c.Replies, answer{ID: "accept:" + q.ID, Label: "Accept quest"})
	case "ready":
		if f.keeperPunches(q, c) {
			return c
		}
		if step := f.Marks["roll_call:"+q.ID]; step >= 0 && step < len(q.Signals) {
			signal := q.Signals[step]
			c.Clue, c.Question = signal.Prompt, signal.Action
			details.Status, details.Count, details.Goal = "active", step, len(q.Signals)
			details.Choices = nil
			c.Replies = []answer{{ID: fmt.Sprintf("signal:%s:%d", q.ID, step), Label: signal.Action}}
			return c
		}
		if q.Evidence != nil && q.Evidence.CoachDiscount > 0 && f.Marks["picked:"+q.ID+":"+evidenceSource] == 0 {
			if m.reviewClue != q.ID {
				c.Replies = append(c.Replies, answer{ID: "review_clue:" + q.ID, Label: "Review missing clue"})
			} else {
				details.Work = fmt.Sprintf("Finish now and you lose %d bonus gold. You’ll pay full fare on every ride instead of saving %d gold per trip.", q.Evidence.Gold, q.Evidence.CoachDiscount)
				c.Replies = append(c.Replies, answer{ID: "forfeit:" + q.ID, Label: "Give up discount"})
			}
			return c
		}
		token, warning := f.handoffReview(q)
		if warning != "" {
			c.Question += "\n" + warning
		}
		if q.ID == backPayQuest {
			f.backPayCard(q, c, token)
		} else if f.woolOffer(q) {
			f.woolCard(q, m, c, token)
		} else if q.Keepsake != nil {
			f.previewFits(q, m, c)
			for _, choice := range details.Choices {
				c.Replies = append(c.Replies, answer{ID: "complete:" + q.ID + ":" + choice.ID + token, Label: choice.Name})
			}
		} else {
			label := "Complete quest"
			if details.OptionalLoot != nil {
				label = "Finish without clue"
			}
			if warning != "" {
				label = "Use supplies"
			}
			c.Replies = append(c.Replies, answer{ID: "complete:" + q.ID + token, Label: label})
		}
	case "active":
		if l := f.serviceLesson(q); l != nil {
			f.serviceCard(c, m, l)
			return c
		}
		if w, ok := f.nextWitness(q); ok && w.NPC == m.host {
			c.Clue = w.Line
			c.Replies = append(c.Replies, answer{ID: "witness:" + q.ID, Label: w.Reply})
		} else {
			offer, warning, canPay := f.commissionOffer(q)
			if canPay {
				offer.Preview = "Spend the supplies and pay now"
				c.Replies = append(c.Replies, offer)
			}
			if helper := f.orderCrafter(selected); helper != nil {
				recipe, _ := f.questRecipe(selected)
				c.Question = selected.Objective
				if q.Goal-f.progress(q) > 1 {
					details.Work = "If you hire out all remaining batches\n" + details.Work
					if canPay {
						c.Replies[0].Preview = "Pay for one batch and use " + recipe.Ingredients
					}
				} else {
					details.Work = "Supplies in your bags · " + recipe.Ingredients
				}
				if !canPay {
					details.Work += fmt.Sprintf("\nNext batch costs %d gold · You have %d", q.Commission, f.Gold)
				}
				c.Replies = append(c.Replies, answer{
					ID:      "crafter:" + q.ID + ":" + helper.Hero,
					Label:   "Switch to " + helper.Name + " · " + helper.Trade,
					Preview: fmt.Sprintf("Craft at %s · Save %dg per batch", f.place(selected.To).Name, q.Commission),
				})
			}
			if warning != "" {
				c.Question += "\n" + warning
			}
			if len(c.Replies) == 0 && f.Pinned != q.ID {
				c.Replies = append(c.Replies, answer{ID: "track:" + q.ID, Label: "Track quest"})
			}
		}
	}
	return c
}

func (f *fieldSession) hostReply(c *councilCard, action string) {
	m := &f.meeting
	if action == "reply:"+dockHomeGuide {
		_, leg := f.homeFromHost()
		if leg == 0 {
			return
		}
		f.startMillGuide(leg)
		f.meeting = questMeeting{}
		f.Progress.Message = f.secondToll.coal.MillTitle + " · " + f.place(millStop(leg)).Name
		return
	}
	for _, batch := range c.Batch {
		if action == "reply:"+batch.ID && !batch.Active {
			if strings.HasPrefix(batch.ID, "wear_reward:") {
				f.commerce("equip:" + c.Errand.GearID)
				return
			}
			if hero, ok := strings.CutPrefix(batch.ID, "fit:"+c.Selected+":"); ok {
				m.selected, m.fitHero = c.Selected, hero
				return
			}
			if batch.ID == warrantNews {
				m.selected = warrantNews
				return
			}
			f.replyBatch(batch.ID)
			return
		}
	}
	c.Batch = nil
	if id, ok := strings.CutPrefix(action, "reply:topic:"); ok {
		if slices.ContainsFunc(c.Topics, func(t questTopic) bool { return t.ID == id && t.Status != "done" }) {
			m.selected = id
			m.fitHero = ""
			m.reviewClue = ""
			m.serviceReady, m.serviceMiss = "", ""
			m.paid = nil
		}
		return
	}
	index := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if index < 0 {
		return
	}
	verb, id, _ := strings.Cut(c.Replies[index].ID, ":")
	if verb == "punch" {
		f.keeperPunch(c.Selected, m.host, index)
		return
	}
	if verb == "practice" || verb == "serve" {
		f.serviceReply(c, verb, id)
		return
	}
	if verb == "signal" {
		quest, stage, _ := strings.Cut(id, ":")
		for _, q := range f.openBook() {
			if q.ID != quest || q.NPC != m.host || !f.near(f.place(q.NPC)) || f.inBattle() || f.hostStatus(q) != "ready" {
				continue
			}
			key := "roll_call:" + q.ID
			step := f.Marks[key]
			if step >= 0 && step < len(q.Signals) && stage == fmt.Sprint(step) {
				f.Marks[key]++
				f.events = append(f.events, fieldEvent{Kind: "chime", Target: m.host, Label: "signal", Amount: q.Signals[step].Beats})
			}
			return
		}
		return
	}
	if verb == "review_clue" {
		m.reviewClue = id
		return
	}
	if verb == "forfeit" {
		verb = "complete"
	}
	if verb == "witness" {
		for _, q := range f.openBook() {
			if w, ok := f.nextWitness(q); ok && q.ID == id && w.NPC == m.host && f.near(f.place(w.NPC)) && !f.inBattle() {
				f.questItem("witness:"+id, 1)
				f.Pinned = id
				f.Progress.Message = f.questDirections(q).Objective
				f.meeting = questMeeting{}
				return
			}
		}
		return
	}
	if verb == "crafter" {
		order, hero, ok := strings.Cut(id, ":")
		if !ok || order != c.Selected || !f.near(f.place(m.host)) || f.inBattle() {
			return
		}
		for _, q := range f.openBook() {
			if q.ID != order || q.NPC != m.host {
				continue
			}
			if helper := f.orderCrafter(q); helper != nil && helper.Hero == hero {
				f.handoff(slices.Index(f.Lineup[:f.Progress.Size], hero))
				f.journalAction("pin:" + order)
				f.meeting = questMeeting{}
				f.Progress.Message = helper.Name + " · " + f.place(q.To).Name
			}
			return
		}
		return
	}
	if verb == "commission" {
		f.commissionQuest(m.host, id)
		return
	}
	if verb == "track" {
		if f.journalAction("pin:"+id) && c.Solved {
			f.meeting = questMeeting{}
		}
		return
	}
	gearCount := len(f.Equipment)
	var choice string
	if verb == "complete" && len(c.Errand.Choices) > 0 {
		base, token, _ := strings.Cut(id, ":review:")
		id, choice, _ = strings.Cut(base, ":")
		if token != "" {
			id += ":review:" + token
		}
	}
	route := slices.IndexFunc(f.wild.Regions, func(r wildRegion) bool { return r.Steps[0].Site == m.host && r.ID == id })
	if m.host == "sun_home" && id == f.wild.Delta.Tale.ID {
		if !f.deltaReply(verb) {
			return
		}
	} else if id == f.wild.Crossing.ID {
		if !f.crossingReply(m.host, verb) {
			return
		}
	} else if route >= 0 {
		if !f.routeReply(f.wild.Regions[route], verb) {
			return
		}
	} else if district, wild := f.nearbyHunt(m.host); wild {
		if !f.wildHostReply(m.host, verb) {
			return
		}
		if verb == "complete" {
			h, _ := f.huntTerms(district)
			c.Clue = h.Finish
			if id == ridgeHunt && f.Marks[ridgeLamp] == 3 {
				c.Clue = f.secondToll.cargo.Ridge.Last
			}
			if _, ok := f.huntHandoff(district); ok {
				c.Clue = district.Hunt.Supply.Handoff
				if id == fuelHunt && f.Marks[tallyChoice] != 0 {
					c.Clue = f.tallyNote() + " " + c.Clue
				}
			}
		}
	} else {
		cmd := "quest:" + id
		if verb == "accept" {
			cmd = "quest:accept:" + id
		}
		if !f.questChoice(cmd, choice) {
			return
		}
		if base, _, reviewed := strings.Cut(id, ":review:"); reviewed {
			id = base
			c.Question, _, _ = strings.Cut(c.Question, "\n")
		}
	}
	if verb == "accept" {
		f.journalAction("pin:" + id)
		return
	}
	paid := f.Recent[0]
	if id == f.wild.Crossing.ID {
		c.Clue = f.wild.Crossing.Finish
	}
	details := *c.Errand
	c.Replies = []answer{}
	var leads []questDef
	var threads []questThread
	for _, q := range f.openBook() {
		if q.ID == id {
			if f.woolOffer(q) || q.ReturnNote != "" && c.Question == q.ReturnNote {
				c.Question = ""
			}
			if q.Evidence != nil {
				details.Work = ""
			}
			q = f.questNarrative(q)
			threads = q.Threads
		}
		if q.ID == id && q.Coda != "" {
			c.Clue = q.Coda
			if q.Finding != "" && c.Question == q.Finding {
				c.Question = ""
			}
			if q.Companion != "" {
				c.Clue = f.hero(q.Companion).Name + " • " + q.Coda
			}
		}
		if f.previousQuest(q) == id && !f.done(q.ID) {
			leads = append(leads, q)
		} else if id == "salt_wages" && q.ID == storeQuest && f.activeLevel() < 15 && f.hostStatus(q) == "offer" {
			leads = append(leads, q)
		} else if id == fuelHunt && q.ID == f.secondToll.cargo.Quench.Quest.ID && f.activeLevel() < f.secondToll.cargo.Jobs[2].Quest.Level && f.hostStatus(q) == "offer" {
			q.Name = fmt.Sprintf("%s · %d XP", q.Name, f.remainingQuestXP(q))
			leads = append(leads, q)
		} else if q.ID == passCart && f.freightHuntLead(id, q) {
			q.Name = "Solo · " + q.Name
			leads = append(leads, q)
		}
	}
	if q, ok := f.wildLead(id); ok {
		if len(leads) == 1 && leads[0].ID == passCart {
			q.Name = "Elite · " + q.Name
			details.Work = ""
		}
		leads = append(leads, q)
	}
	if id == f.court.Dock.After && f.Lock == nil && !f.done(lockQuest) {
		p := f.court.Dock
		details.Work = fmt.Sprintf("%s · Level %d · %s", p.Name, p.Level, p.Gate.Name)
		if f.Progress.Size == 3 {
			c.Replies = append(c.Replies, answer{ID: "track:" + lockQuest, Label: "Track the lift"})
		} else {
			details.Work += "\n" + f.recruitmentHint()
			c.Replies = append(c.Replies, answer{ID: "track:" + lockQuest, Label: "Track company banner"})
		}
	}
	if len(c.Replies) == 0 && len(threads) > 0 {
		if len(leads) == 0 {
			f.offerStoryThread(c, &details, threads)
		} else if next, line := f.storyThread(threads); next != nil {
			c.Clue += " " + line
			if !slices.ContainsFunc(leads, func(q questDef) bool { return q.ID == next.ID }) {
				leads = append(leads, *next)
			}
		}
	}
	if len(leads) > 0 {
		level := f.activeLevel()
		slices.SortStableFunc(leads, func(a, b questDef) int {
			return compareTopics(a.topic("offer", level, f.Progress.Size), b.topic("offer", level, f.Progress.Size), level, "")
		})
		for _, next := range leads {
			host := f.place(next.NPC)
			a := answer{ID: "track:" + next.ID, Label: next.Name, Preview: fmt.Sprintf("Lv %d · %s", next.Level, host.Name)}
			status := f.hostStatus(next)
			if len(leads) == 1 {
				details.Work = f.leadDirections(next, "offer")
				if id == "salt_wages" && next.ID == storeQuest {
					details.Work = fmt.Sprintf(f.secondToll.mint.Departure.Stores, next.Name, f.questXP(next.Level, next.XP))
				}
				a.Label = "Track lead"
			} else if destination := f.place(next.To).Name; host.ID == m.host && status == "offer" && next.PartyGuide != "" && destination != "" {
				a.Preview = fmt.Sprintf("Lv %d · %s · %s", next.Level, next.PartyGuide, destination)
			} else {
				a.Preview += f.leadRoute(next.ID, host)
				if road, warn := f.guardedApproach(host); warn {
					a.Preview += fmt.Sprintf("\nRoad patrol · Lv %d %s", road.guard.Level, road.guard.Name)
				}
			}
			if status == "ready" && len(leads) > 1 {
				a.Preview += "\nReturn to " + host.Name
			} else if next.Letter != nil && len(leads) > 1 {
				a.Preview += "\n“" + next.Letter.Request + "”"
			}
			c.Replies = append(c.Replies, a)
		}
	}
	details.Status = "done"
	details.OptionalLoot = nil
	if choice != "" {
		m.fitHero = paid.GearHeroID
		details.Icon = details.Choices[index].Icon
		details.rewardArt = details.Choices[index].rewardArt
	}
	if len(f.Equipment) == gearCount+1 {
		f.showGearReceipt(&details, f.Equipment[gearCount])
	}
	details.Choices = nil
	details.Count = details.Goal
	details.XP, details.Gold = paid.XP, paid.Gold
	details.Training = paid.Training
	details.Item, details.Description = paid.Loot, paid.Loot
	c.Errand = &details
	c.Solved = true
	completed := questTopic{ID: c.Selected, Name: c.Quest, Level: details.Level, Status: "done"}
	for _, topic := range c.Topics {
		if topic.ID == c.Selected {
			completed.Name = strings.TrimPrefix(topic.Name, "Choose reward · ")
			break
		}
	}
	c.Topics = []questTopic{completed}
	m.paid = c
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: m.host})
}

func (f *fieldSession) storyThread(threads []questThread) (*questDef, string) {
	for _, thread := range threads {
		for i := range f.questBook {
			next := &f.questBook[i]
			if next.ID == thread.Quest && !f.done(next.ID) && f.questUnlocked(*next) {
				return next, thread.account(f.threadStage(*next))
			}
		}
	}
	return nil, ""
}

func (f *fieldSession) leadDirections(q questDef, status string) string {
	host := f.place(q.NPC)
	title := fmt.Sprintf("Level %d · %s", q.Level, q.Name)
	if status == "active" {
		text := title + "\n" + f.questDirections(q).Objective
		if hint := f.questAdvice(q); hint != "" {
			text += "\n" + hint
		}
		return text
	}
	action := "Speak to "
	if status == "ready" {
		action = "Return to "
	}
	if host.ID == f.meeting.host {
		action = "Here with "
	}
	text := title + "\n" + action + host.Name + f.leadRoute(q.ID, host)
	if status == "offer" {
		if hint := f.questAdvice(q); hint != "" {
			text += "\n" + hint
		}
	}
	return text
}

func (f *fieldSession) leadRoute(id string, host fieldSite) string {
	text := ""
	if host.ID != "" && !f.near(host) {
		route := journalEntry{ID: id, Speaker: host.ID}
		if !f.regionalDirection(&route, f.anchor()) {
			f.routeToWildSite(&route, host)
		}
		if stop, ok := strings.CutPrefix(route.Action, "use:"); ok {
			host = f.place(stop)
			text += "\nVia " + host.Name
		}
		if host.ID != "" && !f.near(host) {
			from := f.anchor()
			text += fmt.Sprintf(" · %.0f m %s", math.Ceil(from.dist(host.point)), compassDirection(from, host.point))
		}
	}
	return text
}

func (f *fieldSession) offerStoryThread(c *councilCard, details *errandDetails, threads []questThread) {
	next, line := f.storyThread(threads)
	if next == nil {
		return
	}
	c.Clue += " " + line
	status := f.hostStatus(*next)
	details.Work = f.leadDirections(*next, status)
	reply := answer{ID: "track:" + next.ID, Label: "Track lead"}
	local := next.NPC == f.meeting.host
	if local {
		reply = answer{ID: "topic:" + next.ID, Label: "Ask about it"}
	}
	switch status {
	case "ready":
		if local {
			reply.Label = "Review turn-in"
		} else {
			reply.Label = "Track return"
		}
	case "active":
		if local {
			reply.Label = "Review progress"
		} else {
			reply.Label = "Track progress"
		}
	}
	c.Replies = append(c.Replies, reply)
}

func (f *fieldSession) questPremise(q questDef) string {
	if q.AfterEvidence != "" && f.done(q.After) && f.Marks["picked:"+q.After+":"+evidenceSource] > 0 {
		q.Description = q.AfterEvidence
	}
	if (q.ID == "letter" || q.ID == "watch") && !f.done(q.ID) && !f.done(acrossID) && f.Marks["accepted:"+acrossID] == 0 {
		if k, _ := f.millPupil(); k != nil {
			lead := f.secondToll.tern.Crossing.LetterLead
			if q.ID == "watch" {
				lead = f.secondToll.tern.Crossing.WatchLead
			}
			q.Description += "\n" + k.Pupil.Name + " " + lead
		}
	}
	if q.Companion == "" || f.done(q.ID) {
		return q.Description
	}
	if q.ReturnNote != "" && f.hostStatus(q) == "ready" {
		return q.ReturnNote
	}
	if hint := f.bondEntrance(q); hint != "" {
		return q.Description + "\n" + hint
	}
	return q.Description
}

func (f *fieldSession) bondEntrance(q questDef) string {
	at := f.anchor()
	switch q.Event {
	case "kill:boss":
		if f.beyondGateway(at) && at.X <= 310 {
			return ""
		}
		if f.Marks["bells"] >= 2 {
			return f.place("vault_seal").Name + " is open. Enter the belfry."
		}
		var bells []string
		for _, route := range f.reprise.Routes {
			if f.unplayedBell(route.Bell) {
				bells = append(bells, f.place(route.Bell).Name)
			}
		}
		if len(bells) > 0 {
			return "Ring the " + strings.Join(bells, " and the ") + " to open " + f.place("vault_seal").Name + "."
		}
	case "kill:warden_hound":
		if at.X > 310 && at.X < 400 {
			return ""
		}
		arch := f.place("amber_arch").Name
		if f.Marks["amber:opened"] > 0 {
			return f.courtEntrance()
		}
		return "Light the three trees to open " + arch + "."
	}
	return ""
}

func (f *fieldSession) questDirections(q questDef) questDef {
	q.Description = f.questPremise(q)
	q = f.questNarrative(q)
	if len(q.Sources) > 0 {
		return f.sourceDirections(q)
	}
	if p := q.Prepare; p != nil && f.Marks["accepted:"+q.ID] > 0 {
		switch {
		case f.Marks["prepare:"+q.ID] == 0:
			q.Description, q.Objective = q.LegacyDescription, q.LegacyObjective
		case !f.needsPreparation(q):
			q.Description = p.Ready
			q.Objective = "Bring the " + strings.ToLower(p.Product) + " to " + f.place(q.NPC).Name
		case f.count(q.Item) >= q.Goal:
			q.To, q.Objective = p.Site, p.Action
		}
	}
	if q.WorkSite != "" && f.Marks["investigate:"+q.ID] == 2 {
		q.Objective = q.Finding
		return q
	}
	if q.WorkSite != "" && f.needsInvestigation(q) {
		q.To = q.WorkSite
		return f.inspectionDirections(q)
	}
	if q.Investigate != "" && q.WorkSite == "" && !f.done(q.ID) {
		switch {
		case f.Marks["investigate:"+q.ID] == 2:
			q.Description = q.Finding
		case f.needsInvestigation(q) && f.deliveryCount(q) >= q.Goal:
			q.To = q.inspectionSite()
			return f.inspectionDirections(q)
		case f.needsInvestigation(q) || !f.memoryAccepted(q):
			q.Description += " " + q.Investigate + " at " + q.Landmark + " before returning."
		}
	}
	q = f.fieldSupply(f.supplyDirections(q))
	if f.revisiting(q) {
		q.Description = q.Revisit.Description
		q.Objective = q.Revisit.Objective
		q.Goal = len(q.Revisit.Sites)
	}
	if w, ok := f.nextWitness(q); ok {
		q.To = w.NPC
		q.Objective = "Speak to " + f.place(w.NPC).Name
	} else if q.Ceremony != "" && f.hostStatus(q) == "active" {
		q.To = q.Ceremony
		q.Objective = f.place(q.To).Name
	} else if len(q.Witnesses) > 0 && f.hostStatus(q) == "ready" {
		q.Objective = "Return to " + f.place(q.NPC).Name
	}
	if len(q.Salvage) > 0 && !f.done(q.ID) && f.deliveryCount(q) < q.Goal {
		if pile := f.salvageLoot(q); pile != nil && f.hostStatus(q) == "active" {
			q.To = q.SearchArea
			q.pickup = pile
			q.Objective = "Loot " + f.material(q.Item).Name + " from " + pile.Name
		} else {
			q = f.recoveryDirections(q)
		}
	}
	if r, ok := f.commissionRecipe(q); ok && !f.done(q.ID) {
		q.To = q.NPC
		if f.progress(q) >= q.Goal {
			q.Objective = "Order delivered to " + f.place(q.NPC).Name
		} else {
			q.Objective = fmt.Sprintf("Bring %s and %d gold per batch to %s.", r.Ingredients, q.Commission, f.place(q.NPC).Name)
		}
	}
	return q
}

func (f *fieldSession) commissionRecipe(q questDef) (fieldRecipe, bool) {
	if q.Commission <= 0 {
		return fieldRecipe{}, false
	}
	r, ok := f.questRecipe(q)
	return r, ok && !f.hasProfession(r.Profession)
}

func (f *fieldSession) questRecipe(q questDef) (fieldRecipe, bool) {
	id := strings.TrimPrefix(q.Event, "craft:")
	for i := range f.economy.Recipes {
		if r := &f.economy.Recipes[i]; r.ID == id {
			return *r, true
		}
	}
	return fieldRecipe{}, false
}

func (f *fieldSession) orderCrafter(q questDef) *tradeHelper {
	if q.Commission <= 0 || f.progress(q) >= q.Goal || f.hostStatus(q) != "active" || q.Companion != "" && !f.memoryActive(q) {
		return nil
	}
	return f.questHelper(q, "")
}

func (f *fieldSession) commissionOffer(q questDef) (answer, string, bool) {
	r, ok := f.commissionRecipe(q)
	if !ok || f.progress(q) >= q.Goal || f.hostStatus(q) != "active" || q.Companion != "" && !f.memoryActive(q) || f.Gold < q.Commission || !f.stocked(r) {
		return answer{}, "", false
	}
	token, warning := f.supplyRisk(q.ID, r.Needs)
	label := fmt.Sprintf("Commission · %d gold", q.Commission)
	if warning != "" {
		label = fmt.Sprintf("Use supplies · %d gold", q.Commission)
	}
	return answer{
		ID:    fmt.Sprintf("commission:%s:%d%s", q.ID, f.progress(q), token),
		Label: label,
	}, warning, true
}

func (q questDef) craftOrderKey() string {
	if q.Companion != "" {
		return "memory:" + q.ID
	}
	return "order:" + q.ID
}

func (f *fieldSession) commissionQuest(host, token string) {
	if f.meeting.host != host || f.inBattle() || !f.near(f.place(host)) {
		return
	}
	for _, q := range f.openBook() {
		if q.ID != f.meeting.selected || q.NPC != host || !f.questUnlocked(q) {
			continue
		}
		a, _, ok := f.commissionOffer(q)
		if !ok || a.ID != "commission:"+token {
			return
		}
		r, _ := f.commissionRecipe(q)
		for item, amount := range r.Needs {
			f.take(item, amount)
		}
		f.Gold -= q.Commission
		f.questItem(q.craftOrderKey(), 1)
		f.Progress.Message = fmt.Sprintf("%s · %d / %d delivered", q.Name, f.progress(q), q.Goal)
		return
	}
}
