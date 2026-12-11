package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/digitaldrywood/kithlands/internal/gamedata"
)

func TestEncounter(t *testing.T) {
	h := handler(gamedata.Load("../../../shared"))
	request := func(method, path string, status int) frame {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, status)
		}
		var f frame
		if status == http.StatusOK {
			if err := json.Unmarshal(w.Body.Bytes(), &f); err != nil {
				t.Fatal(err)
			}
		}
		return f
	}
	request("POST", "/attack", http.StatusConflict)
	initial := request("GET", "/start", http.StatusOK)
	if initial.HeroHP <= 0 || initial.HeroHP != initial.HeroMax || initial.EnemyHP <= 0 || initial.EnemyHP != initial.EnemyMax {
		t.Fatalf("bad initial state %+v", initial)
	}
	prev := initial
	for range 50 {
		f := request("POST", "/attack", http.StatusOK)
		t.Logf("%+v", f)
		if prev.HeroHP-f.Taken != f.HeroHP || prev.EnemyHP-f.Dealt != f.EnemyHP || (!f.HeroActed && !f.EnemyActed) {
			t.Fatalf("invalid transition %+v -> %+v", prev, f)
		}
		prev = f
		if f.Result != "" {
			break
		}
	}
	if prev.Result != "won" || prev.EnemyHP != 0 {
		t.Fatalf("unexpected outcome %+v", prev)
	}
	request("POST", "/attack", http.StatusConflict)
	if got := request("GET", "/start", http.StatusOK); got != initial {
		t.Fatalf("unexpected restart %+v", got)
	}
}
