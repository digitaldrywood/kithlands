package main

import (
	"fmt"
	"slices"
)

const (
	tank = iota
	striker
	healer
	enemyID
)

const (
	ripe       = 3
	maxWeave   = 5
	hpPerLevel = 6
)

type state struct {
	// Optional field-only stat projection. Never serialized into the legacy game.
	levels                  [enemyID]int
	Version                 int
	Size                    int
	HP                      [enemyID]int
	Wins, BossWins, XP      int
	Weapon, Weave, Potions  int
	Herbs, Crops, Growth    int
	Picked                  bool
	EnemyHP, Round, Battles int
	Message                 string
}

type option struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	X     float64 `json:"x"`
	Z     float64 `json:"z"`
}

type unit struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	HP    int    `json:"hp"`
	MaxHP int    `json:"max_hp"`
}

type frame struct {
	Party     []unit   `json:"party"`
	Enemy     *unit    `json:"enemy"`
	Actions   []option `json:"actions"`
	Events    []event  `json:"events"`
	Level     int      `json:"level"`
	XP        int      `json:"xp"`
	Wins      int      `json:"wins"`
	Gear      string   `json:"gear"`
	GearRank  int      `json:"gear_rank"`
	Bag       string   `json:"bag"`
	Objective string   `json:"objective"`
	Message   string   `json:"message"`
	Planted   bool     `json:"planted"`
	Ripe      bool     `json:"ripe"`
	Herbs     bool     `json:"herbs"`
	Boss      bool     `json:"boss"`
}

type event struct {
	Actor  int `json:"actor"`
	Target int `json:"target"`
	Amount int `json:"amount"`
}

func (s state) level() int       { return 1 + min(9, s.XP/24) }
func (s state) recruiting() bool { return s.Size < enemyID && s.Wins >= s.Size }

func (g *game) valid(s state) bool {
	if s.Version != 1 || s.Size < 1 || s.Size > enemyID || s.Weapon < 0 || s.Weapon > len(g.Loot) || s.Weave < 0 || s.Weave > maxWeave ||
		s.Wins < s.Size-1 || s.BossWins < 0 || s.BossWins > s.Wins || s.Battles < s.Wins || s.XP < 0 || s.Potions < 0 || s.Herbs < 0 || s.Crops < 0 ||
		s.Growth < 0 || s.Growth > ripe || s.Round < 0 || s.EnemyHP < 0 || s.EnemyHP > g.enemy(s).MaxHP {
		return false
	}
	for _, hp := range s.HP[s.Size:] {
		if hp != 0 {
			return false
		}
	}
	alive := false
	for i := range s.Size {
		if s.HP[i] < 0 || s.HP[i] > g.member(s, i).MaxHP {
			return false
		}
		alive = alive || s.HP[i] > 0
	}
	return alive
}

func (g *game) option(id string) option {
	for _, a := range g.Actions {
		if a.ID == id {
			return a
		}
	}
	return option{}
}

func (g *game) options(s state) []option {
	var actions []option
	add := func(id string) { actions = append(actions, g.option(id)) }
	if s.EnemyHP > 0 {
		add("attack")
		if s.HP[tank] > 0 {
			add("guard")
		}
		if s.Potions > 0 && g.injured(s) >= 0 {
			add("potion")
		}
		add("retreat")
		return actions
	}
	if s.recruiting() {
		a := g.option("recruit")
		a.Label += " " + g.Company[s.Size].Name
		actions = append(actions, a)
	}
	if slices.Min(s.HP[:s.Size]) == 0 {
		add("rest")
	}
	if s.Growth == ripe {
		add("harvest")
	}
	if s.Herbs > 0 && s.Crops > 0 {
		craft := g.option("craft")
		if s.Weave == maxWeave {
			craft.Label = "Brew " + g.data.ConsumableByID(g.Potion).Name
		}
		actions = append(actions, craft)
	}
	add("fight")
	if !s.Picked {
		add("gather")
	}
	if s.Growth == 0 {
		add("plant")
	}
	if slices.Min(s.HP[:s.Size]) > 0 {
		add("rest")
	}
	return actions
}

func (g *game) objective(s state) string {
	switch {
	case s.EnemyHP > 0:
		if s.charging() && s.HP[tank] > 0 {
			return "Heavy dive incoming! Guard this turn."
		}
		return "Lead the party against " + g.Waves[s.Size-1].Name
	case s.recruiting():
		return "Recruit " + g.Company[s.Size].Name + " at camp"
	case slices.Min(s.HP[:s.Size]) == 0:
		return "Rest at camp to revive the party"
	case s.Growth == ripe:
		return "Harvest your " + g.Crop + " at the garden"
	case s.Herbs > 0 && s.Crops > 0:
		return "Craft at camp with " + g.Herb + " and " + g.Crop
	case s.BossWins > 0:
		return "Mill secured! Hunt again or tend the garden."
	case s.Size == enemyID:
		return "Defeat " + g.Waves[s.Size-1].Name
	default:
		return "Hunt the " + g.Waves[s.Size-1].Name + " to unlock " + g.Company[s.Size].Name
	}
}

func (g *game) snapshot(s state, events []event) frame {
	if events == nil {
		events = []event{}
	}
	f := frame{
		Actions: g.options(s), Events: events, Level: s.level(), XP: s.XP, Wins: s.Wins,
		Message: s.Message, Objective: g.objective(s), GearRank: s.Weave + s.Weapon,
		Planted: s.Growth > 0, Ripe: s.Growth == ripe, Herbs: !s.Picked, Boss: s.Size == enemyID,
	}
	for i := range s.Size {
		m := g.member(s, i)
		f.Party = append(f.Party, unit{m.Name, g.Company[i].Role, s.HP[i], m.MaxHP})
	}
	if s.EnemyHP > 0 {
		m := g.enemy(s)
		f.Enemy = &unit{Name: m.Name, HP: m.CurrentHP, MaxHP: m.MaxHP}
	}
	f.Gear = g.data.WeaponByID(g.weapon(s)).Name
	if s.Weave > 0 {
		f.Gear += fmt.Sprintf(" • %s +%d", g.Craft, s.Weave)
	}
	f.Bag = fmt.Sprintf("%s %d • %s %d • %s %d", g.Herb, s.Herbs, g.Crop, s.Crops, g.data.ConsumableByID(g.Potion).Name, s.Potions)
	if f.Message == "" {
		f.Message = "Plant and gather to craft gear at camp."
	}
	return f
}

func (g *game) rest(s *state) {
	for i := range s.Size {
		s.HP[i] = g.member(*s, i).MaxHP
	}
	s.Picked = false
}

func (g *game) apply(s *state, id string) ([]event, bool) {
	return g.applyWithWeaveLimit(s, id, maxWeave)
}

func (g *game) applyWithWeaveLimit(s *state, id string, limit int) ([]event, bool) {
	if !slices.ContainsFunc(g.options(*s), func(a option) bool { return a.ID == id }) {
		return nil, false
	}
	if s.EnemyHP > 0 {
		if id == "retreat" {
			s.EnemyHP = 0
			s.Message = "Retreated. Rest at camp before trying again."
			return nil, true
		}
		return g.turn(s, id), true
	}
	if s.Growth > 0 && s.Growth < ripe && id != "fight" {
		s.Growth++
	}
	switch id {
	case "fight":
		s.Round = 0
		s.Battles++
		s.EnemyHP = g.enemy(*s).MaxHP
		s.Message = g.tactics(*s)
	case "recruit":
		s.Message = g.Company[s.Size].Name + " joined as " + g.Company[s.Size].Role + "."
		s.HP[s.Size] = g.member(*s, s.Size).MaxHP
		s.Size++
	case "plant":
		s.Growth = 1
		s.Message = g.Crop + " planted. Finish two chores or win a fight."
	case "harvest":
		s.Growth = 0
		s.Crops++
		s.Message = "Harvested " + g.Crop + ". Gather " + g.Herb + " to weave gear."
	case "gather":
		s.Herbs++
		s.Picked = true
		s.Message = "Gathered " + g.Herb + ". Rest or win to regrow."
	case "craft":
		s.Herbs--
		s.Crops--
		s.Potions++
		s.Message = "Brewed " + g.data.ConsumableByID(g.Potion).Name + "."
		if s.Weave < limit {
			s.Weave++
			s.Message = fmt.Sprintf("%s +%d equipped: +1 armor, +2 power. %s", g.Craft, s.Weave, s.Message)
		}
	case "rest":
		g.rest(s)
		s.Message = "Party restored. Wild herbs regrew."
	}
	return nil, true
}
