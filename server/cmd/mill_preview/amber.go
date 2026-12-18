package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

type amberPlan struct {
	Dock                 lockPlan `json:"-"`
	Gate                 fieldSite
	Entry, Heart, Throne vaultRoom
	Wings                []vaultRoom
	Links                []int
	Inscription          string
	nextTree             [8]int
}

func (f *fieldSession) buildCourt(dir string, floor func(vaultRoom, point, int, int), room func(vaultRoom, point)) error {
	buf, err := os.ReadFile(filepath.Join(dir, "field_amber.json"))
	if err != nil {
		return err
	}
	a := &f.court
	if err = json.Unmarshal(buf, a); err != nil {
		return err
	}
	if len(a.Wings) != 3 || len(a.Links) != 3 || a.Gate.ID == "" {
		return fmt.Errorf("invalid amber court")
	}
	seen := map[int]bool{0: true}
	for tree, mask := range a.Links {
		if mask < 1 || mask > 7 || seen[mask] {
			return fmt.Errorf("unreachable amber puzzle")
		}
		add := []int{}
		for n := range seen {
			add = append(add, n^mask)
		}
		for _, n := range add {
			seen[n] = true
			a.nextTree[7^n] = tree
		}
	}
	f.world.Sites = append(f.world.Sites, a.Gate)
	room(a.Entry, point{350, 22})
	room(a.Heart, point{350, 0})
	room(a.Throne, point{350, -44})
	rng := rand.New(rand.NewPCG(uint64(f.Seed), 73))
	for i, k := range rng.Perm(3) {
		room(a.Wings[k], []point{{328, 0}, {372, 0}, {350, -22}}[i])
	}
	for i, p := range []point{{339, 0}, {361, 0}, {350, -11}, {350, 11}} {
		w, d := 8, 4
		if i >= 2 {
			w, d = d, w
		}
		floor(vaultRoom{ID: fmt.Sprintf("amber_lane_%d", i), Kind: "passage"}, p, w, d)
	}
	return nil
}

func (f *fieldSession) lights() int {
	return (int(f.Seed%7) ^ f.Marks["amber:turns"]) & 7
}
func (f *fieldSession) orchardText() string {
	names := []string{}
	for i, r := range f.court.Wings {
		mark := "off"
		if f.lights()&(1<<i) != 0 {
			mark = "lit"
		}
		names = append(names, r.Site.Name+" "+mark)
	}
	return strings.Join(names, "  ·  ")
}

func (f *fieldSession) courtSite(s fieldSite) bool {
	switch s.ID {
	case "amber_gate":
		f.warp(point{350, 22})
		f.Progress.Message = f.court.Inscription
	case "amber_exit", "amber_return":
		f.warp(f.court.Gate.point)
		f.Progress.Message = f.court.Gate.Name
	case "amber_arch":
		if f.Marks["amber:opened"] > 0 {
			f.warp(point{350, -38})
			f.Progress.Message = f.court.Throne.Name
			if wait := f.patrolReturn("vault_" + f.court.Throne.ID); wait != "" {
				f.Progress.Message = wait
			}
		} else {
			f.Progress.Message = f.court.Inscription
		}
	default:
		if s.Kind != "dial" {
			return false
		}
		for i, r := range f.court.Wings {
			if r.Site.ID != s.ID || f.Marks["amber:opened"] > 0 {
				continue
			}
			f.questItem("amber:switch", 1)
			f.Marks["amber:turns"] ^= f.court.Links[i]
			if f.lights() == 7 {
				f.questItem("amber:opened", 1)
			}
		}
		f.Progress.Message = f.orchardText()
		if f.lights() == 7 {
			f.Progress.Message = "The Threefold Arch opens in the Sap Kiln."
		}
	}
	return true
}
