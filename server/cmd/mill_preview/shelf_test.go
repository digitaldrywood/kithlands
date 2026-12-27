package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestIndependentCompanies(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "founders.json")
	h, err := g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	send := func(url, body string, status int) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s: %d", url, w.Code)
		}
		return w.Body.String()
	}
	send("/step", `{"action":"create:alden:cleave:Rowan"}`, 200)
	send("/step?slot=2", `{"action":"create:kest:chain:Wren:laurel:123255"}`, 200)
	send("/step?slot=0", "{}", 400)
	send("/step?slot=10", "{}", 400)
	if err = os.WriteFile(path+".company-03.json", []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		var cards []saveCard
		if err = json.Unmarshal([]byte(send("/step?slot=2&list", "{}", 200)), &cards); err != nil {
			t.Fatal(err)
		}
		if len(cards) != 9 || cards[0].Name != "Rowan" || cards[1].Name != "Wren" || cards[1].Hero != "kest" || cards[1].Appearance != "123255" || cards[1].Headwear != "laurel" || !cards[2].Unavailable || cards[3].Name != "" {
			t.Fatal(cards)
		}
		if cards[0].Location == "" || cards[1].Location == "" || cards[0].Location == cards[1].Location || cards[2].Location != "" || cards[3].Location != "" || cards[2].Recap != "" || cards[3].Recap != "" {
			t.Fatal("slot locations", cards)
		}
		if cards[0].Chapter == "" || cards[1].Chapter == cards[0].Chapter || cards[1].Objective == "" || cards[1].Party != 1 || cards[3].Chapter != "" {
			t.Fatal("invalid recap", cards)
		}
		send("/step?slot=3", "{}", 409)
		if _, err = os.Stat(path + ".company-04.json"); !os.IsNotExist(err) {
			t.Fatal("empty slot saved")
		}
		h, err = g.fieldHandler(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeleteAdventure(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "founders.json")
	h, err := g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	send := func(slot int, suffix, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		url := fmt.Sprintf("/step?slot=%d&pages=1%s", slot, suffix)
		h.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s: got %d want %d: %.150s", url, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	list := func(slot int) saveCard {
		t.Helper()
		var cards []saveCard
		if err := json.Unmarshal([]byte(send(slot, "&list=1", "{}", 200)), &cards); err != nil {
			t.Fatal(err)
		}
		for _, c := range cards {
			if c.Slot != slot && c.DeleteRevision != "" {
				t.Fatal("inactive slot offered for deletion")
			}
		}
		return cards[slot-1]
	}
	confirm := func(name, revision string) string {
		return fmt.Sprintf(`{"delete_save":{"name":%q,"revision":%q}}`, name, revision)
	}
	const create = `{"action":"create:alden:cleave:Rowan"}`
	send(1, "", create, 200)
	send(1, "&list=1&copy=2", "{}", 200)
	other := path + ".company-02.json"
	original, err := os.ReadFile(other)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "rowan", "Rowan ", "Alden"} {
		send(1, "&list=1", confirm(name, list(1).DeleteRevision), 409)
	}
	revision := list(1).DeleteRevision
	if revision == "" {
		t.Fatal("solo founder missing confirmation")
	}
	body := confirm("Rowan", revision)
	send(2, "&list=1", body, 409)
	send(1, "&list=1&copy=3", body, 409)
	send(1, "", body, 409)
	send(1, "", "{}", 200)
	send(1, "&list=1", body, 409)
	if list(1).Name != "Rowan" {
		t.Fatal("declined removal lost character")
	}
	body = confirm("Rowan", list(1).DeleteRevision)
	send(1, "&list=1", body, 204)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("founder file remains")
	}
	if card := list(1); card.Hero != "" || card.DeleteRevision != "" {
		t.Fatal("stale character preview")
	}
	send(1, "", create, 200)
	send(1, "&list=1", body, 409)
	if data, err := os.ReadFile(other); err != nil || string(data) != string(original) {
		t.Fatal("other save changed")
	}
	body = confirm("Rowan", list(2).DeleteRevision)
	if err := os.Rename(other, other+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, original, 0600); err != nil {
		t.Fatal(err)
	}
	send(2, "&list=1", body, 409)
	if _, err := os.Stat(other); err != nil {
		t.Fatal("replacement deleted")
	}
	h, err = g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	send(2, "&list=1", confirm("Rowan", list(2).DeleteRevision), 204)
	if list(2).Hero != "" || list(1).Name != "Rowan" {
		t.Fatal("wrong slot deleted")
	}
}

func TestDeleteProtectsReserve(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "reserve.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	f.creationStep(fieldCommand{Action: "create:alden:cleave:Rowan"})
	f.unlock("rook")
	if f.Progress.Size != 1 || !f.Unlocked["rook"] {
		t.Fatal("expected a recruit in reserve")
	}
	s := newShelf(g, fieldShared, path, f)
	w := httptest.NewRecorder()
	s.list(w, f, path, true)
	var cards []saveCard
	if err := json.Unmarshal(w.Body.Bytes(), &cards); err != nil {
		t.Fatal(err)
	}
	if cards[0].CompanySize != 2 || cards[0].DeleteRevision != "" {
		t.Fatal("reserve not protected")
	}
	if err := s.deleteSave(0, "Rowan", ""); err == nil {
		t.Fatal("deleted protected company")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestShelfPages(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "founders.json")
	h, err := g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	step := func(query, body string, want int) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/step?"+query, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d", query, w.Code, want)
		}
		return w.Body.Bytes()
	}
	list := func(query string, count int) []saveCard {
		t.Helper()
		var cards []saveCard
		if err := json.Unmarshal(step("list=1&"+query, "{}", 200), &cards); err != nil || len(cards) != count {
			t.Fatalf("%s: got %d cards, want %d, error %v", query, len(cards), count, err)
		}
		for i, card := range cards {
			if card.Slot != i+1 {
				t.Fatalf("card %d has slot %d", i, card.Slot)
			}
		}
		return cards
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	step("pages=1", `{"action":"create:alden:cleave:Rowan"}`, 200)
	list("pages=1", 9)
	step("pages=1&slot=10", "{}", 400)
	step("pages=1&list=1&copy=10", "{}", 409)
	for n := 2; n <= 9; n++ {
		if err := os.WriteFile(fmt.Sprintf("%s.company-%02d.json", path, n), read(path), 0600); err != nil {
			t.Fatal(err)
		}
	}
	list("slot=1", 9)
	cards := list("slot=1&pages=1", 18)
	if cards[8].Name != "Rowan" || cards[9].Hero != "" || cards[9].Unavailable {
		t.Fatal(cards)
	}
	original := read(path)
	for _, query := range []string{"slot=10", "slot=10&pages=0", "pages=1&slot=19", "pages=1&slot=100", "pages=1&slot=-1"} {
		step(query, "{}", 400)
	}
	step("list=1&copy=10", "{}", 409)
	step("pages=1&list=1&copy=19", "{}", 409)
	const tenth = "slot=10&pages=1"
	if !strings.Contains(string(step(tenth, `{"init":true}`, 200)), `"creating":true`) {
		t.Fatal("slot ten did not open the creator")
	}
	if list(tenth, 18)[9].Hero != "" {
		t.Fatal("blank company already occupied")
	}
	if _, err := os.Stat(path + ".company-10.json"); !os.IsNotExist(err) {
		t.Fatal("opening the creator wrote a save")
	}
	const collision = "slot=11&pages=1"
	step(collision, `{"init":true}`, 200)
	other := path + ".company-11.json"
	if err := os.WriteFile(other, original, 0600); err != nil {
		t.Fatal(err)
	}
	step(collision, `{"action":"create:kest:chain:Wren"}`, 409)
	step(collision, `{"action":"loot-auto:on"}`, 409)
	step(collision, `{"init":true}`, 409)
	step(collision+"&list=1", "{}", 409)
	if !slices.Equal(read(other), original) || !list(tenth, 18)[10].Unavailable {
		t.Fatal("stale client modified the other company's save")
	}
	step(tenth, `{"action":"create:kest:chain:Wren"}`, 200)
	if cards := list(tenth+"&copy=18", 18); cards[9].Name != "Wren" || cards[17].Name != "Wren" || cards[11].Hero != "" {
		t.Fatal("paged copy did not preserve the gap", cards)
	}
	step(tenth+"&list=1&copy=1", "{}", 409)
	step("slot=18&pages=1&list=1&copy=10", "{}", 409)
	if !slices.Equal(read(path), original) {
		t.Fatal("creating another company changed slot one")
	}
	h, err = g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if cards := list(tenth, 18); cards[0].Name != "Rowan" || cards[9].Name != "Wren" || cards[9].Level != 1 || cards[10].Name != "Rowan" || cards[17].Name != "Wren" {
		t.Fatal("lost a company after restart", cards)
	}
	step("slot=10", "{}", 400)
	list("slot=1", 9)
	g.drillSeed = original
	h, err = g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	list("pages=1", 1)
	step(tenth, "{}", 400)
	step("pages=1&list=1&copy=10", "{}", 409)
}

func TestShelfPageBoundaries(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	s := newShelf(g, fieldShared, filepath.Join(t.TempDir(), "party.json"), &fieldSession{})
	for i := 1; i < maxCompanies; i++ {
		if err := os.WriteFile(s.path(i), []byte("invalid"), 0600); err != nil {
			t.Fatal(err)
		}
		if n := s.cardCount(s.sessions[0], true); n != min(maxCompanies, ((i+1)/9+1)*9) {
			t.Fatalf("%d occupied, %d visible", i+1, n)
		}
	}
	if _, ok := s.slot("99", true); !ok {
		t.Fatal("last page inaccessible")
	}
	if _, ok := s.slot("100", true); ok {
		t.Fatal("advanced beyond the last page")
	}
	if card := s.card(98); !card.Unavailable || s.sessions[98] != nil {
		t.Fatal("unreadable save reported free or opened a session")
	}
	if err := s.duplicate(s.sessions[0], "99", true); err == nil {
		t.Fatal("overwrote an unreadable company")
	}
}

func TestCopyAdventure(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "hero.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	s := newShelf(g, fieldShared, path, f)
	if s.duplicate(f, "2", false) == nil {
		t.Fatal("empty source")
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err = s.open(1); err != nil {
		t.Fatal(err)
	}
	if err = s.duplicate(f, "2", false); err != nil {
		t.Fatal(err)
	}
	f.Gold += 17
	for _, dest := range []string{"", "1", "2", "10", "-1", "../"} {
		if s.duplicate(f, dest, false) == nil {
			t.Fatal(dest)
		}
	}
	copy, err := s.open(1)
	if err != nil {
		t.Fatal(err)
	}
	if copy.creating || copy.Gold != f.Gold-17 || copy.FounderName != "Rowan" || copy.Home == nil {
		t.Fatal("copy state")
	}
	copy.questItem("test", 3)
	if f.Marks["test"] != 0 {
		t.Fatal("shared progress")
	}
}

func TestShelfMatchesDisplayedHero(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Progress.XP = f.rules.Levels[11]
	f.XPCredit = 0
	id := f.Lineup[f.Leader]
	f.Masteries = map[string]masteryTrack{}
	f.restyle(id + ":123255:laurel")
	if f.level() <= f.heroLevel(id) {
		t.Fatal("need a veteran company ahead of this hero")
	}
	s := newShelf(testGame(t), fieldShared, "", f)
	check := func(want heroStyle) {
		t.Helper()
		w := httptest.NewRecorder()
		s.list(w, f, "", false)
		var cards []saveCard
		if err := json.Unmarshal(w.Body.Bytes(), &cards); err != nil || len(cards) != 1 {
			t.Fatalf("list: %s", w.Body.String())
		}
		c := cards[0]
		if c.Hero != id || c.Appearance != want.Look || c.Headwear != want.Hat || c.Level != f.heroLevel(id) {
			t.Fatalf("unexpected card for %s: %+v", id, c)
		}
	}
	check(heroStyle{Look: "123255", Hat: "laurel"})
	f.Founder = id
	f.FounderLook = "010000"
	f.FounderHeadwear = "wings"
	check(heroStyle{Look: "010000", Hat: "wings"})
}

func TestShelfRecruitCheckpoint(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "campaign.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	s := newShelf(g, fieldShared, path, f)
	pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan:laurel:123255"})
	pulse(f, fieldCommand{Action: "story:leave"})
	trainToVeteranLevel(f, 5)
	pulse(f, fieldCommand{Action: "story:mira"})
	playChapter(t, f, f.story("mira"), 0)
	if err := s.duplicate(f, "2", false); err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "story:leave"})
	home, solo := s.card(0), s.card(1)
	copy, err := s.open(1)
	if err != nil {
		t.Fatal(err)
	}
	hero := copy.hero(copy.soloID())
	if hero.ID != "mira" || copy.Chapters[hero.ID] != 1 || home.Hero != "alden" || home.Name != "Rowan" || home.Level <= copy.heroLevel(hero.ID) {
		t.Fatal("expected separate founder and recruit checkpoints", home, hero.ID)
	}
	chapter, objective := copy.resumeNote()
	if solo.Hero != hero.ID || solo.Name != hero.Name || solo.Career != hero.Title || solo.Level != copy.heroLevel(hero.ID) || solo.Headwear != "" || solo.Appearance != "" {
		t.Fatalf("resuming %s level %d but the card shows %+v", hero.Name, copy.heroLevel(hero.ID), solo)
	}
	if solo.Chapter != chapter || solo.Objective != objective || !strings.Contains(solo.Recap, home.Name) || s.card(1) != solo {
		t.Fatal("lost founder or checkpoint when resuming", solo, s.card(1))
	}
}

func TestShelfSuggestedQuest(t *testing.T) {
	f := fresh(t)
	f.addCompanion("rook")
	f.awardXP(f.rules.Levels[3])
	v := f.frame(false)
	title, task := f.resumeNote()
	if v.Guidance != "smith" || title != "A sharper edge" || task != "Speak to Miner Linn" {
		t.Fatal(v.Level, v.Guidance, title, task)
	}
	f.Pinned = "letter"
	f.HideObjective = true
	title, task = f.resumeNote()
	if title != "A bell beneath the river" || task != "Speak to Warden Elin" {
		t.Fatal(title, task)
	}
}

func TestAdventureGuidance(t *testing.T) {
	v := fieldFrame{Level: 4}
	check := func(want string) {
		t.Helper()
		if got := v.guidance(); got != want {
			t.Fatalf("guided to %q, want %q", got, want)
		}
	}
	v.Quests = []journalEntry{
		{ID: "done", Done: true, Ready: true},
		{ID: "side", Level: 4, Offer: true},
		{ID: "campaign", Level: 3, Offer: true, Recommended: true},
	}
	check("campaign")
	v.Frontier = rescueView{Available: true, Done: true, NextExpedition: true}
	check("@frontier")
	v.Frontier.Replay, v.Frontier.Offer = true, true
	check("campaign")
	v.Pinned = "confluence"
	check("@frontier")
	v.Pinned = ""
	v.Frontier.Offer = false
	check("@frontier")
	v.Quests = append(v.Quests, journalEntry{ID: "started", Level: 4})
	check("started")
	v.Quests = append(v.Quests, journalEntry{ID: "turn", Ready: true, Action: "quest:claim"})
	check("turn")
	v.Pinned = "side"
	check("side")
	v.Story.ID = "rook"
	check("@story")
	v.Pinned = "detour_rook"
	v.Quests = append(v.Quests, journalEntry{ID: v.Pinned})
	check(v.Pinned)
	v.TownWork = &projectView{Route: &workBearing{}}
	check("@work")
	v.Pinned = "rare_rook"
	v.Quests = append(v.Quests, journalEntry{ID: v.Pinned})
	check(v.Pinned)
	v.Frontier.Active = true
	check("@frontier")
}

func readyCraftOrders(f *fieldSession) {
	for _, id := range []string{"smith", "brew", "soup"} {
		f.questItem("accepted:"+id, 1)
		f.questItem("order:"+id, 1)
	}
	f.questItem("investigate:smith", 2)
	f.Pinned = ""
}

func TestResumeQuarryRepair(t *testing.T) {
	f := fresh(t)
	f.questItem("accepted:smith", 1)
	f.questItem("investigate:smith", 1)
	f.questItem("order:smith", 1)
	f.journalAction("pin:smith")
	f = reloadOrders(t, f)
	if _, next := f.resumeNote(); !strings.Contains(next, "Cut the frayed cable") {
		t.Fatalf("expected repair directions, got %q", next)
	}
	f.warp(f.place("quarry_road").point)
	use(t, f, "quarry_road")
	f = reloadOrders(t, f)
	if _, next := f.resumeNote(); next != "Go to Miner Linn" {
		t.Fatalf("expected return directions, got %q", next)
	}
}

func TestNearestTurnIn(t *testing.T) {
	f := fresh(t)
	readyCraftOrders(f)
	check := func(id, label string) {
		t.Helper()
		v := f.frame(false)
		_, note := f.resumeNote()
		q := slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })
		if q < 0 || f.questBook[q].ReturnNote == "" || !slices.ContainsFunc(v.Quests, func(row journalEntry) bool {
			return row.ID == id && row.Ready && row.Description == f.questBook[q].ReturnNote
		}) {
			t.Fatalf("missing return directions for %s", id)
		}
		if v.Guidance != id || note != label {
			t.Fatalf("expected %s / %s, got %s / %s", id, label, v.Guidance, note)
		}
	}
	check("soup", "Go to Warden Elin")
	f.journalAction("pin:smith")
	check("smith", "Go to Miner Linn")
	f.journalAction("pin:auto")
	f = reloadOrders(t, f)
	check("soup", "Go to Warden Elin")
	f.warp(f.place("warden").point)
	check("soup", "Claim from Warden Elin")
	if !f.questAction("quest:soup") {
		t.Fatal("could not claim soup")
	}
	check("brew", "Go to Tess the Weaver")
	f.warp(f.place("shaft").point)
	check("smith", "Claim from Miner Linn")
}

func TestShelfProjectAndGuide(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			pulse(f, fieldCommand{Action: "story:visit:" + d.ID})
			run, stop := guideSupplyStage(t, d)
			f.Fellows = map[string]*fellowshipRun{d.ID: run}
			pulse(f, fieldCommand{Action: "track:town:" + d.ID + ":" + d.Project.Tasks[0].At})
			v := reloadOrders(t, f).frame(false)
			if v.Guidance != "@work" || !strings.Contains(f.resumeRecap(&v), v.TownWork.Need) {
				t.Fatal("missing project context")
			}
			v = pulse(f, fieldCommand{Action: "guide:track:" + fellowID(d.ID, stop.Sources[1].At)})
			if v.Guidance != "@story" || !strings.Contains(f.resumeRecap(&v), "Materials 0/2") {
				t.Fatal("missing guide progress", f.resumeRecap(&v))
			}
			run.Collected = 2
			run.SecondFirst = false
			v = reloadOrders(t, f).frame(false)
			if !strings.Contains(f.resumeRecap(&v), "Materials 1/2") || v.Story.Action != "use:"+fellowID(d.ID, stop.Sources[0].At) {
				t.Fatal("lost remaining material", f.resumeRecap(&v), v.Story.Action)
			}
		})
	}
}

func TestShelfRecovery(t *testing.T) {
	f := fallenCompany(t)
	readyCraftOrders(f)
	f.Pinned = "soup"
	check := func(want string) {
		t.Helper()
		v := f.frame(false)
		_, next := v.resumeNote()
		if next != want {
			t.Fatalf("expected %s, got %s", want, next)
		}
	}
	check("Release spirit")
	v := pulse(f, fieldCommand{Action: "recovery:release"})
	if v.Afterlife == nil || v.Afterlife.Distance <= 0 {
		t.Fatal("missing route to body")
	}
	check(fmt.Sprintf("Walk to body · %.0f m", math.Ceil(v.Afterlife.Distance)))
	f.warp(v.Afterlife.point)
	check("Reclaim body")
	pulse(f, fieldCommand{Action: "recovery:reclaim"})
	check("Go to Warden Elin")
	v = f.frame(false)
	if !strings.Contains(f.resumeRecap(&v), "broth") {
		t.Fatal("missing quest context after recovery", f.resumeRecap(&v))
	}
}

func TestShelfReadyQuest(t *testing.T) {
	f := fresh(t)
	f.questItem("done:letter", 1)
	f.questItem("accepted:watch", 1)
	f.Pinned = "watch"
	check := func(want string) {
		t.Helper()
		title, action := f.resumeNote()
		if title != "The night watch" || action != want {
			t.Fatalf("resume card %q / %q, want %q", title, action, want)
		}
	}
	check("Mill Bat · Mill bridge")
	f.questKill(f.foe("mill_bat"))
	f.questKill(f.foe("stalker"))
	check("Go to Warden Elin")
	f.Pinned = ""
	check("Go to Warden Elin")
	f.warp(f.place("warden").point)
	check("Claim from Warden Elin")
}

func TestShelfContract(t *testing.T) {
	f := contractParty(t, "brin")
	f.questItem("contract:brin", 1)
	f.questItem("relic:brin", 2)
	f.Pinned = ""
	v := pulse(f, fieldCommand{Action: "contract:brin"})
	job := v.resumeBooking()
	if job == nil || !strings.Contains(job.Objective, "pit hounds") {
		t.Fatal("missing booked relic path", job)
	}
	f = reloadOrders(t, f)
	v = f.frame(false)
	if chapter, goal := v.resumeNote(); chapter != job.Name || goal != job.Objective || !strings.Contains(f.resumeRecap(&v), "Roster") {
		t.Fatal("missing departure", chapter, goal, f.resumeRecap(&v))
	}
	v.Pinned, v.Guidance = "watch", "watch"
	if v.resumeBooking() != nil {
		t.Fatal("booking hid pinned quest")
	}
	f.contractCommand("depart:brin")
	if f.Contract == nil {
		t.Fatal("no departure")
	}
	for i, stage := range f.contract("brin").Stages {
		if stage.Waves > 1 {
			f.Contract.Index = i
			break
		}
	}
	f.warp(f.contractGoal().point)
	f.spawnWave()
	f = reloadOrders(t, f)
	v = f.frame(false)
	if !strings.Contains(f.resumeRecap(&v), "Wave 1 of") {
		t.Fatal("missing active wave", f.resumeRecap(&v))
	}
	for _, e := range f.contractEnemies() {
		if e.HP > 0 {
			f.hit(e, tank, 2*e.HP, "link")
		}
	}
	f = reloadOrders(t, f)
	v = f.frame(false)
	if !strings.Contains(f.resumeRecap(&v), "Wave 2") || !strings.Contains(f.resumeRecap(&v), "2.5 s") {
		t.Fatal("missing reinforcement time", f.resumeRecap(&v))
	}
	f.Afterlife = &fieldRecovery{Stage: "fallen"}
	if !strings.Contains(f.resumeRecap(&v), "graveyard") {
		t.Fatal("battle hid recovery")
	}
	f = reloadOrders(t, lootContractAtReturn(t, "brin", false))
	v = f.frame(false)
	if !strings.Contains(f.resumeRecap(&v), "Choose a relic") || !strings.Contains(v.Story.Objective, f.story("brin").Resident) {
		t.Fatal("missing reward handoff", f.resumeRecap(&v), v.Story.Objective)
	}
}

func TestContractMenuPause(t *testing.T) {
	f := contractParty(t, "brin")
	f.contractAction("brin")
	for index, stage := range f.contract("brin").Stages {
		if stage.Elite != "" {
			f.Contract.Index = index
			break
		}
	}
	f.warp(f.contractGoal().point)
	f.contractSite(f.contractGoal())
	if f.Contract.Delay == 0 {
		t.Fatal("expected guardian warning")
	}
	f.Contract.Delay = .15
	path := filepath.Join(t.TempDir(), "company.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	h, err := g.fieldHandler(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	step := func(url, body string) fieldFrame {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", url, strings.NewReader(body)))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var v fieldFrame
		if !strings.Contains(url, "list") {
			if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
				t.Fatal(err)
			}
		}
		return v
	}
	check := func(label string, v fieldFrame) {
		t.Helper()
		if v.ContractID != "brin" || v.Reinforcements == nil || v.Reinforcements.Remaining != .15 || v.Combat {
			t.Fatalf("%s consumed the warning: %+v", label, v.Reinforcements)
		}
	}
	check("load", step("/step", `{"init":true}`))
	time.Sleep(200 * time.Millisecond)
	check("scene warmup", step("/step", "{}"))
	step("/step?list&copy=2", "{}")
	time.Sleep(200 * time.Millisecond)
	check("continue", step("/step", "{}"))
	check("copy", step("/step?slot=2", `{"init":true}`))
	time.Sleep(200 * time.Millisecond)
	check("cached slot", step("/step", `{"init":true}`))
	check("loaded", step("/step", "{}"))
	time.Sleep(200 * time.Millisecond)
	check("settings", step("/step", `{"resume_menu":true}`))
	time.Sleep(200 * time.Millisecond)
	if v := step("/step", "{}"); v.Reinforcements != nil || !v.Combat {
		t.Fatal("warning never resolved after play resumed")
	}
}

func TestShelfJourney(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "save.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	key := detourID("alden")
	f.Pinned = key
	f.questItem(key, 1)
	f.Marks["lit:"+key] = 2
	f.Marks["first_basket:"+key] = 2
	island := f.place(stopID("alden", 2))
	f.warp(island.point)
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	f, err = g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	v := f.frame(false)
	if got := f.resumeLocation(&v); got != island.Name {
		t.Fatal("island", got, island.Name)
	}
	if got := f.resumeRecap(&v); got != f.story("alden").Detour.Stops[2].FirstBasket.Line {
		t.Fatal("first delivery", got, v.Guidance)
	}
	f.Afterlife = &fieldRecovery{Stage: "spirit"}
	if !strings.Contains(f.resumeRecap(&v), "spirit") {
		t.Fatal("lost spirit recovery")
	}
	f.Afterlife = nil
	v.Guidance = "offer"
	v.Quests = []journalEntry{{ID: "offer", Region: "Sootscar", Level: 6, Offer: true, Description: "Unseen outcome"}}
	if got := f.resumeRecap(&v); got != "Quest available in Sootscar · Level 6" {
		t.Fatal("unaccepted quest", got)
	}
	v.Guidance = "@story"
	v.Story.Notes = []storyNote{{Text: "First"}, {Text: "Second\nAnswer"}}
	if got := shortRecap(f.resumeRecap(&v)); got != "Second" {
		t.Fatal(got)
	}
}

func TestShelfVaultLocation(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("vault_exit").point)
	v := f.frame(false)
	if got := f.resumeLocation(&v); got == "" || got == f.almanac.Places["vale"].Name {
		t.Fatal("vault", got)
	}
}
