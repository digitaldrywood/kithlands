package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	bottleCrew = "yard:bottles"
	bottlePaid = "yard:packed"
)

type bottleRun struct {
	open bool
	Cage struct {
		Check, Leave, Refill, Handed, Water string
		Count                               int
		Shares                              [2]string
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
	if len(b.Crews) != 2 || len(b.Water) != 2 || len(b.Tags) != 2 || slices.Contains(b.Water, "") || slices.Contains(b.Tags, "") || b.Tags[0] == b.Tags[1] || b.Crews[0].Item == b.Crews[1].Item || slices.Contains([]string{b.Send, b.Sign, b.Split, b.Packed}, "") || strings.Count(b.Offer, "%s") != 1 || strings.Count(b.Ticket, "%s") != 1 {
		return fmt.Errorf("invalid bottle shipment")
	}
	d := b.Cage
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
	}
	return end, f.bottleList(false)
}

func (f *fieldSession) bottleList(water bool) string {
	b := &f.secondToll.coal.Yard.Bottles
	var items []string
	for i, v := range b.Crews {
		n := f.bottleUnits(i, water)
		if n > 0 {
			items = append(items, fmt.Sprintf("%s ×%d", f.material(v.Item).Name, n))
		}
	}
	if water {
		items = append(items, fmt.Sprintf("%s ×%d", f.material(b.Cage.Water).Name, b.Cage.Count))
	}
	return strings.Join(items, " + ")
}

func (f *fieldSession) bottleUnits(i int, water bool) int {
	b := &f.secondToll.coal.Yard.Bottles
	crew, roof := f.Marks[bottleCrew], f.Marks[choirRoof]
	n := 0
	if i+1 == crew {
		n++
	}
	if i+1 == roof && !water || i+1 != roof && f.Marks[ferraCaught] == 1 {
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
	add("parcel:keep", f.bottleList(false))
	add("parcel:fill", f.bottleList(true))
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
	if verb == "parcel:keep" || verb == "parcel:fill" {
		f.collectBottles(choirReturn, verb == "parcel:fill")
	}
}

func (f *fieldSession) packBottles() { f.collectBottles(coalHome, false) }

func (f *fieldSession) collectBottles(site string, water bool) {
	if !f.near(f.place(site)) || f.inBattle() || !f.cageShipment() {
		return
	}
	b := &f.secondToll.coal.Yard.Bottles
	for i, v := range b.Crews {
		f.give(v.Item, f.bottleUnits(i, water))
	}
	if water {
		f.give(b.Cage.Water, b.Cage.Count)
	}
	f.questItem(bottlePaid, 1)
	f.Progress.Message = fmt.Sprintf(b.Cage.Handed, f.bottleList(water))
	f.detourHost = site
}
