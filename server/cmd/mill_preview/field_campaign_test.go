package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A complete playthrough using the same commands and server clock as the
// client. No position changes, XP grants or inventory shortcuts. This is a
// lower-bound pacing check, not a measurement of human reading or exploration.
type campaign struct {
	fullStories                               bool
	maneuvers                                 *maneuverLog
	partyKit                                  *partyKitPilot
	rideRoad                                  bool
	mountedMetres                             float64
	mountCalls                                int
	roles                                     *roadRoles
	roadAid                                   *roadRecovery
	handoffs                                  *trialHandoffs
	training                                  *founderTraining
	travel, meals, waterConsumed              int
	provisioned                               bool
	pressure                                  *partyPressure
	pacing                                    *questIntervals
	budget                                    *journeyBudget
	wear                                      *gearWearLog
	patrolCasts                               map[string]int
	patrolStops                               map[string]int
	patrolImpacts                             map[string]int
	dodgeWarnings, watchDodgeCue              bool
	district                                  *districtTrial
	guardian                                  *guardianTrial
	walkQuests, collectNearby                 bool
	pilesTaken, lootGold                      int
	kills, droppedPiles, coinsOnly            int
	gearDropped, questGear                    int
	chests                                    int
	gearReceived, gearEquipped                map[string]int
	upgradeSources                            map[string]string
	ordinaryGear, eliteGear                   int
	bossGear, otherGear                       int
	potionsTaken                              int
	approaches                                int
	techniqueHits                             map[string]int
	walkBackFromGrave                         bool
	onlySkill                                 string
	ignoreCounters, skipAncestry              bool
	followGuardHint                           bool
	counters                                  int
	tankHits, tankHeals, tankBasics           int
	aidCasts                                  int
	relaxed, relaxedParty, companionsOnly     bool
	relaxedCombat                             bool
	companionPartySize                        int
	soloBasics                                bool
	slowTurns, skippedInterrupts, wipes       int
	t                                         *testing.T
	f                                         *fieldSession
	v                                         fieldFrame
	actions, ticks, combat, encounters, downs int
	low                                       int
	walked                                    float64
	aftershocks, echoHits                     int

	guardianHits, guardianDamage, guardianPeak, guardianSmall int
	skipCounters                                              bool
	skippedCounters                                           int
}

func (c *campaign) tick(action string) {
	c.input(fieldCommand{Action: action})
}

func (c *campaign) approachQuest(action string) {
	c.t.Helper()
	id, ok := strings.CutPrefix(action, "use:")
	site := c.f.place(id)
	if !ok || site.ID == "" {
		c.fail("no local interaction for " + action)
	}
	c.approaches++
	for range 240 {
		switch {
		case c.v.Combat:
			c.fight()
		case c.f.near(site):
			return
		case !site.routeEndsHere(c.f.path):
			c.input(fieldCommand{Go: true, point: site.point})
		default:
			c.turn("")
		}
	}
	c.fail("could not approach " + id)
}

func (c *campaign) input(cmd fieldCommand) {
	if c.walkBackFromGrave {
		c.f.graveyards = true
	}
	if c.rideRoad && cmd.Action == "" && !cmd.Go && !cmd.intentional() && !c.v.Combat && c.v.Council == nil && c.v.Remaining == 0 && len(c.f.path) > 0 && c.f.anchor().dist(c.f.path[len(c.f.path)-1]) >= 12 {
		if m := c.v.Mount; m != nil && m.Owned && !m.Riding && m.RideBlocked == "" {
			cmd.Action = "mount:ride:" + m.Hero
			c.mountCalls++
		}
	}
	if c.walkQuests && c.f.remoteQuestAction(cmd.Action) {
		c.approachQuest(cmd.Action)
		if c.f.remoteQuestAction(cmd.Action) {
			c.fail("remote action " + cmd.Action)
		}
	}
	before := c.f.anchor()
	wins, serial := c.f.Progress.Wins, c.f.LootSerial
	items := len(c.f.Equipment)
	c.beginRewardInput(cmd.Action)
	meal, consume := strings.CutPrefix(cmd.Action, "consume:")
	stock := 0
	if consume {
		stock = c.f.count(meal)
	}
	v := pulse(c.f, cmd)
	if c.training != nil {
		c.training.observe(c, v)
	}
	if consume && meal == "water" && c.f.supply.use == "Drink" && c.f.supply.id == meal && c.f.count(meal) == stock-1 {
		c.waterConsumed++
	}
	if consume && c.f.supply.use == "Eat" && c.f.supply.id == meal && c.f.count(meal) == stock-1 {
		c.meals++
		if c.budget != nil {
			c.budget.mealsSpent++
		}
	}
	if c.partyKit != nil {
		c.partyKit.observe(c, v)
	}
	if c.pressure != nil {
		c.pressure.observe(c, v)
	}
	if c.roles != nil {
		c.roles.observe(c, cmd, v)
	}
	if c.handoffs != nil {
		c.handoffs.observe(c, cmd, v)
	}
	if c.wear != nil {
		c.wear.observe(c, cmd.Action, v.Events)
	}
	if c.budget != nil {
		c.budget.observe(c, v, cmd.Action)
	}
	if len(c.f.Equipment) > items && !strings.HasPrefix(cmd.Action, "vault:withdraw:") {
		for _, item := range c.f.Equipment[items:] {
			c.trackGear(item.ID, c.gearSource(item, cmd.Action, v.Events))
		}
	}
	c.kills += c.f.Progress.Wins - wins
	if added := c.f.LootSerial - serial; added > 0 {
		if added > len(c.f.Drops) {
			c.fail("missing newly dropped loot")
		}
		c.droppedPiles += added
		for _, pile := range c.f.Drops[len(c.f.Drops)-added:] {
			if pile.Gold > 0 && len(pile.Items) == 0 {
				c.coinsOnly++
			}
			for _, item := range pile.Items {
				if strings.HasPrefix(item.ID, "gear-") {
					c.gearDropped++
				}
			}
		}
	}
	// Count each new windup once, even if it spans many snapshots.
	for i, next := range v.Enemies {
		if c.patrolCasts != nil && next.Remaining > 0 && (i >= len(c.v.Enemies) || c.v.Enemies[i].ID != next.ID || c.v.Enemies[i].Cast != next.Cast) {
			c.patrolCasts[next.Cast]++
		}
		if next.Cast != c.f.rules.Resonance.Name {
			continue
		}
		if i >= len(c.v.Enemies) || c.v.Enemies[i].ID != next.ID || c.v.Enemies[i].Cast != next.Cast {
			c.aftershocks++
		}
	}
	if c.patrolCasts != nil {
		for _, prev := range c.v.Enemies {
			if prev.Remaining <= 0 {
				continue
			}
			if next := slices.IndexFunc(v.Enemies, func(e fieldEnemy) bool { return e.ID == prev.ID }); next < 0 || v.Enemies[next].Cast != prev.Cast {
				outcome := "ended"
				if next >= 0 && v.Enemies[next].HP == 0 {
					outcome = "killed"
				}
				for _, event := range v.Events {
					if event.Target == prev.ID && event.StoppedCast == prev.Cast {
						outcome = "interrupted"
						if c.patrolStops != nil {
							c.patrolStops[prev.Cast]++
						}
						break
					}
					if event.Actor == prev.ID && event.Kind == "rupture" {
						outcome = "released"
						break
					}
				}
				c.t.Logf("Cast %s %s %s %.2fs remaining, %d HP, %d at risk", outcome, prev.ID, prev.Cast, prev.Remaining, prev.HP, prev.ExposedSlots)
			}
		}
	}
	for _, hit := range v.Events {
		if hit.Kind == "equip" {
			if id, ok := strings.CutPrefix(cmd.Action, "equip:"); ok {
				c.recordUpgrade(id)
			} else if strings.HasPrefix(cmd.Action, "reply:wear_reward:") && c.v.Council != nil && c.v.Council.Errand != nil {
				c.recordUpgrade(c.v.Council.Errand.GearID)
			}
		}
		if hit.Kind == "unseal" {
			c.chests++
			c.t.Logf("Opened %s at %.1fs: %v", hit.Target, c.f.Elapsed, v.LootReceipt)
		}
		// The court matrix keeps the tank in party slot zero.
		if hit.Actor == "0" && hit.Kind == "attack" {
			c.tankBasics++
		}
		if hit.Actor == "0" && (hit.Kind == "guard" || hit.Kind == "interrupt") {
			c.counters++
		}
		if hit.Target == "0" {
			switch hit.Kind {
			case "mend":
				c.tankHeals -= hit.Amount
			case "hit":
				c.tankHits += hit.Amount
			}
		}
		if hit.Kind != "hit" {
			continue
		}
		for _, previous := range c.v.Enemies {
			if hit.Actor != previous.ID || previous.Remaining <= 0 {
				continue
			}
			// Count damage per victim on resolved late guardian warnings.
			// This includes blocked blows and excludes clean dodges.
			if c.patrolImpacts != nil && hit.Amount > 0 {
				c.patrolImpacts[previous.Cast]++
			}
			if c.f.resonant(&foeState{fieldEnemy: previous}, c.f.combatSpec(previous)) {
				c.guardianHits++
				c.guardianDamage += hit.Amount
				c.guardianPeak = max(c.guardianPeak, hit.Amount)
				if hit.Amount <= 2 {
					c.guardianSmall++
				}
			}
			if previous.Cast == c.f.rules.Resonance.Name {
				c.echoHits++
				break
			}
		}
	}
	if c.techniqueHits != nil {
		for _, event := range v.Events {
			if event.Kind == "technique" {
				c.techniqueHits[event.Label]++
			}
		}
	}
	if healer < len(v.Party) && healer < len(c.v.Party) && v.Party[healer].Tactic.Channel != nil && c.v.Party[healer].Tactic.Channel == nil {
		r := c.f.rules.Traits[c.f.hero(c.f.Lineup[healer]).Trait].Aid
		if r.Reason != "" && v.Party[healer].Tactic.Channel.Cast == r.Reason {
			c.aidCasts++
		}
	}
	c.ticks++
	if cmd.Action != "" || cmd.Go {
		c.actions++
	}
	if v.Combat {
		c.combat++
		if !c.v.Combat {
			c.encounters++
		}
	}
	if d := c.f.anchor().dist(before); d < 1 {
		c.walked += d
		if c.rideRoad && v.Mount != nil && v.Mount.Riding {
			c.mountedMetres += d
		}
		if !v.Combat && d > 0 {
			c.travel++
		}
	}
	// A lethal area hit can restore the whole company in this same frame.
	// Count every previously living member once on that transition.
	fallen := v.Afterlife != nil && v.Afterlife.Stage == "fallen" && (c.v.Afterlife == nil || c.v.Afterlife.Stage != "fallen")
	wiped := fallen || (c.v.Combat && !v.Combat && v.Message == "Defeated • Recovered at camp.")
	if wiped {
		c.wipes++
		c.t.Logf("WIPE encounter=%d elapsed=%.1fs location=%v objective=%q target=%q", c.encounters, c.f.Elapsed, before, c.v.Objective, c.v.Target)
		c.low = 0
	}
	for i, m := range v.Party {
		if (m.HP == 0 || wiped) && i < len(c.v.Party) && c.v.Party[i].HP > 0 {
			if c.downs == 0 {
				c.t.Logf("FIRST DOWN hero=%s encounter=%d elapsed=%.1fs location=%v objective=%q target=%q", c.v.Party[i].HeroID, c.encounters, c.f.Elapsed, before, c.v.Objective, c.v.Target)
			}
			c.downs++
		}
		c.low = min(c.low, 100*m.HP/m.MaxHP)
	}
	if c.district != nil {
		c.district.observe(c.f, v, wiped)
	}
	if c.guardian != nil {
		c.guardian.observe(c.f, c.v, v, wiped)
	}
	if c.v.Level > 0 && v.Level > c.v.Level {
		c.t.Logf("Level crossing %d to %d at %.1fs, combat %.1fs, %d encounters, %d wins, %d XP, %d gold, %d actions, %.0fm walked, party %d", c.v.Level, v.Level, c.f.Elapsed, float64(c.combat)*fieldPulse.Seconds(), c.encounters, c.kills, v.XP, v.Gold, c.actions, c.walked, c.f.Progress.Size)
	}
	if c.pacing != nil {
		c.pacing.record(c, v)
	}
	afterFight := c.v.Combat && !v.Combat && !wiped
	c.v = v
	if fallen && c.walkBackFromGrave {
		c.reclaimFounder()
	}
	if c.roadAid != nil && afterFight && !c.roadAid.busy {
		c.roadAid.regroup(c)
	}
}

// Sample before sending the command. Encounter entry, travel, and smaller
// parties retain the baseline pacing in the paired profiles comparison.
func (c *campaign) slowDecision() bool {
	return c.relaxed || c.v.Combat && (c.relaxedCombat || c.relaxedParty && len(c.v.Party) == 3)
}

func (c *campaign) gearSource(item fieldItem, action string, events []fieldEvent) string {
	if item.Heirloom != "" {
		return "heirloom"
	}
	for id, paid := range c.f.PaidQuests {
		if paid.GearID != item.ID {
			continue
		}
		if strings.HasPrefix(id, detourID("")) {
			return "detour"
		}
		return "quest"
	}
	for _, paid := range c.f.Recent {
		if paid.GearID != item.ID {
			continue
		}
		if slices.Contains(c.f.rescue.Return.TierNames, paid.Name) {
			return "reckoning"
		}
		switch paid.Name {
		case c.f.story(paid.GearHeroID).Resident:
			return "resident"
		case c.f.contract(paid.GearHeroID).Name:
			return "contract"
		default:
			return "other reward"
		}
	}
	for _, event := range events {
		switch event.Kind {
		case "pickup":
			return "pickup"
		case "unseal":
			return "chest"
		case "craft":
			if event.GearID == item.ID {
				return "craft"
			}
		}
	}
	if strings.HasPrefix(action, "reply:toll:toll_pier_") && strings.Contains(action, ":buy:") {
		return "purchase"
	}
	if item.ID == rescueRingID || item.ID == mintWeaponID || strings.HasPrefix(action, "order:") {
		return "commission"
	}
	return "other"
}

func (c *campaign) trackGear(id, source string) {
	if c.upgradeSources == nil {
		c.upgradeSources = make(map[string]string)
		c.gearReceived = make(map[string]int)
		c.gearEquipped = make(map[string]int)
	}
	c.upgradeSources[id] = source
	c.gearReceived[source]++
	if source == "quest" {
		c.questGear++
	}
}

func (c *campaign) recordUpgrade(id string) {
	source, tracked := c.upgradeSources[id]
	if !tracked {
		return
	}
	for _, g := range c.f.Equipment {
		if g.ID != id || !g.Equipped || g.OwnerID == "" {
			continue
		}
		c.gearEquipped[source]++
		delete(c.upgradeSources, id)
		c.t.Logf("Upgrade after %.1fs from %s: %s equipped %s in %s", c.f.Elapsed, source, g.OwnerID, g.Name, g.Slot)
		return
	}
}

func (c *campaign) gearCounter(p lootView) *int {
	for i := range c.f.Foes {
		enemy := &c.f.Foes[i]
		if enemy.LootID != p.ID {
			continue
		}
		if c.f.rules.Foes[enemy.Kind].Boss {
			return &c.bossGear
		}
		if p.HuntLevel > 0 || c.f.elite(enemy) {
			return &c.eliteGear
		}
		return &c.ordinaryGear
	}
	return &c.otherGear
}

func (c *campaign) turn(action string) {
	targetingLoot := strings.HasPrefix(action, "loot:") || strings.HasPrefix(action, "approach-loot:")
	if c.collectNearby && !targetingLoot && !c.v.Combat && c.v.Council == nil && c.f.pending == "" && c.f.gathering == "" && len(c.f.path) == 0 {
		for _, pile := range c.v.Loot {
			if !pile.Near {
				continue
			}
			gold, automatic := c.f.Gold, c.v.AutoLoot
			gear := c.gearCounter(pile)
			c.tick("loot:" + pile.ID + ":all")
			if c.v.AutoLoot != automatic || c.f.Gold != gold+pile.Gold || slices.ContainsFunc(c.f.Drops, func(p lootPile) bool { return p.ID == pile.ID }) {
				c.fail("selected pickup failed for " + pile.ID)
			}
			c.pilesTaken++
			c.lootGold += pile.Gold
			for _, item := range pile.Items {
				switch {
				case strings.HasPrefix(item.ID, "gear-"):
					*gear++
					c.reviewTrialPickup(item.ID)
				case item.ID == "potion" && item.Delivery == "":
					c.potionsTaken += item.Quantity
				}
			}
			break
		}
	}
	idle := 8
	if c.slowDecision() {
		idle = 14
		c.slowTurns++
	}
	c.tick(action)
	reaction := 0
	for range idle {
		c.tick("")
		if c.watchDodgeCue && c.v.Combat && c.f.Leader < len(c.v.Party) && c.v.Party[c.f.Leader].DodgeExit != nil {
			reaction++
			if reaction >= 3 {
				break
			}
		} else {
			reaction = 0
		}
	}
}
func (c *campaign) catchBreath() {
	if c.provisioned && !c.v.Combat && c.v.Afterlife == nil && len(c.v.Party) == 1 {
		if c.v.Party[0].HP*5 < c.v.Party[0].MaxHP*3 || c.f.Marks["accepted:"+passKit] > 0 && !c.f.done(passKit) {
			(&homelandPilot{c: c}).recover()
			if c.roles != nil && c.roles.matched != nil && os.Getenv("KITHLANDS_MATCHED_AID") == "1" && !c.v.Combat && c.v.Afterlife == nil && c.v.Party[0].HP*2 < c.v.Party[0].MaxHP {
				claims := c.f.ingredientClaims()
				for _, item := range c.v.Inventory {
					if item.Use == "Bandage" && item.UseBlock == "" && item.Quantity > claims.needed(item.ID) {
						c.packedBreak(c.f.Leader, item.ID)
						break
					}
				}
			}
		} else if c.roles != nil && c.roles.matched != nil && c.v.Party[0].Mana <= c.f.rules.RoadRecovery.Reserve && c.f.count("water") > 0 && os.Getenv("KITHLANDS_MATCHED_DRINK") == "1" {
			c.packedBreak(c.f.Leader, "water")
		}
	}
	if c.v.Combat || len(c.v.Party) != 1 || c.v.Party[0].HP*2 >= c.v.Party[0].MaxHP {
		return
	}
	c.t.Logf("Recovery after encounter %d at %d HP", c.encounters, c.v.Party[0].HP)
	if c.budget != nil {
		c.budget.waiting = true
		defer func() { c.budget.waiting = false }()
	}
	for range 120 {
		if c.v.Combat || c.v.Afterlife != nil || c.v.Party[0].HP*4 >= c.v.Party[0].MaxHP*3 {
			return
		}
		c.tick("")
	}
}

func (c *campaign) companionCombat() bool {
	return c.companionsOnly && c.v.Combat && len(c.v.Party) == cmp.Or(c.companionPartySize, 3)
}

func (c *campaign) fight() {
	if c.roles != nil && c.roles.matched != nil && os.Getenv("KITHLANDS_MISS_BELL") == "1" {
		for _, id := range []string{wirePuller, hookWatch} {
			if e := c.f.foe(id); e != nil && e.Chasing && e.Cast != "" {
				c.tick("")
				return
			}
		}
	}
	if c.roadAid != nil && c.roadAid.tryRally(c) {
		return
	}
	if c.handoffs != nil && c.handoffs.act(c) {
		return
	}
	v := c.v
	// Keep input cadence and auto-attacks, but leave special abilities to
	// companions once the full party is together.
	basicsOnly := c.soloBasics || c.companionCombat()
	if c.dodgeWarnings && !basicsOnly && len(v.Party) == 1 {
		defer c.catchBreath()
		if v.Party[0].Impact <= 0 && slices.ContainsFunc(v.Enemies, func(e fieldEnemy) bool {
			return e.OpeningClear || e.Remaining > 0 && e.Radius > 0 && e.ImpactSlots == 0 && e.ExposedSlots == 0
		}) {
			c.tick("")
			return
		}
		if v.Remaining <= 0 {
			for _, skill := range v.Skills {
				if skill.Counter {
					c.turn(skill.ID)
					return
				}
			}
		}
	}
	if c.dodgeWarnings && !basicsOnly && c.f.Leader < len(v.Party) {
		if exit := v.Party[c.f.Leader].DodgeExit; exit != nil {
			if len(c.f.path) == 0 {
				c.t.Logf("Dodge encounter=%d target=%s at=%v to=%v", c.encounters, v.Target, c.f.anchor(), *exit)
				c.input(fieldCommand{Go: true, point: *exit})
			} else {
				c.tick("")
			}
			return
		}
	}
	if v.Remaining > 0 {
		c.turn("")
		return
	}
	// A stationary shooter will not walk into melee. Use the same explicit
	// pursuit command as a player after a ground-click route is interrupted.
	if aim := v.Focus; (len(v.Party) == 1 || basicsOnly) && aim != nil && (aim.ShotReach > 0 || c.provisioned) && !aim.Closing && aim.Distance >= aim.Reach && aim.Clear {
		c.turn("engage:" + v.Target)
		return
	}
	if basicsOnly {
		c.turn("")
		return
	}
	heavy := false
	for _, e := range v.Enemies {
		if e.ID == v.Target {
			heavy = e.Remaining > 0
			if c.followGuardHint && e.ImpactSlots != 0 && e.ExposedSlots == 0 {
				heavy = false
			}
			break
		}
	}
	urgent := false
	for _, m := range v.Party {
		if m.HP > 0 && m.HP*2 < m.MaxHP {
			urgent = true
		}
	}
	// Deliberately use proactive heals and attack windows on specialty
	// routes. The ordinary driver never casts a heal above half health.
	if c.techniqueHits != nil && c.f.signatures() {
		ready := func(slot int) bool { return !v.Skills[slot].Locked && v.Skills[slot].Reason == "" }
		if t, r := c.f.activeTechnique(striker); r > 0 && t.Effect == "shatter" && heavy && ready(2) {
			c.turn(v.Skills[2].ID)
			return
		}
		if t, r := c.f.activeTechnique(healer); r > 0 && ready(3) && (urgent || t.Effect != "revive") {
			c.turn(v.Skills[3].ID)
			return
		}
	}
	for _, slot := range []int{4, 1, 3, 6, 8, 0, 2, 5} {
		if slot == 8 && c.maneuvers != nil && c.maneuvers.try(c) {
			return
		}
		if slot == 8 && c.skipAncestry {
			continue
		}
		s := v.Skills[slot]
		if c.roles != nil && s.Owner != c.f.Leader {
			continue
		}
		if s.Locked || s.Reason != "" || (c.onlySkill != "" && s.ID != c.onlySkill) {
			continue
		}
		if slot == 4 || slot == 1 {
			if !heavy || c.ignoreCounters {
				continue
			}
			// Keep spending mana on damage and emergency heals. Only
			// withhold the player's counters once the company is complete.
			if c.skipCounters && v.Combat && len(v.Party) == 3 {
				c.skippedCounters++
				continue
			}
		}
		if c.slowDecision() && slot == 4 && c.actions%2 == 1 {
			c.skippedInterrupts++
			continue
		}
		if (slot == 3 || slot == 6) && !urgent {
			continue
		}
		c.turn(s.ID)
		return
	}
	c.turn("")
}
func (c *campaign) fail(reason string) {
	c.t.Helper()
	c.t.Fatalf("%s at %.1fs %v, %q / %q, target %q, HP %v, pending %s", reason, c.f.Elapsed, c.f.anchor(), c.v.Objective, c.v.Message, c.f.Target, c.f.Progress.HP, c.f.pending)
}
func (c *campaign) visit(id string) {
	c.t.Helper()
	issued := false
	dial := c.f.place(id).Kind == "dial"
	initial := c.f.Marks["amber:switch"]
	for range 180 {
		if dial && c.f.Marks["amber:switch"] != initial {
			return
		}
		if dial && c.f.lights() == 7 {
			return
		}
		if id == surface && !c.f.inLock() || id == lift && c.f.inLock() {
			return
		}
		if (id == "amber_arch" && c.f.anchor().Z < -34 && c.f.anchor().X > 310) || ((id == "amber_return" || id == "amber_exit") && c.f.anchor().X < 150) || (id == "amber_gate" && c.f.anchor().X > 310) {
			return
		}
		if (id == "vault_seal" && c.f.anchor().X > 285) || ((id == "vault_return" || id == "vault_exit") && c.f.anchor().X < 150) || (id == "gateway" && c.f.anchor().X > 150) {
			return
		}
		if c.v.Combat {
			issued = false
			c.fight()
			continue
		}
		if c.f.pending != "" {
			c.turn("")
			continue
		}
		if issued && !dial && c.f.interrupted != id {
			if c.v.Message == "No path to that site." {
				c.fail("unreachable " + id)
			}
			return
		}
		c.turn("use:" + id)
		issued = true
	}
	c.fail("timeout visiting " + id)
}
func (c *campaign) storyCommand() string {
	if reply := chapterReply(c.v.Story.ID, c.v.Council); reply != "" {
		return reply
	}
	return c.v.Story.Action
}

func (c *campaign) mission(kind, id string) {
	c.t.Helper()
	if !c.attemptMission(kind, id) {
		c.fail("defeat in " + kind + " " + id)
	}
}

// Compare with the starting clear count. An earlier victory should never
// hide a wipe on the next tier.
func (c *campaign) attemptMission(kind, id string) bool {
	c.t.Helper()
	before := c.f.Marks["contract:"+id]
	c.turn(kind + ":" + id)
	if kind == "contract" {
		c.turn("contract:depart:" + id)
	}
	if c.v.Story.ID != id {
		c.fail("cannot enter " + id)
	}
	turns := 360
	if c.f.Contract != nil && c.f.Contract.Tier == reliefTier {
		turns = 720
	}
	for range turns {
		switch {
		case c.v.Story.ID == "":
			if kind == "story" {
				return c.f.Chapters[id] == len(c.f.story(id).Steps)
			}
			return c.f.Marks["contract:"+id] == before+1
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0 || c.f.Contract != nil && c.f.Contract.Delay > 0:
			c.turn("")
		case c.f.Contract != nil && c.f.Contract.Ready:
			c.input(contractTurnIn(c.t, c.f, c.v))
		case c.v.Trial != nil:
			c.turn(c.v.Trial.Serial + "guide")
		default:
			c.turn(c.storyCommand())
		}
	}
	c.fail("timeout in " + kind + " " + id)
	return false
}
func (c *campaign) questReply(id, verb string) {
	c.t.Helper()
	c.tick("talk:" + id)
	card := c.v.Council
	if card == nil || card.Selected != id || card.Errand == nil {
		if c.v.Combat {
			return
		}
		c.fail("missing conversation for " + id)
	}
	wanted := verb + ":" + id
	if verb == "complete" && slices.ContainsFunc(card.Replies, func(a answer) bool { return a.ID == "review_clue:"+id }) {
		gold, xp := c.f.Gold, c.f.Progress.XP
		c.tick("reply:review_clue:" + id)
		review := c.v.Council
		if review == nil || review.Selected != id || review.Errand == nil || review.Errand.Status != "ready" || review.Errand.Work == "" || c.f.done(id) || c.f.Gold != gold || c.f.Progress.XP != xp {
			c.fail("invalid missing clue review for " + id)
		}
		card = review
		wanted = "forfeit:" + id
	}
	if verb == "complete" && len(card.Errand.Choices) > 0 {
		if c.f.Marks["refit:"+id] > 0 {
			wanted += ":" + card.Errand.Choices[0].ID
		}
		for _, q := range c.f.memories {
			if q.ID == id {
				wanted += ":" + card.Errand.Choices[c.f.memoryBranch(q.Companion)].ID
				break
			}
		}
	}
	for _, reply := range card.Replies {
		if reply.ID != wanted {
			continue
		}
		gold, xp, items := c.f.Gold, c.f.Progress.XP, len(c.f.Equipment)
		slot := c.f.rewardSlot(id, c.f.hero(c.f.Lineup[c.f.Leader]))
		c.turn("reply:" + reply.ID)
		if verb == "complete" && c.f.done(id) {
			quotedGold := card.Errand.Gold
			if len(card.Errand.Choices) > 0 && card.Errand.Choices[0].Cash > 0 {
				quotedGold = card.Errand.Choices[0].Cash
			}
			paid := c.v.Council
			if paid == nil || paid.Selected != id || paid.Errand == nil || paid.Errand.Status != "done" || paid.Errand.XP != card.Errand.XP || paid.Errand.Gold != quotedGold {
				c.fail("missing or mismatched receipt for " + id)
			}
			receipt, ok := c.f.PaidQuests[id]
			if !ok || receipt.Gold != quotedGold || receipt.XP != card.Errand.XP || c.f.Gold-gold != receipt.Gold || c.f.Progress.XP-xp != receipt.XP {
				c.fail(fmt.Sprintf("%s promised %d gold and %d XP, recorded %d and %d, received %d and %d", id, quotedGold, card.Errand.XP, receipt.Gold, receipt.XP, c.f.Gold-gold, c.f.Progress.XP-xp))
			}
			if slices.ContainsFunc(c.f.openBook(), func(q questDef) bool {
				return q.ID == id && q.LegacyQuality > 0 && c.f.questQuality(q) == 0
			}) {
				if len(c.f.Equipment) != items || receipt.GearID != "" {
					c.fail("obsolete equipment reward for " + id)
				}
				slot = ""
			}
			if len(card.Errand.Choices) > 0 && card.Errand.Choices[0].Cash > 0 && reply.ID == "complete:"+id {
				if receipt.GearID != "" || len(c.f.Equipment) != items {
					c.fail("cash also paid gear for " + id)
				}
				slot = ""
			}
			if slot != "" || receipt.GearID != "" {
				if receipt.GearID == "" || len(c.f.Equipment) != items+1 {
					c.fail("missing or duplicated gear for " + id)
				}
				gear := c.f.Equipment[items]
				if gear.ID != receipt.GearID || gear.Slot != slot {
					c.fail("wrong reward item or slot for " + id)
				}
			}
			c.t.Logf("HANDOFF %s %d XP %d gold %q", id, receipt.XP, receipt.Gold, slot)
		}
		return
	}
	c.fail("missing " + verb + " reply for " + id)
}

func (c *campaign) acceptQuest(id string) {
	c.t.Helper()
	for _, q := range c.f.openBook() {
		if q.ID != id {
			continue
		}
		host := c.f.place(q.NPC)
		for range 5 {
			if c.v.Combat || !c.f.near(host) {
				c.visit(q.NPC)
				continue
			}
			c.questReply(id, "accept")
			if c.f.Marks["accepted:"+id] == 1 && c.f.Pinned == id {
				return
			}
		}
		break
	}
	c.fail("did not accept " + id)
}

func (c *campaign) claim(id string) {
	c.t.Helper()
	// A brief skirmish can cancel the last leg before the next tick.
	for _, q := range c.f.questBook {
		if q.ID == id && (c.v.Combat || !c.f.near(c.f.place(q.NPC))) {
			c.visit(q.NPC)
		}
	}
	c.questReply(id, "complete")
	if !c.f.done(id) {
		c.fail("unclaimed " + id)
	}
}

func ferryCheckpoint(t *testing.T, path string) *campaign {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	return &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true}
}

func ferryApproach(t *testing.T, path string, wait int, basic bool) (bool, int) {
	t.Helper()
	c := ferryCheckpoint(t, path)
	f := c.f
	c.companionsOnly = basic
	c.acceptQuest("night_ferry")
	for range wait {
		c.tick("")
	}
	c.patrolCasts, c.patrolImpacts = map[string]int{}, map[string]int{}
	c.turn("use:ferry_bank")
	for range 180 {
		if c.v.Combat {
			c.fight()
		} else if c.encounters > 0 || c.wipes > 0 {
			break
		} else if c.f.near(c.f.place("ferry_bank")) && c.f.engaging == "" {
			c.turn("engage:ravens")
		} else {
			c.turn("")
		}
	}
	t.Logf("approach seed=%d wait=%d basic=%t low=%d downs=%d counters=%d combat=%d kills=%d paired=%d casts=%v hits=%v", f.Seed, wait, basic, c.low, c.downs, c.counters, c.combat, c.kills, f.Marks["paired:night_ferry"], c.patrolCasts, c.patrolImpacts)
	if c.encounters == 0 || c.v.Combat || !basic && c.downs > 0 {
		t.Fatal("failed ferry approach")
	}
	return f.Marks["paired:night_ferry"] > 0, c.low
}

func TestFerryShore(t *testing.T) {
	if os.Getenv("KITHLANDS_FERRY_TRIOS") != "1" {
		t.Skip("set KITHLANDS_FERRY_TRIOS=1 to walk the shore")
	}
	for _, team := range [][]string{{"alden"}, {"alden", "rook"}, {"rook", "mira"}, {"alden", "mira"}, {"rook"}, {"mira"}} {
		t.Run(strings.Join(team, "-"), func(t *testing.T) {
			t.Parallel()
			f, path := pilgrimWorld(t, 2048, team[0])
			p := &pilgrimage{
				campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
				path:     path, prepared: true,
			}
			p.turn("guide:seen")
			p.recruit(team[0])
			if len(team) > 1 {
				p.visit("camp")
				p.recruit(team[1])
			}
			p.patrolQuests("letter")
			if p.f.level() < 3 {
				p.patrolQuests("watch")
			}
			p.refit()
			p.visit("warden")
			p.acceptQuest("night_ferry")
			if len(team) > 1 {
				p.input(fieldCommand{Formation: "spread"})
			}
			p.checkpoint("Start shore")
			c := ferryCheckpoint(t, path)
			completeFerryShore(c)
		})
	}
}

func completeFerryShore(c *campaign) {
	c.t.Helper()
	c.dodgeWarnings = true
	q := c.f.questLead("night_ferry")
	route := c.f.questBook[slices.IndexFunc(c.f.questBook, func(q questDef) bool { return q.ID == "passage_roosts" })].BankRoute
	if c.f.level() != 3 || c.f.patrolDestination(q).ID != q.Alternate || c.f.place(q.Alternate).dist(route.Via[len(route.Via)-1]) > interactionReach {
		c.fail("shore guidance did not lead to the landing")
	}
	walkShore(c, route.Via)
	for range 540 {
		if c.v.Combat {
			c.fight()
		} else if c.f.progress(q) >= 2 {
			break
		} else {
			c.tick("")
		}
	}
	if first, second := c.f.patrolCounts(q); first != 0 || second != 2 || c.f.patrolDestination(q).ID != q.To {
		c.fail("expected both bats before switching to wolves")
	}
	c.followPatrol(q)
	if c.f.Marks["paired:"+q.ID] != 0 || c.downs > 0 || c.wipes > 0 || c.f.progress(q) != q.Goal {
		c.fail("shore did not separate the two patrols")
	}
	c.claim(q.ID)
	c.report("Shore")
}

func TestFerryRecruitOrders(t *testing.T) {
	if os.Getenv("KITHLANDS_FERRY_TRIOS") != "1" {
		t.Skip("set KITHLANDS_FERRY_TRIOS=1 for newly recruited companies")
	}
	eachDefaultTrio(t, func(t *testing.T, team [3]string) {
		f, path := pilgrimWorld(t, 2048, team[tank])
		p := &pilgrimage{
			campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
			path:     path,
		}
		p.turn("guide:seen")
		for i, id := range team {
			if i != 0 {
				p.visit("camp")
			}
			p.recruit(id)
		}
		p.visit("warden")
		if p.f.Lineup != team || !p.f.allAutomatic() || p.v.Formation != "wedge" || p.v.Level != 3 || p.v.Guidance != "night_ferry" {
			p.fail("unexpected recruit setup")
		}
		p.acceptQuest("night_ferry")
		p.checkpoint("Recruited company")
		for _, style := range []string{"basic", "active", "moving", "spread"} {
			t.Run(style, func(t *testing.T) {
				c := ferryCheckpoint(t, path)
				c.companionsOnly = style == "basic"
				c.dodgeWarnings = style == "moving" || style == "spread"
				if style == "spread" {
					c.input(fieldCommand{Formation: "spread"})
				}
				c.patrolCasts, c.patrolImpacts = map[string]int{}, map[string]int{}
				c.followPatrol(c.f.questLead("night_ferry"))
				t.Logf("RECRUITS %s %s low=%d downs=%d wipes=%d kills=%d paired=%d hits=%v", strings.Join(team[:], "-"), style, c.low, c.downs, c.wipes, c.kills, c.f.Marks["paired:night_ferry"], c.patrolImpacts)
				if c.f.Lineup != team || c.kills == 0 || c.wipes != 0 || style != "basic" && c.downs != 0 {
					c.fail("recruited group lost the landing")
				}
			})
		}
	})
}

func TestFerryTrios(t *testing.T) {
	if os.Getenv("KITHLANDS_FERRY_TRIOS") != "1" {
		t.Skip("set KITHLANDS_FERRY_TRIOS=1 for every default company")
	}
	eachDefaultTrio(t, func(t *testing.T, team [3]string) {
		f, path := pilgrimWorld(t, 2048, team[tank])
		p := &pilgrimage{
			campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
			path:     path, prepared: true,
		}
		p.turn("guide:seen")
		p.origins(team)
		p.refit()
		p.visit("warden")
		p.checkpoint("First company")
		if v := p.f.frame(false); v.Level != 3 || v.Guidance != "night_ferry" {
			p.fail(fmt.Sprintf("expected a level three ferry introduction, got %d %q", v.Level, v.Guidance))
		}
		for _, style := range []string{"moving", "active", "no-counters", "basic"} {
			t.Run(style, func(t *testing.T) {
				c := ferryCheckpoint(t, path)
				c.dodgeWarnings = style == "moving"
				c.skipCounters = style == "no-counters"
				c.companionsOnly = style == "basic"
				c.patrolCasts, c.patrolImpacts = map[string]int{}, map[string]int{}
				c.patrolQuests("night_ferry")
				t.Logf("LANDING %s %s low=%d downs=%d wipes=%d kills=%d paired=%d counters=%d skipped=%d hits=%v", strings.Join(team[:], "-"), style, c.low, c.downs, c.wipes, c.kills, c.f.Marks["paired:night_ferry"], c.counters, c.skippedCounters, c.patrolImpacts)
				if c.f.Lineup != team || !c.f.done("night_ferry") || style == "moving" && (c.downs > 0 || c.wipes > 0) {
					c.fail("company did not clear the landing intact")
				}
				if style == "active" && (c.downs > 0 || c.wipes > 0) {
					if c.wipes > 0 || c.downs > 1 || c.patrolImpacts["Rigging echo"] < 2 {
						c.fail("unexpected loss outside a crowded echo")
					}
					retry := ferryCheckpoint(t, path)
					mobile := pilgrimage{campaign: retry, prepared: true, mobile: true}
					mobile.orders()
					retry.patrolCasts, retry.patrolImpacts = map[string]int{}, map[string]int{}
					retry.patrolQuests("night_ferry")
					t.Logf("Evade replay low=%d downs=%d wipes=%d hits=%v", retry.low, retry.downs, retry.wipes, retry.patrolImpacts)
					if retry.f.Lineup != team || !retry.f.done("night_ferry") || retry.downs > 0 || retry.wipes > 0 || retry.patrolImpacts["Rigging echo"] >= c.patrolImpacts["Rigging echo"] {
						retry.fail("mobile companions did not save the stationary leader")
					}
				}
			})
		}
	})
}

func TestCampaignGearSources(t *testing.T) {
	c := &campaign{t: t, f: fresh(t), low: 100, collectNearby: true}
	d := c.f.story("alden")
	c.tick("story:" + d.ID)
	c.visit(d.stepID(-2))
	c.tick("reply:" + d.ID + "-" + strconv.Itoa(d.Council.Correct))
	if c.f.Marks["council:"+d.ID] == 0 || len(c.gearReceived) != 0 {
		t.Fatal("resident supplies should not register as gear", c.gearReceived)
	}
	c.report("Resident")
	runErrand(t, testGame(t), d, c, d.Detour.Rewards[0].Slot, false)
	if c.gearReceived["detour"] != 1 || c.questGear != 0 || c.upgradeSources[errandGearID(d.ID)] != "detour" {
		t.Fatal("expected one detour prize across the reload", c.gearReceived)
	}
	c.report("Detour")
	legacy := fieldItem{ID: "gear-legacy"}
	c.f.Recent = []questPayout{{GearID: legacy.ID, GearHeroID: d.ID, Name: d.Resident}}
	if c.gearSource(legacy, "", nil) != "resident" {
		t.Fatal("missed a legacy resident reward")
	}
	for _, site := range []string{c.f.secondToll.mint.Order.Site, shoalFerry, coalTram} {
		action := "reply:toll:" + site + ":order:alden:cleave:Fox:200"
		if c.gearSource(fieldItem{ID: mintWeaponID}, action, nil) != "commission" {
			t.Fatal("missed Mint commission at", site)
		}
	}
}

func TestCampaignFittedUpgrade(t *testing.T) {
	f, q := readyPilotRing(t)
	c := campaign{t: t, f: f, low: 100, collectNearby: true}
	c.tick("talk:" + q.ID)
	c.tick("reply:fit:" + q.ID + ":mira")
	c.tick("reply:" + c.v.Council.Replies[0].ID)
	id := f.PaidQuests[q.ID].GearID
	if id == "" || c.gearReceived["quest"] != 1 || c.gearEquipped["quest"] != 0 {
		t.Fatal("unworn gear", c.gearReceived, c.gearEquipped)
	}
	c.tick("reply:wear_reward:" + q.ID + ":rook:" + id)
	if c.gearEquipped["quest"] != 0 {
		t.Fatal("invalid recipient counted")
	}
	c.equipFitting(q)
	if c.gearEquipped["quest"] != 1 || c.upgradeSources[id] != "" {
		t.Fatal("receipt wear missed", c.gearEquipped)
	}
	c.tick("reply:wear_reward:" + q.ID + ":mira:" + id)
	c.tick("equip:" + id)
	c.tick("equip:" + id)
	if c.gearEquipped["quest"] != 1 {
		t.Fatal("counted gear twice", c.gearEquipped)
	}
}

func TestCampaignCraftedUpgrade(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("smith").point)
	f.give("iron", 2)
	c := campaign{t: t, f: f, low: 100}
	c.tick("make:oreblade")
	if len(f.Equipment) != 1 || c.gearReceived["craft"] != 1 {
		t.Fatal("expected a crafted blade", c.gearReceived, f.Progress.Message)
	}
	blade := f.Equipment[0]
	equip := "equip:" + blade.ID
	f.Equipment[0].Minimum = f.heroLevel(f.Lineup[0]) + 1
	c.tick(equip)
	if f.Equipment[0].Equipped || c.gearEquipped["craft"] != 0 || c.upgradeSources[blade.ID] != "craft" {
		t.Fatal("rejected equip consumed the upgrade", c.gearEquipped)
	}
	f.Equipment[0].Minimum = blade.Minimum
	for _, worn := range []bool{true, false, true} {
		c.tick(equip)
		if f.Equipment[0].Equipped != worn || c.gearEquipped["craft"] != 1 {
			t.Fatal("expected one distinct crafted upgrade", worn, c.gearEquipped, f.Progress.Message)
		}
	}
}

func TestCampaignContractUpgrade(t *testing.T) {
	f := contractParty(t, "alden")
	c := &campaign{t: t, f: f, v: f.frame(true), low: 100, walkQuests: true}
	road := pilgrimage{campaign: c, prepared: true}
	road.campaignContract("alden")
	if c.gearReceived["contract"] != 1 || c.gearEquipped["contract"] != 1 {
		t.Fatal("expected one contract upgrade before the next party swap", c.gearReceived, c.gearEquipped)
	}
}

func TestFirstPartyCrossing(t *testing.T) {
	for _, seed := range ferrySeeds() {
		t.Run(strconv.FormatInt(seed, 10), func(t *testing.T) {
			firstPartyCrossing(t, seed)
		})
	}
}

func checkIdleCrossing(t *testing.T, path, formation string) {
	t.Helper()
	c := ferryCheckpoint(t, path)
	c.input(fieldCommand{Formation: formation})
	c.acceptQuest("night_ferry")
	c.patrolCasts = map[string]int{}
	c.patrolImpacts = map[string]int{}
	bank := c.f.place("ferry_bank")
	for range 300 {
		switch {
		case c.v.Combat:
			c.tick("")
		case len(c.patrolCasts) > 0 || c.wipes > 0:
			t.Logf("idle %s downs=%d wipes=%d counters=%d hits=%v", formation, c.downs, c.wipes, c.counters, c.patrolImpacts)
			if c.counters != 0 || c.patrolImpacts["Rigging dive"] == 0 || c.downs == 0 {
				t.Fatal("expected an unanswered dive to threaten an idle party")
			}
			return
		case c.f.engaging != "":
			c.turn("")
		case c.f.near(bank):
			c.turn("engage:ravens")
		case len(c.f.path) == 0:
			c.input(fieldCommand{Go: true, point: bank.point})
		default:
			c.turn("")
		}
	}
	c.fail("idle party did not resolve the landing fight")
}

func firstPartyCrossing(t *testing.T, seed int64) {
	f, path := pilgrimWorld(t, seed, "alden")
	p := &pilgrimage{
		campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
		path:     path, prepared: true,
	}
	p.turn("guide:seen")
	p.origins([3]string{"alden", "rook", "mira"})
	p.refit()
	p.visit("warden")
	p.checkpoint("Party at Elin")
	if p.gearReceived["heirloom"] != len(p.f.Lineup) || p.gearEquipped["heirloom"] > p.gearReceived["heirloom"] {
		t.Fatal("incorrect recruitment gear accounting", p.gearReceived, p.gearEquipped)
	}
	if seed == 2048 {
		for _, formation := range []string{"wedge", "column", "spread"} {
			checkIdleCrossing(t, path, formation)
		}
	}
	if out := os.Getenv("KITHLANDS_FIRST_PARTY"); seed == 2048 && out != "" {
		if err := os.Link(path, out); err != nil {
			t.Fatal(err)
		}
	}
	v := p.f.frame(false)
	if v.Guidance != "night_ferry" || len(v.Nearby) == 0 || v.Nearby[0].ID != "warden" {
		p.fail(fmt.Sprintf("expected ferry prompt at Elin, guidance=%q nearby=%v", v.Guidance, v.Nearby))
	}
	p.turn("use:" + v.Nearby[0].ID)
	if p.v.Council == nil || p.v.Council.Selected != "night_ferry" || p.f.Marks["accepted:night_ferry"] > 0 {
		p.fail(fmt.Sprintf("party introduction pin=%q card=%+v", p.f.Pinned, p.v.Council))
	}
	p.turn("reply:accept:night_ferry")
	if p.f.Pinned != "night_ferry" || p.f.Marks["accepted:night_ferry"] != 1 {
		p.fail("missing ferry acceptance")
	}
	p.checkpoint("Direct ferry")
	basic := ferryCheckpoint(t, path)
	basic.companionsOnly = true
	basic.patrolCasts, basic.patrolImpacts = map[string]int{}, map[string]int{}
	p.patrolCasts, p.patrolImpacts = map[string]int{}, map[string]int{}
	p.patrolStops = map[string]int{}
	previousLow := p.low
	p.low = 100
	for _, q := range p.f.questBook {
		if q.ID == "night_ferry" {
			moving := ferryCheckpoint(t, path)
			moving.dodgeWarnings = true
			moving.watchDodgeCue = true
			moving.patrolCasts, moving.patrolImpacts = map[string]int{}, map[string]int{}
			moving.followPatrol(q)
			t.Logf("moving landing low=%d casts=%v hits=%v", moving.low, moving.patrolCasts, moving.patrolImpacts)
			if moving.downs > 0 || moving.patrolCasts["Rigging dive"] == 0 || moving.patrolImpacts["Rigging dive"] > 0 || moving.patrolCasts["Rigging echo"] > 0 {
				moving.fail("moving party must evade the dive and prevent its echo")
			}
			basic.followPatrol(q)
			p.followPatrol(q)
			if seed == 2048 {
				if basic.patrolImpacts["Rigging echo"] == 0 || moving.low < basic.low+15 {
					p.fail(fmt.Sprintf("dodging must preserve health against an unanswered echo, moving=%d basic=%d", moving.low, basic.low))
				}
				if p.patrolStops["Rigging echo"] == 0 && (p.patrolImpacts["Rigging echo"] == 0 || moving.low < p.low+15) {
					p.fail(fmt.Sprintf("expected a successful interrupt or a costly echo, moving=%d standing=%d", moving.low, p.low))
				}
			}
		}
	}
	t.Logf("landing active=%d basic=%d active hits=%v basic hits=%v", p.low, basic.low, p.patrolImpacts, basic.patrolImpacts)
	if p.f.Marks["paired:night_ferry"] != 1 {
		p.fail("the direct approach from Elin missed the paired crossing")
	}
	if basic.patrolImpacts["Rigging dive"] == 0 || basic.low > 70 || p.low < basic.low+20 || p.downs > 0 {
		p.fail("ferry should reward responding to the dive on approach from Elin")
	}
	p.low = min(previousLow, p.low)
	p.claim("night_ferry")
	p.refit()
	p.checkpoint("Landing cleared")
	if p.wipes > 0 || !p.f.done("night_ferry") || p.f.done("letter") || p.f.Marks["accepted:letter"] > 0 {
		p.fail("direct route required a wipe or awarded the solo quest")
	}
	for _, id := range []string{"letter", "mine"} {
		if !slices.ContainsFunc(p.f.frame(false).Quests, func(row journalEntry) bool { return row.ID == id && row.Offer }) {
			p.fail("missing offer " + id)
		}
	}
	basic = ferryCheckpoint(t, path)
	basic.companionsOnly = true
	basic.patrolCasts, basic.patrolImpacts = map[string]int{}, map[string]int{}
	basic.patrolQuests("mine")
	p.patrolCasts, p.patrolImpacts = map[string]int{}, map[string]int{}
	previousLow = p.low
	p.low = 100
	p.patrolQuests("mine")
	t.Logf("direct quarry active=%d basic=%d active hits=%v basic hits=%v", p.low, basic.low, p.patrolImpacts, basic.patrolImpacts)
	if basic.patrolImpacts["Drop ore cart"] == 0 || p.patrolImpacts["Rockslide"] != 0 || p.low < basic.low+20 {
		p.fail("direct quarry route should reward responding to the ore cart")
	}
	p.low = min(previousLow, p.low)
	p.checkpoint("Quarry without the crossings")
	if p.wipes > 0 || p.f.done("watch") || p.f.done("letter") {
		p.fail("direct route failed at quarry")
	}
}

func ferrySeeds() []int64 {
	seeds := []int64{2048}
	if os.Getenv("KITHLANDS_FERRY_SAVINGS") == "1" {
		seeds = append(seeds, 2049, 2050, 42, 13, 97)
	}
	return seeds
}

func TestNightFerryJourney(t *testing.T) {
	for _, seed := range ferrySeeds() {
		t.Run(strconv.FormatInt(seed, 10), func(t *testing.T) {
			nightFerryJourney(t, seed)
		})
	}
}

func nightFerryJourney(t *testing.T, seed int64) {
	f, path := pilgrimWorld(t, seed, "alden")
	p := &pilgrimage{
		campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
		path:     path, prepared: true,
	}
	p.turn("guide:seen")
	p.origins([3]string{"alden", "rook", "mira"})
	ride := p.f.economy.Mounts["alden"]
	if p.f.level() >= ride.Level || p.f.Gold >= ride.Cost {
		p.fail("recruitment alone covered the first mount")
	}
	p.refit()
	p.patrolQuests("letter")
	p.checkpoint("First crossing")
	if seed == 2048 {
		pairs, safer := 0, 0
		for seconds := 0; seconds <= 16; seconds += 2 {
			wait := int(time.Duration(seconds) * time.Second / fieldPulse)
			paired, activeLow := ferryApproach(t, path, wait, false)
			both, basicLow := ferryApproach(t, path, wait, true)
			if paired {
				pairs++
				if both && activeLow >= basicLow+10 {
					safer++
				}
			}
		}
		if pairs < 4 || pairs == 9 || safer < 3 {
			t.Fatalf("expected chances to pair and split, with a benefit to active play, got %d paired and %d safer", pairs, safer)
		}
	}
	p.patrolCasts, p.patrolImpacts = map[string]int{}, map[string]int{}
	p.patrolQuests("night_ferry")
	if p.v.Council == nil || !p.v.Council.Solved {
		p.fail("lost ferry receipt")
	}
	at := p.f.anchor()
	p.turn("reply:track:mine")
	if p.f.Pinned != "mine" || len(p.f.path) > 0 || p.f.anchor() != at || p.f.Marks["accepted:mine"] != 0 {
		p.fail("failed to track Linn without traveling")
	}
	p.checkpoint("Night ferry")
	t.Logf("casts %v impacts %v paired %d", p.patrolCasts, p.patrolImpacts, p.f.Marks["paired:night_ferry"])
	if p.wipes > 0 || !p.f.done("night_ferry") || p.f.Marks["accepted:watch"] != 0 {
		p.fail("ferry detour disrupted the main route")
	}
	if os.Getenv("KITHLANDS_FERRY_COMPARE") == "1" {
		vault := ferryCheckpoint(t, path)
		vault.patrolQuests("mine")
		vault.ferryVault("compare")
	}
	if os.Getenv("KITHLANDS_FERRY_CHESTS") == "1" {
		vault := ferryCheckpoint(t, path)
		vault.patrolQuests("mine")
		vault.followGuardHint = true
		vault.ferryVault("chests")
	}
	if seed == 2048 {
		for _, mode := range []string{"active", "relaxed", "basic"} {
			crew := ferryCheckpoint(t, path)
			crew.relaxed = mode == "relaxed"
			crew.companionsOnly = mode == "basic"
			crew.patrolCasts, crew.patrolImpacts = map[string]int{}, map[string]int{}
			crew.patrolQuests("mine")
			crew.report("Quarry via ferry " + mode)
			t.Logf("quarry %s counters=%d casts=%v hits=%v paired=%d", mode, crew.counters, crew.patrolCasts, crew.patrolImpacts, crew.f.Marks["paired:mine"])
			if mode == "active" && (crew.f.Marks["paired:mine"] != 1 || crew.downs != 0 || crew.patrolImpacts["Rockslide"] != 0 || crew.patrolCasts["Rockfall"] > 2) {
				crew.fail("active party missed the joint approach or stalled at the hoist")
			}
			requiredHits := 2
			if crew.f.Marks["paired:mine"] == 1 {
				requiredHits = 1
			}
			if mode == "basic" && (crew.counters != 0 || crew.patrolImpacts["Slate sling"] < requiredHits || crew.patrolImpacts["Drop ore cart"] < requiredHits || crew.patrolImpacts["Rockslide"] < 1) {
				crew.fail("straight pursuit escaped the quarry warnings")
			}
			if crew.wipes != 0 || !crew.f.done("mine") || crew.f.done("watch") || crew.f.Marks["accepted:watch"] != 0 {
				crew.fail("quarry required the bridge patrol")
			}
			if os.Getenv("KITHLANDS_FERRY_VAULT") == "1" {
				vault := ferryCheckpoint(t, path)
				vault.relaxed, vault.companionsOnly = crew.relaxed, crew.companionsOnly
				vault.patrolQuests("mine")
				vault.ferryVault(mode)
			}
			if mode == "active" {
				before := crew.f.anchor()
				crew.turn("reply:track:levy")
				if crew.f.Pinned != "levy" || crew.f.anchor() != before || len(crew.f.path) > 0 || crew.f.Marks["accepted:levy"] != 0 {
					crew.fail("missing manual lead to the toll road")
				}
				crew.patrolQuests("levy")
				crew.report("Toll road via ferry")
				if crew.wipes != 0 || !crew.f.done("levy") || crew.f.Marks["accepted:drovers"] != 0 || crew.f.Marks["accepted:watch"] != 0 {
					crew.fail("lost the party route to the toll road")
				}
			}
		}
	}
	p.patrolQuests("watch")
	p.checkpoint("Back on watch")
	if p.f.level() < ride.Level || p.f.Gold+p.f.PaidQuests["watch"].Gold < ride.Cost {
		p.fail("early party route left riding more than a watch reward away")
	}
}

func (c *campaign) ferryVault(mode string) {
	c.t.Helper()
	collect := mode == "chests" || mode == "compare"
	chests := map[string]string{}
	open := func(site string) {
		c.t.Helper()
		before := len(c.f.Equipment)
		c.visit(site)
		if c.f.Refill[site] == 0 || len(c.f.Equipment) <= before {
			c.fail("missing treasure from " + site)
		}
		item := c.f.Equipment[len(c.f.Equipment)-1]
		if item.ID != c.f.LastLootGear || item.Level != c.f.economy.treasureLevels[site] {
			c.fail("incorrect chest receipt at " + site)
		}
		chests[item.ID] = site
	}
	for _, id := range []string{"bells", "queen"} {
		before := c.f.anchor()
		c.turn("reply:track:" + id)
		if c.f.Pinned != id || c.f.anchor() != before || len(c.f.path) > 0 || c.f.Marks["accepted:"+id] != 0 {
			c.fail("missing manual lead to " + id)
		}
		c.acceptQuest(id)
		c.visit("gateway")
		if id == "bells" {
			c.visit("dawn")
			if collect {
				open("strongbox")
			}
			c.visit("dusk")
			if collect {
				open("reliquary")
			}
			c.visit("vault_exit")
			c.claim(id)
			c.report("Bells via ferry " + mode)
			continue
		}
		c.dodgeWarnings = true
		if mode == "chests" {
			road := pilgrimage{campaign: c, prepared: true}
			road.refit()
			if len(chests) != 2 {
				c.fail("expected two distinct chest rewards")
			}
			for _, item := range c.f.Equipment {
				if site, ok := chests[item.ID]; ok {
					c.t.Logf("Ferry chest seed=%d site=%s item=%s level=%d rarity=%s equipped=%t", c.f.Seed, site, item.Name, item.Level, item.Rarity, item.Equipped)
				}
			}
		}
		if mode == "compare" {
			c.compareFerryQueen(chests)
			return
		}
		c.visit("vault_seal")
		if c.wipes > 0 {
			c.fail("defeat before the Queen")
		}
		c.vaultFight(c.f.reprise.Boss, mode == "basic", false)
		c.report("Queen via ferry " + mode)
		if c.f.Progress.BossWins != 1 || mode != "basic" && c.wipes != 0 || c.f.done("levy") || c.f.done("watch") {
			c.fail("unexpected outcome on the direct ferry route")
		}
		c.visit("vault_return")
		c.claim(id)
	}
}

func (c *campaign) compareFerryQueen(chests map[string]string) {
	if len(chests) != 2 || c.v.Combat {
		c.fail("expected two chest rewards and a safe Queen checkpoint")
	}
	path := filepath.Join(c.t.TempDir(), "gateway.json")
	if err := c.f.save(path); err != nil {
		c.t.Fatal(err)
	}
	bagTicks := map[bool]int{}
	for _, trial := range []struct {
		name         string
		equip, hints bool
	}{
		{"bag-active", false, false},
		{"bag-hints", false, true},
		{"equipped-active", true, false},
		{"equipped-hints", true, true},
	} {
		c.t.Run(trial.name, func(t *testing.T) {
			q := ferryCheckpoint(t, path)
			f := q.f
			if f.Progress.HP != c.f.Progress.HP || f.Mana != c.f.Mana || f.Members != c.f.Members || f.Lineup != c.f.Lineup || f.Elapsed != c.f.Elapsed {
				t.Fatal("Queen checkpoint changed on load")
			}
			for _, item := range c.f.Equipment {
				if chests[item.ID] == "" {
					continue
				}
				action := ""
				if trial.equip {
					action = "equip:" + item.ID
				}
				q.tick(action)
			}
			var rewards []string
			for _, item := range f.Equipment {
				if chests[item.ID] != "" {
					rewards = append(rewards, item.Name)
					if item.Equipped != trial.equip {
						t.Fatalf("unexpected equipment state for %s: %s", item.Name, q.v.Message)
					}
				}
			}
			if len(rewards) != 2 || q.v.Combat {
				q.fail("lost rewards or entered combat during setup")
			}
			q.dodgeWarnings = true
			q.followGuardHint = trial.hints
			q.low = 100
			q.visit("vault_seal")
			t.Logf("seal at %.1fs HP=%v mana=%v rewards=%v", f.Elapsed, f.Progress.HP, f.Mana, rewards)
			level := q.v.Level
			q.vaultFight(f.reprise.Boss, false, false)
			t.Logf("FERRY_COMPARE seed=%d mode=%s level=%d seconds=%.1f low=%d downs=%d wipes=%d counters=%d aftershocks=%d echoHits=%d", f.Seed, trial.name, level, float64(q.combat)/10, q.low, q.downs, q.wipes, q.counters, q.aftershocks, q.echoHits)
			if f.Progress.BossWins != 1 || q.wipes != 0 {
				q.fail("unexpected Queen outcome")
			}
			if !trial.equip {
				bagTicks[trial.hints] = q.combat
			} else if q.combat >= bagTicks[trial.hints] {
				t.Fatalf("chest rewards took %d ticks against %d without them", q.combat, bagTicks[trial.hints])
			}
		})
	}
}

func TestFounderDroverRoad(t *testing.T) {
	seed := int64(2048)
	if raw := os.Getenv("KITHLANDS_DROVER_SEED"); raw != "" {
		var err error
		seed, err = strconv.ParseInt(raw, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
	}
	filter, passive := strings.CutSuffix(os.Getenv("KITHLANDS_DROVER"), ":passive")
	filter, stationary := strings.CutSuffix(filter, ":stationary")
	if filter == "" {
		t.Skip("set KITHLANDS_DROVER to a founder ID, duo, duo-healer, party or all, optionally followed by :passive or :stationary")
	}
	route := "solo"
	var recruits []string
	switch filter {
	case "duo":
		recruits = []string{"rook"}
	case "duo-healer":
		recruits = []string{"mira"}
	case "party":
		recruits = []string{"rook", "mira"}
	}
	size := 1 + len(recruits)
	if size > 1 {
		route, filter = filter, "alden"
	}
	found := false
	for _, d := range fresh(t).storyDefs {
		if filter != "all" && filter != d.ID {
			continue
		}
		found = true
		t.Run(d.ID, func(t *testing.T) {
			f, path := pilgrimWorld(t, seed, d.ID)
			p := &pilgrimage{
				campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true},
				path:     path, prepared: true,
			}
			p.turn("guide:seen")
			p.recruit(d.ID)
			p.turn("guide:companions")
			for _, id := range recruits {
				p.visit("camp")
				p.recruit(id)
			}
			p.refit()
			p.checkpoint("Homecoming")
			p.dodgeWarnings = size == 1 && !stationary
			p.soloBasics = passive && size == 1
			p.companionsOnly = passive && size > 1
			p.companionPartySize = size
			p.patrolCasts, p.patrolImpacts = map[string]int{}, map[string]int{}
			leads := map[string]string{"watch": "waterline", "drovers": "mine"}
			for _, id := range []string{"letter", "watch", "waterline", "drovers", "mine", "levy"} {
				if p.f.Marks["accepted:"+id] != 0 {
					p.fail("automatic acceptance " + id)
				}
				p.patrolQuests(id)
				t.Logf("%s paired=%d", id, p.f.Marks["paired:"+id])
				lead := leads[id]
				if lead != "" {
					before := p.f.anchor()
					p.turn("reply:track:" + lead)
					if p.f.Pinned != lead || p.f.anchor() != before || len(p.f.path) > 0 {
						p.fail("missing manual lead " + lead)
					}
				}
				p.refit()
				p.checkpoint(id)
				if !passive && p.wipes > 0 {
					p.fail(route + " defeat with manual skills on " + id)
				}
				if !p.f.done(id) || p.f.Progress.Size != size || lead != "" && p.f.Pinned != lead {
					p.fail("lost " + route + " route after " + id)
				}
				t.Logf("%s warnings %v damaging hits %v", id, p.patrolCasts, p.patrolImpacts)
				clear(p.patrolCasts)
				clear(p.patrolImpacts)
				t.Logf("%s %s %s level %d gold %d encounters %d kills %d piles %d coins-only %d pickups %d wipes %d", route, d.ID, id, p.f.level(), p.f.Gold, p.encounters, p.kills, p.droppedPiles, p.coinsOnly, p.pilesTaken, p.wipes)
				t.Logf("seed %d through %s gear dropped %d collected %d quest rewards %d", seed, id, p.gearDropped, p.ordinaryGear+p.eliteGear+p.bossGear+p.otherGear, p.questGear)
			}
		})
	}
	if !found {
		t.Fatal("unknown founder", filter)
	}
}

func TestSoloDroverRoad(t *testing.T) {
	for _, seed := range []int64{2048, 2049} {
		t.Run(strconv.FormatInt(seed, 10), func(t *testing.T) {
			soloDroverRoad(t, seed)
		})
	}
}

func soloDroverRoad(t *testing.T, seed int64) {
	f := fresh(t)
	f.Seed = seed
	c := campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkQuests: true, dodgeWarnings: true, low: 100}
	c.patrolQuests("letter")
	c.acceptQuest("watch")
	for _, q := range f.questBook {
		if q.ID == "watch" {
			c.followPatrol(q)
		}
	}
	c.approachQuest("use:warden")
	c.turn("use:warden")
	c.turn("reply:complete:watch")
	at := f.anchor()
	c.turn("reply:track:waterline")
	if !f.done("watch") || f.Pinned != "waterline" || f.Marks["accepted:waterline"] != 0 || at != f.anchor() || len(f.path) != 0 {
		c.fail("expected an unaccepted lead at the warden")
	}
	file := filepath.Join(t.TempDir(), "roads.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	var err error
	f, err = testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	c.f = f
	c.v = f.step(fieldCommand{Init: true}, time.Unix(1, 0))
	if f.Pinned != "waterline" || f.Marks["accepted:waterline"] != 0 || at != f.anchor() || len(f.path) != 0 {
		c.fail("lead changed on reload")
	}
	pasture := ""
	if seed == 2048 {
		pasture = os.Getenv("KITHLANDS_PASTURE_DIR")
	}
	capture := func(id string) {
		t.Helper()
		if pasture != "" {
			if err := f.save(filepath.Join(pasture, id+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if pasture != "" {
		c.visit("farmer")
		capture("dry")
	}
	c.visit("market")
	const provisions = 12
	initial := f.count("ration")
	for range provisions {
		c.turn("buy:ration")
	}
	if f.count("ration") != initial+provisions {
		c.fail("could not stock food for the quarry road")
	}
	c.provisioned = true
	road := pilgrimage{campaign: &c, prepared: true}
	for _, id := range []string{"waterline", "drovers", "mine", "levy"} {
		road.refit()
		c.patrolQuests(id)
		if id == "waterline" || id == "drovers" {
			capture(id)
		}
		t.Logf("%s: level %d, %d fights, minimum HP %d%%, %.1f m", id, f.level(), c.encounters, c.low, c.walked)
	}
	used := initial + provisions - f.count("ration")
	t.Logf("Quarry road rations used %d", used)
	if used < 1 {
		c.fail("did not use travel food")
	}
	if f.Marks["picked:levy:"+evidenceSource] != 0 {
		c.fail("unlooted seal earned the coach discount")
	}
	if c.downs > 0 || c.wipes > 0 || f.Progress.Size != 1 {
		c.fail("solo drover route required assistance or recovery")
	}
	if pasture != "" {
		c.visit("farmer")
		capture("levy")
	}
}

func TestSoloOrchardApproach(t *testing.T) {
	f, path := pilgrimWorld(t, 2048, "rook")
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}, path: path, bonds: 1}
	p.recruit("rook")
	id := memoryID("rook", 0)
	p.turn("pin:" + id)
	check := func(warn bool) {
		t.Helper()
		for _, row := range p.v.Quests {
			if row.ID == id {
				if row.Level != 3 || !row.Offer || strings.Contains(row.Description, "level 3") != warn || row.Action != "use:hermit" {
					t.Fatal("incorrect advice on the road to Tor", row)
				}
				return
			}
		}
		t.Fatal("missing orchard offer")
	}
	check(p.f.activeLevel() < 3)
	p.patrolQuests("letter")
	p.patrolQuests("watch")
	check(false)
	p.visit("hermit")
	p.acceptQuest(id)
	for range 160 {
		if f.count("apple") >= 4 {
			break
		}
		if p.v.Combat {
			p.fight()
		} else if f.Refill["apple"] > f.Elapsed {
			p.turn("")
		} else {
			p.visit("apple")
		}
	}
	p.visit("apple")
	p.claim(id)
	if p.downs != 0 || p.wipes != 0 || f.Progress.Size != 1 || !f.done(id) {
		p.fail("unprepared orchard route")
	}
}

func TestFishingBankFixture(t *testing.T) {
	target := os.Getenv("KITHLANDS_FISHING_FIXTURE")
	if target == "" {
		t.Skip("set KITHLANDS_FISHING_FIXTURE")
	}
	f, path := pilgrimWorld(t, 2048, "alden")
	pulse(f, fieldCommand{Action: "guide:seen"})
	pulse(f, fieldCommand{Action: "story:leave"})
	bank := f.place("crossing")
	f.warp(bank.add(point{-9.1, 0}))
	wolf := f.foe("pine")
	wolf.HP, wolf.Respawn = 0, 180
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, target); err != nil {
		t.Fatal(err)
	}
}

func TestSoloFishingCommission(t *testing.T) {
	for _, founder := range []string{"alden", "brin"} {
		t.Run(founder, func(t *testing.T) { soloFishingCommission(t, founder) })
	}
}

func soloFishingCommission(t *testing.T, founder string) {
	f, path := pilgrimWorld(t, 2048, founder)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true}, path: path, bonds: 1}
	p.recruit(founder)
	p.acceptQuest("brew")
	order := func() journalEntry {
		t.Helper()
		for _, q := range p.v.Quests {
			if q.ID == "brew" {
				return q
			}
		}
		p.fail("missing commission")
		return journalEntry{}
	}
	fish, proceeds := "brook", 3
	if founder == "alden" {
		fish, proceeds = "trout", 4
		if q := order(); p.f.Gold != 10 || q.Sale != fish || q.Action != "use:market" {
			t.Fatal("expected to use the catch from the homeland", q)
		}
	} else {
		if q := order(); p.f.Gold != 10 || q.NextSite != "camp" || q.Action != "" || q.Supply != "" || q.Sale != "" {
			t.Fatal("expected a landmark without a travel command", q)
		}
		p.approachQuest("use:millrace")
		if !strings.Contains(order().Objective, "ripples") {
			p.fail("missing fishing clue")
		}
		p.visit("millrace")
	}
	p.checkpoint("Before selling")
	if q := order(); q.Sale != fish || q.Action != "use:market" || q.Supply != "" || q.NextSite != "" || p.f.count(fish) != 1 {
		t.Fatal("expected a sale after fishing", q)
	}
	p.visit("market")
	p.turn("sell:" + fish)
	if q := order(); p.f.Gold != 10+proceeds || q.Supply != "mint" || q.Sale != "" {
		t.Fatal("expected shopping list after selling fish", q)
	}
	p.turn("buy:mint")
	p.turn("buy:sage")
	if q := order(); q.Action != "use:farmer" || p.f.Gold != proceeds-1 || q.Ready {
		t.Fatal("expected a funded commission", q)
	}
	p.visit("farmer")
	p.tick("talk:brew")
	if p.v.Council == nil || !slices.ContainsFunc(p.v.Council.Replies, func(a answer) bool { return a.ID == "commission:brew:0" }) {
		p.fail("missing commission choice")
	}
	p.turn("reply:commission:brew:0")
	if !order().Ready || p.f.Gold != proceeds-3 || p.f.done("brew") {
		p.fail("commission must wait for turn-in")
	}
	p.claim("brew")
	p.checkpoint("Paid")
	if p.f.Gold != 17+proceeds || p.downs != 0 || p.wipes != 0 || p.f.Progress.Size != 1 {
		p.fail("unexpected solo reward or recovery")
	}
}

func TestSoloAbbeyRoute(t *testing.T) {
	f := fresh(t)
	c := campaign{t: t, f: f, v: pulse(f, fieldCommand{}), walkQuests: true, low: 100}
	c.patrolQuests("letter")
	c.patrolQuests("watch")
	if f.level() != 3 || f.Progress.Size != 1 {
		t.Fatalf("expected a solo level three start, got level %d with %d heroes", f.level(), f.Progress.Size)
	}
	c.approachQuest("use:hermit")
	c.acceptQuest("nettle")
	c.collectAbbeyNettle()
	c.approachQuest("use:hermit")
	c.claim("nettle")
	if c.downs > 0 || c.wipes > 0 || f.Progress.Size != 1 {
		c.fail("solo route required assistance or recovery")
	}
	t.Logf("%.1f m, %d encounters, minimum HP %d%%, finished level %d", c.walked, c.encounters, c.low, f.level())
}

func (c *campaign) collectAbbeyNettle() {
	c.t.Helper()
	var order questDef
	for _, q := range c.f.openBook() {
		if q.ID == "nettle" {
			order = q
			break
		}
	}
	if len(order.Sources) != 2 || order.Goal != 2 {
		c.fail("missing two-patch nettle order")
	}
	for _, source := range order.Sources {
		c.approachQuest("use:" + source.Site)
		for range 180 {
			if c.v.Combat {
				c.fight()
				continue
			}
			if c.f.sourceTaken(order, source) {
				break
			}
			if pile := c.f.sourcePile(order, source); pile != nil {
				if c.f.inReach(pile.point) {
					c.turn("loot:" + pile.ID + ":" + order.Item)
				} else {
					c.turn("approach-loot:" + pile.ID)
				}
			} else if c.f.engaging != "" || c.f.gathering != "" {
				c.turn("")
			} else if c.f.hasProfession(c.f.economy.Nodes[source.Site].Profession) && c.f.Refill[source.Site] <= c.f.Elapsed && c.f.near(c.f.place(source.Site)) {
				c.turn("use:" + source.Site)
			} else if c.f.foe(source.Foe) != nil {
				c.turn("engage:" + source.Foe)
			} else {
				c.turn("")
			}
		}
		if !c.f.sourceTaken(order, source) {
			c.fail("missing nettle from " + source.Site)
		}
	}
	if c.f.progress(order) != order.Goal {
		c.fail("incomplete abbey nettle delivery")
	}
}

func (c *campaign) patrolQuests(only string) {
	c.t.Helper()
	for _, q := range c.f.questBook {
		if len(q.Patrols) > 0 && !c.f.done(q.ID) && (only == "" || q.ID == only) {
			c.patrolQuest(q)
		}
	}
	if only != "" && !c.f.done(only) {
		c.fail("missing patrol " + only)
	}
}

func (c *campaign) patrolQuest(q questDef) {
	c.t.Helper()
	c.acceptQuest(q.ID)
	c.followPatrol(q)
	c.claim(q.ID)
}

func (c *campaign) followPatrol(q questDef) {
	c.t.Helper()
	if len(q.Patrols) != 2 || q.Alternate == "" {
		c.fail("expected two marked hunting grounds for " + q.ID)
	}
	for range 180 * q.Goal {
		if c.v.Combat {
			c.fight()
			continue
		}
		if c.f.progress(q) >= q.Goal {
			return
		}
		site := c.f.patrolDestination(q)
		target := q.Patrols[0]
		if site.ID == q.Alternate {
			target = q.Patrols[1]
		} else if site.ID != q.To && (q.PairedVictory == nil || site.ID != q.PairedVictory.Approach) {
			c.fail("unknown patrol destination for " + q.ID)
		}
		switch {
		case c.f.engaging != "":
			c.turn("")
		case !c.f.near(site):
			c.visit(site.ID)
		case c.f.foe(target) != nil:
			c.turn("engage:" + target)
		default:
			c.turn("")
		}
	}
	c.fail("incomplete patrol " + q.ID)
}

func (c *campaign) followOrchard() {
	c.t.Helper()
	turned := map[string]bool{}
	for {
		i := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == "orchard" })
		if i < 0 {
			c.fail("missing Amber Court journal entry")
		}
		row := c.v.Quests[i]
		id, ok := strings.CutPrefix(row.Action, "use:")
		if !ok || row.Label == "" {
			c.fail("missing orchard directions: " + row.Action)
		}
		if row.Ready {
			if id != "amber_exit" {
				c.fail("wrong orchard return route: " + id)
			}
			c.visit(id)
			return
		}
		if c.f.place(id).Kind != "dial" || turned[id] {
			c.fail("invalid orchard turn: " + id)
		}
		turned[id] = true
		c.visit(id)
	}
}

func (c *campaign) report(label string) {
	if c.wear != nil {
		c.wear.reportGold(c.t, label)
	}
	c.t.Helper()
	c.t.Logf("%s %.1fs / %.1fs combat, %d encounters, %d actions, %.0fm walked, level %d (%d XP), minimum HP %d%%, %d downs, %d gold, %d aftershocks (%d hits)", label, c.f.Elapsed, float64(c.combat)/10, c.encounters, c.actions, c.walked, c.v.Level, c.v.XP, c.low, c.downs, c.v.Gold, c.aftershocks, c.echoHits)
	if c.collectNearby {
		c.t.Logf("%s cumulative totals: %d combat wins, %d piles across all sources, %d coins only, %d gear dropped", label, c.kills, c.droppedPiles, c.coinsOnly, c.gearDropped)
		c.t.Logf("%s cumulative nearby pickups: %d piles, %d gold, gear (ordinary %d, elite %d, boss %d, other %d), potions (picked up %d, carried %d)", label, c.pilesTaken, c.lootGold, c.ordinaryGear, c.eliteGear, c.bossGear, c.otherGear, c.potionsTaken, c.f.count("potion"))
		total, upgrades := 0, 0
		var rows []string
		for _, source := range slices.Sorted(maps.Keys(c.gearReceived)) {
			total += c.gearReceived[source]
			upgrades += c.gearEquipped[source]
			rows = append(rows, fmt.Sprintf("%s %d/%d", source, c.gearReceived[source], c.gearEquipped[source]))
		}
		c.t.Logf("%s cumulative gear: %d acquired, %d upgrades equipped, %d chests opened. Acquired/equipped by source: %s", label, total, upgrades, c.chests, cmp.Or(strings.Join(rows, ", "), "none"))
	}
}

func (c *campaign) forgeStonecut(visit func(string)) {
	c.t.Helper()
	f := c.f
	price, ok := f.ask(f.economy.Exchange.Markets["market"], "iron")
	needed := max(0, 4-f.count("iron"))
	if !ok || f.Gold < price*needed {
		c.fail("cannot afford iron for Linn and the party")
	}
	for range needed {
		c.turn("buy:iron")
	}
	visit("smith")
	count := len(f.Equipment)
	c.turn("make:oreblade")
	if len(f.Equipment) != count || f.Marks["order:smith"] != 1 {
		c.fail("first Stonecut edge should be set aside for Linn")
	}
	c.turn("make:oreblade")
	if len(f.Equipment) != count+1 || f.Trades["Blacksmithing"] == 0 {
		c.fail("expected one personal blade after two crafts")
	}
	blade := f.Equipment[count]
	if blade.TemplateID != "stonecut" || blade.ID == "" || blade.Equipped {
		c.fail("expected a new Stonecut edge in bags")
	}
	c.turn("equip:" + blade.ID)
	if !slices.ContainsFunc(f.Equipment, func(item fieldItem) bool {
		return item.ID == blade.ID && item.Equipped && item.OwnerID != "" && item.OwnerID == f.wearer(blade)
	}) {
		c.fail("party did not equip the newly forged Stonecut edge")
	}
}

func TestFieldCampaign(t *testing.T)        { runFieldCampaign(t, false, "") }
func TestFieldCampaignRelaxed(t *testing.T) { runFieldCampaign(t, true, "") }
func TestFieldCampaignPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_CAMPAIGN_PRESSURE") != "1" {
		t.Skip("extended campaign comparison")
	}
	for _, mode := range []string{"uncountered", "basic"} {
		t.Run(mode, func(t *testing.T) { runFieldCampaign(t, false, mode) })
	}
}

func TestCampaignBossChoices(t *testing.T) {
	if os.Getenv("KITHLANDS_CAMPAIGN_PRESSURE") != "1" {
		t.Skip("matched boss checkpoints")
	}
	for _, seed := range []int64{2048, 1218, 1812, 19073} {
		t.Run(strconv.FormatInt(seed, 10), func(t *testing.T) {
			runCampaignSeed(t, false, "choices", seed)
		})
	}
}

func (c *campaign) compareBossChoices(id string) {
	path := filepath.Join(c.t.TempDir(), "arrival.json")
	if err := c.f.save(path); err != nil {
		c.t.Fatal(err)
	}
	policies := []string{"active", "delayed", "no-counters", "basic"}
	delays := map[string]int{"900ms": 9, "1500ms": 15}
	if os.Getenv("KITHLANDS_WARNING_DELAYS") == "1" {
		policies = append(policies, "900ms", "1500ms")
	}
	for _, policy := range policies {
		c.t.Run(id+"/"+policy, func(t *testing.T) {
			f, err := testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			f.graveyards = true
			if f.Progress.HP != c.f.Progress.HP || f.Mana != c.f.Mana || f.Members != c.f.Members || f.Lineup != c.f.Lineup || f.Elapsed != c.f.Elapsed {
				t.Fatal("arrival changed on load")
			}
			q := campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100,
				relaxedParty: policy == "delayed", skipCounters: policy == "no-counters", companionsOnly: policy == "basic"}
			if q.v.Combat {
				q.encounters = 1
			}
			boss := f.foe(id)
			if boss == nil {
				t.Fatal("missing boss", id)
			}
			if delay, ok := delays[policy]; ok {
				q.replayVaultWarnings(boss, delay)
				return
			}
			q.turn("engage:" + id)
			for q.ticks < 1500 && boss.HP > 0 && q.wipes == 0 {
				q.fight()
			}
			won := boss.HP <= 0 && q.wipes == 0
			t.Logf("TRIAL %s,%s,%d,%t,%.1f,%d,%d,%d,%d,%d,%d,%d", id, policy, f.Seed, won, float64(q.ticks)/10, q.low, q.downs, q.tankHits, q.tankHeals, q.counters, q.skippedInterrupts, q.skippedCounters)
			if policy == "basic" && id == "vault_hound" && won {
				q.fail("basic attacks alone defeated Vesper on the campaign route")
			}
			if q.combat == 0 || !won && (q.wipes == 0 || policy == "active" || policy == "delayed") {
				q.fail("boss replay failed")
			}
		})
	}
}

func (c *campaign) replayVaultWarnings(boss *foeState, delay int) {
	w := warningClock{delay: delay, single: true}
	late := 0
	c.tick("engage:" + boss.ID)
	for c.ticks < 1500 && boss.HP > 0 && c.wipes == 0 {
		action := w.counter(c.v, c.ticks)
		if action == "" {
			if c.ticks%9 == 0 {
				action = rotationWithoutCounters(c.v)
			}
			c.tick(action)
			continue
		}
		before := c.counters
		expired := c.f.expiredCounter(action, fieldPulse.Seconds())
		c.tick(action)
		if expired && c.counters == before {
			late++
		} else if c.counters != before+1 {
			c.fail("unconfirmed counter " + action)
		}
	}
	won := boss.HP <= 0 && c.wipes == 0
	unanswered := w.warnings - c.counters - late - w.unavailable
	c.t.Logf("VAULT %s,%d,%d,%t,%.1f,%d,%d,%d,%d,%d,%d,%d", boss.ID, c.f.Seed, delay*100, won, float64(c.ticks)/10, c.low, c.downs, w.warnings, c.counters, w.unavailable, late, unanswered)
	if !won {
		c.fail("timed vault counters did not defeat " + boss.ID)
	}
	if w.warnings == 0 || c.counters == 0 || unanswered < 0 {
		c.fail("incomplete vault warning replay")
	}
}

func (c *campaign) vaultFight(id string, basic, preparedQueen bool) {
	c.t.Helper()
	before := c.wipes
	c.f.graveyards = basic
	c.companionsOnly = basic
	if basic && c.f.Leader != tank {
		leader := tank
		c.input(fieldCommand{Leader: &leader})
		if c.v.Leader != tank {
			c.fail("could not take control of the tank at " + id)
		}
	}
	lowest := 100
	c.turn("engage:" + id)
	for range 300 {
		m := c.v.Party[tank]
		lowest = min(lowest, 100*m.HP/m.MaxHP)
		if c.f.departed() {
			if !c.companionsOnly || c.wipes != before+1 || len(c.f.Afterlife.Hits) == 0 {
				c.fail("unexpected defeat at " + id)
			}
			last := c.f.Afterlife.Hits[len(c.f.Afterlife.Hits)-1]
			c.t.Logf("%s final hit %s (%q) for %d on %s, boss HP %d/%d", id, last.Enemy, last.Cast, last.Damage, last.Hero, last.EnemyHP, last.EnemyMaxHP)
			c.recoverParty("reclaim")
			c.f.graveyards = true
			c.companionsOnly = false
			c.followGuardHint = true
			c.report("Reclaimed at " + id)
			c.turn("engage:" + id)
			continue
		}
		if c.f.foe(id) == nil {
			break
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.turn("")
		}
	}
	if basic && preparedQueen && c.wipes == before {
		c.t.Logf("Equipped Belfry party survived with tank at %d%% minimum health", lowest)
		if lowest > 25 || c.f.Progress.BossWins != 1 {
			c.fail("equipped party avoided danger without tank skills")
		}
	} else if basic && (c.wipes != before+1 || c.companionsOnly) {
		c.fail("expected a defeat and a return at " + id)
	}
	c.companionsOnly = basic
}

func runFieldCampaign(t *testing.T, relaxed bool, mode string) {
	runCampaignSeed(t, relaxed, mode, 2048)
}

func (p *pilgrimage) campaignContract(id string) {
	p.t.Helper()
	p.refit()
	p.mission("contract", id)
	p.refit()
}

func TestCampaignResumesPressureAfterRescue(t *testing.T) {
	for _, mode := range []string{"basic", "uncountered"} {
		t.Run(mode, func(t *testing.T) {
			c := campaign{t: t, f: &fieldSession{graveyards: true}, wipes: 3}
			c.resumeAfterRescue(mode, 2)
			if c.companionsOnly != (mode == "basic") || c.skipCounters != (mode == "uncountered") || c.f.graveyards {
				t.Fatalf("after rescue: basic=%t skip counters=%t graveyards=%t", c.companionsOnly, c.skipCounters, c.f.graveyards)
			}
		})
	}
}

func (c *campaign) resumeAfterRescue(mode string, beforeRescue int) {
	switch mode {
	case "basic":
		if c.wipes != beforeRescue+1 || c.companionsOnly {
			c.fail("expected one defeat and a successful return")
		}
		c.companionsOnly = true
	case "uncountered":
		if c.wipes != beforeRescue+1 || c.skipCounters {
			c.fail("expected an uncountered Archivist defeat and a successful retry")
		}
		c.skipCounters = true
	default:
		return
	}
	c.f.graveyards = false
}

func runCampaignSeed(t *testing.T, relaxed bool, mode string, seed int64) {
	if testing.Short() {
		t.Skip("full campaign")
	}
	// A freshly created expedition provides a fixed layout seed. The simulation
	// never uses the local desktop save, even if the launcher is running.
	g := testGame(t)
	tmp := filepath.Join(t.TempDir(), "campaign.json")
	initial, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	initial.Seed = seed
	initial.AutoLoot = true
	initial.Foes = nil // Regenerate the first patrol positions using that same seed.
	if err = initial.save(tmp); err != nil {
		t.Fatal(err)
	}
	f, err := g.newField(fieldShared, tmp)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{walkQuests: true, collectNearby: true, relaxed: relaxed, t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100}
	c.skipCounters = mode == "uncountered"
	c.companionsOnly = mode == "basic"
	c.visit("plot")
	c.visit("mint")
	for _, h := range f.heroes[:3] {
		c.mission("story", h.ID)
	}
	c.report("Founding party")
	c.visit("plot")
	c.visit("bench")
	c.turn("make:coat")
	if f.Progress.Weave < 1 {
		c.fail("failed to weave")
	}
	c.visit("mint")
	c.visit("millrace")
	c.patrolQuests("letter")
	c.patrolQuests("watch")
	c.acceptQuest("soup")
	c.visit("hearth")
	c.turn("make:broth")
	c.visit("warden")
	c.claim("soup")
	c.acceptQuest("smith")
	c.acceptQuest("brew")
	c.visit("market")
	c.turn("buy:mint")
	c.turn("buy:sage")
	c.forgeStonecut(c.visit)
	c.visit("distillery")
	c.turn("make:brew")
	c.visit("well")
	c.visit("farm")
	c.visit("orchard")
	c.visit("herbbed")
	c.visit("farmer")
	c.claim("brew")
	c.acceptQuest("cloth")
	c.acceptQuest("nettle")
	c.acceptQuest("cache")
	c.acceptQuest("orchard")
	c.visit("apiary")
	c.visit("apple")
	c.collectAbbeyNettle()
	c.visit("abbey")
	c.visit("cache")
	c.visit("farm")
	c.visit("orchard")
	c.visit("herbbed")
	c.visit("hermit")
	c.claim("nettle")
	c.visit("crossing")
	c.visit("iron")
	c.patrolQuests("mine")
	c.acceptQuest("bells")
	c.visit("quarry_road")
	c.claim("smith")
	c.visit("silver")
	c.visit("crystal")
	road := pilgrimage{campaign: c, prepared: true}
	road.refit()
	c.report("Valley trades")
	c.visit("gateway")
	c.visit("dawn")
	c.visit("strongbox")
	c.visit("dusk")
	c.visit("reliquary")
	c.visit("vault_exit")
	c.claim("bells")
	c.acceptQuest("queen")
	road.refit()
	c.visit("gateway")
	c.visit("vault_seal")
	if mode == "choices" {
		c.compareBossChoices(f.reprise.Boss)
	}
	c.vaultFight(f.reprise.Boss, mode == "basic", true)
	f = c.f
	if f.Progress.BossWins != 1 {
		c.fail("queen survived")
	}
	c.report("Belfry")
	c.visit("vault_return")
	c.visit("hermit")
	c.claim("cache")
	c.visit("amber_gate")
	c.followOrchard()
	c.claim("orchard")
	road.refit()
	c.acceptQuest("vesper")
	c.visit("amber_gate")
	c.visit("amber_arch")
	if mode == "choices" {
		c.compareBossChoices("vault_hound")
		return
	}
	c.vaultFight("vault_hound", mode == "basic", false)
	f = c.f
	if f.Marks["kill:warden_hound"] != 1 {
		c.fail("failed to defeat Vesper")
	}
	c.companionsOnly = mode == "basic"
	c.visit("amber_return")
	c.visit("hermit")
	c.claim("vesper")
	road.prepared = !relaxed
	road.refit()
	c.report("Amber Court")
	c.claim("queen")
	road.refit()
	c.visit("market")
	c.turn("buy:flax")
	c.visit("bench")
	c.turn("make:quest_cloth")
	c.visit("farmer")
	c.claim("cloth")
	c.patrolQuests("")
	road.refit()
	c.report("Valley patrols")
	c.visit("camp")
	for _, h := range f.heroes[3:] {
		c.mission("story", h.ID)
	}
	c.report("All origins")
	contracts := 0
	for _, h := range f.heroes {
		c.visit("camp")
		c.turn("swap:" + h.ID)
		if !relaxed {
			c.turn("mastery:" + h.ID + ":valor")
		}
		road.campaignContract(h.ID)
		contracts++
		if contracts == 5 {
			c.report("Five contracts")
		}
	}
	c.visit("market")
	for _, id := range []string{"trout", "sage", "flax", "mint", "iron", "sage", "flax"} {
		c.turn("buy:" + id)
	}
	c.visit("bench")
	for _, product := range []string{"riverhide", "flaxlinen", "ironink"} {
		c.turn("make:guild_" + product)
	}
	flax, bandages, practice := f.count("flax"), f.count("bandage"), f.tradeXP("First Aid")
	c.turn("make:bandage")
	if f.count("flax") != flax-1 || f.count("bandage") <= bandages || f.tradeXP("First Aid") <= practice {
		c.fail("failed to craft a flax bandage and gain First Aid experience")
	}
	for _, p := range c.v.Professions {
		if p.Level == 1 && p.XP == 0 {
			c.fail("unused profession: " + p.Name)
		}
	}
	for _, quest := range f.questBook {
		if !f.done(quest.ID) {
			c.fail("unfinished quest: " + quest.ID)
		}
	}
	if relaxed && mode == "" {
		unprepared := reloadOrders(t, c.f)
		unprepared.graveyards = true
		trial := campaign{
			t: t, f: unprepared, v: unprepared.frame(true), low: 100,
			walkQuests: true, collectNearby: true, relaxed: true,
			followGuardHint: true, dodgeWarnings: true,
		}
		trial.input(fieldCommand{Formation: "spread"})
		trial.rescue()
		trial.report("Rescue without changing contract gear")
		road.prepared = true
		road.refit()
	}
	c.report("All first contracts")
	beforeRescue := c.wipes
	c.f.graveyards = mode == "basic" || mode == "uncountered"
	c.followGuardHint = mode == ""
	c.dodgeWarnings = mode == ""
	if relaxed && mode == "" {
		c.input(fieldCommand{Formation: "spread"})
		if c.v.Formation != "spread" {
			c.fail("unable to spread before the rescue")
		}
	}
	c.rescue()
	c.dodgeWarnings = false
	c.followGuardHint = false
	c.report("Confluence")
	if relaxed && mode == "" && c.wipes != beforeRescue {
		c.fail("equipped party wiped on the rescue")
	}
	c.resumeAfterRescue(mode, beforeRescue)
	f = c.f
	if !c.relaxed {
		basicsBefore := c.tankBasics
		for _, h := range f.heroes {
			c.visit("camp")
			c.turn("swap:" + h.ID)
			road.campaignContract(h.ID)
			if f.Marks["contract:"+h.ID] != 2 {
				c.fail("repeat failed " + h.ID)
			}
		}
		if mode == "basic" {
			if !c.companionsOnly || c.tankBasics == basicsBefore {
				c.fail("expected basic attacks on second contracts")
			}
			t.Logf("Second contracts: %d tank basic attacks after the Archivist retry", c.tankBasics-basicsBefore)
		}
		c.report("All second contracts")
	}
}
