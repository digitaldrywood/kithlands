package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHoistCounter(t *testing.T) {
	root := os.Getenv("KITHLANDS_HOIST_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_HOIST_DIR to the reserve or pre-hoist checkpoints")
	}
	dir := trialBandDir(t)
	sources := map[string][]byte{}
	for side, name := range []string{"solo", "trio"} {
		b, err := os.ReadFile(filepath.Join(root, name+"-approach.json"))
		if os.IsNotExist(err) {
			p, _ := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			approachYard(p, side)
			b, err = os.ReadFile(p.path)
		}
		if err != nil {
			t.Fatal(err)
		}
		sources[name] = b
	}
	for _, mode := range []string{"solo", "trio", "cuffs", "meals"} {
		t.Run(mode, func(t *testing.T) {
			name := "solo"
			if mode == "trio" {
				name = mode
			}
			b := sources[name]
			path := filepath.Join(t.TempDir(), "approach.json")
			if err := os.WriteFile(path, b, 0600); err != nil {
				t.Fatal(err)
			}
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, pressure: &partyPressure{}}
			p := &pilgrimage{campaign: c, path: path, prepared: true, trialDir: dir}
			if !f.done("coal_water") || f.done("coal_smoke") {
				c.fail("need the pre-hoist approach")
			}
			proof := func(label string) {
				if proofs := os.Getenv("KITHLANDS_HOIST_PROOF"); proofs != "" {
					if err := p.f.save(filepath.Join(proofs, mode+"-"+label+".json")); err != nil {
						t.Fatal(err)
					}
				}
			}
			started := f.Elapsed
			if mode == "cuffs" {
				pierChoice(c, coalTram, ":out")
				pilotBraid(p, "alden")
				p.visit("coal_camp")
			}
			pilotYardReturns(p, dir, false, 4, false, func(q questDef) {
				t.Logf("return %s %s HP %v min so far %d%%", mode, q.ID, p.f.Progress.HP, p.low)
				proof(q.ID)
				if mode == "meals" {
					item := p.f.secondToll.coal.Yard.Pay[0]
					if q.ID == "coal_lift" {
						item = p.f.secondToll.coal.Spill.Wares[0].Item
					}
					if p.v.Party[0].HP < p.v.Party[0].MaxHP {
						pilotConsume(c, item)
					}
				}
			})
			t.Logf("Hoist %s %.1fs HP %v min %d%% downs %d", mode, p.f.Elapsed-started, p.f.Progress.HP, p.low, p.downs)
			if p.downs > 0 || !p.f.done("coal_lift") {
				p.fail("lost return")
			}
		})
	}
}

func TestShiftKitchenTraining(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal
	r := d.Spill
	j := d.Jobs[len(d.Jobs)-1]
	f.questItem(coalWater, 2)
	f.questItem("done:"+diveFinal, 1)
	for _, job := range d.Jobs {
		f.questItem("done:"+job.Quest.ID, 1)
	}
	w := r.Wares[1]
	f.Gold = w.Price
	f.warp(f.place(coalStall).point)
	for _, n := range []int{6, 74, 75} {
		f.saveTraining("First Aid", tradeTraining{Skill: n, Cap: 150})
		use(t, f, coalStall)
		card := f.tollCard()
		if card == nil || len(card.Replies) != 2 {
			t.Fatal("unavailable kitchen", f.Progress.Message)
		}
		note := fmt.Sprintf("%d/75", n)
		if !strings.Contains(f.spillStep(j, 0).Line, note) || !strings.Contains(f.spillStep(j, 1).Line, note) || !strings.Contains(card.Clue, note) || (card.Replies[0].Label == fmt.Sprintf(r.Stash, w.Price)) != (n < 75) {
			t.Fatal("misleading compress offer", n, card)
		}
		f.reply("reply:toll:" + coalStall + ":leave")
	}
	f.Marks[coalWater] = 1
	use(t, f, coalStall)
	card := f.tollCard()
	if card == nil || strings.Contains(card.Clue, "First Aid") {
		t.Fatal("aid required for pike")
	}
}

func TestHoistReturnWarning(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal.Yard
	for i, j := range d.Jobs {
		q := j.Quest
		f.questItem("done:"+q.After, 1)
		f.Marks["accepted:"+q.ID] = 1
		f.Marks[q.Event] = q.Goal - 1
		if i < 2 {
			continue
		}
		s := j.Steps[q.Goal-1]
		f.warp(f.place(s.Site).point)
		for _, percent := range []int{100, 51, 54} {
			f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP * percent / 100
			card := f.hoistCard(s.Site, &councilCard{}, func(string, string) {})
			if card == nil || strings.Contains(card.Clue, d.Rest[i-2]) != (percent < 100) {
				t.Fatal("return warning", q.ID, percent, card)
			}
			if f.progress(q) != q.Goal-1 {
				t.Fatal("return warning advanced the job")
			}
		}
	}
}
