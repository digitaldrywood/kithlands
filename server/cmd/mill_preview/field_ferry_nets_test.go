package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFerryNetGates(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("fenn")
	f.ExplicitOffers = true
	f.openSchool()
	f.questItem("completed_origin:fenn", 1)
	d := &f.secondToll.nets
	offers := func() bool {
		return slices.ContainsFunc(f.openBook(), func(q questDef) bool { return q.ID == ivaMesh })
	}
	if offers() || f.foe(nettleBell) != nil {
		t.Fatal("early rescue")
	}
	f.Progress.XP = f.rules.Levels[3]
	if !offers() || f.questHosts()[d.Jobs[0].Quest.NPC] != "offer" {
		t.Fatal("crew cannot find Iva", f.Lineup, f.activeLevel(), f.questHosts()[d.Jobs[0].Quest.NPC])
	}
	f.Marks["accepted:"+ivaMesh] = 1
	site := d.Jobs[0].Steps[0].Site
	f.warpInFormation(f.place(site).point)
	use(t, f, site)
	if c := f.conversation(); c == nil || len(c.Replies) != 1 {
		t.Fatal("untrained rescue", f.anchor(), f.detourHost, f.Progress.Message, c)
	}
	f.reply("reply:toll:" + site + ":iva_mesh:0:0:1")
	if f.progress(d.Jobs[0].Quest) != 0 {
		t.Fatal("unearned treatment")
	}
	f.reply("reply:toll:" + site + ":iva_mesh:0:0:0")
	f = reloadOrders(t, f)
	if f.progress(d.Jobs[0].Quest) != 1 || f.foe(nettleBell) != nil {
		t.Fatal("lost net rescue")
	}
}

func TestFreshFerryNets(t *testing.T) {
	if os.Getenv("KITHLANDS_FERRY_NETS") != "1" {
		t.Skip("set KITHLANDS_FERRY_NETS=1 for matching wetland journeys")
	}
	for _, mode := range []string{"aid", "rope", "watch", "party"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fenn.json")
			c := ferryCheckpoint(t, path)
			f := c.f
			f.Seed = 2048
			c.pressure = &partyPressure{}
			c.dodgeWarnings, c.provisioned = true, true
			p := &pilgrimage{campaign: c, path: path, prepared: true, continuous: true}
			save := func(key string) {
				if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
					if err := f.writeSave(filepath.Join(out, mode+"-"+key+".json"), os.Link); err != nil {
						t.Fatal(err)
					}
				}
			}
			c.tick("create:fenn:barrier:Dara")
			pilotConchRoute(c, true)
			if mode == "rope" {
				p.recruit("fenn")
			} else {
				pilotIvaHome(c)
			}
			c.visit("camp")
			pilotAlchemist(c)
			pilotSupply(c)
			c.visit("camp")
			if mode == "party" {
				p.recruit("alden")
				p.visit("camp")
				p.recruit("rook")
				p.visit("camp")
				if f.Progress.Size != 3 {
					c.fail("missing crew")
				}
				p.orders()
			}
			if c.v.Level < 4 || f.foe(nettleBell) != nil {
				c.fail("wrong Vale opening")
			}
			t.Logf("%s departure %.1fs XP %d gold %d L%d", mode, f.Elapsed, f.Progress.XP, f.Gold, c.v.Level)
			save("start")
			if mode == "watch" {
				p.patrolQuests("letter")
				p.patrolQuests("watch")
			} else {
				c.acceptQuest(ivaMesh)
				wrap := mode != "rope"
				if wrap {
					p.route("market", "buy:flax", "bench", "make:bandage")
				}
				if wrap && f.count("bandage") == 0 {
					c.fail("no field dressing")
				}
				p.route("market", "buy:potion")
				drum := ivaPrefix + "drum"
				c.visit(drum)
				save("drum")
				if wrap {
					supply := f.count("bandage")
					replyPier(c, drum, ":iva_mesh:0:0:1")
					if f.count("bandage") != supply-1 || f.Marks[ivaWrapped] != 1 {
						c.fail("missing dressing")
					}
				} else {
					replyPier(c, drum, ":iva_mesh:0:0:0")
					rope := ivaPrefix + "rope"
					c.visit(rope)
					save("rope")
					replyPier(c, rope, ":iva_mesh:1:0:2")
					replyPier(c, rope, ":iva_mesh:1:0:0")
					replyPier(c, rope, ":iva_mesh:1:1:1")
					replyPier(c, rope, ":iva_mesh:1:2:2")
				}
				pierChoice(c, ivaPrefix+"diver", ":iva_mesh:2:0:0")
				c.visit("iva_diver")
				c.claim(ivaMesh)
				c.acceptQuest(ivaSting)
				save("sting")
				gate := ivaPrefix + "gate"
				c.visit(gate)
				save("gate")
				replyPier(c, gate, ":iva_sting:0:0:0")
				replyPier(c, gate, ":iva_sting:0:0:1")
				vent := ivaPrefix + "vent"
				c.visit(vent)
				if c.v.Council == nil || strings.Contains(c.v.Council.Question, "seal") != wrap {
					c.fail("wrong antidote guidance")
				}
				save("vent")
				replyPier(c, vent, ":iva_sting:1:0:0")
				cured := false
				for range 280 {
					if f.foe(nettleBell) == nil {
						break
					}
					switch {
					case !c.v.Combat:
						c.tick("engage:" + nettleBell)
					case mode == "aid" && !cured:
						if f.Cooldowns["poison:fenn"] > 0 {
							save("poison")
							before := f.Progress.Potions
							hp := f.Progress.HP[0]
							c.tick("potion")
							if f.Cooldowns["poison:fenn"] > 0 || f.Progress.Potions != before-1 {
								c.fail("seal failed")
							}
							cured = true
							t.Logf("Iva lifted poison at %.1fs HP %d to %d", f.Elapsed, hp, f.Progress.HP[0])
						} else {
							c.tick("")
						}
					default:
						c.fight()
					}
				}
				if f.foe(nettleBell) != nil || f.progress(f.secondToll.nets.Jobs[1].Quest) != 3 || mode == "aid" && !cured {
					c.fail("unfinished sting")
				}
				c.visit("iva_diver")
				c.claim(ivaSting)
				if f.done("letter") || f.done("watch") {
					c.fail("credited old route")
				}
			}
			t.Logf("%s Vale %.1fs XP %d gold %d L%d", mode, f.Elapsed, f.Progress.XP, f.Gold, c.v.Level)
			p.refit()
			p.visit("roads")
			pilotTernBrake(c, ternWest, false, func() { save("brake") })
			if mode == "aid" && f.winterStation(f.secondToll.tern.Jobs[1], 1).Task != f.secondToll.nets.Held {
				c.fail("missing Liss")
			}
			save("tern")
			p.visit("brine_down")
			pilotHind(p, false)
			if c.v.Level < 6 || c.downs != 0 || c.wipes != 0 {
				c.fail("missed next band")
			}
			t.Logf("%s through Hartwood %.1fs XP %d gold %d L%d low %d%% kills %d", mode, f.Elapsed, f.Progress.XP, f.Gold, c.v.Level, c.low, c.kills)
			if mode != "party" {
				r := f.wild.Regions[1]
				p.visit(r.Hunt.Host)
				p.turn("reply:accept:" + r.Hunt.Host)
				p.completeDistrictHunt(r)
				p.refit()
			}
			p.visit("rowan_down")
			p.visit(f.wild.Regions[2].ID + "_camp")
			p.campFit()
			save("load")
			pilotLoad(p, 0, mode == "party")
			if c.downs != 0 || c.wipes != 0 || f.foe(nettleBell) != nil {
				c.fail("failed next cargo gate")
			}
			t.Logf("%s first Sootscar load %.1fs XP %d gold %d L%d low %d%% kills %d", mode, f.Elapsed, f.Progress.XP, f.Gold, c.v.Level, c.low, c.kills)
			p.continuous = false
			p.checkpoint("Ferry rescue to Sootscar")
			if mode != "watch" && (!p.f.done(ivaSting) || p.f.foe(nettleBell) != nil) {
				c.fail("lost net rescue after load")
			}
		})
	}
}

func pilotIvaHome(c *campaign) {
	for range 480 {
		switch {
		case c.v.Combat:
			c.fight()
		case c.f.pending != "" || c.v.Remaining > 0:
			c.turn("")
		case c.v.Trial != nil:
			v := c.v.Trial
			c.turn(v.Serial + v.solution(v.Board)[:1])
		case c.f.completedOrigin("fenn"):
			return
		case c.v.Council != nil && len(c.v.Council.Replies) > 0 && c.v.Council.Replies[0].ID == "homecoming:fenn" && c.f.Marks[ferryService] == 0:
			c.tick("reply:manifest:assay")
		case c.f.ferryAssayStep() != nil && c.v.Council != nil:
			s := c.f.ferryAssayStep()
			c.tick("reply:" + c.v.Council.Replies[s.Correct].ID)
		default:
			c.turn(c.storyCommand())
		}
	}
	c.fail("missing Iva")
}
