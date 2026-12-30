package main

import (
	"strings"
	"testing"
)

func TestPellBatchPriority(t *testing.T) {
	dir := trialBandDir(t)
	for _, pin := range []string{"", "coal_orr"} {
		want := "coal_roof"
		if pin != "" {
			want = pin
		}
		t.Run(want, func(t *testing.T) {
			p := choirPilot(t, dir, true)
			f := p.f
			f.awardXP(14000 - f.Progress.XP)
			for _, id := range []string{"coal_breath", "coal_draw", "coal_interval"} {
				f.questItem("done:"+id, 1)
			}
			f.warpInFormation(f.place("choir_pell").point)
			p.turn("")
			if pin != "" {
				p.turn("pin:" + pin)
			}
			p.visit("choir_pell")
			card := p.v.Council
			if card == nil || card.Selected != want {
				t.Fatal("unexpected offer", card)
			}
			for _, a := range card.Batch {
				if strings.HasPrefix(a.ID, "accept_all:") {
					p.turn("reply:" + a.ID)
					break
				}
			}
			if p.v.Pinned != want || p.v.Guidance != want || f.Marks["accepted:coal_orr"] != 1 || f.Marks["accepted:coal_roof"] != 1 {
				t.Fatal("wrong batch", p.v.Pinned, p.v.Guidance, p.v.Message, card.Batch)
			}
			trialCheckpoint(p, dir)
			if p.v.Pinned != want || p.v.Guidance != want {
				t.Fatal("wrong lead after reload", p.v.Pinned, p.v.Guidance)
			}
		})
	}
}
