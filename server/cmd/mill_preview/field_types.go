package main

import (
	"encoding/json"
	"time"
)

type fieldCommand struct {
	DeleteSave *struct {
		Name     string `json:"name"`
		Revision string `json:"revision"`
	} `json:"delete_save,omitempty"`
	Roadmap     string      `json:"roadmap,omitempty"`
	TalkPlace   string      `json:"talk_place,omitempty"`
	InspectLoot string      `json:"inspect_loot,omitempty"`
	StopLoot    string      `json:"stop_loot,omitempty"`
	SurveyRev   int         `json:"survey_rev,omitempty"`
	ResumeMenu  bool        `json:"resume_menu,omitempty"`
	ResumeDrill bool        `json:"resume_drill,omitempty"`
	Fitting     string      `json:"fitting,omitempty"`
	ReadStory   string      `json:"read_story,omitempty"`
	Order       *fieldOrder `json:"order"`
	DX          float64     `json:"dx"`
	DZ          float64     `json:"dz"`
	Go          bool        `json:"go"`
	point
	Target    string `json:"target"`
	Action    string `json:"action"`
	Leader    *int   `json:"leader"`
	Formation string `json:"formation"`
	Init      bool   `json:"init"`
}

type fieldSite struct {
	BenchAfter  string     `json:"workbench_after,omitempty"`
	BenchKind   string     `json:"workbench_kind,omitempty"`
	ChestFloor  int        `json:"chest_floor,omitempty"`
	Handle      *point     `json:"handle,omitempty"`
	Solid       *fieldRect `json:"solid,omitempty"`
	Landmark    string     `json:"landmark,omitempty"`
	Tone        float64    `json:"tone,omitempty"`
	Prop        string     `json:"prop,omitempty"`
	Destination string     `json:"destination,omitempty"`
	Requires    string     `json:"requires,omitempty"`
	point
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type patrolStrike struct {
	CrowdPower     int    `json:"crowdPower,omitempty"`
	WoundOnHit     bool   `json:"woundOnHit,omitempty"`
	Cue            string `json:"cue,omitempty"`
	Impact         int
	Name, Warning  string
	Windup, Radius float64
}

type patrolTrap struct {
	RearReach        float64 `json:"rearReach,omitempty"`
	CounterOnBrace   bool    `json:"counterOnBrace,omitempty"`
	CounterThreats   int     `json:"counterThreats,omitempty"`
	BraceBelow       int     `json:"braceBelow,omitempty"`
	BracePercent     int     `json:"bracePercent,omitempty"`
	Cue              string  `json:"cue,omitempty"`
	Opener, FollowUp patrolStrike
}

func (t *patrolTrap) belowBrace(e *foeState) bool {
	return t != nil && t.BracePercent > 0 && e.HP*100 < e.MaxHP*t.BraceBelow
}

func (t *patrolTrap) counterReady(e *foeState, hp [3]int) bool {
	if t == nil || !t.CounterOnBrace || e.BraceSpent || e.Hits == 0 || !t.belowBrace(e) {
		return false
	}
	if t.CounterThreats == 0 {
		return true
	}
	threats := 0
	for i, threat := range e.Threat {
		if threat > 0 && hp[i] > 0 {
			threats++
		}
	}
	return threats >= t.CounterThreats
}

func (t *patrolTrap) braced(e *foeState) bool {
	return t.belowBrace(e) && e.Cast == t.FollowUp.Name && liveBlast(e)
}

type patrol struct {
	OwnPace       bool          `json:"independentPace,omitempty"`
	PacePhase     float64       `json:"pacePhase,omitempty"`
	Cut           *cookingCut   `json:"cut,omitempty"`
	AssistRange   float64       `json:"assistRange,omitempty"`
	BonusHP       int           `json:"bonusHP,omitempty"`
	AimInside     float64       `json:"aimInside,omitempty"`
	FollowUp      *patrolStrike `json:"followUp,omitempty"`
	Trap          *patrolTrap   `json:"trap,omitempty"`
	Name          string        `json:"name,omitempty"`
	Livery        string        `json:"livery,omitempty"`
	Opener        *storyStrike  `json:"opener,omitempty"`
	storyGuardian bool
	Group         string `json:"group,omitempty"`
	point
	ID    string  `json:"id"`
	Kind  string  `json:"kind"`
	Level int     `json:"level"`
	ToX   float64 `json:"to_x"`
	ToZ   float64 `json:"to_z"`
}

func (p patrol) strikeCue(cast, fallback string) string {
	if p.Opener != nil {
		if cast == p.Opener.Name && p.Opener.Cue != "" {
			return p.Opener.Cue
		}
		if p.FollowUp != nil && cast == p.FollowUp.Name && p.FollowUp.Cue != "" {
			return p.FollowUp.Cue
		}
	}
	return fallback
}

func (p patrol) crowdPower(cast string) int {
	if p.Opener != nil && p.Opener.Name == cast {
		return p.Opener.CrowdPower
	}
	return p.patrolStrike(cast).CrowdPower
}

func (p patrol) strikeImpact(cast string) int {
	return p.patrolStrike(cast).Impact
}

func (p patrol) patrolStrike(cast string) patrolStrike {
	if p.Opener != nil && cast == p.Opener.Name {
		return p.Opener.patrolStrike
	}
	if trap := p.Trap; trap != nil {
		switch cast {
		case trap.Opener.Name:
			return trap.Opener
		case trap.FollowUp.Name:
			return trap.FollowUp
		}
	}
	if p.Opener != nil && p.FollowUp != nil && cast == p.FollowUp.Name {
		return *p.FollowUp
	}
	return patrolStrike{}
}

func (p patrol) nextStrike(cast string, exposed int) *patrolStrike {
	if p.Trap != nil && cast == p.Trap.Opener.Name {
		return &p.Trap.FollowUp
	}
	if p.Opener != nil && cast == p.Opener.Name {
		if p.Opener.FollowOnCrowd && exposed < 2 {
			return nil
		}
		return p.FollowUp
	}
	return nil
}

type questApproach struct {
	guard    patrol
	Patrol   string
	Practice []string
}

type fieldWorld struct {
	Approaches map[string]questApproach
	Areas      []fieldRect
	Blocks     []fieldRect
	Decor      []struct {
		fieldRect
		Porch float64 `json:"porch"`
	}
	Sites   []fieldSite
	Patrols []patrol
}

type fieldPhase struct {
	ResonateOnHit                       bool
	Levy                                levyRule
	Name, Release, Bell, Rebound        string
	WoundOnHit                          bool
	Threshold, Windup, Radius, Interval float64
	Power, Frequency, Impact            int
	Pursuit                             float64
}
type foeSpec struct {
	ClearEpicPercent                int
	RepeatWound                     bool
	Projectile                      string
	Reach                           float64
	Model, Livery                   string
	Phases                          []fieldPhase
	Name, Monster, Cast, Release    string
	HP, Power, XP, Gold             int
	GoldEvery, GoldMultiplier       int
	GoldPiles                       int
	OrdinaryGearPercent             int
	Aggro, Speed, Interval, Respawn float64
	Boss                            bool
}

type potionPreview struct {
	Count     int `json:"count"`
	Recipient int `json:"recipient"`
}

type fieldSkill struct {
	baseCost int
	ManaIn   float64        `json:"mana_in,omitempty"`
	Potion   *potionPreview `json:"potion,omitempty"`

	SoloLocked         bool    `json:"solo_locked,omitempty"`
	Forecast           string  `json:"forecast,omitempty"`
	Counter            bool    `json:"counter,omitempty"`
	Approach           string  `json:"approach,omitempty"`
	FollowThrough      string  `json:"follow_through,omitempty"`
	NextRank           string  `json:"next_rank,omitempty"`
	Link               string  `json:"link,omitempty"`
	LinkName           string  `json:"link_name,omitempty"`
	LinkTime           float64 `json:"link_time,omitempty"`
	LinkBy             float64 `json:"link_by,omitempty"`
	Basic              bool    `json:"basic"`
	Learned            bool    `json:"learned"`
	AOE                bool    `json:"aoe"`
	MinParty           int     `json:"min_party"`
	UpgradeParty       int     `json:"upgrade_party"`
	UpgradeLevel       int     `json:"upgrade_level"`
	UpgradeName        string  `json:"upgrade_name"`
	UpgradeDescription string  `json:"upgrade_description"`
	Upgraded           bool    `json:"upgraded"`
	ShortName          string  `json:"short_name"`
	Role               string  `json:"role"`
	Reason             string  `json:"reason"`
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Icon               string  `json:"icon"`
	Description        string  `json:"description"`
	Owner              int     `json:"owner"`
	Cost               int     `json:"cost"`
	Cooldown           float64 `json:"cooldown"`
	Recovery           float64 `json:"recovery,omitempty"`
	Recovering         bool    `json:"recovering,omitempty"`
	Remaining          float64 `json:"remaining"`
	Duration           float64 `json:"duration"`
	Range              float64 `json:"range"`
	Unlock             int     `json:"unlock_level"`
	Locked             bool    `json:"locked"`
}

type apprenticeSkill struct {
	Name, Description string
	Percent           int
	Seconds, Range    float64
}

type fieldRules struct {
	SupplyReach float64 `json:"supply_reach"`
	Supplies    map[string]struct {
		Seconds, Percent, Cooldown, Starter, ManaPercent int
		LegacySeconds                                    int
		Buff                                             string
	}
	RoadXP         map[string]roadReward                    `json:"road_xp"`
	RoadRecovery   roadRecoveryRule                         `json:"road_recovery"`
	ManaRecovery   struct{ Full, Casting, Seconds float64 } `json:"mana_recovery"`
	ValePatrolXP   struct{ Duo, Trio int }                  `json:"vale_patrol_xp"`
	Recall         struct{ Contract, Escape, Complete, Story, Rescue string }
	StarterDefense map[string]int `json:"starter_defense"`
	PatrolRelief   float64        `json:"patrol_relief_seconds"`
	Tracking       struct {
		Hunter  string
		Animals []string
	}
	Rested          restedRules
	Profiles        map[string]profilePair
	Rally           rallyRules
	Resonance       resonanceRules
	Rhythms         rhythmBook
	ApprenticeLevel int `json:"apprentice_level"`
	Apprentice      map[string]apprenticeSkill
	Tempest         tempestRules
	Watch           watchLesson
	Duets           []partyLink
	Links           []partyLink
	Tactics         map[string][]tacticPlan
	SignatureLevel  int                   `json:"signature_level"`
	BasicSkills     map[string]fieldSkill `json:"basic_skills"`
	Levels          []int
	Mastery         masteryRules
	Maneuvers       map[string]classManeuver
	Ancestry        map[string]ancestralSkill
	Origin          struct {
		Health         float64
		MinimumHP      [3]int
		MinimumPower   [3]int
		Damage         [3]float64
		Warning, Clear string
	}
	Traits map[string]struct {
		Aid                      aidRule
		Icon, Description, Bonus string
		Seconds                  float64
		EliteScale               float64 `json:"elite_scale"`
		Power                    int
		Interval                 float64
	}
	Spawn  point
	Skills []fieldSkill
	Foes   map[string]foeSpec
}

type fieldCast struct {
	Cast      string  `json:"cast"`
	Remaining float64 `json:"remaining"`
	Duration  float64 `json:"duration"`
}

type impactNotice struct {
	fieldCast
	ID           string `json:"id"`
	Source       string `json:"source"`
	Exposed      string `json:"exposed"`
	ExposedSlots int    `json:"exposed_slots"`
}

type memberEffect struct {
	Harmful bool   `json:"harmful,omitempty"`
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Seconds int    `json:"seconds"`
}

type fieldMember struct {
	Dispels      string         `json:"dispels,omitempty"`
	Effects      []memberEffect `json:"effects,omitempty"`
	lethalAt     float64
	Aid          *fieldAid `json:"aid,omitempty"`
	HelpUp       string    `json:"help_up,omitempty"`
	Intercede    float64   `json:"intercede,omitempty"`
	Quickstep    float64   `json:"quickstep,omitempty"`
	AutoHealIn   *float64  `json:"auto_heal_in,omitempty"`
	IncomingHeal int       `json:"incoming_heal,omitempty"`
	MendPreview  string    `json:"mend_preview,omitempty"`
	MendGain     int       `json:"mend_gain,omitempty"`
	Wound        float64   `json:"wound,omitempty"`
	HealLoss     int       `json:"heal_loss,omitempty"`
	Primaries    []string  `json:"primaries"`
	restedView
	Reinforcement  string     `json:"reinforcement,omitempty"`
	StarterWeapon  string     `json:"starter_weapon,omitempty"`
	DodgeExit      *point     `json:"dodge_exit,omitempty"`
	Impact         float64    `json:"impact,omitempty"`
	ImpactDamage   int        `json:"impact_damage,omitempty"`
	ImpactTotal    int        `json:"impact_total,omitempty"`
	ChainLethal    bool       `json:"chain_lethal,omitempty"`
	ImpactLethal   bool       `json:"impact_lethal,omitempty"`
	ImpactDuration float64    `json:"impact_duration,omitempty"`
	ImpactGuarded  bool       `json:"impact_guarded,omitempty"`
	Tactic         tacticCard `json:"tactic"`
	Level          int        `json:"level"`
	VeteranXP      int        `json:"veteran_xp,omitempty"`
	VeteranNext    int        `json:"veteran_next,omitempty"`
	Priority       string     `json:"priority"`
	Post           *point     `json:"post,omitempty"`
	Appearance     string     `json:"appearance,omitempty"`
	Headwear       string     `json:"headwear,omitempty"`
	HeroID         string     `json:"hero_id"`
	Power          int        `json:"power"`
	Armor          int        `json:"armor"`
	StarterArmor   string     `json:"starter_armor"`
	StarterProp    string     `json:"starter_prop"`
	ArmorType      string     `json:"armor_type"`
	ClassName      string     `json:"class_name"`
	point
	unit
	ID      string `json:"id"`
	Mana    int    `json:"mana"`
	MaxMana int    `json:"max_mana"`
	Status  string `json:"status"`
}

type fieldEnemy struct {
	WarningSkill    string `json:"warning_skill,omitempty"`
	PriorityWarning bool   `json:"priority_warning,omitempty"`
	FlankExit       bool   `json:"flank_exit,omitempty"`

	OpenerTravel  float64 `json:"opener_travel,omitempty"`
	ImpactSlots   int     `json:"impact_slots,omitempty"`
	ExposedSlots  int     `json:"exposed_slots,omitempty"`
	Exposed       string  `json:"exposed,omitempty"`
	WindupCue     string  `json:"windup_cue,omitempty"`
	CastWarning   string  `json:"cast_warning,omitempty"`
	DrillHint     string  `json:"drill_hint,omitempty"`
	OpeningClear  bool    `json:"opening_clear,omitempty"`
	PulseRisk     bool    `json:"pulse_risk,omitempty"`
	SpillOrigin   float64 `json:"spill_origin_radius,omitempty"`
	PulseRadius   float64 `json:"pulse_radius,omitempty"`
	ReboundTarget string  `json:"rebound_target,omitempty"`
	Victim        string  `json:"victim,omitempty"`
	OutsideReach  bool    `json:"outside_reach,omitempty"`
	AssistCount   int     `json:"assist_count,omitempty"`
	Lockdown      float64 `json:"lockdown,omitempty"`
	StunLeft      float64 `json:"stun_left,omitempty"`
	FollowUp      bool    `json:"follow_up,omitempty"`
	LootID        string  `json:"loot_id,omitempty"`
	Variant       string  `json:"variant,omitempty"`
	Model         string  `json:"model,omitempty"`
	AOEX          float64 `json:"aoe_x"`
	AOEZ          float64 `json:"aoe_z"`
	Radius        float64 `json:"radius"`
	Phase         int     `json:"phase"`
	point
	fieldCast
	ID      string  `json:"id"`
	Kind    string  `json:"kind"`
	Name    string  `json:"name"`
	HP      int     `json:"hp"`
	Livery  string  `json:"livery,omitempty"`
	MaxHP   int     `json:"max_hp"`
	Level   int     `json:"level"`
	Status  string  `json:"status"`
	Respawn float64 `json:"respawn"`
	Aggro   float64 `json:"aggro"`
}

type fieldEvent struct {
	StoppedCast string  `json:"stopped_cast,omitempty"`
	Age         float64 `json:"age,omitempty"`
	Pulse       string  `json:"pulse,omitempty"`
	Recipients  uint8   `json:"recipients,omitempty"`
	Finisher    string  `json:"finisher,omitempty"`
	GearID      string  `json:"gear_id,omitempty"`
	Melee       bool    `json:"melee,omitempty"`
	DrainedFrom string  `json:"drained_from,omitempty"`
	BounceFrom  string  `json:"bounce_from,omitempty"`
	Projectile  string  `json:"projectile,omitempty"`
	Passive     bool    `json:"passive,omitempty"`
	Label       string  `json:"label,omitempty"`
	X           float64 `json:"x"`
	Z           float64 `json:"z"`
	Radius      float64 `json:"radius,omitempty"`
	Duration    float64 `json:"duration,omitempty"`
	Actor       string  `json:"actor"`
	Target      string  `json:"target"`
	Amount      int     `json:"amount"`
	Absorbed    int     `json:"absorbed,omitempty"`
	Kind        string  `json:"kind"`
}

type tradeHelper struct {
	Harvest string `json:"harvest,omitempty"`
	Hero    string `json:"hero"`
	Name    string `json:"name"`
	Trade   string `json:"trade"`
}

type fieldOption struct {
	BankRoute    *bankRoute   `json:"bank_route,omitempty"`
	WorkSeconds  float64      `json:"work_seconds,omitempty"`
	Inspection   string       `json:"inspection,omitempty"`
	Travel       bool         `json:"travel,omitempty"`
	Trial        bool         `json:"trial,omitempty"`
	Helper       *tradeHelper `json:"trade_helper,omitempty"`
	Preview      string       `json:"preview,omitempty"`
	Mark         *point       `json:"mark,omitempty"`
	MissingTrade string       `json:"missing_trade,omitempty"`
	ID           string       `json:"id"`
	Label        string       `json:"label"`
}

type drillCounter struct {
	Target string `json:"target"`
	Cast   string `json:"cast"`
	Result string `json:"result"`
}

type trialXPAmount struct {
	Active int `json:"active"`
	Held   int `json:"held"`
	Earned int `json:"earned"`
}

type trialXPReport struct {
	Company trialXPAmount            `json:"company"`
	Heroes  map[string]trialXPAmount `json:"heroes"`
	Credit  trialXPAmount            `json:"credit"`
}

type fieldFrame struct {
	Relay *watchRelayCard `json:"relay,omitempty"`
	Basin *basinView      `json:"basin,omitempty"`
	*WhaleView
	ThrushCall     string           `json:"thrush_call,omitempty"`
	ThrushSerial   int              `json:"thrush_serial,omitempty"`
	TrialXP        *trialXPReport   `json:"trial_xp,omitempty"`
	ChoirRoof      int              `json:"choir_roof,omitempty"`
	HospiceRoof    int              `json:"hospice_roof,omitempty"`
	Nine           *nineView        `json:"nine,omitempty"`
	Dray           *drayView        `json:"dray,omitempty"`
	Lamps          *lampView        `json:"lamps,omitempty"`
	EmberCloth     *emberCloth      `json:"ember_cloth,omitempty"`
	ChoirCart      *cartView        `json:"choir_cart,omitempty"`
	ChoirWicks     *[2]int          `json:"choir_wicks,omitempty"`
	ShoalLitter    string           `json:"shoal_litter,omitempty"`
	Launch         *provingView     `json:"launch,omitempty"`
	ShoalBelay     *belayView       `json:"shoal_belay,omitempty"`
	ShoalSights    *sightView       `json:"shoal_sights,omitempty"`
	ShelfTow       *shelfTowView    `json:"shelf_tow,omitempty"`
	ShelfPump      int              `json:"shelf_pump,omitempty"`
	ShelfLaunch    int              `json:"shelf_launch,omitempty"`
	ShelfLight     int              `json:"shelf_light,omitempty"`
	WindfallSnare  bool             `json:"windfall_snare,omitempty"`
	SowPressure    *pressureView    `json:"sow_pressure,omitempty"`
	ShelfTrade     int              `json:"shelf_trade,omitempty"`
	ShelfShares    int              `json:"shelf_shares,omitempty"`
	Wood           *woodView        `json:"wood,omitempty"`
	FryBank        string           `json:"fry_bank,omitempty"`
	SkiffAt        string           `json:"skiff_at,omitempty"`
	RigRescued     bool             `json:"rig_rescued,omitempty"`
	KnockRoute     string           `json:"knock_route,omitempty"`
	Handline       *lineView        `json:"handline,omitempty"`
	Patient        *point           `json:"patient,omitempty"`
	LampLit        bool             `json:"lamp_lit,omitempty"`
	CoalPicker     int              `json:"coal_picker,omitempty"`
	CoalKid        int              `json:"coal_kid,omitempty"`
	CoalBurn       int              `json:"coal_burn,omitempty"`
	CoalWater      int              `json:"coal_water,omitempty"`
	CoalLevel      int              `json:"coal_level,omitempty"`
	ShiftLine      []string         `json:"shift_line,omitempty"`
	NightCrew      *nightView       `json:"night_crew,omitempty"`
	CoalCradle     int              `json:"coal_cradle,omitempty"`
	WinterBerth    string           `json:"winter_berth,omitempty"`
	Manifest       *manifestView    `json:"manifest,omitempty"`
	Tern           string           `json:"tern,omitempty"`
	Side           map[string]any   `json:"side,omitempty"`
	Roost          *roostView       `json:"roost,omitempty"`
	Conch          *conchView       `json:"conch,omitempty"`
	Testimony      *testimonyView   `json:"testimony,omitempty"`
	Reedway        *reedwayView     `json:"reedway,omitempty"`
	Assay          *assayView       `json:"assay,omitempty"`
	Flue           *flueView        `json:"flue,omitempty"`
	Swarm          *swarmView       `json:"swarm,omitempty"`
	Quorum         *quorumView      `json:"quorum,omitempty"`
	Lift           *liftView        `json:"lift,omitempty"`
	Bearing        *bearingView     `json:"bearing,omitempty"`
	Cove           *coveView        `json:"cove,omitempty"`
	Post           *postView        `json:"post,omitempty"`
	Moth           *soundMothView   `json:"moth,omitempty"`
	Cistern        *cisternView     `json:"cistern,omitempty"`
	Choir          *choirView       `json:"choir,omitempty"`
	Hearing        *hearingView     `json:"hearing,omitempty"`
	Grovewalk      *grovewalkView   `json:"grovewalk,omitempty"`
	Wage           *wageView        `json:"wage,omitempty"`
	Plumb          *plumbView       `json:"plumb,omitempty"`
	Apiary         *apiaryView      `json:"apiary,omitempty"`
	Nursery        *nurseryView     `json:"nursery,omitempty"`
	Culvert        string           `json:"culvert,omitempty"`
	WillowBed      string           `json:"willow_bed,omitempty"`
	Honeyhill      string           `json:"honeyhill,omitempty"`
	VentMask       int              `json:"vent_mask,omitempty"`
	Willowbank     string           `json:"willowbank,omitempty"`
	WatchScreen    *watchScreen     `json:"watch_screen,omitempty"`
	Utility        map[string]int   `json:"utility,omitempty"`
	LessonActor    *lessonActor     `json:"lesson_actor,omitempty"`
	LessonPartner  *lessonActor     `json:"lesson_partner,omitempty"`
	Blessings      []blessingAction `json:"blessings,omitempty"`
	DrillCounter   *drillCounter    `json:"drill_counter,omitempty"`
	LeaderGray     int              `json:"leader_gray,omitempty"`
	PartyGray      int              `json:"party_gray,omitempty"`
	SurveyRev      int              `json:"survey_rev,omitempty"`
	Surveyed       []mapCell        `json:"surveyed,omitempty"`
	Rein           *reinView        `json:"rein,omitempty"`
	Mount          *mountCard       `json:"mount,omitempty"`
	Escape         *point           `json:"escape,omitempty"`
	ReturningGrace float64          `json:"returning_grace,omitempty"`
	Afterlife      *fieldRecovery   `json:"recovery,omitempty"`
	StepLimit      float64          `json:"step_limit"`
	DrillAttempt   int              `json:"drill_attempt,omitempty"`
	Loot           []lootView       `json:"loot"`
	LastLoot       []string         `json:"last_loot,omitempty"`
	LastLootGear   string           `json:"last_loot_gear,omitempty"`
	LootReceipt    []string         `json:"loot_receipt,omitempty"`
	CampPouch      string           `json:"camp_pouch,omitempty"`
	AutoLoot       bool             `json:"auto_loot"`
	Caster         string           `json:"caster,omitempty"`
	PrimaryLimit   int              `json:"primary_limit"`
	RestArea       string           `json:"rest_area"`
	RestedBonus    int              `json:"rested_bonus"`
	Coaches        []coachRoute     `json:"coaches,omitempty"`
	Interrupted    *fieldOption     `json:"interrupted,omitempty"`
	Climax         bool             `json:"climax,omitempty"`
	Delta          *deltaSnapshot   `json:"delta,omitempty"`
	Sky            skyReport        `json:"sky"`
	Difficulty     difficultyCard   `json:"difficulty"`
	Focus          *focusReadout    `json:"focus,omitempty"`
	fieldJournal
	GuideTurn     *guideTurn         `json:"guide_turn,omitempty"`
	Guidance      string             `json:"guidance,omitempty"`
	MillGuide     *journalEntry      `json:"mill_guide,omitempty"`
	Customization []appearanceOption `json:"customization,omitempty"`
	Headwear      []headwearOption   `json:"headwear,omitempty"`
	Creating      bool               `json:"creating"`
	surveyView
	CanTrackEnemies bool       `json:"can_track_enemies"`
	Trackable       []string   `json:"trackable"`
	Frontier        rescueView `json:"frontier"`
	CompanyLevel    int        `json:"company_level,omitempty"`
	NextLevelXP     int        `json:"next_level_xp"`
	contractView
	storyView
	Roster         []fieldHero     `json:"roster"`
	RecruitOptions []recruitOption `json:"recruit_options,omitempty"`
	RecruitGuide   bool            `json:"recruit_guide,omitempty"`
	RecruitPick    string          `json:"recruit_pick,omitempty"`
	RecruitClass   string          `json:"recruit_class,omitempty"`
	CanSwap        bool            `json:"can_swap"`
	gardenView
	Gathering string `json:"gathering"`
	marketView
	questView
	fieldCast
	SiteHints map[string]string `json:"site_hints,omitempty"`

	Party   []fieldMember `json:"party"`
	Enemies []fieldEnemy  `json:"enemies"`

	Incoming      *impactNotice `json:"incoming,omitempty"`
	SecondaryCast *impactNotice `json:"secondary_cast,omitempty"`

	Leader      int             `json:"leader"`
	Formation   string          `json:"formation"`
	Target      string          `json:"target"`
	ScoutID     string          `json:"scout_id,omitempty"`
	CanScout    bool            `json:"can_scout,omitempty"`
	Skills      []fieldSkill    `json:"skills"`
	Events      []fieldEvent    `json:"events"`
	Nearby      []fieldOption   `json:"nearby"`
	World       json.RawMessage `json:"world,omitempty"`
	Level       int             `json:"level"`
	XP          int             `json:"xp"`
	Gold        int             `json:"gold"`
	Gear        string          `json:"gear"`
	GearRank    int             `json:"gear_rank"`
	Bag         string          `json:"bag"`
	Message     string          `json:"message"`
	Objective   string          `json:"objective"`
	Planted     bool            `json:"planted"`
	Ripe        bool            `json:"ripe"`
	Herbs       bool            `json:"herbs"`
	Boons       []string        `json:"boons"`
	RungBells   []string        `json:"rung_bells,omitempty"`
	CrossingLit []string        `json:"crossing_lit,omitempty"`
	OpenChests  []string        `json:"open_chests,omitempty"`
	OpenFerries []string        `json:"open_ferries,omitempty"`
	Available   []string        `json:"available"`
	Combat      bool            `json:"combat"`
	Path        []point         `json:"path"`

	FerryLeads map[string]fieldOption `json:"ferry_leads,omitempty"`
}

type foeState struct {
	PostStruck  bool          `json:"post_struck,omitempty"`
	RingHeard   bool          `json:"ring_heard,omitempty"`
	TauntUntil  float64       `json:"taunt_until,omitempty"`
	DrumCracked bool          `json:"drum_cracked,omitempty"`
	TowHero     string        `json:"tow_hero,omitempty"`
	HelmCut     bool          `json:"helm_cut,omitempty"`
	BraceSpent  bool          `json:"brace_spent,omitempty"`
	Muster      string        `json:"muster,omitempty"`
	Trial       *eliteAttempt `json:"trial,omitempty"`
	Drill       string        `json:",omitempty"`
	LessonDuel  string        `json:",omitempty"`
	CrewBeat    int           `json:"crew_beat,omitempty"`
	CrewPatient int           `json:"crew_patient,omitempty"`
	LessonGuard string        `json:",omitempty"`
	Moved       bool          `json:",omitempty"`
	PairedQuest string        `json:",omitempty"`
	ExposedLast uint8         `json:",omitempty"`
	Marked      uint8         `json:",omitempty"`
	Aftershock  bool          `json:",omitempty"`
	Threat      [3]float64
	Bind        float64
	fieldEnemy
	Returning, Chasing bool
	Reverse            bool
	Timer, Stun, Pause float64
	Hits               int
}

type expedition struct {
	WatchRelay     *watchRelayRun         `json:"watch_relay,omitempty"`
	TrialReserveID string                 `json:"trial_reserve_id,omitempty"`
	Dusk           *duskHeal              `json:"dusk,omitempty"`
	TalentPlan     *talentPlan            `json:"talent_plan,omitempty"`
	TrailHunt      *trailHunt             `json:"trail_hunt,omitempty"`
	RecoveryUse    *savedSupply           `json:"recovery_use,omitempty"`
	Surveyed       []mapCell              `json:"surveyed,omitempty"`
	ReturningGrace float64                `json:"returning_grace,omitempty"`
	Afterlife      *fieldRecovery         `json:"graveyard,omitempty"`
	Drops          []lootPile             `json:"loot,omitempty"`
	LootSerial     int                    `json:"loot_serial,omitempty"`
	AutoLoot       bool                   `json:"auto_loot,omitempty"`
	Studies        map[string]heroStudy   `json:"studies,omitempty"`
	RestedAt       int64                  `json:"rested_at,omitempty"`
	Profiles       map[string]profilePair `json:",omitempty"`
	calendar
	Tempest  bool `json:",omitempty"`
	Support  [3]supportCast
	Doctrine map[string]int `json:",omitempty"`
	fieldJournal
	LastLoot     []string          `json:"last_loot,omitempty"`
	LastLootGear string            `json:"last_loot_gear,omitempty"`
	Priorities   map[string]string `json:",omitempty"`
	Rescue       rescueState
	fieldGrowth
	Masteries map[string]masteryTrack
	Haste     float64
	Pool      emberPool
	Tide      *tidePulse `json:",omitempty"`
	Contract  *contractRun
	fieldRoster
	fieldStories
	fieldBank
	fieldQuests
	Version            int
	Progress           state
	Members            [3]point
	Leader             int
	Formation          string
	Facing             point
	Target             string
	Scouting           string `json:"scouting,omitempty"`
	Mana               [3]float64
	Attack             [3]float64
	Gold               int
	Foes               []foeState
	Cooldowns          map[string]float64
	Shield             float64
	Recovery           float64
	Casting            fieldCast
	CastID, CastTarget string
	Elapsed            float64
}

// A single user's input drives the simulated clock. There is no client
// timestamp, and idle browser tabs cannot run years of catch-up ticks.
type fieldSession struct {
	afflictions       map[string]string
	blessings         map[string]blessingDef
	blockedSeconds    float64
	bracedTraps       map[string]*patrolTrap
	restoredMessage   string
	dockSign          landingSign
	explored          map[mapCell]bool
	vale              []fieldRect
	valePatrols       map[string]bool
	lastPatrolInput   float64
	reins             *reinLesson
	rider             string
	graveyards        bool
	recentHits        [3]recoveryHit
	school            tradeSchool
	restedBonus       int
	natives           map[string]*nativeEncounter
	decisions         [3]string
	almanac           almanac
	vaultPaths        map[string]string
	quarryLanding     fieldSite
	reprise           bellPlan
	court             amberPlan
	posts             map[string]point
	handoffLine       *combatLine
	appearanceOptions []appearanceOption
	headwear          []headwearOption
	creating          bool
	rescue            rescuePlan
	contractBook      []contractDef
	engaging          string
	lootWalk          *lootPile
	heroes            []fieldHero
	storyDefs         []storyDef
	storyHosts        []fieldSite
	consoles          []fieldSite
	residents         []point
	helping           string
	helpCast          fieldCast
	supply            supplyUse
	rallying          bool
	gathering         string
	gatherCast        fieldCast
	economy           economyRules
	wild              wildRoads
	questBook         []questDef
	frameBook         []questDef
	siteScan          *siteScan
	frameBookSize     int
	bookScratch       []questDef
	classUtilities    map[string]classUtility
	classLessons      []classLesson
	drills            map[string]*masterDrill
	drillTargets      map[string]*masterDrill
	supplyLessons     []supplyLesson
	watchShift        watchShiftDef
	nursery           nurseryDef
	apiary            apiaryDef
	roost             roostDef
	conch             conchDef
	testimony         testimonyDef
	reedway           reedwayDef
	assay             assayDef
	sides             []*localSide
	homelandElites    map[string]*homelandElite
	flue              flueDef
	swarm             swarmDef
	quorum            quorumDef
	lift              liftDef
	choir             choirDef
	hearing           hearingDef
	grovewalk         grovewalkDef
	wage              wageDef
	plumb             plumbDef
	miningLesson      miningLesson
	leatherLesson     leatherLesson
	inkLesson         inkLesson
	workshopLessons   workshopLessons
	kiln              kilnOrder
	studiesB          journeymanOrders
	fishingLesson     fishingLesson
	herbLesson        herbLesson
	smithLesson       smithLesson
	secondToll        secondTollDef
	campLead          campLeadDef
	memories          []questDef
	*game
	rules     fieldRules
	world     fieldWorld
	siteIndex map[string]int
	services  serviceDirectory
	raw       json.RawMessage
	mesh      navMesh
	rideMesh  navMesh
	rideWalls []fieldRect
	expedition
	holdGuide   bool
	last, saved time.Time
	path        []point
	directions  turnCache
	direction   point
	pending     string
	detourHost  string
	meeting     questMeeting
	interrupted string
	events      []fieldEvent
	lootReceipt []string
	campPouch   string
	lootGear    string
	dirty       bool
}
