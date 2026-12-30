package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const fieldMaxMana = 100

func (g *game) newField(dir, path string) (*fieldSession, error) {
	return g.newFieldWithSeed(dir, path, 0)
}

func (g *game) newFieldWithSeed(dir, path string, seed int64) (*fieldSession, error) {
	return g.loadField(dir, path, seed, g.drillSeed)
}
func (g *game) loadField(dir, path string, seed int64, b []byte) (*fieldSession, error) {
	// Each expedition can have a different lineup. Never edit the legacy game.
	local := *g
	local.Company = slices.Clone(g.Company)
	f := &fieldSession{game: &local}
	if err := f.initRoster(dir); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "field_world.json"))
	if err != nil {
		return nil, err
	}
	f.raw = raw
	if err = json.Unmarshal(raw, &f.world); err != nil {
		return nil, err
	}
	f.vale = slices.Clone(f.world.Areas)
	f.valePatrols = make(map[string]bool, len(f.world.Patrols))
	for _, p := range f.world.Patrols {
		f.valePatrols[p.ID] = true
	}
	f.ridingClearance()
	rules, err := os.ReadFile(filepath.Join(dir, "field_combat.json"))
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(rules, &f.rules); err != nil {
		return nil, err
	}
	if err := f.initBlessings(dir); err != nil {
		return nil, err
	}
	for id, card := range careerCards(f.heroes) {
		m := f.rules.Maneuvers[id]
		if m.Name == "" || m.Icon == "" || m.Description == "" || m.UpgradeDescription == "" || m.Cost <= 0 || m.Cost > 100 || m.Cooldown <= 0 || m.Range < 0 {
			return nil, fmt.Errorf("invalid maneuver for %s", id)
		}
		if f.rules.StarterDefense[card.StarterArmor] < 1 {
			return nil, fmt.Errorf("missing starting defense for %s (%s)", card.Title, card.StarterArmor)
		}
	}
	for _, skill := range f.rules.Skills {
		if skill.Recovery < 0 || skill.Recovery > skill.Cooldown {
			return nil, fmt.Errorf("invalid recovery time for %q", skill.ID)
		}
	}
	if err = f.checkLinks(); err != nil {
		return nil, err
	}
	if err = f.checkTactics(); err != nil {
		return nil, err
	}
	if err = f.checkLevels(); err != nil {
		return nil, err
	}
	for _, hero := range f.heroes {
		s := f.rules.Ancestry[hero.ID]
		if s.ID == "" || s.Cooldown <= 0 || s.Seconds <= 0 || s.Radius <= 0 {
			return nil, fmt.Errorf("invalid ancestry skill for %q", hero.ID)
		}
	}
	for _, skill := range f.rules.Skills {
		if skill.Owner < 0 || skill.Owner >= enemyID || skill.ID == "" || skill.Cooldown <= 0 {
			return nil, fmt.Errorf("invalid field skill %q", skill.ID)
		}
	}
	f.expedition = expedition{fieldGrowth: fieldGrowth{CurveVersion: 1}, Version: 2, Formation: "wedge", Facing: point{1, 0}, Cooldowns: map[string]float64{}}
	// Geometry and actors must be restored from the same snapshot, including
	// a practice retry with no backing path. Read each adventure only once.
	if b == nil && path != "" {
		b, err = os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	f.Seed = seed
	if err = f.buildVault(dir, b); err != nil {
		return nil, err
	}
	if err = f.initStories(dir); err != nil {
		return nil, err
	}
	if err = f.initWatchShift(dir); err != nil {
		return nil, err
	}
	if err = f.initWeirSide(dir); err != nil {
		return nil, err
	}
	if err = f.initWeirReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initRoost(dir); err != nil {
		return nil, err
	}
	if err = f.initConch(dir); err != nil {
		return nil, err
	}
	if err = f.initTestimony(dir); err != nil {
		return nil, err
	}
	if err = f.initReedway(dir); err != nil {
		return nil, err
	}
	if err = f.initAssay(dir); err != nil {
		return nil, err
	}
	if err = f.initWage(dir); err != nil {
		return nil, err
	}
	if err = f.initCloisterSide(dir); err != nil {
		return nil, err
	}
	if err = f.initCloisterReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initPlumb(dir); err != nil {
		return nil, err
	}
	if err = f.initApiary(dir); err != nil {
		return nil, err
	}
	if err = f.initNursery(dir); err != nil {
		return nil, err
	}
	if err = f.initFlue(dir); err != nil {
		return nil, err
	}
	if err = f.initOrchardSide(dir); err != nil {
		return nil, err
	}
	if err = f.initOrchardReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initSwarm(dir); err != nil {
		return nil, err
	}
	if err = f.initGardenSide(dir); err != nil {
		return nil, err
	}
	if err = f.initGardenReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initQuorum(dir); err != nil {
		return nil, err
	}
	if err = f.initLodgeSide(dir); err != nil {
		return nil, err
	}
	if err = f.initLodgeReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initLift(dir); err != nil {
		return nil, err
	}
	if err = f.initPinesSide(dir); err != nil {
		return nil, err
	}
	if err = f.initPinesReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initChoir(dir); err != nil {
		return nil, err
	}
	if err = f.initTideSide(dir); err != nil {
		return nil, err
	}
	if err = f.initTideReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initHearing(dir); err != nil {
		return nil, err
	}
	if err = f.initGallerySide(dir); err != nil {
		return nil, err
	}
	if err = f.initGalleryReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initGrovewalk(dir); err != nil {
		return nil, err
	}
	if err = f.initFenSide(dir); err != nil {
		return nil, err
	}
	if err = f.initFenReturn(dir); err != nil {
		return nil, err
	}
	if err = f.initSecondToll(dir); err != nil {
		return nil, err
	}
	if err = f.initHerbLesson(dir); err != nil {
		return nil, err
	}
	if err = f.initFrontier(dir); err != nil {
		return nil, err
	}
	if err = f.initWild(dir); err != nil {
		return nil, err
	}
	if err = f.initRoadHunts(dir); err != nil {
		return nil, err
	}
	if err = f.initMasterDrills(dir); err != nil {
		return nil, err
	}
	if err = f.loadLocalJobs(dir, "rime_bells", "ridgeBells", &f.secondToll.cargo.Ridge); err != nil {
		return nil, err
	}
	if err = f.initAlmanac(dir); err != nil {
		return nil, err
	}
	if f.rules.Origin.Clear == "" {
		return nil, errors.New("missing origin dodge feedback")
	}
	for kind, spec := range f.rules.Foes {
		if spec.ClearEpicPercent < 0 || spec.ClearEpicPercent > 100 || !spec.Boss && spec.ClearEpicPercent > 0 {
			return nil, fmt.Errorf("invalid boss reward chance for %q", kind)
		}
		if spec.OrdinaryGearPercent < 0 || spec.OrdinaryGearPercent > 100 || spec.Boss && spec.OrdinaryGearPercent != 0 {
			return nil, fmt.Errorf("invalid ordinary gear multiplier for %q", kind)
		}
		if spec.GoldEvery < 0 || spec.GoldEvery > 100 {
			return nil, fmt.Errorf("invalid coin frequency for %q", kind)
		}
		if spec.GoldPiles < 0 || spec.GoldPiles > 0 && (spec.GoldPiles > spec.Gold || spec.GoldPiles > spec.GoldEvery || spec.GoldEvery%spec.GoldPiles != 0) {
			return nil, fmt.Errorf("invalid coin split for %q", kind)
		}
		if spec.GoldMultiplier < 0 || spec.GoldMultiplier > spec.GoldEvery || spec.GoldEvery > 1 && spec.GoldMultiplier == 0 {
			return nil, fmt.Errorf("invalid coin multiplier for %q", kind)
		}
		if spec.Projectile == "" && spec.Reach != 0 || spec.Projectile != "" && (spec.Reach <= foeMeleeReach || spec.Reach >= pursuitRange) {
			return nil, fmt.Errorf("invalid basic attack range for %q", kind)
		}
	}
	f.mesh = makeMesh(f.world.Areas, f.world.Blocks)
	if len(f.mesh) == 0 || len(f.rules.Skills) == 0 {
		return nil, errors.New("empty field")
	}
	if f.quarryLanding.Name == "" || !f.mesh.clear(f.quarryLanding.point, f.place("gateway").point) || !f.mesh.clear(f.quarryLanding.point, f.place(lift).point) {
		return nil, errors.New("invalid quarry return landing")
	}
	if spawn, _ := f.mesh.project(f.rules.Spawn); spawn != f.rules.Spawn {
		return nil, errors.New("blocked spawn")
	}
	for i := range f.Members {
		f.Members[i] = f.rules.Spawn
		f.Mana[i] = fieldMaxMana
	}
	seen := map[string]bool{}
	for _, p := range f.world.Patrols {
		spec, ok := f.rules.Foes[p.Kind]
		if !ok || g.data.MonsterByID(spec.Monster) == nil || p.ID == "" || seen[p.ID] || p.Level < 1 || p.BonusHP < 0 {
			return nil, fmt.Errorf("invalid patrol %q", p.ID)
		}
		if s := p.Opener; s != nil {
			if s.Cue != "" && s.Cue != "toll" && (s.Cue != "bolt" || spec.Projectile == "") {
				return nil, fmt.Errorf("invalid opening cue for %q", p.ID)
			}
			if s.FollowOnCrowd && (p.FollowUp == nil || s.VolleyBeyond != 0 || s.FollowOnBlock || s.MusterVolley != "") {
				return nil, fmt.Errorf("invalid crowd follow-up for %q", p.ID)
			}
			if (s.FollowOnBlock || s.MusterVolley != "") && p.FollowUp == nil {
				return nil, fmt.Errorf("missing follow-up on block for %q", p.ID)
			}
			if s.VolleyBeyond != 0 && (s.VolleyBeyond < foeMeleeReach || s.VolleyBeyond >= s.Reach || p.FollowUp == nil || spec.Projectile == "" || s.FollowOnBlock || s.MusterVolley != "") {
				return nil, fmt.Errorf("invalid ranged follow-up for %q", p.ID)
			}
			if s.NextAttack < 0 || s.NextAttack > spec.Interval {
				return nil, fmt.Errorf("invalid attack delay for %q", p.ID)
			}
			if s.CrowdDrain < 0 || s.CrowdDrain > fieldMaxMana || (s.CrowdDrain != 0 && s.CrowdPower == 0) {
				return nil, fmt.Errorf("invalid crowd drain for %q", p.ID)
			}
			if s.CrowdPower < 0 || s.CrowdPower > f.rules.Tempest.Overlap {
				return nil, fmt.Errorf("invalid crowd power for %q", p.ID)
			}
			if s.Landing != 0 && (s.Travel <= 0 || s.Landing < landingClearance || s.Landing > min(foeMeleeReach, s.Radius)) {
				return nil, fmt.Errorf("invalid landing distance for %q", p.ID)
			}
			if p.Trap != nil || s.Impact < 0 || s.Name == "" || s.Name == spec.Cast || s.Warning == "" || s.Reach < max(foeMeleeReach, spec.Reach) || s.Radius <= 0 || s.Travel < 0 || s.Windup <= s.Travel || s.Recovery <= 0 || spec.Release == "" || len(spec.Phases) > 0 || (s.Travel > 0 && spec.Projectile != "") {
				return nil, fmt.Errorf("invalid opener for %q", p.ID)
			}
		}
		var aimRadius float64
		if p.Opener != nil && p.Opener.Travel == 0 {
			aimRadius = p.Opener.Radius
		} else if p.Trap != nil {
			aimRadius = p.Trap.Opener.Radius
		}
		if p.AssistRange != 0 && (p.Group == "" || p.AssistRange < patrolAssistRange || p.AssistRange > pursuitRange) {
			return nil, fmt.Errorf("invalid patrol assist range for %q", p.ID)
		}
		if p.AimInside < 0 || p.AimInside > 0 && p.AimInside >= aimRadius {
			return nil, fmt.Errorf("invalid patrol aim for %q", p.ID)
		}
		if s := p.FollowUp; s != nil && s.Cue != "" {
			validCue := p.Opener != nil && (s.Cue == "scatter" && p.Opener.Cue == "bolt" ||
				s.Cue == "toll_shards" && p.Opener.Cue == "toll" ||
				s.Cue == "rigging_echo" && p.Opener.Cue == "" && spec.Release == "dive" && p.Opener.FollowOnBlock)
			if !validCue {
				return nil, fmt.Errorf("invalid follow-up cue for %q", p.ID)
			}
		}
		if s := p.FollowUp; s != nil && (s.CrowdPower < 0 || s.CrowdPower > f.rules.Tempest.Overlap || s.Impact < 0 || p.Opener == nil || s.Name == "" || s.Name == p.Opener.Name || s.Name == spec.Cast || s.Warning == "" || s.Windup <= 0 || s.Radius <= 0) {
			return nil, fmt.Errorf("invalid patrol follow-up for %q", p.ID)
		}
		if trap := p.Trap; trap != nil {
			if trap.Opener.Name == trap.FollowUp.Name || len(spec.Phases) > 0 || spec.Release == "" {
				return nil, fmt.Errorf("invalid patrol trap for %q", p.ID)
			}
			if trap.CounterThreats < 0 || trap.CounterThreats > len(f.Progress.HP) || trap.CounterThreats > 0 && !trap.CounterOnBrace {
				return nil, fmt.Errorf("invalid brace threat count for %q", p.ID)
			}
			if trap.RearReach < 0 || trap.RearReach > 0 && (!trap.CounterOnBrace || trap.RearReach <= trap.FollowUp.Radius) {
				return nil, fmt.Errorf("invalid counter reach for %q", p.ID)
			}
			if trap.BracePercent < 0 || trap.BracePercent >= 100 || trap.BraceBelow < 0 || trap.BraceBelow > 100 || (trap.BracePercent == 0) != (trap.BraceBelow == 0) || trap.CounterOnBrace && trap.BraceBelow == 0 {
				return nil, fmt.Errorf("invalid brace for %q", p.ID)
			}
			if trap.BracePercent > 0 {
				if f.bracedTraps == nil {
					f.bracedTraps = make(map[string]*patrolTrap)
				}
				f.bracedTraps[p.ID] = trap
			}
			for _, strike := range []patrolStrike{trap.Opener, trap.FollowUp} {
				if strike.CrowdPower < 0 || strike.CrowdPower > f.rules.Tempest.Overlap || strike.Impact < 0 || strike.Name == "" || strike.Warning == "" || strike.Windup <= 0 || strike.Radius <= 0 || strike.Name == spec.Cast {
					return nil, fmt.Errorf("invalid patrol strike for %q", p.ID)
				}
			}
		}
		seen[p.ID] = true
		for _, phase := range spec.Phases {
			if phase.Frequency < 2 || phase.Windup <= 0 || phase.Radius <= 0 || phase.Interval <= 0 {
				return nil, fmt.Errorf("invalid phase for %q", p.ID)
			}
		}
		hp := spec.HP + patrolLevelHealth(p.Level) + p.BonusHP
		if strings.HasPrefix(p.ID, "origin_") {
			o := f.rules.Origin
			if p.Level > len(o.MinimumHP) || o.MinimumHP[p.Level-1] <= 0 || o.Damage[p.Level-1] <= 0 || o.Health <= 0 {
				return nil, fmt.Errorf("invalid homeland combat tier for %q", p.ID)
			}
			hp = max(o.MinimumHP[p.Level-1], int(float64(hp)*o.Health))
		}
		if p.Name != "" {
			spec.Name = p.Name
		}
		if p.Livery != "" {
			if _, err := strconv.ParseUint(p.Livery, 16, 24); err != nil || len(p.Livery) != 6 {
				return nil, fmt.Errorf("invalid livery for patrol %q", p.ID)
			}
		}
		f.Foes = append(f.Foes, foeState{fieldEnemy: fieldEnemy{point: p.point, ID: p.ID, Name: spec.Name, Kind: p.Kind, Level: p.Level, HP: hp, MaxHP: hp, Aggro: spec.Aggro}})
	}
	if f.drills != nil {
		for i := range f.Foes {
			f.holdDrill(&f.Foes[i])
		}
	}
	if err = f.checkTernWatch(); err != nil {
		return nil, err
	}
	f.prepareFreight()
	f.prepareWatchBats()
	f.prepareSnapclaws()
	f.prepareEcho()
	f.prepareMudfish()
	f.prepareScavenger()
	f.prepareKites()
	f.prepareHomelandElites()
	f.prepareGrateThief()
	f.prepareStoneMites()
	f.prepareSilkHunter()
	f.prepareTollLookout()
	f.endRope("")
	if err = f.initClassUtilities(dir); err != nil {
		return nil, err
	}
	if err = f.initMiningLesson(dir); err != nil {
		return nil, err
	}
	if err = f.initKilnOrder(dir); err != nil {
		return nil, err
	}
	if err = f.initWorkshopLessons(dir); err != nil {
		return nil, err
	}
	for _, site := range f.world.Sites {
		switch {
		case site.Handle != nil:
			f.consoles = append(f.consoles, site)
		case site.storyHost() && (f.wage.watch == nil || site.ID != f.wage.watch.Find.Site):
			f.storyHosts = append(f.storyHosts, site)
			f.residents = append(f.residents, site.point)
		case site.Prop == "npc" && (site.Kind == "wild" || site.Kind == "merchant" || site.Kind == "toll"):
			f.residents = append(f.residents, site.add(point{Z: wildernessResidentOffsetZ}))
		case site.Kind == "npc" || site.Kind == "merchant":
			f.residents = append(f.residents, site.point)
		}
	}
	if err = f.initInkLesson(dir); err != nil {
		return nil, err
	}
	if err = f.initEconomy(dir); err != nil {
		return nil, err
	}
	if d := f.flue.eaves; d != nil {
		if err = d.register(f, f.flue.Home); err != nil {
			return nil, err
		}
	}
	phase := 0
	for i := range f.world.Patrols {
		p := &f.world.Patrols[i]
		if p.OwnPace {
			if p.PacePhase <= 0 {
				return nil, fmt.Errorf("missing independent patrol phase for %q", p.ID)
			}
			continue
		}
		if i != phase && p.PacePhase == 0 {
			p.PacePhase = float64(phase)
		}
		phase++
	}
	if err = f.classUtilities[f.rules.Tracking.Hunter].trail.checkTrails(f); err != nil {
		return nil, err
	}
	if err = f.checkPierSupply(); err != nil {
		return nil, err
	}
	if err = f.checkRoadXP(); err != nil {
		return nil, err
	}
	if err = f.initFrontierLevels(); err != nil {
		return nil, err
	}
	if err = f.initRounds(dir); err != nil {
		return nil, err
	}
	if f.rules.SupplyReach <= 0 {
		return nil, errors.New("invalid supply reach")
	}
	if !f.rules.RoadRecovery.valid() {
		return nil, errors.New("invalid road recovery")
	}
	mana := f.rules.ManaRecovery
	if mana.Casting <= 0 || mana.Full < mana.Casting || mana.Seconds <= 0 {
		return nil, errors.New("invalid mana recovery")
	}
	rally := f.rules.Rally
	if rally.Level < 1 || rally.Level > len(f.rules.Levels) || rally.Mana <= 0 || rally.Mana > fieldMaxMana || rally.Seconds <= 0 || rally.Reach <= 0 || rally.Cooldown < rally.Seconds {
		return nil, errors.New("invalid battle rally")
	}
	if err = f.checkResonance(); err != nil {
		return nil, err
	}
	if err = f.checkTempest(); err != nil {
		return nil, err
	}
	if err = f.checkWild(); err != nil {
		return nil, err
	}
	if err = f.checkHollows(); err != nil {
		return nil, err
	}
	if err = f.checkMastery(); err != nil {
		return nil, err
	}
	if err = f.initConfluence(dir); err != nil {
		return nil, err
	}
	if err = f.initContracts(dir); err != nil {
		return nil, err
	}
	if err = f.initQuests(dir); err != nil {
		return nil, err
	}
	if err = f.initClassLessons(dir); err != nil {
		return nil, err
	}
	if err = f.initCampLead(dir); err != nil {
		return nil, err
	}
	if err = f.initSupplyLessons(dir); err != nil {
		return nil, err
	}
	f.siteIndex = make(map[string]int, len(f.world.Sites))
	for i := len(f.world.Sites) - 1; i >= 0; i-- {
		f.siteIndex[f.world.Sites[i].ID] = i
	}
	f.indexServices()
	if b == nil {
		f.ExplicitOffers = true
		f.PriorWages = make(map[string]bool)
		f.LocalPatrols = true
		return f.startField()
	}
	saved := expedition{fieldBank: f.fieldBank, fieldQuests: f.fieldQuests}
	if err = f.decodeExpedition(b, &saved); err != nil {
		return nil, err
	}
	legacyStory := saved.StoryEdition == 0
	switch saved.Version {
	case 1:
		// Only a copy of the legacy save is supplied by the launcher. Resolve
		// obsolete turn-based combat by returning the party to camp.
		var old state
		if err = json.Unmarshal(b, &old); err != nil || !g.valid(old) {
			return nil, errors.New("invalid legacy expedition")
		}
		old.EnemyHP = 0
		old.Message = "Welcome back to camp."
		f.Progress = old
		f.CurveVersion = 0
		if err = f.migrateLevels(&f.expedition); err != nil {
			return nil, err
		}
		f.Masteries = nil
		f.fieldRoster = fieldRoster{}
		if err = f.loadRoster(&f.fieldRoster, old.Size); err != nil {
			return nil, err
		}
	case 2:
		f.restoredMessage = saved.Progress.Message
		if !f.validCalendar(saved.calendar) {
			return nil, errors.New("invalid expedition calendar")
		}
		if err = f.migrateLevels(&saved); err != nil {
			return nil, err
		}
		f.fieldGrowth = saved.fieldGrowth
		f.Progress = saved.Progress
		if err = f.loadRoster(&saved.fieldRoster, saved.Progress.Size); err != nil {
			return nil, err
		}
		if err = f.checkTide(&saved); err != nil {
			return nil, err
		}
		if err = f.validateContract(&saved); err != nil {
			return nil, err
		}
		if err = f.checkSchool(&saved); err != nil {
			return nil, err
		}
		if err = f.checkRest(&saved); err != nil {
			return nil, err
		}
		if err = f.secondToll.collar.validateMarks(saved.Marks); err != nil {
			return nil, err
		}
		if err = f.secondToll.line.validateMarks(saved.Marks); err != nil {
			return nil, err
		}
		if err = f.checkExpedition(&saved); err != nil {
			return nil, err
		}
		f.migrateHunts(&saved)
		// Prologues gate recruiting, not the legacy battle count.
		check := saved.Progress
		check.Wins = max(check.Wins, check.Size-1)
		check.Battles = max(check.Battles, check.Wins)
		if check.XP < 0 || !f.valid(f.statsFor(check, saved.Lineup, saved.Masteries)) || saved.Leader < 0 || saved.Leader >= saved.Progress.Size || saved.Cooldowns == nil {
			return nil, errors.New("invalid field save")
		}
		if left := saved.Cooldowns[soloHealingPause]; left < 0 || left > f.rules.ManaRecovery.Seconds {
			return nil, errors.New("invalid solo healing pause")
		}
		for _, h := range f.heroes {
			if left := saved.Cooldowns[partyHealingKey+h.ID]; left < 0 || left > f.rules.ManaRecovery.Seconds {
				return nil, errors.New("invalid party healing pause")
			}
		}
		if left := saved.Cooldowns["rally"]; left > f.rules.Ancestry["alden"].Cooldown && saved.Cooldowns[rescueCooldown] == 0 {
			saved.Cooldowns[rescueCooldown] = left
			delete(saved.Cooldowns, "rally")
		}
		// Reconcile by stable id when art and patrol positions change.
		for i, next := range f.Foes {
			for _, old := range saved.Foes {
				if old.ID == next.ID && saved.Contract.owns(old.ID) {
					f.Foes[i] = old
					break
				}
				if old.ID == next.ID && old.Kind == next.Kind {
					old.point, _ = f.mesh.project(old.point)
					old.Level, old.Name, old.Aggro = next.Level, next.Name, next.Aggro
					untouched := old.HP > 0 && old.HP == old.MaxHP && !old.Chasing && !old.Returning
					old.MaxHP = next.MaxHP
					if trap := f.bracedTraps[old.ID]; trap != nil && trap.CounterOnBrace && old.Cast == trap.FollowUp.Name {
						old.BraceSpent = true
					}
					f.applyTide(&old, saved.Rescue)
					if saved.Hunting[old.ID] > 0 {
						f.economy.Hunts.apply(&old)
					}
					if untouched {
						old.HP = old.MaxHP
					} else {
						old.HP = min(old.HP, old.MaxHP)
					}
					f.Foes[i] = old
					break
				}
			}
		}
		if saved.Seed == 0 {
			saved.Seed = f.Seed
		}
		saved.Foes = f.Foes
		f.expedition = saved
		f.checkTrail()
		f.prepareFreight()
		f.prepareWatchBats()
		f.prepareSnapclaws()
		f.prepareEcho()
		f.prepareMudfish()
		f.prepareScavenger()
		f.prepareKites()
		f.prepareHomelandElites()
		f.prepareGrateThief()
		f.prepareStoneMites()
		f.prepareSilkHunter()
		f.prepareTollLookout()
		f.resumeStoryPatrol(f.story(f.soloID()))
		f.restoreQuestGuardians()
		f.preserveLegacyOrders()
		if err = f.restoreArmor(); err != nil {
			return nil, err
		}
		for i, p := range f.Members {
			f.Members[i], _ = f.mesh.project(p)
		}
		f.LootSerial = max(0, f.LootSerial)
		for i, drop := range f.Drops {
			f.Drops[i].point, _ = f.mesh.project(drop.point)
			if suffix, ok := strings.CutPrefix(drop.ID, "drop-"); ok {
				if serial, err := strconv.Atoi(suffix); err == nil && serial > f.LootSerial && suffix == strconv.Itoa(serial) {
					f.LootSerial = serial
				}
			}
		}
	default:
		return nil, errors.New("unknown expedition save version")
	}
	f.retirePickedDrops()
	f.restorePayouts()
	f.migrateOffers()
	f.migratePatrols()
	f.resumeCompanyHunts()
	f.restoreFirstSteps()
	f.migrateMastery()
	if f.Studies == nil && (f.chooseFounder || f.Founder != "") {
		f.openSchool()
	}
	// Older journeys could persist their last chapter before returning home.
	// Finish the handoff without repeating the chapter's rewards. A replay
	// can have a completion mark while its current chapter is still underway.
	if id := f.soloID(); id != "" {
		d := f.story(id)
		complete := len(d.Steps) > 0 && f.Chapters[id] == len(d.Steps)
		if complete || legacyStory && f.Marks["legacy_council:"+id] > 0 {
			var gear fieldItem
			if complete {
				gear = f.chronicleReward(d)
			}
			f.finishSolo(id)
			f.warp(f.rules.Spawn)
			f.Progress.Message = "Journey complete. Your company is back at camp."
			if gear.ID != "" {
				paid := f.receipt(d.Name, 0, 0, gear.Name, "")
				paid.GearID, paid.GearHeroID = gear.ID, id
				f.Progress.Message += " • " + gear.Name
			}
			if complete {
				f.bringGuardianLoot(d)
			}
		}
	}
	if !f.restoreGraveyard() {
		return nil, errors.New("invalid graveyard state")
	}
	if f.Progress.HP[f.Leader] == 0 {
		for i := range f.Progress.Size {
			if f.Progress.HP[i] > 0 {
				f.transferCast(i)
				f.transferLeadership(i)
				break
			}
		}
	}
	f.resumeSupply()
	return f, nil
}

func (f *fieldSession) save(path string) error {
	return f.writeSave(path, os.Rename)
}

func (f *fieldSession) writeSave(path string, publish func(string, string) error) error {
	if f.creating {
		return errors.New("choose a founder before saving")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".field-*")
	if err != nil {
		return err
	}
	defer func() {
		if e := os.Remove(tmp.Name()); e != nil && !errors.Is(e, os.ErrNotExist) {
			log.Printf("clean field save: %v", e)
		}
	}()
	saved := f.expedition
	if a := f.supply; a.id != "" && a.Remaining > 0 {
		saved.RecoveryUse = &savedSupply{Recipient: a.recipient, Patient: a.patient, ID: a.id, Hero: a.hero, Origin: a.origin, Remaining: a.Remaining, Duration: a.Duration}
	}
	if err = errors.Join(json.NewEncoder(tmp).Encode(saved), tmp.Close()); err != nil {
		return err
	}
	return publish(tmp.Name(), path)
}

type fieldAPI struct {
	http.Handler
	arrival   func() (origin string, returning bool)
	warmShelf func(context.Context)
}

func (g *game) fieldHandler(sharedDir, savePath string) (*fieldAPI, error) {
	f, err := g.newField(sharedDir, savePath)
	if err != nil {
		return nil, err
	}
	// Drills always start from the same bytes. No autosave, copies or
	// alternate companies can write through to the practice fixture.
	attempt := 0
	base := savePath
	if g.drillSeed != nil {
		base = ""
		attempt = 1
	}
	saves := newShelf(g, sharedDir, base, f)
	clock := newPlayClock(os.Stderr, os.Getenv("KITHLANDS_PLAY_CLOCK"))
	clockSlot := -1
	var lock sync.Mutex
	var output fieldOutput
	mux := http.NewServeMux()
	mux.Handle("POST /preferences", preferences(base))
	mux.HandleFunc("POST /step", func(w http.ResponseWriter, r *http.Request) {
		var cmd fieldCommand
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&cmd); err != nil {
			http.Error(w, "invalid field command", http.StatusBadRequest)
			return
		}
		lock.Lock()
		defer lock.Unlock()
		query := r.URL.Query()
		pages := query.Get("pages") == "1"
		slot, ok := saves.slot(query.Get("slot"), pages)
		if !ok {
			http.Error(w, "unknown adventure", http.StatusBadRequest)
			return
		}
		if clock != nil && (slot != clockSlot || query.Has("list") || cmd.DeleteSave != nil) {
			clock.resetJourney()
			clockSlot = slot
		}
		if deletion := cmd.DeleteSave; deletion != nil {
			if !query.Has("slot") || !query.Has("list") || query.Has("copy") || cmd.Action != "" || saves.deleteSave(slot, deletion.Name, deletion.Revision) != nil {
				http.Error(w, "Deletion declined. Check your saves again.", http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		saves.removal[slot].revision = ""
		if attempt > 0 && cmd.Init && cmd.Action == "retry-drill" && !query.Has("list") {
			replay, err := g.newField(sharedDir, "")
			if err != nil {
				http.Error(w, "Could not restart the drill.", http.StatusConflict)
				return
			}
			saves.sessions[0] = replay
			attempt++
			cmd = fieldCommand{Init: true}
		}
		f, err := saves.open(slot)
		if err != nil {
			http.Error(w, "Could not open that adventure.", http.StatusConflict)
			return
		}
		savePath := saves.path(slot)
		if query.Has("list") {
			// Flush the active company's departure before saving or copying it.
			if !f.creating {
				f.settleRest(time.Now())
			}
			if query.Has("copy") {
				if err := saves.duplicate(f, query.Get("copy"), pages); err != nil {
					http.Error(w, "Choose an empty adventure slot.", http.StatusConflict)
					return
				}
			}
			f.holdGuide = true
			f.last = time.Time{}
			saves.list(w, f, savePath, pages)
			return
		}
		now := time.Now()
		if cmd.Init || cmd.ResumeMenu || attempt > 0 && cmd.ResumeDrill {
			f.last = time.Time{}
		}
		f.graveyards = attempt == 0
		if attempt == 0 && !f.creating && f.remoteQuestAction(cmd.Action) {
			cmd.Action = ""
			f.Progress.Message = "Move closer to interact."
		}
		f.holdGuide = f.holdGuide || cmd.Init
		creating := f.creating
		defer output.release()
		frame := f.stepInto(cmd, now, &output)
		if clock != nil {
			if creating || f.creating || attempt > 0 {
				clock.pause()
			} else {
				clock.observe(now, cmd, &frame, f.hero(f.Lineup[f.Leader]).ClassID, f.playTotals())
			}
		}
		f.holdGuide = cmd.Init
		if g.trialReport != nil && f.TrialReserveID != "" {
			frame.TrialXP = g.trialReport(f)
		}
		frame.DrillAttempt = attempt
		frame.StepLimit = maxFieldStep
		if cmd.Init {
			frame.StepLimit = 0
			f.last = time.Time{}
		}
		if !f.creating && savePath != "" && (creating || f.dirty || now.Sub(f.saved) >= time.Second*2) {
			publish := os.Rename
			if creating {
				publish = os.Link
			}
			if err := f.writeSave(savePath, publish); err != nil {
				if creating {
					saves.sessions[slot] = nil
					if errors.Is(err, os.ErrExist) {
						saves.conflicts[slot] = true
						http.Error(w, "Another company took this slot. Restart to reload it.", http.StatusConflict)
					} else {
						http.Error(w, "Could not save the new adventure.", http.StatusInternalServerError)
					}
					return
				}
				log.Printf("field save: %v", err)
				frame.Message = "Save failed. Check available disk space."
			} else {
				f.saved = now
				f.dirty = false
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := writeField(w, r, frame); err != nil {
			log.Printf("field response: %v", err)
		}
	})
	return &fieldAPI{Handler: mux, warmShelf: func(ctx context.Context) { saves.warm(ctx, &lock) }, arrival: func() (string, bool) {
		lock.Lock()
		defer lock.Unlock()
		party := saves.sessions[0]
		if party == nil || party.creating {
			return "", false
		}
		at := party.anchor()
		if party.Contract == nil {
			here := func(area fieldRect) bool { return area.inside(at) }
			if slices.ContainsFunc(party.secondToll.walk.Areas, here) {
				return "ropewalk", true
			}
			if slices.ContainsFunc(party.vale, here) {
				return "vale", true
			}
		}
		for i := range party.storyDefs {
			home := &party.storyDefs[i]
			center := home.Start.X + 1 - home.Points[0].X
			if math.Abs(at.X-center) < 48 {
				return home.ID, true
			}
		}
		return "", true
	}}, nil
}

const combatStep = 0.05
const maxFieldStep = 0.4
const gatheringInterrupted = "Interrupted by movement · Stand still until the bar fills."

func (f *fieldSession) anchor() point { return f.Members[f.Leader] }

type mapCell [2]int16

func (f *fieldSession) chartPosition(frame *fieldFrame, acknowledged int) {
	if frame.Creating {
		return
	}
	if f.explored == nil {
		f.explored = make(map[mapCell]bool, len(f.Surveyed))
		for _, cell := range f.Surveyed {
			f.explored[cell] = true
		}
	}
	p := f.anchor()
	cell := mapCell{int16(math.Floor(p.X / 4)), int16(math.Floor(p.Z / 4))}
	if !f.explored[cell] {
		f.explored[cell] = true
		f.Surveyed = append(f.Surveyed, cell)
	}
	if len(frame.World) != 0 || acknowledged < 0 || acknowledged > len(f.Surveyed) {
		acknowledged = 0
	}
	frame.SurveyRev = len(f.Surveyed)
	frame.Surveyed = f.Surveyed[acknowledged:]
}

func (f *fieldSession) drillOrder(id string) *drillCounter {
	reply := &drillCounter{Target: f.Target, Result: "unavailable"}
	e := f.foe(f.Target)
	if e != nil && liveBlast(e) {
		reply.Cast = e.Cast
	}
	first := len(f.events)
	f.cast(id)
	for _, event := range f.events[first:] {
		if event.Kind != id {
			continue
		}
		if id == "interrupt" && event.Target == reply.Target {
			reply.Result = "hit"
			if event.StoppedCast != "" && event.StoppedCast == reply.Cast {
				reply.Result = "stopped"
			}
		} else if id == "guard" {
			reply.Result = "shield"
			if reply.Cast != "" && f.threatensParty(e) {
				if f.Shield <= e.Remaining {
					reply.Result = "early"
				} else if f.guardCoversCast(f.ability(f.tacticSkill(id)), e) {
					reply.Result = "covered"
				}
			}
		}
	}
	return reply
}

func (f *fieldSession) step(c fieldCommand, now time.Time) fieldFrame {
	return f.stepInto(c, now, &fieldOutput{})
}

func (f *fieldSession) stepInto(c fieldCommand, now time.Time, out *fieldOutput) (result fieldFrame) {
	defer f.chartPosition(&result, c.SurveyRev)
	if f.TalentPlan != nil && f.TalentPlan.pending != nil {
		defer f.expireTalentChoice()
	}
	if c.Roadmap != "" {
		defer func() {
			for _, hero := range result.Roster {
				if hero.ID == c.Roadmap && hero.Talents != nil && !result.Creating {
					hero.Talents.Roadmap = f.abilityRoadmap(hero.ID)
					break
				}
			}
		}()
	}
	if c.ReadStory != "" {
		defer func() {
			for i, hero := range result.Roster {
				if hero.ID == c.ReadStory && hero.VisitOpen {
					d := f.story(hero.ID)
					result.Roster[i].History = f.finishedNotes(d)
					break
				}
			}
		}()
	}
	priorMembers, priorRider := f.Members, f.rider
	dt := min(maxFieldStep, max(0.0, now.Sub(f.last).Seconds()))
	if f.last.IsZero() {
		dt = 0
	}
	f.last = now
	f.restedBonus = 0
	f.lootReceipt = nil
	f.campPouch = ""
	f.lootGear = ""
	defer func() {
		result.CampPouch = f.campPouch
		if len(f.lootReceipt) > 0 {
			f.LastLoot = slices.Clone(f.lootReceipt)
			f.LastLootGear = f.lootGear
			result.LastLootGear = f.LastLootGear
			f.dirty = true
			result.LootReceipt = f.lootReceipt
		}
	}()
	if f.creating {
		frame := f.creationStep(c)
		if !f.creating {
			f.RestedAt = max(0, now.Unix())
		}
		return frame
	}
	f.settleRest(now)
	if f.departed() {
		f.recoverStep(c, dt)
		return f.frameInto(c.Init, out)
	}
	if strings.HasPrefix(c.Action, "recovery:") {
		c.Action = ""
	}
	if strings.HasPrefix(c.Action, "create:") {
		c = fieldCommand{Init: true}
	}
	f.grow()
	if action, ok := strings.CutPrefix(c.Action, "sky:"); ok {
		f.skyAction(action)
		c.Action = ""
	}
	if c.Action == "loot-auto:on" || c.Action == "loot-auto:off" {
		f.AutoLoot = c.Action == "loot-auto:on"
		f.Progress.Message = "Auto-loot off"
		if f.AutoLoot {
			f.Progress.Message = "Auto-loot on • Select a corpse to take all."
		}
		f.dirty = true
		c.Action = ""
	}
	if bagPreference(c.Action) {
		f.commerce(c.Action)
		c.Action = ""
	} else if strings.HasPrefix(c.Action, "examine:") {
		f.examineWayside(c.Action)
		c.Action = ""
	} else if f.journalAction(c.Action) {
		c.Action = "" // Changing display preferences must not interrupt gathering.
	}
	f.events = []fieldEvent{}
	if victim, ok := strings.CutPrefix(c.Target, "attacker:"); ok {
		c.Target = f.nextAttacker(victim)
	}
	if f.ReturningGrace > 0 && (c.Action != "" || c.Target != "" && c.Target != "clear" || c.Order != nil) {
		f.endGrace()
	}
	f.direction = point{c.DX, c.DZ}
	if f.direction.dist(point{}) > 1 {
		f.direction = point{}.toward(f.direction, 1)
	}
	if c.Leader != nil && *c.Leader >= 0 && *c.Leader < f.Progress.Size && f.Progress.HP[*c.Leader] > 0 && f.Leader != *c.Leader {
		f.lastPatrolInput = f.Elapsed
		f.passWatch(*c.Leader)
		f.handoff(*c.Leader)
		f.resumeMarch()
	}
	if c.Order != nil {
		f.command(*c.Order)
	}
	if c.Formation == "wedge" || c.Formation == "column" || c.Formation == "spread" {
		f.orderFormation(c.Formation)
	}
	if request, ok := strings.CutPrefix(c.Action, "mount:"); ok {
		f.mountAction(request)
		c.Action = ""
	} else if f.rider != "" && !f.mountedAction(c.Action) {
		f.rider = ""
	}
	if id, ok := strings.CutPrefix(c.Action, "quest:"); ok {
		c.Action = "talk:" + strings.TrimPrefix(id, "accept:")
	}
	if f.helping != "" && (c.Go || c.Target != "" || c.Order != nil) {
		f.cancelHelp()
	}
	if c.TalkPlace != "" && !c.Go && f.direction == (point{}) && f.skyReport().Place == c.TalkPlace {
		f.path = nil
		f.pending, f.engaging = "", ""
	}
	if c.InspectLoot != "" && !c.Go && f.direction == (point{}) {
		for _, pile := range f.Drops {
			if pile.ID == c.InspectLoot && f.inReach(pile.point) {
				f.path = nil
				f.pending, f.engaging = "", ""
				break
			}
		}
	}
	if f.lootWalk != nil {
		if c.StopLoot == f.lootWalk.ID {
			f.path = nil
		}
		if len(f.path) == 0 || f.direction != (point{}) || c.Go || strings.HasPrefix(c.Action, "use:") || strings.HasPrefix(c.Action, "engage:") {
			f.lootWalk = nil
		}
	}
	if f.direction != (point{}) || c.Go || strings.HasPrefix(c.Action, "use:") {
		f.interrupted = ""
		f.detourHost = ""
		f.meeting = questMeeting{}
	}
	if f.direction != (point{}) {
		f.path = nil
		f.pending = ""
	} else if c.Go {
		f.path = f.groundRoute(c.point)
		f.pending = ""
	}
	if f.direction != (point{}) || c.Go || strings.HasPrefix(c.Action, "use:") || c.Target != "" && c.Target != f.engaging {
		if f.engaging != "" && !c.Go {
			f.path = nil
		}
		f.engaging = ""
	}
	// Repeated taps on the same site must not restart a running channel.
	if a := f.supply; a.recipient != "" && c.Action == "consume:"+a.id+":"+a.hero+":"+a.recipient {
		c.Action = ""
	}
	if f.supply.Cast != "" && (c.Action != "" || c.Go || f.direction != (point{}) || f.supply.hero != f.Lineup[f.Leader]) {
		f.stopSupply()
	}
	if f.helping != "" && c.Action == "help-up:"+f.helping {
		c.Action = ""
	}
	if f.helping != "" && (f.direction != (point{}) || c.Go || c.Action != "" || f.rider != "") {
		f.cancelHelp()
		f.Progress.Message = "Help interrupted."
	}
	if f.gathering != "" && c.Action == "use:"+f.gathering {
		c.Action = ""
	}
	if f.direction != (point{}) || c.Go || c.Action != "" {
		if f.gathering != "" && c.Action == "" {
			f.Progress.Message = gatheringInterrupted
		}
		f.gathering = ""
		f.gatherCast = fieldCast{}
	}
	f.selectTarget(c.Target)
	ordered := c.Order != nil || c.Action != "" || c.Target != "" && f.Target != "" && f.Target != f.Scouting
	if ordered || c.Go || f.direction != (point{}) || len(f.path) > 0 {
		f.lastPatrolInput = f.Elapsed
	}
	var pendingGuard []string
	var counter *drillCounter
	if id, ok := strings.CutPrefix(c.Action, "approach-loot:"); ok {
		f.approachLoot(id)
	} else if request, ok := strings.CutPrefix(c.Action, "loot:"); ok {
		f.lootReceipt = f.takeLoot(request)
	} else if id, ok := strings.CutPrefix(c.Action, "engage:"); ok {
		f.engage(id)
	} else if id, ok := strings.CutPrefix(c.Action, "talk:"); ok {
		if f.openQuestTopic(id) {
			f.direction = point{}
			f.path = nil
			f.pending = ""
			f.engaging = ""
			f.interrupted = ""
			f.detourHost = ""
		}
	} else if id, ok := strings.CutPrefix(c.Action, "use:"); ok {
		f.useSite(id)
	} else if ticket, ok := strings.CutPrefix(c.Action, "coach:"); ok {
		f.boardCoach(ticket)
	} else if mode, ok := strings.CutPrefix(c.Action, "difficulty:"); ok {
		f.setDifficulty(mode)
	} else if choice, ok := strings.CutPrefix(c.Action, "mastery:"); ok {
		f.chooseMastery(choice)
	} else if args, ok := strings.CutPrefix(c.Action, "resume-bond:"); ok {
		f.resumeBond(args)
	} else if args, ok := strings.CutPrefix(c.Action, "join-class:"); ok {
		f.joinAsClass(args)
	} else if id, ok := strings.CutPrefix(c.Action, "swap:"); ok {
		f.swap(id)
	} else if id, ok := strings.CutPrefix(c.Action, "contract:"); ok {
		f.contractCommand(id)
	} else if strings.HasPrefix(c.Action, "trial:") {
		f.trialAction(c.Action)
	} else if strings.HasPrefix(c.Action, "story:") {
		f.storyAction(c.Action)
	} else if strings.HasPrefix(c.Action, "class:") {
		f.changeClass(strings.TrimPrefix(c.Action, "class:"))
	} else if args, ok := strings.CutPrefix(c.Action, "style:"); ok {
		f.restyle(args)
	} else if strings.HasPrefix(c.Action, "frontier:") {
		f.frontierAction(c.Action)
	} else if strings.HasPrefix(c.Action, "lesson:") {
		f.study(c.Action)
	} else if strings.HasPrefix(c.Action, "reply:") {
		f.reply(c.Action)
	} else if arg, ok := strings.CutPrefix(c.Action, "blessing:"); ok {
		f.castBlessing(arg)
	} else if id, ok := strings.CutPrefix(c.Action, "consume:"); ok {
		f.startSupply(id)
	} else if id, ok := strings.CutPrefix(c.Action, "help-up:"); ok {
		f.startHelp(id)
	} else if patient, ok := strings.CutPrefix(c.Action, "mend:"); ok {
		if patient != "" {
			f.castFor("mend", patient)
		}
	} else if strings.Contains(c.Action, ":") {
		f.commerce(c.Action)
	} else if f.expiredCounter(c.Action, dt) {
		if f.drillSeed != nil {
			if e := f.foe(f.Target); e != nil && liveBlast(e) && e.Remaining <= dt+impactTolerance {
				counter = &drillCounter{Target: e.ID, Cast: e.Cast, Result: "late"}
			}
		}
		if c.Action == "guard" {
			pendingGuard = f.pendingGuardTargets(dt)
		}
		if len(pendingGuard) == 0 {
			f.Progress.Message = "Too late to counter."
		}
	} else if f.drillSeed != nil && (c.Action == "guard" || c.Action == "interrupt") {
		counter = f.drillOrder(c.Action)
	} else if c.Action != "" {
		f.cast(c.Action)
	}
	dtGather := dt
	for dt > 0 {
		h := min(dt, combatStep)
		f.approachTarget()
		beforeTow := f.anchor()
		f.move(h)
		if f.Home != nil {
			f.advancePupil()
		}
		if f.Home != nil && f.Marks[nineCargo] > 0 {
			f.advanceNine(beforeTow, h)
		}
		if f.workingBellows() {
			f.advanceLamps()
		}
		if f.Marks[cartPhase] > 0 {
			f.pullSlate(beforeTow, h)
		}
		if f.Marks[pullMark] > 0 && f.anchor() != beforeTow {
			f.walkBellPull(beforeTow)
		}
		if f.Marks["accepted:"+shelfPost] > 0 && f.anchor() != beforeTow {
			f.walkPost(beforeTow)
		}
		if f.Marks[coveStage] > 0 && f.anchor() != beforeTow {
			f.walkCove(beforeTow)
		}
		if f.Marks[watchRace] > 0 {
			f.catchWatchRunner()
		}
		if f.Marks[mothFlight] > 0 {
			f.walkMoth()
		}
		if f.Marks[pressureRoute] == pressureWalk && f.anchor() != beforeTow {
			f.stepCaps(beforeTow)
		}
		if f.Marks[watchWalking] > 0 {
			f.walkLifeline(h)
		}
		if f.Marks[rimeSlack] > 0 {
			f.walkLine()
		}
		if f.Marks["ribbon:active"] > 0 {
			f.walkPatient(h)
		}
		if f.Marks[beeCarry] != 0 && f.anchor() != beforeTow {
			f.walkBees()
		}
		if f.Marks["case:noon_burden"] == 1 && f.anchor() != beforeTow {
			f.walkNoon()
		}
		if f.Marks["case:"+floodFerry] == 2 && f.anchor() != beforeTow {
			f.walkFlood()
		}
		if f.Marks["toll:walking"] > 0 {
			f.walkWitness(h)
		}
		f.fight(h)
		if f.Marks[grateWave] != 0 {
			f.checkGrate()
		}
		if f.supply.Cast != "" {
			f.advanceSupply(h)
		}
		if f.helping != "" {
			f.advanceHelp(h)
		}
		if f.departed() {
			return f.frameInto(c.Init, out)
		}
		f.contractTick(h)
		f.frontierTick(h)
		dt -= h
	}
	f.releaseLostCasts()
	if len(f.Rounds) > 0 && (f.Members != priorMembers || f.rider != priorRider) {
		f.refreshRoundDeparture()
	}
	for _, id := range pendingGuard {
		if f.guardNeeded(f.foe(id), f.ability(f.tacticSkill("guard"))) {
			f.cast("guard")
			break
		}
	}
	if f.gathering != "" {
		if f.pending == "" {
			f.gathering = ""
		} else {
			f.gatherCast.Remaining -= dtGather
		}
	}
	f.grow()
	f.interact()
	f.grow()
	if dtGather > 0 && !c.Init && c.Action == "" && c.Order == nil && c.Leader == nil && c.Target == "" {
		f.autoDispel()
		f.maintainBlessings()
	}
	f.practiceCampLead()
	if f.WatchRelay != nil {
		f.checkWatchRelay()
	}
	frame := f.frameInto(c.Init, out)
	f.showLanding(&frame)
	if f.direction != (point{}) && f.anchor() == priorMembers[f.Leader] && !frame.Combat && c.Action == "" {
		f.blockedSeconds += dtGather
		if f.blockedSeconds >= .6 {
			frame.Message = "Path blocked · Back up or turn toward the road"
		}
	} else {
		f.blockedSeconds = 0
	}
	frame.DrillCounter = counter
	f.fittingFrame(&frame, c.Fitting)
	return frame
}

var ailments = [...]string{"poison", "curse", "disease"}

func (f *fieldSession) partyEffects(frame *fieldFrame) {
	for i := range frame.Party {
		m := &frame.Party[i]
		id := f.Lineup[i]
		b := f.blessings[f.hero(id).ClassID]
		if len(b.Dispels) > 0 && f.heroLevel(id) >= b.level {
			m.Dispels = strings.Join(b.Dispels, ", ")
		}
		if m.HP <= 0 {
			continue
		}
		for _, kind := range ailments {
			left := f.Cooldowns[kind+":"+id]
			if left <= 0 {
				continue
			}
			effect := memberEffect{Harmful: true, Seconds: int(math.Ceil(left))}
			switch kind {
			case "poison":
				effect.Name, effect.Icon = "Poison · Lose 2% health every 3s", "leech"
			case "curse":
				effect.Name, effect.Icon = "Curse · Take 20% more damage", "chain"
			case "disease":
				effect.Name, effect.Icon = "Disease · Receive 30% less healing", "roots"
			}
			m.Effects = append(m.Effects, effect)
		}
		if remaining := f.bandageSeconds(id); remaining > 0 {
			m.Effects = append(m.Effects, memberEffect{Name: "Recently bandaged", Icon: f.economy.Icons["First Aid"], Seconds: remaining, Harmful: true})
		}
		if m.Wound > 0 {
			m.Effects = append(m.Effects, memberEffect{Name: fmt.Sprintf("Wound · Healing reduced by %d%%", m.HealLoss), Icon: "slash", Harmful: true, Seconds: int(math.Ceil(m.Wound))})
		}
	}
	for _, b := range frame.Benefits {
		if b.Seconds <= 0 {
			continue
		}
		target, _, _ := blessingIDs(b.ID)
		if id, ok := strings.CutPrefix(b.ID, salveKey); ok {
			target = id
		}
		if id, ok := strings.CutPrefix(b.ID, greenKey); ok {
			target = id
		}
		if id, ok := strings.CutPrefix(b.ID, "intercede:"); ok {
			target = id
		}
		for i := range frame.Party {
			m := &frame.Party[i]
			if m.HP <= 0 || target != "" && target != f.Lineup[i] || b.ID == "shield" && !f.guarded(i) {
				continue
			}
			m.Effects = append(m.Effects, memberEffect{Name: b.Name, Icon: b.Icon, Seconds: b.Seconds})
		}
	}
}

func (f *fieldSession) impactName(i int) string {
	name := f.Company[i].Name
	for other := range f.Progress.Size {
		if other != i && strings.EqualFold(f.Company[other].Name, name) {
			return name + " (" + f.Company[i].Role + ")"
		}
	}
	return name
}

type siteScan struct {
	owner          *fieldSession
	regional       []questDef
	claims         ingredientClaims
	jobs           map[*coalJob][]int
	investigations map[string]*questDef
}

func (f *fieldSession) beginSiteScan(regional []questDef) *siteScan {
	scan := &siteScan{owner: f, regional: regional, jobs: make(map[*coalJob][]int), investigations: make(map[string]*questDef)}
	for i := range f.questBook {
		q := &f.questBook[i]
		if q.WorkSite != "" && f.needsInvestigation(*q) {
			scan.investigations[q.WorkSite] = f.investigationAt(q.WorkSite)
		}
	}
	for i := range f.memories {
		q := &f.memories[i]
		if f.needsInvestigation(*q) {
			site := q.inspectionSite()
			scan.investigations[site] = f.investigationAt(site)
		}
	}
	return scan
}

type fieldOutput struct {
	enemies   []fieldEnemy
	available []string
	inventory []fieldItem
	recipes   []fieldRecipe
}

func frameList[T any](dest *[]T, size int) []T {
	if *dest == nil || cap(*dest) < size || cap(*dest) > 2*size {
		*dest = make([]T, size)
	}
	return (*dest)[:0]
}

func (o *fieldOutput) release() {
	clear(o.enemies)
	clear(o.available)
	clear(o.inventory)
	clear(o.recipes)
}

func (f *fieldSession) frame(init bool) fieldFrame {
	return f.frameInto(init, &fieldOutput{})
}

func (f *fieldSession) frameInto(init bool, out *fieldOutput) fieldFrame {
	if f.creating {
		return f.creationFrame(init, "")
	}
	book := f.regionalChapters(append(f.bookScratch, f.questBook...), true)
	f.frameBook = f.completeBook(book)
	f.bookScratch = nil
	f.frameBookSize = len(f.frameBook)
	defer func() {
		clear(f.frameBook)
		f.bookScratch = f.frameBook[:0]
		f.frameBook = nil
	}()
	s := f.Progress
	if f.restoredMessage != "" {
		if s.Message != f.restoredMessage {
			f.restoredMessage = ""
		} else if s.Message != f.rules.Resonance.Alert && s.Message != f.rules.Resonance.Warning {
			s.Message = ""
		}
	}
	gear := ""
	if base := f.data.WeaponByID(f.weapon(s)); base != nil {
		gear = base.Name
	}
	bag := fmt.Sprintf("%s %d • %s %d • %s %d", f.Herb, s.Herbs, f.Crop, s.Crops, f.data.ConsumableByID(f.Potion).Name, s.Potions)
	frame := fieldFrame{AutoLoot: f.AutoLoot, Trackable: []string{}, fieldCast: f.Casting, Party: make([]fieldMember, 0, s.Size), Enemies: frameList(&out.enemies, len(f.Foes)), Leader: f.Leader, Formation: f.Formation,
		Target: f.Target, Skills: append(make([]fieldSkill, 0, len(f.rules.Skills)+2), f.rules.Skills...), Events: f.events, Nearby: []fieldOption{}, Level: f.level(), NextLevelXP: f.nextLevelXP(), XP: s.XP, Gold: f.Gold,
		Gear: gear, GearRank: f.companyGear(s, f.Lineup[tank]).Weave + s.Weapon, Bag: bag, Message: s.Message,
		Planted: s.Growth > 0, Ripe: s.Growth == ripe, Herbs: !s.Picked || f.investigationAt("mint") != nil, Boons: []string{}, Available: frameList(&out.available, len(f.world.Sites)), Path: append([]point{}, f.path...)}
	frame.Cistern = f.cisternView()
	frame.Moth = f.mothState()
	frame.Post = f.postState()
	frame.Cove = f.coveState()
	frame.Bearing = f.bearingState()
	if f.Marks["ribbon:active"] > 0 {
		frame.Patient = f.patientPosition()
	}
	const legacyStacks, mealSlot, rescueReward = 3, 1, 1
	const workshopRecipes = 2
	inventoryCap := len(f.Equipment) + len(f.Goods) + legacyStacks + mealSlot + rescueReward
	frame.marketView = marketView{Inventory: frameList(&out.inventory, inventoryCap), Shop: []fieldItem{}, Recipes: frameList(&out.recipes, len(f.economy.Recipes)+workshopRecipes), Professions: make([]profession, 0, len(f.economy.Professions)+len(f.school.Independent))}
	if f.supply.Cast != "" {
		frame.fieldCast = f.supply.fieldCast
		frame.Caster = f.supply.beneficiary()
	} else if f.helping != "" && f.helpCast.Duration > 0 {
		frame.fieldCast = f.helpCast
		frame.Caster = f.Lineup[f.Leader]
	} else if f.gathering != "" {
		frame.Gathering = f.gathering
		frame.fieldCast = f.gatherCast
	} else if i := f.manualCaster(); i >= 0 && i < s.Size {
		frame.Caster = f.Lineup[i]
	}
	if init {
		if p := f.Pool; p.Ticks > 0 && !slices.ContainsFunc(f.events, func(event fieldEvent) bool { return event.Kind == "caldera" }) {
			skill := f.rules.Ancestry[p.Hero]
			age := skill.Seconds - float64(p.Ticks) - p.Next
			if skill.ID == "caldera" && age >= 0 && age < skill.Seconds && !f.departed() {
				frame.Events = append(slices.Clone(f.events), fieldEvent{
					Kind: skill.ID, Actor: strconv.Itoa(p.Owner), Passive: true, X: p.Center.X, Z: p.Center.Z,
					Radius: skill.Radius, Duration: skill.Seconds, Age: age,
				})
			}
		}
		frame.LastLoot = slices.Clone(f.LastLoot)
		isLast := func(item fieldItem) bool { return item.ID == f.LastLootGear }
		if len(frame.LastLoot) > 0 && f.LastLootGear != "" && (slices.ContainsFunc(f.Equipment, isLast) || slices.ContainsFunc(f.Vault, isLast)) {
			frame.LastLootGear = f.LastLootGear
		}
		frame.World = f.raw
		frame.Customization = f.appearanceOptions
		frame.Headwear = f.headwear
	}
	if left, _ := f.roadBeat(); left > 0 {
		frame.Boons = append(frame.Boons, f.drills["song"].Name)
	}
	if f.Haste > 0 {
		frame.Boons = append(frame.Boons, "Rallied")
	}
	if f.Shield > 0 {
		frame.Boons = append(frame.Boons, "Guarded")
	}
	incoming := f.incomingMend()
	frame.LeaderGray = grayThrough(f.heroLevel(f.Lineup[f.Leader]))
	frame.PartyGray = frame.LeaderGray
	for _, id := range f.Lineup[:s.Size] {
		frame.PartyGray = min(frame.PartyGray, grayThrough(f.heroLevel(id)))
	}
	frame.WatchLit = f.done(f.rules.Watch.Quest.ID)
	frame.CanTrackEnemies = f.rules.Tracking.Hunter != "" && f.hero(f.Lineup[f.Leader]).ClassID == f.rules.Tracking.Hunter
	for i := range s.Size {
		member := f.member(s, i)
		m := unit{member.Name, f.Company[i].Role, s.HP[i], member.MaxHP}
		status := ""
		if m.HP <= 0 {
			status = "Down"
		} else if f.guarded(i) {
			status = "Guarded"
		}
		p, a, _ := f.bonus(i)
		var post *point
		if p, ok := f.posts[f.Lineup[i]]; ok {
			post = &p
		}
		priority := f.targetPriority(i)
		frame.Party = append(frame.Party, fieldMember{Post: post, Priority: priority, Power: p + member.WeaponPower, Armor: a + member.ArmorAbsorb, point: f.Members[i], unit: m, ID: strconv.Itoa(i), Mana: int(f.Mana[i]), MaxMana: fieldMaxMana, Status: status})
		frame.Party[i].IncomingHeal = incoming[i]
		if m.HP <= 0 && !f.departed() {
			f.describeAid(i, &frame.Party[i])
		}
		if m.HP > 0 {
			frame.Party[i].Intercede = f.Cooldowns["intercede:"+f.Lineup[i]]
			frame.Party[i].Quickstep = min(f.Haste, f.Cooldowns["quickstep"])
		}
		if remaining := f.Cooldowns["wound:"+f.Lineup[i]]; remaining > 0 {
			frame.Party[i].Wound = remaining
			frame.Party[i].HealLoss = f.woundPercent(f.Lineup[i])
		}
	}
	f.forecast(&frame)
	frame.Focus = f.focusReadout()
	var selectedCast, otherCast impactNotice
	nearest := scoutRange
	for i, e := range f.Foes {
		// Once called, keep sending the zero-HP state for the client to
		// finish its death animation, including across dropped snapshots.
		if e.HP == 0 && e.Status == "" && strings.HasPrefix(e.ID, rarePrefix) {
			continue
		}
		spec := f.rules.Foes[e.Kind]
		if e.Chasing && e.HP > 0 && !e.Returning {
			frame.Climax = frame.Climax || f.elite(&e)
		}
		if spec.Model != "" {
			e.Model = spec.Model
			e.Livery = spec.Livery
		}
		if e.Livery == "" && i < len(f.world.Patrols) && f.world.Patrols[i].ID == e.ID {
			e.Livery = f.world.Patrols[i].Livery
			if e.Livery != "" {
				e.Variant = "quarry"
			}
		}
		f.nativeAppearance(&e.fieldEnemy)
		if d := f.homelandElites[e.ID]; d != nil {
			if d.Model != "" {
				e.Model = d.Model
			}
			if d.OpenVariant != "" && e.Trial != nil && e.Trial.Open > 0 && e.Chasing && !e.Returning {
				e.Variant = d.OpenVariant
			}
		}
		if coat, ok := f.wild.coats[e.ID]; ok && e.Livery == "" {
			e.Livery = coat.Livery
			e.Variant = "regional"
		}
		e.Victim = f.enemyVictim(e)
		e.OutsideReach = e.Victim != "" && e.dist(f.anchor()) > engageRange
		// Presentation only. Keep the saved Aftershock flag on foeState.
		e.FollowUp = e.Aftershock && liveBlast(&e)
		if e.FollowUp {
			if loss, ok := strings.CutPrefix(frame.Message, f.rules.Resonance.Alert+" • "); ok {
				e.CastWarning = loss
			}
		}
		unguarded := false
		inside := 0
		var repeats []string
		if liveBlast(&e) && !e.Returning {
			var names []string
			slots := 0
			for j := range f.Progress.Size {
				if !f.insideImpact(j, point{e.AOEX, e.AOEZ}, e.Radius) {
					continue
				}
				inside++
				if e.dist(f.anchor()) <= engageRange {
					e.ImpactSlots |= 1 << j
				}
				if e.ID != f.Target && e.ImpactSlots == 0 {
					continue
				}
				guarded := f.guarded(j) && f.shieldCoversImpact(&e)
				member := &frame.Party[j]
				nextHit := e.Remaining <= impactTick(member.Impact)+impactTolerance
				if !guarded || f.kiteSnare(&e) || f.rescuing(&e) || (nextHit && (member.ImpactLethal || member.ChainLethal)) || member.lethalAt == impactTick(e.Remaining) {
					slots |= 1 << j
					unguarded = unguarded || !guarded
					name := f.impactName(j)
					if !guarded && e.ExposedLast&(1<<j) != 0 {
						repeats = append(repeats, name)
					}
					names = append(names, name)
				}
			}
			if slots != 0 {
				notice := impactNotice{fieldCast: e.fieldCast, ID: e.ID, Source: e.Name, Exposed: strings.Join(names, ", "), ExposedSlots: slots}
				if e.ID == f.Target {
					e.ExposedSlots = slots
					e.Exposed = notice.Exposed
					selectedCast = notice
				} else if notice.precedes(otherCast, f.Leader, false) {
					otherCast = notice
				}
			}
		}
		e.Lockdown = min(e.Lockdown, e.Bind)
		e.StunLeft = max(0, e.Stun)
		if e.HP <= 0 || e.Returning || !e.Chasing {
			e.Lockdown = 0
			e.StunLeft = 0
		}
		e.Aggro = f.patrolReach(e.ID, e.Aggro)
		e.AssistCount = 0
		if e.ID == f.Target && frame.Focus != nil {
			e.AssistCount = len(frame.Focus.AssistIDs)
		}
		if liveBlast(&e) && !e.Aftershock {
			spec := f.combatSpec(e.fieldEnemy)
			e.WindupCue = spec.Release
			if n := f.natives[e.ID]; n != nil && !f.Contract.owns(e.ID) {
				e.WindupCue = n.castCue(e.Cast)
				e.PulseRadius = f.pendingPulse(&e)
			}
			e.CastWarning, e.OpenerTravel, e.OpeningClear, e.PulseRisk = f.openingWarning(i, &e, inside)
			if roof := f.bellCrew(&e); roof != 0 {
				e.CastWarning = f.secondToll.coal.Choir.RoofHelp.Warning[roof-1]
				e.PriorityWarning = true
			}
			if f.chainBraced(&e) && !e.OpeningClear {
				e.PriorityWarning = true
				e.CastWarning = fmt.Sprintf("Collar · −%d%% damage · %s", f.secondToll.collar.Brace, e.CastWarning)
			}
			if b := f.rigFeed(e.ID); b != nil && e.Cast == b.Name {
				e.CastWarning = b.Warning
			}
			if hint := f.guardLessonHint(&e); hint != "" {
				e.CastWarning = hint
			}
			if trap := f.world.Patrols[i].Trap; trap != nil {
				switch e.Cast {
				case trap.Opener.Name:
					if trap.Cue != "" {
						e.WindupCue = trap.Cue
					}
					e.CastWarning = f.patrolWarning(trap.Opener.Warning, trap.Opener.CrowdPower, inside)
					if e.ID == boilerLouse && f.Marks[pressureGrate] == grateHot {
						e.PriorityWarning = true
						e.CastWarning = f.secondToll.coal.Sounding.Pressure.Steam
					}
				case trap.FollowUp.Name:
					e.CastWarning = f.patrolWarning(trap.FollowUp.Warning, trap.FollowUp.CrowdPower, inside)
					if trap.braced(&e) {
						e.CastWarning = fmt.Sprintf("Braced · Blocks %d%% · %s", trap.BracePercent, e.CastWarning)
					}
					if e.WindupCue == "acid" && e.Radius > trap.Opener.Radius {
						e.SpillOrigin = trap.Opener.Radius
					}
				}
				if e.ID == mintSeizer {
					f.brakeWarning(&e, trap)
				}
			}
			for _, phase := range spec.Phases {
				if phase.Name == e.Cast {
					if phase.Release != "" {
						e.WindupCue = phase.Release
					}
					e.CastWarning = phase.Levy.Warning
					if f.rescuing(&e) {
						e.PriorityWarning = true
						e.CastWarning = f.rescueWarning(&e)
					} else if e.ID == choirKeeper && (f.Marks[choirCall] == hammerDamped || f.Marks[choirCall] == pipeDamped) && phase.Rebound == "" {
						e.PriorityWarning = true
					} else if phase.WoundOnHit && unguarded && !f.kiteSnare(&e) {
						r := f.rules.Resonance
						e.CastWarning = fmt.Sprintf("Unguarded hit · Healing -%d%% for %gs", r.WoundPercent, r.WoundSeconds)
					}
					if spec.RepeatWound && len(repeats) > 0 {
						r := f.rules.Resonance
						risk := "Repeat hit"
						if targets := strings.Join(repeats, ", "); targets != e.Exposed {
							risk += " on " + targets
						}
						e.CastWarning = fmt.Sprintf("%s · Healing -%d%% for %gs", risk, r.RepeatPercent, r.RepeatSeconds)
						if phase.ResonateOnHit {
							e.CastWarning += fmt.Sprintf(" · -%d mana · Spread to avoid %s", phase.Levy.Mana, r.Name)
						}
					}
					if phase.Rebound != "" && unguarded {
						if e.CastWarning == "" {
							e.CastWarning = phase.Rebound
						}
						e.ReboundTarget = f.impactName(f.aftershockTarget(&e, point{e.AOEX, e.AOEZ}))
					}
					break
				}
			}
		}
		if e.ID == f.secondToll.freight.Guardian && f.Progress.Size == 1 {
			f.howlHint(&e, frame.Party[0])
		}
		if e.ID == choirKeeper && liveBlast(&e) && !f.rescuing(&e) {
			d := &f.secondToll.coal.Choir
			switch e.Cast {
			case d.Phases[2].Name:
				e.PriorityWarning = true
				if e.DrumCracked {
					e.CastWarning = d.Striker.Bait
					if e.Marked == 0 {
						e.ReboundTarget = f.impactName(f.aftershockTarget(&e, point{e.AOEX, e.AOEZ}))
						e.CastWarning = fmt.Sprintf(d.Striker.Empty, e.ReboundTarget)
					}
				}
			case d.Phases[2].Rebound:
				e.PriorityWarning = true
				e.CastWarning = d.Striker.Slate
			}
		}
		if e.ID == pitchStoker && liveBlast(&e) && !e.Aftershock {
			if s := f.world.Patrols[i].patrolStrike(e.Cast); s.Warning != "" {
				e.PriorityWarning = true
				e.CastWarning = s.Warning
			}
		}
		if e.ID == sowBoss && liveBlast(&e) && !e.Aftershock {
			f.sowWarning(&e)
		}
		if e.ID == shaleSlug && liveBlast(&e) {
			f.pannierWarning(&e, i)
		}
		if e.ID == loftCollector && liveBlast(&e) {
			f.collectorWarning(&e, i)
		}
		if e.ID == lightCaptain || lightGuardBit(e.ID) != 0 {
			if e.ID == lightCaptain && liveBlast(&e) {
				f.winchWarning(&e)
			}
			if cue := f.watchHint(); cue != "" && !liveBlast(&e) {
				e.DrillHint = cue
			}
		}
		if liveBlast(&e) && f.canObject(&e, e.Cast) {
			e.CastWarning = f.secondToll.pier.objection.Warning + " " + e.CastWarning
		}
		frame.Enemies = append(frame.Enemies, e.fieldEnemy)
		frame.Combat = frame.Combat || e.Chasing
		if !frame.Combat && f.cycleCandidate(&e, false) {
			if d := e.dist(f.anchor()); d < nearest {
				frame.ScoutID, nearest = e.ID, d
			}
		}
	}
	f.describeAutoHeal(&frame)
	frame.CanScout = !frame.Combat && frame.ScoutID != ""
	if frame.Combat || frame.Target != "" {
		frame.ScoutID = ""
	}
	// A cast can expire, be interrupted or die with its caster. Don't
	// keep asking the player to leave a circle that has disappeared.
	echo := frame.Message == f.rules.Resonance.Alert || strings.HasPrefix(frame.Message, f.rules.Resonance.Alert+" • ")
	if echo || frame.Message == f.rules.Resonance.Warning {
		frame.Message = ""
		for i := range f.Foes {
			e := &f.Foes[i]
			if liveBlast(e) && e.Aftershock == echo && (echo || f.resonant(e, f.combatSpec(e.fieldEnemy))) {
				frame.Message = s.Message
				break
			}
		}
	}
	if otherCast.ExposedSlots != 0 {
		incoming := otherCast
		if selectedCast.ExposedSlots != 0 && selectedCast.precedes(otherCast, f.Leader, true) {
			frame.SecondaryCast = &incoming
		} else {
			frame.Incoming = &incoming
		}
	}
	frame.RestedBonus = f.restedBonus
	if !frame.Combat {
		frame.RestArea = f.restArea()
	}
	frame.Difficulty = f.difficultyCard()
	for i, skill := range frame.Skills {
		frame.Skills[i] = f.readiness(f.ability(skill))
		f.linkHint(&frame.Skills[i])
		switch skill.ID {
		case "potion":
			f.previewPotion(&frame.Skills[i], frame.Party)
		case "mend":
			frame.Skills[i].Forecast = f.mendForecast(frame.Skills[i], frame.Party)
			f.previewDirectedMend(frame.Skills[i], frame.Party)
		}
	}
	frame.Skills = append(frame.Skills, f.ancestralAbility().fieldSkill)
	if f.activeLevel() >= maneuverLevel-1 {
		frame.Skills = append(frame.Skills, f.readyManeuver().fieldSkill)
	}
	if !f.drillCounter(&frame) {
		f.counterHint(frame.Skills)
	}
	if f.Marks[canvasWatch] != 0 {
		f.tidePilotHint(&frame)
	}
	scan := f.beginSiteScan(book)
	f.siteScan = scan
	for _, site := range f.world.Sites {
		if site.Tone > 0 && f.Marks["visit:"+site.ID] > 0 {
			frame.RungBells = append(frame.RungBells, site.ID)
		}
		if action, ok := f.siteAction(site); ok {
			site = f.guideSite(site)
			frame.Available = append(frame.Available, site.ID)
			if site.Kind == "utility" {
				if frame.Utility == nil {
					frame.Utility = make(map[string]int)
				}
				_, _, step, _ := f.utilityAt(site)
				frame.Utility[site.ID] = step.Value
			}
			if site.Kind == "chest" && f.Marks["inspect:"+site.ID] > 0 {
				frame.OpenChests = append(frame.OpenChests, site.ID)
			}
			if site.Kind == "ferry" {
				if f.done(site.Requires) {
					frame.OpenFerries = append(frame.OpenFerries, site.ID)
				} else if _, listed := frame.FerryLeads[site.Requires]; !listed {
					if frame.FerryLeads == nil {
						frame.FerryLeads = make(map[string]fieldOption)
					}
					frame.FerryLeads[site.Requires] = f.ferryLead(site.Requires)
				}
			}
			f.surveySite(&frame, site)
			if f.storyFight(site) {
				continue
			}
			if hint := f.guardedSite(site); hint != "" {
				if f.near(site) {
					frame.addSiteHint(site.ID, hint)
				}
				continue
			}
			if site.ID == f.interrupted && !frame.Combat && f.pending == "" && len(f.path) == 0 && f.anchor().dist(site.point) > 2.3 {
				if _, resource := f.economy.Nodes[site.ID]; !resource && site.Kind != "secret" {
					frame.Interrupted = &fieldOption{ID: site.ID, Label: "Resume · " + site.Name}
				}
			}
			// Keep the marker on the map during a wave or a timed task, but
			// don't offer to start the same objective again under the hotbar.
			if c := f.Contract; c != nil && (c.Wave > 0 || c.Channel > 0 || c.Delay > 0) && site.ID == f.contractGoal().ID {
				continue
			}
			if f.frontierBusy(site, frame.Focus) {
				continue
			}
			if f.near(site) {
				trade := f.missingGatherTrade(site.ID)
				prompt := fieldOption{ID: site.ID, Label: action.Label, MissingTrade: trade, Helper: f.gatheringHelper(site.ID, trade)}
				if prompt.Helper != nil {
					prompt.MissingTrade = prompt.Helper.Trade
				} else if harvest := f.woodlandHarvest(site.ID); harvest != "" && f.investigationAt(site.ID) == nil {
					prompt.Label = harvest
				}
				if q := f.investigationAt(site.ID); q != nil && !frame.Combat {
					prompt.Inspection = q.ID
				}
				prompt.Travel = !frame.Combat && (site.dungeonExit() || f.wild.Routes[site.ID] != "" ||
					f.wild.Delta.Tale.Ferries[site.ID] != "" && f.deltaOption(site.ID) ||
					site.Kind == "ferry" && f.done(site.Requires))
				if site.Kind == "story" && !frame.Combat {
					prompt.WorkSeconds = f.chapterChannel(site)
					f.storyPrompt(&prompt)
				} else if site.Kind == "dungeon" {
					prompt.Preview = f.huntDoorPreview(site.ID)
				}
				frame.Nearby = append(frame.Nearby, prompt)
			}
		} else if (site.Kind == "detour_work" || site.Kind == "detour") && !frame.Combat && f.near(site) {
			if hint := f.detourSiteHint(site); hint != "" {
				frame.addSiteHint(site.ID, hint)
			}
		}
	}
	f.siteScan = nil
	slices.SortStableFunc(frame.Nearby, func(a, b fieldOption) int {
		qa, qb := f.investigationAt(a.ID), f.investigationAt(b.ID)
		if (qa != nil) != (qb != nil) {
			if qa != nil {
				return -1
			}
			return 1
		}
		return cmp.Compare(f.anchor().dist(f.place(a.ID).point), f.anchor().dist(f.place(b.ID).point))
	})
	if len(frame.Nearby) > 1 && f.place(frame.Nearby[0].ID).Kind == "rest" && f.investigationAt(frame.Nearby[0].ID) == nil {
		for i, option := range frame.Nearby {
			if f.tendCommand(option.ID) != "" {
				copy(frame.Nearby[1:i+1], frame.Nearby[:i])
				frame.Nearby[0] = option
				break
			}
		}
	}
	switch {
	case frame.Combat:
		frame.Objective = "Watch enemy casts • Move clear of marked ground"
		for _, skill := range frame.Skills {
			if skill.Counter {
				frame.Objective = "Counter with " + skill.Name
				break
			}
		}
	case s.Size < 3:
		frame.Objective = "Play a hero’s story at the company banner"
	case !f.defeatedQueen():
		frame.Objective = "Seek the ruler of the sunken halls"
	default:
		frame.Objective = "Explore the valley and hunt for relics"
	}
	if f.Initiate != "" {
		frame.CompanyLevel = frame.Level
		frame.Level = f.activeLevel()
		frame.XP = f.Masteries[f.Initiate].Training
		frame.NextLevelXP = 0
		if frame.Level < len(f.rules.Levels) {
			frame.NextLevelXP = f.rules.Levels[frame.Level]
		}
	}
	frame.Sky = f.skyReport()
	f.economyWithStock(&frame, scan)
	f.partyEffects(&frame)
	f.gardenFrame(&frame)
	f.rosterFrame(&frame)
	f.questFrame(&frame)
	f.watchRelayFrame(&frame)
	f.smithFrame(&frame)
	f.temperFrame(&frame)
	f.wildFrame(&frame)
	f.coachFrame(&frame)
	f.storyFrame(&frame)
	f.sideRoadFrame(&frame)
	f.contractFrame(&frame)
	f.frontierFrame(&frame)
	f.completedErrands(&frame)
	f.paidRewards(frame.Quests)
	frame.fieldJournal = f.journalView()
	f.surveyFilters(&frame)
	f.recoveryFrame(&frame)
	frame.WatchScreen = f.watchScreen()
	frame.Honeyhill = f.bloomDisplay()
	frame.VentMask = f.Marks[emberVents]
	if q := f.secondToll.pier.culvert.Quest; q.ID != "" && f.Marks[emberPlanKey] != 0 && (f.done(q.ID) || f.progress(q) >= q.Goal) {
		frame.Culvert = []string{"grate", "seeds"}[f.emberPlan()]
	}
	if d := &f.secondToll.pier.barge.Bren; len(d.Plans) == 2 && f.done(d.Quest.ID) {
		frame.Willowbank = d.Plans[f.brenPlan()].Sign.Site
	}
	frame.LessonActor = f.lessonActor()
	frame.LessonPartner = f.springPartner(frame.LessonActor)
	frame.Guidance = frame.guidance()
	f.mintDeparture(&frame)
	f.shoalHandoff(&frame)
	f.orchardHandoff(&frame)
	f.preferTrackedSpeaker(&frame)
	f.guideToMill(&frame)
	frame.GuideTurn = f.nextTurn(&frame)
	return frame
}

func (f *fieldSession) remoteQuestAction(action string) bool {
	if strings.HasPrefix(action, "story:work:") && strings.HasSuffix(action, ":go") {
		return true
	}
	id, ok := strings.CutPrefix(action, "use:")
	if !ok {
		return false
	}
	site := f.place(id)
	if f.near(site) {
		return false
	}
	if site.questSite() || f.activeQuestChest(site) || f.investigationAt(id) != nil || f.Marks["inspect:"+id] > 0 || site.Kind == "recruit" && f.lockReady() && f.Progress.Size < 3 {
		return true
	}
	var journal fieldFrame
	f.questRows(&journal)
	for _, row := range journal.Quests {
		if row.Action == action || slices.Contains(row.ManualSites, id) {
			return true
		}
	}
	return false
}

func (frame *fieldFrame) addSiteHint(id, hint string) {
	if frame.SiteHints == nil {
		frame.SiteHints = make(map[string]string)
	}
	frame.SiteHints[id] = hint
}

func (f *fieldSession) activeQuestChest(site fieldSite) bool {
	if site.Kind != "chest" {
		return false
	}
	for _, q := range f.questBook {
		if slices.Contains(q.Chests, site.ID) && f.hostStatus(q) == "active" {
			return true
		}
	}
	return false
}

func (site fieldSite) questSite() bool {
	switch site.Kind {
	case "side", "utility", "ceremony", "ferry", "npc", "search", "wild", "secret", "story", "shift", "nursery", "apiary", "roost", "conch", "testimony", "reedway", "assay", "flue", "swarm", "quorum", "lift", "choir", "hearing", "grovewalk", "wage", "plumb", "toll", "detour", "detour_work", "sigil", "dial", "dungeon", "legacy", "aid", "frontier":
		return true
	}
	return false
}

func (f *fieldSession) useSite(id string) {
	if strings.HasPrefix(id, "rootbed_") && !f.springOpen(id) {
		return
	}
	s := f.place(id)
	if s.ID == "" {
		return
	}
	if (s.Kind == "ceremony" || s.Kind == "ferry" || f.activeQuestChest(s) || f.Marks["inspect:"+id] > 0) && !f.near(s) {
		f.Progress.Message = "Move closer to interact."
		return
	}
	if hint := f.guardedSite(s); hint != "" {
		if !f.inBattle() {
			f.Progress.Message = hint
		}
		return
	}
	f.pending = id
	f.path = f.siteRoute(s)
}
