package main

import (
	"fmt"
	"io"
	"strings"
	"time"
)

type playTotals struct {
	wins, paid, items, gear int
	recovering              bool
}

func (f *fieldSession) playTotals() playTotals {
	totals := playTotals{wins: f.Progress.Wins, paid: len(f.PaidQuests), gear: len(f.Equipment), recovering: f.supply.Cast != ""}
	for _, n := range f.Goods {
		totals.items += n
	}
	return totals
}

type playBand struct {
	hero, role, quest string
	profiles          [3]string
	plans             [3]int
	class             string
	party, level      int
}

type playFirsts struct {
	combat, kill, handin, supply, wipe bool
}

type playClock struct {
	first                                       playFirsts
	elapsed                                     time.Duration
	fallen                                      bool
	out                                         io.Writer
	mode                                        string
	band                                        playBand
	selection                                   [3]string
	last                                        playTotals
	alive                                       [3]string
	downs, kills, fights, quests, spent, income int
	previous, until                             time.Time
	position                                    point
	fighting                                    bool
	active, combat, travel, recovery            time.Duration
	xp, gold, earned, netGold                   int
}

func newPlayClock(out io.Writer, mode string) *playClock {
	if mode != "manual" && mode != "scripted" {
		return nil
	}
	return &playClock{out: out, mode: mode}
}

func (p *playClock) flush() {
	if p.active > 0 || p.earned != 0 || p.quests+p.kills+p.downs+p.fights+p.spent+p.income > 0 {
		fmt.Fprintf(p.out, "play mode=%s class=%q level=%d party=%d active_ms=%d combat_ms=%d travel_ms=%d xp_delta=%d gold_delta=%d recovery_ms=%d\n", p.mode, p.band.class, p.band.level, p.band.party, p.active.Milliseconds(), p.combat.Milliseconds(), p.travel.Milliseconds(), p.earned, p.netGold, p.recovery.Milliseconds())
		fmt.Fprintf(p.out, "outcome mode=%s hero=%q role=%q quest=%q profiles=%q plans=%v starts=%d kills=%d downs=%d handins=%d spent=%d income=%d\n", p.mode, p.band.hero, p.band.role, p.band.quest, p.band.profiles, p.band.plans, p.fights, p.kills, p.downs, p.quests, p.spent, p.income)
	}
	p.active, p.combat, p.travel, p.recovery = 0, 0, 0, 0
	p.earned, p.netGold = 0, 0
	p.downs, p.kills, p.fights, p.quests, p.spent, p.income = 0, 0, 0, 0, 0, 0
}

func (p *playClock) resetJourney() {
	p.pause()
	p.elapsed = 0
	p.first = playFirsts{}
}

func (p *playClock) milestone(seen *bool, name string, band playBand) {
	if *seen {
		return
	}
	*seen = true
	fmt.Fprintf(p.out, "milestone mode=%s event=%s elapsed_ms=%d level=%d party=%d\n", p.mode, name, p.elapsed.Milliseconds(), band.level, band.party)
}

func (p *playClock) pause() {
	if p == nil {
		return
	}
	p.flush()
	p.previous, p.until = time.Time{}, time.Time{}
	p.selection = [3]string{}
}

func (c fieldCommand) intentional() bool {
	return c.DX != 0 || c.DZ != 0 || c.Go || c.Action != "" || c.Target != "" || c.Leader != nil || c.Order != nil || c.Formation != "" || c.TalkPlace != "" || c.InspectLoot != ""
}

func (p *playClock) observe(now time.Time, cmd fieldCommand, frame *fieldFrame, class string, totals playTotals) {
	if cmd.Init || cmd.ResumeMenu || cmd.ResumeDrill || frame.Leader < 0 || frame.Leader >= len(frame.Party) {
		p.pause()
		return
	}
	leader := frame.Party[frame.Leader]
	band := playBand{class: class, party: len(frame.Party), level: frame.Level, hero: leader.HeroID, role: leader.Role, quest: frame.Pinned}
	var alive [3]string
	for i, member := range frame.Party {
		if i >= len(alive) {
			break
		}
		band.profiles[i] = member.Tactic.Active
		band.plans[i] = member.Tactic.Mode
		if member.HP > 0 {
			alive[i] = member.HeroID
		}
	}
	at := leader.point
	dt := now.Sub(p.previous)
	if dt <= 0 || dt > 2*time.Second {
		p.pause()
	}
	selection := [3]string{cmd.ReadStory, cmd.Fitting, cmd.Roadmap}
	input := cmd.intentional() || selection != p.selection && selection != [3]string{}
	p.selection = selection
	moved := at.dist(p.position)
	travel := moved > .001 && moved <= dt.Seconds()*20
	end := p.until
	recovering := p.last.recovering && !p.previous.IsZero()
	if !p.fighting && !travel && !recovering {
		end = end.Add(-27 * time.Second)
	}
	if end.After(p.previous) {
		duration := min(dt, end.Sub(p.previous))
		p.active += duration
		p.elapsed += duration
		if p.fighting {
			p.combat += duration
		} else if recovering {
			p.recovery += duration
		} else if travel {
			p.travel += duration
		}
	}
	purchased := false
	fallen := frame.Afterlife != nil && frame.Afterlife.Stage == "fallen"
	if !p.previous.IsZero() && (end.After(p.previous) || input) {
		if totals.paid > p.last.paid {
			p.milestone(&p.first.handin, "handin", band)
		}
		if totals.wins > p.last.wins {
			p.milestone(&p.first.kill, "kill", band)
		}
		if !p.last.recovering && totals.recovering {
			p.milestone(&p.first.supply, "supply", band)
		}
		if !p.fallen && fallen {
			p.milestone(&p.first.wipe, "wipe", band)
		}
		if !p.fighting && frame.Combat {
			p.milestone(&p.first.combat, "combat", band)
			p.fights++
		}
		for i, m := range frame.Party {
			if i < len(p.alive) && m.HP == 0 && m.HeroID != "" && p.alive[i] == m.HeroID {
				p.downs++
			}
		}
		p.kills += max(0, totals.wins-p.last.wins)
		p.quests += max(0, totals.paid-p.last.paid)
		p.earned += frame.XP - p.xp
		p.netGold += frame.Gold - p.gold
		p.spent += max(0, p.gold-frame.Gold)
		p.income += max(0, frame.Gold-p.gold)
		if totals.gear != p.last.gear || totals.items != p.last.items {
			source, _, _ := strings.Cut(cmd.Action, ":")
			switch source {
			case "buy", "sell", "loot", "make", "trade", "quest", "gather", "vault", "mail", "consume":
			default:
				source = "other"
			}
			if totals.paid > p.last.paid {
				source = "quest"
			} else if frame.Gold < p.gold && (totals.items > p.last.items || totals.gear > p.last.gear) {
				action := cmd.Action
				if source == "buy" || strings.HasPrefix(action, "reply:roost:buy:") || strings.HasPrefix(action, "reply:toll:toll_pier_") && (strings.Contains(action, ":buy:") || strings.HasSuffix(action, ":buy")) {
					source, purchased = "buy", true
				}
			}
			fmt.Fprintf(p.out, "inventory mode=%s level=%d source=%s items_delta=%d gear_delta=%d\n", p.mode, frame.Level, source, totals.items-p.last.items, totals.gear-p.last.gear)
		}
	}
	p.last, p.alive, p.fallen = totals, alive, fallen
	if purchased || p.band != band || p.active >= 30*time.Second || !end.After(now) {
		p.flush()
	}
	if input {
		p.until = now.Add(30 * time.Second)
	}
	p.previous, p.position, p.fighting, p.band = now, at, frame.Combat, band
	p.xp, p.gold = frame.XP, frame.Gold
}
