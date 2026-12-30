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
	Guild                                                       rescueGuild
	Roster, Join, Finish, Change                                string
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
	if !d.Guild.valid() || d.Roster == "" || strings.Count(d.Change, "%s") != 3 || strings.Count(d.Join, "%s") != 1 || strings.Count(d.Finish, "%s") != 1 {
		return fmt.Errorf("invalid Mint roster directions")
	}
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

func (f *fieldSession) mintCrewOptions() []recruitOption {
	roster := slices.Clone(f.heroes)
	for i, h := range roster {
		roster[i] = f.hero(h.ID)
		roster[i].Active = slices.Contains(f.Lineup[:f.Progress.Size], h.ID)
		roster[i].Available = f.unlocked(h.ID)
		roster[i].Checkpoint = f.storyCheckpoint(h.ID)
	}
	picks := f.recruitOptions(roster)
	for role, slot := range f.heroes[:3] {
		if f.roleIndex(role) >= 0 || slices.ContainsFunc(picks, func(p recruitOption) bool { return p.Role == slot.Role }) {
			continue
		}
		var alt recruitOption
		for _, h := range roster {
			if h.Active || slices.ContainsFunc(picks, func(p recruitOption) bool { return p.Hero == h.ID }) {
				continue
			}
			for _, class := range h.Classes {
				if class.Role == slot.Role {
					alt = recruitOption{Hero: h.ID, Role: class.Role, Class: class.ID}
					break
				}
			}
			if alt.Hero == h.ID && h.Available {
				break
			}
		}
		if alt.Hero != "" {
			picks = append(picks, alt)
		}
	}
	return picks
}

func (f *fieldSession) mintCrewNotice() string {
	if f.Progress.Size >= 3 {
		return ""
	}
	d := &f.secondToll.mint.Board
	var ready, stories []string
	for _, pick := range f.mintCrewOptions() {
		hero := f.hero(pick.Hero)
		label := fmt.Sprintf("%s (%s)", hero.Name, hero.Role)
		if pick.Class != hero.ClassID {
			label = fmt.Sprintf(d.Change, hero.Name, f.specialize(hero, pick.Class).Title, pick.Role)
		}
		if f.unlocked(hero.ID) {
			ready = append(ready, label)
		} else {
			stories = append(stories, label)
		}
	}
	var lines []string
	if len(ready) > 0 {
		lines = append(lines, fmt.Sprintf(d.Join, strings.Join(ready, ", ")))
	}
	if len(stories) > 0 {
		lines = append(lines, fmt.Sprintf(d.Finish, strings.Join(stories, ", ")))
	}
	if len(lines) == 0 {
		return ""
	}
	return "\n" + d.Roster + "\n" + strings.Join(lines, "\n")
}

func (f *fieldSession) mintRoadCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint.Board
	grate := &f.secondToll.coal.Choir.Grate
	bait := f.secondToll.shoals.Canvas.Item
	c.Quest = d.Title
	switch d.page {
	case "compare:guild":
		f.guildCard(c, add)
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
		} else if f.Marks[rescueBillet] != 0 {
			approach = d.Guild.CraneHint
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
		} else if f.Marks[rescueBillet] != 0 {
			approach = d.Guild.WedgeHint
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
		} else if f.Marks[rescueBillet] != 0 {
			c.Clue += d.Guild.Receipt
		} else {
			c.Clue += d.Missing
		}
		add("compare:coast", d.Coast)
		add("compare:ash", d.Ash)
		if f.mintOrderOpen() {
			add("compare:guild", fmt.Sprintf(d.Guild.Offer, order.Price))
		}
		if f.Marks[mintParcel] != spentParcel && f.Marks[rescueBillet] == 0 {
			add("compare:parcel", d.Parcel)
		}
		add("compare:stock", d.Stock)
	}
	if d.page == "compare:coast" || d.page == "compare:ash" {
		c.Clue += f.mintCrewNotice()
	}
	add("compare:back", d.Back)
	return c
}
