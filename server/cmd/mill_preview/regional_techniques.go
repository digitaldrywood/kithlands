package main

import (
	"fmt"
	"slices"
	"strings"
)

// The restoration and town project marks already persist, including on saves
// from before regional techniques. The bill follows the two local rewards.
type regionalTechnique struct {
	Name, Profession, Output, Bonus, Method string
}

type techniqueView struct {
	Learned bool   `json:"learned"`
	Benefit string `json:"benefit"`
	Source  string `json:"source"`
}

func (d storyDef) localBill() map[string]int {
	return map[string]int{d.Heritage.Reward: 1, d.Detour.Item: 1}
}

func (f *fieldSession) checkTechniques() error {
	seen := map[string]bool{}
	for _, d := range f.storyDefs {
		t := d.Technique
		if d.Detour == nil || d.Project == nil || t.Name == "" || t.Method == "" || seen[t.Name] || seen[t.Output] || !slices.Contains(f.economy.Professions, t.Profession) {
			return fmt.Errorf("invalid workshop technique in %s", d.ID)
		}
		seen[t.Name], seen[t.Output] = true, true
		bill := d.localBill()
		if len(bill) != 2 || bill[t.Output] > 0 || bill[t.Bonus] > 0 || t.Bonus == t.Output {
			return fmt.Errorf("circular workshop recipe in %s", d.ID)
		}
		for _, key := range []string{d.Detour.Item, d.Heritage.Reward, t.Output, t.Bonus} {
			if f.material(key).ID == "" {
				return fmt.Errorf("unknown workshop material %s in %s", key, d.ID)
			}
		}
	}
	for _, r := range f.economy.Recipes {
		if strings.HasPrefix(r.ID, "local_") {
			return fmt.Errorf("reserved workshop recipe %s", r.ID)
		}
	}
	return nil
}

func (f *fieldSession) localRecipe(d storyDef) fieldRecipe {
	t := d.Technique
	m := f.material(t.Output)
	a, b := f.material(d.Heritage.Reward).Name, f.material(d.Detour.Item).Name
	card := &techniqueView{Learned: f.Marks[d.heritageID(3)] > 0, Benefit: "Makes 1 " + m.Name}
	bonus := f.material(t.Bonus).Name
	if f.done("town:" + d.ID + ":bench") {
		card.Benefit += " + 1 " + bonus
	} else {
		card.Benefit += ". Finish " + d.Project.Title + " for 1 extra " + bonus + " per craft."
	}
	card.Source = fmt.Sprintf("%s gives %s. %s rewards %s.", d.Heritage.Name, a, d.Detour.Name, b)
	if gift := f.fellowGift(d.ID); gift == d.Heritage.Reward || gift == d.Detour.Item {
		card.Source += " Repeat the local contract for " + f.material(gift).Name + "."
	}
	r := fieldRecipe{
		ID: "local_" + d.ID, Name: t.Name, Station: d.Workshop.Station, StationName: d.Workshop.Bench,
		Icon: m.Icon, Profession: t.Profession, Level: 1, Technique: card, Needs: d.localBill(),
		Output: t.Output, Ingredients: "1 " + a + ", 1 " + b, Description: t.Method,
	}
	r.Stocked = f.stocked(r)
	return r
}

// Regional recipes never join the portable or general catalogue. Rebuild from
// the active homeland at command time and demand this exact bench.
func (f *fieldSession) makeTechnique(id string, site fieldSite, command string) {
	d := f.heritageStory()
	if d.ID == "" || id != "local_"+d.ID || site.ID != "bench_"+d.ID {
		f.Progress.Message = "Visit the homeland workshop for this technique."
		return
	}
	r := f.localRecipe(d)
	if !r.Technique.Learned {
		f.Progress.Message = "Restore " + d.Heritage.Name + " to learn " + r.Name + "."
		return
	}
	if !f.canMake(r, site.Kind) {
		f.Progress.Message = "Bring " + r.Ingredients + " to " + d.Workshop.Bench + "."
		return
	}
	if !f.approveBatch(r, site.ID, command, false) {
		return
	}
	f.makeRecipe(r)
	if f.done("town:" + d.ID + ":bench") {
		f.give(d.Technique.Bonus, 1)
		f.Progress.Message += " • +1 " + f.material(d.Technique.Bonus).Name
	}
}
