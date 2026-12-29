package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecondWick(t *testing.T) {
	f := utilityPilot(t, "alden", "oath", -1).f
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.house
	j := d.Jobs[2]
	q := j.Quest
	f.questItem("done:"+q.After, 1)
	f.questItem("accepted:"+q.ID, 1)
	lamp, fork, pyre := j.Steps[0].Site, j.Steps[1].Site, j.Steps[2].Site
	f.houseReply(lamp, "0:1")
	f.warp(f.place(fork).point)
	use(t, f, fork)
	if card := f.tollCard(); card == nil || len(card.Replies) != 2 || card.Clue != j.Steps[1].Line {
		t.Fatal("untrained route changed", card)
	}
	const action = "wick:pilgrim_rail_alden"
	f.houseReply(fork, action)
	if f.progress(q) != 1 || f.Marks[houseWick] != 0 {
		t.Fatal("unearned wick")
	}
	f.questItem("done:pilgrim_rail_alden", 1)
	f.Elapsed += float64(d.Fuel - 5)
	f.houseReply(fork, action)
	if f.houseRemaining() != 5 || f.Marks[houseWick] != wickShared {
		t.Fatal("late split extended timer")
	}
	f = reloadOrders(t, f)
	f.Elapsed += 6
	f.houseReply(pyre, "2:1")
	if f.supperReady(pyre) || f.progress(q) != 2 {
		t.Fatal("expired wick paid")
	}
	f.houseReply(lamp, "2:1")
	if f.Marks[houseWick] != 0 || f.houseRemaining() != d.Fuel {
		t.Fatal("new coal kept the split")
	}
	f.houseReply(fork, "1:0")
	f.houseReply(fork, action)
	f.houseReply(pyre, "2:1")
	if f.supperReady(pyre) || f.progress(q) != q.Goal {
		t.Fatal("late choice changed normal route")
	}
}

func TestEarnedSecondWick(t *testing.T) {
	root := os.Getenv("KITHLANDS_WICK_REPLAY")
	if root == "" {
		t.Skip("requires solo and trio lamp saves at Lanternhook")
	}
	for _, run := range []struct {
		mode, key string
		lead      int
	}{{"solo", "", 0}, {"solo", "pilgrim_rail_alden", 0}, {"trio", "widow_drum_kest", 0}, {"trio", "stolen_refrain_fenn", 1}, {"trio", "pilgrim_rail_alden", 2}} {
		t.Run(run.mode+run.key, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, run.mode+"-lamp.json"), run.mode+"-"+run.key)
			c := p.campaign
			d := p.f.secondToll.house
			w := d.SecondWick
			j := d.Jobs[2]
			lamp, fork, pyre := j.Steps[0].Site, j.Steps[1].Site, j.Steps[2].Site
			p.input(fieldCommand{Leader: &run.lead})
			pierChoice(c, lamp, ":0:1")
			p.visit(fork)
			before := p.f.houseRemaining()
			if run.key != "" {
				v := p.v.Council
				if v == nil || !strings.Contains(v.Clue, fmt.Sprintf(w.Offer, w.Seconds)) {
					t.Fatal("no offer", v)
				}
				save("fork")
				replyPier(c, fork, ":wick:"+run.key)
				if p.f.Marks[houseWick] != wickShared || p.f.houseRemaining() > w.Seconds || !strings.Contains(p.v.Message, w.Hurry) {
					c.fail("bad split " + p.v.Message)
				}
			} else {
				replyPier(c, fork, ":1:0")
			}
			left := p.f.houseRemaining()
			start := p.f.Elapsed
			p.checkpoint("Wick Run")
			pierChoice(c, pyre, ":2:1")
			if p.f.progress(j.Quest) != j.Quest.Goal {
				c.fail("missed south light")
			}
			t.Logf("coal %d → %ds, crossing %.1fs", before, left, p.f.Elapsed-start)
			if run.key == "" {
				if p.f.supperReady(pyre) || left <= w.Seconds {
					t.Fatal("standard route changed")
				}
				p.visit(j.Quest.NPC)
				c.claim(houseCoal)
				return
			}
			save("lit")
			if !p.f.supperReady(pyre) {
				c.fail("no supper")
			}
			p.visit(j.Quest.NPC)
			c.claim(houseCoal)
			tank := 0
			p.input(fieldCommand{Leader: &tank})
			oar := d.Jobs[3]
			c.acceptQuest(oar.Quest.ID)
			p.visit(pyre)
			if card := p.v.Council; card == nil || !strings.Contains(card.Clue, w.Pot) || len(card.Replies) != 3 {
				t.Fatal("lost mooring marks or supper", card)
			}
			replyPier(c, pyre, ":0:0")
			pierChoice(c, oar.Steps[1].Site, ":1:1")
			p.visit(pyre)
			if p.f.progress(oar.Quest) != oar.Quest.Goal || p.wipes > 0 {
				c.fail("could not retrieve boot")
			}
			save("return")
			hp, mana := p.f.Progress.HP, p.f.Mana
			replyPier(c, pyre, ":supper")
			t.Logf("meal %v %v → %v %v %s", hp, mana, p.f.Progress.HP, p.f.Mana, p.v.Message)
			if p.f.Marks[houseWick] != wickServed || (hp == p.f.Progress.HP && mana == p.f.Mana) {
				c.fail("no recovery")
			}
			p.checkpoint("Supper")
			hp, mana = p.f.Progress.HP, p.f.Mana
			p.f.houseReply(pyre, "supper")
			if hp != p.f.Progress.HP || mana != p.f.Mana || p.f.supperReady(pyre) {
				t.Fatal("duplicate supper")
			}
		})
	}
}
