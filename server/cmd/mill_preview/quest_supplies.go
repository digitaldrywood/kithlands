package main

import "fmt"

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
