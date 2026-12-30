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

const (
	saltPrefix     = "toll_pier_salt_"
	saltNames      = "salt_names"
	saltWrit       = "salt_runner_note"
	saltBell       = "salt_bell"
	saltRunner     = "salt_runner"
	saltSettlement = "salt:runner"
	saltWeight     = "salt:weight"
	saltRig        = "salt:rig"
	saltCable      = "salt:cable"
	saltSnag       = "salt:snag"
	saltCutter     = "salt_cutter"
)

const (
	cableChoose = iota
	cableWinch
	cablePin
	cableFight
	cableSalvaged
	cableDry
)

type saltCableRun struct {
	Pick, Winch, Pin, Spool         riverStep
	Crossed, Mark                   []string
	Guard, Switch, Recovered, Stock string
}

type saltArrival struct {
	Punt                                                                        saltPunt
	Cable                                                                       saltCableRun
	Rubbing                                                                     riverStep
	SeekProof, Slot                                                             string
	Jobs                                                                        []riverJob
	Depths                                                                      []struct{ Reading, Reach, House string }
	Fee                                                                         int
	Match, Account, Paid, Coaxed, Quiet, AfterFight, Force, Leave, Bribe, Short string
	Prepared, Latch, Test                                                       []string
}

func (f *fieldSession) initSaltArrival(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_arrival.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.salt
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 3 || len(d.Depths) != 2 || d.Fee < 1 || d.Match == "" || d.Account == "" || d.Paid == "" || d.Coaxed == "" || d.Quiet == "" || d.AfterFight == "" || d.Force == "" || d.Leave == "" || d.Bribe == "" || d.Short == "" || len(d.Prepared) != 2 || len(d.Latch) != 2 || len(d.Test) != 2 {
		return fmt.Errorf("incomplete customs arrival")
	}
	for i, row := range d.Depths {
		if row.Reading == "" || row.Reach == "" || row.House == "" || d.Prepared[i] == "" || d.Latch[i] == "" || d.Test[i] == "" {
			return fmt.Errorf("missing sounding %d", i)
		}
	}
	prev := ""
	for i, id := range []string{saltNames, saltWrit, saltBell} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Name == "" || q.Description == "" || q.Level != 10 || q.XP <= 0 || q.Gold < 0 || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || len(j.Steps) != [3]int{2, 2, 3}[i] {
			return fmt.Errorf("invalid customs job %q", id)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "customs:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return f.mergeRealms(realmLayer{"saltarrival", b})
}

func (f *fieldSession) registerSaltFitting(q questDef, slot, expected string) error {
	slots := f.economy.Drops.QuestSlots
	if slot != expected || slots[q.ID] != "" && slots[q.ID] != slot || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || q.Keepsake == nil || q.Keepsake.Name == "" || len(q.Keepsake.Affixes) != 2 || q.Keepsake.Affixes[0] == q.Keepsake.Affixes[1] {
		return fmt.Errorf("invalid equipment reward for %q", q.ID)
	}
	if fast := q.Keepsake.Haste; fast != "" && (!slices.Contains(q.Keepsake.Affixes, fast) || !f.wearTier(q.Level).Secondary) {
		return fmt.Errorf("invalid haste finish %q for %q", fast, q.ID)
	}
	for _, affix := range q.Keepsake.Affixes {
		if !slices.ContainsFunc(f.economy.Affixes, func(item itemAffix) bool { return item.Name == affix }) {
			return fmt.Errorf("unknown finish %q for %q", affix, q.ID)
		}
	}
	if err := f.checkAlternateFitting(q, slot); err != nil {
		return err
	}
	slots[q.ID] = slot
	return nil
}

func (f *fieldSession) checkAlternateFitting(q questDef, slot string) error {
	if alt := q.Keepsake.Alternate; alt != nil {
		if alt.Keep != "" && !(alt.Keep == saltBell && slot == "hands" || alt.Keep == backPayQuest && slot == "body") {
			return fmt.Errorf("invalid retained fitting for %q", q.ID)
		}
		if alt.Name == "" || alt.Slot == slot || f.slotLabel(alt.Slot) == "" || !slices.ContainsFunc(f.economy.Affixes, func(item itemAffix) bool { return item.Name == alt.Affix }) {
			return fmt.Errorf("invalid alternative fitting for %q", q.ID)
		}
	}
	return nil
}

func (f *fieldSession) checkSaltArrival() error {
	d := &f.secondToll.salt
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing customs contact %s", j.Quest.NPC)
		}
		for n, s := range j.Steps {
			if !strings.HasPrefix(s.Site, saltPrefix) || f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || s.Retry == "" && (j.Quest.ID != saltBell || n == 1) {
				return fmt.Errorf("invalid customs stop %q", s.Site)
			}
		}
	}
	if r := d.Rubbing; r.Site != d.Jobs[0].Steps[1].Site || len(r.Choices) != len(d.Depths) || r.Line == "" || r.Task == "" || r.Retry == "" || d.SeekProof == "" {
		return fmt.Errorf("invalid customs rubbing")
	}
	if err := f.registerSaltFitting(d.Jobs[2].Quest, d.Slot, "hands"); err != nil {
		return err
	}
	if err := f.checkSaltCable(); err != nil {
		return err
	}
	rail, cache := f.place(d.Jobs[1].Steps[0].Site), f.place(d.Jobs[1].Steps[1].Site)
	for _, p := range f.world.Patrols {
		if p.ID == saltRunner && p.Level == 10 && p.dist(cache.point) < 6 && p.dist(rail.point) > 9 && rail.dist(point{p.ToX, p.ToZ}) > 9 {
			return nil
		}
	}
	return fmt.Errorf("missing runner or unsafe parley")
}

func (f *fieldSession) checkSaltCable() error {
	d := &f.secondToll.salt
	if err := d.Punt.check(); err != nil {
		return err
	}
	r := d.Cable
	if r.Pick.Site != d.Jobs[2].Steps[0].Site || len(r.Crossed) != 2 || len(r.Mark) != 2 || slices.Contains(r.Mark, "") || slices.Contains(r.Crossed, "") || slices.Contains([]string{r.Guard, r.Switch, r.Recovered, r.Stock, r.Winch.Retry, r.Pin.Retry}, "") {
		return fmt.Errorf("incomplete bell safety cable")
	}
	seen := map[string]bool{}
	for i, s := range []riverStep{r.Pick, r.Winch, r.Pin, r.Spool} {
		if seen[s.Site] || !strings.HasPrefix(s.Site, saltPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != []int{2, 2, 2, 1}[i] || slices.Contains(s.Choices, "") {
			return fmt.Errorf("invalid safety cable stop %s", s.Site)
		}
		seen[s.Site] = true
	}
	for _, p := range f.world.Patrols {
		if p.ID == saltCutter && p.Level == 10 && p.dist(f.place(r.Spool.Site).point) < 5 {
			for _, s := range []riverStep{r.Pick, r.Winch, r.Pin} {
				if guideClearance(p.point, point{p.ToX, p.ToZ}, f.place(s.Site).point) <= f.rules.Foes[p.Kind].Aggro+2 {
					return fmt.Errorf("unsafe cable salvage near %s", s.Site)
				}
			}
			return nil
		}
	}
	return fmt.Errorf("missing guard at the dry coil")
}

func (f *fieldSession) saltCeasefire(id string) bool {
	if bit := petitionBit(id); bit != 0 {
		return f.Marks[petitionWatch]&bit == 0
	}
	if id == pumpGuard {
		return f.Marks[pumpAlarm] == 0
	}
	if bit := watchBit(id); bit != 0 {
		return f.Marks[scarfActive]&bit == 0
	}
	if bit := launchBit(id); bit != 0 {
		return f.Marks[launchActive]&bit == 0
	}
	if id == sifterID {
		return f.Marks[sieveMethod] != 2 || f.Marks[sieveCleared] != 0
	}
	if id == appealFactor || id == appealDog {
		return !f.appealActive() || f.Marks["cleared:"+id] > 0
	}
	if strings.HasPrefix(id, "noon_") {
		return f.noonDormant(id)
	}
	if bellThief(id) {
		return f.Marks[bellEvent] != 2 || id != f.bellPatrol()
	}
	if id == coveRaider {
		return f.Marks[coveSignal] != signalFighting || f.Marks[coveStage] != 1
	}
	if id == oarHauler {
		return f.Marks[oarWatch] == 0
	}
	if bit := lighterBit(id); bit != 0 {
		return f.Marks[lighterMark]&bit == 0
	}
	return f.grainDormant(id) || f.netDormant(id) || f.combDormant(id) || f.paleDormant(id) || id == basinWeirjaw && f.Marks[basinTrap] != 1 || id == basinDog && !f.basinGuarded() || id == saltRunner && f.Marks[saltSettlement] != 0 || id == f.secondToll.works.thrush.Wing && f.Marks[thrushQuiet] > 0
}

func (f *fieldSession) prepareSaltCeasefire() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.saltCeasefire(e.ID) {
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (f *fieldSession) saltRunnerDown() bool {
	return slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == saltRunner && e.HP <= 0 })
}

func (f *fieldSession) saltDepth() int { return int(uint64(f.Seed) % 2) }

func (f *fieldSession) saltStep(j riverJob, n int) riverStep {
	d := &f.secondToll.salt
	s := j.Steps[n]
	row := d.Depths[f.saltDepth()]
	switch j.Quest.ID {
	case saltNames:
		if n == 1 {
			if f.Marks[petitionStage] == petitionWaiting {
				s = j.Steps[0]
				s.Task = f.secondToll.freight.Petition.Hold
				if f.Marks[petitionWatch] != 0 {
					s.Task = f.secondToll.freight.Petition.Fight
				}
				return s
			}
			s.Correct = f.saltDepth()
			s.Task += " " + row.Reach
			s.Line = row.Reading + " " + s.Line
		}
	case saltWrit:
		if n == 0 && f.saltRunnerDown() {
			s = j.Steps[1]
			s.Task = d.AfterFight
		} else if n == 0 {
			if f.Marks["retry:"+s.Site] > 0 {
				s = d.Rubbing
			}
			s.Correct = f.saltDepth()
		} else {
			s.Task = d.Quiet
		}
	case saltBell:
		if n == 0 {
			r := d.Cable
			switch f.Marks[saltCable] {
			case cableChoose:
				return f.puntPlan(r.Pick)
			case cableWinch:
				s = r.Winch
				s.Line = row.Reach + " " + s.Line
				s.Correct = f.saltDepth()
			case cablePin:
				s = r.Pin
				s.Correct = f.saltDepth()
				s.Line = r.Crossed[s.Correct] + " " + s.Line
				if f.Marks[saltSettlement] == 1 || f.Marks[saltSettlement] == 2 {
					s.Line += " " + r.Mark[s.Correct]
				}
			case cableFight:
				return r.Spool
			case cableSalvaged:
				s.Line = f.recoveredBellLine(r.Recovered) + " " + s.Line
			case cableDry:
				s.Line = r.Stock + " " + s.Line
			}
		}
		if rig := f.Marks[saltRig]; rig >= 1 && rig <= 2 {
			if n == 1 {
				s.Line = d.Prepared[rig-1] + " " + s.Line
				s.Correct = rig - 1
			}
			if n == 2 {
				s.Line = d.Latch[rig-1] + " " + s.Line
			}
		}
	}
	return s
}

func (f *fieldSession) saltBook(book []questDef) []questDef {
	d := &f.secondToll.salt
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == saltNames {
				q.ReadyLine = fmt.Sprintf(d.Match, d.Depths[f.saltDepth()].House) + " " + q.ReadyLine
				if r := f.petitionFamily(); r != nil {
					switch f.Marks[petitionStage] {
					case petitionEscorted:
						q.ReadyLine = r.Saved
						q.Coda = r.Counter
					case petitionFled:
						q.ReadyLine = r.Lost
					}
				}
			}
			if q.ID == saltWrit && f.Marks[householdPaper] != 0 && f.done(f.secondToll.mint.Jobs[2].Quest.ID) {
				q.Coda = f.stayedHouse()
			}
			if q.ID == saltBell && f.Marks[saltWeight] >= 1 && f.Marks[saltWeight] <= 2 {
				q.ReadyLine = d.Test[f.Marks[saltWeight]-1] + " " + q.ReadyLine
			}
		} else {
			s := f.saltStep(j, n)
			q.To, q.Objective = s.Site, s.Task
			if q.ID == saltWrit && n == 0 {
				row := d.Depths[f.saltDepth()]
				q.Description += " " + fmt.Sprintf(d.Account, row.House) + " " + row.Reach
			}
		}
		if q.ID == saltNames && f.Marks[petitionStage] == petitionAboard {
			q.Description += " " + f.secondToll.freight.Petition.Lead
		}
		if q.ID == saltBell {
			f.puntGuide(&q)
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) saltJob(site string) (*riverJob, int, riverStep) {
	for i := range f.secondToll.salt.Jobs {
		j := &f.secondToll.salt.Jobs[i]
		q := j.Quest
		n := f.progress(q)
		if !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || n >= q.Goal {
			continue
		}
		s := f.saltStep(*j, n)
		if site == s.Site {
			return j, n, s
		}
		if q.ID == saltBell && n == 0 && site == j.Steps[0].Site && f.Marks[saltCable] < cableSalvaged {
			return j, n, f.secondToll.salt.Cable.Pick
		}
		if q.ID == saltWrit && n == 0 && site == j.Steps[0].Site && s.Site == f.secondToll.salt.Rubbing.Site {
			rail := j.Steps[0]
			rail.Line, rail.Task, rail.Choices, rail.Retry = rail.Retry, s.Task, nil, ""
			return j, n, rail
		}
		if q.ID == saltWrit && n == 0 && site == j.Steps[1].Site {
			return j, n, j.Steps[1]
		}
	}
	return nil, 0, riverStep{}
}

func (d *saltArrival) retryKey(quest, site string) string {
	if quest == saltWrit && site == d.Rubbing.Site {
		return "retry:seal:" + site
	}
	return "retry:" + site
}

func (f *fieldSession) saltCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	if f.petitionPlan(c, add, site.ID) {
		return c
	}
	if f.familyShop(site.ID) {
		return f.provisionCard(site, f.familyLine(f.secondToll.mint.Stay.Shop), c, add)
	}
	j, n, s := f.saltJob(site.ID)
	if j == nil {
		return nil
	}
	d := &f.secondToll.salt
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if j.Quest.ID == saltBell && n == 0 && f.Marks[saltCable] < cableSalvaged {
		phase := f.Marks[saltCable]
		if phase == cableChoose && f.puntCard(add) {
			return c
		}
		if site.ID == d.Cable.Spool.Site && f.saltGuardAlive(saltCutter) {
			c.Clue = d.Cable.Guard
		} else {
			if f.Marks[saltSnag] != 0 && s.Retry != "" {
				c.Question = s.Retry
			}
			for i, label := range s.Choices {
				add(fmt.Sprintf("cable:%d:%d", phase, i), label)
			}
		}
		if charter := f.saltCharter(); phase == cableChoose && charter > 0 {
			add("call-elka", d.Punt.Offer[charter-1])
		}
		if site.ID != d.Cable.Pick.Site {
			add("rerig", d.Cable.Switch)
		}
		return c
	}
	if j.Quest.ID == saltWrit && n == 0 && site.ID == j.Steps[1].Site && !f.saltRunnerDown() {
		c.Clue = d.Force
		add("leave", d.Leave)
		return c
	}
	if f.Marks[d.retryKey(j.Quest.ID, site.ID)] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, i), label)
	}
	if j.Quest.ID == saltWrit && site.ID == j.Steps[0].Site {
		if len(s.Choices) == 0 {
			add("proof", d.SeekProof)
		}
		if f.Gold >= d.Fee {
			add("pay", fmt.Sprintf(d.Bribe, d.Fee))
		} else {
			c.Clue += " " + fmt.Sprintf(d.Short, d.Fee)
		}
	}
	return c
}

func (f *fieldSession) saltCableReply(j riverJob, s riverStep, verb string) {
	if !f.near(f.place(s.Site)) || f.inBattle() || f.departed() {
		return
	}
	phase := f.Marks[saltCable]
	if phase == cableChoose && f.puntReply(j, verb) {
		return
	}
	next := phase
	r := f.secondToll.salt.Cable
	if verb == "rerig" {
		next = cableChoose
	} else {
		i := -1
		for k := range s.Choices {
			if verb == fmt.Sprintf("cable:%d:%d", phase, k) {
				i = k
				break
			}
		}
		if i < 0 {
			return
		}
		switch s.Site {
		case r.Pick.Site:
			next = cableWinch
			if i == 1 {
				next = cableFight
			}
		case r.Winch.Site, r.Pin.Site:
			if i != s.Correct {
				f.questItem(saltSnag, 1)
				f.Progress.Message = s.Retry
				return
			}
			next = cablePin
			if phase == cablePin {
				next = cableSalvaged
			}
		case r.Spool.Site:
			if f.saltGuardAlive(saltCutter) {
				return
			}
			next = cableDry
		}
	}
	f.dirty = true
	delete(f.Marks, saltSnag)
	f.Marks[saltCable] = next
	f.Progress.Message = f.saltStep(j, 0).Task
}

func (f *fieldSession) saltReply(site, verb string) {
	if f.petitionReply(site, verb) {
		return
	}
	if f.familyShop(site) {
		f.detourHost = ""
		f.buyProvisions(site, verb)
		return
	}
	j, n, s := f.saltJob(site)
	if j == nil {
		return
	}
	f.detourHost = ""
	d := &f.secondToll.salt
	q := j.Quest
	if q.ID == saltBell && n == 0 && f.Marks[saltCable] < cableSalvaged {
		f.saltCableReply(*j, s, verb)
		return
	}
	_, suffix, _ := strings.Cut(verb, ":")
	k, err := strconv.Atoi(suffix)
	if verb == "proof" {
		f.Progress.Message = d.Rubbing.Task
		return
	}
	if verb == "leave" {
		f.Progress.Message = d.Force
		return
	}
	if verb != "pay" && (err != nil || k < 0 || k >= len(s.Choices)) {
		return
	}
	if q.ID == saltBell && n == 2 && k == 1 {
		delete(f.Marks, q.Event)
		if f.Marks[saltCable] == cableChoose {
			f.Marks[saltCable] = cableSalvaged
		}
		delete(f.Marks, saltRig)
		f.dirty = true
		f.Progress.Message = j.Steps[0].Task
		return
	}
	if q.ID == saltWrit && verb == "pay" {
		if site != j.Steps[0].Site || f.Gold < d.Fee {
			return
		}
		f.Gold -= d.Fee
		f.questItem(saltSettlement, 2)
	} else if q.ID == saltBell && n == 0 {
		f.Marks[saltRig] = k + 1
	} else if k != s.Correct {
		f.questItem(d.retryKey(q.ID, site), 1)
		f.Progress.Message = s.Retry
		return
	} else if q.ID == saltNames && n == 1 && f.Marks[petitionStage] == petitionAboard && f.done(passBill) && f.petitionFamily() != nil {
		if !f.near(f.place(site)) || f.inBattle() || f.departed() {
			return
		}
		f.Marks[petitionStage] = petitionWaiting
		f.dirty = true
		f.Progress.Message = f.secondToll.freight.Petition.Hold
		return
	} else if q.ID == saltWrit && n == 0 {
		if site == j.Steps[0].Site || site == d.Rubbing.Site {
			f.questItem(saltSettlement, 1)
		} else if f.saltRunnerDown() {
			f.questItem(saltSettlement, 3)
		} else {
			return
		}
	} else if q.ID == saltBell && n == 2 {
		if rig := f.Marks[saltRig]; rig >= 1 && rig <= 2 {
			f.questItem(saltWeight, rig)
		} else {
			return
		}
	}
	amount := 1
	if q.ID == saltWrit && n == 0 {
		f.prepareSaltCeasefire()
		if site == j.Steps[1].Site {
			amount = q.Goal
		}
	}
	f.questItem(q.Event, amount)
	f.Progress.Message = q.ReturnNote
	if n+amount < q.Goal {
		f.Progress.Message = f.saltStep(*j, n+amount).Task
	}
	if q.ID == saltWrit && n == 0 && amount == 1 {
		if f.Marks[saltSettlement] == 1 {
			f.Progress.Message = d.Coaxed
		} else {
			f.Progress.Message = d.Paid
		}
	}
}
