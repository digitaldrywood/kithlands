package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	tollReceipts = iota
	tollDock
	tollClaim
)

const (
	tollCrew  = 1
	tollClerk = 2
)

type secondTollDef struct {
	hunts                                                   roadHunts
	basin                                                   whiteBasin
	line                                                    rimeHandrail
	mint                                                    saltMint
	coal                                                    coalArrival
	shelf                                                   lanternShelf
	wood                                                    walkingWood
	shoals                                                  tidalShoals
	sound                                                   saltSound
	works                                                   saltWorks
	house                                                   saltHouse
	dive                                                    saltDive
	salt                                                    saltArrival
	freight                                                 freightRoute
	reeds                                                   reedCrown
	rescue                                                  winterRescue
	cargo                                                   winterCargo
	collar                                                  collarHunt
	nets                                                    ferryNets
	hind                                                    hindCensus
	tern                                                    winterBoat
	walk                                                    ropewalk
	survey                                                  surveyLiftDef
	hearing                                                 tollHearing
	pier                                                    pierSupply
	Greetings, After                                        map[string]string
	Passage                                                 string
	Quests                                                  []shiftQuest
	Accounts                                                []string
	Receipts                                                []tollReceipt
	Compare, Hint, Prints, Sneak, Gate, Crew, Clerk, Ledger string
	Refund                                                  int
	whistle                                                 string
	duplicate                                               string
}

type tollReceipt struct {
	Boat, Cargo, Serial, Place string
}

func (f *fieldSession) initSecondToll(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_second_toll.json"))
	if err != nil {
		return err
	}
	w := &f.secondToll
	if err := json.Unmarshal(data, w); err != nil {
		return err
	}
	if err := f.mergeRealms(realmLayer{"second_toll", data}); err != nil {
		return err
	}
	if len(w.Quests) != 3 || len(w.Accounts) != 3 || len(w.Receipts) != 3 || w.Refund < 1 || w.Compare == "" || w.Hint == "" || w.Prints == "" || w.Sneak == "" || w.Gate == "" || w.Crew == "" || w.Clerk == "" || w.Ledger == "" {
		return fmt.Errorf("invalid toll story")
	}
	for i, id := range []string{"toll_receipts", "toll_dock", "toll_claim"} {
		q := &w.Quests[i]
		if q.ID != id || q.Name == "" || q.Level <= 0 || q.XP <= 0 || q.Hook == "" || q.Finish == "" || q.Goal == "" || q.Reward == "" || i == tollDock && (q.Item == "" || q.Quantity < 1) {
			return fmt.Errorf("invalid toll quest %q", id)
		}
	}
	for _, id := range []string{"toll_crew", "toll_clerk", "toll_papers", "toll_records", "toll_prints", "toll_crates", "toll_gate", "toll_skiff"} {
		if f.place(id).Kind != "toll" {
			return fmt.Errorf("missing toll site %q", id)
		}
	}
	if w.Greetings["toll_skiff"] == "" || w.Greetings["toll_clerk"] == "" || w.Passage == "" {
		return fmt.Errorf("missing toll introduction")
	}
	for _, id := range []string{"toll_skiff", "toll_clerk", "toll_crew"} {
		if w.After[id] == "" {
			return fmt.Errorf("missing toll outcome for %q", id)
		}
	}
	for i, r := range w.Receipts {
		if r.Boat == "" || r.Serial == "" || r.Cargo == "" || r.Place == "" {
			return fmt.Errorf("incomplete receipt %d", i)
		}
		for _, a := range w.Receipts[:i] {
			if a.Serial != r.Serial {
				continue
			}
			if a.Boat != r.Boat || a.Cargo != r.Cargo || a.Place == r.Place || w.duplicate != "" {
				return fmt.Errorf("ambiguous receipt %q", r.Serial)
			}
			w.duplicate = r.Serial
		}
	}
	for _, p := range f.world.Patrols {
		if p.ID == "toll_lookout" && p.Opener != nil {
			w.whistle = p.Opener.Name
		}
	}
	if w.duplicate == "" || w.whistle == "" {
		return fmt.Errorf("missing duplicate or whistle")
	}
	if err := f.initTollHearing(dir); err != nil {
		return err
	}
	if err := f.initPierSupply(dir); err != nil {
		return err
	}
	if err := f.initRopewalk(dir); err != nil {
		return err
	}
	if err := f.initSaltMint(dir); err != nil {
		return err
	}
	if err := f.initCoalArrival(dir); err != nil {
		return err
	}
	if err := f.initShoals(dir); err != nil {
		return err
	}
	if err := f.initWood(dir); err != nil {
		return err
	}
	if err := f.initBasin(dir); err != nil {
		return err
	}
	if err := f.initShelf(dir); err != nil {
		return err
	}
	if err := f.initSaltSound(dir); err != nil {
		return err
	}
	if err := f.initSaltWorks(dir); err != nil {
		return err
	}
	if err := f.initSaltHouse(dir); err != nil {
		return err
	}
	if err := f.initSaltDive(dir); err != nil {
		return err
	}
	if err := f.initSaltArrival(dir); err != nil {
		return err
	}
	if err := f.initFreight(dir); err != nil {
		return err
	}
	if err := f.initReedCrown(dir); err != nil {
		return err
	}
	if err := f.initRimeLine(dir); err != nil {
		return err
	}
	if err := f.initCargo(dir); err != nil {
		return err
	}
	if err := f.initCollar(dir); err != nil {
		return err
	}
	if err := f.initFerryNets(dir); err != nil {
		return err
	}
	if err := f.initHind(dir); err != nil {
		return err
	}
	if err := f.initWinterBoat(dir); err != nil {
		return err
	}
	return f.initWinterRescue(dir)
}

func (f *fieldSession) tollAvailable() bool {
	return f.ExplicitOffers && f.Studies != nil && f.Initiate == "" && f.homelandID() == "" && f.Progress.Size > 0 && !f.beyondGateway(f.anchor())
}

func (f *fieldSession) tollCurrent() (*shiftQuest, int) {
	if f.tollAvailable() {
		for i := range f.secondToll.Quests {
			q := &f.secondToll.Quests[i]
			if !f.done(q.ID) {
				return q, i
			}
		}
	}
	return nil, -1
}

func (f *fieldSession) canPinToll(id string) bool {
	if id == beeTide {
		return f.beeActive()
	}
	q, _ := f.tollCurrent()
	return q != nil && q.ID == id && (f.activeLevel() >= q.Level || f.Marks["accepted:"+id] > 0)
}

func (f *fieldSession) tollGuardActive() bool {
	if f.Marks["accepted:toll_dock"] == 0 || f.done("toll_dock") {
		return false
	}
	step := f.Marks["work:toll_dock"]
	return (step == 1 || step == 2) && f.tollAvailable()
}

func (f *fieldSession) prepareTollLookout() {
	if f.Marks[cargoDefense] == 0 {
		f.endCargo("")
	}
	f.prepareSaltCeasefire()
	f.prepareNettleBell()
	f.hideCollarHound()
	f.prepareReedCrown()
	f.prepareRoost()
	f.prepareWellCombat()
	f.prepareMint()
	f.prepareLightship()
	f.prepareKite()
	f.prepareSow()
	f.prepareSurveyKeeper()
	f.prepareMinn()
	f.prepareBale()
	f.prepareTernWatch()
	f.prepareBounty()
	f.prepareRoadHunts()
	for i := range f.Foes {
		e := &f.Foes[i]
		if (e.ID == stitchWolf || e.ID == stitchWing) && f.stitchDormant(e.ID) || f.undertowDormant(e.ID) || strings.HasPrefix(e.ID, "echoquay_") && f.echoDormant(e.ID) {
			e.HP, e.Chasing, e.Returning = 0, false, false
		}
		if e.ID != "toll_lookout" {
			continue
		}
		if !f.tollGuardActive() {
			e.disengage()
			e.HP = 0
		} else if e.HP == 0 && e.Respawn <= 0 {
			e.disengage()
			e.point = f.world.Patrols[i].point
			e.Returning = false
			e.Status = ""
		}
	}
}

func (f *fieldSession) tollAlarm() {
	if f.tollGuardActive() && f.Marks["work:toll_dock"] == 2 {
		f.Marks["work:toll_dock"] = 1
		f.dirty = true
	}
}

func (f *fieldSession) tollInterrupt(e *foeState) {
	if e.ID != "toll_lookout" || e.Cast != f.secondToll.whistle || !f.tollGuardActive() {
		return
	}
	f.Marks["work:toll_dock"] = 3
	f.questItem("toll:interrupted", 1)
	f.Progress.Message = "Whistle silenced. Lift the latch inside the dry dock."
}

func (f *fieldSession) tollStep(q *shiftQuest, i int) (site, task string, ready bool) {
	if f.Marks["accepted:"+q.ID] == 0 {
		return "toll_crew", "Talk to Skipper Nessa at the mill", false
	}
	n := f.Marks["work:"+q.ID]
	switch i {
	case tollReceipts:
		if n == 0 {
			return "toll_papers", "Compare the receipts on the pier table", false
		}
	case tollDock:
		switch n {
		case 0:
			return "toll_prints", "Inspect the prints just south of Lower spring", false
		case 1:
			return "toll_crates", "Hide behind the dry dock crates or interrupt Dock whistle", false
		case 2, 3:
			return "toll_gate", "Lift the latch west of the crates", false
		}
	case tollClaim:
		if f.Marks["toll:track"] == tollClerk {
			return "toll_clerk", q.Goal, true
		}
		return "toll_crew", q.Goal, true
	}
	return "toll_crew", "Report to Skipper Nessa", true
}

func (f *fieldSession) activeSiteJobs(jobs []coalJob) []int {
	if len(jobs) == 0 {
		return nil
	}
	if f.siteScan != nil {
		if ids, ok := f.siteScan.jobs[&jobs[0]]; ok {
			return ids
		}
	}
	var active []int
	for i := range jobs {
		q := &jobs[i].Quest
		if f.Marks["accepted:"+q.ID] != 0 && !f.done(q.ID) && f.done(q.After) {
			active = append(active, i)
		}
	}
	if f.siteScan != nil {
		f.siteScan.jobs[&jobs[0]] = active
	}
	return active
}

func (f *fieldSession) tollOption(site fieldSite) (option, bool) {
	if strings.HasPrefix(site.ID, "toll_chart_") {
		return option{ID: site.ID, Label: site.Name}, f.surveyLiftCard(site) != nil
	}
	if !f.tollAvailable() {
		return option{}, false
	}
	if strings.HasPrefix(site.ID, "toll_case_") {
		return option{ID: site.ID, Label: site.Name}, f.tollHearingCard(site) != nil
	}
	if strings.HasPrefix(site.ID, "toll_pier_") {
		var card councilCard
		return option{ID: site.ID, Label: site.Name}, f.fillPierCard(site, &card) != nil
	}
	if site.ID == beeDock && f.beeActive() && !f.beeReady() && !f.beeSharedDock() {
		return option{ID: site.ID, Label: f.secondToll.mint.Bee.Load}, true
	}
	if site.Prop == "npc" {
		return option{ID: site.ID, Label: "Talk to " + site.Name}, true
	}
	if q, i := f.tollCurrent(); q != nil {
		target, task, _ := f.tollStep(q, i)
		return option{ID: site.ID, Label: task}, site.ID == target
	}
	return option{ID: site.ID, Label: site.Name}, site.ID == "toll_records" && f.Marks["toll:claimant"] == tollClerk
}

func (f *fieldSession) visitToll(site fieldSite) {
	if _, ok := f.tollOption(site); !ok || !f.near(site) || f.inBattle() {
		return
	}
	f.secondToll.mint.News.open = false
	f.secondToll.mint.Bee.open = false
	f.secondToll.mint.Board.page = ""
	f.secondToll.coal.ShiftLine.open = false
	f.secondToll.coal.Yard.Bottles.open = false
	if d := f.secondToll.coal.Night; d != nil {
		d.open = false
	}
	f.secondToll.mint.Order.Grip.review = ""
	f.secondToll.shoals.Lightship.Cutter.open = false
	f.secondToll.shoals.Outfit.review = ""
	f.detourHost = site.ID
	if strings.HasPrefix(site.ID, thrushPrefix) {
		d := &f.secondToll.works.thrush
		s, i := f.thrushPost(site.ID)
		d.serial++
		d.sound = ""
		if s != nil && (i < 2 && f.progress(d.Quest) == i || i == 2 && f.Marks[thrushQuiet] == 0 && f.activeLevel() >= d.Level) {
			d.sound = s.Calls[f.thrushNest()]
		}
	}
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) tollFrame(frame *fieldFrame) {
	f.thrushFrame(frame)
	frame.FryBank = f.fryBank()
	rig := f.secondToll.cargo.rig.Quest
	frame.RigRescued = rig.ID != "" && (f.done(rig.ID) || f.progress(rig) >= rig.Goal)
	if f.done(storeQuest) {
		d := &f.secondToll.house.stores
		switch {
		case f.done(skiffQuest) || f.progress(d.Rescue.Quest) >= 3:
			frame.SkiffAt = skiffWinch
		case f.progress(d.Rescue.Quest) == 2:
			frame.SkiffAt = d.order(f).Site
		case f.Marks["accepted:"+skiffQuest] > 0:
			frame.SkiffAt = d.Cart
		}
	}
	frame.WillowBed = f.cuttingSite()
	frame.KnockRoute = f.knockDisplay()
	frame.Handline = f.lineView()
	frame.LampLit = f.done(houseCoal) || f.Marks["lanternhook:"+houseCoal] >= 3
	if f.done("winter_light") {
		frame.Tern = f.ternLanding()
		if f.done("winter_verdict") {
			frame.WinterBerth = f.winterBerth()
			if f.Marks["accepted:winter_rescue"] > 0 || f.done("winter_rescue") {
				frame.Manifest = &manifestView{Bank: f.rescueBank(), Safe: f.Marks[safeKey], Boarded: f.Marks[aboardKey], Open: f.done("winter_bell")}
			}
		}
	}
	if !f.tollAvailable() {
		return
	}
	if frame.QuestHosts == nil {
		frame.QuestHosts = map[string]string{}
	}
	f.beeTideJournal(frame)
	for i := range f.secondToll.Quests {
		q := &f.secondToll.Quests[i]
		done := f.done(q.ID)
		offer := f.Marks["accepted:"+q.ID] == 0 && !done
		if offer && f.activeLevel() < q.Level {
			break
		}
		row := journalEntry{ID: q.ID, Name: q.Name, Level: q.Level, Region: f.almanac.Places["vale"].Name, Icon: "quest", Description: q.Goal, Reward: f.journalPrize(q.Level, q.XP, 0, f.watchLoot(q)), Offer: offer, Done: done}
		if i > 0 {
			row.Previous = f.secondToll.Quests[i-1].ID
		}
		if done {
			row.Progress = "Complete"
			row.Description = q.Finish
			if i == tollClaim {
				if f.Marks["toll:claimant"] == tollCrew {
					row.Description += "\n" + f.secondToll.Crew
				} else {
					row.Description += "\n" + f.secondToll.Clerk
				}
			}
			frame.Quests = append(frame.Quests, row)
			continue
		}
		target, task, ready := f.tollStep(q, i)
		row.Action = "use:" + target
		row.Objective, row.Label, row.Ready = task, task, ready
		switch {
		case offer:
			row.Description = q.Hook + "\n" + q.Goal
			if i == tollReceipts {
				row.Description = f.secondToll.hearing.Noon.Flood.Lead + "\n" + row.Description
			}
			frame.QuestHosts["toll_crew"] = "offer"
		case ready:
			frame.QuestHosts[target] = "ready"
			row.TurnIn = f.place(target).Name
			if i == tollClaim {
				frame.QuestHosts["toll_clerk"] = "ready"
				row.TurnIn = "Nessa or Oswin"
				frame.QuestHosts["toll_crew"] = "ready"
			}
		default:
			frame.QuestHosts["toll_crew"] = "active"
		}
		frame.Quests = append(frame.Quests, row)
		break
	}
}

func (f *fieldSession) tollCard() *councilCard {
	c := f.tollBusiness()
	if c != nil && f.detourHost == beeDock && f.beeActive() && !f.beeReady() {
		return f.beeDockCard(c)
	}
	if c == nil || f.detourHost != "toll_crew" || len(f.rules.Levels) < 19 {
		return c
	}
	d := &f.secondToll.mint.News
	var lines []string
	if f.done("shoal_light") {
		lines = append(lines, d.Light[ferryChoice(f.Marks[shoalFirst])])
	}
	if f.done("coal_roof") {
		lines = append(lines, d.Slate[ferryChoice(f.Marks[choirRoof])])
	}
	if len(lines) == 0 {
		return c
	}
	if !d.open {
		c.Replies = append(c.Replies, answer{ID: "toll:toll_crew:news", Label: d.Title})
		return c
	}
	card := &councilCard{Name: c.Name, HeroID: c.HeroID, Quest: d.Ask, Clue: strings.Join(lines, "\n\n"), Replies: []answer{{ID: "toll:toll_crew:back", Label: d.Back}}}
	if f.beeAvailable() {
		return f.beeNewsCard(card)
	}
	if next, why := f.otherMillRoad(); next != nil {
		card.Question = why
		card.Replies = append(card.Replies, answer{ID: "toll:toll_crew:road:" + next.ID, Label: fmt.Sprintf(d.Track, next.Name)})
	}
	return card
}

func (f *fieldSession) otherMillRoad() (*questDef, string) {
	d := &f.secondToll
	if f.done("coal_roof") == f.done("shoal_light") {
		return nil, ""
	}
	first := func(jobs []coalJob) *questDef {
		for i := range jobs {
			q := &jobs[i].Quest
			if q.ID != "shoal_paper" && q.ID != "coal_orr" && !f.done(q.ID) && f.done(q.After) && q.Level <= f.activeLevel() {
				return q
			}
		}
		return nil
	}
	if f.done("coal_roof") {
		return first(d.shoals.Jobs), d.mint.News.LightRun
	}
	if len(d.coal.Jobs) == 0 || f.coalPass() < 0 {
		return nil, ""
	}
	if q := first(d.coal.Jobs); q != nil {
		return q, d.mint.News.AshRun
	}
	for i := range d.coal.Yard.Jobs {
		q := &d.coal.Yard.Jobs[i].Quest
		if !f.done(q.ID) && f.done(q.After) && q.Level <= f.activeLevel() {
			return q, d.mint.News.AshRun
		}
	}
	if q := first(d.coal.Sounding.Jobs); q != nil {
		return q, d.mint.News.AshRun
	}
	return first(d.coal.Choir.Jobs), d.mint.News.AshRun
}

func ferryChoice(k int) int {
	if k < 1 || k > 2 {
		return 0
	}
	return k
}

func (f *fieldSession) tollBusiness() *councilCard {
	site := f.place(f.detourHost)
	if _, ok := f.tollOption(site); !ok || !f.near(site) || f.inBattle() {
		return nil
	}
	if strings.HasPrefix(site.ID, "toll_case_") {
		return f.tollHearingCard(site)
	}
	if strings.HasPrefix(site.ID, "toll_chart_") {
		return f.surveyLiftCard(site)
	}
	if strings.HasPrefix(site.ID, "toll_pier_") {
		return f.pierCard(site)
	}
	w := &f.secondToll
	c := &councilCard{Name: site.Name, HeroID: "alden", Replies: []answer{}}
	option := func(id, label string) {
		c.Replies = append(c.Replies, answer{ID: "toll:" + site.ID + ":" + id, Label: label})
	}
	q, i := f.tollCurrent()
	if q == nil {
		c.Quest = w.Quests[tollClaim].Name
		c.Clue = w.After[site.ID]
		if !f.done(w.hearing.Jobs[0].Quest.ID) {
			c.Question = w.hearing.Follow
		}
		switch {
		case f.Marks["toll:claimant"] == tollCrew && (site.ID == "toll_crew" || site.ID == "toll_skiff"):
			c.Clue = w.Crew
			landing := "toll_skiff"
			if site.ID == "toll_skiff" {
				landing = "toll_crew"
				c.Clue = w.Passage
			}
			option("sail", "Sail to "+f.place(landing).Name+" · Free")
		case site.ID == "toll_clerk" && f.Marks["toll:claimant"] == tollClerk:
			c.Clue = w.Clerk
		case site.ID == "toll_records":
			c.Clue = w.Ledger
			if f.Marks["toll:refund"] == 0 {
				option("refund", fmt.Sprintf("Collect %d gold", w.Refund))
			}
		}
		return c
	}
	clerkCanAccept := site.ID == "toll_clerk" && i == tollClaim && f.Marks["accepted:"+q.ID] > 0
	if greeting := w.Greetings[site.ID]; greeting != "" && !clerkCanAccept {
		c.Place = f.almanac.Places["vale"].Name
		c.Clue = greeting
		return c
	}
	c.Quest = q.Name
	c.Reward = f.journalPrize(q.Level, q.XP, 0, f.watchLoot(q))
	if f.Marks["accepted:"+q.ID] == 0 {
		c.Clue = q.Hook
		if i == tollReceipts {
			c.Clue += " " + w.hearing.Noon.Flood.Lead
			c.Clue += " " + w.Accounts[min(2, max(0, f.Marks["shift_crew"]))]
		}
		c.Question = q.Goal
		if f.activeLevel() < q.Level {
			c.Question = fmt.Sprintf("Requires level %d · %s", q.Level, q.Goal)
			return c
		}
		if i == tollClaim {
			option("accept:"+q.ID+":crew", "Accept · Track Nessa")
			option("accept:"+q.ID+":clerk", "Accept · Track Oswin")
		} else {
			option("accept:"+q.ID, "Accept quest")
		}
		return c
	}
	_, task, ready := f.tollStep(q, i)
	if ready {
		c.Clue = q.Finish
		if i == tollClaim {
			c.Question = "This gives the die away for good."
			if site.ID == "toll_crew" {
				c.Clue = w.Crew
				option("deliver", "Give die · Free boat passage")
			} else {
				c.Clue = w.Clerk
				option("deliver", "Give die · Records room key")
			}
		} else {
			option("finish:"+q.ID, "Complete quest")
		}
		return c
	}
	c.Question = task
	switch site.ID {
	case "toll_papers":
		seen := map[string]bool{}
		for _, r := range w.Receipts {
			c.Clue += fmt.Sprintf("%s · %s · %s · %s\n", r.Place, r.Boat, r.Cargo, r.Serial)
			if !seen[r.Serial] {
				option("compare:"+r.Serial, r.Serial)
				seen[r.Serial] = true
			}
		}
		c.Question = w.Compare
		if f.Marks["toll:retry"] > 0 {
			c.Question += " " + w.Hint
		}
	case "toll_prints":
		c.Clue = w.Prints
		option("follow", "Follow the prints")
	case "toll_crates":
		c.Clue = w.Sneak
		option("hide", "Slip behind the crates")
	case "toll_gate":
		c.Clue = w.Gate
		option("lift", "Open the gate and take the die")
	default:
		c.Clue = q.Goal
	}
	return c
}

func (f *fieldSession) tollReply(c *councilCard, action string) {
	host := f.detourHost
	if strings.HasPrefix(host, "toll_chart_") {
		f.surveyLiftReply(action)
		return
	}
	if strings.HasPrefix(host, "toll_case_") {
		f.tollHearingReply(action)
		return
	}
	if strings.HasPrefix(host, "toll_pier_") {
		f.pierReply(action)
		return
	}
	if c == nil || !strings.HasPrefix(action, "reply:toll:"+host+":") {
		return
	}
	found := false
	for _, r := range c.Replies {
		if action == "reply:"+r.ID {
			found = true
			break
		}
	}
	if !found {
		return
	}
	verb := strings.TrimPrefix(action, "reply:toll:"+host+":")
	if id, ok := strings.CutPrefix(verb, "road:"); ok && host == "toll_crew" {
		f.journalAction("pin:" + id)
		f.detourHost = ""
		return
	}
	if strings.HasPrefix(verb, "bee:") {
		f.beeReply(verb)
		return
	}
	if host == "toll_crew" && (verb == "news" || verb == "back") {
		f.secondToll.mint.Bee.open = false
		f.secondToll.mint.News.open = verb == "news"
		return
	}
	q, i := f.tollCurrent()
	f.detourHost = ""
	if q == nil {
		switch verb {
		case "sail":
			landing := "toll_skiff"
			if host == "toll_skiff" {
				landing = "toll_crew"
			}
			f.warpInFormation(f.place(landing).point)
			f.Progress.Message = "Free passage · " + f.place(landing).Name
		case "refund":
			f.questItem("toll:refund", 1)
			f.Gold += f.secondToll.Refund
			f.Progress.Message = fmt.Sprintf("Duplicate toll refunded · %d gold", f.secondToll.Refund)
		}
		return
	}
	switch {
	case strings.HasPrefix(verb, "accept:"):
		f.questItem("accepted:"+q.ID, 1)
		if strings.HasSuffix(verb, ":clerk") {
			f.questItem("toll:track", tollClerk)
		}
		if !f.HideObjective {
			f.Pinned = q.ID
		}
	case strings.HasPrefix(verb, "compare:"):
		if strings.TrimPrefix(verb, "compare:") != f.secondToll.duplicate {
			f.questItem("toll:retry", 1)
			f.detourHost = host
			f.Progress.Message = f.secondToll.Hint
			return
		}
		f.questItem("work:"+q.ID, 1)
	case verb == "follow" || verb == "hide":
		f.questItem("work:"+q.ID, 1)
		f.prepareTollLookout()
	case verb == "lift":
		if f.Marks["work:toll_dock"] == 2 {
			f.questItem("toll:snuck", 1)
		}
		f.Marks["work:toll_dock"] = 4
		f.questItem("toll:gate", 1)
		f.prepareTollLookout()
	case strings.HasPrefix(verb, "finish:") || verb == "deliver":
		reward := f.watchLoot(q)
		if i == tollClaim {
			if host == "toll_crew" {
				f.questItem("toll:claimant", tollCrew)
				reward = "Free boat passage"
			} else {
				f.questItem("toll:claimant", tollClerk)
				reward = "Records room key"
			}
		}
		f.questItem("done:"+q.ID, 1)
		if f.Pinned == q.ID {
			f.Pinned = ""
		}
		if q.Item != "" {
			f.give(q.Item, q.Quantity)
		}
		xp, training := f.awardQuestXP(q.Level, q.XP)
		f.questReceipt(q.ID, q.Name, xp, 0, reward, training, "")
		f.Progress.Message = q.Name + " · " + reward
		if i == tollReceipts {
			f.Progress.Message += " · " + f.secondToll.pier.barge.Invite
		}
		if i == tollClaim {
			f.Progress.Message += " · " + f.secondToll.hearing.Follow
		}
		return
	}
	_, f.Progress.Message, _ = f.tollStep(q, i)
}
