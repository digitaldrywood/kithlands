package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	rescuePrefix = "toll_pier_rescue_"
	rescueTent   = rescuePrefix + "tent"
	aboardKey    = "rescue:aboard"
	landedKey    = "rescue:landed"
	safeKey      = "rescue:safe"
	firstKey     = "rescue:first"
)

type winterRescue struct {
	Jobs       []questDef
	Capacity   int
	Passengers []struct {
		Name, Line string
		Seats      int
	}
	Load, Land, Unload, Nurse, Purser, Calibrate, Retry string
}

func (f *fieldSession) initWinterRescue(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winter_rescue.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.rescue
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 2 || len(d.Passengers) != 4 || d.Capacity != 3 || d.Load == "" || d.Land == "" || d.Unload == "" || d.Nurse == "" || d.Purser == "" || d.Calibrate == "" || d.Retry == "" {
		return fmt.Errorf("invalid Tern rescue")
	}
	for i, p := range d.Passengers {
		if p.Name == "" || p.Line == "" || p.Seats != 2-i/2 {
			return fmt.Errorf("invalid passenger group %d", i)
		}
	}
	for i, id := range []string{"winter_rescue", "winter_bell"} {
		q := &d.Jobs[i]
		if q.ID != id || q.NPC != "winter_pilot" || q.Level != 8+i {
			return fmt.Errorf("invalid rescue quest %s", id)
		}
		q.After, q.Goal, q.Event = []string{"winter_verdict", "winter_rescue"}[i], []int{6, 2}[i], "tern:"+id
		q.To, q.Objective = f.rescueTarget(i)
	}
	return f.mergeRealms(realmLayer{"winterrescue", b})
}

func (f *fieldSession) rescueBank() string {
	if f.ternLanding() == ternEast {
		return rescuePrefix + "reed"
	}
	return rescuePrefix + "oil"
}

func (f *fieldSession) rescueTarget(i int) (string, string) {
	if i == 0 {
		if f.Marks[landedKey] != 0 {
			return rescueTent, "Report three arrivals at the canvas infirmary."
		}
		if f.Marks[aboardKey] == 0 {
			return f.rescueBank(), "Follow the bank to the dark jetty. Board three passengers."
		}
		return f.rescueBank(), "Fill three places and take the Tern to the quay."
	}
	if f.progress(f.secondToll.rescue.Jobs[1]) > 0 {
		return rescueTent, "Sail back to the quay and set the bell at the infirmary."
	}
	if f.winterBerth() == ternHart {
		return rescuePrefix + "hart", "Sail to the Hartwood berth. Search the haulage locker."
	}
	return rescuePrefix + "smith", "Sail to the forge berth. Search the chain locker."
}

func (f *fieldSession) rescueBook(book []questDef) []questDef {
	for i, q := range f.secondToll.rescue.Jobs {
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		q.To, q.Objective = f.rescueTarget(i)
		if f.done(q.ID) || f.progress(q) >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		}
		book = append(book, q)
	}
	return book
}

func (d *winterRescue) aboard(mask int) (int, string) {
	n := 0
	var names []string
	for i, p := range d.Passengers {
		if mask&(1<<i) != 0 {
			n += p.Seats
			names = append(names, p.Name)
		}
	}
	return n, strings.Join(names, " · ")
}

func (f *fieldSession) rescueCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	if !f.tollAvailable() {
		return nil
	}
	if f.done("winter_bell") && site.ID == f.rescueBank() {
		c.Quest, c.Question = "The Tern", "A lamp burns on the rail. Nim turns the boat toward the quay."
		add("return", "Cross to "+f.place(ternBow).Name)
		return c
	}
	d := &f.secondToll.rescue
	for i, q := range d.Jobs {
		target, _ := f.rescueTarget(i)
		if target != site.ID || !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || f.progress(q) >= q.Goal {
			continue
		}
		c.Quest = q.Name
		mask := f.Marks[aboardKey]
		n, names := d.aboard(mask)
		switch {
		case i == 1 && site.ID == rescueTent:
			c.Question = d.Calibrate
			add("four", "Four strokes for four fares")
			add("six", "Six strokes for six passengers")
		case i == 1:
			c.Question = d.Purser
			if f.Marks[firstKey]&4 != 0 {
				c.Question = d.Nurse
			}
			add("take", "Recover the counterweight")
		case site.ID == rescueTent:
			c.Question, c.Clue = d.Unload, names
			add(fmt.Sprintf("check:%d", mask), "Record three arrivals")
		default:
			c.Question = d.Load
			c.Clue = fmt.Sprintf("%d / %d aboard   %s", n, d.Capacity, names)
			if n == d.Capacity {
				add(fmt.Sprintf("cross:%d", mask), "Cast off for the infirmary")
			}
			for j, p := range d.Passengers {
				bit := 1 << j
				if f.Marks[safeKey]&bit != 0 || mask&bit != 0 || n+p.Seats > d.Capacity || mask&12 != 0 && p.Seats == 1 {
					continue
				}
				add(fmt.Sprintf("seat:%d:%d:%d", f.Marks[safeKey], mask, j), fmt.Sprintf("%s (%d)", p.Name, p.Seats))
			}
			if mask != 0 {
				add(fmt.Sprintf("clear:%d", mask), "Change the boarding order")
			}
		}
		return c
	}
	return nil
}

func (f *fieldSession) rescueReply(verb string) {
	d := &f.secondToll.rescue
	mask := f.Marks[aboardKey]
	f.detourHost = ""
	f.dirty = true
	switch verb {
	case "return":
		f.warpInFormation(f.place(ternBow).point)
		f.Progress.Message = f.place(ternBow).Name
	case "take", "six":
		q := d.Jobs[1]
		f.questItem(q.Event, 1)
		_, f.Progress.Message = f.rescueTarget(1)
		if verb == "six" {
			f.Progress.Message = q.ReturnNote
		}
	case "four":
		f.Progress.Message = d.Retry
	case fmt.Sprintf("clear:%d", mask):
		delete(f.Marks, aboardKey)
		f.Progress.Message = d.Load
	case fmt.Sprintf("cross:%d", mask):
		f.Marks[landedKey] = 1
		f.warpInFormation(f.place(ternBow).point)
		f.Progress.Message = d.Land
	case fmt.Sprintf("check:%d", mask):
		if f.Marks[safeKey] == 0 {
			f.Marks[firstKey] = mask
		}
		f.Marks[safeKey] |= mask
		delete(f.Marks, landedKey)
		delete(f.Marks, aboardKey)
		q := d.Jobs[0]
		f.questItem(q.Event, d.Capacity)
		f.Progress.Message = q.ReturnNote
		if f.progress(q) < q.Goal {
			f.Progress.Message = "Three safe. Follow the bank back to " + f.place(f.rescueBank()).Name + " for the others."
		}
	default:
		for i, p := range d.Passengers {
			if verb == fmt.Sprintf("seat:%d:%d:%d", f.Marks[safeKey], mask, i) {
				f.Marks[aboardKey] |= 1 << i
				f.Progress.Message = p.Line
				f.detourHost = f.rescueBank()
				return
			}
		}
	}
}

type manifestView struct {
	Bank    string `json:"bank"`
	Safe    int    `json:"safe"`
	Boarded int    `json:"boarded"`
	Open    bool   `json:"open"`
}

func (f *fieldSession) guideWinterCrossing(q *journalEntry, destination wildRegion, pos point) bool {
	if !f.done("winter_verdict") {
		return false
	}
	from, to := f.place(ternBow), f.place(f.winterBerth())
	if f.inHuntDistrict(destination, from.point) {
		from, to = to, from
	}
	if !f.inHuntDistrict(destination, to.point) {
		return false
	}
	for _, start := range f.wild.Regions {
		if f.inHuntDistrict(start, pos) && f.inHuntDistrict(start, from.point) {
			q.via(from)
			return true
		}
	}
	return false
}
