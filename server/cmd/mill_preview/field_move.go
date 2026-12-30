package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func (m navMesh) approach(a, b point, dist float64) point {
	if m.clear(a, b) {
		return a.toward(b, dist)
	}
	path := m.route(a, b)
	if len(path) == 0 {
		return a
	}
	return a.toward(path[0], dist)
}

func (f *fieldSession) moveSpeed(i int) float64 {
	if f.channeling(i) {
		return 2.2
	}
	speed := 5.65
	if i == f.Leader {
		speed = 4.6
	}
	if f.rider != "" {
		speed *= f.economy.Mounts[f.rider].Speed
	}
	return speed
}

func (f *fieldSession) walkLeader(dt float64) {
	a := f.anchor()
	next := a
	speed := f.moveSpeed(f.Leader)
	aboard := f.onReedboat(a)
	if aboard {
		speed = f.reedboatSpeed(speed)
	}
	if f.direction != (point{}) {
		next = f.walkPastHost(a, f.travelMesh().slide(a, f.direction.mul(dt*speed)))
	} else if len(f.path) > 0 {
		next = a.toward(f.path[0], speed*dt)
		if next == f.path[0] {
			f.path = f.path[1:]
		}
	}
	if aboard && f.onLaunch(a) {
		f.launchMotion(a, next)
	}
	if next != a {
		if f.reins != nil && f.rider != "" {
			f.rideGate(a, next)
		}
		if f.Marks[quietStride] > 0 && f.Marks[quietStride] <= 3 {
			f.quietStep(a, next)
		}
		if f.Marks[cinderHeat] > 0 {
			f.carryCinder(next.dist(a))
		}
		if f.Marks[shoalActive] > 0 && f.grovewalk.fish != nil {
			f.grovewalk.fish.wade(f, a, next)
		}
		if aboard && f.Marks[towLoad] > 0 {
			f.takeTowWater(a, next)
		}
		f.Facing = next.sub(a).mul(1 / next.dist(a))
		f.Members[f.Leader] = next
		if f.Marks[eaveCarry] > 0 {
			f.turnEaves(a, next)
		}
		if f.rider != "" && !f.ridingGround() {
			f.rider = ""
		}
	}
}

func (f *fieldSession) orderFormation(shape string) {
	if shape == "spread" && f.Progress.Size > 1 {
		for i := range f.Foes {
			e := &f.Foes[i]
			if !liveBlast(e) || f.blastPatrol(e).crowdPower(e.Cast) <= 0 {
				continue
			}
			if e.ID == pressHound || f.impactCount(point{e.AOEX, e.AOEZ}, e.Radius) > 1 {
				f.Cooldowns["spread"] = max(f.Cooldowns["spread"], e.Remaining)
			}
		}
	} else {
		delete(f.Cooldowns, "spread")
	}
	if f.Formation != shape || f.Cooldowns["spread"] > 0 {
		f.Formation = shape
		f.lastPatrolInput = f.Elapsed
		f.dirty = true
	}
}

func (f *fieldSession) move(dt float64) {
	f.escort(dt)
	f.lockTick(dt)
	f.walkLeader(dt)
	if stage := f.Marks[mothStage]; stage > 0 && stage < 4 && f.swarm.moth != nil {
		f.swarm.moth.fly(f, dt)
	}
	if f.onReedboat(f.anchor()) {
		f.seatReedboat()
		return
	}
	if f.ReturningGrace > 0 && f.direction == (point{}) && len(f.path) == 0 {
		return
	}
	if f.lootWalk != nil && (len(f.path) == 0 || f.inReach(f.lootWalk.point)) {
		f.path = nil
		f.lootWalk = nil
	}
	next := f.anchor()
	focus := f.formationTarget()
	var entries []point
	if focus == nil && f.direction == (point{}) && len(f.path) == 0 && f.pending == "" && f.engaging == "" {
		entries = f.waveEntries()
		if len(entries) > 0 && (next.dist(entries[0]) > formationTether || !f.mesh.clear(next, entries[0])) {
			entries = nil
		}
	}
	if line := f.handoffLine; line != nil {
		if focus == nil && len(entries) == 0 && f.restingFormation() {
			return
		}
		if focus == nil || line.target != focus.ID || line.enemy.dist(focus.point) > .25 || line.shape != f.Formation || line.members[f.Leader] != f.anchor() {
			f.handoffLine = nil
		}
	}
	forward := f.Facing
	if focus != nil && focus.dist(next) > .1 {
		forward = focus.point.sub(next).mul(1 / focus.dist(next))
	}
	if len(entries) > 0 && next.dist(entries[0]) > .1 {
		forward = entries[0].sub(next).mul(1 / next.dist(entries[0]))
	}
	side := f.wings(forward)
	spread := f.Formation == "spread" && f.Cooldowns["spread"] > 0
	for j := 1; j < f.Progress.Size; j++ {
		i := (f.Leader + j) % f.Progress.Size
		step := dt * f.moveSpeed(i)
		if goal, ok := f.posts[f.Lineup[i]]; ok {
			if goal.dist(next) <= 12 && f.Progress.HP[i] > 0 {
				f.Members[i] = f.mesh.approach(f.Members[i], goal, step)
				continue
			}
			delete(f.posts, f.Lineup[i])
		}
		if f.Progress.HP[i] == 0 {
			continue
		}
		wing := side.mul(float64(2*j - 3))
		if len(entries) > 0 {
			goal := f.firingPosition(i, &fieldEnemy{point: entries[0]}, wing, entries[1:], false)
			f.Members[i] = f.mesh.approach(f.Members[i], goal, step)
			continue
		}
		_, plan := f.plan(i)
		f.Members[i] = f.mobileStep(i, j, wing, step, focus, plan.Evade || spread)
	}
}

func (f *fieldSession) questLead(required string) questDef {
	for i := len(f.questBook) - 1; i >= 0; i-- {
		q := f.questBook[i]
		if q.ID != required {
			continue
		}
		if f.questUnlocked(q) {
			return q
		}
		required = q.After
	}
	return questDef{}
}

func (f *fieldSession) ferryLead(required string) fieldOption {
	q := f.questLead(required)
	if q.ID == "" {
		return fieldOption{}
	}
	lead := fieldOption{ID: q.NPC, Label: "Ask " + f.place(q.NPC).Name, Preview: q.Name}
	switch f.hostStatus(q) {
	case "ready":
		lead.Label = "Return to " + f.place(q.NPC).Name
	case "active":
		switch {
		case len(q.Patrols) == 2:
			dest := f.patrolDestination(q)
			lead.ID = dest.ID
			lead.Label = dest.Name
			if pair := q.PairedVictory; pair != nil && dest.ID == pair.Approach {
				lead.Preview = pair.Preview
				break
			}
			if dest.ID == q.To && f.Progress.Size == 1 {
				lead.BankRoute = q.BankRoute
			}
			patrol := q.Patrols[0]
			if dest.ID == q.Alternate {
				patrol = q.Patrols[1]
			}
			count, quota := f.patrolQuota(q, patrol)
			foe, level := f.patrolTarget(q, patrol)
			lead.Preview = fmt.Sprintf("Lv %d · %s %d/%d", level, foe, count, quota)
			if wait := f.patrolReturn(patrol); wait != "" && dest.dist(f.anchor()) <= 12 {
				lead.Preview = wait
			}
		case f.needsPreparation(q) && f.count(q.Item) >= q.Goal:
			lead.ID = q.Prepare.Site
			lead.Label = f.place(lead.ID).Name
			lead.Preview = q.Prepare.Action
		case q.Item != "":
			lead.ID = q.To
			lead.Label = f.place(q.To).Name
			lead.Preview = q.Objective
		}
	}
	return lead
}

func (f *fieldSession) roomLoot(exit fieldSite) bool {
	for _, pile := range f.Drops {
		if (pile.Gold > 0 || len(pile.Items) > 0) && exit.dist(pile.point) <= lootSight && f.mesh.clear(exit.point, pile.point) {
			return true
		}
	}
	return false
}

func (f *fieldSession) huntDoorPreview(site string) string {
	var boss *foeState
	switch {
	case site == "vault_seal" && f.Marks["bells"] >= 2:
		boss = f.foe(f.reprise.Boss)
	case site == "amber_arch" && f.Marks["amber:opened"] > 0:
		boss = f.foe("vault_" + f.court.Throne.ID)
	}
	if boss == nil {
		return ""
	}
	for _, q := range f.questBook {
		if q.Rematch != nil && q.Event == "kill:"+boss.Kind && f.hostStatus(q) == "offer" {
			if lead := f.questLead(q.ID); lead.ID != "" {
				return q.Name + "\nEarly wins won’t count\nSee " + f.place(lead.NPC).Name + " first"
			}
		}
	}
	return ""
}

func (f *fieldSession) bossDoor(id, room, exit string) string {
	if boss := f.foe(id); boss != nil {
		return fmt.Sprintf("Enter %s · Lv %d boss", room, boss.Level)
	}
	action := "Enter"
	if f.roomLoot(f.place(exit)) {
		action = "Loot inside"
	}
	if _, wait := f.patrolDelay(id); wait > 0 {
		return fmt.Sprintf("%s · Boss in %ds", action, int(math.Ceil(wait)))
	}
	return action + " · " + room
}

func (f *fieldSession) siteAction(site fieldSite) (option, bool) {
	if site.BenchAfter != "" {
		site = f.workshopSite(site)
	}
	if strings.HasPrefix(site.ID, "herb_sample_") {
		return f.herbOption(site)
	}
	if strings.HasPrefix(site.ID, "sample_cut_") {
		return f.miningOption(site)
	}
	if site.Kind == "utility" {
		return f.utilityOption(site)
	}
	if site.Kind == "plumb" {
		return f.plumbOption(site)
	}
	if site.Kind == "wage" {
		return f.wageOption(site)
	}
	if site.Kind == "grovewalk" {
		return f.grovewalkOption(site)
	}
	if site.Kind == "hearing" {
		return f.hearingOption(site)
	}
	if site.Kind == "choir" {
		return f.choirOption(site)
	}
	if site.Kind == "lift" {
		return f.liftOption(site)
	}
	if site.Kind == "quorum" {
		return f.quorumOption(site)
	}
	if site.Kind == "swarm" {
		return f.swarmOption(site)
	}
	if site.Kind == "side" {
		if s := f.sideAt(site.ID); s != nil {
			if s.service != nil && f.done(s.quest.ID) {
				if label := s.service(f, site, false); label != "" {
					return option{ID: site.ID, Label: label}, true
				}
			}
			if s.offersRest(f, site) {
				return option{ID: site.ID, Label: "Rest at " + site.Name}, true
			}
			return s.jobs(f).option(site)
		}
		return option{}, false
	}
	if site.Kind == "flue" {
		return f.flueOption(site)
	}
	if site.Kind == "assay" {
		return f.assayOption(site)
	}
	if site.Kind == "reedway" {
		return f.reedwayOption(site)
	}
	if site.Kind == "ward_marker" {
		return f.inkOption(site)
	}
	if site.Kind == "work_order" {
		return f.workshopOption(site)
	}
	if site.Kind == "testimony" {
		return f.testimonyOption(site)
	}
	if site.Kind == "conch" {
		return f.conchOption(site)
	}
	if site.Kind == "roost" {
		return f.roostOption(site)
	}
	if site.Kind == "apiary" {
		return f.apiaryOption(site)
	}
	if site.Kind == "ceremony" {
		_, ready := f.readyCeremony(site)
		return option{ID: site.ID, Label: site.Name}, ready
	}
	if f.Marks["inspect:"+site.ID] > 0 {
		return option{ID: site.ID, Label: f.inspectionLabel(site)}, true
	}
	if site.Kind == "ferry" {
		if f.done(site.Requires) {
			return option{ID: site.ID, Label: "Sail to " + f.place(site.Destination).Name}, true
		}
		lead := f.ferryLead(site.Requires)
		return option{ID: site.ID, Label: "Ferry closed · " + lead.Label}, lead.ID != ""
	}
	if site.dungeonExit() && f.roomLoot(site) {
		return option{ID: site.ID, Label: "Exit · Loot remains"}, true
	}
	if site.ID == "amber_arch" && f.Marks["amber:opened"] > 0 {
		return option{ID: site.ID, Label: f.bossDoor("vault_"+f.court.Throne.ID, "den", "amber_return")}, true
	}
	if site.ID == "vault_seal" {
		label := fmt.Sprintf("Locked · %d/2 bells", f.Marks["bells"])
		if f.Marks["bells"] >= 2 {
			label = f.bossDoor(f.reprise.Boss, "belfry", "vault_return")
		}
		return option{ID: site.ID, Label: label}, true
	}
	if site.Tone > 0 {
		verb := "Ring "
		if f.Marks["visit:"+site.ID] != 0 {
			verb = "Ring again · "
		}
		return option{ID: site.ID, Label: verb + site.Name}, true
	}
	if site.ID == f.reprise.Chart.ID {
		return option{ID: site.ID, Label: site.Name}, f.bellReady()
	}
	if site.ID == f.reprise.Lift.ID {
		label, _ := f.bellLiftLabel()
		return option{ID: site.ID, Label: label}, f.bellLiftReady()
	}
	if q := f.investigationAt(site.ID); q != nil {
		return option{ID: site.ID, Label: q.Investigate}, true
	}
	if site.Kind == "search" {
		if f.combAt(site.ID) > 0 {
			return option{ID: site.ID, Label: f.wild.BeeLine.Tip}, true
		}
		return option{}, false
	}
	if strings.HasPrefix(site.ID, lockPrefix) {
		return f.lockOption(site)
	}
	if site.Kind == "detour_work" {
		job, ok := f.bakerySite(site)
		if ok && job.Remaining > 0 {
			job.Action += " · " + strconv.Itoa(job.Remaining) + " left"
		}
		return option{ID: site.ID, Label: job.Action}, ok
	}
	if site.Kind == "detour" {
		return f.detourOption(site)
	}
	if site.Kind == "nursery" {
		return f.nurseryOption(site)
	}
	if site.Kind == "shift" {
		return f.watchOption(site)
	}
	if site.Kind == "toll" {
		return f.tollOption(site)
	}
	if site.Kind == "aid" {
		return f.fellowOption(site)
	}
	if site.Kind == "legacy" {
		return f.heritageOption(site)
	}
	if strings.HasPrefix(site.ID, "rootbed_") && !f.springOpen(site.ID) {
		return option{}, false
	}
	if _, ok := f.economy.Nodes[site.ID]; ok && site.ID != "mint" {
		if f.fishingLineReady(site.ID) {
			return option{ID: site.ID, Label: "Reel in the second bite"}, true
		}
		return option{ID: site.ID, Label: site.Name}, f.Refill[site.ID] <= f.Elapsed
	}
	if site.Kind == "wild" || site.Kind == "secret" {
		return f.wildOption(site)
	}
	if site.Kind == "chest" {
		return option{ID: site.ID, Label: "Open " + site.Name}, f.Refill[site.ID] == 0
	}
	if site.Kind == "frontier" {
		if site.ID == "cf00" {
			return option{ID: site.ID, Label: site.Name}, f.Rescue.Active
		}
		s := f.frontierStage()
		if f.Rescue.Ready {
			return option{ID: site.ID, Label: "Review reward"}, site.ID == s.ID
		}
		return option{ID: site.ID, Label: f.archiveObjective(s)}, f.Rescue.Active && site.ID == s.ID
	}
	if site.Kind == "story" {
		id := f.homelandID()
		if id == "" {
			return option{}, false
		}
		step, ok := strings.CutPrefix(site.ID, "origin_"+id+"_")
		if !ok {
			return option{}, false
		}
		opt := option{ID: site.ID, Label: site.Name}
		if f.Contract != nil && f.Contract.Ready && step == "-1" {
			opt.Label = "Reward pending"
			return opt, true
		}
		if f.Contract != nil && f.Contract.Ready && step == "-2" {
			opt.Label = "Turn in contract"
			return opt, true
		}
		if n := f.pupilStep(id); n != 0 && step == strconv.Itoa(pupilSite(n)) {
			opt.Label = "Help " + f.story(id).Opening.Kit.Pupil.Name
			return opt, true
		}
		if step == "-1" || step == "-2" {
			return opt, true
		}
		if f.Visiting != "" {
			// The hunt leads to a fixed story landmark, never a live position.
			if f.huntTrail(site) {
				opt.Label = "Search the trail"
				return opt, true
			}
			return option{}, false
		}
		if f.Contract != nil {
			opt.Label = f.contractStage().Objective
			return opt, site.ID == f.contractGoal().ID
		}
		if step == "0" {
			if d := f.story(id); f.fittingTool(d) {
				opt.Label = "Fit " + d.Opening.Kit.Tools[f.kitStage(d)-openingSlow].Name
				return opt, true
			}
			if d := f.story(id); f.canRecap(d) {
				opt.Label = "Talk to " + d.Opening.Speaker
				return opt, true
			}
		}
		if f.Chapters[id] == sentinel {
			if step == strconv.Itoa(fieldwork) {
				opt.Label = "Review your approach"
				return opt, true
			}
			if step == strconv.Itoa(sentinel) && f.guardianPlan(id) == offerAid {
				opt.Label = f.story(id).Chronicle.Accord.Offer
				return opt, true
			}
		}
		if f.Chapters[id] == homecoming && f.Marks[lastWatch] != 0 {
			if label := f.watchAction(f.story(id), site.ID); label != "" {
				opt.Label = label
				return opt, true
			}
		}
		if f.Chapters[id] == restoration {
			if goal, active := f.vowTarget(f.story(id)); active {
				opt.Label = goal.Action
				return opt, step == strconv.Itoa(goal.Site)
			}
		}
		return opt, step == strconv.Itoa(f.Chapters[id]) || (f.Chapters[id] == fieldwork && step == strconv.Itoa(councilVisit))
	}
	if site.Kind == "dial" {
		if f.Marks["amber:opened"] > 0 {
			return option{ID: site.ID, Label: "Read " + site.Name + " carving"}, f.Marks["carving:"+site.ID] == 0
		}
		return option{ID: site.ID, Label: "Turn " + site.Name}, f.lights() != 7
	}
	if site.Kind == "npc" {
		return option{ID: site.ID, Label: "Talk to " + site.Name}, true
	}
	if site.Kind == "recruit" || site.Kind == "dungeon" || site.Kind == "sigil" || site.Kind == "merchant" || f.economy.Stations[site.Kind] != "" {
		return option{ID: site.ID, Label: site.Name}, true
	}
	action := site.Kind
	if action == "plant" {
		return option{ID: site.ID, Label: f.bedLabel(site.ID)}, true
	}
	if action == "herbs" {
		action = "gather"
	}
	for _, o := range f.options(f.Progress) {
		if o.ID == action {
			return o, true
		}
	}
	return option{}, false
}

func (f *fieldSession) missingGatherTrade(id string) string {
	if node, ok := f.economy.Nodes[id]; ok && !f.hasProfession(node.Profession) && !f.canLog(node.Item) && f.investigationAt(id) == nil {
		return node.Profession
	}
	return ""
}

func (f *fieldSession) huntTrail(site fieldSite) bool {
	return f.Visiting != "" && f.Hunting[rarePrefix+f.Visiting] > 0 && site.ID == (storyDef{ID: f.Visiting}).stepID(councilVisit)
}

func (f *fieldSession) storyFight(site fieldSite) bool {
	if site.Kind != "story" || f.Contract != nil || f.Visiting != "" {
		return false
	}
	d := f.story(f.soloID())
	step := f.Chapters[d.ID]
	if d.ID == "" || site.ID != d.stepID(step) {
		return false
	}
	if step == sentinel {
		return !d.preparing(&f.expedition)
	}
	return f.earlyStoryPatrol(d, step)
}

func (site fieldSite) fieldworkOffset() float64 {
	switch site.Prop {
	case "ore":
		return .75
	case "flower":
		return .34
	}
	return 0
}

func (f *fieldSession) interact() {
	if f.pending == "" {
		return
	}
	for _, site := range f.world.Sites {
		if site.ID != f.pending {
			continue
		}
		site = f.workshopSite(f.guideSite(site))
		if len(f.path) > 0 && (f.anchor().dist(site.point) > interactionReach || f.blockedAtStable(site, f.anchor())) {
			return
		}
		if !f.near(site) {
			if len(f.path) == 0 {
				f.pending = ""
				f.Progress.Message = "No path to that site."
			}
			return
		}
		f.path = nil
		f.pending = ""
		if f.storyFight(site) || f.guardedSite(site) != "" {
			return
		}
		if f.rider != "" && !f.mountedVisit(site) {
			f.rider = ""
		}
		if site.Kind == "search" && f.investigationAt(site.ID) == nil {
			if side := f.combAt(site.ID); side != 0 {
				f.tipComb(side)
				return
			}
			f.Progress.Message = site.Name + " • Search the surrounding area."
			return
		}
		for _, e := range f.Foes {
			if e.Chasing {
				f.Progress.Message = "Leave combat to interact."
				return
			}
		}
		if q := f.investigationAt(site.ID); q != nil {
			f.gathering = ""
			f.gatherCast = fieldCast{}
			if q.ID == acrossID {
				f.meeting = questMeeting{crossing: site.ID}
				f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
				return
			}
			f.questItem("investigate:"+q.ID, 1)
			f.Progress.Message = q.Finding
			f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: site.ID, Kind: "inspect"})
			return
		}
		if site.Kind == "ferry" {
			if !f.done(site.Requires) {
				opt, _ := f.siteAction(site)
				f.Progress.Message = opt.Label + " · " + f.ferryLead(site.Requires).Preview
				return
			}
			dest := f.place(site.Destination)
			f.warpInFormation(dest.point)
			f.Progress.Message = "Arrived at " + dest.Name + " · Free passage"
			return
		}
		if site.Kind == "legacy" {
			f.restoreHouse(site)
			return
		}
		// Recheck at completion as well as at the start of a channel. A
		// handoff cannot spend the previous leader's gathering license.
		if trade := f.missingGatherTrade(site.ID); trade != "" {
			f.gathering = ""
			if helper := f.gatheringHelper(site.ID, trade); helper != nil {
				f.Progress.Message = "Switch to " + helper.Name + " for " + helper.Trade + " • " + site.Name
				return
			}
			f.events = append(f.events, fieldEvent{Kind: "review_trade", Target: site.ID, Label: trade})
			f.Progress.Message = "Learn " + trade + " in Crafting › Trades to gather here."
			return
		}
		if f.fishingLineReady(site.ID) {
			f.events = append(f.events, fieldEvent{Kind: "angle", Target: site.ID})
			return
		}
		duration := f.chapterChannel(site)
		if strings.HasPrefix(site.ID, "herb_sample_") || strings.HasPrefix(site.ID, "sample_cut_") {
			duration = 1.1
		}
		if site.Kind == "detour" {
			if _, ok := f.detourOption(site); !ok {
				f.gathering = ""
				return
			}
			duration = f.detourTask(f.story(f.errandID()), site.ID).Seconds
		}
		if site.Kind == "detour_work" {
			job, ok := f.bakerySite(site)
			if !ok {
				f.gathering = ""
				return
			}
			duration = job.Seconds
		}
		if _, ok := f.economy.Nodes[site.ID]; ok && site.ID != "mint" && f.Refill[site.ID] <= f.Elapsed {
			duration = 1.1
		}
		if duration > 0 {
			if f.Casting.Remaining > 0 {
				f.Progress.Message = "Finish casting first."
				return
			}
			if offset := site.fieldworkOffset(); offset > 0 && site.Kind == "story" && f.Chapters[f.soloID()] == fieldwork {
				stand := site.add(point{0, offset})
				if f.anchor() != stand {
					if !f.mesh.clear(f.anchor(), stand) || !f.mesh.clear(stand, site.point) {
						f.Progress.Message = "No path to that site."
						return
					}
					f.path = []point{stand}
					f.pending = site.ID
					return
				}
				f.Facing = point{0, -1}
			}
			if f.gathering == "" {
				if f.Progress.Message == gatheringInterrupted {
					f.Progress.Message = ""
				}
				f.gathering = site.ID
				label := site.Name
				if harvest := f.woodlandHarvest(site.ID); harvest != "" {
					label = strings.ReplaceAll(harvest, "\n", " + ")
				}
				if site.Kind == "story" || site.Kind == "aid" || site.Kind == "detour" || site.Kind == "detour_work" {
					if opt, ok := f.siteAction(site); ok {
						label = opt.Label
					}
				}
				f.gatherCast = fieldCast{label, duration, duration}
			}
			if f.gatherCast.Remaining > 0 {
				f.pending = site.ID
				return
			}
			f.gathering = ""
		}
		if site.Kind == "detour" {
			f.visitDetour(site)
			return
		}
		if strings.HasPrefix(site.ID, "herb_sample_") {
			f.visitHerb(site)
			return
		}
		if site.Kind == "apiary" {
			f.visitApiary(site)
			return
		}
		if strings.HasPrefix(site.ID, "sample_cut_") {
			f.visitMining(site)
			return
		}
		if site.Kind == "utility" {
			f.visitUtility(site)
			return
		}
		if site.Kind == "plumb" {
			f.visitPlumb(site)
			return
		}
		if site.Kind == "wage" {
			f.visitWage(site)
			return
		}
		if site.Kind == "grovewalk" {
			f.visitGrovewalk(site)
			return
		}
		if site.Kind == "hearing" {
			f.visitHearing(site)
			return
		}
		if site.Kind == "choir" {
			f.visitChoir(site)
			return
		}
		if site.Kind == "lift" {
			f.visitLift(site)
			return
		}
		if site.Kind == "quorum" {
			f.visitQuorum(site)
			return
		}
		if site.Kind == "swarm" {
			f.visitSwarm(site)
			return
		}
		if site.Kind == "side" {
			if s := f.sideAt(site.ID); s != nil {
				if s.service != nil && f.done(s.quest.ID) && !f.inBattle() && f.near(site) && s.service(f, site, true) != "" {
					return
				}
				if s.offersRest(f, site) {
					if !f.inBattle() && f.near(site) && f.sideRest() != "" {
						f.restAtBench()
						f.dirty = true
					}
					return
				}
				s.jobs(f).visit(site)
			}
			return
		}
		if site.Kind == "flue" {
			f.visitFlue(site)
			return
		}
		if site.Kind == "assay" {
			f.visitAssay(site)
			return
		}
		if site.Kind == "reedway" {
			f.visitReedway(site)
			return
		}
		if site.Kind == "ward_marker" {
			f.visitInk(site)
			return
		}
		if site.Kind == "work_order" {
			f.visitWorkshop(site)
			return
		}
		if site.Kind == "testimony" {
			f.visitTestimony(site)
			return
		}
		if site.Kind == "conch" {
			f.visitConch(site)
			return
		}
		if site.Kind == "roost" {
			f.visitRoost(site)
			return
		}
		if site.Kind == "nursery" {
			f.visitNursery(site)
			return
		}
		if site.Kind == "shift" {
			f.visitWatch(site)
			return
		}
		if site.Kind == "toll" {
			f.visitToll(site)
			return
		}
		if site.Kind == "detour_work" {
			f.bake(site)
			return
		}
		if site.Kind == "aid" {
			f.visitFellow(site)
			return
		}
		switch site.Kind {
		case "recruit", "merchant", "forge", "alchemy", "cook", "craft":
			f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: site.ID, Kind: "open"})
		}
		if site.Kind == "recruit" {
			f.Progress.Message = site.Name
			return
		}
		if f.wildSite(site) || f.frontierSite(site) || f.contractSite(site) || f.questSite(site) {
			return
		}
		action, ok := f.siteAction(site)
		if !ok {
			f.Progress.Message = "Nothing to use here yet."
			return
		}
		if site.Kind == "plant" {
			f.tend(site.ID)
			return
		}
		if _, ok := f.economy.Nodes[site.ID]; ok {
			f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: site.ID, Kind: "gather"})
		}
		if f.useFacility(site, action.ID) {
			return
		}
		switch action.ID {
		case "gather":
			f.apply(&f.Progress, action.ID)
			extra := f.harvestBonus("Herbalism")
			f.give("mint", extra)
			f.practice("Herbalism", 1)
			f.questItem("mint", 1)
			f.Refill[site.ID] = f.Elapsed + f.economy.Nodes[site.ID].Delay
			f.Progress.Message = "Gathered " + strconv.Itoa(1+extra) + " " + f.Herb + ". Regrows over time or after victory."
			f.discover("Herbalism", "mint")
			f.recordHerbSample(site.ID)
		case "rest":
			f.restAtBench()
		}
		f.dirty = true
		return
	}
}

func (f *fieldSession) restAtBench() {
	if f.nightRolling() {
		f.Progress.Message = f.secondToll.coal.Night.Rest
		return
	}
	picked := f.Progress.Picked
	for i, hp := range f.Progress.HP[:f.Progress.Size] {
		if hp == 0 {
			f.Members[i] = f.anchor()
			delete(f.posts, f.Lineup[i])
		}
	}
	f.rest(&f.Progress)
	f.Progress.Picked = picked
	if f.Home == nil {
		clear(f.ReserveVitals)
	}
	f.Progress.Message = "Party restored."
	if _, lead := f.winterPractice(); lead != "" {
		f.Progress.Message += " " + lead
	}
	for i := range f.Mana {
		f.Mana[i] = 100
	}
}

func (f *fieldSession) patrol(i int, dt float64) {
	e, p := &f.Foes[i], f.currentPatrol(i)
	if e.ID == "shoal_crab" && f.reefTime() > 0 {
		r := f.secondToll.shoals.Relief
		e.Status, e.Pause, e.Reverse = r.Away, 0, false
		e.point = f.mesh.approach(e.point, p.point, dt*r.Speed)
		return
	}
	if e.Pause > 0 {
		e.Pause -= dt
		return
	}
	phase := p.PacePhase
	if phase == 0 {
		phase = float64(i)
	}
	goal := point{p.ToX, p.ToZ}
	if e.Reverse {
		goal = p.point
	}
	if e.dist(goal) < 0.06 {
		e.Reverse = !e.Reverse
		e.Pause = 0.7 + 0.5*math.Sin(f.Elapsed+phase)
	}
	e.Status = "Patrol"
	e.point = f.mesh.approach(e.point, goal, dt*(1.17+0.16*math.Sin(phase+f.Elapsed*0.5)))
}

// Engage is a deliberate attack order. Merely inspecting an enemy or
// cycling targets must never move the party into a fight.
func (f *fieldSession) engage(id string) {
	e := f.foe(id)
	if e == nil || e.dist(f.anchor()) > engageRange {
		f.Progress.Message = "Target out of reach."
		return
	}
	f.pending = ""
	f.engaging = id
	f.Scouting = ""
	f.Target = id
	f.path = nil
	f.approachTarget()
}
func (f *fieldSession) approachReach() float64 {
	return f.attackReach(f.Leader) - .2
}

func (f *fieldSession) approachTarget() {
	if f.engaging == "" {
		return
	}
	e := f.foe(f.engaging)
	if e == nil || e.dist(f.anchor()) > 28 {
		f.engaging = ""
		f.path = nil
		return
	}
	// Stop just inside basic attack range. Cut the visible route short as
	// soon as a bend opens a firing line, even if the enemy is moving.
	reach := f.approachReach()
	if f.mesh.clear(e.point, f.anchor()) {
		if e.dist(f.anchor()) > reach+1e-6 {
			f.path = append(f.path[:0], e.toward(f.anchor(), reach))
			return
		}
		if !e.Chasing {
			e.Chasing = true
			e.Timer = 1.25
		}
		f.engaging = ""
		f.path = nil
		return
	}
	if len(f.path) == 0 || f.path[len(f.path)-1].dist(e.point) > .65 {
		f.path = f.mesh.route(f.anchor(), e.point)
		if len(f.path) == 0 {
			f.engaging = ""
			f.Target = ""
			f.Progress.Message = "No path to that target."
		}
	}
}

func (f *fieldSession) currentPatrol(i int) patrol {
	p := f.world.Patrols[i]
	if i < len(f.Foes) && f.Foes[i].Cast != "" && wireStop(p.ID) > 1 && f.Foes[i].Cast == f.secondToll.shoals.Echo.Wire.Strike.Name {
		p.FollowUp = &f.secondToll.shoals.Echo.Wire.Strike
	}
	if p.ID == ferryman && f.Marks[openCell] > 0 && p.Opener != nil {
		strike := *p.Opener
		strike.Impact = f.secondToll.shoals.Echo.Cell.Impact
		strike.Warning = f.secondToll.shoals.Echo.Cell.Warning
		strike.WoundOnHit = false
		p.Opener = &strike
	}
	if p.ID == mintCutter || p.ID == mintSludge || p.ID == mintKite {
		p = f.mintLine(p)
	}
	if p.ID == lightThief || lightGuardBit(p.ID) != 0 {
		f.seamPatrol(&p)
	}
	if p.ID == namesFlame && f.Marks[namesCanvas] == 2 && p.Opener != nil {
		s := *p.Opener
		s.VolleyBeyond = 0
		s.Warning = f.secondToll.shoals.Names.WetWarning
		p.Opener, p.FollowUp = &s, nil
	}
	if (p.ID == inkID || p.ID == cageID) && f.Foes[i].Cast == f.secondToll.dive.Trace.Echo.Name {
		p.FollowUp = &f.secondToll.dive.Trace.Echo
	}
	if p.ID == inkID && f.Marks[diveRinse] > 0 && p.Opener != nil {
		s := *p.Opener
		r := f.secondToll.dive.Rinse
		s.Warning, s.Radius, s.CrowdDrain = r.Warning, r.Radius, 0
		p.Opener = &s
	}
	if p.ID == f.testimony.Enemy && f.Marks[testimonyWrap] > 0 && p.Opener != nil {
		s := *p.Opener
		s.Warning = f.testimony.Wrap.Warning
		p.Opener, p.FollowUp = &s, nil
	}
	if p.ID == cableKnife && p.Opener != nil && i < len(f.Foes) {
		p.Opener = f.cableSweep(&f.Foes[i], p.Opener)
	}
	if p.ID == passWolf && f.Marks[passJoint] > 0 {
		p.Opener, p.FollowUp = nil, nil
	}
	if p.ID == passBat {
		if f.Marks[passJoint] == 0 {
			p.Opener = nil
		} else {
			p.point = f.secondToll.freight.Joint.Perch
			p.ToX, p.ToZ = p.X+1, p.Z
		}
	}
	if p.ID == "shoal_crab" && f.done("shoal_pitch") && !f.done("shoal_reef") && f.Marks["tidal:shoal_reef"] < 2 {
		turn := f.secondToll.shoals.Inquiry.WatchEnd
		p.ToX, p.ToZ = turn.X, turn.Z
	}
	if p.ID == "shoal_darter" && f.done("shoal_rig") && !f.done("shoal_tiller") && f.belayMark(belayFirst) == 1 {
		p.point = f.secondToll.shoals.Lightship.Belay.FryWatch
		p.ToX, p.ToZ = p.X+1, p.Z
	}
	if bit := lightGuardBit(p.ID); bit != 0 {
		if f.Marks[flashStage] > 0 {
			p.point = f.secondToll.shoals.Lightship.Sights.Flash.Watch[bit-1]
			p.ToX, p.ToZ = p.X, p.Z
		}
		if f.helmGuard() == p.ID {
			p.point = f.secondToll.shoals.Lightship.Watch.Deck[bit-1]
			p.ToX, p.ToZ = p.X, p.Z
		} else if f.Marks[lightPending] == bit {
			p.Opener, p.FollowUp = nil, nil
		}
	}
	if p.ID == coveRaider && p.Trap != nil && (f.Foes[i].Hits == 0 || f.Foes[i].Cast == p.Trap.Opener.Name) {
		p.Opener, p.Trap = &f.secondToll.sound.Cove.Signal.Hook, nil
	}
	if p.ID == pressHound && f.Foes[i].Cast == f.secondToll.sound.Press.Charge.Name {
		p.Opener = &f.secondToll.sound.Press.Charge
	}
	if p.ID == yardKiteID && f.watchingSilver() {
		p.point = f.secondToll.coal.Yard.Glare.Perch
		p.ToX, p.ToZ = p.X, p.Z
	}
	if p.ID == yardChewer && f.Marks[yardShift] != 0 && !f.done("coal_lift") {
		d := &f.secondToll.coal.Yard.Drum
		p.point = d.Rail
		if f.Marks[yardShift] == drumBaited {
			p.point = d.Bait
		}
		p.ToX, p.ToZ = p.X, p.Z
	}
	if job, _ := coilWatch(p.ID); job != 0 && i < len(f.Foes) && f.Foes[i].Cast == f.secondToll.shoals.Hawser.Snap.Name {
		p.FollowUp = &f.secondToll.shoals.Hawser.Snap
	}
	if p.ID == yardChewer && p.Opener != nil && p.FollowUp != nil && i < len(f.Foes) {
		e := &f.Foes[i]
		if e.Cast == p.Opener.Name && f.impactCount(point{e.AOEX, e.AOEZ}, p.FollowUp.Radius) > 1 {
			open := *p.Opener
			open.Warning, open.FollowOnBlock = f.secondToll.coal.Yard.LooseChain, true
			p.Opener = &open
		}
	}
	if p.Opener != nil && p.FollowUp != nil && f.screenedRelay(p.ID) {
		open := *p.Opener
		open.VolleyBeyond = 0
		open.FollowOnCrowd = false
		open.Warning = f.secondToll.coal.Sounding.Copper.Screen
		p.Opener, p.FollowUp = &open, nil
	}
	if p.ID == graftFoes[2] && f.Marks[graftSplit] != 0 && p.Opener != nil {
		open := *p.Opener
		open.VolleyBeyond = 0
		open.Warning = f.secondToll.coal.Sounding.Frame.Single
		p.Opener, p.FollowUp = &open, nil
	}
	if p.ID == sowWire && f.Foes[i].Cast == f.secondToll.coal.Sounding.Sling.Name {
		p.Opener = &f.secondToll.coal.Sounding.Sling
	}
	if p.Opener != nil && p.Opener.MusterVolley != "" && f.Foes[i].Muster != "" {
		open := *p.Opener
		open.Warning, open.FollowOnBlock = open.MusterVolley, true
		p.Opener = &open
	}
	if f.Hunting[p.ID] > 0 {
		p.Opener = nil
	}
	if f.Contract.owns(p.ID) {
		p.Opener = nil
		p.point = f.contractGoal().point
		p.ToX = p.X + 1
		p.ToZ = p.Z + 1
	}
	return p
}
