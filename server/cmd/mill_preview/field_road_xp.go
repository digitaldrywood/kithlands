package main

import "fmt"

type roadReward struct {
	Foes  map[string]int
	Bonus bool
	job   *questDef
}

const roadPaid = "road-xp:"

func (f *fieldSession) checkRoadXP() error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	d := &f.secondToll.coal
	jobs := map[string]*questDef{}
	for _, group := range [][]coalJob{f.secondToll.shoals.Jobs, d.Jobs, d.Meadow.Jobs, d.Sounding.Jobs, d.Choir.Jobs} {
		for i := range group {
			q := &group[i].Quest
			jobs[q.ID] = q
		}
	}
	for i := range d.Yard.Jobs {
		q := &d.Yard.Jobs[i].Quest
		jobs[q.ID] = q
	}
	patrols := map[string]bool{}
	for _, p := range f.world.Patrols {
		patrols[p.ID] = true
	}
	for id, reward := range f.rules.RoadXP {
		q := jobs[id]
		if q == nil || len(reward.Foes) == 0 {
			return fmt.Errorf("invalid combat credit for %s", id)
		}
		total := 0
		for target, amount := range reward.Foes {
			if !patrols[target] || amount <= 0 {
				return fmt.Errorf("invalid or repeated combat credit for %s", target)
			}
			delete(patrols, target)
			total += amount
		}
		if total > q.XP/2 {
			return fmt.Errorf("excessive combat credit for %s", id)
		}
		reward.job = q
		f.rules.RoadXP[id] = reward
	}
	return nil
}

func (f *fieldSession) roadCredit(id string) int {
	r := f.rules.RoadXP[id]
	if r.job == nil || r.Bonus {
		return 0
	}
	paid := 0
	for target := range r.Foes {
		paid += f.Marks[roadPaid+target]
	}
	return paid
}

func (f *fieldSession) payRoadXP(target string) {
	if len(f.rules.Levels) < 20 || f.Marks[roadPaid+target] != 0 {
		return
	}
	for id, r := range f.rules.RoadXP {
		amount := r.Foes[target]
		q := r.job
		if amount == 0 || q == nil || f.Marks["accepted:"+id] == 0 || f.done(id) || f.progress(*q) >= q.Goal || f.questXP(q.Level, q.XP) != q.XP {
			continue
		}
		if fullThrough := q.Level + 5; !r.Bonus && fullThrough < len(f.rules.Levels) && f.Progress.XP+f.XPCredit+amount >= f.rules.Levels[fullThrough] {
			return
		}
		f.Marks[roadPaid+target] = amount
		f.awardXP(amount)
		if r.Bonus {
			f.Progress.Message += fmt.Sprintf(" • First victory +%d XP", amount)
		} else {
			f.Progress.Message += fmt.Sprintf(" • +%d quest XP • %d XP left at turn-in", amount, q.XP-f.roadCredit(id))
		}
		return
	}
}

func (f *fieldSession) previewRoadXP(book []questDef) {
	if len(f.rules.Levels) < 20 {
		return
	}
	for i := range book {
		q := &book[i]
		r := f.rules.RoadXP[q.ID]
		if r.job == nil || f.done(q.ID) {
			continue
		}
		if r.Bonus {
			for target, amount := range r.Foes {
				if f.Marks[roadPaid+target] == 0 {
					q.Benefit = fmt.Sprintf("First victory adds %d XP. ", amount) + q.Benefit
				}
			}
		} else if paid := f.roadCredit(q.ID); paid > 0 {
			q.combatPaid = paid
			q.XP -= paid
			q.Benefit = fmt.Sprintf("%d XP earned in combat. %d XP at turn-in. ", paid, f.remainingQuestXP(*q)) + q.Benefit
		}
	}
}

func (f *fieldSession) remainingQuestXP(q questDef) int {
	return max(0, f.questXP(q.Level, q.XP+q.combatPaid)-q.combatPaid)
}

func (f *fieldSession) payQuestBalance(q questDef) (int, string) {
	if q.combatPaid == 0 {
		return f.awardQuestXP(q.Level, q.XP)
	}
	n := f.remainingQuestXP(q)
	training := f.questTrainingFor(n, q.Level, q.XP)
	f.distributeXP(n, q.XP, q.Level, false)
	return n, training
}
