// Command mill_preview serves a single, repeatable local encounter for the
// Godot prototype. It has no accounts, persistent state or database.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/digitaldrywood/kithlands/internal/balance"
	"github.com/digitaldrywood/kithlands/internal/character"
	"github.com/digitaldrywood/kithlands/internal/combat"
	"github.com/digitaldrywood/kithlands/internal/gamedata"
	"github.com/digitaldrywood/kithlands/internal/inventory"
)

func main() {
	shared := flag.String("shared", "../shared", "path to shared game data")
	flag.Parse()
	s := http.Server{Addr: "127.0.0.1:18767", Handler: handler(gamedata.Load(*shared)), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Old Mill preview on http://%s", s.Addr)
	log.Fatal(s.ListenAndServe())
}

type frame struct {
	HeroName   string `json:"hero_name"`
	EnemyName  string `json:"enemy_name"`
	HeroHP     int    `json:"hero_hp"`
	EnemyHP    int    `json:"enemy_hp"`
	HeroMax    int    `json:"hero_max"`
	EnemyMax   int    `json:"enemy_max"`
	Dealt      int    `json:"dealt"`
	Taken      int    `json:"taken"`
	HeroActed  bool   `json:"hero_acted"`
	EnemyActed bool   `json:"enemy_acted"`
	EnemyFirst bool   `json:"enemy_first"`
	Result     string `json:"result"`
}

type encounter struct {
	hero, enemy *combat.Combatant
	round       int
	rng         *rand.Rand
}

func start(gd *gamedata.GameData) *encounter {
	class := gd.ClassByID("warrior")
	c := character.New(class.Name, class.ID, class)
	inv := inventory.New()
	inv.Equipment[0].Loadout = make(map[string]inventory.EquippedItemRef)
	for slot, id := range class.StartingLoadout {
		inv.Equipment[0].Loadout[slot] = inventory.EquippedItemRef{ItemID: id}
	}
	monster := gd.MonsterByID("mill_bat")
	enemy := balance.ScaleMonster(monster, 1, c.Level, balance.GetDifficulty("normal"))
	enemy.MonsterID = monster.ID
	return &encounter{hero: combat.NewPlayer(0, c, inv, gd), enemy: enemy, rng: rand.New(rand.NewPCG(0, 0))}
}

func (e *encounter) snapshot() frame {
	return frame{HeroName: e.hero.Name, EnemyName: e.enemy.Name, HeroHP: e.hero.CurrentHP, EnemyHP: e.enemy.CurrentHP, HeroMax: e.hero.MaxHP, EnemyMax: e.enemy.MaxHP}
}

func (e *encounter) attack(gd *gamedata.GameData) frame {
	party, enemies := []*combat.Combatant{e.hero}, []*combat.Combatant{e.enemy}
	actions := []combat.Action{{ActorID: e.hero.ID, Kind: combat.ActionAttack, TargetID: e.enemy.ID}}
	if a, ok := combat.PlanEnemyAction(e.enemy, party, gd.MonsterByID(e.enemy.MonsterID), e.round, e.rng); ok {
		actions = append(actions, a)
	}
	e.round++
	before := e.snapshot()
	results := combat.ResolveTurn(party, enemies, actions, &gd.Stats.Combat, e.rng)
	f := e.snapshot()
	f.Dealt = before.EnemyHP - f.EnemyHP
	f.Taken = before.HeroHP - f.HeroHP
	for i, r := range results {
		switch r.ActorID {
		case e.enemy.ID:
			f.EnemyActed = true
			f.EnemyFirst = i == 0
		case e.hero.ID:
			f.HeroActed = true
		}
	}
	switch {
	case combat.CheckVictory(enemies):
		f.Result = "won"
	case combat.CheckDefeat(party):
		f.Result = "lost"
	}
	return f
}

func handler(gd *gamedata.GameData) http.Handler {
	var mu sync.Mutex
	var current *encounter
	mux := http.NewServeMux()
	mux.HandleFunc("GET /start", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		current = start(gd)
		f := current.snapshot()
		mu.Unlock()
		writeFrame(w, f)
	})
	mux.HandleFunc("POST /attack", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if current == nil {
			mu.Unlock()
			http.Error(w, "start an encounter first", http.StatusConflict)
			return
		}
		f := current.attack(gd)
		if f.Result != "" {
			current = nil
		}
		mu.Unlock()
		writeFrame(w, f)
	})
	return mux
}

func writeFrame(w http.ResponseWriter, f frame) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(f); err != nil {
		log.Printf("write encounter: %v", err)
	}
}
