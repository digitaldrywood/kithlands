package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const lootSight = 36

// Persist the actual rolls. Opening a pile never consumes another gear roll.
type lootPile struct {
	point
	ContractDrop bool        `json:"contract_drop,omitempty"`
	HuntLevel    int         `json:"hunt_level,omitempty"`
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Gold         int         `json:"gold"`
	Items        []fieldItem `json:"items"`
}

type lootView struct {
	lootPile
	Near       bool              `json:"near"`
	QuestItems map[string]string `json:"quest_items,omitempty"`
}

func (f *fieldSession) inReach(p point) bool {
	return f.Progress.HP[f.Leader] > 0 && f.anchor().dist(p) <= 2.5 && f.mesh.clear(f.anchor(), p)
}

func (f *fieldSession) neededLoot(items []fieldItem, book []questDef) map[string]string {
	var needed map[string]string
	for _, item := range items {
		for _, q := range book {
			if q.Item == "" || q.Item != item.ID {
				continue
			}
			if item.Delivery != "" && item.Delivery != q.ID || item.Delivery == "" && len(q.Sources) > 0 {
				continue
			}
			if f.hostStatus(q) != "active" || f.deliveryCount(q) >= q.Goal {
				continue
			}
			if needed == nil {
				needed = map[string]string{}
			}
			needed[item.ID] = q.Name
			if f.Pinned == q.ID {
				break
			}
		}
	}
	for _, r := range f.wild.Regions {
		step := f.missingSupply(r)
		if step == nil || needed[step.Item] != "" && f.Pinned != r.ID {
			continue
		}
		for _, item := range items {
			if item.ID == step.Item && item.Delivery == "" {
				if needed == nil {
					needed = map[string]string{}
				}
				needed[item.ID] = r.Title
				break
			}
		}
	}
	return needed
}

func (f *fieldSession) nearbyLoot(kits map[string]*gearLoadout) []lootView {
	out := []lootView{}
	var book []questDef
	for _, p := range f.Drops {
		if f.anchor().dist(p.point) <= lootSight {
			// Keep the saved template untouched. Use the same class form and
			// displayed ratings as inventory, including after a party change.
			near := f.inReach(p.point)
			items := make([]fieldItem, len(p.Items))
			for i, m := range p.Items {
				// Only an openable pile needs comparison data. Reuse the
				// satchel's active loadouts without quoting workshop services.
				if near && m.Slot != "" {
					m.GearDetails = &GearDetails{}
					m.Attributes, m.AttributeHint = m.attributeInfo()
					f.compareGear(&m, kits[m.Role])
					if m.Change != nil {
						m.LootWearer = f.hero(f.wearer(m)).Name
					}
				}
				items[i] = f.fitted(m).ratedView()
			}
			p.Items = items
			view := lootView{lootPile: p, Near: near}
			if !f.HideObjective && len(items) > 0 {
				if book == nil {
					book = f.openBook()
				}
				view.QuestItems = f.neededLoot(items, book)
			}
			out = append(out, view)
		}
	}
	return out
}

// Describe the actual outcome, including elite drops from contracts.
func (f *fieldSession) enemyDrop(p lootPile) string {
	id := f.drop(p)
	switch {
	case id != "" && f.AutoLoot:
		f.Progress.Message += " • Approach to loot [Y]"
	case id != "":
		f.Progress.Message += " • Loot [Y]"
	case p.Gold > 0:
		f.Progress.Message += fmt.Sprintf(" • +%d gold", p.Gold)
	}
	return id
}

func (f *fieldSession) nextLootID() string {
	if f.LootSerial < math.MaxInt {
		f.LootSerial++
		return "drop-" + strconv.Itoa(f.LootSerial)
	}
	used := make(map[string]bool, len(f.Drops))
	for _, pile := range f.Drops {
		used[pile.ID] = true
	}
	for serial := 1; ; serial++ {
		id := "drop-" + strconv.Itoa(serial)
		if !used[id] {
			return id
		}
	}
}

// Only a persistent, nonempty pile can keep its fallen actor on screen.
func (f *fieldSession) drop(p lootPile) string {
	if p.Gold == 0 && len(p.Items) == 0 {
		return ""
	}
	f.dirty = true
	if f.AutoLoot && f.inReach(p.point) {
		f.collect(&p, "all")
		return ""
	}
	p.ID = f.nextLootID()
	if p.Items == nil {
		p.Items = []fieldItem{}
	}
	f.Drops = append(f.Drops, p)
	return p.ID
}

func (f *fieldSession) collect(p *lootPile, what string) {
	if (what == "all" || what == "gold") && p.Gold > 0 {
		f.rider = ""
		f.Gold += p.Gold
		p.Gold = 0
		f.dirty = true
	}
	keep := p.Items[:0]
	for _, m := range p.Items {
		if what != "all" && m.ID != what {
			keep = append(keep, m)
			continue
		}
		f.rider = ""
		if h := f.economy.Hunts.Homelands[f.Visiting]; h != nil && p.Name == h.Name && m.ID == h.Claim && f.Hunting[h.ID] == 0 {
			delete(f.Marks, "track:"+h.ID)
		}
		if m.Delivery != "" {
			if m.Source != "" {
				f.collectSource(m.Delivery, m.Source)
			} else if !f.done(m.Delivery) {
				f.questItem("delivery:"+m.Delivery, m.Quantity)
			}
		} else if strings.HasPrefix(m.ID, "gear-") {
			f.storeGear(m)
		} else {
			f.give(m.ID, m.Quantity)
		}
		f.dirty = true
	}
	clear(p.Items[len(keep):])
	p.Items = keep
	if strings.HasPrefix(f.Pinned, "hunt_") && !f.canPinQuarry(f.Pinned) {
		f.Pinned = ""
	}
	f.unlinkEmptyLoot(p)
}

func (f *fieldSession) unlinkEmptyLoot(p *lootPile) {
	if p.ID != "" && p.Gold == 0 && len(p.Items) == 0 {
		// Contracts temporarily replace patrols. A pickup must not let a
		// restored patrol point at a pile that has already been emptied.
		clearLootLink(f.Foes, p.ID)
		if f.Contract != nil {
			clearLootLink(f.Contract.Backup[:], p.ID)
		}
	}
}

func clearLootLink(foes []foeState, id string) {
	for i := range foes {
		if foes[i].LootID == id {
			foes[i].LootID = ""
		}
	}
}

func (f *fieldSession) takeLoot(request string) {
	id, what, _ := strings.Cut(request, ":")
	for i := range f.Drops {
		p := &f.Drops[i]
		if p.ID != id {
			continue
		}
		if !f.inReach(p.point) {
			f.Progress.Message = "Move closer to loot."
			return
		}
		if what == "all" || (what == "gold" && p.Gold > 0) {
			f.Progress.Message = "Looted " + p.Name
			if p.Gold > 0 {
				f.Progress.Message += fmt.Sprintf(" • +%d gold", p.Gold)
			}
		} else {
			for _, m := range p.Items {
				if m.ID == what {
					f.Progress.Message = "Picked up " + m.Name
					break
				}
			}
		}
		f.collect(p, what)
		if p.Gold == 0 && len(p.Items) == 0 {
			f.Drops = slices.Delete(f.Drops, i, i+1)
		}
		return
	}
}

func (f *fieldSession) sweepLoot() {
	if !f.AutoLoot || len(f.Drops) == 0 {
		return
	}
	keep := f.Drops[:0]
	for _, p := range f.Drops {
		if f.inReach(p.point) {
			f.collect(&p, "all")
		} else {
			keep = append(keep, p)
		}
	}
	clear(f.Drops[len(keep):])
	f.Drops = keep
}

func (f *fieldSession) approachLoot(id string) {
	for _, p := range f.Drops {
		if p.ID == id && f.anchor().dist(p.point) <= lootSight {
			f.pending, f.engaging = "", ""
			f.path = f.mesh.route(f.anchor(), p.point)
			return
		}
	}
}

func (f *fieldSession) lootMaterial(id string, n int) fieldItem {
	m := f.material(id)
	m.Quantity = n
	return m
}
