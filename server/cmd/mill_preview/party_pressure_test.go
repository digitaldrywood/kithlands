package main

import "strconv"

type partyPressure struct {
	id                                                                                            string
	count, level, maxLevel, low, hits, small, damage, heal, passive, out, casts, swings, episodes int
	mana, start                                                                                   float64
}

func (p *partyPressure) observe(c *campaign, v fieldFrame) {
	f := c.f
	if p.count == 0 && !v.Combat {
		for _, e := range v.Events {
			if e.Kind == "mend" {
				if _, err := strconv.Atoi(e.Target); err == nil {
					p.out -= e.Amount
				}
			}
		}
		return
	}
	if p.count == 0 {
		*p = partyPressure{count: len(v.Party), id: v.Target, level: v.Level, start: f.Elapsed, low: 100, mana: 100, out: p.out, episodes: p.episodes + 1}
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing && e.Level > p.maxLevel {
			p.id = e.ID
			p.maxLevel = e.Level
		}
	}
	for i, m := range v.Party {
		p.low = min(p.low, 100*m.HP/m.MaxHP)
		if i < f.Progress.Size && f.roleOrder(f.Company[i].Role) == healer {
			p.mana = min(p.mana, f.Mana[i])
		}
	}
	for _, e := range v.Events {
		if _, err := strconv.Atoi(e.Target); err != nil {
			if e.Kind == "attack" {
				p.swings++
			}
			continue
		}
		switch e.Kind {
		case "hit":
			p.hits++
			p.damage += e.Amount
			if e.Amount <= 2 {
				p.small++
			}
		case "mend":
			if e.Passive {
				p.passive -= e.Amount
			} else {
				p.heal -= e.Amount
				p.casts++
			}
		}
	}
	if !v.Combat {
		c.t.Logf("PRESSURE %d %d %d %s %.2f %d %d %d %d %d %d %d %d %.1f %d %d", p.count, p.level, p.maxLevel, p.id, f.Elapsed-p.start, p.low, p.swings, p.hits, p.small, p.damage, p.heal, p.passive, p.out, p.mana, p.casts, p.episodes)
		p.out = 0
		p.count = 0
	}
}
