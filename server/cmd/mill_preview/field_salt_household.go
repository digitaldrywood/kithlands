package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	householdPaper = "salt:paper"
	householdCase  = "salt:stay"
	handCarry      = 1
	handRunner     = 2
	traceSale      = 1
	wrongFoil      = 2
	saleStopped    = 3
	saleLapsed     = 4
)

type householdStay struct {
	Hearing                                                                     [3]string
	Carry, Dispatch, Lead, Decision, Trace, Pass, Decline, Saved, Shelter, Shop string
	Routes, Destination, Evidence, Ruling, Public, Private                      [2]string
	Retry                                                                       string
}

func (f *fieldSession) checkHousehold() error {
	d := &f.secondToll.mint.Stay
	if slices.Contains([]string{d.Carry, d.Dispatch, d.Lead, d.Decision, d.Trace, d.Pass, d.Decline, d.Saved, d.Shelter, d.Shop, d.Retry}, "") || slices.Contains(d.Hearing[:], "") {
		return fmt.Errorf("incomplete household hearing")
	}
	for _, pair := range [][2]string{d.Routes, d.Destination, d.Evidence, d.Ruling, d.Public, d.Private} {
		if pair[0] == "" || pair[1] == "" || pair[0] == pair[1] {
			return fmt.Errorf("missing household alternatives")
		}
	}
	return nil
}

func (f *fieldSession) familyLine(line string) string {
	return strings.ReplaceAll(line, "{family}", f.secondToll.salt.Depths[f.saltDepth()].House)
}

func (f *fieldSession) hearingOffer(s diveStep) diveStep {
	route := f.Marks[saltSettlement]
	if !f.done(saltWrit) || route < 1 || route > 3 {
		return s
	}
	d := &f.secondToll.mint.Stay
	s.Line = f.familyLine(d.Hearing[route-1])
	s.Choices = slices.Clone(s.Choices)
	s.Choices[0] = d.Carry
	if route != 3 {
		s.Choices = append(s.Choices, d.Dispatch)
	}
	return s
}

func (f *fieldSession) stayedHouse() string {
	if f.Marks[householdPaper] == 0 {
		return ""
	}
	d := &f.secondToll.mint.Stay
	if f.Marks[householdCase] == saleStopped {
		return f.familyLine(d.Saved)
	}
	return f.familyLine(d.Shelter)
}

func (f *fieldSession) householdStep(s riverStep, n int) riverStep {
	d := &f.secondToll.mint.Stay
	route := f.Marks[householdPaper] - 1
	if route < 0 || route > 1 || f.mintLedger() > 1 {
		return s
	}
	if n == 0 {
		if f.Marks["mint:roll"] != 0 || !f.saltGuardAlive(mintSeizer) {
			s.Task = f.familyLine(d.Decision)
		}
		s.Line = f.familyLine(d.Routes[route])
		s.Choices = []string{d.Pass, d.Trace}
		return s
	}
	if f.householdPending() {
		if route == 0 {
			s.Site = f.secondToll.mint.Jobs[0].Steps[1].Site
		}
		s.Task = f.familyLine(d.Destination[route])
		s.Line = f.familyLine(d.Evidence[f.saltDepth()]) + " " + d.Ruling[f.mintLedger()]
		if f.Marks[householdCase] == wrongFoil {
			s.Line = d.Retry + " " + s.Line
		}
		s.Retry = ""
		if f.mintLedger() == 0 {
			s.Choices = d.Public[:]
		} else {
			s.Choices = d.Private[:]
		}
		s.Choices = append(slices.Clip(s.Choices), d.Decline)
		s.Correct = f.saltDepth()
	}
	return s
}

func (f *fieldSession) householdPending() bool {
	return f.Marks[householdCase] == traceSale || f.Marks[householdCase] == wrongFoil
}

func (f *fieldSession) matchHouseholdStub(site, verb string) {
	i, n := f.mintCurrent(site)
	if i != 2 || n != 1 || !f.householdPending() || !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	s := f.mintStep(i, n)
	switch verb {
	case "foil:2":
		f.Marks[householdCase] = saleLapsed
	case fmt.Sprintf("foil:%d", s.Correct):
		f.Marks[householdCase] = saleStopped
	case "foil:0", "foil:1":
		f.Marks[householdCase] = wrongFoil
	default:
		return
	}
	next := f.mintStep(i, n)
	f.Progress.Message = next.Task
	if next.Site == site {
		f.detourHost = site
	}
	f.dirty = true
}

func (f *fieldSession) familyShop(site string) bool {
	m := &f.secondToll.mint
	return f.Marks[householdCase] == saleStopped && f.done(m.Jobs[2].Quest.ID) && (site == m.Jobs[2].Steps[1].Site || site == f.secondToll.salt.Jobs[1].Steps[0].Site)
}
