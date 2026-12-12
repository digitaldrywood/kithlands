package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestContractReceipts(t *testing.T) {
	f := contractParty(t, "alden")
	for i := range 12 {
		f.receipt("past", i, i, "")
	}
	f.contractAction("alden")
	f.leaveContract(false)
	if len(f.Recent) != 8 || f.Recent[0].Gold != 11 || f.Recent[7].Gold != 4 {
		t.Fatalf("history after abort %+v", f.Recent)
	}
	f.contractAction("alden")
	prev := f.Gold
	f.leaveContract(true)
	got := f.Recent[0]
	if got.Name != f.contract("alden").Name || got.Gold <= 0 || got.Gold != f.Gold-prev || got.XP == 0 || got.Loot == "" {
		t.Fatal(got)
	}
	path := filepath.Join(t.TempDir(), "receipts.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	b, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(b.frame(true).Recent, f.Recent) {
		t.Fatal("history changed on reload")
	}
}
