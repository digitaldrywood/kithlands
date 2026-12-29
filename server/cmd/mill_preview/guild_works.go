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

// A cooperative has one production line. Each rank requires both kinds of
// work. The tally and its next opening use the ordinary save's Marks/Refill.
type worksBook struct {
	PracticeSeconds                        int
	Licensed, Master                       yardTerms
	LotSize                                int
	LicensePairs, MasterPairs, Freight, XP int
	Yards                                  []guildYard
	rates                                  map[string]rate
}
type guildYard struct {
	Tool                                guildTool
	Patron                              patronRules
	Merchant, Name, Story, Icon, Demand string
	Gold, Bid, Interval                 int
	Build                               map[string]int
	Process, Export                     yardJob
}
type yardJob struct {
	Profession, Output, Extra string
	Level, Gold               int
	Needs                     map[string]int
}
type rate struct {
	Ask, Bid      int
	Seller, Buyer string
}
type worksCard struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Icon        string      `json:"icon"`
	Progress    string      `json:"progress"`
	Description string      `json:"description"`
	Ready       bool        `json:"ready"`
	Options     []yardOffer `json:"options"`
}
type yardOffer struct {
	Verb    string    `json:"verb"`
	Command string    `json:"command"`
	Cost    string    `json:"cost"`
	Payout  string    `json:"payout"`
	Blocked string    `json:"blocked,omitempty"`
	Lot     *guildLot `json:"lot,omitempty"`
}

func (f *fieldSession) readWorks(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_works.json"))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, &f.economy.Exchange.Works)
}
func (f *fieldSession) checkWorks() error {
	x := &f.economy.Exchange
	w := &x.Works
	if w.LotSize < 2 || w.LotSize > 20 || w.LicensePairs < 1 || w.MasterPairs <= w.LicensePairs || w.Freight < 1 || w.XP < 1 || len(w.Yards) == 0 {
		return fmt.Errorf("invalid guild works progression")
	}
	// Never accept goods bought entirely at vendors as the sole input to
	// repeatable offers. Each shift must consume something gathered or grown.
	seen := map[string]bool{}
	outputs := map[string]bool{}
	for _, y := range w.Yards {
		outputs[y.Process.Output] = true
		outputs[y.Process.Extra] = true
	}
	for _, y := range w.Yards {
		m, ok := x.Markets[y.Merchant]
		if !ok || seen[y.Merchant] || y.Name == "" || y.Icon == "" || y.Story == "" || y.Gold < 1 || y.Interval < 1 || len(y.Build) == 0 || y.Process.Gold != 0 || y.Export.Gold < 1 || y.Export.Output != "" || y.Export.Extra != "" || y.Export.Profession == y.Process.Profession {
			return fmt.Errorf("invalid cooperative %s", y.Merchant)
		}
		seen[y.Merchant] = true
		g := f.material(y.Demand)
		if g.ID == "" || y.Process.Output == y.Process.Extra || x.floors[y.Demand] > 0 || outputs[y.Demand] || y.Bid <= m.bid(g) || f.material(y.Process.Output).ID == "" || f.material(y.Process.Extra).ID == "" {
			return fmt.Errorf("invalid market upgrade %s", y.Merchant)
		}
		for k, n := range y.Build {
			if n < 1 || f.material(k).ID == "" {
				return fmt.Errorf("invalid opening cost %s", k)
			}
		}
		for _, job := range []yardJob{y.Process, y.Export} {
			field := false
			for k, n := range job.Needs {
				if n < 1 || f.material(k).ID == "" {
					return fmt.Errorf("invalid batch supply %s", k)
				}
				if x.floors[k] == 0 && !outputs[k] {
					field = true
				}
			}
			if !field || job.Level < 1 || !slices.Contains(f.economy.Professions, job.Profession) {
				return fmt.Errorf("invalid shift %s at %s", job.Profession, y.Merchant)
			}
		}
	}
	// Stable tie breaking matters here: inventory is hashed for changed frames.
	w.rates = map[string]rate{}
	keys := make([]string, 0, len(x.Markets))
	for k := range x.Markets {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		m := x.Markets[k]
		for _, g := range f.economy.Materials {
			r := w.rates[g.ID]
			if p := m.bid(g); p > r.Bid {
				r.Bid, r.Buyer = p, f.place(k).Name
			}
			if p, ok := f.ask(m, g.ID); ok && (p < r.Ask || r.Ask == 0) {
				r.Ask, r.Seller = p, f.place(k).Name
			}
			w.rates[g.ID] = r
		}
	}
	if err := f.checkTools(); err != nil {
		return err
	}
	return f.checkPatron()
}
func (f *fieldSession) cropDemand(id string) (int, int) {
	d := &f.economy.Husbandry.Demand
	if d.Wholesale[id] == 0 {
		return -1, 0
	}
	return f.refillStock("demand:"+id, d.Units, d.Seconds)
}

func (f *fieldSession) recordSale(id string, n int) {
	if left, _ := f.cropDemand(id); left > 0 {
		key := "demand:" + id
		f.Refill[key] = max(f.Elapsed, f.Refill[key]) + float64(n*f.economy.Husbandry.Demand.Seconds)
	}
}

func (f *fieldSession) cropSaleCommand(g fieldItem, merchant string) string {
	if f.economy.Husbandry.Demand.Wholesale[g.ID] == 0 {
		return ""
	}
	return fmt.Sprintf("sell:%s:%s:%d:%d", g.ID, merchant, f.count(g.ID), f.localBid(g, merchant))
}

func (f *fieldSession) localBid(g fieldItem, merchant string) int {
	if merchant != "" {
		if left, _ := f.cropDemand(g.ID); left == 0 {
			return f.economy.Husbandry.Demand.Wholesale[g.ID]
		}
	}
	x := &f.economy.Exchange
	for _, y := range x.Works.Yards {
		if y.Merchant == merchant && y.Demand == g.ID && f.yardPairs(y) >= x.Works.LicensePairs {
			return y.Bid
		}
	}
	return x.Markets[merchant].bid(g)
}
func (f *fieldSession) cropTip(id string) string {
	left, wait := f.cropDemand(id)
	d := &f.economy.Husbandry.Demand
	if left == 0 {
		return fmt.Sprintf("All markets pay %dg for surplus. One full bid in %ds.", d.Wholesale[id], wait)
	}
	return fmt.Sprintf("All markets · %d left at full price, then %dg each. +1 every %ds.", left, d.Wholesale[id], d.Seconds)
}

func (f *fieldSession) priceTip(g fieldItem, buy bool) string {
	x := &f.economy.Exchange
	r := x.Works.rates[g.ID]
	var tip string
	if buy {
		if r.Ask > 0 && r.Ask < g.Value {
			tip = fmt.Sprintf("Save %d gold each at %s · %d gold", g.Value-r.Ask, r.Seller, r.Ask)
		}
		for _, s := range f.economy.Seeds {
			if s.Stock == g.ID && f.economy.Husbandry.Demand.Wholesale[s.ID] > 0 {
				if tip != "" {
					tip += "\n"
				}
				return tip + s.Name + " · " + f.cropTip(s.ID)
			}
		}
		return tip
	}
	if left, _ := f.cropDemand(g.ID); left >= 0 {
		tip = f.cropTip(g.ID)
		if left == 0 {
			return tip
		}
	}
	for _, y := range x.Works.Yards {
		if y.Demand == g.ID && y.Bid > r.Bid && f.yardPairs(y) >= x.Works.LicensePairs {
			r.Bid, r.Buyer = y.Bid, f.place(y.Merchant).Name
		}
	}
	if r.Bid > g.Value {
		if tip != "" {
			tip += "\n"
		}
		tip += fmt.Sprintf("%s pays %d gold · +%d per item", r.Buyer, r.Bid, r.Bid-g.Value)
	}
	return tip
}
func (y guildYard) key() string { return "works:" + y.Merchant }
func (f *fieldSession) yardPairs(y guildYard) int {
	return min(f.Marks[y.key()+":process"], f.Marks[y.key()+":export"])
}

type yardBill struct {
	yardOffer
	needs       map[string]int
	goods       map[string]int
	gold, seals int
	job         yardJob
}

func (f *fieldSession) quoteYard(y guildYard, merchant, action string) yardBill {
	w := &f.economy.Exchange.Works
	key := y.key()
	epoch := f.Marks[key]
	pairs := f.yardPairs(y)
	remote := y.Merchant != merchant
	b := yardBill{goods: map[string]int{}}
	b.Command = fmt.Sprintf("works:%s:%s:%s:%d", merchant, y.Merchant, action, epoch)
	if epoch == 0 {
		b.Verb = fmt.Sprintf("Open · %d gold", y.Gold)
		b.needs = y.Build
		b.gold = -y.Gold
		b.Payout = "Both lines open"
	} else {
		if remote {
			b.seals -= w.Freight
		}
		if action == "process" {
			b.job = y.Process
			b.Verb = "Process"
			qty := 1
			if f.artisanPath(b.job.Profession) == 1 {
				qty++
			}
			b.goods[b.job.Output] = qty
			b.goods[b.job.Extra] = 1
			if pairs >= w.MasterPairs {
				b.goods[b.job.Extra]++
			}
			b.Payout = fmt.Sprintf("%d × %s · %d × %s", qty, f.material(b.job.Output).Name, b.goods[b.job.Extra], f.material(b.job.Extra).Name)
		} else {
			b.job = y.Export
			b.Verb = "Export"
			b.gold = b.job.Gold + b.job.Gold*f.yardTerms(y).BonusPercent/100
			if f.artisanPath(b.job.Profession) == 2 {
				b.gold += b.job.Gold / 2
			}
			reward := 1
			if pairs >= w.MasterPairs {
				reward++
			}
			b.seals += reward
			b.Payout = fmt.Sprintf("%d gold · %d guild seal", b.gold, reward)
			if reward != 1 {
				b.Payout += "s"
			}
		}
		b.needs = b.job.Needs
	}
	var parts []string
	missing := false
	for k, n := range b.needs {
		have := f.count(k)
		if have < n {
			missing = true
		}
		parts = append(parts, fmt.Sprintf("%d/%d %s", have, n, f.material(k).Name))
	}
	slices.Sort(parts)
	b.Cost = strings.Join(parts, " · ")
	if epoch > 0 {
		b.Cost = fmt.Sprintf("%s Lv %d\n%s", b.job.Profession, b.job.Level, b.Cost)
	}
	switch {
	case remote && pairs < w.LicensePairs:
		b.Blocked = "Visit " + f.place(y.Merchant).Name
	case f.Refill[key] > f.Elapsed:
		b.Blocked = fmt.Sprintf("Wait %.0fs", math.Ceil(f.Refill[key]-f.Elapsed))
		if f.Marks[y.toolMark()] > 0 {
			b.Blocked = "Tools · " + b.Blocked
		}
	case remote && f.Marks["seals"] < w.Freight:
		b.Blocked = "Need freight seals"
	case f.Gold+b.gold < 0:
		b.Blocked = "Need gold"
	case b.job.Level > f.tradeLevel(b.job.Profession):
		b.Blocked = "Train " + b.job.Profession
	case missing:
		b.Blocked = "Need supplies"
	default:
		if token, warning := f.supplyRisk("", b.needs); warning != "" {
			if remote {
				warning += fmt.Sprintf("\nFreight    Guild seals ×%d", w.Freight)
			}
			b.Lot = &guildLot{
				Command: fmt.Sprintf("%s%s:%d:%d:%d", b.Command, token, b.gold, b.seals, b.goods[b.job.Output]),
				Label:   b.Verb + " · " + y.Name,
				Detail:  warning + "\n\n" + b.Cost + "\n" + b.Payout,
			}
		}
	}
	return b
}
func (f *fieldSession) yardCard(y guildYard, merchant string, combat bool) worksCard {
	w := &f.economy.Exchange.Works
	key := y.key()
	pairs := f.yardPairs(y)
	card := worksCard{ID: key, Name: y.Name, Icon: y.Icon}
	var ops []string
	if f.Marks[key] == 0 {
		card.Progress = "Unbuilt · " + f.place(y.Merchant).Name
		card.Description = fmt.Sprintf("%s\n%s processes %s. %s earns gold and seals.", y.Story, y.Process.Profession, f.material(y.Process.Output).Name, y.Export.Profession)
		ops = []string{"open"}
	} else {
		card.Progress = fmt.Sprintf("%d processed · %d exported", f.Marks[key+":process"], f.Marks[key+":export"])
		card.Description = fmt.Sprintf("%s · Shift every %ds", f.place(y.Merchant).Name, f.shiftTime(y))
		ops = []string{"process", "export"}
	}
	if pairs < w.LicensePairs {
		card.Description += fmt.Sprintf("\n%d of each unlocks freight and %dg for %s.", w.LicensePairs, y.Bid, f.material(y.Demand).Name)
	} else {
		if merchant != y.Merchant {
			card.Description += fmt.Sprintf("\nFreight costs %d seal per shift · %d held", w.Freight, f.Marks["seals"])
		}
		if pairs < w.MasterPairs {
			card.Description += fmt.Sprintf("\n%d of each unlocks +1 %s or +1 seal.", w.MasterPairs, f.material(y.Process.Extra).Name)
		} else {
			card.Description += "\nMaster · Commission gear under Orders"
		}
	}
	for _, op := range ops {
		b := f.quoteYard(y, merchant, op)
		if combat {
			b.Blocked = "Leave combat"
			b.Lot = nil
		}
		card.Options = append(card.Options, b.yardOffer)
		card.Ready = card.Ready || b.Blocked == ""
	}
	return card
}
func (f *fieldSession) runWorks(id, merchant string) {
	action, _, _ := strings.Cut(id, ":review:")
	for _, y := range f.economy.Exchange.Works.Yards {
		actions := []string{"open"}
		key := y.key()
		if f.Marks[key] > 0 {
			actions = []string{"process", "export"}
		}
		for _, act := range actions {
			b := f.quoteYard(y, merchant, act)
			if b.Command != "works:"+action {
				continue
			}
			if b.Blocked != "" {
				f.Progress.Message = b.Blocked
				return
			}
			command := b.Command
			if b.Lot != nil {
				command = b.Lot.Command
			}
			if command != "works:"+id {
				f.Progress.Message = "Review quest supplies before starting this shift."
				return
			}
			for k, n := range b.needs {
				f.take(k, n)
			}
			for k, n := range b.goods {
				f.give(k, n)
			}
			f.Gold += b.gold
			if b.seals != 0 {
				f.questItem("seals", b.seals)
			}
			if act != "open" {
				f.practice(b.job.Profession, f.economy.Exchange.Works.XP)
				f.clearDials(y)
				f.Refill[key] = f.Elapsed + float64(f.shiftTime(y))
				f.questItem(key+":"+act, 1)
			}
			f.questItem(key, 1)
			f.Progress.Message = y.Name + " · " + b.Payout
			f.tradeEvent("trade")
			return
		}
	}
	f.Progress.Message = "The cooperative has a new quote."
}
