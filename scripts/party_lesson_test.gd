extends SceneTree
const HUD := preload("res://field_hud.gd")


func _initialize() -> void:
	call_deferred("_test")


func _test() -> void:
	for size in [Vector2(44, 31), Vector2(44, 44), Vector2(64, 64)]:
		var box := Rect2(Vector2(265, 48), size)
		for tick in range(1, 4000):
			var points := preload("res://field_cooldown.gd").sector(box, tick / 4000.)
			assert(box.grow(.001).has_point(points[-1]))
			assert(Geometry2D.triangulate_polygon(points).size() == 3 * (points.size() - 2))
	var home := Rect2(16., 165., 278., 126.)
	var merchant := Rect2(185., 164., 90., 92.)
	var shift := HUD.guide_clearance(home, [merchant], 567., 0.)
	assert(shift >= 97. and home.end.y + shift <= 567.)
	assert(HUD.guide_clearance(home, [merchant], 365., 0.) == 0.)
	assert(HUD.guide_clearance(home, [], 567., shift) == 0.)
	var ferry := Rect2(16., 305., 278., 126.)
	var eyes := Rect2(261., 273., 43., 43.)
	var displaced := HUD.guide_clearance(ferry, [eyes], 567., 0.)
	assert(displaced == 48.)
	for frame in 20:
		var glance: Array[Rect2] = []
		if frame % 2:
			glance.append(eyes)
		displaced = HUD.guide_clearance(ferry, glance, 567., displaced, true)
		assert(displaced == 48.)
	assert(HUD.guide_clearance(ferry, [], 567., displaced, false) == 0.)
	assert(HUD.guide_clearance(ferry, [], 460., displaced, true) == 0.)
	assert(HUD.guide_clearance(ferry, [Rect2(30., 442., 50., 24.)], 567., displaced, true) == 0.)
	var second := Rect2(40., 335., 80., 45.)
	assert(HUD.guide_clearance(home, [second, merchant], 567., 0.) > 215.)
	assert(HUD.guide_clearance(home, [merchant, second], 567., 0.) == HUD.guide_clearance(home, [second, merchant], 567., 0.))
	var hud := HUD.new()
	root.add_child(hud)
	var camera := Camera3D.new()
	root.add_child(camera)
	var left := camera.project_position(Vector2(100, 220), 10.)
	var right := camera.project_position(Vector2(580, 220), 10.)
	hud.reserve_enemy(camera, Vector4.ZERO)
	hud.reserve_enemy(camera, Vector4(0, 0, 1, 1))
	hud.reserve_enemy(camera, Vector4(right.x, right.y, right.z, 1))
	assert(hud.guide_faces.is_empty())
	hud.reserve_enemy(camera, Vector4(left.x, left.y, left.z, 1))
	assert(hud.guide_faces.size() == 1)
	assert(HUD.guide_clearance(home, hud.guide_faces, 567., 0.) > 0.)
	hud.guide_faces.clear()
	camera.free()
	var member := {"tactic": {"switch": "preset"}}
	hud.info = {"party": [member], "leader": 0, "can_swap": true, "combat": false}
	hud.touch = true
	hud.journal_button.position = Vector2(17, 305)
	hud.joystick.position = Vector2(34, 519)
	hud.coach_party(5, true, false)
	assert(not hud.party_tip.visible)
	hud.info.party.append(member.duplicate(true))
	var duration := hud.party_tip_left
	hud.coach_party(1, false, false)
	assert(not hud.party_tip.visible)
	hud.collapsed = true
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible)
	hud.collapsed = false
	for key in ["combat", "hide_objective"]:
		hud.info[key] = true
		hud.coach_party(1, true, false)
		assert(not hud.party_tip.visible)
		hud.info[key] = false
	hud.info.party[1].tactic.switch = "auto"
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible)
	hud.info.party[1].tactic.switch = "preset"
	hud.joystick.position.y = 490
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == duration)
	hud.joystick.position.y = 519
	_check_scouting(hud, duration)
	hud.coach_party(1, true, false)
	assert(hud.party_tip.visible and hud.party_tip.get_rect().end.y < hud.joystick.position.y)
	hud.info.leader = 1
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == 0)
	hud.party_tip_left = duration
	hud.tip_leader = -1
	hud.coach_party(1, true, false)
	assert(hud.party_tip.visible)
	hud.coach_party(1, false, true)
	assert(not hud.party_tip.visible and hud.party_tip_left == 0)
	hud.party_tip_left = duration
	hud.coach_party(duration, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == 0)
	_check_handoff(hud)
	var label := Label3D.new()
	var worker := {"name": "Fitter", "hint": "Stand between the workers"}
	for seconds in [0., .1, 2.01, -1., 0.]:
		worker.seconds = seconds
		preload("res://region.gd")._update_lesson_label(label, worker)
		var expected := "Fitter\nStand between the workers"
		if seconds > 0:
			expected += "  ·  %d s" % ceili(seconds)
		assert(label.text == expected)
	label.free()
	hud.free()
	print("PASS party lesson visibility, timeout, handoff, controls and menu dismissal")
	quit()


func _check_scouting(hud: HUD, duration: float) -> void:
	hud.foe = {"id": "bat"}
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == duration)
	hud.sites = {"mint": {"kind": "gather", "name": "Mint"}}
	hud.options = [{"id": "plot", "label": "Plant flax"}, {"id": "mint", "label": "Mint"}, {"id": "@roster", "label": "Manage party"}]
	for option in hud.options:
		var button := Button.new()
		hud.sheet.add_child(button)
		hud.nearby.append(button)
	hud._layout_actions(672., 850.)
	assert(hud.visible_actions() == 1 and hud.more_actions.visible)
	assert(not hud.nearby[1].visible and not hud.nearby[2].visible)
	assert(not hud.nearby[0].get_rect().intersects(hud.more_actions.get_rect()))
	var actions := []
	hud.ordered.connect(func(action): actions.append(action))
	hud.interact_first()
	assert(actions == ["use:plot"])
	hud.expanded_actions = "bat"
	hud._layout_actions(672., 850.)
	assert(hud.visible_actions() == 3 and hud.nearby[2].visible)
	hud.foe = {"id": "wolf"}
	hud._layout_actions(672., 850.)
	assert(hud.visible_actions() == 1)
	for key in ["preview", "inspection", "travel", "trial", "trade_helper", "missing_trade", "work_seconds"]:
		hud.options[1][key] = true
		assert(not hud._can_fold_actions())
		hud.options[1].erase(key)
	hud.tracked = {"next_site": "mint"}
	assert(not hud._can_fold_actions())
	hud.tracked = {"action": "use:mint"}
	assert(not hud._can_fold_actions())
	hud.tracked.clear()
	hud.info.combat = true
	assert(not hud._can_fold_actions())
	hud.info.combat = false
	hud.foe.clear()
	hud._layout_actions(672., 850.)
	assert(hud.visible_actions() == 3 and not hud.more_actions.visible)
	var previous_touch := hud.touch
	hud.touch = true
	hud.prompt_scale = 688. / 390.
	hud._layout_actions(688., 850.)
	assert(hud.visible_actions() == 1 and hud.more_actions.accessibility_name == "More +2")
	hud.expanded_actions = hud._action_context()
	hud._layout_actions(688., 850.)
	assert(hud.visible_actions() == 3 and hud.more_actions.accessibility_name == "Hide")
	hud.options[0].id = "camp"
	hud._layout_actions(688., 850.)
	assert(hud.visible_actions() == 1 and not hud.expanded_actions)
	hud.touch = previous_touch
	hud.tracked = {"next_site": "mint"}
	for width in [390., 430., 540.]:
		hud.prompt_scale = 688. / width
		hud._layout_actions(688., 850.)
		for i in 3:
			var bounds: Rect2 = hud.nearby[i].get_rect()
			assert(bounds.position.x >= 190.)
			assert(bounds.size.y / hud.prompt_scale >= 44.)
			if i:
				assert(bounds.end.y < hud.nearby[i - 1].position.y)
		assert(absf(850. - hud.prompt_height - hud.nearby[2].position.y) < 1.)
	hud.prompt_scale = 1.
	hud.tracked.clear()


func _check_handoff(hud: HUD) -> void:
	hud.info = {
		"party": [
			{"name": "Alden", "hero_id": "alden", "id": "0", "hp": 40},
			{"name": "Mira", "hero_id": "mira", "id": "1", "hp": 35}
		],
		"leader": 0,
		"roster": [
			{"id": "mira", "lineage_id": "moonwell"},
			{"id": "alden", "lineage_id": "rally"}
		]
	}
	hud.skills.resize(9)
	hud.skills[8] = {"id": "rally", "owner": 0, "locked": true, "reason": "Not enough mana."}
	hud.skills[0] = {"id": "slash", "locked": false}
	var sent := []
	hud.ordered.connect(func(id): sent.append(id))
	hud.select_member.connect(func(i): hud.incoming_hero = hud.info.party[i].hero_id)
	hud.touch = false
	hud._activate(8)
	assert(sent.is_empty() and hud.toast == "Not enough mana.")
	hud.members[1].begin(hud, 1)
	hud.members[1].handoff(hud, 1)
	hud._activate(8)
	hud.use_slot(0)
	assert(sent == ["moonwell", "slash"])
	# The displayed leader is still Alden. Re-selecting him must win.
	hud.members[0].begin(hud, 0)
	hud.members[0].handoff(hud, 0)
	assert(hud.incoming_hero == "alden")
	hud.use_slot(8)
	assert(sent == ["moonwell", "slash", "rally"])
	hud.incoming_hero = "removed"
	hud.use_slot(8)
	assert(sent.size() == 3)
	hud.incoming_hero = ""
	hud.info.message = "Move Alden 1.4 m closer."
	hud.skills[0].reason = hud.info.message
	hud.skills[0].approach = "1.4 m"
	hud.toast_left = 0.
	hud.use_slot(0)
	assert(hud.toast_left > 0. and hud.toast == hud.info.message)
	assert(sent.size() == 4 and sent.back() == "slash")
	var frame = hud.members[1]
	var ally: Dictionary = hud.info.party[1]
	frame.begin(hud, 1)
	ally.hp = 0
	ally.help_up = "Help Mira"
	ally.aid = {"state": "help"}
	frame.handoff(hud, 1)
	assert(sent.size() == 4 and hud.incoming_hero.is_empty(), "A fall converted a switch to a rescue")
	frame.begin(hud, 1)
	ally.aid.state = "rally"
	frame.handoff(hud, 1)
	assert(sent.size() == 4, "A rescue changed to Rally")
	frame.begin(hud, 1)
	frame.handoff(hud, 1)
	assert(sent.size() == 5 and sent.back() == "help-up:mira")
	frame.begin(hud, 1)
	ally.hp = 10
	ally.erase("aid")
	ally.erase("help_up")
	frame.handoff(hud, 1)
	assert(hud.incoming_hero.is_empty(), "Revival converted a rescue to a switch")
	frame.begin(hud, 1)
	ally.hp -= 1
	frame.handoff(hud, 1)
	assert(hud.incoming_hero == "mira")
	hud.touch = true
	frame.mend.show()
	ally.max_hp = 35
	ally.mend_preview = "Mend is recharging."
	frame.begin_mend(hud, 1)
	ally.mend_gain = 5
	ally.mend_preview = "Mend · +5 HP"
	frame.request_mend(hud, 1)
	assert(sent.size() == 5 and hud.inspected_slot == 1, "Blocked press became a cast on release")
	frame.begin_mend(hud, 1)
	ally.erase("mend_gain")
	ally.mend_preview = "Mend is recharging."
	frame.request_mend(hud, 1)
	assert(sent.size() == 5 and hud.inspected_slot == 1, "Mend ignored a new block")
	ally.mend_gain = 5
	ally.mend_preview = "Mend · +5 HP"
	frame.begin_mend(hud, 1)
	frame.request_mend(hud, 1)
	assert(sent.size() == 6 and sent.back() == "mend:mira")
	ally.hp = 0
	ally.aid = {"state": "help", "detail": "Hold still · 4s"}
	hud.options = [{"id": "inn"}]
	hud._offer_help(hud.info)
	assert(hud.options.size() == 1 and hud.options[0].id == "inn")
	hud.options.clear()
	hud.info.combat = true
	hud._offer_help(hud.info)
	assert(hud.options.is_empty())
	hud.info.combat = false
	hud.info.leader = 0
	hud.info.party[0].merge({"x": 0., "z": 0.}, true)
	ally.merge({"x": 0., "z": 20.}, true)
	for state in ["rally", "casting", "walk", "approach", "busy"]:
		ally.aid.state = state
		hud._offer_help(hud.info)
		assert(hud.options.is_empty())
	ally.z = 5.
	ally.aid.state = "walk"
	hud._offer_help(hud.info)
	assert(hud.primary_action().preview == "Walk 5 m to ally")
	hud.options.clear()
	ally.aid.state = "help"
	hud._offer_help(hud.info)
	assert(hud.primary_action().label == "Help Mira up")
	hud.interact_first()
	assert(sent.size() == 7 and sent.back() == "help-up:mira")
