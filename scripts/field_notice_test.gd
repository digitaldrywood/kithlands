extends SceneTree
## A snapshot may contain the previous command message for many seconds.
const FOCUS := preload("res://battle_focus.gd")
var info := {"target": "fox"}
var skills := [{"id": "a", "approach": "2 m", "reason": "Advance two"}]
var toast := ""
var toast_left := 0.
var collapsed := false


func notify(value: String) -> void:
	toast = value
	toast_left = 3.4


func _check_spotting() -> void:
	var foe := {"id": "first", "name": "Saltmaw", "hp": 100}
	var target := Button.new()
	var data := {"combat": true, "enemies": [foe]}
	var panel := {
		"foe": foe, "info": data, "target": target, "font": ThemeDB.fallback_font,
		"toast_left": 2., "toast": "Saltmaw spotted you!"
	}
	assert(FOCUS.spotting(panel))
	target.hide()
	assert(not FOCUS.spotting(panel))
	target.show()
	data.enemies.append({"id": "second", "name": "Saltmaw", "hp": 4})
	assert(not FOCUS.spotting(panel))
	data.enemies[1].hp = 0
	assert(FOCUS.spotting(panel))
	panel.toast = "Wolf spotted you!"
	assert(not FOCUS.spotting(panel))
	foe.name = "A very long guardian name that cannot fit"
	panel.toast = foe.name + " spotted you!"
	assert(FOCUS.spotting(panel))
	panel.toast_left = 0.
	assert(not FOCUS.spotting(panel))
	target.free()


func _initialize() -> void:
	call_deferred("_run")


func _check_overlaps() -> void:
	var hero := {"name": "Mira", "x": -240., "z": -10., "impact": .7, "dodge_exit": {"x": -238.5, "z": -12.}}
	var first := {"id": "north", "remaining": .7, "impact_slots": 2, "exposed_slots": 2, "exposed": "Mira", "radius": 2., "aoe_x": -240., "aoe_z": -10.}
	var second := {"id": "south", "remaining": 1., "impact_slots": 2}
	var hud := {
		"foe": first, "age": .1, "touch": false, "action_keys": "5",
		"skills": [{"counter": true, "name": "Daze", "id": "interrupt"}],
		"info": {"party": [{"name": "Rook"}, hero], "leader": 1, "enemies": [first, second]}
	}
	for touch in [true, false]:
		hud.touch = touch
		assert(FOCUS.impact_prompt(hud) == "Mira  •  Clear both circles  ·  2.5 m")
	hud.info.incoming = first
	assert(FOCUS.impact_prompt(hud).ends_with("Clear both circles  ·  2.5 m"))
	hud.age = .69
	assert(FOCUS.impact_prompt(hud).ends_with("Clear both circles  ·  2.5 m"))
	hud.age = .1
	hero.erase("dodge_exit")
	assert(FOCUS.impact_prompt(hud) == "Mira  •  [5] Daze")
	hud.touch = true
	assert(FOCUS.impact_prompt(hud) == "Mira  •  Tap Daze")
	hud.foe = second
	assert(FOCUS.impact_prompt(hud) == "Mira  •  No clear route")
	hud.foe = first
	hud.touch = false
	hud.info.erase("incoming")
	second.impact_slots = 1
	assert(FOCUS.impact_prompt(hud) == "Mira  •  [5] Daze")
	hud.skills[0].counter = false
	assert(FOCUS.impact_prompt(hud) == "Mira  •  No clear route")
	hero.impact_guarded = true
	assert(FOCUS.impact_prompt(hud).ends_with("2.0 m to edge"))
	hero.chain_lethal = true
	assert(FOCUS.impact_prompt(hud) == "Mira  •  No clear route")
	hero.erase("impact_guarded")
	hero.erase("chain_lethal")
	hero.erase("impact")
	second.impact_slots = 2
	hud.info.incoming = first
	hud.skills[0].counter = true
	assert(FOCUS.impact_prompt(hud) == "[5] Daze  •  Move clear")
	hud.touch = true
	assert(FOCUS.impact_prompt(hud) == "Tap Daze  •  Move clear")
	hud.touch = false
	hud.foe = second
	assert(FOCUS.impact_prompt(hud).ends_with("Clear both circles"))
	hud.skills = [{"counter": true, "name": "Bulwark", "id": "guard"}]
	second.exposed_slots = 3
	assert(FOCUS.impact_prompt(hud).ends_with("Clear both circles"))
	second.exposed_slots = 2
	assert(FOCUS.impact_prompt(hud) == "[5] Bulwark  •  Move clear")
	hud.foe = first
	hud.skills[0].counter = false
	assert(FOCUS.impact_prompt(hud).ends_with("Clear both circles"))
	hud.info.enemies.append({"id": "third", "remaining": .2, "impact_slots": 2})
	assert(FOCUS.impact_prompt(hud).ends_with("Clear all circles"))
	hud.age = .2
	assert(FOCUS.impact_prompt(hud).ends_with("Clear both circles"))
	second.impact_slots = 1
	assert(FOCUS.impact_prompt(hud).ends_with("2.0 m to edge"))
	hud.info.leader = 0
	assert(FOCUS.impact_prompt(hud).ends_with("F2 to take control"))


func _run() -> void:
	_check_overlaps()
	_check_spotting()
	var plate := Rect2(490., 133., 300., 75.)
	var moth := Rect2(651., 185., 78., 110.)
	var steward := Rect2(389., 165., 123., 230.)
	var moved := FOCUS.clear_warning(plate, 1280., [moth, steward], 300.)
	assert(not moved.intersects(moth) and not moved.intersects(steward))
	assert(moved.end.x <= 1264. and moved.position.y >= 250.)
	assert(FOCUS.clear_warning(plate, 1280., [steward], 300.).position.x > 512.)
	assert(FOCUS.clear_warning(plate, 1280., [], 300.) == plate)
	assert(FOCUS.clear_warning(plate, 1280., [Rect2(320., 0., 960., 420.)], 300.) == plate)
	var party := [{"id": "0", "name": "Alden"}, {"id": "1", "name": "Rook"}]
	var duel := {"pursued": "0", "challenger": "1", "threat_pct": 93}
	assert(FOCUS.threat_warning(duel, party) == "Rook 93% threat")
	var forecast := {"pursued": "0", "after_guard": "1", "guard_left": 1.4}
	assert(FOCUS.after_guard(forecast, party, 1.) == "Rook")
	assert(FOCUS.after_guard(forecast, party, 1.4) == "")
	assert(FOCUS.after_guard(duel, party, 0.) == "")
	forecast.erase("pursued")
	assert(FOCUS.after_guard(forecast, party, 0.) == "")
	duel.erase("pursued")
	assert(FOCUS.threat_warning(duel, party) == "")
	assert(FOCUS.threat_warning({}, party) == "")
	var inside := {"id": "thief", "cast": "Rockfall", "remaining": 1.5, "radius": 3., "impact_slots": 1}
	assert(FOCUS.covered_strike(inside, .5))
	assert(not FOCUS.covered_strike(inside, 1.5))
	assert(not FOCUS.covered_strike(inside.merged({"exposed_slots": 1}), 0.))
	assert(not FOCUS.covered_strike(inside.merged({"impact_slots": 3, "exposed_slots": 2}, true), 0.))
	var outside := inside.duplicate()
	outside.remaining = .7
	outside.erase("impact_slots")
	assert(not FOCUS.covered_strike(outside, 0.))
	assert(FOCUS.clear_instruction(outside, "Keep moving") == "Outside the circle")
	var other := outside.merged({"id": "second", "remaining": .5}, true)
	assert(FOCUS.clear_instruction(outside, "", [outside, other], .4) == "Outside both circles")
	assert(FOCUS.clear_instruction(outside, "", [outside, other], .5) == "Outside the circle")
	other.impact_slots = 1
	assert(FOCUS.clear_instruction(outside, "", [outside, other], .4) == "Outside the circle")
	var safe := outside.merged({"opening_clear": true})
	assert(FOCUS.clear_instruction(safe, "Wait for the stun") == "Wait for the stun")
	assert(FOCUS.clear_instruction(safe, "") == "Outside the circle")
	assert(FOCUS.left_circle(inside, outside, 0, false))
	assert(FOCUS.left_circle(outside, outside, 0, true))
	for mask in [2, 6]:
		var guarded := outside.merged({"impact_slots": mask})
		assert(not FOCUS.left_circle(inside, guarded, 0, false))
		assert(not FOCUS.left_circle(outside, guarded, 0, true))
	assert(not FOCUS.left_circle(inside, outside, 1, false))
	assert(not FOCUS.left_circle(outside, outside, 0, false))
	for change in [{"id": "other"}, {"remaining": 1.6}, {"remaining": 0.}, {"aoe_x": 1.}, {"impact_slots": 1}, {"exposed_slots": 2}, {"follow_up": true}]:
		assert(not FOCUS.left_circle(inside, outside.merged(change, true), 0, true))
	var hud := {
		"foe": {"remaining": 1.4, "exposed": "Mira (Healer)", "exposed_slots": 4},
		"info": {"leader": 0, "party": [{"name":"Mira"}, {"name":"Rook"}, {"name":"Mira"}]},
		"skills": [], "touch": false, "age": 0., "action_keys": "5"
	}
	assert(FOCUS.lethal_combo(hud).is_empty())
	hud.info.party[2].merge({"chain_lethal": true, "impact_total": 74, "impact": 1.2})
	assert(FOCUS.lethal_combo(hud) == "Lethal combo  ·  74 damage")
	hud.age = 1.2
	assert(FOCUS.lethal_combo(hud).is_empty())
	hud.age = 0.
	hud.info.incoming = {"remaining": .8, "exposed_slots": 1}
	assert(FOCUS.lethal_combo(hud).is_empty())
	hud.info.incoming.exposed_slots = 5
	assert(FOCUS.lethal_combo(hud) == "Lethal  ·  F3 −74")
	hud.info.party[1].merge({"chain_lethal": true, "impact_total": 81, "impact": .9})
	hud.info.incoming.exposed = "Rook, Mira (Healer)"
	hud.info.incoming.exposed_slots = 6
	assert(FOCUS.impact_prompt(hud).ends_with("F2 to control Rook"))
	hud.touch = true
	assert(FOCUS.impact_prompt(hud).ends_with("Tap Rook’s portrait"))
	hud.touch = false
	hud.info.party[1].impact = 1.4
	assert(FOCUS.impact_prompt(hud).ends_with("F3 to take control"))
	hud.info.party[1].chain_lethal = false
	hud.touch = true
	assert(FOCUS.impact_prompt(hud).ends_with("Tap portrait 3 to take control"))
	hud.info.party[1].chain_lethal = true
	hud.touch = false
	hud.info.incoming.exposed_slots = 7
	assert(FOCUS.impact_prompt(hud).begins_with("Everyone  •  "))
	assert(FOCUS.lethal_combo(hud) == "Lethal  ·  Rook −81   F3 −74")
	hud.touch = true
	assert(FOCUS.lethal_combo(hud, true) == "Lethal  ·  #2 −81   #3 −74")
	hud.touch = false
	hud.info.party[1].chain_lethal = false
	hud.info.incoming.exposed_slots = 4
	assert(FOCUS.lethal_combo(hud) == "Lethal combo  ·  74 damage")
	hud.info.erase("incoming")
	hud.info.party[2].chain_lethal = false
	assert(FOCUS.lethal_combo(hud).is_empty())
	assert(FOCUS.impact_prompt(hud) == "Mira (Healer)  •  F3 to take control")
	hud.touch = true
	assert(FOCUS.impact_prompt(hud).contains("Tap portrait 3"))
	hud.skills = [{"counter": true, "name": "Daze", "id": "interrupt"}]
	assert(FOCUS.impact_prompt(hud) == "Protect Mira (Healer)  •  Tap Daze")
	hud.touch = false
	hud.info.leader = 2
	hud.info.party[2].merge({"x": 11., "z": -33., "dodge_exit": {"x": 11., "z": -30.}})
	hud.foe.merge({"aoe_x": 11., "aoe_z": -33., "radius": 2.35})
	hud.skills = []
	assert(FOCUS.impact_prompt(hud).ends_with("2.4 m to edge"))
	hud.info.party[2].z += 2.35
	assert(FOCUS.impact_prompt(hud).ends_with("Step past the edge"))
	hud.skills = [{"counter": true, "name": "Daze", "id": "interrupt"}]
	assert(FOCUS.impact_prompt(hud).contains("[5] Daze  or move clear"))
	hud.info.incoming = {"source": "Wolf", "cast": "Rush", "remaining": .8, "exposed_slots": 4, "exposed": "Mira (Healer)"}
	assert(FOCUS.impact_prompt(hud) == "Mira (Healer)  •  Leave the circle")
	hud.info.incoming.id = "north"
	hud.info.enemies = [{"id": "north", "cast": "Rush", "radius": 2., "aoe_x": 11., "aoe_z": -31.}]
	assert(FOCUS.impact_prompt(hud).ends_with("1.7 m to edge"))
	hud.info.enemies[0].cast = "Bite"
	assert(FOCUS.impact_prompt(hud).ends_with("Leave the circle"))
	hud.touch = true
	hud.info.leader = 0
	assert(FOCUS.impact_prompt(hud) == "Mira (Healer)  •  Tap portrait 3 to take control")
	hud.age = .8
	assert(FOCUS.incoming_cast(hud).is_empty())
	assert(FOCUS.impact_prompt(hud) == "Protect Mira (Healer)  •  Tap Daze")
	hud.touch = false
	hud.age = 1.4
	assert(FOCUS.impact_prompt(hud).is_empty())
	hud.info.leader = 2
	hud.info.enemies[0].cast = "Rush"
	hud.info.secondary_cast = hud.info.incoming
	hud.info.erase("incoming")
	hud.foe.remaining = .04
	hud.age = .02
	assert(FOCUS.incoming_cast(hud).is_empty())
	hud.age = .06
	assert(FOCUS.impact_prompt(hud).ends_with("1.7 m to edge"))
	assert(FOCUS.selectable_cast(hud).id == "north")
	hud.age = .8
	assert(FOCUS.impact_prompt(hud).is_empty())
	var aim := {"reach": 7., "shot_reach": 5.75}
	assert(FOCUS.preview({"detection": 4, "reach": 7.}, 0) == "Melee foe · Aggro 4 m · Your reach 7 m")
	assert(FOCUS.preview(aim.merged({"detection": 6}), 0) == "Foe range 5.75 m · Aggro 6 m · Your reach 7 m")
	assert(FOCUS.preview(aim.merged({"detection": 6}), 2).ends_with("+2 may join"))
	assert(FOCUS.preview({"detection": 4.5}, 1) == "Melee  ·  Aggro 4.5 m  ·  +1 may join")
	assert(FOCUS.preview({"detection": 6, "shot_reach": 7}, 0) == "Ranged 7 m  ·  Aggro 6 m")
	assert(FOCUS.preview(aim, 0) == "Ranged 5.75 m  ·  Your reach 7 m")
	assert(FOCUS.preview({"detection": 4.5, "approach_risk": true}, 1) == "Melee  ·  Aggro 4.5 m  ·  +1 if closer")
	assert(FOCUS.preview(aim, 2) == "Ranged 5.75 m  ·  2 may join")
	assert(FOCUS.preview({"reach": 2.55}, 1) == "Melee  ·  1 may join")
	assert(FOCUS.preview({"reach": 2.55}, 0) == "Melee  ·  Your reach 2.55 m")
	var aim_at_foe := {"distance":4.9, "reach":2.55, "clear":true, "closing":false}
	assert(FOCUS.needs_approach(aim_at_foe) and FOCUS.proximity(aim_at_foe) == "4.9 m away")
	aim_at_foe.closing = true
	assert(not FOCUS.needs_approach(aim_at_foe))
	aim_at_foe.closing = false
	aim_at_foe.distance = 2.55
	assert(FOCUS.needs_approach(aim_at_foe) and FOCUS.proximity(aim_at_foe).ends_with(" m away"))
	aim_at_foe.reach = 7.
	assert(not FOCUS.needs_approach(aim_at_foe))
	assert(not FOCUS.scouting_in_range(aim_at_foe))
	aim_at_foe.scouting = true
	assert(FOCUS.scouting_in_range(aim_at_foe))
	aim_at_foe.clear = false
	assert(not FOCUS.scouting_in_range(aim_at_foe))
	assert(FOCUS.needs_approach(aim_at_foe) and FOCUS.proximity(aim_at_foe) == "Blocked")
	assert(not FOCUS.needs_approach({}))
	var skill := {"id":"slash", "approach":"2 m", "reason":"Advance two", "owner":0, "range":2.55, "name":"Strike"}
	var state := {"leader":0, "focus":{"clear":true, "closing":false, "distance":4.55, "reach":2.3}}
	assert(FOCUS.approach_hint(state, [skill], skill.reason, false).begins_with("Enter"))
	assert(FOCUS.approach_hint(state, [skill], skill.reason, true).begins_with("Tap the target"))
	assert(FOCUS.approach_hint(state, [skill], "Victory", false).is_empty())
	state.focus.closing = true
	assert(FOCUS.approach_hint(state, [skill], skill.reason, false) == "Approaching target")
	state.leader = 1
	assert(FOCUS.approach_hint(state, [skill], skill.reason, false).begins_with("F1"))
	assert(FOCUS.approach_hint(state, [skill], skill.reason, true).begins_with("Tap their"))
	state.leader = 0
	state.focus.closing = false
	state.focus.reach = 7.
	assert(not FOCUS.approach_hint(state, [skill], skill.reason, false).contains("Enter"))
	var closer := {"id": "a", "approach": "1 m", "reason": "Advance one"}
	var update := {"message": "Advance two", "target": "fox", "skills": [closer]}
	FOCUS.refresh_notice(self, update)
	assert(toast == "Advance one")
	info = update.duplicate(true)
	skills = update.skills
	toast_left = 1.6
	update.skills = [{"id": "a", "reason": ""}]
	FOCUS.refresh_notice(self, update)
	assert(toast == "" and toast_left == 1.6)
	toast = "Advance one"
	update.target = "wolf"
	update.skills = skills
	FOCUS.refresh_notice(self, update)
	assert(toast == "")
	update.message = "A new discovery"
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.story = {"id": "port", "name": "Harbour", "objective": "Visit the quay"}
	update.message = "Harbour  •  Visit the quay"
	FOCUS.refresh_notice(self, update)
	assert(toast.is_empty())
	update.message = "You learned fishing  •  Visit the quay"
	FOCUS.refresh_notice(self, update)
	assert(toast == "You learned fishing")
	collapsed = true
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	collapsed = false
	update.hide_objective = true
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.court = "The Heartwood Den"
	update.message = update.court
	FOCUS.refresh_notice(self, update)
	assert(toast.is_empty())
	update.loot_receipt = ["+18 gold", "Stonecut edge", "Found pattern · Storm cape"]
	update.message = "Found pattern · Storm cape • +18 gold • Stonecut edge"
	FOCUS.refresh_notice(self, update)
	assert(toast.is_empty())
	update.message += "  •  Bags full"
	FOCUS.refresh_notice(self, update)
	assert(toast == "Bags full")
	update.erase("loot_receipt")
	for pickup in ["Looted Scout • +4 gold", "Picked up Stonecut edge"]:
		update.message = pickup
		update.loot_receipt = ["Stonecut edge"]
		FOCUS.refresh_notice(self, update)
		assert(toast.is_empty())
		update.erase("loot_receipt")
		FOCUS.refresh_notice(self, update)
		assert(toast.is_empty(), "Reconnecting repeated " + pickup)
	update.message = "+1 Flax • Farming +3 • Seed saved"
	FOCUS.refresh_notice(self, update, "+1 Flax")
	assert(toast == "Farming +3 • Seed saved")
	FOCUS.refresh_notice(self, update, "+1 Flax seed")
	assert(toast == update.message)
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.council = {"clue": "Three roads", "errand": {"status": "done", "item": "Gloves"}}
	for line in ["Three roads", "Three roads  •  Gloves"]:
		update.message = line
		FOCUS.refresh_notice(self, update)
		assert(toast.is_empty())
	update.message = "Three roads  •  Bags full"
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.combat = true
	update.message = "Three roads"
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.erase("council")
	update.message = "Victory"
	FOCUS.refresh_notice(self, update)
	assert(toast == "Victory")
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_origins.json"))
	var trials: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_trials.json"))
	var probe := preload("res://field_hud.gd").new()
	root.add_child(probe)
	for origin in origins.stories:
		for stage in 2:
			var trial: Dictionary = trials[origin.id][stage]
			var result: String = origin.steps[2 + stage * 2][2]
			var award := "%s • +%d mastery" % [trial.title, trial.mastery]
			var report := award + " • " + result
			var puzzle_info := {"story": {"name": origin.name, "notes": [{"text": result}]}}
			assert(FOCUS.story_caption(puzzle_info, report, "") == {"title": award, "clue": result})
			assert(FOCUS.story_caption(puzzle_info, report + "  •  Another objective", "").is_empty())
			assert(FOCUS.story_caption(puzzle_info.merged({"hide_objective": true}), report, "").is_empty())
			var rows := PackedStringArray()
			var rest := result
			while rest:
				var pair := probe._lines(rest, 306., 16)
				rows.append(pair[0])
				rest = pair[1]
			assert(" ".join(rows) == result and rows.size() <= 4, result)
		for index in [1, 3]:
			var clue: String = origin.steps[index][2]
			var story := {"id": origin.id, "notes": [{"text": clue}]}
			var title := "Guardian defeated • +12 XP"
			var victory := title + " • Loot the body  •  " + clue
			var snapshot := {"story": story, "loot": [{"id": "one", "name": "Guardian"}]}
			story.name = origin.name
			assert(FOCUS.story_caption(snapshot, victory, "one") == {"title": title, "clue": clue})
			assert(FOCUS.story_caption(snapshot, victory, "two").title.ends_with("Loot the body"))
			assert(FOCUS.story_caption(snapshot, clue, "") == {"title": origin.name, "clue": clue})
			assert(FOCUS.story_caption(snapshot, victory + "  •  Another objective", "").is_empty())
			assert(FOCUS.story_caption(snapshot.merged({"combat": true}), victory, "").is_empty())
			assert(FOCUS.story_caption(snapshot.merged({"hide_objective": true}), victory, "").is_empty())
			info = {"story": story, "message": "Victory"}
			var receipt := {"story": story, "loot_receipt": ["+6 gold"], "message": "Looted enemy • +6 gold"}
			toast = "Victory • Loot [Y]  •  " + clue
			toast_left = 2.75
			FOCUS.refresh_notice(self, receipt)
			assert(toast == clue and toast_left == 2.75)
			receipt.message = "+6 gold • Bags full"
			FOCUS.refresh_notice(self, receipt)
			assert(toast == "Bags full")
			for guard in ["expired", "hidden", "combat", "unrelated"]:
				receipt = {"story": story, "loot_receipt": ["+6 gold"], "message": "Picked up +6 gold"}
				receipt.hide_objective = guard == "hidden"
				receipt.combat = guard == "combat"
				toast = "Approaching" if guard == "unrelated" else clue
				toast_left = 0. if guard == "expired" else 2.75
				FOCUS.refresh_notice(self, receipt)
				assert(toast.is_empty())
	info = {"story": {"id": "brin"}}
	var payment := {"gear_hero_id": "brin", "gold": 10, "xp": 2, "training": "Brin 12 XP"}
	var returned := {"new_recruit": "brin", "recent": [payment], "message": "Return to camp"}
	FOCUS.refresh_notice(self, returned)
	assert(toast == "Brin 12 XP • +2 company XP • +10 gold")
	returned.camp_pouch = "Open Quarry Howler’s pouch at camp"
	FOCUS.refresh_notice(self, returned)
	assert(toast == "Brin 12 XP • +2 company XP • +10 gold  •  Open Quarry Howler’s pouch at camp")
	returned.erase("camp_pouch")
	payment.erase("training")
	FOCUS.refresh_notice(self, returned)
	assert(toast == "+2 XP • +10 gold")
	info = returned.duplicate(true)
	returned.message = "Gather supplies"
	FOCUS.refresh_notice(self, returned)
	assert(toast == returned.message)
	probe.free()
	print("Field notice follows approach, arrival, target changes and story messages")
	quit()
