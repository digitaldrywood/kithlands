package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMasterWitness(t *testing.T) {
	masterRoutes(t, "oath", []string{"alden", "rook", "brin", "sol"}, pilotWitness)
}

func pilotWitness(c *campaign) { runWitness(c, nil) }

func runWitness(c *campaign, save func(string)) {
	runPatient(c, save, "CL12", 620)
}

func TestMasterSolemnVow(t *testing.T) {
	f, d, q := trialMaster(t, "sol", "oath", healer)
	e := f.foe(d.Steps[0].ID)
	f.warp(point{-10, 22.5})
	e.Chasing = true
	e.Remaining, e.Radius = 2, 2
	f.castMend(20, false)
	if e.Drill != "" {
		t.Fatal("shield from behind")
	}
	f.warp(point{-10, 25.5})
	f.castMend(20, false)
	if e.Drill != "cover:"+q.ID {
		t.Fatal("missing cover", e.Drill)
	}
	f.warp(point{-10, 22.5})
	f.rescueImpact(e, 0)
	if e.Drill != "" {
		t.Fatal("abandoned post")
	}
	e.Chasing = false
	e.endWindup()
	initial := f.veilDuration(healer)
	if f.intercedeDamage(40) != 20 {
		t.Fatal("normal mitigation")
	}
	armMaster(t, f, q)
	f.Progress.HP[tank] = 23
	f.castMend(20, false)
	if f.veilDuration(healer) != initial-2 || f.Cooldowns["intercede:alden"] != initial-2 || f.absorbIntercede(tank, 40) != 12 || f.absorbIntercede(tank, 40) != 40 {
		t.Fatal("wrong vow", initial, f.veilDuration(healer), f.Cooldowns)
	}
}

func TestEarnedWitness(t *testing.T) {
	source := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if source == "" {
		t.Skip("requires earned trio Coal Orchard save")
	}
	earnedHealerDrill(t, filepath.Join(source, "trio", "roof.json"), "rook", "oath", runWitness)
}
