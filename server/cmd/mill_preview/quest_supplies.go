package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

func (f *fieldSession) bagContribution(q questDef) int {
	return max(0, q.Goal-f.Marks["delivery:"+q.ID])
}

func (f *fieldSession) handoffReview(q questDef) (string, string) {
	if q.Item == "" || f.bagContribution(q) == 0 {
		return "", ""
	}
	return f.supplyRisk(q.ID, map[string]int{q.Item: f.bagContribution(q)})
}

func (f *fieldSession) handoffSummary(q questDef) string {
	bags := f.bagContribution(q)
	var parts []string
	if bags < q.Goal {
		parts = append(parts, fmt.Sprintf("%d set aside", q.Goal-bags))
	}
	if bags > 0 {
		parts = append(parts, fmt.Sprintf("%d from bags", bags))
	}
	return f.material(q.Item).Name + " · " + strings.Join(parts, " · ")
}

func compassDirection(from, to point) string {
	angle := math.Atan2(to.X-from.X, from.Z-to.Z)
	directions := [...]string{"north", "northeast", "east", "southeast", "south", "southwest", "west", "northwest"}
	return directions[(int(math.Round(angle*4/math.Pi))+8)%8]
}

func (f *fieldSession) inspectionDirections(q questDef) questDef {
	q.Objective = q.Investigate + " at " + q.Landmark
	if q.WorkSite != "" {
		q.Description = q.WorkLine
		return q
	}
	from := f.place(q.SearchArea)
	if from.ID == "" {
		from = f.place(q.NPC)
	}
	to := f.place(q.To)
	clue := "Look near " + from.Name
	if to.dist(from.point) > 3 {
		clue = "Look " + compassDirection(from.point, to.point) + " of " + from.Name
	}
	q.Description = clue + " for " + q.Landmark + ".\n" + f.handoffSummary(q) + "\n" + q.Description
	return q
}

func (f *fieldSession) canRecoverSupply(q questDef) bool {
	return !f.hasProfession(f.economy.Nodes[q.To].Profession) || q.Companion != "" && f.Refill[q.To] > f.Elapsed
}

func (f *fieldSession) nextSupplyPatrol(q questDef) *foeState {
	var next *foeState
	for i := range f.Foes {
		e := &f.Foes[i]
		if !slices.Contains(q.Salvage, e.ID) {
			continue
		}
		if e.HP > 0 {
			return nil
		}
		if e.Respawn > 0 && (next == nil || e.Respawn < next.Respawn) {
			next = e
		}
	}
	return next
}

func (f *fieldSession) resumeSupplyHunt(q questDef) {
	for _, source := range q.Sources {
		if f.sourceTaken(q, source) || f.hasProfession(f.economy.Nodes[source.Site].Profession) || f.sourcePile(q, source) != nil {
			continue
		}
		for i := range f.Foes {
			e := &f.Foes[i]
			if e.ID == source.Foe && e.HP == 0 {
				e.Respawn = min(e.Respawn, f.rules.PatrolRelief)
				break
			}
		}
	}
	if q.Companion == "" || len(q.Salvage) == 0 || !f.memoryActive(q) || f.deliveryCount(q) >= q.Goal || f.hasProfession(f.economy.Nodes[q.To].Profession) || f.salvageLoot(q) != nil {
		return
	}
	if next := f.nextSupplyPatrol(q); next != nil {
		next.Respawn = min(next.Respawn, f.rules.PatrolRelief)
	}
}

func (f *fieldSession) recoveryDirections(q questDef) questDef {
	if !f.canRecoverSupply(q) {
		return q
	}
	area := f.place(q.SearchArea)
	if f.hostStatus(q) == "active" && area.dist(f.anchor()) <= 12 {
		if next := f.nextSupplyPatrol(q); next != nil {
			if f.hasProfession(f.economy.Nodes[q.To].Profession) && f.Refill[q.To]-f.Elapsed <= next.Respawn {
				return q
			}
			q.To = area.ID
			q.Objective = f.patrolReturn(next.ID) + " · " + area.Name
			q.Description = q.SearchTask + ". " + q.Description
			return q
		}
	}
	q.To = area.ID
	q.Objective = q.SearchTask
	return q
}

func (f *fieldSession) cropSource(item string, missing int) fieldSite {
	var ripe, target, empty fieldSite
	if missing == 0 && len(f.Beds) == 0 {
		return target
	}
	at, speed := f.anchor(), f.moveSpeed(f.Leader)
	seed := f.seed(item)
	earliest, distance, vacant := math.Inf(1), math.Inf(1), math.Inf(1)
	for _, site := range f.world.Sites {
		if site.Kind != "plant" {
			continue
		}
		bed := f.Beds[site.ID]
		walk := site.dist(at)
		if bed.ID == "" && f.economy.Plots[site.ID] == item && walk < vacant {
			empty, vacant = site, walk
		}
		if bed.ID != item {
			continue
		}
		if bed.Due <= f.Elapsed {
			if ripe.ID == "" || walk < ripe.dist(at) {
				ripe = site
			}
			continue
		}
		if missing > 0 {
			missing -= f.cropYield(seed, bed)
		}
		wait := bed.Due - f.Elapsed
		if !bed.Watered && !bed.Fed {
			wait -= seed.wateringTimeSaved()
		}
		ready := max(max(0, walk-bedReach)/speed, wait)
		if ready < earliest || ready == earliest && walk < distance {
			target, earliest, distance = site, ready, walk
		}
	}
	if ripe.ID != "" {
		return ripe
	}
	if missing > 0 && empty.ID != "" {
		if target.ID == "" || vacant < distance {
			return empty
		}
		roundTrip := max(0, vacant-bedReach) + max(0, target.dist(empty.point)-bedReach)
		if roundTrip/speed < earliest {
			return empty
		}
	}
	return target
}

func (f *fieldSession) cropDirections(q questDef, missing int) questDef {
	target := f.cropSource(q.Item, missing)
	if target.ID != "" {
		q.To = target.ID
		if guide, ok := f.economy.PlotGuides[target.ID]; ok && f.Beds[target.ID].ID == q.Item {
			q.Description = guide.Hint + "\n" + q.Description
		}
		q.Objective = fmt.Sprintf("%s · Need %d more", f.bedLabel(target.ID), missing)
		return q
	}
	shop := f.place("market")
	price, stocked := f.ask(f.economy.Exchange.Markets[shop.ID], q.Item)
	if stocked && shop.Kind == "merchant" && f.Gold >= price*missing {
		q.To = shop.ID
		q.Objective = fmt.Sprintf("Buy %s ×%d at %s for %d gold", f.material(q.Item).Name, missing, shop.Name, price*missing)
		return q
	}
	q.Objective = "Plant " + f.material(q.Item).Name + " after harvesting " + f.seed(f.Beds[q.To].ID).Name
	return q
}

func (f *fieldSession) fieldSupply(q questDef) questDef {
	if q.Item == "" || f.deliveryCount(q) >= q.Goal || f.hostStatus(q) != "active" {
		return q
	}
	if f.economy.Plots[q.To] == q.Item {
		return f.cropDirections(q, q.Goal-f.deliveryCount(q))
	}
	if q.Investigate == "" {
		return q
	}
	site := f.place(q.To)
	node, ok := f.economy.Nodes[q.To]
	if !ok || !f.hasProfession(node.Profession) {
		return q
	}
	q.Objective = f.harvestHint(site, q.Item, q.Goal-f.deliveryCount(q))
	if f.Refill[q.To] > f.Elapsed && site.dist(f.anchor()) <= 12 {
		q.Description = q.Objective + ". " + q.Description
	}
	return q
}

func (f *fieldSession) harvestHint(site fieldSite, item string, missing int) string {
	if wait := f.Refill[site.ID] - f.Elapsed; wait > 0 && site.dist(f.anchor()) <= 12 {
		return fmt.Sprintf("%s in %ds", site.Name, int(math.Ceil(wait)))
	}
	verb := "Gather"
	switch site.Kind {
	case "fish":
		verb = "Catch"
	case "mine":
		verb = "Mine"
	}
	return fmt.Sprintf("%s %s ×%d", verb, f.material(item).Name, missing)
}

func (f *fieldSession) supplyDirections(q questDef) questDef {
	if q.Companion == "" || q.Item == "" || f.done(q.ID) {
		return q
	}
	node, ok := f.economy.Nodes[q.To]
	if !ok || node.Item != q.Item || f.hasProfession(node.Profession) {
		return q
	}
	need := q.Goal - f.deliveryCount(q)
	if need <= 0 {
		return q
	}
	shop := f.place("market")
	price, stocked := f.ask(f.economy.Exchange.Markets[shop.ID], q.Item)
	if shop.Kind != "merchant" || !stocked {
		return q
	}
	purchase := fmt.Sprintf("Buy %s ×%d at %s for %d gold", f.material(q.Item).Name, need, shop.Name, price*need)
	if len(q.Salvage) > 0 {
		if f.Gold < price*need || !f.near(shop) || f.hostStatus(q) != "active" || f.salvageLoot(q) != nil {
			q.Description += fmt.Sprintf(" You can also gather with %s or buy from %s for %d gold each.", node.Profession, shop.Name, price)
			return q
		}
		q.Description += " " + q.SearchTask + "."
		q.Salvage = nil
	}
	q.To = shop.ID
	q.Description += " " + q.Objective + ". Gathering requires " + node.Profession + "."
	q.Objective = purchase
	return q
}

func (f *fieldSession) practiceRecipe(goal fieldRecipe) (fieldRecipe, bool) {
	var fallback fieldRecipe
	for _, r := range f.economy.Recipes {
		if r.Profession != goal.Profession || r.Station != goal.Station || r.Provision || r.Quarry != "" || r.Level > f.tradeLevel(goal.Profession) || !f.knowsPattern(r) {
			continue
		}
		if f.stocked(r) {
			return r, true
		}
		if fallback.ID == "" {
			fallback = r
		}
	}
	return fallback, fallback.ID != ""
}

type craftFunding struct {
	text, objective, destination, sale, fishingSpot string
	searchNearby                                    bool
}

type ingredientClaim struct {
	id, quest, recipe string
	quantity          int
}

type ingredientClaims map[string][]ingredientClaim

func (f *fieldSession) ingredientClaims() ingredientClaims {
	if scan := f.siteScan; scan != nil && scan.owner == f {
		if scan.claims == nil {
			scan.claims = f.claimsForBook(scan.regional)
		}
		return scan.claims
	}
	return f.claimsForBook(f.regionalBook())
}

func (f *fieldSession) claimsForBook(regional []questDef) ingredientClaims {
	claims := make(ingredientClaims)
	add := func(item string, quest questDef, recipe string, quantity int) {
		if quantity > 0 {
			claims[item] = append(claims[item], ingredientClaim{quest.ID, quest.Name, recipe, quantity})
		}
	}
	for _, book := range [][]questDef{regional, f.memories} {
		for _, q := range book {
			if f.done(q.ID) || !f.memoryAccepted(q) {
				continue
			}
			if q.Item != "" && len(q.Sources) == 0 {
				add(q.Item, q, "", f.bagContribution(q))
			}
			if strings.HasPrefix(q.Event, "craft:") {
				recipe, ok := f.questRecipe(q)
				if !ok {
					continue
				}
				fulfills := ""
				if q.Companion == "" || f.memoryActive(q) {
					fulfills = recipe.ID
				}
				for id, n := range recipe.Needs {
					add(id, q, fulfills, n*(q.Goal-f.progress(q)))
				}
			}
		}
	}
	f.smithClaims(add)
	f.leatherClaims(add)
	f.inkClaims(add)
	f.workshopClaims(add)
	if f.stillActive() {
		d := &f.secondToll.works.still
		if f.progress(d.Quest) < d.Quest.Goal {
			r := d.Moulds[0].Recipe
			if m := f.mould(); m != nil {
				r = m.Recipe
			}
			for item, quantity := range r.Needs {
				add(item, d.Quest, r.ID, quantity)
			}
		}
	}
	if stage := f.kettleStage(); stage == 2 || stage == 3 {
		d := &f.secondToll.coal.Sounding.Kettle
		if stage == 3 && f.count(d.Recipe.Output) > 0 {
			add(d.Recipe.Output, d.Quest, "", 1)
		} else {
			for item, n := range d.Recipe.Needs {
				add(item, d.Quest, d.Recipe.ID, n)
			}
		}
	}
	if stage := f.sliceStage(); stage == 1 || stage == 2 {
		d := f.secondToll.coal.slice
		if stage == 2 && f.count(d.Recipe.Output) > 0 {
			add(d.Recipe.Output, d.Quest, "", 1)
		} else {
			for item, n := range d.Recipe.Needs {
				add(item, d.Quest, d.Recipe.ID, n)
			}
		}
	}
	if f.sittingStep(1) {
		d := f.secondToll.shoals.sitting
		add(d.Stores[0], d.Quest, d.Recipe, 1)
		add(f.economy.Nodes[d.Pool].Item, d.Quest, d.Recipe, 1)
	}
	if stage := f.stitchStep(); stage == 2 || stage == 3 {
		d := &f.secondToll.works.rescue
		add(d.Item, d.Quest, "", 1)
	}
	f.kilnClaims(add)
	f.fishingClaims(add)
	for i := range f.supplyLessons {
		l := &f.supplyLessons[i]
		r := l.recipe
		for j := range f.heroes {
			hero := f.heroes[j].ID
			if f.Marks["accepted:"+l.id(hero)] == 0 {
				continue
			}
			q := l.forHero(hero)
			if f.done(q.ID) || f.Marks[q.Event] >= q.Goal {
				continue
			}
			if f.Marks[q.Event] == 1 {
				if f.supply.id == r.Output && f.supply.hero == hero {
					continue
				}
				if f.count(r.Output) > 0 {
					add(r.Output, q, "", 1)
					continue
				}
			}
			recipe := ""
			if f.Leader >= 0 && f.Leader < f.Progress.Size && f.Lineup[f.Leader] == hero {
				recipe = r.ID
			}
			for item, n := range r.Needs {
				add(item, q, recipe, n)
			}
		}
	}
	for _, r := range f.wild.Regions {
		i := f.wildStep(r)
		if i == 0 {
			continue
		}
		for _, step := range r.Steps[i:] {
			if step.Item != "" && f.hasRouteSupply(step) {
				add(step.Item, questDef{ID: r.ID, Name: r.Title}, "", 1)
			}
		}
	}
	return claims
}

func (claims ingredientClaims) needed(id string) int {
	total := 0
	for _, claim := range claims[id] {
		total += claim.quantity
	}
	return total
}

func (f *fieldSession) supplyRisk(exclude string, needs map[string]int) (string, string) {
	claims := f.ingredientClaims()
	var token, warning []string
	for _, id := range slices.Sorted(maps.Keys(needs)) {
		held := f.count(id)
		left := held - needs[id]
		token = append(token, fmt.Sprintf("%s:%d", id, held))
		var quests []string
		need := 0
		for _, claim := range claims[id] {
			if claim.id == exclude {
				continue
			}
			need += claim.quantity
			quests = append(quests, claim.quest)
			token = append(token, fmt.Sprintf("%s:%d", claim.id, claim.quantity))
		}
		if left < need {
			warning = append(warning, fmt.Sprintf("%s · %d to %d. Need %d for %s.", f.material(id).Name, held, left, need, strings.Join(quests, ", ")))
		}
	}
	if len(warning) == 0 {
		return "", ""
	}
	return ":review:" + strings.Join(token, ":"), strings.Join(warning, "\n")
}

func (f *fieldSession) questIngredients() map[string]int {
	keep := make(map[string]int)
	claims := f.ingredientClaims()
	for id := range claims {
		keep[id] = claims.needed(id)
	}
	return keep
}

func (f *fieldSession) ingredientSite(item string) fieldSite {
	sites := f.economy.valeSources[item]
	if len(sites) == 0 {
		return fieldSite{}
	}
	best := sites[0]
	if len(sites) == 1 {
		return best
	}
	speed := f.moveSpeed(f.Leader)
	origin := f.anchor()
	earliest := math.Inf(1)
	for _, s := range sites {
		if !f.hasProfession(f.economy.Nodes[s.ID].Profession) {
			continue
		}
		arrival := max(0, origin.dist(s.point)-interactionReach) / speed
		ready := max(arrival, f.Refill[s.ID]-f.Elapsed)
		if ready < earliest {
			best, earliest = s, ready
		}
	}
	return best
}

func (f *fieldSession) commissionBudget(q questDef, r fieldRecipe, showBreakdown bool) string {
	batches := q.Goal - f.progress(q)
	if batches <= 0 {
		return ""
	}
	fees := batches * q.Commission
	supplies, ok := f.supplyCost(r, batches)
	if !ok {
		return fmt.Sprintf("Remaining fees · %dg plus supplies", fees)
	}
	total := supplies + fees
	balance := fmt.Sprintf("%dg left to pay · %dg reward · Net %+dg", total, q.Gold, q.Gold-total)
	if !showBreakdown {
		return balance
	}
	line := fmt.Sprintf("Remaining fees · %dg", fees)
	if supplies > 0 {
		line = fmt.Sprintf("Missing supplies in the Vale · %dg + %dg fees", supplies, fees)
	}
	return line + "\n" + balance
}

func (f *fieldSession) supplyCost(r fieldRecipe, batches int) (int, bool) {
	market := f.economy.Exchange.Markets["market"]
	cost := 0
	for id, n := range r.Needs {
		missing := n*batches - f.count(id)
		if missing <= 0 {
			continue
		}
		if node, ok := f.economy.Nodes[f.ingredientSite(id).ID]; ok && f.hasProfession(node.Profession) {
			continue
		}
		for _, bed := range f.Beds {
			if bed.ID == id {
				missing -= f.cropYield(f.seed(id), bed)
			}
		}
		if missing <= 0 {
			continue
		}
		price, sold := f.ask(market, id)
		if !sold {
			return 0, false
		}
		cost += price * missing
	}
	return cost, true
}

func (f *fieldSession) craftBudget(r fieldRecipe, fee int) craftFunding {
	cost, ok := f.supplyCost(r, 1)
	if !ok {
		return craftFunding{}
	}
	total := cost + fee
	if total == 0 {
		return craftFunding{}
	}
	line := fmt.Sprintf("Next batch · %d gold", total)
	if cost == 0 {
		line = fmt.Sprintf("Commission fee · %d gold", fee)
	} else if fee > 0 {
		line += fmt.Sprintf(" (%d supplies + %d fee)", cost, fee)
	}
	short := total - f.Gold
	if short <= 0 {
		return craftFunding{text: line + "\n"}
	}
	line += fmt.Sprintf(" · %d short\n", short)
	keep := f.questIngredients()
	for id, n := range r.Needs {
		keep[id] = max(keep[id], n)
	}
	shop := f.place("market")
	plan, remaining := f.catchSales(shop, short, keep, "", 0)
	if remaining == 0 {
		plan.text = line + plan.text
		return plan
	}
	for _, tip := range f.economy.FishingIncome {
		node := f.economy.Nodes[tip.Site]
		fish := f.material(node.Item)
		price := f.localBid(fish, shop.ID)
		if keep[fish.ID] != 0 || !f.hasProfession(node.Profession) || price <= 0 {
			continue
		}
		missing := (remaining + price - 1) / price
		sale, _ := f.catchSales(shop, short, keep, fish.ID, missing)
		landmark := f.place(tip.Landmark)
		hint := fmt.Sprintf("Catch %s ×%d near %s. Look for ripples at the bank.\n", fish.Name, missing, landmark.Name)
		objective := fmt.Sprintf("Fish for gold · %s ×%d", fish.Name, missing)
		spot := f.place(tip.Site)
		nearby := spot.dist(f.anchor()) <= 12
		if nearby {
			objective = "Look for ripples · " + fish.Name
			if f.Refill[spot.ID] > f.Elapsed {
				objective = f.harvestHint(spot, fish.ID, missing)
			}
		}
		return craftFunding{text: line + hint + sale.text, objective: objective, destination: landmark.ID, fishingSpot: spot.ID, searchNearby: nearby}
	}
	return craftFunding{text: line}
}

func (f *fieldSession) catchSales(shop fieldSite, short int, keep map[string]int, extra string, amount int) (craftFunding, int) {
	var plan craftFunding
	remaining := short
	for _, tip := range f.economy.FishingIncome {
		fish := f.material(f.economy.Nodes[tip.Site].Item)
		available := f.count(fish.ID) - keep[fish.ID]
		if fish.ID == extra {
			available += amount
		}
		price := f.localBid(fish, shop.ID)
		if available <= 0 || price <= 0 {
			continue
		}
		if available*price >= short {
			remaining = short
			plan = craftFunding{}
		}
		quantity := min(available, (remaining+price-1)/price)
		if plan.sale == "" {
			plan = craftFunding{
				text: "At " + shop.Name + ", choose Sell. ", destination: shop.ID, sale: fish.ID,
				objective: fmt.Sprintf("Sell %s ×%d at %s", fish.Name, quantity, shop.Name),
			}
		}
		plan.text += fmt.Sprintf("Sell %s ×%d for %d gold.\n", fish.Name, quantity, quantity*price)
		remaining -= quantity * price
		if remaining <= 0 {
			return plan, 0
		}
	}
	return craftFunding{}, remaining
}

func (f *fieldSession) fundingLead(row *journalEntry, budget craftFunding) fieldSite {
	row.Objective = budget.objective
	row.Sale = budget.sale
	dest := f.place(budget.destination)
	if dest.Kind == "merchant" || f.homelandID() != "" || f.anchor().X > 400 {
		return dest
	}
	if budget.fishingSpot != "" {
		row.SearchNearby = budget.searchNearby
		row.ManualSites = append(row.ManualSites, budget.fishingSpot)
	}
	row.NextSite = dest.ID
	return fieldSite{}
}

func (f *fieldSession) tradeHelper(trade string, recipe *fieldRecipe) *tradeHelper {
	if trade == "" || f.Studies == nil || f.Progress.Size < 2 || f.hasProfession(trade) || f.inBattle() {
		return nil
	}
	for i := range f.Progress.Size {
		id := f.Lineup[i]
		if i == f.Leader || f.Progress.HP[i] <= 0 || !f.school.grants(f.Studies[id].Primaries, trade, "") {
			continue
		}
		if recipe != nil {
			probe := *f
			probe.Leader = i
			if !probe.canMake(*recipe, recipe.Station) {
				continue
			}
		}
		return &tradeHelper{Hero: id, Name: f.Company[i].Name, Trade: trade}
	}
	return nil
}

func (f *fieldSession) questHelper(q questDef, supply string) *tradeHelper {
	if node, ok := f.economy.Nodes[f.ingredientSite(supply).ID]; ok && supply != "" && node.Item == supply {
		return f.tradeHelper(node.Profession, nil)
	}
	if r, ok := f.commissionRecipe(q); ok && f.stocked(r) {
		return f.tradeHelper(r.Profession, &r)
	}
	return nil
}

func (f *fieldSession) craftLead(q questDef, row *journalEntry, station fieldSite) fieldSite {
	r, ok := f.questRecipe(q)
	if !ok {
		return station
	}
	trained := f.hasProfession(r.Profession)
	if !trained && q.Commission == 0 {
		if spec, ok := f.school.Secondary[r.Profession]; ok && station.Kind == spec.Station {
			row.Description = row.Objective + "\n" + row.Description
			row.Objective = fmt.Sprintf("Learn %s at %s · Open Crafting", r.Profession, station.Name)
		}
		return station
	}
	batches := q.Goal - f.progress(q)
	if trained && f.tradeLevel(r.Profession) < r.Level {
		lesson, ok := f.practiceRecipe(r)
		if !ok {
			return station
		}
		name, _, _ := strings.Cut(lesson.Name, " · ")
		if _, secondary := f.school.Secondary[r.Profession]; secondary && f.Studies != nil {
			row.Objective = fmt.Sprintf("Practice %s · Skill %d/%d · %s", r.Profession, f.secondarySkill(r.Profession), secondaryRequirement(r.Level), name)
		} else {
			row.Objective = fmt.Sprintf("Practice %s to rank %d · %s", r.Profession, r.Level, name)
		}
		r, batches = lesson, 1
	}
	fee := 0
	if !trained {
		fee = q.Commission
		row.Description = f.commissionBudget(q, r, batches > 1) + "\n" + row.Description
	}
	budget := f.craftBudget(r, fee)
	if f.stocked(r) {
		row.Description = budget.text + row.Description
		if budget.destination != "" {
			return f.fundingLead(row, budget)
		}
		if trained {
			row.Recipe = r.ID
		} else if f.Gold < q.Commission {
			row.Objective = fmt.Sprintf("Earn %d more gold for %s", q.Commission-f.Gold, station.Name)
		}
		return station
	}
	var list, unplanted []string
	var crop fieldSite
	for _, id := range slices.Sorted(maps.Keys(r.Needs)) {
		held := f.count(id)
		if n := batches*r.Needs[id] - held; n > 0 {
			list = append(list, fmt.Sprintf("%s ×%d", f.material(id).Name, n))
		}
		if held >= r.Needs[id] {
			continue
		}
		site := f.cropSource(id, 0)
		if site.ID == "" {
			unplanted = append(unplanted, id)
		} else if crop.ID == "" || f.Beds[site.ID].Due < f.Beds[crop.ID].Due {
			crop = site
		}
	}
	task := row.Objective + "\n"
	if fee > 0 {
		task = "Commission from " + station.Name + "\n"
	}
	row.Description = budget.text + "Still needed · " + strings.Join(list, ", ") + "\n" + task + row.Description
	if crop.ID != "" {
		bed := f.Beds[crop.ID]
		seed := f.seed(bed.ID)
		if guide := f.economy.PlotGuides[crop.ID]; guide.Hint != "" {
			row.Description = guide.Hint + "\n" + row.Description
		}
		row.Description = fmt.Sprintf("%s · %s · Yield ×%d\n", crop.Name, f.bedLabel(crop.ID), f.cropYield(seed, bed)) + row.Description
		if bed.Due <= f.Elapsed {
			row.Objective = f.bedLabel(crop.ID)
			return crop
		}
	}
	if budget.destination != "" {
		return f.fundingLead(row, budget)
	}
	for _, id := range unplanted {
		missing := r.Needs[id] - f.count(id)
		site := f.ingredientSite(id)
		node, found := f.economy.Nodes[site.ID]
		shop := f.place("market")
		price, sold := f.ask(f.economy.Exchange.Markets[shop.ID], id)
		item := f.material(id).Name
		if found && f.hasProfession(node.Profession) {
			row.Objective = f.harvestHint(site, id, missing)
			if sold {
				row.Description += fmt.Sprintf("\n%s also sells %s for %d gold each.", shop.Name, item, price)
			}
			return site
		}
		if sold {
			row.Supply = id
			row.Objective = fmt.Sprintf("Buy %s ×%d for %d gold", item, missing, price*missing)
			return shop
		}
	}
	if crop.ID != "" {
		row.Objective = f.bedLabel(crop.ID)
		return crop
	}
	return station
}
