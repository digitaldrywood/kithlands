package main

import (
	"fmt"
	"slices"
)

type mountOffer struct {
	Model  string  `json:"model"`
	Name   string  `json:"name"`
	Cost   int     `json:"cost"`
	Level  int     `json:"level"`
	Vendor string  `json:"vendor"`
	Speed  float64 `json:"speed"`
}

type mountCard struct {
	mountOffer
	Hero        string `json:"hero"`
	VendorName  string `json:"vendor_name"`
	AtVendor    bool   `json:"at_vendor"`
	Owned       bool   `json:"owned"`
	Riding      bool   `json:"riding"`
	BuyBlocked  string `json:"buy_blocked"`
	RideBlocked string `json:"ride_blocked"`
}

func (f *fieldSession) checkMounts() error {
	for id, m := range f.economy.Mounts {
		if id == "" || f.hero(id).ID != id || m.Model == "" || m.Name == "" || m.Cost < 1 || m.Level < 1 || m.Level > len(f.rules.Levels) || m.Speed <= 1 || f.place(m.Vendor).Kind != "merchant" {
			return fmt.Errorf("invalid mount for %q", id)
		}
	}
	return nil
}

func (f *fieldSession) ridingGround() bool {
	if f.Home != nil || f.Visiting != "" || f.Contract != nil || f.Rescue.Active || f.Replay != nil {
		return false
	}
	p := f.anchor()
	return f.wild.Wilderness.inside(p) || slices.ContainsFunc(f.vale, func(area fieldRect) bool { return area.inside(p) })
}

func (f *fieldSession) mountCard(vendor string, combat bool) *mountCard {
	id := f.Lineup[f.Leader]
	m, ok := f.economy.Mounts[id]
	if !ok {
		return nil
	}
	card := &mountCard{mountOffer: m, Hero: id, VendorName: f.place(m.Vendor).Name, AtVendor: vendor == m.Vendor, Owned: f.Marks["mount:"+id] > 0, Riding: f.rider == id}
	blocked := ""
	switch {
	case f.Afterlife != nil || f.Progress.HP[f.Leader] <= 0:
		blocked = "Recover before riding."
	case combat || f.engaging != "":
		blocked = "Leave combat first."
	case f.gathering != "" || f.channeling(f.Leader):
		blocked = "Finish your action first."
	case !f.ridingGround():
		blocked = "Ride in the Vale or wilderness."
	}
	card.BuyBlocked, card.RideBlocked = blocked, blocked
	if card.Owned {
		card.BuyBlocked = "Already owned."
		return card
	}
	card.RideBlocked = "Buy at " + card.VendorName + "."
	if blocked != "" {
		return card
	}
	switch {
	case !f.completedOrigin(id):
		card.BuyBlocked = "Finish your origin first."
	case f.level() < m.Level:
		card.BuyBlocked = fmt.Sprintf("Requires company level %d.", m.Level)
	case !card.AtVendor:
		card.BuyBlocked = "Visit " + card.VendorName + "."
	case f.Gold < m.Cost:
		card.BuyBlocked = fmt.Sprintf("Need %d more gold.", m.Cost-f.Gold)
	}
	return card
}

func (f *fieldSession) mountAction(request string) {
	if request == "off" {
		f.rider = ""
		f.Progress.Message = "Dismounted."
		return
	}
	_, vendor := f.facilities()
	card := f.mountCard(vendor, slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.Chasing }))
	if card != nil {
		switch request {
		case "buy:" + card.Hero:
			if card.BuyBlocked != "" {
				f.Progress.Message = card.BuyBlocked
				return
			}
			f.Gold -= card.Cost
			f.questItem("mount:"+card.Hero, 1)
			f.Progress.Message = "Purchased " + card.Name + "."
			return
		case "ride:" + card.Hero:
			if card.RideBlocked != "" {
				f.Progress.Message = card.RideBlocked
				return
			}
			f.rider = card.Hero
			f.Progress.Message = "Riding " + card.Name + "."
			return
		}
	}
	f.Progress.Message = "That mount is unavailable."
}
