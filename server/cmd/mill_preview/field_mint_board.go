package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	mintParcel  = "mint:parcel"
	craneParcel = 1
	grateParcel = 2
	spentParcel = 3
)

type mintBoard struct {
	Stock, PackNote, StockReady                                 string
	Parcel, Letter, Empty                                       string
	Ship, Sent, Use                                             [2]string
	Ask, Title, Cage, Back, Choice, Pack, Order, Recut, Missing string
	Coast, Ash, Harbour, Cart, Reef, Kiln, Learned              string
	TrackCoast, TrackAsh, TrackingCoast, TrackingAsh, Yard      string
	Guard, Grate                                                [2]string
	page                                                        string
}

func (d mintBoard) check() error {
	if slices.Contains(d.Ship[:], "") || slices.Contains(d.Sent[:], "") || slices.Contains(d.Use[:], "") || slices.Contains([]string{d.Stock, d.PackNote, d.StockReady, d.Parcel, d.Letter, d.Empty, d.Ask, d.Title, d.Cage, d.Back, d.Choice, d.Missing, d.Coast, d.Ash, d.Harbour, d.Cart, d.TrackCoast, d.TrackAsh, d.TrackingCoast, d.TrackingAsh, d.Yard, d.Reef, d.Kiln}, "") || slices.Contains(d.Guard[:], "") || slices.Contains(d.Grate[:], "") || strings.Count(d.Pack, "%d") != 3 || strings.Count(d.Pack, "%s") != 2 || strings.Count(d.Order, "%d") != 1 || strings.Count(d.Order, "%s") != 1 || strings.Count(d.Recut, "%d") != 1 || strings.Count(d.Learned, "%s") != 1 {
		return fmt.Errorf("invalid Mint route notices")
	}
	return nil
}

func (f *fieldSession) canCompareRoads(site string) bool {
	return (site == mintReturn || site == mintLift && f.mintAccess()) && len(f.rules.Levels) >= 20 && f.activeLevel() >= 15 && f.done("salt_wages") && f.mintFork() && !f.done("coal_wind") && f.Marks["accepted:coal_wind"] == 0
}

func (f *fieldSession) hasMintWeapon() bool {
	return slices.ContainsFunc(f.Equipment, func(g fieldItem) bool { return g.ID == mintWeaponID })
}

func (f *fieldSession) mintRoadCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint.Board
	grate := &f.secondToll.coal.Choir.Grate
	bait := f.secondToll.shoals.Canvas.Item
	c.Quest = d.Title
	switch d.page {
	case "compare:stock":
		c.Quest, c.Question, c.Clue = d.Stock, fmt.Sprintf("%d gold", f.Gold), d.StockReady
		if f.Marks[mintParcel] == 0 {
			c.Clue = d.PackNote
		}
		f.addProvisionBundles(f.detourHost, c, add)
		add("compare", d.Ask)
		return c
	case "compare:parcel":
		c.Question, c.Clue = d.Parcel, d.Letter
		switch delivery := f.Marks[mintParcel]; delivery {
		case craneParcel, grateParcel:
			c.Clue = d.Sent[delivery-1]
		case 0:
			claims := f.ingredientClaims()
			ration, iron := f.count(bait) > claims.needed(bait), f.count(grate.Item) > claims.needed(grate.Item)
			if ration {
				add("send:crane", d.Ship[0])
			}
			if iron {
				add("send:grate", d.Ship[1])
			}
			if !ration && !iron {
				c.Clue = d.Empty
			}
		}
		add("compare", d.Ask)
	case "compare:coast":
		c.Quest, c.Question, c.Clue = d.Coast, d.Harbour, d.Reef
		approach := d.Guard[0]
		if f.Marks[mintParcel] == craneParcel {
			approach = d.Sent[0]
		} else if f.spareBait() {
			approach = d.Guard[1]
		}
		c.Clue += "\n" + approach
		add("compare:track:coast", d.TrackCoast)
		add("compare:ash", d.Ash)
	case "compare:ash":
		c.Quest, c.Question, c.Clue = d.Ash, d.Cart, d.Kiln
		approach := d.Grate[0]
		if f.Marks[mintParcel] == grateParcel {
			approach = d.Sent[1]
		} else if a, _, hint := grate.tool(f); a.ID != "" {
			approach = fmt.Sprintf(d.Learned, f.hero(f.Lineup[f.Leader]).Name)
		} else if hint != "" {
			approach = hint
		} else if f.count(grate.Item) > f.ingredientClaims().needed(grate.Item) {
			approach = d.Grate[1]
		}
		c.Clue += "\n" + approach
		add("compare:track:ash", d.TrackAsh)
		add("compare:coast", d.Coast)
	default:
		claims := f.ingredientClaims()
		free := func(id string) int { return max(0, f.count(id)-claims.needed(id)) }
		c.Question = fmt.Sprintf(d.Pack, f.Gold, f.material(bait).Name, free(bait), f.material(grate.Item).Name, free(grate.Item))
		c.Clue = d.Choice + "\n"
		order := &f.secondToll.mint.Order
		if f.mintOrderOpen() {
			c.Clue += fmt.Sprintf(d.Order, order.Price, f.material(order.Item).Name) + " "
		}
		if f.mintOrderOpen() || f.hasMintWeapon() {
			price, _ := f.recutPrice()
			c.Clue += fmt.Sprintf(d.Recut, price)
		} else {
			c.Clue += d.Missing
		}
		add("compare:coast", d.Coast)
		add("compare:ash", d.Ash)
		if f.Marks[mintParcel] != spentParcel {
			add("compare:parcel", d.Parcel)
		}
		add("compare:stock", d.Stock)
	}
	add("compare:back", d.Back)
	return c
}
