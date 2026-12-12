package main

import (
	"fmt"
	"slices"
	"strings"
)

type itemAffix struct {
	Name, Material string
	gearStats
}
type reworkRules struct {
	Gold, Level int
	Ink         string
}
type affixChoice struct {
	Name    string `json:"name"`
	Stats   string `json:"stats"`
	Price   string `json:"price"`
	Blocked string `json:"blocked,omitempty"`
	Token   string `json:"token"`
}

func (f *fieldSession) checkRework() error {
	e := &f.economy
	if e.Rework.Gold <= 0 || e.Rework.Level < 1 || f.material(e.Rework.Ink).ID == "" || len(e.Affixes) < 2 {
		return fmt.Errorf("invalid affix workshop")
	}
	seen := map[string]bool{}
	for _, a := range e.Affixes {
		if a.Name == "" || strings.Contains(a.Name, ":") || seen[a.Name] || f.material(a.Material).ID == "" || a.Material == e.Rework.Ink || a.Power < 0 || a.Armor < 0 || a.Mana < 0 || a.label() == "" {
			return fmt.Errorf("invalid affix %q", a.Name)
		}
		seen[a.Name] = true
	}
	return nil
}

// One list per snapshot. No prices or spending authority on stored items.
func (f *fieldSession) reworkChoices(station string, combat bool) []affixChoice {
	e := &f.economy
	r := e.Rework
	out := make([]affixChoice, 0, len(e.Affixes))
	for _, a := range e.Affixes {
		cell := affixChoice{
			Name: a.Name, Stats: a.label(),
			Price: fmt.Sprintf("%dg · 1 %s · 1 %s", r.Gold, f.material(r.Ink).Name, f.material(a.Material).Name),
			Token: fmt.Sprintf("%s:%s:%d:%s:%s", a.Name, station, r.Gold, r.Ink, a.Material),
		}
		switch {
		case combat:
			cell.Blocked = "Leave combat first."
		case !slices.Contains(e.Artifice.Stations, station):
			cell.Blocked = "Visit a workbench or forge."
		case f.tradeLevel(e.Artificer) < r.Level:
			cell.Blocked = fmt.Sprintf("Requires %s level %d.", e.Artificer, r.Level)
		case f.Gold < r.Gold:
			cell.Blocked = "Not enough gold."
		case f.count(r.Ink) < 1:
			cell.Blocked = "Craft " + f.material(r.Ink).Name + " at a workbench."
		case f.count(a.Material) < 1:
			cell.Blocked = "Need " + f.material(a.Material).Name + "."
		}
		out = append(out, cell)
	}
	return out
}

func (f *fieldSession) reworkGear(order, station string) {
	f.Progress.Message = "Gear or terms changed. Review the rework."
	id, quote, _ := strings.Cut(order, ":")
	e := &f.economy
	for i, g := range f.Equipment {
		if g.ID != id {
			continue
		}
		prev := slices.IndexFunc(e.Affixes, func(a itemAffix) bool { return a.Name == g.Affix })
		suffix := " of the " + g.Affix
		if prev < 0 || !strings.HasSuffix(g.Name, suffix) {
			return
		}
		old := e.Affixes[prev]
		if g.Power < old.Power || g.Armor < old.Armor || g.Mana < old.Mana {
			return
		}
		for j, choice := range f.reworkChoices(station, false) {
			if j == prev || quote != fmt.Sprintf("%s:%d:%s", old.Name, g.Reworks, choice.Token) {
				continue
			}
			if choice.Blocked != "" {
				f.Progress.Message = choice.Blocked
				return
			}
			next := e.Affixes[j]
			f.take(e.Rework.Ink, 1)
			f.take(next.Material, 1)
			f.Gold -= e.Rework.Gold
			g.Name = strings.TrimSuffix(g.Name, suffix) + " of the " + next.Name
			g.Affix = next.Name
			g.Power += next.Power - old.Power
			g.Armor += next.Armor - old.Armor
			g.Mana += next.Mana - old.Mana
			g.Reworks++
			f.Equipment[i] = g
			f.dirty = true
			f.practice(e.Artificer, 2)
			f.craftEvent(e.Artificer)
			f.Progress.Message = fmt.Sprintf("Reworked %s · %s", g.Name, next.label())
			return
		}
		return
	}
}
