package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestWildDistrictHunts(t *testing.T) {
	for i, r := range fresh(t).wild.Regions {
		t.Run(r.ID, func(t *testing.T) {
			f := fresh(t)
			h := r.Hunt
			host := f.place(h.Host)
			key := "hunt:" + h.Host
			path := filepath.Join(t.TempDir(), "district.json")
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				loaded, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = loaded
			}
			other := f.wild.Regions[(i+1)%len(f.wild.Regions)]
			e := f.foe(h.Patrols[0])
			f.wildHuntKill(e)
			f.wildSite(host)
			if f.Marks[h.Host] != 0 || f.Marks[key] != 0 {
				t.Fatal("remote acceptance or early credit")
			}
			f.warp(host.point)
			row := f.huntNotice(r)
			if row.Level != r.Level || row.Action != "use:"+host.ID || !strings.Contains(row.Reward, fmt.Sprintf("%d XP", f.questXP(r.Level, h.XP))) {
				t.Fatal("missing reward preview", row)
			}
			use(t, f, host.ID)
			f.journalAction("pin:" + host.ID)
			if f.Pinned != host.ID || f.Marks[host.ID] != 1 || f.wildStep(r) != 0 {
				t.Fatal("acceptance or pin failed")
			}
			f.wildHuntKill(f.foe(other.Hunt.Patrols[0]))
			f.wildHuntKill(f.foe(r.ID + "_boss"))
			wrongLocation := *e
			wrongLocation.point = other.Arrival
			f.wildHuntKill(&wrongLocation)
			if f.Marks[key] != 0 {
				t.Fatal("foreign kill")
			}
			for n := 0; n < h.Goal; n++ {
				id := h.Patrols[n%len(h.Patrols)]
				for j := range f.Foes {
					if f.Foes[j].ID == id {
						e = &f.Foes[j]
						break
					}
				}
				if e.ID != id {
					t.Fatal("missing patrol", id)
				}
				f.warp(e.point)
				e.HP = e.MaxHP
				e.Respawn = 0
				f.hit(e, 0, e.HP, "link")
				f.hit(e, 0, e.MaxHP, "link")
				if n == 1 {
					reload()
				}
				if f.Marks[key] != n+1 || f.done(host.ID) || f.Pinned != host.ID {
					t.Fatal("credit lost or duplicated", n, f.Marks[key])
				}
			}
			f.wildHuntKill(e)
			f.wildSite(host)
			if row := f.huntNotice(r); !row.Ready || row.StepsDone != h.Goal || row.Done || row.Action != "use:"+host.ID {
				t.Fatal("unexpected claim state", row)
			}
			f.warp(host.point)
			gold, xp, gear := f.Gold, f.Progress.XP, len(f.Equipment)
			award := f.questXP(r.Level, h.XP)
			use(t, f, host.ID)
			reload()
			f.wildSite(host)
			if !f.done(host.ID) || f.Pinned != "" || f.Gold != gold+h.Gold || f.Progress.XP != xp+award || len(f.Equipment) != gear+1 || f.wildStep(r) != 0 {
				t.Fatal("incorrect payout", f.Progress.Message, f.Gold, gold, f.Progress.XP, xp, len(f.Equipment), gear)
			}
		})
	}
}
