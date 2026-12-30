package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const salvageRadius = 24

type questWitness struct {
	NPC, Line, Reply string
}

type questRevisit struct {
	Sites                        []string
	Verb, Description, Objective string
	ReadyLine, Coda, ReturnNote  string
}

type questSource struct {
	Site, Foe, Name, Kind string
}
type questPreparation struct {
	Site, Product, Action, Trade, Description, Ready string
}

const (
	threadOffer = iota + 1
	threadActive
	threadReady
)

type questThread struct {
	Quest, Line, Active, Ready string
}

func (t questThread) account(stage int) string {
	switch stage {
	case threadActive:
		return t.Active
	case threadReady:
		return t.Ready
	default:
		return t.Line
	}
}

func (f *fieldSession) threadStage(q questDef) int {
	switch f.hostStatus(q) {
	case "ready":
		return threadReady
	case "active":
		return threadActive
	default:
		return threadOffer
	}
}

type patrolEvidence struct {
	Name, Icon, Finding, Ready, Coda string
	Gold, CoachDiscount              int
}

func (q questDef) validEvidence() bool {
	e := q.Evidence
	return e == nil || len(q.Patrols) == 2 && q.Item == "" && e.Name != "" && e.Icon != "" && e.Gold > 0 && e.Finding != "" && e.Ready != "" && e.Coda != ""
}

type huntRematch struct {
	Description, Objective, ReadyLine, Coda, ReturnNote string
}

type chestSeal struct {
	Finding, Ready, Next, Hint string
}

type questLetter struct {
	Request, Reply string
}

type questOrderHistory struct {
	Description, ReturnNote, ReadyLine, Coda string
}

type pairedVictory struct {
	AlternatePartner                    string
	Approach, ApproachHint              string
	SpreadHint, SpreadReady             string
	Preview, Objective, Finish, Success string
	ReturnNote, ReadyLine, Coda         string
	EvidenceReady, EvidenceCoda         string
}

func (p pairedVictory) valid(q questDef) bool {
	if (p.SpreadHint == "") != (p.SpreadReady == "") || (p.Approach == "") != (p.ApproachHint == "") {
		return false
	}
	if len(q.Patrols) != 2 || q.Goal <= 2 || p.Preview == "" || p.Objective == "" || p.Finish == "" || p.Success == "" {
		return false
	}
	if p.AlternatePartner != "" && (q.Goal < 4 || slices.Contains(q.Patrols, p.AlternatePartner) || p.Approach != "") {
		return false
	}
	return p.ReturnNote != "" && p.ReadyLine != "" && p.Coda != "" && (p.EvidenceReady != "") == (q.Evidence != nil) && (p.EvidenceCoda != "") == (q.Evidence != nil)
}

type bankRoute struct {
	Bridge string  `json:"bridge"`
	Shore  string  `json:"shore"`
	Via    []point `json:"via"`
}

type splitApproach struct {
	Hint, Alternate, Primary string
}

type rewardRefit struct {
	Prior   string
	Affixes []string
}

type questDef struct {
	combatPaid                                                    int
	Refit                                                         *rewardRefit
	SplitApproach                                                 *splitApproach
	BankRoute                                                     *bankRoute
	OriginPartyStart                                              bool
	PairAfter                                                     string
	pairStart                                                     bool
	RecommendFromSize                                             int
	AlsoAfter, AlsoVia                                            string
	PartyGuide                                                    string
	PairedVictory                                                 *pairedVictory
	LegacyQuality, LegacyGold                                     int
	PartyAdvice                                                   string
	LegacyOrder                                                   *questOrderHistory
	Letter                                                        *questLetter
	Seals                                                         map[string]chestSeal
	Rematch                                                       *huntRematch
	AfterEvidence                                                 string
	Evidence                                                      *patrolEvidence
	RescueWard, ReadyLine, ReturnNote                             string
	Threads                                                       []questThread
	Leads, Endings                                                []string
	Campaign                                                      bool
	guardName                                                     string
	LaunchSite                                                    string
	WorkSite, WorkLine, Landmark, Investigate, Finding            string
	Signals                                                       []memorySignal
	Keepsake                                                      *memoryKeepsake
	pickup                                                        *lootPile
	huntingGround                                                 *fieldSite
	lessonIngredient, lessonRecipe                                string
	Prepare                                                       *questPreparation
	Ceremony                                                      string
	Sources                                                       []questSource
	LegacyObjective, LegacyDescription                            string
	Revisit                                                       *questRevisit
	Witnesses                                                     []questWitness
	LegacyCredit                                                  bool
	Salvage, LegacySalvage                                        []string
	SearchArea, SearchTask                                        string
	Chests                                                        []string
	Patrols                                                       []string
	Alternate                                                     string
	Icon, Companion, Coda, Benefit                                string
	Training, Commission                                          int
	ID, Name, After, NPC, Description, Objective, Event, Item, To string
	Level, Goal, XP, Gold, Quality                                int
}
type fieldQuests struct {
	PriorWages     map[string]bool        `json:"prior_wages"`
	PaidQuests     map[string]questPayout `json:"paid_quests,omitempty"`
	ExplicitOffers bool                   `json:"explicit_offers,omitempty"`
	LocalPatrols   bool                   `json:"local_patrols,omitempty"`
	Replay         *bellRun               `json:"bell_run,omitempty"`
	Replays        int                    `json:"bell_runs,omitempty"`
	Lock           *lockRun               `json:"ninth_lock,omitempty"`
	Seed           int64                  `json:"seed"`
	Marks          map[string]int         `json:"marks,omitempty"`
}
type optionalLoot struct {
	fieldSite
	Bonus int `json:"bonus"`
}

type journalDiscovery struct {
	Source  string `json:"source"`
	Finding string `json:"finding"`
}

type journalEntry struct {
	AlternateQuest *fieldOption `json:"alternate_quest,omitempty"`
	FormationHint  string       `json:"formation_hint,omitempty"`
	PartyGuide     string       `json:"party_guide,omitempty"`
	TurnInEffect   string       `json:"turn_in_effect,omitempty"`
	TurnInDistance float64      `json:"turn_in_distance,omitempty"`

	Discovery    *journalDiscovery `json:"discovery,omitempty"`
	RoleConflict string            `json:"role_conflict,omitempty"`
	SharedHunts  []fieldOption     `json:"shared_hunts,omitempty"`
	Stops        []fieldOption     `json:"other_stops,omitempty"`
	Lessons      []fieldOption     `json:"lessons,omitempty"`
	RouteChoices []fieldOption     `json:"route_choices,omitempty"`
	SearchNearby bool              `json:"search_nearby,omitempty"`

	OptionalLoot   *optionalLoot `json:"optional_loot,omitempty"`
	Speaker        string        `json:"speaker,omitempty"`
	Helper         *tradeHelper  `json:"trade_helper,omitempty"`
	Away           bool          `json:"away,omitempty"`
	PatrolProgress string        `json:"patrol_progress,omitempty"`

	partyStart  bool
	Recommended bool          `json:"recommended,omitempty"`
	Recipe      string        `json:"recipe,omitempty"`
	Hunt        bool          `json:"hunt,omitempty"`
	NextSite    string        `json:"next_site,omitempty"`
	Beacon      *fieldSite    `json:"beacon,omitempty"`
	TrophySite  *fieldSite    `json:"trophy_site,omitempty"`
	Prize       *journalPrize `json:"prize,omitempty"`
	TurnIn      string        `json:"turn_in,omitempty"`
	TurnInPlace string        `json:"turn_in_place,omitempty"`
	Subtask     bool          `json:"subtask,omitempty"`
	Supply      string        `json:"supply,omitempty"`
	Sale        string        `json:"sale,omitempty"`
	Offer       bool          `json:"offer,omitempty"`
	Region      string        `json:"region,omitempty"`
	Level       int           `json:"level,omitempty"`
	Previous    string        `json:"previous,omitempty"`
	Lead        string        `json:"lead,omitempty"`
	Icon        string        `json:"icon,omitempty"`
	Local       bool          `json:"local,omitempty"`
	StepsDone   int           `json:"steps_done,omitempty"`
	Companion   string        `json:"companion,omitempty"`
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Objective   string        `json:"objective"`
	Progress    string        `json:"progress"`
	Reward      string        `json:"reward"`
	GearID      string        `json:"gear_id,omitempty"`
	GearHeroID  string        `json:"gear_hero_id,omitempty"`
	Action      string        `json:"action"`
	ManualSites []string      `json:"manual_sites,omitempty"`
	Label       string        `json:"label"`
	Ready       bool          `json:"ready"`
	Done        bool          `json:"done"`
}
type questView struct {
	WatchLit    bool              `json:"watch_lit,omitempty"`
	QuestHosts  map[string]string `json:"quest_hosts,omitempty"`
	MillRunning bool              `json:"mill_running,omitempty"`
	FerryLit    bool              `json:"ferry_lit,omitempty"`
	FerryLights int               `json:"ferry_lights,omitempty"`
	Boats       int               `json:"paper_boats,omitempty"`
	RiverCrowd  bool              `json:"river_crowd,omitempty"`
	BoatsLit    bool              `json:"boats_lit,omitempty"`
	Flotilla    *lockView         `json:"flotilla,omitempty"`
	Court       string            `json:"court,omitempty"`
	Lights      int               `json:"lights,omitempty"`
	Council     *councilCard      `json:"council,omitempty"`
	AwayBonds   []journalEntry    `json:"away_bonds,omitempty"`
	Quests      []journalEntry    `json:"quests"`
	Dialogue    string            `json:"dialogue"`
}

func (f *fieldSession) initQuests(dir string) error {
	if f.rules.PatrolRelief <= 0 {
		return fmt.Errorf("invalid patrol relief interval")
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_quests.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.questBook); err != nil {
		return err
	}
	watch := f.rules.Watch
	q := watch.Quest
	patrol := f.foe(watch.Patrol)
	if watch.Stagger <= 0 || watch.Stagger > 4 || watch.StaggerLabel == "" || !strings.Contains(watch.StaggerAdvice, "#") {
		return fmt.Errorf("invalid watch stagger for %q", q.ID)
	}
	if watch.Practice == q.To || f.place(watch.Practice).Kind != "search" || watch.PracticeAdvice == "" {
		return fmt.Errorf("invalid practice site for %q", q.ID)
	}
	if q.RecommendFromSize != 2 || q.PartyGuide == "" || q.PartyAdvice == "" || watch.HealAdvice == "" || watch.LegacyLevel < q.Level || watch.LegacyLevel > len(f.rules.Levels) {
		return fmt.Errorf("invalid watch party or level %q", q.ID)
	}
	if q.ID == "" || q.Name == "" || q.Event == "" || q.Level < 1 || q.Level > f.rules.SignatureLevel || q.Goal != 2 || q.Gold < 1 || q.XP < 1 || q.Description == "" || q.Objective == "" || q.Coda == "" || q.ReadyLine == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || f.place(q.To).Kind != "search" || patrol == nil || patrol.dist(f.place(q.To).point) > 8 {
		return fmt.Errorf("invalid watch lesson %q", q.ID)
	}
	known := map[string]bool{"": true, q.ID: true}
	inspections := map[string]bool{}
	for _, q := range f.questBook {
		if q.PairAfter != "" && (!q.OriginPartyStart || q.PairAfter != watch.Quest.ID || q.SplitApproach == nil || q.RecommendFromSize != 3 || q.Level <= watch.Quest.Level) {
			return fmt.Errorf("invalid pair follow-up for %s", q.ID)
		}
		if q.OriginPartyStart && (q.RecommendFromSize < 2 || q.After == "" || q.AlsoAfter != "") {
			return fmt.Errorf("invalid party introduction for %s", q.ID)
		}
		if q.RecommendFromSize < 0 || q.RecommendFromSize > len(f.Lineup) || q.RecommendFromSize > 0 && !q.Campaign {
			return fmt.Errorf("invalid recommendation size for %s", q.ID)
		}
		if strings.TrimSpace(q.PartyGuide) == "" || q.Level < 1 || q.Level > len(f.rules.Levels) || known[q.ID] || !known[q.After] || q.Goal <= 0 || f.place(q.NPC).Kind != "npc" || !f.validDestination(q) || (q.Event == "") == (q.Item == "") {
			return fmt.Errorf("invalid quest %q", q.ID)
		}
		if r := q.Rematch; r != nil {
			kind, kill := strings.CutPrefix(q.Event, "kill:")
			if !kill || !f.rules.Foes[kind].Boss || len(q.Patrols) != 0 || r.Description == "" || r.Objective == "" || r.ReadyLine == "" || r.Coda == "" || r.ReturnNote == "" || q.ReturnNote == "" {
				return fmt.Errorf("invalid boss rematch %q", q.ID)
			}
		}
		if letter := q.Letter; letter != nil && (q.After == "" || strings.TrimSpace(letter.Request) == "" || strings.TrimSpace(letter.Reply) == "") {
			return fmt.Errorf("invalid letter for %q", q.ID)
		}
		if q.Evidence != nil && (q.Evidence.CoachDiscount < 0 || slices.ContainsFunc(f.wild.Coaches, func(r coachRoute) bool { return q.Evidence.CoachDiscount >= r.Fare })) {
			return fmt.Errorf("invalid coach discount for %q", q.ID)
		}
		if pair := q.PairedVictory; pair != nil && (!pair.valid(q) || pair.Approach != "" && f.place(pair.Approach).Kind != "search") {
			return fmt.Errorf("invalid paired victory for %q", q.ID)
		}
		if !q.validEvidence() {
			return fmt.Errorf("invalid patrol evidence %q", q.ID)
		}
		if q.AfterEvidence != "" && !slices.ContainsFunc(f.questBook, func(prev questDef) bool {
			return prev.ID == q.After && prev.Evidence != nil
		}) {
			return fmt.Errorf("missing evidence for follow-up %q", q.ID)
		}
		if len(q.Seals) > 0 {
			if len(q.Seals) != len(q.Chests) || q.Event != "chest" {
				return fmt.Errorf("invalid chest seals for %q", q.ID)
			}
			for _, id := range q.Chests {
				seal := q.Seals[id]
				if seal.Next == id || !slices.Contains(q.Chests, seal.Next) || strings.TrimSpace(seal.Hint) == "" {
					return fmt.Errorf("invalid seal lead at %q", id)
				}
				if strings.TrimSpace(seal.Finding) == "" || strings.TrimSpace(seal.Ready) == "" {
					return fmt.Errorf("missing seal story at %q", id)
				}
			}
		}
		sites := q.Chests
		if r := q.Revisit; r != nil {
			if len(sites) > 0 || len(r.Sites) < 2 || r.Verb == "" || r.Description == "" || r.Objective == "" {
				return fmt.Errorf("invalid revisit %q", q.ID)
			}
			if (r.ReadyLine != "" || r.Coda != "" || r.ReturnNote != "") && (r.ReadyLine == "" || r.Coda == "" || r.ReturnNote == "") {
				return fmt.Errorf("incomplete revisit outcome %q", q.ID)
			}
			sites = r.Sites
			for _, id := range sites {
				kind := f.place(id).Kind
				if kind != "dial" && kind != "sigil" {
					return fmt.Errorf("invalid revisit site %q", id)
				}
			}
		}
		for _, id := range sites {
			if inspections[id] {
				return fmt.Errorf("duplicate inspection site %q", id)
			}
			inspections[id] = true
		}
		known[q.ID] = true
	}
	for _, q := range f.questBook {
		if q.AlsoVia != "" && q.AlsoAfter == "" {
			return fmt.Errorf("missing alternate lead for %q", q.ID)
		}
		if q.AlsoAfter != "" {
			first := slices.IndexFunc(f.questBook, func(prev questDef) bool { return prev.ID == q.After })
			second := slices.IndexFunc(f.questBook, func(prev questDef) bool { return prev.ID == q.AlsoAfter })
			if first < 0 || second < 0 || first == second || !q.validAlternate(f.questBook[first], f.questBook[second]) {
				return fmt.Errorf("invalid alternate lead for %q", q.ID)
			}
		}
		seen := map[string]bool{}
		for _, thread := range q.Threads {
			if thread.Quest == "" || !known[thread.Quest] || thread.Quest == q.ID || seen[thread.Quest] || strings.TrimSpace(thread.Line) == "" || strings.TrimSpace(thread.Active) == "" || strings.TrimSpace(thread.Ready) == "" {
				return fmt.Errorf("invalid story thread %q for %q", thread.Quest, q.ID)
			}
			seen[thread.Quest] = true
		}
	}
	for host, road := range f.world.Approaches {
		guard := f.approachGuard(road)
		site := f.place(host)
		_, node := f.economy.Nodes[host]
		if guard.Level <= 0 || f.rules.Foes[guard.Kind].Name == "" || guard.dist(site.point) > salvageRadius || site.Kind != "npc" && site.Kind != "chest" && !node || site.Kind == "npc" && len(road.Practice) == 0 {
			return fmt.Errorf("invalid approach to %q", host)
		}
		road.guard = guard
		f.world.Approaches[host] = road
		for _, id := range road.Practice {
			if id == "" || !known[id] {
				return fmt.Errorf("unknown practice quest %q on approach to %q", id, host)
			}
		}
	}
	for _, site := range f.world.Sites {
		if site.Kind != "ferry" {
			continue
		}
		dest := f.place(site.Destination)
		if site.Requires == "" || !known[site.Requires] || dest.Kind != "ferry" || dest.point == site.point || dest.Destination != site.ID || dest.Requires != site.Requires {
			return fmt.Errorf("invalid ferry %q", site.ID)
		}
	}
	if err = f.checkBells(); err != nil {
		return err
	}
	if err = f.checkLock(); err != nil {
		return err
	}
	if err := f.checkHomecoming(known); err != nil {
		return err
	}
	if err := f.initMemories(dir, known); err != nil {
		return err
	}
	return f.checkQuestRewards()
}
func (f *fieldSession) offerGold(q *questDef) int {
	if q.LegacyGold > 0 && f.PriorWages[q.ID] && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) {
		return q.LegacyGold
	}
	return q.Gold
}

func (f *fieldSession) migrateOffers() {
	if f.PriorWages == nil {
		f.PriorWages = make(map[string]bool)
		for key, n := range f.Marks {
			if id, ok := strings.CutPrefix(key, "accepted:"); ok && n > 0 && !f.done(id) {
				f.PriorWages[id] = true
			}
		}
	}
	if f.ExplicitOffers {
		return
	}
	f.ExplicitOffers = true
	for _, q := range f.questBook {
		if f.done(q.ID) || !f.questUnlocked(q) {
			continue
		}
		switch {
		case len(q.Chests) > 0 && f.Marks[q.Event] > 0:
			if f.Marks["accepted:"+q.ID] == 0 {
				for _, id := range q.Chests {
					if f.Refill[id] != 0 {
						f.Marks["legacy:opened:"+id] = 1
					}
				}
			}
			if extra := min(q.Goal, f.Marks[q.Event]) - f.openedChests(q); extra > 0 {
				f.questItem("legacy:"+q.ID, extra)
			}
		case (q.ID == "letter" || q.ID == "mine") && f.Marks["visit:"+q.NPC] > 0:
			f.Marks["accepted:"+q.ID] = 1
			f.Marks["patrol:"+q.ID] = q.Goal
		case strings.HasPrefix(q.Event, "craft:") && f.Marks[q.Event] > 0:
			f.Marks["accepted:"+q.ID] = 1
			f.Marks["order:"+q.ID] = min(q.Goal, f.Marks[q.Event])
		}
	}
}

func (f *fieldSession) migratePatrols() {
	if f.LocalPatrols {
		return
	}
	for _, q := range f.questBook {
		if !q.LegacyCredit || len(q.Patrols) == 0 || !f.questUnlocked(q) || f.done(q.ID) || f.Marks["accepted:"+q.ID] > 0 {
			continue
		}
		if credit := min(f.Marks[q.Event], q.Goal); credit > 0 {
			f.Marks["accepted:"+q.ID] = 1
			f.Marks["patrol:"+q.ID] = credit
		}
	}
	f.LocalPatrols = true
}

func (f *fieldSession) validDestination(q questDef) bool {
	if r := q.SplitApproach; r != nil && (len(q.Patrols) != 2 || q.RecommendFromSize < 2 || r.Hint == "" || r.Alternate == "" || r.Primary == "") {
		return false
	}
	dest := f.place(q.To)
	if r := q.BankRoute; r != nil {
		if len(q.Patrols) != 2 || r.Bridge == "" || r.Shore == "" || len(r.Via) < 2 || dest.dist(r.Via[len(r.Via)-1]) > interactionReach {
			return false
		}
		for i, at := range r.Via {
			if projected, cell := f.mesh.project(at); cell < 0 || projected != at || i > 0 && !f.mesh.clear(r.Via[i-1], at) {
				return false
			}
		}
	}
	if q.WorkSite != "" && (q.LegacyOrder == nil || strings.TrimSpace(q.WorkLine) == "" || !strings.HasPrefix(q.Event, "craft:") || f.place(q.WorkSite).Kind != "search" || q.Landmark == "" || q.Investigate == "" || q.Finding == "") {
		return false
	}
	if p := q.Prepare; p != nil {
		if f.place(p.Site).Kind != "craft" || p.Product == "" || p.Ready == "" || p.Action == "" || p.Description == "" || !slices.Contains(f.economy.Professions, p.Trade) || q.Item == "" || q.Goal <= 0 || q.LegacyDescription == "" || q.LegacyObjective == "" || len(q.Sources)+len(q.Salvage) > 0 {
			return false
		}
	}
	if len(q.Sources) > 0 {
		if len(q.LegacySalvage) > 0 && !f.validDestination(f.legacySource(q)) {
			return false
		}
		if len(q.Sources) != q.Goal || q.Sources[0].Site != q.To || q.Item == "" || q.LegacyObjective == "" || q.LegacyDescription == "" || len(q.Salvage) > 0 {
			return false
		}
		for i, source := range q.Sources {
			e := f.foe(source.Foe)
			if source.Name == "" || f.economy.Nodes[source.Site].Item != q.Item || e == nil || e.Kind != source.Kind || e.Level != q.Level || f.place(source.Site).dist(e.point) > salvageRadius || slices.ContainsFunc(q.Sources[:i], func(prev questSource) bool { return source.Site == prev.Site || source.Foe == prev.Foe }) {
				return false
			}
		}
	}
	if len(q.Salvage) > 0 {
		area := f.place(q.SearchArea)
		if area.ID == "" || q.SearchTask == "" || q.Item == "" || f.economy.Nodes[q.To].Item != q.Item || q.Goal < 1 || q.Companion == "" && q.Goal != 1 {
			return false
		}
		for i, id := range q.Salvage {
			e := f.foe(id)
			if e == nil || slices.Contains(q.Salvage[:i], id) || e.dist(area.point) > salvageRadius {
				return false
			}
		}
	}
	if q.Commission < 0 || q.Commission > 0 && (!strings.HasPrefix(q.Event, "craft:") || !f.memoryEvent(q.Event)) {
		return false
	}
	if q.Event == "chest" {
		if len(q.Chests) < q.Goal || q.Chests[0] != q.To {
			return false
		}
		for i, id := range q.Chests {
			if slices.Contains(q.Chests[:i], id) || f.place(id).Kind != "chest" {
				return false
			}
		}
	}
	if q.Alternate == "" {
		return len(q.Patrols) == 0 && dest.ID != "" && dest.Kind != "search"
	}
	if q.To == q.Alternate || len(q.Patrols) != 2 || q.Patrols[0] == q.Patrols[1] || q.Goal < 2 {
		return false
	}
	for i, site := range []fieldSite{dest, f.place(q.Alternate)} {
		index, e := f.liveFoe(q.Patrols[i])
		if site.Kind != "search" || e == nil || e.Level < q.Level-1 || e.Level > q.Level+1 || site.dist(e.point) > 8 {
			return false
		}
		group := f.world.Patrols[index].Group
		if pair := q.PairedVictory; i == 1 && pair != nil && pair.AlternatePartner != "" {
			partner, ally := f.liveFoe(pair.AlternatePartner)
			if ally == nil || group == "" || f.world.Patrols[partner].Group != group {
				return false
			}
		}
		if q.Event != "kill:"+e.Kind && (group == "" || q.Event != "kill:group:"+group) {
			return false
		}
	}
	return true
}

func (f *fieldSession) place(id string) fieldSite {
	if i, ok := f.siteIndex[id]; ok && i < len(f.world.Sites) && f.world.Sites[i].ID == id {
		return f.guideSite(f.world.Sites[i])
	}
	for i := range f.world.Sites {
		if f.world.Sites[i].ID == id {
			return f.guideSite(f.world.Sites[i])
		}
	}
	return fieldSite{}
}

const interactionReach = 1.9

func (s fieldSite) dungeonExit() bool {
	switch s.ID {
	case "vault_exit", "vault_return", "amber_exit", "amber_return":
		return true
	}
	return false
}

func (f *fieldSession) near(s fieldSite) bool {
	if s.ID == steward {
		return f.canLootFrom(f.anchor(), s.point)
	}
	reach := interactionReach
	if s.Kind == "legacy" && s.Handle != nil {
		reach = .9
	}
	if (s.Kind == "npc" || s.storyHost()) && !f.huntTrail(s) {
		reach = 3.5
	}
	from := f.anchor()
	if from.dist(s.point) <= reach && f.mesh.clear(from, s.point) {
		return true
	}
	block := s.Solid
	if block == nil || from.dist(block.point) > reach {
		return false
	}
	edge := point{
		max(block.X-block.W/2, min(from.X, block.X+block.W/2)),
		max(block.Z-block.D/2, min(from.Z, block.Z+block.D/2)),
	}
	return f.mesh.clear(from, edge)
}
func (f *fieldSession) questItem(id string, amount int) {
	if f.Marks == nil {
		f.Marks = map[string]int{}
	}
	f.Marks[id] += amount
	if amount > 0 && strings.HasPrefix(id, "craft:") {
		f.creditCraftOrders(id, amount)
	} else {
		f.recordMemory(id, amount)
	}
	f.dirty = true
}

func (f *fieldSession) craftOrders(event string) []*questDef {
	matches := func(q *questDef) bool {
		return q.Event == event && event != "" || event == "" && strings.HasPrefix(q.Event, "craft:")
	}
	var orders []*questDef
	for i := range f.questBook {
		q := &f.questBook[i]
		if matches(q) && f.hostStatus(*q) == "active" && f.progress(*q) < q.Goal {
			orders = append(orders, q)
		}
	}
	for i := range f.memories {
		q := &f.memories[i]
		if matches(q) && f.memoryActive(*q) && f.progress(*q) < q.Goal {
			orders = append(orders, q)
		}
	}
	for i, q := range orders {
		if q.ID == f.Pinned && i > 0 {
			copy(orders[1:i+1], orders[:i])
			orders[0] = q
			break
		}
	}
	return orders
}

type craftAllocation struct {
	order   *questDef
	batches int
}

func (f *fieldSession) craftAllocations(event string, batches int) []craftAllocation {
	var plan []craftAllocation
	for _, q := range f.craftOrders(event) {
		n := min(batches, q.Goal-f.Marks[q.craftOrderKey()])
		plan = append(plan, craftAllocation{q, n})
		batches -= n
		if batches == 0 {
			break
		}
	}
	return plan
}

func (f *fieldSession) creditCraftOrders(event string, batches int) {
	for _, a := range f.craftAllocations(event, batches) {
		f.Marks[a.order.craftOrderKey()] += a.batches
	}
}

func (f *fieldSession) patrolCounts(q questDef) (int, int) {
	total := f.progress(q)
	first, ok := f.Marks["first:"+q.ID]
	if !ok {
		first = (total + 1) / 2
	}
	return first, total - first
}

func (f *fieldSession) patrolLevels(q questDef) [2]int {
	levels, _ := f.patrolState(q)
	return levels
}

func (f *fieldSession) patrolState(q questDef) ([2]int, [2]float64) {
	var levels [2]int
	var waits [2]float64
	for i := range f.Foes {
		e := &f.Foes[i]
		camp := 0
		if e.ID == q.Patrols[1] {
			camp = 1
		} else if e.ID != q.Patrols[0] {
			continue
		}
		levels[camp] = e.Level
		if e.HP == 0 {
			waits[camp] = e.Respawn
		}
		if levels[0] > 0 && levels[1] > 0 {
			break
		}
	}
	return levels, waits
}

func (f *fieldSession) patrolChoices(q questDef) []fieldOption {
	if len(q.Patrols) != 2 || !f.questUnlocked(q) || f.hostStatus(q) != "active" || f.homelandID() != "" || f.beyondGateway(f.anchor()) {
		return nil
	}
	first, second := f.patrolCounts(q)
	if first >= (q.Goal+1)/2 || second >= q.Goal/2 {
		return nil
	}
	key := "camp:" + q.ID
	chosen := f.Marks[key]
	var choices []fieldOption
	for i, text := range f.patrolLines(q) {
		id := "patrol:track:" + q.ID + ":" + q.Patrols[i]
		if chosen == i+1 {
			id = ""
		}
		choices = append(choices, fieldOption{ID: id, Label: text})
	}
	if chosen != 0 {
		choices = append(choices, fieldOption{ID: "patrol:track:" + q.ID + ":auto", Label: "Resume suggested route"})
	}
	return choices
}

func (f *fieldSession) trackPatrol(action string) {
	for _, q := range f.openBook() {
		for i, choice := range f.patrolChoices(q) {
			if choice.ID != action {
				continue
			}
			f.journalAction("pin:" + q.ID)
			key := "camp:" + q.ID
			if i == len(q.Patrols) {
				delete(f.Marks, key)
			} else {
				f.Marks[key] = i + 1
			}
			f.Progress.Message = "Tracking " + f.patrolDestination(q).Name
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) patrolDestination(q questDef) fieldSite {
	first, second := f.patrolCounts(q)
	a, b := f.place(q.To), f.place(q.Alternate)
	if second >= q.Goal/2 {
		return a
	}
	if first >= (q.Goal+1)/2 {
		return b
	}
	switch f.Marks["camp:"+q.ID] {
	case 1:
		return a
	case 2:
		return b
	}
	if pair := q.PairedVictory; pair != nil && pair.Approach != "" && first+second == 0 && f.Progress.Size == 3 && f.activeLevel() >= q.Level && f.hostStatus(q) == "active" {
		return f.place(pair.Approach)
	}
	if q.SplitApproach != nil && f.Progress.Size < q.RecommendFromSize && f.activeLevel() >= q.Level && (first == 0 || second > 0) {
		return b
	}
	levels, level := f.patrolLevels(q), f.activeLevel()
	if levels[0] <= level && level < levels[1] {
		return a
	}
	if levels[1] <= level && level < levels[0] {
		return b
	}
	near, far := 0, 1
	at := f.anchor()
	if b.dist(at) < a.dist(at) {
		a, b = b, a
		near, far = far, near
	}
	if first+second > 0 && levels[far] <= level {
		_, wait := f.patrolDelay(q.Patrols[near])
		if wait > 0 && b.dist(at) < wait*f.moveSpeed(f.Leader) && f.foe(q.Patrols[far]) != nil && f.mesh.clear(at, b.point) {
			return b
		}
	}
	return a
}

func (f *fieldSession) patrolLines(q questDef) [2]string {
	first, second := f.patrolCounts(q)
	levels, waits := f.patrolState(q)
	counts := [2]int{first, second}
	goals := [2]int{(q.Goal + 1) / 2, q.Goal / 2}
	var lines [2]string
	active := f.hostStatus(q) == "active"
	for i, site := range [2]string{q.To, q.Alternate} {
		lines[i] = fmt.Sprintf("Lv %d · %s %d/%d", levels[i], f.place(site).Name, counts[i], goals[i])
		if active && counts[i] < goals[i] && waits[i] > 0 {
			lines[i] += fmt.Sprintf(" · Back in %ds", int(math.Ceil(waits[i])))
		}
	}
	return lines
}

func (f *fieldSession) patrolObjective(q questDef) string {
	lines := f.patrolLines(q)
	text := lines[0] + "\n" + lines[1]
	if pair := q.PairedVictory; pair != nil {
		if f.Marks["paired:"+q.ID] > 0 {
			if pair.AlternatePartner != "" {
				return lines[0] + "\n" + pair.Success
			}
			return pair.Success
		}
		if f.progress(q) < q.Goal && len(f.pairedPatrols(q)) > 0 {
			text += "\n" + pair.Objective
		}
	}
	return text
}

func (f *fieldSession) pairedPatrols(q questDef) []string {
	if q.PairedVictory == nil {
		return nil
	}
	if partner := q.PairedVictory.AlternatePartner; partner != "" {
		if _, second := f.patrolCounts(q); second >= q.Goal/2 {
			return nil
		}
		return []string{q.Patrols[1], partner}
	}
	return q.Patrols
}

func (f *fieldSession) pairedSurvivor(q questDef) *foeState {
	for _, id := range f.pairedPatrols(q) {
		if e := f.foe(id); e != nil && e.PairedQuest == q.ID && e.Chasing {
			return e
		}
	}
	return nil
}

func (f *fieldSession) patrolTarget(q questDef, id string) (string, int) {
	for i := range f.Foes {
		if e := &f.Foes[i]; e.ID == id {
			return e.Name, e.Level
		}
	}
	return f.rules.Foes[strings.TrimPrefix(q.Event, "kill:")].Name, q.Level
}

func (f *fieldSession) patrolHint(q questDef, site fieldSite) string {
	if pair := q.PairedVictory; pair != nil && site.ID == pair.Approach {
		return pair.ApproachHint
	}
	if f.pairedSurvivor(q) != nil {
		return q.PairedVictory.Finish
	}
	id := q.Patrols[0]
	if site.ID == q.Alternate {
		id = q.Patrols[1]
	}
	name, _ := f.patrolTarget(q, id)
	if site.dist(f.anchor()) <= 12 && f.hostStatus(q) == "active" {
		if wait := f.patrolReturn(id); wait != "" {
			return wait
		}
	}
	return name + " · " + site.Name
}

func (f *fieldSession) patrolDelay(id string) (string, float64) {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == id && e.HP == 0 && e.Respawn > 0 {
			return e.Name, e.Respawn
		}
	}
	return "", 0
}

func (f *fieldSession) patrolReturn(id string) string {
	if name, wait := f.patrolDelay(id); wait > 0 {
		return fmt.Sprintf("%s returns in %ds", name, int(math.Ceil(wait)))
	}
	return ""
}

func (f *fieldSession) patrolQuota(q questDef, id string) (int, int) {
	if len(q.Patrols) != 2 {
		return 0, 0
	}
	first, second := f.patrolCounts(q)
	switch id {
	case q.Patrols[0]:
		return first, (q.Goal + 1) / 2
	case q.Patrols[1]:
		return second, q.Goal / 2
	}
	return 0, 0
}

func (f *fieldSession) markPatrolPartner(e *foeState) {
	for i := range f.questBook {
		q := &f.questBook[i]
		ids := f.pairedPatrols(*q)
		if !slices.Contains(ids, e.ID) || f.hostStatus(*q) != "active" {
			continue
		}
		for _, id := range ids {
			if other := f.foe(id); other != nil && other.Chasing && other != e {
				other.PairedQuest = q.ID
			}
		}
	}
}

func (f *fieldSession) creditPatrol(q questDef, e *foeState, key string) bool {
	if e.PairedQuest == q.ID && slices.Contains(f.pairedPatrols(q), e.ID) && f.progress(q) < q.Goal {
		first, amount := (q.Goal+1)/2, q.Goal-f.progress(q)
		if q.PairedVictory.AlternatePartner != "" {
			var second int
			first, second = f.patrolCounts(q)
			amount = q.Goal/2 - second
		}
		f.Marks["paired:"+q.ID] = 1
		f.Marks["first:"+q.ID] = first
		delete(f.Marks, "camp:"+q.ID)
		f.questItem(key, amount)
		return true
	}
	count, goal := f.patrolQuota(q, e.ID)
	if count >= goal {
		return false
	}
	first, _ := f.patrolCounts(q)
	if e.ID == q.Patrols[0] {
		first++
	}
	if count+1 < goal {
		if f.pairedSurvivor(q) == nil {
			e.Respawn = min(e.Respawn, f.rules.PatrolRelief)
		}
	} else {
		delete(f.Marks, "camp:"+q.ID)
	}
	f.Marks["first:"+q.ID] = first
	f.questItem(key, 1)
	return true
}

func (f *fieldSession) patrolNotice(q questDef, id string) string {
	if pair := q.PairedVictory; pair != nil && f.Marks["paired:"+q.ID] > 0 && (pair.AlternatePartner == "" || id != q.Patrols[0]) {
		if f.progress(q) < q.Goal {
			return pair.Success + " • Next up at " + f.place(q.To).Name
		}
		return pair.Success + " • Return to " + f.place(q.NPC).Name
	}
	if f.pairedSurvivor(q) != nil {
		return q.PairedVictory.Finish
	}
	count, goal := f.patrolQuota(q, id)
	site, next := q.To, q.Alternate
	if id == q.Patrols[1] {
		site, next = next, site
	}
	text := fmt.Sprintf("%s %d/%d", f.place(site).Name, count, goal)
	if f.progress(q) == q.Goal {
		return text + " • Return to " + f.place(q.NPC).Name
	}
	if count == goal {
		return text + " • Next up at " + f.place(next).Name
	}
	return text
}

func (row *journalEntry) trackPickup(p *lootPile, name string) {
	row.Action, row.Label = "", ""
	row.NextSite = p.ID
	row.TrophySite = &fieldSite{point: p.point, ID: p.ID, Name: name, Kind: "chest"}
}

func (f *fieldSession) salvageLoot(q questDef) *lootPile {
	area := f.place(q.SearchArea)
	for i := range f.Drops {
		p := &f.Drops[i]
		if area.dist(p.point) <= salvageRadius && slices.ContainsFunc(p.Items, func(item fieldItem) bool { return item.ID == q.Item && (item.Delivery == "" || item.Delivery == q.ID) }) {
			return p
		}
	}
	return nil
}

func (f *fieldSession) salvageReward(e *foeState) (questDef, fieldItem) {
	var selected questDef
	var item fieldItem
	for _, q := range f.openBook() {
		if item.ID != "" && q.ID != f.Pinned {
			continue
		}
		if found := f.salvageFor(q, e); found.ID != "" {
			selected, item = q, found
			if q.ID == f.Pinned || f.Pinned == "" {
				break
			}
		}
	}
	return selected, item
}

func (f *fieldSession) salvageFor(q questDef, e *foeState) fieldItem {
	for _, source := range q.Sources {
		if source.Foe == e.ID && f.hostStatus(q) == "active" && !f.sourceTaken(q, source) && f.sourcePile(q, source) == nil {
			item := f.lootMaterial(q.Item, 1)
			item.Delivery = q.ID
			item.Source = source.Site
			item.Value = 0
			item.Name += " · " + source.Name
			item.Description = "Reserved for " + q.Name
			return item
		}
	}
	if !slices.Contains(q.Salvage, e.ID) || f.deliveryCount(q) >= q.Goal || !f.questUnlocked(q) || f.hostStatus(q) != "active" || !f.canRecoverSupply(q) || f.place(q.SearchArea).dist(e.point) > salvageRadius || f.salvageLoot(q) != nil {
		return fieldItem{}
	}
	item := f.lootMaterial(q.Item, 1)
	if q.Companion != "" {
		if !f.memoryActive(q) {
			return fieldItem{}
		}
		item.Delivery = q.ID
		item.Value = 0
		item.Name += " · Quest"
		item.Description = "Reserved for " + q.Name
	}
	return item
}

func (f *fieldSession) salvageQuest(e *foeState, p *lootPile) {
	if _, item := f.salvageReward(e); item.ID != "" {
		p.Items = append(p.Items, item)
		f.Progress.Message += " • " + item.Name
	}
}

const evidenceSource = "evidence"

func (f *fieldSession) evidenceDrop(enemy *foeState, pile *lootPile) {
	for _, book := range [][]questDef{f.questBook, f.memories} {
		for _, q := range book {
			e := q.Evidence
			if e == nil || !slices.Contains(q.Patrols, enemy.ID) || f.done(q.ID) || f.Marks["picked:"+q.ID+":"+evidenceSource] > 0 {
				continue
			}
			if q.Companion != "" && !f.memoryActive(q) || q.Companion == "" && f.Marks["accepted:"+q.ID] == 0 {
				continue
			}
			if f.sourcePile(q, questSource{Site: evidenceSource}) != nil {
				continue
			}
			f.Progress.Message += " • On corpse · " + e.Name
			pile.Items = append(pile.Items, fieldItem{
				ID: "evidence-" + q.ID, Name: e.Name, Icon: e.Icon, Quantity: 1,
				Delivery: q.ID, Source: evidenceSource, Description: e.Finding,
			})
		}
	}
}

func (f *fieldSession) clueLocation(q questDef) *optionalLoot {
	if q.Evidence == nil || f.done(q.ID) || f.Marks["picked:"+q.ID+":"+evidenceSource] != 0 {
		return nil
	}
	pile := f.sourcePile(q, questSource{Site: evidenceSource})
	if pile == nil {
		return nil
	}
	return &optionalLoot{fieldSite: fieldSite{point: pile.point, ID: pile.ID, Name: q.Evidence.Name, Kind: "evidence", Prop: "quest"}, Bonus: q.Evidence.Gold}
}

func (f *fieldSession) evidenceHint(q questDef) string {
	e := q.Evidence
	hint := fmt.Sprintf("Optional · Loot %s for %d extra gold", e.Name, e.Gold)
	if e.CoachDiscount > 0 {
		hint += fmt.Sprintf(" and %d gold off each future coach ride", e.CoachDiscount)
	}
	if p := f.sourcePile(q, questSource{Site: evidenceSource}); p != nil {
		near, other := f.place(q.To), f.place(q.Alternate)
		if other.dist(p.point) < near.dist(p.point) {
			near = other
		}
		return hint + ". Search " + p.Name + " near " + near.Name + "."
	}
	return hint + "."
}

func (f *fieldSession) readChestSeal(site fieldSite) string {
	for _, q := range f.questBook {
		seal, ok := q.Seals[site.ID]
		if !ok || f.hostStatus(q) != "active" {
			continue
		}
		key := "seal:" + site.ID
		if f.Marks[key] == 0 {
			f.questItem(key, f.progress(q)+1)
			return seal.Finding
		}
	}
	return ""
}

func (f *fieldSession) sealStory(q questDef) questDef {
	var notes []string
	for n := q.Goal; n > 0; n-- {
		for _, id := range q.Chests {
			if f.Marks["seal:"+id] != n {
				continue
			}
			seal := q.Seals[id]
			notes = append(notes, f.place(id).Name+" • "+seal.Finding)
			if n == q.Goal {
				q.ReadyLine = seal.Ready
				if f.done(q.ID) {
					notes = append([]string{f.place(q.NPC).Name + " • “" + seal.Ready + "”"}, notes...)
				}
			}
		}
	}
	if f.done(q.ID) && q.Coda != "" {
		notes = append([]string{q.Coda}, notes...)
	}
	if len(notes) > 0 {
		q.Description = strings.Join(notes, "\n")
	}
	return q
}

func (f *fieldSession) questNarrative(q questDef) questDef {
	if old := q.LegacyOrder; old != nil && f.Marks["investigate:"+q.ID] == 0 && (f.done(q.ID) || f.Marks["accepted:"+q.ID] > 0) {
		q.Description, q.ReturnNote, q.ReadyLine, q.Coda = old.Description, old.ReturnNote, old.ReadyLine, old.Coda
	}
	if r := q.Revisit; f.revisiting(q) && r.ReturnNote != "" {
		q.ReadyLine, q.Coda, q.ReturnNote = r.ReadyLine, r.Coda, r.ReturnNote
	}
	if q.ID == "bells" {
		for _, w := range f.reprise.Routes {
			if f.Marks["signal:"+w.Bell] > 0 {
				q.ReadyLine, q.Coda = w.Crew.Ready, w.Crew.Coda
				q.ReturnNote = w.Crew.Answer + " The eastern door is open."
			}
		}
	}
	if len(q.Seals) > 0 {
		q = f.sealStory(q)
	}
	if r := q.Rematch; r != nil {
		prior := f.Marks["start:"+q.ID]
		if f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
			prior = f.Marks[q.Event]
		}
		if prior > 0 {
			q.Description, q.Objective = r.Description, r.Objective
			q.ReadyLine, q.Coda, q.ReturnNote = r.ReadyLine, r.Coda, r.ReturnNote
		}
	}
	if pair := q.PairedVictory; pair != nil && f.Marks["paired:"+q.ID] > 0 {
		q.ReturnNote, q.ReadyLine, q.Coda = pair.ReturnNote, pair.ReadyLine, pair.Coda
		if q.Evidence != nil {
			evidence := *q.Evidence
			evidence.Ready, evidence.Coda = pair.EvidenceReady, pair.EvidenceCoda
			q.Evidence = &evidence
		}
	}
	if q.Evidence != nil {
		return f.evidenceStory(q)
	}
	return q
}

func (f *fieldSession) evidenceStory(q questDef) questDef {
	e := q.Evidence
	if len(q.Leads) == 2 && f.progress(q) >= q.Goal {
		q.Description = q.Leads[f.memoryBranch(q.Companion)]
	}
	if f.Marks["picked:"+q.ID+":"+evidenceSource] > 0 {
		q.ReadyLine, q.Coda = e.Ready, e.Coda
		q.Gold += e.Gold
		premise := q.Description
		q.Description = fmt.Sprintf("%s · %d gold bonus included\n%s", e.Name, e.Gold, e.Finding)
		if e.CoachDiscount > 0 {
			q.ReadyLine += fmt.Sprintf(" You’ll pay %d gold less for each single coach ride.", e.CoachDiscount)
			q.Coda += fmt.Sprintf(" Single coach rides now cost %d gold less.", e.CoachDiscount)
			q.Description += fmt.Sprintf(" Turn it in to save %d gold per coach ride.", e.CoachDiscount)
		}
		if !f.done(q.ID) && (f.progress(q) < q.Goal || len(q.Leads) == 2) {
			q.Description += "\n" + premise
		}
	} else if !f.done(q.ID) {
		q.Description += "\n" + f.evidenceHint(q)
	}
	return q
}

func (f *fieldSession) questKill(e *foeState) {
	f.diveKill(e.ID)
	f.rentKill(e.ID)
	f.houseKill(e.ID)
	if e.ID == winchKeeper && f.baleActive() {
		f.questItem(doorStep, 1)
		f.Progress.Message = f.secondToll.survey.Door.Loose
	}
	if e.ID == captainMinn && f.minnActive() {
		f.questItem(lineEvent, 1)
		f.Progress.Message = f.secondToll.survey.Rescue.Book
	}
	if e.ID == surveyGuardian && f.surveyKeeperActive() {
		f.questItem("survey:keeper", 1)
		f.Progress.Message = f.secondToll.survey.Salvage
	}
	f.freightKill(e.ID)
	f.watchKill(e)
	f.apiaryKill(e)
	f.plumbKill(e)
	f.wageKill(e)
	f.liftKill(e)
	f.assayKill(e)
	f.reedwayKill(e)
	f.testimonyKill(e)
	f.conchKill(e)
	f.combKill(e.ID)
	if e.ID == paleRush || e.ID == paleGlass || e.ID == paleMate {
		f.Marks["pale:"+e.ID] = 2
		f.dirty = true
	}
	f.chainDrop(e.ID)
	f.launchDrop(e.ID)
	if e.ID == pumpGuard && f.Marks[pumpAlarm] > 0 {
		delete(f.Marks, pumpAlarm)
		f.advancePump(2)
	}
	if e.ID == basinDog {
		f.questItem(basinFelled, 1)
		f.Marks[basinChoice] = 2
	}
	f.questItem("kill:"+e.Kind, 1)
	if e.ID == f.rules.Watch.Patrol {
		f.creditWatch("patrol")
	}
	var credited *questDef
	for i := range f.questBook {
		q := &f.questBook[i]
		partner := q.PairedVictory != nil && e.ID == q.PairedVictory.AlternatePartner
		if !partner && !slices.Contains(q.Patrols, e.ID) || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
			continue
		}
		advanced := f.creditPatrol(*q, e, "patrol:"+q.ID)
		if (advanced || partner && f.pairedSurvivor(*q) != nil) && (credited == nil || q.ID == f.Pinned) {
			credited = q
		}
	}
	for i := range f.memories {
		q := &f.memories[i]
		if slices.Contains(q.Patrols, e.ID) && f.memoryActive(*q) {
			if f.creditPatrol(*q, e, "memory:"+q.ID) && (credited == nil || q.ID == f.Pinned) {
				credited = q
			}
		}
	}
	if credited != nil && !f.HideObjective {
		f.Progress.Message += " • " + f.patrolNotice(*credited, e.ID)
	}
	if _, ok := f.wild.Foes[e.Kind]; ok && f.guardianObjective(e.ID) && f.Marks["guardian:"+e.ID] == 0 {
		f.questItem("guardian:"+e.ID, 1)
	}
	f.advanceStory(e.ID, true)
	f.bellKill(e.ID)
}
func (f *fieldSession) guardianObjective(id string) bool {
	_, active := f.guardianQuest(id)
	return active
}

func (f *fieldSession) guardianQuest(id string) (string, bool) {
	if t := f.wild.Crossing; id == t.Guardian {
		return t.Title, f.Marks[bells] == len(t.Shrines) && f.Marks[passage] == 0
	}
	if t := f.wild.Delta.Tale; id == t.Guardian {
		return t.Title, f.Marks[deltaFlow] > 0 && f.Marks[deltaGrate] == 0 && f.Marks[deltaDone] == 0
	}
	for _, r := range f.wild.Regions {
		if i := f.wildStep(r); i < len(r.Steps) && r.Steps[i].Guardian == id {
			return r.Title, true
		}
	}
	return "", false
}

func (f *fieldSession) questGuardianHeld(id string) bool {
	if r := f.Replay; r != nil && r.Quiet && !r.Tuned && id == f.reprise.Routes[r.Route].Watch {
		return true
	}
	return f.Marks["guardian:"+id] > 0 && f.guardianObjective(id)
}

func (f *fieldSession) restoreQuestGuardians() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.questGuardianHeld(e.ID) {
			e.Chasing, e.Returning = false, false
			e.endWindup()
			e.HP, e.Status, e.Respawn = 0, "Defeated", f.rules.Foes[e.Kind].Respawn
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (q questDef) validAlternate(primary, alternate questDef) bool {
	if q.AlsoVia != "" {
		return alternate.AlsoAfter == q.AlsoVia && alternate.Level < q.Level
	}
	return primary.After == alternate.After && alternate.AlsoAfter == ""
}

func (f *fieldSession) alternateComplete(q questDef) bool {
	return q.AlsoAfter != "" && f.done(q.AlsoAfter) && f.done(q.AlsoVia)
}

func (f *fieldSession) pairIntroduction(q questDef) bool {
	return q.PairAfter != "" && f.Progress.Size == 2 && f.activeLevel() >= q.Level && f.done(q.PairAfter) && !f.done(q.After)
}

func (f *fieldSession) previousQuest(q questDef) string {
	if q.PairAfter != "" && (f.Marks["pair_route:"+q.ID] > 0 || f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) && f.pairIntroduction(q)) {
		return q.PairAfter
	}
	if q.OriginPartyStart && (!f.done(q.After) || f.Marks["direct:"+q.ID] > 0) {
		return ""
	}
	if f.alternateComplete(q) && (!f.done(q.After) || f.Marks["introduced:"+q.ID] > 0) {
		return q.AlsoAfter
	}
	return q.After
}

func (f *fieldSession) questUnlocked(q questDef) bool {
	if f.done(q.After) || f.alternateComplete(q) {
		return true
	}
	if !q.OriginPartyStart {
		return false
	}
	if f.done(q.ID) || f.Marks["accepted:"+q.ID] > 0 {
		return true
	}
	if (f.Progress.Size < q.RecommendFromSize && !f.pairIntroduction(q)) || f.activeLevel() < q.Level {
		return false
	}
	for _, hero := range f.Lineup[:f.Progress.Size] {
		if hero == "" || !f.completedOrigin(hero) {
			return false
		}
	}
	return true
}

func (f *fieldSession) done(id string) bool { return id == "" || f.Marks["done:"+id] > 0 }
func (f *fieldSession) revisiting(q questDef) bool {
	return q.Revisit != nil && (f.Marks["revisit:"+q.ID] > 0 || f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) && f.Marks[q.Event] > 0)
}

func (f *fieldSession) chestChoices(q questDef) (fieldSite, []fieldOption, *journalDiscovery) {
	x := f.anchor().X
	if x > 285 || f.homelandID() != "" {
		return fieldSite{}, nil, nil
	}
	var choices []fieldOption
	var sites []fieldSite
	selected, pinned := 0, -1
	for _, id := range q.Chests {
		site := f.place(id)
		inspect := f.Marks["inspect:"+id] > 0
		if f.beyondGateway(f.anchor()) != f.beyondGateway(site.point) || f.Refill[id] != 0 && !inspect {
			continue
		}
		if f.Marks["chest-route:"+id] > 0 {
			pinned = len(choices)
		}
		sites = append(sites, site)
		label := site.Name
		if guard := f.world.Approaches[id].guard; guard.Level > 0 {
			label += fmt.Sprintf(" · Lv %d %s", guard.Level, guard.Name)
		}
		if inspect {
			label += " · Seal only"
		}
		choices = append(choices, fieldOption{ID: "chest:track:" + id, Label: label})
	}
	if len(choices) == 0 {
		return fieldSite{}, nil, nil
	}
	var clue *journalDiscovery
	latest := 0
	for _, id := range q.Chests {
		order := f.Marks["seal:"+id]
		if order <= latest {
			continue
		}
		seal := q.Seals[id]
		for i, site := range sites {
			if seal.Next == site.ID {
				latest, selected = order, i
				clue = &journalDiscovery{Source: f.place(id).Name + " → " + site.Name, Finding: seal.Hint}
				break
			}
		}
	}
	if pinned >= 0 {
		selected = pinned
	}
	choices[selected].ID = ""
	return sites[selected], choices, clue
}

func (f *fieldSession) trackChest(action string) {
	for _, q := range f.questBook {
		if len(q.Chests) == 0 || f.hostStatus(q) != "active" {
			continue
		}
		_, choices, _ := f.chestChoices(q)
		for _, option := range choices {
			if option.ID != action {
				continue
			}
			for _, id := range q.Chests {
				delete(f.Marks, "chest-route:"+id)
			}
			id := strings.TrimPrefix(action, "chest:track:")
			f.journalAction("pin:" + q.ID)
			f.Marks["chest-route:"+id] = 1
			f.Progress.Message = "Tracking " + f.place(id).Name
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) beginInspection(q questDef) {
	for _, id := range q.Chests {
		if f.Marks["legacy:opened:"+id] > 0 {
			delete(f.Marks, "legacy:opened:"+id)
		} else if f.Refill[id] != 0 {
			f.questItem("inspect:"+id, 1)
		}
	}
	if f.revisiting(q) {
		f.questItem("revisit:"+q.ID, 1)
		for _, id := range q.Revisit.Sites {
			f.questItem("inspect:"+id, 1)
		}
	}
}

func (f *fieldSession) nextInspection(q questDef) fieldSite {
	for _, id := range q.Revisit.Sites {
		if f.Marks["inspect:"+id] > 0 {
			return f.place(id)
		}
	}
	return fieldSite{}
}

func (f *fieldSession) inspectionLabel(s fieldSite) string {
	for _, q := range f.questBook {
		if q.Revisit != nil && slices.Contains(q.Revisit.Sites, s.ID) {
			return q.Revisit.Verb + " " + s.Name
		}
	}
	return "Inspect " + s.Name
}

func (f *fieldSession) finishInspections(q questDef) {
	if len(q.Chests) > 0 && f.progress(q) >= q.Goal {
		for _, id := range q.Chests {
			delete(f.Marks, "inspect:"+id)
			delete(f.Marks, "chest-route:"+id)
		}
	}
}

func (f *fieldSession) inspectSite(s fieldSite) bool {
	key := "inspect:" + s.ID
	if f.Marks[key] == 0 {
		return false
	}
	finding := f.readChestSeal(s)
	delete(f.Marks, key)
	f.events = append(f.events, fieldEvent{Kind: "inspect", Actor: fmt.Sprint(f.Leader), Target: s.ID})
	f.dirty = true
	if s.Kind == "sigil" {
		finding = f.answerBell(s.ID)
	}
	if s.Kind == "sigil" && f.Marks["visit:"+s.ID] == 0 {
		f.questItem("visit:"+s.ID, 1)
		f.questItem("bells", 1)
	}
	if s.Kind == "dial" {
		finding = f.readCarving(s)
	}
	for _, q := range f.questBook {
		if slices.Contains(q.Chests, s.ID) || q.Revisit != nil && slices.Contains(q.Revisit.Sites, s.ID) {
			q = f.questDirections(q)
			n := min(f.progress(q), q.Goal)
			f.Progress.Message = fmt.Sprintf("%s · %d / %d", s.Name, n, q.Goal)
			if finding != "" {
				f.Progress.Message = finding + fmt.Sprintf(" · %d / %d", n, q.Goal)
			}
			if n == q.Goal {
				f.finishInspections(q)
				f.Progress.Message += " · Return to " + f.place(q.NPC).Name
			}
			break
		}
	}
	return true
}

func (f *fieldSession) openedChests(q questDef) int {
	n := 0
	for _, id := range q.Chests {
		if f.Refill[id] != 0 && f.Marks["inspect:"+id] == 0 {
			n++
		}
	}
	return n
}

func (f *fieldSession) needsPreparation(q questDef) bool {
	return q.Prepare != nil && f.Marks["prepare:"+q.ID] > 0 && f.Marks["delivery:"+q.ID] < q.Goal
}

func (f *fieldSession) preparationRecipe(q questDef, site fieldSite) (fieldRecipe, bool) {
	p := q.Prepare
	if p == nil || site.ID != p.Site || !f.needsPreparation(q) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || f.count(q.Item) < q.Goal {
		return fieldRecipe{}, false
	}
	r := fieldRecipe{
		ID: "quest_" + q.ID, Name: p.Product, Level: q.Level, Profession: "Quest",
		Station: site.Kind, StationName: site.Name, Icon: q.Icon, Description: p.Description,
		Ingredients: fmt.Sprintf("%s ×%d", f.material(q.Item).Name, q.Goal),
		Needs:       map[string]int{q.Item: q.Goal}, Stocked: true, CanMake: !f.inBattle(),
	}
	if token, warning := f.supplyRisk(q.ID, r.Needs); warning != "" {
		r.BatchReview = &guildLot{
			Command: "make:" + r.ID + token,
			Label:   p.Action,
			Detail:  r.Name + " will use quest supplies.\n\n" + warning,
		}
	}
	return r, true
}

func (f *fieldSession) prepareDelivery(command string, site fieldSite) {
	id, _, _ := strings.Cut(command, ":review:")
	for _, q := range f.questBook {
		if id != "quest_"+q.ID {
			continue
		}
		r, ok := f.preparationRecipe(q, site)
		if !ok || !r.CanMake {
			return
		}
		if r.BatchReview != nil && "make:"+command != r.BatchReview.Command || r.BatchReview == nil && command != id {
			f.Progress.Message = "Review quest supplies before crafting."
			return
		}
		if !f.take(q.Item, q.Goal) {
			return
		}
		f.questItem("delivery:"+q.ID, q.Goal)
		f.craftEvent(q.Prepare.Trade)
		f.Progress.Message = r.Name + " • Return to " + f.place(q.NPC).Name
		return
	}
}

func (f *fieldSession) deliveryCount(q questDef) int {
	if len(q.Sources) > 0 {
		return f.Marks["delivery:"+q.ID]
	}
	return f.count(q.Item) + f.Marks["delivery:"+q.ID]
}

func (f *fieldSession) progress(q questDef) int {
	if f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) && (q.Companion == "" || !f.memoryAccepted(q)) {
		return 0
	}
	if f.revisiting(q) {
		n := 0
		for _, id := range q.Revisit.Sites {
			if f.Marks["inspect:"+id] == 0 {
				n++
			}
		}
		if q.Goal < len(q.Revisit.Sites) && n < len(q.Revisit.Sites) {
			return 0
		}
		return min(n, q.Goal)
	}
	if len(q.Witnesses) > 0 {
		if count, ok := f.Marks["witness:"+q.ID]; ok {
			if q.Ceremony != "" {
				count += f.Marks["ceremony:"+q.ID]
			}
			return count
		}
		return q.Goal
	}
	if q.Item != "" {
		return f.deliveryCount(q)
	}
	if q.Companion != "" {
		return f.Marks["memory:"+q.ID]
	}
	if len(q.Patrols) > 0 {
		return f.Marks["patrol:"+q.ID]
	}
	if strings.HasPrefix(q.Event, "craft:") {
		return f.Marks["order:"+q.ID]
	}
	if len(q.Chests) > 0 {
		return min(q.Goal, f.openedChests(q)+f.Marks["legacy:"+q.ID])
	}
	if strings.HasPrefix(q.Event, "kill:") {
		return max(0, f.Marks[q.Event]-f.Marks["start:"+q.ID])
	}
	return f.Marks[q.Event]
}

func (f *fieldSession) resumeCompanyHunts() {
	if f.Home != nil || f.Contract != nil {
		return
	}
	for _, q := range f.openBook() {
		if (len(q.Patrols) > 0 || len(q.Salvage) > 0 || len(q.Sources) > 0) && f.questUnlocked(q) && f.hostStatus(q) == "active" {
			f.resumeHunt(q)
		}
	}
}

func (f *fieldSession) resumeHunt(q questDef) {
	if len(q.Patrols) == 0 {
		f.resumeSupplyHunt(q)
		return
	}
	if f.pairedSurvivor(q) != nil {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.HP == 0 && e.Respawn > f.rules.PatrolRelief && slices.Contains(q.Patrols, e.ID) {
			if count, goal := f.patrolQuota(q, e.ID); count < goal {
				e.Respawn = f.rules.PatrolRelief
			}
		}
	}
}

func (f *fieldSession) startHunt(q questDef) {
	f.resumeHunt(q)
	kind, hunt := strings.CutPrefix(q.Event, "kill:")
	if !hunt || len(q.Patrols) > 0 {
		return
	}
	if q.Companion == "" {
		f.Marks["start:"+q.ID] = f.Marks[q.Event]
	}
	if f.rules.Foes[kind].Boss {
		for i := range f.Foes {
			e := &f.Foes[i]
			if e.Kind == kind && e.HP == 0 {
				f.revivePatrol(e.ID)
			}
		}
	}
}

func (f *fieldSession) describeCraftOrder(row *journalEntry) {
	orders := f.craftOrders("craft:" + row.Recipe)
	if len(orders) == 0 {
		return
	}
	hint := "Next batch for " + orders[0].Name + "."
	if row.ID != orders[0].ID {
		hint += " Pin this quest to fill it first."
	}
	if len(orders) > 1 {
		row.Description = hint + "\n" + row.Description
	}
}

func (f *fieldSession) questFrame(frame *fieldFrame) {
	defer f.lockFrame(frame)
	defer f.bellFrame(frame)
	frame.MillRunning = f.defeatedQueen()
	frame.QuestHosts = f.questHosts()
	frame.Council = f.conversation()
	f.lessonCard(frame.Council)
	f.questRows(frame)
	f.tollFrame(frame)
	f.awayBonds(frame)
}

func (row *journalEntry) linkHunt(other journalEntry, host string) {
	label := "Also counts for · " + other.Name
	if other.Offer {
		label = "Before the fight, ask " + host + " about " + other.Name
	} else if row.Offer {
		label = "Accept to share the kill with " + other.Name
	}
	row.SharedHunts = append(row.SharedHunts, fieldOption{ID: other.ID, Label: label})
}

func (f *fieldSession) previewJournalReward(row *journalEntry, q questDef, companyXP int) {
	heroes := f.Lineup[:f.Progress.Size]
	if row.Away {
		heroes = []string{q.Companion}
	}
	prize := questPayout{XP: companyXP, Gold: q.Gold, Training: f.trainingPreview(heroes, companyXP, q.Level, q.XP)}
	var loot []string
	if offer := q.rewardOffer(); offer != "" {
		loot = append(loot, offer)
	}
	if q.Companion != "" {
		loot = append(loot, f.material(f.memoryGift(q.Companion)).Name)
		if bonus := f.previewMemoryBonus(q, companyXP); bonus > 0 {
			loot = append(loot, fmt.Sprintf("+%d mastery", bonus))
		}
	}
	if quality := f.questQuality(q); quality > 0 {
		loot = append(loot, f.questGearLabel(q.ID, quality))
		f.previewQuestGear(row, quality)
		f.offerRefit(&q)
		if q.Keepsake != nil && row.Prize != nil {
			if row.Prize.Slot != "main_hand" && q.Refit == nil {
				row.Prize.Name, row.Prize.Icon = q.Keepsake.Name, q.Keepsake.Icon
			}
			row.Prize.Affixes = q.Keepsake.Affixes
			row.Prize.Comparisons = make(map[string]string, len(q.Keepsake.Affixes))
			for _, choice := range f.keepsakeOptions(q, false) {
				row.Prize.Comparisons[choice.ID] = choice.Comparison
			}
		}
	}
	prize.Loot = strings.Join(loot, " · ")
	row.Reward = prize.summary()
}

func (f *fieldSession) questRows(frame *fieldFrame) {
	type hunt struct {
		index int
		host  string
	}
	hunts := make(map[string][]hunt)
	soloOffers := make(map[string]int)
	partyOffers := make(map[string]int)
	inside := f.beyondGateway(f.anchor()) && f.anchor().X < 400
	court := inside && f.anchor().X > 310
	if court {
		frame.Lights = f.lights()
		frame.Court = f.orchardText() + "   •   " + f.court.Inscription
		if f.lights() == 7 {
			frame.Court = "All three trees glow   •   The arch in the Sap Kiln is open"
		}
		if f.anchor().Z < -34 {
			frame.Court = f.court.Throne.Name
		}
	}
	book := f.openBook()
	for _, q := range book {
		if !f.questUnlocked(q) {
			continue
		}
		if frame.Quests == nil {
			frame.Quests = make([]journalEntry, 0, len(book)+len(f.secondToll.Quests)+len(f.wild.Regions))
		}
		premise, task := f.questPremise(q), q.Objective
		q = f.questDirections(q)
		n := min(q.Goal, f.progress(q))
		npc := f.place(q.NPC)
		row := journalEntry{PartyGuide: q.PartyGuide, Level: q.Level, ID: q.ID, Previous: f.previousQuest(q), Icon: q.Icon, Name: q.Name, Description: q.Description, Objective: q.Objective, Progress: fmt.Sprintf("%d / %d", n, q.Goal), Ready: n == q.Goal && !f.needsPreparation(q) && !f.needsInvestigation(q), Done: f.done(q.ID)}
		if pair := q.PairedVictory; pair != nil && pair.AlternatePartner == "" {
			if f.Marks["paired:"+q.ID] > 0 {
				row.Progress = "2 / 2"
			} else if f.pairedSurvivor(q) != nil {
				row.Progress = "1 / 2"
			}
		}
		if len(q.Sources) > 0 && f.Marks["fresh:"+q.ID] > 0 && f.hostStatus(q) == "active" {
			for _, source := range q.Sources {
				if !f.sourceTaken(q, source) {
					row.ManualSites = append(row.ManualSites, source.Site)
				}
			}
		}
		row.Companion = q.Companion
		f.previewJournalReward(&row, q, f.remainingQuestXP(q))
		if q.Companion != "" {
			row.Description = f.hero(q.Companion).Name + " • " + row.Description
		}
		if row.Done && q.Coda != "" && len(q.Seals) == 0 {
			row.Description = q.Coda
		}
		dest := f.place(q.To)
		row.Region = f.almanac.Places["vale"].Name
		status := f.hostStatus(q)
		if r := q.SplitApproach; r != nil && status == "active" && f.Progress.Size < q.RecommendFromSize {
			if f.patrolDestination(q).ID == q.Alternate {
				row.PartyGuide = r.Hint
			}
		} else if pair := q.PairedVictory; pair != nil && pair.SpreadHint != "" && status == "active" && n == 0 && f.Progress.Size > 1 {
			row.PartyGuide = pair.SpreadHint
			if f.Formation == "spread" {
				row.PartyGuide = pair.SpreadReady
			} else {
				row.FormationHint = "spread"
			}
		}
		offer := status == "offer"
		if !offer {
			switch q.To {
			case "gateway":
				row.Region = dest.Name
			case "amber_gate":
				row.Region = strings.TrimPrefix(dest.Name, "Descend into the ")
			}
		}
		if !row.Done && row.Ready && q.ReturnNote != "" && (q.Evidence == nil || f.Marks["picked:"+q.ID+":"+evidenceSource] == 0) {
			row.Description = q.ReturnNote
			if q.Evidence != nil {
				row.Description += "\n" + f.evidenceHint(q)
			}
		}
		if q.Event == "amber:opened" && (row.Done || f.Marks["accepted:"+q.ID] > 0) {
			row.Description += f.carvingNotes()
		}
		if row.Done {
			row.Discovery = f.questDiscovery(q)
			for _, child := range f.questBook {
				if child.Letter == nil || f.previousQuest(child) != q.ID {
					continue
				}
				line := child.Letter.Request
				if f.done(child.ID) {
					line = child.Letter.Reply
				}
				row.Description += "\n\n" + f.place(child.NPC).Name + " · “" + line + "”"
			}
			if next, _ := f.storyThread(q.Threads); next != nil {
				row.Lead = next.ID
			}
			for _, thread := range q.Threads {
				if stage := f.Marks["thread:"+q.ID+":"+thread.Quest]; stage > 0 {
					row.Description += "\n\n" + thread.account(stage)
					break
				}
			}
			row.Progress = "Complete"
			row.Objective = ""
			row.Ready = false
			frame.Quests = append(frame.Quests, row)
			continue
		}
		if q.Event == "amber:opened" && !offer && !f.revisiting(q) {
			row.Progress = fmt.Sprintf("%d / %d", bits.OnesCount(uint(f.lights())), len(f.court.Wings))
		}
		if (f.needsPreparation(q) || f.needsInvestigation(q)) && n == q.Goal {
			row.Progress = "0 / 1"
		}
		if row.Ready {
			row.TurnIn = npc.Name
			row.Objective = "Return to " + npc.Name
			if q.Prepare != nil && f.Marks["prepare:"+q.ID] > 0 {
				row.Objective = q.Objective
				row.Progress = "1 / 1"
			} else if q.Item != "" {
				if bags := f.bagContribution(q); bags > 0 {
					row.Objective = fmt.Sprintf("Bring %s ×%d to %s", f.material(q.Item).Name, bags, npc.Name)
				} else {
					row.Objective += " with " + f.material(q.Item).Name
				}
				row.Description = f.handoffSummary(q) + " • " + row.Description
			}
		} else if len(q.Patrols) > 0 {
			dest = f.patrolDestination(q)
			row.Description += " • " + q.Objective
			row.PatrolProgress = f.patrolObjective(q)
			row.RouteChoices = f.patrolChoices(q)
			row.Objective = f.patrolHint(q, dest)
			if pair := q.PairedVictory; pair != nil && pair.Approach != "" && status == "active" {
				if dest.ID == pair.Approach {
					row.Progress = "0 / 2"
					row.PartyGuide = pair.Preview
				} else if f.pairedSurvivor(q) != nil {
					row.PartyGuide = pair.Preview
				}
			}
		}
		if offer {
			row.Offer = true
			row.Recommended = q.recommended(f.activeLevel(), f.Progress.Size)
			row.partyStart = q.OriginPartyStart && row.Recommended
			if q.Investigate != "" && q.Companion != "" {
				row.Description = f.hero(q.Companion).Name + " • " + premise + "\n" + task + "."
				if row.Objective != task {
					row.Description += " " + row.Objective + "."
				}
				row.Description += " " + q.Investigate + " at " + q.Landmark + "."
			} else if row.PatrolProgress == "" {
				row.Description += " • " + row.Objective
			}
			row.Objective = "Speak to " + npc.Name
			if hint := f.approachAdvice(npc); hint != "" {
				row.Description = hint + "\n" + row.Description
			}
			row.Progress = "Available"
		}
		if q.ID == "bells" && !offer {
			row.RouteChoices = f.bellChoices()
			if row.Ready && !row.Done {
				row.TurnInEffect = f.crewBenefit()
			}
		}
		if len(row.RouteChoices) > 0 && q.ID == "bells" {
			row.Description = "The first bell you ring decides which crew helps you dodge the Queen’s attacks.\n" + row.Description
		} else if !row.Ready && (offer || inside || q.Commission == 0) {
			if hint := f.questAdvice(q); hint != "" {
				row.Description = hint + "\n" + row.Description
			}
		}
		if offer || row.Ready {
			dest = npc
		}
		if !offer && !inside {
			row.OptionalLoot = f.clueLocation(q)
		}
		active := !offer && !row.Ready
		if active && q.Event == "kill:warden_hound" {
			row.Lessons = f.carvingLessons()
			for i := range row.Lessons {
				row.Lessons[i].ID = q.carvingAction(row.Lessons[i].ID)
			}
			if tree := f.trackedCarving(); tree.ID != "" && !inside {
				row.Objective = "Find the " + tree.Name + " carving in the Amber Court"
			}
			row.Description += f.carvingNotes()
		}
		if active && q.Event == "kill:boss" {
			row.Description += f.bellLessons()
		}
		if active && dest.Kind == "merchant" {
			row.Supply = q.Item
			if q.lessonIngredient != "" {
				row.Supply = q.lessonIngredient
			}
		}
		if active && !inside && !court && q.lessonRecipe != "" {
			row.Recipe = q.lessonRecipe
		}
		if active && !inside && q.Prepare != nil && f.near(dest) {
			if recipe, ok := f.preparationRecipe(q, dest); ok {
				row.Recipe = recipe.ID
			}
		}
		if active && !inside && n < q.Goal && strings.HasPrefix(q.Event, "craft:") {
			dest = f.craftLead(q, &row, dest)
			if row.Recipe != "" {
				f.describeCraftOrder(&row)
			}
		}
		if active && !inside && !court && (row.Supply != "" || q.Commission > 0) && !f.needsInvestigation(q) && (q.Companion == "" || f.memoryActive(q)) {
			row.Helper = f.questHelper(q, row.Supply)
		}
		if court {
			switch {
			case f.anchor().Z < -34:
				dest = f.place("amber_return")
				if active && q.Event == "kill:warden_hound" {
					dest = fieldSite{}
				}
			case active && q.Event == "kill:warden_hound" && f.Marks["amber:opened"] > 0:
				dest = f.trackedCarving()
				if dest.ID == "" {
					dest = f.place("amber_arch")
				}
				action, _ := f.siteAction(dest)
				row.Objective = action.Label
			case active && f.revisiting(q) && q.To == "amber_gate":
				dest = f.nextInspection(q)
				row.Objective = q.Revisit.Verb + " " + dest.Name
			case active && (q.ID == "orchard" || q.Event == "kill:warden_hound"):
				tree := f.court.nextTree[f.lights()]
				dest = f.place(f.court.Wings[tree].Site.ID)
				row.Objective = f.court.Inscription
			default:
				dest = f.place("amber_exit")
			}
		} else if inside {
			switch {
			case f.anchor().X > 285:
				dest = f.place("vault_return")
				if active && q.Event == "kill:boss" {
					dest = fieldSite{}
				}
			case active && (q.ID == "survey_marker" || q.ID == "survey_tally" || q.ID == lineQuest):
				dest = f.place(q.To)
			case active && (q.ID == "bells" || q.Event == "kill:boss"):
				dest = f.place("vault_seal")
				if bell := f.nextVaultBell(); bell != "" {
					dest = f.place(bell)
				}
			default:
				dest = f.place("vault_exit")
			}
		}
		if inside && !court && active {
			if path := f.vaultPaths[dest.ID]; path != "" {
				row.Objective = "Ring " + dest.Name
				row.Description = path + "\n" + row.Description
			} else if dest.ID == "vault_seal" {
				action, _ := f.siteAction(dest)
				row.Objective = action.Label
			}
		}
		if active && len(q.Chests) > 0 {
			for _, id := range q.Chests {
				if f.Refill[id] == 0 || f.Marks["inspect:"+id] > 0 {
					row.ManualSites = append(row.ManualSites, id)
				}
			}
			if site, choices, clue := f.chestChoices(q); site.ID != "" {
				dest, row.RouteChoices, row.Discovery = site, choices, clue
				row.Objective = "Check " + site.Name + " for the watch seal"
				if f.Marks["inspect:"+site.ID] > 0 {
					row.Objective = "Inspect " + site.Name
				}
			}
		}
		if dest.ID != "" {
			row.Action = "use:" + dest.ID
			row.Label = "Go to " + dest.Name
			if active && f.near(dest) && dest.ID == f.activeSpeaker(q) {
				row.Speaker = dest.ID
			}
			if (dest.ID == q.WorkSite || dest.ID == q.LaunchSite) && f.needsInvestigation(q) {
				row.Label = q.Investigate
			} else if dest.Kind == "search" {
				row.Label = "Search " + dest.Name
			}
			if dest.Kind == "dungeon" {
				row.Label = dest.Name
			}
			if f.homelandID() != "" || f.anchor().X > 400 {
				row.Action = ""
				row.Label = "Available in the Vale"
			}
			if f.near(npc) {
				if frame.Dialogue == "" || row.Ready {
					frame.Dialogue = q.Description
					if row.Ready && q.ReadyLine != "" {
						frame.Dialogue = q.ReadyLine
					}
				}
				if offer || row.Ready {
					row.Speaker = npc.ID
				}
				if offer {
					row.Action = "quest:accept:" + q.ID
					row.Label = "Accept quest"
				} else if row.Ready {
					row.Action = "quest:" + q.ID
					row.Label = "Claim from " + npc.Name
				}
			}
		}
		if dest.dungeonExit() {
			row.via(dest)
		}
		if row.Ready && dest.ID == npc.ID && row.Action == "use:"+npc.ID {
			row.TurnInDistance = f.anchor().dist(npc.point)
		}
		if active && q.huntingGround != nil && row.Action == "use:"+q.To {
			row.Beacon = q.huntingGround
			row.Label = "Search " + row.Beacon.Name
		}
		if active && q.pickup != nil && row.Action == "use:"+q.To {
			pos := f.anchor()
			delta := f.wild.Delta.Sunwash
			if delta.inside(pos) && delta.inside(q.pickup.point) {
				row.Local = true
				row.Region = f.almanac.Places["delta"].Name
				row.trackPickup(q.pickup, f.material(q.Item).Name)
			} else if !f.wild.Wilderness.inside(pos) && !f.wild.Wilderness.inside(q.pickup.point) {
				row.trackPickup(q.pickup, f.material(q.Item).Name)
			}
		}
		if kind, ok := strings.CutPrefix(q.Event, "kill:"); ok && f.rules.Foes[kind].Boss && !row.Done && n < q.Goal && len(q.Patrols) == 0 && f.Home == nil && f.Contract == nil {
			for _, prior := range hunts[q.Event] {
				other := &frame.Quests[prior.index]
				row.linkHunt(*other, prior.host)
				other.linkHunt(row, npc.Name)
			}
			hunts[q.Event] = append(hunts[q.Event], hunt{len(frame.Quests), npc.Name})
		}
		if q.Campaign && !row.Ready && !row.Done {
			if row.partyStart {
				partyOffers[q.NPC] = len(frame.Quests)
			} else if q.RecommendFromSize == 0 {
				soloOffers[q.NPC] = len(frame.Quests)
			}
		}
		frame.Quests = append(frame.Quests, row)
	}
	for host, i := range partyOffers {
		j, ok := soloOffers[host]
		if !ok {
			continue
		}
		party, solo := &frame.Quests[i], &frame.Quests[j]
		if solo.Level < party.Level {
			party.AlternateQuest = &fieldOption{ID: solo.ID, Label: fmt.Sprintf("Lv %d solo quest", solo.Level)}
			solo.AlternateQuest = &fieldOption{ID: party.ID, Label: fmt.Sprintf("Lv %d party quest", party.Level)}
		}
	}
	if len(hunts) == 0 {
		return
	}
	for _, q := range f.memories {
		matches := hunts[q.Event]
		if len(matches) == 0 || len(q.Patrols) > 0 || !f.memoryAccepted(q) || f.done(q.ID) || f.progress(q) >= q.Goal || slices.Contains(f.Lineup[:f.Progress.Size], q.Companion) {
			continue
		}
		link := fieldOption{ID: q.ID, Label: "Bring " + f.hero(q.Companion).Name + " for credit on " + q.Name}
		if hint := f.huntRoleConflict(q); hint != "" {
			link.Label = hint
		}
		for _, match := range matches {
			row := &frame.Quests[match.index]
			row.SharedHunts = append(row.SharedHunts, link)
		}
	}
}

func (f *fieldSession) questAction(action string) bool {
	return f.questChoice(action, "")
}

func (f *fieldSession) questChoice(action, choice string) bool {
	return f.questChoiceAt(action, choice, nil)
}

func (f *fieldSession) questChoiceAt(action, choice string, signal *workSignal) bool {
	base, _, _ := strings.Cut(action, ":review:")
	for _, e := range f.Foes {
		if e.Chasing {
			return false
		}
	}
	for _, q := range f.openBook() {
		if action != "quest:accept:"+q.ID && base != "quest:"+q.ID {
			continue
		}
		if signal != nil {
			offer := signal.offered(f)
			if offer == nil || q.ID != offer.ID || !f.near(f.place(signal.site)) {
				continue
			}
		} else if !f.near(f.place(q.NPC)) {
			continue
		}
		if action == "quest:accept:"+q.ID && f.hostStatus(q) == "offer" && f.questUnlocked(q) && !f.done(q.ID) {
			if len(q.Sources) > 0 {
				f.questItem("fresh:"+q.ID, 1)
			}
			if q.Prepare != nil {
				f.questItem("prepare:"+q.ID, 1)
			}
			if q.Investigate != "" {
				f.questItem("investigate:"+q.ID, 1)
			}
			f.FirstSteps = false
			f.beginInspection(q)
			if q.LegacyQuality > 0 || q.ID == f.rules.Watch.Quest.ID {
				f.questItem("terms:"+q.ID, 1)
			}
			if q.ID == f.rules.Watch.Quest.ID {
				if l := f.duet(); l != nil {
					f.questItem(l.lessonKey(q), 1)
				}
			}
			if f.pairIntroduction(q) {
				f.questItem("pair_route:"+q.ID, 1)
			}
			if q.OriginPartyStart && !f.done(q.After) {
				f.questItem("direct:"+q.ID, 1)
			}
			if f.offerRefit(&q) {
				f.questItem("refit:"+q.ID, 1)
			}
			if f.heirloomAlternative(q.ID, f.hero(f.Lineup[f.Leader])) {
				f.questItem("heirloom_fit:"+q.ID, 1)
			}
			delete(f.PriorWages, q.ID)
			f.questItem("accepted:"+q.ID, 1)
			f.deliverLampAid(q)
			if strings.HasPrefix(q.Event, "road-hunt:") {
				f.prepareRoadHunts()
			}
			if q.ID == "winter_brake" {
				f.questItem(ternTrail, 1)
				f.prepareTernWatch()
			}
			if q.ID == f.secondToll.pier.Charter.Quest.ID {
				if j := f.charterSupplier(); j != nil {
					f.questItem("manifest:"+j.Quest.ID, 1)
				}
			}
			f.finishInspections(q)
			f.startHunt(q)
			if len(q.Witnesses) > 0 {
				f.Marks["witness:"+q.ID] = 0
				if q.Ceremony != "" {
					f.Marks["ceremony:"+q.ID] = 0
				}
			}
			f.Pinned = q.ID
			f.Progress.Message = f.questDirections(q).Objective
			return true
		}
		if base != "quest:"+q.ID || f.done(q.ID) || !f.questUnlocked(q) || f.hostStatus(q) != "ready" {
			continue
		}
		if f.Marks["roll_call:"+q.ID] < len(q.Signals) || f.keeperPending(q) {
			return false
		}
		if token, _ := f.handoffReview(q); action != base+token {
			f.Progress.Message = "Review quest supplies before turning in."
			return false
		}
		f.offerRefit(&q)
		var keepsake fieldItem
		recipient := q.Companion
		if f.woolOffer(q) && choice != "" {
			keepsake, recipient = f.takeWool(q, choice)
			if keepsake.ID == "" {
				return false
			}
			q.Gold = 0
		} else if q.ID == backPayQuest && choice != "" {
			keepsake = f.takeWageKit(q, choice)
			if keepsake.ID == "" {
				return false
			}
			q.Gold = 0
		} else if q.Keepsake != nil {
			keepsake, recipient = f.fitKeepsake(q, choice)
			if keepsake.ID == "" {
				return false
			}
		} else if choice != "" {
			return false
		}
		if need := f.bagContribution(q); q.Item != "" && need > 0 && !f.take(q.Item, need) {
			return false
		}
		q = f.questNarrative(q)
		for _, child := range f.questBook {
			if child.After == q.ID && f.alternateComplete(child) {
				f.Marks["introduced:"+child.ID] = 1
			}
		}
		delete(f.PriorWages, q.ID)
		f.questItem("done:"+q.ID, 1)
		f.payMiningLesson(q)
		f.payPierSupply(q)
		if q.ID == acrossID && f.Marks[acrossHeld] == 0 {
			f.give(f.secondToll.tern.Crossing.Meal, 1)
		}
		if next, _ := f.storyThread(q.Threads); next != nil {
			f.Marks["thread:"+q.ID+":"+next.ID] = f.threadStage(*next)
		}
		if q.Evidence != nil || q.Item != "" {
			f.retirePickedDrops()
		}
		for _, id := range q.Chests {
			delete(f.Marks, "inspect:"+id)
		}
		if f.Pinned == q.ID {
			f.Pinned = ""
		}
		xp, training := f.payQuestBalance(q)
		f.Gold += q.Gold
		f.Progress.Message = fmt.Sprintf("%s  •  +%d XP  •  +%d gold", q.Name, xp, q.Gold)
		var loot []string
		if q.Benefit != "" {
			loot = append(loot, q.Benefit)
		}
		if q.Companion != "" {
			loot = append(loot, f.material(f.memoryGift(q.Companion)).Name)
			if bonus := f.memoryBonus(q, 0); bonus > 0 {
				f.gainMastery(q.Companion, bonus)
				loot = append(loot, fmt.Sprintf("+%d mastery", bonus))
			}
			f.give(f.memoryGift(q.Companion), 1)
		}
		if q.ID == roofQuest {
			item := f.secondToll.reeds.Roof.Outcomes[f.shoalIndex(roofSide)].Item
			f.give(item, 1)
			loot = append(loot, f.material(item).Name)
		}
		if q.Coda != "" {
			f.Progress.Message = q.Coda
		}
		var gear fieldItem
		if quality := f.questQuality(q); quality > 0 || keepsake.ID != "" {
			if keepsake.ID != "" {
				f.Serial++
				f.storeGear(keepsake)
				gear = keepsake
			} else {
				gear = f.questGear(q.ID, q.Companion, quality, q.Level)
			}
			loot = append(loot, gear.Name)
			f.Progress.Message += "  •  " + gear.Name
		}
		f.questReceiptFor(q.ID, q.Name, xp, q.Gold, strings.Join(loot, " • "), training, gear.ID, recipient)
		return true
	}
	return false
}
func (f *fieldSession) warp(p point) {
	f.detourHost = ""
	f.meeting = questMeeting{}
	f.rider = ""
	f.interrupted = ""
	f.posts = nil
	for i := range f.Members {
		f.Members[i] = p
	}
	f.path = nil
	f.Target = ""
	f.pending = ""
	f.dirty = true
}
func (f *fieldSession) returnToQuarry() {
	f.warp(f.quarryLanding.point)
	f.Progress.Message = f.quarryLanding.Name
}

func (f *fieldSession) vaultHint() string {
	if id := f.nextVaultBell(); id != "" {
		return "Ring " + f.place(id).Name + " • " + f.vaultPaths[id]
	}
	if f.Marks["accepted:bells"] > 0 && !f.done("bells") {
		if hint := f.crewReturn(); hint != "" {
			return "Door open • " + hint
		}
		return "The eastern door opens • Return to " + f.place("shaft").Name
	}
	return "The eastern door is open • Enter the belfry"
}

func (f *fieldSession) questSite(s fieldSite) bool {
	if strings.HasPrefix(s.ID, lockPrefix) {
		f.visitLock(s)
		return true
	}
	if f.inspectSite(s) || f.bellSite(s) || f.courtSite(s) {
		return true
	}
	key := "visit:" + s.ID
	switch s.Kind {
	case "ceremony":
		if q, ok := f.readyCeremony(s); ok && f.near(s) && !f.inBattle() {
			f.questItem("ceremony:"+q.ID, 1)
			f.events = append(f.events, fieldEvent{Kind: "chime", Target: s.ID})
			f.Progress.Message = q.Coda + " • Return to " + f.place(q.NPC).Name
		}
		return true
	case "story":
		f.advanceStory(s.ID, false)
		return true
	case "npc":
		f.questItem(key, 1)
		if f.openQuestHost(s.ID) {
			return true
		}
		f.Progress.Message = s.Name + "  •  No new work available."
	case "sigil":
		message := s.Name + " rings"
		if f.Marks[key] == 0 {
			f.questItem("bells", 1)
			f.questItem(key, 1)
			if answer := f.answerBell(s.ID); answer != "" {
				message = answer
			}
		}
		f.events = append(f.events, fieldEvent{Kind: "inspect", Actor: fmt.Sprint(f.Leader), Target: s.ID})
		f.Progress.Message = message + " • " + f.vaultHint()
	case "dungeon":
		switch s.ID {
		case "gateway":
			f.warp(point{208, 0})
			f.Progress.Message = f.vaultHint()
		case "vault_exit", "vault_return":
			f.returnToQuarry()
		case "vault_seal":
			if f.Marks["bells"] < 2 {
				f.Progress.Message = f.vaultHint()
			} else {
				f.warp(point{291, 0})
				f.Progress.Message = "The Belfry Queen stirs."
				if hint := f.crewReturn(); hint != "" {
					f.Progress.Message = hint
				}
				if wait := f.patrolReturn(f.reprise.Boss); wait != "" {
					f.Progress.Message = wait
				}
			}
		}
	default:
		return false
	}
	return true
}
