package main

import (
	"encoding/json"
	"testing"
)

func TestFrontierPatrolPublication(t *testing.T) {
	for _, capLevel := range []int{15, 20, 30} {
		f := new(fieldSession)
		f.rules.Levels = make([]int, capLevel)
		f.raw = json.RawMessage(`{"extra":{"rain":1},"patrols":[{"id":"perch","level":20,"rig":"reef"},{"id":"inlet","level":20},{"id":"distant","level":20,"x":90}]}`)
		if err := json.Unmarshal(f.raw, &f.world); err != nil {
			t.Fatal(err)
		}
		for _, p := range f.world.Patrols {
			f.Foes = append(f.Foes, foeState{fieldEnemy: fieldEnemy{ID: p.ID, Level: p.Level, HP: 400, MaxHP: 400}})
		}
		f.Foes[1].HP = 0
		jobs := make([]coalJob, 1)
		jobs[0].Quest = questDef{ID: "opening", Level: 20}
		extra := questDef{ID: "return", Level: 20}
		levels := frontierLevels{map[string]int{"opening": 22, "return": 24}, map[string]int{"perch": 23, "inlet": 26}}
		inside := func(p point) bool { return p.X < 20 }
		if err := f.applyFrontierLevels("test", levels, inside, jobs, &extra); err != nil {
			t.Fatal(err)
		}
		if err := f.publishFrontierLevels(); err != nil {
			t.Fatal(err)
		}
		var view struct {
			Extra   struct{ Rain int }
			Patrols []struct {
				Level int
				Rig   string
			}
		}
		if err := json.Unmarshal(f.raw, &view); err != nil {
			t.Fatal(err)
		}
		if len(view.Patrols) != 3 || view.Extra.Rain != 1 || view.Patrols[0].Rig != "reef" {
			t.Fatal("lost map detail")
		}
		for i, e := range f.Foes {
			want := 20
			if capLevel > 20 {
				want = []int{23, 26, 20}[i]
			}
			if e.Level != want || f.world.Patrols[i].Level != want || view.Patrols[i].Level != want || e.MaxHP != 400+12*(want-20) || i == 1 && e.HP != 0 || i != 1 && e.HP != e.MaxHP {
				t.Fatal("changed patrol", capLevel, i, e)
			}
		}
		if jobs[0].Quest.Level != min(max(20, capLevel), 22) || extra.Level != min(max(20, capLevel), 24) {
			t.Fatal("changed assignment levels", capLevel)
		}
		if capLevel > 20 {
			delete(levels.Patrols, "perch")
			if err := f.applyFrontierLevels("test", levels, inside, jobs, &extra); err == nil {
				t.Fatal("missing patrol accepted")
			}
		}
	}
}
