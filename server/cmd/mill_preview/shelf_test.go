package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestCopyAdventure(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	path := filepath.Join(t.TempDir(), "hero.json")
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	s := newShelf(g, fieldShared, path, f)
	if s.duplicate(f, "2") == nil {
		t.Fatal("empty source")
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave:Rowan"})
	if err = f.save(path); err != nil {
		t.Fatal(err)
	}
	if _, err = s.open(1); err != nil {
		t.Fatal(err)
	}
	if err = s.duplicate(f, "2"); err != nil {
		t.Fatal(err)
	}
	f.Gold += 17
	for _, dest := range []string{"", "1", "2", "10", "-1", "../"} {
		if s.duplicate(f, dest) == nil {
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
		s.list(w, f, "")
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
