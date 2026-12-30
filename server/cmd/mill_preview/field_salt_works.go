package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	worksPrefix  = "toll_pier_works_"
	worksTable   = worksPrefix + "table"
	worksEnd     = "salt_shares"
	worksCrawler = "works_gleam"
	worksAppeal  = "works:appeal"
	worksProven  = "works:proven"
)

type saltWorks struct {
	bridle                              bridleJob
	rescue                              sailRescue
	undertow                            pumpworks
	still                               saltStill
	Haul                                wetHaul
	Parcel                              pilotParcel
	thrush                              thrushFlight
	Jobs                                []worksJob
	Shares                              []worksShare
	Accounts                            []worksAccount
	Withdraw, Payment, Market, Purchase string
}

type worksJob struct {
	riverJob
	Resource, Source, Donate, Hint string
}

type worksAccount struct {
	Offer, Receipt string
	Step           riverStep
	Price          int
}

type worksShare struct {
	Item, Reward string
	Price        int
}

func (f *fieldSession) initSaltWorks(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_works.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.works
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 4 || len(d.Shares) != 2 || len(d.Accounts) != len(d.Shares) || d.Withdraw == "" || d.Payment == "" || d.Market == "" || d.Purchase == "" {
		return fmt.Errorf("incomplete Shares")
	}
	if f.wild.Resources == nil {
		f.wild.Resources = make(map[string]string)
	}
	prev := ""
	for i, id := range []string{"salt_pans", "salt_roof", "salt_glare", worksEnd} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.Benefit == "" || q.ReturnNote == "" || q.Level != [4]int{11, 12, 12, 13}[i] || q.Gold < 0 || q.XP < 1 || len(j.Steps) != [4]int{3, 3, 3, 2}[i] {
			return fmt.Errorf("invalid saltworks contract %s", id)
		}
		q.After, q.Event, q.Goal = prev, "works:"+id, len(j.Steps)
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		if id != worksEnd {
			if j.Resource == "" || j.Source == "" || f.wild.Resources[j.Resource] != "" {
				return fmt.Errorf("invalid Shares resource %s", j.Resource)
			}
			f.wild.Resources[j.Resource] = j.Source
		}
		prev = id
	}
	if err := f.initUndertow(dir); err != nil {
		return err
	}
	if err := f.initSaltStill(dir); err != nil {
		return err
	}
	if err := f.initBridle(dir); err != nil {
		return err
	}
	if err := f.initStitch(dir); err != nil {
		return err
	}
	if err := f.initThrush(dir); err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{"saltworks", b})
}

func (f *fieldSession) checkSaltWorks() error {
	if err := f.secondToll.works.Haul.check(f); err != nil {
		return err
	}
	if err := f.checkParcel(); err != nil {
		return err
	}
	if err := f.checkUndertow(); err != nil {
		return err
	}
	if err := f.checkThrush(); err != nil {
		return err
	}
	d := &f.secondToll.works
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing pan keeper")
		}
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, worksPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) > 2 || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) == 2 && s.Retry == "" {
				return fmt.Errorf("invalid Shares station %s", s.Site)
			}
		}
		if j.Quest.ID == worksEnd {
			continue
		}
		_, ok := f.economy.Nodes[j.Source]
		if !ok || j.Hint == "" || j.Donate == "" || f.place(j.Resource).Kind != f.place(j.Source).Kind || f.wild.Resources[j.Resource] != j.Source {
			return fmt.Errorf("invalid Shares harvest %s", j.Resource)
		}
	}
	for i, s := range d.Shares {
		a := d.Accounts[i]
		step := a.Step
		if a.Offer == "" || a.Receipt == "" || a.Price >= s.Price || a.Price <= f.material(s.Reward).Value || !strings.HasPrefix(step.Site, worksPrefix) || f.place(step.Site).Kind != "toll" || step.Site == worksTable || step.Task == "" || step.Line == "" || step.Retry == "" || len(step.Choices) != 2 || step.Correct < 0 || step.Correct >= 2 {
			return fmt.Errorf("invalid crew account %s", s.Item)
		}
		if f.material(s.Item).ID == "" || f.material(s.Reward).ID == "" || s.Price <= f.material(s.Reward).Value {
			return fmt.Errorf("invalid crew exchange %s", s.Item)
		}
	}
	return nil
}

func (f *fieldSession) worksStation(j *worksJob, n int) riverStep {
	if j.Quest.ID == "salt_roof" && n == 1 {
		return f.haulStep(j.Steps[n])
	}
	if j.Quest.ID == worksEnd && n == 1 {
		d := &f.secondToll.works
		if k := f.Marks[worksAppeal]; k > 0 && k <= len(d.Accounts) && f.Marks[worksProven] == 0 {
			return d.Accounts[k-1].Step
		}
	}
	return j.Steps[n]
}

func (f *fieldSession) tablePrice(i int) int {
	d := &f.secondToll.works
	if f.Marks[worksProven] == i+1 {
		return d.Accounts[i].Price
	}
	return d.Shares[i].Price
}

func (f *fieldSession) worksBook(book []questDef) []questDef {
	d := &f.secondToll.works
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if q.ID == worksEnd && !f.done(bridleQuest) {
			q.ReadyLine += " " + d.bridle.Lead
		}
		if q.ID == d.rescue.Quest.After && !f.done(stitchQuest) {
			q.ReadyLine += " " + d.rescue.Lead
		}
		mirror := q.ID == "salt_glare" && f.Marks[wetLine] == haulWon
		if mirror {
			q.ReadyLine = d.Haul.Thanks
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			s := f.worksStation(&j, n)
			q.To, q.Objective = s.Site, s.Task
			if q.ID == "salt_roof" && n < 2 && f.Marks[wetLine] == 0 && f.done(d.thrush.Quest.ID) {
				if f.Marks[thrushQuiet] > 0 {
					q.Objective += " " + d.thrush.Safe
				} else {
					q.Objective += " " + d.thrush.Hint
				}
			}
			if n == 0 && j.Resource != "" {
				if mirror {
					q.Description, q.Objective = d.Haul.Report, d.Haul.Hint
				} else {
					q.Description += " " + j.Hint
				}
			}
		}
		book = append(book, q)
	}
	book = f.bridleBook(f.stitchBook(f.stillBook(book)))
	return f.undertowBook(f.parcelBook(f.appendThrush(book)))
}

func (f *fieldSession) worksStep(site string) (*worksJob, int) {
	for i := range f.secondToll.works.Jobs {
		j := &f.secondToll.works.Jobs[i]
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal && f.worksStation(j, n).Site == site {
			return j, n
		}
		break
	}
	return nil, 0
}

func (f *fieldSession) worksCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.works
	if site.ID == d.bridle.Swage {
		return f.bridleCard(c, add)
	}
	if strings.HasPrefix(site.ID, stitchPrefix) {
		return f.stitchCard(site, c, add)
	}
	if strings.HasPrefix(site.ID, underPrefix) {
		return f.undertowCard(site, c, add)
	}
	if site.ID == worksCistern && f.canHaul() {
		c.Quest, c.Question, c.Clue = d.Jobs[1].Quest.Name, d.Haul.Question, d.Haul.Warning
		if f.Marks[thrushQuiet] > 0 {
			c.Clue = d.Haul.Quiet
		}
		add("walk", d.Haul.Walk)
		add("haul", d.Haul.Pull)
		return c
	}
	if site.ID == worksTable && f.done(worksEnd) {
		c.Quest, c.Question, c.Clue = d.Jobs[3].Quest.Name, site.Name, fmt.Sprintf(d.Market, f.tablePrice(0), f.tablePrice(1))
		if !f.near(site) {
			return c
		}
		claims := f.ingredientClaims()
		offers := 0
		for k, s := range d.Shares {
			reward := f.material(s.Reward).Name
			if f.count(s.Item) > claims.needed(s.Item) {
				add("swap"+strconv.Itoa(k), fmt.Sprintf(d.Payment, f.material(s.Item).Name, reward))
				offers++
			}
			if price := f.tablePrice(k); f.Gold >= price {
				add("pay"+strconv.Itoa(k), fmt.Sprintf(d.Purchase, price, reward))
				offers++
			}
		}
		if offers == 0 {
			add("leave", d.Withdraw)
		}
		return c
	}
	if f.stillCard(site.ID, c, add) {
		return c
	}
	j, n := f.worksStep(site.ID)
	if i := f.parcelStep(site.ID); i >= 0 && (j == nil || f.Pinned == parcelQuest) {
		return f.parcelCard(i, c, add)
	}
	if j == nil {
		return nil
	}
	s := f.worksStation(j, n)
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if f.Marks["mistake:"+s.Site+":"+strconv.Itoa(n)] > 0 {
		c.Question = s.Retry
	}
	mirror := n == 0 && j.Quest.ID == "salt_glare" && f.Marks[wetLine] == haulWon
	if mirror {
		c.Clue += " " + d.Haul.Hint
		add("mirror", d.Haul.Mirror)
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, k), label)
	}
	if j.Quest.ID == worksEnd && site.ID == worksTable {
		if k := f.Marks[worksProven]; k > 0 && k <= len(d.Accounts) {
			c.Clue = d.Accounts[k-1].Receipt
		} else {
			for i, a := range d.Accounts {
				add("appeal"+strconv.Itoa(i), a.Offer)
			}
		}
	}
	if !mirror && n == 0 && j.Resource != "" {
		c.Clue += " " + j.Hint
		node := f.economy.Nodes[j.Resource]
		if f.hasProfession(node.Profession) && f.count(node.Item) > 0 && f.near(site) && f.count(node.Item) > f.ingredientClaims().needed(node.Item) {
			add("supply", j.Donate)
		}
	}
	return c
}

func (f *fieldSession) worksReply(site, verb string) {
	d := &f.secondToll.works
	f.detourHost = ""
	if site == d.bridle.Swage {
		f.bridleReply(verb)
		return
	}
	if strings.HasPrefix(site, stitchPrefix) {
		if action, ok := strings.CutPrefix(verb, "rescue:"); ok {
			f.stitchReply(site, action)
		}
		return
	}
	if strings.HasPrefix(site, underPrefix) {
		f.undertowReply(site, verb)
		return
	}
	if site == worksCistern && (verb == "walk" || verb == "haul") {
		if f.near(f.place(site)) && f.canHaul() {
			if verb == "haul" {
				f.castNet()
			} else {
				f.Progress.Message = d.Jobs[1].Steps[1].Task
			}
		}
		return
	}
	if strings.HasPrefix(verb, "glass:") {
		f.stillReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "parcel:") {
		f.parcelReply(site, verb)
		return
	}
	if site == worksTable && f.done(worksEnd) {
		for k, s := range d.Shares {
			switch verb {
			case "swap" + strconv.Itoa(k):
				if !f.take(s.Item, 1) {
					return
				}
			case "pay" + strconv.Itoa(k):
				price := f.tablePrice(k)
				if f.Gold < price {
					return
				}
				f.Gold -= price
			default:
				continue
			}
			f.give(s.Reward, 1)
			f.Progress.Message = f.material(s.Reward).Name
			return
		}
		return
	}
	j, n := f.worksStep(site)
	if j == nil {
		return
	}
	s := f.worksStation(j, n)
	if j.Quest.ID == worksEnd && n == 1 && site == worksTable && f.Marks[worksAppeal] == 0 {
		for i, a := range d.Accounts {
			if verb == "appeal"+strconv.Itoa(i) {
				f.questItem(worksAppeal, i+1)
				f.Progress.Message = a.Step.Task
				return
			}
		}
	}
	advance := 1
	if verb == "mirror" && j.Quest.ID == "salt_glare" && n == 0 && f.Marks[wetLine] == haulWon {
		advance = 2
	} else if verb == "supply" {
		node := f.economy.Nodes[j.Resource]
		if n != 0 || !f.hasProfession(node.Profession) || !f.take(node.Item, 1) {
			return
		}
		advance = 2
	} else if verb != fmt.Sprintf("%d:%d", n, s.Correct) {
		f.questItem("mistake:"+site+":"+strconv.Itoa(n), 1)
		f.Progress.Message = s.Retry
		return
	}
	q := j.Quest
	if q.ID == worksEnd && n == 1 && site != worksTable {
		f.questItem(worksProven, f.Marks[worksAppeal])
		f.Progress.Message = j.Steps[n].Task
		return
	}
	f.questItem(q.Event, advance)
	f.Progress.Message = q.ReturnNote
	if next := n + advance; next < q.Goal {
		f.Progress.Message = j.Steps[next].Task
		if site == worksCistern && next == 1 && f.canHaul() {
			f.detourHost = site
		}
	}
}

func (f *fieldSession) reflectShutter(e *foeState, flash point, radius float64, flare *patrolStrike) {
	target, farthest := -1, 0.
	for i := range f.Progress.Size {
		at := f.Members[i]
		if at.dist(flash) <= radius || !f.insideImpact(i, e.point, pursuitRange) {
			continue
		}
		if distance := e.dist(at); distance > farthest {
			target, farthest = i, distance
		}
	}
	if target >= 0 {
		f.markCast(e, flare.Name, flare.Windup, flare.Radius, f.Members[target])
	}
}
