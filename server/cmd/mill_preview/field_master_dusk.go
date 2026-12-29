package main

type duskHeal struct {
	Hero   string
	Left   float64
	Amount int
}

func (f *fieldSession) duskCue(d *masterDrill, n int, id string, e *foeState, skills []fieldSkill) string {
	step := d.Steps[n]
	bridge := d.Ground.inside(f.Members[f.Leader])
	inside := f.insideImpact(f.Leader, point{e.AOEX, e.AOEZ}, e.Radius)
	if n == 0 {
		if bridge && !inside {
			return step.Cue
		}
		if e.AOEX > d.Ground.X {
			return step.Prepare
		}
		return step.Move
	}
	if !bridge || !inside {
		ground := d.Ground
		closest := point{
			X: max(ground.X-ground.W/2, min(ground.X+ground.W/2, e.AOEX)),
			Z: max(ground.Z-ground.D/2, min(ground.Z+ground.D/2, e.AOEZ)),
		}
		if closest.dist(point{e.AOEX, e.AOEZ}) > e.Radius {
			return step.Prepare
		}
		return step.Move
	}
	if e.Drill == "braced:"+id && f.shieldCoversImpact(e) {
		return step.Hold
	}
	for j := range skills {
		s := &skills[j]
		if s.ID == "guard" && s.Learned && !s.Locked && s.Reason == "" && s.Remaining <= 0 && f.guardCoversCast(*s, e) {
			s.Counter = true
			return step.Cue
		}
	}
	return step.Prepare
}

func (f *fieldSession) markDuskGuard() {
	d := f.drills["leech"]
	if d == nil {
		return
	}
	q, i := f.drillQuest(d)
	if i != f.Leader || i < 0 || f.Marks[q.Event] != 1 {
		return
	}
	e := f.foe(d.Steps[1].ID)
	if e != nil && liveBlast(e) && f.insideImpact(i, point{e.AOEX, e.AOEZ}, e.Radius) && e.Drill != q.ID {
		e.Drill = "braced:" + q.ID
	}
}

func (f *fieldSession) duskImpact(e *foeState, dodged, blocked uint8) {
	d := f.drillTargets[e.ID]
	if d == nil || d.Class != "leech" {
		return
	}
	q, i := f.drillQuest(d)
	if i < 0 || i != f.Leader || f.Progress.HP[i] <= 0 || e.Drill == q.ID {
		return
	}
	n := f.Marks[q.Event]
	s := d.Steps[n]
	at := f.Members[i]
	bridge := d.Ground.inside(at)
	if e.ID == s.ID && bridge && (n == 0 && dodged&(1<<i) != 0 || n == 1 && blocked&(1<<i) != 0 && e.Drill == "braced:"+q.ID) {
		e.Drill = q.ID
		f.Progress.Message = s.Success
	} else {
		e.Drill = ""
		f.Progress.Message = s.Retry
	}
}

func (f *fieldSession) duskReady() bool {
	return f.Dusk != nil && f.Progress.HP[tank] > 0 && f.Lineup[tank] == f.Dusk.Hero && f.stance(tank, "slash") != nil && f.hero(f.Dusk.Hero).ClassID == "leech"
}

func (f *fieldSession) duskTick(dt float64) {
	p := f.Dusk
	if !f.duskReady() {
		f.Dusk = nil
		return
	}
	p.Left -= dt
	if p.Left > impactTolerance {
		return
	}
	f.Dusk = nil
	f.restoreHealth(tank, tank, p.Amount, true, "")
	f.dirty = true
}

func (party *impactParty) previewDusk(f *fieldSession, elapsed float64) {
	p := f.Dusk
	seq := &party[tank]
	if seq.duskSpent || !f.duskReady() || p.Left > elapsed+impactTolerance {
		return
	}
	seq.duskSpent = true
	hp := f.Progress.HP[tank] + seq.healing - seq.netLoss()
	if hp > 0 {
		seq.recovered += min(seq.afterWound(f, tank, p.Amount, impactTick(p.Left)), max(0, f.member(f.Progress, tank).MaxHP-hp))
	}
}
