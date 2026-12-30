package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func pilotCoilRelay(p *pilgrimage, q questDef, tag string) {
	c := p.campaign
	f := c.f
	d := &f.secondToll.coal.Sounding.Relay
	start, combat, xp, fights, iron := f.Elapsed, c.combat, f.Progress.XP, c.encounters, f.count(d.Item)
	for range 5 {
		n := f.Marks[relayProgress]
		if n == relaySafe {
			break
		}
		s, ok := f.coilRelayStop()
		if !ok {
			c.fail("lost relay")
		}
		coalGuide(p, q, s.Site, true)
		c.visit(s.Site)
		if c.v.Council == nil || f.Marks[relayGuard] != 0 {
			c.fail("relay guard remained at " + s.Site)
		}
		s, _ = f.coilRelayStop()
		if dir := os.Getenv("KITHLANDS_RELAY_SAVES"); dir != "" {
			path := filepath.Join(dir, fmt.Sprintf("%s-%d-%d.json", tag, f.Progress.Size, n))
			if err := f.writeSave(path, os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
		k := s.Correct
		if n == relayBrace && (f.Progress.Size == 1 || !strings.HasSuffix(c.v.Council.Replies[0].ID, ":relay:2:0")) {
			k = 1
		}
		rest := fmt.Sprintf(":relay:rest:%d", n)
		if !p.skipBunks && (n == relayVent || n == relayBrace && k == 0) && slices.ContainsFunc(c.v.Council.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, rest) }) {
			replyPier(c, s.Site, rest)
			coalGuide(p, q, d.Rest.Site, true)
			p.bunk(d.Rest.Site)
			coalGuide(p, q, s.Site, true)
			c.visit(s.Site)
		}
		replyPier(c, s.Site, fmt.Sprintf(":relay:%d:%d", n, k))
		if f.Marks[relayProgress] == n || f.progress(q) != 2 {
			c.fail("stuck relay")
		}
	}
	if f.Marks[relayProgress] != relaySafe || c.encounters-fights < 2 || f.Progress.XP != xp || f.Marks[relayGround] == 1 && iron-f.count(d.Item) != 1 || f.Marks[relayGround] == 2 && iron != f.count(d.Item) {
		c.fail("relay skipped, charged twice or paid XP")
	}
	c.t.Logf("relay Leni=%d ground=%d elapsed %.1fs combat %.1fs encounters %d XP %d iron %d", f.Marks[leatBell], f.Marks[relayGround], f.Elapsed-start, float64(c.combat-combat)*fieldPulse.Seconds(), c.encounters-fights, f.Progress.XP-xp, iron-f.count(d.Item))
}

func TestRelayMigration(t *testing.T) {
	dir := trialBandDir(t)
	for _, bell := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(bell), func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if bell == 2 {
				f.unlock("rook")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[17] - f.Progress.XP)
			f.rest(&f.Progress)
			for _, id := range []string{diveFinal, "coal_brake", "coal_water", "coal_lift", "coal_pitch"} {
				f.questItem("done:"+id, 1)
			}
			f.questItem("accepted:"+coilQuest, 1)
			if bell > 0 {
				f.Marks[leatStep], f.Marks[leatBell] = leatClear, bell
			}
			j := &f.secondToll.coal.Sounding.Jobs[1]
			q := j.Quest
			f.questItem(q.Event, 1)
			reopen := func() {
				t.Helper()
				path := filepath.Join(t.TempDir(), "relay.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				f, err = testGame(t).newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				j = &f.secondToll.coal.Sounding.Jobs[1]
			}
			s := f.sowStep(j, 1)
			f.warp(f.place(s.Site).point)
			f.emberSowReply(s.Site, "1:1")
			reopen()
			if f.progress(q) != 2 {
				t.Fatal("lost wire")
			}
			if bell == 0 {
				s = f.sowStep(j, 2)
				if s.Site != j.Steps[2].Site || f.Marks[relayProgress] != 0 {
					t.Fatal("legacy intrusion")
				}
				f.warp(f.place(s.Site).point)
				f.emberSowReply(s.Site, "2:1")
				if f.progress(q) != 3 || f.Marks[coilTrail] != 2 {
					t.Fatal("old wire unplayable")
				}
				return
			}
			if f.Marks[relayGuard] != bell || f.Marks[relayProgress] != relayCall {
				t.Fatal("lost relay progress")
			}
			s = f.sowStep(j, 2)
			f.warp(f.place(s.Site).point)
			f.emberSowReply(s.Site, "2:1")
			if f.progress(q) != 2 || f.Marks[coilTrail] != 0 {
				t.Fatal("stale trail advanced")
			}
			delete(f.Marks, relayGuard)
			f.prepareSow()
			f.emberSowReply(s.Site, fmt.Sprintf("relay:1:%d", 1-s.Correct))
			if f.Marks[relayError] != relayCall || f.Marks[relayProgress] != relayCall {
				t.Fatal("wrong call accepted")
			}
			f.emberSowReply(s.Site, fmt.Sprintf("relay:1:%d", s.Correct))
			s = f.sowStep(j, 2)
			f.warp(f.place(s.Site).point)
			f.emberSowReply(s.Site, "relay:2:0")
			if f.Marks[relayProgress] != relayBrace {
				t.Fatal("iron bypass")
			}
			if bell == 2 {
				f.Progress.HP[0] = 10
				f.emberSowReply(s.Site, "relay:rest:4")
				if f.Marks[relayRest] != 0 {
					t.Fatal("accepted stale rest")
				}
				f.emberSowReply(s.Site, "relay:rest:2")
				next := 1
				pulse(f, fieldCommand{Leader: &next})
				reopen()
				if f.Leader != next || !f.relayWounded() || f.Marks[relayRest] != relayBrace || f.Pinned != coilQuest {
					t.Fatal("lost wounded member on handoff")
				}
				if !slices.ContainsFunc(f.sowBook(nil), func(row questDef) bool {
					return row.ID == coilQuest && row.To == f.secondToll.coal.Sounding.Relay.Rest.Site
				}) {
					t.Fatal("lost bunk directions")
				}
			}
			f.give("iron", 2)
			f.emberSowReply(s.Site, "relay:2:0")
			f.emberSowReply(s.Site, "relay:2:0")
			reopen()
			if f.Marks[relayRest] != 0 || f.count("iron") != 1 || f.Marks[relayGuard] != bell+2 || f.Marks[relayProgress] != relayEast {
				t.Fatal("lost eastern defense or double charge")
			}
		})
	}
}
