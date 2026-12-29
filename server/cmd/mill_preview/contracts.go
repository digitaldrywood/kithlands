package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type contractStage struct {
	carrier                                 bool
	Room, Waves                             int
	Objective, Kind, Partner, Elite, Livery string
	Seconds                                 float64
}
type contractGuardian struct {
	Warning string
	Effect  tideEffect
	Phases  []fieldPhase
}

type contractTask struct {
	Objective, Kind, Partner string
	Seconds                  float64
}

const reliefTier = 4

type contractVisit struct {
	Provision           string
	Tasks, Routes       []contractTask
	Description, Thanks string
	Reinforcements      [][]point
}

func (d contractDef) visit(tier int) contractVisit {
	if tier <= 1 {
		return contractVisit{Description: d.Description, Thanks: d.Thanks}
	}
	return d.Followups[tier-2]
}

type contractSignal struct {
	pledgeReturn
	phases []fieldPhase
}

type contractDef struct {
	work                                              int
	signals                                           []contractSignal
	PatrolNames                                       map[string]string
	Followups                                         []contractVisit
	Guardian                                          contractGuardian
	ID, Name, Description, Relic, Alternative, Thanks string
	Stages                                            []contractStage
}

func (s contractStage) pairedPatrol() bool {
	return s.Partner != "" && s.Elite == "" && s.Waves <= 1
}

func (d contractDef) route(tier, choice int) contractTask {
	routes := d.visit(tier).Routes
	if choice < 1 || choice > len(routes) {
		return contractTask{}
	}
	return routes[choice-1]
}

func (d contractDef) briefing(tier, choice int, objective string) string {
	description := d.visit(tier).Description
	if route := d.route(tier, choice); route.Objective != "" && !strings.HasPrefix(objective, route.Objective) {
		description += "\nRelic path · " + route.Objective
	}
	return description
}

func (d contractDef) stage(tier, index int) contractStage {
	s := d.Stages[index]
	if tier > 1 {
		task := d.visit(tier).Tasks[index]
		s.Objective = task.Objective
		if s.Elite == "" {
			s.Kind, s.Partner, s.Seconds = task.Kind, task.Partner, task.Seconds
		}
	}
	return s
}

type contractCard struct {
	Bring       string `json:"bring,omitempty"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Objective   string `json:"objective"`
	Bonus       string `json:"bonus"`
	Reward      string `json:"reward"`
	Level       int    `json:"level"`
	Tier        int    `json:"tier"`
	Clears      int    `json:"clears"`
	Available   bool   `json:"available"`
	Active      bool   `json:"active"`
	Booked      bool   `json:"booked,omitempty"`
}

const reinforcementDelay = 2.5

type contractWave struct {
	Number   int  `json:"number"`
	Total    int  `json:"total"`
	Left     int  `json:"left"`
	Incoming bool `json:"incoming"`
}

func (f *fieldSession) waveProgress(stage contractStage) *contractWave {
	c := f.Contract
	if stage.Waves <= 1 || c.Wave == 0 || c.Ready || f.departed() || f.ReturningGrace > 0 {
		return nil
	}
	wave := &contractWave{Number: c.Wave, Total: stage.Waves}
	if c.Delay > 0 {
		wave.Number++
		wave.Incoming = true
		return wave
	}
	for _, enemy := range f.contractEnemies() {
		if enemy.HP > 0 {
			wave.Left++
		}
	}
	return wave
}

type incomingWave struct {
	fieldCast
	Entries []point `json:"entries"`
}

type contractView struct {
	AllyCue        string         `json:"ally_cue,omitempty"`
	AllyAnswered   bool           `json:"ally_answered,omitempty"`
	Arrival        string         `json:"contract_arrival,omitempty"`
	CampContract   string         `json:"camp_contract,omitempty"`
	Reinforcements *incomingWave  `json:"reinforcements,omitempty"`
	Contracts      []contractCard `json:"contracts"`
	ContractID     string         `json:"contract_id"`
}

// The party revisits a completed origin. Its original patrols are suspended
// and restored on exit, even when a session resumes in the middle of a wave.
type contractRun struct {
	AnsweredUntil     float64 `json:",omitempty"`
	Route             int     `json:",omitempty"`
	Pledge            int     `json:",omitempty"`
	Replay            bool    `json:",omitempty"`
	Ready, VisitTasks bool
	ID                string
	Tier, Index, Wave int
	Backup            [2]foeState
	Delay             float64
	Channel           float64
}

func (f *fieldSession) initContracts(dir string) error {
	if err := f.checkChronicles(); err != nil {
		return err
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_contracts.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.contractBook); err != nil {
		return err
	}
	seen := map[string]bool{}
	casts := map[string]bool{}
	for idx := range f.contractBook {
		d := &f.contractBook[idx]
		hero := f.hero(d.ID)
		if seen[d.ID] || hero.ID == "" || d.Description == "" || d.Thanks == "" || len(d.Followups) != reliefTier-1 || len(d.Stages) == 0 {
			return fmt.Errorf("invalid contract %q", d.ID)
		}
		slot := ""
		for _, base := range []string{d.Relic, d.Alternative} {
			i := slices.IndexFunc(f.economy.Equipment, func(m fieldItem) bool { return m.ID == base && m.Role == hero.Role })
			if i < 0 || f.economy.Equipment[i].Slot == slot {
				return fmt.Errorf("invalid relic %q for %s", base, d.ID)
			}
			slot = f.economy.Equipment[i].Slot
		}
		patrols := 0
		for _, stage := range d.Stages {
			if stage.pairedPatrol() {
				patrols++
			}
		}
		for i, visit := range d.Followups {
			if i+2 == reliefTier && f.material(visit.Provision).Use != "Eat" {
				return fmt.Errorf("missing relief food for %s", d.ID)
			}
			if patrols != 1 || len(visit.Routes) != 2 || visit.Routes[0].Objective == visit.Routes[1].Objective {
				return fmt.Errorf("invalid relic paths for %s tier %d", d.ID, i+2)
			}
			a, b := visit.Routes[0], visit.Routes[1]
			if a.Kind == b.Kind && a.Partner == b.Partner || a.Kind == b.Partner && a.Partner == b.Kind {
				return fmt.Errorf("repeated relic patrol for %s tier %d", d.ID, i+2)
			}
			for _, task := range visit.Routes {
				_, primary := f.rules.Foes[task.Kind]
				_, partner := f.rules.Foes[task.Partner]
				if !primary || !partner || task.Seconds != 0 || strings.TrimSpace(task.Objective) == "" {
					return fmt.Errorf("invalid relic patrol for %s tier %d", d.ID, i+2)
				}
			}
			if len(visit.Tasks) != len(d.Stages) {
				return fmt.Errorf("incomplete tasks for %s tier %d", d.ID, i+2)
			}
			for j, task := range visit.Tasks {
				base := d.Stages[j]
				valid := task.Kind == "" && task.Partner == "" && task.Seconds == 0
				if base.Seconds > 0 {
					valid = task.Kind == "" && task.Partner == "" && task.Seconds > 0
				} else if base.Elite == "" {
					_, primary := f.rules.Foes[task.Kind]
					_, partner := f.rules.Foes[task.Partner]
					valid = task.Seconds == 0 && primary && (task.Partner == "") == (base.Partner == "") && (task.Partner == "" || partner)
				}
				if !valid || strings.TrimSpace(task.Objective) == "" {
					return fmt.Errorf("invalid task for %s tier %d stage %d", d.ID, i+2, j)
				}
			}
			if strings.TrimSpace(visit.Description) == "" || strings.TrimSpace(visit.Thanks) == "" {
				return fmt.Errorf("incomplete contract %s tier %d", d.ID, i+2)
			}
		}
		for kind, name := range d.PatrolNames {
			if _, ok := f.rules.Foes[kind]; !ok || strings.TrimSpace(name) == "" {
				return fmt.Errorf("invalid patrol %s in %s", kind, d.ID)
			}
		}
		seen[d.ID] = true
		g := d.Guardian
		if len(g.Phases) < 2 || g.Warning == "" || g.Phases[0].Threshold != 100 || g.Effect.Leech < 0 || g.Effect.Delay < 0 || g.Effect.Mana < 0 {
			return fmt.Errorf("invalid guardian %s", d.ID)
		}
		upper := 101.
		for i, p := range g.Phases {
			if p.Release == "" || (i == 1) != (p.Rebound != "") || p.Pursuit < 0 || p.Pursuit > pursuitRange || (i == 1) != (p.Pursuit > 0) {
				return fmt.Errorf("invalid guardian release, rebound or pursuit in %s", d.ID)
			}
			if p.Name == "" || casts[p.Name] || p.Threshold >= upper || p.Threshold <= 0 || p.Windup <= 0 || p.Radius <= 0 || p.Interval <= 0 || p.Frequency < 2 {
				return fmt.Errorf("invalid guardian phase in %s", d.ID)
			}
			casts[p.Name] = true
			upper = p.Threshold
		}
		d.work = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Seconds > 0 })
		guardian := slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
		if d.work < 0 || d.work >= guardian {
			return fmt.Errorf("missing preparation before guardian in %s", d.ID)
		}
		for _, vow := range f.story(d.ID).Chronicle.Vows {
			r := vow.Return
			if !slices.ContainsFunc(vow.Stops, func(stop vowStop) bool { return stop.Site == r.Site }) || slices.ContainsFunc(d.signals, func(s contractSignal) bool { return s.Site == r.Site }) {
				return fmt.Errorf("invalid pledge landmark for contract %s", d.ID)
			}
			if strings.TrimSpace(r.Task) == "" || strings.TrimSpace(r.Signal) == "" || r.Seconds <= 0 || r.Seconds > 1 || r.Phase < 1 || r.Phase > len(g.Phases) || slices.ContainsFunc(d.signals, func(s contractSignal) bool { return s.Phase == r.Phase || s.Task == r.Task }) {
				return fmt.Errorf("invalid return for %s in %s", vow.Title, d.ID)
			}
			if strings.TrimSpace(r.Ally) == "" || (r.Counter != "interrupt" && r.Counter != "dodge") || r.Amount <= 0 || !slices.Contains([]string{"stun", "mana", "heal"}, r.Aid) || (r.Aid != "stun" && math.Trunc(r.Amount) != r.Amount) || slices.ContainsFunc(d.signals, func(s contractSignal) bool { return s.Counter == r.Counter }) {
				return fmt.Errorf("invalid ally response for %s in %s", vow.Title, d.ID)
			}
			phases := slices.Clone(g.Phases)
			phases[r.Phase-1].Windup += r.Seconds
			d.signals = append(d.signals, contractSignal{r, phases})
		}
		for _, i := range []int{1, 3} {
			if f.foe(f.story(d.ID).stepID(i)) == nil {
				return fmt.Errorf("missing patrol for contract %q", d.ID)
			}
		}
		for _, s := range d.Stages {
			if s.Waves > 1 {
				slots := 1
				if s.Partner != "" {
					slots++
				}
				for i, visit := range d.Followups {
					if len(visit.Reinforcements) != s.Waves-1 {
						return fmt.Errorf("wrong wave count for %s tier %d", d.ID, i+2)
					}
					for wave, offsets := range visit.Reinforcements {
						if len(offsets) != slots || slots == 2 && offsets[0].dist(offsets[1]) < 2 {
							return fmt.Errorf("invalid formation for %s tier %d wave %d", d.ID, i+2, wave+2)
						}
						for _, p := range offsets {
							if r := p.dist(point{}); r < 2 || r > formationTether {
								return fmt.Errorf("invalid entry distance for %s tier %d wave %d", d.ID, i+2, wave+2)
							}
						}
					}
				}
			}
			if s.Elite != "" || s.Livery != "" {
				if _, err := strconv.ParseUint(s.Livery, 16, 24); err != nil || len(s.Livery) != 6 || s.Elite == "" {
					return fmt.Errorf("invalid elite livery for %q", d.ID)
				}
			}
			_, enemy := f.rules.Foes[s.Kind]
			_, other := f.rules.Foes[s.Partner]
			if s.Objective == "" || s.Room < 0 || s.Room >= len(f.story(d.ID).Steps) || enemy == (s.Seconds > 0) || s.Partner != "" && !other {
				return fmt.Errorf("invalid stage for %q", d.ID)
			}
		}
	}
	return nil
}
func (f *fieldSession) contract(id string) contractDef {
	for _, d := range f.contractBook {
		if d.ID == id {
			return d
		}
	}
	return contractDef{}
}
func (d contractDef) signal(pledge int) *contractSignal {
	if pledge < 1 || pledge > len(d.signals) {
		return nil
	}
	return &d.signals[pledge-1]
}

func (f *fieldSession) contractPledge(id string, tier int) int {
	if tier != 1 {
		return 0
	}
	if c := f.Contract; c != nil && c.ID == id {
		return c.Pledge
	}
	if f.Marks["kept:"+id] == 0 {
		return 0
	}
	return f.Marks["vow:"+id]
}

func (f *fieldSession) nextContractTier(clears int) int {
	if clears >= reliefTier-1 && f.activeLevel() >= contractLevel(reliefTier) {
		return reliefTier
	}
	return min(3, clears+1)
}

func (f *fieldSession) contractTier(id string) int {
	if c := f.Contract; c != nil && c.ID == id {
		return c.Tier
	}
	if booking := f.Marks["booked:"+id]; (booking == 1 || booking == reliefTier-1) && f.Marks["contract:"+id] >= reliefTier-1 {
		return reliefTier - 1
	}
	return f.nextContractTier(f.Marks["contract:"+id])
}

func (f *fieldSession) planContract(d contractDef) *contractRun {
	c := &contractRun{ID: d.ID, VisitTasks: true, Tier: f.contractTier(d.ID)}
	c.Replay = f.contractReplay(d.ID, c.Tier)
	c.Pledge = f.contractPledge(d.ID, c.Tier)
	if choice := f.Marks["relic:"+d.ID]; d.route(c.Tier, choice).Objective != "" {
		c.Route = choice
	}
	return c
}

func (f *fieldSession) contractStage() contractStage {
	return f.resolveStage(f.contract(f.Contract.ID), f.Contract)
}

func (f *fieldSession) resolveStage(d contractDef, c *contractRun) contractStage {
	if c.Ready {
		return contractStage{Room: -2, Objective: "Return to " + f.story(c.ID).Resident}
	}
	tier := 1
	if c.VisitTasks {
		tier = c.Tier
	}
	stage := d.stage(tier, c.Index)
	if stage.pairedPatrol() && c.Route != 0 && tier > 1 {
		task := d.route(tier, c.Route)
		stage.Objective, stage.Kind, stage.Partner = task.Objective, task.Kind, task.Partner
	}
	if stage.pairedPatrol() && tier == reliefTier {
		stage.carrier = true
		stage.Objective += " · Kill the carrier first for " + f.material(d.visit(tier).Provision).Name
	}
	stage = f.accordStage(c.ID, stage)
	if signal := d.signal(c.Pledge); signal != nil && c.Index == d.work {
		stage.Objective = signal.Task
		stage.Room = signal.Site
	}
	return stage
}
func (f *fieldSession) contractReturnHint() string {
	return f.contractStage().Objective + " to collect your reward."
}
func (f *fieldSession) contractGoal() fieldSite {
	return f.place(f.story(f.Contract.ID).stepID(f.contractStage().Room))
}
func (c *contractRun) owns(id string) bool {
	return c != nil && (id == c.Backup[0].ID || id == c.Backup[1].ID)
}
func (f *fieldSession) contractEnemies() [2]*foeState {
	var pair [2]*foeState
	for i := range f.Foes {
		for j, e := range f.Contract.Backup {
			if f.Foes[i].ID == e.ID {
				pair[j] = &f.Foes[i]
			}
		}
	}
	return pair
}
func (f *fieldSession) validateContract(s *expedition) error {
	c := s.Contract
	if c == nil {
		return nil
	}
	d := f.contract(c.ID)
	if s.Home != nil || s.Progress.Size != 3 || c.Index < 0 || c.Index >= len(d.Stages) || c.Tier < 1 || c.Tier > reliefTier || c.Tier == reliefTier && (!c.VisitTasks || s.Marks["contract:"+c.ID] < reliefTier-1) {
		return errors.New("invalid active contract")
	}
	if c.AnsweredUntil < 0 || c.AnsweredUntil > s.Elapsed+3.1 || c.AnsweredUntil > 0 && (c.Pledge == 0 || d.Stages[c.Index].Elite == "") {
		return errors.New("invalid guardian ally response")
	}
	if c.Route != 0 && (!c.VisitTasks || d.route(c.Tier, c.Route).Objective == "" || c.Route != s.Marks["relic:"+d.ID]) {
		return errors.New("invalid contract relic path")
	}
	if c.Pledge != 0 && (c.Tier != 1 || d.signal(c.Pledge) == nil || c.Pledge != s.Marks["vow:"+d.ID] || s.Marks["kept:"+d.ID] <= 0) {
		return errors.New("invalid contract pledge")
	}
	if c.Ready && (c.Index != len(d.Stages)-1 || c.Wave != 0 || c.Delay != 0 || c.Channel != 0) {
		return errors.New("invalid contract turn-in")
	}
	for j, e := range c.Backup {
		if e.ID != f.story(c.ID).stepID(1+2*j) || !slices.ContainsFunc(s.Foes, func(a foeState) bool { return a.ID == e.ID && f.rules.Foes[a.Kind].HP > 0 }) {
			return errors.New("invalid contract patrol")
		}
	}
	return nil
}
func (f *fieldSession) contractReady(d contractDef) bool {
	return f.unlocked(d.ID) && f.completedOrigin(d.ID) && f.Progress.Size == 3 && f.canSwap()
}
func (f *fieldSession) departureBlock() string {
	if slot := slices.Index(f.Progress.HP[:f.Progress.Size], 0); slot >= 0 {
		return "Help " + f.Company[slot].Name + " up or rest before departing."
	}
	return ""
}

func (f *fieldSession) bookedContract() string {
	for _, d := range f.contractBook {
		if f.Marks["booked:"+d.ID] > 0 {
			return d.ID
		}
	}
	return ""
}

func (f *fieldSession) reviewContractExit() {
	if f.Contract == nil {
		return
	}
	if f.inBattle() {
		f.Progress.Message = "Escape the fight or use Recall."
		return
	}
	f.pending = ""
	f.path = nil
	f.meeting = questMeeting{contract: f.Contract.ID, contractExit: true}
	f.events = append(f.events, fieldEvent{Kind: "council"})
}

func (f *fieldSession) contractExitCard() *councilCard {
	c := f.Contract
	if c == nil || c.ID != f.meeting.contract || f.inBattle() {
		return nil
	}
	d := f.contract(c.ID)
	warning := "Leaving now ends this run. You’ll start at the first objective next time."
	leave := answer{ID: "contract:abandon:" + c.ID, Label: "Abandon and return to camp"}
	if f.meeting.contractRecall {
		if c.Ready {
			return nil
		}
		warning = "Recall ends this run. You’ll start at the first objective next time."
		leave = answer{ID: "contract:recall:" + c.ID, Label: "Abandon and cast Recall"}
	} else if c.Ready {
		warning = f.contractReturnHint() + " Leaving now forfeits the reward and your victory won’t count."
		leave = answer{ID: "contract:forfeit:" + c.ID, Label: "Forfeit reward and leave"}
	}
	if hint := f.pouchHint(); hint != "" {
		warning += "\n" + hint + ". Unclaimed pouches stay on the battlefield."
	}
	return &councilCard{
		HeroID: c.ID, Name: "Return to camp", Quest: d.Name,
		Clue: warning, Question: "Leave this contract?", Dismiss: "contract:stay",
		Replies: []answer{{ID: "contract:stay", Label: "Stay with the party"}, leave},
	}
}

func (f *fieldSession) contractReplacement(d contractDef) string {
	if d.ID == "" || !f.contractReady(d) {
		return ""
	}
	slot := f.roleIndex(f.roleOrder(f.hero(d.ID).Role))
	if slot < 0 || f.Lineup[slot] == d.ID || f.swapBlock(slot) != "" {
		return ""
	}
	return f.Lineup[slot]
}

func (f *fieldSession) contractCommand(command string) {
	if command == "leave" {
		f.reviewContractExit()
		return
	}
	booked := f.bookedContract()
	if pair, review := strings.CutPrefix(command, "bring:"); review {
		id, outgoing, ok := strings.Cut(pair, ":")
		if ok && outgoing != "" && (booked == "" || booked == id) && f.contractReplacement(f.contract(id)) == outgoing {
			f.swap(id)
		}
		return
	}
	if id, cancel := strings.CutPrefix(command, "cancel:"); cancel {
		if booked != "" && booked == id {
			delete(f.Marks, "booked:"+id)
			f.dirty = true
			f.Progress.Message = "Contract cancelled."
		}
		return
	}
	id, depart := strings.CutPrefix(command, "depart:")
	d := f.contract(id)
	if d.ID == "" || !f.contractReady(d) {
		f.Progress.Message = "Complete this story, then bring three heroes to camp."
		return
	}
	if depart {
		if booked == id {
			f.contractAction(id)
			if f.Contract == nil {
				return
			}
			delete(f.Marks, "booked:"+id)
			f.dirty = true
		}
		return
	}
	if booked != "" {
		f.Progress.Message = "You already have a contract. Check your roster."
		return
	}
	booking := 1
	if tier := f.contractTier(id); tier == reliefTier || f.contractReplay(id, tier) {
		booking = tier
	}
	f.questItem("booked:"+id, booking)
	f.Progress.Message = d.Name + " accepted. Depart from Contracts when ready."
}

func (f *fieldSession) contractAction(id string) {
	if id == "leave" {
		if f.Contract == nil {
			return
		}
		for _, e := range f.Foes {
			if e.Chasing {
				f.Progress.Message = "Escape the fight or use Recall."
				return
			}
		}
		f.leaveContract(false)
		return
	}
	d := f.contract(id)
	if d.ID == "" || !f.contractReady(d) {
		f.Progress.Message = "Complete this story, then bring three heroes to camp."
		return
	}
	if reason := f.departureBlock(); reason != "" {
		f.Progress.Message = reason
		return
	}
	c := f.planContract(d)
	for i, e := range []int{1, 3} {
		target := f.story(id).stepID(e)
		for j := range f.Foes {
			enemy := &f.Foes[j]
			if enemy.ID == target {
				c.Backup[i] = *enemy
				enemy.LootID = ""
				enemy.HP = 0
				enemy.Chasing = false
				enemy.endWindup()
			}
		}
	}
	f.Contract = c
	f.resetActions()
	f.warp(f.story(id).Start)
	f.Progress.Message = d.Name + " • " + f.contractStage().Objective
}

type contractRelic struct {
	base         string
	level, route int
}

func (f *fieldSession) contractRelics(d contractDef, tier int) [2]contractRelic {
	level := contractLevel(tier)
	pair := [2]contractRelic{{d.Relic, level, 1}, {d.Alternative, level, 2}}
	if tier != reliefTier || f.Marks["relief:"+d.ID] != 0 {
		return pair
	}
	personal := f.heroLevel(d.ID)
	if personal >= f.wearTier(level).Minimum {
		return pair
	}
	if f.Marks["relic:"+d.ID] == 1 {
		pair[0], pair[1] = pair[1], pair[0]
	}
	pair[0].level = personal
	return pair
}

func (f *fieldSession) contractReward(d contractDef, tier int) (int, int, int) {
	gold, quality := f.visitPrize(d.ID, tier, slices.Contains(f.Lineup[:], d.ID))
	return f.questXP(contractLevel(tier), contractBaseXP(tier)), gold, quality
}

func (f *fieldSession) contractPrize(tier int, companion bool) (int, int) {
	gold := 30 * tier
	quality := tier + 1
	if companion {
		gold += 20
		quality++
	}
	if f.tempestActive() {
		gold = f.tempestGold(gold)
		quality += f.rules.Tempest.Rarity
	}
	return gold, min(quality, len(f.economy.Rarities)-1)
}

func (f *fieldSession) contractReplay(id string, tier int) bool {
	if tier != reliefTier-1 || f.Marks["contract:"+id] < tier {
		return false
	}
	if c := f.Contract; c != nil && c.ID == id {
		return c.Replay
	}
	return f.Marks["booked:"+id] != 1
}

func (f *fieldSession) visitPrize(id string, tier int, companion bool) (int, int) {
	if f.contractReplay(id, tier) {
		r := f.economy.ContractReplay
		if companion {
			r.Gold += r.Companion
			r.Quality++
		}
		if f.tempestActive() {
			r.Gold = f.tempestGold(r.Gold)
		}
		return r.Gold, r.Quality
	}
	if tier != reliefTier {
		return f.contractPrize(tier, companion)
	}
	gold, quality := 12, 1
	if f.Marks["relief:"+id] == 0 {
		gold, quality = 30, 2
	}
	if companion {
		gold += 8
		quality++
	}
	if f.tempestActive() {
		gold = f.tempestGold(gold)
	}
	return gold, quality
}

func (f *fieldSession) contractBonus(id string, tier int) string {
	base, ordinary := f.visitPrize(id, tier, false)
	total, boosted := f.visitPrize(id, tier, true)
	benefit := fmt.Sprintf("+%d gold", total-base)
	if boosted > ordinary {
		benefit += " and " + f.economy.Rarities[boosted] + " gear"
	}
	if slices.Contains(f.Lineup[:], id) {
		return f.hero(id).Name + " · " + benefit + " included above"
	}
	return "Bring " + f.hero(id).Name + " for " + benefit
}

type contractSupply struct {
	item  string
	count int
}

func (f *fieldSession) contractSupplies(id string) []contractSupply {
	watch, gift := f.watchSupplies(id), f.fellowGift(id)
	if watch != "" && watch == gift {
		return []contractSupply{{watch, 2}}
	}
	var supplies []contractSupply
	for _, item := range []string{watch, gift} {
		if item != "" {
			supplies = append(supplies, contractSupply{item, 1})
		}
	}
	return supplies
}

func (f *fieldSession) supplyNames(supplies []contractSupply) string {
	var names []string
	for _, supply := range supplies {
		names = append(names, fmt.Sprintf("%s ×%d", f.material(supply.item).Name, supply.count))
	}
	return strings.Join(names, " • ")
}

func (p lootPile) fromContract(enemies [2]*foeState) bool {
	return p.ContractDrop || (p.ID != "" && (p.ID == enemies[0].LootID || p.ID == enemies[1].LootID))
}

func (f *fieldSession) contractPouch() (*lootPile, bool) {
	enemies := f.contractEnemies()
	var closest *lootPile
	hasAsh := false
	for i := range f.Drops {
		p := &f.Drops[i]
		if !p.fromContract(enemies) {
			continue
		}
		ash := slices.ContainsFunc(p.Items, func(item fieldItem) bool { return item.ID == f.economy.Hunts.Ash.ID })
		if closest == nil || ash && !hasAsh || ash == hasAsh && f.anchor().dist(p.point) < f.anchor().dist(closest.point) {
			closest, hasAsh = p, ash
		}
	}
	return closest, hasAsh
}

func (f *fieldSession) pouchHint() string {
	p, ash := f.contractPouch()
	if p == nil {
		return ""
	}
	name := "Unclaimed loot"
	if ash {
		name = f.economy.Hunts.Ash.Name
	}
	where := "within reach"
	if !f.inReach(p.point) {
		where = fmt.Sprintf("%d m %s", max(1, int(math.Round(f.anchor().dist(p.point)))), compassDirection(f.anchor(), p.point))
	}
	return name + " · " + where
}

func (f *fieldSession) campPouchPosition() point {
	camp := f.rules.Spawn
	best, clearance := camp, -1.
	heading := math.Atan2(f.Facing.Z, f.Facing.X)
	for _, radius := range []float64{2.25, 1.2} {
		for i := range 16 {
			angle := heading + float64(i*7)*math.Pi/8
			slot := camp.add(point{math.Cos(angle), math.Sin(angle)}.mul(radius))
			if !f.canLootFrom(camp, slot) {
				continue
			}
			gap := radius
			for _, drop := range f.Drops {
				gap = min(gap, slot.dist(drop.point))
			}
			if gap > clearance {
				best, clearance = slot, gap
			}
			if gap >= 1.5 && along(f.Facing, slot.sub(camp)) >= -.1 {
				return slot
			}
		}
	}
	return best
}

func (f *fieldSession) leaveContract(won bool) {
	f.finishContract(won, false)
}

func (f *fieldSession) finishContract(won, alternative bool) {
	c := f.Contract
	if c == nil {
		return
	}
	d := f.contract(c.ID)
	_, gold, quality := f.contractReward(d, c.Tier)
	enemies := f.contractEnemies()
	for i := range f.Drops {
		p := &f.Drops[i]
		if won && p.fromContract(enemies) {
			p.point = f.campPouchPosition()
		}
		p.ContractDrop = false
	}
	for i, e := range enemies {
		*e = c.Backup[i]
	}
	f.Contract = nil
	f.resumeCompanyHunts()
	f.meeting = questMeeting{}
	f.resetActions()
	f.warp(f.rules.Spawn)
	if !won {
		f.Progress.Message = "Contract ended • Back at camp."
		return
	}
	pair := f.contractRelics(d, c.Tier)
	choice := pair[0]
	if alternative {
		choice = pair[1]
	}
	f.questItem("contract:"+d.ID, 1)
	if c.Tier == reliefTier && f.Marks["relief:"+d.ID] == 0 {
		f.questItem("relief:"+d.ID, 1)
	}
	xp, training := f.awardQuestXP(contractLevel(c.Tier), contractBaseXP(c.Tier))
	f.Gold += gold
	f.Marks["relic:"+d.ID] = choice.route
	relic := f.heroRewardAt(d.ID, choice.base, quality, choice.level)
	reward := relic.Name
	if supplies := f.contractSupplies(d.ID); len(supplies) > 0 {
		for _, supply := range supplies {
			f.give(supply.item, supply.count)
		}
		reward += " • " + f.supplyNames(supplies)
	}
	receipt := f.receipt(d.Name, xp, gold, reward, training)
	receipt.GearID, receipt.GearHeroID = relic.ID, d.ID
	f.Progress.Message = fmt.Sprintf("%s • +%d XP • +%d gold • %s", d.Name, xp, gold, reward)
}
func (f *fieldSession) nextContractStage() {
	c := f.Contract
	c.Wave = 0
	c.AnsweredUntil = 0
	c.Channel = 0
	c.Delay = 0
	if c.Index+1 >= len(f.contract(c.ID).Stages) {
		c.Ready = true
	} else {
		c.Index++
	}
	f.Progress.Message = f.contractStage().Objective
	f.dirty = true
}

func (f *fieldSession) contractCard() *councilCard {
	c := f.Contract
	if c == nil || !c.Ready || f.meeting.contract != c.ID || f.inBattle() || !f.near(f.contractGoal()) {
		return nil
	}
	d := f.contract(c.ID)
	xp, gold, quality := f.contractReward(d, c.Tier)
	hero := f.hero(c.ID)
	kit := f.rewardLoadout(hero)
	count := len(d.Stages)
	details := &errandDetails{Status: "ready", Level: contractLevel(c.Tier), Count: count, Goal: count, XP: xp, Gold: gold}
	details.Training = f.questTraining(details.Level, contractBaseXP(c.Tier))
	pair := f.contractRelics(d, c.Tier)
	for _, offer := range pair {
		prize := f.heroPrize(c.ID, offer.base)
		piece := f.fittedFor(f.gearAtSerial(prize.ID, quality, quality, offer.level, f.Serial+1), hero)
		choice := f.gearChoice(piece.Slot, piece, hero, &kit)
		if pair[0].level != details.Level {
			fit := fmt.Sprintf("Needs Lv %d", piece.Minimum)
			if offer.level == pair[0].level {
				fit = "Fitted now"
			}
			choice.Summary = fmt.Sprintf("%s Lv %d · %s · %s · %s", hero.Name, pair[0].level, fit, piece.Rarity, f.slotLabel(piece.Slot))
		}
		route := d.route(f.nextContractTier(c.Tier), offer.route)
		choice.NextHunt = route.Objective
		details.Choices = append(details.Choices, choice)
	}
	details.Bonus = f.supplyNames(f.contractSupplies(c.ID))
	story := f.story(c.ID)
	thanks := d.visit(c.Tier).Thanks
	if f.fellowGift(c.ID) != "" {
		thanks += "\n" + story.Fellow.Paths[f.Fellows[c.ID].Path].Dispatch
	}
	question := "Choose a relic to set your next hunt."
	if c.Tier < f.nextContractTier(c.Tier) {
		question += fmt.Sprintf(" Next contract · Lv %d", contractLevel(c.Tier+1))
	}
	notice := ""
	if drop, hasAsh := f.contractPouch(); drop != nil {
		notice = "Your unclaimed loot will be waiting at camp."
		if hasAsh {
			ash := f.economy.Hunts.Ash
			notice = "Open the glowing pouch at camp for " + ash.Name + "."
			for _, r := range f.economy.Recipes {
				if r.Quarry != "" && r.Needs[ash.ID] > 0 {
					notice += fmt.Sprintf("\nRare hunts at %s · %s %d\n%s", r.StationName, r.Profession, r.Level, r.Ingredients)
					break
				}
			}
		}
	}
	if notice != "" {
		question += "\n" + notice
	}
	return &councilCard{HeroID: c.ID, Quest: d.Name, Name: story.Resident, Clue: thanks, Question: question, Errand: details, Replies: []answer{{ID: "contract:claim", Label: "Claim & return to camp"}, {ID: "contract:alternative", Label: "Claim & return to camp"}}}
}

func (f *fieldSession) contractSite(s fieldSite) bool {
	if f.Contract == nil {
		return false
	}
	if d := f.story(f.Contract.ID); s.ID == d.stepID(-2) {
		if f.Contract.Ready && f.near(s) {
			f.meeting = questMeeting{contract: f.Contract.ID}
			f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
		} else {
			f.Progress.Message = d.Resident + " • " + d.Greeting
		}
		return true
	}
	if s.ID == f.story(f.Contract.ID).stepID(-1) {
		if f.Contract.Ready {
			f.Progress.Message = f.contractReturnHint()
			return true
		}
		f.reviewContractExit()
		return true
	}
	stage := f.contractStage()
	if f.Contract.Delay > 0 || f.Contract.Channel > 0 {
		return true
	}
	if s.ID != f.contractGoal().ID || f.Contract.Wave > 0 {
		f.Progress.Message = stage.Objective
		return true
	}
	if stage.Seconds > 0 {
		f.Contract.Channel = stage.Seconds
		f.Progress.Message = stage.Objective
	} else if stage.Elite != "" {
		f.Contract.Delay = reinforcementDelay
		f.Progress.Message = "Form up • Hold your ground or move to reposition."
	} else {
		f.spawnWave()
	}
	f.dirty = true
	return true
}
func contractLevel(tier int) int {
	if tier == reliefTier {
		return 15
	}
	return 4 + 2*tier
}
func contractBaseXP(tier int) int { return 24 + 12*tier }

func (f *fieldSession) wavePosition(wave, slot int) point {
	origin := f.contractGoal().point
	offset := point{1.6, float64(2*slot-1) * 1.6}
	c := f.Contract
	if wave > 1 && c.Tier > 1 {
		routes := f.contract(c.ID).visit(c.Tier).Reinforcements
		if wave-2 < len(routes) && slot < len(routes[wave-2]) {
			offset = routes[wave-2][slot]
		}
	}
	pos, _ := f.mesh.project(origin.add(offset))
	return pos
}

func (f *fieldSession) waveEntries() []point {
	if f.Contract == nil || f.Contract.Delay <= 0 || f.ReturningGrace > 0 || f.departed() {
		return nil
	}
	wave := f.Contract.Wave + 1
	entries := []point{f.wavePosition(wave, 0)}
	if f.contractStage().Partner != "" {
		entries = append(entries, f.wavePosition(wave, 1))
	}
	return entries
}

func (c *contractRun) carrierSlot() int {
	if c.Route == 2 {
		return 0
	}
	return 1
}

func (f *fieldSession) spawnWave() {
	c := f.Contract
	c.Wave++
	c.Delay = 0
	stage := f.contractStage()
	for i, e := range f.contractEnemies() {
		kind := []string{stage.Kind, stage.Partner}[i]
		if kind == "" {
			continue
		}
		spec := f.rules.Foes[kind]
		level := contractLevel(c.Tier)
		hp := spec.HP + 50 + level*11 + 25*(c.Tier-1)
		name := spec.Name
		if stage.Elite != "" {
			hp = 460 + 95*level + 140*(c.Tier-1)
			name = stage.Elite
		} else if local := f.contract(c.ID).PatrolNames[kind]; local != "" {
			name = local
		}
		pos := f.wavePosition(c.Wave, i)
		if e.LootID != "" {
			for j := range f.Drops {
				if f.Drops[j].ID == e.LootID {
					f.Drops[j].ContractDrop = true
					break
				}
			}
		}
		if stage.carrier && i == c.carrierSlot() {
			name = "Carrier · " + name
		}
		*e = foeState{fieldEnemy: fieldEnemy{ID: e.ID, point: pos, Kind: kind, Name: name, Livery: stage.Livery, Level: level, HP: hp, MaxHP: hp, Aggro: 7, Status: "Pursuing"}, Chasing: true, Timer: 1.2 + float64(i)*.6}
		if i == 0 {
			f.Target = e.ID
		}
	}
	f.Progress.Message = stage.Objective
	if stage.Elite == "" {
		f.tempestOpening()
	}
	f.dirty = true
}
func (f *fieldSession) contractKill(e *foeState) {
	e.Respawn = 0
	enemies := f.contractEnemies()
	if run := f.Contract; f.contractStage().carrier && enemies[run.carrierSlot()] == e && enemies[1-run.carrierSlot()].HP > 0 && e.LootID == "" {
		food := f.contract(run.ID).visit(run.Tier).Provision
		e.LootID = f.enemyDrop(lootPile{point: e.point, Name: e.Name, Items: []fieldItem{f.lootMaterial(food, 1)}})
	}
	for _, foe := range enemies {
		if foe.HP > 0 {
			return
		}
	}
	c := f.Contract
	if c.Wave < max(1, f.contractStage().Waves) {
		c.Delay = reinforcementDelay
		f.Progress.Message = "Reinforcements approaching!"
	} else {
		f.nextContractStage()
	}
	f.dirty = true
}
func (f *fieldSession) contractTick(dt float64) {
	c := f.Contract
	if c == nil || c.Ready || f.ReturningGrace > 0 || f.departed() {
		return
	}
	if c.Delay > 0 {
		c.Delay -= dt
		if c.Delay <= 0 {
			f.spawnWave()
		}
	} else if c.Channel > 0 {
		if !f.near(f.contractGoal()) || f.direction != (point{}) || len(f.path) > 0 || f.Casting.Remaining > 0 {
			c.Channel = 0
			f.Progress.Message = "Interrupted • Try again."
			return
		}
		c.Channel -= dt
		if c.Channel <= 0 {
			f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: f.contractGoal().ID, Kind: "gather"})
			f.nextContractStage()
		}
	}
}
func (s contractSignal) benefit() string {
	switch s.Aid {
	case "mana":
		return fmt.Sprintf("+%g mana each", s.Amount)
	case "heal":
		return fmt.Sprintf("+%g HP each", s.Amount)
	default:
		return fmt.Sprintf("+%.1fs stun", s.Amount)
	}
}

func (s contractSignal) instruction() string {
	if s.Counter == "interrupt" {
		return "Interrupt"
	}
	return "All dodge"
}

func (f *fieldSession) guardianSignal(e *foeState, cast string) *contractSignal {
	c := f.Contract
	if c == nil || c.AnsweredUntil != 0 || c.Ready || c.Pledge == 0 || c.Tier != 1 || e == nil || e.HP <= 0 || !e.Chasing || !c.owns(e.ID) || f.contractStage().Elite == "" {
		return nil
	}
	s := f.contract(c.ID).signal(c.Pledge)
	if s == nil || cast != s.phases[s.Phase-1].Name {
		return nil
	}
	return s
}

func (f *fieldSession) answerGuardian(e *foeState, cast, counter string) {
	s := f.guardianSignal(e, cast)
	if s == nil || s.Counter != counter {
		return
	}
	applied := false
	if s.Aid == "stun" {
		e.Stun = max(0, e.Stun) + s.Amount
		e.Status = "Stunned"
		applied = true
	} else {
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				continue
			}
			if s.Aid == "mana" {
				before := f.Mana[i]
				f.Mana[i] = min(100, before+s.Amount)
				applied = applied || f.Mana[i] > before
			} else {
				heal := f.aid(&f.Progress, i, i, int(s.Amount))
				if heal.Amount != 0 {
					f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(i), Target: strconv.Itoa(i), Kind: "mend", Amount: heal.Amount, Passive: true})
					applied = true
				}
			}
		}
	}
	if applied {
		f.Contract.AnsweredUntil = f.Elapsed + 3
		f.dirty = true
	}
}

func (f *fieldSession) guardianWarning(d contractDef, tier int) string {
	phase := d.Guardian.Phases[1]
	brief := d.Guardian.Warning + " " + phase.Name + " • " + phase.Rebound
	if signal := d.signal(f.contractPledge(d.ID, tier)); signal != nil {
		brief += fmt.Sprintf("\n%s %s · +%.1fs", signal.Signal, signal.phases[signal.Phase-1].Name, signal.Seconds)
		brief += fmt.Sprintf("\n%s · %s for %s once", signal.Ally, signal.instruction(), signal.benefit())
	}
	if contractLevel(tier) < f.rules.Resonance.Level {
		return brief
	}
	return brief + " Spread out. Two heroes in the circle trigger " + f.rules.Resonance.Name + " even if guarded."
}

func (f *fieldSession) campContract(cards []contractCard) string {
	if f.Progress.Size != 3 || !f.canSwap() {
		return ""
	}
	level := f.activeLevel()
	var best contractCard
	for _, card := range cards {
		if card.Booked {
			return card.ID
		}
		if !card.Available || card.Clears >= card.Tier || card.Level > level || level-card.Level > 2 {
			continue
		}
		if card.Level > best.Level || card.Level == best.Level && best.Bring != "" && card.Bring == "" {
			best = card
		}
	}
	return best.ID
}

func (f *fieldSession) contractFrame(v *fieldFrame) {
	v.Contracts = []contractCard{}
	booked := f.bookedContract()
	c := f.Contract
	if c != nil {
		v.ContractID = c.ID
		d := f.contract(c.ID)
		if c.AnsweredUntil > f.Elapsed {
			if signal := d.signal(c.Pledge); signal != nil {
				result := signal.benefit()
				if signal.Aid == "mana" {
					result = "Mana restored"
				}
				if signal.Aid == "heal" {
					result = "Party healed"
				}
				v.AllyCue = signal.Ally + " · " + result
				v.AllyAnswered = true
			}
		} else if e := f.foe(f.Target); e != nil && e.Remaining > 0 {
			if signal := f.guardianSignal(e, e.Cast); signal != nil && (signal.Counter != "dodge" || e.Marked != 0) {
				v.AllyCue = signal.instruction() + " · " + signal.benefit()
			}
		}
		if c.Index == 0 {
			v.Arrival = d.visit(c.Tier).Description
		}
		stage := f.contractStage()
		goal := f.contractGoal()
		if !c.Ready && f.helpedStage(c.ID, d.Stages[c.Index]) {
			f.envoy(f.story(d.ID), v, goal)
		}
		progress := fmt.Sprintf("%d / %d", c.Index, len(d.Stages))
		if stage.Waves > 1 && c.Wave > 0 {
			progress += fmt.Sprintf(" • Wave %d/%d", c.Wave, stage.Waves)
		}
		if entries := f.waveEntries(); len(entries) > 0 {
			name := stage.Elite
			if c.Wave > 0 {
				name = fmt.Sprintf("Wave %d of %d", c.Wave+1, stage.Waves)
			}
			v.Reinforcements = &incomingWave{
				fieldCast: fieldCast{Cast: name, Remaining: c.Delay, Duration: reinforcementDelay},
				Entries:   entries,
			}
		}
		v.Story = storyCard{Wave: f.waveProgress(stage), Level: contractLevel(c.Tier), ID: d.ID, Name: d.Name, Description: d.briefing(c.Tier, c.Route, stage.Objective) + f.accordRecall(d.ID) + " " + f.guardianWarning(d, c.Tier), Objective: stage.Objective, Label: "Track objective", Action: "use:" + goal.ID, Progress: progress}
		v.Objective = stage.Objective
		if c.Ready {
			v.Story.Description = "Choose a relic to set the patrol for your next hunt."
			if hint := f.pouchHint(); hint != "" {
				v.Story.Description += "\n" + hint + ". Your unclaimed pouches travel to camp with the relic."
			}
			v.Story.Progress = fmt.Sprintf("%d / %d", len(d.Stages), len(d.Stages))
		}
		if stage.Elite != "" {
			v.Story.Description = f.guardianWarning(d, c.Tier)
		}
		if f.tempestActive() && c.Tier >= f.rules.Tempest.Opening.Tier && stage.Kind != "" && stage.Elite == "" {
			v.Story.Description = f.rules.Tempest.Opening.Warning + " " + v.Story.Description
		}
		if c.Channel > 0 {
			v.fieldCast = fieldCast{stage.Objective, c.Channel, stage.Seconds}
			v.Gathering = goal.ID
		}
	}
	for _, d := range f.contractBook {
		clears := f.Marks["contract:"+d.ID]
		tier := f.contractTier(d.ID)
		xp, gold, quality := f.contractReward(d, tier)
		pair := f.contractRelics(d, tier)
		name := f.economy.Rarities[quality] + " " + f.heroPrize(d.ID, pair[0].base).Name + " or " + f.heroPrize(d.ID, pair[1].base).Name
		if pair[0].level != contractLevel(tier) {
			name += fmt.Sprintf(" · First fitted to %s Lv %d", f.hero(d.ID).Name, pair[0].level)
		}
		if names := f.supplyNames(f.contractSupplies(d.ID)); names != "" {
			name += " • " + names
			if v.ContractID == d.ID {
				v.Story.ContractBonus = names
			}
		}
		objective := "Start at camp with a full party."
		if !f.completedOrigin(d.ID) {
			objective = "Finish " + f.hero(d.ID).Name + "’s story."
		}
		available := (booked == "" || booked == d.ID) && f.contractReady(d)
		if available {
			objective = f.resolveStage(d, f.planContract(d)).Objective
			if booked == d.ID {
				if reason := f.departureBlock(); reason != "" {
					objective = reason
					available = false
				}
			}
		} else if booked == d.ID {
			objective = "Accepted. Bring three heroes to camp to depart."
		} else if booked != "" && f.contractReady(d) {
			objective = "Finish or cancel " + f.contract(booked).Name + " first."
		}
		if v.ContractID == d.ID {
			objective = v.Objective
		}
		route := f.Marks["relic:"+d.ID]
		if c != nil && c.ID == d.ID {
			route = c.Route
		}
		description := d.briefing(tier, route, objective) + f.accordRecall(d.ID) + "\n" + f.guardianWarning(d, tier)
		if available && booked == d.ID {
			objective = "Ready to depart · " + objective
		}
		if f.tempestActive() && tier >= f.rules.Tempest.Opening.Tier {
			description = f.rules.Tempest.Opening.Warning + " " + description
		}
		bring := ""
		if available {
			bring = f.contractReplacement(d)
		}
		v.Contracts = append(v.Contracts, contractCard{Bring: bring, ID: d.ID, Name: d.Name, Description: description, Objective: objective, Reward: fmt.Sprintf("Lv %d · %d XP • %d gold • %s", contractLevel(tier), xp, gold, name), Bonus: f.contractBonus(d.ID, tier), Level: contractLevel(tier), Tier: tier, Clears: clears, Booked: booked == d.ID, Available: available, Active: v.ContractID == d.ID})
	}
	v.CampContract = f.campContract(v.Contracts)
}
