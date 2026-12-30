package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedLanternChain(t *testing.T) {
	dir := os.Getenv("KITHLANDS_LANTERN_CHAIN")
	if dir == "" {
		t.Skip("Set KITHLANDS_LANTERN_CHAIN to earned solo and trio approach saves")
	}
	for _, size := range []int{1, 3} {
		for _, guard := range []struct{ id, site string }{{"dive_notary", "toll_pier_dive_seal"}, {"hook_wick", "toll_pier_house_still"}, {"hook_hound", "toll_pier_house_oar"}} {
			for _, mode := range []string{"active", "basic", "idle", "spread"} {
				if size == 1 && mode == "spread" {
					continue
				}
				name := fmt.Sprintf("%d-%s", size, guard.id)
				t.Run(name+"/"+mode, func(t *testing.T) {
					c := ferryCheckpoint(t, restSaveCopy(t, filepath.Join(dir, name+".json")))
					f := c.f
					c.dodgeWarnings = mode == "active" || mode == "spread"
					c.soloBasics = mode == "basic"
					c.pressure = &partyPressure{}
					c.patrolCasts, c.patrolStops, c.patrolImpacts = map[string]int{}, map[string]int{}, map[string]int{}
					if mode == "spread" {
						c.input(fieldCommand{Formation: "spread"})
					}
					dest := f.place(guard.site)
					if !f.saltGuardAlive(guard.id) {
						t.Fatal("guard already cleared")
					}
					out := os.Getenv("KITHLANDS_DRILL_SAVES")
					until := f.Elapsed + 80
					for f.Elapsed < until && c.wipes == 0 && c.v.Afterlife == nil && f.saltGuardAlive(guard.id) {
						if out != "" && guard.id == "hook_hound" && mode == "idle" {
							if i, e := f.liveFoe(guard.id); e != nil && e.Cast == f.currentPatrol(i).FollowUp.Name {
								if err := f.save(filepath.Join(out, name+"-sweep.json")); err != nil {
									t.Fatal(err)
								}
								out = ""
							}
						}
						switch {
						case c.v.Combat:
							if mode == "idle" {
								c.tick("")
							} else {
								c.fight()
							}
						case len(f.path) > 0:
							c.tick("")
						case f.near(dest):
							c.tick("engage:" + guard.id)
						default:
							c.input(fieldCommand{Go: true, point: dest.point})
						}
					}
					p := c.pressure
					t.Logf("COAST %s %s damage=%d low=%d heals=%d mana=%.0f downs=%d clear=%t casts=%v stops=%v hits=%v", name, mode, p.damage, p.low, p.heal, p.mana, c.downs, !f.saltGuardAlive(guard.id), c.patrolCasts, c.patrolStops, c.patrolImpacts)
					if p.episodes == 0 || c.wipes == 0 && f.saltGuardAlive(guard.id) {
						t.Fatal("guard engagement did not resolve")
					}
					if c.dodgeWarnings && (c.wipes > 0 || f.saltGuardAlive(guard.id)) {
						t.Fatal("active player couldn't clear")
					}
				})
			}
		}
	}
}

func TestLanternhookMooringChain(t *testing.T) {
	for _, mode := range []string{"sidestep", "interrupt", "block", "late guard", "wounded", "late step"} {
		t.Run(mode, func(t *testing.T) {
			f, i := patrolWindup(t, "hook_hound")
			f.Progress.XP = f.rules.Levels[11]
			f.rest(&f.Progress)
			e := &f.Foes[i]
			p := f.currentPatrol(i)
			if p.FollowUp == nil || e.Cast != p.Opener.Name || f.frame(false).Enemies[i].CastWarning != p.Opener.Warning {
				t.Fatal("missing rush warning")
			}
			at := point{e.AOEX, e.AOEZ}
			clear := at.add(point{X: p.FollowUp.Radius + .5})
			switch mode {
			case "sidestep":
				f.Members[0] = clear
			case "interrupt":
				f.resolveCast("interrupt", e)
			case "block":
				f.resolveCast("guard", e)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if mode == "sidestep" || mode == "interrupt" {
				if liveBlast(e) || f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP {
					t.Fatal("rush was not stopped", e.Cast)
				}
				return
			}
			if e.Cast != p.FollowUp.Name || (point{e.AOEX, e.AOEZ}) != at || f.frame(false).Enemies[i].CastWarning != p.FollowUp.Warning {
				t.Fatal("missing sweep", e.Cast)
			}
			f = reloadOrders(t, f)
			e = &f.Foes[i]
			if e.Cast != p.FollowUp.Name || f.blastPower(e, 3) <= f.blastPower(e, 1) {
				t.Fatal("lost sweep or reason to spread")
			}
			hp := f.Progress.HP[0]
			if mode == "late guard" {
				f.resolveCast("guard", e)
			}
			if mode == "late step" {
				f.Members[0] = clear
			}
			f.advanceFoe(i, e.Remaining+.01)
			if liveBlast(e) || f.Progress.HP[0] == 0 {
				t.Fatal("sweep looped or fatal at full health")
			}
			wound := f.Cooldowns["wound:"+f.Lineup[0]] > 0
			if mode == "late step" && f.Progress.HP[0] != hp || mode == "late guard" && wound || mode == "wounded" && !wound {
				t.Fatal("unexpected sweep", hp, f.Progress.HP[0], wound)
			}
		})
	}
}
