package main

import (
	"fmt"
	"slices"
)

// Wood-bearing sites share their visible specimen and respawn clock with
// the first harvest. Purchases, beds and quest rewards cannot duplicate it.
type woodlotRules struct {
	Trade string
	Yield string
}

func (f *fieldSession) checkWoodlot() error {
	w := f.economy.Woodlot
	s := f.economy.Specialties[w.Trade]
	if s.Rare == "" || f.material(w.Yield).ID == "" || slices.Contains(s.Sources, w.Yield) {
		return fmt.Errorf("invalid woodlot trade or yield")
	}
	for _, id := range s.Sources {
		found := false
		for _, n := range f.economy.Nodes {
			if n.Item == id && n.Profession != w.Trade {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("woodlot %s has no harvest site", id)
		}
	}
	return nil
}

func (f *fieldSession) woodSource(id string) bool {
	w := f.economy.Woodlot
	return id != "" && slices.Contains(f.economy.Specialties[w.Trade].Sources, id)
}

func (f *fieldSession) timberYield() int {
	name := f.economy.Woodlot.Trade
	return 1 + min(2, f.tradeLevel(name)/3) + f.harvestBonus(name)
}

func (f *fieldSession) canLog(id string) bool {
	return f.woodSource(id) && f.hasProfession(f.economy.Woodlot.Trade)
}

func (f *fieldSession) gatheringHelper(id, trade string) *tradeHelper {
	if trade == "" {
		return nil
	}
	helper := f.tradeHelper(trade, nil)
	node := f.economy.Nodes[id]
	if !f.woodSource(node.Item) {
		return helper
	}
	if helper == nil {
		helper = f.tradeHelper(f.economy.Woodlot.Trade, nil)
	}
	if helper != nil {
		probe := *f
		probe.Leader = slices.Index(f.Lineup[:f.Progress.Size], helper.Hero)
		helper.Harvest = probe.woodlandHarvest(id)
	}
	return helper
}

func (f *fieldSession) woodlandHarvest(id string) string {
	node := f.economy.Nodes[id]
	if !f.woodSource(node.Item) {
		return ""
	}
	timber := ""
	if f.canLog(node.Item) {
		timber = fmt.Sprintf("%s ×%d", f.material(f.economy.Woodlot.Yield).Name, f.timberYield())
	}
	if !f.hasProfession(node.Profession) {
		return timber
	}
	crop := fmt.Sprintf("%s ×%d", f.material(node.Item).Name, f.nodeYield(node.Profession, node.Item))
	if timber != "" {
		return crop + "\n" + timber
	}
	return crop
}

func (f *fieldSession) gatherTimber(id string) {
	if !f.canLog(id) {
		return
	}
	w := f.economy.Woodlot
	n := f.timberYield()
	f.give(w.Yield, n)
	xp := f.practice(w.Trade, 1)
	if f.Progress.Message != "" {
		f.Progress.Message += " • "
	}
	f.Progress.Message += fmt.Sprintf("+%d %s • %s +%d", n, f.material(w.Yield).Name, w.Trade, xp)
	f.discover(w.Trade, id)
	f.crookBonus(id)
}
