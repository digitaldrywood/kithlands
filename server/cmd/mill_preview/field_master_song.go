package main

import "fmt"

const roadSong = "road_song"

func (f *fieldSession) awaitSongAnswer(e *foeState) bool {
	d := f.drillTargets[e.ID]
	if d == nil || d.Class != "song" || f.Progress.Size <= 1 {
		return false
	}
	q, i := f.drillQuest(d)
	return i >= 0 && i == f.Leader && f.Progress.HP[i] > 0 && d.Steps[f.Marks[q.Event]].ID == e.ID && e.Drill == "verse:"+q.ID && f.Cooldowns[q.Event+":beat"] > 0
}

func (f *fieldSession) songSide(e *foeState, q questDef, step drillStep, n int) (bool, bool, string) {
	left := f.Cooldowns[q.Event+":beat"]
	second := e.Drill == "verse:"+q.ID && left > 0
	north := (n == 0) != second
	side := "south"
	if north {
		side = "north"
	}
	gap := f.anchor().Z - f.place(step.Site).Z
	if north {
		gap = -gap
	}
	ready := gap >= step.Verge
	cue := fmt.Sprintf("Move %s %.1f m", side, step.Verge-gap)
	if ready {
		cue = side
	}
	if second {
		cue = fmt.Sprintf("%s · Beat %.1fs", cue, left)
	}
	return ready, second, cue
}

func (f *fieldSession) songDrillCue(e *foeState, q questDef, step drillStep, n int, skills []fieldSkill) string {
	ready, _, cue := f.songSide(e, q, step, n)
	if !ready {
		return cue
	}
	for i := range skills {
		s := &skills[i]
		if s.ID != "spark" {
			continue
		}
		switch {
		case f.CastID == s.ID && f.Casting.Remaining > 0:
			return "Hold · " + cue
		case s.Approach != "":
			return "Move closer · " + cue
		case s.Remaining > 0:
			return fmt.Sprintf("%s %.1fs · %s", s.Name, s.Remaining, cue)
		case s.Reason != "":
			return s.Reason
		default:
			s.Counter = true
			return s.Name + " · " + cue
		}
	}
	return cue
}

func (f *fieldSession) beat(e *foeState, q questDef, step drillStep, n int) bool {
	ready, second, cue := f.songSide(e, q, step, n)
	if !ready {
		f.Progress.Message = cue
		return false
	}
	if second {
		return true
	}
	e.Drill = "verse:" + q.ID
	f.Cooldowns[q.Event+":beat"] = step.Window
	_, _, f.Progress.Message = f.songSide(e, q, step, n)
	return false
}

func (f *fieldSession) quicken(i int, extra float64) bool {
	if d := f.stance(i, "spark"); d != nil && d.Class == "song" {
		duration := d.Seconds + extra
		if f.Cooldowns[roadSong] >= duration {
			return false
		}
		f.Cooldowns[roadSong] = duration
		return true
	}
	duration := f.classEffect(i).Seconds + extra
	if extra > 0 && f.Haste >= duration {
		return false
	}
	f.quickstep(duration)
	return true
}

func (f *fieldSession) roadBeat() (float64, float64) {
	if left := f.Cooldowns[roadSong]; left > 0 {
		if d := f.drills["song"]; d != nil {
			return left, float64(d.Percent) / 100
		}
	}
	return 0, 0
}

func (f *fieldSession) speedAt(i, haste int, elapsed float64) float64 {
	if f.Haste > elapsed+impactTolerance {
		return f.attackSpeed(i, haste, true)
	}
	speed := f.attackSpeed(i, haste, false)
	if left, bonus := f.roadBeat(); left > elapsed+impactTolerance {
		speed += bonus
	}
	return speed
}
