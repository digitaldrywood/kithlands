package main

import "fmt"

// Party links start on a successful action. A second hero must finish their
// action inside the window. The shared expedition clock pauses on logout.
type partyLink struct {
	Start, Finish, Name, Effect, Detail string
	Level, Amount                       int
	Window                              float64
}

func (f *fieldSession) checkLinks() error {
	pairs := map[int]bool{}
	for _, l := range f.rules.Duets {
		a, b := f.tacticSkill(l.Start), f.tacticSkill(l.Finish)
		pair := 1<<a.Owner | 1<<b.Owner
		if a.ID == "" || b.ID == "" || a.Owner == b.Owner || pairs[pair] || l.Name == "" || l.Detail == "" || l.Window <= b.Duration || l.Amount <= 0 || l.Level < max(a.Unlock, b.Unlock) || l.Level >= f.rules.SignatureLevel {
			return fmt.Errorf("invalid duet %q", l.Name)
		}
		switch l.Effect {
		case "damage":
			if b.Range <= 0 {
				return fmt.Errorf("duet requires a damage skill %q", l.Name)
			}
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
	for _, l := range f.rules.Links {
		a, b := f.tacticSkill(l.Start), f.tacticSkill(l.Finish)
		if a.ID == "" || b.ID == "" || a.Owner == b.Owner || starts[l.Start] || ends[l.Finish] || l.Name == "" || l.Detail == "" || l.Window <= b.Duration || l.Amount <= 0 || l.Level < f.rules.SignatureLevel || l.Level > len(f.rules.Levels) {
			return fmt.Errorf("invalid party link %q", l.Name)
		}
		switch l.Effect {
		case "damage":
			if b.Range <= 0 {
				return fmt.Errorf("link requires target %q", l.Name)
			}
		case "mana", "ward":
		default:
			return fmt.Errorf("unknown link effect %s", l.Effect)
		}
		starts[l.Start], ends[l.Finish] = true, true
	}
	return nil
}

type watchLesson struct {
	Quest        questDef
	Patrol       string
	Instructions string
	Success      string
}

func (f *fieldSession) watchObjective() string {
	var link *partyLink
	if f.Progress.Size == 2 {
		link = f.duet()
	} else if f.Progress.Size == 3 {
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
	if !accepted && !f.done(q.ID) && (f.level() < q.Level || f.Progress.Size == 3 && !f.signatures()) {
		return book
	}
	if !f.done(q.ID) && f.Marks[q.Event+":link"] == 0 {
		action := f.watchObjective()
		if f.Marks[q.Event+":patrol"] > 0 {
			q.To = ""
			q.Objective = action
		} else {
			q.Objective += ". " + action
		}
		q.Description += " " + f.rules.Watch.Instructions
	} else if f.progress(q) >= q.Goal {
		q.Objective = f.rules.Watch.Success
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

const duetWindow = "link:duet"

func (f *fieldSession) duet() *partyLink {
	if f.Home != nil || f.Progress.Size != 2 {
		return nil
	}
	for i, l := range f.rules.Duets {
		if f.roleIndex(f.tacticSkill(l.Start).Owner) >= 0 && f.roleIndex(f.tacticSkill(l.Finish).Owner) >= 0 {
			return &f.rules.Duets[i]
		}
	}
	return nil
}

func (f *fieldSession) canFinishLink(s *fieldSkill, window float64) bool {
	return !s.Locked && window > s.Remaining+s.Duration && f.inBattle()
}

func (f *fieldSession) duetHint(s *fieldSkill, l *partyLink) {
	start := f.ability(f.tacticSkill(l.Start))
	finish := f.ability(f.tacticSkill(l.Finish))
	s.Link = fmt.Sprintf("Pair · Lv %d · %s\n%s then %s within %.0fs to %s.", l.Level, l.Name, start.Name, finish.Name, l.Window, l.Detail)
	if s.ID == l.Finish && f.Progress.HP[0] > 0 && f.Progress.HP[1] > 0 && f.level() >= l.Level && f.canFinishLink(s, f.Cooldowns[duetWindow]) {
		s.LinkTime = f.Cooldowns[duetWindow]
		s.LinkName = l.Name
	}
}

func (f *fieldSession) resolveDuet(id string, target *foeState, before, first int, automatic bool) {
	l := f.duet()
	if l == nil || (id != l.Start && id != l.Finish) || f.level() < l.Level || f.Progress.HP[0] <= 0 || f.Progress.HP[1] <= 0 {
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
		finish := f.ability(f.tacticSkill(l.Finish))
		if f.Cooldowns[l.Finish]+finish.Duration < l.Window && (target == nil || target.HP > 0) {
			f.Progress.Message = fmt.Sprintf("%s • %s within %.0fs", l.Name, finish.Name, l.Window)
		}
		return
	}
	if f.Cooldowns[duetWindow] <= 0 {
		return
	}
	switch l.Effect {
	case "damage":
		if target.HP > 0 {
			if automatic && !f.allowFollowUp(skill.Owner, f.followUpProfile(skill.Owner), target, l.Amount) {
				return
			}
			f.hit(target, skill.Owner, l.Amount, "link")
		}
	case "recharge":
		if !f.techniqueRecharge(l.Start, float64(l.Amount)) {
			return
		}
	case "mana":
		for i := range f.Progress.Size {
			f.Mana[i] = min(100, f.Mana[i]+float64(l.Amount))
		}
	}
	delete(f.Cooldowns, duetWindow)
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
		if f.signatures() && f.level() >= l.Level && f.canFinishLink(s, f.Cooldowns["link:"+l.Start]) {
			s.LinkTime = f.Cooldowns["link:"+l.Start]
			s.LinkName = l.Name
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
		if l.Effect == "damage" && target.HP > 0 && !f.allowFollowUp(skill.Owner, profile, target, l.Amount) {
			continue
		}
		f.Cooldowns[key] = 0
		switch l.Effect {
		case "damage":
			if target.HP > 0 {
				f.hit(target, skill.Owner, l.Amount, "link")
			}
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
