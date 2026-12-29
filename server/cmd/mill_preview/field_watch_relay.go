package main

import (
	"fmt"
	"slices"
)

const watchRelayed = "watch:relayed"

type watchRelayDef struct {
	Title, Recruit, Reserve, Pair, Offer, Open, Switch, Act, Patient, Cover, Back, Done, Recognition string
}

func (r watchRelayDef) valid() bool {
	return !slices.Contains([]string{r.Title, r.Recruit, r.Reserve, r.Pair, r.Offer, r.Open, r.Switch, r.Act, r.Patient, r.Cover, r.Back, r.Done, r.Recognition}, "")
}

type watchRelayCard struct {
	Phase string `json:"phase"`
	Title string `json:"title"`
	Cue   string `json:"cue"`
	Slot  int    `json:"slot"`
	Skill string `json:"skill,omitempty"`
}

type watchRelayRun struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Acted   bool   `json:"acted"`
	Covered bool   `json:"covered"`
}

func (f *fieldSession) wolfWatch() bool {
	w := &f.rules.Watch
	if f.Home != nil || f.Contract != nil || f.Progress.Size < 2 || f.Marks[watchRelayed] != 0 || f.Marks["accepted:"+w.Quest.ID] == 0 || f.done(w.Quest.ID) {
		return false
	}
	wolf := f.foe(w.Patrol)
	return wolf != nil && wolf.Chasing && !wolf.Returning && wolf.HP > 0
}

func (f *fieldSession) passWatch(next int) {
	if r := f.WatchRelay; r != nil {
		f.WatchRelay = nil
		f.dirty = true
		if r.Acted && r.Covered && r.From == f.Lineup[next] && r.To == f.Lineup[f.Leader] && f.Progress.HP[f.Leader] > 0 && f.Marks["accepted:"+f.rules.Watch.Quest.ID] != 0 && !f.done(f.rules.Watch.Quest.ID) {
			f.Marks[watchRelayed] = 1
			f.Progress.Message = f.rules.Watch.Relay.Done
			return
		}
	}
	if f.Progress.HP[f.Leader] > 0 && f.wolfWatch() {
		f.WatchRelay = &watchRelayRun{From: f.Lineup[f.Leader], To: f.Lineup[next]}
	}
}

func (f *fieldSession) checkWatchRelay() {
	r := f.WatchRelay
	i := slices.Index(f.Lineup[:f.Progress.Size], r.From)
	q := &f.rules.Watch.Quest
	if i < 0 || i == f.Leader || f.Progress.HP[i] <= 0 || f.Progress.HP[f.Leader] <= 0 || r.To != f.Lineup[f.Leader] || f.Home != nil || f.Contract != nil || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || !f.wolfWatch() && (!(r.Acted && r.Covered) || f.Marks[q.Event+":patrol"] == 0) {
		f.WatchRelay = nil
		f.dirty = true
	}
}

func (f *fieldSession) relayCover(i int) {
	if i != f.Leader && f.WatchRelay.From == f.Lineup[i] && f.WatchRelay.To == f.Lineup[f.Leader] {
		f.WatchRelay.Covered = true
		f.dirty = true
	}
}

func (f *fieldSession) relaySkill(id string, target *foeState, before, first int, automatic bool) {
	r := f.WatchRelay
	if r.Acted && r.Covered {
		return
	}
	switch id {
	case "guard":
	case "mend":
		if !slices.ContainsFunc(f.events[first:], func(e fieldEvent) bool { return e.Kind == "mend" && e.Amount < 0 && !e.Passive }) {
			return
		}
	case "slash", "spark", "interrupt", "rush":
		if target == nil || target.HP >= before {
			return
		}
	default:
		return
	}
	i := f.roleIndex(f.tacticSkill(id).Owner)
	if i < 0 {
		return
	}
	if automatic {
		f.relayCover(i)
	} else if i == f.Leader && r.To == f.Lineup[i] {
		r.Acted = true
		f.dirty = true
	}
}

func (f *fieldSession) relayAbility(v *fieldFrame, i int) *fieldSkill {
	var best *fieldSkill
	for j := range v.Skills {
		s := &v.Skills[j]
		if s.Owner != i || s.Locked {
			continue
		}
		switch s.ID {
		case "slash", "guard", "spark", "mend":
			if best == nil || best.Reason != "" && s.Reason == "" || s.Remaining < best.Remaining {
				best = s
			}
		}
	}
	return best
}

func (f *fieldSession) watchRelayFrame(v *fieldFrame) {
	w := &f.rules.Watch
	text := &w.Relay
	put := func(phase string, slot int, cue string) {
		v.Relay = &watchRelayCard{Phase: phase, Title: text.Title, Cue: cue, Slot: slot}
	}
	if v.RecruitGuide && f.Progress.Size == 1 {
		for _, h := range v.Roster {
			if h.ID != v.RecruitPick {
				continue
			}
			role := h.Role
			for _, c := range h.Classes {
				if c.ID == v.RecruitClass {
					role = c.Role
				}
			}
			cue := text.Recruit
			if h.Available {
				cue = text.Reserve
			}
			put("recruit", -1, fmt.Sprintf(cue, h.Name, role))
			return
		}
	}
	if f.Progress.Size < 2 || f.Home != nil || f.Contract != nil || f.done(w.Quest.ID) {
		return
	}
	if f.Marks["accepted:"+w.Quest.ID] == 0 {
		if v.CanSwap && f.NewRecruit != "" && slices.Contains(f.Lineup[:f.Progress.Size], f.NewRecruit) && slices.ContainsFunc(v.Quests, func(q journalEntry) bool { return q.ID == w.Quest.ID && q.Offer }) {
			put("pair", -1, text.Pair)
		}
		return
	}
	if r := f.WatchRelay; r != nil {
		old := slices.Index(f.Lineup[:f.Progress.Size], r.From)
		if old < 0 {
			return
		}
		switch {
		case r.Acted && r.Covered:
			put("back", old, fmt.Sprintf(text.Back, f.impactName(old)))
		case r.Acted:
			put("cover", old, fmt.Sprintf(text.Cover, f.impactName(old)))
		default:
			if s := f.relayAbility(v, f.Leader); s != nil {
				cue := fmt.Sprintf(text.Act, s.Name, f.impactName(f.Leader))
				if s.ID == "mend" && f.visiblePatient(f.Leader, 0) < 0 {
					cue = fmt.Sprintf(text.Patient, s.Name)
				}
				put("act", f.Leader, cue)
				v.Relay.Skill = s.ID
			}
		}
		return
	}
	if !v.Combat || f.Progress.HP[f.Leader] <= 0 {
		return
	}
	if f.Marks[watchRelayed] > 0 {
		if e := f.foe(w.Patrol); e != nil && e.Chasing {
			put("done", -1, text.Done)
		}
		return
	}
	if f.wolfWatch() {
		if link := f.duet(); link != nil && f.Marks[w.Quest.Event+":link"] == 0 && f.Cooldowns[duetWindow] <= 0 {
			for _, s := range v.Skills {
				if s.ID == link.Start && s.Owner == f.Leader && !s.Locked {
					cue := fmt.Sprintf(text.Open, s.Name)
					if s.ID == "mend" && f.visiblePatient(s.Owner, 0) < 0 {
						cue = fmt.Sprintf(text.Patient, s.Name)
					}
					put("open", -1, cue)
					v.Relay.Skill = s.ID
					return
				}
			}
		}
		for n := 1; n < f.Progress.Size; n++ {
			next := (f.Leader + n) % f.Progress.Size
			if f.Progress.HP[next] > 0 && f.relayAbility(v, next) != nil {
				put("switch", next, fmt.Sprintf(text.Switch, f.impactName(next), f.impactName(f.Leader)))
				return
			}
		}
	}
}
