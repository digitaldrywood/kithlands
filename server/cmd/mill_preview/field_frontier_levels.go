package main

import (
	"encoding/json"
	"fmt"
)

type frontierLevels struct {
	Quests  map[string]int
	Patrols map[string]int
}

func (f *fieldSession) applyFrontierLevels(name string, levels frontierLevels, inside func(point) bool, jobs []coalJob, extras ...*questDef) error {
	if len(f.rules.Levels) <= 20 {
		return nil
	}
	if len(levels.Quests) != len(jobs)+len(extras) {
		return fmt.Errorf("%s has incomplete quest levels", name)
	}
	assign := func(q *questDef) error {
		n := levels.Quests[q.ID]
		if n < 20 || n > 30 {
			return fmt.Errorf("invalid %s quest level for %q", name, q.ID)
		}
		q.Level = n
		return nil
	}
	for i := range jobs {
		if err := assign(&jobs[i].Quest); err != nil {
			return err
		}
	}
	for _, q := range extras {
		if err := assign(q); err != nil {
			return err
		}
	}
	count := 0
	for i := range f.world.Patrols {
		p := &f.world.Patrols[i]
		if !inside(p.point) {
			continue
		}
		lv := levels.Patrols[p.ID]
		if lv < 20 || lv > 30 {
			return fmt.Errorf("invalid %s patrol level for %q", name, p.ID)
		}
		if i >= len(f.Foes) || f.Foes[i].ID != p.ID {
			return fmt.Errorf("missing %s patrol state for %q", name, p.ID)
		}
		e := &f.Foes[i]
		hp := e.MaxHP + patrolLevelHealth(lv) - patrolLevelHealth(p.Level)
		if e.HP == e.MaxHP {
			e.HP = hp
		} else {
			e.HP = min(hp, e.HP)
		}
		p.Level, e.Level, e.MaxHP = lv, lv, hp
		count++
	}
	if count != len(levels.Patrols) {
		return fmt.Errorf("%s has unknown patrol levels", name)
	}
	return nil
}

func (f *fieldSession) publishFrontierLevels() error {
	if len(f.rules.Levels) <= 20 {
		return nil
	}
	var world map[string]json.RawMessage
	if err := json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	var patrols []json.RawMessage
	if err := json.Unmarshal(world["patrols"], &patrols); err != nil {
		return err
	}
	levels := map[string]int{}
	for _, p := range f.world.Patrols {
		if p.Level > 20 {
			levels[p.ID] = p.Level
		}
	}
	for i, raw := range patrols {
		var key struct{ ID string }
		if err := json.Unmarshal(raw, &key); err != nil {
			return err
		}
		lv, ok := levels[key.ID]
		if !ok {
			continue
		}
		var row map[string]json.RawMessage
		if err := json.Unmarshal(raw, &row); err != nil {
			return err
		}
		row["level"] = json.RawMessage(fmt.Sprint(lv))
		data, err := json.Marshal(row)
		if err != nil {
			return err
		}
		patrols[i] = data
	}
	data, err := json.Marshal(patrols)
	if err != nil {
		return err
	}
	world["patrols"] = data
	f.raw, err = json.Marshal(world)
	return err
}

func patrolLevelHealth(level int) int { return 12 * (level - 1) }

func (f *fieldSession) initFrontierLevels() error {
	if len(f.rules.Levels) <= 20 {
		return nil
	}
	wood, shelf, basin := &f.secondToll.wood, &f.secondToll.shelf, &f.secondToll.basin
	if err := f.applyFrontierLevels("wood", wood.Frontier, f.inWood, wood.Jobs); err != nil {
		return err
	}
	if err := f.applyFrontierLevels("shelf", shelf.Frontier, f.inShelf, shelf.Jobs, &shelf.Pump.Quest, &shelf.Tow.Quest); err != nil {
		return err
	}
	if err := f.applyFrontierLevels("basin", basin.Frontier, f.inBasin, basin.Jobs, &basin.Oar.Jobs[0], &basin.Oar.Jobs[1], &basin.Oar.Jobs[2]); err != nil {
		return err
	}
	return f.publishFrontierLevels()
}
