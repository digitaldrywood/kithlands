package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	bottleCrew = "yard:bottles"
	bottlePaid = "yard:packed"
	bottleSlip = "yard:slip"
)

type fitterParcel struct {
	Item   string
	Count  int
	Report [2]string
}

type bottleRun struct {
	Slip struct {
		Offer, Forward, Return, Route, Ready string
	}
	open bool
	Cage struct {
		Check, Leave, Refill, Handed, Water, Trade string
		Fitters                                    [2]fitterParcel
		Count                                      int
		Shares                                     [2]string
	}
	Send, Sign, Offer, Ticket, Packed string
	Water, Tags                       []string
	Crews                             []struct {
		Item, Lower, Secure, Retry, Receipt, Roof, End string
		Units                                          int
	}
	Split string
}

func (b *bottleRun) check(f *fieldSession) error {
	if s := b.Slip; slices.Contains([]string{s.Offer, s.Forward, s.Return, s.Route, s.Ready}, "") {
		return fmt.Errorf("incomplete fitting slip")
	}
	if len(b.Crews) != 2 || len(b.Water) != 2 || len(b.Tags) != 2 || slices.Contains(b.Water, "") || slices.Contains(b.Tags, "") || b.Tags[0] == b.Tags[1] || b.Crews[0].Item == b.Crews[1].Item || slices.Contains([]string{b.Send, b.Sign, b.Split, b.Packed}, "") || strings.Count(b.Offer, "%s") != 1 || strings.Count(b.Ticket, "%s") != 1 {
		return fmt.Errorf("invalid bottle shipment")
	}
	d := b.Cage
	if strings.Count(d.Trade, "%s") != 1 {
		return fmt.Errorf("missing fitters’ offer")
	}
	for _, p := range d.Fitters {
		if p.Item == "" || f.material(p.Item).ID == "" || p.Count < 1 || slices.Contains(p.Report[:], "") {
			return fmt.Errorf("invalid fitters’ parcel")
		}
	}
	if d.Count <= 0 || f.material(d.Water).Use != "Drink" || slices.Contains([]string{d.Check, d.Leave, d.Shares[0], d.Shares[1]}, "") || strings.Count(d.Refill, "%d") != 1 || strings.Count(d.Handed, "%s") != 1 {
		return fmt.Errorf("invalid Soot cage shipment")
	}
	for _, crew := range b.Crews {
		if crew.Units < 1 || f.material(crew.Item).ID == "" || slices.Contains([]string{crew.Lower, crew.Secure, crew.Retry, crew.Receipt, crew.Roof, crew.End}, "") {
			return fmt.Errorf("invalid bottle crew %s", crew.Item)
		}
	}
	return nil
}

func (f *fieldSession) bottleStep(s riverStep, n int) riverStep {
	b := &f.secondToll.coal.Yard.Bottles
	if n == 2 {
		s.Line = b.Water[f.shoalIndex(coalWater)] + " " + b.Send
	} else if n == 3 && f.bottlesSent() {
		k := f.Marks[bottleCrew] - 1
		crew := b.Crews[k]
		s.Task, s.Line, s.Retry = crew.Secure, b.Sign, crew.Retry
		s.Choices, s.Correct = b.Tags, k
	}
	return s
}

func (f *fieldSession) bottlesSent() bool {
	return f.Marks[bottleCrew] == 1 || f.Marks[bottleCrew] == 2
}

func (f *fieldSession) openFittingSlip(site string) bool {
	d := &f.secondToll.coal
	if len(d.Yard.Jobs) < 4 {
		return false
	}
	j := &d.Yard.Jobs[3]
	q := j.Quest
	return site == j.Steps[3].Site && f.bottlesSent() && len(d.Sounding.Jobs) > 0 &&
		f.activeLevel() >= d.Sounding.Jobs[0].Quest.Level && !f.done(q.ID) && f.progress(q) == q.Goal &&
		f.Marks[bottleSlip] == 0 && f.near(f.place(site)) && !f.inBattle() && !f.departed()
}

func (f *fieldSession) bottleShipping(s riverStep) riverStep {
	if !f.bottlesSent() || !f.done("coal_lift") {
		return s
	}
	b := &f.secondToll.coal.Yard.Bottles
	s.Line = b.Crews[f.Marks[bottleCrew]-1].Roof
	return s
}

func (f *fieldSession) bottleReceipt() (string, string) {
	crew, roof := f.Marks[bottleCrew], f.Marks[choirRoof]
	if len(f.rules.Levels) < 19 || !f.bottlesSent() || !f.done("coal_lift") || roof < 1 || roof > 2 {
		return "", ""
	}
	b := &f.secondToll.coal.Yard.Bottles
	end := b.Split
	if crew == roof {
		end = b.Crews[crew-1].End
	}
	if f.Marks[ferraCaught] == 1 {
		end += " " + f.secondToll.coal.Choir.Trolley.Signal.Ferra.Report[roof-1]
	} else if f.Marks[strikerFelt] == coverCrew {
		end += " " + f.secondToll.coal.Choir.Crew.Parcel[roof-1]
	}
	return end, f.bottleList(fitterParcel{})
}

func (f *fieldSession) fitterDelivery() fitterParcel {
	if k := f.Marks[grateResult]; k == grateWon || k == grateCrawl {
		return f.secondToll.coal.Yard.Bottles.Cage.Fitters[k-1]
	}
	return fitterParcel{}
}

func (f *fieldSession) fitterReport() string {
	if roof := f.Marks[choirRoof]; roof == 1 || roof == 2 {
		report := f.fitterDelivery().Report[roof-1]
		if f.Marks[rescueSeal] == grateParcel {
			report += " " + f.secondToll.mint.Board.Guild.Kiln
		}
		return report
	}
	return ""
}

func (f *fieldSession) bottleList(trade fitterParcel) string {
	b := &f.secondToll.coal.Yard.Bottles
	var items []string
	for i, v := range b.Crews {
		n := f.bottleUnits(i, trade.Count > 0)
		if n > 0 {
			items = append(items, fmt.Sprintf("%s ×%d", f.material(v.Item).Name, n))
		}
	}
	if trade.Count > 0 {
		items = append(items, fmt.Sprintf("%s ×%d", f.material(trade.Item).Name, trade.Count))
	}
	return strings.Join(items, " + ")
}

func (f *fieldSession) bottleUnits(i int, exchange bool) int {
	b := &f.secondToll.coal.Yard.Bottles
	crew, roof := f.Marks[bottleCrew], f.Marks[choirRoof]
	n := 0
	if i+1 == crew {
		n++
	}
	if i+1 == roof && !exchange || i+1 != roof && f.extraFelt() {
		n++
	}
	return n * b.Crews[i].Units
}

func (f *fieldSession) bottleCard(c *councilCard, add func(string, string)) {
	if !f.done("coal_roof") {
		return
	}
	end, items := f.bottleReceipt()
	if end == "" {
		return
	}
	b := &f.secondToll.coal.Yard.Bottles
	c.Clue = end
	if f.Marks[bottlePaid] == 0 {
		add("parcel", fmt.Sprintf(b.Offer, items))
	} else {
		c.Clue += " " + b.Packed
	}
}

func (f *fieldSession) cageShipment() bool {
	if !f.done("coal_roof") || f.Marks[bottlePaid] != 0 {
		return false
	}
	_, items := f.bottleReceipt()
	return items != ""
}

func (f *fieldSession) cageParcel(c *councilCard, add func(string, string)) {
	b := &f.secondToll.coal.Yard.Bottles.Cage
	c.Question = b.Check
	c.Clue = b.Shares[f.shoalIndex(choirRoof)] + " " + fmt.Sprintf(b.Refill, f.count(b.Water))
	add("parcel:keep", f.bottleList(fitterParcel{}))
	add("parcel:fill", f.bottleList(fitterParcel{Item: b.Water, Count: b.Count}))
	if kit := f.fitterDelivery(); kit.Count > 0 {
		c.Clue += " " + fmt.Sprintf(b.Trade, f.material(kit.Item).Name)
		label := f.bottleList(kit)
		if f.bandageRequirement(kit.Item) > f.secondarySkill("First Aid") {
			label = f.bandageHint(kit.Item) + " · " + label
		}
		add("parcel:fitters", label)
	}
	add("parcel:back", b.Leave)
}

func (f *fieldSession) cageShipmentReply(verb string) {
	if !f.near(f.place(choirReturn)) || f.inBattle() || !f.cageShipment() {
		return
	}
	b := &f.secondToll.coal.Yard.Bottles
	f.detourHost = choirReturn
	if verb == "parcel:open" {
		b.open = true
		return
	}
	if !b.open {
		return
	}
	b.open = false
	switch verb {
	case "parcel:keep":
		f.collectBottles(choirReturn, fitterParcel{})
	case "parcel:fill":
		f.collectBottles(choirReturn, fitterParcel{Item: b.Cage.Water, Count: b.Cage.Count})
	case "parcel:fitters":
		if kit := f.fitterDelivery(); kit.Count > 0 {
			f.collectBottles(choirReturn, kit)
		}
	}
}

func (f *fieldSession) packBottles() { f.collectBottles(coalHome, fitterParcel{}) }

func (f *fieldSession) collectBottles(site string, trade fitterParcel) {
	if !f.near(f.place(site)) || f.inBattle() || !f.cageShipment() {
		return
	}
	b := &f.secondToll.coal.Yard.Bottles
	for i, v := range b.Crews {
		f.give(v.Item, f.bottleUnits(i, trade.Count > 0))
	}
	if trade.Count > 0 {
		f.give(trade.Item, trade.Count)
	}
	f.questItem(bottlePaid, 1)
	f.Progress.Message = fmt.Sprintf(b.Cage.Handed, f.bottleList(trade))
	f.detourHost = site
}
