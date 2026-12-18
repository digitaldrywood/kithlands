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

func (f *fieldSession) linkHint(s *fieldSkill) {
	f.rhythmHint(s)
	for _, l := range f.rules.Links {
		if s.ID != l.Finish {
			continue
		}
		start := f.ability(f.tacticSkill(l.Start))
		s.Link = fmt.Sprintf("Party of 3 · Lv %d · %s\nAfter %s, finish within %.0fs to %s.", l.Level, l.Name, start.Name, l.Window, l.Detail)
		if f.signatures() && f.level() >= l.Level && f.Cooldowns["link:"+l.Start] > 0 {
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
			if target.HP <= 0 {
				continue
			}
			f.hit(target, skill.Owner, l.Amount, "link")
		case "mana":
			for i := range f.Progress.Size {
				if f.Progress.HP[i] > 0 {
					f.Mana[i] = min(100, f.Mana[i]+float64(l.Amount))
				}
			}
		case "ward":
			f.Shield += float64(l.Amount)
		}
		f.Progress.Message = l.Name + "  •  " + l.Detail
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
