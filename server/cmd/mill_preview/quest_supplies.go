package main

import (
	"fmt"
	"math"
	"slices"
)

func (f *fieldSession) canRecoverSupply(q questDef) bool {
	return !f.hasProfession(f.economy.Nodes[q.To].Profession) || q.Companion != "" && f.Refill[q.To] > f.Elapsed
}

func (f *fieldSession) recoveryDirections(q questDef) questDef {
	if !f.canRecoverSupply(q) {
		return q
	}
	area := f.place(q.SearchArea)
	if q.Companion != "" && f.hostStatus(q) == "active" && area.dist(f.anchor()) <= 12 {
		var next *foeState
		for i := range f.Foes {
			e := &f.Foes[i]
			if !slices.Contains(q.Salvage, e.ID) {
				continue
			}
			if e.HP > 0 {
				next = nil
				break
			}
			if e.Respawn > 0 && (next == nil || e.Respawn < next.Respawn) {
				next = e
			}
		}
		if next != nil {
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

func (f *fieldSession) fieldSupply(q questDef) questDef {
	if q.Investigate == "" || f.hostStatus(q) != "active" || f.deliveryCount(q) >= q.Goal {
		return q
	}
	site := f.place(q.To)
	if f.economy.Plots[q.To] == q.Item {
		if bed := f.Beds[q.To]; bed.ID != "" && bed.ID != q.Item {
			q.Objective = "Plant " + f.material(q.Item).Name + " after harvesting " + f.seed(bed.ID).Name
		} else {
			q.Objective = f.bedLabel(q.To) + " · " + site.Name
		}
		return q
	}
	node, ok := f.economy.Nodes[q.To]
	if !ok || !f.hasProfession(node.Profession) {
		return q
	}
	verb := "Gather"
	switch site.Kind {
	case "fish":
		verb = "Catch"
	case "mine":
		verb = "Mine"
	}
	q.Objective = fmt.Sprintf("%s %s ×%d", verb, f.material(q.Item).Name, q.Goal-f.deliveryCount(q))
	if f.Refill[q.To] > f.Elapsed && site.dist(f.anchor()) <= 12 {
		wait := fmt.Sprintf("%s in %ds", site.Name, int(math.Ceil(f.Refill[q.To]-f.Elapsed)))
		q.Objective = wait
		q.Description = wait + ". " + q.Description
	}
	return q
}

func (f *fieldSession) supplyDirections(q questDef) questDef {
	if q.Companion == "" || q.Item == "" || len(q.Salvage) > 0 || f.done(q.ID) {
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
	q.To = shop.ID
	q.Description += " " + q.Objective + ". Gathering requires " + node.Profession + "."
	q.Objective = fmt.Sprintf("Buy %s ×%d at %s for %d gold", f.material(q.Item).Name, need, shop.Name, price*need)
	return q
}
