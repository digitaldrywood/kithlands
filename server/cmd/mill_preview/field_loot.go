package main

import (
	"fmt"
	"math"
	"math/rand/v2"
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
	return f.Progress.HP[f.Leader] > 0 && f.canLootFrom(f.anchor(), p)
}

func (f *fieldSession) canLootFrom(at, pile point) bool {
	return at.dist(pile) <= 2.5 && f.mesh.clear(at, pile)
}

func (f *fieldSession) neededLoot(items []fieldItem, book []questDef) map[string]string {
	var needed map[string]string
	for _, item := range items {
		for _, q := range book {
			if item.Source == evidenceSource && item.Delivery == q.ID && q.Evidence != nil && !f.done(q.ID) {
				if needed == nil {
					needed = map[string]string{}
				}
				needed[item.ID] = q.Name
				break
			}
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
			if f.routeDrop(*step, item) {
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
					kit := kits[m.Role]
					var counts map[string]int
					if kit != nil {
						counts = kit.counts
					}
					f.describeStats(m.GearDetails, m, counts)
					f.compareGear(&m, kit)
					if m.Change != nil {
						m.LootWearer = f.hero(f.wearer(m)).Name
						if kit != nil {
							m.LootReplaces = f.fitted(kit.worn[m.Slot]).Name
						}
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
	if id != "" {
		f.Progress.Message += " • Loot the body"
	} else {
		f.Progress.Message += " • No loot"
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
	p.ID = f.nextLootID()
	if p.Items == nil {
		p.Items = []fieldItem{}
	}
	f.Drops = append(f.Drops, p)
	return p.ID
}

func (f *fieldSession) collect(p *lootPile, what string) []string {
	var findings, receipt []string
	if (what == "all" || what == "gold") && p.Gold > 0 {
		f.rider = ""
		receipt = append(receipt, fmt.Sprintf("+%d gold", p.Gold))
		f.Gold += p.Gold
		p.Gold = 0
		f.dirty = true
	}
	var delivery string
	var deliveryLine int
	keep := p.Items[:0]
	for _, m := range p.Items {
		if what != "all" && m.ID != what {
			keep = append(keep, m)
			continue
		}
		f.rider = ""
		name := f.fitted(m).Name
		if name == "" {
			name = m.ID
		}
		if m.Quantity > 1 {
			name += fmt.Sprintf(" ×%d", m.Quantity)
		}
		if m.Source == evidenceSource && m.Delivery != "" && !f.done(m.Delivery) && m.Description != "" {
			findings = append(findings, name, m.Description)
		} else {
			receipt = append(receipt, name)
		}
		if h := f.economy.Hunts.Homelands[f.Visiting]; h != nil && p.Name == h.Name && m.ID == h.Claim && f.Hunting[h.ID] == 0 {
			delete(f.Marks, "track:"+h.ID)
		}
		if m.Delivery != "" {
			if m.Source == evidenceSource && !f.done(m.Delivery) {
				f.questItem("picked:"+m.Delivery+":"+m.Source, 1)
			} else if m.Source != "" {
				f.collectSource(m.Delivery, m.Source)
			} else if !f.done(m.Delivery) {
				f.questItem("delivery:"+m.Delivery, m.Quantity)
				delivery = m.Delivery
				deliveryLine = len(receipt) - 1
			}
		} else if strings.HasPrefix(m.ID, "gear-") {
			f.storeGear(m)
			f.lootGear = m.ID
		} else {
			f.give(m.ID, m.Quantity)
			if m.Source != "" {
				f.recordRouteSupply(m.ID, m.Source)
			}
		}
		f.dirty = true
	}
	clear(p.Items[len(keep):])
	p.Items = keep
	if delivery != "" {
		for _, q := range f.memories {
			if q.ID == delivery {
				receipt[deliveryLine] += fmt.Sprintf(" %d/%d", min(f.deliveryCount(q), q.Goal), q.Goal)
				f.resumeSupplyHunt(q)
				break
			}
		}
	}
	if strings.HasPrefix(f.Pinned, "hunt_") && !f.canPinQuarry(f.Pinned) {
		f.Pinned = ""
	}
	f.unlinkEmptyLoot(p)
	if len(findings) > 0 {
		return append(findings, receipt...)
	}
	return receipt
}

func (f *fieldSession) bringGuardianLoot(d storyDef) {
	if f.Marks["settled:"+d.ID] != standWatch {
		return
	}
	guardian := d.stepID(sentinel)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != guardian || e.HP != 0 || e.LootID == "" {
			continue
		}
		id := e.LootID
		e.LootID = ""
		for j := range f.Drops {
			p := &f.Drops[j]
			if p.ID == id && !p.ContractDrop && (p.Gold > 0 || len(p.Items) > 0) {
				p.point = f.campPouchPosition()
				f.campPouch = "Open " + d.Chronicle.Guard + "’s pouch at camp"
				f.Progress.Message = f.campPouch + "  •  " + f.Progress.Message
				return
			}
		}
		break
	}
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

func (f *fieldSession) takeLoot(request string) []string {
	id, what, _ := strings.Cut(request, ":")
	for i := range f.Drops {
		p := &f.Drops[i]
		if p.ID != id {
			continue
		}
		if !f.inReach(p.point) {
			f.Progress.Message = "Move closer to loot."
			return nil
		}
		lines := f.collect(p, what)
		if len(lines) == 0 {
			return nil
		}
		f.events = append(f.events, fieldEvent{
			Kind: "pickup", Actor: strconv.Itoa(f.Leader), Target: id, X: p.X, Z: p.Z,
		})
		receipt := strings.Join(lines, " • ")
		if p.Name != "" && (what == "all" || what == "gold") {
			f.Progress.Message = "Looted " + p.Name + " • " + receipt
		} else {
			f.Progress.Message = "Picked up " + receipt
		}
		if p.Gold == 0 && len(p.Items) == 0 {
			f.Drops = slices.Delete(f.Drops, i, i+1)
		}
		return lines
	}
	return nil
}

func (f *fieldSession) approachLoot(id string) {
	for _, p := range f.Drops {
		if p.ID == id && f.anchor().dist(p.point) <= lootSight {
			f.pending, f.engaging = "", ""
			f.lootWalk = &lootPile{ID: p.ID, point: p.point}
			f.path = f.travelMesh().route(f.anchor(), p.point)
			if f.rider != "" && (len(f.path) == 0 || !f.canLootFrom(f.path[len(f.path)-1], p.point)) {
				f.rider = ""
				f.path = f.mesh.route(f.anchor(), p.point)
			}
			return
		}
	}
}

func (f *fieldSession) rollCookingCut(e *foeState, p *lootPile) {
	if p.Gold == 0 || f.elite(e) {
		return
	}
	cut := f.economy.Drops.CookingCuts[e.Kind]
	if e.Name != f.rules.Foes[e.Kind].Name {
		i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == e.ID && p.Kind == e.Kind && p.Name == e.Name && p.Cut != nil })
		if i < 0 {
			return
		}
		cut = *f.world.Patrols[i].Cut
	}
	if cut.Percent == 0 {
		return
	}
	rng := rand.New(rand.NewPCG(uint64(f.Seed)^0x63757473, uint64(f.Progress.Wins)))
	if rng.IntN(100) < cut.Percent {
		p.Items = append(p.Items, f.lootMaterial(cut.Item, 1))
	}
}

func (f *fieldSession) lootMaterial(id string, n int) fieldItem {
	m := f.material(id)
	m.Quantity = n
	return m
}
