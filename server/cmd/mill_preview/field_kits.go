package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Both finishes use the same permanent base. The unselected finish can
// be learned later, but a company can carry only one workshop at a time.
type kitDesign struct {
	Name            string
	Parts, Finishes []kitPart
}
type kitPart struct {
	ID, Name, Profession, Station, Effect, Benefit string
	Level, Gold, Power, Master, Bonus              int
	Needs                                          map[string]int
}
type kitLedger struct {
	Made     map[string]bool `json:"made,omitempty"`
	Active   string          `json:"active,omitempty"`
	Revision int             `json:"revision,omitempty"`
}
type kitCard struct {
	Lot     *guildLot      `json:"lot,omitempty"`
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Icon    string         `json:"icon"`
	Caption string         `json:"caption"`
	Trail   string         `json:"trail"`
	Perk    string         `json:"perk"`
	Task    string         `json:"task"`
	Needs   map[string]int `json:"needs,omitempty"`
	Action  string         `json:"action"`
	Command string         `json:"command,omitempty"`
	Reason  string         `json:"reason,omitempty"`
}

func (f *fieldSession) readKits(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_kits.json"))
	if err != nil {
		return err
	}
	e := &f.economy
	if err = json.Unmarshal(data, &e.Workshops); err != nil {
		return err
	}
	e.Fittings = map[string]kitPart{}
	ids := map[string]bool{}
	for _, group := range e.Workshops {
		if group.Name == "" || len(group.Parts) < 1 || len(group.Finishes) < 2 {
			return fmt.Errorf("invalid portable workshop %q", group.Name)
		}
		for i, p := range slices.Concat(group.Parts, group.Finishes) {
			if p.ID == "" || strings.Contains(p.ID, ":") || ids[p.ID] || p.Name == "" || !slices.Contains(e.Professions, p.Profession) || e.Stations[p.Station] == "" || len(p.Needs) == 0 || p.Level < 1 || p.Gold < 1 {
				return fmt.Errorf("invalid workshop part %q", p.ID)
			}
			ids[p.ID] = true
			for id, n := range p.Needs {
				if n < 1 || f.material(id).ID == "" {
					return fmt.Errorf("invalid material %q in %s", id, p.ID)
				}
			}
			if i < len(group.Parts) {
				if p.Effect != "" {
					return fmt.Errorf("premature effect in %q", p.ID)
				}
				continue
			}
			if p.Master <= p.Level || p.Power <= 0 || p.Bonus <= 0 || p.Benefit == "" || !slices.Contains([]string{"salvage", "quality", "duration", "infusion", "specimen", "crop"}, p.Effect) {
				return fmt.Errorf("invalid workshop effect %q", p.ID)
			}
			e.Fittings[p.ID] = p
		}
	}
	if len(e.Fittings) == 0 {
		return fmt.Errorf("no portable workshops")
	}
	return nil
}

func (f *fieldSession) validKits(s kitLedger) bool {
	found := 0
	for _, group := range f.economy.Workshops {
		open := true
		for _, p := range group.Parts {
			if s.Made[p.ID] {
				if !open {
					return false
				}
				found++
			} else {
				open = false
			}
		}
		for _, p := range group.Finishes {
			if s.Made[p.ID] {
				if !open {
					return false
				}
				found++
			}
		}
	}
	return len(s.Made) == found && s.Revision >= found && s.Revision < 1<<30 && (s.Active == "" || s.Made[s.Active] && f.economy.Fittings[s.Active].ID != "")
}
func (f *fieldSession) kitPower(p kitPart) int {
	if f.tradeLevel(p.Profession) >= p.Master {
		return p.Power + p.Bonus
	}
	return p.Power
}
func (f *fieldSession) kitBonus(effect string) int {
	if f.Portable.Active == "" {
		return 0
	}
	p := f.economy.Fittings[f.Portable.Active]
	if p.Effect != effect {
		return 0
	}
	return f.kitPower(p)
}

func (f *fieldSession) kitNext(g kitDesign, finish kitPart) (kitPart, int) {
	for i, p := range g.Parts {
		if !f.Portable.Made[p.ID] {
			return p, i
		}
	}
	if !f.Portable.Made[finish.ID] {
		return finish, len(g.Parts)
	}
	return kitPart{}, len(g.Parts) + 1
}

func (f *fieldSession) kitOffer(g kitDesign, finish kitPart, station fieldSite, camp, combat bool) kitCard {
	p, step := f.kitNext(g, finish)
	active := f.Portable.Active
	c := kitCard{ID: finish.ID, Name: finish.Name, Icon: f.economy.Icons[finish.Profession]}
	c.Caption = fmt.Sprintf("%s  ·  %d/%d", g.Name, step, len(g.Parts)+1)
	c.Perk = fmt.Sprintf("+%d %s", f.kitPower(finish), finish.Benefit)
	if f.tradeLevel(finish.Profession) < finish.Master {
		c.Perk += fmt.Sprintf("  %s Lv %d gives +%d.", finish.Profession, finish.Master, finish.Power+finish.Bonus)
	}
	labels := make([]string, 0, len(g.Parts)+1)
	for _, stage := range g.Parts {
		labels = append(labels, fmt.Sprintf("%s %d", stage.Profession, stage.Level))
	}
	c.Trail = strings.Join(labels, " / ") + fmt.Sprintf(" / %s %d", finish.Profession, finish.Level)
	cmd := "workkit:" + finish.ID + ":" + strconv.Itoa(f.Portable.Revision) + ":"
	if p.ID == "" {
		c.Action = "Pack kit"
		c.Task = "Swap freely at camp. Only one kit works at a time."
		if active != "" {
			c.Task += " Packed: " + f.economy.Fittings[active].Name + "."
		}
		if finish.ID == active {
			c.Caption = g.Name + "  ·  Packed"
			c.Action = "Stow kit"
		}
		if !camp || combat {
			c.Reason = "Visit camp when safe."
		} else {
			c.Command = cmd + "camp"
		}
		return c
	}
	c.Needs = p.Needs
	c.Action = fmt.Sprintf("Build %s · %dg", p.Name, p.Gold)
	c.Task = fmt.Sprintf("%s   ·   %s Lv %d / %d", p.Name, p.Profession, f.tradeLevel(p.Profession), p.Level)
	switch {
	case combat:
		c.Reason = "Leave combat first."
	case station.Kind != p.Station:
		c.Reason = "Visit " + f.economy.Stations[p.Station] + "."
	case f.tradeLevel(p.Profession) < p.Level:
		c.Reason = "Train " + p.Profession + " first."
	case f.Gold < p.Gold:
		c.Reason = "Not enough gold."
	case !f.stocked(fieldRecipe{Needs: p.Needs}):
		c.Reason = "Missing supplies."
	default:
		command := cmd + p.ID + ":" + station.ID
		if token, warning := f.supplyRisk("", p.Needs); warning != "" {
			c.Lot = &guildLot{
				Command: command + token,
				Label:   c.Action,
				Detail:  fmt.Sprintf("%s\n\nCost    %d gold", warning, p.Gold),
			}
		} else {
			c.Command = command
		}
	}
	return c
}

func (f *fieldSession) buildKit(cmd string, station fieldSite) {
	id, _, _ := strings.Cut(cmd, ":")
	f.Progress.Message = "Workshop changed. Review the next step."
	for _, g := range f.economy.Workshops {
		for _, finish := range g.Finishes {
			if id != finish.ID {
				continue
			}
			card := f.kitOffer(g, finish, station, f.canSwap(), false)
			command := card.Command
			if card.Lot != nil {
				command = card.Lot.Command
			}
			if command != "workkit:"+cmd {
				return
			}
			p, _ := f.kitNext(g, finish)
			s := &f.Portable
			if p.ID == "" {
				if s.Active == id {
					s.Active = ""
					f.Progress.Message = "Stowed " + finish.Name
				} else {
					s.Active = id
					f.Progress.Message = "Packed " + finish.Name
				}
			} else {
				for material, n := range p.Needs {
					f.take(material, n)
				}
				f.Gold -= p.Gold
				if s.Made == nil {
					s.Made = map[string]bool{}
				}
				s.Made[p.ID] = true
				xp := f.practice(p.Profession, 3)
				f.craftEvent(p.Profession)
				f.Progress.Message = fmt.Sprintf("Built %s • %s +%d", p.Name, p.Profession, xp)
				if p.ID == id {
					f.Progress.Message += " • Pack it at camp."
				}
			}
			s.Revision++
			f.dirty = true
			return
		}
	}
}
