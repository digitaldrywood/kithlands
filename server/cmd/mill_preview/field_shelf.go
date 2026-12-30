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
	shelfPrefix = "toll_pier_shelf_"
	shelfSail   = shelfPrefix + "sail"
	shelfBack   = shelfPrefix + "back"
	shelfFire   = shelfPrefix + "fire"
	shelfRope   = "shelf:rope"
	shelfNight  = "shelf:night"
	shelfWatch  = "shelf_watch"
)

type lanternShelf struct {
	Frontier  frontierLevels
	Errands   struct{ Dam, Wick string }
	Habitat   habitat
	Circle    streetCircle
	Tradition tradition
	Bell      shelfBellDef
	Yard      tallowYard
	Mere      shelfMere
	Kite      shelfKite
	Haven     shelfHavenDef
	Nets      shelfNetsDef
	Whale     whaleTale
	Post      shelfPostDef
	Rudder    shelfRudderDef
	Pump      shelfPumpDef
	Tow       shelfTowDef
	Shelf     struct {
		fieldRect
		Name, Anchor string
		South        float64
	}
	Jobs                                                            []coalJob
	Testimony, Victims, Rescue, Voices, Endings, Benefits           []string
	Observations                                                    [][]string
	Locked, Cross, Back, Freight, Hide, Leave, Plot, Fight, Reroute string
}

func (f *fieldSession) initShelf(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_shelf.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.shelf
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 33 || len(d.Jobs[3].Reverse) != 2 || len(d.Jobs[1].Reverse) != 3 || len(d.Observations) != 2 || d.Shelf.Anchor != shelfBack || d.Shelf.South != d.Shelf.Z+d.Shelf.D/2 || slices.Contains([]string{d.Errands.Dam, d.Errands.Wick, d.Shelf.Name, d.Locked, d.Cross, d.Back, d.Freight, d.Hide, d.Leave, d.Plot, d.Fight, d.Reroute}, "") {
		return fmt.Errorf("incomplete Lantern Shelf")
	}
	for _, a := range [][]string{d.Testimony, d.Victims, d.Rescue, d.Voices, d.Endings, d.Benefits, d.Observations[0], d.Observations[1]} {
		if len(a) != 2 || slices.Contains(a, "") {
			return fmt.Errorf("missing shelf bearing or outcome")
		}
	}
	prev := diveFinal
	for i, id := range []string{"shelf_parallax", "shelf_sling", shelfWatch, "shelf_trace", "shelf_wing", "shelf_stays", "shelf_reply", shelfBell, "shelf_wick", "shelf_print", "shelf_screen", "shelf_tar", tallowFinished, "shelf_weir", "shelf_sort", "shelf_dam", mereFinish, "shelf_plume", "shelf_echoes", "shelf_whistle", kiteQuest, "shelf_manifest", "shelf_sound", "shelf_trim", "shelf_run", shelfHaven, "shelf_bowls", "shelf_creel", shelfDividend, shelfWhale, shelfPost, shelfKnock, shelfDecoy} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != 20 || q.XP <= 0 || q.Gold < 1 || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" || len(j.Steps) != [33]int{3, 3, 2, 2, 2, 3, 2, 2, 2, 4, 2, 2, 2, 2, 4, 2, 3, 2, 3, 2, 2, 2, 3, 2, 3, 2, 3, 3, 3, 3, 3, 4, 5}[i] {
			return fmt.Errorf("invalid shelf job %s", id)
		}
		if i == yardFirst || i == mereFirst || i == kiteFirst || i == netBowls || id == shelfWhale || id == shelfKnock {
			prev = shelfWatch
		}
		if i == havenList || id == shelfPost {
			prev = shelfBell
		}
		q.After, q.Event, q.Goal = prev, "signal:"+id, len(j.Steps)
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	q := &d.Pump.Quest
	q.After, q.Event, q.Goal = shelfWatch, "signal:"+q.ID, 5
	q.To, q.Objective = d.Pump.Branches[0].Site, d.Pump.Branches[0].Task
	t := &d.Tow.Quest
	t.After, t.Event, t.Goal, t.To = shelfDividend, "signal:"+t.ID, 3, d.Tow.Capstan
	return f.mergeRealms(realmLayer{"shelf", b})
}

func (f *fieldSession) inShelf(p point) bool {
	r := f.secondToll.shelf.Shelf
	return r.W > 0 && r.inside(p)
}
func (f *fieldSession) checkShelf() error {
	d := &f.secondToll.shelf
	if len(d.Jobs) == 0 {
		return nil
	}
	if f.place(shelfSail).Kind != "toll" || !f.wild.Reach.inside(f.place(shelfSail).point) || f.place(shelfBack).Kind != "toll" || !f.inShelf(f.place(shelfBack).point) || f.place("shelf_inn").Kind != "rest" {
		return fmt.Errorf("missing shelf landing")
	}
	for i, j := range d.Jobs {
		if h := f.place(j.Quest.NPC); h.Kind != "npc" || !f.inShelf(h.point) {
			return fmt.Errorf("missing shelf keeper")
		}
		if j.Quest.ID == shelfWhale {
			if err := f.checkWhale(j, d.Whale, shelfCarver, f.inShelf); err != nil {
				return err
			}
			continue
		}
		for _, s := range slices.Concat(j.Steps, j.Reverse) {
			site := f.place(s.Site)
			if site.Kind != "toll" || !f.inShelf(site.point) || !strings.HasPrefix(site.ID, shelfPrefix) || s.Task == "" || s.Line == "" || len(s.Choices) > 2 && (i != yardScreen || s.Site != shelfPrefix+"screen") || s.Correct < 0 || s.Correct >= len(s.Choices) || slices.Contains(s.Choices, "") {
				return fmt.Errorf("bad shelf stop %s", s.Site)
			}
		}
		if i == 1 {
			for k, id := range []string{"shelf_gust", "shelf_squall"} {
				if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
					return p.ID == id && p.Level == 20 && p.dist(f.place(j.Reverse[k+1].Site).point) < 5
				}) {
					return fmt.Errorf("missing shelf guard %s", id)
				}
			}
		}
	}
	if err := f.checkNets(); err != nil {
		return err
	}
	if err := f.checkHaven(); err != nil {
		return err
	}
	if err := f.checkKite(); err != nil {
		return err
	}
	if err := f.checkMere(); err != nil {
		return err
	}
	if err := f.checkTallow(); err != nil {
		return err
	}
	if err := f.checkShelfTow(); err != nil {
		return err
	}
	if err := f.checkShelfPump(); err != nil {
		return err
	}
	if err := f.checkRudder(); err != nil {
		return err
	}
	if err := f.checkShelfPost(); err != nil {
		return err
	}
	if err := f.checkShelfBell(); err != nil {
		return err
	}
	return f.expandWildChart("shelf", d.Shelf.South)
}

func (f *fieldSession) shelfDirection(row *journalEntry, pos point) bool {
	on := f.inShelf(pos)
	if !strings.HasPrefix(row.ID, "shelf_") {
		if on {
			row.Local = false
			row.via(f.place(shelfBack))
		}
		return on
	}
	row.Region = f.secondToll.shelf.Shelf.Name
	row.Local = on
	switch {
	case on:
	case f.wild.Reach.inside(pos):
		row.via(f.place(shelfSail))
	case f.inMint(pos):
		row.via(f.place(mintReturn))
	case f.inCoal(pos):
		return f.coalDirection(row, pos)
	case f.inShoals(pos):
		return f.shoalDirection(row, pos)
	default:
		f.routeToWildSite(row, f.place("salt_back"))
	}
	return true
}

func (f *fieldSession) shelfLight() int { return int(f.Seed & 1) }
func (f *fieldSession) shelfStep(i, n int) riverStep {
	if i == knockJob || i == decoyJob {
		return f.rudderStep(i, n)
	}
	if i == postIndex {
		return f.postStep(n)
	}
	if i == whaleIndex {
		return f.whaleStep(f.secondToll.shelf.Jobs[i], n)
	}
	if i >= netBowls {
		return f.netStep(i, n)
	}
	if i >= havenList {
		return f.havenStep(i, n)
	}
	if i == kiteMimic && n == 1 && f.Marks[kiteTrail] == 2 {
		return f.secondToll.shelf.Jobs[i].Reverse[0]
	}
	if i >= mereFirst {
		return f.secondToll.shelf.Jobs[i].Steps[n]
	}
	if i >= yardFirst {
		return f.tallowStep(i, n)
	}
	if i >= 3 {
		return f.bellStep(i, n)
	}
	d := &f.secondToll.shelf
	j := d.Jobs[i]
	s := j.Steps[n]
	k := f.shelfLight()
	obs := d.Observations[k]
	switch {
	case i == 0 && n < 2:
		s.Line += " " + obs[n]
	case i == 0:
		s.Line = fmt.Sprintf(d.Plot, obs[0], obs[1])
		s.Correct = k
	case i == 1 && n == 0:
		s.Line = d.Victims[k] + " " + s.Line
	case i == 1 && n == 1:
		if f.Marks[shelfRope] == 2 {
			s = j.Reverse[k+1]
		} else if k == 1 {
			s = j.Reverse[0]
		}
	case i == 1 && n == 2:
		s.Line = d.Rescue[f.shoalIndex(shelfRope)] + " " + s.Line
	case i == 2 && n == 0:
		s.Line += " " + obs[0] + " / " + obs[1]
		s.Correct = 1 - k
	}
	return s
}
func (f *fieldSession) shelfBook(book []questDef) []questDef {
	d := &f.secondToll.shelf
	for i, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if q.ID == shelfKnock || q.ID == shelfDecoy {
			f.rudderDetails(&q)
		} else if q.ID == shelfPost {
			run := f.postRun()
			q.Description += " " + run.Opening
			q.ReadyLine, q.Coda, q.Benefit = run.Ending, run.Ending, run.Benefit
		} else if q.ID == shelfWhale {
			f.whaleDetails(&q, d.Whale)
		} else if i >= netBowls {
			f.netDetails(i, &q)
		} else if i >= havenList {
			f.havenDetails(i, &q)
		} else if i >= mereFirst {
			f.mereDetails(i, &q)
		} else if i >= yardFirst {
			f.yardDetails(i, &q)
		}
		if i == 0 {
			q.Description += " " + d.Testimony[f.shoalIndex(diveRuling)]
		}
		if i == 2 {
			q.Description += " " + d.Voices[f.shoalIndex(shelfRope)]
		}
		if i == 3 {
			q.Description += " " + d.Bell.Opening[f.shoalIndex(shelfNight)]
		}
		if i == 6 {
			q.Description += " " + d.Bell.Charts[f.shoalIndex(shelfRope)]
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == shelfBell {
				k := f.shoalIndex(shelfKey)
				q.ReadyLine, q.Coda, q.Benefit = d.Bell.Results[k], d.Bell.Results[k], d.Bell.Rewards[k]
			}
			if i == 2 {
				k := f.shoalIndex(shelfNight)
				ending := d.Endings[k]
				if !f.done("basin_fry") {
					ending += " " + f.basinLead(f.secondToll.basin.Passage.Shelf[k])
				}
				q.ReadyLine, q.Coda, q.Benefit = ending, ending, d.Benefits[k]
			}
		} else {
			s := f.shelfStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			if i == postIndex && !f.postReady(n) {
				q.To = f.postTin(n)
			}
		}
		book = append(book, q)
	}
	return f.keelBook(f.pumpBook(book))
}

func (f *fieldSession) shelfCurrent(site string) (int, int) {
	for i := range f.secondToll.shelf.Jobs {
		q := &f.secondToll.shelf.Jobs[i].Quest
		if f.Marks["accepted:"+q.ID] <= 0 || f.done(q.ID) || !f.done(q.After) {
			continue
		}
		if n := f.progress(*q); n < q.Goal && (site == f.shelfStep(i, n).Site || i == 1 && n == 1 && site == shelfFire) {
			return i, n
		}
	}
	return -1, 0
}

func (f *fieldSession) shelfPass(site, verb string) string {
	switch {
	case strings.HasPrefix(verb, "launch:"):
		dest := strings.TrimPrefix(verb, "launch:")
		if f.launchPass(site, dest) {
			return dest
		}
	case verb == "skiff" && f.skiffAt(site):
		return havenBerth
	case verb == "ferry":
		return f.havenFerry(site)
	case site == shelfSail && verb == "cross" && f.activeLevel() >= 20 && f.done(diveFinal):
		return shelfBack
	case site == shelfBack && verb == "cross":
		return shelfSail
	case verb == "lift" && f.done(shelfBell) && f.Marks[shelfKey] == 2:
		if site == shelfTable {
			return shelfBoard
		}
		if site == shelfBoard {
			return shelfTable
		}
	case !f.done(shelfWatch):
		return ""
	case site == shelfBack && verb == "freight" && f.Marks[shelfNight] == 1:
		return "salt_out"
	case verb == "line" && f.Marks[shelfNight] == 2:
		if site == shelfPrefix+"line" {
			return shelfPrefix + "ladder"
		}
		if site == shelfPrefix+"ladder" {
			return shelfPrefix + "line"
		}
	}
	return ""
}

func (f *fieldSession) shelfCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.shelf
	c.Quest, c.Question = d.Shelf.Name, site.Name
	if f.keelCard(site.ID, c, add) {
		return c
	}
	if f.pumpCard(site.ID, c, add) {
		return c
	}
	if f.launchCard(site.ID, add) {
		return c
	}
	if f.chainCard(site.ID, c, add) {
		return c
	}
	if dest := f.havenFerry(site.ID); dest != "" {
		add("ferry", fmt.Sprintf(d.Haven.Ferry, f.place(dest).Name))
		return c
	}
	if f.shelfStore(site.ID, c, add) || f.bellOffer(site.ID, c, add) {
		return c
	}
	switch site.ID {
	case shelfSail:
		if f.shelfPass(site.ID, "cross") == "" {
			c.Clue = d.Locked
			add("leave", d.Leave)
		} else {
			add("cross", d.Cross)
		}
		return c
	case shelfBack:
		add("cross", d.Back)
		if f.shelfPass(site.ID, "freight") != "" {
			add("freight", d.Freight)
		}
		return c
	}
	if dest := f.shelfPass(site.ID, "line"); dest != "" {
		add("line", fmt.Sprintf(d.Hide, f.place(dest).Name))
		return c
	}
	i, n := f.shelfCurrent(site.ID)
	if i < 0 {
		return nil
	}
	s := f.shelfStep(i, n)
	c.Quest, c.Question, c.Clue = d.Jobs[i].Quest.Name, s.Task, s.Line
	if i == havenRun && n == 0 && !f.canBaitDog() {
		s.Choices = s.Choices[:2]
		c.Clue += " " + d.Haven.Watch.Short
	}
	if f.chainHint(i, n) != "" {
		c.Clue = ""
		add("leave", d.Leave)
		return c
	}
	if i == decoyJob && (n == 2 || n == 3) && f.Marks[scarfActive]&wirePair != 0 {
		c.Clue = d.Haven.Watch.Blocked
		add("leave", d.Leave)
		return c
	}
	if i == decoyJob && n == 3 && f.Marks[launchActive] != 0 {
		c.Clue = ""
		add("leave", d.Leave)
		return c
	}
	if i == postIndex && !f.postReady(n) {
		c.Clue = d.Post.Blocked
		add("leave", d.Leave)
		return c
	}
	switch site.ID {
	case shelfPrefix + "trace":
		if i == 6 && f.shelfErrand(mereRace-1) {
			c.Clue += " " + d.Errands.Dam
		}
	case shelfPrefix + "rope":
		if i == postIndex && f.shelfErrand(yardStall) {
			c.Clue += " " + d.Errands.Wick
		}
	}
	if i == netCreel && f.netCard(n, c, add) {
		return c
	}
	if i == kiteHunt && n == 1 {
		add("leave", d.Leave)
		return c
	}
	if i == 1 && n == 1 {
		if site.ID == shelfFire {
			c.Clue = d.Reroute
			add("reset", d.Reroute)
			return c
		}
		if f.Marks[shelfRope] == 2 {
			id := []string{"shelf_gust", "shelf_squall"}[f.shelfLight()]
			if slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == id && e.HP > 0 }) {
				c.Clue = d.Fight
				add("leave", d.Leave)
				return c
			}
		}
	}
	if id := d.Bell.Guards[site.ID]; id != "" && slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == id && e.HP > 0 }) {
		c.Clue = d.Bell.Wait
		add("leave", d.Leave)
		return c
	}
	if f.Marks["retry:"+site.ID] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	if i == mereSort && n == 0 {
		if spare := f.mereSpare(); spare > 0 {
			add(fmt.Sprintf("fish:%d", spare), d.Mere.Give)
		}
	}
	if i == yardPrint && n == 0 && f.tallowHunter() {
		add("trail", d.Yard.Hunt)
	}
	for k, label := range s.Choices {
		add(f.shelfToken(i, n)+strconv.Itoa(k), label)
	}
	return c
}

func (f *fieldSession) shelfReply(site, verb string) {
	f.detourHost = ""
	if strings.HasPrefix(verb, "tow:") {
		f.keelReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "pump:") {
		f.pumpReply(verb)
		return
	}
	if strings.HasPrefix(verb, "barter:") {
		f.shelfBarter(site)
		return
	}
	if strings.HasPrefix(verb, "buy:") {
		f.buyPierGood(f.secondToll.shelf.Bell.Stock, verb)
		return
	}
	if f.chainReply(site, verb) {
		return
	}
	if dest := f.shelfPass(site, verb); dest != "" {
		landing := f.place(dest)
		f.clearPost()
		f.warpInFormation(landing.point)
		f.Progress.Message = landing.Name
		return
	}
	i, n := f.shelfCurrent(site)
	if i < 0 || verb == "leave" {
		return
	}
	q := f.secondToll.shelf.Jobs[i].Quest
	if i == netCreel && n == 0 && strings.HasPrefix(verb, "bait:") {
		if spare := f.mereSpare(); spare > 0 && verb == fmt.Sprintf("bait:%d", spare) && f.take(f.economy.Nodes[merePool].Item, 1) {
			f.Marks[netBait] = 2
			f.questItem(q.Event, 1)
			f.Progress.Message = f.netStep(i, 1).Task
		}
		return
	}
	if i == mereSort && n == 0 && strings.HasPrefix(verb, "fish:") {
		if spare := f.mereSpare(); spare > 0 && verb == fmt.Sprintf("fish:%d", spare) && f.take(f.economy.Nodes[merePool].Item, 1) {
			f.questItem(q.Event, q.Goal)
			f.Progress.Message = q.ReturnNote
		}
		return
	}
	if verb == "trail" && i == yardPrint && n == 0 && f.tallowHunter() {
		f.questItem(q.Event, 3)
		f.Progress.Message = f.shelfStep(i, 3).Task
		return
	}
	if verb == "reset" && i == 1 && n == 1 && site == shelfFire {
		delete(f.Marks, q.Event)
		delete(f.Marks, shelfRope)
		f.Progress.Message = q.Objective
		f.dirty = true
		return
	}
	s := f.shelfStep(i, n)
	suffix, ok := strings.CutPrefix(verb, f.shelfToken(i, n))
	if !ok {
		return
	}
	k, err := strconv.Atoi(suffix)
	if err != nil || k < 0 || k >= len(s.Choices) {
		return
	}
	if (i == havenSound || i == havenRun) && !f.chainWork(i, n, k) {
		return
	}
	switch {
	case i == decoyJob:
		if !f.decoyWork(q, n, k) {
			return
		}
	case i == postIndex:
		if !f.postReady(n) {
			return
		}
		f.clearPost()
	case i == 1 && n == 0:
		f.Marks[shelfRope] = k + 1
	case i == 2 && n == 1:
		f.Marks[shelfNight] = k + 1
	case i == 5 && n == 0:
		f.Marks[shelfMast] = k + 1
	case i == 6 && n == 0 && f.answerCutter(s, k):
		return
	case i == 7 && n == 1:
		f.Marks[shelfKey] = k + 1
	case i == yardScreen && n == 0:
		if !f.tallowPull(k, s) {
			return
		}
	case i == yardTar && n == 0:
		f.Marks[tallowNets] = k + 1
	case i == kiteMimic && n == 0:
		f.Marks[kiteTrail] = k + 1
	case i == kiteHunt && n == 0:
		f.Marks[kiteActive] = k + 1
		f.revivePatrol(kiteBoss)
	case i == kiteHunt:
		return
	case i == mereRace:
		f.raceCork(n, k)
	case i == yardStall && n == 0:
		f.Marks[tallowTrade] = k + 1
	case i == netCreel && n == 0:
		f.Marks[netBait] = 1
	case i == netCreel && n == 2:
		if !f.creelSafe() {
			f.Progress.Message = f.secondToll.shelf.Nets.Guard
			return
		}
		f.give(f.secondToll.shelf.Nets.Cord, 1)
	case i == netShares && n == 0:
		f.Marks[netTrade] = k + 1
	case i == havenList && n == 1:
		f.Marks[havenLoad] = k + 1
	case i == havenTrim && n == 0:
		if !f.trimLaunch(k) {
			return
		}
	case i == havenFinal && n == 0:
		f.Marks[havenPort] = k + 1
	case k != s.Correct:
		f.questItem("retry:"+site, 1)
		f.Progress.Message = s.Retry
		return
	}
	delete(f.Marks, "retry:"+site)
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.shelfStep(i, n+1).Task
	} else if f.skiffAt(site) {
		f.detourHost = site
	}
}

func (f *fieldSession) shelfErrand(i int) bool {
	q := &f.secondToll.shelf.Jobs[i].Quest
	return f.activeLevel() >= q.Level && f.done(q.After) && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0
}
