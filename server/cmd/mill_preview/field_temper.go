package main

import "fmt"

const temperRoute = "salt_temper"

func (f *fieldSession) canTrackPan() bool {
	return f.Initiate == "" && f.homelandID() == "" && f.Contract == nil && f.activeLevel() >= f.secondToll.mint.Order.Level && (f.mintOrderOpen() || f.mintRecutOpen() || f.mintStampOpen())
}

func (f *fieldSession) temperFrame(v *fieldFrame) {
	if !f.canTrackPan() {
		return
	}
	d := &f.secondToll.mint
	g, order := d.TemperGuide, &d.Order
	pan := f.place(order.Site)
	entry := journalEntry{
		ID: temperRoute, Name: g.Name, Level: order.Level, Icon: "ore", Offer: true,
		Region: d.Mint.Name, Objective: g.Task, Reward: g.Reward,
		Action: "use:" + pan.ID, Label: pan.Name,
	}
	if f.mintOrderOpen() {
		entry.Description = fmt.Sprintf("%s  %dg + 1 %s.", g.Lead, order.Price, f.material(order.Item).Name)
	} else {
		r := order.Recut
		entry.Level = r.Level
		entry.Name = r.Name
		entry.Reward = r.Terms
		weapon := f.mintOriginal()
		if id := f.wearer(*weapon); id != "" {
			entry.Objective = f.hero(id).Name + " · " + g.Task
		}
		if f.mintStampOpen() {
			entry.Description = g.Stamp
			entry.Reward = g.Mark
		} else {
			price, trade := f.recutPrice()
			if trade == "" {
				trade = "Commission"
			}
			entry.Description = fmt.Sprintf("%s %s %s · %dg", g.Refit, r.Missing, trade, price)
		}
	}
	for i := range v.Quests {
		q := &v.Quests[i]
		if (q.ID == "coal_orr" || q.ID == "shoal_master") && !q.Done && q.AlternateQuest == nil {
			q.AlternateQuest = &fieldOption{ID: temperRoute, Label: entry.Name}
		}
	}
	v.Quests = append(v.Quests, entry)
}
