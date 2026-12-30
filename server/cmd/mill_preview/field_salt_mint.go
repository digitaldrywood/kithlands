package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	mintPrefix   = "toll_pier_mint_"
	mintLift     = mintPrefix + "lift"
	mintReturn   = mintPrefix + "return"
	mintStart    = "salt_tender"
	mintValve    = "mint:valve"
	mintWages    = "mint:wages"
	mintWarden   = "mint_warden"
	mintSeizer   = "mint_seizer"
	mintCalled   = "mint:called"
	mintCooldown = "mint:cool"
	mintCutter   = "mint_cutlet"
	mintSludge   = "mint_gilt"
	mintKite     = "mint_steam"
	mintSnag     = "mint:snag"
)

type saltMint struct {
	Tally mintTallyPlan
	Pay   wageKit
	Board mintBoard
	Bee   beeFreight
	Brake mintBrake
	Jam   struct{ Crew, Shear, Caught, Fork, West, East string }
	News  struct {
		Orchard, Islands, Lead, Title, Ask, Back, Skiff string
		AshRun, LightRun, Track                         string
		Light, Slate                                    []string
		open                                            bool
	}
	Departure struct {
		Fork, Wagon, Orchard, Paper, Packet, Track            string
		ValeStable, YardStable, Cage, Sluices, Return, Stores string
	}

	TemperGuide struct{ Name, Lead, Task, Reward, Refit, Stamp, Mark string }
	Order       mintOrder
	Dispute     mintDispute
	Stay        householdStay
	Mint        struct {
		fieldRect
		Name string
	}
	Jobs                                                                                           []mintJob
	Quay, Leave, Ride, Slot, Crystal, Below, Above, Need, Closed, Again, Warn, Crack, Recover, Dry string
	Salvage, Paths, Stamps, Payments                                                               []string
	Refund, Debit, Respawn                                                                         int
	Narrow                                                                                         float64
	Phases                                                                                         []fieldPhase
	vented                                                                                         []fieldPhase
}

type mintJob struct {
	riverJob
	Alternate riverStep
}

func (f *fieldSession) initSaltMint(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_mint.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.mint
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if err := d.Board.check(); err != nil {
		return err
	}
	if j := d.Jam; slices.Contains([]string{j.Crew, j.Shear, j.Caught, j.Fork, j.West, j.East}, "") {
		return fmt.Errorf("missing Mint safety line")
	}
	if !d.Brake.valid() {
		return fmt.Errorf("invalid Mint brake")
	}
	news := &d.News
	if strings.Count(news.Skiff, "%d") != 2 || news.AshRun == "" || news.LightRun == "" || strings.Count(news.Track, "%s") != 1 || len(news.Light) != 3 || len(news.Slate) != 3 || slices.Contains(news.Light, "") || slices.Contains(news.Slate, "") || slices.Contains([]string{news.Orchard, news.Islands, news.Lead, news.Title, news.Ask, news.Back}, "") {
		return fmt.Errorf("missing Old Mill ferry news")
	}
	route := d.Departure
	if strings.Count(route.Stores, "%s") != 1 || strings.Count(route.Stores, "%d") != 1 || strings.Count(route.Return, "%d") != 1 || slices.Contains([]string{route.Fork, route.Wagon, route.Orchard, route.Paper, route.Packet, route.Track, route.ValeStable, route.YardStable, route.Cage, route.Sluices}, "") {
		return fmt.Errorf("missing Mint departure directions")
	}
	if len(d.Jobs) != 5 || d.Mint.Name == "" || d.Slot == "" || d.Below == "" || d.Above == "" || d.Need == "" || d.Leave == "" || d.Ride == "" || d.Quay == "" || d.Again == "" || d.Closed == "" || d.Warn == "" || d.Crack == "" || d.Recover == "" || d.Dry == "" || d.Refund < 1 || d.Debit < 1 || d.Respawn < 1 || len(d.Salvage) != 2 || len(d.Paths) != 2 || len(d.Stamps) != 3 || len(d.Payments) != 2 || len(d.Phases) != 3 || d.Narrow <= 0 || d.Phases[2].Radius <= d.Narrow {
		return fmt.Errorf("incomplete Mint")
	}
	d.vented = slices.Clone(d.Phases)
	d.vented[2].Radius -= d.Narrow
	for i, p := range d.Phases {
		if p.Name == "" || p.Release == "" || p.Windup <= 0 || p.Radius <= 0 || p.Interval <= 0 || p.Frequency < 1 || p.Levy.Warning == "" || p.Levy.Aim != [3]string{"threat", "mana", "self"}[i] || p.Threshold <= 0 || i > 0 && p.Threshold >= d.Phases[i-1].Threshold {
			return fmt.Errorf("invalid die %d", i)
		}
	}
	prev := "salt_cove"
	for i, id := range []string{mintStart, "salt_sluices", "salt_payroll", "salt_coiner", "salt_wages"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if len(j.Steps) != [5]int{2, 3, 2, 2, 2}[i] || q.ID != id || q.Level != [5]int{14, 14, 14, 15, 14}[i] || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" || q.Gold < 0 || q.XP <= 0 {
			return fmt.Errorf("invalid Mint job %s", id)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "mint:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		if i != 3 {
			prev = id
		}
	}
	return f.mergeRealms(realmLayer{"mint", b})
}

func (f *fieldSession) inMint(at point) bool { return f.secondToll.mint.Mint.inside(at) }

func (f *fieldSession) checkSaltMint() error {
	d := &f.secondToll.mint
	g := d.TemperGuide
	if slices.Contains([]string{g.Name, g.Lead, g.Task, g.Reward, g.Refit, g.Stamp, g.Mark}, "") {
		return fmt.Errorf("missing directions to receiver")
	}
	if err := f.checkBeeFreight(); err != nil {
		return err
	}
	if err := d.Pay.validate(); err != nil {
		return err
	}
	if err := f.checkMintTally(); err != nil {
		return err
	}
	if err := f.checkMintOrder(); err != nil {
		return err
	}
	if err := f.checkHousehold(); err != nil {
		return err
	}
	if err := f.checkDispute(); err != nil {
		return err
	}
	for _, item := range []string{d.Crystal, d.Salvage[0], d.Salvage[1]} {
		if f.material(item).ID == "" {
			return fmt.Errorf("missing mint reward %s", item)
		}
	}
	if d.Jobs[4].Steps[0].Site != mintPayWindow || f.place(mintLift).Kind != "toll" || f.place(mintReturn).Kind != "toll" || !f.inMint(f.place(mintReturn).point) || f.inMint(f.place(mintLift).point) {
		return fmt.Errorf("missing receiving cage")
	}
	for i, j := range d.Jobs {
		host := f.place(j.Quest.NPC)
		if host.Kind != "npc" || f.inMint(host.point) != (i > 0) {
			return fmt.Errorf("missing assayer %s", host.ID)
		}
		steps := j.Steps
		if i == 1 {
			steps = append(slices.Clip(steps), j.Alternate)
		}
		for _, s := range steps {
			site := f.place(s.Site)
			if !strings.HasPrefix(s.Site, mintPrefix) || site.Kind != "toll" || !f.inMint(site.point) || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid press station %s", s.Site)
			}
		}
	}
	for id, level := range map[string]int{mintWarden: 15, mintSeizer: 14} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id && p.Level == level && f.inMint(p.point) }) {
			return fmt.Errorf("absent mint patrol %s", id)
		}
	}
	q := d.Jobs[3].Quest
	if q.Keepsake == nil || q.Keepsake.Name == "" || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) || f.economy.Drops.QuestSlots[q.ID] != "" && f.economy.Drops.QuestSlots[q.ID] != d.Slot {
		return fmt.Errorf("invalid assayer reward")
	}
	f.economy.Drops.QuestSlots[q.ID] = d.Slot
	return nil
}

func (f *fieldSession) mintDirection(row *journalEntry, pos point) bool {
	inside := f.inMint(pos)
	if !strings.HasPrefix(row.ID, "salt_") {
		if !inside {
			return false
		}
		row.Local = false
		row.via(f.place(mintReturn))
		return true
	}
	id, ok := strings.CutPrefix(row.Action, "use:")
	if !ok {
		id = row.Speaker
	}
	if !strings.HasPrefix(id, mintPrefix) && !strings.HasPrefix(id, "mint_") || id == mintLift {
		if !inside {
			return false
		}
		row.Local = false
		row.Region = f.almanac.Places["reach"].Name
		row.via(f.place(mintReturn))
		return true
	}
	row.Region = f.secondToll.mint.Mint.Name
	row.Local = inside
	if f.wild.Reach.inside(pos) {
		row.via(f.place(mintLift))
		if row.Offer && row.ID == f.secondToll.mint.Jobs[1].Quest.ID {
			row.PartyGuide = f.secondToll.mint.Departure.Sluices
		}
	} else if !inside {
		f.routeToWildSite(row, f.place("salt_back"))
	}
	return true
}

func (f *fieldSession) mintStep(i, n int) riverStep {
	d := &f.secondToll.mint
	j := d.Jobs[i]
	s := j.Steps[n]
	if f.Progress.Size > 1 && n == 0 {
		if i == 0 {
			s.Line += " " + d.Jam.Crew
		}
		if i == 1 && f.Marks[mintSnag] != 0 {
			s.Line = d.Jam.Fork
		}
	}
	if i == 1 && n == 2 {
		if vent := f.mintVent(); vent != nil {
			s.Line += " " + fmt.Sprintf(d.Brake.Trial, f.brakeHint(), vent.Name)
		}
	}
	if i == 1 && n == 1 && f.Marks[mintValve] == 2 {
		return j.Alternate
	}
	if i == 2 {
		return f.householdStep(s, n)
	}
	if i == 3 && n == 0 {
		if k := f.Marks[mintValve]; k == 1 || k == 2 {
			s.Line = d.Paths[k-1] + " " + s.Line
		}
	}
	if i == 4 && n == 1 {
		return f.disputeStep(s)
	}
	if i == 4 && n == 0 {
		s.Line = d.Stamps[f.mintLedger()] + " " + s.Line
		if counter := f.intakeCrew(); counter != nil {
			s.Line += " " + counter.First
		}
	}
	return s
}

func (f *fieldSession) mintLedger() int {
	switch f.Marks[diveRuling] {
	case 1:
		return 0
	case 2:
		return 1
	}
	return 2
}

func (f *fieldSession) mintFork() bool {
	return len(f.secondToll.shoals.Jobs) > 0 && f.done(diveFinal) && !f.done(shoalPass) && f.Marks["accepted:"+shoalPass] == 0
}

func (f *fieldSession) chainHandoff(v *fieldFrame, previous, next questDef) bool {
	if v.Pinned != "" || v.HideObjective || len(f.Recent) == 0 || previous.ID == "" || f.Recent[0].Name != previous.Name || !f.done(previous.ID) {
		return false
	}
	if next.ID == "" || f.done(next.ID) || v.Level < next.Level || f.Marks["accepted:"+next.ID] > 0 {
		return false
	}
	available, free := false, v.Guidance == ""
	for i := range v.Quests {
		q := &v.Quests[i]
		if q.ID == next.ID {
			available = q.Offer && !q.Done
		}
		if q.ID == v.Guidance {
			free = q.Offer && !q.Ready
		}
	}
	if !available || !free {
		return false
	}
	v.Guidance = next.ID
	return true
}

func (f *fieldSession) mintStableNote(v *fieldFrame, action string) string {
	if v.Mount == nil || v.Mount.Owned {
		return ""
	}
	route := &f.secondToll.mint.Departure
	var vendor, hint string
	switch action {
	case "use:roads":
		vendor, hint = "market", route.ValeStable
	case "use:clinker_down":
		vendor, hint = f.secondToll.cargo.Stable, route.YardStable
	default:
		return ""
	}
	offer := f.mountCard(vendor, v.Combat)
	if offer == nil || !offer.AtVendor || offer.BuyBlocked != "" {
		return ""
	}
	return "\n" + fmt.Sprintf(hint, offer.VendorName, offer.Name, offer.Cost, int(math.Round((offer.Speed-1)*100)))
}

func (f *fieldSession) mintLandingWork(v *fieldFrame, entry *questDef) {
	if !f.done(entry.After) || f.done(entry.ID) || f.Marks["accepted:"+entry.ID] > 0 {
		return
	}
	last := f.Recent[0].Name
	night := &f.secondToll.house.Jobs[4].Quest
	shares := &f.secondToll.works.Jobs[3].Quest
	if v.Level >= entry.Level {
		if last == night.Name {
			f.chainHandoff(v, *night, *entry)
		} else if last == shares.Name {
			f.chainHandoff(v, *shares, *entry)
		}
		return
	}
	if last != f.secondToll.sound.Jobs[2].Quest.Name && last != night.Name && last != shares.Name {
		return
	}
	var lead *journalEntry
	free := v.Guidance == ""
	for i := range v.Quests {
		q := &v.Quests[i]
		if q.ID == v.Guidance {
			free = q.Offer && !q.Ready
		}
		if q.Done || !q.Local || q.Level != v.Level || q.ID != night.ID && q.ID != shares.ID {
			continue
		}
		if lead == nil || q.Ready && !lead.Ready || !q.Offer && lead.Offer {
			lead = q
		}
	}
	if lead != nil && (free || v.Guidance == lead.ID) {
		lead.PartyGuide = fmt.Sprintf(f.secondToll.mint.Departure.Return, entry.Level)
		v.Guidance = lead.ID
	}
}

func (f *fieldSession) mintApproach(v *fieldFrame) {
	if len(f.Recent) == 0 || v.Pinned != "" || v.HideObjective {
		return
	}
	sound := &f.secondToll.sound
	jobs := f.secondToll.mint.Jobs
	pos := f.anchor()
	if len(sound.Jobs) == 0 || v.Level < sound.Jobs[0].Quest.Level {
		return
	}
	if f.soundRendezvous(v) {
		return
	}
	if f.wild.Reach.inside(pos) {
		entry := jobs[0].Quest
		f.applyMintEvidence(&entry)
		if entry.After == underJob && (f.chainHandoff(v, f.secondToll.works.undertow.Quest, entry) || f.chainHandoff(v, sound.Jobs[1].Quest, entry)) {
			return
		}
		f.mintLandingWork(v, &entry)
	}
	if !f.inMint(pos) && pos.dist(f.place(sound.Jobs[0].Quest.NPC).point) > 16 {
		return
	}
	for _, link := range [...]struct{ from, to *questDef }{
		{&sound.Jobs[0].Quest, &sound.Jobs[1].Quest},
		{&sound.Jobs[1].Quest, &sound.Jobs[2].Quest},
		{&sound.Jobs[2].Quest, &jobs[0].Quest},
		{&sound.Jobs[3].Quest, &jobs[0].Quest},
		{&sound.Press.Quest, &jobs[0].Quest},
		{&jobs[0].Quest, &jobs[1].Quest},
		{&jobs[1].Quest, &jobs[2].Quest},
		{&jobs[2].Quest, &jobs[4].Quest},
		{&jobs[3].Quest, &jobs[4].Quest},
	} {
		if f.Recent[0].Name == link.from.Name {
			f.chainHandoff(v, *link.from, *link.to)
			return
		}
	}
}

type landingSign struct {
	point
	name string
}

func (f *fieldSession) landAt(name string) {
	f.dockSign = landingSign{f.anchor(), name}
	f.Progress.Message = name
}

func (f *fieldSession) showLanding(v *fieldFrame) {
	sign := f.dockSign
	if sign.name == "" {
		return
	}
	f.dockSign = landingSign{}
	if v.Message != sign.name || v.HideObjective || v.Guidance == "" || f.anchor() != sign.point {
		return
	}
	for _, row := range v.Quests {
		if row.ID != v.Guidance || row.Done {
			continue
		}
		id, ok := strings.CutPrefix(row.Action, "use:")
		if !ok {
			id = row.Speaker
		}
		site := f.place(id)
		if row.Beacon != nil {
			site = *row.Beacon
		}
		if site.Name == "" {
			return
		}
		v.Message += " · " + site.Name
		if !f.near(site) {
			v.Message += fmt.Sprintf(" · %.0f m %s", math.Ceil(sign.dist(site.point)), compassDirection(sign.point, site.point))
		}
		f.Progress.Message = v.Message
		return
	}
}

const (
	millTrail  = "travel:old_mill"
	millLaunch = 1
	millSkiff  = 2
	millPilot  = 3
	millCage   = 4
	millWagon  = 5
)

func (f *fieldSession) startMillGuide(leg int) {
	if f.Marks == nil {
		f.Marks = map[string]int{}
	}
	f.Marks[millTrail] = leg
	f.HideObjective = false
	f.dirty = true
}

func (f *fieldSession) endMillGuide() {
	if f.Marks[millTrail] != 0 {
		delete(f.Marks, millTrail)
		f.dirty = true
	}
}

func millStop(leg int) string {
	switch leg {
	case millLaunch:
		return "salt_back"
	case millPilot:
		return lightReturn
	case millSkiff:
		return "sun_back"
	case millCage:
		return choirReturn
	case millWagon:
		return coalHome
	}
	return ""
}

func (f *fieldSession) guideToMill(v *fieldFrame) {
	stop := millStop(f.Marks[millTrail])
	if stop == "" {
		return
	}
	site := f.place(stop)
	if site.ID == "" || f.anchor().dist(site.point) > 32 {
		f.endMillGuide()
		return
	}
	if v.HideObjective {
		return
	}
	guide := &journalEntry{ID: millTrail, Name: f.secondToll.coal.MillTitle, Local: true}
	guide.via(site)
	guide.Objective = site.Name
	v.MillGuide = guide
	v.Guidance = "@mill"
	for i, option := range v.Nearby {
		if option.ID == stop {
			copy(v.Nearby[1:i+1], v.Nearby[:i])
			v.Nearby[0] = option
			break
		}
	}
}

func (f *fieldSession) quayArrival() {
	if !f.done("coal_roof") && !f.done("shoal_light") {
		return
	}
	skiff, here := f.place("sun_back"), f.anchor()
	f.Progress.Message = fmt.Sprintf(f.secondToll.mint.News.Skiff, int(math.Round(here.Z-skiff.Z)), int(math.Round(here.X-skiff.X)))
}

func (f *fieldSession) quayReturn(v *fieldFrame) {
	if v.Pinned != "" || v.HideObjective {
		return
	}
	pos := f.anchor()
	quay := pos.dist(f.place("salt_out").point) <= 16
	if !quay && pos.dist(f.place("salt_back").point) > 10 {
		return
	}
	var next *journalEntry
	free := false
	for i := range v.Quests {
		q := &v.Quests[i]
		if q.ID == v.Guidance {
			free = q.Offer && !q.Ready && q.Level > 0 && q.Level < v.Level-2
		}
		if q.Done || q.ID == temperRoute || q.Level != v.Level {
			continue
		}
		via := q.Action == "use:salt_out"
		if !quay {
			via = q.Action == "use:"+woodCart || q.Action == "use:"+shelfSail
		}
		if via && (next == nil || q.before(*next, v.Level)) {
			next = q
		}
	}
	if free && next != nil {
		v.Guidance = next.ID
	}
}

func (f *fieldSession) mintDeparture(v *fieldFrame) {
	f.soloAppealLead(v)
	if f.done("shoal_light") || f.done("coal_roof") {
		f.quayReturn(v)
		f.basinHandoff(v)
		f.tallowHandoff(v)
	}
	if !f.done("salt_wages") {
		f.mintApproach(v)
		return
	}
	if !f.mintFork() || f.done("coal_wind") || f.Marks["accepted:coal_wind"] > 0 {
		return
	}
	var orchard, packet, paper, current *journalEntry
	for i := range v.Quests {
		q := &v.Quests[i]
		if q.ID == v.Guidance {
			current = q
		}
		if q.Done || !q.Offer {
			continue
		}
		switch q.ID {
		case "coal_wind":
			orchard = q
		case shoalPass:
			packet = q
		case "shoal_paper":
			paper = q
		}
	}
	route := f.secondToll.mint.Departure
	shore, label := packet, route.Packet
	if shore == nil {
		shore, label = paper, route.Paper
	}
	if orchard == nil || shore == nil {
		return
	}
	orchard.AlternateQuest = &fieldOption{ID: shore.ID, Label: label}
	shore.AlternateQuest = &fieldOption{ID: orchard.ID, Label: route.Orchard}
	stop, via := strings.CutPrefix(shore.Action, "use:")
	guide := route.Track
	if stop == mintReturn {
		guide = route.Cage
		for _, q := range []*journalEntry{shore, orchard} {
			if q.Action == "use:"+mintReturn {
				q.Objective = strings.Replace(q.Objective, q.Label, f.secondToll.mint.Quay, 1)
				q.Label = f.secondToll.mint.Quay
			}
		}
	}
	orchard.PartyGuide, shore.PartyGuide = guide, guide
	supplies := f.mintStableNote(v, shore.Action)
	if stop == "roads" && f.nightPostReady() {
		line := f.reins.Mail.Owned
		if f.Marks[postPaid] == 0 {
			_, price := f.postPrice()
			line = fmt.Sprintf(f.reins.Mail.Hint, price)
		}
		supplies += "\n" + line
	}
	if stop == "roads" && f.mintOrderOpen() && f.canTrackPan() {
		d := &f.secondToll.mint
		supplies += fmt.Sprintf("\nOptional weapon · Track %s · %dg + 1 %s.", d.TemperGuide.Name, d.Order.Price, f.material(d.Order.Item).Name)
	}
	orchard.Description += " " + f.secondToll.mint.News.Orchard + supplies
	shore.Description += " " + f.secondToll.mint.News.Islands + supplies
	if current == nil || !current.Offer || current.Ready || v.Pinned != "" || v.HideObjective {
		return
	}
	if (stop == mintReturn || shore.Local) && len(f.Recent) > 0 {
		last := f.Recent[0].Name
		jobs := f.secondToll.mint.Jobs
		if last == jobs[4].Quest.Name || last == jobs[3].Quest.Name {
			v.Guidance = shore.ID
			return
		}
	}
	onRoad := via && (stop == "roads" || f.wild.Routes[stop] != "")
	if onRoad && (stop != "roads" || !current.Local) || shore.Local && f.anchor().dist(f.place("salt_back").point) < 10 {
		v.Guidance = shore.ID
	}
}

func (f *fieldSession) mintBook(book []questDef) []questDef {
	d := &f.secondToll.mint
	for i, j := range d.Jobs {
		q := j.Quest
		if i == 0 {
			f.applyMintEvidence(&q)
		}
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if i == 2 && f.Marks[householdPaper] != 0 {
				q.ReadyLine = f.stayedHouse() + " " + q.ReadyLine
				q.Coda = f.stayedHouse()
			}
			if k := f.Marks[mintWages]; i == 4 && (k == 1 || k == 2) {
				if !f.done("coal_wind") && f.Marks["accepted:coal_wind"] == 0 {
					q.Coda = d.Departure.Wagon
					if f.mintFork() {
						q.Coda = d.Departure.Fork
					}
				}
				q.ReadyLine += " " + d.Payments[k-1]
				if counter := f.intakeCrew(); counter != nil {
					if f.Marks[underCounter] == k {
						q.ReadyLine += " " + counter.Receipt
					} else {
						q.ReadyLine += " " + f.secondToll.works.undertow.Lost
					}
				}
				if route := f.disputeOutcome(); route != nil {
					q.ReadyLine += " " + route.Receipt
				}
			}
		} else {
			s := f.mintStep(i, n)
			q.To, q.Objective = s.Site, s.Task
			if i == 2 && n == 0 && f.Marks[householdPaper] != 0 {
				q.Description += " " + f.familyLine(d.Stay.Lead)
			}
			if i == 4 {
				if counter := f.intakeCrew(); counter != nil {
					q.Description = f.secondToll.works.undertow.Filed + " " + counter.First
				}
				q.Description += " " + d.Stamps[f.mintLedger()]
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) mintCurrent(id string) (int, int) {
	for i, j := range f.secondToll.mint.Jobs {
		q := j.Quest
		if i == 0 {
			f.applyMintEvidence(&q)
		}
		if !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if n := f.progress(q); n < q.Goal && f.mintStep(i, n).Site == id {
			return i, n
		}
	}
	return -1, 0
}

func (f *fieldSession) mintAccess() bool {
	q := f.secondToll.mint.Jobs[0].Quest
	f.applyMintEvidence(&q)
	return f.done(q.After) && f.activeLevel() >= q.Level && (f.done(q.ID) || f.Marks["accepted:"+q.ID] > 0)
}

func (f *fieldSession) mintCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint
	c.Quest, c.Question = d.Mint.Name, site.Name
	if site.ID == mintPayWindow && f.intakeOpen(site.ID) {
		return f.undertowCard(site, c, add)
	}
	if site.ID == mintAssay {
		return f.mintTallyCard(c, add)
	}
	if f.mintOrderOpen() && site.ID == d.Order.Site {
		return f.mintOrderCard(c, add)
	}
	if site.ID == d.Order.Site && (f.mintRecutOpen() || f.mintStampOpen()) {
		return f.mintRecutCard(c, add)
	}
	if site.ID == d.Jobs[0].Steps[1].Site && f.done("salt_wages") {
		return f.heirloomCard(site.ID, c, add, true)
	}
	if f.gripStation(site.ID) {
		return f.gripCard(c, add)
	}
	if f.disputeCard(site.ID, c, add) {
		return c
	}
	if f.familyShop(site.ID) {
		return f.provisionCard(site, f.familyLine(d.Stay.Shop), c, add)
	}
	if site.ID == mintReturn && f.postReview(site.ID) {
		return f.postCard(site.ID, c, add)
	}
	board := f.canCompareRoads(site.ID)
	if board && d.Board.page != "" && f.detourHost == site.ID {
		return f.mintRoadCard(c, add)
	}
	ride := d.Ride
	tracking := board && !f.HideObjective && (f.Pinned == shoalPass || f.Pinned == "coal_wind")
	if board {
		ride = d.Board.Cage
		if tracking {
			ride = d.Board.TrackingAsh
			if f.Pinned == shoalPass {
				ride = d.Board.TrackingCoast
			}
			if site.ID == mintReturn {
				ride += " " + d.Quay + "."
			}
		}
	}
	switch site.ID {
	case mintLift:
		if !f.mintAccess() {
			c.Clue = d.Need
			add("leave", d.Leave)
		} else {
			c.Clue = ride
			add("descend", d.Below)
			f.trackMintOrder(c, add)
			if board {
				add("compare", f.mintBoardLabel())
			}
		}
		return c
	case mintReturn:
		c.Clue = ride
		add("ascend", d.Above)
		if f.done(d.Jobs[4].Quest.ID) {
			add("quay", d.Quay)
			f.postOffer(add)
			if route := f.disputeOutcome(); route != nil {
				if tracking {
					c.Clue += " " + route.Receipt
				} else {
					c.Clue = route.Receipt
				}
			}
			if f.mintOrderOpen() {
				c.Clue += " " + fmt.Sprintf(d.Order.Lead, d.Order.Price, f.material(d.Order.Item).Name)
				f.trackMintOrder(c, add)
			} else if f.Marks[rescueBillet] == 0 && f.Marks[mintGrip] == 0 && (!board || f.hasMintWeapon()) {
				c.Clue += " " + d.Order.Grip.Lead
			}
			if board {
				add("compare", f.mintBoardLabel())
			}
		}
		return c
	case d.Jobs[3].Steps[0].Site:
		if f.done(d.Jobs[3].Quest.ID) {
			c.Clue = d.Warn
			if left := f.Marks[mintCooldown] - int(f.Elapsed); left > 0 {
				c.Question = fmt.Sprintf(d.Closed, left)
			} else if f.Marks[mintCalled] == 0 {
				add("again", d.Again)
				return c
			}
			add("leave", d.Leave)
			return c
		}
	}
	i, n := f.mintCurrent(site.ID)
	if i < 0 {
		return nil
	}
	j := d.Jobs[i]
	s := f.mintStep(i, n)
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if i == 2 && n == 0 && f.Marks["mint:roll"] == 0 && f.saltGuardAlive(mintSeizer) {
		c.Clue = s.Task
		add("leave", d.Leave)
		return c
	}
	if i == 2 && n == 1 && f.householdPending() {
		for k, label := range s.Choices {
			add(fmt.Sprintf("foil:%d", k), label)
		}
		return c
	}
	if s.Retry != "" && f.Marks["retry:"+site.ID] > 0 {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, k), label)
	}
	return c
}

func (f *fieldSession) mintReply(site, verb string) {
	if site == mintReturn && strings.HasPrefix(verb, "post:") {
		f.postReply(site, verb)
		return
	}
	f.detourHost = ""
	d := &f.secondToll.mint
	if site == mintPayWindow && strings.HasPrefix(verb, "pump:") {
		f.undertowReply(site, verb)
		return
	}
	if site == mintAssay {
		f.mintTallyReply(verb)
		return
	}
	if f.canCompareRoads(site) {
		if strings.HasPrefix(verb, "guild:") {
			f.signGuild(site, verb)
			return
		}
		if strings.HasPrefix(verb, "buy:") {
			if d.Board.page != "compare:stock" || f.inBattle() || f.departed() || !f.near(f.place(site)) {
				return
			}
			for _, b := range f.provisionBundles(site) {
				if verb == b.action(f.Gold) {
					f.buyProvisions(site, verb)
					break
				}
			}
			f.detourHost = site
			return
		}
		switch verb {
		case "send:crane", "send:grate":
			if f.Marks[rescueBillet] != 0 || d.Board.page != "compare:parcel" || f.Marks[mintParcel] != 0 || !f.near(f.place(site)) || f.inBattle() || f.departed() {
				return
			}
			item, route := f.secondToll.shoals.Canvas.Item, craneParcel
			if verb == "send:grate" {
				item, route = f.secondToll.coal.Choir.Grate.Item, grateParcel
			}
			if f.count(item) > f.ingredientClaims().needed(item) && f.take(item, 1) {
				f.questItem(mintParcel, route)
			}
			f.detourHost = site
			return
		case "compare:track:coast", "compare:track:ash":
			if d.Board.page == "compare:coast" && verb == "compare:track:coast" {
				f.journalAction("pin:" + shoalPass)
			} else if d.Board.page == "compare:ash" && verb == "compare:track:ash" {
				f.journalAction("pin:coal_wind")
			}
			d.Board.page = ""
			f.detourHost = site
			return
		case "compare", "compare:guild", "compare:stock", "compare:parcel", "compare:coast", "compare:ash", "compare:back":
			d.Board.page = verb
			if verb == "compare:back" {
				d.Board.page = ""
			}
			f.detourHost = site
			return
		}
	}
	if strings.HasPrefix(verb, "grip:") && f.gripStation(site) {
		f.gripReply(verb)
		return
	}
	if strings.HasPrefix(verb, "restore:") && site == d.Jobs[0].Steps[1].Site && f.done("salt_wages") {
		f.heirloomReply(verb, true)
		return
	}
	if site == d.Order.Site && strings.HasPrefix(verb, "order:") {
		f.mintOrderReply(verb)
		return
	}
	if site == d.Order.Site && strings.HasPrefix(verb, "recut:") {
		f.mintRecutReply(verb)
		return
	}
	if strings.HasPrefix(verb, "foil:") {
		f.matchHouseholdStub(site, verb)
		return
	}
	if strings.HasPrefix(verb, "buy:") && f.familyShop(site) {
		f.buyProvisions(site, verb)
		return
	}
	if strings.HasPrefix(verb, "dispute:") {
		f.disputeReply(site, verb)
		return
	}
	switch verb {
	case "leave":
		return
	case "track-order":
		if (site == mintReturn || site == mintLift) && f.mintOrderOpen() && f.canTrackPan() {
			f.journalAction("pin:" + temperRoute)
			direction := d.TemperGuide.Task
			if site == mintLift {
				direction = d.Below
			}
			f.Progress.Message = d.TemperGuide.Name + " · " + direction
		}
		return
	case "ascend", "descend", "quay":
		dest := mintLift
		if verb == "descend" {
			if !f.mintAccess() {
				return
			}
			dest = mintReturn
		} else if verb == "quay" {
			dest = "salt_out"
		}
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = f.place(dest).Name
		return
	case "again":
		f.mintCall()
		return
	}
	i, n := f.mintCurrent(site)
	if i < 0 {
		return
	}
	j := d.Jobs[i]
	q := j.Quest
	s := f.mintStep(i, n)
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch {
	case i == 0 && n == 1:
		f.questItem("mint:wheel", 1)
		f.prepareMint()
	case i == 1 && n == 0:
		f.questItem(mintValve, k+1)
	case i == 2 && n == 0 && f.Marks[householdPaper] != 0:
		if k == 1 && len(s.Choices) == 2 {
			f.Marks[householdCase] = traceSale
		} else {
			f.Marks[householdCase] = saleLapsed
		}
	case i == 2 && n == 1 && f.householdPending():
		return
	case i == 3:
		if n == 0 {
			f.questItem(q.Event, 1)
			f.mintCall()
		} else {
			f.Progress.Message = d.Warn
		}
		return
	case i == 4 && n == 0:
		f.questItem(mintWages, k+1)
		if f.intakeCrew() != nil && f.Marks[underExit] == k+1 {
			f.questItem(underCounter, k+1)
		}
	case k != s.Correct:
		f.questItem("retry:"+s.Site, 1)
		f.Progress.Message = s.Retry
		return
	case i == 4 && n == 1:
		if award := f.Marks[mintWages]; award == 1 || award == 2 {
			f.give(d.Salvage[award-1], 1)
		}
	}
	if i == 1 && n == 1 {
		delete(f.Marks, mintSnag)
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.mintStep(i, n+1).Task
	}
}

func (f *fieldSession) mintCall() {
	f.questItem(mintCalled, 1)
	f.revivePatrol(mintWarden)
	f.Progress.Message = f.secondToll.mint.Warn
}

func (f *fieldSession) mintDormant(id string) bool {
	return id == mintWarden && f.Marks[mintCalled] == 0 || id == mintCutter && f.Marks["mint:wheel"] != 0
}

func (f *fieldSession) prepareMint() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.mintDormant(e.ID) {
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (f *fieldSession) mintSpec(id string, s *foeSpec) {
	if id != mintWarden {
		return
	}
	d := &f.secondToll.mint
	s.Phases = d.Phases
	if f.Marks[mintValve] == 2 {
		s.Phases = d.vented
	}
}

func (f *fieldSession) mintLine(p patrol) patrol {
	if p.Opener == nil {
		return p
	}
	j := f.secondToll.mint.Jam
	s := *p.Opener
	if p.ID == mintCutter {
		if f.Progress.Size < 2 {
			return p
		}
		s.Warning = j.Shear
	} else {
		valve := f.Marks[mintValve]
		if f.Progress.Size < 2 || f.Marks[mintSnag] == 0 || !(p.ID == mintSludge && valve == 1 || p.ID == mintKite && valve == 2) {
			p.FollowUp = nil
			return p
		}
		s.Warning = j.West
		if valve == 2 {
			s.Warning = j.East
		}
	}
	p.Opener = &s
	return p
}

func (f *fieldSession) mintImpact(e *foeState, cast string, exposed int) {
	if e.ID != mintWarden {
		return
	}
	d := &f.secondToll.mint
	if cast != d.Phases[0].Name && cast != d.Phases[1].Name {
		return
	}
	if exposed == 0 {
		amount := min(e.HP-1, max(1, e.MaxHP*d.Refund/100))
		e.HP -= amount
		f.Progress.Message = fmt.Sprintf(d.Crack, amount)
	} else if f.Marks[mintValve] == 1 {
		f.Progress.Message = d.Dry
	} else {
		amount := min(e.MaxHP-e.HP, max(1, e.MaxHP*d.Debit/100)*exposed)
		e.HP += amount
		f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Kind: "mend", Amount: -amount})
		f.Progress.Message = fmt.Sprintf(d.Recover, amount)
	}
	f.dirty = true
}

func (f *fieldSession) mintDrop(e *foeState, p *lootPile) {
	if e.ID == mintSeizer {
		if i, n := f.mintCurrent(f.secondToll.mint.Jobs[2].Steps[0].Site); i == 2 && n == 0 {
			f.questItem("mint:roll", 1)
		}
		return
	}
	if e.ID != mintWarden || f.Marks[mintCalled] == 0 {
		return
	}
	d := &f.secondToll.mint
	delete(f.Marks, mintCalled)
	f.Marks[mintCooldown] = int(math.Ceil(f.Elapsed)) + d.Respawn
	q := d.Jobs[3].Quest
	if !f.done(q.ID) && f.progress(q) == 1 && f.Marks["accepted:"+q.ID] > 0 {
		f.questItem(q.Event, 1)
	}
	p.Items = append(p.Items, f.lootMaterial(d.Crystal, 2))
}
