package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	shaleSlug   = "shoal_slug"
	loftHound   = "shoal_hound"
	lostPannier = "shoal:pannier"
)

type shoalPannier struct {
	Prize, Lead, Task, Threat, Pinned, Found, Won string
	Portions                                      int
	Pin, Reach                                    float64
}

func (r shoalPannier) check(f *fieldSession) error {
	if r.Reach <= r.Pin || r.Pin <= 0 || r.Portions < 1 || f.material(r.Prize).ID == "" || slices.Contains([]string{r.Lead, r.Task, r.Threat, r.Pinned, r.Found, r.Won}, "") || strings.Count(r.Threat, "%s") != 1 {
		return fmt.Errorf("invalid Shale Bank pannier")
	}
	if len(f.rules.Levels) < 16 {
		return nil
	}
	count := 0
	for _, p := range f.world.Patrols {
		if p.ID != shaleSlug && p.ID != loftHound {
			continue
		}
		if p.Level != 16 || p.Group != "shale_barrel" || p.AssistRange <= 0 || p.Opener == nil || p.FollowUp == nil || p.Opener.Reach <= r.Pin {
			return fmt.Errorf("bad cask patrol %s", p.ID)
		}
		count++
	}
	if count != 2 {
		return fmt.Errorf("missing Shale Bank patrol")
	}
	return nil
}

func (f *fieldSession) pannierTarget(e *foeState, opener *storyStrike) (int, bool) {
	if f.Progress.Size < 2 || opener == nil {
		return -1, false
	}
	h := f.foe(loftHound)
	if h == nil || !h.Chasing {
		return -1, false
	}
	r := f.secondToll.shoals.Pannier
	pair := 0
	for i := range f.Progress.Size {
		if f.insideImpact(i, e.point, r.Reach) {
			pair++
		}
	}
	if pair < 2 {
		return -1, false
	}
	shot := storyStrike{Reach: r.Reach, VolleyBeyond: r.Pin}
	return f.volleyTarget(e, &shot), true
}

func (f *fieldSession) pannierWarning(e *foeState, i int) {
	op := f.currentPatrol(i).Opener
	if op == nil || e.Cast != op.Name {
		return
	}
	if j, linked := f.pannierTarget(e, op); linked {
		r := f.secondToll.shoals.Pannier
		e.PriorityWarning = true
		if j < 0 {
			e.CastWarning = r.Pinned
		} else {
			e.CastWarning = fmt.Sprintf(r.Threat, f.impactName(j))
		}
	}
}

func (f *fieldSession) pannierReady() bool {
	q := f.secondToll.shoals.Jobs[3].Quest
	return f.Marks[lostPannier] == 0 && f.Marks["accepted:"+q.ID] != 0 && !f.done(q.ID) && f.progress(q) == 0
}

func (f *fieldSession) markPannier(e *foeState) {
	if !f.pannierReady() {
		return
	}
	id := shaleSlug
	if e.ID == shaleSlug {
		id = loftHound
	}
	if other := f.foe(id); other != nil && other.Chasing {
		other.PairedQuest = lostPannier
	}
}

func (f *fieldSession) pannierDrop(e *foeState, p *lootPile) {
	if (e.ID != loftHound && e.ID != shaleSlug) || !f.pannierReady() {
		return
	}
	r := f.secondToll.shoals.Pannier
	f.Marks[lostPannier] = 1
	p.Items = append(p.Items, f.lootMaterial(r.Prize, r.Portions))
	f.Progress.Message += " • " + r.Won
}
