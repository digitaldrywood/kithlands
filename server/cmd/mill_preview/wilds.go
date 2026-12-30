package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type wildStep struct {
	Site, Objective, Text, Item, Source, Guardian, Cleared, Supplied string
	Recovery                                                         int
}
type wildHuntTarget struct {
	Kind, Name, Creature, Livery string
	Count                        int
	Grounds                      []string
}

type huntSupply struct {
	Item    string
	Amount  int
	Handoff string
}

func (f *fieldSession) huntGift(supply *huntSupply) string {
	if supply == nil {
		return ""
	}
	return fmt.Sprintf("%s ×%d", f.material(supply.Item).Name, supply.Amount)
}

type wildHunt struct {
	Supply                                *huntSupply
	Targets                               []wildHuntTarget
	Host, Title, Story, Objective, Finish string
	Goal, XP, Gold, Quality               int
	Patrols                               []string
}
type wildRegion struct {
	Hunt                         wildHunt
	ID, Name, Title, Exit, Brief string
	Arrival                      point
	Z                            float64
	Level, XP, Gold, Quality     int
	Steps                        []wildStep
}
type wildSecret struct {
	Clue, Hint, Item string
	Quality          int
}
type saltReach struct {
	fieldRect
	Landing point
}
type wildRoads struct {
	BeeLine    beeLine
	coats      map[string]wildHuntTarget
	Coaches    []coachRoute
	Delta      deltaWorld
	Reach      saltReach
	Crossing   *crossingTale
	Wilderness struct {
		fieldRect
		Name string
	}
	Regions           []wildRegion
	Foes              map[string]foeSpec
	Routes, Resources map[string]string
	Secrets           map[string]wildSecret
}

func (f *fieldSession) initWild(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_wilderness.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.wild); err != nil {
		return err
	}
	for id, monster := range f.wild.Foes {
		if _, dup := f.rules.Foes[id]; dup {
			return fmt.Errorf("duplicate guardian %s", id)
		}
		for _, phase := range monster.Phases {
			if phase.Impact < 0 || phase.Pursuit < 0 || phase.Pursuit > pursuitRange || phase.Pursuit > 0 && (phase.Windup <= 0 || phase.Radius <= 0 || phase.Interval <= 0) {
				return fmt.Errorf("invalid pursuit phase %s for %s", phase.Name, id)
			}
		}
		f.rules.Foes[id] = monster
	}
	crossing, err := f.initCrossing(dir)
	if err != nil {
		return err
	}
	delta, err := f.initDelta(dir)
	if err != nil {
		return err
	}
	coast, err := os.ReadFile(filepath.Join(dir, "field_salt_reach.json"))
	if err != nil {
		return err
	}
	var bounds struct{ SaltReach saltReach }
	if err = json.Unmarshal(coast, &bounds); err != nil {
		return err
	}
	f.wild.Reach = bounds.SaltReach
	f.wild.Routes["salt_out"], f.wild.Routes["salt_back"] = "salt_back", "salt_out"
	return f.mergeRealms(realmLayer{"wilderness", b}, crossing, delta, realmLayer{"saltreach", coast})
}

func (f *fieldSession) checkWild() error {
	if err := f.checkCoaches(); err != nil {
		return err
	}
	f.wild.coats = make(map[string]wildHuntTarget)
	w := f.wild
	landing := w.Reach.Landing
	clerk, skiff := f.place("salt_clerk"), f.place("salt_back")
	if !w.Reach.inside(landing) || landing.dist(skiff.point) > interactionReach || landing.dist(clerk.point) >= landing.dist(skiff.point) {
		return fmt.Errorf("Saltglass landing must reach the return skiff and be closer to customs")
	}
	for id, src := range w.Resources {
		node, ok := f.economy.Nodes[src]
		if !ok || f.place(id).ID == "" {
			return fmt.Errorf("invalid wild harvest %s", id)
		}
		f.economy.Nodes[id] = node
	}
	for from, to := range w.Routes {
		if f.place(from).Kind != "wild" || f.place(to).Kind != "wild" {
			return fmt.Errorf("invalid wild crossing %s", from)
		}
	}
	for id, secret := range w.Secrets {
		if f.place(id).Kind != "secret" || f.place(secret.Clue).Kind != "wild" || f.material(secret.Item).ID == "" || secret.Quality < 1 || secret.Quality >= len(f.economy.Rarities) {
			return fmt.Errorf("invalid hidden cache %s", id)
		}
	}
	if len(w.Regions) == 0 {
		return fmt.Errorf("no wilderness regions")
	}
	for _, r := range w.Regions {
		if p, _ := f.mesh.project(r.Arrival); p != r.Arrival || !w.Wilderness.inside(p) || w.Routes[r.Exit] == "" || len(r.Steps) < 3 || r.Steps[0].Site != r.Steps[len(r.Steps)-1].Site || r.Brief == "" || r.Level < 1 || r.Level > len(f.rules.Levels) || r.ID == "" || r.Quality < 1 || r.Quality >= len(f.economy.Rarities) {
			return fmt.Errorf("invalid region %s", r.ID)
		}
		h := r.Hunt
		host := f.place(h.Host)
		if h.Supply != nil {
			if h.Quality != 0 || h.Supply.Amount < 1 || f.material(h.Supply.Item).ID == "" {
				return fmt.Errorf("invalid hunt supplies for %s", h.Host)
			}
			if h.Supply.Handoff != "" && !slices.ContainsFunc(r.Steps, func(step wildStep) bool { return step.Item == h.Supply.Item }) {
				return fmt.Errorf("invalid hunt handoff for %s", h.Host)
			}
		} else if h.Quality < 1 || h.Quality >= len(f.economy.Rarities) {
			return fmt.Errorf("invalid hunt rarity for %s", h.Host)
		}
		if host.Kind != "wild" || !f.inHuntDistrict(r, host.point) || h.Title == "" || h.Story == "" || strings.TrimSpace(h.Finish) == "" || h.Objective == "" || h.Goal < 1 || h.XP < 1 || h.Gold < 1 || len(h.Patrols) == 0 {
			return fmt.Errorf("invalid wilderness hunt %s", r.ID)
		}
		kinds := make(map[string]bool)
		for _, id := range h.Patrols {
			e := f.foe(id)
			if e == nil || e.Level != r.Level || !strings.HasPrefix(id, r.ID+"_pack") || f.rules.Foes[e.Kind].Boss {
				return fmt.Errorf("invalid patrol %s for %s", id, r.ID)
			}
			ground := f.place(id + "_ground")
			if ground.Kind != "search" || ground.Name == "" || !f.inHuntDistrict(r, ground.point) || ground.dist(e.point) > 8 {
				return fmt.Errorf("invalid hunting ground for %s", id)
			}
			kinds[e.Kind] = true
		}
		total := 0
		for _, target := range h.Targets {
			if _, err := strconv.ParseUint(target.Livery, 16, 24); err != nil || len(target.Livery) != 6 || target.Creature == "" || !kinds[target.Kind] || target.Count <= 0 || target.Name == "" {
				return fmt.Errorf("invalid hunt target %s in %s", target.Kind, r.ID)
			}
			if len(target.Grounds) < 2 || len(target.Grounds) > target.Count {
				return fmt.Errorf("invalid ground quota for %s in %s", target.Kind, r.ID)
			}
			for i, id := range target.Grounds {
				if !slices.Contains(h.Patrols, id) || slices.Contains(target.Grounds[:i], id) || f.foe(id).Kind != target.Kind {
					return fmt.Errorf("invalid hunt ground %s for %s in %s", id, target.Kind, r.ID)
				}
			}
			for _, id := range h.Patrols {
				e := f.foe(id)
				if e.Kind == target.Kind {
					e.Name = target.Creature
					w.coats[id] = target
				}
			}
			delete(kinds, target.Kind)
			total += target.Count
		}
		if h.Host == beeHunt {
			if err := w.BeeLine.check(f, r); err != nil {
				return err
			}
		}
		if len(kinds) != 0 || total != h.Goal {
			return fmt.Errorf("hunt quotas do not match patrols in %s", r.ID)
		}
		for _, s := range r.Steps {
			target := f.place(s.Site)
			if target.Kind != "wild" || !w.Wilderness.inside(target.point) || s.Text == "" || s.Objective == "" || s.Guardian != "" && (s.Cleared == "" || f.foe(s.Guardian) == nil || f.foe(s.Guardian).Level != r.Level || w.Foes[s.Guardian].Name == "") || s.Item != "" && (s.Supplied == "" || f.economy.Nodes[s.Source].Item != s.Item || s.Recovery < 1 || s.Recovery > len(h.Patrols)) || s.Item == "" && s.Recovery != 0 {
				return fmt.Errorf("invalid wilderness stage %s", s.Site)
			}
		}
	}
	if err := f.checkCrossing(); err != nil {
		return err
	}
	return f.checkDelta()
}

func (f *fieldSession) wildOption(s fieldSite) (option, bool) {
	o := option{ID: s.ID, Label: s.Name}
	if strings.HasPrefix(s.ID, "relay_") {
		return o, f.crossingAvailable(s.ID)
	}
	if s.Kind == "secret" {
		return o, f.Marks["clue:"+s.ID] > 0 && f.Marks["cache:"+s.ID] == 0
	}
	if f.wild.Routes[s.ID] != "" {
		if s.ID == "roads" && f.showNoonFerry() {
			o.Label += " · " + f.secondToll.hearing.Noon.Flood.Sign
		}
		return o, true
	}
	for _, secret := range f.wild.Secrets {
		if s.ID == secret.Clue {
			return o, true
		}
	}
	if strings.HasPrefix(s.ID, "sun_") {
		if s.ID == "sun_home" {
			o.Label = "Talk to " + s.Name
		}
		return o, f.deltaOption(s.ID)
	}
	for _, r := range f.wild.Regions {
		if s.ID == r.Steps[0].Site {
			o.Label = "Talk to " + s.Name
			return o, f.wildStep(r) < len(r.Steps)
		}
		if s.ID == r.Hunt.Host {
			o.Label = "Talk to " + s.Name
			return o, !f.done(s.ID)
		}
		i := f.wildStep(r)
		if i < len(r.Steps) && r.Steps[i].Site == s.ID {
			label := r.Steps[i].Objective
			if r.Steps[i].Guardian != "" {
				_, label = f.routeObjective(r, r.Steps[i])
			}
			return option{ID: s.ID, Label: label}, true
		}
	}
	return o, false
}

func (f *fieldSession) guardedSite(site fieldSite) string {
	if site.Kind != "wild" {
		return ""
	}
	crossing, delta := f.wild.Crossing, f.wild.Delta.Tale
	switch site.ID {
	case crossing.Seal:
		if f.crossingAvailable(site.ID) && f.Marks[passage] == 0 {
			return f.guardianHint(crossing.Guardian)
		}
	case "sun_gate":
		if f.deltaOption(site.ID) && f.Marks[deltaDone] == 0 {
			return f.guardianHint(delta.Guardian)
		}
	default:
		for _, r := range f.wild.Regions {
			i := f.wildStep(r)
			if i < len(r.Steps) && r.Steps[i].Site == site.ID && r.Steps[i].Guardian != "" {
				return f.guardianHint(r.Steps[i].Guardian)
			}
		}
	}
	return ""
}

func (f *fieldSession) guardianHint(id string) string {
	if f.Marks["guardian:"+id] > 0 {
		return ""
	}
	if wait := f.patrolReturn(id); wait != "" {
		return wait
	}
	return "Defeat " + f.wild.Foes[id].Name
}

func (f *fieldSession) wildStep(r wildRegion) int {
	return min(max(0, f.Marks["route:"+r.ID]), len(r.Steps))
}

func (f *fieldSession) wildSite(s fieldSite) bool {
	if s.Kind != "wild" && s.Kind != "secret" {
		return false
	}
	if strings.HasPrefix(s.ID, "relay_") {
		f.visitCrossing(s.ID)
		return true
	}
	if _, ok := f.wildOption(s); !ok {
		f.Progress.Message = "No further signs here."
		return true
	}
	if dest := f.wild.Routes[s.ID]; dest != "" {
		mintLanding := dest == "salt_back" && len(f.rules.Levels) >= 20 && f.done(backPayQuest)
		arrival := f.place(dest).point
		if dest == "sun_home" {
			arrival = f.wild.Delta.Sunwash.Landing
		} else if dest == "salt_back" {
			arrival = f.wild.Reach.Landing
			if mintLanding && !f.HideObjective && (f.Pinned == "coal_wind" || f.Pinned == shoalPass) {
				arrival = arrival.toward(f.place("salt_clerk").point, .5)
			}
		}
		for _, r := range f.wild.Regions {
			if r.Steps[0].Site == dest {
				arrival = r.Arrival
				break
			}
		}
		f.warpInFormation(arrival)
		f.Progress.Message = s.Name
		if mintLanding {
			f.landAt(f.almanac.Places["reach"].Name)
		}
		if s.ID == "sun_back" && f.Marks[millTrail] != 0 {
			f.endMillGuide()
		}
		if dest == "salt_out" {
			if s.ID == "salt_back" && f.Marks[millTrail] == millLaunch {
				f.startMillGuide(millSkiff)
			}
			f.quayArrival()
		}
		if s.ID == "roads" && f.showNoonFerry() {
			f.Progress.Message += " · " + f.secondToll.hearing.Noon.Flood.Return
		}
		return true
	}
	for id, secret := range f.wild.Secrets {
		if s.ID == secret.Clue {
			if f.Marks["clue:"+id] == 0 {
				f.questItem("clue:"+id, 1)
			}
			f.Progress.Message = secret.Hint
			if _, _, ok := f.rivetStop(s.ID); ok {
				f.detourHost = s.ID
				f.events = append(f.events, fieldEvent{Kind: "council", Target: s.ID})
			}
			return true
		}
		if s.ID == id {
			f.questItem("cache:"+id, 1)
			f.give(secret.Item, 2)
			gear, item := f.treasureGear(s, secret.Quality), f.material(secret.Item).Name+" ×2"
			f.chestReceipt(s, gear, item)
			f.Progress.Message = s.Name + "  •  " + gear + "  •  " + item
			return true
		}
	}
	if strings.HasPrefix(s.ID, "sun_") {
		f.Progress.Message = f.visitDelta(s.ID)
		return true
	}
	for _, r := range f.wild.Regions {
		if s.ID == r.Hunt.Host || s.ID == r.Steps[0].Site {
			f.openQuestHost(s.ID)
			return true
		}
		i := f.wildStep(r)
		if i == len(r.Steps) || r.Steps[i].Site != s.ID {
			continue
		}
		step := r.Steps[i]
		if step.Guardian != "" && f.Marks["guardian:"+step.Guardian] == 0 {
			_, f.Progress.Message = f.routeObjective(r, step)
			return true
		}
		if step.Item != "" {
			if !f.hasRouteSupply(step) {
				_, f.Progress.Message = f.routeObjective(r, step)
				return true
			}
			if f.supplyCard(r.ID, r.Title, step.Site, step.Objective, step.Item) != nil {
				f.meeting = questMeeting{routeSupply: &r}
				f.events = append(f.events, fieldEvent{Kind: "council", Target: step.Site})
				return true
			}
		}
		f.advanceRoute(r, i)
		return true
	}
	return true
}

func (f *fieldSession) advanceRoute(r wildRegion, i int) {
	step := r.Steps[i]
	if step.Item != "" {
		if !f.take(step.Item, 1) {
			return
		}
		delete(f.Marks, step.supplyKey())
		delete(f.Marks, "recovery:"+step.Site)
	}
	f.questItem("route:"+r.ID, 1)
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: step.Site})
	f.Progress.Message = f.routeClue(r, i+1)
}

func (f *fieldSession) supplyCard(quest, title, site, objective, item string) *councilCard {
	token, warning := f.supplyRisk(quest, map[string]int{item: 1})
	if warning == "" {
		return nil
	}
	return &councilCard{
		Name: "Quest supplies", HeroID: f.Lineup[f.Leader], Quest: title, Clue: objective, Question: warning,
		Dismiss: "keep:" + site,
		Replies: []answer{
			{ID: "keep:" + site, Label: "Keep my supplies"},
			{ID: "spend:" + site + token, Label: "Use 1 × " + f.material(item).Name},
		},
	}
}

func (f *fieldSession) routeSupplyCard() *councilCard {
	r := *f.meeting.routeSupply
	i := f.wildStep(r)
	if i == 0 || i >= len(r.Steps) || f.inBattle() {
		return nil
	}
	step := r.Steps[i]
	if step.Item == "" || !f.near(f.place(step.Site)) || !f.hasRouteSupply(step) || step.Guardian != "" && f.Marks["guardian:"+step.Guardian] == 0 {
		return nil
	}
	return f.supplyCard(r.ID, r.Title, step.Site, step.Objective, step.Item)
}

func (f *fieldSession) routeStatus(r wildRegion) string {
	switch f.wildStep(r) {
	case 0:
		return "offer"
	case len(r.Steps) - 1:
		return "ready"
	case len(r.Steps):
		return "done"
	default:
		return "active"
	}
}

const (
	supplyRequested = 1
	supplyCollected = 2
)

func (s wildStep) supplyKey() string { return "supply:" + s.Site }

func (f *fieldSession) hasRouteSupply(s wildStep) bool {
	return f.count(s.Item) > 0 && f.Marks[s.supplyKey()] != supplyRequested
}

func (f *fieldSession) routeDrop(s wildStep, item fieldItem) bool {
	return item.ID == s.Item && item.Delivery == "" && (f.Marks[s.supplyKey()] == 0 || item.Source == s.Source)
}

func (f *fieldSession) recordRouteSupply(item, source string) {
	for _, r := range f.wild.Regions {
		i := f.wildStep(r)
		if i == 0 && source != "" {
			continue
		}
		for _, step := range r.Steps[i:] {
			if step.Item != item || f.Marks[step.supplyKey()] == 0 {
				continue
			}
			if source == step.Source {
				f.Marks[step.supplyKey()] = supplyCollected
			} else if f.count(item) == 0 {
				f.Marks[step.supplyKey()] = supplyRequested
			}
		}
	}
}

func (f *fieldSession) lostSupply(r wildRegion, step wildStep) *lootPile {
	for i := range f.Drops {
		p := &f.Drops[i]
		if slices.ContainsFunc(p.Items, func(m fieldItem) bool { return f.routeDrop(step, m) }) && f.inHuntDistrict(r, p.point) {
			return p
		}
	}
	return nil
}

func (f *fieldSession) missingSupply(r wildRegion) *wildStep {
	i := f.wildStep(r)
	if i == 0 || i >= len(r.Steps) {
		return nil
	}
	step := &r.Steps[i]
	if step.Item == "" || f.hasRouteSupply(*step) {
		return nil
	}
	return step
}

func (f *fieldSession) supplyTarget(r wildRegion, e *foeState) *wildStep {
	if !slices.Contains(r.Hunt.Patrols, e.ID) || !f.inHuntDistrict(r, e.point) {
		return nil
	}
	step := f.missingSupply(r)
	if step == nil || f.lostSupply(r, *step) != nil {
		return nil
	}
	return step
}

func (f *fieldSession) recoverSupply(e *foeState, pile *lootPile) bool {
	for _, r := range f.wild.Regions {
		step := f.supplyTarget(r, e)
		if step == nil {
			continue
		}
		show := !f.HideObjective
		if f.Pinned == r.Hunt.Host {
			count, goal := f.huntQuota(r, e)
			show = show && count >= goal
		}
		key := "recovery:" + step.Site
		f.questItem(key, 1)
		if f.Marks[key] >= step.Recovery {
			delete(f.Marks, key)
			item := f.lootMaterial(step.Item, 1)
			item.Source = step.Source
			pile.Items = append(pile.Items, item)
			f.Progress.Message += " • " + item.Name
		} else if show {
			f.Progress.Message += fmt.Sprintf(" • Recover %s %d/%d", f.material(step.Item).Name, f.Marks[key], step.Recovery)
		}
		return show
	}
	return false
}

func (f *fieldSession) routeObjective(r wildRegion, step wildStep) (fieldSite, string) {
	if step.Guardian != "" {
		if f.Marks["guardian:"+step.Guardian] > 0 {
			return f.place(step.Site), step.Cleared
		}
		if wait := f.patrolReturn(step.Guardian); wait != "" {
			return f.place(step.Site), wait
		}
	}
	if step.Item == "" || f.hasRouteSupply(step) {
		return f.place(step.Site), step.Objective
	}
	pile := f.lostSupply(r, step)
	if pile == nil && f.Refill[step.Source] <= f.Elapsed && f.hasProfession(f.economy.Nodes[step.Source].Profession) {
		source := f.place(step.Source)
		return source, "Gather " + source.Name
	}
	dest := fieldSite{}
	if !f.inHuntDistrict(r, f.anchor()) {
		dest = f.place(r.Hunt.Host)
	}
	name := f.material(step.Item).Name
	if pile == nil {
		hint := r.Hunt.Objective
		if dest.ID == "" {
			var wait string
			dest, wait = f.huntingGround(r.Hunt, nil)
			if wait != "" {
				hint = wait
			}
		}
		return dest, fmt.Sprintf("%s · %d/%d for %s", hint, f.Marks["recovery:"+step.Site], step.Recovery, name)
	}
	return dest, "Loot " + name + " from " + pile.Name
}

func (f *fieldSession) routeClue(r wildRegion, i int) string {
	if i < len(r.Steps) {
		next := r.Steps[i]
		if next.Item != "" {
			if f.hasRouteSupply(next) {
				return next.Supplied
			}
			name := f.material(next.Item).Name
			if pile := f.lostSupply(r, next); pile != nil {
				return "Loot " + pile.Name + " for " + name + ", then return to " + f.place(next.Site).Name + "."
			}
			profession := f.economy.Nodes[next.Source].Profession
			if !f.hasProfession(profession) {
				return fmt.Sprintf("%s is optional. Defeat %d patrol enemies in %s and loot the last body for %s.", profession, next.Recovery, r.Name, name)
			}
		}
	}
	return r.Steps[i-1].Text
}

func (f *fieldSession) routeOffer(r wildRegion) (questDef, string, int) {
	i := f.wildStep(r)
	status := f.routeStatus(r)
	q := questDef{ID: r.ID, Name: r.Title, Level: r.Level, Description: r.Steps[0].Text, Objective: r.Brief, Goal: len(r.Steps) - 2, XP: r.XP, Gold: r.Gold, Quality: r.Quality}
	switch status {
	case "active":
		q.Description = f.routeClue(r, i)
		_, q.Objective = f.routeObjective(r, r.Steps[i])
	case "ready":
		q.Description = r.Steps[i].Text
	}
	return q, status, max(0, i-1)
}

func (f *fieldSession) routeReply(r wildRegion, verb string) bool {
	status := f.routeStatus(r)
	switch {
	case verb == "accept" && status == "offer":
		f.questItem("route:"+r.ID, 1)
		for _, step := range r.Steps {
			if step.Item != "" && f.Marks[step.supplyKey()] != supplyCollected {
				f.Marks[step.supplyKey()] = supplyRequested
			}
		}
		f.Progress.Message = r.Steps[1].Objective
	case verb == "complete" && status == "ready":
		f.questItem("route:"+r.ID, 1)
		f.payWildQuest(r.ID, r.Title, r.Level, r.XP, r.Gold, r.Quality)
	default:
		return false
	}
	return true
}

func (f *fieldSession) wildLead(completedID string) (questDef, bool) {
	for _, r := range f.wild.Regions {
		h := r.Hunt
		switch completedID {
		case r.ID:
			if f.routeStatus(r) == "done" && f.huntStatus(h) == "offer" && f.canPinWild(h.Host) {
				return questDef{ID: h.Host, NPC: h.Host, Level: r.Level, Name: h.Title}, true
			}
		case h.Host:
			if f.huntStatus(h) == "done" && f.routeStatus(r) == "offer" {
				return questDef{ID: r.ID, NPC: r.Steps[0].Site, Level: r.Level, Name: r.Title, Goal: len(r.Steps) - 2}, true
			}
		}
	}
	return questDef{}, false
}

func (f *fieldSession) canPinWild(id string) bool {
	if id == f.wild.Delta.Tale.ID {
		return f.Marks[deltaDone] == 0
	}
	if id == f.wild.Crossing.ID {
		return f.Progress.Size == 3 && f.Marks[passage] == 0
	}
	for _, r := range f.wild.Regions {
		if r.Hunt.Host == id && !f.done(id) && (f.Marks[id] > 0 || f.inHuntDistrict(r, f.anchor())) {
			return true
		}
		if r.ID == id && f.wildStep(r) < len(r.Steps) {
			return true
		}
	}
	return false
}

func (f *fieldSession) wildWaypoint(row *journalEntry) {
	id, ok := strings.CutPrefix(row.Action, "use:")
	if !ok || row.Done {
		return
	}
	f.routeToWildSite(row, f.place(id))
}

func (f *fieldSession) routeToWildSite(row *journalEntry, target fieldSite) {
	pos := f.anchor()
	if target.ID == "" || !f.wild.Wilderness.inside(target.point) {
		return
	}
	next := ""
	switch {
	case !f.wild.Wilderness.inside(pos):
		if pos.X > 150 {
			return
		}
		next = "roads"
	case f.inBasin(pos):
		if !f.inBasin(target.point) {
			row.via(f.place(basinBack))
		}
		return
	case f.inShelf(pos):
		if !f.inShelf(target.point) {
			row.via(f.place(shelfBack))
		}
		return
	case f.inWood(pos):
		if !f.inWood(target.point) {
			row.via(f.place(woodHome))
		}
		return
	case f.inCoal(pos):
		if !f.inCoal(target.point) {
			next = coalHome
		}
	case f.inMint(pos):
		if !f.inMint(target.point) {
			next = mintReturn
		}
	case f.wild.Reach.inside(pos):
		if !f.wild.Reach.inside(target.point) {
			next = "salt_back"
		}
	case f.wild.Delta.Sunwash.inside(pos):
		if f.wild.Reach.inside(target.point) {
			next = "salt_out"
		} else if !f.wild.Delta.Sunwash.inside(target.point) {
			next = "sun_peak"
			for dock, landing := range f.wild.Delta.Tale.Ferries {
				if !f.deltaOption(dock) {
					continue
				}
				for _, region := range f.wild.Regions {
					if f.inHuntDistrict(region, target.point) && f.inHuntDistrict(region, f.place(landing).point) {
						row.via(f.place(dock))
						return
					}
				}
			}
		}
	default:
		for _, r := range f.wild.Regions {
			if !f.inHuntDistrict(r, pos) || f.inHuntDistrict(r, target.point) {
				continue
			}
			if target.Z < pos.Z {
				next = r.ID + "_up"
			} else {
				next = r.ID + "_down"
				if f.wild.Routes[next] == "" {
					next = "sun_road"
				}
			}
			break
		}
	}
	if next == "" || f.wild.Routes[next] == "" {
		return
	}
	row.via(f.place(next))
}

func (row *journalEntry) via(stop fieldSite) {
	row.Action = "use:" + stop.ID
	row.Label = stop.Name
	row.Beacon = nil
	row.OptionalLoot = nil
	if !row.Ready && row.Objective != "" {
		row.Objective = row.Label + " · " + row.Objective
	}
}

func (f *fieldSession) regionalDirection(q *journalEntry, pos point) bool {
	return f.basinDirection(q, pos) || f.woodDirection(q, pos) || f.shelfDirection(q, pos) || f.shoalDirection(q, pos) || f.coalDirection(q, pos) || f.mintDirection(q, pos)
}

// Keep the local tale above other unpinned contracts, and send navigation
// through the ferry whenever target and party are on different landmasses.
func (f *fieldSession) wildFrame(frame *fieldFrame) {
	if f.done("coal_roof") {
		frame.ChoirRoof = f.Marks[choirRoof]
	}
	if f.done(roofQuest) {
		frame.HospiceRoof = f.Marks[roofSide]
	}
	if f.Marks[hoodTest] >= 2 && f.inChoir(f.anchor()) {
		wicks := f.hoodWicks()
		frame.ChoirWicks = &wicks
	}
	if f.Marks[shoalLitter] == 1 {
		frame.ShoalLitter = f.secondToll.shoals.Litter.Routes[f.shoalIndex(shoalFreight)].Site
	}
	frame.ShoalSights = f.sightView()
	frame.ShoalBelay = f.belayView()
	frame.Launch = f.launchView()
	frame.Dray = f.drayView()
	frame.Lamps = f.lampView()
	frame.EmberCloth = f.emberView()
	frame.ChoirCart = f.slateView()
	frame.Basin = f.basinState()
	frame.WindfallSnare = f.Marks[pigletWire] == pigletTrapped
	frame.SowPressure = f.pressureView()
	frame.Wood = f.woodState()
	if frame.Wood != nil || f.inShelf(f.anchor()) {
		frame.WhaleView = &WhaleView{WhaleHead: f.Marks[woodWhaleMark] > 0, WhaleTail: f.Marks[shelfWhaleMark] > 0, WhaleHome: f.Marks[whaleAddress]}
	}
	if f.inShelf(f.anchor()) {
		frame.ShelfTow = f.shelfTowState()
		frame.ShelfLight = f.Marks[shelfNight]
		frame.ShelfLaunch = f.launchMask()
		if f.done(shelfPump) {
			frame.ShelfPump = f.Marks[pumpSide]
		}
		frame.ShelfTrade = f.Marks[tallowTrade]
		if f.done(shelfDividend) {
			frame.ShelfShares = f.Marks[netTrade]
		}
	}
	pos := f.anchor()
	if f.inCoal(pos) {
		frame.ShiftLine = f.shiftStops()
		frame.NightCrew = f.nightView()
		frame.CoalBurn = f.Marks[coalFirst]
		if stage := f.Marks[coalPicker]; stage != 0 && f.coalRemaining() > 0 {
			frame.CoalPicker = stage
		}
		frame.CoalKid = f.Marks[flockKid]
		frame.CoalWater = f.Marks[coalWater]
		frame.CoalLevel = f.Marks[coalLevel]
		if f.secondToll.coal.relief != nil && f.done(coalCradleQuest) {
			frame.CoalCradle = f.Marks[coalCradle]
		}
	}
	inside := f.wild.Wilderness.inside(pos)
	dungeon := !inside && pos.X > 150 && pos.X < 400 && !f.inLock() && !f.inBellRun()
	if !inside && (pos.X > 150 && !dungeon || pos.X < -150 || f.soloID() != "" || f.Contract != nil) {
		return
	}
	regions := slices.Clone(f.wild.Regions)
	slices.SortStableFunc(regions, func(a, b wildRegion) int {
		if diff := cmp.Compare(math.Abs(a.Z-pos.Z), math.Abs(b.Z-pos.Z)); diff != 0 {
			return diff
		}
		return cmp.Compare(b.Z, a.Z)
	})
	local := f.wild.Delta.Sunwash.inside(pos)
	home := f.place(regions[0].Exit)
	if local {
		home = f.place("sun_back")
	} else if f.wild.Reach.inside(pos) {
		home = f.place("salt_back")
	}
	for i := range frame.Quests {
		q := &frame.Quests[i]
		if q.Done {
			continue
		}
		if q.TrophySite != nil {
			continue
		}
		if q.ID == draftQuest && f.inCoal(pos) {
			q.Beacon = f.pressureBeacon(frame.SowPressure)
		}
		if f.regionalDirection(q, pos) {
			continue
		}
		if strings.HasPrefix(q.ID, "salt_") || strings.HasPrefix(q.ID, "glass_ward_") || strings.HasPrefix(q.ID, "glass_whistle_") {
			q.Region = f.almanac.Places["reach"].Name
			q.Local = f.wild.Reach.inside(pos)
			if !q.Local {
				f.routeToWildSite(q, f.place("salt_back"))
			}
			continue
		}
		slingStop := strings.HasPrefix(q.ID, "mill_sling_") && (q.Action == "use:"+f.leatherLesson.Sling.Routes[0].Source || q.Action == "use:"+f.leatherLesson.Sling.Routes[1].Source)
		if slingStop || (q.ID == lineQuest || q.ID == doorQuest) && (q.Ready || q.Offer) || strings.HasPrefix(q.ID, "rivet_trail_") && !q.Ready && !q.Offer || strings.HasPrefix(q.ID, "winter_") || strings.HasPrefix(q.ID, "hind_") || strings.HasPrefix(q.ID, "load_") {
			id, ok := strings.CutPrefix(q.Action, "use:")
			if !ok {
				id = q.Speaker
			}
			target := f.place(id)
			if target.ID != "" && f.wild.Delta.Sunwash.inside(target.point) {
				q.Region = f.almanac.Places["delta"].Name
				q.Local = local
				f.routeToWildSite(q, target)
				continue
			}
			for _, r := range f.wild.Regions {
				if target.ID != "" && f.inHuntDistrict(r, target.point) {
					q.Region = r.Name
					q.Local = f.inHuntDistrict(r, pos)
					if q.ID == "winter_bell" && !q.Local && f.guideWinterCrossing(q, r, pos) {
						break
					}
					f.routeToWildSite(q, target)
					break
				}
			}
			continue
		}
		if inside && q.ID == f.secondToll.pier.Charter.Quest.ID && !q.Offer {
			if !q.Ready {
				f.wildWaypoint(q)
				continue
			}
			if f.inHuntDistrict(f.charterRegion(), pos) {
				q.via(f.place(f.secondToll.pier.Charter.Receiver))
				continue
			}
		}
		if strings.HasPrefix(q.Action, "use:sun_") {
			q.Region = f.almanac.Places["delta"].Name
			q.Local = local
			f.wildWaypoint(q)
			continue
		} else if !inside {
			continue
		}
		q.via(home)
	}
	first := len(frame.Quests)
	rows := make([]journalEntry, 0, len(regions))
	for _, r := range regions {
		i := f.wildStep(r)
		row := journalEntry{Level: r.Level, ID: r.ID, Name: r.Title, Description: fmt.Sprintf("%s · Level %d", r.Name, r.Level), Progress: fmt.Sprintf("%d / %d", max(0, i-1), len(r.Steps)-2), Reward: f.journalPrize(r.Level, r.XP, r.Gold, f.questGearLabel(r.ID, r.Quality)), Done: i == len(r.Steps)}
		f.previewQuestGear(&row, r.Quality)
		row.Region = r.Name
		row.Local = inside && r.ID == regions[0].ID && !f.wild.Delta.Sunwash.inside(pos) && !f.wild.Reach.inside(pos) && !f.inMint(pos) && !f.inCoal(pos) && !f.inChoir(pos) && !f.inShoals(pos) && !f.inWood(pos) && !f.inShelf(pos) && !f.inBasin(pos)
		row.StepsDone = i
		if i > 0 {
			row.Description += "  •  " + f.routeClue(r, i)
		} else {
			row.Offer = true
			row.Progress = "Available"
			row.Description += "  •  " + r.Brief
		}
		if row.Done {
			row.Progress = "Complete"
			frame.Quests = append(frame.Quests, row)
			continue
		}
		dest, objective := f.routeObjective(r, r.Steps[i])
		row.Objective = objective
		if dest.ID != "" {
			row.Action = "use:" + dest.ID
			row.Label = dest.Name
			if r.Steps[i].Guardian != "" {
				row.Label = objective
			}
		}
		row.Ready = i == len(r.Steps)-1
		if row.Ready {
			row.TurnIn = dest.Name
		}
		f.wildWaypoint(&row)
		if step := r.Steps[i]; row.Local && step.Item != "" && !f.hasRouteSupply(step) {
			if pile := f.lostSupply(r, step); pile != nil {
				row.trackPickup(pile, f.material(step.Item).Name)
			}
		}
		rows = append(rows, row)
	}
	if inside {
		frame.Quests = slices.Insert(frame.Quests, 0, rows...)
	} else {
		frame.Quests = append(frame.Quests, rows...)
	}
	for _, r := range regions {
		if f.Marks[r.Hunt.Host] > 0 || f.inHuntDistrict(r, pos) || f.Pinned == r.Hunt.Host {
			hunt := f.huntNotice(r)
			hunt.Local = !hunt.Done && !hunt.Offer && f.inHuntDistrict(r, pos)
			if hunt.Local && (hunt.Ready || f.wildStep(r) == 0) {
				frame.Quests = slices.Insert(frame.Quests, 0, hunt)
			} else {
				frame.Quests = append(frame.Quests, hunt)
			}
		}
	}
	f.crossingFrame(frame)
	f.deltaFrame(frame, inside)
	f.quarryRows(frame, home)
	if !dungeon {
		return
	}
	exit := "vault_exit"
	switch {
	case pos.X > 310 && pos.Z < -34:
		exit = "amber_return"
	case pos.X > 310:
		exit = "amber_exit"
	case pos.X > 285:
		exit = "vault_return"
	}
	stop := f.place(exit)
	kept := frame.Quests[:first]
	for _, row := range frame.Quests[first:] {
		if row.Done || row.Offer && row.ID != f.Pinned {
			continue
		}
		row.Local, row.NextSite, row.TrophySite = false, "", nil
		row.via(stop)
		kept = append(kept, row)
	}
	frame.Quests = kept
}

func (f *fieldSession) inHuntDistrict(r wildRegion, p point) bool {
	if !f.wild.Wilderness.inside(p) || f.wild.Delta.Sunwash.inside(p) || f.wild.Reach.inside(p) || f.inMint(p) || f.inCoal(p) || f.inChoir(p) || f.inShoals(p) || f.inWood(p) || f.inShelf(p) || f.inBasin(p) {
		return false
	}
	for _, other := range f.wild.Regions {
		if other.Z < r.Z && p.Z < (other.Z+r.Z)/2 || other.Z > r.Z && p.Z >= (other.Z+r.Z)/2 {
			return false
		}
	}
	return true
}

func (f *fieldSession) huntCounts(h wildHunt) []int {
	key := "hunt:" + h.Host
	counts := make([]int, len(h.Targets))
	legacy := f.Marks[key]
	for i, target := range h.Targets {
		counts[i] = f.Marks[key+":"+target.Kind]
		legacy -= counts[i]
	}
	for i, target := range h.Targets {
		if legacy <= 0 {
			break
		}
		credit := min(legacy, target.Count-counts[i])
		counts[i] += credit
		legacy -= credit
	}
	return counts
}

func (f *fieldSession) huntObjective(h wildHunt) string {
	counts := f.huntCounts(h)
	parts := make([]string, len(h.Targets))
	for i, target := range h.Targets {
		parts[i] = fmt.Sprintf("%s %d/%d", target.Name, counts[i], target.Count)
	}
	return strings.Join(parts, " · ")
}

func (f *fieldSession) needsPatrol(h wildHunt, target wildHuntTarget, id string, count int) bool {
	if count >= target.Count {
		return false
	}
	if slices.Contains(target.Grounds, id) && f.Marks["sweep:"+id] == 0 {
		return true
	}
	extra := 0
	for _, patrol := range h.Patrols {
		if f.wild.coats[patrol].Kind != target.Kind {
			continue
		}
		kills := f.Marks["sweep:"+patrol]
		if kills > 0 && slices.Contains(target.Grounds, patrol) {
			kills--
		}
		extra += kills
	}
	return extra < target.Count-len(target.Grounds)
}

func (f *fieldSession) huntQuota(r wildRegion, e *foeState) (int, int) {
	h := r.Hunt
	id := f.ridgeSource(h, e.ID)
	if f.huntStatus(h) != "active" || !slices.Contains(h.Patrols, id) || !f.inHuntDistrict(r, e.point) {
		return 0, 0
	}
	for i, t := range h.Targets {
		if t.Kind == e.Kind {
			count := f.huntCounts(h)[i]
			if f.needsPatrol(h, t, id, count) {
				return count, t.Count
			}
			return 0, 0
		}
	}
	return 0, 0
}

func (f *fieldSession) wildHuntKill(e *foeState) string {
	f.freeComb(e.ID)
	for _, r := range f.wild.Regions {
		count, goal := f.huntQuota(r, e)
		if count >= goal {
			continue
		}
		h := r.Hunt
		key := "hunt:" + h.Host
		f.Marks["sweep:"+f.ridgeSource(h, e.ID)]++
		f.Marks[key+":"+e.Kind]++
		f.questItem(key, 1)
		if strings.HasPrefix(e.ID, ridgeGuard) && !f.cargoEngaged() {
			f.ridgeSafe()
			return ""
		}
		if f.HideObjective {
			return ""
		}
		notice := f.huntObjective(h)
		if h.Host == beeHunt && f.combAt(e.ID+"_ground") != 0 {
			notice += " • " + f.wild.BeeLine.Tip
		}
		if h.Host == ridgeHunt && f.ridgeAvailable() {
			for i, s := range f.secondToll.cargo.Ridge.Stations {
				if f.Marks[ridgeLamp]&(1<<i) == 0 && f.ridgeCleared(h, i) && f.place(s.Site).dist(f.anchor()) < 16 {
					notice += " • " + fmt.Sprintf(f.secondToll.cargo.Ridge.Lead, f.place(s.Site).Name)
				}
			}
		}
		if h.Host == fuelHunt && f.fuelOffer() {
			for i, id := range f.secondToll.cargo.Tallies.Sites {
				if f.Marks[tallyHalf] != i+1 && f.tallySite(h, i) && f.place(id).dist(f.anchor()) < 16 {
					notice += " • " + f.place(id).Name
				}
			}
		}
		if f.Marks[key] == h.Goal {
			notice += " • Return to " + f.place(h.Host).Name
		}
		return notice
	}
	return ""
}

func (f *fieldSession) huntingGround(h wildHunt, counts []int) (fieldSite, string) {
	var best fieldSite
	var wait float64
	here := f.anchor()
	for i := range f.Foes {
		e := &f.Foes[i]
		if !slices.Contains(h.Patrols, e.ID) {
			continue
		}
		if counts != nil {
			j := slices.IndexFunc(h.Targets, func(t wildHuntTarget) bool { return t.Kind == e.Kind })
			if j < 0 || !f.needsPatrol(h, h.Targets[j], e.ID, counts[j]) {
				continue
			}
		}
		ground := f.place(e.ID + "_ground")
		if best.ID != "" {
			if wait == 0 && e.Respawn > 0 {
				continue
			}
			if (wait > 0) == (e.Respawn > 0) && ground.dist(here) >= best.dist(here) {
				continue
			}
		}
		best = ground
		wait = e.Respawn
	}
	if wait > 0 && best.dist(here) <= 12 {
		return best, fmt.Sprintf("Returns in %ds", int(math.Ceil(wait)))
	}
	return best, ""
}

func (f *fieldSession) huntTerms(r wildRegion) (wildHunt, int) {
	if r.Hunt.Host == beeHunt {
		return f.beeTerms(r)
	}
	if r.Hunt.Host == fuelHunt {
		return f.charcoalTerms(r)
	}
	return r.Hunt, f.Marks["hunt:"+r.Hunt.Host]
}

func (f *fieldSession) huntNotice(r wildRegion) journalEntry {
	h, n := f.huntTerms(r)
	host := f.place(h.Host)
	reward := f.huntGift(h.Supply)
	if h.Supply == nil {
		reward = f.questGearLabel(h.Host, h.Quality)
	}
	row := journalEntry{Region: r.Name, ID: h.Host, Level: r.Level, Name: h.Title, Description: h.Story, Reward: f.journalPrize(r.Level, h.XP, h.Gold, reward), StepsDone: n, Progress: fmt.Sprintf("%d / %d", n, h.Goal), Done: f.done(h.Host), Action: "use:" + h.Host}
	f.previewQuestGear(&row, h.Quality)
	switch {
	case row.Done:
		row.Description = h.Finish
		row.Progress = "Complete"
		row.Action = ""
	case f.Marks[h.Host] == 0:
		row.Offer = true
		row.Label = "Talk to " + host.Name
		row.Objective = "Meet " + host.Name
		row.Description += " • " + h.Objective + " • " + f.huntObjective(h)
	case n >= h.Goal:
		row.Ready = true
		row.TurnIn = host.Name
		row.Label = "Return to " + host.Name
		row.Objective = "Return to " + host.Name
	default:
		row.Label = h.Objective
		row.Objective = f.huntObjective(h)
		row.Description += " • " + h.Objective
		if f.inHuntDistrict(r, f.anchor()) {
			ground, wait := f.huntingGround(h, f.huntCounts(h))
			row.Label = ground.Name
			row.Action = "use:" + ground.ID
			if wait != "" {
				row.Objective = wait + " · " + row.Objective
				row.Progress = wait
			}
		}
	}
	if h.Host == beeHunt {
		f.beeJournal(&row, r)
	}
	if h.Host == fuelHunt {
		f.fuelJournal(&row, h)
	}
	if h.Host == ridgeHunt {
		f.ridgeJournal(&row, h)
	}
	f.wildWaypoint(&row)
	return row
}

func (f *fieldSession) nearbyHunt(id string) (wildRegion, bool) {
	for _, r := range f.wild.Regions {
		if r.Hunt.Host == id && f.near(f.place(id)) && !f.inBattle() {
			return r, true
		}
	}
	return wildRegion{}, false
}

func (f *fieldSession) huntHandoff(r wildRegion) (wildStep, bool) {
	supply := r.Hunt.Supply
	if supply != nil && supply.Handoff != "" {
		for _, step := range r.Steps[f.wildStep(r):] {
			if step.Item == supply.Item {
				return step, true
			}
		}
	}
	return wildStep{}, false
}

func (f *fieldSession) wildHostReply(host, action string) bool {
	r, ok := f.nearbyHunt(host)
	if !ok {
		return false
	}
	h, _ := f.huntTerms(r)
	switch {
	case action == "accept" && f.huntStatus(h) == "offer":
		f.questItem(host, 1)
		if h.Host == beeHunt {
			f.recoverCombs()
		}
		f.Progress.Message = h.Title + " • " + f.huntObjective(h)
	case action == "complete" && f.huntStatus(h) == "ready":
		if h.Host == beeHunt {
			delete(f.Marks, beeStep)
			delete(f.Marks, beeCarry)
		}
		f.questItem("done:"+h.Host, 1)
		f.finishWildQuest(h.Host, h.Title, r.Level, h.XP, h.Gold, h.Quality, h.Supply)
		if step, ok := f.huntHandoff(r); ok {
			f.Marks[step.supplyKey()] = supplyCollected
		}
	default:
		return false
	}
	return true
}

func (f *fieldSession) payWildQuest(id, title string, level, baseXP, gold, quality int) {
	f.finishWildQuest(id, title, level, baseXP, gold, quality, nil)
}

func (f *fieldSession) finishWildQuest(id, title string, level, baseXP, gold, quality int, supply *huntSupply) {
	xp, training := f.awardQuestXP(level, baseXP)
	f.Gold += gold
	var loot, gearID string
	if supply != nil {
		f.give(supply.Item, supply.Amount)
		loot = f.huntGift(supply)
	} else {
		prize := f.questGear(id, "", quality, level)
		loot, gearID = prize.Name, prize.ID
	}
	f.questReceipt(id, title, xp, gold, loot, training, gearID)
	f.Progress.Message = fmt.Sprintf("%s • +%d XP • +%d gold • %s", title, xp, gold, loot)
	if f.Pinned == id {
		f.Pinned = ""
	}
}
