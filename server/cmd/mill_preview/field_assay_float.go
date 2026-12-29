package main

import (
	"fmt"
	"math/bits"
	"slices"
)

const (
	tavShell = "assay:shell"
	tavRetry = "assay:trim"
	tavReady = "assay:float"
)

type tavFloat struct {
	Goal, Title, Name, Lead, Wait, Start, Test, Again string
	Pick, Make, Carry, Thanks                         string
	Forecast, Ready, Used, Correct                    string
	Tune, Trim, Retry, Lessons, Effects               [2]string
}

func (d tavFloat) valid() bool {
	for i := range 2 {
		if d.Tune[i] == "" || d.Trim[i] == "" || d.Retry[i] == "" || d.Lessons[i] == "" || d.Effects[i] == "" {
			return false
		}
	}
	return !slices.Contains([]string{d.Goal, d.Title, d.Name, d.Lead, d.Wait, d.Start, d.Test, d.Again, d.Pick, d.Make, d.Carry, d.Thanks, d.Forecast, d.Ready, d.Used, d.Correct}, "")
}

func (f *fieldSession) tavPlan() int {
	v := f.Marks["settled:"+f.assay.Home]
	switch v {
	case offerAid, standWatch:
		return v
	}
	return 0
}

func (f *fieldSession) tavLead() string {
	d := &f.assay
	if f.tavPlan() == 0 {
		return d.Float.Wait
	}
	if n := f.Marks[tavShell]; n > 0 && n <= len(d.Tags) {
		return fmt.Sprintf(d.Float.Carry, d.Tags[n-1])
	}
	return d.Float.Lead
}

func (f *fieldSession) tavPrompt(s fieldSite) string {
	d := &f.assay
	if s.Kind != "assay" || !f.done("assay_tin") || f.errandID() != d.Home || f.tavPlan() == 0 {
		return ""
	}
	switch s.ID {
	case d.Seal.Site:
		if f.Marks[tavReady] != 0 {
			return d.Float.Again
		}
		if f.Marks[tavShell] == 0 {
			return d.Float.Start
		}
	case d.Basin.Site:
		if f.Marks[tavShell] != 0 && f.Marks[tavReady] == 0 {
			return d.Float.Test
		}
	}
	return ""
}

func (f *fieldSession) tavCard() *councilCard {
	site := f.place(f.detourHost)
	if f.tavPrompt(site) == "" || f.inBattle() || !f.near(site) {
		return nil
	}
	d := &f.assay.Float
	v := f.tavPlan()
	c := &councilCard{Name: d.Name, HeroID: f.assay.Home, Quest: d.Title, Replies: []answer{}}
	n := f.Marks[tavShell]
	add := func(i int, label string) {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("assay:tav:%d:%d:%d:%d", v, n, f.Marks[tavRetry], i), Label: label})
	}
	if f.Marks[tavReady] != 0 {
		c.Clue, c.Question = d.Thanks, d.Effects[v-1]
	} else if n == 0 {
		c.Clue, c.Question = d.Pick, d.Lessons[v-1]
		mask := f.hollowOfferings()
		for i, tag := range f.assay.Tags {
			if mask&(1<<i) != 0 {
				add(i, fmt.Sprintf(d.Make, tag))
			}
		}
	} else if n <= len(f.assay.Tags) && n > 0 {
		k := f.tavTrim()
		c.Clue, c.Question = fmt.Sprintf(d.Tune[k], f.assay.Tags[n-1]), d.Goal
		if f.Marks[tavRetry] > 0 {
			c.Clue += " " + d.Retry[k]
		}
		for i, choice := range d.Trim {
			add(i, choice)
		}
	}
	return c
}

func (f *fieldSession) tavTrim() int {
	first := bits.TrailingZeros(uint(f.hollowOfferings()))
	if f.Marks[tavShell] == first+1 {
		return 0
	}
	return 1
}

func (f *fieldSession) tavReply(action string) {
	c := f.tavCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(r answer) bool { return "reply:"+r.ID == action })
	if i < 0 {
		return
	}
	if f.Marks[tavShell] == 0 {
		mask := uint(f.hollowOfferings())
		if i == 1 {
			mask &= mask - 1
		}
		f.questItem(tavShell, bits.TrailingZeros(mask)+1)
		f.Progress.Message = f.tavLead()
	} else {
		if i != f.tavTrim() {
			f.questItem(tavRetry, 1)
			f.Progress.Message = f.assay.Float.Retry[f.tavTrim()]
			return
		}
		delete(f.Marks, tavRetry)
		f.questItem(tavReady, f.tavPlan())
		f.Progress.Message = f.assay.Float.Effects[f.tavPlan()-1]
	}
	f.detourHost = ""
}

func (f *fieldSession) floatEquipped(plan int) bool {
	return f.Marks[tavReady] == plan && f.tavPlan() == plan && f.done("assay_tin")
}

func (f *fieldSession) adjustWick(r *lineRun) bool {
	if r.WickUsed || !f.floatEquipped(standWatch) || r.Tension != 2 && r.Tension != 6 {
		return false
	}
	r.Tension = min(5, max(3, r.Tension))
	r.WickUsed = true
	return true
}

func (f *fieldSession) tavGuide(r lineRun, w shoalRule, c *farmPlay) {
	d := &f.assay.Float
	if f.floatEquipped(offerAid) && r.Step+1 < len(w.Pulls) {
		c.Detail = fmt.Sprintf(d.Forecast, w.Pulls[(r.Step+r.Offset+1)%len(w.Pulls)]) + " · " + c.Detail
	}
	if !f.floatEquipped(standWatch) {
		return
	}
	if r.WickUsed {
		c.Detail = d.Used + " · " + c.Detail
		return
	}
	c.Detail = d.Ready + " · " + c.Detail
	for i, label := range []*string{&c.First, &c.Second} {
		attempt := r
		attempt.Tension += c.Pull + 2 - 4*i
		if f.adjustWick(&attempt) {
			*label += fmt.Sprintf(" → %d", attempt.Tension)
		}
	}
}
