package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A quote, a delivery and the recorded cooldown all refer to the same board
// entry. New companies have no marks, which is also the legacy default.
type exchangeRules struct {
	Works                                worksBook
	FreightPremium                       int
	SchoolLevel, MasterLevel, ChangeCost int
	Markets                              map[string]marketRules
	Orders                               []commission
	Materials                            []fieldItem
	Recipes                              []fieldRecipe
	Effects                              map[string]recipeEffect
	floors                               map[string]int
	exports                              map[string]commission
}
type marketRules struct {
	Region, Notes string
	Ask, Bid      map[string]int
}
type commission struct {
	Slot                                                   string
	ID, Name, Merchant, Profession, Description, Returning string
	Needs                                                  map[string]int
	Level, Cost, Earn, Gold, Count, Interval               int
	Story                                                  bool
}
type orderCard struct {
	Charter     *charterQuote `json:"charter,omitempty"`
	PatronSlot  string        `json:"patron_slot,omitempty"`
	Lot         *guildLot     `json:"lot,omitempty"`
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Icon        string        `json:"icon"`
	Reward      string        `json:"reward"`
	Progress    string        `json:"progress"`
	Ready       bool          `json:"ready"`
}

func (f *fieldSession) readExchange(dir string, b *professionBook) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_exchange.json"))
	if err != nil {
		return err
	}
	x := &f.economy.Exchange
	if err = json.Unmarshal(raw, x); err != nil {
		return err
	}
	b.Materials = append(b.Materials, x.Materials...)
	b.Recipes = append(b.Recipes, x.Recipes...)
	for k, v := range x.Effects {
		if _, dup := b.Effects[k]; dup {
			return fmt.Errorf("duplicate effect %s", k)
		}
		b.Effects[k] = v
	}
	return f.readWorks(dir)
}

func (f *fieldSession) checkExchange() error {
	x := &f.economy.Exchange
	if x.SchoolLevel < 2 || x.MasterLevel <= x.SchoolLevel || x.ChangeCost <= 0 {
		return fmt.Errorf("invalid artisan thresholds")
	}
	for _, story := range f.storyDefs {
		if f.economy.Stations[story.Workshop.Station] == "" {
			return fmt.Errorf("unknown workshop service %s", story.ID)
		}
	}
	x.floors = map[string]int{}
	for id, p := range f.economy.Vendor {
		x.floors[id] = p
	}
	for key, m := range x.Markets {
		if f.place(key).Kind != "merchant" || m.Region != "" && !slices.ContainsFunc(f.wild.Regions, func(r wildRegion) bool { return r.ID == m.Region }) {
			return fmt.Errorf("unknown trading post %s", key)
		}
		for id, price := range m.Ask {
			if price <= 0 || x.floors[id] == 0 {
				return fmt.Errorf("invalid market price %s at %s", id, key)
			}
			x.floors[id] = min(x.floors[id], price)
		}
		for id, price := range m.Bid {
			if price <= 0 || f.material(id).ID == "" {
				return fmt.Errorf("invalid local demand for %s", id)
			}
		}
	}
	for _, lot := range f.lift.Deals {
		item := f.material(lot.Item)
		if item.ID == "" || lot.Count < 2 || lot.Price <= 0 {
			return fmt.Errorf("invalid tariff bundle for %q", lot.Item)
		}
		bid := max(item.Value, f.economy.Husbandry.Demand.Wholesale[item.ID])
		for _, market := range x.Markets {
			bid = max(bid, market.bid(item))
		}
		for _, yard := range x.Works.Yards {
			if yard.Demand == item.ID {
				bid = max(bid, yard.Bid)
			}
		}
		if bid*lot.Count >= lot.Price {
			return fmt.Errorf("tariff bundle repays its cost for %s", lot.Item)
		}
	}
	// Propagate the cheapest retail price through intermediate goods. This also
	// caps gear crafted with a mixture of discounted cross-region purchases.
	catalogue := slices.Clone(f.economy.Recipes)
	byproducts := map[string]string{}
	for _, p := range f.economy.Projects {
		if p.Trigger != "" {
			byproducts[p.Trigger] = p.Grant
		}
	}
	for _, d := range f.storyDefs {
		id := "local_" + d.ID
		catalogue = append(catalogue, fieldRecipe{ID: id, Output: d.Technique.Output, Needs: d.localBill()})
		byproducts[id] = d.Technique.Bonus
	}
	for pass := 0; pass < len(catalogue); pass++ {
		changed := false
		for _, r := range catalogue {
			if f.material(r.Output).ID == "" {
				continue
			}
			cost := f.recipeCost(r)
			if cost == 0 {
				continue
			}
			// Price the inputs net of every saleable byproduct, including
			// perks a fresh company has not earned yet.
			if bonus := byproducts[r.ID]; bonus != "" {
				m := f.material(bonus)
				rebate := m.Value
				for _, market := range x.Markets {
					rebate = max(rebate, market.bid(m))
				}
				for _, y := range x.Works.Yards {
					if y.Demand == m.ID {
						rebate = max(rebate, y.Bid)
					}
				}
				cost -= rebate
			}
			if r.Output == "potion" {
				cost = (cost + 2) / 3
			}
			if cost <= 1 {
				return fmt.Errorf("arbitrage in %s", r.ID)
			}
			if cur := x.floors[r.Output]; cur == 0 || cost < cur {
				x.floors[r.Output] = cost
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for key, m := range x.Markets {
		for _, good := range f.economy.Materials {
			if cost := x.floors[good.ID]; cost > 0 && m.bid(good) >= cost {
				return fmt.Errorf("profitable vendor loop for %s at %s", good.ID, key)
			}
		}
	}
	seen := map[string]bool{}
	x.exports = map[string]commission{}
	for _, q := range x.Orders {
		market, ok := x.Markets[q.Merchant]
		if !ok || seen[q.ID] || q.ID == "" || q.Name == "" || q.Interval < 1 || q.Gold < 0 || q.Earn < 0 || q.Story && market.Region == "" {
			return fmt.Errorf("invalid charter %s", q.ID)
		}
		seen[q.ID] = true
		if q.Cost > 0 {
			if q.Count <= 0 || f.material(q.Returning).ID == "" || q.Gold != 0 || q.Earn != 0 {
				return fmt.Errorf("invalid barter %s", q.ID)
			}
			continue
		}
		if q.Cost != 0 || q.Level < 1 || !slices.Contains(f.economy.Professions, q.Profession) || len(q.Needs) == 0 || q.Earn == 0 {
			return fmt.Errorf("invalid commission %s", q.ID)
		}
		// Even without a specialization or counting seals, fulfilling an
		// order should beat selling its inputs at the same counter.
		direct := 0
		for k, n := range q.Needs {
			rate := market.bid(f.material(k))
			for _, y := range x.Works.Yards {
				if y.Merchant == q.Merchant && y.Demand == k {
					rate = max(rate, y.Bid)
				}
			}
			direct += rate * n
			if f.material(k).ID == "" || n < 1 {
				return fmt.Errorf("invalid order supply %s", k)
			}
			if len(q.Needs) == 1 && q.Level == x.SchoolLevel && slices.ContainsFunc(x.Materials, func(g fieldItem) bool { return g.ID == k }) {
				if x.exports[k].ID != "" {
					return fmt.Errorf("duplicate cargo order for %s", k)
				}
				x.exports[k] = q
			}
		}
		if q.Gold <= direct {
			return fmt.Errorf("order %s pays no premium over %dg direct sale", q.ID, direct)
		}
	}
	if err := f.checkCharters(); err != nil {
		return err
	}
	return f.checkWorks()
}
func (f *fieldSession) recipeCost(r fieldRecipe) int {
	total := 0
	for id, n := range r.Needs {
		price := f.economy.Exchange.floors[id]
		if price == 0 {
			return 0
		}
		total += n * price
	}
	return total
}
func (m marketRules) bid(g fieldItem) int {
	if p := m.Bid[g.ID]; p > 0 {
		return p
	}
	return g.Value
}
func (f *fieldSession) ask(m marketRules, id string) (int, bool) {
	if p := m.Ask[id]; p > 0 {
		return p, true
	}
	p, ok := f.economy.Vendor[id]
	return p, ok
}
func (f *fieldSession) artisanKey(name string) string {
	if f.Studies != nil {
		return "path:" + f.Lineup[f.Leader] + ":" + name
	}
	return "path:" + name
}

func (f *fieldSession) artisanPath(name string) int {
	if f.tradeLevel(name) < f.economy.Exchange.SchoolLevel {
		return 0
	}
	if path, ok := f.Marks[f.artisanKey(name)]; ok {
		return path
	}
	// Preserve an existing company choice until this hero retrains.
	return f.Marks["path:"+name]
}
func (f *fieldSession) chooseTrade(id string) {
	name, choice, _ := strings.Cut(id, ":")
	x := &f.economy.Exchange
	if !f.canSwap() || !slices.Contains(f.economy.Professions, name) || f.tradeLevel(name) < x.SchoolLevel {
		return
	}
	p := slices.Index([]string{"maker", "broker"}, choice) + 1
	current := f.artisanPath(name)
	if p < 1 || p == current {
		return
	}
	if current != 0 {
		if f.Gold < x.ChangeCost {
			f.Progress.Message = "Insufficient gold to retrain."
			return
		}
		f.Gold -= x.ChangeCost
	}
	key := f.artisanKey(name)
	f.questItem(key, p-f.Marks[key])
	f.Progress.Message = name + "  •  " + f.tradePathLabel(name)
}
func (f *fieldSession) tradePathLabel(name string) string {
	return []string{"Unchosen", "Maker", "Broker"}[min(2, max(0, f.artisanPath(name)))]
}
func (f *fieldSession) cargoYield(r fieldRecipe) int {
	if f.nineBake(r) {
		if station, _ := f.facilities(); station.ID == f.story("alden").Chronicle.Nine.Oven {
			return 2
		}
	}
	x := &f.economy.Exchange
	if r.Level != x.SchoolLevel || f.artisanPath(r.Profession) != 1 || !slices.ContainsFunc(x.Materials, func(m fieldItem) bool { return m.ID == r.Output }) {
		return 1
	}
	if f.tradeLevel(r.Profession) >= x.MasterLevel {
		return 3
	}
	return 2
}

func (f *fieldSession) cargoTip(r *fieldRecipe) {
	q, ok := f.economy.Exchange.exports[r.Output]
	if !ok {
		return
	}
	gold, seals := f.delivery(q)
	condition := ""
	if q.Story && !f.roadCleared(f.economy.Exchange.Markets[q.Merchant].Region) {
		condition = " Finish the local tale first."
	}
	r.Description = fmt.Sprintf("Trade → Orders at %s · %d for %dg and %d seals.%s %s", f.place(q.Merchant).Name, q.Needs[r.Output], gold, seals, condition, r.Description)
}

func (f *fieldSession) delivery(q commission) (int, int) {
	if f.artisanPath(q.Profession) == 2 {
		if f.tradeLevel(q.Profession) >= f.economy.Exchange.MasterLevel {
			return q.Gold * 2, q.Earn * 2
		}
		return q.Gold + q.Gold/2, q.Earn + 1
	}
	return q.Gold, q.Earn
}

func (f *fieldSession) orderQuote(q commission) orderCard {
	x := &f.economy.Exchange
	o := orderCard{ID: q.ID, Name: q.Name, Icon: f.economy.Icons[q.Profession], Description: q.Description}
	var needs []string
	missing := false
	direct := 0
	for id, n := range q.Needs {
		price := f.localBid(f.material(id), q.Merchant)
		direct += n * price
		if left, _ := f.cropDemand(id); left > 0 && n > left {
			direct -= (n - left) * (price - f.economy.Husbandry.Demand.Wholesale[id])
		}
		have := f.count(id)
		missing = missing || have < n
		needs = append(needs, fmt.Sprintf("%d / %d %s", have, n, f.material(id).Name))
	}
	slices.Sort(needs)
	if q.Cost > 0 {
		item := f.material(q.Returning)
		o.Icon = item.Icon
		o.Name = item.Name
		o.Reward = fmt.Sprintf("%d × %s", q.Count, item.Name)
		needs = append(needs, fmt.Sprintf("%d / %d guild seals", f.Marks["seals"], q.Cost))
	} else {
		gold, seals := f.delivery(q)
		o.Reward = fmt.Sprintf("%d gold · %d seal", gold, seals)
		if seals != 1 {
			o.Reward += "s"
		}
		if q.Level >= x.MasterLevel {
			f.offerCharter(q, &o)
			gold = o.Charter.Gold
		}
		o.Description = fmt.Sprintf("Sale %dg · Order %dg (+%dg)\n%s", direct, gold, gold-direct, o.Description)
		needs = append(needs, fmt.Sprintf("%s Lv %d · Requires Lv %d", q.Profession, f.tradeLevel(q.Profession), q.Level))
	}
	o.Description += "\n" + strings.Join(needs, "\n")
	switch {
	case f.Refill["order:"+q.ID] > f.Elapsed:
		o.Progress = fmt.Sprintf("Returns in %.0fs", math.Ceil(f.Refill["order:"+q.ID]-f.Elapsed))
	case q.Story && !f.roadCleared(x.Markets[q.Merchant].Region):
		o.Progress = "Finish the local tale"
	case f.tradeLevel(q.Profession) < q.Level:
		o.Progress = fmt.Sprintf("%s Lv %d required", q.Profession, q.Level)
	case f.Marks["seals"] < q.Cost:
		o.Progress = "Earn guild seals"
	case missing:
		o.Progress = "Gather supplies"
	default:
		o.Ready = true
		o.Progress = "Ready"
		if len(q.Needs) > 0 && o.Charter == nil {
			if token, warning := f.supplyRisk("", q.Needs); warning != "" {
				o.Progress = "Review supplies"
				o.Lot = &guildLot{
					Command: fmt.Sprintf("order:review:%s:%d:%d%s", q.ID, f.Gold, f.Marks["seals"], token),
					Label:   o.Name,
					Detail:  warning + "\n\nReward    " + o.Reward,
				}
			}
		}
	}
	return o
}
func (f *fieldSession) roadCleared(id string) bool {
	for _, r := range f.wild.Regions {
		if id == r.ID {
			return f.wildStep(r) == len(r.Steps)
		}
	}
	return false
}
func (f *fieldSession) marketBids(merchant string) string {
	x := &f.economy.Exchange
	ids := make(map[string]bool)
	for id := range x.Markets[merchant].Bid {
		ids[id] = true
	}
	for _, y := range x.Works.Yards {
		if y.Merchant == merchant && f.yardPairs(y) >= x.Works.LicensePairs {
			ids[y.Demand] = true
		}
	}
	var offers []string
	for id := range ids {
		g := f.material(id)
		offers = append(offers, fmt.Sprintf("%s %dg", g.Name, f.localBid(g, merchant)))
	}
	slices.Sort(offers)
	if len(offers) == 0 {
		return ""
	}
	return "Pays per item  ·  " + strings.Join(offers, "  ·  ")
}

func (f *fieldSession) exchangeFrame(v *fieldFrame, merchant string) {
	if merchant == "" {
		return
	}
	x := &f.economy.Exchange
	v.Market = f.place(merchant).Name
	for _, y := range x.Works.Yards {
		card := f.yardCard(y, merchant, v.Combat)
		tool := f.toolFrame(y, merchant, v.Combat)
		if merchant == y.Merchant {
			if f.yardPairs(y) >= x.Works.MasterPairs {
				for _, slot := range y.Patron.Slots {
					v.Orders = append(v.Orders, f.patronCard(y, slot, v.Combat))
				}
			}
			v.Works = append([]worksCard{card}, v.Works...)
			v.Tools = append([]toolCard{tool}, v.Tools...)
		} else {
			v.Works = append(v.Works, card)
			v.Tools = append(v.Tools, tool)
		}
	}
	if notes := x.Markets[merchant].Notes; notes != "" {
		v.Market += "  ·  " + notes
	}
	if bids := f.marketBids(merchant); bids != "" {
		v.Market += "\n" + bids
	}
	var bestOrder string
	bestGold := 0
	for _, q := range x.Orders {
		if q.Merchant != merchant {
			continue
		}
		card := f.orderQuote(q)
		if v.Combat {
			card.Lot = nil
			card.Ready = false
			card.Progress = "Leave combat"
		}
		v.Orders = append(v.Orders, card)
		if card.Ready && q.Cost == 0 {
			gold, _ := f.delivery(q)
			name := card.Name
			if card.Charter != nil {
				gold = card.Charter.Gold
				name += " (freight)"
			}
			if gold > bestGold {
				bestGold, bestOrder = gold, name
			}
		}
	}
	if bestGold > 0 {
		for i := range v.Tools {
			if v.Tools[i].shortfall > 0 {
				v.Tools[i].Description += fmt.Sprintf("\nOrders · %s · %d gold", bestOrder, bestGold)
			}
		}
	}
}
func (f *fieldSession) deliver(id, merchant string) {
	if strings.HasPrefix(id, "patron:") {
		f.patronPurchase(id, merchant)
		return
	}
	x := &f.economy.Exchange
	request := "order:" + id
	supply, confirming := strings.CutPrefix(id, "review:")
	if confirming {
		id, _, _ = strings.Cut(supply, ":")
	}
	token, reviewed := strings.CutPrefix(id, "charter:")
	if reviewed {
		id, _, _ = strings.Cut(token, ":")
	}
	for _, q := range x.Orders {
		if q.ID != id || q.Merchant != merchant {
			continue
		}
		card := f.orderQuote(q)
		if !card.Ready {
			f.Progress.Message = card.Progress
			return
		}
		if confirming || card.Lot != nil {
			if card.Lot == nil || card.Lot.Command != request {
				f.Progress.Message = "Review quest supplies before trading."
				return
			}
		}
		gold, seals := f.delivery(q)
		gear := card.Charter != nil
		if gear {
			gold = card.Charter.GearGold
		}
		if reviewed {
			if !gear {
				return
			}
			switch "order:charter:" + token {
			case card.Charter.Freight.Command:
				gold = card.Charter.Gold
				gear = false
			case card.Charter.Gear.Command:
			default:
				f.Progress.Message = "Offer changed. Review the charter."
				return
			}
		}
		for k, n := range q.Needs {
			f.take(k, n)
		}
		f.Gold += gold
		f.questItem("seals", seals-q.Cost)
		if q.Returning != "" {
			f.give(q.Returning, q.Count)
		}
		if q.Profession != "" {
			f.practice(q.Profession, 2)
		}
		f.Refill["order:"+id] = f.Elapsed + float64(q.Interval)
		f.Progress.Message = card.Name + " • " + card.Reward
		if card.Charter != nil {
			f.Progress.Message = fmt.Sprintf("%s • %d gold · %d seals", card.Name, gold, seals)
			if gear {
				owner := f.Lineup[f.Leader]
				piece := f.classPiece(f.hero(owner), q.Slot)
				f.Progress.Message += " • " + f.deliverCommission(owner, piece)
			}
		}
		f.tradeEvent("trade")
		return
	}
}

func (f *fieldSession) tradeView(name string, camp bool) profession {
	p := profession{Specialty: f.tradeSummary(name), Icon: f.economy.Icons[name], Name: name, Level: 1 + f.tradeXP(name)/5, XP: f.tradeXP(name) % 5}
	x := &f.economy.Exchange
	project := f.economy.Projects[name]
	if f.completedProject(project) {
		p.Specialty += "\n" + project.Recipe.Name + " · " + project.perk
	} else {
		p.Specialty += fmt.Sprintf("\nLv %d · Projects / %s", project.Recipe.Level, project.Recipe.Name)
	}
	if p.Level < x.SchoolLevel {
		p.Specialty += fmt.Sprintf("\nLv %d · Choose Maker or Broker at camp.", x.SchoolLevel)
		return p
	}
	p.Path = f.tradePathLabel(name)
	p.Choice = camp
	p.Specialty += fmt.Sprintf("\n%s · Maker doubles cargo. Broker adds 50%% gold and 1 seal per delivery.\nLv %d · Triple cargo or double payouts.\nFirst choice free. Retrain at camp for %d gold.", p.Path, x.MasterLevel, x.ChangeCost)
	return p
}
