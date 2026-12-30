// Command mill_preview serves one local Old Mill adventure to the Godot client.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/digitaldrywood/kithlands/internal/gamedata"
)

var desktopLaunch func() error

func main() {
	if desktopLaunch != nil {
		if err := desktopLaunch(); err != nil {
			log.Fatal(err)
		}
		return
	}
	shared := flag.String("shared", "../shared", "path to shared game data")
	save := flag.String("save", "", "local adventure JSON file (empty keeps progress in memory)")
	web := flag.String("web", "", "optional Godot web export directory")
	create := flag.Bool("create", false, "choose a founder for a new real-time expedition")
	drill := flag.Bool("drill", false, "practice from a read-only field save with in-game retries")
	field := flag.Bool("field", false, "run the real-time expedition")
	port := flag.Int("port", 18767, "loopback server port")
	report := flag.Bool("report-port", false, "print the bound port on stdout when ready")
	flag.Parse()
	var lc net.ListenConfig
	listener, err := lc.Listen(context.Background(), "tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	g, err := loadGame(*shared)
	if err != nil {
		log.Fatal(err)
	}
	var h http.Handler
	if *drill {
		if !*field || *save == "" {
			log.Fatal("-drill requires -field and a practice -save")
		}
		g.drillSeed, err = os.ReadFile(*save)
		if err != nil {
			log.Fatal(err)
		}
	}
	if *field {
		g.chooseFounder = *create
		h, err = g.fieldHandler(*shared, *save)
	} else {
		h, err = g.handler(*save)
	}
	if err != nil {
		log.Fatal(err)
	}
	if api, ok := h.(*fieldAPI); ok {
		go api.warmShelf(context.Background())
	}
	if *web != "" {
		h = withWeb(h, *web)
	}
	s := http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Old Mill preview on http://%s", listener.Addr())
	if *report {
		fmt.Println(listener.Addr().(*net.TCPAddr).Port)
	}
	log.Fatal(s.Serve(listener))
}

type game struct {
	trialReport               func(*fieldSession) *trialXPReport
	talentBand                *talentBook
	drillSeed                 []byte
	chooseFounder             bool
	data                      *gamedata.GameData
	Company                   []struct{ Name, Role, Class string }
	Monster, Difficulty       string
	Potion, Herb, Crop, Craft string
	Strike, Mend              string
	Loot                      []string
	Waves                     []struct {
		Name    string
		HPBonus int `json:"hp_bonus"`
		Power   int
	}
	Actions []option
}

func loadGame(shared string) (*game, error) {
	body, err := os.ReadFile(filepath.Join(shared, "mill_preview.json"))
	if err != nil {
		return nil, err
	}
	g := &game{data: gamedata.Load(shared)}
	if err = json.Unmarshal(body, g); err != nil {
		return nil, err
	}
	if len(g.Company) != enemyID || len(g.Waves) != enemyID || len(g.Loot) < enemyID ||
		g.data.MonsterByID(g.Monster) == nil || g.data.ConsumableByID(g.Potion) == nil ||
		g.data.SpellByID(g.Strike) == nil || g.data.SpellByID(g.Mend) == nil {
		return nil, errors.New("invalid party, waves or item data in mill_preview.json")
	}
	for _, m := range g.Company {
		if g.data.ClassByID(m.Class) == nil {
			return nil, fmt.Errorf("unknown preview class %q", m.Class)
		}
	}
	if g.data.WeaponByID(g.weapon(state{})) == nil {
		return nil, errors.New("preview tank has no starting weapon")
	}
	for _, id := range g.Loot {
		if g.data.WeaponByID(id) == nil {
			return nil, fmt.Errorf("unknown preview loot %q", id)
		}
	}
	for _, id := range []string{"fight", "rest", "gather", "plant", "harvest", "recruit", "craft", "attack", "guard", "retreat", "potion"} {
		if g.option(id).ID == "" {
			return nil, fmt.Errorf("missing preview action %q", id)
		}
	}
	return g, nil
}

// State is a value type so a failed write never leaves a partially applied turn.
func (g *game) handler(path string) (http.Handler, error) {
	s := state{Version: 1, Size: 1, Potions: 1}
	s.HP[0] = g.member(s, 0).MaxHP
	if path != "" {
		b, err := os.ReadFile(path)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			return nil, err
		default:
			var saved state
			if err = json.Unmarshal(b, &saved); err != nil {
				return nil, fmt.Errorf("read adventure: %w", err)
			}
			if !g.valid(saved) {
				return nil, errors.New("invalid or incompatible Old Mill save")
			}
			s = saved
		}
	}
	var mu sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		f := g.snapshot(s, nil)
		mu.Unlock()
		writeFrame(w, f)
	})
	mux.HandleFunc("POST /act", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Action string `json:"action"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil || req.Action == "" {
			http.Error(w, "invalid action", http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		next := s
		events, ok := g.apply(&next, req.Action)
		if !ok {
			http.Error(w, "action unavailable", http.StatusConflict)
			return
		}
		if path != "" {
			if err := persist(path, next); err != nil {
				log.Printf("save: %v", err)
				http.Error(w, "could not save adventure", http.StatusInternalServerError)
				return
			}
		}
		s = next
		writeFrame(w, g.snapshot(s, events))
	})
	return mux, nil
}

func persist(path string, s state) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".mill-*")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.Remove(file.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("remove temporary save: %v", err)
		}
	}()
	encodeErr := json.NewEncoder(file).Encode(s)
	closeErr := file.Close()
	if err := errors.Join(encodeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func writeFrame(w http.ResponseWriter, f frame) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(f); err != nil {
		log.Printf("write frame: %v", err)
	}
}

func withWeb(api http.Handler, dir string) http.Handler {
	mux := http.NewServeMux()
	mountBuild(mux, dir, api)
	mux.Handle("POST /step", api)
	mux.Handle("POST /preferences", api)
	mux.Handle("GET /state", api)
	mux.Handle("POST /act", api)
	mux.Handle("GET /index.wasm", webAsset(filepath.Join(dir, "index.wasm"), "application/wasm"))
	mux.Handle("GET /index.js", webAsset(filepath.Join(dir, "index.js"), "text/javascript; charset=utf-8"))
	mux.Handle("GET /index.pck", webAsset(filepath.Join(dir, "index.pck"), "application/octet-stream"))
	// Each landscape URL contains the full SHA-256 of the compressed bytes.
	assets := http.FileServer(http.Dir(dir))
	mux.Handle("GET /packs/", http.NotFoundHandler())
	packs, _ := os.ReadDir(filepath.Join(dir, "packs"))
	for _, pack := range packs {
		file := pack.Name()
		if pack.Type().IsRegular() && len(file) == 68 && strings.HasSuffix(file, ".zip") && strings.Trim(file[:64], "0123456789abcdef") == "" {
			mux.HandleFunc("GET /packs/"+file, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				assets.ServeHTTP(w, r)
			})
		}
	}
	mux.Handle("GET /", assets)
	return mux
}

// webAsset serves the exact same export to browsers with or without precompression.
// Keep ranges in the original byte space for partial pack reads.
func webAsset(path, contentType string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Add("Vary", "Accept-Encoding")
		if src, err := os.Stat(path); err == nil && r.Header.Get("Range") == "" {
			best := float64(0)
			file, encoding, size := path, "", src.Size()
			for _, variant := range []struct{ name, ext string }{{"br", ".br"}, {"gzip", ".gz"}} {
				q := encodingWeight(r.Header.Values("Accept-Encoding"), variant.name)
				if q <= 0 || q < best {
					continue
				}
				side, err := os.Stat(path + variant.ext)
				if err != nil || !side.Mode().IsRegular() || side.ModTime().Before(src.ModTime()) || side.Size() == 0 || side.Size() >= src.Size() || (q == best && side.Size() >= size) {
					continue
				}
				best, file, encoding, size = q, path+variant.ext, variant.name, side.Size()
			}
			if encoding != "" {
				w.Header().Set("Content-Encoding", encoding)
				w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
				http.ServeFile(w, r, file)
				return
			}
		}
		http.ServeFile(w, r, path)
	})
}

func encodingWeight(headers []string, name string) float64 {
	wildcard := 0.0
	for _, header := range headers {
		for _, token := range strings.Split(header, ",") {
			encoding, params, err := mime.ParseMediaType(token)
			if err != nil {
				continue
			}
			allowed := 1.0
			if q, ok := params["q"]; ok {
				weight, err := strconv.ParseFloat(q, 64)
				allowed = 0
				if err == nil && weight > 0 && weight <= 1 {
					allowed = weight
				}
			}
			switch encoding {
			case name:
				return allowed
			case "*":
				wildcard = allowed
			}
		}
	}
	return wildcard
}
