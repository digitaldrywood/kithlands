package main

import (
	"fmt"
	"strings"
)

func (f *fieldSession) rollCallNote() string {
	p := &f.court.Dock
	var ruledOut []string
	for i, boat := range p.Boats {
		if f.Lock.Wrong&(1<<i) != 0 {
			ruledOut = append(ruledOut, boat)
		}
	}
	if len(ruledOut) == 0 {
		return ""
	}
	return "Ruled out: " + strings.Join(ruledOut, " and ") + ". " + p.Clues[uint64(f.Seed)/5%3]
}

func (f *fieldSession) rescueLog() string {
	r := f.Lock
	if r == nil || r.Captains[0] == "" {
		return ""
	}
	p := &f.court.Dock
	var lines []string
	for i, id := range r.Captains {
		if id == "" {
			break
		}
		crew := p.Allies[id][r.Choices[i]][1]
		lines = append(lines, fmt.Sprintf("Boat %d · %s · %s · +%d aid", i+1, f.hero(id).Name, crew, r.Aid[i]))
		if i == r.Leg && r.Phase == "report" {
			gift := f.story(id).Chronicle.Choices[r.Choices[i]][2]
			lines = append(lines, fmt.Sprintf("At the dock · %s ×%d and full health and mana", f.material(gift).Name, r.Aid[i]+1))
		}
	}
	total := r.backing()
	effect := "Both escorts diverted"
	switch {
	case total < p.AidTargets.Hound:
		effect = "Neither escort diverted"
		if r.Captains[2] == "" {
			effect = fmt.Sprintf("%d more to divert one escort", p.AidTargets.Hound-total)
		}
	case total < p.AidTargets.Scribe:
		effect = "One escort diverted"
		if r.Captains[2] == "" {
			effect += fmt.Sprintf(" · %d more for both", p.AidTargets.Scribe-total)
		}
	}
	lines = append(lines, fmt.Sprintf("Steward · %d aid · %s", total, effect))
	return "\n\n" + strings.Join(lines, "\n")
}

func (f *fieldSession) lockFrame(frame *fieldFrame) {
	if !f.lockReady() {
		return
	}
	p := &f.court.Dock
	r := f.Lock
	q := journalEntry{Offer: r == nil && !f.done(lockQuest), Region: p.Name, Level: p.Level, ID: lockQuest, Name: p.Name, Description: p.Intro, Objective: "Take the lift with three heroes", Progress: fmt.Sprintf("%d / 3 heroes", f.Progress.Size), Reward: fmt.Sprintf("%d XP · %d gold · %s", f.questXP(p.Level, p.XP), p.Gold, f.questGearLabel(lockQuest, p.Quality))}
	next := f.place(lift)
	inside := f.inLock() && r != nil
	if inside {
		for i, e := range frame.Quests {
			if !e.Done {
				frame.Quests[i].Action = "use:" + surface
				frame.Quests[i].Label = p.Exit
				if e.Previous == lockQuest && e.Offer {
					frame.Quests[i].Objective = "Take the " + p.Exit + " · " + e.Objective
				}
			}
		}
		next = f.place(f.lockDest())
		frame.Flotilla = &lockView{Phase: r.Phase, Barge: r.Barge, Arrived: r.Leg, Site: next.ID}
	}
	if f.done(lockQuest) {
		q.Description = p.Finish
		frame.Boats = f.paperBoats()
		frame.BoatsLit = frame.Boats == 1+2*len(p.Homecoming)
		for _, chapter := range p.Homecoming {
			if _, started := f.Marks["ceremony:"+chapter.ID]; started && !f.done(chapter.ID) && f.Marks["witness:"+chapter.ID] == len(chapter.Witnesses) {
				frame.RiverCrowd = true
			}
		}
		q.Description += f.rescueLog()
		q.Done = true
		q.Progress = "Complete"
		q.Objective = ""
		frame.Quests = append(frame.Quests, q)
		return
	}
	f.previewQuestGear(&q, p.Quality)
	if r != nil {
		q.Progress = fmt.Sprintf("%d / 3", r.Leg)
		if r.Phase == "return" {
			q.Ready = inside
			q.TurnIn = p.Captain
			q.Description = p.Finish
			q.Objective = "Return to " + p.Captain
		} else if r.Leg == 3 {
			q.Progress = "Boats secured · " + q.Progress
			q.Description = p.Finale
			q.Objective = "Defeat the Iron Steward"
			if defender := f.lockDefender(""); defender == nil {
				q.Objective = "Release the counterweight"
				q.Description = "The chamber is clear. Release the counterweight to free all three boats."
			} else if defender.ID != lockGuard+"captain" {
				q.Objective = "Defeat " + defender.Name
				q.Description = q.Objective + " before releasing the counterweight."
			}
		} else {
			w := f.wardAt(r.Leg)
			q.Description = w.Offer
			if r.Captains[r.Leg] != "" {
				ally := p.Allies[r.Captains[r.Leg]][r.Choices[r.Leg]]
				q.Description = ally[2] + " " + w.Detail
			}
			switch r.Phase {
			case "assign":
				q.Objective = "Choose a pilot at " + p.Table
				q.Description += " A matching crew removes a guard. Town projects add supplies and weaken the final escort."
				if outlook := f.pilotOutlook(); outlook != "" {
					q.Description += "\n" + outlook
				}
			case "cross":
				q.Objective = "Clear " + w.Cross
				if !f.lockStanding(w.ID) {
					q.Objective = "Secure " + w.Cross
				}
			case "land":
				q.Objective = w.Task
				if w.ID == "records" && r.Wrong != 0 {
					q.Description = f.rollCallNote()
					if moth := f.lockDefender("paper"); moth != nil {
						q.Objective = "Defeat the " + moth.Name
					} else {
						q.Objective = "Return to " + w.Name
					}
				}
			case "winch":
				if !inside {
					q.Objective = "Resume the winch at " + w.Name
					break
				}
				q.Objective = f.winchObjective()
				frame.Flotilla.Latches = f.lockPlates()
				frame.Flotilla.Pressure = r.Plates / 3
			case "tow":
				if !inside {
					q.Objective = "Resume towing the barge"
					break
				}
				gap := r.Barge.dist(f.anchor())
				q.Objective = f.towObjective()
				if gap > 6 && !f.towBlocked() {
					q.Beacon = &fieldSite{ID: lockPrefix + "barge", Name: w.Beacon, Kind: "search", Prop: "quest", point: r.Barge}
				}
				q.Progress = fmt.Sprintf("%.0f m", gap)
			case "report":
				q.Description = w.Reward
				q.Objective = "Report to " + p.Captain
			}
		}
		q.Description += f.rescueLog()
		if !inside {
			q.Description = q.Objective + ". " + q.Description
			q.Objective = "Take the lift to resume the rescue"
		}
	}
	if !inside {
		if f.soloID() != "" || f.Contract != nil || f.anchor().X > 150 {
			next = fieldSite{}
			q.Label = "Bring three heroes from the Vale"
		} else if f.Progress.Size < 3 {
			next = f.place("recruit")
			plan := f.recruitmentPlan()
			q.Objective = "Visit the company banner"
			if plan.hero != "" {
				q.Objective = "Recruit " + f.hero(plan.hero).Name + " at camp"
				q.Description = plan.hint + "\n" + q.Description
			}
			q.Progress = fmt.Sprintf("%d / 3 heroes", f.Progress.Size)
		}
	}
	if next.ID != "" {
		q.Action = "use:" + next.ID
		q.Label = "Go to " + next.Name
	}
	if q.Beacon != nil {
		q.Label = q.Beacon.Name
	}
	if inside {
		frame.Quests = append([]journalEntry{q}, frame.Quests...)
	} else {
		frame.Quests = append(frame.Quests, q)
	}
}
