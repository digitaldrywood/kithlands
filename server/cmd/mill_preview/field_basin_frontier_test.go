package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBasinFrontier(t *testing.T) {
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, extended := range []bool{false, true} {
		t.Run(fmt.Sprint(extended), func(t *testing.T) {
			path := dir
			if !extended {
				path = trialBandDir(t)
			}
			f, err := g.newField(path, "")
			if err != nil {
				t.Fatal(err)
			}
			b := &f.secondToll.basin
			for i, n := range []int{24, 24, 24, 25, 25, 26, 25, 25, 26, 27, 28, 29, 29, 26, 29, 29, 29} {
				if !extended {
					n = 20
				}
				var q questDef
				if i < len(b.Jobs) {
					q = b.Jobs[i].Quest
				} else {
					q = b.Oar.Jobs[i-len(b.Jobs)]
				}
				if q.Level != n {
					t.Errorf("%s level %d want %d", q.ID, q.Level, n)
				}
			}
			var world struct{ Patrols []patrol }
			if err = json.Unmarshal(f.raw, &world); err != nil {
				t.Fatal(err)
			}
			for id, n := range b.Frontier.Patrols {
				if !extended {
					n = 20
				}
				i := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
				j := slices.IndexFunc(world.Patrols, func(p patrol) bool { return p.ID == id })
				if i < 0 || j < 0 {
					t.Errorf("missing %s in live index %d or map index %d", id, i, j)
					continue
				}
				e, patrol := f.Foes[i], world.Patrols[j]
				hp := f.rules.Foes[e.Kind].HP + patrolLevelHealth(n) + patrol.BonusHP
				initial := hp
				if f.saltCeasefire(id) {
					initial = 0
				}
				if e.Level != n || patrol.Level != n || e.MaxHP != hp || e.HP != initial {
					t.Errorf("%s live level %d HP %d/%d, map level %d, want level %d HP %d/%d", id, e.Level, e.HP, e.MaxHP, patrol.Level, n, initial, hp)
				}
				f.revivePatrol(id)
				if f.Foes[i].HP != hp {
					t.Errorf("reactivated %s with %d HP, want %d", id, f.Foes[i].HP, hp)
				}
			}
		})
	}
}

func TestEarnedBasinFrontier(t *testing.T) {
	src := os.Getenv("KITHLANDS_BASIN_TIERS")
	if src == "" {
		t.Skip("requires both capped TestEarnedBasinPassage routes")
	}
	dir := frontierBandDir(t)
	g, _ := frontierGame(t, dir)
	for _, name := range []string{"ORCHARD-arrival", "ORCHARD-barge-landing", "LIGHT-ring-paid", "LIGHT-arrival"} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(src, name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "earned.json")
			if err = os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true, collectNearby: true}
			p := &pilgrimage{campaign: c, path: path, trialDir: dir, continuous: true}
			if f.TrialReserveID != "" || f.Progress.Size != 3 || !f.basinAccess() || !f.inBasin(f.anchor()) {
				t.Fatal("expected an earned native trio at White Reed")
			}
			t.Logf("entry L%d XP %d", c.v.Level, f.Progress.XP)
			has := func(id string) bool {
				return slices.ContainsFunc(c.f.basinBook(nil), func(q questDef) bool { return q.ID == id })
			}
			d := &f.secondToll.basin
			switch name {
			case "ORCHARD-arrival":
				if c.v.Level >= 24 || has("basin_fry") {
					t.Fatal("early access")
				}
				pierChoice(c, basinBack, ":return")
				c.visit(woodHome)
				if c.v.Council == nil || !strings.Contains(c.v.Council.Clue, fmt.Sprintf(d.Passage.Later, 24)) {
					c.fail("no level advice")
				}
				replyPier(c, woodHome, ":punt")
				if !f.inBasin(f.anchor()) {
					c.fail("lost return punt")
				}
			case "ORCHARD-barge-landing":
				if c.v.Level >= 29 || f.Marks["accepted:"+oarCut] == 0 {
					t.Fatal("need earlier accepted oar")
				}
				pierChoice(c, d.Oar.Pool[0], ":oar:trace")
				pierChoice(c, d.Oar.Pool[1], ":oar:east")
				c.visit(d.Oar.Jobs[0].NPC)
				c.claim(oarCut)
				if !f.done(oarCut) || has(oarHook) {
					c.fail("bad legacy handoff")
				}
			case "LIGHT-ring-paid":
				if !f.done(oarBalance) || f.PaidQuests[oarBalance].GearID == "" {
					t.Fatal("missing earned ring")
				}
			case "LIGHT-arrival":
				if c.v.Level < 25 || !has("basin_fry") {
					c.fail("missing earned entry")
				}
				c.turn("pin:auto")
				pilotBasinUntil(p, dir, "frontier", 1, 0, false, basinBounty)
				if c.v.Level != 25 || has("basin_jaw") || has(sieveQuest) || !has("basin_wrap") {
					c.fail("wrong next level")
				}
				reportPassage(t, "Migrations", c)
			}
			p.continuous = false
			trialCheckpoint(p, dir)
			pierChoice(c, basinBack, ":return")
			if c.f.inBasin(c.f.anchor()) {
				c.fail("lost route home")
			}
		})
	}
}
