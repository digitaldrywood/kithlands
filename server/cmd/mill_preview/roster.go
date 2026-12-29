package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type storyCheckpoint struct {
	Story     string `json:"story,omitempty"`
	Progress  string `json:"progress"`
	Recap     string `json:"recap"`
	Objective string `json:"objective,omitempty"`
}

type swapPreview struct {
	Blocked string `json:"blocked,omitempty"`
	Slot    int    `json:"slot"`
	MaxHP   int    `json:"max_hp"`
	Power   int    `json:"power"`
	Armor   int    `json:"armor"`
	Worn    int    `json:"worn"`
	Orders  string `json:"orders"`
}

type bondOffer struct {
	Name    string `json:"name"`
	Level   int    `json:"level"`
	Speaker string `json:"speaker"`
}

type fieldHero struct {
	BondOffer     *bondOffer             `json:"bond_offer,omitempty"`
	ReserveStatus string                 `json:"reserve_status,omitempty"`
	JoinPreview   *classLineup           `json:"join_preview,omitempty"`
	OpenClass     string                 `json:"open_class,omitempty"`
	Swap          *swapPreview           `json:"swap,omitempty"`
	ClassPreviews map[string]classLineup `json:"class_previews,omitempty"`
	Checkpoint    *storyCheckpoint       `json:"checkpoint,omitempty"`
	Primaries     []string               `json:"primaries"`
	restedView
	ClassGuide
	Hunt           *huntPreview    `json:"hunt,omitempty"`
	GuideOffer     *journalEntry   `json:"guide_offer,omitempty"`
	PendingGuide   *journalEntry   `json:"pending_guide,omitempty"`
	PendingErrand  *journalEntry   `json:"pending_errand,omitempty"`
	PendingSide    []journalEntry  `json:"pending_side,omitempty"`
	PendingWatch   *journalEntry   `json:"pending_watch,omitempty"`
	VisitOpen      bool            `json:"visit_open,omitempty"`
	StoryTitle     string          `json:"story_title,omitempty"`
	History        []storyNote     `json:"history,omitempty"`
	Locker         *personalLocker `json:"locker,omitempty"`
	StarterArmor   string          `json:"starter_armor"`
	StarterProp    string          `json:"starter_prop"`
	LineagePreview *fieldSkill     `json:"lineage_preview,omitempty"`

	ArmorType    string       `json:"armor_type"`
	Paths        []string     `json:"paths,omitempty"`
	Classes      []classCard  `json:"classes"`
	ClassID      string       `json:"class_id"`
	LineageID    string       `json:"lineage_id,omitempty"`
	LineageSkill string       `json:"lineage_skill"`
	StoryLevel   int          `json:"story_level"`
	LineageLevel int          `json:"lineage_level"`
	Passive      fieldPassive `json:"passive"`
	masteryView
	Ancestry    string `json:"ancestry"`
	Homeland    string `json:"homeland"`
	Culture     string `json:"culture"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Class       string `json:"class"`
	Role        string `json:"role"`
	Title       string `json:"title"`
	Trait       string `json:"trait"`
	Signature   string `json:"signature"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
	Active      bool   `json:"active"`
	AtCamp      bool   `json:"at_camp,omitempty"`
}
type homeTeam struct {
	Lineup    [3]string
	Leader    int
	HP        [3]int
	Mana      [3]float64
	Cooldowns map[string]float64
}
type reserveVitals struct {
	HP   int
	Mana float64
}

type fieldRoster struct {
	ReserveVitals   map[string]reserveVitals           `json:"reserve_vitals,omitempty"`
	CareerOrders    map[string]map[string]careerOrders `json:"career_orders,omitempty"`
	Styles          map[string]heroStyle               `json:"styles,omitempty"`
	FounderLook     string                             `json:"founder_look,omitempty"`
	FounderHeadwear string                             `json:"founder_headwear,omitempty"`
	Founder         string                             `json:"founder,omitempty"`
	FounderName     string                             `json:"founder_name,omitempty"`
	ClassChoices    map[string]string                  `json:"class_choices,omitempty"`
	Lineup          [3]string
	Unlocked        map[string]bool
	Home            *homeTeam
}

func (f *fieldSession) initRoster(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_headwear.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.headwear); err != nil {
		return err
	}
	b, err = os.ReadFile(filepath.Join(dir, "field_appearance.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.appearanceOptions); err != nil {
		return err
	}
	if len(f.appearanceOptions) != 6 {
		return errors.New("incomplete appearance palette")
	}
	for _, o := range f.appearanceOptions {
		if o.Label == "" || len(o.Choices) == 0 || len(o.Choices) > 10 {
			return errors.New("invalid appearance options")
		}
	}
	seenLooks := map[string]bool{}
	for _, o := range f.headwear {
		if o.ID == "" || o.Name == "" || seenLooks[o.ID] {
			return errors.New("invalid headwear option")
		}
		seenLooks[o.ID] = true
	}
	b, err = os.ReadFile(filepath.Join(dir, "field_roster.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.heroes); err != nil {
		return err
	}
	if len(f.heroes) < 3 {
		return errors.New("missing starting party")
	}
	unique := map[string]bool{}
	for i, h := range f.heroes {
		if h.ID == "" || unique[h.ID] || f.data.ClassByID(h.Class) == nil || f.roleOrder(h.Role) < 0 || h.Signature == "" {
			return fmt.Errorf("invalid hero %q", h.ID)
		}
		if i < 3 && h.Role != f.Company[i].Role {
			return fmt.Errorf("unexpected default role %q", h.Role)
		}
		unique[h.ID] = true
	}
	if err := f.initClasses(dir); err != nil {
		return err
	}
	return f.initTalents(dir)
}
func (f *fieldSession) hero(id string) fieldHero {
	for _, h := range f.heroes {
		if h.ID == id {
			if id == f.Founder && f.FounderName != "" {
				h.Name = f.FounderName
			}
			return f.specialize(h, f.ClassChoices[id])
		}
	}
	return fieldHero{}
}
func (f *fieldSession) roleOrder(role string) int {
	for i, h := range f.heroes[:3] {
		if h.Role == role {
			return i
		}
	}
	return -1
}
func (f *fieldSession) roleIndex(role int) int {
	for i, c := range f.Company[:f.Progress.Size] {
		if c.Role == f.heroes[role].Role {
			return i
		}
	}
	return -1
}

// Old saves implicitly selected the first hero for each recruited role.
func (f *fieldSession) loadRoster(r *fieldRoster, n int) error {
	if n < 1 || n > 3 {
		return errors.New("invalid party size")
	}
	if err := f.validateChoices(r.ClassChoices); err != nil {
		return err
	}
	if r.Founder != "" && (!r.Unlocked[r.Founder] || f.hero(r.Founder).ID == "" || r.Lineup[0] == "") || !validFounderName(r.FounderName) || !f.validHeadwear(r.FounderHeadwear) || !f.validLook(r.FounderLook) {
		return errors.New("invalid founder")
	}
	f.Founder, f.FounderName = r.Founder, r.FounderName
	f.FounderHeadwear = r.FounderHeadwear
	f.FounderLook = r.FounderLook
	for id, style := range r.Styles {
		if id == r.Founder || f.hero(id).ID == "" || !f.validLook(style.Look) || !f.validHeadwear(style.Hat) {
			return errors.New("invalid companion appearance")
		}
	}
	f.Styles = r.Styles
	f.ClassChoices = r.ClassChoices
	if r.Unlocked == nil {
		r.Unlocked = map[string]bool{}
	}
	if r.Lineup[0] == "" {
		for i := range n {
			h := f.heroes[i]
			r.Lineup[i] = h.ID
			r.Unlocked[h.ID] = true
		}
	}
	seen := map[string]bool{}
	for i, id := range r.Lineup[:n] {
		h := f.hero(id)
		if h.ID == "" || seen[h.Role] {
			return fmt.Errorf("invalid lineup member %q", id)
		}
		f.Company[i].Class = h.Class
		f.Company[i].Name = h.Name
		f.Company[i].Role = h.Role
		seen[h.Role] = true
	}
	return nil
}
func (f *fieldSession) unlocked(id string) bool { return f.Unlocked[id] }
func (f *fieldSession) soloID() string {
	if f.Home != nil {
		return f.Lineup[0]
	}
	return ""
}

// A support character can join before a damage dealer. Preserve the
// existing member's stats and identity as slots are inserted or shifted.
func (f *fieldSession) unlock(id string) {
	h := f.hero(id)
	if h.ID == "" {
		return
	}
	f.Unlocked[id] = true
	f.dirty = true
	if f.Home != nil || f.Progress.Size >= 3 {
		return
	}
	role := f.roleOrder(h.Role)
	if f.roleIndex(role) >= 0 {
		return
	}
	delete(f.Cooldowns, duetWindow)
	automatic := f.allAutomatic()
	pos := f.Progress.Size
	p := f.anchor()
	for pos > 0 && f.roleOrder(f.Company[pos-1].Role) > role {
		f.Lineup[pos] = f.Lineup[pos-1]
		f.Progress.HP[pos] = f.Progress.HP[pos-1]
		f.Mana[pos] = f.Mana[pos-1]
		f.Attack[pos] = f.Attack[pos-1]
		f.decisions[pos] = f.decisions[pos-1]
		f.Members[pos] = f.Members[pos-1]
		pos--
	}
	if f.Leader >= pos {
		f.Leader++
	}
	f.Progress.Size++
	f.Lineup[pos] = id
	_ = f.loadRoster(&f.fieldRoster, f.Progress.Size)
	if automatic {
		f.defaultAuto(pos)
	}
	f.stowArmor()
	f.joinHero(pos)
	f.Members[pos] = p
}
func (f *fieldSession) companionCasting() bool {
	for _, cast := range f.Support {
		if cast.Remaining > 0 {
			return true
		}
	}
	return false
}

func (f *fieldSession) canSwap() bool {
	if f.Home != nil || f.Visiting != "" || f.Contract != nil || f.Casting.Remaining > 0 || f.companionCasting() {
		return false
	}
	for _, e := range f.Foes {
		if e.Chasing {
			return false
		}
	}
	for _, s := range f.world.Sites {
		if (s.Kind == "rest" || s.Kind == "recruit") && f.anchor().dist(s.point) <= 4 && f.mesh.clear(f.anchor(), s.point) {
			return true
		}
	}
	return false
}
func (f *fieldSession) swapBlock(slot int) string {
	if f.Progress.HP[slot] == 0 {
		return "Help " + f.Company[slot].Name + " up or rest before replacing them."
	}
	return ""
}

func (f *fieldSession) previewSwap(hero fieldHero) *swapPreview {
	slot := f.roleIndex(f.roleOrder(hero.Role))
	if slot < 0 || f.Lineup[slot] == hero.ID {
		return nil
	}
	team := f.Lineup
	team[slot] = hero.ID
	g := *f.game
	g.Company = slices.Clone(g.Company)
	g.Company[slot].Class = hero.Class
	g.Company[slot].Name = hero.Name
	member := g.memberWithArmor(f.statsFor(f.Progress, team, f.Masteries), slot, f.rules.StarterDefense[hero.StarterArmor])
	kit := f.rewardLoadout(hero)
	power, armor, _, _, _ := f.heroBonuses(hero.ID, kit)
	orders := f.ordersFor(hero.ID, hero.Role).Switch
	if f.unconfigured(hero.ID) && f.allAutomatic() {
		orders = "auto"
	}
	return &swapPreview{Blocked: f.swapBlock(slot), Slot: slot, MaxHP: member.MaxHP, Power: power + member.WeaponPower, Armor: armor + member.ArmorAbsorb, Worn: len(kit.worn), Orders: orders}
}

func (f *fieldSession) benchHero(slot int) {
	id := f.Lineup[slot]
	hp, mana := f.Progress.HP[slot], f.Mana[slot]
	if hp >= f.member(f.Progress, slot).MaxHP && mana >= 100 {
		delete(f.ReserveVitals, id)
		return
	}
	if f.ReserveVitals == nil {
		f.ReserveVitals = make(map[string]reserveVitals)
	}
	f.ReserveVitals[id] = reserveVitals{hp, mana}
}

func (f *fieldSession) joinHero(slot int) {
	f.alignAncestry()
	f.Attack[slot] = 0
	f.decisions[slot] = ""
	id := f.Lineup[slot]
	for _, q := range f.memories {
		if q.Companion == id && f.memoryActive(q) {
			f.resumeHunt(q)
		}
	}
	maxHP := f.member(f.Progress, slot).MaxHP
	f.Progress.HP[slot], f.Mana[slot] = maxHP, 100
	if v, ok := f.ReserveVitals[id]; ok {
		f.Progress.HP[slot], f.Mana[slot] = min(v.HP, maxHP), v.Mana
		delete(f.ReserveVitals, id)
	}
}

func (f *fieldSession) swap(id string) {
	if !f.canSwap() {
		f.Progress.Message = "Return to camp to change the company."
		return
	}
	h := f.hero(id)
	if h.ID == "" || !f.unlocked(id) {
		f.Progress.Message = "Complete this hero’s story first."
		return
	}
	i := f.roleIndex(f.roleOrder(h.Role))
	if i >= 0 && f.Lineup[i] == id {
		return
	}
	if i < 0 {
		f.addCompanion(id)
		return
	}
	if reason := f.swapBlock(i); reason != "" {
		f.Progress.Message = reason
		return
	}
	automatic := f.allAutomatic()
	f.benchHero(i)
	if i == f.roleIndex(healer) {
		f.clearIntercede()
	}
	delete(f.posts, f.Lineup[i])
	f.Lineup[i] = id
	_ = f.loadRoster(&f.fieldRoster, f.Progress.Size)
	if automatic {
		f.defaultAuto(i)
	}
	f.stowArmor()
	f.joinHero(i)
	f.Progress.Message = h.Name + " • " + h.Title
	f.dirty = true
}
func (f *fieldSession) resetActions() {
	f.cancelHelp()
	delete(f.Cooldowns, duetWindow)
	f.rider = ""
	f.clearRhythms()
	f.clearIntercede()
	f.posts = nil
	f.Support = [3]supportCast{}
	f.Casting = fieldCast{}
	f.CastID = ""
	f.CastTarget = ""
	f.Attack = [3]float64{}
	f.Shield = 0
	f.Pool = emberPool{}
	f.Tide = nil
	f.Dusk = nil
	f.Haste = 0
	delete(f.Cooldowns, "quickstep")
	delete(f.Cooldowns, roadSong)
	delete(f.Cooldowns, cutGlass)
	for _, id := range f.Lineup {
		delete(f.Cooldowns, greenKey+id)
	}
	f.Target = ""
	f.pending = ""
	f.engaging = ""
	f.gathering = ""
	f.path = nil
	f.dirty = true
}
func (f *fieldSession) beginSolo(id string) bool {
	if f.Home != nil || f.hero(id).ID == "" {
		return false
	}
	for _, e := range f.Foes {
		if e.Chasing {
			return false
		}
	}
	// A quick replay should not wait on the previous run's respawn timers.
	d := f.story(id)
	for j := range d.Steps {
		if f.Chapters[id] > j && f.Chapters[id] < len(d.Steps) {
			continue
		}
		step := d.stepID(j)
		for i := range f.Foes {
			e := &f.Foes[i]
			if e.ID == step && e.HP == 0 {
				e.disengage()
				e.point = f.world.Patrols[i].point
				e.Respawn = 0
				e.Returning = false
			}
		}
	}
	if !f.unlocked(id) {
		f.Initiate = id
	}
	f.Home = &homeTeam{f.Lineup, f.Leader, f.Progress.HP, f.Mana, f.Cooldowns}
	f.Lineup = [3]string{id}
	f.Progress.Size = 1
	f.Leader = 0
	_ = f.loadRoster(&f.fieldRoster, 1)
	f.stowArmor()
	f.Progress.HP = [3]int{f.member(f.Progress, 0).MaxHP}
	f.Mana = [3]float64{100}
	f.Cooldowns = map[string]float64{}
	f.resetActions()
	return true
}
func (f *fieldSession) endSolo() {
	if f.Home == nil {
		return
	}
	if r, path := f.activeFellow(); r != nil {
		r.returnParcel(path)
	}
	team := f.Home
	f.Initiate = ""
	f.Home = nil
	f.Lineup = team.Lineup
	f.Progress.Size = 0
	for _, id := range f.Lineup {
		if id != "" {
			f.Progress.Size++
		}
	}
	_ = f.loadRoster(&f.fieldRoster, f.Progress.Size)
	f.stowArmor()
	f.Progress.HP = team.HP
	f.Mana = team.Mana
	f.Leader = team.Leader
	f.Cooldowns = team.Cooldowns
	f.resumeCompanyHunts()
	f.resetActions()
}

func (f *fieldSession) finishSolo(id string) {
	f.endSolo()
	if !f.unlocked(id) {
		f.addCompanion(id)
	}
}

func (f *fieldSession) addCompanion(id string) {
	solo := f.Progress.Size == 1
	f.unlock(id)
	if solo && f.Progress.Size == 2 {
		for i := range f.Progress.Size {
			f.defaultAuto(i)
		}
	}
}

func (f *fieldSession) storyCheckpoint(id string) *storyCheckpoint {
	step := f.Chapters[id]
	if id == f.soloID() || step <= 0 {
		return nil
	}
	d := f.story(id)
	if step >= len(d.Steps) {
		return nil
	}
	notes := f.storyNotes(d, step)
	checkpoint := &storyCheckpoint{
		Story:     d.chapterTitle(step),
		Progress:  fmt.Sprintf("%d / %d", step, len(d.Steps)),
		Recap:     notes[len(notes)-1].Text,
		Objective: d.Steps[step][1],
	}
	if d.preparing(&f.expedition) {
		checkpoint.Recap = d.Chronicle.Accord.rescueBrief()
		checkpoint.Objective = d.Chronicle.Accord.Offer
	} else if target, ok := f.vowTarget(d); ok {
		checkpoint.Story = f.vow(d).Title
		checkpoint.Objective = target.Action
		checkpoint.Progress = f.vowProgress(d)
		checkpoint.Recap = f.vowBrief(d, checkpoint.Recap)
	}
	if reminder := f.trialReminder(d); reminder != "" {
		checkpoint.Recap = reminder + "\n" + checkpoint.Recap
	} else if _, speaker, kind := f.openDecision(d); kind == "pledge" {
		checkpoint.Recap = "Optional pledge · Return to " + speaker + " before finishing this task.\n" + checkpoint.Recap
	} else if kind == "approach" {
		checkpoint.Recap = "Trial or combat · Review your options at " + speaker + " before facing the guardian.\n" + checkpoint.Recap
	}
	return checkpoint
}

func (f *fieldSession) rosterFrame(v *fieldFrame) {
	v.CanSwap = f.canSwap()
	if v.CanSwap && f.Progress.Size < 3 {
		plan := f.recruitmentPlan()
		v.RecruitPick, v.RecruitClass = plan.hero, plan.class
	}
	v.RecruitGuide = v.CanSwap && !f.RecruitSeen && f.NewRecruit == "" && v.RecruitPick != "" &&
		f.Founder != "" && f.completedOrigin(f.Founder)
	v.Roster = slices.Clone(f.heroes)
	for i, h := range v.Roster {
		v.Roster[i] = f.hero(h.ID)
		lineage := f.rules.Ancestry[h.ID]
		v.Roster[i].LineageID = lineage.ID
		v.Roster[i].LineageSkill = lineage.Name
		v.Roster[i].LineageLevel = lineage.Unlock
		if v.Creating {
			v.Roster[i].LineagePreview = &lineage.fieldSkill
		}
		v.Roster[i].masteryView = f.masteryView(h.ID)
		v.Roster[i].Primaries = f.primaries(h.ID)
		v.Roster[i].restedView = f.restedView(h.ID)
		v.Roster[i].Active = slices.Contains(f.Lineup[:f.Progress.Size], h.ID)
		v.Roster[i].AtCamp = f.Home != nil && slices.Contains(f.Home.Lineup[:], h.ID)
		v.Roster[i].Available = f.unlocked(h.ID)
		if v.CanSwap && v.Roster[i].Available && !v.Roster[i].Active {
			v.Roster[i].Swap = f.previewSwap(v.Roster[i])
			for _, q := range f.memories {
				if q.Companion == h.ID && f.memoryUnlocked(q) && f.hostStatus(q) == "offer" {
					v.Roster[i].BondOffer = &bondOffer{Name: q.Name, Level: q.Level, Speaker: f.place(q.NPC).Name}
					break
				}
			}
			if vitals, ok := f.ReserveVitals[h.ID]; ok {
				hp := vitals.HP
				if plan := v.Roster[i].Swap; plan != nil {
					hp = min(hp, plan.MaxHP)
				}
				v.Roster[i].ReserveStatus = fmt.Sprintf("%d HP · %d MP", hp, int(vitals.Mana))
			}
			if v.Roster[i].Swap != nil && f.Progress.Size < 3 {
				choice := f.vacancyClass(v.Roster[i])
				v.Roster[i].OpenClass = choice.ID
				if choice.ID != "" {
					plan := classLineup{Leader: f.Lineup[f.Leader]}
					for _, member := range f.Lineup[:f.Progress.Size] {
						plan.Slots[f.roleOrder(f.hero(member).Role)] = member
					}
					plan.Slots[f.roleOrder(choice.Role)] = h.ID
					v.Roster[i].JoinPreview = &plan
				}
			}
		}
		if v.CanSwap && v.Roster[i].Available {
			v.Roster[i].ClassPreviews = f.classPreviews(v.Roster[i])
			if join := v.Roster[i].JoinPreview; join != nil {
				join.Stow = v.Roster[i].ClassPreviews[v.Roster[i].OpenClass].Stow
			}
		}
		v.Roster[i].VisitOpen = f.visitReady(h.ID)
		if v.Roster[i].VisitOpen {
			v.Roster[i].Hunt = f.huntPreview(h.ID)
		}
		if key := f.pendingErrandKey(h.ID); h.ID != f.errandID() && key != "" {
			d := f.story(h.ID)
			var row journalEntry
			if key == detourID(h.ID) {
				var local fieldFrame
				f.detourFrame(d, &local)
				row = local.Quests[0]
			} else {
				row = f.keepsakeEntry(d)
			}
			row.Local = false
			row.Region = h.Homeland
			row.Action = ""
			row.Label = h.Homeland
			if !v.Roster[i].VisitOpen {
				row.Action = "story:errand:" + h.ID
				row.Label = h.Name
			}
			v.Roster[i].PendingErrand = &row
		}
		// A paused recruitment resumes on personal XP. An active legacy
		// story can still use company level until it returns to camp.
		if v.Roster[i].Available || v.Roster[i].Active {
			v.Roster[i].StoryLevel = f.heroLevel(h.ID)
		} else {
			v.Roster[i].StoryLevel = f.recruitLevel(f.Masteries[h.ID].Training)
		}
		v.Roster[i].Checkpoint = f.storyCheckpoint(h.ID)
		v.Roster[i].PendingWatch = f.pendingWatch(h.ID)
		v.Roster[i].PendingSide = f.sideInvitations(h.ID)
		if row := f.pendingGuide(h.ID); row != nil && !row.Local {
			v.Roster[i].PendingGuide = row
		}
		if v.Roster[i].VisitOpen {
			d := f.story(h.ID)
			if h.ID != f.errandID() && f.Fellows[h.ID] == nil {
				guide := d.Fellow
				key := fellowID(h.ID, 0)
				v.Roster[i].GuideOffer = &journalEntry{
					ID: key, Name: guide.Title, Level: guide.Level, Offer: true,
					Objective: "Talk to " + guide.Name, Action: "story:visit:" + h.ID + ":" + key,
					Description: guide.Paths[0].Label + " or " + strings.ToLower(guide.Paths[1].Label) + "?",
				}
			}
			v.Roster[i].StoryTitle = d.Chronicle.Title
			v.Roster[i].Description = d.Chronicle.Title + "\n" + d.Steps[homecoming][2] + "\n\n" + v.Roster[i].Description
		}
		if f.Marks["kept:"+h.ID] > 0 {
			if vow := f.vow(f.story(h.ID)); vow != nil {
				v.Roster[i].Description += "\n\n" + vow.Title + " · " + vow.Outcome
			}
		}
	}
	if v.RecruitGuide && f.Progress.Size == 1 {
		v.RecruitOptions = f.recruitOptions(v.Roster)
	}
	gear := f.companyGear(f.Progress, f.Lineup[tank])
	for i := range v.Party {
		v.Party[i].Primaries = f.primaries(f.Lineup[i])
		v.Party[i].restedView = f.restedView(f.Lineup[i])
		v.Party[i].Tactic = f.tacticCard(i)
		v.Party[i].HeroID = f.Lineup[i]
		v.Party[i].Level = f.heroLevel(f.Lineup[i])
		if level := v.Party[i].Level; level >= 10 {
			v.Party[i].VeteranXP = f.Masteries[f.Lineup[i]].Training
			if level < len(f.rules.Levels) {
				v.Party[i].VeteranNext = f.rules.Levels[level]
			}
		}
		style := f.styleFor(f.Lineup[i])
		v.Party[i].Appearance, v.Party[i].Headwear = style.Look, style.Hat
		h := f.hero(f.Lineup[i])
		v.Party[i].ClassName = h.Title
		v.Party[i].StarterProp = h.StarterProp
		v.Party[i].StarterWeapon = f.regalia(h).Main
		if power, armor := gear.weaveBonus(i); armor > 0 {
			v.Party[i].Reinforcement = fmt.Sprintf("%s +%d  ·  +%d power, +%d armor", f.Craft, gear.Weave, power, armor)
		}
		v.Party[i].StarterArmor = h.StarterArmor
		v.Party[i].ArmorType = h.ArmorType
	}
}

// Skill bindings are stable across swaps. Resolve each role to its current
// party index so a healer can be the only adventurer or the second recruit.
func (f *fieldSession) ability(s fieldSkill) fieldSkill {
	hero := f.heroes[s.Owner]
	s.Role = hero.Role
	switch s.ID {
	case "retreat":
		hint := f.rules.Recall
		switch {
		case f.Contract != nil && f.Contract.Ready:
			s.Description = hint.Complete
		case f.Contract != nil && f.inBattle():
			s.Description = hint.Escape
		case f.Contract != nil:
			s.Description = hint.Contract
		case f.Rescue.Active:
			s.Description = hint.Rescue
		case f.soloID() != "" && f.Chapters[f.soloID()] > 0:
			s.Description = hint.Story
		}
		fallthrough
	case "potion":
		s.Owner = f.Leader
		return s
	case "guard", "interrupt":
		if s.ID == "guard" {
			s.AOE = f.signatures()
		}
		if f.Home != nil || (s.ID == "interrupt" && f.Progress.Size == 1) {
			s.Owner = 0
			return s
		}
	}
	i := f.roleIndex(s.Owner)
	if i < 0 {
		s.Owner = enemyID
	} else {
		s.Owner = i
		hero = f.hero(f.Lineup[i])
	}
	s = f.rankAbility(s, hero, i, f.activeLevel(), f.signatures())
	if d := f.stance(i, s.ID); d != nil {
		if d.Range > 0 {
			s.Range = d.Range
		}
		s.Name, s.Description, s.AOE = d.Name, d.Description, d.Class == "anchor" || d.Class == "song" || d.Skill == "mend"
		s.UpgradeName, s.UpgradeDescription = s.Name, s.Description
	}
	return s
}

func (f *fieldSession) rankAbility(s fieldSkill, hero fieldHero, i, level int, signature bool) fieldSkill {
	if basic, ok := f.openingSkill(s.ID, hero.Trait); ok {
		s.Name = hero.Signature
		if mod, ok := f.rules.Traits[hero.Trait]; ok {
			s.Icon = mod.Icon
		}
		s.Description = f.signatureDescription(hero.ClassID, hero.Trait, hero.Description, s.Description, i)
		s.UpgradeName, s.UpgradeDescription = s.Name, s.Description
		s.UpgradeLevel, s.UpgradeParty = f.rules.SignatureLevel, enemyID
		s.Upgraded = signature && i >= 0
		if !s.Upgraded {
			s.Basic = true
			s.Name, s.Description, s.Icon = basic.Name, basic.Description, basic.Icon
			if i >= 0 && level >= f.rules.ApprenticeLevel {
				rank := f.trainedRank(i)
				s.Name, s.Description = rank.Name, rank.Description
			} else if i >= 0 {
				rank := f.rules.Apprentice[hero.ClassID]
				s.NextRank = fmt.Sprintf("Lv %d · %s — %s", f.rules.ApprenticeLevel, rank.Name, rank.Description)
			}
			s.Cost, s.Cooldown, s.Duration = basic.Cost, basic.Cooldown, basic.Duration
		} else {
			if hero.ClassID != hero.Trait {
				s.Icon = hero.ClassID
			}
			switch hero.ClassID {
			case "anchor", "song", "oath", "cleave", "chain", "spring", "barrier", "bloom", "ward":
				s.AOE = true
			}
		}
	}
	return s
}

func (f *fieldSession) trainedRank(i int) apprenticeSkill {
	id := f.Lineup[i]
	rank := f.rules.Apprentice[f.hero(id).ClassID]
	n := f.lesson(id)
	switch n.Kind {
	case "freeze":
		base := rank.Seconds
		rank.Seconds += n.Value
		rank.Description = strings.Replace(rank.Description, fmt.Sprintf("%g s", base), fmt.Sprintf("%g s", rank.Seconds), 1)
	case "siphon":
		rank.Description = strings.Replace(rank.Description, fmt.Sprintf("%d%%", rank.Percent), fmt.Sprintf("%.4g%%", float64(rank.Percent)*(1+n.Value)), 1)
	}
	return rank
}

func (f *fieldSession) signatures() bool {
	return f.Home == nil && f.Progress.Size == enemyID && f.level() >= f.rules.SignatureLevel
}
func (f *fieldSession) guarded(i int) bool { return f.Shield > 0 && (i == tank || f.signatures()) }

// Compute the health portion at impact, independently of mana, shield and
// offensive effects. A queued cast uses the same triage and visibility rules.
func (f *fieldSession) mendAmounts(i, level int, group, automatic bool) (amounts [enemyID]int) {
	return f.mendAmountsFor(i, level, group, automatic, "")
}

func (f *fieldSession) singleMend(i, level, target int) int {
	amount := 10 + level
	if level >= f.rules.ApprenticeLevel && f.hero(f.Lineup[i]).Trait == "spring" && f.Progress.HP[target]*2 < f.member(f.Progress, target).MaxHP {
		amount += f.rules.Apprentice["spring"].bonus(f.baseHealing(i, amount))
	}
	return amount
}

func (f *fieldSession) mendAmountsFor(i, level int, group, automatic bool, patient string) (amounts [enemyID]int) {
	trait := f.hero(f.Lineup[i]).Trait
	if !group {
		target := f.mendPatient(i, level, automatic)
		if !automatic && patient != "" {
			if n := slices.Index(f.Lineup[:f.Progress.Size], patient); n >= 0 && f.Progress.HP[n] > 0 && f.Progress.HP[n] < f.member(f.Progress, n).MaxHP && f.aidVisible(i, n) {
				target = n
			}
		}
		if target >= 0 {
			amounts[target] = f.singleMend(i, level, target)
		}
		return
	}
	amount := 16 + level*2
	switch trait {
	case "barrier":
		amount = 9 + level
		if base := f.classEffect(i).HealBase; base > 0 {
			amount = base + level
		}
	case "bloom":
		amount = 11 + level
	}
	if d := f.stance(i, "mend"); d != nil && (d.Class == "spring" || d.Class == "bloom") {
		amount = max(1, (amount*(100-d.Percent)+50)/100)
	}
	for j := range f.Progress.Size {
		if f.mendLane(i, j) {
			amounts[j] = amount
		}
	}
	return
}

func (f *fieldSession) bloomAllowed(i int, automatic bool, delay float64) bool {
	if automatic {
		if p, ok := f.activeProfile(i); ok {
			return f.safeBloomAfter(i, p, delay)
		}
	}
	return true
}

func (f *fieldSession) castMend(level int, automatic bool) {
	f.castMendFor(level, automatic, "")
}

func (f *fieldSession) castMendFor(level int, automatic bool, patient string) {
	i := f.roleIndex(healer)
	if i < 0 || f.Progress.HP[i] <= 0 {
		return
	}
	if !automatic && patient == "" {
		f.mendLessonPatient(i)
	}
	trait := f.hero(f.Lineup[i]).Trait
	group := f.signatures()
	if group {
		switch trait {
		case "barrier":
			if f.hero(f.Lineup[i]).ClassID == "oath" {
				f.intercede(i, automatic)
			} else {
				duration := f.veilDuration(i)
				f.Shield = max(f.Shield, duration)
				if d := f.stance(i, "mend"); d != nil && d.Class == "barrier" {
					f.Cooldowns[cutGlass] = duration
				}
			}
		case "bloom":
			if f.bloomAllowed(i, automatic, 0) {
				for j := range f.Foes {
					e := &f.Foes[j]
					if f.bloomTarget(i, e) {
						f.hit(e, i, bloomPower(level), "bloom")
					}
				}
			}
		}
	}
	amounts := f.mendAmountsFor(i, level, group, automatic, patient)
	if group || amounts != ([enemyID]int{}) {
		f.Attack[i] = max(f.Attack[i], f.tacticSkill("mend").Recovery)
	}
	for target, amount := range amounts {
		if amount == 0 {
			continue
		}
		if !group && level >= f.rules.ApprenticeLevel {
			career := f.hero(f.Lineup[i]).ClassID
			a := f.rules.Apprentice[career]
			switch career {
			case "oath":
				f.clearIntercede()
				f.Cooldowns["intercede:"+f.Lineup[target]] = a.Seconds
			case "barrier":
				f.Mana[target] = min(100, f.Mana[target]+float64(a.bonus(100)))
			case "bloom":
				f.Attack[i] = max(0, f.Attack[i]-a.Seconds)
			}
		}
		f.directHeal(i, target, amount)
		if d := f.stance(i, "mend"); d != nil && d.Class == "bloom" && f.Progress.HP[target] > 0 {
			f.Cooldowns[greenKey+f.Lineup[target]] = d.Seconds
		}
	}
}

func (f *fieldSession) apprenticeDamage(i int, target *foeState, kind string) float64 {
	if kind != "slash" && kind != "spark" || f.signatures() || f.heroLevel(f.Lineup[i]) < f.rules.ApprenticeLevel {
		return 0
	}
	class := f.hero(f.Lineup[i]).ClassID
	rank := f.rules.Apprentice[class]
	switch class {
	case "cleave":
		if kind != "slash" || !f.guarded(i) {
			return 0
		}
	case "flame":
		if kind != "spark" || target.HP*2 >= target.MaxHP {
			return 0
		}
	case "chain":
		if kind != "spark" || target.dist(f.Members[i]) < rank.Range {
			return 0
		}
	default:
		return 0
	}
	return float64(rank.Percent) / 100
}

func (f *fieldSession) sparkPower(i, level int) int {
	if !f.signatures() {
		return 14 + 2*level
	}
	trait := f.hero(f.Lineup[i]).Trait
	switch trait {
	case "chain":
		return 19 + 3*level
	case "frost":
		return 17 + 3*level
	default:
		return 24 + 4*level
	}
}

func (f *fieldSession) chainTarget(target *foeState, actor, power int, profile *tacticProfile, balance talentFractions, delay float64) (secondary *foeState, blocked bool) {
	if d := f.stance(actor, "spark"); d != nil && d.Class == "chain" {
		return nil, false
	}
	decision := f.decisions[actor]
	for j := range f.Foes {
		e := &f.Foes[j]
		if e == target || e.HP <= 0 || !e.Chasing || e.Returning || e.dist(target.point) > 5 || !f.mesh.clear(e.point, target.point) {
			continue
		}
		if profile != nil {
			candidate := balance
			preview := *e
			preview.forecastThreat(delay)
			if !f.threatSafeWithBalance(actor, *profile, &preview, power, "spark", &candidate, delay) {
				blocked = true
				continue
			}
		}
		f.decisions[actor] = decision
		return e, false
	}
	return nil, blocked
}

func (f *fieldSession) applySparkControl(target *foeState, i, level int) bool {
	trait := f.hero(f.Lineup[i]).Trait
	if trait != "frost" {
		return false
	}
	if f.signatures() {
		target.Stun = max(target.Stun, f.freezeDuration(i, f.elite(target)))
		return true
	}
	if level >= f.rules.ApprenticeLevel {
		target.Bind = max(target.Bind, f.trainedRank(i).Seconds)
	}
	return false
}

func (f *fieldSession) castSpark(target *foeState, level int, automatic bool) {
	i := f.roleIndex(striker)
	if i < 0 || target == nil || f.Progress.HP[i] <= 0 || target.dist(f.Members[i]) >= f.sparkReach(i)+2 || !f.mesh.clear(f.Members[i], target.point) {
		return
	}
	if f.meleeDPS(i) && target.dist(f.Members[i]) > f.attackReach(i) {
		return
	}
	signature := f.signatures()
	if !automatic {
		f.practiceStrike("spark", target)
	}
	interrupt := f.applySparkControl(target, i, level)
	// Select the plan before a lethal primary hit can end Boss mode.
	// The original target is paid for, but a bounce can find a new add
	// during the cast. Check the actual second target at impact.
	var profile *tacticProfile
	if automatic && signature && f.hero(f.Lineup[i]).ClassID == "chain" {
		if p, custom := f.activeProfile(i); custom {
			profile = &p
		}
	}
	before := target.HP
	f.resolveHit(target, i, f.sparkPower(i, level), "spark", "", interrupt)
	if target.HP < before {
		if !automatic {
			f.lessonSkillHit(target, i)
		}
		f.Attack[i] = max(f.Attack[i], f.tacticSkill("spark").Recovery)
	}
	if f.hero(f.Lineup[i]).ClassID == "song" {
		if signature {
			if target.HP < before {
				f.quicken(i, 0)
				f.signatureEvent(i, target.ID)
			}
		} else if level >= f.rules.ApprenticeLevel {
			f.Attack[i] = max(0, f.Attack[i]-f.rules.Apprentice["song"].Seconds)
		}
	}
	if signature && f.hero(f.Lineup[i]).ClassID == "chain" {
		if profile != nil && !profile.Damage {
			return
		}
		power := 15 + level*2
		if other, _ := f.chainTarget(target, i, power, profile, f.talentBalance(i), 0); other != nil {
			from := ""
			if target.HP < before {
				from = target.ID
			}
			f.hitFrom(other, i, power, "spark", from)
		}
	}
}
func (f *fieldSession) crescentPower() int {
	return 12 + f.power()
}

func (f *fieldSession) eclipsePower() int {
	return 10 + f.power()
}

func (f *fieldSession) drainHealth(target *foeState, damage int, rate float64) {
	if damage <= 0 || f.Progress.HP[tank] <= 0 || f.Progress.HP[tank] >= f.member(f.Progress, tank).MaxHP {
		return
	}
	if drain := f.talentDelta(tank, drainHealing, damage, rate, true); drain > 0 {
		f.restoreHealth(tank, tank, drain, true, target.ID)
	}
}

func (f *fieldSession) castSlash(target *foeState) {
	if target == nil {
		return
	}
	if !f.signatures() {
		amount := 8 + f.power()
		trait := f.hero(f.Lineup[tank]).ClassID
		a := f.trainedRank(tank)
		trained := f.activeLevel() >= f.rules.ApprenticeLevel
		before := target.HP
		f.hit(target, tank, amount, "slash")
		if trained && before > target.HP {
			switch trait {
			case "leech":
				rate := float64(a.Percent) / 100
				if lesson := f.lesson(f.Lineup[tank]); lesson.Kind == "siphon" {
					rate *= 1 + lesson.Value
				}
				f.drainHealth(target, before-target.HP, rate)
			case "anchor":
				target.Bind = max(target.Bind, a.Seconds)
			case "ward":
				f.Shield = max(f.Shield, a.Seconds)
			}
		}
		return
	}
	switch f.hero(f.Lineup[tank]).Trait {
	case "ward":
		if f.hero(f.Lineup[tank]).ClassID == "anchor" {
			f.lockdown(target)
		} else {
			f.Shield = max(f.Shield, f.graniteDuration(tank))
		}
		before := target.HP
		f.hit(target, tank, 8+f.power(), "slash")
		if d := f.stance(tank, "slash"); d != nil && d.Class == "ward" && target.HP > 0 && target.HP < before && !f.elite(target) {
			target.Stun = max(target.Stun, d.Seconds)
		}
	case "leech":
		before := target.HP
		f.hit(target, tank, f.eclipsePower(), "slash")
		f.drainHealth(target, before-target.HP, (1+f.talent(tank, "siphon"))/3)
		if d := f.stance(tank, "slash"); d != nil && d.Class == "leech" && before > target.HP {
			f.Dusk = &duskHeal{Hero: f.Lineup[tank], Left: d.Seconds, Amount: max(1, (before-target.HP+1)/3)}
		}
	default:
		if f.stance(tank, "slash") != nil {
			f.hit(target, tank, f.crescentPower(), "slash")
			return
		}
		for j := range f.Foes {
			e := &f.Foes[j]
			if e.dist(f.Members[tank]) <= 2.55 && f.mesh.clear(e.point, f.Members[tank]) {
				f.hit(e, tank, f.crescentPower(), "slash")
			}
		}
	}
}

func (f *fieldSession) validLineup(team [3]string, leader int, hp [3]int) bool {
	last := -1
	gap := false
	for i, id := range team {
		if id == "" {
			gap = true
			if hp[i] != 0 {
				return false
			}
			continue
		}
		if gap {
			return false
		}
		h := f.hero(id)
		role := f.roleOrder(h.Role)
		if role <= last || hp[i] < 0 {
			return false
		}
		last = role
	}
	return leader >= 0 && leader < len(team) && team[leader] != ""
}

func (f *fieldSession) checkExpedition(s *expedition) error {
	if s.Founder == "" {
		party := s.Lineup
		if s.Home != nil {
			party = s.Home.Lineup
		}
		for _, id := range party {
			if id != "" && f.hero(id).ID != "" {
				s.Unlocked[id] = true
			}
		}
	}
	for id, v := range s.ReserveVitals {
		if !s.Unlocked[id] || f.hero(id).ID == "" || v.HP < 1 || v.Mana < 0 || v.Mana > 100 {
			return errors.New("invalid reserve vitals")
		}
	}
	if p := s.Dusk; p != nil {
		d := f.drills["leech"]
		if d == nil || !s.Unlocked[p.Hero] || s.Lineup[tank] != p.Hero || s.Marks["done:"+d.Quest.ID+"_"+p.Hero] == 0 || p.Left <= 0 || p.Left > d.Seconds || p.Amount < 1 || p.Amount > 1000 {
			return errors.New("invalid delayed Eclipse heal")
		}
	}
	if p := s.Tide; p != nil {
		if !p.validCast(f, s) || s.Lineup[p.Owner] != p.Hero && !s.Unlocked[p.Hero] {
			return errors.New("invalid tide pulse")
		}
	}
	s.alignAncestry()
	for id, level := range s.Hunting {
		t := f.economy.Hunts.bySite[id]
		if t == nil || level < t.baseLevel || level > t.baseLevel+f.economy.Hunts.MaxExtraLevels {
			return errors.New("invalid quarry")
		}
	}
	if !f.validKits(s.Portable) {
		return errors.New("invalid portable workshop")
	}
	if !f.validSeams(s.Prospecting) {
		return errors.New("invalid mine survey")
	}
	if id := s.Initiate; id != "" && (s.Home == nil || s.Progress.Size != 1 || s.Lineup[0] != id || s.Unlocked[id] || f.hero(id).ID == "") {
		return errors.New("invalid recruitment training")
	}
	for i, cast := range s.Support {
		if cast.Remaining == 0 {
			continue
		}
		skill := f.tacticSkill(cast.ID)
		ownsSkill := skill.ID != "" && f.roleIndex(skill.Owner) == i
		if cast.ID == "retreat" {
			ownsSkill = cast.Manual && skill.ID != ""
		}
		if i >= s.Progress.Size || cast.Owner != s.Lineup[i] || !ownsSkill || cast.Remaining < 0 || cast.Remaining > cast.Duration {
			return errors.New("invalid companion cast")
		}
	}
	if err := f.migrateChapters(s); err != nil {
		return err
	}
	if err := f.validateVisit(s); err != nil {
		return err
	}
	if err := f.checkTraining(s); err != nil {
		return err
	}
	if s.Gold < 0 || s.Elapsed < 0 || s.Serial < 0 || s.Progress.Wins < 0 || s.Progress.Battles < s.Progress.Wins || s.Progress.EnemyHP != 0 ||
		!f.validLineup(s.Lineup, s.Leader, s.Progress.HP) {
		return errors.New("invalid expedition progress")
	}
	if s.Home != nil {
		h := s.Home
		if s.Progress.Size != 1 || !f.validLineup(h.Lineup, h.Leader, h.HP) || h.HP[h.Leader] == 0 || h.Cooldowns == nil {
			return errors.New("invalid home party")
		}
	}
	for i, id := range s.Lineup {
		if (i < s.Progress.Size) != (id != "") || s.Mana[i] < 0 || s.Mana[i] > 100 {
			return errors.New("invalid party state")
		}
	}
	if s.Refill == nil {
		s.Refill = map[string]float64{}
	}
	if s.Trades == nil {
		s.Trades = map[string]int{}
	}
	if err := f.checkCuttings(s.fieldBank); err != nil {
		return err
	}
	if s.PackedMeal != "" && !f.economy.Provisions[s.PackedMeal].Provision {
		return errors.New("unknown packed meal")
	}
	if s.Buffs == nil {
		s.Buffs = map[string]float64{}
	}
	for _, items := range []map[string]int{s.Goods, s.Trades} {
		for _, quantity := range items {
			if quantity < 0 {
				return errors.New("invalid inventory")
			}
		}
	}
	seen := map[string]bool{}
	for _, g := range slices.Concat(s.Equipment, s.Vault) {
		if g.Relic != "" {
			r := f.economy.Hunts.byRecipe[g.Relic]
			if r == nil || g.TemplateID != r.Recipe.Output || g.Slot != "charm" {
				return errors.New("invalid hunt charm")
			}
		}
		if seen[g.ID] || g.ID == "" || g.Level < 1 || g.Power < 0 || g.Armor < 0 || g.Value < 0 {
			return errors.New("invalid equipment")
		}
		seen[g.ID] = true
	}
	for i := range s.Foes {
		e := &s.Foes[i]
		if e.MaxHP == 0 && e.HP == 0 && e.Name == "" && s.Hunting[e.ID] == 0 {
			h := f.economy.Hunts.Homelands[strings.TrimPrefix(e.ID, rarePrefix)]
			if h != nil && h.ID == e.ID && h.Kind == e.Kind {
				e.MaxHP, e.Name = h.Health, h.Name
			}
		}
		if e.HP < 0 || e.MaxHP <= 0 || e.HP > e.MaxHP {
			return errors.New("invalid patrol health")
		}
	}
	return nil
}
