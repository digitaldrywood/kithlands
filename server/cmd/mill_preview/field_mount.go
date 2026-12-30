package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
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

func (f *fieldSession) ridingClearance() {
	const turnRadius = 2.25
	const trim = .45
	for _, building := range f.world.Decor {
		wall := building.fieldRect
		if wall.W > 0 && wall.D > 0 {
			extra := max(0, building.Porch-trim)
			wall.W += 2 * (turnRadius + trim)
			wall.D += 2*(turnRadius+trim) + extra
			wall.Z += extra / 2
			f.rideWalls = append(f.rideWalls, wall)
		}
	}
}

func (f *fieldSession) travelMesh() navMesh {
	if f.rider == "" {
		return f.mesh
	}
	if f.rideMesh == nil {
		f.rideMesh = makeMesh(f.world.Areas, append(slices.Clone(f.world.Blocks), f.rideWalls...))
	}
	return f.rideMesh
}

func (f *fieldSession) ridingGround() bool {
	if f.Home != nil || f.Visiting != "" || f.Contract != nil || f.Rescue.Active || f.Replay != nil {
		return false
	}
	p := f.anchor()
	if f.onReedboat(p) {
		return false
	}
	return f.wild.Wilderness.inside(p) || slices.ContainsFunc(f.vale, func(area fieldRect) bool { return area.inside(p) })
}

func (f *fieldSession) mountObstructed(p point) bool {
	return slices.ContainsFunc(f.rideWalls, func(wall fieldRect) bool {
		return math.Abs(p.X-wall.X) < wall.W/2-1e-7 && math.Abs(p.Z-wall.Z) < wall.D/2-1e-7
	})
}

func (f *fieldSession) stableVendor(offer mountOffer, vendor string) string {
	if d := f.reins; d != nil && vendor == d.Post && f.done(d.Requires) && f.level() >= d.Level {
		return vendor
	}
	cargo := &f.secondToll.cargo
	if vendor != "" && vendor == cargo.Stable && f.done(cargo.Jobs[1].Quest.ID) {
		return vendor
	}
	return offer.Vendor
}

func (f *fieldSession) blockedAtStable(site fieldSite, p point) bool {
	return site.Kind == "merchant" && site.ID == f.stableVendor(f.economy.Mounts[f.Lineup[f.Leader]], site.ID) && f.mountObstructed(p)
}

func (f *fieldSession) stableArrival(site fieldSite, stop point) point {
	nearest, distance := site.point, math.Inf(1)
	for i := range 8 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		at := site.add(point{cos, sin}.mul(conversationDistance))
		if gap := at.dist(stop); gap < distance && !f.mountObstructed(at) && f.mesh.clear(site.point, at) {
			nearest, distance = at, gap
		}
	}
	return nearest
}

func (f *fieldSession) mountCard(vendor string, combat bool) *mountCard {
	id := f.Lineup[f.Leader]
	m, ok := f.economy.Mounts[id]
	if !ok {
		return nil
	}
	m.Vendor = f.stableVendor(m, vendor)
	card := &mountCard{mountOffer: m, Hero: id, VendorName: f.place(m.Vendor).Name, AtVendor: vendor == m.Vendor, Owned: f.Marks["mount:"+id] > 0, Riding: f.rider == id}
	blocked := ""
	switch {
	case f.Afterlife != nil || f.Progress.HP[f.Leader] <= 0:
		blocked = "Recover before riding."
	case combat || f.engaging != "":
		blocked = "Leave combat first."
	case f.gathering != "" || f.channeling(f.Leader):
		blocked = "Finish your action first."
	case f.nightRolling():
		blocked = f.secondToll.coal.Night.Busy
	case f.onReedboat(f.anchor()):
		blocked = f.secondToll.basin.Boat.Ride
	case !f.ridingGround():
		blocked = "Ride in the Vale or wilderness."
	}
	card.BuyBlocked, card.RideBlocked = blocked, blocked
	if card.Owned {
		if blocked == "" && !card.Riding && f.mountObstructed(f.anchor()) {
			card.RideBlocked = "Move away from the building to mount."
		}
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

func (f *fieldSession) mountedVisit(site fieldSite) bool {
	switch site.Kind {
	case "npc":
		return true
	case "wild":
		return f.questHosts()[site.ID] != ""
	case "toll":
		if strings.HasPrefix(site.ID, yardPrefix) {
			i, n := f.hoistJob(site.ID)
			if h, _ := f.cageHealer(i, n); h >= 0 {
				return false
			}
		}
		return strings.HasPrefix(site.ID, shoalPrefix) || strings.HasPrefix(site.ID, coalPrefix)
	}
	return false
}

func (f *fieldSession) mountedAction(action string) bool {
	verb, _, hasArgument := strings.Cut(action, ":")
	if !hasArgument {
		return action == ""
	}
	switch verb {
	case "use", "approach-loot", "loot", "talk", "quest":
		return true
	case "reply":
		if f.meeting.host != "" {
			return true
		}
		if f.detourHost != "" && strings.HasPrefix(action, "reply:toll:"+f.detourHost+":") {
			card := f.tollCard()
			return card != nil && slices.ContainsFunc(card.Replies, func(a answer) bool {
				return action == "reply:"+a.ID && (a.readOnly || a.ID == "toll:"+f.detourHost+":leave")
			})
		}
	}
	return false
}

func (f *fieldSession) purchaseMount(card *mountCard) {
	f.Gold -= card.Cost
	f.questItem("mount:"+card.Hero, 1)
	f.Progress.Message = "Purchased " + card.Name + "."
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
			f.purchaseMount(card)
			return
		case "ride:" + card.Hero:
			if card.RideBlocked != "" {
				f.Progress.Message = card.RideBlocked
				return
			}
			f.rider = card.Hero
			f.resumeMarch()
			f.Progress.Message = "Riding " + card.Name + "."
			return
		}
	}
	f.Progress.Message = "That mount is unavailable."
}
