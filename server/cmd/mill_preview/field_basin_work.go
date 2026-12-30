package main

import (
	"fmt"
	"slices"
	"strings"
)

func (f *fieldSession) basinCurrent(site string) (int, int, riverStep) {
	jobs := f.secondToll.basin.Jobs
	for _, i := range f.activeSiteJobs(jobs) {
		j := &jobs[i]
		q := j.Quest
		n := f.progress(q)
		if n >= q.Goal {
			continue
		}
		if i == basinGrist && n == 1 && f.Marks[grainWatch]&grainCrew != 0 && site == j.Steps[0].Site {
			return i, n, f.secondToll.basin.Grain.Bank
		}
		if i == basinRounds && (n == 1 || n == 2) {
			if step, ok := f.roundsWorker(site, n); ok {
				return i, n, step
			}
			continue
		}
		if i == basinComb && n > 0 && n < 4 {
			if k := f.combGate(site); k >= 1 && k <= 3 && f.Marks[combTeeth]&(1<<k) == 0 {
				return i, n, j.Steps[k]
			}
			continue
		}
		if i == basinTow {
			if k := f.towScoop(site); k >= 0 {
				return i, n, j.Steps[k]
			}
			continue
		}
		if i == 0 && n == 1 && site == j.Reverse[0].Site {
			return i, n, j.Reverse[0]
		}
		if i == 1 && n == 1 && f.Marks[basinChoice] == 2 && site == j.Steps[0].Site {
			return i, n, j.Steps[0]
		}
		if s := f.basinStep(i, n); s.Site == site {
			return i, n, s
		}
	}
	return -1, 0, riverStep{}
}

func (f *fieldSession) basinWet(site string) bool {
	v := f.basinFlow()
	if site == basinPrefix+"millpool" {
		return v.Mill+v.Bypass >= f.secondToll.basin.Minimum
	}
	return v.Marsh >= f.secondToll.basin.Minimum
}

func (f *fieldSession) basinGuarded() bool {
	return f.Marks[basinFelled] == 0 && f.Marks[basinMercy] == 0
}

func (f *fieldSession) basinCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.basin
	c.Quest, c.Question = d.Basin.Name, site.Name
	if f.basinPass(site.ID, "return") != "" {
		add("return", fmt.Sprintf(d.Back, d.Passage.Berths[f.shoalIndex(basinFrom)]))
		for _, i := range []int{basinGrist, basinRelief, basinTow, basinComb} {
			if f.done(d.Jobs[i-1].Quest.ID) {
				if line := f.basinShoreLead(i); line != "" {
					c.Clue = line
					break
				}
			}
		}
		f.oarCard(site.ID, c, add)
		return c
	}
	if f.oarCard(site.ID, c, add) {
		return c
	}
	if site.ID == sieveKiln && f.done(sieveQuest) {
		if f.Marks[sieveSupper] == 0 {
			offer := d.Sieve.Offers[f.shoalIndex(sieveMethod)]
			c.Quest, c.Clue = d.Jobs[basinSieve].Quest.Name, d.Sieve.Welcome
			add("supper", fmt.Sprintf(d.Sieve.Serve, f.material(offer.Gift).Name))
			add("leave", d.Leave)
			return c
		}
		f.shelfStore(site.ID, c, add)
		return c
	}
	if site.ID == combBench && f.done(combQuest) {
		f.combStore(c, add)
		return c
	}
	i, n, s := f.basinCurrent(site.ID)
	if i < 0 {
		return nil
	}
	c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, s.Task, s.Line
	switch {
	case i == basinSieve && n == 1 && f.secondarySkill("Cooking") >= d.Sieve.Skill:
		add("knead", d.Sieve.Shortcut)
	case i == basinSieve && n == 2 && f.Marks[sieveMethod] == 2 && f.Marks[sieveCleared] == 0:
		c.Clue = d.Sieve.Guard
		add("leave", d.Leave)
		return c
	case i == basinRounds && n == 3 && f.done(paleCase):
		c.Clue += " " + d.Pale.Compare
		if f.Marks[palePip] >= 2 {
			c.Clue += " " + d.Pale.Bonus
		}
		add("sample", d.Pale.Sample)
	case i == basinRounds && f.roundsChoice(c, s, n, add):
		return c
	case i == basinComb:
		f.combCard(n, s, c, add)
		return c
	case i == basinTow:
		return f.towCard(c, site.ID, add)
	case i == basinWrap && n == 0 && f.secondarySkill("First Aid") >= d.Boat.Skill:
		add("liner", d.Boat.Skip)
	case i == basinBoat && n == 0:
		c.Clue = s.Line + " " + d.Boat.Launch + " " + d.Boat.Current[f.basinFlow().Pulse]
	case i == basinRelief && n == 0:
		c.Clue = d.Boat.Helpers[f.shoalIndex(basinRescued)] + " " + d.Boat.Launch
	case i == basinGrist && n == 0:
		c.Clue = d.Mill.Flour[f.basinGrind()] + " " + d.Grain.Warn
	case i == basinGrist && n == 1 && f.Marks[grainWatch] != 0:
		if site.ID == d.Jobs[i].Steps[0].Site {
			add("lighten", d.Grain.Lighten)
		}
		add("leave", d.Leave)
		return c
	case i == basinTide && n == 2:
		c.Clue = d.Mill.Report[f.shoalIndex(basinDrive)]
		add("switch", d.Mill.Retrial)
	case i == basinBounty && n == 1 && f.Marks[basinTrap] != 2:
		c.Clue = d.Mill.Guard
		add("leave", d.Leave)
		return c
	case i == 0 && n == 1:
		if !f.basinWet(site.ID) {
			c.Clue = d.Dry
			add("leave", d.Held)
			return c
		}
		c.Clue = d.Wet
		add("release", d.Release)
		return c
	case i == 1 && n == 1 && site.ID == basinPrefix+"cache":
		if !f.basinGuarded() {
			return nil
		}
		add("help", d.Help)
		return c
	case i == 1 && site.ID == basinPrefix+"snag" && f.basinGuarded():
		c.Clue = d.Guard
		add("leave", d.Leave)
		return c
	case i == 2 && n == 1 && f.Marks[netWatch] != 0:
		if f.Marks[netWatch] == netScreen {
			add("lower", d.Nets.Release)
		} else {
			add("leave", d.Leave)
		}
		return c
	case i == 2 && n == 2:
		if f.basinFlow().Fraction < 1 {
			c.Clue = d.Late
			add("leave", d.Leave)
			return c
		}
		c.Clue = d.Arrived
	}
	if f.Marks["retry:"+site.ID] > 0 && s.Retry != "" {
		c.Clue = s.Retry
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("%d:%d:%d", i, n, k), label)
	}
	if i == 2 && n == 0 {
		add("rush", d.Nets.Rush)
	}
	return c
}

func (f *fieldSession) basinReply(site, verb string) {
	f.detourHost = ""
	if dest := f.basinPass(site, verb); dest != "" {
		if dest == basinBack {
			f.Marks[basinFrom] = 1
			if site == shelfBack {
				f.Marks[basinFrom] = 2
			}
		}
		landing := f.place(dest)
		f.warpInFormation(landing.point)
		f.Progress.Message = landing.Name
		if dest != basinBack {
			f.Progress.Message = f.secondToll.basin.Passage.Berths[f.shoalIndex(basinFrom)]
		}
		f.dirty = true
		return
	}
	if strings.HasPrefix(verb, "oar:") {
		f.oarReply(site, verb)
		return
	}
	if site == sieveKiln && f.done(sieveQuest) {
		f.sieveTrade(verb)
		return
	}
	if site == combBench && f.done(combQuest) {
		f.combPurchase(verb)
		return
	}
	i, n, s := f.basinCurrent(site)
	if i < 0 || verb == "leave" {
		return
	}
	d := &f.secondToll.basin
	q := d.Jobs[i].Quest
	if i == basinGrist && n == 1 && f.Marks[grainWatch] != 0 {
		if verb == "lighten" && site == d.Jobs[i].Steps[0].Site && f.Marks[grainWatch]&grainCrew != 0 && !f.inBattle() {
			f.haulGrain(false)
			f.Progress.Message = d.Grain.Lost
		}
		return
	}
	rush := i == 2 && n == 0 && verb == "rush"
	if rush {
		verb = "2:0:1"
	}
	if i == 2 && n == 1 && f.Marks[netWatch] != 0 {
		if verb == "lower" && f.Marks[netWatch] == netScreen && !f.inBattle() {
			f.postNet(netEast)
			f.Progress.Message = f.basinStep(i, n).Task
		}
		return
	}
	if i == basinSieve && n == 1 && verb == "knead" && f.secondarySkill("Cooking") >= d.Sieve.Skill {
		f.Marks[sieveMethod] = 1
		f.questItem(q.Event, 2)
		f.Progress.Message = f.sieveStep(3).Task
		return
	}
	if i == basinRounds && n == 3 && verb == "sample" && f.done(paleCase) {
		f.Marks[paleCare] = 1
		verb = fmt.Sprintf("%d:%d:%d", i, n, s.Correct)
	}
	if i == basinRounds && n == 0 {
		f.roundsBegin(verb)
		return
	}
	if i == basinComb {
		f.combReply(site, verb, n)
		return
	}
	if i == basinTow {
		f.towReply(site, verb)
		return
	}
	if i == 1 && n == 1 && site == basinPrefix+"cache" && verb == "help" && f.basinGuarded() {
		f.Marks[basinChoice] = 1
		f.dirty = true
		f.Progress.Message = f.basinStep(i, n).Task
		return
	}
	if i == basinWrap && n == 0 && verb == "liner" && f.secondarySkill("First Aid") >= d.Boat.Skill {
		f.questItem(q.Event, 2)
		f.Progress.Message = f.basinStep(i, 2).Task
		return
	}
	if i == basinTide && n == 2 && verb == "switch" {
		f.Marks[basinTrial] = 3 - f.Marks[basinDrive]
		f.Marks[q.Event]--
		f.Progress.Message = f.basinStep(i, 1).Task
		f.dirty = true
		return
	}
	if i == 0 && n == 1 {
		if verb != "release" || !f.basinWet(site) {
			return
		}
		f.Marks[basinPool] = 1
		if site == basinPrefix+"reedpool" {
			f.Marks[basinPool] = 2
		}
	} else {
		k := slices.IndexFunc([]int{0, 1}, func(k int) bool { return verb == fmt.Sprintf("%d:%d:%d", i, n, k) })
		if k < 0 || k >= len(s.Choices) {
			return
		}
		switch {
		case i == 1 && n == 0:
			if f.Marks[basinFelled] == 0 {
				f.Marks[basinChoice] = k + 1
			}
		case i == 1 && site == basinPrefix+"snag" && f.basinGuarded():
			return
		case i == 2 && n == 0:
			f.Marks[basinPin] = k + 1
			switch {
			case k == 0:
				f.postNet(netWest)
			case rush:
				f.postNet(netBow | netEast | netRush)
			default:
				f.postNet(netBow | netScreen)
			}
		case i == 2 && n == 1:
			f.Marks[basinRun] = 1 + int(f.Elapsed*1000)
		case i == 2 && n == 2 && f.basinFlow().Fraction < 1:
			return
		case i == basinSieve && n == 1:
			f.Marks[sieveMethod] = 1 + k
			if k == 1 {
				f.revivePatrol(sifterID)
			}
		case i == basinSieve && n == 2 && f.Marks[sieveMethod] == 2 && f.Marks[sieveCleared] == 0:
			return
		case i == basinLights && n == 0:
			f.Marks[basinNight] = k + 1
		case i == basinRounds && n == 1:
			f.Marks[roundsSeen] = 1
			if site == f.roundsRoute()[1].Site {
				f.Marks[roundsSeen] = 2
			}
		case i == basinGrist && n == 0:
			f.Marks[basinMeal] = 1 + f.basinGrind()
			f.haulGrain(k == 1)
		case i == basinTide && n == 0:
			f.Marks[basinTrial] = 1 + k
		case i == basinTide && n == 1:
			f.Marks[basinDrive] = f.Marks[basinTrial]
		case i == basinBounty && n == 0:
			f.Marks[basinTrap] = 1
			f.revivePatrol(basinWeirjaw)
		case i == basinBounty && n == 1 && f.Marks[basinTrap] != 2:
			return
		case (i == basinBoat || i == basinRelief) && n == 0:
			if i == basinBoat {
				f.Marks[basinFamily] = k + 1
				f.Marks[basinFirst] = k + 1
			}
			f.basinLanding(i)
		case k != s.Correct:
			f.Marks["retry:"+site] = 1
			f.detourHost = site
			f.dirty = true
			f.Progress.Message = s.Retry
			return
		case i == basinLights:
			f.Marks[basinNight+":"+site] = k + 1
		case (i == basinBoat || i == basinRelief) && n == 1:
			f.Marks[basinPassenger] = f.Marks[basinFamily]
		case (i == basinBoat || i == basinRelief) && n == 2:
			if f.Marks[basinPassenger] != f.Marks[basinFamily] {
				return
			}
			f.basinFamilyBack()
		case i == 1 && n == 1 && f.Marks[basinChoice] == 1:
			f.Marks[basinMercy] = 1
			f.prepareSaltCeasefire()
		}
	}
	delete(f.Marks, "retry:"+site)
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.basinStep(i, n+1).Task
	}
	if i == basinRounds && n >= 4 && f.Studies != nil && f.Marks[roundsLesson+f.Lineup[f.Leader]] > 0 {
		f.practiceSecondary(f.roundsRecipe())
	}
}
