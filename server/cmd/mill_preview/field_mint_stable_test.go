package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMintStableNote(t *testing.T) {
	f := mountCompany(t)
	v := fieldFrame{Mount: f.mountCard("", false)}
	const ferry = "use:roads"
	const yard = "use:clinker_down"
	note := func(action string) string { return f.mintStableNote(&v, action) }
	if !strings.Contains(note(ferry), "Riverfolk Bay · 100g · 45% faster") || note(yard) != "" || note("use:rowan_down") != "" {
		t.Fatal("wrong stable offer at the ferry", note(ferry), note(yard))
	}
	f.questItem("done:"+f.secondToll.cargo.Jobs[1].Quest.ID, 1)
	if !strings.Contains(note(yard), f.place(f.secondToll.cargo.Stable).Name) {
		t.Fatal("missing local stable")
	}
	v.Combat = true
	if note(ferry) != "" {
		t.Fatal("advertised in combat")
	}
	v.Combat = false
	f.Gold = v.Mount.Cost - 1
	if note(yard) != "" {
		t.Fatal("advertised an unaffordable purchase")
	}
	f.Gold++
	f.questItem("mount:"+v.Mount.Hero, 1)
	if note(ferry) != "" {
		t.Fatal("offered an owned mount")
	}
}

func TestEarnedMintStable(t *testing.T) {
	source := os.Getenv("KITHLANDS_MINT_STABLE_INPUT")
	if source == "" {
		t.Skip("provide a fresh trial save after Back pay")
	}
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	for _, shop := range []string{"market", "clinker_trade"} {
		t.Run(shop, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fresh.json")
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			g := trialGame20(t)
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, dodgeWarnings: true}
			p := &pilgrimage{campaign: c, path: path, prepared: true, continuous: true, trialDir: dir}
			if shop != "market" {
				p.route("roads", "brine_down", "rowan_down")
			}
			m := p.v.Mount
			if m == nil || m.Owned || p.v.Level < 15 {
				t.Fatal("need an unmounted founder leaving the Mint")
			}
			for _, id := range []string{shoalPass, "coal_wind"} {
				entry := mintGuideEntry(t, p.v, id)
				if !strings.Contains(entry.Description, f.place(shop).Name) || !strings.Contains(entry.Description, m.Name) || entry.AlternateQuest == nil {
					t.Fatalf("missing stable at %s: %s", id, entry.Description)
				}
			}
			gold := f.Gold
			p.visit(shop)
			if p.v.Mount.BuyBlocked != "" || f.Gold != gold || p.v.Mount.Owned {
				t.Fatal("arrival changed gear or blocked purchase")
			}
			p.turn("mount:buy:" + m.Hero)
			p.turn("mount:ride:" + m.Hero)
			if !p.v.Mount.Riding || f.Gold != gold-m.Cost || strings.Contains(mintGuideEntry(t, p.v, shoalPass).Description, m.Name) {
				t.Fatal("stale mount lead or wrong bill")
			}
			if err := f.save(path); err != nil {
				t.Fatal(err)
			}
			next, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if !next.mountCard("", false).Owned || next.Gold != f.Gold {
				t.Fatal("lost mount or spent twice on reload")
			}
		})
	}
}
