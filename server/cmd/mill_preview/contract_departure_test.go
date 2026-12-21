package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestContractReplacement(t *testing.T) {
	for _, book := range []bool{false, true} {
		f := contractParty(t, "brin")
		f.swap("alden")
		if book {
			f.contractCommand("brin")
		}
		listing := func() contractCard {
			for _, card := range f.frame(false).Contracts {
				if card.ID == "brin" {
					return card
				}
			}
			t.Fatal("missing contract")
			return contractCard{}
		}
		prev := listing()
		if prev.Bring != "alden" || prev.Booked != book {
			t.Fatal(prev)
		}
		command := "bring:brin:" + prev.Bring
		f.contractCommand("bring:brin:mira")
		f.warp(f.place("market").point)
		f.contractCommand(command)
		if listing().Bring != "" || f.Lineup[tank] != "alden" {
			t.Fatal("stale or remote swap")
		}
		f.warp(f.rules.Spawn)
		f.Progress.HP[tank] = 0
		f.contractCommand(command)
		if listing().Bring != "" || f.Lineup[tank] != "alden" {
			t.Fatal("replaced a fallen tank")
		}
		f.rest(&f.Progress)
		f.contractCommand(command)
		f.contractCommand(command)
		f = reloadOrders(t, f)
		next := listing()
		if next.Bring != "" || next.Booked != book || f.Lineup[tank] != "brin" || f.Contract != nil || next.Reward == prev.Reward || next.Bonus == prev.Bonus {
			t.Fatal("bad replacement or booking changed", next)
		}
	}
}

func TestFallenContractParty(t *testing.T) {
	f := contractParty(t, "alden")
	f.Leader = healer
	f.contractCommand("alden")
	f.Progress.HP[tank] = 0
	f = reloadOrders(t, f)
	for _, entry := range f.frame(false).Contracts {
		if entry.ID == "alden" && (!entry.Booked || entry.Available || entry.Objective != "Help Alden up or rest before departing.") {
			t.Fatal("wrong departure instructions", entry)
		}
	}
	f.contractCommand("depart:alden")
	if f.Contract != nil || f.bookedContract() != "alden" || f.Progress.Message != "Help Alden up or rest before departing." {
		t.Fatal("departure with a fallen companion", f.bookedContract(), f.Progress.Message)
	}
	f.rest(&f.Progress)
	f.contractCommand("depart:alden")
	if f.Contract == nil || f.bookedContract() != "" {
		t.Fatal("reservation lost after resting")
	}
}

func TestContractOpeningPreview(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.Marks = map[string]int{}
			card := func(v fieldFrame) contractCard {
				t.Helper()
				for _, entry := range v.Contracts {
					if entry.ID == d.ID && entry.Available {
						return entry
					}
				}
				t.Fatal("missing available contract", d.ID)
				return contractCard{}
			}
			for tier := 1; tier <= 3; tier++ {
				for _, accord := range []int{0, offerAid, standWatch} {
					for choice := 0; choice <= 2; choice++ {
						f.Marks["contract:"+d.ID] = tier - 1
						f.Marks["settled:"+d.ID] = accord
						f.Marks["vow:"+d.ID] = choice
						f.Marks["kept:"+d.ID] = min(1, choice)
						if tier > 1 {
							f.Marks["relic:"+d.ID] = choice
						}
						camp := f.anchor()
						offer := card(pulse(f, fieldCommand{}))
						booked := card(pulse(f, fieldCommand{Action: "contract:" + d.ID}))
						if offer.Booked || !booked.Booked || f.Contract != nil || f.anchor() != camp {
							t.Fatal("preview changed trip state")
						}
						arrival := pulse(f, fieldCommand{Action: "contract:depart:" + d.ID})
						goal := arrival.Story.Objective
						if arrival.ContractID != d.ID || goal == "" || booked.Objective != "Ready to depart · "+goal || offer.Objective != goal {
							t.Errorf("tier %d accord %d choice %d: offer %q, booking %q, arrival %q", tier, accord, choice, offer.Objective, booked.Objective, goal)
						}
						f.leaveContract(false)
					}
				}
			}
		})
	}
}

func TestContractDeparture(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			camp := f.anchor()
			key := "booked:" + d.ID
			book := "contract:" + d.ID
			depart := "contract:depart:" + d.ID
			cancel := "contract:cancel:" + d.ID
			atCamp := func(action string, booked int) {
				t.Helper()
				v := pulse(f, fieldCommand{Action: action})
				found := false
				for _, entry := range v.Contracts {
					if entry.ID == d.ID {
						found = entry.Level == 6 && entry.Booked == (booked == 1)
						if booked == 1 && (!entry.Available || entry.Objective != "Ready to depart · "+d.Stages[0].Objective) {
							t.Fatal("missing first objective at departure", entry)
						}
					}
				}
				if !found {
					t.Fatalf("%s missing level or booking in roster for %s", action, d.ID)
				}
				if f.Marks[key] != booked || f.Contract != nil || f.anchor() != camp || len(v.Path) > 0 || f.pending != "" {
					t.Fatalf("%s expected booking %d without travel, got %d at %v: %s", action, booked, f.Marks[key], f.anchor(), v.Message)
				}
			}
			atCamp(depart, 0)
			atCamp(book, 1)
			atCamp(book, 1)
			f.dirty = false
			atCamp(cancel, 0)
			if !f.dirty {
				t.Fatal("cancellation must trigger a save")
			}
			atCamp(depart, 0)
			atCamp(book, 1)
			path := filepath.Join(t.TempDir(), "reservation.json")
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			var err error
			f, err = testGame(t).newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			atCamp("", 1)
			outside := f.place("warden").point
			f.warp(outside)
			pulse(f, fieldCommand{Action: depart})
			if f.Marks[key] != 1 || f.Contract != nil || f.anchor() != outside || len(f.path) > 0 {
				t.Fatal("remote departure consumed the reservation or started travel")
			}
			f.warp(camp)
			pulse(f, fieldCommand{Action: depart})
			if f.Marks[key] != 0 || f.Contract == nil || f.Contract.ID != d.ID || f.anchor() != f.story(d.ID).Start {
				t.Fatal("booked departure failed", f.Progress.Message)
			}
			run := f.Contract
			pulse(f, fieldCommand{Action: depart})
			pulse(f, fieldCommand{Action: cancel})
			if f.Contract != run || f.Marks[key] != 0 {
				t.Fatal("stale booking commands changed an active contract")
			}
		})
	}
}

func TestOneContractBooking(t *testing.T) {
	f := contractParty(t, "alden")
	pulse(f, fieldCommand{Action: "contract:rook"})
	if f.Marks["booked:rook"] != 0 || f.Contract != nil {
		t.Fatal("reserved an unfinished origin")
	}
	f.Chapters["rook"] = len(f.story("rook").Steps)
	if !f.contractReady(f.contract("rook")) {
		t.Fatal("second contract should be available")
	}
	pulse(f, fieldCommand{Action: "contract:alden"})
	for _, action := range []string{"contract:rook", "contract:cancel:rook", "contract:depart:rook"} {
		pulse(f, fieldCommand{Action: action})
		if f.Contract != nil || f.Marks["booked:alden"] != 1 || f.Marks["booked:rook"] != 0 {
			t.Fatal("pending contract replaced by", action)
		}
	}
	pulse(f, fieldCommand{Action: "contract:cancel:alden"})
	pulse(f, fieldCommand{Action: "contract:rook"})
	if f.Contract != nil || f.Marks["booked:alden"] != 0 || f.Marks["booked:rook"] != 1 {
		t.Fatal("cancellation did not free the booking")
	}
}

func TestCampContractArrival(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		for tier := 1; tier <= 3; tier++ {
			f := contractParty(t, d.ID)
			f.Marks = map[string]int{"contract:" + d.ID: tier - 1}
			f.contractCommand(d.ID)
			f.contractCommand("depart:" + d.ID)
			v := f.frame(false)
			if v.CampContract != "" || v.Arrival == "" || v.Arrival != d.visit(tier).Description || !strings.Contains(v.Story.Description, d.Guardian.Warning) {
				t.Fatal(d.ID, tier, v.CampContract, v.Arrival, v.Story.Description)
			}
		}
	}
}

func TestCampContract(t *testing.T) {
	f := contractParty(t, "brin")
	f.Chapters["alden"] = len(f.story("alden").Steps)
	check := func(want string) {
		t.Helper()
		if got := f.frame(false).CampContract; got != want {
			t.Fatalf("camp contract at level %d = %q, want %q", f.level(), got, want)
		}
	}
	f.Progress.XP = f.rules.Levels[4]
	check("")
	f.Progress.XP = f.rules.Levels[5]
	check("brin")
	camp := f.anchor()
	f.warp(f.place("warden").point)
	check("")
	f.warp(camp)
	f.questItem("contract:alden", 1)
	check("brin")
	f.contractCommand("alden")
	check("alden")
	f.contractCommand("cancel:alden")
	f.Progress.XP = f.rules.Levels[7]
	check("alden")
	f.Marks["contract:alden"] = 3
	check("brin")
	f.Progress.XP = f.rules.Levels[8]
	check("")
	f.Progress.XP = f.rules.Levels[9]
	check("")
	f.contractCommand("alden")
	check("alden")
}

func TestCampContractRequiresFullParty(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Chapters = map[string]int{"rook": len(f.story("rook").Steps)}
	f.Progress.XP = f.rules.Levels[5]
	if got := f.frame(false).CampContract; got != "" {
		t.Fatal("offered contract without a full party", got)
	}
	f.unlock("mira")
	if got := f.frame(false).CampContract; got != "rook" {
		t.Fatal("missing contract after recruitment", got)
	}
}
