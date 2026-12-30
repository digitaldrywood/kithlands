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

// The two openings reflect the pledge in the council chamber. Old saves
// predating pledges follow the first opening without modifying their choices.
type memoryStory struct {
	Companion string
	Openings  [2]questDef
	Chapters  []questDef
}

type memorySignal struct {
	Prompt, Action string
	Beats          int
}

type extraFitting struct {
	Name, Slot, Affix, Keep, Offer string
}

type memoryKeepsake struct {
	Alternate         *extraFitting
	Name, Icon, Haste string
	Affixes           []string
}

func validBranchLines(lines []string, required bool) bool {
	if !required {
		return len(lines) == 0
	}
	return len(lines) == 2 && strings.TrimSpace(lines[0]) != "" && strings.TrimSpace(lines[1]) != "" && lines[0] != lines[1]
}

func (f *fieldSession) initMemories(dir string, known map[string]bool) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_memories.json"))
	if err != nil {
		return err
	}
	var stories []memoryStory
	if err = json.Unmarshal(raw, &stories); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, story := range stories {
		id := story.Companion
		if seen[id] || f.hero(id).ID == "" || len(story.Chapters) < 2 {
			return fmt.Errorf("invalid personal story %q", id)
		}
		seen[id] = true
		for i, q := range append(story.Openings[:], story.Chapters...) {
			q.Companion = id
			if q.Level < 1 || q.Level > len(f.rules.Levels) || q.Name == "" || q.Coda == "" || q.Description == "" || q.Objective == "" || q.Goal < 1 || q.Training <= 0 || q.Gold < 0 || q.XP < 0 || q.Quality < 0 || q.Quality >= len(f.economy.Rarities) || f.place(q.NPC).Kind != "npc" || !f.validDestination(q) || (q.Item == "") == (q.Event == "") || q.Item != "" && f.material(q.Item).ID == "" || q.Event != "" && !f.memoryEvent(q.Event) {
				return fmt.Errorf("invalid memory %s chapter %d (%s)", id, i, q.Name)
			}
			q.ID = memoryID(id, i)
			if q.LaunchSite != "" && (q.Item == "" || f.place(q.LaunchSite).Kind != "search") {
				return fmt.Errorf("invalid ferry launch for %s", q.ID)
			}
			for _, signal := range q.Signals {
				if strings.TrimSpace(signal.Prompt) == "" || strings.TrimSpace(signal.Action) == "" || signal.Beats < 1 || signal.Beats > 4 {
					return fmt.Errorf("invalid signal for %s", q.ID)
				}
			}
			if !q.validEvidence() || q.AfterEvidence != "" && (i <= 2 || f.memories[len(f.memories)-1].Evidence == nil) {
				return fmt.Errorf("invalid evidence for %s", q.ID)
			}
			if !validBranchLines(q.Leads, i == 2) || !validBranchLines(q.Endings, i == len(story.Chapters)+1) {
				return fmt.Errorf("invalid story branches for %s", q.ID)
			}
			if q.Item != "" && (strings.TrimSpace(q.Landmark) == "" || strings.TrimSpace(q.Investigate) == "" || strings.TrimSpace(q.Finding) == "" || f.economy.Nodes[q.To].Item != q.Item && f.economy.Plots[q.To] != q.Item) {
				return fmt.Errorf("invalid investigation for %s", q.ID)
			}
			if road, ok := f.world.Approaches[q.To]; ok && q.Investigate != "" {
				if q.Level != road.guard.Level {
					return fmt.Errorf("investigation %s does not match patrol %s", q.ID, road.Patrol)
				}
				q.guardName = road.guard.Name
			}
			if i == len(story.Chapters)+1 {
				k := q.Keepsake
				if k == nil || k.Icon != "keepsake_"+id || strings.TrimSpace(k.Name) == "" || len(k.Affixes) != 2 || k.Affixes[0] == k.Affixes[1] || q.Quality == 0 || f.economy.Drops.QuestSlots[q.ID] != "charm" {
					return fmt.Errorf("invalid keepsake for %s", id)
				}
				for _, name := range k.Affixes {
					if !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name }) {
						return fmt.Errorf("unknown keepsake affix %q for %s", name, id)
					}
				}
			} else if q.Keepsake != nil {
				return fmt.Errorf("premature keepsake for %s", id)
			}
			if i == 2 {
				q.After = "opening"
			} else if i > 2 {
				q.After = memoryID(id, i-1)
			}
			if known[q.ID] {
				return fmt.Errorf("duplicate memory %s", q.ID)
			}
			known[q.ID] = true
			f.memories = append(f.memories, q)
		}
	}
	if len(seen) != len(f.heroes) {
		return fmt.Errorf("missing companion stories")
	}
	return nil
}

func memoryID(id string, i int) string { return "bond_" + id + "_" + strconv.Itoa(i) }
func (f *fieldSession) memoryEvent(event string) bool {
	if id, ok := strings.CutPrefix(event, "kill:"); ok {
		_, exists := f.rules.Foes[id]
		return exists
	}
	if id, ok := strings.CutPrefix(event, "craft:"); ok {
		for _, r := range f.economy.Recipes {
			if r.ID == id {
				return true
			}
		}
	}
	return event == "chest"
}

func (f *fieldSession) resumeBond(args string) {
	id, outgoing, ok := strings.Cut(args, ":")
	if !ok || !f.canSwap() {
		return
	}
	for _, q := range f.memories {
		if q.ID != id || f.done(id) || !f.memoryAccepted(q) || !f.memoryUnlocked(q) || !f.unlocked(q.Companion) {
			continue
		}
		slot := f.roleIndex(f.roleOrder(f.hero(q.Companion).Role))
		if slot < 0 && outgoing != "" || slot >= 0 && (f.Lineup[slot] != outgoing || outgoing == q.Companion) {
			f.Progress.Message = "Your party changed. Review the quest again."
			return
		}
		f.swap(q.Companion)
		if f.memoryActive(q) {
			f.journalAction("pin:" + id)
			f.Progress.Message = f.hero(q.Companion).Name + " • Tracking " + q.Name
		}
		return
	}
}

func (f *fieldSession) memoryAvailable(q questDef) bool {
	return slices.Contains(f.Lineup[:f.Progress.Size], q.Companion) && f.memoryUnlocked(q)
}

func (f *fieldSession) memoryUnlocked(q questDef) bool {
	id := q.Companion
	if !f.completedOrigin(id) {
		return false
	}
	branch := f.memoryBranch(id)
	if q.After == "opening" {
		return f.done(memoryID(id, branch))
	}
	return q.After == "" && q.ID == memoryID(id, branch) || q.After != "" && f.done(q.After)
}

func (f *fieldSession) memoryChapter(q questDef) questDef {
	if q.After == "opening" {
		branch := f.memoryBranch(q.Companion)
		q.After = memoryID(q.Companion, branch)
		q.Description = q.Leads[branch] + " " + q.Description
	}
	if w, i := f.lampAid(q); w != nil && !f.done(q.ID) {
		q.Description = w.Aid[i].Receipt + " " + q.Description
		if i == 0 {
			q.Objective = w.Aid[i].Objective
		}
	}
	if len(q.Endings) > 0 {
		ending := " " + q.Endings[f.memoryBranch(q.Companion)]
		q.Coda += ending
		if q.Evidence != nil {
			e := *q.Evidence
			e.Coda += ending
			q.Evidence = &e
		}
	}
	f.keeperMemory(&q)
	return q
}

func (f *fieldSession) questDiscovery(q questDef) *journalDiscovery {
	if q.ID == "survey_marker" && f.done(q.ID) {
		return &journalDiscovery{Source: f.place("toll_chart_plate").Name, Finding: q.Finding}
	}
	if q.Evidence != nil && f.Marks["picked:"+q.ID+":"+evidenceSource] > 0 {
		return &journalDiscovery{Source: q.Evidence.Name, Finding: q.Evidence.Finding}
	}
	if q.Investigate != "" && f.Marks["investigate:"+q.ID] == 2 {
		return &journalDiscovery{Source: f.place(q.inspectionSite()).Name, Finding: q.Finding}
	}
	return nil
}

func (f *fieldSession) huntRoleConflict(q questDef) string {
	kind, ok := strings.CutPrefix(q.Event, "kill:")
	if !ok || !f.rules.Foes[kind].Boss || f.progress(q) >= q.Goal {
		return ""
	}
	hero := f.hero(q.Companion)
	for _, other := range f.memories {
		if other.Companion == hero.ID || other.Event != q.Event || !f.memoryAccepted(other) || f.done(other.ID) || f.progress(other) >= other.Goal {
			continue
		}
		peer := f.hero(other.Companion)
		if hero.Role != peer.Role {
			continue
		}
		for _, path := range hero.Classes {
			if path.Role != peer.Role {
				return fmt.Sprintf("%s and %s both fill %s. At camp, try %s as %s to bring both.", peer.Name, hero.Name, hero.Role, hero.Name, path.Title)
			}
		}
		return fmt.Sprintf("%s and %s need different roles to fight together.", peer.Name, hero.Name)
	}
	return ""
}

func (f *fieldSession) awayBonds(frame *fieldFrame) {
	for _, q := range f.memories {
		done := f.done(q.ID)
		if q.LaunchSite != "" {
			frame.FerryLit = done || f.Marks["investigate:"+q.ID] == 2
			if frame.FerryLit || f.investigationAt(q.LaunchSite) != nil {
				frame.FerryLights = q.Goal
			}
		}
		if (!done && !f.memoryAccepted(q)) || slices.Contains(f.Lineup[:f.Progress.Size], q.Companion) {
			continue
		}
		q = f.memoryChapter(q)
		q.Description = f.questPremise(q)
		q = f.questNarrative(q)
		row := journalEntry{
			ID: q.ID, Level: q.Level, Name: q.Name, Icon: q.Icon, Companion: q.Companion,
			Description: q.Description, Done: done, Away: true, Progress: "Complete",
		}
		row.Previous = q.After
		if done {
			row.Discovery = f.questDiscovery(q)
			if q.Coda != "" {
				row.Description = q.Coda
			}
		} else {
			f.previewJournalReward(&row, q, questRewardXP(f.level(), q.Level, q.XP))
			row.Label = f.hero(q.Companion).Name
			row.RoleConflict = f.huntRoleConflict(q)
			row.Progress = fmt.Sprintf("%d / %d", min(f.progress(q), q.Goal), q.Goal)
			row.Objective = q.Objective
			if q.Investigate != "" && f.Marks["investigate:"+q.ID] == 2 {
				row.Description = q.Finding
			}
			switch {
			case f.hostStatus(q) == "ready":
				row.TurnIn = f.place(q.NPC).Name
				row.Objective = "Return to " + row.TurnIn
				if q.Item != "" {
					row.Description = f.handoffSummary(q) + "\n" + row.Description
				}
			case f.needsInvestigation(q) && f.deliveryCount(q) >= q.Goal:
				row.Progress = "0 / 1"
				inspection := f.inspectionDirections(q)
				row.Objective, row.Description = inspection.Objective, inspection.Description
			case len(q.Patrols) > 0:
				if levels := f.patrolLevels(q); levels[0] > 0 && levels[1] > 0 {
					row.Objective = f.patrolObjective(q)
				}
			}
		}
		frame.AwayBonds = append(frame.AwayBonds, row)
	}
	f.paidRewards(frame.AwayBonds)
}

func (f *fieldSession) regionalBook() []questDef {
	return f.regionalChapters(slices.Clip(f.questBook), false)
}

func (f *fieldSession) regionalChapters(book []questDef, owned bool) []questDef {
	book = f.watchQuest(book)
	book = f.addHomecoming(book)
	owned = owned || len(book) > len(f.questBook)
	for i, q := range book {
		if f.pairIntroduction(q) && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			if !owned {
				book = slices.Clone(book)
				owned = true
			}
			book[i].pairStart = true
			book[i].PartyGuide = q.SplitApproach.Hint
		}
		if len(q.Sources) > 0 && f.Marks["accepted:"+q.ID] > 0 && f.Marks["fresh:"+q.ID] == 0 {
			if !owned {
				book = slices.Clone(book)
				owned = true
			}
			book[i] = f.legacySource(q)
		}
	}
	return book
}

func (f *fieldSession) openBook() []questDef {
	if f.frameBook != nil {
		return f.frameBook
	}
	book := f.regionalBook()
	if len(book) < f.frameBookSize {
		book = slices.Grow(book, f.frameBookSize-len(book))
	}
	return f.completeBook(book)
}

func (f *fieldSession) completeBook(book []questDef) []questDef {
	book = f.appendHearing(f.appendPierSupply(book))
	book = f.appendSurveyLift(book)
	for _, q := range f.memories {
		if f.memoryAvailable(q) {
			book = append(book, f.memoryChapter(q))
		}
	}
	book = f.appendSmithLesson(book)
	book = f.appendLeatherLesson(book)
	book = f.appendInkLesson(book)
	book = f.appendWorkshopLessons(book)
	book = f.appendKilnOrder(book)
	book = f.appendFishingLesson(book)
	book = f.appendSupplyLessons(book)
	book = f.appendHerbLesson(book)
	book = f.appendMiningLesson(book)
	book = f.appendClassUtility(book)
	book = f.drillBook(book)
	book = f.classLessonBook(book)
	book = f.acrossBook(book)
	return f.appendCampLead(book)
}

// Count new deeds only while the hero is present. Delivery objectives use
// actual material counts and take the goods when the player hands them over.
func (f *fieldSession) recordMemory(event string, n int) {
	if n <= 0 || f.Home != nil || f.Contract != nil {
		return
	}
	for _, q := range f.memories {
		if q.Event == event && len(q.Patrols) == 0 && f.memoryActive(q) {
			key := "memory:" + q.ID
			f.Marks[key] = min(q.Goal, f.Marks[key]+n)
		}
	}
}

func (f *fieldSession) memoryAccepted(q questDef) bool {
	return f.memoryStarted(q.ID)
}

func (f *fieldSession) memoryStarted(id string) bool {
	return f.Marks["accepted:"+id] > 0 || f.Marks["memory:"+id] > 0
}

func (f *fieldSession) memoryActive(q questDef) bool {
	return f.Home == nil && f.Contract == nil && !f.done(q.ID) && f.memoryAccepted(q) && f.memoryAvailable(q)
}

func (f *fieldSession) needsInvestigation(q questDef) bool {
	return q.Investigate != "" && f.Marks["investigate:"+q.ID] == 1 && (q.WorkSite == "" || f.progress(q) >= q.Goal)
}

func (q *questDef) inspectionSite() string {
	if q.LaunchSite != "" {
		return q.LaunchSite
	}
	return q.To
}

func (f *fieldSession) investigationAt(site string) *questDef {
	if site == "" {
		return nil
	}
	if f.siteScan != nil {
		if q := f.siteScan.investigations[site]; q != nil {
			return q
		}
		return f.acrossAt(site)
	}
	for i := range f.questBook {
		q := &f.questBook[i]
		if q.WorkSite == site && f.needsInvestigation(*q) && f.hostStatus(*q) == "active" {
			return q
		}
	}
	var next *questDef
	for i := range f.memories {
		q := &f.memories[i]
		if q.inspectionSite() != site || !f.needsInvestigation(*q) || !f.memoryActive(*q) || f.deliveryCount(*q) < q.Goal {
			continue
		}
		if q.ID == f.Pinned {
			return q
		}
		if next == nil {
			next = q
		}
	}
	if next == nil {
		return f.acrossAt(site)
	}
	return next
}

func (f *fieldSession) bondPreview(id string, branch int) string {
	current := memoryID(id, f.memoryBranch(id))
	label := "Bond"
	if f.done(current) || f.memoryStarted(current) {
		label = "Bond locked"
	} else if branch < 0 {
		label = "Without a pledge"
	} else {
		current = memoryID(id, branch)
	}
	for _, q := range f.memories {
		if q.ID == current {
			return fmt.Sprintf("%s · Lv %d · %s", label, q.Level, q.Name)
		}
	}
	return ""
}

func (f *fieldSession) memoryBranch(id string) int {
	first, second := memoryID(id, 0), memoryID(id, 1)
	switch {
	case f.done(second):
		return 1
	case f.done(first), f.memoryStarted(first):
		return 0
	case f.memoryStarted(second), f.Marks["pledge:"+id+":1"] > 0:
		return 1
	default:
		return 0
	}
}
func (f *fieldSession) previewMemoryBonus(q questDef, companyXP int) int {
	gap := max(0, f.Progress.XP-f.Masteries[q.Companion].Training)
	personal := personalQuestXP(companyXP, gap, f.heroLevel(q.Companion), q.Level, q.XP)
	return f.memoryBonus(q, personal)
}

func (f *fieldSession) memoryBonus(q questDef, pendingXP int) int {
	ranks := f.rules.Mastery.Thresholds
	return max(0, min(q.Training, ranks[len(ranks)-1]-f.Masteries[q.Companion].XP-pendingXP))
}

func (f *fieldSession) memoryGift(id string) string {
	return f.story(id).Chronicle.Choices[f.memoryBranch(id)][2]
}
