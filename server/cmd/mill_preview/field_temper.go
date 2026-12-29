package main

import "fmt"

const temperRoute = "salt_temper"

func (f *fieldSession) canTrackPan() bool {
	return f.Initiate == "" && f.homelandID() == "" && f.Contract == nil && f.mintOrderOpen() && f.activeLevel() >= f.secondToll.mint.Order.Level
}

func (f *fieldSession) temperFrame(v *fieldFrame) {
	if !f.canTrackPan() {
		return
	}
	d := &f.secondToll.mint
	g, order := d.TemperGuide, &d.Order
	pan := f.place(order.Site)
	v.Quests = append(v.Quests, journalEntry{
		ID: temperRoute, Name: g.Name, Level: order.Level, Icon: "ore", Offer: true,
		Region: d.Mint.Name, Description: g.Lead, Objective: g.Task, Reward: g.Reward,
		Progress: fmt.Sprintf("%d/%dg · %s %d/1", f.Gold, order.Price, f.material(order.Item).Name, f.count(order.Item)),
		Action:   "use:" + pan.ID, Label: pan.Name,
	})
}
