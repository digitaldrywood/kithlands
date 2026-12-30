package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignalBoundaries(t *testing.T) {
	f := fresh(t)
	if f.workSignalAt("") != nil || f.workSignalAt("toll_pier_coal_yard_rope") != nil || f.secondToll.coal.Yard.Signal.offered(f) != nil {
		t.Fatal("signal in public rules")
	}
	dir := trialBandDir(t)
	for _, islands := range []bool{false, true} {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		d := &f.secondToll
		s := &d.coal.Yard.Signal
		if islands {
			s = &d.shoals.WorkSignal
		}
		if s.report == nil || s.order == nil {
			t.Fatal("unbound relay")
		}
		q, o := *s.report, *s.order
		f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
		f.warpInFormation(f.place(s.site).point)
		if !islands {
			f.questItem("done:coal_water", 1)
			f.questItem("done:coal_smoke", 1)
		}
		f.questItem("done:"+q.After, 1)
		f.questItem("accepted:"+q.ID, 1)
		if s.offered(f) != nil || f.questChoiceAt("quest:"+q.ID, "", s) {
			t.Fatal("reported unfinished job")
		}
		before := f.Progress.XP
		if !islands {
			f.payRoadXP("yard_light")
			if f.roadCredit(q.ID) == 0 {
				t.Fatal("expected credit for Wick thief")
			}
		}
		f.questItem(q.Event, q.Goal)
		if islands {
			f.Marks[belayFirst] = 2
			if s.offered(f) != nil {
				t.Fatal("starboard bypasses the bloom")
			}
			f.Marks[belayFirst] = 1
		}
		if s.offered(f) != s.report || f.questAction("quest:"+q.ID) || f.questChoiceAt("quest:accept:"+o.ID, "", s) {
			t.Fatal("ordinary command bypassed station")
		}
		f.warpInFormation(f.place("inn").point)
		if f.questChoiceAt("quest:"+q.ID, "", s) {
			t.Fatal("reported away from station")
		}
		f.warpInFormation(f.place(s.site).point)
		var offer string
		f.signalCard(s, &councilCard{}, func(id, label string) {
			if id == "report" {
				offer = label
			}
		})
		atSignal := f.Progress.XP
		if !f.questChoiceAt("quest:"+q.ID, "", s) || f.questChoiceAt("quest:"+q.ID, "", s) {
			t.Fatal("expected a single receipt", q.ID, f.Progress.Message, f.near(f.place(s.site)))
		}
		want := fmt.Sprintf("Turn in · %d XP · %dg", f.Progress.XP-atSignal, q.Gold)
		if offer != want || f.Progress.XP-before != q.XP || s.report.XP != q.XP {
			t.Fatal("signal pay mismatch", offer, want, f.Progress.XP-before, q.XP)
		}
		f.questItem("reported:"+q.ID, 1)
		if s.offered(f) != nil || f.questChoiceAt("quest:accept:"+o.ID, "", s) {
			t.Fatal("bypassed next level")
		}
		f.awardXP(f.rules.Levels[o.Level-1] - f.Progress.XP)
		if s.offered(f) != s.order {
			t.Fatal("earned order unavailable")
		}
		f.detourHost = s.site
		f.signalDispatch(s, "walk")
		if f.Marks["alarm:"+o.ID] != 0 || f.Marks["accepted:"+o.ID] != 0 {
			t.Fatal("decline sounded the signal")
		}
		f.detourHost = s.site
		f.signalDispatch(s, "dispatch")
		if f.Pinned != o.ID || f.Marks["alarm:"+o.ID] != 1 || s.offered(f) != nil {
			t.Fatal("missing dispatch", f.Progress.Message)
		}
		if islands {
			if l := f.rigGuard(13, 1); l == nil || l.Warning != s.Warning {
				t.Fatal("lost rudder clue")
			}
			f.Marks["done:shoal_hold"] = 1
			f.Marks[unloadAid] = 2
			if line := f.shoalStep(13, 0).Line; !strings.Contains(line, s.Help) || strings.Contains(line, s.Warning) {
				t.Fatal("Perren's help missing on the slip", line)
			}
		} else if f.hoistStep(&d.coal.Yard.Jobs[3], 1).Task != s.Warning {
			t.Fatal("lost cage clue")
		}
		checkAlarmEscape(t, f, s)
		f.questItem(o.Event, o.Goal)
		if f.questChoiceAt("quest:"+o.ID, "", s) {
			t.Fatal("remote fitting")
		}
		if islands {
			d.shoals.Jobs[12].Steps = nil
			if f.checkShoals() == nil {
				t.Fatal("short winch")
			}
			d.shoals.Jobs = d.shoals.Jobs[:1]
			if f.checkShoals() == nil {
				t.Fatal("short shoals")
			}
		} else {
			d.coal.Yard.Jobs[3].Steps = nil
			if f.checkCoalYard() == nil {
				t.Fatal("short lift")
			}
			d.coal.Yard.Jobs = d.coal.Yard.Jobs[:1]
			if f.checkCoalYard() == nil {
				t.Fatal("short yard")
			}
		}
	}
}

func checkAlarmEscape(t *testing.T, f *fieldSession, s *workSignal) {
	t.Helper()
	key := "alarm:" + s.order.ID
	f.recall()
	if f.Marks[key] != 1 {
		t.Fatal("leaving before contact cancelled the order")
	}
	f.warpInFormation(f.place(s.anchor).point)
	lead, other := f.foe(s.Foes[0]), f.foe(s.Foes[1])
	if lead == nil || other == nil {
		t.Fatal("no available patrol")
	}
	lead.Chasing = true
	other.HP = 0
	f.signalAlarm(lead)
	yard := &f.secondToll.coal.Yard
	if s == &yard.Signal && f.hoistStep(&yard.Jobs[3], 2).Task != yard.Cage.Clear {
		t.Fatal("dive warning after kite fell")
	}
	other.HP = other.MaxHP
	if s == &yard.Signal && f.hoistStep(&yard.Jobs[3], 2).Task == yard.Cage.Clear {
		t.Fatal("missing respawn warning")
	}
	f.signalAlarm(lead)
	if other.Chasing || f.Marks[key] != 0 {
		t.Fatal("called a defeated or respawned patrol")
	}
	f.Marks[key] = 1
	f.signalAlarm(lead)
	if !other.Chasing || other.Muster != s.anchor {
		t.Fatal("no alarm at guard")
	}
	f.recall()
	if f.Marks[key] != 0 || f.inBattle() || other.Muster != "" || !other.Returning {
		t.Fatal("failed to release patrols on retreat")
	}
	f.warpInFormation(f.place(s.site).point)
}

func TestEarnedWorkSignal(t *testing.T) {
	root := os.Getenv("KITHLANDS_SIGNAL_RUN")
	if root == "" {
		t.Skip("set KITHLANDS_SIGNAL_RUN to earned 1/3-winch and 1/3-ropes checkpoints")
	}
	dir := trialBandDir(t)
	for _, site := range []string{"ropes", "winch"} {
		for _, size := range []int{3, 1} {
			for _, quick := range []bool{true, false} {
				prefix := fmt.Sprintf("%d-%s", size, site)
				name := fmt.Sprintf("%s-%t", prefix, quick)
				t.Run(name, func(t *testing.T) {
					path := filepath.Join(root, prefix+".json")
					raw, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					var header struct {
						Plan *talentPlan `json:"talent_plan"`
					}
					if err := json.Unmarshal(raw, &header); err != nil {
						t.Fatal(err)
					}
					rules := testGame
					if header.Plan != nil {
						rules = trialGame20
					}
					p, save := earnedDrillWithGame(t, rules(t), dir, path, name)
					c, f := p.campaign, p.f
					if f.Progress.Size != size {
						t.Fatal("wrong party")
					}
					c.pressure = &partyPressure{}
					if size == 3 {
						p.roadOrders("preset")
					}
					s := &f.secondToll.coal.Yard.Signal
					if site == "winch" {
						s = &f.secondToll.shoals.WorkSignal
						if f.progress(*s.report) != 2 || f.shoalToken() != 0 {
							t.Fatal("need winch approach")
						}
						pilotDockRig(c, s.site)
						for range f.secondToll.shoals.Lightship.Tension {
							for _, k := range []int{0, 1} {
								pierChoice(c, s.site, fmt.Sprintf(":2:%d:%d", k, f.shoalToken()))
							}
						}
					} else if f.progress(*s.report) == 3 {
						last := f.hoistStep(&f.secondToll.coal.Yard.Jobs[2], 3)
						pierChoice(c, s.site, fmt.Sprintf(":3:%d", last.Correct))
					} else {
						c.visit(s.site)
					}
					if f.done(s.report.ID) || f.detourHost != s.site || c.v.Council == nil {
						c.fail("expected signal turn-in")
					}
					start, walk, combat, kills := f.Elapsed, c.walked, c.combat, c.kills
					c.low = 100
					save("report")
					o := *s.order
					if quick {
						replyPier(c, s.site, ":report")
						if !f.done(s.report.ID) || f.Marks["accepted:"+o.ID] != 0 || c.v.Council == nil || c.v.Council.Clue != s.Risk {
							c.fail("expected new offer")
						}
						save("offer")
						replyPier(c, s.site, ":dispatch")
						if f.Marks["alarm:"+o.ID] != 1 {
							c.fail("missing alarm")
						}
					} else {
						replyPier(c, s.site, ":walk")
						if size == 1 && site == "ropes" && f.Progress.HP[0]*4 < c.v.Party[0].MaxHP*3 {
							pilotSignalMeal(c)
						}
						c.visit(s.report.NPC)
						c.claim(s.report.ID)
						c.acceptQuest(o.ID)
					}
					if f.Pinned != o.ID || f.progress(o) != 0 {
						c.fail("incorrect next order")
					}
					save("start")
					for n := range o.Goal {
						if site == "winch" {
							step := f.shoalStep(13, n)
							if guard := f.rigGuard(13, n); guard != nil {
								south := point{X: 58, Z: 1630}
								c.input(fieldCommand{Go: true, point: south})
								for i := 0; i < 300 && f.anchor().dist(south) > 0.5 && !c.v.Combat; i++ {
									c.tick("")
								}
								if c.v.Combat || f.anchor().dist(south) > 0.5 {
									c.fail("unexpected south approach")
								}
								pilotRigGuard(p, 13, n, step.Site, guard)
							}
							c.visit(step.Site)
							if n == 0 {
								guard := f.rigGuard(13, 1)
								if guard == nil || c.v.Combat || c.v.Council == nil || !strings.Contains(c.v.Council.Clue, guard.Warning) || !strings.Contains(c.v.Council.Clue, "Fouled tiller") {
									c.fail("missing advance warning on the slip")
								}
								save("slip")
							}
							replyPier(c, step.Site, fmt.Sprintf(":%d:%d:%d", n, step.Correct, f.shoalToken()))
							if n == 0 {
								track := f.secondToll.shoals.Lightship.Cradle.Tracker[1]
								want := track.Approach
								if quick {
									want = track.Pair
								}
								if f.Progress.Message != want || mintGuideEntry(t, c.v, o.ID).Objective != want {
									c.fail("wrong rudder approach: " + f.Progress.Message)
								}
								save("approach")
							}
						} else {
							if size == 1 && f.Progress.HP[0]*4 < c.v.Party[0].MaxHP*3 {
								if n == 0 && quick && f.count("barley_supper") > 0 {
									pilotConsume(c, "barley_supper")
								} else {
									pilotSignalMeal(c)
								}
							}
							if n == 1 && quick && size == 1 {
								kiteBreak(c, s, save)
							}
							step := f.hoistStep(&f.secondToll.coal.Yard.Jobs[3], n)
							if n == 0 && size == 1 && f.drumReady() {
								pilotDrum(c, step.Site)
							} else {
								pierChoice(c, step.Site, fmt.Sprintf(":%d:%d", n, step.Correct))
							}
							if n == 0 && quick && size == 1 && f.count("ration") == 0 && f.drumStock(step.Site) {
								packForKiln(c, step.Site)
							}
						}
						if f.progress(o) != n+1 {
							c.fail("skipped order step")
						}
					}
					if f.Marks["alarm:"+o.ID] != 0 {
						c.fail("unspent signal")
					}
					if size == 1 && site == "ropes" && f.Progress.HP[0]*4 < c.v.Party[0].MaxHP*3 {
						pilotSignalMeal(c)
					}
					c.visit(o.NPC)
					p.turnInFitting(o, 0)
					if !f.done(o.ID) || f.PaidQuests[o.ID].GearID == "" || c.wipes != 0 {
						c.fail("failed order")
					}
					t.Logf("Signal %s %.1fs %.1fm %.1fs combat %d kills low %d%% downs %d", name, f.Elapsed-start, c.walked-walk, float64(c.combat-combat)/10, c.kills-kills, c.low, c.downs)
				})
			}
		}
	}
}

func pilotSignalMeal(c *campaign) {
	if c.f.count("ration") > 0 {
		pilotConsume(c, "ration")
		return
	}
	for _, item := range c.v.Inventory {
		if item.Use == "Eat" && item.UseBlock == "" && item.Quantity > 0 && c.f.rules.Supplies[item.ID].Buff == "" {
			pilotConsume(c, item.ID)
			return
		}
	}
	c.visit("coal_dorm")
}

func kiteBreak(c *campaign, s *workSignal, save func(string)) {
	f := c.f
	cage := f.place(s.anchor).point
	c.input(fieldCommand{Go: true, point: cage})
	for k := 0; k < 180 && !c.v.Combat; k++ {
		c.tick("")
	}
	bird := f.foe(s.Foes[1])
	if bird == nil || bird.Muster != s.anchor {
		c.fail("missing kite alarm")
	}
	save("pair")
	ropes := f.place(s.site).point
	c.input(fieldCommand{Go: true, point: ropes})
	for k := 0; k < 80 && bird.Chasing; k++ {
		c.tick("")
	}
	if bird.Chasing || f.progress(*s.order) != 1 || s.armed(f) {
		c.fail("lost the order or failed to split the kite")
	}
	c.t.Logf("Broke kite pursuit %.1fm north of the cage", f.anchor().dist(cage))
	if !c.v.Combat {
		c.t.Log("Both patrols turned back. Approach the cage again after the crab settles.")
		for k := 0; k < 100 && f.foe(s.Foes[0]) == nil; k++ {
			c.tick("")
		}
		c.input(fieldCommand{Go: true, point: cage})
		for k := 0; k < 180 && !c.v.Combat; k++ {
			c.tick("")
		}
	}
	if crab := f.foe(s.Foes[0]); crab == nil || !crab.Chasing || bird.Chasing || f.progress(*s.order) != 1 {
		c.fail("could not engage the crab alone")
	}
	c.turn("engage:" + s.Foes[0])
}

func TestPromisedWages(t *testing.T) {
	dir := trialBandDir(t)
	g := testGame(t)
	for _, path := range []string{"promised", "reaccepted", "new"} {
		t.Run(path, func(t *testing.T) {
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{})
			f.openSchool()
			q := *f.secondToll.coal.Yard.Signal.report
			f.awardXP(f.rules.Levels[q.Level-1] - f.Progress.XP)
			f.questItem("done:coal_water", 1)
			f.questItem("done:coal_smoke", 1)
			f.questItem("done:"+q.After, 1)
			f.warp(f.place(q.NPC).point)
			save := filepath.Join(t.TempDir(), "wages.json")
			reload := func() {
				t.Helper()
				if err := f.save(save); err != nil {
					t.Fatal(err)
				}
				f, err = g.newField(dir, save)
				if err != nil {
					t.Fatal(err)
				}
			}
			if q.LegacyGold <= q.Gold || q.Gold < 1 {
				t.Fatal("missing wage history", q.ID)
			}
			if path != "new" {
				f.questItem("accepted:"+q.ID, 1)
				f.PriorWages = nil
				reload()
				if !f.PriorWages[q.ID] {
					t.Fatal("lost promise")
				}
				if path == "reaccepted" {
					delete(f.Marks, "accepted:"+q.ID)
				}
			}
			want := q.Gold
			if path == "promised" {
				want = q.LegacyGold
			} else if !f.questAction("quest:accept:" + q.ID) {
				t.Fatal("could not take new offer", q.ID)
			}
			reload()
			f.questItem(q.Event, q.Goal)
			card := f.questPage(questMeeting{host: q.NPC, selected: q.ID})
			if card == nil || card.Errand == nil || card.Errand.Gold != want {
				t.Fatal("host preview", card, want)
			}
			s := &f.secondToll.coal.Yard.Signal
			f.warp(f.place(s.site).point)
			var label string
			f.signalCard(s, &councilCard{}, func(id, text string) {
				if id == "report" {
					label = text
				}
			})
			if !strings.HasSuffix(label, fmt.Sprintf(" · %dg", want)) {
				t.Fatal("station preview", label, want)
			}
			gold := f.Gold
			if !f.questChoiceAt("quest:"+q.ID, "", s) || f.Gold-gold != want {
				t.Fatal("station payout", f.Gold-gold, want)
			}
			reload()
			if f.PriorWages[q.ID] || f.PaidQuests[q.ID].Gold != want || f.questChoiceAt("quest:"+q.ID, "", &f.secondToll.coal.Yard.Signal) || f.Gold != gold+want {
				t.Fatal("wrong receipt after reload", f.PaidQuests[q.ID])
			}
			rows := []journalEntry{{ID: q.ID, Done: true}}
			f.paidRewards(rows)
			if !strings.Contains(rows[0].Reward, fmt.Sprintf(" · %d gold", want)) {
				t.Fatal("history", rows[0].Reward)
			}
		})
	}
}
