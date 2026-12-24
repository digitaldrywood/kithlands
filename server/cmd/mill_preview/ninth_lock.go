package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	lockQuest  = "ninth_lock"
	lockPrefix = "amber_lock_"
	lift       = lockPrefix + "lift"
	dock       = lockPrefix + "dock"
	surface    = lockPrefix + "exit"
	steward    = lockPrefix + "steward"
	lockGuard  = "lock_"
)

type levyRule struct {
	Aim, Warning string
	Mana         int
}

type lockWard struct {
	Beacon                                             string
	ID, Call, Cross, Name, Offer, Task, Detail, Reward string
	Wave                                               []string
}
type lockPlan struct {
	AidTargets                                                                                     struct{ Hound, Scribe int } `json:"aid_targets"`
	HoundPost                                                                                      point                       `json:"hound_post"`
	Homecoming                                                                                     []questDef
	Name, Intro, Request, Mission, Captain, Clerk, Table, Exit, Final, Finale, Finish, Sill, After string
	Gate, Base                                                                                     fieldSite
	Level, XP, Gold, Quality                                                                       int
	Wards                                                                                          []lockWard
	Boats, Clues                                                                                   []string
	Allies                                                                                         map[string][][4]string
	Foes                                                                                           map[string]foeSpec
}
type lockRun struct {
	Leg         int
	Phase       string
	Captains    [3]string
	Choices     [3]int
	Aid         [3]int
	Barge       point
	Plates      float64
	Wrong       int
	PreviousPin string
}
type lockView struct {
	Site     string  `json:"site"`
	Phase    string  `json:"phase"`
	Barge    point   `json:"barge"`
	Latches  []point `json:"latches,omitempty"`
	Pressure float64 `json:"pressure,omitempty"`
	Arrived  int     `json:"arrived"`
}

// Layout is tied to the save seed. The rescue order is independent of
// the geography so a familiar route need not start at the same landing.
func (f *fieldSession) buildLock(dir string, floor func(vaultRoom, point, int, int)) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_ninth_lock.json"))
	if err != nil {
		return err
	}
	p := &f.court.Dock
	if err = json.Unmarshal(raw, p); err != nil {
		return err
	}
	if len(p.Wards) != 3 || len(p.Boats) != 3 || len(p.Clues) != 3 || p.Name == "" || p.Request == "" || p.Mission == "" || p.Captain == "" || p.Clerk == "" || p.Level <= 0 || p.XP < 0 || p.Gold < 0 || p.Base.X <= 150 || p.Base.X >= 310 || p.Base.Z > -115 {
		return fmt.Errorf("invalid ninth lock")
	}
	if a := p.AidTargets; a.Hound <= 0 || a.Scribe <= a.Hound || a.Scribe > 15 {
		return fmt.Errorf("invalid ninth lock aid targets")
	}
	if at := p.HoundPost; at.X < -6 || at.X > 5 || at.Z < -6 || at.Z >= 0 {
		return fmt.Errorf("invalid ninth lock hound post")
	}
	for k, s := range p.Foes {
		if _, dup := f.rules.Foes[k]; dup || !strings.HasPrefix(k, lockGuard) || s.Name == "" || s.Model == "" || s.Aggro <= 0 || s.Boss {
			return fmt.Errorf("invalid lock watch %s", k)
		}
		for _, phase := range s.Phases {
			rule := phase.Levy
			if !slices.Contains([]string{"threat", "mana", "self"}, rule.Aim) || rule.Warning == "" || rule.Mana < 0 || rule.Mana > 8 || phase.Release == "" {
				return fmt.Errorf("invalid levy for %q", phase.Name)
			}
		}
		f.rules.Foes[k] = s
	}
	site := func(id, name string, at point) {
		f.world.Sites = append(f.world.Sites, fieldSite{ID: id, Name: name, point: at, Kind: "dungeon"})
	}
	post := func(id, group, kind string, at point) {
		f.world.Patrols = append(f.world.Patrols, patrol{ID: lockGuard + id, Group: group, Kind: kind, Level: p.Level, point: at, ToX: at.X + 1, ToZ: at.Z})
	}
	room := func(id, name, kind string, at point) {
		floor(vaultRoom{ID: lockPrefix + id, Name: name, Kind: kind}, at, 14, 14)
	}
	center := p.Base.point
	site(lift, p.Gate.Name, p.Gate.point)
	site(surface, p.Exit, center.add(point{-4, 4}))
	site(dock, p.Captain, center)
	room("pier", p.Base.Name, "entrance", center)
	order := rand.New(rand.NewPCG(uint64(f.Seed), 529)).Perm(3)
	for i, axis := range []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		w, h := 8, 4
		if axis.Z != 0 {
			w, h = h, w
		}
		for j := range 2 {
			floor(vaultRoom{ID: fmt.Sprintf("%spath_%d_%d", lockPrefix, i, j), Name: p.Name, Kind: "passage"}, center.add(axis.mul(float64(11+22*j))), w, h)
		}
		near, far := center.add(axis.mul(22)), center.add(axis.mul(44))
		if i == 3 {
			room("sill", p.Sill, "forge", near)
			room("boss", p.Final, "vault", far)
			site(steward, p.Final, far)
			post("captain", "lock_last", "lock_steward", far)
			post("scribe", "lock_last", "lock_moth", far.add(point{3, 1}))
			post("hound", "lock_last", "lock_biter", far.add(p.HoundPost))
			continue
		}
		ward := p.Wards[order[i]]
		if len(ward.Wave) != 3 || ward.Task == "" || !slices.Contains([]string{"clinic", "foundry", "records"}, ward.ID) {
			return fmt.Errorf("invalid ward %q", ward.ID)
		}
		room(ward.ID+"_path", ward.Cross, "hall", near)
		room(ward.ID, ward.Name, map[string]string{"clinic": "cistern", "foundry": "forge", "records": "shrine"}[ward.ID], far)
		site(lockPrefix+ward.ID, ward.Name, far)
		site(lockPrefix+ward.ID+"_cross", ward.Cross, near)
		across := point{-axis.Z, axis.X}
		for j, k := range ward.Wave {
			if _, ok := p.Foes[k]; !ok {
				return fmt.Errorf("unknown crew %s", k)
			}
			post(fmt.Sprintf("%s%d", ward.ID, j), lockGuard+ward.ID, k, near.add(across.mul(float64(2*j-2))))
		}
		if ward.ID == "records" {
			post("paper", "", "lock_moth", far.add(point{2, -3}))
		}
		if ward.ID == "clinic" {
			post("tow", "", "lock_biter", near.add(axis.mul(-3)))
		}
	}
	return nil
}
func (f *fieldSession) checkLock() error {
	p := &f.court.Dock
	if !slices.ContainsFunc(f.questBook, func(q questDef) bool { return q.ID == p.After }) {
		return fmt.Errorf("unknown ninth lock prerequisite %q", p.After)
	}
	if p.Quality < 1 || p.Quality >= len(f.economy.Rarities) {
		return fmt.Errorf("invalid ninth lock reward")
	}
	for _, ward := range p.Wards {
		if ward.ID == "clinic" && ward.Beacon == "" {
			return fmt.Errorf("missing barge name")
		}
	}
	for _, h := range f.heroes {
		a := p.Allies[h.ID]
		if len(a) != 2 {
			return fmt.Errorf("missing crews %s", h.ID)
		}
		for _, v := range a {
			if v[1] == "" || v[2] == "" || v[3] == "" || !slices.ContainsFunc(p.Wards, func(w lockWard) bool { return w.Call == v[0] }) {
				return fmt.Errorf("unknown crew %s", h.ID)
			}
		}
	}
	for _, site := range f.world.Sites {
		if strings.HasPrefix(site.ID, lockPrefix) {
			if projected, _ := f.mesh.project(site.point); projected != site.point {
				return fmt.Errorf("unreachable quay %s", site.ID)
			}
		}
	}
	for i := range f.Foes {
		if strings.HasPrefix(f.Foes[i].ID, lockGuard) {
			f.Foes[i].HP = 0
		}
	}
	return nil
}
func (f *fieldSession) validLock(s *expedition) bool {
	r := s.Lock
	if r == nil {
		return true
	}
	if r.Leg < 0 || r.Leg > 3 || r.Plates < 0 || r.Plates > 3 || r.Wrong < 0 || r.Wrong > 7 {
		return false
	}
	if (r.Phase == "done") != (s.Marks["done:"+lockQuest] > 0) {
		return false
	}
	if r.Leg == 3 {
		return (r.Phase == "steward" || r.Phase == "return" || r.Phase == "done") && f.validDelegates(r, 3)
	}
	if !slices.Contains([]string{"assign", "cross", "land", "tow", "winch", "report"}, r.Phase) {
		return false
	}
	n := r.Leg
	if r.Phase != "assign" {
		n++
	}
	w := f.court.Dock.Wards[(r.Leg+int(uint64(s.Seed)%3))%3]
	if r.Phase == "tow" {
		berth := f.place(lockPrefix + w.ID)
		if w.ID != "clinic" || r.Barge.dist(berth.point)+r.Barge.dist(f.court.Dock.Base.point) > 44.01 {
			return false
		}
	}
	return (r.Phase != "winch" || w.ID == "foundry") && f.validDelegates(r, n)
}
func (f *fieldSession) validDelegates(r *lockRun, n int) bool {
	for i, id := range r.Captains {
		if i < n {
			if len(f.court.Dock.Allies[id]) != 2 || slices.Contains(r.Captains[:i], id) || r.Choices[i] < 0 || r.Choices[i] > 1 || r.Aid[i] < 0 || r.Aid[i] > 5 {
				return false
			}
		} else if id != "" {
			return false
		}
	}
	return true
}
