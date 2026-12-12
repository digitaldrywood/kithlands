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
