package main

import "slices"

type homelandPilot struct {
	c                         *campaign
	phase, home, prefix, host string
	early, hidden             bool
	team                      [3]string
	start, walked             float64
	xp, kills                 int
}

func newHomelandPilot(c *campaign, phase, home, prefix, host string, early bool) *homelandPilot {
	return &homelandPilot{c: c, phase: phase, home: home, prefix: prefix, host: host, early: early, hidden: c.v.HideObjective, team: c.f.Lineup}
}

func (p *homelandPilot) open(site string) *councilCard {
	c := p.c
	c.t.Helper()
	id := p.prefix + site
	target := "use:" + id
	for range 3 {
		c.approachQuest(target)
		c.turn(target)
		if !c.v.Combat || c.v.Council != nil {
			break
		}
	}
	if c.f.detourHost != id || c.v.Council == nil {
		c.fail("missing conversation at " + id + " · " + c.v.Message)
	}
	return c.v.Council
}

func (p *homelandPilot) say(site string, choice int) {
	c := p.c
	c.t.Helper()
	card := p.open(site)
	if choice < 0 || choice >= len(card.Replies) {
		c.fail("missing choice at " + site + " · " + c.v.Message)
	}
	c.turn("reply:" + card.Replies[choice].ID)
	if c.v.HideObjective != p.hidden || c.f.Lineup != p.team {
		c.fail("unexpected party or tracking change at " + site)
	}
}

func (p *homelandPilot) row(id string) journalEntry {
	c := p.c
	c.t.Helper()
	i := slices.IndexFunc(c.v.Quests, func(q journalEntry) bool { return q.ID == id })
	if i < 0 {
		c.fail("missing local journal entry " + id)
	}
	return c.v.Quests[i]
}

func (p *homelandPilot) offer(id string, level int) {
	c := p.c
	c.t.Helper()
	site := p.prefix + p.host
	if p.early {
		pilotAdvanceOrigin(c, p.home, site, level)
	}
	p.start, p.walked, p.xp, p.kills = c.f.Elapsed, c.walked, c.f.Progress.XP, c.kills
	q := p.row(id)
	if !q.Offer || q.Level != level || q.Action != "use:"+site || c.v.QuestHosts[site] != "offer" {
		c.fail("missing offer " + id)
	}
	if !p.hidden {
		c.turn("pin:" + id)
		if c.v.Pinned != id || c.v.Guidance != id || len(c.f.path) > 0 {
			c.fail("pin moved the hero or missed " + id)
		}
	}
	c.t.Logf("unlock %s · %.1fs · level %d · XP %d · chapter %d", id, c.f.Elapsed, c.v.Level, c.f.Progress.XP, c.f.Chapters[p.home])
	p.say(p.host, 0)
	if p.row(id).Offer || c.v.QuestHosts[site] != "active" {
		c.fail("could not accept " + id)
	}
}

func (p *homelandPilot) finish(id string) {
	c := p.c
	c.t.Helper()
	if !p.row(id).Ready || c.v.QuestHosts[p.prefix+p.host] != "ready" {
		c.fail("missing turn in for " + id)
	}
	p.say(p.host, 0)
	reward := c.f.PaidQuests[id]
	if !c.f.done(id) || reward.Loot == "" || reward.Name == "" {
		c.fail("missing receipt " + id)
	}
	c.t.Logf("%s %s · %s · %.1fs at %.1fs · %.1fm on foot · XP %d→%d · kills %d · tracking=%t · %s", p.phase, id, c.f.hero(p.home).ClassID, c.f.Elapsed-p.start, c.f.Elapsed, c.walked-p.walked, p.xp, c.f.Progress.XP, p.kills-p.kills, !p.hidden, reward.Loot)
}

func (p *homelandPilot) recover() {
	c := p.c
	if len(c.v.Party) != 1 {
		return
	}
	meal := "ration"
	if c.provisioned && c.v.Level >= 15 && c.f.count(meal) == 0 {
		for _, item := range c.v.Inventory {
			if item.Use == "Eat" && item.UseBlock == "" && item.Quantity > 0 && c.f.rules.Supplies[item.ID].Buff == "" {
				meal = item.ID
				break
			}
		}
	}
	for _, item := range []string{meal, "water"} {
		if item == "water" && c.f.count(item) == 1 && saveStrikerWater(c) {
			continue
		}
		if item == meal && c.v.Party[0].HP*5 >= c.v.Party[0].MaxHP*4 || item == "water" && c.f.Mana[0] >= 70 || c.f.count(item) == 0 {
			continue
		}
		c.tick("consume:" + item)
		for range 140 {
			if c.f.supply.Cast == "" || c.v.Combat {
				break
			}
			c.tick("")
		}
	}
}
