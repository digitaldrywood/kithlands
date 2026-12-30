package main

import (
	"fmt"
	"math/bits"
	"slices"
)

const (
	bellPip      = "bell_pip"
	brassRoarer  = "brass_roarer"
	clapperHound = "clapper_hound"
	rimHound     = "rim_hound"
	woodLure     = "wood:lure"
	woodBaffle   = "wood:baffle"
	woodAlarm    = "wood:alarm"
)

type westBell struct {
	Slot, Prize, Later, Left string
	Notches, Packs, Guards   []string
	Delay                    float64
	Phases                   []fieldPhase
	felt, brass              []fieldPhase
}

type woodRoostView struct {
	Lure   int  `json:"lure"`
	Baffle int  `json:"baffle"`
	Alarm  bool `json:"alarm"`
	Hush   bool `json:"hush"`
}

func (f *fieldSession) checkRoost() error {
	d := &f.secondToll.wood
	b := &d.Roost
	for _, pair := range [][]string{b.Notches, b.Packs, b.Guards} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing bell alternatives")
		}
	}
	for _, id := range []string{bellPip, brassRoarer, clapperHound, rimHound} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level == 20 && f.inWood(p.point) && (id == bellPip || p.Group == "west_bell")
		}) {
			return fmt.Errorf("missing West Bell patrol %s", id)
		}
	}
	if b.Delay <= 0 || len(b.Phases) != 2 || b.Later == "" || b.Left == "" || f.material(b.Prize).ID == "" {
		return fmt.Errorf("incomplete West Bell hunt")
	}
	b.felt = slices.Clone(b.Phases)
	b.brass = slices.Clone(b.Phases)
	for i, p := range b.Phases {
		if p.Name == "" || p.Release == "" || p.Frequency < 2 || p.Windup <= 0 || p.Interval <= 0 || p.Radius <= 0 || !p.WoundOnHit {
			return fmt.Errorf("invalid West Bell cry")
		}
		b.felt[i].WoundOnHit = false
		b.brass[i].Windup += b.Delay
	}
	q := d.Jobs[20].Quest
	if b.Slot == "" || q.Quality <= 0 || q.Keepsake == nil || q.Keepsake.Name == "" || len(q.Keepsake.Affixes) != 2 {
		return fmt.Errorf("invalid bell reward")
	}
	f.economy.Drops.QuestSlots[q.ID] = b.Slot
	return nil
}

func (f *fieldSession) westBellState() woodRoostView {
	return woodRoostView{Lure: f.Marks[woodLure], Baffle: f.Marks[woodBaffle], Alarm: f.Marks[woodAlarm] != 0, Hush: f.Marks["walk:peal"] == 2}
}

func (f *fieldSession) roostText(i int, q *questDef) {
	if i == 20 {
		b := &f.secondToll.wood.Roost
		q.Description += " " + b.Packs[woodBank(0, f.Marks[woodLure])] + " " + b.Guards[woodBank(0, f.Marks[woodBaffle])]
	}
}

func (f *fieldSession) roostStep(i, n int) riverStep {
	d := &f.secondToll.wood
	j, b := d.Jobs[i], &d.Roost
	s := j.Steps[n]
	switch i {
	case 17:
		if n == 0 {
			s.Line += " " + b.Notches[f.woodIndex()]
		}
		if n == 1 {
			s.Correct = f.woodIndex()
			s.Retry += " " + b.Notches[s.Correct]
		}
	case 18:
		if n == 1 && f.Marks[woodLure] == 1 {
			return j.Reverse[0]
		}
	case 19:
		if n == 2 && f.Marks[woodBaffle] == 2 {
			return j.Reverse[0]
		}
	case 20:
		if n == 0 {
			s.Line += " " + b.Packs[woodBank(0, f.Marks[woodLure])] + " " + b.Guards[woodBank(0, f.Marks[woodBaffle])]
		} else {
			s.Task += " " + fmt.Sprintf(b.Left, bits.OnesCount(uint(f.Marks[woodAlarm])))
		}
	}
	return s
}

func (f *fieldSession) roostWork(i, n, k int, s riverStep) bool {
	switch {
	case i == 18 && n == 0:
		f.Marks[woodLure] = 1 + k
		if k == 1 {
			f.revivePatrol(bellPip)
		}
	case i == 18 && n == 1 && f.Marks[woodLure] == 2:
		f.Progress.Message = s.Task
		return false
	case i == 19 && n == 1:
		f.Marks[woodBaffle] = 1 + k
	case i == 20 && n == 0:
		if k == 1 {
			f.Progress.Message = f.secondToll.wood.Roost.Later
			return false
		}
		for _, id := range []string{brassRoarer, clapperHound, rimHound} {
			if id == rimHound && f.Marks[woodLure] == 1 {
				continue
			}
			f.Marks[woodAlarm] |= roostBit(id)
			f.revivePatrol(id)
		}
	case i == 20:
		f.Progress.Message = s.Task
		return false
	case s.Correct != k:
		f.detourHost = s.Site
		f.Marks["retry:"+s.Site] = 1
		f.Progress.Message = s.Retry
		return false
	}
	return true
}

func roostBit(id string) int {
	switch id {
	case brassRoarer:
		return 1
	case clapperHound:
		return 2
	case rimHound:
		return 4
	}
	return 0
}

func (f *fieldSession) roostDormant(id string) bool {
	if bit := yokeBit(id); bit != 0 {
		return f.Marks[yokeGuard]&bit == 0
	}
	if id == bellPip {
		return f.Marks[woodLure] != 2 || f.Marks["walk:pip"] != 1
	}
	bit := roostBit(id)
	return bit != 0 && f.Marks[woodAlarm]&bit == 0
}

func (f *fieldSession) prepareRoost() {
	if len(f.secondToll.wood.Jobs) == 0 {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.roostDormant(e.ID) {
			e.HP, e.Chasing, e.Returning = 0, false, false
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (f *fieldSession) roostSpec(id string, s *foeSpec) {
	if id != brassRoarer {
		return
	}
	b := &f.secondToll.wood.Roost
	s.Phases = b.felt
	if f.Marks[woodBaffle] == 2 {
		s.Phases = b.brass
	}
}

func (f *fieldSession) roostDrop(id string, p *lootPile) {
	if bit := yokeBit(id); bit != 0 {
		f.yokeDrop(bit)
		return
	}
	d := &f.secondToll.wood
	if id == bellPip && !f.roostDormant(id) {
		q := d.Jobs[18].Quest
		f.questItem(q.Event, 1)
		p.Items = append(p.Items, f.lootMaterial(d.Roost.Prize, 1))
		return
	}
	bit := roostBit(id)
	if bit == 0 || f.Marks[woodAlarm]&bit == 0 {
		return
	}
	f.Marks[woodAlarm] &^= bit
	if f.Marks[woodAlarm] == 0 {
		delete(f.Marks, woodAlarm)
		f.questItem(d.Jobs[20].Quest.Event, 1)
	}
}
