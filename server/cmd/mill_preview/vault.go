package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
)

type vaultRoom struct {
	Trap                  *patrolTrap
	Pack                  []patrol
	ID, Kind, Name, Enemy string
	Level                 int
	Site                  fieldSite
}
type vaultPlan struct {
	QuarryLanding   fieldSite
	Reprise         bellPlan
	Entrance, Final vaultRoom
	Spine           []vaultRoom
	Branches        [][]vaultRoom
	Sentinel        string
}

// Restore the seed before building geometry. A renamed or copied save must
// resolve to the same rooms before the stored actors are projected onto them.
func (f *fieldSession) buildVault(dir string, save []byte) error {
	var plan vaultPlan
	b, err := os.ReadFile(filepath.Join(dir, "field_vault.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &plan); err != nil {
		return err
	}
	if len(plan.Spine) != 3 || len(plan.Branches) != 4 {
		return fmt.Errorf("invalid vault layout")
	}
	if save != nil {
		var header struct{ Seed int64 }
		if err = json.Unmarshal(save, &header); err != nil {
			return err
		}
		f.Seed = header.Seed
	}
	if f.Seed == 0 {
		f.Seed = rand.Int64N(1<<52) + 1
	}
	rng := rand.New(rand.NewPCG(uint64(f.Seed), 1))
	var data map[string]json.RawMessage
	if err = json.Unmarshal(f.raw, &data); err != nil {
		return err
	}
	var areas []json.RawMessage
	if err = json.Unmarshal(data["areas"], &areas); err != nil {
		return err
	}
	var pieces []json.RawMessage
	floor := func(r vaultRoom, p point, w, d int) {
		tile, _ := json.Marshal(map[string]any{"id": r.ID, "kind": r.Kind, "name": r.Name, "x": p.X, "z": p.Z, "w": w, "d": d})
		pieces = append(pieces, tile)
	}
	room := func(r vaultRoom, p point) {
		floor(r, p, 14, 14)
		if r.Site.ID != "" {
			s := r.Site
			s.point = s.add(p)
			f.world.Sites = append(f.world.Sites, s)
		}
		if r.Enemy != "" {
			group := ""
			if len(r.Pack) > 0 {
				group = "vault_" + r.ID
			}
			f.world.Patrols = append(f.world.Patrols, patrol{Group: group, Trap: r.Trap, point: p.add(point{2, 0}), ID: "vault_" + r.ID, Kind: r.Enemy, Level: r.Level, ToX: p.X - 2, ToZ: p.Z})
			for _, extra := range r.Pack {
				extra.Group = group
				extra.ID = group + "_" + extra.ID
				extra.point = extra.add(p)
				extra.ToX += p.X
				extra.ToZ += p.Z
				f.world.Patrols = append(f.world.Patrols, extra)
			}
		}
	}
	for i, p := range f.world.Patrols {
		if p.Kind == "boss" {
			f.world.Patrols[i].Kind = plan.Sentinel
		}
	}
	f.quarryLanding = plan.QuarryLanding
	f.reprise = plan.Reprise
	f.world.Sites = append(f.world.Sites, plan.Reprise.Chart, plan.Reprise.Lift)
	room(plan.Entrance, point{208, 0})
	for i, r := range plan.Spine {
		x := 230 + float64(i)*22
		floor(vaultRoom{ID: "to_" + r.ID, Kind: "passage"}, point{x - 11, 0}, 8, 4)
		room(r, point{x, 0})
	}
	// Pair each bell with a different side of the spine. Randomize which
	// doors lead to treasure, which lead to shrines and the order of the bells.
	sides := []float64{-1, 1}
	rng.Shuffle(2, func(i, j int) { sides[i], sides[j] = sides[j], sides[i] })
	f.vaultPaths = make(map[string]string, 2)
	for i, side := range sides {
		direction := "north"
		if side > 0 {
			direction = "south"
		}
		doors := rng.Perm(3)
		for j, k := range []int{i, 2 + i} {
			x := 230 + float64(doors[j])*22
			for n, r := range plan.Branches[k] {
				if r.Site.Kind == "sigil" {
					if r.Site.Tone <= 0 || r.Site.Tone > 1 || n == 0 {
						return fmt.Errorf("invalid vault bell %q", r.ID)
					}
					f.vaultPaths[r.Site.ID] = fmt.Sprintf("From %s, head %s through %s to %s.", plan.Spine[doors[j]].Name, direction, plan.Branches[k][0].Name, r.Name)
				}
				z := side * 22 * float64(n+1)
				floor(vaultRoom{ID: "to_" + r.ID, Kind: "passage"}, point{x, z - side*11}, 4, 8)
				room(r, point{x, z})
			}
		}
	}
	if f.vaultPaths["dawn"] == "" || f.vaultPaths["dusk"] == "" {
		return fmt.Errorf("missing vault bell route")
	}
	// The belfry is deliberately disconnected until both bells have rung.
	room(plan.Final, point{296, 0})
	if err = f.buildCourt(dir, floor, room); err != nil {
		return err
	}
	if err = f.buildLock(dir, floor); err != nil {
		return err
	}
	survey, err := f.surveyFloor(dir, floor)
	if err != nil {
		return err
	}
	for key, value := range map[string]any{"areas": append(areas, pieces...), "vault": pieces, "sites": f.world.Sites, "patrols": f.world.Patrols} {
		data[key], err = json.Marshal(value)
		if err != nil {
			return err
		}
	}
	f.raw, err = json.Marshal(data)
	if err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{"survey_lift", survey})
}
