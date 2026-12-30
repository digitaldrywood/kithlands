package main

import (
	"fmt"
	"slices"
)

const (
	basinGrist   = 3
	basinTide    = 4
	basinBounty  = 5
	basinMeal    = "basin:meal"
	basinTrial   = "basin:trial"
	basinDrive   = "basin:drive"
	basinWeirjaw = "basin_weirjaw"
	basinTrap    = "basin:trap"
)

type basinMill struct {
	Weak                       int
	Flour, Report, Coda        []string
	Retrial, Guard, Slot, Gift string
	Phases                     []fieldPhase
}

func (f *fieldSession) checkBasinMill() error {
	d := &f.secondToll.basin
	m := &d.Mill
	q := d.Jobs[basinBounty].Quest
	runoff, outfall := d.Basin.Channels["runoff"], d.Basin.Channels["outfall"]
	if len(runoff) < 3 || len(outfall) < 2 || runoff[0] != d.Basin.Pools["mill"] || outfall[0] != d.Basin.Pools["marsh"] || !slices.Contains(runoff, outfall[len(outfall)-1]) || slices.ContainsFunc(slices.Concat(runoff, outfall), func(p point) bool { return !d.Basin.inside(p) }) {
		return fmt.Errorf("disconnected Basin drive")
	}
	if m.Weak <= 0 || min(d.Draw[0], d.Inflow-d.Gate) <= m.Weak || d.Draw[1] > m.Weak {
		return fmt.Errorf("unreachable flour grind")
	}
	if m.Retrial == "" || m.Guard == "" || len(m.Flour) != 2 || len(m.Report) != 2 || len(m.Coda) != 2 || slices.Contains(slices.Concat(m.Flour, m.Report, m.Coda), "") {
		return fmt.Errorf("missing flour, tide or drive observations")
	}
	if len(m.Phases) != 3 || f.material(m.Gift).ID == "" || m.Slot == "" || q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 || q.Quality <= 0 || q.Quality >= len(f.economy.Rarities) {
		return fmt.Errorf("missing Weirjaw fight or reward")
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == basinWeirjaw && p.Level == q.Level && p.dist(f.place(basinPrefix+"trap").point) < 4 && p.dist(f.place(basinPrefix+"bed").point) > 30
	}) {
		return fmt.Errorf("unsafe Weirjaw patrol")
	}
	t := huntTarget{ID: basinWeirjaw, Phases: m.Phases}
	if err := t.checkPhases(); err != nil {
		return err
	}
	for _, p := range m.Phases {
		if p.Levy.Warning == "" || p.Levy.Aim == "" || p.Impact <= 0 {
			return fmt.Errorf("missing Weirjaw tell")
		}
	}
	f.economy.Drops.QuestSlots[q.ID] = m.Slot
	return nil
}

func (f *fieldSession) basinWeirDrop(e *foeState, p *lootPile) {
	if f.grainDrop(e, p) || f.netDrop(e, p) {
		return
	}
	if e.ID == sifterID && f.Marks[sieveMethod] == 2 {
		f.Marks[sieveCleared] = 1
		return
	}
	if e.ID != basinWeirjaw || f.Marks[basinTrap] != 1 {
		return
	}
	f.Marks[basinTrap] = 2
	p.Items = append(p.Items, f.lootMaterial(f.secondToll.basin.Mill.Gift, 2))
}

func (f *fieldSession) basinGrind() int {
	if f.basinFlow().Mill <= f.secondToll.basin.Mill.Weak {
		return 1
	}
	return 0
}
