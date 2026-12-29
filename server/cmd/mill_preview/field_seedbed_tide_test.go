package main

import (
	"strings"
	"testing"
)

const tideSite = "utility_seedbed_"

func TestSeedbedTide(t *testing.T) {
	for side, home := range []string{"oren", "kest"} {
		f := utilityPilot(t, home, "bloom", -1).f
		_, q, _ := f.currentUtility()
		f.Seed = int64(16 + side)
		choose := localResponder(t, &f, tideSite)
		visible := func(name string) bool { _, ok := f.utilityOption(f.place(tideSite + name)); return ok }
		if visible("tide") {
			t.Fatal("unearned trail")
		}
		f.questItem("done:"+q.ID, 1)
		f.questItem("harvest:pumpkin", 30)
		forks, ends := []string{"wreck", "chapel"}, []string{"pearl", "teeth"}
		choose("tide", 1-side)
		if visible(forks[0]) || visible(forks[1]) {
			t.Fatal("wrong path revealed")
		}
		choose("tide", side)
		if !visible(forks[side]) || visible(forks[1-side]) || visible(ends[side]) {
			t.Fatal("false fork")
		}
		choose(forks[side], side)
		f = reloadOrders(t, f)
		if visible(ends[side]) || !visible("tide") {
			t.Fatal("no directions on return")
		}
		choose(forks[side], 1-side)
		choose(ends[side], 0)
		if !visible(ends[side]) {
			t.Fatal("cut crown")
		}
		choose(ends[side], 1)
		choose("tide", 2)
		if f.bloomThread() != 1 {
			t.Fatal("unclaimed or old vine lost its sailcloth")
		}
		seed, crop := f.count("pumpkin_seed"), f.count("pumpkin")
		stale := choose("tide", side)
		f = reloadOrders(t, f)
		f.reply(stale)
		if f.bloomThread() != side+2 {
			t.Fatal("lost the cook or seed thread on reload")
		}
		choose("tide", 0)
		if f.count("pumpkin_seed") != seed+side*2 || f.count("pumpkin") != crop+(1-side)*2 {
			t.Fatal("unearned packet")
		}
		if side == 0 {
			continue
		}
		if f.tradeLevel("Farming") < 1 {
			t.Fatal("expected common farming")
		}
		for range 2 {
			f.sow("plot", "pumpkin")
			if f.Beds["plot"].ID != "pumpkin" {
				t.Fatal("no planting", f.Progress.Message)
			}
			f.Elapsed = f.Beds["plot"].Due
			f.tend("plot")
		}
		before := f.count("pumpkin_seed")
		stale = choose("tide", 0)
		f = reloadOrders(t, f)
		f.reply(stale)
		choose("tide", 0)
		if f.count("pumpkin_seed") != before+1 || f.bloomThread() != side+2 {
			t.Fatal("renewal failed", f.Progress.Message)
		}
	}
}

func pilotTideRoot(p *pilgrimage) {
	p.t.Helper()
	start, downs, kills := p.f.Elapsed, p.downs, p.kills
	p.route("camp", "roads")
	p.visit(tideSite + "tide")
	if p.v.Council == nil {
		p.fail("no living root")
	}
	side := 0
	if strings.Contains(p.v.Council.Question, "east root bends") {
		side = 1
	}
	p.tick("reply:" + p.v.Council.Replies[side].ID)
	p.checkpoint("Salt root")
	p.visit(tideSite + []string{"wreck", "chapel"}[side])
	if p.v.Council == nil {
		p.fail("no fork")
	}
	tip := 0
	if strings.Contains(p.v.Council.Question, "upper thread snaps") {
		tip = 1
	}
	p.tick("reply:" + p.v.Council.Replies[tip].ID)
	p.utilityUse(tideSite+[]string{"pearl", "teeth"}[side], 1)
	before := p.f.count("pumpkin")
	p.utilityUse(tideSite+"tide", 0)
	if p.f.count("pumpkin") != before+2 || len(p.v.LootReceipt) == 0 || p.downs != downs {
		p.fail("lost squash")
	}
	p.t.Logf("CL11.2 Candlefen %.1fs side %d kills %d downs %d", p.f.Elapsed-start, side, p.kills-kills, p.downs-downs)
	p.checkpoint("Candlefen squash")
	p.visit("brine_back")
}
