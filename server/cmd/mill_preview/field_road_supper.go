package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	roadSupper = "road_supper"
	supperLot  = "road_supper:lot"
)

type supperTerms struct {
	Food, Drink, Trade                                                   string
	Cost, Skill, Portions, Recover, Threshold                            int
	Name, Pack, Price, Kitchen, Short, Ready, Serve, Wait, Later, Served string
}

func (s supperTerms) check(f *fieldSession) error {
	if s.Food != "ration" || s.Drink != "water" || s.Trade != "Cooking" || s.Cost <= 0 || s.Skill < 1 || s.Portions < 1 || s.Threshold <= 0 || s.Recover <= 0 || s.Threshold+s.Recover > 100 || s.Recover*3 >= min(f.rules.Supplies[s.Food].Percent*s.Portions, f.rules.Supplies[s.Drink].Percent) || slices.Contains([]string{s.Name, s.Pack, s.Price, s.Kitchen, s.Short, s.Ready, s.Serve, s.Wait, s.Later, s.Served}, "") {
		return fmt.Errorf("invalid field supper")
	}
	return nil
}

func (f *fieldSession) upperKitchen() bool {
	return len(f.rules.Levels) >= 20 && f.activeLevel() >= f.rules.RoadRecovery.Level && f.done("salt_wages")
}

func (f *fieldSession) supperOrder() (string, string, int) {
	s := f.secondToll.dive.Supper
	cost := s.Cost
	price := fmt.Sprintf(s.Price, s.Cost, s.Skill)
	if f.secondarySkill(s.Trade) >= s.Skill {
		cost = 0
		price = fmt.Sprintf(s.Kitchen, s.Skill)
	}
	return fmt.Sprintf("buy:supper:%d:%s:%d:%d:%d:%d", f.Marks[supperLot], f.Lineup[f.Leader], f.count(s.Food), f.count(s.Drink), cost, f.Gold), fmt.Sprintf(s.Pack, s.Portions, price, s.Recover), cost
}

func (f *fieldSession) packSupper(site, verb string) {
	if !f.upperKitchen() || f.Marks[roadSupper] != 0 || f.inBattle() || f.departed() || !f.near(f.place(site)) {
		return
	}
	action, _, cost := f.supperOrder()
	if verb != action {
		return
	}
	s := f.secondToll.dive.Supper
	if f.Gold < cost || f.count(s.Food) < s.Portions || f.count(s.Drink) < 1 {
		f.Progress.Message = fmt.Sprintf(s.Short, s.Portions, cost)
		return
	}
	if _, warning := f.supplyRisk("", map[string]int{s.Food: s.Portions, s.Drink: 1}); warning != "" {
		f.Progress.Message = warning
		return
	}
	f.take(s.Food, s.Portions)
	f.take(s.Drink, 1)
	f.Gold -= cost
	f.questItem(supperLot, 1)
	f.questItem(roadSupper, 1)
	f.Progress.Message = fmt.Sprintf(s.Ready, cost, s.Threshold)
}

func (f *fieldSession) supperTicket() string {
	return fmt.Sprintf("%s:%d:%s", roadSupper, f.Marks[supperLot], strings.Join(f.Lineup[:f.Progress.Size], ":"))
}

func (f *fieldSession) roadSupperCard(v *fieldFrame) {
	if f.Marks[roadSupper] != 1 || !f.upperKitchen() {
		return
	}
	s := f.secondToll.dive.Supper
	desc := fmt.Sprintf(s.Serve, s.Threshold, s.Recover)
	v.Inventory = append(v.Inventory, fieldItem{ID: roadSupper, Serve: "serve:" + f.supperTicket(), Name: s.Name, Description: desc, Icon: f.economy.Icons[s.Trade], Rarity: "rare", Quantity: 1})
}

func (f *fieldSession) shareSupper(ticket string) {
	if !f.upperKitchen() || f.Marks[roadSupper] != 1 || f.supperTicket() != ticket {
		return
	}
	s := f.secondToll.dive.Supper
	if !f.onUpperRoad() || f.inBattle() || f.departed() || f.supply.Cast != "" || f.engaging != "" {
		f.Progress.Message = s.Later
		return
	}
	hungry := false
	for i := range f.Progress.Size {
		hp := f.Progress.HP[i]
		if hp > 0 && (hp*100 <= s.Threshold*f.member(f.Progress, i).MaxHP || f.Mana[i] <= float64(s.Threshold)) {
			hungry = true
			break
		}
	}
	if !hungry {
		f.Progress.Message = fmt.Sprintf(s.Wait, s.Threshold)
		return
	}
	health, mana := 0, 0.
	for i := range f.Progress.Size {
		hp, mp := f.Progress.HP[i], f.Mana[i]
		if hp <= 0 {
			continue
		}
		if maximum := f.member(f.Progress, i).MaxHP; hp < maximum {
			f.restoreHealth(i, i, (maximum*s.Recover+50)/100, true, "")
			health += f.Progress.HP[i] - hp
		}
		f.Mana[i] = min(fieldMaxMana, mp+float64(s.Recover))
		mana += f.Mana[i] - mp
	}
	delete(f.Marks, roadSupper)
	f.Progress.Message = fmt.Sprintf(s.Served, health, mana)
	f.dirty = true
}
