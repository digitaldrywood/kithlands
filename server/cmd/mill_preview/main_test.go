package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func testGame(t *testing.T) *game {
	t.Helper()
	g, err := loadGame("../../../shared")
	if err != nil {
		t.Fatal(err)
	}
	return g
}

type client struct {
	t *testing.T
	h http.Handler
}

func preview(t *testing.T, g *game, save string) client {
	t.Helper()
	h, err := g.handler(save)
	if err != nil {
		t.Fatal(err)
	}
	return client{t, h}
}

func (c client) request(id string, want int) frame {
	c.t.Helper()
	r := httptest.NewRequest("GET", "/state", nil)
	if id != "" {
		r = httptest.NewRequest("POST", "/act", strings.NewReader(`{"action":"`+id+`"}`))
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if w.Code != want {
		c.t.Fatalf("%s status %d, want %d: %s", id, w.Code, want, w.Body.String())
	}
	var f frame
	if want == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &f); err != nil {
			c.t.Fatal(err)
		}
		if len(f.Actions) == 0 || len(f.Actions) > 6 || f.Events == nil {
			c.t.Fatalf("invalid frame %+v", f)
		}
	}
	return f
}

func (c client) act(id string) frame {
	c.t.Helper()
	return c.request(id, http.StatusOK)
}

func (c client) win(wins int) frame {
	c.t.Helper()
	f := c.act("fight")
	if f.Enemy == nil {
		c.t.Fatal("encounter did not start")
	}
	healing, damage := false, false
	for turn := 1; f.Enemy != nil && turn <= 20; turn++ {
		f = c.act("attack")
		c.t.Logf("fight %d turn %d hp %d events %+v %s", wins, turn, f.Party[0].HP, f.Events, f.Message)
		for _, e := range f.Events {
			if e.Actor == healer && e.Amount < 0 {
				healing = true
			}
			if e.Actor == striker && e.Amount > 0 {
				damage = true
			}
		}
	}
	if f.Wins != wins || f.Enemy != nil || f.GearRank < wins {
		c.t.Fatalf("failed encounter %d: %+v", wins, f)
	}
	if len(f.Party) > 1 && !damage || len(f.Party) == 3 && !healing {
		c.t.Fatalf("no companion actions for party of %d", len(f.Party))
	}
	return f
}

func TestAdventure(t *testing.T) {
	g := testGame(t)
	path := filepath.Join(t.TempDir(), "progress", "save.json")
	c := preview(t, g, path)
	first := c.act("")
	if len(first.Party) != 1 || first.Enemy != nil || first.Level != 1 || first.GearRank != 0 {
		t.Fatalf("unexpected start %+v", first)
	}
	for _, id := range []string{"attack", "recruit", "craft", "harvest", "potion", "invalid"} {
		c.request(id, http.StatusConflict)
	}
	c.act("plant")
	c.request("harvest", http.StatusConflict)
	c.act("gather")
	c.request("gather", http.StatusConflict)
	f := c.win(1)
	if !f.Planted || !f.Ripe || !f.Herbs {
		t.Fatalf("expected ripe crops after fight %+v", f)
	}
	c.act("recruit")
	c.request("recruit", http.StatusConflict)
	c.act("harvest")
	crafted := c.act("craft")
	if crafted.GearRank != 2 || crafted.Planted || crafted.Gear == f.Gear {
		t.Fatalf("craft failed %+v", crafted)
	}
	c.request("craft", http.StatusConflict)
	c.act("rest")
	c.win(2)
	c.act("recruit")
	f = c.act("rest")
	if !f.Boss || f.Level < 2 || len(f.Party) != 3 {
		t.Fatalf("unexpected boss party %+v", f)
	}
	c.win(3)
	wanted := c.act("")
	got := preview(t, g, path).act("")
	if !reflect.DeepEqual(wanted, got) {
		t.Fatalf("persistent state mismatch %+v %+v", wanted, got)
	}
	c.act("rest")
	c.win(4)
}

func TestCombatSave(t *testing.T) {
	g := testGame(t)
	path := filepath.Join(t.TempDir(), "save")
	c := preview(t, g, path)
	c.act("fight")
	c.request("craft", http.StatusConflict)
	c.request("rest", http.StatusConflict)
	c.request("potion", http.StatusConflict)
	for range 4 {
		f := c.act("guard")
		if f.Party[0].HP < f.Party[0].MaxHP {
			break
		}
	}
	before := c.act("")
	if before.Enemy == nil {
		t.Fatal("unexpected combat end")
	}
	other := preview(t, g, path)
	if got := other.act(""); !reflect.DeepEqual(before, got) {
		t.Fatalf("combat state lost %+v", got)
	}
	a, b := c.act("potion"), other.act("potion")
	if len(a.Events) == 0 || a.Events[0].Amount >= 0 || !reflect.DeepEqual(a, b) {
		t.Fatalf("potion or replay failed %+v %+v", a, b)
	}
	if got := c.act("retreat"); got.Enemy != nil || got.Wins != 0 {
		t.Fatal("retreat granted reward")
	}
}

func TestDefeat(t *testing.T) {
	c := preview(t, testGame(t), "")
	f := c.act("fight")
	for round := 0; round < 60 && f.Enemy != nil; round++ {
		f = c.act("guard")
	}
	if f.Enemy != nil || f.Wins != 0 || f.Party[0].HP != f.Party[0].MaxHP {
		t.Fatalf("defeat did not recover %+v", f)
	}
	c.act("fight")
}

func TestSaveFailure(t *testing.T) {
	g := testGame(t)
	path := filepath.Join(t.TempDir(), "save")
	c := preview(t, g, path)
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	c.request("plant", http.StatusInternalServerError)
	if c.act("").Planted {
		t.Fatal("uncommitted change was applied")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"Version":1,"Size":7}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := g.handler(path); err == nil {
		t.Fatal("accepted invalid save")
	}
}

func TestLootUpgrades(t *testing.T) {
	g := testGame(t)
	prev := g.data.WeaponByID(g.weapon(state{}))
	for rank := 1; rank <= len(g.Loot); rank++ {
		next := g.data.WeaponByID(g.weapon(state{Weapon: rank}))
		if next.Power <= prev.Power || next.HitPct < prev.HitPct || next.CritPct < prev.CritPct {
			t.Errorf("rank %d %q is not a strict upgrade over %q", rank, next.Name, prev.Name)
		}
		prev = next
	}
}

func TestGrowingAndCrafting(t *testing.T) {
	g := testGame(t)
	s := state{Size: 1, HP: [enemyID]int{10}}
	before := g.member(s, tank)
	for cycle := 1; cycle <= maxWeave+1; cycle++ {
		for _, id := range []string{"plant", "gather", "rest", "harvest", "craft"} {
			if _, ok := g.apply(&s, id); !ok {
				t.Fatalf("cycle %d: cannot %s", cycle, id)
			}
		}
		if s.Herbs != 0 || s.Crops != 0 || s.Potions != cycle || s.Weave != min(cycle, maxWeave) {
			t.Fatalf("bad resource balance: %+v", s)
		}
	}
	after := g.member(s, tank)
	if after.ArmorAbsorb != before.ArmorAbsorb+maxWeave || after.WeaponPower != before.WeaponPower+2*maxWeave {
		t.Fatal("woven equipment did not affect combat")
	}
}

func TestWebPreview(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("Mill"), 0600); err != nil {
		t.Fatal(err)
	}
	api, err := testGame(t).handler("")
	if err != nil {
		t.Fatal(err)
	}
	h := withWeb(api, dir)
	for _, tc := range []struct{ method, path, body, want string }{
		{"GET", "/", "", "Mill"},
		{"GET", "/state", "", "party"},
		{"POST", "/act", `{"action":"plant"}`, `"planted":true`},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}

func TestWebAssetCompression(t *testing.T) {
	dir := t.TempDir()
	h := withWeb(http.NotFoundHandler(), dir)
	for file, mimeType := range map[string]string{
		"index.js":   "text/javascript; charset=utf-8",
		"index.wasm": "application/wasm",
		"index.pck":  "application/octet-stream",
	} {
		path := filepath.Join(dir, file)
		if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}

		check := func(accept, byteRange, encoding, body string, status int) {
			t.Helper()
			req := httptest.NewRequest("GET", "/"+file, nil)
			req.Header.Set("Accept-Encoding", accept)
			req.Header.Set("Range", byteRange)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			head := rec.Header()
			if rec.Code != status || rec.Body.String() != body || head.Get("Content-Type") != mimeType ||
				head.Get("Content-Encoding") != encoding || head.Get("Vary") != "Accept-Encoding" ||
				head.Get("Content-Length") != strconv.Itoa(len(body)) {
				t.Fatalf("%s accept %q range %q got %d %v %q", file, accept, byteRange, rec.Code, head, rec.Body.String())
			}
		}

		check("gzip", "", "", "original", 200)
		if err := os.WriteFile(path+".gz", []byte("sidecar"), 0600); err != nil {
			t.Fatal(err)
		}
		check("br, GZip; q=0.5", "", "gzip", "sidecar", 200)
		check("*", "", "gzip", "sidecar", 200)
		check("*, gzip;q=0", "", "", "original", 200)
		check("", "", "", "original", 200)
		check("gzip", "bytes=0-2", "", "ori", 206)
		if err := os.WriteFile(path+".br", []byte("brotli"), 0600); err != nil {
			t.Fatal(err)
		}
		check("gzip, br", "", "br", "brotli", 200)
		check("gzip, br;q=0.2", "", "gzip", "sidecar", 200)
		check("br;q=0, *", "", "gzip", "sidecar", 200)
		check("br;q=NaN, gzip;q=0", "", "", "original", 200)
		check("br", "bytes=0-2", "", "ori", 206)
		old := time.Unix(1, 0)
		if err := os.Chtimes(path+".br", old, old); err != nil {
			t.Fatal(err)
		}
		check("br, gzip", "", "gzip", "sidecar", 200)
		if err := os.Chtimes(path+".gz", old, old); err != nil {
			t.Fatal(err)
		}
		check("gzip", "", "", "original", 200)
	}
}

func TestWebLandscapeCaching(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "packs"), 0700); err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("ab", 32) + ".zip"
	for _, name := range []string{hash, "stale.zip"} {
		if err := os.WriteFile(filepath.Join(dir, "packs", name), []byte("landscape"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	handler := withWeb(http.NotFoundHandler(), dir)
	for _, name := range []string{hash, "stale.zip", strings.Repeat("f", 64) + ".zip"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/packs/"+name, nil))
		cache := rec.Header().Get("Cache-Control")
		if name == hash {
			if rec.Code != 200 || rec.Body.String() != "landscape" || !strings.Contains(cache, "immutable") {
				t.Fatalf("expected immutable landscape, got %d %s", rec.Code, cache)
			}
		} else if rec.Code != 404 || cache != "" {
			t.Fatalf("unexpected cache for %s, got %d %s", name, rec.Code, cache)
		}
	}
}
