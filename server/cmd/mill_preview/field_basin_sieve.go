package main

import (
	"fmt"
	"slices"
)

const (
	basinSieve   = 13
	sieveQuest   = "basin_sieve"
	sifterID     = "basin_sifter"
	sieveKiln    = basinPrefix + "kiln"
	sieveMethod  = "basin:sieve"
	sieveSupper  = "basin:supper"
	sieveCleared = "basin:sifted"
)

type basinSieveRule struct {
	Skill                                         int
	Guard, Shortcut, Lead, Supper, Serve, Welcome string
	Traces, Stream, Results                       []string
	Offers                                        []tallowOffer
}

func (f *fieldSession) checkBasinSieve() error {
	d := &f.secondToll.basin
	a := &d.Sieve
	j := d.Jobs[basinSieve]
	if a.Lead == "" || a.Supper == "" || a.Serve == "" || a.Welcome == "" || a.Skill <= 0 || a.Guard == "" || a.Shortcut == "" || len(a.Traces) != 2 || len(a.Stream) != 2 || len(a.Offers) != 2 || len(a.Results) != 2 || slices.Contains(slices.Concat(a.Traces, a.Stream, a.Results), "") || len(j.Reverse[0].Choices) != 2 || j.Reverse[0].Site != j.Steps[1].Site || len(j.Steps[1].Choices) != 2 || len(j.Steps[2].Choices) != 2 || len(j.Steps[3].Choices) != 2 || j.Steps[1].Site != j.Reverse[1].Site || j.Reverse[3].Site != sieveKiln {
		return fmt.Errorf("invalid mill sieve routes")
	}
	for _, o := range a.Offers {
		src, dst := f.material(o.Item), f.material(o.Gift)
		if src.ID == "" || dst.ID == "" || src.Value <= dst.Value || o.Line == "" {
			return fmt.Errorf("invalid night kitchen barter")
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == sifterID && p.Level == j.Quest.Level && p.Opener != nil && p.dist(f.place(j.Steps[1].Site).point) < 3
	}) {
		return fmt.Errorf("missing Sifter")
	}
	return nil
}

func (f *fieldSession) sieveStep(n int) riverStep {
	d := &f.secondToll.basin
	j := &d.Jobs[basinSieve]
	if n > 1 && f.Marks[sieveMethod] == 2 {
		return j.Reverse[n-1]
	}
	s := j.Steps[n]
	drive := f.shoalIndex(basinDrive)
	switch n {
	case 0:
		s.Line += " " + d.Sieve.Traces[drive]
	case 1:
		if drive == 1 {
			return j.Reverse[0]
		}
	case 2:
		s.Correct = drive
	case 3:
		s.Correct = f.basinFlow().Pulse
		s.Line += " " + d.Sieve.Stream[s.Correct]
		s.Retry += " " + d.Sieve.Stream[s.Correct]
	}
	return s
}

func (f *fieldSession) sieveTrade(verb string) {
	a := f.secondToll.basin.Sieve.Offers[f.shoalIndex(sieveMethod)]
	if verb == "supper" && f.done(sieveQuest) && f.Marks[sieveSupper] == 0 {
		f.give(a.Gift, 1)
		f.Marks[sieveSupper] = 1
		f.Progress.Message = f.material(a.Gift).Name
		return
	}
	spare := f.count(a.Item) - f.ingredientClaims().needed(a.Item)
	if f.Marks[sieveSupper] != 0 && spare > 0 && verb == fmt.Sprintf("barter:%s:%d", a.Item, spare) {
		f.shelfBarter(sieveKiln)
	}
}
