package main

const reclaimProtection = 5
const graceMessage = "Protected for 5 seconds • Move to safety. Targeting, skills or interaction end protection."
const weaknessDuration = 60
const weaknessMessage = "Graveyard weakness • Deal 20% less damage for 60 seconds."

type recoveryHit struct {
	at       float64
	source   string
	SameCast bool    `json:"same_cast,omitempty"`
	Ago      float64 `json:"ago"`
	Enemy    string  `json:"enemy"`
	Hero     string  `json:"hero"`
	Cast     string  `json:"cast,omitempty"`
	Damage   int     `json:"damage"`
}

type fieldRecovery struct {
	Hits  []recoveryHit `json:"hits,omitempty"`
	Stage string        `json:"stage"`
	point
	GraveX     float64 `json:"grave_x"`
	GraveZ     float64 `json:"grave_z"`
	Remaining  float64 `json:"remaining"`
	CanReclaim bool    `json:"can_reclaim"`
}

func (f *fieldSession) departed() bool {
	return f.Afterlife != nil && f.Afterlife.Stage != "weak"
}

func (f *fieldSession) graveyard(body point) (point, bool) {
	grave := f.rules.Spawn
	if id := f.soloID(); id != "" {
		grave = f.story(id).Start
	} else if f.Visiting != "" {
		grave = f.story(f.Visiting).Start
	}
	if len(f.mesh.route(grave, body)) > 0 {
		return grave, true
	}
	if f.Home != nil || f.Visiting != "" || f.inLock() {
		return grave, false
	}
	for _, id := range []string{"vault_exit", "vault_return", f.court.Entry.Site.ID, f.court.Throne.Site.ID} {
		site := f.place(id)
		if site.ID == "" {
			continue
		}
		at := site.point
		if id == f.court.Throne.Site.ID {
			outward := point{}.toward(f.court.Throne.Site.point, 1)
			at, _ = f.mesh.project(at.add(outward))
		}
		if len(f.mesh.route(at, body)) > 0 {
			return at, true
		}
	}
	return grave, false
}

func (f *fieldSession) restoreGraveyard() bool {
	if f.ReturningGrace < 0 || f.ReturningGrace > reclaimProtection || (f.ReturningGrace > 0 && (f.Afterlife != nil || f.inBattle() || f.Target != "")) {
		return false
	}
	r := f.Afterlife
	if r == nil {
		return true
	}
	switch r.Stage {
	case "weak":
		return r.Remaining > 0 && r.Remaining <= weaknessDuration
	case "fallen", "spirit":
		if f.Contract != nil || f.Rescue.Active {
			return false
		}
		r.point, _ = f.mesh.project(r.point)
		grave, ok := f.graveyard(r.point)
		r.GraveX, r.GraveZ = grave.X, grave.Z
		if !ok {
			f.recoverStep(fieldCommand{Action: "recovery:revive"}, 0)
		}
		return true
	}
	return false
}

func (f *fieldSession) fall() bool {
	if !f.graveyards || f.Contract != nil || f.Rescue.Active {
		return false
	}
	body := f.anchor()
	grave, ok := f.graveyard(body)
	if !ok {
		return false
	}
	f.Afterlife = &fieldRecovery{Stage: "fallen", point: body, GraveX: grave.X, GraveZ: grave.Z}
	var previous recoveryHit
	for _, hit := range f.recentHits {
		if hit.Damage > 0 && f.Elapsed-hit.at <= 10 {
			hit.SameCast = hit.Cast != "" && hit.Cast == previous.Cast && hit.at == previous.at && hit.source != "" && hit.source == previous.source
			previous = hit
			hit.source = ""
			hit.Ago = f.Elapsed - hit.at
			hit.at = 0
			f.Afterlife.Hits = append(f.Afterlife.Hits, hit)
		}
	}
	f.recentHits = [3]recoveryHit{}
	f.resetActions()
	f.direction = point{}
	f.interrupted = ""
	f.Recovery = 0
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.Chasing {
			e.disengage()
			e.point = f.currentPatrol(i).point
			e.Returning = false
			e.Status = ""
		}
	}
	f.dirty = true
	f.Progress.HP[f.Leader] = 1
	f.Progress.Message = "Defeated • Release your spirit or revive at the graveyard."
	return true
}

func (f *fieldSession) canReclaim() bool {
	r := f.Afterlife
	return r.Stage == "spirit" && f.anchor().dist(r.point) <= 3 && f.mesh.clear(f.anchor(), r.point)
}

func (f *fieldSession) recoverStep(c fieldCommand, dt float64) {
	f.events = []fieldEvent{}
	r := f.Afterlife
	grave := point{r.GraveX, r.GraveZ}
	switch c.Action {
	case "recovery:release":
		if r.Stage != "fallen" {
			return
		}
		f.warp(grave)
		r.Stage = "spirit"
		r.Hits = nil
		f.Progress.Message = "Return to your body to reclaim it."
		return
	case "recovery:revive", "recovery:reclaim":
		if c.Action == "recovery:revive" {
			f.warp(grave)
			f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: weaknessDuration}
			f.Progress.Message = weaknessMessage
		} else {
			if !f.canReclaim() {
				return
			}
			f.warp(f.anchor())
			f.Afterlife = nil
			f.ReturningGrace = reclaimProtection
			f.Progress.Message = graceMessage
		}
		for i := range f.Progress.Size {
			f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
			f.Mana[i] = 100
			delete(f.Cooldowns, "wound:"+f.Lineup[i])
		}
		return
	}
	if r.Stage != "spirit" {
		return
	}
	f.direction = point{c.DX, c.DZ}
	if f.direction != (point{}) {
		f.direction = point{}.toward(f.direction, 1)
		f.path = nil
	} else if c.Action == "recovery:walk" {
		f.path = f.mesh.route(f.anchor(), r.point)
	} else if c.Go {
		f.path = f.mesh.route(f.anchor(), c.point)
	}
	for dt > 0 {
		h := min(dt, combatStep)
		f.walkLeader(h)
		dt -= h
	}
}

func (f *fieldSession) endGrace() {
	f.ReturningGrace = 0
	f.dirty = true
	if f.Progress.Message == graceMessage {
		f.Progress.Message = "Protection has ended."
	}
}

func (f *fieldSession) recoveryFrame(v *fieldFrame) {
	v.ReturningGrace = f.ReturningGrace
	if f.Afterlife == nil {
		return
	}
	r := *f.Afterlife
	v.Afterlife = &r
	if !f.departed() {
		return
	}
	r.CanReclaim = f.canReclaim()
	v.Available = []string{}
	v.Nearby = []fieldOption{}
	v.Loot = []lootView{}
	v.CanSwap = false
	for i := range v.Party {
		if r.Stage == "fallen" || i != f.Leader {
			v.Party[i].HP = 0
			v.Party[i].Status = "Down"
		} else {
			v.Party[i].Status = "Spirit"
		}
	}
	for i := range v.Skills {
		v.Skills[i].Locked = true
		v.Skills[i].Reason = "Revive first"
	}
}
