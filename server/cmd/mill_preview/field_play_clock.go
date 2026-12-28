package main

import (
	"fmt"
	"io"
	"time"
)

type playBand struct {
	class        string
	party, level int
}

type playClock struct {
	out                       io.Writer
	mode                      string
	band                      playBand
	previous, until           time.Time
	position                  point
	fighting                  bool
	active, combat, travel    time.Duration
	xp, gold, earned, netGold int
}

func newPlayClock(out io.Writer, mode string) *playClock {
	if mode != "manual" && mode != "scripted" {
		return nil
	}
	return &playClock{out: out, mode: mode}
}

func (p *playClock) flush() {
	if p.active > 0 {
		fmt.Fprintf(p.out, "play mode=%s class=%q level=%d party=%d active_ms=%d combat_ms=%d travel_ms=%d xp_delta=%d gold_delta=%d\n", p.mode, p.band.class, p.band.level, p.band.party, p.active.Milliseconds(), p.combat.Milliseconds(), p.travel.Milliseconds(), p.earned, p.netGold)
	}
	p.active, p.combat, p.travel = 0, 0, 0
	p.earned, p.netGold = 0, 0
}

func (p *playClock) pause() {
	if p == nil {
		return
	}
	p.flush()
	p.previous, p.until = time.Time{}, time.Time{}
}

func (c fieldCommand) intentional() bool {
	return c.DX != 0 || c.DZ != 0 || c.Go || c.Action != "" || c.Target != "" || c.Leader != nil || c.Order != nil || c.Formation != "" || c.TalkPlace != "" || c.InspectLoot != "" || c.ReadStory != "" || c.Fitting != "" || c.Roadmap != ""
}

func (p *playClock) observe(now time.Time, cmd fieldCommand, frame *fieldFrame, class string) {
	if cmd.Init || cmd.ResumeMenu || cmd.ResumeDrill || frame.Leader < 0 || frame.Leader >= len(frame.Party) {
		p.pause()
		return
	}
	band := playBand{class, len(frame.Party), frame.Level}
	at := frame.Party[frame.Leader].point
	dt := now.Sub(p.previous)
	if dt <= 0 || dt > 2*time.Second {
		p.pause()
	}
	moved := at.dist(p.position)
	travel := moved > .001 && moved <= dt.Seconds()*20
	end := p.until
	if !p.fighting && !travel {
		end = end.Add(-27 * time.Second)
	}
	if end.After(p.previous) {
		duration := min(dt, end.Sub(p.previous))
		p.active += duration
		if p.fighting {
			p.combat += duration
		} else if travel {
			p.travel += duration
		}
		if !now.After(end) {
			p.earned += frame.XP - p.xp
			p.netGold += frame.Gold - p.gold
		}
	}
	if p.band != band || p.active >= 30*time.Second || !end.After(now) {
		p.flush()
	}
	if cmd.intentional() {
		p.until = now.Add(30 * time.Second)
	}
	p.previous, p.position, p.fighting, p.band = now, at, frame.Combat, band
	p.xp, p.gold = frame.XP, frame.Gold
}
