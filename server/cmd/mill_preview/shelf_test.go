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
