package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (f *fieldSession) loadLocalJobs(dir, kind, key string, d any) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_"+kind+".json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, d); err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{key, data})
}

func (j homelandJobs) checkStops(prompts []jobPrompt, enemies ...string) error {
	if j.f.story(j.home).ID == "" || j.f.place(j.host).Kind != j.kind || len(j.quests) != 3 {
		return fmt.Errorf("invalid %s assignment board", j.kind)
	}
	seen := map[string]bool{}
	for i, q := range j.quests {
		if !q.valid(j.kind) || i+1 != q.Level || seen[q.ID] {
			return fmt.Errorf("invalid %s assignment %q", j.kind, q.ID)
		}
		seen[q.ID] = true
	}
	for _, p := range prompts {
		if j.f.place(p.Site).Kind != j.kind || !p.valid() || p.Task == "" {
			return fmt.Errorf("invalid %s prompt at %q", j.kind, p.Site)
		}
	}
	for _, id := range enemies {
		if !strings.HasPrefix(id, j.kind+"_") || seen[id] || !slices.ContainsFunc(j.f.world.Patrols, func(p patrol) bool { return p.ID == id }) {
			return fmt.Errorf("invalid %s encounter %q", j.kind, id)
		}
		seen[id] = true
	}
	return nil
}

func (f *fieldSession) localSkill(trait, profession string) bool {
	return f.hero(f.Lineup[f.Leader]).Passive.Name == trait || f.Studies != nil && f.hasProfession(profession) || f.Studies == nil && f.tradeXP(profession) > 0
}

func localChoice(prompts []jobPrompt, mask int, requested, mode string) jobStep {
	for i, p := range prompts {
		if mask&(1<<i) == 0 && (requested == "" || requested == p.Site) {
			return jobStep{jobPrompt: p, mode: mode, index: i}
		}
	}
	return jobStep{}
}

func (f *fieldSession) holdLocalFoe(e *foeState, id, home string, active bool) bool {
	if e.ID != id || active && f.errandID() == home {
		return false
	}
	if e.HP > 0 || e.Chasing {
		e.disengage()
		e.HP = 0
		e.Returning = false
		e.Status = ""
	}
	return true
}

func (f *fieldSession) prepareLocalFoe(id, home string, active bool) {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == id {
			if !f.holdLocalFoe(e, id, home, active) && e.HP == 0 {
				f.revivePatrol(id)
			}
			return
		}
	}
}
