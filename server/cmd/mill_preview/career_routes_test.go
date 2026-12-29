package main

import (
	"os"
	"testing"
	"time"
)

// Run from the actual empty founder selection to each first story's handoff.
// This is an opt-in campaign run with no gear, class changes, warps or XP grants.
func TestCareerOrigins(t *testing.T) {
	if os.Getenv("KITHLANDS_CAREERS") == "" {
		t.Skip("Set KITHLANDS_CAREERS=1 for all starter playthroughs")
	}
	var bonds, gifts int
	switch os.Getenv("KITHLANDS_CAREERS") {
	case "pledge":
		bonds, gifts = 1, 2
	case "repair":
		bonds, gifts = 2, 1
	}
	g := testGame(t)
	g.chooseFounder = true
	for _, h := range fresh(t).heroes {
		for _, path := range h.Paths {
			t.Run(h.ID+"/"+path, func(t *testing.T) {
				f, err := g.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				f.Seed = 2048
				if v := f.step(fieldCommand{Init: true}, time.Unix(1, 0)); !v.Creating || len(v.Party) != 0 {
					t.Fatal("missing creation")
				}
				v := pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + path})
				if v.Level != 1 || v.Story.ID != h.ID || len(v.Party) != 1 || f.hero(h.ID).ClassID != path {
					t.Fatal("invalid career", v.Message)
				}
				p := &pilgrimage{campaign: &campaign{t: t, f: f, v: v, low: 100, walkQuests: true, dodgeWarnings: true, training: &founderTraining{}}, bonds: bonds}
				p.recruit(h.ID)
				if p.approaches == 0 {
					t.Fatal("no local quest approaches")
				}
				if !f.unlocked(h.ID) || f.soloID() != "" || f.Chapters[h.ID] != len(f.story(h.ID).Steps) || f.anchor() != f.rules.Spawn || !p.v.CanSwap || f.Lineup[0] != h.ID {
					t.Fatal("incomplete founder handoff", f.Lineup, p.v.Message)
				}
				file := t.TempDir() + "/camp.json"
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				restored, err := g.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if restored.creating || restored.Founder != h.ID || restored.hero(h.ID).ClassID != path || !restored.completedOrigin(h.ID) || restored.Lineup != f.Lineup || !restored.canSwap() {
					t.Fatal("founder lost at camp")
				}
				if len(restored.Recent) == 0 || restored.Recent[0].Name != f.story(h.ID).Name || restored.Recent[0].Gold != 10 || restored.Recent[0].XP != originBaseXP || restored.Recent[0].Loot == "" {
					t.Fatal("missing founder rewards at camp", restored.Recent)
				}
				if bonds > 0 && (restored.Marks["vow:"+h.ID] != bonds || restored.Marks["kept:"+h.ID] != gifts) {
					t.Fatal("lost pledge or repair reward", restored.Marks)
				}
				receipt := restored.Recent[0]
				if receipt.GearHeroID != h.ID || receipt.GearID == "" {
					t.Fatal("missing heirloom link", receipt)
				}
				pulse(restored, fieldCommand{Action: "equip:" + receipt.GearID})
				worn := 0
				for _, item := range restored.Equipment {
					if item.Heirloom != h.ID {
						continue
					}
					worn++
					if item.ID != receipt.GearID || item.OwnerID != h.ID || !item.Equipped || restored.fitted(item).Name != receipt.Loot {
						t.Fatal("cannot wear promised heirloom", item, receipt, restored.Progress.Message)
					}
				}
				if worn != 1 {
					t.Fatal("expected one founder heirloom", worn)
				}
				p.training.trainCareer(t, g, restored, file)
				t.Logf("CAREER %s %s %s ticks=%d combat=%d encounters=%d downs=%d low=%d level=%d", h.ID, path, f.hero(h.ID).Role, p.ticks, p.combat, p.encounters, p.downs, p.low, p.v.Level)
				if p.encounters < 3 || p.v.Level < 2 || p.downs > 0 {
					t.Fatal("starter balance")
				}
			})
		}
	}
}

// Optionally replay veteran contracts from a completed pilgrimage. Each
// path starts with a fresh copy, so the player's save is never written.
func TestCareerContracts(t *testing.T) {
	src := os.Getenv("KITHLANDS_CAREER_SAVE")
	if src == "" {
		t.Skip("set KITHLANDS_CAREER_SAVE to a completed pilgrimage")
	}
	replayCareerContracts(t, src, os.Getenv("KITHLANDS_CAREER_STYLE"))
}
func replayCareerContracts(t *testing.T, src, style string) {
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	for _, h := range fresh(t).heroes {
		for _, path := range h.Paths {
			t.Run(h.ID+"/"+path, func(t *testing.T) {
				file := t.TempDir() + "/campaign.json"
				if err := os.WriteFile(file, data, 0600); err != nil {
					t.Fatal(err)
				}
				f, err := g.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, techniqueHits: map[string]int{}}}
				p.visit("camp")
				p.turn("class:" + h.ID + ":" + path)
				p.turn("swap:" + h.ID)
				role := f.roleOrder(f.hero(h.ID).Role)
				if f.Progress.Size != 3 || f.Lineup[role] != h.ID || f.hero(h.ID).ClassID != path || f.Marks["contract:"+h.ID] < 3 {
					t.Fatal("ineligible save", f.Lineup, f.Progress.Message)
				}
				if style == "prepared" || style == "tempest" {
					p.specialize = 2
					p.trainCareer(h.ID)
					if style == "tempest" {
						p.turn("difficulty:tempest")
						if !f.tempestActive() {
							t.Fatal("no tempest")
						}
					}
				}
				p.orders()
				before := f.Marks["contract:"+h.ID]
				p.mission("contract", h.ID)
				n := p.techniqueHits[f.rules.Rhythms.Paths[path].Name]
				t.Logf("PARTY %s %s ticks=%d combat=%d encounters=%d downs=%d low=%d charges=%d", h.ID, path, p.ticks, p.combat, p.encounters, p.downs, p.low, n)
				if f.Marks["contract:"+h.ID] != before+1 {
					t.Fatal("did not finish veteran contract")
				}
			})
		}
	}
}
