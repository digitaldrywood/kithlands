package main

import "fmt"

type fieldPassive struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Profession  string `json:"profession,omitempty"`
	Power       int    `json:"power,omitempty"`
	Armor       int    `json:"armor,omitempty"`
	Mana        int    `json:"mana,omitempty"`
	Healing     int    `json:"healing,omitempty"`
}

func (p *fieldPassive) describe() error {
	count := 0
	if p.Profession != "" {
		count++
		p.Description = "+1 " + p.Profession + " XP per task"
	}
	for label, amount := range map[string]int{"power": p.Power, "armor": p.Armor, "mana per second": p.Mana, "healing per target": p.Healing} {
		if amount != 0 {
			if amount != 1 {
				return fmt.Errorf("invalid passive amount for %s", p.Name)
			}
			count++
			p.Description = "+1 " + label
		}
	}
	if count != 1 || p.Name == "" {
		return fmt.Errorf("invalid passive %q", p.Name)
	}
	return nil
}
