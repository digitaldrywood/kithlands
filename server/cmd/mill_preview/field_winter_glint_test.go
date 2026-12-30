package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCloakFits(t *testing.T) {
	f := fresh(t)
	checkSaltFitting(t, f, f.secondToll.cargo.Glint.Quest, "cloak")
}

func TestFogLamp(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.cargo.Glint
	q := d.Quest
	f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warp(f.place(q.NPC).point)
	if f.questAction("quest:accept:" + q.ID) {
		t.Fatal("early offer")
	}
	for _, j := range f.secondToll.cargo.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	f.setCount(f.inkLesson.ink.Output, 1)
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "glint.json")}
	playFogLamp(p, "ink", 0)
}

func playFogLamp(p *pilgrimage, method string, finish int) {
	c, f := p.campaign, p.f
	d := &f.secondToll.cargo.Glint
	q, r := d.Quest, f.inkLesson.ink
	start := f.Elapsed
	c.acceptQuest(q.ID)
	c.visit(d.Slab)
	p.saveMintGuide(method + "-ink")
	gold, ink, xp := f.Gold, f.count(r.Output), f.tradeXP(r.Profession)
	if method == "hire" {
		f.cloakReply(d.Slab, "glint:grind")
		if f.progress(q) != 0 {
			p.fail("untrained grinding")
		}
		gold -= d.Fee
	} else if method == "ink" {
		ink--
	}
	needs := map[string]int{}
	for id, n := range r.Needs {
		needs[id] = f.count(id)
		if method == "grind" {
			needs[id] -= n
		}
	}
	replyPier(c, d.Slab, ":glint:"+method)
	f.cloakReply(d.Slab, "glint:"+method)
	if f.progress(q) != 1 || f.Gold != gold || f.count(r.Output) != ink || (method == "grind") != (f.tradeXP(r.Profession) > xp) {
		p.fail("incorrect ink payment")
	}
	for id, n := range needs {
		if f.count(id) != n {
			p.fail("wrong material " + id)
		}
	}
	for i, s := range d.Steps {
		pierChoice(c, s.Site, fmt.Sprintf(":glint:%d:%d", i+1, 1-s.Correct))
		if f.progress(q) != i+1 {
			p.fail("wrong signal succeeded")
		}
		pierChoice(c, s.Site, fmt.Sprintf(":glint:%d:%d", i+1, s.Correct))
	}
	c.visit(q.NPC)
	c.tick("talk:" + q.ID)
	card := c.v.Council
	if card == nil || card.Errand == nil || len(card.Errand.Choices) != 2 {
		p.fail("missing cloak finishes")
	}
	p.saveMintGuide(method + "-claim")
	a, b := f.keepsakeGear(q, q.Keepsake.Affixes[0]), f.keepsakeGear(q, q.Keepsake.Affixes[1])
	if a.Power <= b.Power || b.Armor <= a.Armor {
		p.fail("no power/armor trade")
	}
	pick := q.Keepsake.Affixes[finish]
	preview := f.keepsakeGear(q, pick)
	c.turn("reply:complete:" + q.ID + ":" + pick)
	if !f.done(q.ID) || f.PaidQuests[q.ID].GearID != preview.ID || f.questChoice("quest:"+q.ID, pick) {
		p.fail("wrong payment or duplicate cloak")
	}
	c.turn("equip:" + preview.ID)
	h := f.hero(f.Lineup[f.Leader])
	worn := f.rewardLoadout(h).worn[d.Slot]
	if worn.ID != preview.ID || worn.Affix != pick || worn.Power != preview.Power || worn.Armor != preview.Armor {
		p.fail("mismatched cloak")
	}
	p.saveMintGuide(method + "-worn")
	p.t.Logf("cloak %s/%s L%d %.1fs, %s, %d/%d or %d/%d power/armor, %s equipped", h.ID, h.ClassID, c.v.Level, f.Elapsed-start, method, a.Power, a.Armor, b.Power, b.Armor, worn.Name)
}

func TestEarnedFogLamp(t *testing.T) {
	root := os.Getenv("KITHLANDS_GLINT_SAVES")
	if root == "" {
		t.Skip("requires Rook and Alden Mint arrivals")
	}
	dir := trialBandDir(t)
	for i, file := range []string{"rook-flame-mint.json", "alden-oath-mint.json"} {
		t.Run(file, func(t *testing.T) {
			p := wireCrewPilot(t, dir, filepath.Join(root, file), 0)
			p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "rime_camp")
			if i == 0 {
				p.turn("trade:learn:Enchanting")
				if !p.f.hasProfession("Enchanting") {
					p.fail("could not train at hospice")
				}
			}
			playFogLamp(p, []string{"grind", "hire"}[i], i)
			if err := p.f.save(p.path); err != nil {
				t.Fatal(err)
			}
			loaded, err := trialGame20(t).newField(dir, p.path)
			if err != nil {
				t.Fatal(err)
			}
			q := loaded.secondToll.cargo.Glint.Quest
			h := loaded.hero(loaded.Lineup[loaded.Leader])
			g := loaded.rewardLoadout(h).worn["cloak"]
			if g.ID != p.f.PaidQuests[q.ID].GearID || g.Affix != q.Keepsake.Affixes[i] || !loaded.done(q.ID) || loaded.Gold != p.f.Gold {
				t.Fatal("wrong fitting on reload")
			}
		})
	}
}
