package main

import (
	"fmt"
	"strings"
)

const (
	packetOrder = "packet-order"
	packetGrip  = "packet-grip"
	packetBack  = "packet-back"
)

func (d sailclothOrder) checkCounter() error {
	b := d.Counter
	if b.Receipt == "" || b.Back == "" || strings.Count(b.Later, "%") != 1 || !strings.Contains(b.Later, "%d") {
		return fmt.Errorf("incomplete packet counter")
	}
	for _, label := range []string{b.Weapon, b.Grip} {
		if strings.Count(label, "%") != 2 || !strings.Contains(label, "%d") || strings.Index(label, "%s") <= strings.Index(label, "%d") {
			return fmt.Errorf("invalid packet price")
		}
	}
	return nil
}

func (f *fieldSession) packetService() string {
	if !f.shoalPermit() || f.done(shoalPass) || !f.done("salt_wages") {
		return ""
	}
	if f.mintOrderOpen() && !f.hasMintWeapon() {
		return packetOrder
	}
	if f.Marks[mintOrdered] != 0 && f.Marks[mintGrip] == 0 && f.hasMintWeapon() {
		return packetGrip
	}
	return ""
}

func (f *fieldSession) packetCounterOffer(c *councilCard, add func(string, string)) {
	d := &f.secondToll.shoals.Outfit
	m := &f.secondToll.mint.Order
	switch f.packetService() {
	case packetOrder:
		add(packetOrder, fmt.Sprintf(d.Counter.Weapon, m.Price, f.material(m.Item).Name))
		f.previewMintOrder(&c.Replies[len(c.Replies)-1], f.hero(f.Lineup[f.Leader]))
	case packetGrip:
		q := f.gripOffer()
		add(packetGrip, fmt.Sprintf(d.Counter.Grip, q.price, f.material(m.Item).Name))
		c.Replies[len(c.Replies)-1].Preview = q.reason
	}
}

func (f *fieldSession) packetCounterCard(c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals
	page := d.Outfit.review
	if f.detourHost != shoalFerry || page == "" || page != f.packetService() {
		return false
	}
	m := &f.secondToll.mint.Order
	switch page {
	case packetOrder:
		c.Quest = m.Name
		f.mintOrderOptions(c, add, packetBack, d.Outfit.Counter.Back)
		c.Clue += " " + fmt.Sprintf(d.Outfit.Counter.Later, d.Jobs[13].Quest.Level)
	case packetGrip:
		c.Quest = m.Grip.Name
		f.gripOptions(c, add, packetBack, d.Outfit.Counter.Back)
	}
	return true
}

func (f *fieldSession) packetCounterReply(verb string) bool {
	d := &f.secondToll.shoals.Outfit
	if verb != packetOrder && verb != packetGrip && d.review != packetOrder && d.review != packetGrip {
		return false
	}
	page := d.review
	d.review = ""
	if !f.near(f.place(shoalFerry)) || f.inBattle() {
		return true
	}
	service := f.packetService()
	switch {
	case service != "" && verb == service:
		d.review = verb
		f.detourHost = shoalFerry
	case verb == packetBack:
		f.secondToll.mint.Order.Grip.review = ""
		f.detourHost = shoalFerry
	case page == packetOrder && service == page:
		f.placeMintOrder(verb, d.Counter.Receipt)
	case page == packetGrip && service == page:
		f.fitMintGrip(verb, shoalFerry)
		if f.detourHost == shoalFerry {
			d.review = packetGrip
		}
	}
	return true
}
