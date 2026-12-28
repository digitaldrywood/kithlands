package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRestedEarnSpendAndReload(t *testing.T) {
	f := fresh(t)
	path := filepath.Join(t.TempDir(), "journey.json")
	reload := func() {
		t.Helper()
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		next, err := f.newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = next
	}
	f.RestedAt = 0 // pre-rested save
	reload()
	start := time.Unix(1700000000, 0)
	frame := f.step(fieldCommand{Init: true}, start)
	if frame.RestArea != "Kingfisher Camp" || frame.Party[0].RestedXP != 0 || frame.Party[0].RestedCap != 24 {
		t.Fatal(frame.RestArea, frame.Party[0].restedView)
	}
	// Repeated reconnects, the game calendar and a clock reversal earn nothing.
	for i := 1; i <= 90; i++ {
		f.step(fieldCommand{Init: true}, start.Add(time.Duration(i)*time.Second))
	}
	f.Elapsed += 86400
	f.step(fieldCommand{}, start.Add(-24*time.Hour))
	start = start.Add(90 * time.Second)
	f.step(fieldCommand{}, start)
	if f.Masteries["alden"].Rested != 0 {
		t.Fatal("credited online time")
	}
	// Half a point survives a cold reload. A full day in total earns 12.
	f.step(fieldCommand{}, start.Add(time.Hour))
	reload()
	frame = f.step(fieldCommand{}, start.Add(24*time.Hour))
	if frame.Party[0].RestedXP != 12 || frame.Roster[0].RestedXP != 12 || frame.XP != 0 || frame.RestedBonus != 0 {
		t.Fatal("offline XP was lost or paid without combat", frame.Party[0].restedView, frame.XP)
	}
	reload()
	f.step(fieldCommand{Init: true}, start.Add(24*time.Hour))
	f.awardXP(2) // quest XP
	if f.restedView("alden").RestedXP != 12 || f.Progress.XP != 2 {
		t.Fatal("quest or reconnect changed the reserve")
	}
	bat := f.foe("mill_bat")
	if bat == nil {
		t.Fatal("no mill bat")
	}
	f.hit(bat, 0, bat.HP, "link")
	frame = f.frame(false)
	if frame.XP != 26 || frame.RestedBonus != 12 || frame.Party[0].RestedXP != 0 || frame.Party[0].Level != 2 || f.Masteries["alden"].Training != 26 {
		t.Fatal("kill XP or level", frame.XP, frame.RestedBonus, frame.Party[0].restedView, frame.Party[0].Level)
	}
	reload()
	if v := f.step(fieldCommand{Init: true}, start.Add(24*time.Hour)); v.RestedBonus != 0 || v.XP != 26 || v.Party[0].RestedXP != 0 {
		t.Fatal("replayed award after loading")
	}
}

func TestRestedShelterAndCombat(t *testing.T) {
	f := fresh(t)
	day := func() { f.settleRest(time.Unix(f.RestedAt, 0).Add(24 * time.Hour)) }
	f.warp(f.place("mint").point)
	day()
	f.warp(f.place("inn").point)
	f.Foes[0].Chasing = true
	day()
	f.Foes[0].Chasing = false
	if f.restedView("alden").RestedXP != 0 || f.restArea() != "The Blue Kettle" {
		t.Fatal("field or combat credited rest")
	}
	day()
	if v := f.restedView("alden"); v.RestedXP != 12 {
		t.Fatal(v)
	}
	f.settleRest(time.Unix(f.RestedAt, 0).AddDate(100, 0, 0))
	if v := f.restedView("alden"); v.RestedXP != 24 {
		t.Fatal("one-level cap", v)
	}
	for _, d := range f.storyDefs {
		f.warp(f.place("cot_" + d.ID).point)
		if area := f.restArea(); area == "" || area != d.Workshop.Name {
			t.Fatalf("missing workshop rest area %s: %q", d.ID, area)
		}
	}
}

func TestRestedVeteransAndBench(t *testing.T) {
	f := mentoringParty(t)
	f.awardXP(f.rules.Levels[10])
	f.settleRest(f.last.Add(24 * time.Hour))
	if v := f.restedView("alden"); v.RestedCap != 600 || v.RestedXP != 300 || f.Masteries["brin"].Rested != 0 {
		t.Fatal(v, f.Masteries["brin"])
	}
	f.swap("brin")
	if f.Lineup[0] != "brin" {
		t.Fatal(f.Lineup)
	}
	before := f.Progress.XP
	f.grantXP(30, 11)
	if f.Progress.XP != before+60 || f.Masteries["brin"].Training != 32 || f.Masteries["mira"].Training != before+60 || f.restedView("alden").RestedXP != 300 {
		t.Fatal("stacked, transferred or consumed a bench reserve", f.Progress.XP, f.Masteries)
	}
	f.swap("alden")
	f.awardXP(f.rules.Levels[14] - f.Masteries["mira"].Training - 5)
	bench := f.Masteries["brin"].Training
	f.grantXP(3, 14)
	if v := f.restedView("mira"); v.RestedCap != 0 || v.RestedXP != 0 || f.Masteries["brin"].Training != bench {
		t.Fatal("cap overflow", v, f.Masteries["brin"])
	}
}

func TestRestedShelf(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "journey.json")
	paths := []string{path, path + ".company-02.json"}
	now := time.Now().Unix()
	for i, p := range paths {
		f := fresh(t)
		f.RestedAt = now - int64(i+1)*86400
		if err := f.save(p); err != nil {
			t.Fatal(err)
		}
	}
	h, err := g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	send := func(url string) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader("{}")))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	send("/step?slot=1&list")
	for i, p := range paths {
		f, err := g.newField(fieldShared, p)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && (f.RestedAt < now || f.restedView("alden").RestedXP != 12) || i == 1 && f.RestedAt != now-172800 {
			t.Fatal("shelf did not flush active slot in isolation", i, f.RestedAt)
		}
	}
	for _, slot := range []string{"2", "1", "2"} {
		var frame fieldFrame
		if err := json.Unmarshal(send("/step?slot="+slot), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Party[0].RestedXP != map[string]int{"1": 12, "2": 24}[slot] || frame.XP != 0 {
			t.Fatal(slot, frame.Party[0].restedView)
		}
	}
}

func TestRestedCapKeepsUnspentCredit(t *testing.T) {
	f := fresh(t)
	id := f.Lineup[0]
	top := f.rules.Levels[14]
	f.awardXP(top - 5)
	track := f.Masteries[id]
	track.Rested = 11*restUnit + 317
	f.Masteries[id] = track
	if earned, bonus := f.grantXP(3, 14); earned != 3 || bonus != 2 {
		t.Fatal("last kill", earned, bonus)
	}
	const left = 9*restUnit + 317
	check := func() {
		t.Helper()
		if f.level() != 15 || f.restedView(id) != (restedView{}) || f.Masteries[id].Rested != left {
			t.Fatal("rested bank changed at cap", f.level(), f.restedView(id), f.Masteries[id].Rested)
		}
	}
	check()
	f = reloadOrders(t, f)
	f.settleRest(time.Unix(f.RestedAt+86400, 0))
	check()
	if earned, bonus := f.grantXP(1300, 15); earned != 1300 || bonus != 0 {
		t.Fatal("capped kill", earned, bonus)
	}
	f = reloadOrders(t, f)
	check()
	if f.Masteries[id].Training != top+1300 || f.Progress.XP != top+1300 {
		t.Fatal("lost overflow")
	}
	f.rules.Levels = append(f.rules.Levels[:15:15], top+1200, top+2600)
	if f.heroLevel(id) != 16 || f.restedView(id).RestedXP != 9 {
		t.Fatal("wrong overflow projection")
	}
	if earned, bonus := f.grantXP(11, 16); earned != 11 || bonus != 9 || f.Masteries[id].Rested != 317 {
		t.Fatal("wrong reserve released", earned, bonus, f.Masteries[id].Rested)
	}
}
