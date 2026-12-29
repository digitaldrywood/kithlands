package main

import (
	"fmt"
	"strings"
)

// Party links start on a successful action. A second hero must finish their
// action inside the window. The shared expedition clock pauses on logout.
type partyLink struct {
	Start, Finish, Name, Effect, Detail string
	Level, Amount, Percent              int
	Window                              float64
}

func (l partyLink) validPower() bool {
	if l.Effect == "damage" {
		return l.Amount == 0 && l.Percent > 0 && l.Percent <= 100 && strings.Contains(l.Detail, "#%")
	}
	return l.Amount > 0 && l.Percent == 0
}

func (f *fieldSession) checkLinks() error {
	if !f.rules.Watch.Relay.valid() {
		return fmt.Errorf("missing watch relay instructions")
	}
	pairs := map[int]bool{}
	for i, l := range f.rules.Duets {
		a, b := f.tacticSkill(l.Start), f.tacticSkill(l.Finish)
		pair := 1<<a.Owner | 1<<b.Owner
		if a.ID == "" || b.ID == "" || a.Owner == b.Owner || pairs[pair] || l.Name == "" || l.Detail == "" || l.Window <= b.Duration || !l.validPower() || l.Level < max(a.Unlock, b.Unlock) || l.Level > f.rules.Watch.Quest.Level || l.Level >= f.rules.SignatureLevel {
			return fmt.Errorf("invalid duet %q", l.Name)
		}
		switch l.Effect {
		case "damage":
			if b.ID != "spark" || b.Range <= 0 {
				return fmt.Errorf("duet requires a damage skill %q", l.Name)
			}
			f.rules.Duets[i].Detail = strings.ReplaceAll(l.Detail, "#", fmt.Sprint(l.Percent))
		case "recharge", "mana":
		default:
			return fmt.Errorf("invalid duet effect %q", l.Effect)
		}
		pairs[pair] = true
	}
	if len(pairs) != 3 {
		return fmt.Errorf("missing role pairing")
	}
	starts, ends := map[string]bool{}, map[string]bool{}
	for i, l := range f.rules.Links {
		a, b := f.tacticSkill(l.Start), f.tacticSkill(l.Finish)
		if a.ID == "" || b.ID == "" || a.Owner == b.Owner || starts[l.Start] || ends[l.Finish] || l.Name == "" || l.Detail == "" || l.Window <= b.Duration || !l.validPower() || l.Level < f.rules.SignatureLevel || l.Level > len(f.rules.Levels) {
			return fmt.Errorf("invalid party link %q", l.Name)
		}
		switch l.Effect {
		case "damage":
			if b.ID != "spark" || b.Range <= 0 {
				return fmt.Errorf("link requires target %q", l.Name)
			}
			f.rules.Links[i].Detail = strings.ReplaceAll(l.Detail, "#", fmt.Sprint(l.Percent))
		case "mana", "ward":
		default:
			return fmt.Errorf("unknown link effect %s", l.Effect)
		}
		starts[l.Start], ends[l.Finish] = true, true
	}
	return nil
}

type watchLesson struct {
	Relay          watchRelayDef
	Quest          questDef
	LegacyLevel    int
	HealAdvice     string
	Patrol         string
	Stagger        float64
	StaggerLabel   string
	StaggerAdvice  string
	Practice       string
	PracticeAdvice string
	Instructions   string
	Success        string
}

func (f *fieldSession) watchObjective() string {
	link := f.duet()
	if link == nil && f.Progress.Size == 3 {
		for i := range f.rules.Links {
			if link == nil || f.rules.Links[i].Level < link.Level {
				link = &f.rules.Links[i]
			}
		}
	}
	if link == nil {
		return "Bring a companion from camp"
	}
	if f.level() < link.Level {
		return fmt.Sprintf("Reach level %d for %s", link.Level, link.Name)
	}
	start, finish := f.ability(f.tacticSkill(link.Start)), f.ability(f.tacticSkill(link.Finish))
	return fmt.Sprintf("%s then %s within %.0fs in combat", start.Name, finish.Name, link.Window)
}

func (f *fieldSession) watchQuest(book []questDef) []questDef {
	q := f.rules.Watch.Quest
	if f.Home != nil || f.Contract != nil || f.Progress.Size < 2 {
		return book
	}
	accepted := f.Marks["accepted:"+q.ID] > 0
	if (accepted || f.done(q.ID)) && f.Marks["terms:"+q.ID] == 0 {
		q.Level = f.rules.Watch.LegacyLevel
	}
	if f.Progress.Size != q.RecommendFromSize {
		q.PartyGuide, q.PartyAdvice = "", ""
	}
	if !accepted && !f.done(q.ID) && (f.level() < q.Level || f.Progress.Size == 3 && !f.signatures()) {
		return book
	}
	if f.Progress.Size == q.RecommendFromSize {
		level := f.activeLevel()
		q.Campaign = level == q.Level
		if level > q.Level && !accepted && !f.done(q.ID) {
			for i := range book {
				next := &book[i]
				if next.PairAfter == q.ID && level <= next.Level && !f.done(next.After) && !f.done(next.ID) && f.Marks["accepted:"+next.ID] == 0 {
					q.Campaign = true
					break
				}
			}
		}
		q.OriginPartyStart = q.Campaign
	}
	if !f.done(q.ID) && f.Marks[q.Event+":link"] == 0 {
		if link := f.duet(); link != nil && (link.Start == "mend" || link.Finish == "mend") {
			q.PartyAdvice = f.rules.Watch.HealAdvice
		}
		action := f.watchObjective()
		if f.Marks[q.Event+":patrol"] > 0 {
			q.To = ""
			q.Objective = action
			if f.duet() != nil || f.signatures() {
				q.To = f.rules.Watch.Practice
				q.Description = f.rules.Watch.PracticeAdvice + "\n" + q.Description
			}
		} else {
			q.Objective += ". " + action
		}
		q.Description += " " + f.rules.Watch.Instructions
	} else {
		q.PartyAdvice = ""
		if f.progress(q) >= q.Goal {
			q.Objective = f.rules.Watch.Success
		}
	}
	if f.duet() != nil && !f.done(q.ID) && f.Marks[q.Event+":patrol"] == 0 && f.Marks[q.Event+":stagger"] == 0 {
		q.Description += " " + strings.ReplaceAll(f.rules.Watch.StaggerAdvice, "#", fmt.Sprint(f.rules.Watch.Stagger))
	}
	if f.Marks[watchRelayed] != 0 {
		q.ReadyLine = f.rules.Watch.Relay.Recognition
	} else if !f.done(q.ID) && f.Marks[q.Event+":patrol"] == 0 {
		q.Description += "\n\n" + f.rules.Watch.Relay.Offer
	}
	return append(book, q)
}

func (f *fieldSession) creditWatch(step string) {
	q := f.rules.Watch.Quest
	key := q.Event + ":" + step
	if f.Home != nil || f.Contract != nil || f.Progress.Size < 2 || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[key] != 0 {
		return
	}
	f.Marks[key] = 1
	f.questItem(q.Event, 1)
}

func (f *fieldSession) staggerPatrol(owner int, target *foeState, heal bool) {
	watch := f.rules.Watch
	q := watch.Quest
	key := q.Event + ":stagger"
	if f.Contract != nil || f.Marks["accepted:"+q.ID] == 0 || f.Marks[key] != 0 || f.Marks[q.Event+":patrol"] > 0 || f.done(q.ID) {
		return
	}
	e := f.foe(watch.Patrol)
	if e == nil || !e.Chasing || e.Returning || e.HP <= 0 {
		return
	}
	if heal {
		near := false
		for i := range f.Progress.Size {
			if f.Progress.HP[i] > 0 && e.dist(f.Members[i]) <= foeMeleeReach {
				near = true
				break
			}
		}
		if !near {
			return
		}
	} else if target != e {
		return
	}
	f.Marks[key] = 1
	stopped := f.stopCast(e)
	e.Stun = max(e.Stun, watch.Stagger)
	e.Status = "Stunned"
	f.events = append(f.events, fieldEvent{
		Actor: fmt.Sprint(owner), Target: e.ID, Kind: "technique",
		Passive: true, Label: watch.StaggerLabel, StoppedCast: stopped,
	})
}

const duetWindow = "link:duet"

func (l partyLink) lessonKey(q questDef) string {
	return q.Event + ":pair:" + l.Start + ":" + l.Finish
}

func (f *fieldSession) duet() *partyLink {
	if f.Home != nil || f.Progress.Size < 2 || f.signatures() {
		return nil
	}
	if f.Progress.Size == 3 {
		q := f.rules.Watch.Quest
		if f.Contract != nil || f.Marks["accepted:"+q.ID] == 0 || f.Marks[q.Event+":link"] != 0 || f.done(q.ID) {
			return nil
		}
		for i, l := range f.rules.Duets {
			if f.Marks[l.lessonKey(q)] > 0 {
				return &f.rules.Duets[i]
			}
		}
	}
	for i, l := range f.rules.Duets {
		if f.roleIndex(f.tacticSkill(l.Start).Owner) >= 0 && f.roleIndex(f.tacticSkill(l.Finish).Owner) >= 0 {
			return &f.rules.Duets[i]
		}
	}
	return nil
}

func (f *fieldSession) promptLink(s *fieldSkill, name string, window float64) {
	if s.Locked || s.Approach != "" || window <= s.Remaining+s.Duration || !f.inBattle() {
		return
	}
	s.LinkTime = window
	s.LinkBy = window - s.Duration
	s.LinkName = name
}

func (f *fieldSession) duetHint(s *fieldSkill, l *partyLink) {
	start := f.ability(f.tacticSkill(l.Start))
	finish := f.ability(f.tacticSkill(l.Finish))
	s.Link = fmt.Sprintf("Pair · Lv %d · %s\n%s then %s within %.0fs to %s.", l.Level, l.Name, start.Name, finish.Name, l.Window, l.Detail)
	if s.ID == l.Finish && f.Progress.HP[start.Owner] > 0 && f.Progress.HP[finish.Owner] > 0 && f.level() >= l.Level {
		if s.ID == "mend" && f.Cooldowns[duetWindow] > 0 && f.visiblePatient(s.Owner, 0) < 0 {
			return
		}
		f.promptLink(s, l.Name, f.Cooldowns[duetWindow])
	}
}

func (f *fieldSession) comboStrike(actor int, target *foeState, profile *tacticProfile, link partyLink) bool {
	return target.HP <= 0 || f.specialtyStrike(actor, target, profile, comboDamage, f.signatureBase(actor), float64(link.Percent)/100, "") > 0
}

func (f *fieldSession) resolveDuet(id string, target *foeState, before, first int, automatic bool) {
	l := f.duet()
	if l == nil || (id != l.Start && id != l.Finish) || f.level() < l.Level {
		return
	}
	start := f.roleIndex(f.tacticSkill(l.Start).Owner)
	finish := f.roleIndex(f.tacticSkill(l.Finish).Owner)
	if start < 0 || finish < 0 || f.Progress.HP[start] <= 0 || f.Progress.HP[finish] <= 0 {
		return
	}
	skill := f.ability(f.tacticSkill(id))
	if !f.inBattle() && (id == l.Start || skill.Range == 0) {
		return
	}
	if skill.Range > 0 && (target == nil || target.HP >= before) {
		return
	}
	if id == "mend" {
		healed := false
		for _, event := range f.events[first:] {
			if event.Kind == "mend" && event.Amount < 0 && !event.Passive {
				healed = true
				break
			}
		}
		if !healed {
			return
		}
	}
	if id == l.Start {
		f.Cooldowns[duetWindow] = l.Window
		finish := f.readiness(f.ability(f.tacticSkill(l.Finish)))
		if finish.Approach != "" {
			f.Progress.Message = fmt.Sprintf("%s • %s", l.Name, finish.Reason)
		} else if !finish.Locked && finish.Remaining+finish.Duration < l.Window && (target == nil || target.HP > 0) {
			f.Progress.Message = fmt.Sprintf("%s • %s within %.0fs", l.Name, finish.Name, l.Window)
		}
		return
	}
	if f.Cooldowns[duetWindow] <= 0 {
		return
	}
	switch l.Effect {
	case "damage":
		var profile *tacticProfile
		if automatic {
			profile = f.followUpProfile(skill.Owner)
		}
		if !f.comboStrike(skill.Owner, target, profile, *l) {
			return
		}
	case "recharge":
		if !f.techniqueRecharge(l.Start, float64(l.Amount)) {
			return
		}
	case "mana":
		for _, i := range [...]int{start, finish} {
			f.Mana[i] = min(100, f.Mana[i]+float64(l.Amount))
		}
	}
	delete(f.Cooldowns, duetWindow)
	f.staggerPatrol(skill.Owner, target, id == "mend")
	f.creditWatch("link")
	if target == nil || target.HP > 0 {
		f.Progress.Message = l.Name + " • " + l.Detail
	}
	f.dirty = true
}

func (f *fieldSession) linkHint(s *fieldSkill) {
	f.rhythmHint(s)
	if l := f.duet(); l != nil && (s.ID == l.Start || s.ID == l.Finish) {
		f.duetHint(s, l)
		return
	}
	for _, l := range f.rules.Links {
		if s.ID != l.Finish {
			continue
		}
		start := f.ability(f.tacticSkill(l.Start))
		s.Link = fmt.Sprintf("Party of 3 · Lv %d · %s\nAfter %s, finish within %.0fs to %s.", l.Level, l.Name, start.Name, l.Window, l.Detail)
		if f.signatures() && f.level() >= l.Level {
			f.promptLink(s, l.Name, f.Cooldowns["link:"+l.Start])
		}
	}
}

func (f *fieldSession) resolveLinks(id string, target *foeState, before int, profile *tacticProfile) {
	if !f.signatures() {
		return
	}
	skill := f.tacticSkill(id)
	if skill.ID == "" || f.Progress.HP[skill.Owner] <= 0 {
		return
	}
	if skill.Range > 0 && (target == nil || target.HP >= before) {
		return
	}
	if skill.Range == 0 && !f.inBattle() {
		return
	}
	for _, l := range f.rules.Links {
		if f.level() < l.Level {
			continue
		}
		key := "link:" + l.Start
		if id == l.Start {
			f.Cooldowns[key] = l.Window
			continue
		}
		if id != l.Finish || f.Cooldowns[key] <= 0 {
			continue
		}
		if l.Effect == "damage" && !f.comboStrike(skill.Owner, target, profile, l) {
			continue
		}
		f.Cooldowns[key] = 0
		switch l.Effect {
		case "mana":
			for i := range f.Progress.Size {
				if f.Progress.HP[i] > 0 {
					f.Mana[i] = min(100, f.Mana[i]+float64(l.Amount))
				}
			}
		case "ward":
			f.Shield += float64(l.Amount)
		}
		f.creditWatch("link")
		if target == nil || target.HP > 0 {
			f.Progress.Message = l.Name + "  •  " + l.Detail
		}
		f.dirty = true
	}
}

func (f *fieldSession) inBattle() bool {
	for i := range f.Foes {
		if f.Foes[i].Chasing {
			return true
		}
	}
	return false
}
