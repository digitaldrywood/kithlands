package main

import "testing"

func TestStarterRecipeAtEveryWorkshop(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			base := pulse(f, fieldCommand{})
			v := pulse(f, fieldCommand{Action: "story:" + d.ID})
			g := v.Workshop
			if g == nil || v.Vendor || v.Station != "" || g.Room != d.Workshop.Name {
				t.Fatal("guide should identify the local shop without granting access")
			}
			r := v.Recipes[0]
			if r.Level != 1 || r.CanMake || r.Station != g.Station || r.StationName != d.Workshop.Bench {
				t.Fatal("no local starter recipe", r.ID)
			}
			total := 0
			for id, n := range r.Needs {
				if g.Prices[id] <= 0 {
					t.Fatal("unavailable ingredient", id)
				}
				total += n * g.Prices[id]
			}
			f.Gold = total
			use(t, f, g.Shop)
			for id, n := range r.Needs {
				for range n {
					v = pulse(f, fieldCommand{Action: "buy:" + id})
				}
			}
			if f.Gold != 0 || v.Recipes[0].ID != r.ID || !f.stocked(r) {
				t.Fatal("quoted price or recipe drift", total, f.Gold, v.Message)
			}
			use(t, f, g.Bench)
			v = pulse(f, fieldCommand{})
			if !v.Recipes[0].CanMake {
				t.Fatal("unavailable at local bench", v.Station, v.Message)
			}
			before := f.Trades[r.Profession]
			pulse(f, fieldCommand{Action: "make:" + r.ID})
			if f.Trades[r.Profession] <= before || f.stocked(r) {
				t.Fatal("missing practice or payment", f.Progress.Message)
			}
			t.Logf("%s · %s · %dg", g.Room, r.Name, total)
			v = pulse(f, fieldCommand{Action: "story:leave"})
			if v.Workshop != nil || v.Recipes[0].ID != base.Recipes[0].ID {
				t.Fatal("guide leaked into Vale")
			}
		})
	}
}
