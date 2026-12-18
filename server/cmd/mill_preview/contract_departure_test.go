package main

import (
	"path/filepath"
	"testing"
)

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
