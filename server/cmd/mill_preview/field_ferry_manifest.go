package main

import (
	"fmt"
	"slices"
)

const (
	ferryService = "manifest:fenn"
	ferryTest    = "manifest:glass"
	ferryDay     = "manifest:day"
)

type ferryManifest struct {
	Assay                         ferryAssay
	Shop, Line, Trial, Hint, Back string
	Seals                         [3]string
	Correct                       int
	Routes                        [2]ferryShipment
}

type ferryShipment struct {
	Action, Item, Gift, Benefit, Result string
}

func (m *ferryManifest) check(f *fieldSession) error {
	if m == nil || f.place(m.Shop).Kind != "merchant" || m.Correct < 0 || m.Correct >= len(m.Seals) || slices.Contains(m.Seals[:], "") || slices.Contains([]string{m.Line, m.Trial, m.Hint, m.Back}, "") || m.Routes[0].Item == m.Routes[1].Item || m.Routes[0].Gift == m.Routes[1].Gift {
		return fmt.Errorf("invalid ferry manifest")
	}
	if err := m.Assay.check(f); err != nil {
		return err
	}
	for _, r := range m.Routes {
		g := f.material(r.Gift)
		standard, bonus := f.rules.Supplies[r.Item], f.rules.Supplies[r.Gift]
		if _, sold := f.ask(f.economy.Exchange.Markets[m.Shop], r.Item); !sold || r.Action == "" || r.Benefit == "" || r.Result == "" || g.ID == "" || g.Use != f.material(r.Item).Use || g.Value != 0 || bonus.Seconds <= 0 || bonus.Seconds >= standard.Seconds || bonus.Percent != standard.Percent {
			return fmt.Errorf("invalid ferry shipment %q", r.Gift)
		}
		for _, market := range f.economy.Exchange.Markets {
			if market.bid(g) != 0 {
				return fmt.Errorf("resale of ferry shipment %q", r.Gift)
			}
		}
	}
	return nil
}

func (m *ferryManifest) chosen(f *fieldSession) *ferryShipment {
	if i := f.Marks[ferryService] - 1; i >= 0 && i < len(m.Routes) {
		return &m.Routes[i]
	}
	return nil
}

func (m *ferryManifest) card(f *fieldSession, c *councilCard) {
	if r := m.chosen(f); r != nil {
		c.Clue = r.Result + " " + r.Benefit + "\n" + c.Clue
		return
	}
	if a := &m.Assay; f.Marks[ferryService] == ferryAssaySeal {
		c.Clue = a.Result + " " + a.Benefit + "\n" + c.Clue
		return
	} else if s := f.ferryAssayStep(); s != nil {
		c.Quest, c.Clue, c.Question, c.Errand = a.Title, a.Intro, s.Task, nil
		c.Replies = []answer{{ID: "manifest:resume", Label: a.Resume}, {ID: "manifest:cancel", Label: a.Cancel}}
		return
	}
	if step := f.Marks[ferryTest]; step > 0 {
		c.Errand = nil
		c.Clue = m.Trial
		c.Question = m.Routes[1].Benefit
		if step > 1 {
			c.Question = m.Hint
		}
		c.Replies = nil
		for i, label := range m.Seals {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("manifest:seal:%d", i), Label: label})
		}
		c.Replies = append(c.Replies, answer{ID: "manifest:back", Label: m.Back})
		return
	}
	c.Clue = m.Line + "\n" + c.Clue
	c.Replies[0].Label = m.Routes[0].Action
	c.Replies[0].Preview = m.Routes[0].Benefit
	c.Replies = append(c.Replies, answer{ID: "manifest:test", Label: m.Routes[1].Action, Preview: m.Routes[1].Benefit})
	if f.hero(f.conch.Home).Passive.Profession == f.conch.Profession {
		c.Replies = append(c.Replies, answer{ID: "manifest:assay", Label: m.Assay.Offer, Preview: m.Assay.Benefit})
	}
}

func (f *fieldSession) manifestReply(c *councilCard, action string) {
	d := f.story(c.HeroID)
	m := d.Chronicle.Manifest
	if m == nil || f.soloID() != d.ID || f.Chapters[d.ID] != homecoming || !f.near(f.place(d.stepID(homecoming))) || f.Marks[ferryService] != 0 || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	switch action {
	case "reply:manifest:assay", "reply:manifest:resume":
		if f.Marks[ferryAssayTrail] == 0 {
			f.questItem(ferryAssayTrail, 1)
		}
		f.meeting = questMeeting{}
		f.Progress.Message = f.ferryAssayStep().Task
	case "reply:manifest:cancel":
		f.clearAssay()
	case "reply:manifest:test":
		f.Marks[ferryTest] = 1
	case "reply:manifest:back":
		delete(f.Marks, ferryTest)
	case fmt.Sprintf("reply:manifest:seal:%d", m.Correct):
		delete(f.Marks, ferryTest)
		f.questItem(ferryService, 2)
	default:
		f.Marks[ferryTest] = 2
	}
	f.dirty = true
}

func (f *fieldSession) ferryDelivery(vendor string) *ferryShipment {
	if f.Marks[ferryService] == 0 || !f.completedOrigin("fenn") {
		return nil
	}
	m := f.story("fenn").Chronicle.Manifest
	if m != nil && vendor == m.Shop {
		return m.chosen(f)
	}
	return nil
}

func (f *fieldSession) ferryOffer(r *ferryShipment) string {
	if f.Marks[ferryDay] >= f.provisionDay() {
		return "Ferry delivery collected. Next shipment tomorrow."
	}
	return r.Benefit
}

func (f *fieldSession) deliverFerry(vendor, item string) {
	r := f.ferryDelivery(vendor)
	if r == nil || r.Item != item || f.Marks[ferryDay] >= f.provisionDay() {
		return
	}
	f.give(r.Gift, 1)
	f.Marks[ferryDay] = f.provisionDay()
	f.Progress.Message += " · Ferry delivery: " + f.material(r.Gift).Name
}
