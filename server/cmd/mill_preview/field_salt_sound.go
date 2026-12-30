package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	soundPrefix = "toll_pier_sound_"
	soundMoth   = "sound_moth"
	soundTax    = "sound_pirate"
	soundRig    = "sound:rig"
	soundBait   = "sound:jar"
)

type saltSound struct {
	Rendezvous                              soundRendezvous
	Port                                    portHand
	Bearing                                 pilotBearing
	Cove                                    coveTow
	Flight                                  soundFlight
	Press                                   pressWatch
	Jobs                                    []soundJob
	Slot, Bait, Prize, Watch, Hunt, Deflect string
	Provisions, Gear                        []string
	Phases                                  []fieldPhase
	Slow, Respawn                           float64
	slowed, grounded                        []fieldPhase
}

type soundJob struct {
	riverJob
	Safe riverStep
}

func (f *fieldSession) initSaltSound(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_sound.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.sound
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 4 || len(d.Phases) != 2 || len(d.Gear) != 2 || len(d.Provisions) != 2 || d.Slow <= 0 || d.Respawn <= 0 || d.Deflect == "" || d.Jobs[1].Safe.Site == "" || d.Hunt == "" || d.Watch == "" || d.Slot == "" {
		return fmt.Errorf("incomplete Sound")
	}
	d.slowed, d.grounded = slices.Clone(d.Phases), slices.Clone(d.Phases)
	for i, p := range d.Phases {
		if p.Name == "" || p.Release == "" || p.Frequency < 1 || p.Windup <= 0 || p.Interval <= 0 || p.Radius <= 0 || p.Impact <= 0 || p.Levy.Warning == "" || p.Levy.Aim != [2]string{"mana", "self"}[i] {
			return fmt.Errorf("invalid Sound phase %d", i)
		}
		d.slowed[i].Windup += d.Slow
	}
	d.grounded[0].Levy.Aim = "threat"
	d.grounded[0].Levy.Warning = d.Deflect
	prev := ""
	for i, id := range []string{"salt_gate", "salt_moth", "salt_cove", "salt_tax"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if len(j.Steps) != 2 || q.ID != id || q.Level != [4]int{12, 13, 13, 14}[i] || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 0 {
			return fmt.Errorf("invalid pilot job %s", id)
		}
		q.After, q.Goal, q.Event = prev, 2, "sound:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	d.Press.Quest.After, d.Press.Quest.Goal, d.Press.Quest.Event = "salt_cove", 3, "sound:press"
	d.Port.Quest.After, d.Port.Quest.Event, d.Port.Quest.Goal = d.Press.Quest.ID, "sound:"+portQuest, len(d.Port.Steps)
	return f.mergeRealms(realmLayer{"saltsound", b})
}

func (f *fieldSession) checkSaltSound() error {
	d := &f.secondToll.sound
	r := d.Rendezvous
	if len(r.Solo) == 0 || slices.Contains([]string{r.Wait, r.Ren, r.Maud, r.Rest, r.Return}, "") || strings.Count(r.Wait, "%d") != 1 || strings.Count(r.Rest, "%s") != 2 || strings.Count(r.Rest, "%.0f") != 1 {
		return fmt.Errorf("incomplete night pilot directions")
	}
	for _, id := range []string{d.Bait, d.Prize, d.Provisions[0], d.Provisions[1]} {
		if f.material(id).ID == "" {
			return fmt.Errorf("unknown pilot supplies %s", id)
		}
	}
	for i, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing night pilot")
		}
		steps := j.Steps
		if i == 1 {
			steps = append(slices.Clip(steps), j.Safe)
		}
		for _, s := range steps {
			if !strings.HasPrefix(s.Site, soundPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 2 {
				return fmt.Errorf("invalid pilot station %s", s.Site)
			}
		}
	}
	for i, id := range []string{soundMoth, soundTax} {
		q := d.Jobs[1+2*i].Quest
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id && p.Level == q.Level }) {
			return fmt.Errorf("missing Sound patrol %s", id)
		}
	}
	q := d.Jobs[3].Quest
	if q.Quality <= 0 || q.Keepsake == nil || q.Keepsake.Name == "" || f.economy.Drops.QuestSlots[q.ID] != "" && f.economy.Drops.QuestSlots[q.ID] != d.Slot {
		return fmt.Errorf("invalid pilot ring")
	}
	f.economy.Drops.QuestSlots[q.ID] = d.Slot
	if err := f.checkBearing(); err != nil {
		return err
	}
	if err := f.checkMothFlight(); err != nil {
		return err
	}
	if err := f.checkCove(); err != nil {
		return err
	}
	if err := f.checkPress(); err != nil {
		return err
	}
	return f.checkPortHand()
}

func (f *fieldSession) soundStep(i, n int) riverStep {
	d := &f.secondToll.sound
	j := d.Jobs[i]
	if i == 0 && n == 1 && f.Marks[bearingStage] > 0 {
		return f.bearingStep()
	}
	if i == 1 && n == 1 && f.Marks[soundBait] > 0 {
		if f.Marks[mothFlight] > 0 {
			return f.mothStep()
		}
		return j.Safe
	}
	if i == 2 && n == 1 && f.Marks[coveStage] > 0 {
		return f.coveStep()
	}
	s := j.Steps[n]
	if i == 3 {
		if n == 1 {
			s.Task = d.Hunt
		}
		if k := f.parcelReady(); k > 0 && k <= len(f.secondToll.works.Parcel.Armed) {
			s.Line += " " + f.secondToll.works.Parcel.Armed[k-1]
		}
		if k := f.Marks[soundRig]; k > 0 && k <= len(d.Gear) {
			s.Line = d.Gear[k-1] + " · " + s.Line
		}
	}
	return s
}

func (f *fieldSession) soundBook(book []questDef) []questDef {
	for i, j := range f.secondToll.sound.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		n := f.progress(q)
		if f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			s := f.soundStep(i, n)
			q.To, q.Objective = s.Site, s.Task
		}
		if i == 0 {
			f.describeBearing(&q)
		} else if i == 1 {
			f.describeMoth(&q)
			if !f.done(q.ID) && n >= q.Goal && !f.done(underJob) && !f.done("salt_cove") {
				q.ReadyLine += " " + f.secondToll.works.undertow.Fork + f.intakePacking()
			}
		} else if i == 2 {
			f.describeCove(&q)
			if !f.done(underJob) && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
				q.Benefit += " " + f.secondToll.works.undertow.Fork
			}
		}
		book = append(book, q)
	}
	return f.portBook(f.pressBook(book))
}

func (f *fieldSession) currentSound() (int, int) {
	for i, j := range f.secondToll.sound.Jobs {
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal {
			return i, n
		}
		break
	}
	return -1, 0
}

func (f *fieldSession) soundCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	return f.relayCard(site, c, add, f.ordinarySoundCard(site, c, add))
}
func (f *fieldSession) ordinarySoundCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	if f.pressCard(site, c, add) {
		return c
	}
	d := &f.secondToll.sound
	i, n := f.currentSound()
	if i < 0 {
		j := d.Jobs[3]
		if f.done(j.Quest.ID) && site.ID == j.Steps[0].Site {
			c.Quest, c.Question, c.Clue = j.Quest.Name, site.Name, d.Watch
			add("watch", j.Steps[1].Choices[0])
			return c
		}
		return nil
	}
	if i == 0 && n == 1 && f.Marks[bearingStage] > 0 {
		return f.bearingCard(site, c, add)
	}
	if i == 1 && n == 1 && f.Marks[mothFlight] > 0 {
		return f.mothCard(site, c, add)
	}
	if i == 2 && n == 1 && f.Marks[coveStage] > 0 {
		return f.coveCard(site, c, add)
	}
	j := d.Jobs[i]
	s := f.soundStep(i, n)
	if s.Site != site.ID {
		if i != 1 || n != 1 || f.Marks[soundBait] > 0 || site.ID != j.Steps[0].Site {
			return nil
		}
		s = j.Steps[0]
		s.Choices = s.Choices[:1]
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if i == 1 && n == 0 && f.Progress.HP[f.Leader]*2 < f.member(f.Progress, f.Leader).MaxHP {
		c.Clue = d.Flight.Hurt
	}
	if f.Marks["retry:"+s.Site] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	signal := i == 2 && n == 0 && f.coveSignalAvailable()
	if signal && f.Marks[coveSignal] == signalReview {
		r := d.Cove.Signal
		c.Question, c.Clue = r.Question, r.Cost
		add("signal:confirm", r.Confirm)
		add("signal:back", r.Back)
		return c
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, k), label)
	}
	if signal {
		if f.done(relayQuest) && f.Marks[relayCrew] == 1 {
			c.Clue += " " + f.secondToll.house.stores.Relay.Light
		}
		add("signal:review", d.Cove.Signal.Offer)
	}
	return c
}

func (f *fieldSession) soundReply(site, verb string) {
	f.detourHost = ""
	if strings.HasPrefix(verb, "relay:") {
		f.relayReply(site, verb)
		return
	}
	if strings.HasPrefix(verb, "press:") {
		f.pressReply(site, verb)
		return
	}
	i, n := f.currentSound()
	if i < 0 {
		return
	}
	d := &f.secondToll.sound
	j := d.Jobs[i]
	if i == 0 && n == 1 && f.Marks[bearingStage] > 0 {
		f.bearingReply(site, verb)
		return
	}
	if i == 1 && n == 1 && f.Marks[mothFlight] > 0 {
		f.mothReply(site, verb)
		return
	}
	if i == 2 && n == 1 && f.Marks[coveStage] > 0 {
		f.coveReply(site, verb)
		return
	}
	if i == 2 && n == 0 && strings.HasPrefix(verb, "signal:") {
		f.coveSignalReply(site, verb)
		return
	}
	q := j.Quest
	s := f.soundStep(i, n)
	k := 0
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch {
	case i == 1 && site == j.Steps[0].Site:
		if k == 0 {
			f.questItem(soundBait, 1)
		}
		if n == 1 {
			f.Progress.Message = j.Safe.Task
			return
		}
	case i == 1 && n == 1 && f.Marks[soundBait] == 0 || i == 3 && n == 1:
		f.Progress.Message = s.Task
		return
	case i == 2 && n == 1:
		f.questItem(soundRig, k+1)
	case s.Correct != k:
		f.questItem("retry:"+s.Site, 1)
		f.Progress.Message = s.Retry
		return
	case i == 0 && n == 0:
		f.questItem(bearingStage, 1)
		f.questItem(bearingLane, f.shoalIndex(diveBranch)+1)
	case i == 1 && n == 1:
		f.questItem(mothFlight, 1)
		f.Progress.Message = d.Flight.Shades[0].Hint
		return
	case i == 2 && n == 0:
		delete(f.Marks, coveSignal)
		f.questItem(coveStage, 1)
		for _, id := range d.Provisions {
			f.give(id, 1)
		}
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n == 0 {
		f.Progress.Message = f.soundStep(i, 1).Task
	}
}

func (f *fieldSession) soundSpec(e fieldEnemy, s *foeSpec) {
	switch e.ID {
	case pressHound:
		if e.Cast == f.secondToll.sound.Press.Charge.Name {
			return
		}
		s.Phases = f.secondToll.sound.Press.Hound
		return
	case pressScribe:
		s.Phases = f.secondToll.sound.Press.Scribe
		return
	case soundTax:
	default:
		return
	}
	d := &f.secondToll.sound
	rig := f.Marks[soundRig]
	if f.Marks[mothPerch] == 2 && rig >= 0 && rig < len(d.Flight.warnings) {
		s.Phases = d.Flight.warnings[rig]
		return
	}
	switch rig {
	case 1:
		s.Phases = d.slowed
	case 2:
		s.Phases = d.grounded
	default:
		s.Phases = d.Phases
	}
}

func (f *fieldSession) soundDrop(e *foeState, p *lootPile) {
	d := &f.secondToll.sound
	i := 1
	switch e.ID {
	case coveRaider:
		if f.Marks[coveSignal] == signalFighting {
			f.Marks[coveSignal] = signalSafe
			f.dirty = true
		}
		return
	case pressScribe:
		delete(f.Marks, inkWash)
		return
	case soundTax:
		i = 3
		e.Respawn = d.Respawn
		p.Items = append(p.Items, f.lootMaterial(d.Prize, 1))
	case soundMoth:
		p.Items = append(p.Items, f.lootMaterial(d.Bait, 1))
	default:
		return
	}
	if job, n := f.currentSound(); job == i && n == 1 && (i == 3 || f.Marks[soundBait] == 0) {
		f.questItem(d.Jobs[i].Quest.Event, 1)
	}
}
