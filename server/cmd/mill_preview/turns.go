package main

import (
	"fmt"
	"math/rand/v2"

	"github.com/digitaldrywood/kithlands/internal/balance"
	"github.com/digitaldrywood/kithlands/internal/character"
	"github.com/digitaldrywood/kithlands/internal/combat"
	"github.com/digitaldrywood/kithlands/internal/inventory"
	"github.com/digitaldrywood/kithlands/internal/magic"
)

func (g *game) weapon(s state) string {
	if s.Weapon > 0 {
		return g.Loot[s.Weapon-1]
	}
	return g.data.ClassByID(g.Company[tank].Class).StartingLoadout[inventory.MainHandSlot]
}

// Weaving reinforces the first company slot, independent of who has control.
func (s state) weaveBonus(id int) (power, armor int) {
	if id != tank {
		return 0, 0
	}
	return 2 * s.Weave, s.Weave
}

func (g *game) member(s state, id int) *combat.Combatant {
	return g.memberWithArmor(s, id, 0)
}

func (g *game) memberWithArmor(s state, id, minimum int) *combat.Combatant {
	slot := g.Company[id]
	class := g.data.ClassByID(slot.Class)
	c := character.New(slot.Name, slot.Class, class)
	c.Level = s.level()
	if s.levels[id] > 0 {
		c.Level = s.levels[id]
	}
	c.MaxHP += (c.Level - 1) * hpPerLevel
	c.CurrentHP = s.HP[id]
	inv := inventory.New()
	inv.Equipment[id].Loadout = make(map[string]inventory.EquippedItemRef)
	for key, item := range class.StartingLoadout {
		if id == tank && key == inventory.MainHandSlot {
			item = g.weapon(s)
		}
		inv.Equipment[id].Loadout[key] = inventory.EquippedItemRef{ItemID: item}
	}
	m := combat.NewPlayer(id, c, inv, g.data)
	power, armor := s.weaveBonus(id)
	m.ArmorAbsorb = max(m.ArmorAbsorb, minimum) + armor
	m.WeaponPower += power
	return m
}

func (g *game) enemy(s state) *combat.Combatant {
	monster := g.data.MonsterByID(g.Monster)
	m := balance.ScaleMonster(monster, enemyID, s.Size, balance.GetDifficulty(g.Difficulty))
	wave := g.Waves[s.Size-1]
	m.Name = wave.Name
	m.MonsterID = monster.ID
	m.MaxHP += wave.HPBonus + min(s.BossWins, 4)*38
	m.CurrentHP = s.EnemyHP
	m.STR += wave.Power + min(s.BossWins, 4)*3
	if s.charging() {
		m.STR += m.STR / 2
	}
	return m
}

func (s state) charging() bool { return s.Round%3 == 2 }

// Treat the living member missing the most health.
func (g *game) injured(s state) int {
	target, missing := -1, 0
	for i := range s.Size {
		if deficit := g.member(s, i).MaxHP - s.HP[i]; s.HP[i] > 0 && deficit > missing {
			target, missing = i, deficit
		}
	}
	return target
}

func (g *game) aid(s *state, actor, target, amount int) event {
	heal := min(amount, g.member(*s, target).MaxHP-s.HP[target])
	s.HP[target] += heal
	return event{actor, target, -heal}
}

func (g *game) turn(s *state, order string) []event {
	// The battle and round counters reproduce the next roll after reloading.
	rng := rand.New(rand.NewPCG(uint64(s.Battles), uint64(s.Round)))
	var events []event
	if order == "potion" {
		target := g.injured(*s)
		s.Potions--
		events = append(events, g.aid(s, target, target, g.data.ConsumableByID(g.Potion).Value))
	}
	party := make([]*combat.Combatant, s.Size)
	for i := range party {
		party[i] = g.member(*s, i)
	}
	enemy := g.enemy(*s)
	monster := g.data.MonsterByID(g.Monster)
	var actions []combat.Action
	switch order {
	case "attack":
		if s.HP[tank] > 0 {
			actions = append(actions, combat.Action{ActorID: tank, Kind: combat.ActionAttack, TargetID: enemyID})
		} else if s.HP[striker] == 0 {
			actions = append(actions, combat.Action{ActorID: healer, Kind: combat.ActionAttack, TargetID: enemyID})
		}
	case "guard":
		actions = append(actions, combat.Action{ActorID: tank, Kind: combat.ActionDefend, TargetID: tank})
	}
	if a, ok := combat.PlanEnemyAction(enemy, party, monster, s.Round, rng); ok {
		// The tank holds threat while standing.
		if s.HP[tank] > 0 && a.Kind == combat.ActionAttack {
			a.TargetID = tank
		}
		actions = append(actions, a)
	}
	for _, r := range combat.ResolveTurn(party, []*combat.Combatant{enemy}, actions, &g.data.Stats.Combat, rng) {
		if r.Kind != combat.ActionDefend {
			events = append(events, event{r.ActorID, r.TargetID, r.TotalDmg})
		}
	}
	for i, m := range party {
		s.HP[i] = m.CurrentHP
	}
	s.EnemyHP = enemy.CurrentHP
	s.Round++
	// Companions follow the player's order with their signature spells.
	if s.HP[striker] > 0 && s.EnemyHP > 0 {
		m := party[striker]
		target := magic.SpellTarget{Weaknesses: monster.Weaknesses, Resistances: monster.Resistances}
		power := magic.CasterPower{Intellect: m.INT, SpellDamagePct: m.SpellDamagePct}
		damage := magic.ResolveSpellDamage(g.data.SpellByID(g.Strike), power, &target, rng)
		events = append(events, event{striker, enemyID, damage})
		s.EnemyHP = max(0, s.EnemyHP-damage)
	}
	if s.HP[healer] > 0 && (s.HP[tank] > 0 || s.HP[striker] > 0) {
		if target := g.injured(*s); target >= 0 {
			amount := magic.ResolveHealSpell(g.data.SpellByID(g.Mend), magic.CasterPower{Intellect: party[healer].INT}, rng)
			events = append(events, g.aid(s, healer, target, amount))
		}
	}
	switch {
	case s.EnemyHP == 0:
		g.victory(s, enemy.XPReward)
	case combat.CheckDefeat(party):
		s.EnemyHP = 0
		g.rest(s)
		s.Message = "Defeated. Your party recovered at camp."
	default:
		s.Message = g.tactics(*s)
	}
	return events
}

func (g *game) tactics(s state) string {
	if s.HP[tank] == 0 {
		return "Tank down. Retreat to rest or fight on."
	}
	switch s.Size {
	case 1:
		return "Guard a dive to protect the front line."
	case 2:
		return g.Company[striker].Name + " casts " + g.data.SpellByID(g.Strike).Name + " even when you guard."
	default:
		return g.Company[striker].Name + " casts " + g.data.SpellByID(g.Strike).Name + ". " + g.Company[healer].Name + " heals injured allies."
	}
}

func (g *game) victory(s *state, xp int) {
	level := s.level()
	s.Wins++
	s.XP += xp
	s.Picked = false
	if s.Growth > 0 {
		s.Growth = ripe
	}
	if s.Size == enemyID {
		s.BossWins++
	}
	for i := range s.Size {
		if s.HP[i] > 0 {
			s.HP[i] += hpPerLevel * (s.level() - level)
		}
	}
	rank := min(s.Size+max(0, s.BossWins-1), len(g.Loot))
	s.Message = fmt.Sprintf("Victory! +%d XP. ", xp)
	if rank > s.Weapon {
		s.Weapon = rank
		s.Message += g.data.WeaponByID(g.weapon(*s)).Name + " equipped."
	} else {
		s.Potions++
		s.Message += "Found a " + g.data.ConsumableByID(g.Potion).Name + "."
	}
}
